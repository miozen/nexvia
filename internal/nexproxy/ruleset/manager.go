package ruleset

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/nexproxy/profile"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
	"github.com/miozen/nexvia/internal/store"
)

// RuleSetPolicy controls how template-declared rule_set entries are localized and synced.
type RuleSetPolicy struct {
	Mode         string `json:"mode"` // auto | local | remote
	OutboundMode string `json:"outbound_mode"`
	MirrorPrefix string `json:"mirror_prefix,omitempty"`
}

func DefaultRuleSetPolicy() RuleSetPolicy {
	return RuleSetPolicy{
		Mode:         "auto",
		OutboundMode: "strict_proxy",
	}
}

// TemplateRuleSetStatus reports local cache readiness for one rule_set declared in main-profile.json.
type TemplateRuleSetStatus struct {
	Tag            string `json:"tag"`
	Format         string `json:"format"`
	URL            string `json:"url"`
	Ready          bool   `json:"ready"`
	LocalPath      string `json:"local_path,omitempty"`
	SizeBytes      int64  `json:"size_bytes,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
	DownloadDetour string `json:"download_detour,omitempty"`
}

// TemplateInventory summarizes all rule_sets required by main-profile.json.
type TemplateInventory struct {
	RequiredCount int                     `json:"required_count"`
	ReadyCount    int                     `json:"ready_count"`
	MissingCount  int                     `json:"missing_count"`
	Policy        RuleSetPolicy           `json:"policy"`
	Items         []TemplateRuleSetStatus `json:"items"`
}

// RuleSetItem defines one managed sing-box .srs rule-set with editable URL and strict outbound policy.
type RuleSetItem struct {
	ID            string `json:"id"`
	Tag           string `json:"tag"`
	Format        string `json:"format"` // binary | source
	Action        string `json:"action"` // direct | proxy | reject
	URL           string `json:"url"`
	MirrorPrefix  string `json:"mirror_prefix,omitempty"`
	OutboundMode  string `json:"outbound_mode"` // direct_wan | strict_proxy
	Enabled       bool   `json:"enabled"`
	LocalPath     string `json:"local_path,omitempty"`
	SHA256        string `json:"sha256,omitempty"`
	SizeBytes     int64  `json:"size_bytes,omitempty"`
	LastStatus    string `json:"last_status,omitempty"` // ok | error | idle
	LastError     string `json:"last_error,omitempty"`
	LastUpdatedAt string `json:"last_updated_at,omitempty"`
}

type rulesetsDoc struct {
	Items []RuleSetItem `json:"items"`
}

// DefaultOfficialRuleSets seeds standard SagerNet sing-box .srs rulesets (fully editable in UI/config).
func DefaultOfficialRuleSets() []RuleSetItem {
	return []RuleSetItem{
		{
			ID:           "rs-geosite-cn",
			Tag:          "geosite-cn",
			Format:       "binary",
			Action:       "direct",
			URL:          "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-cn.srs",
			OutboundMode: "strict_proxy",
			Enabled:      true,
			LastStatus:   "idle",
		},
		{
			ID:           "rs-geoip-cn",
			Tag:          "geoip-cn",
			Format:       "binary",
			Action:       "direct",
			URL:          "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-cn.srs",
			OutboundMode: "strict_proxy",
			Enabled:      true,
			LastStatus:   "idle",
		},
		{
			ID:           "rs-geosite-ads",
			Tag:          "geosite-category-ads-all",
			Format:       "binary",
			Action:       "reject",
			URL:          "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-category-ads-all.srs",
			OutboundMode: "strict_proxy",
			Enabled:      false,
			LastStatus:   "idle",
		},
	}
}

// Manager persists rule-set configs in rulesets.json and stores synced .srs artifacts in CacheDir.
type Manager struct {
	CacheDir   string
	SingBoxBin string
	Store      *storage.DomainStore
	mu         sync.Mutex
}

func NewManager(cacheDir string, ds *storage.DomainStore) *Manager {
	return &Manager{CacheDir: cacheDir, Store: ds}
}

// VerifiedArtifact requires the exact bytes validated by the core during synchronization.
func VerifiedArtifact(path string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 32<<20 {
		return false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	marker, err := os.ReadFile(path + ".verified.sha256")
	if err != nil {
		return false
	}
	sum := sha256.Sum256(raw)
	return strings.TrimSpace(string(marker)) == hex.EncodeToString(sum[:])
}

func (m *Manager) verifyArtifact(ctx context.Context, raw []byte, format string) error {
	if len(raw) == 0 || len(raw) > 32<<20 {
		return fmt.Errorf("invalid rule-set payload size")
	}
	if format == "source" {
		var source struct {
			Version int               `json:"version"`
			Rules   []json.RawMessage `json:"rules"`
		}
		if err := json.Unmarshal(raw, &source); err != nil || source.Version <= 0 || source.Rules == nil {
			return fmt.Errorf("invalid source rule-set")
		}
	}
	bin := m.SingBoxBin
	if bin == "" {
		bin, _ = exec.LookPath("sing-box")
	}
	if bin == "" {
		return fmt.Errorf("缺少 sing-box 内核，不能验证规则集")
	}
	dir, err := os.MkdirTemp("", "nexvia-rule-set-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	artifact := filepath.Join(dir, "artifact.srs")
	if format == "source" {
		artifact = filepath.Join(dir, "artifact.json")
	}
	if err := os.WriteFile(artifact, raw, 0600); err != nil {
		return err
	}
	config := map[string]any{
		"outbounds": []any{map[string]any{"type": "direct", "tag": "direct"}},
		"route":     map[string]any{"rule_set": []any{map[string]any{"type": "local", "tag": "verify", "format": format, "path": artifact}}, "rules": []any{map[string]any{"rule_set": "verify", "action": "route", "outbound": "direct"}}},
	}
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if output, err := exec.CommandContext(checkCtx, bin, "check", "-c", path).CombinedOutput(); err != nil {
		return fmt.Errorf("规则集校验失败: %s", strings.TrimSpace(string(output)))
	}
	return nil
}
func (m *Manager) saveVerifiedArtifact(path string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	previous, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	hadPrevious := err == nil
	if err := store.AtomicWriteFile(path, data, 0644); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if err := store.AtomicWriteFile(path+".verified.sha256", []byte(hex.EncodeToString(sum[:])), 0600); err != nil {
		var restoreErr error
		if hadPrevious {
			restoreErr = store.AtomicWriteFile(path, previous, 0644)
		} else {
			restoreErr = os.Remove(path)
		}
		return errors.Join(err, restoreErr)
	}
	return nil
}

func (m *Manager) loadDoc() rulesetsDoc {
	var doc rulesetsDoc
	if ok, err := m.Store.Load("rulesets", &doc); err == nil && ok && len(doc.Items) > 0 {
		return doc
	}
	return rulesetsDoc{Items: DefaultOfficialRuleSets()}
}

func (m *Manager) List() []RuleSetItem {
	return m.loadDoc().Items
}

func (m *Manager) Save(item RuleSetItem) (RuleSetItem, error) {
	item.Tag = strings.TrimSpace(item.Tag)
	item.URL = strings.TrimSpace(item.URL)
	if err := profile.ValidateRuleSetTag(item.Tag); err != nil {
		return RuleSetItem{}, err
	}
	u, err := url.Parse(item.URL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return RuleSetItem{}, fmt.Errorf("ruleset url must be a valid http(s) URL")
	}
	if item.Format != "source" {
		item.Format = "binary"
	}
	if item.Action != "proxy" && item.Action != "reject" {
		item.Action = "direct"
	}
	if item.OutboundMode != "direct_wan" {
		item.OutboundMode = "strict_proxy"
	}
	if item.ID == "" {
		item.ID = fmt.Sprintf("rs-%d", time.Now().UnixNano())
		item.LastStatus = "idle"
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadDoc()
	updated := false
	for i := range doc.Items {
		if doc.Items[i].ID == item.ID {
			item.LocalPath = doc.Items[i].LocalPath
			item.SHA256 = doc.Items[i].SHA256
			item.SizeBytes = doc.Items[i].SizeBytes
			item.LastStatus = doc.Items[i].LastStatus
			item.LastError = doc.Items[i].LastError
			item.LastUpdatedAt = doc.Items[i].LastUpdatedAt
			doc.Items[i] = item
			updated = true
			break
		}
	}
	if !updated {
		doc.Items = append(doc.Items, item)
	}
	if err := m.Store.Save("rulesets", doc); err != nil {
		return RuleSetItem{}, err
	}
	return item, nil
}

func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadDoc()
	var next []RuleSetItem
	for _, it := range doc.Items {
		if it.ID != id {
			next = append(next, it)
		}
	}
	doc.Items = next
	return m.Store.Save("rulesets", doc)
}

// Sync downloads one .srs rule-set via strict outbound isolation, verifies non-empty bytes, and
// atomically updates the cached file while preserving the previous good artifact on failure.
func (m *Manager) Sync(ctx context.Context, id, explicitProxyURL string) (RuleSetItem, error) {
	items := m.List()
	var target *RuleSetItem
	for i := range items {
		if items[i].ID == id {
			cp := items[i]
			target = &cp
			break
		}
	}
	if target == nil {
		return RuleSetItem{}, fmt.Errorf("未找到规则集 %q", id)
	}

	if err := profile.ValidateRuleSetTag(target.Tag); err != nil {
		return RuleSetItem{}, err
	}
	proxyURL := strings.TrimSpace(explicitProxyURL)
	if target.OutboundMode == "strict_proxy" && proxyURL == "" {
		proxyURL = "http://127.0.0.1:7890"
	}

	recordErr := func(syncErr error) (RuleSetItem, error) {
		target.LastStatus = "error"
		target.LastError = syncErr.Error()
		target.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
		_ = m.updateTelemetry(*target)
		return *target, syncErr
	}

	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     target.OutboundMode,
		ProxyURL: proxyURL,
	}, 30*time.Second)
	if err != nil {
		return recordErr(fmt.Errorf("outbound %s unavailable (no fallback): %w", target.OutboundMode, err))
	}

	dlURL := target.URL
	if mp := strings.TrimSpace(target.MirrorPrefix); mp != "" {
		if !strings.HasSuffix(mp, "/") {
			mp += "/"
		}
		dlURL = mp + dlURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return recordErr(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return recordErr(fmt.Errorf("下载规则集失败: %w", err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return recordErr(fmt.Errorf("ruleset source returned HTTP %d", resp.StatusCode))
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil || len(raw) == 0 {
		return recordErr(fmt.Errorf("empty or unreadable ruleset payload"))
	}

	if err := os.MkdirAll(m.CacheDir, 0o750); err != nil {
		return recordErr(err)
	}
	ext := ".srs"
	if target.Format == "source" {
		ext = ".json"
	}
	dest := filepath.Join(m.CacheDir, target.Tag+ext)
	if err := m.verifyArtifact(ctx, raw, target.Format); err != nil {
		return recordErr(err)
	}
	if err := m.saveVerifiedArtifact(dest, raw); err != nil {
		return recordErr(err)
	}

	sum := sha256.Sum256(raw)
	target.LocalPath = dest
	target.SHA256 = hex.EncodeToString(sum[:])
	target.SizeBytes = int64(len(raw))
	target.LastStatus = "ok"
	target.LastError = ""
	target.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
	_ = m.updateTelemetry(*target)
	return *target, nil
}

func (m *Manager) updateTelemetry(item RuleSetItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadDoc()
	for i := range doc.Items {
		if doc.Items[i].ID == item.ID {
			doc.Items[i] = item
			return m.Store.Save("rulesets", doc)
		}
	}
	return nil
}

// GetPolicy loads persisted ruleset localization policy.
func (m *Manager) GetPolicy() RuleSetPolicy {
	p := DefaultRuleSetPolicy()
	if m.Store != nil {
		_, _ = m.Store.Load("ruleset_policy", &p)
	}
	return p
}

// SavePolicy validates and persists ruleset localization policy.
func (m *Manager) SavePolicy(p RuleSetPolicy) (RuleSetPolicy, error) {
	if p.Mode != "local" && p.Mode != "remote" {
		p.Mode = "auto"
	}
	if p.OutboundMode != "direct_wan" {
		p.OutboundMode = "strict_proxy"
	}
	p.MirrorPrefix = strings.TrimSpace(p.MirrorPrefix)
	if err := m.Store.Save("ruleset_policy", p); err != nil {
		return RuleSetPolicy{}, err
	}
	return p, nil
}

// InventoryForTemplate inspects main-profile.json's declared remote rule_sets against local CacheDir.
func (m *Manager) InventoryForTemplate(declared []profile.DeclaredRuleSet) TemplateInventory {
	pol := m.GetPolicy()
	inv := TemplateInventory{
		RequiredCount: len(declared),
		Policy:        pol,
		Items:         make([]TemplateRuleSetStatus, 0, len(declared)),
	}
	for _, d := range declared {
		ext := ".srs"
		if d.Format == "source" {
			ext = ".json"
		}
		lp := filepath.Join(m.CacheDir, d.Tag+ext)
		st := TemplateRuleSetStatus{
			Tag:            d.Tag,
			Format:         d.Format,
			URL:            d.URL,
			DownloadDetour: d.DownloadDetour,
		}
		if fi, err := os.Lstat(lp); profile.ValidateRuleSetTag(d.Tag) == nil && err == nil && fi.Mode().IsRegular() && VerifiedArtifact(lp) {
			st.Ready = true
			st.LocalPath = lp
			st.SizeBytes = fi.Size()
			st.UpdatedAt = fi.ModTime().UTC().Format(time.RFC3339)
			inv.ReadyCount++
		} else {
			inv.MissingCount++
		}
		inv.Items = append(inv.Items, st)
	}
	return inv
}

// SyncTemplateRuleSet downloads one template-declared .srs file into CacheDir using policy outbound & mirror.
func (m *Manager) SyncTemplateRuleSet(ctx context.Context, d profile.DeclaredRuleSet, explicitProxyURL string) (TemplateRuleSetStatus, error) {
	if err := profile.ValidateRuleSetTag(d.Tag); err != nil {
		return TemplateRuleSetStatus{}, err
	}
	pol := m.GetPolicy()
	proxyURL := strings.TrimSpace(explicitProxyURL)
	if pol.OutboundMode == "strict_proxy" && proxyURL == "" {
		proxyURL = "http://127.0.0.1:7890"
	}
	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     pol.OutboundMode,
		ProxyURL: proxyURL,
	}, 30*time.Second)
	if err != nil {
		return TemplateRuleSetStatus{Tag: d.Tag, URL: d.URL}, fmt.Errorf("出站 %s 不可用（拒绝降级）: %w", pol.OutboundMode, err)
	}
	dlURL := d.URL
	if mp := strings.TrimSpace(pol.MirrorPrefix); mp != "" {
		if !strings.HasSuffix(mp, "/") {
			mp += "/"
		}
		dlURL = mp + dlURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return TemplateRuleSetStatus{Tag: d.Tag, URL: d.URL}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return TemplateRuleSetStatus{Tag: d.Tag, URL: d.URL}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return TemplateRuleSetStatus{Tag: d.Tag, URL: d.URL}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil || len(raw) == 0 {
		return TemplateRuleSetStatus{Tag: d.Tag, URL: d.URL}, fmt.Errorf("规则集内容为空")
	}
	if err := os.MkdirAll(m.CacheDir, 0o750); err != nil {
		return TemplateRuleSetStatus{Tag: d.Tag, URL: d.URL}, err
	}
	ext := ".srs"
	if d.Format == "source" {
		ext = ".json"
	}
	dest := filepath.Join(m.CacheDir, d.Tag+ext)
	if err := m.verifyArtifact(ctx, raw, d.Format); err != nil {
		return TemplateRuleSetStatus{Tag: d.Tag}, err
	}
	if err := m.saveVerifiedArtifact(dest, raw); err != nil {
		return TemplateRuleSetStatus{Tag: d.Tag, URL: d.URL}, err
	}
	return TemplateRuleSetStatus{
		Tag:       d.Tag,
		Format:    d.Format,
		URL:       d.URL,
		Ready:     true,
		LocalPath: dest,
		SizeBytes: int64(len(raw)),
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

package subscription

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

// SourceDNSConfig defines per-source node domain resolver DNS binding (aligned with upstream).
type SourceDNSConfig struct {
	Mode           string `json:"mode"` // none | profile | dedicated
	Tag            string `json:"tag,omitempty"`
	Type           string `json:"type,omitempty"` // https | tls | udp | tcp | quic | h3
	Server         string `json:"server,omitempty"`
	ServerPort     int    `json:"server_port,omitempty"`
	Path           string `json:"path,omitempty"`
	Detour         string `json:"detour,omitempty"`
	DomainResolver string `json:"domain_resolver,omitempty"`
	Strategy       string `json:"strategy,omitempty"`
}

// Subscription defines one managed proxy subscription source (remote URL or local node payload).
type Subscription struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Type           string                 `json:"type"` // remote | local
	URL            string                 `json:"url,omitempty"`
	Payload        string                 `json:"payload,omitempty"`
	Enabled        bool                   `json:"enabled"`
	AllowedRegions []string               `json:"allowed_regions"`
	OutboundMode   string                 `json:"outbound_mode"` // direct_wan | strict_proxy
	UserAgent      string                 `json:"user_agent,omitempty"`
	DNS            *SourceDNSConfig       `json:"dns,omitempty"`
	Operators      []convert.OperatorSpec `json:"operators,omitempty"`
	NodeCount      int                    `json:"node_count"`
	LastFormat     string                 `json:"last_format,omitempty"`
	LastStatus     string                 `json:"last_status,omitempty"` // ok | error | idle
	LastError      string                 `json:"last_error,omitempty"`
	LastUpdatedAt  string                 `json:"last_updated_at,omitempty"`
	Traffic        *convert.TrafficInfo   `json:"traffic,omitempty"`
}

// MatrixRowUpdate updates inline enabled and allowed_regions flags for one source row.
type MatrixRowUpdate struct {
	ID             string   `json:"id"`
	Enabled        bool     `json:"enabled"`
	AllowedRegions []string `json:"allowed_regions"`
}

type subsDoc struct {
	Subscriptions []Subscription `json:"subscriptions"`
}

type nodesSnapshotDoc struct {
	BySource map[string][]convert.NodeIR `json:"by_source"`
}

// FetchResult summarizes a subscription refresh execution.
type FetchResult struct {
	Subscription  Subscription         `json:"subscription"`
	Format        string               `json:"format"`
	RawCount      int                  `json:"raw_count"`
	FinalCount    int                  `json:"final_count"`
	Skipped       int                  `json:"skipped"`
	KeptOldBackup bool                 `json:"kept_old_backup"`
	Traffic       *convert.TrafficInfo `json:"traffic,omitempty"`
}

// Manager owns subscription CRUD, strict-outbound fetching, conversion, and fail-safe node snapshots.
type Manager struct {
	Store    *storage.DomainStore
	mu       sync.Mutex
	fetching map[string]bool
}

func NewManager(ds *storage.DomainStore) *Manager {
	return &Manager{Store: ds, fetching: make(map[string]bool)}
}

func (m *Manager) List() ([]Subscription, error) {
	var doc subsDoc
	_, err := m.Store.Load("subscriptions", &doc)
	if err != nil {
		return nil, err
	}
	if doc.Subscriptions == nil {
		return []Subscription{}, nil
	}
	return doc.Subscriptions, nil
}

func (m *Manager) Save(sub Subscription) (Subscription, error) {
	sub.Name = strings.TrimSpace(sub.Name)
	sub.URL = strings.TrimSpace(sub.URL)
	if sub.Name == "" {
		return Subscription{}, fmt.Errorf("订阅名称不能为空")
	}
	if sub.Type != "local" {
		sub.Type = "remote"
		u, err := url.Parse(sub.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return Subscription{}, fmt.Errorf("远程订阅 URL 必须为有效的 http(s) 地址")
		}
	}
	if sub.OutboundMode != "strict_proxy" {
		sub.OutboundMode = "direct_wan"
	}
	isNew := sub.ID == ""
	if isNew {
		sub.ID = fmt.Sprintf("sub-%d", time.Now().UnixNano())
		sub.LastStatus = "idle"
		if sub.AllowedRegions == nil {
			sub.AllowedRegions = []string{"HK", "TW", "SG", "JP", "US"}
		}
	}
	if sub.AllowedRegions == nil {
		sub.AllowedRegions = []string{}
	}

	var localNodes []convert.NodeIR
	if err := convert.ValidateOperators(sub.Operators); err != nil {
		return Subscription{}, err
	}
	var localFmt string
	if sub.Type == "local" && strings.TrimSpace(sub.Payload) != "" {
		rep, err := convert.RunPipeline(sub.Payload, sub.ID, sub.Operators, false)
		if err != nil {
			return Subscription{}, fmt.Errorf("本地节点解析失败: %w", err)
		}
		localNodes = rep.Nodes
		localFmt = rep.Format
		sub.NodeCount = len(localNodes)
		sub.LastFormat = localFmt
		sub.LastStatus = "ok"
		sub.LastError = ""
		sub.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	_, _ = m.Store.Load("subscriptions", &doc)
	updated := false
	for i := range doc.Subscriptions {
		if doc.Subscriptions[i].ID == sub.ID {
			if sub.Type != "local" {
				sub.NodeCount = doc.Subscriptions[i].NodeCount
				sub.LastFormat = doc.Subscriptions[i].LastFormat
				sub.LastStatus = doc.Subscriptions[i].LastStatus
				sub.LastError = doc.Subscriptions[i].LastError
				sub.LastUpdatedAt = doc.Subscriptions[i].LastUpdatedAt
				sub.Traffic = doc.Subscriptions[i].Traffic
			}
			doc.Subscriptions[i] = sub
			updated = true
			break
		}
	}
	if !updated {
		doc.Subscriptions = append(doc.Subscriptions, sub)
	}
	if err := m.Store.Save("subscriptions", doc); err != nil {
		return Subscription{}, err
	}
	if sub.Type == "local" {
		var snap nodesSnapshotDoc
		_, _ = m.Store.Load("nodes_snapshot", &snap)
		if snap.BySource == nil {
			snap.BySource = map[string][]convert.NodeIR{}
		}
		snap.BySource[sub.ID] = localNodes
		_ = m.Store.Save("nodes_snapshot", snap)
	}
	return sub, nil
}

// SaveMatrix atomically persists inline enabled + allowed_regions selections from the region matrix table.
func (m *Manager) SaveMatrix(rows []MatrixRowUpdate) ([]Subscription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	_, _ = m.Store.Load("subscriptions", &doc)
	byID := map[string]MatrixRowUpdate{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	for i := range doc.Subscriptions {
		if u, ok := byID[doc.Subscriptions[i].ID]; ok {
			doc.Subscriptions[i].Enabled = u.Enabled
			if u.AllowedRegions == nil {
				doc.Subscriptions[i].AllowedRegions = []string{}
			} else {
				doc.Subscriptions[i].AllowedRegions = u.AllowedRegions
			}
		}
	}
	if err := m.Store.Save("subscriptions", doc); err != nil {
		return nil, err
	}
	return doc.Subscriptions, nil
}

// TestSource probes a remote URL (or parses local payload) without mutating saved snapshots.
func (m *Manager) TestSource(ctx context.Context, typ, rawURL, payload, ua, outboundMode, explicitProxyURL string) (map[string]any, error) {
	if typ == "local" {
		rep, err := convert.RunPipeline(payload, "test", nil, false)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"ok":         true,
			"format":     rep.Format,
			"node_count": rep.FinalCount,
			"nodes":      rep.Nodes,
		}, nil
	}
	mode := outboundMode
	if mode != "strict_proxy" {
		mode = "direct_wan"
	}
	proxyURL := strings.TrimSpace(explicitProxyURL)
	if mode == "strict_proxy" && proxyURL == "" {
		proxyURL = "http://127.0.0.1:7890"
	}
	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     mode,
		ProxyURL: proxyURL,
	}, 20*time.Second)
	if err != nil {
		return nil, fmt.Errorf("出站 %s 不可用（拒绝降级）: %w", mode, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSpace(rawURL), nil)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(ua) != "" {
		req.Header.Set("User-Agent", ua)
	} else {
		req.Header.Set("User-Agent", "sing-box/1.15")
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("订阅源返回 HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	rep, err := convert.RunPipeline(string(raw), "test", nil, false)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ok":         true,
		"latency_ms": time.Since(start).Milliseconds(),
		"format":     rep.Format,
		"node_count": rep.FinalCount,
		"traffic":    convert.ParseSubscriptionUserinfo(resp.Header.Get("Subscription-Userinfo")),
		"nodes":      rep.Nodes,
	}, nil
}

func (m *Manager) Delete(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("subscription id is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	_, _ = m.Store.Load("subscriptions", &doc)
	var next []Subscription
	for _, s := range doc.Subscriptions {
		if s.ID != id {
			next = append(next, s)
		}
	}
	doc.Subscriptions = next
	if err := m.Store.Save("subscriptions", doc); err != nil {
		return err
	}
	var snap nodesSnapshotDoc
	if ok, _ := m.Store.Load("nodes_snapshot", &snap); ok && snap.BySource != nil {
		delete(snap.BySource, id)
		_ = m.Store.Save("nodes_snapshot", snap)
	}
	return nil
}

// ListAllNodes returns all merged nodes across all saved subscription snapshots.
func (m *Manager) ListAllNodes() []convert.NodeIR {
	var snap nodesSnapshotDoc
	if ok, err := m.Store.Load("nodes_snapshot", &snap); err != nil || !ok || snap.BySource == nil {
		return []convert.NodeIR{}
	}
	var out []convert.NodeIR
	for _, list := range snap.BySource {
		out = append(out, list...)
	}
	return out
}

// Fetch pulls a subscription using strict outbound isolation, parses Subscription-Userinfo,
// runs the native conversion pipeline, and retains the previous good snapshot on any failure.
func (m *Manager) Fetch(ctx context.Context, id, explicitProxyURL string) (FetchResult, error) {
	m.mu.Lock()
	if m.fetching == nil {
		m.fetching = make(map[string]bool)
	}
	if m.fetching[id] {
		m.mu.Unlock()
		return FetchResult{}, fmt.Errorf("订阅源已在刷新")
	}
	m.fetching[id] = true
	m.mu.Unlock()
	defer func() { m.mu.Lock(); delete(m.fetching, id); m.mu.Unlock() }()

	subs, err := m.List()
	if err != nil {
		return FetchResult{}, err
	}
	var target *Subscription
	for i := range subs {
		if subs[i].ID == id {
			cp := subs[i]
			target = &cp
			break
		}
	}
	if target == nil {
		return FetchResult{}, fmt.Errorf("未找到订阅源 %q", id)
	}

	proxyURL := strings.TrimSpace(explicitProxyURL)
	if target.OutboundMode == "strict_proxy" && proxyURL == "" {
		proxyURL = "http://127.0.0.1:7890"
	}

	recordFailure := func(fetchErr error) (FetchResult, error) {
		target.LastStatus = "error"
		target.LastError = fetchErr.Error()
		target.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
		_ = m.updateTelemetry(*target)
		return FetchResult{Subscription: *target, KeptOldBackup: true}, fetchErr
	}

	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     target.OutboundMode,
		ProxyURL: proxyURL,
	}, 25*time.Second)
	if err != nil {
		return recordFailure(fmt.Errorf("outbound %s unavailable (no fallback): %w", target.OutboundMode, err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
	if err != nil {
		return recordFailure(err)
	}
	ua := strings.TrimSpace(target.UserAgent)
	if ua == "" {
		ua = "NexProxy/1.0 sing-box"
	}
	req.Header.Set("User-Agent", ua)

	resp, err := client.Do(req)
	if err != nil {
		return recordFailure(fmt.Errorf("拉取订阅失败（%s）: %w", target.OutboundMode, err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return recordFailure(fmt.Errorf("subscription returned HTTP %d", resp.StatusCode))
	}
	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return recordFailure(fmt.Errorf("read response: %w", err))
	}

	traffic := convert.ParseSubscriptionUserinfo(resp.Header.Get("Subscription-Userinfo"))
	rep, err := convert.RunPipeline(string(rawBytes), target.ID, target.Operators, false)
	if err != nil {
		return recordFailure(fmt.Errorf("订阅解析失败（已保留旧快照）: %w", err))
	}
	if rep.FinalCount == 0 {
		return recordFailure(fmt.Errorf("subscription yielded 0 valid nodes after filtering (old snapshot preserved)"))
	}

	// Publish only if the source configuration still matches the fetched request.
	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	if _, err := m.Store.Load("subscriptions", &doc); err != nil {
		return FetchResult{}, err
	}
	index := -1
	for i, current := range doc.Subscriptions {
		if current.ID == target.ID && subscriptionConfigEqual(current, *target) {
			index = i
			break
		}
	}
	if index < 0 {
		return FetchResult{KeptOldBackup: true}, fmt.Errorf("订阅配置已变化，拒绝发布过期刷新快照")
	}
	var snap nodesSnapshotDoc
	if _, err := m.Store.Load("nodes_snapshot", &snap); err != nil {
		return FetchResult{}, err
	}
	if snap.BySource == nil {
		snap.BySource = map[string][]convert.NodeIR{}
	}
	oldNodes, hadOld := snap.BySource[target.ID]
	snap.BySource[target.ID] = rep.Nodes
	if err := m.Store.Save("nodes_snapshot", snap); err != nil {
		return FetchResult{KeptOldBackup: true}, err
	}
	target.NodeCount = rep.FinalCount
	target.LastFormat = rep.Format
	target.LastStatus = "ok"
	target.LastError = ""
	target.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if traffic != nil {
		target.Traffic = traffic
	}
	doc.Subscriptions[index] = *target
	if err := m.Store.Save("subscriptions", doc); err != nil {
		if hadOld {
			snap.BySource[target.ID] = oldNodes
		} else {
			delete(snap.BySource, target.ID)
		}
		rollbackErr := m.Store.Save("nodes_snapshot", snap)
		return FetchResult{KeptOldBackup: rollbackErr == nil}, errors.Join(err, rollbackErr)
	}

	return FetchResult{
		Subscription: *target,
		Format:       rep.Format,
		RawCount:     rep.RawCount,
		FinalCount:   rep.FinalCount,
		Skipped:      rep.Skipped,
		Traffic:      traffic,
	}, nil
}

// Compare all configured fields while excluding refresh telemetry.
func subscriptionConfigEqual(a, b Subscription) bool {
	clear := func(s Subscription) Subscription {
		s.NodeCount = 0
		s.LastFormat = ""
		s.LastStatus = ""
		s.LastError = ""
		s.LastUpdatedAt = ""
		s.Traffic = nil
		return s
	}
	return reflect.DeepEqual(clear(a), clear(b))
}

func (m *Manager) updateTelemetry(sub Subscription) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	_, _ = m.Store.Load("subscriptions", &doc)
	for i := range doc.Subscriptions {
		if doc.Subscriptions[i].ID == sub.ID && subscriptionConfigEqual(doc.Subscriptions[i], sub) {
			doc.Subscriptions[i] = sub
			return m.Store.Save("subscriptions", doc)
		}
	}
	return nil
}

package profile

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

const DefaultRemoteProfileURL = "https://testingcf.jsdelivr.net/gh/miozen/singbox-profiles@master/profiles/main-profile.json"

// SourceConfig stores the remote template URL and strict outbound pull strategy.
type SourceConfig struct {
	URL          string `json:"url"`
	OutboundMode string `json:"outbound_mode"` // direct_wan | strict_proxy
	UpdatedAt    string `json:"updated_at,omitempty"`
}

func DefaultSourceConfig() SourceConfig {
	return SourceConfig{
		URL:          DefaultRemoteProfileURL,
		OutboundMode: "direct_wan",
	}
}

// DeclaredRuleSet represents a remote rule_set extracted directly from main-profile.json.
type DeclaredRuleSet struct {
	Tag            string `json:"tag"`
	Format         string `json:"format"`
	URL            string `json:"url"`
	DownloadDetour string `json:"download_detour,omitempty"`
}

// ProfileSnapshot represents the current main-profile.json state.
type ProfileSnapshot struct {
	Path            string `json:"path"`
	Content         string `json:"content"`
	Valid           bool   `json:"valid"`
	ValidationError string `json:"validation_error,omitempty"`
	HasBackup       bool   `json:"has_backup"`
	UpdatedAt       string `json:"updated_at,omitempty"`
}

// DefaultMainProfileJSON is a clean sing-box 1.15-compatible template seed (TUN, DNS, x_rule selectors, rule_set).
const DefaultMainProfileJSON = `{
  "log": {
    "level": "info",
    "timestamp": true
  },
  "dns": {
    "servers": [
      {
        "tag": "dns-local",
        "type": "udp",
        "server": "223.5.5.5"
      },
      {
        "tag": "dns-remote",
        "type": "https",
        "server": "1.1.1.1",
        "detour": "Proxy"
      }
    ],
    "rules": [
      {
        "clash_mode": "direct",
        "server": "dns-local"
      },
      {
        "rule_set": "geosite-cn",
        "server": "dns-local"
      }
    ],
    "final": "dns-remote",
    "strategy": "prefer_ipv4"
  },
  "inbounds": [
    {
      "type": "tun",
      "tag": "tun-in",
      "interface_name": "tun0",
      "mtu": 1500,
      "address": [
        "172.18.0.1/30",
        "fdfe:dcba:9876::1/126"
      ],
      "auto_route": true,
      "strict_route": true,
      "auto_redirect": true
    }
  ],
  "outbounds": [
    {
      "type": "selector",
      "tag": "Proxy",
      "x_rule": "main",
      "outbounds": [
        "direct"
      ]
    },
    {
      "type": "direct",
      "tag": "direct"
    }
  ],
  "route": {
    "auto_detect_interface": true,
    "final": "Proxy",
    "rules": [
      {
        "protocol": "dns",
        "action": "hijack-dns"
      },
      {
        "ip_is_private": true,
        "outbound": "direct"
      },
      {
        "clash_mode": "direct",
        "outbound": "direct"
      },
      {
        "clash_mode": "global",
        "outbound": "Proxy"
      },
      {
        "rule_set": "geosite-category-ads-all",
        "action": "reject"
      },
      {
        "rule_set": [
          "geosite-cn",
          "geoip-cn"
        ],
        "outbound": "direct"
      }
    ],
    "rule_set": [
      {
        "tag": "geosite-cn",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-cn.srs",
        "download_detour": "Proxy"
      },
      {
        "tag": "geoip-cn",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-cn.srs",
        "download_detour": "Proxy"
      },
      {
        "tag": "geosite-category-ads-all",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-category-ads-all.srs",
        "download_detour": "Proxy"
      }
    ]
  }
}
`

// ValidateContent enforces template structural invariants (TUN, selector, direct, route, x_rule)
// without hardcoding sing-box TUN version-specific options (which belong to `sing-box check`).
func ValidateContent(raw string) (map[string]any, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, fmt.Errorf("JSON 语法错误: %w", err)
	}
	if len(doc) == 0 {
		return nil, fmt.Errorf("模板内容为空")
	}

	inbounds, ok := doc["inbounds"].([]any)
	if !ok {
		return nil, fmt.Errorf("模板缺少 inbounds 数组")
	}
	tunCount := 0
	for _, it := range inbounds {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if t, _ := m["type"].(string); t == "tun" {
			tunCount++
			if tag, _ := m["tag"].(string); tag == "" {
				return nil, fmt.Errorf("TUN 入站缺少 tag")
			}
			if iface, _ := m["interface_name"].(string); strings.TrimSpace(iface) == "" {
				return nil, fmt.Errorf("TUN 入站缺少 interface_name")
			}
		}
	}
	if tunCount == 0 {
		return nil, fmt.Errorf("模板必须包含一个 tun 入站")
	}
	if tunCount > 1 {
		return nil, fmt.Errorf("模板只能包含一个 tun 入站")
	}

	outbounds, ok := doc["outbounds"].([]any)
	if !ok {
		return nil, fmt.Errorf("模板缺少 outbounds 数组")
	}
	selectorCount := 0
	mainCount := 0
	hasDirect := false
	for _, it := range outbounds {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		typ, _ := m["type"].(string)
		if typ == "direct" {
			hasDirect = true
		}
		if typ == "selector" {
			selectorCount++
			if xr, exists := m["x_rule"]; exists {
				rule, ok := xr.(string)
				if !ok || !validXRule(rule) {
					return nil, fmt.Errorf("不支持的 x_rule 标记: %v", xr)
				}
				if rule == "main" {
					mainCount++
				}
			}
		}
	}
	if selectorCount < 1 {
		return nil, fmt.Errorf("模板至少需要一个 selector 出站组")
	}
	if mainCount > 1 {
		return nil, fmt.Errorf("模板存在多个 x_rule=main 主选择器")
	}
	if !hasDirect {
		return nil, fmt.Errorf("模板必须包含 direct 出站")
	}

	if _, ok := doc["route"].(map[string]any); !ok {
		return nil, fmt.Errorf("模板缺少 route 对象")
	}
	return doc, nil
}

func validXRule(rule string) bool {
	if rule == "main" || rule == "keep" || rule == "all_regions" || rule == "direct_only" {
		return true
	}
	if strings.HasPrefix(rule, "region:") {
		return strings.TrimSpace(strings.TrimPrefix(rule, "region:")) != ""
	}
	if strings.HasPrefix(rule, "region+direct:") {
		return strings.TrimSpace(strings.TrimPrefix(rule, "region+direct:")) != ""
	}
	return false
}

// Manager owns main-profile.json, backup rollback, remote template sync, and rule_set extraction.
type Manager struct {
	Dir   string
	Store *storage.DomainStore
	mu    sync.Mutex
}

func NewManager(dir string, ds *storage.DomainStore) *Manager {
	return &Manager{Dir: dir, Store: ds}
}

func (m *Manager) mainPath() string   { return filepath.Join(m.Dir, "main-profile.json") }
func (m *Manager) backupPath() string { return filepath.Join(m.Dir, "main-profile.json.bak") }

func (m *Manager) ensureSeeded() error {
	if _, err := os.Stat(m.mainPath()); err == nil {
		return nil
	}
	if err := os.MkdirAll(m.Dir, 0o750); err != nil {
		return err
	}
	return atomicWrite(m.mainPath(), []byte(DefaultMainProfileJSON))
}

func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (m *Manager) Get() (ProfileSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.ensureSeeded(); err != nil {
		return ProfileSnapshot{}, err
	}
	raw, err := os.ReadFile(m.mainPath())
	if err != nil {
		return ProfileSnapshot{}, err
	}
	snap := ProfileSnapshot{
		Path:    m.mainPath(),
		Content: string(raw),
		Valid:   true,
	}
	if _, vErr := ValidateContent(snap.Content); vErr != nil {
		snap.Valid = false
		snap.ValidationError = vErr.Error()
	}
	if fi, err := os.Stat(m.mainPath()); err == nil {
		snap.UpdatedAt = fi.ModTime().UTC().Format(time.RFC3339)
	}
	if _, err := os.Stat(m.backupPath()); err == nil {
		snap.HasBackup = true
	}
	return snap, nil
}

func (m *Manager) Save(content string) (ProfileSnapshot, error) {
	if _, err := ValidateContent(content); err != nil {
		return ProfileSnapshot{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	_ = m.ensureSeeded()
	if cur, err := os.ReadFile(m.mainPath()); err == nil && len(cur) > 0 {
		_ = atomicWrite(m.backupPath(), cur)
	}
	if err := atomicWrite(m.mainPath(), []byte(content)); err != nil {
		return ProfileSnapshot{}, err
	}
	return m.getUnlocked()
}

func (m *Manager) getUnlocked() (ProfileSnapshot, error) {
	raw, err := os.ReadFile(m.mainPath())
	if err != nil {
		return ProfileSnapshot{}, err
	}
	snap := ProfileSnapshot{Path: m.mainPath(), Content: string(raw), Valid: true}
	if _, vErr := ValidateContent(snap.Content); vErr != nil {
		snap.Valid = false
		snap.ValidationError = vErr.Error()
	}
	if fi, err := os.Stat(m.mainPath()); err == nil {
		snap.UpdatedAt = fi.ModTime().UTC().Format(time.RFC3339)
	}
	if _, err := os.Stat(m.backupPath()); err == nil {
		snap.HasBackup = true
	}
	return snap, nil
}

func (m *Manager) Rollback() (ProfileSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	bak, err := os.ReadFile(m.backupPath())
	if err != nil {
		return ProfileSnapshot{}, fmt.Errorf("暂无可回滚的模板备份")
	}
	if _, err := ValidateContent(string(bak)); err != nil {
		return ProfileSnapshot{}, fmt.Errorf("备份模板校验失败: %w", err)
	}
	if err := atomicWrite(m.mainPath(), bak); err != nil {
		return ProfileSnapshot{}, err
	}
	return m.getUnlocked()
}

func (m *Manager) RestoreDefault() (ProfileSnapshot, error) {
	return m.Save(DefaultMainProfileJSON)
}

func (m *Manager) GetSource() SourceConfig {
	cfg := DefaultSourceConfig()
	if m.Store != nil {
		_, _ = m.Store.Load("profile_source", &cfg)
	}
	return cfg
}

func (m *Manager) SaveSource(in SourceConfig) (SourceConfig, error) {
	in.URL = strings.TrimSpace(in.URL)
	if in.URL != "" {
		u, err := url.Parse(in.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return SourceConfig{}, fmt.Errorf("远程模板 URL 必须为有效的 http(s) 地址")
		}
	}
	if in.OutboundMode != "strict_proxy" {
		in.OutboundMode = "direct_wan"
	}
	prev := m.GetSource()
	in.UpdatedAt = prev.UpdatedAt
	if err := m.Store.Save("profile_source", in); err != nil {
		return SourceConfig{}, err
	}
	return in, nil
}

func (m *Manager) SyncRemote(ctx context.Context, explicitProxyURL string) (ProfileSnapshot, SourceConfig, error) {
	src := m.GetSource()
	if strings.TrimSpace(src.URL) == "" {
		return ProfileSnapshot{}, src, fmt.Errorf("远程模板 URL 为空")
	}
	proxyURL := strings.TrimSpace(explicitProxyURL)
	if src.OutboundMode == "strict_proxy" && proxyURL == "" {
		proxyURL = "http://127.0.0.1:7890"
	}
	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     src.OutboundMode,
		ProxyURL: proxyURL,
	}, 20*time.Second)
	if err != nil {
		return ProfileSnapshot{}, src, fmt.Errorf("拉取出站 %s 不可用（拒绝降级）: %w", src.OutboundMode, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return ProfileSnapshot{}, src, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return ProfileSnapshot{}, src, fmt.Errorf("拉取远程模板失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ProfileSnapshot{}, src, fmt.Errorf("远程模板返回 HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil || len(raw) < 16 {
		return ProfileSnapshot{}, src, fmt.Errorf("远程模板内容为空或过短")
	}
	snap, err := m.Save(string(raw))
	if err != nil {
		return ProfileSnapshot{}, src, fmt.Errorf("远程模板结构校验失败（已保留原模板）: %w", err)
	}
	src.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	_ = m.Store.Save("profile_source", src)
	return snap, src, nil
}

// ExtractDeclaredRuleSets inspects main-profile.json's route.rule_set and lists every remote rule_set tag.
func (m *Manager) ExtractDeclaredRuleSets() ([]DeclaredRuleSet, error) {
	snap, err := m.Get()
	if err != nil {
		return nil, err
	}
	doc, err := ValidateContent(snap.Content)
	if err != nil {
		return nil, err
	}
	route, _ := doc["route"].(map[string]any)
	rawSets, _ := route["rule_set"].([]any)
	var out []DeclaredRuleSet
	for _, it := range rawSets {
		entry, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if typ, _ := entry["type"].(string); typ != "remote" {
			continue
		}
		format, _ := entry["format"].(string)
		if format == "" {
			format = "binary"
		}
		dlURL, _ := entry["url"].(string)
		detour, _ := entry["download_detour"].(string)
		switch tv := entry["tag"].(type) {
		case string:
			if strings.TrimSpace(tv) != "" {
				out = append(out, DeclaredRuleSet{Tag: tv, Format: format, URL: dlURL, DownloadDetour: detour})
			}
		case []any:
			for _, sub := range tv {
				if s, ok := sub.(string); ok && strings.TrimSpace(s) != "" {
					expandedURL := strings.ReplaceAll(dlURL, "{tag}", s)
					out = append(out, DeclaredRuleSet{Tag: s, Format: format, URL: expandedURL, DownloadDetour: detour})
				}
			}
		}
	}
	return out, nil
}

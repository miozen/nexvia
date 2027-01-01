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

// DefaultMainProfileJSON is the authoritative user-confirmed sing-box 1.15 template seed.
const DefaultMainProfileJSON = `{
  "$schema": "https://sing-box.sagernet.org/schema.json",
  "log": {
    "level": "info",
    "timestamp": true
  },
  "dns": {
    "servers": [
      {
        "type": "https",
        "tag": "Ali-DNS",
        "server": "223.5.5.5"
      },
      {
        "type": "udp",
        "tag": "PaoPao-DNS",
        "server": "10.10.10.254"
      },
      {
        "type": "https",
        "tag": "Google-DNS",
        "detour": "🗽 节点选择",
        "server": "8.8.8.8"
      },
      {
        "type": "https",
        "tag": "Cloudflare-DNS",
        "detour": "🗽 节点选择",
        "server": "1.1.1.1"
      }
    ],
    "rules": [
      {
        "clash_mode": "direct",
        "server": "PaoPao-DNS"
      },
      {
        "clash_mode": "global",
        "server": "Cloudflare-DNS"
      },
      {
        "rule_set": "geosite-category-ads-all",
        "action": "reject"
      },
      {
        "rule_set": [
          "geosite-cn",
          "geosite-nexdirect"
        ],
        "server": "PaoPao-DNS"
      },
      {
        "action": "evaluate",
        "server": "Cloudflare-DNS",
        "tag": "resp_cf"
      },
      {
        "action": "evaluate",
        "server": "Google-DNS",
        "tag": "resp_google"
      },
      {
        "rule_set": "geoip-cn",
        "match_response": "resp_cf",
        "race": true,
        "server": "PaoPao-DNS"
      },
      {
        "rule_set": "geoip-cn",
        "match_response": "resp_google",
        "race": true,
        "server": "PaoPao-DNS"
      },
      {
        "match_response": "resp_cf",
        "action": "respond",
        "race": true
      },
      {
        "match_response": "resp_google",
        "action": "respond",
        "race": true
      }
    ],
    "final": "Google-DNS",
    "strategy": "prefer_ipv4"
  },
  "http_clients": [
    {
      "tag": "global-downloader",
      "version": 2,
      "stream_receive_window": 0,
      "connection_receive_window": 0
    }
  ],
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
      "auto_redirect": true,
      "route_exclude_address_set": [
        "geoip-cn"
      ],
      "dns_mode": "hijack"
    }
  ],
  "outbounds": [
    {
      "type": "direct",
      "tag": "🎯 全球直连"
    },
    {
      "type": "selector",
      "tag": "🗽 节点选择",
      "x_rule": "main",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🎯 全球直连"
      ]
    },
    {
      "type": "selector",
      "tag": "📺️ Netflix",
      "interrupt_exist_connections": true
    },
    {
      "type": "selector",
      "tag": "🌀 Hamivideo",
      "interrupt_exist_connections": true
    },
    {
      "type": "selector",
      "tag": "📹️ HBO max",
      "x_rule": "region:SG,HK,TW",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "🕍 Disney Plus",
      "x_rule": "region:SG,HK,TW",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "🎬️ Prime Video",
      "x_rule": "region:SG,HK,TW",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "🎥 YouTube",
      "x_rule": "region:US,SG",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择",
        "🍭 手动选择"
      ]
    },
    {
      "type": "selector",
      "tag": "🌎 Google",
      "x_rule": "region:US,SG",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择",
        "🍭 手动选择"
      ]
    },
    {
      "type": "selector",
      "tag": "🎞 Emby",
      "x_rule": "region+direct:HK,SG,JP,US",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "💿 Spotify",
      "x_rule": "region:SG,US",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "📽️ TikTok",
      "x_rule": "region:JP,US",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "🛩️ Telegram",
      "x_rule": "region:US,SG",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "✨ AI",
      "x_rule": "region:US,SG",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "💰 Crypto",
      "x_rule": "region:SG,TW",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择"
      ]
    },
    {
      "type": "selector",
      "tag": "🍎 Apple",
      "x_rule": "keep",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择",
        "🎯 全球直连"
      ]
    },
    {
      "type": "selector",
      "tag": "🐧 Tencent",
      "x_rule": "keep",
      "interrupt_exist_connections": true,
      "outbounds": [
        "🗽 节点选择",
        "🎯 全球直连"
      ]
    }
  ],
  "route": {
    "rules": [
      {
        "action": "sniff",
        "inbound": "tun-in"
      },
      {
        "protocol": "dns",
        "action": "hijack-dns"
      },
      {
        "ip_is_private": true,
        "action": "bypass"
      },
      {
        "clash_mode": "direct",
        "outbound": "🎯 全球直连"
      },
      {
        "clash_mode": "global",
        "outbound": "🗽 节点选择"
      },
      {
        "rule_set": "geosite-category-ads-all",
        "action": "reject"
      },
      {
        "rule_set": [
          "geosite-apple"
        ],
        "outbound": "🍎 Apple"
      },
      {
        "rule_set": [
          "geosite-tencent"
        ],
        "outbound": "🐧 Tencent"
      },
      {
        "rule_set": [
          "geosite-openai",
          "geosite-anthropic"
        ],
        "outbound": "✨ AI"
      },
      {
        "rule_set": [
          "geosite-youtube"
        ],
        "outbound": "🎥 YouTube"
      },
      {
        "rule_set": [
          "geosite-google"
        ],
        "outbound": "🌎 Google"
      },
      {
        "rule_set": [
          "geosite-netflix"
        ],
        "outbound": "📺️ Netflix"
      },
      {
        "rule_set": [
          "geosite-hbo"
        ],
        "outbound": "📹️ HBO max"
      },
      {
        "rule_set": [
          "geosite-disney"
        ],
        "outbound": "🕍 Disney Plus"
      },
      {
        "rule_set": [
          "geosite-primevideo"
        ],
        "outbound": "🎬️ Prime Video"
      },
      {
        "rule_set": [
          "geosite-hamivideo",
          "geosite-hinet",
          "geosite-hinet-eca"
        ],
        "outbound": "🌀 Hamivideo"
      },
      {
        "rule_set": [
          "geosite-spotify"
        ],
        "outbound": "💿 Spotify"
      },
      {
        "rule_set": [
          "geosite-tiktok"
        ],
        "outbound": "📽️ TikTok"
      },
      {
        "rule_set": [
          "geosite-nexemby"
        ],
        "outbound": "🎞 Emby"
      },
      {
        "rule_set": [
          "geosite-telegram"
        ],
        "outbound": "🛩️ Telegram"
      },
      {
        "rule_set": [
          "geosite-binance",
          "geosite-okx",
          "geosite-bybit"
        ],
        "outbound": "💰 Crypto"
      },
      {
        "rule_set": [
          "geosite-cn",
          "geoip-cn",
          "geosite-nexdirect"
        ],
        "outbound": "🎯 全球直连"
      },
      {
        "rule_set": [
          "geosite-geolocation-!cn"
        ],
        "outbound": "🗽 节点选择"
      }
    ],
    "rule_set": [
      {
        "tag": [
          "geosite-geolocation-!cn",
          "geosite-category-ads-all",
          "geosite-disney",
          "geosite-primevideo",
          "geosite-hbo",
          "geosite-hamivideo",
          "geosite-hinet",
          "geosite-hinet-eca",
          "geosite-tencent",
          "geosite-binance",
          "geosite-okx",
          "geosite-bybit",
          "geosite-cn",
          "geosite-youtube",
          "geosite-google",
          "geosite-telegram",
          "geosite-netflix",
          "geosite-apple",
          "geosite-openai",
          "geosite-anthropic",
          "geosite-spotify",
          "geosite-tiktok"
        ],
        "type": "remote",
        "url": "https://testingcf.jsdelivr.net/gh/SagerNet/sing-geosite@rule-set/{tag}.srs",
        "format": "binary"
      },
      {
        "tag": [
          "geoip-cn"
        ],
        "type": "remote",
        "url": "https://testingcf.jsdelivr.net/gh/SagerNet/sing-geoip@rule-set/{tag}.srs",
        "format": "binary"
      },
      {
        "tag": [
          "geosite-nexdirect",
          "geosite-nexemby"
        ],
        "type": "remote",
        "url": "https://testingcf.jsdelivr.net/gh/miozen/nexrules@main/rules/{tag}.srs",
        "format": "binary"
      }
    ],
    "default_http_client": "global-downloader",
    "auto_detect_interface": true,
    "final": "🗽 节点选择",
    "default_domain_resolver": {
      "server": "Ali-DNS"
    }
  },
  "experimental": {
    "cache_file": {
      "enabled": true,
      "store_dns": true
    }
  }
}
`

// ValidateRuleSetTag ensures a rule-set identifier is a single cache filename component.
func ValidateRuleSetTag(tag string) error {
	if tag == "" || tag == "." || tag == ".." || strings.TrimSpace(tag) != tag || strings.ContainsAny(tag, "/\\\x00\r\n\t") {
		return fmt.Errorf("invalid rule-set tag %q", tag)
	}
	return nil
}

// ValidateContent enforces template structural invariants without version-specific sing-box checks.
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

	route, ok := doc["route"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("模板缺少 route 对象")
	}
	if rawSets, ok := route["rule_set"].([]any); ok {
		for _, item := range rawSets {
			entry, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("invalid rule-set entry")
			}
			if entry["type"] != "remote" {
				continue
			}
			switch tags := entry["tag"].(type) {
			case string:
				if err := ValidateRuleSetTag(tags); err != nil {
					return nil, err
				}
			case []any:
				if len(tags) == 0 {
					return nil, fmt.Errorf("empty rule-set tags")
				}
				for _, value := range tags {
					tag, ok := value.(string)
					if !ok {
						return nil, fmt.Errorf("invalid rule-set tag")
					}
					if err := ValidateRuleSetTag(tag); err != nil {
						return nil, err
					}
				}
			default:
				return nil, fmt.Errorf("missing rule-set tag")
			}
		}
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

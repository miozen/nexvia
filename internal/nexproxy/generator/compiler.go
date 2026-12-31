package generator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/coremgr"
	"github.com/miozen/nexvia/internal/nexproxy/selector"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

// DNSConfig holds proxy internal DNS settings. When RawDNSJSON is set, it overrides the compiled sing-box `dns` block verbatim.
type DNSConfig struct {
	Mode              string `json:"mode"`                // dedicated | profile_reuse
	UsePaoPaoDomestic bool   `json:"use_paopao_domestic"` // point domestic DNS directly to local PaoPaoDNS
	PaoPaoEndpoint    string `json:"paopao_endpoint"`     // e.g. 127.0.0.1:5353
	DomesticDNS       string `json:"domestic_dns"`        // e.g. 223.5.5.5
	RemoteDNS         string `json:"remote_dns"`          // e.g. https://1.1.1.1/dns-query
	FakeIPEnabled     bool   `json:"fakeip_enabled"`
	Strategy          string `json:"strategy"`               // prefer_ipv4 | prefer_ipv6 | ipv4_only
	RawDNSJSON        string `json:"raw_dns_json,omitempty"` // optional raw sing-box `dns` JSON object managed inside Profile
}

func DefaultDNSConfig() DNSConfig {
	return DNSConfig{
		Mode:              "dedicated",
		UsePaoPaoDomestic: false,
		PaoPaoEndpoint:    "127.0.0.1:5353",
		DomesticDNS:       "223.5.5.5",
		RemoteDNS:         "https://1.1.1.1/dns-query",
		FakeIPEnabled:     false,
		Strategy:          "prefer_ipv4",
	}
}

// RuleSetRef describes a compiled rule_set entry referenced in sing-box route.rule_set.
type RuleSetRef struct {
	Tag            string `json:"tag"`
	Type           string `json:"type"`   // local | remote
	Format         string `json:"format"` // binary | source
	Path           string `json:"path,omitempty"`
	URL            string `json:"url,omitempty"`
	DownloadDetour string `json:"download_detour,omitempty"`
	Action         string `json:"action,omitempty"` // proxy | direct | reject
}

// CompileInput aggregates all decoupled NexProxy domains into a pure sing-box config compilation pass.
type CompileInput struct {
	Core         coremgr.CoreRuntimeSettings
	Nodes        []convert.NodeIR
	RegionGroups []selector.ResolvedGroup
	PolicyGroups []selector.ResolvedGroup
	DNS          DNSConfig
	RuleSets     []RuleSetRef
	DefaultFinal string
}

// CompileOutput holds the deterministic sing-box JSON config and summary metadata.
type CompileOutput struct {
	ConfigJSON       string   `json:"config_json"`
	SHA256           string   `json:"sha256"`
	NodeCount        int      `json:"node_count"`
	RegionGroupCount int      `json:"region_group_count"`
	PolicyGroupCount int      `json:"policy_group_count"`
	RuleSetCount     int      `json:"ruleset_count"`
	CheckedByCore    bool     `json:"checked_by_singbox"`
	CheckOutput      string   `json:"check_output,omitempty"`
	Warnings         []string `json:"warnings,omitempty"`
}

// Compile deterministically builds a complete sing-box JSON configuration (pure function, zero IO).
func Compile(in CompileInput) (CompileOutput, error) {
	var warnings []string
	finalTag := strings.TrimSpace(in.DefaultFinal)
	if finalTag == "" {
		finalTag = "Proxy"
	}

	// 1. Outbounds: policy groups -> region groups -> compiled node outbounds -> direct/block
	outbounds := make([]map[string]any, 0, len(in.PolicyGroups)+len(in.RegionGroups)+len(in.Nodes)+2)
	for _, g := range in.PolicyGroups {
		members := g.Members
		if len(members) == 0 {
			members = []string{"direct"}
			warnings = append(warnings, fmt.Sprintf("策略组 %s 当前无匹配节点，已临时兜底 direct", g.Tag))
		}
		ob := map[string]any{
			"type":      g.Type,
			"tag":       g.Tag,
			"outbounds": members,
		}
		if g.Type == "urltest" {
			ob["url"] = g.URL
			ob["interval"] = g.Interval
			ob["tolerance"] = g.Tolerance
		} else if g.Default != "" {
			ob["default"] = g.Default
		}
		outbounds = append(outbounds, ob)
	}
	for _, rg := range in.RegionGroups {
		if len(rg.Members) == 0 {
			continue
		}
		outbounds = append(outbounds, map[string]any{
			"type":      rg.Type,
			"tag":       rg.Tag,
			"outbounds": rg.Members,
			"url":       rg.URL,
			"interval":  rg.Interval,
			"tolerance": rg.Tolerance,
		})
	}
	for _, n := range in.Nodes {
		outbounds = append(outbounds, convert.ToSingBoxOutbound(n))
	}
	outbounds = append(outbounds, map[string]any{"type": "direct", "tag": "direct"})

	// 2. Inbounds: local mixed proxy (127.0.0.1:7890 for strict_proxy apps) + optional TUN
	inbounds := []map[string]any{
		{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      "127.0.0.1",
			"listen_port": 7890,
		},
	}
	if in.Core.TUNEnabled {
		addrs := []string{}
		if in.Core.TUNIPv4 {
			addrs = append(addrs, "172.19.0.1/30")
		}
		if in.Core.TUNIPv6 {
			addrs = append(addrs, "fdfe:dcba:9876::1/126")
		}
		if len(addrs) == 0 {
			addrs = append(addrs, "172.19.0.1/30")
		}
		iface := strings.TrimSpace(in.Core.TUNInterface)
		if iface == "" {
			iface = "tun0"
		}
		stack := strings.TrimSpace(in.Core.TUNStack)
		if stack == "" {
			stack = "mixed"
		}
		inbounds = append(inbounds, map[string]any{
			"type":           "tun",
			"tag":            "tun-in",
			"interface_name": iface,
			"address":        addrs,
			"auto_route":     true,
			"strict_route":   in.Core.StrictRoute,
			"stack":          stack,
		})
	}

	// 3. DNS block (uses raw sing-box `dns` JSON verbatim when provided; otherwise builds default block)
	dnsCfg := in.DNS
	var dnsBlock map[string]any
	if rawDNS := strings.TrimSpace(dnsCfg.RawDNSJSON); rawDNS != "" {
		if err := json.Unmarshal([]byte(rawDNS), &dnsBlock); err != nil || len(dnsBlock) == 0 {
			return CompileOutput{}, fmt.Errorf("invalid custom sing-box dns JSON: %w", err)
		}
	} else {
		if dnsCfg.DomesticDNS == "" {
			dnsCfg.DomesticDNS = "223.5.5.5"
		}
		if dnsCfg.RemoteDNS == "" {
			dnsCfg.RemoteDNS = "https://1.1.1.1/dns-query"
		}
		localServerAddr := dnsCfg.DomesticDNS
		if dnsCfg.UsePaoPaoDomestic && strings.TrimSpace(dnsCfg.PaoPaoEndpoint) != "" {
			localServerAddr = "udp://" + strings.TrimPrefix(strings.TrimSpace(dnsCfg.PaoPaoEndpoint), "udp://")
		}
		dnsServers := []map[string]any{
			{"tag": "dns-local", "address": localServerAddr, "detour": "direct"},
			{"tag": "dns-remote", "address": dnsCfg.RemoteDNS, "detour": finalTag},
		}
		dnsRules := []map[string]any{
			{"outbound": "any", "server": "dns-local"},
		}
		if dnsCfg.FakeIPEnabled {
			dnsServers = append(dnsServers, map[string]any{"tag": "dns-fakeip", "address": "fakeip"})
			dnsRules = append(dnsRules, map[string]any{"query_type": []string{"A", "AAAA"}, "server": "dns-fakeip"})
		}
		dnsBlock = map[string]any{
			"servers":  dnsServers,
			"rules":    dnsRules,
			"final":    "dns-remote",
			"strategy": dnsCfg.Strategy,
		}
		if dnsCfg.FakeIPEnabled {
			dnsBlock["fakeip"] = map[string]any{
				"enabled":     true,
				"inet4_range": "198.18.0.0/15",
				"inet6_range": "fc00::/18",
			}
		}
	}

	// 4. Route & RuleSets
	routeRules := []map[string]any{
		{"protocol": "dns", "action": "hijack-dns"},
		{"ip_is_private": true, "outbound": "direct"},
	}
	var ruleSetEntries []map[string]any
	for _, rs := range in.RuleSets {
		entry := map[string]any{
			"tag":    rs.Tag,
			"type":   rs.Type,
			"format": rs.Format,
		}
		if rs.Type == "local" {
			entry["path"] = rs.Path
		} else {
			entry["url"] = rs.URL
			if rs.DownloadDetour != "" {
				entry["download_detour"] = rs.DownloadDetour
			}
		}
		ruleSetEntries = append(ruleSetEntries, entry)
		targetOutbound := finalTag
		if rs.Action == "direct" {
			targetOutbound = "direct"
		} else if rs.Action == "reject" {
			routeRules = append(routeRules, map[string]any{"rule_set": rs.Tag, "action": "reject"})
			continue
		}
		routeRules = append(routeRules, map[string]any{"rule_set": rs.Tag, "outbound": targetOutbound})
	}
	routeBlock := map[string]any{
		"auto_detect_interface": true,
		"final":                 finalTag,
		"rules":                 routeRules,
	}
	if len(ruleSetEntries) > 0 {
		routeBlock["rule_set"] = ruleSetEntries
	}

	// 5. Assemble complete sing-box document
	doc := map[string]any{
		"log":       map[string]any{"level": "info", "timestamp": true},
		"dns":       dnsBlock,
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"route":     routeBlock,
	}
	if in.Core.ClashAPIEnabled && strings.TrimSpace(in.Core.ClashAPIListen) != "" {
		capi := map[string]any{
			"external_controller": in.Core.ClashAPIListen,
		}
		if strings.TrimSpace(in.Core.ClashAPISecret) != "" {
			capi["secret"] = in.Core.ClashAPISecret
		}
		doc["experimental"] = map[string]any{"clash_api": capi}
	}

	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return CompileOutput{}, fmt.Errorf("marshal sing-box config: %w", err)
	}
	raw = append(raw, '\n')
	sum := sha256.Sum256(raw)

	return CompileOutput{
		ConfigJSON:       string(raw),
		SHA256:           hex.EncodeToString(sum[:]),
		NodeCount:        len(in.Nodes),
		RegionGroupCount: len(in.RegionGroups),
		PolicyGroupCount: len(in.PolicyGroups),
		RuleSetCount:     len(in.RuleSets),
		Warnings:         warnings,
	}, nil
}

// ProfileStatus summarizes persisted active/last_good config files and timestamps.
type ProfileStatus struct {
	ActiveExists   bool   `json:"active_exists"`
	ActiveSHA256   string `json:"active_sha256,omitempty"`
	ActiveUpdated  string `json:"active_updated_at,omitempty"`
	RollbackExists bool   `json:"rollback_exists"`
	RollbackSHA256 string `json:"rollback_sha256,omitempty"`
	ActivePath     string `json:"active_path"`
}

// Manager owns atomic candidate -> sing-box check -> active swap & last_good rollback.
type Manager struct {
	ConfigDir string
	Store     *storage.DomainStore
	mu        sync.Mutex
}

func NewManager(configDir string, ds *storage.DomainStore) *Manager {
	return &Manager{ConfigDir: configDir, Store: ds}
}

func (m *Manager) activePath() string    { return filepath.Join(m.ConfigDir, "active.json") }
func (m *Manager) candidatePath() string { return filepath.Join(m.ConfigDir, "candidate.json") }
func (m *Manager) lastGoodPath() string  { return filepath.Join(m.ConfigDir, "last_good.json") }

func fileSHA256(p string) (string, string, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", "", false
	}
	sum := sha256.Sum256(b)
	var mtime string
	if info, serr := os.Stat(p); serr == nil {
		mtime = info.ModTime().UTC().Format(time.RFC3339)
	}
	return hex.EncodeToString(sum[:]), mtime, true
}

func (m *Manager) Status() ProfileStatus {
	actSHA, actTime, actOK := fileSHA256(m.activePath())
	rbSHA, _, rbOK := fileSHA256(m.lastGoodPath())
	return ProfileStatus{
		ActiveExists:   actOK,
		ActiveSHA256:   actSHA,
		ActiveUpdated:  actTime,
		RollbackExists: rbOK,
		RollbackSHA256: rbSHA,
		ActivePath:     m.activePath(),
	}
}

func (m *Manager) GetDNSConfig() DNSConfig {
	cfg := DefaultDNSConfig()
	if m.Store != nil {
		_, _ = m.Store.Load("proxy_dns", &cfg)
	}
	return cfg
}

func (m *Manager) SaveDNSConfig(cfg DNSConfig) (DNSConfig, error) {
	if cfg.Mode != "profile_reuse" {
		cfg.Mode = "dedicated"
	}
	if cfg.Strategy != "prefer_ipv6" && cfg.Strategy != "ipv4_only" {
		cfg.Strategy = "prefer_ipv4"
	}
	cfg.RawDNSJSON = strings.TrimSpace(cfg.RawDNSJSON)
	if cfg.RawDNSJSON != "" {
		var check map[string]any
		if err := json.Unmarshal([]byte(cfg.RawDNSJSON), &check); err != nil {
			return DNSConfig{}, fmt.Errorf("sing-box dns JSON 格式无效: %w", err)
		}
	}
	if err := m.Store.Save("proxy_dns", cfg); err != nil {
		return DNSConfig{}, err
	}
	return cfg, nil
}

// CompileAndCheck compiles the candidate sing-box JSON and runs `sing-box check` when binary is installed.
func (m *Manager) CompileAndCheck(ctx context.Context, in CompileInput, singBoxBin string) (CompileOutput, error) {
	out, err := Compile(in)
	if err != nil {
		return CompileOutput{}, err
	}
	if err := os.MkdirAll(m.ConfigDir, 0o750); err != nil {
		return out, err
	}
	if err := os.WriteFile(m.candidatePath(), []byte(out.ConfigJSON), 0o640); err != nil {
		return out, err
	}
	candBin := strings.TrimSpace(singBoxBin)
	if candBin == "" {
		candBin = "sing-box"
	}
	if p, err := exec.LookPath(candBin); err == nil {
		cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		rawOut, cerr := exec.CommandContext(cctx, p, "check", "-c", m.candidatePath()).CombinedOutput()
		out.CheckedByCore = true
		out.CheckOutput = strings.TrimSpace(string(rawOut))
		if cerr != nil {
			return out, fmt.Errorf("sing-box check failed: %v (%s)", cerr, out.CheckOutput)
		}
	}
	return out, nil
}

// ApplyAtomic compiles, checks, backs up active.json to last_good.json, and atomically swaps active.json.
func (m *Manager) ApplyAtomic(ctx context.Context, in CompileInput, singBoxBin string) (CompileOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	out, err := m.CompileAndCheck(ctx, in, singBoxBin)
	if err != nil {
		return out, err
	}
	if prev, err := os.ReadFile(m.activePath()); err == nil && len(prev) > 0 {
		_ = os.WriteFile(m.lastGoodPath(), prev, 0o640)
	}
	tmp := m.activePath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(out.ConfigJSON), 0o640); err != nil {
		return out, err
	}
	if err := os.Rename(tmp, m.activePath()); err != nil {
		return out, err
	}
	return out, nil
}

// Rollback atomically restores last_good.json into active.json.
func (m *Manager) Rollback() (ProfileStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	prev, err := os.ReadFile(m.lastGoodPath())
	if err != nil {
		return ProfileStatus{}, fmt.Errorf("没有可回退的上一份已生效配置 (%w)", err)
	}
	tmp := m.activePath() + ".tmp"
	if err := os.WriteFile(tmp, prev, 0o640); err != nil {
		return ProfileStatus{}, err
	}
	if err := os.Rename(tmp, m.activePath()); err != nil {
		return ProfileStatus{}, err
	}
	return m.Status(), nil
}

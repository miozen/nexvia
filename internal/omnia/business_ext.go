package omnia

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/omnia/convert"
	"github.com/miozen/nexvia/internal/store"
)

// handleSubscriptionDelete deletes a persisted subscription source (PRO-03).
func (d *Daemon) handleSubscriptionDelete(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	filtered := make([]SubscriptionRecord, 0, len(ex.Subscriptions))
	removed := false
	for _, s := range ex.Subscriptions {
		if s.ID == p.ID {
			removed = true
			continue
		}
		filtered = append(filtered, s)
	}
	if !removed {
		return nil, fmt.Errorf("subscription %q not found", p.ID)
	}
	ex.Subscriptions = filtered
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "subscriptions": ex.Subscriptions}, nil
}

// handleSubPolicyGet / Save manages PRO-03 global conversion policy (Omnia 78ad086).
func (d *Daemon) handleSubPolicyGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	ex := d.Store.LoadExtra()
	if ex.SubPolicy.MainPoolTag == "" {
		ex.SubPolicy.MainPoolTag = "proxy-select"
	}
	return ex.SubPolicy, nil
}

func (d *Daemon) handleSubPolicySave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var pol SubscriptionPolicy
	if err := json.Unmarshal(req.Payload, &pol); err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	ex.SubPolicy = pol
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	return ex.SubPolicy, nil
}

// handleNodeSave adds or updates a manual node in nodes.json (PRO-04).
func (d *Daemon) handleNodeSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var n convert.NodeIR
	if err := json.Unmarshal(req.Payload, &n); err != nil {
		return nil, err
	}
	if strings.TrimSpace(n.Name) == "" || strings.TrimSpace(n.Server) == "" || n.Port <= 0 {
		return nil, fmt.Errorf("node name, server, and port > 0 are required")
	}
	if n.Type == "" {
		n.Type = "vless"
	}
	if n.Source == "" {
		n.Source = "manual"
	}
	snap, err := d.Store.LoadNodes()
	if err != nil {
		return nil, err
	}
	updated := false
	for i := range snap.Nodes {
		if snap.Nodes[i].Name == n.Name {
			snap.Nodes[i] = n
			updated = true
			break
		}
	}
	if !updated {
		snap.Nodes = append(snap.Nodes, n)
	}
	if err := d.Store.SaveNodes("manual", snap.Nodes); err != nil {
		return nil, err
	}
	return map[string]any{"node": n, "count": len(snap.Nodes)}, nil
}

// handleNodeDelete deletes a node by name from nodes.json (PRO-04).
func (d *Daemon) handleNodeDelete(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	snap, err := d.Store.LoadNodes()
	if err != nil {
		return nil, err
	}
	out := make([]convert.NodeIR, 0, len(snap.Nodes))
	removed := false
	for _, n := range snap.Nodes {
		if n.Name == p.Name {
			removed = true
			continue
		}
		out = append(out, n)
	}
	if !removed {
		return nil, fmt.Errorf("node %q not found", p.Name)
	}
	if err := d.Store.SaveNodes(snap.Source, out); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "count": len(out)}, nil
}

// handleNodeProbe executes a real TCP connect latency check to a node endpoint (PRO-04).
func (d *Daemon) handleNodeProbe(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Server string `json:"server"`
		Port   int    `json:"port"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if p.Server == "" || p.Port <= 0 {
		return nil, fmt.Errorf("server and port are required")
	}
	addr := net.JoinHostPort(p.Server, fmt.Sprintf("%d", p.Port))
	start := time.Now()
	dialer := net.Dialer{Timeout: 2500 * time.Millisecond}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	ms := time.Since(start).Milliseconds()
	if err != nil {
		return map[string]any{"reachable": false, "latency_ms": ms, "error": err.Error()}, nil
	}
	_ = conn.Close()
	return map[string]any{"reachable": true, "latency_ms": ms}, nil
}

// handleConfigGenerate synthesizes a complete sing-box candidate JSON from persisted nodes,
// policy groups, internal DNS, dashboard Clash API, and dual-stack TUN handoff (PRO-06, O01).
func (d *Daemon) handleConfigGenerate(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	snap, _ := d.Store.LoadNodes()

	outbounds := []map[string]any{
		{"type": "direct", "tag": "direct"},
		{"type": "block", "tag": "block"},
	}
	nodeTags := make([]string, 0, len(snap.Nodes))
	for _, n := range snap.Nodes {
		nodeTags = append(nodeTags, n.Name)
		ob := map[string]any{
			"type":        n.Type,
			"tag":         n.Name,
			"server":      n.Server,
			"server_port": n.Port,
		}
		// AUD-P1-005: Preserve full NodeIR protocol parameters (uuid/password/method/flow/tls/transport)
		for k, v := range n.Params {
			if v == "" {
				continue
			}
			switch k {
			case "uuid", "password", "method", "flow", "packet_encoding":
				ob[k] = v
			case "sni":
				tlsMap, _ := ob["tls"].(map[string]any)
				if tlsMap == nil {
					tlsMap = map[string]any{"enabled": true}
				}
				tlsMap["server_name"] = v
				ob["tls"] = tlsMap
			case "ws_path":
				ob["transport"] = map[string]any{"type": "ws", "path": v}
			}
		}
		outbounds = append(outbounds, ob)
	}
	// AUD-P1-005: Dynamic region groups from SubPolicy.RegionKeywords
	for regionTag, kw := range ex.SubPolicy.RegionKeywords {
		if regionTag == "" || kw == "" {
			continue
		}
		var matched []string
		for _, t := range nodeTags {
			if strings.Contains(strings.ToLower(t), strings.ToLower(kw)) {
				matched = append(matched, t)
			}
		}
		if len(matched) > 0 {
			outbounds = append(outbounds, map[string]any{
				"type":      "urltest",
				"tag":       regionTag,
				"outbounds": matched,
				"url":       "https://www.gstatic.com/generate_204",
				"interval":  "5m",
			})
		}
	}
	for _, g := range ex.PolicyGroups {
		obs := g.Outbounds
		if len(obs) == 0 {
			obs = append([]string{}, nodeTags...)
			obs = append(obs, "direct")
		}
		entry := map[string]any{
			"type":      g.Type,
			"tag":       g.Tag,
			"outbounds": obs,
		}
		if g.Type == "urltest" && g.TestURL != "" {
			entry["url"] = g.TestURL
			if g.Interval != "" {
				entry["interval"] = g.Interval
			}
		}
		outbounds = append(outbounds, entry)
	}

	tunIface := "tun0"
	_ = st.LastHandoff
	dnsDomestic := ex.ProxyDNS.DomesticDNS
	if dnsDomestic == "" {
		dnsDomestic = "127.0.0.1:5353"
	}
	dnsProxy := ex.ProxyDNS.ProxyDNS
	if dnsProxy == "" {
		dnsProxy = "https://1.1.1.1/dns-query"
	}

	dnsServers := []map[string]any{
		{"tag": "base_dns", "address": dnsDomestic, "detour": "direct"},
		{"tag": "proxy_dns", "address": dnsProxy, "detour": "proxy-select"},
	}
	// AUD-P1-004 / AUD-P1-005: Include per-subscription dedicated DNS servers (Omnia 78ad086)
	for _, sub := range ex.Subscriptions {
		if sub.DedicatedDNSMode == "dedicated" && sub.DedicatedDNSAddr != "" {
			dnsServers = append(dnsServers, map[string]any{
				"tag":     "sub_dns_" + sub.ID,
				"address": sub.DedicatedDNSAddr,
				"detour":  "direct",
			})
		}
	}
	mainPool := ex.SubPolicy.MainPoolTag
	if mainPool == "" {
		mainPool = "proxy-select"
	}

	candidate := map[string]any{
		"log": map[string]any{"level": "info", "timestamp": true},
		"dns": map[string]any{
			"servers": dnsServers,
			"final":   "proxy_dns",
		},
		"inbounds": []map[string]any{
			{
				"type":           "tun",
				"tag":            "tun-in",
				"interface_name": tunIface,
				"address":        []string{"172.19.0.1/30", "fdfe:dcba:9876::1/126"},
				"auto_route":     false,
				"sniff":          ex.ProxyDNS.SniffEnabled,
			},
		},
		"outbounds": outbounds,
		"route": map[string]any{
			"final":                   mainPool,
			"default_domain_resolver": ex.ProxyDNS.DefaultDomainResolver,
		},
	}

	if ex.Dashboard.Enabled {
		listen := ex.Dashboard.Listen
		if listen == "" {
			listen = "127.0.0.1"
		}
		port := ex.Dashboard.ListenPort
		if port <= 0 {
			port = 9090
		}
		candidate["experimental"] = map[string]any{
			"clash_api": map[string]any{
				"external_controller": fmt.Sprintf("%s:%d", listen, port),
				"secret":              ex.Dashboard.Secret,
			},
		}
	}

	raw, err := json.MarshalIndent(candidate, "", "  ")
	if err != nil {
		return nil, err
	}
	candPath := filepath.Join(d.Store.DataDir, "profiles", "candidate.json")
	if err := store.AtomicWriteFile(candPath, raw, 0o600); err != nil {
		return nil, err
	}
	// AUD-P1-005: Also stage unified candidate at DataDir/candidate.json
	_ = store.AtomicWriteFile(filepath.Join(d.Store.DataDir, "candidate.json"), raw, 0o600)
	return map[string]any{
		"generated":       true,
		"candidate_file":  "candidate.json",
		"node_count":      len(snap.Nodes),
		"group_count":     len(ex.PolicyGroups),
		"candidate_bytes": len(raw),
		"candidate":       string(raw),
	}, nil
}

// handleConfigRollback atomically restores the unified active_profile.prev.json -> active_profile.json (AUD-P1-005).
func (d *Daemon) handleConfigRollback(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	if d.GenMgr != nil && d.GenMgr.Status().ActiveExists {
		return d.GenMgr.Rollback(ctx, d.runtimeRestartHook())
	}
	prevPath := filepath.Join(d.Store.DataDir, "active_profile.prev.json")
	activePath := filepath.Join(d.Store.DataDir, "active_profile.json")
	b, err := os.ReadFile(prevPath)
	if err != nil {
		return nil, fmt.Errorf("no previous active_profile.prev.json snapshot to rollback: %w", err)
	}
	if err := store.AtomicWriteFile(activePath, b, 0o600); err != nil {
		return nil, err
	}
	return map[string]any{"rolled_back": true, "active_profile": activePath, "size_bytes": len(b)}, nil
}

// handleDashboardGet / Save manages PRO-02 / PRO-10 Clash API settings with secret masking.
func (d *Daemon) handleDashboardGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	cfg := d.Store.LoadExtra().Dashboard
	if cfg.Listen == "" {
		cfg.Listen = "127.0.0.1"
	}
	if cfg.ListenPort <= 0 {
		cfg.ListenPort = 9090
	}
	if cfg.UI == "" {
		cfg.UI = "metacubexd"
	}
	if cfg.Secret != "" {
		cfg.Secret = "***CONFIGURED***"
	}
	return cfg, nil
}

func (d *Daemon) handleDashboardSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cfg DashboardConfig
	if err := json.Unmarshal(req.Payload, &cfg); err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	if cfg.Secret == "***CONFIGURED***" || cfg.Secret == "" {
		cfg.Secret = ex.Dashboard.Secret
	}
	ex.Dashboard = cfg
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	masked := cfg
	if masked.Secret != "" {
		masked.Secret = "***CONFIGURED***"
	}
	return masked, nil
}

// handleRuleSetPolicyGet / Save manages PRO-07 ruleset sync policy (ruleset-policy.json).
func (d *Daemon) handleRuleSetPolicyGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	pol := d.Store.LoadExtra().RuleSetPolicy
	if pol.Mode == "" {
		pol.Mode = "remote"
	}
	if pol.FetchStrategy == "" {
		pol.FetchStrategy = "direct_wan"
	}
	return pol, nil
}

func (d *Daemon) handleRuleSetPolicySave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var pol RuleSetPolicy
	if err := json.Unmarshal(req.Payload, &pol); err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	ex.RuleSetPolicy = pol
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	return ex.RuleSetPolicy, nil
}

// handleConnectivityProbe probes real target endpoints (aligned with Omnia 15f969f YouTube fix).
func (d *Daemon) handleConnectivityProbe(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	targets := []struct {
		Name string
		Addr string
	}{
		{"Cloudflare DNS", "1.1.1.1:443"},
		{"Google", "www.google.com:443"},
		{"YouTube", "www.youtube.com:443"},
		{"GitHub", "github.com:443"},
	}
	results := make([]map[string]any, 0, len(targets))
	for _, tgt := range targets {
		start := time.Now()
		dialer := net.Dialer{Timeout: 2 * time.Second}
		conn, err := dialer.DialContext(ctx, "tcp", tgt.Addr)
		ms := time.Since(start).Milliseconds()
		if err != nil {
			results = append(results, map[string]any{"name": tgt.Name, "target": tgt.Addr, "ok": false, "latency_ms": ms, "error": err.Error()})
		} else {
			_ = conn.Close()
			results = append(results, map[string]any{"name": tgt.Name, "target": tgt.Addr, "ok": true, "latency_ms": ms})
		}
	}
	return map[string]any{"probed_at_utc": time.Now().UTC().Format(time.RFC3339), "results": results}, nil
}

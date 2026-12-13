package omnia

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/ipc"
)

// TestOM5FullLifecycleIntegration exercises the complete Nexvia <-> Omnia
// Contract v1.0.0 lifecycle end-to-end (OM-1..OM-5) with zero OpenWrt deps.
func TestOM5FullLifecycleIntegration(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "omnia.sock")
	dataDir := filepath.Join(dir, "var-omnia")

	d := NewDaemon(sock, dataDir, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Server().ListenAndServe(ctx)
	time.Sleep(50 * time.Millisecond)

	// 1. Dual-channel sing-box selection: stable (recommended) ISO snapshot -> beta online
	for _, cand := range []SingBoxCandidate{
		{Version: "1.14.9", Channel: contract.ChannelStable, Source: contract.SourceISOSnapshot, SHA256: strings.Repeat("1", 64), SnapshotDateUTC: "2026-12-13"},
		{Version: "1.15.0-beta.1", Channel: contract.ChannelBeta, Source: contract.SourceOnlineOfficial, SHA256: strings.Repeat("2", 64)},
	} {
		b, _ := json.Marshal(cand)
		r, err := ipc.Call(sock, ipc.Request{Action: "select_singbox", Payload: b}, 2*time.Second)
		if err != nil || !r.OK {
			t.Fatalf("select_singbox %s failed: %+v err=%v", cand.Version, r, err)
		}
	}

	// 2. Plan A handoff + dual-stack zero-NAT66
	handoff, _ := json.Marshal(map[string]any{
		"handoff": contract.TrafficHandoffSpec{
			NetnsName: contract.DefaultProxyNetns, InVethHost: "px_nex_in", InVethPeer: "px_in_p",
			OutVethHost: "px_nex_out", OutVethPeer: "px_out_p",
			FWMark: contract.DefaultProxyFWMark, RouteTable: contract.DefaultProxyRouteTable, PreserveSrcIP: true,
		},
		"dualstack": contract.DualStackSpec{EnableIPv4: true, EnableIPv6: true, ZeroNAT66: true, IPv6Prefix: "2001:db8:5600:ff::/64", IPv4Transit: "10.20.98.2/30"},
		"dns":       contract.DNSServiceDirectory{BaseDNSEndpoint: "127.0.0.1:5335"},
	})
	if r, err := ipc.Call(sock, ipc.Request{Action: "apply_handoff", Payload: handoff}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("apply_handoff failed: %+v err=%v", r, err)
	}

	// 3. Multi-protocol subscription conversion + independent nodes.json persistence
	ssCred := base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:pw1"))
	rawSub := base64.StdEncoding.EncodeToString([]byte(
		"ss://" + ssCred + "@hk1.example.test:8388#HK-1\n" +
			"trojan://pw2@jp1.example.test:443?sni=jp1.example.test#JP-1\n" +
			"hysteria2://pw3@sg1.example.test:8443?sni=sg1.example.test#SG-1\n",
	))
	subPayload, _ := json.Marshal(map[string]any{
		"source":    "om5-sub",
		"raw":       rawSub,
		"operators": map[string]any{"deduplicate": true, "auto_tag_region": true, "sort_by_name": true},
	})
	if r, err := ipc.Call(sock, ipc.Request{Action: "convert_subscription", Payload: subPayload}, 2*time.Second); err != nil || !r.OK || !strings.Contains(string(r.Data), `"node_count":3`) {
		t.Fatalf("convert_subscription failed: %+v err=%v", r, err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "nodes.json")); err != nil {
		t.Fatalf("expected independent nodes.json in %s: %v", dataDir, err)
	}

	// 4. Profile save + activate + RuleSet good/corrupt last-good preservation
	ps, _ := json.Marshal(map[string]any{"id": "om5", "name": "OM5 Prod", "raw_config": json.RawMessage(`{"route":{"rules":[{"x_rule":"r-om5","outbound":"direct"}]}}`)})
	if r, err := ipc.Call(sock, ipc.Request{Action: "profile_save", Payload: ps}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("profile_save failed: %+v err=%v", r, err)
	}
	if r, err := ipc.Call(sock, ipc.Request{Action: "profile_activate", Payload: []byte(`{"id":"om5"}`)}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("profile_activate failed: %+v err=%v", r, err)
	}
	rsGood, _ := json.Marshal(map[string]any{"tag": "geoip-cn", "format": "source", "payload": `{"version":2,"rules":[{"ip_cidr":["114.114.114.114/32"]}]}`})
	if r, err := ipc.Call(sock, ipc.Request{Action: "ruleset_sync", Payload: rsGood}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("ruleset_sync good failed: %+v err=%v", r, err)
	}
	rsBad, _ := json.Marshal(map[string]any{"tag": "geoip-cn", "format": "source", "payload": `{bad`})
	if r, err := ipc.Call(sock, ipc.Request{Action: "ruleset_sync", Payload: rsBad}, 2*time.Second); err != nil || r.OK {
		t.Fatalf("expected corrupt ruleset_sync to be rejected, got %+v err=%v", r, err)
	}

	// 5. D56/D79 diagnostics + redacted notification + D75 independent backup
	if r, err := ipc.Call(sock, ipc.Request{Action: "diagnostics", Payload: []byte(`{"base_wan_reachable":true,"omnia_process_up":true,"proxy_node_reachable":false}`)}, 2*time.Second); err != nil || !r.OK || !strings.Contains(string(r.Data), "TUN_HEALTHY_NODES_DEAD") {
		t.Fatalf("diagnostics failed: %+v err=%v", r, err)
	}
	if r, err := ipc.Call(sock, ipc.Request{Action: "notify_test", Payload: []byte(`{"key":"om5-alert","severity":"warn","message":"token=mysecret999"}`)}, 2*time.Second); err != nil || !r.OK || strings.Contains(string(r.Data), "mysecret999") {
		t.Fatalf("notify_test failed: %+v err=%v", r, err)
	}
	if r, err := ipc.Call(sock, ipc.Request{Action: "backup_data", Target: "om5-d75.json"}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("backup_data failed: %+v err=%v", r, err)
	}
}

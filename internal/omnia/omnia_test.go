package omnia

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/ipc"
)

func TestOmniaDaemonContractSingBoxChannelsAndBackup(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "omnia.sock")
	dataDir := filepath.Join(dir, "var-omnia")

	d := NewDaemon(sock, dataDir, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Server().ListenAndServe(ctx)
	time.Sleep(50 * time.Millisecond)

	// 1. Select sing-box stable (recommended) from ISO snapshot
	candBytes, _ := json.Marshal(SingBoxCandidate{
		Version:         "1.14.9",
		Channel:         contract.ChannelStable,
		Source:          contract.SourceISOSnapshot,
		SHA256:          strings.Repeat("a", 64),
		SnapshotDateUTC: "2026-12-13",
	})
	rSel, err := ipc.Call(sock, ipc.Request{Action: "select_singbox", Payload: candBytes}, 2*time.Second)
	if err != nil || !rSel.OK {
		t.Fatalf("select_singbox failed: %+v err=%v", rSel, err)
	}

	// 2. Apply Plan A handoff + DualStack zero-NAT66
	handoffPayload, _ := json.Marshal(map[string]any{
		"handoff": contract.TrafficHandoffSpec{
			NetnsName:     contract.DefaultProxyNetns,
			InVethHost:    "px_nex_in",
			InVethPeer:    "px_in_p",
			OutVethHost:   "px_nex_out",
			OutVethPeer:   "px_out_p",
			FWMark:        contract.DefaultProxyFWMark,
			RouteTable:    contract.DefaultProxyRouteTable,
			PreserveSrcIP: true,
		},
		"dualstack": contract.DualStackSpec{
			EnableIPv4:  true,
			EnableIPv6:  true,
			ZeroNAT66:   true,
			IPv6Prefix:  "2001:db8:5600:ff::/64",
			IPv4Transit: "10.20.98.2/30",
		},
		"dns": contract.DNSServiceDirectory{BaseDNSEndpoint: "127.0.0.1:5335"},
	})
	rHan, err := ipc.Call(sock, ipc.Request{Action: "apply_handoff", Payload: handoffPayload}, 2*time.Second)
	if err != nil || !rHan.OK {
		t.Fatalf("apply_handoff failed: %+v err=%v", rHan, err)
	}

	// 3. Health report confirms contract v1.0.0 & dual-stack TUN ready
	rHealth, err := ipc.Call(sock, ipc.Request{Action: "health"}, 2*time.Second)
	if err != nil || !rHealth.OK {
		t.Fatalf("health failed: %+v err=%v", rHealth, err)
	}
	var hr contract.HealthReport
	_ = json.Unmarshal(rHealth.Data, &hr)
	if !hr.Installed || !hr.TUNIPv4Ready || !hr.TUNIPv6Ready || hr.Meta.SingBoxChannel != contract.ChannelStable {
		t.Fatalf("unexpected health report: %+v", hr)
	}

	// 4. Profile render preserves x_rule and injects route.default_domain_resolver
	sampleProfile := []byte(`{"route":{"rules":[{"x_rule":"keep_me","outbound":"proxy"}]}}`)
	rVal, err := ipc.Call(sock, ipc.Request{Action: "validate_profile", Payload: sampleProfile}, 2*time.Second)
	if err != nil || !rVal.OK || !strings.Contains(string(rVal.Data), `"x_rule_preserved_cnt":1`) {
		t.Fatalf("validate_profile failed: %+v err=%v", rVal, err)
	}

	// 5. OM-2: convert_subscription + list_nodes persistence
	subReq, _ := json.Marshal(map[string]any{
		"source": "sub-demo",
		"raw":    "trojan://pass1@hk1.example.test:443?sni=hk1.example.test#HK-Node-1\nvless://11111111-2222-3333-4444-555555555555@jp1.example.test:443?security=tls&sni=jp1.example.test#JP-Node-2",
		"operators": map[string]any{
			"deduplicate":     true,
			"auto_tag_region": true,
			"sort_by_name":    true,
		},
	})
	rConv, err := ipc.Call(sock, ipc.Request{Action: "convert_subscription", Payload: subReq}, 2*time.Second)
	if err != nil || !rConv.OK || !strings.Contains(string(rConv.Data), `"node_count":2`) {
		t.Fatalf("convert_subscription failed: %+v err=%v", rConv, err)
	}
	rList, err := ipc.Call(sock, ipc.Request{Action: "list_nodes"}, 2*time.Second)
	if err != nil || !rList.OK || !strings.Contains(string(rList.Data), `"HK-Node-1"`) {
		t.Fatalf("list_nodes failed: %+v err=%v", rList, err)
	}

	// 6. OM-3: profile_save, profile_activate, ruleset_sync, diagnostics, notify_test
	pSave, _ := json.Marshal(map[string]any{
		"id":         "main",
		"name":       "Main Profile",
		"raw_config": json.RawMessage(`{"route":{"rules":[{"x_rule":"r1","outbound":"direct"}]}}`),
	})
	if r, err := ipc.Call(sock, ipc.Request{Action: "profile_save", Payload: pSave}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("profile_save failed: %+v err=%v", r, err)
	}
	if r, err := ipc.Call(sock, ipc.Request{Action: "profile_activate", Payload: []byte(`{"id":"main"}`)}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("profile_activate failed: %+v err=%v", r, err)
	}
	rsReq, _ := json.Marshal(map[string]any{"tag": "geosite-cn", "format": "source", "payload": `{"version":2,"rules":[{"domain_suffix":[".cn"]}]}`})
	if r, err := ipc.Call(sock, ipc.Request{Action: "ruleset_sync", Payload: rsReq}, 2*time.Second); err != nil || !r.OK {
		t.Fatalf("ruleset_sync failed: %+v err=%v", r, err)
	}
	if r, err := ipc.Call(sock, ipc.Request{Action: "diagnostics", Payload: []byte(`{"base_wan_reachable":true,"omnia_process_up":true,"proxy_node_reachable":false}`)}, 2*time.Second); err != nil || !r.OK || !strings.Contains(string(r.Data), "TUN_HEALTHY_NODES_DEAD") {
		t.Fatalf("diagnostics failed: %+v err=%v", r, err)
	}
	if r, err := ipc.Call(sock, ipc.Request{Action: "notify_test", Payload: []byte(`{"key":"k1","severity":"warn","message":"fail password=abc123"}`)}, 2*time.Second); err != nil || !r.OK || strings.Contains(string(r.Data), "abc123") {
		t.Fatalf("notify_test failed: %+v err=%v", r, err)
	}

	// 7. D75 independent backup
	rBk, err := ipc.Call(sock, ipc.Request{Action: "backup_data", Target: "bk1.json"}, 2*time.Second)
	if err != nil || !rBk.OK {
		t.Fatalf("backup_data failed: %+v err=%v", rBk, err)
	}
}

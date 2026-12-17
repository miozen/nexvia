package omnia

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/omnia/convert"
	omniart "github.com/miozen/nexvia/internal/omnia/runtime"
)

func TestAUDP1005UnifiedCandidateActivateRollbackAndProtocolFields(t *testing.T) {
	tmp := t.TempDir()
	d := &Daemon{
		Store:    &DataStore{DataDir: tmp},
		Profiles: &omniart.ProfileManager{DataDir: filepath.Join(tmp, "profiles")},
		RuleSets: &omniart.RuleSetManager{DataDir: filepath.Join(tmp, "rulesets")},
	}
	ctx := context.Background()

	// Seed node with real protocol params (uuid, flow, sni) + dedicated sub DNS + region keywords
	if err := d.Store.SaveNodes("sub1", []convert.NodeIR{
		{
			Name:   "HK-Edge-01",
			Type:   "vless",
			Server: "hk.example.test",
			Port:   443,
			Params: map[string]string{"uuid": "11111111-2222-3333-4444-555555555555", "flow": "xtls-rprx-vision", "sni": "cdn.example.test"},
			Source: "sub1",
		},
	}); err != nil {
		t.Fatal(err)
	}
	ex := d.Store.LoadExtra()
	ex.Subscriptions = []SubscriptionRecord{{ID: "s1", Name: "sub1", URL: "https://example.test/sub", DedicatedDNSMode: "dedicated", DedicatedDNSAddr: "223.5.5.5"}}
	ex.SubPolicy = SubscriptionPolicy{MainPoolTag: "proxy-select", RegionKeywords: map[string]string{"region-hk": "hk"}}
	if err := d.Store.SaveExtra(ex); err != nil {
		t.Fatal(err)
	}

	// 1. Generate candidate: MUST preserve uuid/flow/sni, dedicated DNS, and region-hk group
	genAny, err := d.handleConfigGenerate(ctx, ipc.PeerCred{}, ipc.Request{})
	if err != nil {
		t.Fatalf("handleConfigGenerate failed: %v", err)
	}
	gen := genAny.(map[string]any)
	candStr := gen["candidate"].(string)
	for _, want := range []string{"11111111-2222-3333-4444-555555555555", "xtls-rprx-vision", "cdn.example.test", "sub_dns_s1", "region-hk"} {
		if !strings.Contains(candStr, want) {
			t.Fatalf("AUD-P1-005: generated candidate missing %q:\n%s", want, candStr)
		}
	}

	// 2. Save & activate v1 -> writes active_profile.json; activate v2 -> backs up v1 to active_profile.prev.json; rollback -> restores v1!
	saveP := func(id, tag string) {
		pRaw, _ := json.Marshal(map[string]any{"id": id, "name": id, "raw_config": json.RawMessage(`{"outbounds":[{"type":"direct","tag":"` + tag + `"}]}`)})
		if _, err := d.handleProfileSave(ctx, ipc.PeerCred{}, ipc.Request{Payload: pRaw}); err != nil {
			t.Fatalf("save profile %s failed: %v", id, err)
		}
		aRaw, _ := json.Marshal(map[string]any{"id": id})
		if _, err := d.handleProfileActivate(ctx, ipc.PeerCred{}, ipc.Request{Payload: aRaw}); err != nil {
			t.Fatalf("activate profile %s failed: %v", id, err)
		}
	}
	saveP("p1", "direct-v1")
	saveP("p2", "direct-v2")

	cur2, _ := os.ReadFile(filepath.Join(tmp, "active_profile.json"))
	if !strings.Contains(string(cur2), "direct-v2") {
		t.Fatalf("expected active_profile.json to contain direct-v2, got %s", string(cur2))
	}
	if _, err := d.handleConfigRollback(ctx, ipc.PeerCred{}, ipc.Request{}); err != nil {
		t.Fatalf("handleConfigRollback failed: %v", err)
	}
	curRb, _ := os.ReadFile(filepath.Join(tmp, "active_profile.json"))
	if !strings.Contains(string(curRb), "direct-v1") {
		t.Fatalf("expected rollback to restore direct-v1 in unified active_profile.json, got %s", string(curRb))
	}
}

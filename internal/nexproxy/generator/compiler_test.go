package generator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/coremgr"
	npprof "github.com/miozen/nexvia/internal/nexproxy/profile"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
	"github.com/miozen/nexvia/internal/nexproxy/subscription"
)

func TestWordBoundaryAndRateFilterAndDNSOutAndDedicatedDNS(t *testing.T) {
	if tagContainsKeyword("FOCUS-01", "US") {
		t.Fatalf("word boundary failed: FOCUS-01 must not match US")
	}
	if !tagContainsKeyword("US-LosAngeles", "US") || !tagContainsKeyword("香港 01", "香港") {
		t.Fatalf("expected valid matches for US and 香港")
	}

	dir := t.TempDir()
	checker := filepath.Join(dir, "sing-box-check-fixture")
	if err := os.WriteFile(checker, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	cacheDir := filepath.Join(dir, "rulesets")
	_ = os.MkdirAll(cacheDir, 0o750)
	_ = os.WriteFile(filepath.Join(cacheDir, "geosite-cn.srs"), []byte("srs-binary-data"), 0o644)

	mgr := NewManager(dir, storage.NewDomainStore(dir))

	nodes := []convert.NodeIR{
		{ID: "1", Source: "s1", Name: "香港 01", Type: "vless", Server: "hk1.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
		{ID: "2", Source: "s1", Name: "香港 2x 高倍率", Type: "vless", Server: "hk2.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
		{ID: "3", Source: "s1", Name: "剩余流量: 99GB", Type: "vless", Server: "info.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
		{ID: "4", Source: "s1", Name: "Brazil 01", Type: "vless", Server: "br.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
	}

	matrix := DefaultRegionMatrixPolicy()
	matrix.RateFilter.MatchedHighRateAction = "raw" // keep high-rate node, exclude from urltest & dns-out
	matrix.DNSURLTest.Enabled = true
	matrix.ManualSelector.Keywords = []string{"Brazil"}

	in := TemplateCompileInput{
		ProfileJSON:      npprof.DefaultMainProfileJSON,
		Nodes:            nodes,
		EnabledSourceIDs: map[string]bool{"s1": true},
		SourceOrder:      []string{"s1"},
		SourceNames:      map[string]string{"s1": "SubA"},
		SourceRegions:    map[string][]string{"s1": {"HK", "US"}},
		SourceDNS: map[string]*subscription.SourceDNSConfig{
			"s1": {Mode: "dedicated", Tag: "suba-dns", Type: "https", Server: "doh.suba.example", DomainResolver: "Ali-DNS"},
		},
		Matrix:          matrix,
		Panel:           coremgr.DefaultPanelSettings(),
		RuleSetMode:     "auto",
		RuleSetCacheDir: cacheDir,
	}

	out1, st1, err := mgr.OneClickApply(context.Background(), in, checker, nil)
	if err != nil {
		t.Fatalf("OneClickApply v1 failed: %v", err)
	}
	if out1.NodeCount != 3 || out1.SkippedBanned != 1 || out1.SkippedHighRate != 0 {
		t.Fatalf("unexpected counts for raw high-rate mode: %+v", out1)
	}
	if out1.DNSGroupNodes != 1 || out1.DedicatedDNSCnt != 1 || out1.AssignedDNSNodes != 3 {
		t.Fatalf("expected dns-out=1, dedicatedDNS=1, assignedNodes=3, got %+v", out1)
	}
	if out1.RuleSetLocalized != 0 || out1.RuleSetMissing < 20 {
		t.Fatalf("expected complete array preserved remotely + >=20 missing rulesets, got %+v", out1)
	}
	if !strings.Contains(out1.ConfigJSON, `"tag": "📡 dns-out"`) || !strings.Contains(out1.ConfigJSON, `"detour": "📡 dns-out"`) {
		t.Fatalf("expected dns-out group and dns server detour takeover")
	}
	if !strings.Contains(out1.ConfigJSON, `"domain_resolver": "suba-dns"`) || !strings.Contains(out1.ConfigJSON, `"tag": "suba-dns"`) {
		t.Fatalf("expected dedicated source DNS server and node domain_resolver binding")
	}
	if !strings.Contains(out1.ConfigJSON, `"tag": "🍭 手动选择"`) {
		t.Fatalf("expected manual selector group")
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(out1.ConfigJSON), &parsed); err != nil {
		t.Fatalf("invalid compiled JSON: %v", err)
	}

	// Simulate restart failure -> must auto-rollback to v1 active.json
	in2 := in
	in2.ProfileJSON = strings.Replace(npprof.DefaultMainProfileJSON, `"level": "info"`, `"level": "debug"`, 1)
	if _, err := mgr.GenerateCandidate(in2); err != nil {
		t.Fatal(err)
	}
	failFirst := true
	_, applyErr := mgr.ApplyCandidate(context.Background(), checker, func(ctx context.Context, activePath string) error {
		if failFirst {
			failFirst = false
			return fmt.Errorf("simulated sing-box boot failure")
		}
		return nil
	})
	if applyErr == nil {
		t.Fatalf("expected simulated restart failure")
	}
	if stAfter := mgr.Status(); stAfter.ActiveSHA256 != st1.ActiveSHA256 || stAfter.LastApplyResult != "rolled_back" {
		t.Fatalf("expected auto-rollback to v1 SHA %s, got %+v", st1.ActiveSHA256, stAfter)
	}
}

func TestEnabledSourceFilterAndUniqueRegionGroup(t *testing.T) {
	nodes := []convert.NodeIR{
		{Name: "HK manual", Source: "manual", Type: "shadowsocks", Server: "192.0.2.1", Port: 443, Params: map[string]string{"method": "aes-128-gcm", "password": "fixture"}},
		{Name: "HK A", Source: "a", Type: "shadowsocks", Server: "192.0.2.2", Port: 443, Params: map[string]string{"method": "aes-128-gcm", "password": "fixture"}},
		{Name: "HK B", Source: "b", Type: "shadowsocks", Server: "192.0.2.3", Port: 443, Params: map[string]string{"method": "aes-128-gcm", "password": "fixture"}},
	}
	input := TemplateCompileInput{Nodes: nodes, EnabledSourceIDs: map[string]bool{}, SourceNames: map[string]string{"a": "same", "b": "same"}, SourceOrder: []string{"a", "b"}}
	out, err := CompileTemplate(input)
	if err != nil || out.NodeCount != 1 || out.SkippedInactive != 2 {
		t.Fatalf("all disabled: %+v %v", out, err)
	}
	input.EnabledSourceIDs = map[string]bool{"a": true, "b": true}
	out, err = CompileTemplate(input)
	if err != nil || out.NodeCount != 3 || out.RegionGroupCount != 3 {
		t.Fatalf("duplicate source labels: %+v %v", out, err)
	}
}

func TestFirstApplyFailureRemovesActiveAndRejectsMissingCore(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir, storage.NewDomainStore(dir))
	if _, err := m.GenerateCandidate(TemplateCompileInput{}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ApplyCandidate(context.Background(), filepath.Join(dir, "missing"), nil); err == nil {
		t.Fatal("accepted JSON-only apply")
	}
	checker := filepath.Join(dir, "checker")
	if err := os.WriteFile(checker, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	status, err := m.ApplyCandidate(context.Background(), checker, func(context.Context, string) error { return fmt.Errorf("fixture service startup failure") })
	if err == nil || status.ActiveExists || status.RollbackExists {
		t.Fatalf("first apply retained invalid active: %+v %v", status, err)
	}
}

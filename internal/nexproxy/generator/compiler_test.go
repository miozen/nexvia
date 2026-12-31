package generator

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/coremgr"
	"github.com/miozen/nexvia/internal/nexproxy/selector"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestCompileAndAtomicApplyRollback(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir, storage.NewDomainStore(dir))

	nodes := []convert.NodeIR{
		{ID: "1", Name: "🇭🇰 香港 01", Type: "vless", Server: "hk.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
	}
	selMgr := selector.NewManager(storage.NewDomainStore(dir))
	rgs, pgs, _ := selMgr.ResolveAll(nodes)

	dnsCfg := DefaultDNSConfig()
	dnsCfg.UsePaoPaoDomestic = true
	dnsCfg.PaoPaoEndpoint = "127.0.0.1:5353"

	in1 := CompileInput{
		Core:         coremgr.DefaultCoreRuntimeSettings(),
		Nodes:        nodes,
		RegionGroups: rgs,
		PolicyGroups: pgs,
		DNS:          dnsCfg,
		RuleSets:     []RuleSetRef{{Tag: "geosite-cn", Type: "local", Format: "binary", Path: "/var/lib/nexvia/apps/nexproxy/rulesets/geosite-cn.srs", Action: "direct"}},
	}

	out1, err := mgr.ApplyAtomic(context.Background(), in1, "nonexistent-sing-box-bin")
	if err != nil {
		t.Fatalf("ApplyAtomic v1 failed: %v", err)
	}
	if !strings.Contains(out1.ConfigJSON, "udp://127.0.0.1:5353") || !strings.Contains(out1.ConfigJSON, "geosite-cn") {
		t.Fatalf("expected PaoPaoDNS and ruleset in compiled JSON: %s", out1.ConfigJSON)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(out1.ConfigJSON), &parsed); err != nil {
		t.Fatalf("compiled JSON invalid: %v", err)
	}

	// Apply v2 with FakeIP enabled -> then rollback to v1
	in2 := in1
	in2.DNS.FakeIPEnabled = true
	out2, err := mgr.ApplyAtomic(context.Background(), in2, "nonexistent-sing-box-bin")
	if err != nil || out2.SHA256 == out1.SHA256 {
		t.Fatalf("ApplyAtomic v2 failed or same sha: err=%v", err)
	}

	rbSt, err := mgr.Rollback()
	if err != nil || rbSt.ActiveSHA256 != out1.SHA256 {
		t.Fatalf("Rollback did not restore v1 sha: got=%s want=%s err=%v", rbSt.ActiveSHA256, out1.SHA256, err)
	}
}

func TestDNSConfigPersistenceAndNormalization(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir, storage.NewDomainStore(dir))

	def := mgr.GetDNSConfig()
	if def.Mode != "dedicated" || def.Strategy != "prefer_ipv4" {
		t.Fatalf("unexpected default DNS config: %+v", def)
	}

	saved, err := mgr.SaveDNSConfig(DNSConfig{
		Mode:              "invalid_mode",
		UsePaoPaoDomestic: true,
		PaoPaoEndpoint:    "127.0.0.1:5353",
		DomesticDNS:       "223.5.5.5",
		RemoteDNS:         "https://8.8.8.8/dns-query",
		FakeIPEnabled:     true,
		Strategy:          "prefer_ipv6",
	})
	if err != nil {
		t.Fatalf("SaveDNSConfig failed: %v", err)
	}
	if saved.Mode != "dedicated" || saved.Strategy != "prefer_ipv6" {
		t.Fatalf("expected normalized mode/strategy, got %+v", saved)
	}

	reloaded := mgr.GetDNSConfig()
	if !reloaded.UsePaoPaoDomestic || reloaded.PaoPaoEndpoint != "127.0.0.1:5353" || !reloaded.FakeIPEnabled || reloaded.RemoteDNS != "https://8.8.8.8/dns-query" {
		t.Fatalf("reloaded DNS config mismatch: %+v", reloaded)
	}

	// Raw sing-box dns JSON override should reject invalid JSON and embed valid JSON verbatim
	if _, err := mgr.SaveDNSConfig(DNSConfig{RawDNSJSON: "{invalid"}); err == nil {
		t.Fatalf("expected invalid RawDNSJSON to fail")
	}
	raw := `{"servers":[{"tag":"paopao-dns","type":"udp","server":"127.0.0.1","server_port":5353}],"final":"paopao-dns"}`
	if _, err := mgr.SaveDNSConfig(DNSConfig{RawDNSJSON: raw}); err != nil {
		t.Fatalf("SaveDNSConfig raw failed: %v", err)
	}
	out, err := Compile(CompileInput{Core: coremgr.DefaultCoreRuntimeSettings(), DNS: mgr.GetDNSConfig()})
	if err != nil || !strings.Contains(out.ConfigJSON, `"tag": "paopao-dns"`) || !strings.Contains(out.ConfigJSON, `"server_port": 5353`) {
		t.Fatalf("expected raw sing-box dns block verbatim in compiled JSON, err=%v out=%s", err, out.ConfigJSON)
	}
}

package adapter

import (
	"strings"
	"testing"
	"time"
)

func TestL03PxInHandoffPerFamilyFallbackAndEmergencyExpiry(t *testing.T) {
	cfg := basePRF02Config()
	cfg.Policy.EnableLevel1CNv4 = true
	cfg.Policy.EnableLevel1CNv6 = true

	// 1. RenderNetworkd must emit 27-nexvia-px-in.network with Table=100 for IPv4 & IPv6
	files := RenderNetworkd(cfg)
	px := files["27-nexvia-px-in.network"]
	if !strings.Contains(px, "Name=px_in") || !strings.Contains(px, "Destination=0.0.0.0/0\nTable=100") || !strings.Contains(px, "Destination=::/0\nTable=100") {
		t.Fatalf("L03 violation: missing px_in Table=100 handoff routes:\n%s", px)
	}

	// 2. Per-family D56/D79 fallback: IPv4 not deliverable, IPv6 deliverable -> ONLY IPv4 jump omitted, IPv6 kept & LAN-scoped
	nft := RenderNftablesWithHandoff(cfg, false, true)
	if strings.Contains(nft, "jump level1_mark_v4") {
		t.Fatalf("L03 violation: level1_mark_v4 should be omitted when v4Deliverable=false")
	}
	if !strings.Contains(nft, `iifname { "br_lan1", "br_lan2" } meta nfproto ipv6 jump level1_mark_v6`) {
		t.Fatalf("L03 violation: level1_mark_v6 should remain active and LAN-scoped:\n%s", nft)
	}

	// 3. EmergencyDirectUntil in the past must expire automatically
	cfg.Policy.EmergencyDirect = true
	cfg.Policy.EmergencyDirectUntil = time.Now().UTC().Add(-5 * time.Minute).Format(time.RFC3339)
	if EffectiveEmergencyDirect(cfg.Policy, time.Now().UTC()) {
		t.Fatalf("L03 violation: expired EmergencyDirectUntil should no longer bypass Level-1")
	}
	cfg.Policy.EmergencyDirectUntil = time.Now().UTC().Add(10 * time.Minute).Format(time.RFC3339)
	if !EffectiveEmergencyDirect(cfg.Policy, time.Now().UTC()) {
		t.Fatalf("L03 violation: unexpired EmergencyDirectUntil should remain active")
	}
}

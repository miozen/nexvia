package contract

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTrafficHandoffAndDualStackValidation(t *testing.T) {
	valid := TrafficHandoffSpec{
		NetnsName:     DefaultProxyNetns,
		InVethHost:    "px_nex_in",
		InVethPeer:    "px_in_p",
		OutVethHost:   "px_nex_out",
		OutVethPeer:   "px_out_p",
		FWMark:        DefaultProxyFWMark,
		RouteTable:    DefaultProxyRouteTable,
		PreserveSrcIP: true,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid handoff, got %v", err)
	}

	bad := valid
	bad.PreserveSrcIP = false
	if err := bad.Validate(); err == nil {
		t.Fatal("expected error when preserve_src_ip is false")
	}

	ds := DualStackSpec{
		EnableIPv4:  true,
		EnableIPv6:  true,
		ZeroNAT66:   true,
		IPv6Prefix:  "2001:db8:5600:ff::/64",
		IPv4Transit: "10.20.98.2/30",
	}
	if err := ds.Validate(); err != nil {
		t.Fatalf("expected valid dualstack, got %v", err)
	}

	dsBad := ds
	dsBad.ZeroNAT66 = false
	if err := dsBad.Validate(); err == nil {
		t.Fatal("expected NAT66 to be rejected")
	}
}

func TestFaultSemanticsD56D79(t *testing.T) {
	nodesDead := HealthReport{
		Installed:    true,
		Running:      true,
		TUNIPv4Ready: true,
		TUNIPv6Ready: true,
		FaultState:   FaultTUNHealthyNodesDead,
	}
	if nodesDead.ShouldFallbackLevel1ToDirect(false) || nodesDead.ShouldFallbackLevel1ToDirect(true) {
		t.Fatal("D56/D79 violation: must NOT fall back to direct when TUN is healthy and only nodes are dead")
	}

	v6Down := HealthReport{
		Installed:    true,
		Running:      true,
		TUNIPv4Ready: true,
		TUNIPv6Ready: false,
		FaultState:   FaultNone,
	}
	if v6Down.ShouldFallbackLevel1ToDirect(false) {
		t.Fatal("IPv4 must stay in TUN when only IPv6 TUN is down")
	}
	if !v6Down.ShouldFallbackLevel1ToDirect(true) {
		t.Fatal("IPv6 must fall back to direct when IPv6 TUN is down")
	}
}

func TestLifecycleMetaCompatibilityAndJSON(t *testing.T) {
	meta := ComponentLifecycleMeta{
		NexviaVersion:   "0.1.0",
		ContractVersion: ContractVersion,
		OmniaVersion:    "0.1.0",
		SingBoxVersion:  "1.15.0",
		SingBoxChannel:  ChannelStable,
		SingBoxSource:   SourceISOSnapshot,
		SingBoxSHA256:   strings.Repeat("a", 64),
		SnapshotDateUTC: "2026-12-13",
	}
	if err := meta.ValidateCompatibility(); err != nil {
		t.Fatalf("expected valid meta, got %v", err)
	}
	b, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out ComponentLifecycleMeta
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out != meta {
		t.Fatalf("roundtrip mismatch: %+v vs %+v", out, meta)
	}

	bad := meta
	bad.ContractVersion = "2.0.0"
	if err := bad.ValidateCompatibility(); err == nil {
		t.Fatal("expected contract mismatch error")
	}
}

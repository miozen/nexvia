package domain

import (
	"net/netip"
	"strings"
	"testing"
)

func TestResolveModemMgmtSingleIPAndCIDR(t *testing.T) {
	// Single IPv4: 192.168.1.1 -> router gets 192.168.1.254/24, target subnet 192.168.1.0/24
	spec, err := ResolveModemMgmt("192.168.1.1")
	if err != nil {
		t.Fatalf("expected 192.168.1.1 valid, got %v", err)
	}
	if !spec.IsSingleIP || spec.RouterPrefix != netip.MustParsePrefix("192.168.1.254/24") || spec.TargetSubnet != netip.MustParsePrefix("192.168.1.0/24") || spec.TargetIP != netip.MustParseAddr("192.168.1.1") {
		t.Fatalf("unexpected spec for 192.168.1.1: %+v", spec)
	}

	// Single IPv4 ending in .254 -> router gets .253/24 to avoid collision
	spec254, err := ResolveModemMgmt("192.168.1.254")
	if err != nil {
		t.Fatalf("expected 192.168.1.254 valid, got %v", err)
	}
	if spec254.RouterPrefix != netip.MustParsePrefix("192.168.1.253/24") {
		t.Fatalf("expected .253/24 for .254 modem, got %s", spec254.RouterPrefix)
	}

	// Explicit CIDR: 192.168.1.2/24 -> router gets 192.168.1.2/24
	specCIDR, err := ResolveModemMgmt("192.168.1.2/24")
	if err != nil {
		t.Fatalf("expected 192.168.1.2/24 valid, got %v", err)
	}
	if specCIDR.IsSingleIP || specCIDR.RouterPrefix != netip.MustParsePrefix("192.168.1.2/24") || specCIDR.TargetSubnet != netip.MustParsePrefix("192.168.1.0/24") {
		t.Fatalf("unexpected spec for 192.168.1.2/24: %+v", specCIDR)
	}

	// Invalid cases
	for _, bad := range []string{
		"",
		"not-an-ip",
		"192.168.1.0",
		"192.168.1.255",
		"192.168.1.0/24",
		"192.168.1.255/24",
		"192.168.1.1/32",
		"192.168.1.1/31",
		"192.168.1.1/7",
		"127.0.0.1",
		"127.0.0.1/24",
		"224.0.0.1",
		"2001:db8::1",
		"2001:db8::1/64",
	} {
		if _, err := ResolveModemMgmt(bad); err == nil {
			t.Fatalf("expected invalid modem_mgmt_cidr %q to be rejected", bad)
		}
	}
}

func TestBaseConfigValidateModemMgmtSingleIPAndConflicts(t *testing.T) {
	cfg := sampleValidConfig()
	cfg.WANs[0].ModemMgmtCIDR = "192.168.1.1"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected single IP modem_mgmt_cidr valid, got %v", err)
	}

	// Conflict with LAN 10.10.10.1/24
	conflictLAN := sampleValidConfig()
	conflictLAN.WANs[0].ModemMgmtCIDR = "10.10.10.2"
	if err := conflictLAN.Validate(); err == nil || !strings.Contains(err.Error(), "overlaps") {
		t.Fatalf("expected LAN subnet conflict error, got %v", err)
	}

	// Conflict with another WAN's modem subnet
	conflictWAN := sampleValidConfig()
	conflictWAN.WANs[0].ModemMgmtCIDR = "192.168.1.1"
	conflictWAN.WANs = append(conflictWAN.WANs, WANConfig{
		Name:          "wan2",
		Interface:     "enp3s0",
		Mode:          WANModeDHCP,
		RouteTable:    202,
		ModemMgmtCIDR: "192.168.1.2/24",
	})
	if err := conflictWAN.Validate(); err == nil || !strings.Contains(err.Error(), "overlaps") {
		t.Fatalf("expected dual-WAN modem subnet conflict error, got %v", err)
	}
}

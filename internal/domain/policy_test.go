package domain

import (
	"strings"
	"testing"
)

func TestPolicyCustomPathValidationAndObjectRefProtection(t *testing.T) {
	base := BaseConfig{
		WANs:     []WANConfig{{Name: "wan0", Interface: "enp1s0", Mode: WANModeDHCP, RouteTable: 101}},
		LANs:     []LANConfig{{Name: "lan0", BridgeName: "br-lan0", CIDR: "10.10.10.1/24", Members: []string{"enp2s0"}, IsManagement: true}},
		Security: SecurityConfig{WANDefaultDrop: true},
		DNS: BaseDNSConfig{
			ListenAddrs: []string{"10.10.10.1"},
			Upstreams:   []UpstreamDNS{{Name: "ali", Group: "default", Protocol: "udp", Address: "223.5.5.5", Port: 53, IsPrimary: true}},
		},
		Objects: ObjectCatalog{
			IPGroups: map[string][]string{
				"work_hosts": {"10.10.10.20/32", "10.10.10.30-10.10.10.35"},
				"corp_dst":   {"1.1.1.0/24", "2606:4700::/32"},
			},
		},
		Policy: PolicyConfig{
			EnableLevel1CNv4: true,
			DefaultWAN:       "wan0",
			CustomPaths: []CustomPathRule{
				{Name: "inherit-work", SrcGroup: "work_hosts", DstGroup: "corp_dst", Action: "inherit_default", Enabled: true},
				{Name: "direct-single", SrcCIDR: "10.10.10.50", DstCIDR: "8.8.8.8", Action: "direct_wan", Enabled: true},
				{Name: "proxy-dst", DstCIDR: "9.9.9.0/24", Action: "proxy_tun", Enabled: true},
			},
		},
	}

	if err := base.Validate(); err != nil {
		t.Fatalf("expected valid custom path rules, got: %v", err)
	}

	// Deleting IP group referenced by POL-04 custom path must be rejected
	if err := base.CanDeleteObject("work_hosts"); err == nil || !strings.Contains(err.Error(), "custom path rule") {
		t.Fatalf("expected CanDeleteObject to reject work_hosts referenced by custom path, got: %v", err)
	}
	if err := base.CanDeleteObject("corp_dst"); err == nil || !strings.Contains(err.Error(), "custom path rule") {
		t.Fatalf("expected CanDeleteObject to reject corp_dst referenced by custom path, got: %v", err)
	}

	nextRemoved := base
	nextRemoved.Objects = ObjectCatalog{IPGroups: map[string][]string{"corp_dst": {"1.1.1.0/24"}}}
	if err := ValidateObjectReferenceRetention(base, nextRemoved); err == nil || !strings.Contains(err.Error(), "object_in_use_conflict") {
		t.Fatalf("expected ValidateObjectReferenceRetention conflict, got: %v", err)
	}

	// Empty selector rejected
	badEmpty := base.Policy
	badEmpty.CustomPaths = []CustomPathRule{{Name: "empty", Action: "direct_wan", Enabled: true}}
	if err := badEmpty.Validate(base.Objects); err == nil {
		t.Fatalf("expected empty custom path selector to be rejected")
	}

	// Unknown IP group rejected
	badGroup := base.Policy
	badGroup.CustomPaths = []CustomPathRule{{Name: "bad-grp", SrcGroup: "missing_grp", Action: "direct_wan", Enabled: true}}
	if err := badGroup.Validate(base.Objects); err == nil {
		t.Fatalf("expected unknown src_group to be rejected")
	}

	// Invalid action rejected
	badAction := base.Policy
	badAction.CustomPaths = []CustomPathRule{{Name: "bad-act", DstCIDR: "1.1.1.1/32", Action: "strict_proxy", Enabled: true}}
	if err := badAction.Validate(base.Objects); err == nil {
		t.Fatalf("expected invalid custom path action to be rejected")
	}

	// Invalid emergency_direct_until rejected
	badTime := base.Policy
	badTime.EmergencyDirectUntil = "not-a-timestamp"
	if err := badTime.Validate(base.Objects); err == nil {
		t.Fatalf("expected invalid emergency_direct_until to be rejected")
	}
}

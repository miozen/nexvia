package domain

import (
	"strings"
	"testing"
)

func TestBaseRejectsUnavailableStrictHostAndUpdateOutbound(t *testing.T) {
	for _, p := range []PolicyConfig{
		{HostOutbound: "strict_proxy"},
		{UpdateOutbound: "strict_proxy"},
	} {
		if err := p.Validate(ObjectCatalog{}); err == nil || !strings.Contains(err.Error(), "strict_proxy_unavailable") {
			t.Fatalf("strict outbound accepted without enforcement: %+v, %v", p, err)
		}
	}
	if err := (PolicyConfig{HostOutbound: "direct_wan", UpdateOutbound: "direct_wan"}).Validate(ObjectCatalog{}); err != nil {
		t.Fatalf("basic direct outbound rejected: %v", err)
	}
}

func sampleValidConfig() BaseConfig {
	return BaseConfig{
		Version: 1,
		WANs: []WANConfig{
			{Name: "wan1", Interface: "enp1s0", Mode: WANModePPPoE, MTU: 1492, MSSClamp: 1452, RouteTable: 201, EnableIPv6PD: true},
		},
		LANs: []LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", Members: []string{"enp2s0"}, CIDR: "10.10.10.1/24", IsManagement: true},
		},
		Objects: ObjectCatalog{
			IPGroups: map[string][]string{"trusted": {"10.10.10.100/32"}},
		},
		Policy: PolicyConfig{
			EnableLevel1CNv4:  true,
			EnableLevel1CNv6:  true,
			DefaultWAN:        "wan1",
			PreserveNAT66Zero: true,
			DisableBridgeNF:   true,
		},
		Security: SecurityConfig{
			WANDefaultDrop:   true,
			CrossLANIsolated: true,
			ACLRules:         []ACLRule{{Name: "allow-trusted", SrcGroup: "trusted", Proto: "tcp", Action: "accept"}},
		},
		DNS: BaseDNSConfig{
			LocalDomain:         "lan",
			ListenAddrs:         []string{"10.10.10.1"},
			UnboundConfigDir:    "/etc/unbound/nexvia",
			Upstreams:           []UpstreamDNS{{Name: "isp-dot", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com", IsPrimary: true}},
			NoPlaintextFallback: true,
		},
	}
}

func TestBaseConfigValidationAndProtections(t *testing.T) {
	cfg := sampleValidConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}

	// Reference delete protection
	if err := cfg.CanDeleteObject("trusted"); err == nil {
		t.Fatal("expected delete of referenced object 'trusted' to be blocked")
	}

	// Subnet conflict detection
	conflict := sampleValidConfig()
	conflict.LANs = append(conflict.LANs, LANConfig{Name: "lan2", BridgeName: "br_lan2", CIDR: "10.10.10.128/25"})
	if err := conflict.Validate(); err == nil {
		t.Fatal("expected subnet overlap to be rejected")
	}

	// Anti-lockout guard
	noMgmt := sampleValidConfig()
	noMgmt.LANs[0].IsManagement = false
	if err := noMgmt.Validate(); err == nil {
		t.Fatal("expected missing management LAN to be rejected")
	}

	// Debian 13 AppArmor /etc/unbound/ guard
	badUnbound := sampleValidConfig()
	badUnbound.DNS.UnboundConfigDir = "/tmp/unbound"
	if err := badUnbound.Validate(); err == nil {
		t.Fatal("expected unbound config outside /etc/unbound to be rejected")
	}

	// Wildcard DNS bind guard
	wildDNS := sampleValidConfig()
	wildDNS.DNS.ListenAddrs = []string{"0.0.0.0"}
	if err := wildDNS.Validate(); err == nil {
		t.Fatal("expected wildcard 0.0.0.0 DNS listen to be rejected")
	}
}

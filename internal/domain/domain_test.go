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

func TestDNSStage2ProtocolAndDHCPLegacyBoundaries(t *testing.T) {
	cfg := sampleValidConfig()
	if cfg.DNS.Upstreams[0].EffectiveProtocol() != "dot" {
		t.Fatal("legacy DoT upstream did not retain its protocol")
	}
	cfg.DNS.Upstreams = []UpstreamDNS{{Name: "https", Address: "9.9.9.9", Port: 443, Protocol: "doh", DoHURL: "https://dns.quad9.net/dns-query"}}
	cfg.LANs[0].DHCPDNSServers = []string{"10.10.10.1", "10.10.10.2"}
	cfg.LANs[0].IPv6DNSServers = []string{"fd00::53"}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.DNS.Upstreams[0].DoHURL = "http://dns.quad9.net/dns-query"
	if err := cfg.Validate(); err == nil {
		t.Fatal("accepted cleartext DoH")
	}
	cfg.DNS.Upstreams[0].DoHURL = "https://dns.quad9.net/dns-query"
	cfg.LANs[0].DHCPOptions = []string{"option:dns-server,10.10.10.9"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("accepted competing DHCP option 6 sources")
	}
	cfg.LANs[0].DHCPOptions = nil
	cfg.DNS.Upstreams = append(cfg.DNS.Upstreams, UpstreamDNS{Name: "local", Address: "127.0.0.1", Port: 5353, Protocol: "udp", Group: "local", Service: "paopaodns"})
	cfg.DNS.ActiveUpstreamGroup = "local"
	if err := cfg.Validate(); err == nil {
		t.Fatal("accepted a plaintext-only active group using an encrypted server in an inactive group")
	}
	cfg.DNS.NoPlaintextFallback = false
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestSecurityRejectsUnsupportedNativeIngressAndACL(t *testing.T) {
	for _, acl := range []ACLRule{{Proto: "bogus", Action: "drop"}, {Proto: "icmp", DstPort: 80, Action: "drop"}, {Proto: "tcp", SrcCIDR: "not-an-address", Action: "accept"}} {
		s := SecurityConfig{WANDefaultDrop: true, ACLRules: []ACLRule{acl}}
		if s.Validate(ObjectCatalog{}) == nil {
			t.Fatalf("invalid ACL accepted: %+v", acl)
		}
	}
	pf := PortForwardRule{Proto: "tcp", IntIP: "2001:db8::1", ExtPort: 443, IntPort: 8443}
	s := SecurityConfig{WANDefaultDrop: true, PortForwards: []PortForwardRule{pf}}
	if s.Validate(ObjectCatalog{}) == nil {
		t.Fatal("IPv6 native ingress cannot translate ports")
	}
	s.PortForwards[0].IntPort = 443
	if err := s.Validate(ObjectCatalog{}); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateActivePDSubnetIDRejected(t *testing.T) {
	cfg := sampleValidConfig()
	cfg.LANs[0].EnableIPv6RA = true
	cfg.LANs[0].IPv6SubnetID = "0x1"
	cfg.LANs = append(cfg.LANs, LANConfig{Name: "lan2", BridgeName: "br_lan2", CIDR: "10.20.20.1/24", EnableIPv6RA: true, IPv6SubnetID: "1"})
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "share IPv6 subnet ID") {
		t.Fatalf("duplicate subnet result: %v", err)
	}
	cfg.LANs[1].IPv6SubnetID = "auto"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRejectsManagedForwardingLoops(t *testing.T) {
	for _, endpoint := range []string{"127.0.0.1", "::1#5354", "::ffff:127.0.0.1#5335", "10.10.10.1#1053", "10.10.10.1#53"} {
		cfg := sampleValidConfig()
		cfg.DNS.ResolvePolicies = []DNSResolvePolicy{{Domain: "private.example", Upstream: endpoint}}
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "managed DNS chain") {
			t.Fatalf("accepted looping forwarding endpoint %s: %v", endpoint, err)
		}
	}
	cfg := sampleValidConfig()
	cfg.DNS.Upstreams[0].Address = "127.0.0.1"
	cfg.DNS.Upstreams[0].Port = 5354
	if err := cfg.Validate(); err == nil {
		t.Fatal("accepted recursive dispatcher endpoint")
	}
	cfg = sampleValidConfig()
	cfg.DNS.ResolvePolicies = []DNSResolvePolicy{{Domain: "private.example", Upstream: "127.0.0.1#6053"}}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("independent local resolver rejected: %v", err)
	}
}

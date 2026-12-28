package domain

import "testing"

func TestSecurityValidationSEC02ToSEC05(t *testing.T) {
	base := BaseConfig{
		WANs: []WANConfig{{Name: "wan1", Interface: "enp1s0", Mode: WANModeDHCP, RouteTable: 201}},
		LANs: []LANConfig{{Name: "lan1", BridgeName: "br_lan1", CIDR: "10.10.10.1/24", Members: []string{"enp2s0"}, IsManagement: true}},
		DNS: BaseDNSConfig{
			ListenAddrs: []string{"10.10.10.1"},
			Upstreams:   []UpstreamDNS{{Name: "ali", Group: "default", Protocol: "udp", Address: "223.5.5.5", Port: 53, IsPrimary: true}},
		},
		Objects: ObjectCatalog{
			Devices:      []DeviceEntry{{Name: "nas", IP: "10.10.10.80", MAC: "aa:bb:cc:dd:ee:01"}},
			DeviceGroups: map[string][]string{"servers": {"nas"}},
			PortGroups:   map[string][]string{"web": {"tcp:443", "udp:443"}},
			TimeGroups:   []TimeGroup{{Name: "work", Days: []string{"Mon"}, StartTime: "09:00", EndTime: "18:00"}},
		},
		Security: SecurityConfig{
			WANDefaultDrop:   true,
			CrossLANIsolated: true,
			ACLRules: []ACLRule{
				{Name: "acl-rich", Direction: "forward", SrcDeviceGroup: "servers", PortGroup: "web", TimeGroup: "work", Action: "drop"},
				{Name: "acl-disabled", Disabled: true, SrcCIDR: "10.10.10.99/32", Action: "drop"},
			},
			NATRules: []NATRule{
				{Name: "exempt-vpn", SrcCIDR: "10.10.10.0/24", OutWAN: "wan1", Action: "exempt"},
			},
			PortForwards: []PortForwardRule{
				{Name: "v4-https", WANName: "wan1", Proto: "tcp", ExtPort: 8443, IntIP: "10.10.10.80", IntPort: 443},
				{Name: "v6-https", WANName: "wan1", Proto: "tcp", ExtPort: 443, IntIP: "2001:db8::80", IntPort: 443},
			},
			StaticNeighbors: []StaticNeighbor{
				{Interface: "br_lan1", IP: "10.10.10.80", MAC: "aa:bb:cc:dd:ee:01", Remark: "nas"},
			},
		},
	}

	if err := base.Validate(); err != nil {
		t.Fatalf("expected valid SEC-01..07 config, got: %v", err)
	}

	// Duplicate IPv4 port forward rejected
	dupV4 := base
	dupV4.Security.PortForwards = append(append([]PortForwardRule{}, base.Security.PortForwards...),
		PortForwardRule{Name: "dup-v4", WANName: "wan1", Proto: "tcp", ExtPort: 8443, IntIP: "10.10.10.81", IntPort: 443})
	if err := dupV4.Validate(); err == nil {
		t.Fatalf("expected duplicate IPv4 port forward to be rejected")
	}

	// Duplicate IPv6 native ingress rejected
	dupV6 := base
	dupV6.Security.PortForwards = append(append([]PortForwardRule{}, base.Security.PortForwards...),
		PortForwardRule{Name: "dup-v6", WANName: "wan1", Proto: "tcp", ExtPort: 443, IntIP: "2001:db8::80", IntPort: 443})
	if err := dupV6.Validate(); err == nil {
		t.Fatalf("expected duplicate IPv6 ingress to be rejected")
	}

	// IPv6 NATRule rejected (zero NAT66)
	badNAT6 := base
	badNAT6.Security.NATRules = []NATRule{{Name: "nat66", SrcCIDR: "fd00::/64", OutWAN: "wan1", Action: "masquerade"}}
	if err := badNAT6.Validate(); err == nil {
		t.Fatalf("expected IPv6 NAT rule to be rejected")
	}

	// Duplicate static neighbor on same interface rejected
	dupNeigh := base
	dupNeigh.Security.StaticNeighbors = append(append([]StaticNeighbor{}, base.Security.StaticNeighbors...),
		StaticNeighbor{Interface: "br_lan1", IP: "10.10.10.80", MAC: "aa:bb:cc:dd:ee:02"})
	if err := dupNeigh.Validate(); err == nil {
		t.Fatalf("expected duplicate static neighbor to be rejected")
	}

	// Deleting referenced PortGroup blocked
	delPG := base
	delPG.Objects.PortGroups = map[string][]string{}
	if err := ValidateObjectReferenceRetention(base, delPG); err == nil {
		t.Fatalf("expected deleting referenced port_group to fail")
	}
}

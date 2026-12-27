package adapter

import (
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func TestRenderersPreservePoCProvenInvariants(t *testing.T) {
	cfg := domain.BaseConfig{
		Version: 1,
		WANs: []domain.WANConfig{
			{Name: "wan1", Interface: "enp1s0", Mode: domain.WANModePPPoE, MTU: 1492, MSSClamp: 1452, RouteTable: 201},
		},
		LANs: []domain.LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", CIDR: "10.10.10.1/24", IsManagement: true},
			{Name: "lan2", BridgeName: "br_lan2", CIDR: "10.10.20.1/24"},
		},
		Policy:   domain.PolicyConfig{EnableLevel1CNv4: true, DefaultWAN: "wan1", PreserveNAT66Zero: true, DisableBridgeNF: true},
		Security: domain.SecurityConfig{WANDefaultDrop: true, CrossLANIsolated: true},
		DNS: domain.BaseDNSConfig{
			LocalDomain:        "lan",
			ListenAddrs:        []string{"10.10.10.1"},
			UnboundConfigDir:   "/etc/unbound/nexvia",
			Upstreams:          []domain.UpstreamDNS{{Name: "dot1", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com"}},
			NFTSetDirectDomain: []string{"cn.example.test"},
		},
	}

	netd := RenderNetworkd(cfg)
	if !strings.Contains(netd["20-nexvia-br_lan1.network"], "[RoutingPolicyRule]") || !strings.Contains(netd["20-nexvia-br_lan1.network"], "FirewallMark=0x10") {
		t.Fatalf("missing [RoutingPolicyRule] or FirewallMark in networkd config:\n%s", netd["20-nexvia-br_lan1.network"])
	}

	nft := RenderNftables(cfg)
	for _, must := range []string{"table inet nexvia_base", "ip6 daddr ff00::/8 accept", "ct mark 0x40 accept", "dns_assoc_v4", "maxseg size set 1452", "iifname \"br_lan1\" oifname \"br_lan2\" drop"} {
		if !strings.Contains(nft, must) {
			t.Fatalf("nftables missing %q:\n%s", must, nft)
		}
	}

	ub := RenderUnbound(cfg)
	if !strings.Contains(ub, "/etc/unbound/nexvia") || !strings.Contains(ub, "forward-addr: 127.0.0.1@5354") {
		t.Fatalf("unbound config missing AppArmor dir or upstream dispatcher:\n%s", ub)
	}

	dm := RenderDnsmasq(cfg)
	if !strings.Contains(dm, "listen-address=10.10.10.1") || !strings.Contains(dm, "port=1053") || strings.Contains(dm, "dom_direct_v4") || !DNSAssociationPolicy(cfg).Direct("cn.example.test") {
		t.Fatalf("dnsmasq config missing LAN bind or scoped association policy:\n%s", dm)
	}
}

func TestR1BMinBaseRoutingRenderers(t *testing.T) {
	cfg := domain.BaseConfig{
		Version: 2,
		WANs: []domain.WANConfig{
			{
				Name: "wan1", Interface: "enp1s0", Mode: domain.WANModePPPoE,
				PPPoEUser: "ispuser", PPPoEPass: "isppass", MTU: 1492, MSSClamp: 1452,
				RouteTable: 201, ModemMgmtCIDR: "192.168.1.2/24",
			},
			{
				Name: "wan2", Interface: "enp3s0", Mode: domain.WANModeStatic,
				StaticCIDR: "203.0.113.2/24", Gateway: "203.0.113.1", MTU: 1500, RouteTable: 202,
			},
		},
		LANs: []domain.LANConfig{
			{
				Name: "lan1", BridgeName: "br_lan1", Members: []string{"enp2s0"},
				CIDR: "10.10.10.1/24", DHCPEnabled: true, DHCPStart: "10.10.10.100", DHCPEnd: "10.10.10.199",
				DHCPLeaseTime: "12h", IsManagement: true,
				StaticLeases: []domain.DHCPStaticLease{{MAC: "aa:bb:cc:dd:ee:01", IP: "10.10.10.50", Hostname: "nas"}},
			},
		},
		Policy: domain.PolicyConfig{DefaultWAN: "wan1", PreserveNAT66Zero: true, DisableBridgeNF: true},
		Security: domain.SecurityConfig{
			WANDefaultDrop:   true,
			CrossLANIsolated: true,
			NATRules:         []domain.NATRule{{Name: "exempt-vpn", SrcCIDR: "10.10.10.0/24", OutWAN: "wan2", Action: "exempt"}},
		},
		DNS: domain.BaseDNSConfig{
			LocalDomain:      "lan",
			ListenAddrs:      []string{"10.10.10.1"},
			UnboundConfigDir: "/etc/unbound/nexvia",
			Upstreams:        []domain.UpstreamDNS{{Name: "dot1", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com"}},
			LocalRecords: []domain.LocalDNSRecord{
				{Name: "router.lan", Type: "A", Value: "10.10.10.1"},
				{Name: "gw.lan", Type: "CNAME", Value: "router.lan"},
			},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("cfg.Validate failed: %v", err)
	}

	netd := RenderNetworkd(cfg)
	if !strings.Contains(netd["10-nexvia-br_lan1.netdev"], "Kind=bridge") {
		t.Fatalf("missing bridge netdev:\n%s", netd["10-nexvia-br_lan1.netdev"])
	}
	if !strings.Contains(netd["15-nexvia-port-enp2s0.network"], "Bridge=br_lan1") {
		t.Fatalf("missing member bridge binding:\n%s", netd["15-nexvia-port-enp2s0.network"])
	}
	if !strings.Contains(netd["25-nexvia-wan-wan1.network"], "Address=192.168.1.2/24") {
		t.Fatalf("missing PPPoE modem access CIDR:\n%s", netd["25-nexvia-wan-wan1.network"])
	}
	if !strings.Contains(netd["25-nexvia-wan-wan2.network"], "Gateway=203.0.113.1") {
		t.Fatalf("missing static WAN gateway:\n%s", netd["25-nexvia-wan-wan2.network"])
	}

	ppp := RenderPPPoE(cfg)
	if !strings.Contains(ppp.Peers["nexvia-wan1"], "plugin pppoe.so") || !strings.Contains(ppp.ChapSecrets, `"ispuser" * "isppass" *`) {
		t.Fatalf("missing PPPoE peer or chap-secrets: %+v", ppp)
	}

	dm := RenderDnsmasq(cfg)
	for _, want := range []string{"dhcp-range=set:lan1,10.10.10.100,10.10.10.199,12h", "dhcp-host=tag:br_lan1,aa:bb:cc:dd:ee:01,10.10.10.50,nas", "cname=gw.lan,router.lan"} {
		if !strings.Contains(dm, want) {
			t.Fatalf("dnsmasq missing %q:\n%s", want, dm)
		}
	}

	dd := RenderDnsdist(cfg)
	if !strings.Contains(dd, `setLocal("127.0.0.1:5354")`) || !strings.Contains(dd, `tls="openssl"`) {
		t.Fatalf("invalid dnsdist config:\n%s", dd)
	}

	nft := RenderNftables(cfg)
	if !strings.Contains(nft, `oifname "enp3s0" ip saddr 10.10.10.0/24 return`) || !strings.Contains(nft, `oifname "nxppp201" ip saddr 10.10.10.1/24 masquerade`) {
		t.Fatalf("nftables missing custom NAT exempt or ppp masquerade:\n%s", nft)
	}
}

func TestR1CFullBaseNetworkRenderersAndValidation(t *testing.T) {
	cfg := domain.BaseConfig{
		Version: 3,
		WANs: []domain.WANConfig{
			{Name: "wan1", Interface: "enp1s0", Mode: domain.WANModeDHCP, RouteTable: 201, EnableIPv6PD: true, IPv6PDHint: "::/56", HealthProbeTarget: "223.5.5.5", HealthIntervalSec: 10},
			{Name: "wan2", Interface: "enp3s0", Mode: domain.WANModeStatic, StaticCIDR: "203.0.113.2/24", Gateway: "203.0.113.1", RouteTable: 202},
		},
		LANs: []domain.LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", Members: []string{"enp2s0"}, CIDR: "10.10.10.1/24", EnableIPv6RA: true, IPv6SubnetID: "0x1", IsManagement: true},
		},
		VLANs: []domain.VLANConfig{
			{ParentIface: "enp2s0", VID: 20, Mode: "trunk", LANName: "lan1"},
		},
		StaticRoutes: []domain.StaticRoute{
			{Destination: "192.168.50.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100},
		},
		Policy: domain.PolicyConfig{
			DefaultWAN:        "wan1",
			BackupWANs:        []string{"wan2"},
			LineRules:         []domain.LineRule{{Name: "strict-wan2", SrcCIDR: "10.10.10.50/32", TargetWAN: "wan2", Strict: true}},
			PreserveNAT66Zero: true,
			DisableBridgeNF:   true,
		},
		Security: domain.SecurityConfig{
			WANDefaultDrop:     true,
			CrossLANIsolated:   true,
			ACLRules:           []domain.ACLRule{{Name: "block-telnet", SrcCIDR: "10.10.10.0/24", Proto: "tcp", DstPort: 23, Action: "drop"}},
			PortForwards:       []domain.PortForwardRule{{Name: "https-nas", WANName: "wan1", Proto: "tcp", ExtPort: 8443, IntIP: "10.10.10.50", IntPort: 443, HairpinNAT: true}},
			StaticNeighbors:    []domain.StaticNeighbor{{Interface: "br_lan1", IP: "10.10.10.50", MAC: "aa:bb:cc:dd:ee:01"}},
			AccessRestrictions: []domain.AccessRestriction{{Name: "kid-limit", ClientIP: "10.10.10.80", BlockWAN: true, BlockDomains: []string{"ads.example.test"}, Enabled: true}},
			ConnLimitPerIP:     256,
		},
		DNS: domain.BaseDNSConfig{
			LocalDomain:         "lan",
			ListenAddrs:         []string{"10.10.10.1"},
			UnboundConfigDir:    "/etc/unbound/nexvia",
			Upstreams:           []domain.UpstreamDNS{{Name: "dot1", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com"}},
			ResolvePolicies:     []domain.DNSResolvePolicy{{Name: "cn-direct", Domain: "corp.cn", Upstream: "223.5.5.5", DirectNFTSet: true}},
			NoPlaintextFallback: true,
			EnableDNSSEC:        true,
			BlockExternalDNS53:  true,
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid R1-C config failed validation: %v", err)
	}

	// D79/R08 conflict check: manual default route rejected when DefaultWAN is set
	badDefault := cfg
	badDefault.StaticRoutes = append(badDefault.StaticRoutes, domain.StaticRoute{Destination: "0.0.0.0/0", Gateway: "10.10.10.254", Interface: "br_lan1"})
	if err := badDefault.Validate(); err == nil {
		t.Fatal("expected manual 0.0.0.0/0 route to conflict with policy.default_wan")
	}

	netd := RenderNetworkd(cfg)
	if !strings.Contains(netd["12-nexvia-vlan-enp2s0-20.netdev"], "Kind=vlan") || !strings.Contains(netd["16-nexvia-vlan-enp2s0-20.network"], "Bridge=br_lan1") {
		t.Fatalf("missing VLAN netdev/bridge binding")
	}
	if !strings.Contains(netd["25-nexvia-wan-wan1.network"], "PrefixDelegationHint=::/56") {
		t.Fatalf("missing WAN DHCPv6-PD hint")
	}
	if !strings.Contains(netd["25-nexvia-wan-wan1.network"], "[DHCPv4]\nRouteTable=201\nUseDNS=no\nSendDecline=yes\n") {
		t.Fatal("missing native DHCPv4 address conflict detection")
	}
	if strings.Contains(netd["25-nexvia-wan-wan2.network"], "SendDecline=") {
		t.Fatal("DHCPv4 conflict detection must not modify static WAN configuration")
	}
	lanNet := netd["20-nexvia-br_lan1.network"]
	for _, want := range []string{"IPv6SendRA=yes", "SubnetId=0x1", "Table=202", "Type=blackhole", "Destination=192.168.50.0/24", "LinkLayerAddress=aa:bb:cc:dd:ee:01"} {
		if !strings.Contains(lanNet, want) {
			t.Fatalf("LAN networkd missing %q:\n%s", want, lanNet)
		}
	}

	nft := RenderNftables(cfg)
	for _, want := range []string{"ip saddr 10.10.10.0/24 tcp dport 23 drop", "dnat ip to 10.10.10.50:443", "ip daddr 10.10.10.50 tcp dport 443 masquerade", "ct count over 256", "th dport 53 drop", "ip saddr 10.10.10.80 oifname \"enp1s0\" drop"} {
		if !strings.Contains(nft, want) {
			t.Fatalf("nftables missing %q:\n%s", want, nft)
		}
	}

	dm := RenderDnsmasq(cfg)
	for _, want := range []string{"stop-dns-rebind", "nftset=/ads.example.test/4#inet#nexvia_base#blk_dom_0"} {
		if !strings.Contains(dm, want) {
			t.Fatalf("dnsmasq missing %q:\n%s", want, dm)
		}
	}

	ub := RenderUnbound(cfg)
	if !strings.Contains(ub, `module-config: "validator iterator"`) || !strings.Contains(ub, "auto-trust-anchor-file") {
		t.Fatalf("unbound missing DNSSEC config:\n%s", ub)
	}
}

func TestACLProtocolAndManagementGate(t *testing.T) {
	cfg := domain.BaseConfig{LANs: []domain.LANConfig{{BridgeName: "br_mgmt", IsManagement: true}, {BridgeName: "br_other"}}, Security: domain.SecurityConfig{ACLRules: []domain.ACLRule{
		{Direction: "input", SrcCIDR: "198.51.100.0/24", Proto: "tcp", DstPort: 443, Action: "accept"},
		{Proto: "icmp", Action: "drop"}, {Proto: "icmpv6", Action: "drop"},
		{SrcCIDR: "2001:db8::/64", Proto: "icmp", Action: "drop"},
	}}}
	nft := RenderNftables(cfg)
	gate := strings.Index(nft, `iifname != { "br_mgmt" } tcp dport { 443, 22 } drop`)
	allow := strings.Index(nft, "ip saddr 198.51.100.0/24 tcp dport 443 accept")
	if gate < 0 || allow <= gate {
		t.Fatal("management protection must precede input ACL")
	}
	for _, match := range []string{"meta l4proto icmp drop", "meta l4proto ipv6-icmp drop"} {
		if !strings.Contains(nft, match) {
			t.Fatalf("missing %s", match)
		}
	}
	if strings.Contains(nft, "ip6 saddr 2001:db8::/64 meta l4proto icmp drop") || strings.Contains(nft, "ip6 saddr 2001:db8::/64 drop") {
		t.Fatal("incompatible ICMP family must never broaden")
	}
}

func TestDNSRestrictionsPrecedeACLAndRejectDisallowedUpstream(t *testing.T) {
	cfg := domain.BaseConfig{WANs: []domain.WANConfig{{Name: "wan1", Interface: "eth1"}}, Security: domain.SecurityConfig{ACLRules: []domain.ACLRule{{Proto: "udp", DstPort: 53, Action: "accept"}}}, DNS: domain.BaseDNSConfig{BlockExternalDNS53: true, NoPlaintextFallback: true, ResolvePolicies: []domain.DNSResolvePolicy{{Domain: "private.example.net", Upstream: "10.1.1.1"}}}}
	nft := RenderNftables(cfg)
	gate, allow := strings.Index(nft, "th dport 53 drop"), strings.Index(nft, "udp dport 53 accept")
	if gate < 0 || allow <= gate {
		t.Fatal("DNS guard must precede ACL")
	}
	dm := RenderDnsmasq(cfg)
	if !strings.Contains(dm, "server=/private.example.net/\n") || strings.Contains(dm, "server=/private.example.net/10.1.1.1") {
		t.Fatal("disallowed upstream must not fall through to default resolver")
	}
}

func TestTimedACLStartsConservatively(t *testing.T) {
	cfg := domain.BaseConfig{Security: domain.SecurityConfig{ACLRules: []domain.ACLRule{
		{Proto: "tcp", Action: "accept", ExpiresAt: "2030-01-01T00:00:00Z"},
		{Proto: "udp", Action: "drop", ExpiresAt: "2030-01-01T00:00:00Z"},
	}}}
	nft := RenderNftablesAtomic(cfg)
	for _, want := range []string{"flush set inet nexvia_base acl_time_ready", "flush set inet nexvia_base acl_time_0", "set acl_time_ready { type nf_proto; }", "set acl_time_0 { type nf_proto; flags timeout; }", "set acl_time_1 { type nf_proto; flags timeout; elements = { ipv4, ipv6 }; }", "meta l4proto tcp meta nfproto @acl_time_0 accept", "meta l4proto udp meta nfproto @acl_time_1 drop"} {
		if !strings.Contains(nft, want) {
			t.Fatalf("missing %q", want)
		}
	}
}

func TestDNSSECExplicitForwardUsesValidator(t *testing.T) {
	cfg := domain.BaseConfig{DNS: domain.BaseDNSConfig{EnableDNSSEC: true, ResolvePolicies: []domain.DNSResolvePolicy{{Domain: "corp.example", Upstream: "10.1.1.1#5353"}}}}
	if dm := RenderDnsmasq(cfg); !strings.Contains(dm, "server=/corp.example/127.0.0.1#5335") || strings.Contains(dm, "server=/corp.example/10.1.1.1") {
		t.Fatal(dm)
	}
	if ub := RenderUnbound(cfg); !strings.Contains(ub, "name: \"corp.example.\"") || !strings.Contains(ub, "forward-addr: 10.1.1.1@5353") {
		t.Fatal(ub)
	}
}

func TestDNSStage2ProtocolsAndPublicBranch(t *testing.T) {
	cfg := domain.BaseConfig{
		DNS: domain.BaseDNSConfig{
			NoPlaintextFallback: true,
			LocalDomain:         "lan",
			Upstreams: []domain.UpstreamDNS{
				{Name: "doh", Address: "9.9.9.9", Port: 443, Protocol: "doh", DoHURL: "https://dns.quad9.net/dns-query"},
				{Name: "plain", Address: "1.1.1.1", Port: 53, Protocol: "tcp"},
			},
		},
	}
	if dd := RenderDnsdist(cfg); !strings.Contains(dd, `subjectName="dns.quad9.net", dohPath="/dns-query"`) || strings.Contains(dd, "plain") {
		t.Fatal(dd)
	}
	cfg.DNS.NoPlaintextFallback = false
	if dd := RenderDnsdist(cfg); !strings.Contains(dd, "tcpOnly=true, checkTCP=true") {
		t.Fatal(dd)
	}
	if ingress := RenderDNSIngress(cfg); !strings.Contains(ingress, `address="127.0.0.1:5335"`) || !strings.Contains(ingress, `QNameSuffixRule("lan."), PoolAction("local")`) {
		t.Fatal(ingress)
	}
	if ub := RenderUnbound(cfg); !strings.Contains(ub, "private-address: 127.0.0.0/8") {
		t.Fatal(ub)
	}
	before := RenderUnbound(cfg)
	cfg.DNS.Upstreams[1].Group = "local"
	cfg.DNS.ActiveUpstreamGroup = "local"
	if dd := RenderDnsdist(cfg); !strings.Contains(dd, "tcpOnly=true") || strings.Contains(dd, "dohPath") {
		t.Fatal(dd)
	}
	if RenderUnbound(cfg) == before {
		t.Fatal("switching the upstream scheme must invalidate the resolver configuration and cache")
	}
}

func TestDHCPDNSAutomaticWithSeparateDNSListener(t *testing.T) {
	cfg := domain.BaseConfig{LANs: []domain.LANConfig{
		{Name: "lan1", BridgeName: "br_lan1", CIDR: "10.10.10.1/24", DHCPEnabled: true, DHCPStart: "10.10.10.100", DHCPEnd: "10.10.10.200"},
	}}
	auto := "dhcp-option=tag:lan1,option:dns-server,0.0.0.0"
	if dm := RenderDnsmasq(cfg); !strings.Contains(dm, auto) {
		t.Fatal(dm)
	}
	cfg.LANs[0].DHCPDNSServers = []string{"10.10.10.2", "10.10.10.3"}
	if dm := RenderDnsmasq(cfg); strings.Contains(dm, auto) || !strings.Contains(dm, "dhcp-option=tag:lan1,option:dns-server,10.10.10.2,10.10.10.3") {
		t.Fatal(dm)
	}
	cfg.LANs[0].DHCPDNSServers = nil
	cfg.LANs[0].DHCPOptions = []string{"6,10.10.10.9"}
	if dm := RenderDnsmasq(cfg); strings.Contains(dm, auto) || !strings.Contains(dm, "dhcp-option=tag:lan1,6,10.10.10.9") {
		t.Fatal(dm)
	}
}

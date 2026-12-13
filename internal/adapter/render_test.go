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
	for _, must := range []string{"table inet nexvia_base", "ip6 daddr ff00::/8 accept", "ct mark 0x40 accept", "dom_direct_v4", "maxseg size set 1452", "iifname \"br_lan1\" oifname \"br_lan2\" drop"} {
		if !strings.Contains(nft, must) {
			t.Fatalf("nftables missing %q:\n%s", must, nft)
		}
	}

	ub := RenderUnbound(cfg)
	if !strings.Contains(ub, "/etc/unbound/nexvia") || !strings.Contains(ub, "forward-tls-upstream: yes") {
		t.Fatalf("unbound config missing AppArmor dir or DoT:\n%s", ub)
	}

	dm := RenderDnsmasq(cfg)
	if !strings.Contains(dm, "listen-address=10.10.10.1") || !strings.Contains(dm, "nftset=/cn.example.test/4#inet#nexvia_base#dom_direct_v4") {
		t.Fatalf("dnsmasq config missing LAN bind or nftset:\n%s", dm)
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
				CIDR: "10.10.10.1/24", DHCPStart: "10.10.10.100", DHCPEnd: "10.10.10.199",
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
	if !strings.Contains(netd["15-nexvia-br_lan1-enp2s0.network"], "Bridge=br_lan1") {
		t.Fatalf("missing member bridge binding:\n%s", netd["15-nexvia-br_lan1-enp2s0.network"])
	}
	if !strings.Contains(netd["25-nexvia-wan-wan1.network"], "Address=192.168.1.2/24") {
		t.Fatalf("missing PPPoE modem access CIDR:\n%s", netd["25-nexvia-wan-wan1.network"])
	}
	if !strings.Contains(netd["25-nexvia-wan-wan2.network"], "Gateway=203.0.113.1") {
		t.Fatalf("missing static WAN gateway:\n%s", netd["25-nexvia-wan-wan2.network"])
	}

	ppp := RenderPPPoE(cfg)
	if !strings.Contains(ppp.Peers["nexvia-wan1"], "plugin rp-pppoe.so") || !strings.Contains(ppp.ChapSecrets, `"ispuser" * "isppass" *`) {
		t.Fatalf("missing PPPoE peer or chap-secrets: %+v", ppp)
	}

	dm := RenderDnsmasq(cfg)
	for _, want := range []string{"dhcp-range=set:lan1,10.10.10.100,10.10.10.199,12h", "dhcp-host=aa:bb:cc:dd:ee:01,10.10.10.50,nas", "cname=gw.lan,router.lan"} {
		if !strings.Contains(dm, want) {
			t.Fatalf("dnsmasq missing %q:\n%s", want, dm)
		}
	}

	dd := RenderDnsdist(cfg)
	if !strings.Contains(dd, `setLocal("127.0.0.1:5354")`) || !strings.Contains(dd, `127.0.0.1:5335`) {
		t.Fatalf("invalid dnsdist config:\n%s", dd)
	}

	nft := RenderNftables(cfg)
	if !strings.Contains(nft, `oifname "enp3s0" ip saddr 10.10.10.0/24 return`) || !strings.Contains(nft, `oifname "ppp*" ip saddr 10.10.10.1/24 masquerade`) {
		t.Fatalf("nftables missing custom NAT exempt or ppp masquerade:\n%s", nft)
	}
}

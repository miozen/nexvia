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

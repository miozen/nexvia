package adapter

import (
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func TestRenderCustomPathsGroupsAndInheritDefault(t *testing.T) {
	cfg := domain.BaseConfig{
		WANs: []domain.WANConfig{{Name: "wan0", Interface: "enp1s0", Mode: domain.WANModeDHCP, RouteTable: 101}},
		LANs: []domain.LANConfig{{Name: "lan0", BridgeName: "br-lan0", CIDR: "10.10.10.1/24", Members: []string{"enp2s0"}, IsManagement: true}},
		Objects: domain.ObjectCatalog{
			IPGroups: map[string][]string{
				"vip_hosts": {"10.10.10.20/32", "10.10.10.30-10.10.10.35"},
				"empty_grp": {},
				"dst_dual":  {"1.1.1.0/24", "2606:4700::/32"},
			},
		},
		Policy: domain.PolicyConfig{
			EnableLevel1CNv4: true,
			EnableLevel1CNv6: true,
			CustomPaths: []domain.CustomPathRule{
				{Name: "empty-should-not-match", SrcGroup: "empty_grp", Action: "proxy_tun", Enabled: true},
				{Name: "inherit-vip", SrcGroup: "vip_hosts", DstGroup: "dst_dual", Action: "inherit_default", Enabled: true},
				{Name: "direct-v6", DstCIDR: "2001:4860::/32", Action: "direct_wan", Enabled: true},
			},
		},
	}

	nft := RenderNftablesWithHandoff(cfg, true, false)
	if !strings.Contains(nft, `iifname "br-lan0" ip saddr 10.10.10.20/32 ip daddr 1.1.1.0/24 goto level1_mark_v4`) {
		t.Fatalf("expected inherit_default v4 to emit goto level1_mark_v4:\n%s", nft)
	}
	if !strings.Contains(nft, `iifname "br-lan0" ip saddr 10.10.10.30-10.10.10.35 ip daddr 1.1.1.0/24 goto level1_mark_v4`) {
		t.Fatalf("expected IP range member in custom path:\n%s", nft)
	}
	if !strings.Contains(nft, `ip6 daddr 2001:4860::/32 accept`) {
		t.Fatalf("expected direct_wan v6 rule:\n%s", nft)
	}
	// Empty group must NOT emit an unconditional mark rule
	if strings.Contains(nft, `iifname "br-lan0"  meta mark set 0x10`) {
		t.Fatalf("empty group emitted match-all rule:\n%s", nft)
	}
}

func TestExpandRangeToCIDRsForLineRules(t *testing.T) {
	got := expandRangeToCIDRs("10.10.10.10-10.10.10.15")
	want := []string{"10.10.10.10/31", "10.10.10.12/30"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("expandRangeToCIDRs = %v, want %v", got, want)
	}
}

func TestRenderPOL03AndPOL04WithAllObjectTypes(t *testing.T) {
	cfg := domain.BaseConfig{
		WANs: []domain.WANConfig{{Name: "wan1", Interface: "enp1s0", Mode: domain.WANModeDHCP, RouteTable: 201}},
		LANs: []domain.LANConfig{{Name: "lan1", BridgeName: "br_lan1", CIDR: "10.10.10.1/24", Members: []string{"enp2s0"}, IsManagement: true}},
		Objects: domain.ObjectCatalog{
			Devices:        []domain.DeviceEntry{{Name: "nas", IP: "10.10.10.80", MAC: "aa:bb:cc:dd:ee:01"}},
			DeviceGroups:   map[string][]string{"servers": {"nas"}},
			MACGroups:      map[string][]string{"mac_grp": {"aa:bb:cc:dd:ee:02"}},
			PortGroups:     map[string][]string{"https_ports": {"tcp:443", "udp:443"}},
			ProtocolGroups: map[string][]string{"web_proto": {"tcp", "udp"}},
			TimeGroups:     []domain.TimeGroup{{Name: "night", Days: []string{"Mon"}, StartTime: "22:00", EndTime: "06:00"}},
		},
		Policy: domain.PolicyConfig{
			EnableLevel1CNv4: true,
			DefaultWAN:       "wan1",
			LineRules: []domain.LineRule{
				{Name: "unicom", DstIPList: "cu_ipv4", TargetWAN: "wan1", Strict: false},
			},
			CustomPaths: []domain.CustomPathRule{
				{
					Name:           "rich-rule",
					SrcDeviceGroup: "servers",
					SrcMACGroup:    "mac_grp",
					DstIPList:      "cu_ipv4",
					PortGroup:      "https_ports",
					ProtocolGroup:  "web_proto",
					TimeGroup:      "night",
					Action:         "direct_wan",
					Enabled:        true,
				},
			},
		},
	}

	nft := RenderNftablesWithHandoff(cfg, true, true)
	for _, want := range []string{
		"set iplist_cu_ipv4_v4",
		"chain prerouting_line_mark",
		"ip daddr @iplist_cu_ipv4_v4 meta mark set 0x20c9 accept",
		`ether saddr aa:bb:cc:dd:ee:02`,
		`ip saddr 10.10.10.80`,
		`ip daddr @iplist_cu_ipv4_v4`,
		`tcp dport { 443 }`,
		`udp dport { 443 }`,
		`meta day { "Monday" } meta hour >= "22:00"`,
		`meta day { "Tuesday" } meta hour < "06:00"`,
	} {
		if !strings.Contains(nft, want) {
			t.Fatalf("expected nftables to contain %q, got:\n%s", want, nft)
		}
	}

	netd := RenderNetworkd(cfg)
	foundFwmark := false
	for _, content := range netd {
		if strings.Contains(content, "FirewallMark=8393") && strings.Contains(content, "Table=201") {
			foundFwmark = true
		}
	}
	if !foundFwmark {
		t.Fatalf("expected systemd-networkd to emit FirewallMark=8393 for POL-03 DstIPList rule")
	}
}

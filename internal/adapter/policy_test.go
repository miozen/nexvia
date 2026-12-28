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

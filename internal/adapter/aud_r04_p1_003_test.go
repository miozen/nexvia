package adapter

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

type fakeHandoffRunner struct {
	linkUp bool
	v4Rt   string
	v6Rt   string
}

func (f fakeHandoffRunner) LookPath(file string) (string, error) { return "/usr/sbin/" + file, nil }

func (f fakeHandoffRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	cmd := name + " " + strings.Join(args, " ")
	switch cmd {
	case "ip link show dev px_in":
		if !f.linkUp {
			return nil, fmt.Errorf("Device px_in does not exist")
		}
		return []byte("5: px_in: <POINTOPOINT,MULTICAST,NOARP,UP,LOWER_UP> mtu 1500"), nil
	case "ip -4 route show table 100":
		return []byte(f.v4Rt), nil
	case "ip -6 route show table 100":
		return []byte(f.v6Rt), nil
	}
	return nil, nil
}

func TestAUDP1003PerFamilyDeliverabilityAndStrictProxyFailClosed(t *testing.T) {
	v4, v6 := ProbeProxyHandoffDeliverability(context.Background(), fakeHandoffRunner{
		linkUp: true,
		v4Rt:   "default dev px_in scope link\n",
		v6Rt:   "",
	})
	if !v4 || v6 {
		t.Fatalf("expected v4=true v6=false, got v4=%v v6=%v", v4, v6)
	}

	v4Down, v6Down := ProbeProxyHandoffDeliverability(context.Background(), fakeHandoffRunner{linkUp: false})
	if v4Down || v6Down {
		t.Fatalf("expected both false when px_in absent, got v4=%v v6=%v", v4Down, v6Down)
	}

	cfg := domain.BaseConfig{
		WANs: []domain.WANConfig{{Name: "wan0", Interface: "enp1s0", Mode: domain.WANModeDHCP, RouteTable: 101}},
		LANs: []domain.LANConfig{{Name: "lan0", BridgeName: "br-lan0", CIDR: "192.168.10.1/24", Members: []string{"enp2s0"}}},
		Policy: domain.PolicyConfig{
			EnableLevel1CNv4: true,
			EnableLevel1CNv6: true,
			CustomPaths: []domain.CustomPathRule{
				{Name: "cp1", Enabled: true, SrcCIDR: "192.168.10.50/32", Action: "strict_proxy"},
				{Name: "cp2", Enabled: true, SrcCIDR: "fd00::50/128", Action: "strict_proxy"},
			},
		},
	}

	// v4 deliverable, v6 NOT deliverable -> v4 gets mark 0x10, v6 strict_proxy MUST drop (fail-closed)
	nft := RenderNftablesWithHandoff(cfg, true, false)
	if !strings.Contains(nft, "ip saddr 192.168.10.50/32 meta mark set 0x10 accept") {
		t.Fatalf("expected v4 strict_proxy mark when v4 deliverable:\n%s", nft)
	}
	if !strings.Contains(nft, "ip6 saddr fd00::50/128 drop") {
		t.Fatalf("AUD-P1-003 violation: v6 strict_proxy must fail-closed (drop) when v6 not deliverable:\n%s", nft)
	}
	if strings.Contains(nft, "level1_mark_v6") {
		t.Fatalf("expected level1_mark_v6 omitted when v6 not deliverable")
	}
}

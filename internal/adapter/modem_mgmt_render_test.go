package adapter

import (
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func TestRenderModemMgmtSingleIPAddressAndTunnelExempt(t *testing.T) {
	cfg := domain.BaseConfig{
		Version: 1,
		WANs: []domain.WANConfig{
			{
				Name:          "wan1",
				Interface:     "enp1s0",
				Mode:          domain.WANModePPPoE,
				PPPoEUser:     "testuser",
				PPPoEPass:     "testpass",
				MTU:           1492,
				MSSClamp:      1452,
				RouteTable:    201,
				ModemMgmtCIDR: "192.168.1.1",
			},
		},
		LANs: []domain.LANConfig{
			{
				Name:         "lan1",
				BridgeName:   "br_lan1",
				Members:      []string{"enp2s0"},
				CIDR:         "10.10.10.1/24",
				IsManagement: true,
			},
		},
		Policy: domain.PolicyConfig{
			DefaultWAN:        "wan1",
			PreserveNAT66Zero: true,
			DisableBridgeNF:   true,
		},
		Security: domain.SecurityConfig{
			WANDefaultDrop:   true,
			CrossLANIsolated: true,
		},
	}

	netFiles := RenderNetworkd(cfg)
	wanFile := netFiles["25-nexvia-wan-wan1.network"]
	if !strings.Contains(wanFile, "Address=192.168.1.254/24") {
		t.Fatalf("expected WAN carrier to receive non-conflicting Address=192.168.1.254/24, got:\n%s", wanFile)
	}
	if strings.Contains(wanFile, "Address=192.168.1.1") {
		t.Fatalf("WAN carrier must NOT steal modem IP 192.168.1.1:\n%s", wanFile)
	}

	nft := RenderNftables(cfg)
	if !strings.Contains(nft, "ip daddr 192.168.1.0/24 accept") {
		t.Fatalf("expected prerouting_divert to explicitly exempt modem subnet 192.168.1.0/24")
	}
}

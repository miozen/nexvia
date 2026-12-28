package adapter

import (
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func TestRenderStaticRoutesDisabledOnLinkAndPPPoE(t *testing.T) {
	cfg := domain.BaseConfig{
		Version: 1,
		WANs: []domain.WANConfig{
			{Name: "wan1", Interface: "enp0s3", Mode: domain.WANModePPPoE, RouteTable: 101, ModemMgmtCIDR: "192.168.1.2/24"},
		},
		LANs: []domain.LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", Members: []string{"enp0s6"}, CIDR: "10.10.10.1/24", IsManagement: true},
		},
		StaticRoutes: []domain.StaticRoute{
			{Name: "enabled-gw", Destination: "192.168.50.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100},
			{Name: "disabled-gw", Destination: "192.168.51.0/24", Gateway: "10.10.10.253", Interface: "br_lan1", Metric: 100, Disabled: true},
			{Name: "onlink-v4", Destination: "172.20.0.0/24", Interface: "br_lan1", Metric: 0},
			{Name: "ipv6-ll", Destination: "fd00:50::/64", Gateway: "fe80::1", Interface: "br_lan1", Metric: 120},
			{Name: "ipv6-onlink", Destination: "fd00:51::/64", Interface: "br_lan1", Metric: 0},
			{Name: "ppp-route", Destination: "198.18.0.0/24", Interface: "nxppp101", Metric: 80},
			{Name: "modem-route", Destination: "192.168.100.0/24", Gateway: "192.168.1.1", Interface: "enp0s3", Metric: 90},
		},
		Policy:   domain.PolicyConfig{DefaultWAN: "wan1"},
		Security: domain.SecurityConfig{WANDefaultDrop: true},
		DNS: domain.BaseDNSConfig{
			LocalDomain: "lan",
			ListenAddrs: []string{"10.10.10.1"},
			Upstreams:   []domain.UpstreamDNS{{Name: "u1", Address: "1.1.1.1", Port: 53}},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
	files := RenderNetworkd(cfg)

	lan := files["20-nexvia-br_lan1.network"]
	if !strings.Contains(lan, "[Route]\nDestination=192.168.50.0/24\nGateway=10.10.10.254\nMetric=100\n") {
		t.Fatalf("missing enabled IPv4 gateway route:\n%s", lan)
	}
	if strings.Contains(lan, "192.168.51.0/24") {
		t.Fatalf("disabled static route must not be rendered:\n%s", lan)
	}
	if !strings.Contains(lan, "[Route]\nDestination=172.20.0.0/24\nScope=link\n") {
		t.Fatalf("missing IPv4 on-link Scope=link route:\n%s", lan)
	}
	if !strings.Contains(lan, "[Route]\nDestination=fd00:50::/64\nGateway=fe80::1\nMetric=120\n") {
		t.Fatalf("missing IPv6 link-local gateway route:\n%s", lan)
	}
	if !strings.Contains(lan, "[Route]\nDestination=fd00:51::/64\n") || strings.Contains(lan, "Destination=fd00:51::/64\nScope=link") {
		t.Fatalf("unexpected IPv6 on-link rendering:\n%s", lan)
	}

	ppp := files["26-nexvia-ppp-wan1.network"]
	if !strings.Contains(ppp, "[Route]\nDestination=198.18.0.0/24\nScope=link\nMetric=80\n") {
		t.Fatalf("missing PPPoE session static route:\n%s", ppp)
	}
	wan := files["25-nexvia-wan-wan1.network"]
	if !strings.Contains(wan, "[Route]\nDestination=192.168.100.0/24\nGateway=192.168.1.1\nMetric=90\n") {
		t.Fatalf("missing PPPoE modem static route:\n%s", wan)
	}
}

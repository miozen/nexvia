package domain

import (
	"strings"
	"testing"
)

func baseStaticRouteConfig() BaseConfig {
	return BaseConfig{
		Version: 1,
		WANs: []WANConfig{
			{Name: "wan1", Interface: "enp0s3", Mode: WANModeDHCP, RouteTable: 101},
			{Name: "wan2", Interface: "enp0s4", Mode: WANModeStatic, StaticCIDR: "198.51.100.2/24", Gateway: "198.51.100.1", RouteTable: 102},
			{Name: "wan3", Interface: "enp0s5", Mode: WANModePPPoE, RouteTable: 103, ModemMgmtCIDR: "192.168.1.2/24"},
		},
		LANs: []LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", Members: []string{"enp0s6"}, CIDR: "10.10.10.1/24", ExtraCIDRs: []string{"10.10.11.1/24"}, IsManagement: true},
			{Name: "lan2", BridgeName: "br_lan2", Members: []string{"enp0s7"}, CIDR: "10.10.20.1/24"},
		},
		Policy:   PolicyConfig{DefaultWAN: "wan1"},
		Security: SecurityConfig{WANDefaultDrop: true},
		DNS: BaseDNSConfig{
			LocalDomain: "lan",
			ListenAddrs: []string{"10.10.10.1"},
			Upstreams:   []UpstreamDNS{{Name: "u1", Address: "1.1.1.1", Port: 53}},
		},
	}
}

func TestStaticRouteValidationValidCases(t *testing.T) {
	cfg := baseStaticRouteConfig()
	cfg.StaticRoutes = []StaticRoute{
		{Name: "downstream-a", Destination: "192.168.50.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100, Remark: "subrouter"},
		{Name: "downstream-a-backup", Destination: "192.168.50.0/24", Gateway: "10.10.20.254", Interface: "br_lan2", Metric: 200},
		{Name: "overlap-more-specific", Destination: "192.168.50.128/25", Gateway: "10.10.11.254", Interface: "br_lan1", Metric: 100},
		{Name: "onlink-v4", Destination: "172.20.0.0/24", Interface: "br_lan2", Metric: 0},
		{Name: "ipv6-ll-gw", Destination: "fd00:50::/64", Gateway: "fe80::1", Interface: "br_lan1", Metric: 120},
		{Name: "ipv6-onlink", Destination: "fd00:51::/64", Interface: "br_lan2", Metric: 0},
		{Name: "wan-static-gw", Destination: "203.0.113.0/24", Gateway: "198.51.100.254", Interface: "enp0s4", Metric: 50},
		{Name: "pppoe-session", Destination: "198.18.0.0/24", Interface: "nxppp103", Metric: 80},
		{Name: "pppoe-modem", Destination: "192.168.100.0/24", Gateway: "192.168.1.1", Interface: "enp0s5", Metric: 90},
		{Name: "disabled-default", Destination: "0.0.0.0/0", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100, Disabled: true},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid static routes, got: %v", err)
	}
}

func TestStaticRouteValidationRejections(t *testing.T) {
	cases := []struct {
		name    string
		route   []StaticRoute
		wantErr string
	}{
		{
			name:    "non-canonical host bits",
			route:   []StaticRoute{{Destination: "192.168.50.1/24", Gateway: "10.10.10.254", Interface: "br_lan1"}},
			wantErr: "normalized network CIDR",
		},
		{
			name:    "manual ipv4 default conflict",
			route:   []StaticRoute{{Destination: "0.0.0.0/0", Gateway: "10.10.10.254", Interface: "br_lan1"}},
			wantErr: "D79/R08 conflict",
		},
		{
			name:    "manual ipv6 default conflict",
			route:   []StaticRoute{{Destination: "::/0", Gateway: "fe80::1", Interface: "br_lan1"}},
			wantErr: "D79/R08 conflict",
		},
		{
			name:    "missing interface",
			route:   []StaticRoute{{Destination: "192.168.60.0/24", Gateway: "10.10.10.254"}},
			wantErr: "explicit outgoing interface",
		},
		{
			name:    "unknown interface",
			route:   []StaticRoute{{Destination: "192.168.60.0/24", Gateway: "10.10.10.254", Interface: "br_missing"}},
			wantErr: "unknown outgoing interface",
		},
		{
			name:    "self router IP gateway loop",
			route:   []StaticRoute{{Destination: "192.168.60.0/24", Gateway: "10.10.10.1", Interface: "br_lan1"}},
			wantErr: "routing loop",
		},
		{
			name:    "gateway outside LAN subnet",
			route:   []StaticRoute{{Destination: "192.168.60.0/24", Gateway: "10.10.20.254", Interface: "br_lan1"}},
			wantErr: "outside LAN",
		},
		{
			name:    "connected subnet duplicate",
			route:   []StaticRoute{{Destination: "10.10.10.0/24", Gateway: "10.10.10.254", Interface: "br_lan1"}},
			wantErr: "directly connected subnet",
		},
		{
			name:    "negative metric",
			route:   []StaticRoute{{Destination: "192.168.60.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: -1}},
			wantErr: "invalid metric",
		},
		{
			name:    "family mismatch",
			route:   []StaticRoute{{Destination: "fd00:60::/64", Gateway: "10.10.10.254", Interface: "br_lan1"}},
			wantErr: "invalid static route gateway",
		},
		{
			name: "same destination same effective metric ECMP conflict",
			route: []StaticRoute{
				{Name: "r1", Destination: "192.168.60.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 0},
				{Name: "r2", Destination: "192.168.60.0/24", Gateway: "10.10.20.254", Interface: "br_lan2", Metric: 1024},
			},
			wantErr: "ECMP is not supported",
		},
		{
			name: "exact duplicate",
			route: []StaticRoute{
				{Name: "r1", Destination: "192.168.60.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100},
				{Name: "r2", Destination: "192.168.60.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100, Disabled: true},
			},
			wantErr: "duplicate static route",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseStaticRouteConfig()
			cfg.StaticRoutes = tc.route
			err := cfg.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestManagementStaticRouteHighRiskDetection(t *testing.T) {
	prev := baseStaticRouteConfig()
	next := baseStaticRouteConfig()

	// Non-management subnet route is not high-risk
	next.StaticRoutes = []StaticRoute{
		{Name: "other", Destination: "192.168.90.0/24", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100},
	}
	if hi, _ := IsHighRiskChange(prev, next); hi {
		t.Fatal("unrelated static route must not trigger management high-risk")
	}

	// Route overlapping management LAN 10.10.10.0/24 triggers 120s trial apply
	next.StaticRoutes = append(next.StaticRoutes, StaticRoute{
		Name: "mgmt-sub", Destination: "10.10.10.128/25", Gateway: "10.10.10.254", Interface: "br_lan1", Metric: 100,
	})
	if hi, reason := IsHighRiskChange(prev, next); !hi || !strings.Contains(reason, "static route") {
		t.Fatalf("expected management static route high-risk, got hi=%v reason=%q", hi, reason)
	}
}

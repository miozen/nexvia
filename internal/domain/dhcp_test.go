package domain

import "testing"

func TestDHCPSafetyValidation(t *testing.T) {
	base := func() LANConfig {
		return LANConfig{Name: "lan1", CIDR: "10.10.10.1/24", ExtraCIDRs: []string{"10.10.11.1/24"}, DHCPEnabled: true, DHCPStart: "10.10.10.100", DHCPEnd: "10.10.10.199", DHCPLeaseTime: "12h",
			DHCPPools:      []DHCPPool{{Start: "10.10.11.100", End: "10.10.11.199"}},
			DHCPExclusions: []string{"10.10.10.120-10.10.10.130"},
			StaticLeases:   []DHCPStaticLease{{MAC: "02:00:00:00:00:01", IP: "10.10.10.140"}}}
	}
	if err := ValidateDHCP(base()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*LANConfig)
	}{
		{"gateway", func(l *LANConfig) { l.DHCPStart = "10.10.10.1" }},
		{"broadcast", func(l *LANConfig) { l.DHCPEnd = "10.10.10.255" }},
		{"overlap", func(l *LANConfig) { l.DHCPPools[0].Start = "10.10.10.150"; l.DHCPPools[0].End = "10.10.10.210" }},
		{"duplicate", func(l *LANConfig) {
			l.StaticLeases = append(l.StaticLeases, DHCPStaticLease{MAC: "02:00:00:00:00:02", IP: "10.10.10.140"})
		}},
		{"lease", func(l *LANConfig) { l.DHCPLeaseTime = "1s" }},
		{"allow", func(l *LANConfig) { l.DHCPAccessMode = "allow" }},
		{"injection", func(l *LANConfig) {
			l.DHCPPrimary.Options = []DHCPOption{{Code: 15, Value: "example.net\ndhcp-ignore=tag:lan1"}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := base()
			tc.change(&l)
			if ValidateDHCP(l) == nil {
				t.Fatal("accepted unsafe configuration")
			}
		})
	}
}

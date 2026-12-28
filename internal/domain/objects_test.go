package domain

import (
	"strings"
	"testing"
)

func TestObjectCatalogValidationValidCases(t *testing.T) {
	cat := ObjectCatalog{
		Devices: []DeviceEntry{
			{Name: "nas-01", MAC: "aa:bb:cc:dd:ee:01", IP: "10.10.10.50", Group: "servers", Remark: "Home NAS"},
			{Name: "laptop-v6", MAC: "aa:bb:cc:dd:ee:02", IP: "fd00:10::50"},
		},
		DeviceGroups: map[string][]string{
			"servers": {"nas-01"},
			"empty":   {},
		},
		IPGroups: map[string][]string{
			"mixed-net": {"10.10.10.100/32", "10.10.10.10-10.10.10.20", "fd00:10::/64", "fd00:10::1-fd00:10::10"},
		},
		MACGroups: map[string][]string{
			"trusted-mac": {"aa:bb:cc:dd:ee:01", "AA-BB-CC-DD-EE-02"},
		},
		DomainGroups: map[string][]string{
			"corp": {"example.com", ".sub.example.org", "*.cdn.example.net"},
		},
		PortGroups: map[string][]string{
			"web": {"80", "443", "tcp:8000-8080", "udp:53", "both:8443"},
		},
		ProtocolGroups: map[string][]string{
			"std": {"tcp", "udp", "icmp", "icmpv6", "47"},
		},
		TimeGroups: []TimeGroup{
			{Name: "night", Days: []string{"Mon", "Tue", "Wed", "Thu", "Fri"}, StartTime: "22:00", EndTime: "06:00", ValidFrom: "2026-01-01", ValidTo: "2026-12-31", Remark: "Quiet hours"},
		},
	}
	if err := cat.Validate(); err != nil {
		t.Fatalf("expected valid ObjectCatalog, got: %v", err)
	}
}

func TestObjectCatalogValidationRejections(t *testing.T) {
	cases := []struct {
		name    string
		cat     ObjectCatalog
		wantErr string
	}{
		{
			name:    "duplicate device",
			cat:     ObjectCatalog{Devices: []DeviceEntry{{Name: "d1"}, {Name: "d1"}}},
			wantErr: "duplicate device name",
		},
		{
			name:    "invalid ip range reversed",
			cat:     ObjectCatalog{IPGroups: map[string][]string{"g": {"10.10.10.20-10.10.10.10"}}},
			wantErr: "invalid IP range",
		},
		{
			name:    "invalid ip range mixed family",
			cat:     ObjectCatalog{IPGroups: map[string][]string{"g": {"10.10.10.1-fd00::1"}}},
			wantErr: "invalid IP range",
		},
		{
			name:    "domain url rejected",
			cat:     ObjectCatalog{DomainGroups: map[string][]string{"g": {"https://example.com/path"}}},
			wantErr: "not URL",
		},
		{
			name:    "domain mid wildcard rejected",
			cat:     ObjectCatalog{DomainGroups: map[string][]string{"g": {"a.*.example.com"}}},
			wantErr: "invalid domain",
		},
		{
			name:    "icmp port prefix rejected",
			cat:     ObjectCatalog{PortGroups: map[string][]string{"g": {"icmp:8"}}},
			wantErr: "invalid port protocol prefix",
		},
		{
			name:    "time group equal start end rejected",
			cat:     ObjectCatalog{TimeGroups: []TimeGroup{{Name: "t1", Days: []string{"Mon"}, StartTime: "10:00", EndTime: "10:00"}}},
			wantErr: "cannot be identical",
		},
		{
			name:    "time group invalid date order",
			cat:     ObjectCatalog{TimeGroups: []TimeGroup{{Name: "t1", Days: []string{"Mon"}, StartTime: "08:00", EndTime: "18:00", ValidFrom: "2026-12-31", ValidTo: "2026-01-01"}}},
			wantErr: "is after valid_to",
		},
		{
			name:    "time group invalid weekday",
			cat:     ObjectCatalog{TimeGroups: []TimeGroup{{Name: "t1", Days: []string{"Funday"}, StartTime: "08:00", EndTime: "18:00"}}},
			wantErr: "invalid weekday",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cat.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

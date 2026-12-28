package domain

import "testing"

func TestDNSValidationRefinements(t *testing.T) {
	base := BaseDNSConfig{
		LocalDomain: "home.arpa",
		ListenAddrs: []string{"10.10.10.1"},
		Upstreams: []UpstreamDNS{
			{Name: "cf-dot", Group: "default", Address: "1.1.1.1", Port: 853, Protocol: "dot", TLSName: "cloudflare-dns.com", IsPrimary: true},
		},
		LocalRecords: []LocalDNSRecord{
			{Name: "nas.home.arpa", Type: "A", Value: "10.10.10.80"},
			{Name: "nas.home.arpa", Type: "AAAA", Value: "fd00:10::80"},
			{Name: "alias.home.arpa", Type: "CNAME", Value: "nas.home.arpa"},
		},
		NoPlaintextFallback: true,
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("expected valid DNS config, got: %v", err)
	}

	// Duplicate upstream in same group rejected
	dupUp := base
	dupUp.Upstreams = append(append([]UpstreamDNS{}, base.Upstreams...),
		UpstreamDNS{Name: "cf-dot-dup", Group: "default", Address: "1.1.1.1", Port: 853, Protocol: "dot", TLSName: "cloudflare-dns.com"})
	if err := dupUp.Validate(); err == nil {
		t.Fatalf("expected duplicate upstream in same group to be rejected")
	}

	// CNAME conflict with existing A record rejected
	cnameConflict := base
	cnameConflict.LocalRecords = append(append([]LocalDNSRecord{}, base.LocalRecords...),
		LocalDNSRecord{Name: "nas.home.arpa", Type: "CNAME", Value: "other.home.arpa"})
	if err := cnameConflict.Validate(); err == nil {
		t.Fatalf("expected CNAME conflicting with A record to be rejected")
	}

	// Duplicate exact local record rejected
	dupRec := base
	dupRec.LocalRecords = append(append([]LocalDNSRecord{}, base.LocalRecords...),
		LocalDNSRecord{Name: "nas.home.arpa", Type: "A", Value: "10.10.10.80"})
	if err := dupRec.Validate(); err == nil {
		t.Fatalf("expected duplicate local record to be rejected")
	}

	// Invalid local_domain with delimiter rejected
	badDomain := base
	badDomain.LocalDomain = "home.arpa/bad"
	if err := badDomain.Validate(); err == nil {
		t.Fatalf("expected invalid local_domain to be rejected")
	}
}

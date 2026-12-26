package dnsassociation

import (
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestTTLAndClientSharedAddress(t *testing.T) {
	now := time.Now()
	a := New(100)
	client := Client{"br_lan1", netip.MustParseAddr("10.10.10.2")}
	other := Client{"br_lan1", netip.MustParseAddr("10.10.10.3")}
	ip := netip.MustParseAddr("8.8.4.11")
	observe := func(c Client, name string, direct bool, ttl uint32) {
		t.Helper()
		if err := a.Observe(now, Response{c, name, 1, direct, []Observation{{ip, ttl}}}); err != nil {
			t.Fatal(err)
		}
	}
	observe(client, "direct.example", true, 30)
	if got := a.Grants(now)[Key{client, ip}]; !got.Equal(now.Add(30 * time.Second)) {
		t.Fatal("incorrect TTL", got)
	}
	observe(other, "different.example", false, 60)
	if len(a.Grants(now)) != 1 {
		t.Fatal("another client's resolution affected direct grant")
	}
	observe(client, "different.example", false, 10)
	if len(a.Grants(now)) != 0 {
		t.Fatal("shared IP conflict permitted direct grant")
	}
	if len(a.Grants(now.Add(11*time.Second))) != 1 {
		t.Fatal("conflict did not expire")
	}
	if len(a.Grants(now.Add(31*time.Second))) != 0 {
		t.Fatal("grant did not expire")
	}
	now = now.Add(time.Minute)
	observe(client, "direct.example", true, 30)
	observe(client, "direct.example", true, 0)
	if len(a.Grants(now)) != 0 {
		t.Fatal("zero TTL retained grant")
	}
}

func TestCrossFamilyUnknownSource(t *testing.T) {
	a := New(10)
	now := time.Now()
	if err := a.Observe(now, Response{Client{"br_lan1", netip.MustParseAddr("10.10.10.2")}, "v6.example", 28, true, []Observation{{netip.MustParseAddr("2001:db8::1"), 30}}}); err != nil {
		t.Fatal(err)
	}
	if len(a.Grants(now)) != 0 {
		t.Fatal("unknown IPv6 source received authorization")
	}
}

func TestChangedAnswerAndCapacityFailure(t *testing.T) {
	a := New(1)
	now := time.Now()
	client := Client{"br_lan1", netip.MustParseAddr("10.10.10.2")}
	old := netip.MustParseAddr("8.8.4.11")
	newIP := netip.MustParseAddr("8.8.4.12")
	if err := a.Observe(now, Response{client, "direct.example", 1, true, []Observation{{old, 30}}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Observe(now, Response{client, "direct.example", 1, true, []Observation{{newIP, 20}}}); err != nil {
		t.Fatal(err)
	}
	grants := a.Grants(now)
	if len(grants) != 1 || !grants[Key{client, newIP}].Equal(now.Add(20*time.Second)) {
		t.Fatal("old answer survived refresh", grants)
	}
	if err := a.Observe(now, Response{client, "other.example", 1, false, []Observation{{newIP, 20}}}); err == nil {
		t.Fatal("expected capacity failure")
	}
	if len(a.Grants(now)) != 0 {
		t.Fatal("capacity failure retained grants")
	}
}

func TestKernelTransactionGateAndTTL(t *testing.T) {
	now := time.Now()
	key := Key{Client{"br_lan1", netip.MustParseAddr("10.10.10.2")}, netip.MustParseAddr("8.8.4.11")}
	grants := map[Key]time.Time{key: now.Add(999*time.Millisecond + 999*time.Microsecond)}
	batch, err := KernelTransaction(now, grants, true)
	if err != nil || !strings.Contains(batch, `"br_lan1" . 10.10.10.2 . 8.8.4.11 timeout 999ms`) || !strings.Contains(batch, "ipv4 timeout 2s") {
		t.Fatal(batch, err)
	}
	batch, err = KernelTransaction(now, grants, false)
	if err != nil || strings.Contains(batch, "add element") {
		t.Fatal("failed state armed kernel authorization", batch, err)
	}
}

func TestDecodeAuthority(t *testing.T) {
	identify := func(source, listener netip.Addr) (Client, bool) {
		return Client{"br_lan1", source}, listener == netip.MustParseAddr("10.10.10.1")
	}
	direct := func(domain string) bool { return domain == "direct.example" }
	r, err := Decode([]byte("10.10.10.2\t10.10.10.1\tDIRECT.Example.\t1\t8.8.4.11\t30"), identify, direct)
	if err != nil || !r.Direct || r.Client.LAN != "br_lan1" || len(r.Answers) != 1 || r.Answers[0].TTL != 30 {
		t.Fatal(r, err)
	}
	if _, err := Decode([]byte("10.10.10.2\t10.10.20.1\tdirect.example.\t1\t8.8.4.11\t30"), identify, direct); err == nil {
		t.Fatal("unknown listener accepted")
	}
}

func TestZeroTTLNonDirectClosesSharedAddress(t *testing.T) {
	a := New(10)
	now := time.Now()
	client := Client{"br_lan1", netip.MustParseAddr("10.10.10.2")}
	ip := netip.MustParseAddr("8.8.4.11")
	for _, response := range []Response{
		{client, "ordinary.example", 1, false, []Observation{{ip, 0}}},
		{client, "direct.example", 1, true, []Observation{{ip, 30}}},
	} {
		if err := a.Observe(now, response); err != nil {
			t.Fatal(err)
		}
	}
	if len(a.Grants(now)) != 0 {
		t.Fatal("known ambiguous shared address granted")
	}
}

func TestUnknownCrossFamilyConflictRevokesExistingGrant(t *testing.T) {
	a := New(10)
	now := time.Now()
	ip := netip.MustParseAddr("2606:4700::1111")
	v6 := Client{"br_lan1", netip.MustParseAddr("2001:db8::2")}
	v4 := Client{"br_lan1", netip.MustParseAddr("10.10.10.2")}
	if err := a.Observe(now, Response{v6, "direct.example", 28, true, []Observation{{ip, 60}}}); err != nil {
		t.Fatal(err)
	}
	if len(a.Grants(now)) != 1 {
		t.Fatal("valid same-family grant missing")
	}
	if err := a.Observe(now, Response{v4, "ordinary.example", 28, false, []Observation{{ip, 10}}}); err != nil {
		t.Fatal(err)
	}
	if len(a.Grants(now)) != 0 {
		t.Fatal("unknown IPv6 identity allowed ambiguous grant")
	}
	if len(a.Grants(now.Add(11*time.Second))) != 1 {
		t.Fatal("expired uncertainty retained")
	}
}

func TestDirectPolicySuffixBoundary(t *testing.T) {
	policy := Policy{Domains: []string{"Example.COM.", "*.other.example"}}
	for _, entry := range []struct {
		name string
		want bool
	}{{"example.com", true}, {"www.example.com", true}, {"notexample.com", false}, {"example.com.evil", false}, {"other.example", false}, {"a.other.example", true}} {
		if got := policy.Direct(entry.name); got != entry.want {
			t.Fatalf("%s: %v", entry.name, got)
		}
	}
}

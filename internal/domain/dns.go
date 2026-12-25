package domain

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// UpstreamDNS models DNS-03.
type UpstreamDNS struct {
	Name      string `json:"name"`
	Address   string `json:"address"`
	Port      int    `json:"port"`
	DoT       bool   `json:"dot"`
	TLSName   string `json:"tls_name,omitempty"`
	IsPrimary bool   `json:"is_primary"`
}

// LocalDNSRecord models DNS-05 (A, AAAA, or CNAME).
type LocalDNSRecord struct {
	Name  string `json:"name"`
	Type  string `json:"type,omitempty"` // A | AAAA | CNAME (optional; defaults to address record)
	Value string `json:"value"`
}

// DNSResolvePolicy models DNS-04 first-match domain resolution rules.
type DNSResolvePolicy struct {
	Name         string `json:"name"`
	Domain       string `json:"domain"`
	Upstream     string `json:"upstream,omitempty"` // optional upstream IP#port
	DirectNFTSet bool   `json:"direct_nftset"`      // populate dom_direct_v4 via --nftset
}

// BaseDNSConfig models DNS-01/03..06 (AppArmor-compliant /etc/unbound/ paths).
type BaseDNSConfig struct {
	LocalDomain         string             `json:"local_domain"` // e.g. "lan"
	ListenAddrs         []string           `json:"listen_addrs"` // Bound strictly to LAN IPs, never 0.0.0.0
	UnboundConfigDir    string             `json:"unbound_config_dir"`
	Upstreams           []UpstreamDNS      `json:"upstreams"`
	LocalRecords        []LocalDNSRecord   `json:"local_records,omitempty"`
	ResolvePolicies     []DNSResolvePolicy `json:"resolve_policies,omitempty"`
	NFTSetDirectDomain  []string           `json:"nftset_direct_domains,omitempty"`
	NoPlaintextFallback bool               `json:"no_plaintext_fallback"`
	RebindProtection    *bool              `json:"rebind_protection,omitempty"` // DNS-06: defaults to true
	EnableDNSSEC        bool               `json:"enable_dnssec,omitempty"`     // DNS-06
	BlockExternalDNS53  bool               `json:"block_external_dns53,omitempty"`
}

func (d BaseDNSConfig) IsRebindProtectionEnabled() bool {
	if d.RebindProtection == nil {
		return true
	}
	return *d.RebindProtection
}

func (d BaseDNSConfig) Validate() error {
	if len(d.ListenAddrs) == 0 {
		return errors.New("dns listen_addrs must specify explicit LAN addresses")
	}
	for _, a := range d.ListenAddrs {
		if addr, err := netip.ParseAddr(a); err != nil || addr.IsUnspecified() || addr.IsMulticast() {
			return fmt.Errorf("invalid DNS listen address %q", a)
		}
	}
	if d.UnboundConfigDir != "" && !strings.HasPrefix(d.UnboundConfigDir, "/etc/unbound") {
		return fmt.Errorf("Debian 13 AppArmor requires unbound_config_dir under /etc/unbound, got %q", d.UnboundConfigDir)
	}
	if len(d.Upstreams) == 0 {
		return errors.New("at least one upstream DNS server is required")
	}
	hasEncrypted := false
	for _, u := range d.Upstreams {
		if address, err := netip.ParseAddr(u.Address); err != nil || address.IsUnspecified() || address.IsMulticast() {
			return fmt.Errorf("invalid DNS upstream address %q", u.Address)
		}
		if u.Port < 1 || u.Port > 65535 {
			return fmt.Errorf("invalid DNS upstream port %d", u.Port)
		}
		if u.DoT {
			hasEncrypted = true
		}
	}
	for _, rp := range d.ResolvePolicies {
		if !validDNSName(rp.Domain) {
			return fmt.Errorf("invalid DNS policy domain %q", rp.Domain)
		}
		if rp.Upstream != "" {
			if _, err := rp.UpstreamAddress(); err != nil {
				return err
			}
		}
	}
	for _, name := range d.NFTSetDirectDomain {
		if !validDNSName(name) {
			return fmt.Errorf("invalid direct DNS domain %q", name)
		}
	}
	for _, rec := range d.LocalRecords {
		if !validDNSName(rec.Name) {
			return fmt.Errorf("invalid local DNS name %q", rec.Name)
		}
		switch strings.ToUpper(rec.Type) {
		case "CNAME":
			if !validDNSName(rec.Value) {
				return fmt.Errorf("invalid CNAME target %q", rec.Value)
			}
		case "", "A", "AAAA":
			a, err := netip.ParseAddr(rec.Value)
			if err != nil || (strings.EqualFold(rec.Type, "A") && !a.Is4()) || (strings.EqualFold(rec.Type, "AAAA") && !a.Is6()) {
				return fmt.Errorf("invalid local DNS address %q", rec.Value)
			}
		default:
			return fmt.Errorf("unsupported local DNS record type %q", rec.Type)
		}
	}
	if d.NoPlaintextFallback && !hasEncrypted {
		return errors.New("N07: no_plaintext_fallback=true requires at least one DoT encrypted upstream")
	}
	return nil
}

// DNS names are emitted into dnsmasq's slash/comma-delimited directives.
// Reject delimiters and whitespace instead of allowing additional directives.
func validDNSName(name string) bool {
	return name != "" && isSafeToken(name) && !strings.ContainsAny(name, "/# ,\t=")
}

func (p DNSResolvePolicy) UpstreamAddress() (netip.Addr, error) {
	raw, port, hasPort := strings.Cut(p.Upstream, "#")
	addr, err := netip.ParseAddr(raw)
	if err != nil || addr.IsUnspecified() || addr.IsMulticast() {
		return netip.Addr{}, fmt.Errorf("invalid DNS policy upstream %q", p.Upstream)
	}
	if hasPort {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return netip.Addr{}, fmt.Errorf("invalid DNS policy upstream port %q", p.Upstream)
		}
	}
	return addr, nil
}

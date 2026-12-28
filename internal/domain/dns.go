package domain

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// UpstreamDNS models DNS-03.
type UpstreamDNS struct {
	Name      string `json:"name"`
	Address   string `json:"address"`
	Port      int    `json:"port"`
	DoT       bool   `json:"dot"`
	Protocol  string `json:"protocol,omitempty"`
	DoHURL    string `json:"doh_url,omitempty"`
	Service   string `json:"service,omitempty"` // explicit optional PaoPaoDNS endpoint
	Group     string `json:"group,omitempty"`   // empty: default scheme for existing records
	Disabled  bool   `json:"disabled,omitempty"`
	TLSName   string `json:"tls_name,omitempty"`
	IsPrimary bool   `json:"is_primary"`
}

// EffectiveProtocol preserves the original boolean-based stored configuration.
func (u UpstreamDNS) EffectiveProtocol() string {
	if u.Protocol != "" {
		return u.Protocol
	}
	if u.DoT {
		return "dot"
	}
	return "udp"
}

func (u UpstreamDNS) Encrypted() bool {
	return u.EffectiveProtocol() == "dot" || u.EffectiveProtocol() == "doh"
}

func (u UpstreamDNS) EffectiveGroup() string {
	if u.Group == "" {
		return "default"
	}
	return u.Group
}

// DoHURLParts uses an explicit bootstrap IP, never a DNS lookup through the
// resolver being configured. The URL provides its authenticated HTTP identity.
func (u UpstreamDNS) DoHURLParts() (host, path string, err error) {
	parsed, err := url.Parse(u.DoHURL)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" ||
		parsed.Path == "" || strings.ContainsAny(parsed.EscapedPath(), "\r\n") {
		return "", "", errors.New("DoH requires an HTTPS URL with a DNS query path")
	}
	port := 443
	if raw := parsed.Port(); raw != "" {
		port, err = strconv.Atoi(raw)
		if err != nil {
			return "", "", err
		}
	}
	if port != u.Port || (u.TLSName != "" && !strings.EqualFold(u.TLSName, parsed.Hostname())) {
		return "", "", errors.New("DoH URL port and TLS identity must match the upstream configuration")
	}
	return parsed.Hostname(), parsed.EscapedPath(), nil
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
	DirectNFTSet bool   `json:"direct_nftset"`      // authorize observed client/name/address associations
}

// BaseDNSConfig models DNS-01/03..06 (AppArmor-compliant /etc/unbound/ paths).
type BaseDNSConfig struct {
	LocalDomain         string             `json:"local_domain"` // e.g. "lan"
	ListenAddrs         []string           `json:"listen_addrs"` // Bound strictly to LAN IPs, never 0.0.0.0
	UnboundConfigDir    string             `json:"unbound_config_dir"`
	Upstreams           []UpstreamDNS      `json:"upstreams"`
	ActiveUpstreamGroup string             `json:"active_upstream_group,omitempty"`
	LocalRecords        []LocalDNSRecord   `json:"local_records,omitempty"`
	ResolvePolicies     []DNSResolvePolicy `json:"resolve_policies,omitempty"`
	NFTSetDirectDomain  []string           `json:"nftset_direct_domains,omitempty"`
	NoPlaintextFallback bool               `json:"no_plaintext_fallback"`
	RebindProtection    *bool              `json:"rebind_protection,omitempty"` // DNS-06: defaults to true
	EnableDNSSEC        bool               `json:"enable_dnssec,omitempty"`     // DNS-06
	BlockExternalDNS53  bool               `json:"block_external_dns53,omitempty"`
}

func (d BaseDNSConfig) EffectiveUpstreamGroup() string {
	if d.ActiveUpstreamGroup == "" {
		return "default"
	}
	return d.ActiveUpstreamGroup
}

func (d BaseDNSConfig) IsRebindProtectionEnabled() bool {
	if d.RebindProtection == nil {
		return true
	}
	return *d.RebindProtection
}

// validateForwardingEndpoints rejects references to the managed DNS chain itself.
// Other local service ports remain available for explicitly selected components.
func (d BaseDNSConfig) validateForwardingEndpoints(local []netip.Addr) error {
	check := func(addr netip.Addr, port int) error {
		addr = addr.Unmap().WithZone("")
		if port != 53 && port != 1053 && port != 5335 && port != 5354 {
			return nil
		}
		if !addr.IsLoopback() {
			found := false
			for _, ip := range local {
				if addr == ip.Unmap().WithZone("") {
					found = true
					break
				}
			}
			if !found {
				return nil
			}
		}
		return fmt.Errorf("DNS forwarding endpoint %s points to the managed DNS chain", netip.AddrPortFrom(addr, uint16(port)))
	}
	for _, upstream := range d.Upstreams {
		addr, err := netip.ParseAddr(upstream.Address)
		if err != nil {
			return err
		}
		if err := check(addr, upstream.Port); err != nil {
			return err
		}
	}
	for _, policy := range d.ResolvePolicies {
		if policy.Upstream == "" {
			continue
		}
		addr, err := policy.UpstreamAddress()
		if err != nil {
			return err
		}
		port := 53
		if _, raw, ok := strings.Cut(policy.Upstream, "#"); ok {
			port, _ = strconv.Atoi(raw)
		}
		if err := check(addr, port); err != nil {
			return err
		}
	}
	return nil
}

func (d BaseDNSConfig) Validate() error {
	if d.LocalDomain != "" && !validDNSName(d.LocalDomain) {
		return fmt.Errorf("invalid local_domain %q", d.LocalDomain)
	}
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
	hasEnabled := false
	seenUpstream := map[string]bool{}
	for _, u := range d.Upstreams {
		if !isSafeToken(u.EffectiveGroup()) || strings.TrimSpace(u.Group) != u.Group || len(u.Group) > 64 {
			return fmt.Errorf("invalid DNS upstream group %q", u.Group)
		}
		if address, err := netip.ParseAddr(u.Address); err != nil || address.IsUnspecified() || address.IsMulticast() {
			return fmt.Errorf("invalid DNS upstream address %q", u.Address)
		}
		if u.Port < 1 || u.Port > 65535 {
			return fmt.Errorf("invalid DNS upstream port %d", u.Port)
		}
		switch u.EffectiveProtocol() {
		case "udp", "tcp", "dot", "doh":
		default:
			return fmt.Errorf("unsupported DNS upstream protocol %q", u.Protocol)
		}
		ukey := fmt.Sprintf("%s|%s|%d|%s|%s", u.EffectiveGroup(), u.Address, u.Port, u.EffectiveProtocol(), u.DoHURL)
		if seenUpstream[ukey] {
			return fmt.Errorf("duplicate DNS upstream %q (%s:%d %s) in group %q", u.Name, u.Address, u.Port, u.EffectiveProtocol(), u.EffectiveGroup())
		}
		seenUpstream[ukey] = true
		if u.Service != "" && u.Service != "paopaodns" {
			return fmt.Errorf("unknown DNS service reference %q", u.Service)
		}
		if u.EffectiveProtocol() == "doh" {
			if _, _, err := u.DoHURLParts(); err != nil {
				return err
			}
		} else if u.DoHURL != "" {
			return errors.New("doh_url requires the DoH protocol")
		}
		if !u.Disabled && u.EffectiveGroup() == d.EffectiveUpstreamGroup() {
			hasEnabled = true
			if u.Encrypted() {
				hasEncrypted = true
			}
		}
	}
	forwardZones := map[string]bool{}
	for _, rp := range d.ResolvePolicies {
		if !validDNSName(rp.Domain) {
			return fmt.Errorf("invalid DNS policy domain %q", rp.Domain)
		}
		if rp.Upstream != "" {
			if _, err := rp.UpstreamAddress(); err != nil {
				return err
			}
			if d.EnableDNSSEC {
				zone := strings.TrimSuffix(strings.ToLower(rp.Domain), ".")
				if zone == "" || strings.ContainsAny(zone, "*\\") || strings.HasPrefix(zone, ".") || forwardZones[zone] {
					return fmt.Errorf("DNSSEC requires unique explicit domain forward zones, got %q", rp.Domain)
				}
				forwardZones[zone] = true
			}
		}
	}
	for _, name := range d.NFTSetDirectDomain {
		if !validDNSName(name) {
			return fmt.Errorf("invalid direct DNS domain %q", name)
		}
	}
	seenRec := map[string]bool{}
	cnameNames := map[string]bool{}
	addrNames := map[string]bool{}
	for _, rec := range d.LocalRecords {
		if !validDNSName(rec.Name) {
			return fmt.Errorf("invalid local DNS name %q", rec.Name)
		}
		normName := strings.TrimSuffix(strings.ToLower(rec.Name), ".")
		typ := strings.ToUpper(rec.Type)
		if typ == "" {
			if strings.Contains(rec.Value, ":") {
				typ = "AAAA"
			} else {
				typ = "A"
			}
		}
		switch typ {
		case "CNAME":
			if !validDNSName(rec.Value) {
				return fmt.Errorf("invalid CNAME target %q", rec.Value)
			}
			if addrNames[normName] || cnameNames[normName] {
				return fmt.Errorf("local DNS CNAME %q conflicts with another record of the same name", rec.Name)
			}
			cnameNames[normName] = true
		case "A", "AAAA":
			a, err := netip.ParseAddr(rec.Value)
			if err != nil || (typ == "A" && !a.Is4()) || (typ == "AAAA" && !a.Is6()) {
				return fmt.Errorf("invalid local DNS address %q", rec.Value)
			}
			if cnameNames[normName] {
				return fmt.Errorf("local DNS record %q conflicts with an existing CNAME", rec.Name)
			}
			addrNames[normName] = true
		default:
			return fmt.Errorf("unsupported local DNS record type %q", rec.Type)
		}
		rkey := fmt.Sprintf("%s|%s|%s", normName, typ, strings.ToLower(strings.TrimSpace(rec.Value)))
		if seenRec[rkey] {
			return fmt.Errorf("duplicate local DNS record %s %s %s", rec.Name, typ, rec.Value)
		}
		seenRec[rkey] = true
	}
	if !hasEnabled {
		return errors.New("at least one DNS upstream in the active group must be enabled")
	}
	if d.NoPlaintextFallback && !hasEncrypted {
		return errors.New("N07: no_plaintext_fallback=true requires at least one DoT or DoH encrypted upstream")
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

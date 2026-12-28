package domain

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"
)

// LineRule models POL-03 strict/fallback WAN routing rules.
type LineRule struct {
	Name      string `json:"name"`
	SrcGroup  string `json:"src_group,omitempty"`
	DstGroup  string `json:"dst_group,omitempty"`
	SrcCIDR   string `json:"src_cidr,omitempty"`
	DstCIDR   string `json:"dst_cidr,omitempty"`
	TargetWAN string `json:"target_wan"`
	Strict    bool   `json:"strict"`
}

// CustomPathRule models POL-04 custom direct/proxy/inherit routing path rules.
type CustomPathRule struct {
	Name     string `json:"name"`
	SrcGroup string `json:"src_group,omitempty"`
	DstGroup string `json:"dst_group,omitempty"`
	SrcCIDR  string `json:"src_cidr,omitempty"`
	DstCIDR  string `json:"dst_cidr,omitempty"`
	Action   string `json:"action"` // direct_wan | proxy_tun | inherit_default
	Enabled  bool   `json:"enabled"`
}

// PolicyConfig models POL-01..06.
type PolicyConfig struct {
	EnableLevel1CNv4     bool             `json:"enable_level1_cn_v4"`
	EnableLevel1CNv6     bool             `json:"enable_level1_cn_v6"`
	DefaultWAN           string           `json:"default_wan"`
	BackupWANs           []string         `json:"backup_wans,omitempty"`
	LineRules            []LineRule       `json:"line_rules,omitempty"`
	CustomPaths          []CustomPathRule `json:"custom_paths,omitempty"`
	EmergencyDirect      bool             `json:"emergency_direct,omitempty"`
	EmergencyDirectUntil string           `json:"emergency_direct_until,omitempty"`
	HostOutbound         string           `json:"host_outbound,omitempty"`   // direct_wan | strict_proxy
	UpdateOutbound       string           `json:"update_outbound,omitempty"` // direct_wan | strict_proxy
	PreserveNAT66Zero    bool             `json:"preserve_nat66_zero"`
	DisableBridgeNF      bool             `json:"disable_bridge_nf"` // bridge-nf-call-iptables=0 for Docker+Hairpin
}

func (p PolicyConfig) Validate(obj ObjectCatalog) error {
	if p.HostOutbound != "" && p.HostOutbound != "direct_wan" && p.HostOutbound != "strict_proxy" {
		return fmt.Errorf("invalid host_outbound %q", p.HostOutbound)
	}
	if p.UpdateOutbound != "" && p.UpdateOutbound != "direct_wan" && p.UpdateOutbound != "strict_proxy" {
		return fmt.Errorf("invalid update_outbound %q", p.UpdateOutbound)
	}
	// The base control plane does not yet enforce a strict proxy for the
	// router's own runtime or installation/update traffic. Refuse the
	// configuration before committing it instead of silently using WAN.
	if p.HostOutbound == "strict_proxy" || p.UpdateOutbound == "strict_proxy" {
		return errors.New("strict_proxy_unavailable: router runtime and installation/update strict proxy enforcement is not available in this base version")
	}
	for _, lr := range p.LineRules {
		for _, raw := range []string{lr.SrcCIDR, lr.DstCIDR} {
			if raw == "" {
				continue
			}
			if _, err := netip.ParsePrefix(raw); err != nil {
				if _, addrErr := netip.ParseAddr(raw); addrErr != nil {
					return fmt.Errorf("line rule %q has invalid IP or CIDR %q", lr.Name, raw)
				}
			}
		}
		if lr.SrcGroup != "" {
			if _, ok := obj.IPGroups[lr.SrcGroup]; !ok {
				return fmt.Errorf("line rule %q references unknown src_group %q", lr.Name, lr.SrcGroup)
			}
		}
		if lr.DstGroup != "" {
			if _, ok := obj.IPGroups[lr.DstGroup]; !ok {
				return fmt.Errorf("line rule %q references unknown dst_group %q", lr.Name, lr.DstGroup)
			}
		}
	}
	if p.EmergencyDirectUntil != "" {
		if _, err := time.Parse(time.RFC3339, p.EmergencyDirectUntil); err != nil {
			return fmt.Errorf("invalid emergency_direct_until %q: %w", p.EmergencyDirectUntil, err)
		}
	}
	for _, cp := range p.CustomPaths {
		if cp.Action != "direct_wan" && cp.Action != "proxy_tun" && cp.Action != "inherit_default" {
			return fmt.Errorf("custom path %q has invalid action %q", cp.Name, cp.Action)
		}
		if cp.SrcCIDR == "" && cp.DstCIDR == "" && cp.SrcGroup == "" && cp.DstGroup == "" {
			return fmt.Errorf("custom path %q must specify at least one source or destination match", cp.Name)
		}
		if cp.SrcCIDR != "" {
			if _, err := netip.ParsePrefix(cp.SrcCIDR); err != nil {
				if _, addrErr := netip.ParseAddr(cp.SrcCIDR); addrErr != nil {
					return fmt.Errorf("custom path %q invalid src_cidr %q: %w", cp.Name, cp.SrcCIDR, err)
				}
			}
		}
		if cp.DstCIDR != "" {
			if _, err := netip.ParsePrefix(cp.DstCIDR); err != nil {
				if _, addrErr := netip.ParseAddr(cp.DstCIDR); addrErr != nil {
					return fmt.Errorf("custom path %q invalid dst_cidr %q: %w", cp.Name, cp.DstCIDR, err)
				}
			}
		}
		if cp.SrcGroup != "" {
			if _, ok := obj.IPGroups[cp.SrcGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown src_group %q", cp.Name, cp.SrcGroup)
			}
		}
		if cp.DstGroup != "" {
			if _, ok := obj.IPGroups[cp.DstGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown dst_group %q", cp.Name, cp.DstGroup)
			}
		}
	}
	return nil
}

// ACLRule models SEC-02 (ordered first-match).
type ACLRule struct {
	Name      string `json:"name"`
	Direction string `json:"direction,omitempty"` // forward | input (default forward)
	SrcGroup  string `json:"src_group,omitempty"`
	DstGroup  string `json:"dst_group,omitempty"`
	SrcCIDR   string `json:"src_cidr,omitempty"`
	DstCIDR   string `json:"dst_cidr,omitempty"`
	Proto     string `json:"proto,omitempty"` // tcp | udp | icmp | icmpv6 | any
	DstPort   int    `json:"dst_port,omitempty"`
	Action    string `json:"action"`               // accept | drop | reject
	ExpiresAt string `json:"expires_at,omitempty"` // Optional RFC3339 expiry (N05)
}

// StaticNeighbor models SEC-05 static ARP/NDP bindings.
type StaticNeighbor struct {
	Interface string `json:"interface"`
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	Remark    string `json:"remark,omitempty"`
}

// AccessRestriction models SEC-06 quick client/domain restrictions.
type AccessRestriction struct {
	Name         string   `json:"name"`
	LANName      string   `json:"lan_name,omitempty"` // Optional LAN scope for domain blocks (N05)
	ClientIP     string   `json:"client_ip,omitempty"`
	BlockWAN     bool     `json:"block_wan"`
	BlockDomains []string `json:"block_domains,omitempty"`
	Enabled      bool     `json:"enabled"`
}

// PortForwardRule models SEC-04.
type PortForwardRule struct {
	Name       string `json:"name"`
	WANName    string `json:"wan_name"`
	WANIP      string `json:"wan_ip,omitempty"` // Optional explicit WAN IP for Hairpin DNAT (N06)
	Proto      string `json:"proto"`            // tcp | udp
	ExtPort    int    `json:"ext_port"`
	IntIP      string `json:"int_ip"`
	IntPort    int    `json:"int_port"`
	HairpinNAT bool   `json:"hairpin_nat"` // Default false per FEATURE_MAP SEC-04
}

// NATRule models SEC-03 custom SNAT or NAT-exempt rules (zero NAT66).
type NATRule struct {
	Name    string `json:"name"`
	SrcCIDR string `json:"src_cidr"`
	OutWAN  string `json:"out_wan"`
	Action  string `json:"action"` // masquerade | snat | exempt
	SNATIP  string `json:"snat_ip,omitempty"`
}

// SecurityConfig models SEC-01..07.
type SecurityConfig struct {
	WANDefaultDrop     bool                `json:"wan_default_drop"`
	CrossLANIsolated   bool                `json:"cross_lan_isolated"`
	AutoIPv4NAT        *bool               `json:"auto_ipv4_nat,omitempty"` // defaults to true when nil
	ACLRules           []ACLRule           `json:"acl_rules,omitempty"`
	NATRules           []NATRule           `json:"nat_rules,omitempty"`
	PortForwards       []PortForwardRule   `json:"port_forwards,omitempty"`
	StaticNeighbors    []StaticNeighbor    `json:"static_neighbors,omitempty"`
	AccessRestrictions []AccessRestriction `json:"access_restrictions,omitempty"`
	ConnLimitPerIP     int                 `json:"conn_limit_per_ip,omitempty"` // SEC-07: 0 = disabled
}

func (s SecurityConfig) IsAutoIPv4NATEnabled() bool {
	if s.AutoIPv4NAT == nil {
		return true
	}
	return *s.AutoIPv4NAT
}

func (s SecurityConfig) Validate(obj ObjectCatalog) error {
	if !s.WANDefaultDrop {
		return errors.New("security baseline violation: wan_default_drop must remain true")
	}
	for _, r := range s.ACLRules {
		if r.Direction != "" && r.Direction != "forward" && r.Direction != "input" {
			return fmt.Errorf("invalid ACL direction %q in rule %q", r.Direction, r.Name)
		}
		if r.Action != "accept" && r.Action != "drop" && r.Action != "reject" {
			return fmt.Errorf("invalid ACL action %q in rule %q", r.Action, r.Name)
		}
		if r.Proto != "" && r.Proto != "any" && r.Proto != "tcp" && r.Proto != "udp" && r.Proto != "icmp" && r.Proto != "icmpv6" {
			return fmt.Errorf("ACL rule %q has invalid protocol %q", r.Name, r.Proto)
		}
		if r.DstPort < 0 || r.DstPort > 65535 || (r.DstPort != 0 && r.Proto != "tcp" && r.Proto != "udp") {
			return fmt.Errorf("ACL rule %q has invalid destination port for protocol", r.Name)
		}
		for _, cidr := range []string{r.SrcCIDR, r.DstCIDR} {
			if cidr == "" {
				continue
			}
			if _, err := netip.ParsePrefix(cidr); err != nil {
				if _, err := netip.ParseAddr(cidr); err != nil {
					return fmt.Errorf("ACL rule %q has invalid address %q", r.Name, cidr)
				}
			}
		}
		if r.ExpiresAt != "" {
			if _, err := time.Parse(time.RFC3339, r.ExpiresAt); err != nil {
				return fmt.Errorf("ACL rule %q has invalid expiry", r.Name)
			}
		}
		if r.SrcGroup != "" {
			if _, ok := obj.IPGroups[r.SrcGroup]; !ok {
				return fmt.Errorf("ACL rule %q references unknown src_group %q", r.Name, r.SrcGroup)
			}
		}
		if r.DstGroup != "" {
			if _, ok := obj.IPGroups[r.DstGroup]; !ok {
				return fmt.Errorf("ACL rule %q references unknown dst_group %q", r.Name, r.DstGroup)
			}
		}
	}
	for _, nr := range s.NATRules {
		if nr.Action != "masquerade" && nr.Action != "snat" && nr.Action != "exempt" {
			return fmt.Errorf("NAT rule %q has invalid action %q", nr.Name, nr.Action)
		}
	}
	for _, pf := range s.PortForwards {
		if pf.ExtPort < 1 || pf.ExtPort > 65535 || pf.IntPort < 1 || pf.IntPort > 65535 {
			return fmt.Errorf("port forward %q has invalid port", pf.Name)
		}
		addr, err := netip.ParseAddr(pf.IntIP)
		if err != nil {
			return fmt.Errorf("port forward %q has invalid int_ip %q", pf.Name, pf.IntIP)
		}
		if pf.Proto != "" && pf.Proto != "tcp" && pf.Proto != "udp" {
			return fmt.Errorf("port forward %q has invalid protocol", pf.Name)
		}
		if addr.Is6() && (pf.ExtPort != pf.IntPort || pf.HairpinNAT || pf.WANIP != "") {
			return fmt.Errorf("IPv6 native ingress %q requires identical ports and no NAT options", pf.Name)
		}
		if pf.WANIP != "" {
			if a, err := netip.ParseAddr(pf.WANIP); err != nil || !a.Is4() {
				return fmt.Errorf("port forward %q has invalid IPv4 WAN address", pf.Name)
			}
		}
	}
	for _, ar := range s.AccessRestrictions {
		for _, name := range ar.BlockDomains {
			if !validDNSName(name) {
				return fmt.Errorf("restriction %q has invalid domain %q", ar.Name, name)
			}
		}
		if ar.ClientIP != "" {
			if _, err := netip.ParseAddr(ar.ClientIP); err != nil {
				return fmt.Errorf("restriction %q has invalid client_ip", ar.Name)
			}
		}
	}
	for _, sn := range s.StaticNeighbors {
		if _, err := netip.ParseAddr(sn.IP); err != nil {
			return fmt.Errorf("static neighbor has invalid IP %q", sn.IP)
		}
		if _, err := net.ParseMAC(sn.MAC); err != nil {
			return fmt.Errorf("static neighbor has invalid MAC %q", sn.MAC)
		}
	}
	if s.ConnLimitPerIP < 0 {
		return errors.New("conn_limit_per_ip must be >= 0")
	}
	return nil
}

package domain

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"sort"
	"time"
)

var ipListIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// LineRule models POL-03 strict/fallback WAN routing rules.
type LineRule struct {
	Name      string `json:"name"`
	SrcGroup  string `json:"src_group,omitempty"`
	DstGroup  string `json:"dst_group,omitempty"`
	SrcCIDR   string `json:"src_cidr,omitempty"`
	DstCIDR   string `json:"dst_cidr,omitempty"`
	DstIPList string `json:"dst_ip_list,omitempty"` // OBJ-08 IP library ID (e.g. cu_ipv4, ct_ipv4, cn_ipv4)
	TargetWAN string `json:"target_wan"`
	Strict    bool   `json:"strict"`
}

// CustomPathRule models POL-04 custom direct/proxy/inherit routing path rules.
type CustomPathRule struct {
	Name           string `json:"name"`
	SrcDeviceGroup string `json:"src_device_group,omitempty"` // OBJ-01 device group
	SrcGroup       string `json:"src_group,omitempty"`        // OBJ-02 IP group
	SrcMACGroup    string `json:"src_mac_group,omitempty"`    // OBJ-03 MAC group
	DstGroup       string `json:"dst_group,omitempty"`        // OBJ-02 IP group
	DstIPList      string `json:"dst_ip_list,omitempty"`      // OBJ-08 IP library ID
	SrcCIDR        string `json:"src_cidr,omitempty"`
	DstCIDR        string `json:"dst_cidr,omitempty"`
	PortGroup      string `json:"port_group,omitempty"`     // OBJ-05 port group
	ProtocolGroup  string `json:"protocol_group,omitempty"` // OBJ-06 protocol group
	TimeGroup      string `json:"time_group,omitempty"`     // OBJ-07 time group
	Action         string `json:"action"`                   // direct_wan | proxy_tun | inherit_default
	Enabled        bool   `json:"enabled"`
}

// PolicyConfig models POL-01..06.
type PolicyConfig struct {
	EnableLevel1CNv4     bool             `json:"enable_level1_cn_v4"`
	EnableLevel1CNv6     bool             `json:"enable_level1_cn_v6"`
	Level1V4ListID       string           `json:"level1_v4_list_id,omitempty"` // default: cn_ipv4
	Level1V6ListID       string           `json:"level1_v6_list_id,omitempty"` // default: cn_ipv6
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

func (p PolicyConfig) EffectiveLevel1V4ListID() string {
	if p.Level1V4ListID != "" {
		return p.Level1V4ListID
	}
	return "cn_ipv4"
}

func (p PolicyConfig) EffectiveLevel1V6ListID() string {
	if p.Level1V6ListID != "" {
		return p.Level1V6ListID
	}
	return "cn_ipv6"
}

// ReferencedIPListIDs returns sorted unique OBJ-08 library IDs referenced by POL-03 / POL-04.
func (p PolicyConfig) ReferencedIPListIDs() []string {
	seen := map[string]bool{}
	for _, lr := range p.LineRules {
		if lr.DstIPList != "" {
			seen[lr.DstIPList] = true
		}
	}
	for _, cp := range p.CustomPaths {
		if cp.DstIPList != "" {
			seen[cp.DstIPList] = true
		}
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// IPListReferences reports where an OBJ-08 library ID is referenced in PolicyConfig.
func (p PolicyConfig) IPListReferences(libID string) []string {
	var refs []string
	if p.EffectiveLevel1V4ListID() == libID {
		refs = append(refs, "POL-01 一级 IP 分流 (IPv4)")
	}
	if p.EffectiveLevel1V6ListID() == libID {
		refs = append(refs, "POL-01 一级 IP 分流 (IPv6)")
	}
	for _, lr := range p.LineRules {
		if lr.DstIPList == libID {
			refs = append(refs, fmt.Sprintf("POL-03 线路分流「%s」", lr.Name))
		}
	}
	for _, cp := range p.CustomPaths {
		if cp.DstIPList == libID {
			refs = append(refs, fmt.Sprintf("POL-04 自定义分流「%s」", cp.Name))
		}
	}
	return refs
}

func (p PolicyConfig) Validate(obj ObjectCatalog) error {
	if p.Level1V4ListID != "" && !ipListIDRe.MatchString(p.Level1V4ListID) {
		return fmt.Errorf("invalid level1_v4_list_id %q", p.Level1V4ListID)
	}
	if p.Level1V6ListID != "" && !ipListIDRe.MatchString(p.Level1V6ListID) {
		return fmt.Errorf("invalid level1_v6_list_id %q", p.Level1V6ListID)
	}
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
		if lr.DstIPList != "" && !ipListIDRe.MatchString(lr.DstIPList) {
			return fmt.Errorf("line rule %q has invalid dst_ip_list %q", lr.Name, lr.DstIPList)
		}
	}
	if p.EmergencyDirectUntil != "" {
		if _, err := time.Parse(time.RFC3339, p.EmergencyDirectUntil); err != nil {
			return fmt.Errorf("invalid emergency_direct_until %q: %w", p.EmergencyDirectUntil, err)
		}
	}
	timeGroupNames := map[string]bool{}
	for _, tg := range obj.TimeGroups {
		timeGroupNames[tg.Name] = true
	}
	for _, cp := range p.CustomPaths {
		if cp.Action != "direct_wan" && cp.Action != "proxy_tun" && cp.Action != "inherit_default" {
			return fmt.Errorf("custom path %q has invalid action %q", cp.Name, cp.Action)
		}
		if cp.SrcCIDR == "" && cp.DstCIDR == "" && cp.SrcGroup == "" && cp.DstGroup == "" &&
			cp.SrcDeviceGroup == "" && cp.SrcMACGroup == "" && cp.DstIPList == "" &&
			cp.PortGroup == "" && cp.ProtocolGroup == "" {
			return fmt.Errorf("custom path %q must specify at least one match condition", cp.Name)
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
		if cp.SrcDeviceGroup != "" {
			if _, ok := obj.DeviceGroups[cp.SrcDeviceGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown src_device_group %q", cp.Name, cp.SrcDeviceGroup)
			}
		}
		if cp.SrcGroup != "" {
			if _, ok := obj.IPGroups[cp.SrcGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown src_group %q", cp.Name, cp.SrcGroup)
			}
		}
		if cp.SrcMACGroup != "" {
			if _, ok := obj.MACGroups[cp.SrcMACGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown src_mac_group %q", cp.Name, cp.SrcMACGroup)
			}
		}
		if cp.DstGroup != "" {
			if _, ok := obj.IPGroups[cp.DstGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown dst_group %q", cp.Name, cp.DstGroup)
			}
		}
		if cp.DstIPList != "" && !ipListIDRe.MatchString(cp.DstIPList) {
			return fmt.Errorf("custom path %q has invalid dst_ip_list %q", cp.Name, cp.DstIPList)
		}
		if cp.PortGroup != "" {
			if _, ok := obj.PortGroups[cp.PortGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown port_group %q", cp.Name, cp.PortGroup)
			}
		}
		if cp.ProtocolGroup != "" {
			if _, ok := obj.ProtocolGroups[cp.ProtocolGroup]; !ok {
				return fmt.Errorf("custom path %q references unknown protocol_group %q", cp.Name, cp.ProtocolGroup)
			}
		}
		if cp.TimeGroup != "" && !timeGroupNames[cp.TimeGroup] {
			return fmt.Errorf("custom path %q references unknown time_group %q", cp.Name, cp.TimeGroup)
		}
	}
	return nil
}

// ACLRule models SEC-02 (ordered first-match).
type ACLRule struct {
	Name           string `json:"name"`
	Disabled       bool   `json:"disabled,omitempty"`
	Direction      string `json:"direction,omitempty"`        // forward | input (default forward)
	SrcDeviceGroup string `json:"src_device_group,omitempty"` // OBJ-01 device group
	SrcGroup       string `json:"src_group,omitempty"`        // OBJ-02 IP group
	DstGroup       string `json:"dst_group,omitempty"`        // OBJ-02 IP group
	SrcCIDR        string `json:"src_cidr,omitempty"`
	DstCIDR        string `json:"dst_cidr,omitempty"`
	Proto          string `json:"proto,omitempty"`      // tcp | udp | icmp | icmpv6 | any
	DstPort        int    `json:"dst_port,omitempty"`   // single destination port
	PortGroup      string `json:"port_group,omitempty"` // OBJ-05 port group
	TimeGroup      string `json:"time_group,omitempty"` // OBJ-07 time group
	Action         string `json:"action"`               // accept | drop | reject
	ExpiresAt      string `json:"expires_at,omitempty"` // Optional RFC3339 expiry (N05)
	Remark         string `json:"remark,omitempty"`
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
	timeGroupNames := map[string]bool{}
	for _, tg := range obj.TimeGroups {
		timeGroupNames[tg.Name] = true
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
		if r.SrcDeviceGroup != "" {
			if _, ok := obj.DeviceGroups[r.SrcDeviceGroup]; !ok {
				return fmt.Errorf("ACL rule %q references unknown src_device_group %q", r.Name, r.SrcDeviceGroup)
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
		if r.PortGroup != "" {
			if _, ok := obj.PortGroups[r.PortGroup]; !ok {
				return fmt.Errorf("ACL rule %q references unknown port_group %q", r.Name, r.PortGroup)
			}
		}
		if r.TimeGroup != "" && !timeGroupNames[r.TimeGroup] {
			return fmt.Errorf("ACL rule %q references unknown time_group %q", r.Name, r.TimeGroup)
		}
	}
	for _, nr := range s.NATRules {
		if nr.Action != "masquerade" && nr.Action != "snat" && nr.Action != "exempt" {
			return fmt.Errorf("NAT rule %q has invalid action %q", nr.Name, nr.Action)
		}
		if nr.SrcCIDR != "" {
			if p, err := netip.ParsePrefix(nr.SrcCIDR); err != nil {
				if a, aErr := netip.ParseAddr(nr.SrcCIDR); aErr != nil || !a.Is4() {
					return fmt.Errorf("NAT rule %q has invalid IPv4 src_cidr %q", nr.Name, nr.SrcCIDR)
				}
			} else if !p.Addr().Is4() {
				return fmt.Errorf("NAT rule %q src_cidr %q must be IPv4 (zero NAT66)", nr.Name, nr.SrcCIDR)
			}
		}
		if nr.Action == "snat" {
			if a, err := netip.ParseAddr(nr.SNATIP); err != nil || !a.Is4() {
				return fmt.Errorf("NAT rule %q requires valid IPv4 snat_ip", nr.Name)
			}
		}
	}
	seenPFv4 := map[string]bool{}
	seenPFv6 := map[string]bool{}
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
		proto := pf.Proto
		if proto == "" {
			proto = "tcp"
		}
		if addr.Is6() {
			if pf.ExtPort != pf.IntPort || pf.HairpinNAT || pf.WANIP != "" {
				return fmt.Errorf("IPv6 native ingress %q requires identical ports and no NAT options", pf.Name)
			}
			k := fmt.Sprintf("%s|%s|%s|%d", pf.WANName, proto, addr.String(), pf.IntPort)
			if seenPFv6[k] {
				return fmt.Errorf("duplicate IPv6 native ingress %q on %s %s %s:%d", pf.Name, pf.WANName, proto, addr.String(), pf.IntPort)
			}
			seenPFv6[k] = true
		} else {
			if pf.WANIP != "" {
				if a, err := netip.ParseAddr(pf.WANIP); err != nil || !a.Is4() {
					return fmt.Errorf("port forward %q has invalid IPv4 WAN address", pf.Name)
				}
			}
			k := fmt.Sprintf("%s|%s|%s|%d", pf.WANName, pf.WANIP, proto, pf.ExtPort)
			if seenPFv4[k] {
				return fmt.Errorf("duplicate IPv4 port forward %q on %s %s:%d", pf.Name, pf.WANName, proto, pf.ExtPort)
			}
			seenPFv4[k] = true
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
	seenNeigh := map[string]bool{}
	for _, sn := range s.StaticNeighbors {
		if sn.Interface == "" {
			return fmt.Errorf("static neighbor %q requires interface", sn.IP)
		}
		addr, err := netip.ParseAddr(sn.IP)
		if err != nil {
			return fmt.Errorf("static neighbor has invalid IP %q", sn.IP)
		}
		if _, err := net.ParseMAC(sn.MAC); err != nil {
			return fmt.Errorf("static neighbor has invalid MAC %q", sn.MAC)
		}
		k := sn.Interface + "|" + addr.String()
		if seenNeigh[k] {
			return fmt.Errorf("duplicate static neighbor %s on interface %s", addr.String(), sn.Interface)
		}
		seenNeigh[k] = true
	}
	if s.ConnLimitPerIP < 0 {
		return errors.New("conn_limit_per_ip must be >= 0")
	}
	return nil
}

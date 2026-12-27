// Package domain holds pure Nexvia domain models and validation rules for
// NET-01..08, OBJ-01..08, POL-01..05, SEC-01..07, and DNS-01/03..06.
// It has zero dependency on UI, HTTP, or Linux command execution.
package domain

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var ifaceNameRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,15}$`)

type WANMode string

const (
	WANModeDHCP   WANMode = "dhcp"
	WANModePPPoE  WANMode = "pppoe"
	WANModeStatic WANMode = "static"
)

// WANConfig models NET-02 / NET-04 / POL-02.
type WANConfig struct {
	Name              string   `json:"name"`
	Interface         string   `json:"interface"`
	Mode              WANMode  `json:"mode"`
	StaticCIDR        string   `json:"static_cidr,omitempty"`
	Gateway           string   `json:"gateway,omitempty"`
	PPPoEUser         string   `json:"pppoe_user,omitempty"`
	PPPoEPass         string   `json:"pppoe_pass,omitempty"`
	PPPoEService      string   `json:"pppoe_service,omitempty"`
	DNSServers        []string `json:"dns_servers,omitempty"`
	MTU               int      `json:"mtu"`
	MSSClamp          int      `json:"mss_clamp"`
	RouteTable        int      `json:"route_table"`
	ModemMgmtCIDR     string   `json:"modem_mgmt_cidr,omitempty"`
	EnableIPv6PD      bool     `json:"enable_ipv6_pd"`
	IPv6PDHint        string   `json:"ipv6_pd_hint,omitempty"`        // e.g. "::/56" or "::/64"
	HealthProbeTarget string   `json:"health_probe_target,omitempty"` // POL-02 probe IP
	HealthIntervalSec int      `json:"health_interval_sec,omitempty"` // POL-02 interval
}

// DHCPPool models an additional per-LAN DHCP pool (N04).
type DHCPPool struct {
	Start     string `json:"start"`
	End       string `json:"end"`
	LeaseTime string `json:"lease_time,omitempty"`
}

// DHCPStaticLease models NET-05 static MAC->IP reservations.
type DHCPStaticLease struct {
	MAC      string `json:"mac"`
	IP       string `json:"ip"`
	Hostname string `json:"hostname,omitempty"`
}

// IsDHCPDNSOption identifies the legacy DHCPv4 option 6 representation.
func IsDHCPDNSOption(option string) bool {
	for _, part := range strings.Split(option, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "tag:") || strings.HasPrefix(part, "set:") {
			continue
		}
		return part == "6" || part == "option:6" || part == "option:dns-server"
	}
	return false
}

// LANConfig models NET-03 / NET-04 / NET-05.
type LANConfig struct {
	Name           string            `json:"name"`
	BridgeName     string            `json:"bridge_name"`
	Members        []string          `json:"members"`
	CIDR           string            `json:"cidr"`
	ExtraCIDRs     []string          `json:"extra_cidrs,omitempty"`
	EnableIPv6RA   bool              `json:"enable_ipv6_ra,omitempty"`
	IPv6SubnetID   string            `json:"ipv6_subnet_id,omitempty"` // e.g. "0x1"
	IPv6PrefixHint string            `json:"ipv6_prefix_hint,omitempty"`
	DHCPEnabled    bool              `json:"dhcp_enabled,omitempty"`
	DHCPStart      string            `json:"dhcp_start,omitempty"`
	DHCPEnd        string            `json:"dhcp_end,omitempty"`
	DHCPLeaseTime  string            `json:"dhcp_lease_time,omitempty"`
	DHCPDNSServers []string          `json:"dhcp_dns_servers,omitempty"` // empty: offered subnet's router
	IPv6DNSServers []string          `json:"ipv6_dns_servers,omitempty"` // empty: router link-local RDNSS
	DHCPPools      []DHCPPool        `json:"dhcp_pools,omitempty"`       // N04 multi-pool
	DHCPExclusions []string          `json:"dhcp_exclusions,omitempty"`  // N04 excluded IPs
	DHCPMacAllow   []string          `json:"dhcp_mac_allow,omitempty"`   // N04 MAC allowlist
	DHCPMacDeny    []string          `json:"dhcp_mac_deny,omitempty"`    // N04 MAC denylist
	DHCPOptions    []string          `json:"dhcp_options,omitempty"`     // N04 custom DHCP options
	StaticLeases   []DHCPStaticLease `json:"static_leases,omitempty"`
	IsManagement   bool              `json:"is_management"`
}

// VLANConfig models NET-06.
type VLANConfig struct {
	ParentIface string `json:"parent_iface"`
	VID         int    `json:"vid"`
	Mode        string `json:"mode"` // access | trunk
	PVID        int    `json:"pvid,omitempty"`
	LANName     string `json:"lan_name"`
}

// StaticRoute models NET-07.
type StaticRoute struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway,omitempty"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
}

// SystemSettings models SYS-01 base host settings (hostname, timezone, chrony NTP).
type SystemSettings struct {
	Hostname   string   `json:"hostname,omitempty"`
	Timezone   string   `json:"timezone,omitempty"`
	Language   string   `json:"language,omitempty"`
	NTPServers []string `json:"ntp_servers,omitempty"`
}

// BaseConfig is the authoritative root configuration aggregate.
type BaseConfig struct {
	Version      int64          `json:"version"`
	System       SystemSettings `json:"system,omitempty"`
	WANs         []WANConfig    `json:"wans"`
	LANs         []LANConfig    `json:"lans"`
	VLANs        []VLANConfig   `json:"vlans,omitempty"`
	StaticRoutes []StaticRoute  `json:"static_routes,omitempty"`
	Objects      ObjectCatalog  `json:"objects"`
	Policy       PolicyConfig   `json:"policy"`
	Security     SecurityConfig `json:"security"`
	DNS          BaseDNSConfig  `json:"dns"`
}

// Validate enforces structural, subnet-conflict, anti-lockout, and reference invariants.
func (c BaseConfig) Validate() error {
	if len(c.LANs) == 0 {
		return errors.New("at least one LAN is required")
	}
	hasMgmt := false
	seenPrefixes := make([]netip.Prefix, 0, len(c.LANs)+len(c.WANs))
	wanByName := map[string]bool{}
	wanTables := map[int]string{}
	wanIfaces := map[string]string{}
	lanByName := map[string]bool{}
	lanMemberOwner := map[string]string{}

	for _, w := range c.WANs {
		if !ifaceNameRe.MatchString(w.Interface) {
			return fmt.Errorf("invalid WAN interface %q", w.Interface)
		}
		if prevW, dup := wanIfaces[w.Interface]; dup {
			return fmt.Errorf("interface conflict: %q assigned to both WAN %q and WAN %q", w.Interface, prevW, w.Name)
		}
		wanIfaces[w.Interface] = w.Name
		if !ifaceNameRe.MatchString(w.Name) || wanByName[w.Name] {
			return fmt.Errorf("invalid or duplicate WAN name %q", w.Name)
		}
		wanByName[w.Name] = true
		if w.Mode != WANModeDHCP && w.Mode != WANModePPPoE && w.Mode != WANModeStatic {
			return fmt.Errorf("invalid WAN mode %q", w.Mode)
		}
		if w.MTU != 0 && (w.MTU < 576 || w.MTU > 1500 || (w.EnableIPv6PD && w.MTU < 1280)) {
			return fmt.Errorf("WAN %q has invalid MTU %d", w.Name, w.MTU)
		}
		if w.MSSClamp < 0 || w.MSSClamp > 1460 {
			return fmt.Errorf("WAN %q has invalid MSS clamp", w.Name)
		}
		if w.Mode == WANModePPPoE && w.MSSClamp > 0 {
			mtu := w.MTU
			if mtu == 0 {
				mtu = 1492
			}
			if w.MSSClamp > mtu-40 {
				return fmt.Errorf("WAN %q MSS exceeds MTU minus IPv4 headers", w.Name)
			}
		}
		if w.Mode == WANModePPPoE && w.MTU > 1492 {
			return fmt.Errorf("PPPoE WAN %q MTU %d exceeds 1492", w.Name, w.MTU)
		}
		if w.Mode == WANModeStatic {
			if w.EnableIPv6PD {
				return fmt.Errorf("WAN %q static mode does not support DHCPv6-PD", w.Name)
			}
			p, err := netip.ParsePrefix(w.StaticCIDR)
			if err != nil || !p.Addr().Is4() {
				return fmt.Errorf("invalid IPv4 WAN static_cidr %q", w.StaticCIDR)
			}
			if w.Gateway != "" {
				if a, err := netip.ParseAddr(w.Gateway); err != nil || !a.Is4() || !p.Contains(a) {
					return fmt.Errorf("invalid IPv4 WAN gateway %q", w.Gateway)
				}
			}
			seenPrefixes = append(seenPrefixes, p.Masked())
		}
		if w.ModemMgmtCIDR != "" {
			if _, err := netip.ParsePrefix(w.ModemMgmtCIDR); err != nil {
				return fmt.Errorf("invalid WAN modem_mgmt_cidr %q: %w", w.ModemMgmtCIDR, err)
			}
		}
		if w.PPPoEUser != "" && !isSafeToken(w.PPPoEUser) {
			return fmt.Errorf("unsafe PPPoE username in WAN %q", w.Name)
		}
		if w.RouteTable <= 0 || w.RouteTable > 2147483647 || w.RouteTable == 100 || (w.RouteTable >= 252 && w.RouteTable <= 255) {
			return fmt.Errorf("WAN %q has invalid or reserved route_table %d", w.Name, w.RouteTable)
		}
		if prev, exists := wanTables[w.RouteTable]; exists {
			return fmt.Errorf("WAN %q shares route_table %d with %q", w.Name, w.RouteTable, prev)
		}
		wanTables[w.RouteTable] = w.Name
		if w.IPv6PDHint != "" {
			prefix, err := netip.ParsePrefix(w.IPv6PDHint)
			if err != nil || !prefix.Addr().Is6() || prefix.Bits() < 1 || prefix.Bits() > 64 || prefix != prefix.Masked() {
				return fmt.Errorf("WAN %q has invalid IPv6 PD hint", w.Name)
			}
		}
		if w.HealthProbeTarget != "" {
			if _, err := netip.ParseAddr(w.HealthProbeTarget); err != nil {
				return fmt.Errorf("WAN %q invalid health_probe_target %q: %w", w.Name, w.HealthProbeTarget, err)
			}
		}
		if w.HealthIntervalSec != 0 && w.HealthIntervalSec < 3 {
			return fmt.Errorf("WAN %q health_interval_sec %d must be >= 3", w.Name, w.HealthIntervalSec)
		}
	}

	for _, w := range c.WANs {
		if w.Mode == WANModePPPoE {
			if name := fmt.Sprintf("nxppp%d", w.RouteTable); wanIfaces[name] != "" {
				return fmt.Errorf("PPPoE interface %q of WAN %q conflicts with a WAN port", name, w.Name)
			}
		}
	}

	lanBridges := map[string]bool{}
	lanSubnetIDs := map[uint64]string{}
	for _, l := range c.LANs {
		if lanByName[l.Name] || !isSafeToken(l.Name) || strings.ContainsAny(l.Name, ",# \t") {
			return fmt.Errorf("invalid or duplicate LAN name %q", l.Name)
		}
		lanByName[l.Name] = true
		if !ifaceNameRe.MatchString(l.BridgeName) || lanBridges[l.BridgeName] || wanIfaces[l.BridgeName] != "" {
			return fmt.Errorf("invalid LAN bridge %q", l.BridgeName)
		}
		lanBridges[l.BridgeName] = true
		if l.IPv6SubnetID != "" && l.IPv6SubnetID != "auto" {
			id, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(l.IPv6SubnetID), "0x"), 16, 63)
			if err != nil {
				return fmt.Errorf("LAN %q has invalid IPv6 subnet ID", l.Name)
			}
			if l.EnableIPv6RA {
				if prev, ok := lanSubnetIDs[id]; ok {
					return fmt.Errorf("LAN %q and %q share IPv6 subnet ID %q", prev, l.Name, l.IPv6SubnetID)
				}
				lanSubnetIDs[id] = l.Name
			}
		}
		p, err := netip.ParsePrefix(l.CIDR)
		if err != nil {
			return fmt.Errorf("invalid LAN %q cidr %q: %w", l.Name, l.CIDR, err)
		}
		masked := p.Masked()
		for _, prev := range seenPrefixes {
			if prev.Overlaps(masked) {
				return fmt.Errorf("subnet conflict: %s overlaps %s", masked, prev)
			}
		}
		seenPrefixes = append(seenPrefixes, masked)
		lanSubnets := []netip.Prefix{masked}
		// N02: Validate ExtraCIDRs and reject overlaps
		for _, ec := range l.ExtraCIDRs {
			ep, err := netip.ParsePrefix(ec)
			if err != nil {
				return fmt.Errorf("invalid LAN %q extra_cidr %q: %w", l.Name, ec, err)
			}
			em := ep.Masked()
			for _, prev := range seenPrefixes {
				if prev.Overlaps(em) {
					return fmt.Errorf("extra_cidr conflict: %s overlaps %s", em, prev)
				}
			}
			seenPrefixes = append(seenPrefixes, em)
			lanSubnets = append(lanSubnets, em)
		}
		inLANSubnets := func(addr netip.Addr) bool {
			for _, sub := range lanSubnets {
				if sub.Contains(addr) {
					return true
				}
			}
			return false
		}
		validPool := func(start, end netip.Addr) bool {
			if !start.Is4() || !end.Is4() || start.Compare(end) > 0 {
				return false
			}
			for _, sub := range lanSubnets {
				if sub.Contains(start) && sub.Contains(end) {
					return true
				}
			}
			return false
		}
		for _, m := range l.Members {
			if !ifaceNameRe.MatchString(m) {
				return fmt.Errorf("invalid LAN %q member interface %q", l.Name, m)
			}
			// N02: Physical interface exclusivity across WAN and LANs
			if wName, usedByWAN := wanIfaces[m]; usedByWAN {
				return fmt.Errorf("interface conflict: %q is assigned to both WAN %q and LAN %q", m, wName, l.Name)
			}
			if prevLAN, usedByLAN := lanMemberOwner[m]; usedByLAN && prevLAN != l.Name {
				return fmt.Errorf("interface conflict: %q is assigned to both LAN %q and LAN %q", m, prevLAN, l.Name)
			}
			lanMemberOwner[m] = l.Name
		}
		if l.DHCPStart != "" || l.DHCPEnd != "" {
			sAddr, err1 := netip.ParseAddr(l.DHCPStart)
			eAddr, err2 := netip.ParseAddr(l.DHCPEnd)
			if err1 != nil || err2 != nil {
				return fmt.Errorf("invalid DHCP range %q - %q in LAN %q", l.DHCPStart, l.DHCPEnd, l.Name)
			}
			if !validPool(sAddr, eAddr) {
				return fmt.Errorf("DHCP range %s-%s outside LAN %q subnet %s", sAddr, eAddr, l.Name, masked)
			}
		}
		for _, servers := range []struct {
			addresses []string
			ipv4      bool
		}{{l.DHCPDNSServers, true}, {l.IPv6DNSServers, false}} {
			seen := map[netip.Addr]bool{}
			for _, raw := range servers.addresses {
				addr, err := netip.ParseAddr(raw)
				if err != nil || addr.Is4() != servers.ipv4 || addr.Is4In6() || addr.Zone() != "" || addr.IsUnspecified() || addr.IsMulticast() || addr.IsLoopback() || seen[addr] {
					return fmt.Errorf("invalid or duplicate LAN %q DNS server %q", l.Name, raw)
				}
				seen[addr] = true
			}
		}
		for _, opt := range l.DHCPOptions {
			if len(l.DHCPDNSServers) > 0 && IsDHCPDNSOption(opt) {
				return fmt.Errorf("LAN %q has both custom DNS servers and a legacy DHCP DNS option", l.Name)
			}
		}
		// N04: Validate additional DHCP pools, exclusions, and MAC lists
		for _, pool := range l.DHCPPools {
			sAddr, err1 := netip.ParseAddr(pool.Start)
			eAddr, err2 := netip.ParseAddr(pool.End)
			if err1 != nil || err2 != nil || !validPool(sAddr, eAddr) {
				return fmt.Errorf("invalid DHCP pool %q-%q in LAN %q", pool.Start, pool.End, l.Name)
			}
		}
		for _, ex := range l.DHCPExclusions {
			if addr, err := netip.ParseAddr(ex); err != nil || !addr.Is4() || !inLANSubnets(addr) {
				return fmt.Errorf("invalid DHCP exclusion IP %q in LAN %q", ex, l.Name)
			}
		}
		for _, mac := range append(append([]string(nil), l.DHCPMacAllow...), l.DHCPMacDeny...) {
			if _, err := net.ParseMAC(mac); err != nil {
				return fmt.Errorf("invalid DHCP MAC filter %q in LAN %q", mac, l.Name)
			}
		}
		for _, sl := range l.StaticLeases {
			if _, err := net.ParseMAC(sl.MAC); err != nil {
				return fmt.Errorf("invalid static lease MAC %q in LAN %q", sl.MAC, l.Name)
			}
			ipAddr, err := netip.ParseAddr(sl.IP)
			if err != nil || !inLANSubnets(ipAddr) {
				return fmt.Errorf("static lease IP %q outside LAN %q subnet %s", sl.IP, l.Name, masked)
			}
		}
		if l.IsManagement {
			hasMgmt = true
		}
	}
	if !hasMgmt {
		return errors.New("anti-lockout violation: at least one LAN must remain marked is_management")
	}

	seenVLAN := map[string]bool{}
	parentPVID := map[string]int{}
	for _, v := range c.VLANs {
		if !ifaceNameRe.MatchString(v.ParentIface) {
			return fmt.Errorf("invalid VLAN parent interface %q", v.ParentIface)
		}
		if wName, usedByWAN := wanIfaces[v.ParentIface]; usedByWAN {
			return fmt.Errorf("VLAN conflict: parent interface %q is already assigned to WAN %q", v.ParentIface, wName)
		}
		if v.VID < 1 || v.VID > 4094 {
			return fmt.Errorf("invalid VLAN VID %d", v.VID)
		}
		if v.Mode != "" && v.Mode != "access" && v.Mode != "trunk" {
			return fmt.Errorf("invalid VLAN mode %q (must be access or trunk)", v.Mode)
		}
		if v.LANName != "" && !lanByName[v.LANName] {
			return fmt.Errorf("VLAN %s.%d references unknown LAN %q", v.ParentIface, v.VID, v.LANName)
		}
		effPVID := v.PVID
		if v.Mode == "access" && effPVID == 0 {
			effPVID = v.VID
		}
		if v.Mode == "access" && effPVID != v.VID {
			return fmt.Errorf("access VLAN %s.%d must use its VID as PVID", v.ParentIface, v.VID)
		}
		if effPVID != 0 {
			if effPVID < 1 || effPVID > 4094 {
				return fmt.Errorf("invalid VLAN PVID %d on %s", effPVID, v.ParentIface)
			}
			if prev, exists := parentPVID[v.ParentIface]; exists && prev != effPVID {
				return fmt.Errorf("VLAN PVID conflict on %s: %d vs %d", v.ParentIface, prev, effPVID)
			}
			parentPVID[v.ParentIface] = effPVID
		}
		key := fmt.Sprintf("%s.%d", v.ParentIface, v.VID)
		if seenVLAN[key] {
			return fmt.Errorf("duplicate VLAN %s", key)
		}
		seenVLAN[key] = true
	}
	for parent, vid := range parentPVID {
		found := false
		for _, v := range c.VLANs {
			if v.ParentIface != parent || v.VID != vid {
				continue
			}
			if v.LANName == "" {
				return fmt.Errorf("native VLAN %s.%d requires a LAN", parent, vid)
			}
			if memberLAN := lanMemberOwner[parent]; memberLAN != "" && memberLAN != v.LANName {
				return fmt.Errorf("native VLAN %s.%d conflicts with LAN %q", parent, vid, memberLAN)
			}
			found = true
		}
		if !found {
			return fmt.Errorf("PVID %d on %s has no VLAN mapping", vid, parent)
		}
	}

	// L01: Validate policy WAN references when WANs are configured
	if len(c.WANs) > 0 {
		if c.Policy.DefaultWAN != "" && !wanByName[c.Policy.DefaultWAN] {
			return fmt.Errorf("policy default_wan %q not found in wans", c.Policy.DefaultWAN)
		}
		for _, bw := range c.Policy.BackupWANs {
			if !wanByName[bw] {
				return fmt.Errorf("policy backup_wan %q not found in wans", bw)
			}
		}
		for _, lr := range c.Policy.LineRules {
			if lr.TargetWAN != "" && !wanByName[lr.TargetWAN] {
				return fmt.Errorf("line rule %q references unknown target_wan %q", lr.Name, lr.TargetWAN)
			}
		}
	}

	for _, r := range c.StaticRoutes {
		pfx, err := netip.ParsePrefix(r.Destination)
		if err != nil {
			return fmt.Errorf("invalid static route destination %q", r.Destination)
		}
		if pfx.Bits() == 0 && c.Policy.DefaultWAN != "" {
			return fmt.Errorf("D79/R08 conflict: manual default route %q conflicts with policy default_wan %q", r.Destination, c.Policy.DefaultWAN)
		}
		if r.Gateway != "" {
			if a, err := netip.ParseAddr(r.Gateway); err != nil || a.Is4() != pfx.Addr().Is4() {
				return fmt.Errorf("invalid static route gateway %q for %q", r.Gateway, r.Destination)
			}
		}
	}

	if c.System.Hostname != "" && !ifaceNameRe.MatchString(c.System.Hostname) {
		return fmt.Errorf("SYS-01: invalid hostname %q", c.System.Hostname)
	}
	// A07: Validate timezone against system zoneinfo database when present (reject path traversal & unknown tz)
	if c.System.Timezone != "" {
		if strings.Contains(c.System.Timezone, "..") || strings.HasPrefix(c.System.Timezone, "/") {
			return fmt.Errorf("SYS-01: invalid timezone %q", c.System.Timezone)
		}
		if st, err := os.Stat("/usr/share/zoneinfo"); err == nil && st.IsDir() {
			tzFile := filepath.Join("/usr/share/zoneinfo", c.System.Timezone)
			if fi, err := os.Stat(tzFile); err != nil || fi.IsDir() {
				return fmt.Errorf("SYS-01: unknown timezone %q (not found in /usr/share/zoneinfo)", c.System.Timezone)
			}
		}
	}
	for _, ntp := range c.System.NTPServers {
		if !isSafeToken(ntp) {
			return fmt.Errorf("SYS-01: unsafe NTP server %q", ntp)
		}
	}
	if err := c.Objects.Validate(); err != nil {
		return err
	}
	if err := c.Policy.Validate(c.Objects); err != nil {
		return err
	}
	for _, pf := range c.Security.PortForwards {
		if !wanByName[pf.WANName] {
			return fmt.Errorf("port forward %q references unknown WAN %q", pf.Name, pf.WANName)
		}
	}
	if err := c.Security.Validate(c.Objects); err != nil {
		return err
	}
	if err := c.DNS.Validate(); err != nil {
		return err
	}
	var localDNSAddrs []netip.Addr
	for _, raw := range c.DNS.ListenAddrs {
		addr, _ := netip.ParseAddr(raw)
		localDNSAddrs = append(localDNSAddrs, addr)
	}
	for _, lan := range c.LANs {
		for _, raw := range append([]string{lan.CIDR}, lan.ExtraCIDRs...) {
			if prefix, err := netip.ParsePrefix(raw); err == nil {
				localDNSAddrs = append(localDNSAddrs, prefix.Addr())
			}
		}
	}
	for _, wan := range c.WANs {
		if prefix, err := netip.ParsePrefix(wan.StaticCIDR); err == nil {
			localDNSAddrs = append(localDNSAddrs, prefix.Addr())
		}
	}
	return c.DNS.validateForwardingEndpoints(localDNSAddrs)
}

// CanDeleteObject checks OBJ reference integrity before deletion (T04-07).
func (c BaseConfig) CanDeleteObject(groupName string) error {
	for _, acl := range c.Security.ACLRules {
		if acl.SrcGroup == groupName || acl.DstGroup == groupName {
			return fmt.Errorf("object %q is referenced by ACL rule %q", groupName, acl.Name)
		}
	}
	for _, rule := range c.Policy.LineRules {
		if rule.SrcGroup == groupName || rule.DstGroup == groupName {
			return fmt.Errorf("object %q is referenced by policy rule %q", groupName, rule.Name)
		}
	}
	return nil
}

// ValidateObjectReferenceRetention ensures deleting an IP group still referenced by ACL/LineRule is rejected (V01).
func ValidateObjectReferenceRetention(prev, next BaseConfig) error {
	for groupName := range prev.Objects.IPGroups {
		if _, exists := next.Objects.IPGroups[groupName]; !exists {
			if err := next.CanDeleteObject(groupName); err != nil {
				return fmt.Errorf("object_in_use_conflict: %w", err)
			}
		}
	}
	return nil
}

// IsHighRiskChange detects management-reachability or security-baseline changes requiring 120s trial-apply (A02).
func IsHighRiskChange(prev, next BaseConfig) (bool, string) {
	findMgmt := func(cfg BaseConfig) (LANConfig, bool) {
		for _, l := range cfg.LANs {
			if l.IsManagement {
				return l, true
			}
		}
		return LANConfig{}, false
	}
	pMgmt, pOK := findMgmt(prev)
	nMgmt, nOK := findMgmt(next)
	if pOK && nOK {
		if pMgmt.CIDR != nMgmt.CIDR {
			return true, "management LAN CIDR changed"
		}
		if pMgmt.BridgeName != nMgmt.BridgeName {
			return true, "management LAN bridge changed"
		}
		if strings.Join(pMgmt.Members, ",") != strings.Join(nMgmt.Members, ",") {
			return true, "management LAN physical members changed"
		}
	}
	if prev.Security.CrossLANIsolated != next.Security.CrossLANIsolated {
		return true, "cross-LAN isolation policy changed"
	}
	if strings.Join(prev.DNS.ListenAddrs, ",") != strings.Join(next.DNS.ListenAddrs, ",") {
		return true, "DNS listen addresses changed"
	}
	return false, ""
}

// TouchesManagementScope returns true if operator attempts to alter superadmin-only management/security fields (A08).
func TouchesManagementScope(prev, next BaseConfig) (bool, string) {
	if hi, reason := IsHighRiskChange(prev, next); hi {
		return true, reason
	}
	if prev.Security.WANDefaultDrop != next.Security.WANDefaultDrop {
		return true, "wan_default_drop changed"
	}
	return false, ""
}

// RedactedSecretMarker is returned to non-superadmin/readonly callers instead of plaintext secrets (A08).
const RedactedSecretMarker = "***REDACTED***"

// SanitizedForRole returns a role-projected copy of BaseConfig with secrets masked for readonly (A08).
func (c BaseConfig) SanitizedForRole(role string) BaseConfig {
	out := c
	if len(c.WANs) > 0 {
		out.WANs = make([]WANConfig, len(c.WANs))
		copy(out.WANs, c.WANs)
		// AUD-P1-010: Mask long-term WAN PPPoE passwords for ALL roles in normal config read views
		// (readonly, operator, and superadmin); existing secret is preserved on write via RestoreRedactedSecrets.
		for i := range out.WANs {
			if out.WANs[i].PPPoEPass != "" {
				out.WANs[i].PPPoEPass = RedactedSecretMarker
			}
		}
	}
	return out
}

// RestoreRedactedSecrets preserves existing PPPoEPass when a caller echoes RedactedSecretMarker back (A08/AUD-P1-010),
// and clears the stored secret when explicit "__CLEAR__" is submitted.
func RestoreRedactedSecrets(prev, next BaseConfig) BaseConfig {
	prevPass := map[string]string{}
	for _, w := range prev.WANs {
		prevPass[w.Name] = w.PPPoEPass
	}
	for i := range next.WANs {
		if next.WANs[i].PPPoEPass == RedactedSecretMarker {
			next.WANs[i].PPPoEPass = prevPass[next.WANs[i].Name]
		} else if next.WANs[i].PPPoEPass == "__CLEAR__" {
			next.WANs[i].PPPoEPass = ""
		}
	}
	return next
}

func isSafeToken(s string) bool {
	return s != "" && !strings.ContainsAny(s, ";|&`$()<>\\\n\r")
}

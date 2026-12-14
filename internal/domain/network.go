// Package domain holds pure Nexvia domain models and validation rules for
// NET-01..08, OBJ-01..08, POL-01..05, SEC-01..07, and DNS-01/03..06.
// It has zero dependency on UI, HTTP, or Linux command execution.
package domain

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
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

// DHCPStaticLease models NET-05 static MAC->IP reservations.
type DHCPStaticLease struct {
	MAC      string `json:"mac"`
	IP       string `json:"ip"`
	Hostname string `json:"hostname,omitempty"`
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
	Version      int64           `json:"version"`
	System       SystemSettings  `json:"system,omitempty"`
	WANs         []WANConfig     `json:"wans"`
	LANs         []LANConfig     `json:"lans"`
	VLANs        []VLANConfig    `json:"vlans,omitempty"`
	StaticRoutes []StaticRoute   `json:"static_routes,omitempty"`
	Objects      ObjectCatalog   `json:"objects"`
	Policy       PolicyConfig    `json:"policy"`
	Security     SecurityConfig  `json:"security"`
	DNS          BaseDNSConfig   `json:"dns"`
}

// Validate enforces structural, subnet-conflict, anti-lockout, and reference invariants.
func (c BaseConfig) Validate() error {
	if len(c.LANs) == 0 {
		return errors.New("at least one LAN is required")
	}
	hasMgmt := false
	seenPrefixes := make([]netip.Prefix, 0, len(c.LANs)+len(c.WANs))

	for _, w := range c.WANs {
		if !ifaceNameRe.MatchString(w.Interface) {
			return fmt.Errorf("invalid WAN interface %q", w.Interface)
		}
		if w.Mode != WANModeDHCP && w.Mode != WANModePPPoE && w.Mode != WANModeStatic {
			return fmt.Errorf("invalid WAN mode %q", w.Mode)
		}
		if w.Mode == WANModePPPoE && w.MTU > 1492 {
			return fmt.Errorf("PPPoE WAN %q MTU %d exceeds 1492", w.Name, w.MTU)
		}
		if w.Mode == WANModeStatic {
			p, err := netip.ParsePrefix(w.StaticCIDR)
			if err != nil {
				return fmt.Errorf("invalid WAN static_cidr %q: %w", w.StaticCIDR, err)
			}
			if w.Gateway != "" {
				if _, err := netip.ParseAddr(w.Gateway); err != nil {
					return fmt.Errorf("invalid WAN gateway %q: %w", w.Gateway, err)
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
		if w.RouteTable <= 0 {
			return fmt.Errorf("WAN %q route_table must be > 0", w.Name)
		}
	}

	for _, l := range c.LANs {
		if !ifaceNameRe.MatchString(l.BridgeName) {
			return fmt.Errorf("invalid LAN bridge %q", l.BridgeName)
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
		for _, m := range l.Members {
			if !ifaceNameRe.MatchString(m) {
				return fmt.Errorf("invalid LAN %q member interface %q", l.Name, m)
			}
		}
		if l.DHCPStart != "" || l.DHCPEnd != "" {
			sAddr, err1 := netip.ParseAddr(l.DHCPStart)
			eAddr, err2 := netip.ParseAddr(l.DHCPEnd)
			if err1 != nil || err2 != nil {
				return fmt.Errorf("invalid DHCP range %q - %q in LAN %q", l.DHCPStart, l.DHCPEnd, l.Name)
			}
			if !masked.Contains(sAddr) || !masked.Contains(eAddr) {
				return fmt.Errorf("DHCP range %s-%s outside LAN %q subnet %s", sAddr, eAddr, l.Name, masked)
			}
		}
		for _, sl := range l.StaticLeases {
			if _, err := net.ParseMAC(sl.MAC); err != nil {
				return fmt.Errorf("invalid static lease MAC %q in LAN %q", sl.MAC, l.Name)
			}
			ipAddr, err := netip.ParseAddr(sl.IP)
			if err != nil || !masked.Contains(ipAddr) {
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
	for _, v := range c.VLANs {
		if v.VID < 1 || v.VID > 4094 {
			return fmt.Errorf("invalid VLAN VID %d", v.VID)
		}
		key := fmt.Sprintf("%s.%d", v.ParentIface, v.VID)
		if seenVLAN[key] {
			return fmt.Errorf("duplicate VLAN %s", key)
		}
		seenVLAN[key] = true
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
			if _, err := netip.ParseAddr(r.Gateway); err != nil {
				return fmt.Errorf("invalid static route gateway %q", r.Gateway)
			}
		}
	}

	if c.System.Hostname != "" && !ifaceNameRe.MatchString(c.System.Hostname) {
		return fmt.Errorf("SYS-01: invalid hostname %q", c.System.Hostname)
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
	if err := c.Security.Validate(c.Objects); err != nil {
		return err
	}
	if err := c.DNS.Validate(); err != nil {
		return err
	}
	return nil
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
		if role == "readonly" {
			for i := range out.WANs {
				if out.WANs[i].PPPoEPass != "" {
					out.WANs[i].PPPoEPass = RedactedSecretMarker
				}
			}
		}
	}
	return out
}

// RestoreRedactedSecrets preserves existing PPPoEPass when a caller echoes RedactedSecretMarker back (A08).
func RestoreRedactedSecrets(prev, next BaseConfig) BaseConfig {
	prevPass := map[string]string{}
	for _, w := range prev.WANs {
		prevPass[w.Name] = w.PPPoEPass
	}
	for i := range next.WANs {
		if next.WANs[i].PPPoEPass == RedactedSecretMarker {
			next.WANs[i].PPPoEPass = prevPass[next.WANs[i].Name]
		}
	}
	return next
}

func isSafeToken(s string) bool {
	return s != "" && !strings.ContainsAny(s, ";|&`$()<>\\\n\r")
}

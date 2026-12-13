// Package domain holds pure Nexvia domain models and validation rules for
// NET-01..08, OBJ-01..08, POL-01..05, SEC-01..07, and DNS-01/03..06.
// It has zero dependency on UI, HTTP, or Linux command execution.
package domain

import (
	"errors"
	"fmt"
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

// WANConfig models NET-02.
type WANConfig struct {
	Name          string  `json:"name"`
	Interface     string  `json:"interface"`
	Mode          WANMode `json:"mode"`
	StaticCIDR    string  `json:"static_cidr,omitempty"`
	Gateway       string  `json:"gateway,omitempty"`
	MTU           int     `json:"mtu"`
	MSSClamp      int     `json:"mss_clamp"`
	RouteTable    int     `json:"route_table"`
	ModemMgmtCIDR string  `json:"modem_mgmt_cidr,omitempty"`
	EnableIPv6PD  bool    `json:"enable_ipv6_pd"`
}

// LANConfig models NET-03 / NET-04 / NET-05.
type LANConfig struct {
	Name           string   `json:"name"`
	BridgeName     string   `json:"bridge_name"`
	Members        []string `json:"members"`
	CIDR           string   `json:"cidr"`
	ExtraCIDRs     []string `json:"extra_cidrs,omitempty"`
	IPv6PrefixHint string   `json:"ipv6_prefix_hint,omitempty"`
	DHCPStart      string   `json:"dhcp_start,omitempty"`
	DHCPEnd        string   `json:"dhcp_end,omitempty"`
	IsManagement   bool     `json:"is_management"`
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

// BaseConfig is the authoritative root configuration aggregate for M1.
type BaseConfig struct {
	Version      int64           `json:"version"`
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
			seenPrefixes = append(seenPrefixes, p.Masked())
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
		if _, err := netip.ParsePrefix(r.Destination); err != nil {
			return fmt.Errorf("invalid static route destination %q", r.Destination)
		}
	}

	if err := c.Objects.Validate(); err != nil {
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

func isSafeToken(s string) bool {
	return s != "" && !strings.ContainsAny(s, ";|&`$()<>\\\n\r")
}

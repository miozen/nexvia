package domain

import (
	"fmt"
	"net"
	"net/netip"
	"strings"
)

// ObjectCatalog models OBJ-01..08.
type ObjectCatalog struct {
	IPGroups     map[string][]string `json:"ip_groups,omitempty"`
	MACGroups    map[string][]string `json:"mac_groups,omitempty"`
	DomainGroups map[string][]string `json:"domain_groups,omitempty"`
	PortGroups   map[string][]string `json:"port_groups,omitempty"`
}

func (o ObjectCatalog) Validate() error {
	for name, cidrs := range o.IPGroups {
		if !isSafeToken(name) {
			return fmt.Errorf("unsafe ip_group name %q", name)
		}
		for _, raw := range cidrs {
			if _, err := netip.ParsePrefix(raw); err != nil {
				if _, err2 := netip.ParseAddr(raw); err2 != nil {
					return fmt.Errorf("ip_group %q contains invalid ip/cidr %q", name, raw)
				}
			}
		}
	}
	for name, macs := range o.MACGroups {
		if !isSafeToken(name) {
			return fmt.Errorf("unsafe mac_group name %q", name)
		}
		for _, m := range macs {
			if _, err := net.ParseMAC(m); err != nil {
				return fmt.Errorf("mac_group %q contains invalid MAC %q", name, m)
			}
		}
	}
	for name, doms := range o.DomainGroups {
		if !isSafeToken(name) {
			return fmt.Errorf("unsafe domain_group name %q", name)
		}
		for _, d := range doms {
			if !isSafeToken(d) || strings.Contains(d, "/") {
				return fmt.Errorf("domain_group %q contains invalid domain %q", name, d)
			}
		}
	}
	return nil
}

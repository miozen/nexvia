package main

import (
	"fmt"
	"github.com/miozen/nexvia/internal/adapter"
	"github.com/miozen/nexvia/internal/domain"
	"net"
)

// New/reenabled topologies must reference an actual physical interface.
// Existing records for missing hardware can be viewed, disabled or renamed.
func validateVLANParents(prev, next domain.BaseConfig) error {
	existing := map[string]bool{}
	for _, v := range prev.VLANs {
		if !v.Disabled {
			existing[v.InterfaceName()] = true
		}
	}
	for _, v := range next.VLANs {
		if v.Disabled || existing[v.InterfaceName()] {
			continue
		}
		if _, err := net.InterfaceByName(v.InterfaceName()); err == nil {
			return fmt.Errorf("VLAN interface %s already exists outside the active configuration", v.InterfaceName())
		}
		if !adapter.IsPhysicalNIC(v.ParentIface) {
			return fmt.Errorf("VLAN parent %s is not an available physical Ethernet interface", v.ParentIface)
		}
	}
	return nil
}

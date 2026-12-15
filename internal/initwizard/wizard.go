// Package initwizard implements Nexvia's offline first-boot initialization
// state machine (SYS-07): default 10.10.10.1/24 LAN, no default password,
// WAN/LAN subnet conflict check, silent unbound ports, and optional components
// absent by default.
package initwizard

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

const DefaultLANSubnet = "10.10.10.1/24"

type WizardState string

const (
	StateUninitialized WizardState = "UNINITIALIZED"
	StateInitialized   WizardState = "INITIALIZED"
)

type InitRequest struct {
	AdminUsername      string   `json:"admin_username"`
	AdminPassword      string   `json:"admin_password"`
	LANPrefix          string   `json:"lan_prefix"`           // default 10.10.10.1/24
	WANPrefix          string   `json:"wan_prefix,omitempty"` // optional for conflict check
	WANInterface       string   `json:"wan_interface,omitempty"`
	WANMode            string   `json:"wan_mode,omitempty"` // default dhcp
	BoundPorts         []string `json:"bound_ports"`
	AllPhysicalPorts   []string `json:"all_physical_ports"`
	InstallOptionalNow []string `json:"install_optional_now,omitempty"`
}

type InitResult struct {
	State              WizardState `json:"state"`
	LANPrefix          string      `json:"lan_prefix"`
	SilentUnboundPorts []string    `json:"silent_unbound_ports"`
	OptionalInstalled  []string    `json:"optional_installed"`
}

// Machine enforces SYS-07 first-boot safety invariants completely offline.
type Machine struct {
	State WizardState
}

func NewMachine() *Machine {
	return &Machine{State: StateUninitialized}
}

func (m *Machine) Apply(req InitRequest) (InitResult, error) {
	if m.State == StateInitialized {
		return InitResult{}, errors.New("SYS-07: device already initialized")
	}
	if strings.TrimSpace(req.AdminUsername) == "" {
		return InitResult{}, errors.New("SYS-07: admin username required")
	}
	// No default or trivial password allowed.
	if len(req.AdminPassword) < 12 {
		return InitResult{}, errors.New("SYS-07: admin password must be at least 12 characters (no default password)")
	}
	lower := strings.ToLower(req.AdminPassword)
	for _, weak := range []string{"admin", "password", "123456", "nexvia", "root"} {
		if lower == weak {
			return InitResult{}, errors.New("SYS-07: weak/default password rejected")
		}
	}
	if len(req.InstallOptionalNow) > 0 {
		return InitResult{}, errors.New("SYS-07: optional components must remain absent during base first-boot initialization")
	}

	lanCIDR := req.LANPrefix
	if lanCIDR == "" {
		lanCIDR = DefaultLANSubnet
	}
	lanPfx, err := netip.ParsePrefix(lanCIDR)
	if err != nil {
		return InitResult{}, fmt.Errorf("SYS-07: invalid LAN prefix %q: %w", lanCIDR, err)
	}
	if req.WANPrefix != "" {
		wanPfx, err := netip.ParsePrefix(req.WANPrefix)
		if err != nil {
			return InitResult{}, fmt.Errorf("SYS-07: invalid WAN prefix %q: %w", req.WANPrefix, err)
		}
		if lanPfx.Overlaps(wanPfx) {
			return InitResult{}, fmt.Errorf("SYS-07: WAN subnet %s conflicts with LAN subnet %s", req.WANPrefix, lanCIDR)
		}
	}

	bound := make(map[string]bool, len(req.BoundPorts))
	for _, p := range req.BoundPorts {
		bound[p] = true
	}
	var silent []string
	for _, p := range req.AllPhysicalPorts {
		if !bound[p] {
			silent = append(silent, p)
		}
	}

	m.State = StateInitialized
	return InitResult{
		State:              m.State,
		LANPrefix:          lanCIDR,
		SilentUnboundPorts: silent,
		OptionalInstalled:  []string{},
	}, nil
}

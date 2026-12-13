package domain

import (
	"errors"
	"fmt"
)

// LineRule models POL-03 strict/fallback WAN routing rules.
type LineRule struct {
	Name      string `json:"name"`
	SrcGroup  string `json:"src_group,omitempty"`
	DstGroup  string `json:"dst_group,omitempty"`
	TargetWAN string `json:"target_wan"`
	Strict    bool   `json:"strict"`
}

// PolicyConfig models POL-01..05.
type PolicyConfig struct {
	EnableLevel1CNv4   bool       `json:"enable_level1_cn_v4"`
	EnableLevel1CNv6   bool       `json:"enable_level1_cn_v6"`
	DefaultWAN         string     `json:"default_wan"`
	BackupWANs         []string   `json:"backup_wans,omitempty"`
	LineRules          []LineRule `json:"line_rules,omitempty"`
	PreserveNAT66Zero  bool       `json:"preserve_nat66_zero"`
	DisableBridgeNF    bool       `json:"disable_bridge_nf"` // bridge-nf-call-iptables=0 for Docker+Hairpin
}

// ACLRule models SEC-02.
type ACLRule struct {
	Name     string `json:"name"`
	SrcGroup string `json:"src_group,omitempty"`
	DstGroup string `json:"dst_group,omitempty"`
	Proto    string `json:"proto,omitempty"` // tcp | udp | icmp | any
	Action   string `json:"action"`          // accept | drop | reject
}

// PortForwardRule models SEC-04.
type PortForwardRule struct {
	Name        string `json:"name"`
	WANName     string `json:"wan_name"`
	Proto       string `json:"proto"` // tcp | udp
	ExtPort     int    `json:"ext_port"`
	IntIP       string `json:"int_ip"`
	IntPort     int    `json:"int_port"`
	HairpinNAT  bool   `json:"hairpin_nat"` // Default false per FEATURE_MAP SEC-04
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
	WANDefaultDrop   bool              `json:"wan_default_drop"`
	CrossLANIsolated bool              `json:"cross_lan_isolated"`
	AutoIPv4NAT      *bool             `json:"auto_ipv4_nat,omitempty"` // defaults to true when nil
	ACLRules         []ACLRule         `json:"acl_rules,omitempty"`
	NATRules         []NATRule         `json:"nat_rules,omitempty"`
	PortForwards     []PortForwardRule `json:"port_forwards,omitempty"`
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
		if r.Action != "accept" && r.Action != "drop" && r.Action != "reject" {
			return fmt.Errorf("invalid ACL action %q in rule %q", r.Action, r.Name)
		}
		if r.SrcGroup != "" {
			if _, ok := obj.IPGroups[r.SrcGroup]; !ok {
				return fmt.Errorf("ACL rule %q references unknown src_group %q", r.Name, r.SrcGroup)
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
	}
	return nil
}

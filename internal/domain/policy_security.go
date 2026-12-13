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

// SecurityConfig models SEC-01..07.
type SecurityConfig struct {
	WANDefaultDrop   bool              `json:"wan_default_drop"`
	CrossLANIsolated bool              `json:"cross_lan_isolated"`
	ACLRules         []ACLRule         `json:"acl_rules,omitempty"`
	PortForwards     []PortForwardRule `json:"port_forwards,omitempty"`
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
	for _, pf := range s.PortForwards {
		if pf.ExtPort < 1 || pf.ExtPort > 65535 || pf.IntPort < 1 || pf.IntPort > 65535 {
			return fmt.Errorf("port forward %q has invalid port", pf.Name)
		}
	}
	return nil
}

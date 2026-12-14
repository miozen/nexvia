package domain

import (
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

var hhmmRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// DeviceEntry models OBJ-01 named LAN terminals and group membership.
type DeviceEntry struct {
	Name   string `json:"name"`
	MAC    string `json:"mac,omitempty"`
	IP     string `json:"ip,omitempty"`
	Group  string `json:"group,omitempty"`
	Remark string `json:"remark,omitempty"`
}

// TimeGroup models OBJ-07 schedule windows (supports cross-midnight, e.g. 22:00-06:00).
type TimeGroup struct {
	Name      string   `json:"name"`
	Days      []string `json:"days"` // Mon..Sun
	StartTime string   `json:"start_time"`
	EndTime   string   `json:"end_time"`
	ValidFrom string   `json:"valid_from,omitempty"` // YYYY-MM-DD
	ValidTo   string   `json:"valid_to,omitempty"`
}

// ObjectCatalog models OBJ-01..07 (OBJ-08 IP library is managed independently by internal/iplist).
type ObjectCatalog struct {
	Devices        []DeviceEntry       `json:"devices,omitempty"`
	DeviceGroups   map[string][]string `json:"device_groups,omitempty"`
	IPGroups       map[string][]string `json:"ip_groups,omitempty"`
	MACGroups      map[string][]string `json:"mac_groups,omitempty"`
	DomainGroups   map[string][]string `json:"domain_groups,omitempty"`
	PortGroups     map[string][]string `json:"port_groups,omitempty"`
	ProtocolGroups map[string][]string `json:"protocol_groups,omitempty"`
	TimeGroups     []TimeGroup         `json:"time_groups,omitempty"`
}

var allowedProtocols = map[string]bool{
	"tcp": true, "udp": true, "icmp": true, "icmpv6": true,
	"gre": true, "esp": true, "ah": true, "sctp": true,
}

func (o ObjectCatalog) Validate() error {
	for _, dev := range o.Devices {
		if !isSafeToken(dev.Name) {
			return fmt.Errorf("OBJ-01: unsafe device name %q", dev.Name)
		}
		if dev.MAC != "" {
			if _, err := net.ParseMAC(dev.MAC); err != nil {
				return fmt.Errorf("OBJ-01: device %q has invalid MAC %q", dev.Name, dev.MAC)
			}
		}
		if dev.IP != "" {
			if _, err := netip.ParseAddr(dev.IP); err != nil {
				return fmt.Errorf("OBJ-01: device %q has invalid IP %q", dev.Name, dev.IP)
			}
		}
	}
	for name := range o.DeviceGroups {
		if !isSafeToken(name) {
			return fmt.Errorf("OBJ-01: unsafe device_group name %q", name)
		}
	}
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
	for name, ports := range o.PortGroups {
		if !isSafeToken(name) {
			return fmt.Errorf("OBJ-05: unsafe port_group name %q", name)
		}
		for _, ps := range ports {
			if err := validatePortSpec(ps); err != nil {
				return fmt.Errorf("OBJ-05: port_group %q: %w", name, err)
			}
		}
	}
	for name, protos := range o.ProtocolGroups {
		if !isSafeToken(name) {
			return fmt.Errorf("OBJ-06: unsafe protocol_group name %q", name)
		}
		for _, pr := range protos {
			low := strings.ToLower(strings.TrimSpace(pr))
			if allowedProtocols[low] {
				continue
			}
			n, err := strconv.Atoi(low)
			if err != nil || n < 0 || n > 255 {
				return fmt.Errorf("OBJ-06: protocol_group %q contains invalid L4 protocol %q", name, pr)
			}
		}
	}
	for _, tg := range o.TimeGroups {
		if !isSafeToken(tg.Name) {
			return fmt.Errorf("OBJ-07: unsafe time_group name %q", tg.Name)
		}
		if !hhmmRe.MatchString(tg.StartTime) || !hhmmRe.MatchString(tg.EndTime) {
			return fmt.Errorf("OBJ-07: time_group %q requires HH:MM start/end times", tg.Name)
		}
	}
	return nil
}

func validatePortSpec(spec string) error {
	s := strings.TrimSpace(spec)
	if strings.Contains(s, "-") {
		parts := strings.SplitN(s, "-", 2)
		a, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		b, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil || a < 1 || b > 65535 || a > b {
			return fmt.Errorf("invalid port range %q", spec)
		}
		return nil
	}
	p, err := strconv.Atoi(s)
	if err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("invalid port %q", spec)
	}
	return nil
}

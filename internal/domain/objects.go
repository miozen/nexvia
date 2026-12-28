package domain

import (
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	hhmmRe       = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	domainLabelRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
	validDays    = map[string]bool{
		"Mon": true, "Tue": true, "Wed": true, "Thu": true, "Fri": true, "Sat": true, "Sun": true,
	}
)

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
	Remark    string   `json:"remark,omitempty"`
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
	seenDevs := map[string]bool{}
	for _, dev := range o.Devices {
		if !isSafeToken(dev.Name) || utf8.RuneCountInString(dev.Name) > 64 {
			return fmt.Errorf("OBJ-01: unsafe device name %q", dev.Name)
		}
		if seenDevs[dev.Name] {
			return fmt.Errorf("OBJ-01: duplicate device name %q", dev.Name)
		}
		seenDevs[dev.Name] = true
		if strings.ContainsAny(dev.Remark, "\r\n\x00") || utf8.RuneCountInString(dev.Remark) > 256 {
			return fmt.Errorf("OBJ-01: device %q has invalid remark", dev.Name)
		}
		if dev.MAC != "" {
			hw, err := net.ParseMAC(dev.MAC)
			if err != nil || len(hw) != 6 {
				return fmt.Errorf("OBJ-01: device %q has invalid 48-bit MAC %q", dev.Name, dev.MAC)
			}
		}
		if dev.IP != "" {
			addr, err := netip.ParseAddr(dev.IP)
			if err != nil || addr.Is4In6() || addr.Zone() != "" {
				return fmt.Errorf("OBJ-01: device %q has invalid IP %q", dev.Name, dev.IP)
			}
		}
	}
	for name, members := range o.DeviceGroups {
		if !isSafeToken(name) || utf8.RuneCountInString(name) > 64 {
			return fmt.Errorf("OBJ-01: unsafe device_group name %q", name)
		}
		for _, m := range members {
			if !isSafeToken(m) {
				return fmt.Errorf("OBJ-01: device_group %q contains unsafe member %q", name, m)
			}
		}
	}
	for name, cidrs := range o.IPGroups {
		if !isSafeToken(name) || utf8.RuneCountInString(name) > 64 {
			return fmt.Errorf("unsafe ip_group name %q", name)
		}
		for _, raw := range cidrs {
			if err := validateIPGroupEntry(raw); err != nil {
				return fmt.Errorf("ip_group %q: %w", name, err)
			}
		}
	}
	for name, macs := range o.MACGroups {
		if !isSafeToken(name) || utf8.RuneCountInString(name) > 64 {
			return fmt.Errorf("unsafe mac_group name %q", name)
		}
		for _, m := range macs {
			hw, err := net.ParseMAC(m)
			if err != nil || len(hw) != 6 {
				return fmt.Errorf("mac_group %q contains invalid 48-bit MAC %q", name, m)
			}
		}
	}
	for name, doms := range o.DomainGroups {
		if !isSafeToken(name) || utf8.RuneCountInString(name) > 64 {
			return fmt.Errorf("unsafe domain_group name %q", name)
		}
		for _, d := range doms {
			if err := validateDomainEntry(d); err != nil {
				return fmt.Errorf("domain_group %q: %w", name, err)
			}
		}
	}
	for name, ports := range o.PortGroups {
		if !isSafeToken(name) || utf8.RuneCountInString(name) > 64 {
			return fmt.Errorf("OBJ-05: unsafe port_group name %q", name)
		}
		for _, ps := range ports {
			if err := validatePortSpec(ps); err != nil {
				return fmt.Errorf("OBJ-05: port_group %q: %w", name, err)
			}
		}
	}
	for name, protos := range o.ProtocolGroups {
		if !isSafeToken(name) || utf8.RuneCountInString(name) > 64 {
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
	seenTime := map[string]bool{}
	for _, tg := range o.TimeGroups {
		if !isSafeToken(tg.Name) || utf8.RuneCountInString(tg.Name) > 64 {
			return fmt.Errorf("OBJ-07: unsafe time_group name %q", tg.Name)
		}
		if seenTime[tg.Name] {
			return fmt.Errorf("OBJ-07: duplicate time_group name %q", tg.Name)
		}
		seenTime[tg.Name] = true
		if strings.ContainsAny(tg.Remark, "\r\n\x00") || utf8.RuneCountInString(tg.Remark) > 256 {
			return fmt.Errorf("OBJ-07: time_group %q has invalid remark", tg.Name)
		}
		if !hhmmRe.MatchString(tg.StartTime) || !hhmmRe.MatchString(tg.EndTime) {
			return fmt.Errorf("OBJ-07: time_group %q requires HH:MM start/end times", tg.Name)
		}
		if tg.StartTime == tg.EndTime {
			return fmt.Errorf("OBJ-07: time_group %q start_time and end_time cannot be identical (use 00:00-23:59 for all day)", tg.Name)
		}
		for _, day := range tg.Days {
			if !validDays[day] {
				return fmt.Errorf("OBJ-07: time_group %q has invalid weekday %q", tg.Name, day)
			}
		}
		var fromT, toT time.Time
		if tg.ValidFrom != "" {
			var err error
			fromT, err = time.Parse("2006-01-02", tg.ValidFrom)
			if err != nil {
				return fmt.Errorf("OBJ-07: time_group %q invalid valid_from %q (expected YYYY-MM-DD)", tg.Name, tg.ValidFrom)
			}
		}
		if tg.ValidTo != "" {
			var err error
			toT, err = time.Parse("2006-01-02", tg.ValidTo)
			if err != nil {
				return fmt.Errorf("OBJ-07: time_group %q invalid valid_to %q (expected YYYY-MM-DD)", tg.Name, tg.ValidTo)
			}
		}
		if tg.ValidFrom != "" && tg.ValidTo != "" && fromT.After(toT) {
			return fmt.Errorf("OBJ-07: time_group %q valid_from %s is after valid_to %s", tg.Name, tg.ValidFrom, tg.ValidTo)
		}
	}
	return nil
}

func validateIPGroupEntry(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return fmt.Errorf("empty ip/cidr entry")
	}
	if strings.Contains(s, "-") && !strings.Contains(s, "/") {
		parts := strings.SplitN(s, "-", 2)
		a, err1 := netip.ParseAddr(strings.TrimSpace(parts[0]))
		b, err2 := netip.ParseAddr(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil || a.Is4In6() || b.Is4In6() || a.Zone() != "" || b.Zone() != "" || a.Is4() != b.Is4() || a.Compare(b) > 0 {
			return fmt.Errorf("contains invalid IP range %q", raw)
		}
		return nil
	}
	if p, err := netip.ParsePrefix(s); err == nil {
		if p.Addr().Is4In6() || p.Addr().Zone() != "" {
			return fmt.Errorf("contains invalid ip/cidr %q", raw)
		}
		return nil
	}
	if a, err := netip.ParseAddr(s); err == nil && !a.Is4In6() && a.Zone() == "" {
		return nil
	}
	return fmt.Errorf("contains invalid ip/cidr %q", raw)
}

func validateDomainEntry(raw string) error {
	s := strings.TrimSpace(raw)
	if !isSafeToken(s) || strings.ContainsAny(s, " \t/:@?#") {
		return fmt.Errorf("contains invalid domain %q (must be domain, not URL)", raw)
	}
	s = strings.TrimSuffix(s, ".")
	if strings.HasPrefix(s, "*.") {
		s = strings.TrimPrefix(s, "*.")
	} else if strings.HasPrefix(s, ".") {
		s = strings.TrimPrefix(s, ".")
	}
	if strings.Contains(s, "*") || len(s) == 0 || len(s) > 253 {
		return fmt.Errorf("contains invalid domain %q", raw)
	}
	labels := strings.Split(s, ".")
	if len(labels) < 2 {
		return fmt.Errorf("contains invalid domain %q (requires at least two labels)", raw)
	}
	for _, lbl := range labels {
		if !domainLabelRe.MatchString(lbl) {
			return fmt.Errorf("contains invalid domain label %q in %q", lbl, raw)
		}
	}
	return nil
}

func validatePortSpec(spec string) error {
	s := strings.ToLower(strings.TrimSpace(spec))
	if strings.Contains(s, ":") {
		parts := strings.SplitN(s, ":", 2)
		proto := strings.TrimSpace(parts[0])
		if proto != "tcp" && proto != "udp" && proto != "both" {
			return fmt.Errorf("invalid port protocol prefix %q (use tcp, udp, or both)", spec)
		}
		s = strings.TrimSpace(parts[1])
	}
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

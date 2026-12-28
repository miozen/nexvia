package domain

import (
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

type DHCPPoolSettings struct {
	Name       string       `json:"name,omitempty"`
	Remark     string       `json:"remark,omitempty"`
	Disabled   bool         `json:"disabled,omitempty"`
	Gateway    string       `json:"gateway,omitempty"`
	DNSServers []string     `json:"dns_servers,omitempty"`
	Options    []DHCPOption `json:"options,omitempty"`
}

type DHCPOption struct {
	Code  int    `json:"code"`
	Value string `json:"value"`
}

func (l LANConfig) Pools() []DHCPPool {
	pools := []DHCPPool{}
	if l.DHCPStart != "" || l.DHCPEnd != "" {
		pools = append(pools, DHCPPool{Start: l.DHCPStart, End: l.DHCPEnd, LeaseTime: l.DHCPLeaseTime, DHCPPoolSettings: l.DHCPPrimary})
	}
	return append(pools, l.DHCPPools...)
}

func (l LANConfig) DHCPSubnet(addr netip.Addr) (netip.Prefix, bool) {
	for _, raw := range append([]string{l.CIDR}, l.ExtraCIDRs...) {
		p, err := netip.ParsePrefix(raw)
		if err == nil && p.Addr().Is4() && p.Contains(addr) {
			return p, true
		}
	}
	return netip.Prefix{}, false
}

func IPv4Number(a netip.Addr) uint64 {
	b := a.As4()
	return uint64(b[0])<<24 | uint64(b[1])<<16 | uint64(b[2])<<8 | uint64(b[3])
}
func IPv4Address(n uint64) netip.Addr {
	return netip.AddrFrom4([4]byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)})
}
func DHCPBroadcast(p netip.Prefix) netip.Addr {
	return IPv4Address(IPv4Number(p.Masked().Addr()) + (uint64(1) << uint(32-p.Bits())) - 1)
}
func DHCPExclusion(raw string) (netip.Addr, netip.Addr, error) {
	a, b, ok := strings.Cut(raw, "-")
	if !ok {
		b = a
	}
	first, e1 := netip.ParseAddr(strings.TrimSpace(a))
	last, e2 := netip.ParseAddr(strings.TrimSpace(b))
	if e1 != nil || e2 != nil || !first.Is4() || !last.Is4() || first.Compare(last) > 0 {
		return first, last, fmt.Errorf("invalid DHCP exclusion %q", raw)
	}
	return first, last, nil
}

var dhcpLeasePattern = regexp.MustCompile(`^[0-9]{1,10}[smhdw]?$|^infinite$`)
var dhcpDomainPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?$`)
var dhcpHexPattern = regexp.MustCompile(`^([0-9a-fA-F]{2}:)*[0-9a-fA-F]{2}$`)

func DHCPOptionText(opt DHCPOption, subnet netip.Prefix) (string, error) {
	val := opt.Value
	if val == "" || len(val) > 1024 || strings.ContainsAny(val, "\r\n\x00#\"") {
		return "", fmt.Errorf("invalid DHCP option %d", opt.Code)
	}
	valid := false
	switch opt.Code {
	case 15, 119:
		valid = true
		for _, d := range strings.Split(val, ",") {
			if !dhcpDomainPattern.MatchString(d) || len(d) > 253 {
				valid = false
			}
		}
		if opt.Code == 15 && strings.Contains(val, ",") {
			valid = false
		}
	case 43:
		valid = dhcpHexPattern.MatchString(val)
	case 66, 67:
		valid = !strings.ContainsAny(val, ",")
	case 121:
		parts := strings.Split(val, ",")
		valid = len(parts)%2 == 0
		for i := 0; i+1 < len(parts); i += 2 {
			dest, e := netip.ParsePrefix(parts[i])
			gw, e2 := netip.ParseAddr(parts[i+1])
			if e != nil || !dest.Addr().Is4() || dest.Bits() == 0 || e2 != nil || !subnet.Contains(gw) || gw == subnet.Masked().Addr() || gw == DHCPBroadcast(subnet) {
				valid = false
			}
		}
		// RFC3442 clients ignore option 3 when option 121 is present.
		// Append the default route in the renderer using the effective gateway.
	}
	if !valid {
		return "", fmt.Errorf("invalid or unsupported DHCP option %d", opt.Code)
	}
	return strconv.Itoa(opt.Code) + "," + val, nil
}

func validDHCPLeaseTime(raw string) bool {
	if raw == "" || raw == "infinite" {
		return true
	}
	if !dhcpLeasePattern.MatchString(raw) {
		return false
	}
	multiplier := uint64(1)
	unit := raw[len(raw)-1]
	switch unit {
	case 's':
		raw = raw[:len(raw)-1]
	case 'm':
		multiplier = 60
		raw = raw[:len(raw)-1]
	case 'h':
		multiplier = 3600
		raw = raw[:len(raw)-1]
	case 'd':
		multiplier = 86400
		raw = raw[:len(raw)-1]
	case 'w':
		multiplier = 604800
		raw = raw[:len(raw)-1]
	}
	value, err := strconv.ParseUint(raw, 10, 64)
	return err == nil && value*multiplier >= 120 && value*multiplier < 4294967295
}

func legacyDHCPCode(key string) string {
	key = strings.TrimPrefix(strings.TrimSpace(key), "option:")
	switch key {
	case "router":
		return "3"
	case "dns-server":
		return "6"
	case "domain-name":
		return "15"
	case "vendor-encap":
		return "43"
	case "tftp-server":
		return "66"
	case "bootfile-name":
		return "67"
	case "domain-search":
		return "119"
	case "classless-static-route":
		return "121"
	}
	return key
}

func ValidateDHCP(l LANConfig) error {
	fail := func(detail string) error { return fmt.Errorf("LAN %s DHCP: %s", l.Name, detail) }
	validHost := func(a netip.Addr, p netip.Prefix) bool {
		return a.Is4() && p.Contains(a) && a != p.Masked().Addr() && a != DHCPBroadcast(p)
	}
	checkSettings := func(s DHCPPoolSettings, p netip.Prefix) error {
		if s.Gateway != "" {
			a, e := netip.ParseAddr(s.Gateway)
			if e != nil || !validHost(a, p) {
				return fail("invalid gateway " + s.Gateway)
			}
		}
		seen := map[netip.Addr]bool{}
		for _, raw := range s.DNSServers {
			a, e := netip.ParseAddr(raw)
			if e != nil || !a.Is4() || a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() || seen[a] {
				return fail("invalid or duplicate DNS " + raw)
			}
			seen[a] = true
		}
		codes := map[int]bool{}
		for _, opt := range s.Options {
			if codes[opt.Code] {
				return fail("duplicate DHCP option")
			}
			codes[opt.Code] = true
			if _, e := DHCPOptionText(opt, p); e != nil {
				return e
			}
		}
		return nil
	}
	if !validDHCPLeaseTime(l.DHCPLeaseTime) {
		return fail("invalid LAN lease time")
	}
	pools := l.Pools()
	for i, pool := range pools {
		a, e := netip.ParseAddr(pool.Start)
		b, e2 := netip.ParseAddr(pool.End)
		p, ok := l.DHCPSubnet(a)
		if e != nil || e2 != nil || !ok || !validHost(a, p) || !validHost(b, p) || a.Compare(b) > 0 || (a.Compare(p.Addr()) <= 0 && b.Compare(p.Addr()) >= 0) {
			return fail("invalid or reserved pool " + pool.Start + "-" + pool.End)
		}
		if !validDHCPLeaseTime(pool.LeaseTime) {
			return fail("invalid lease time " + pool.LeaseTime)
		}
		if err := checkSettings(pool.DHCPPoolSettings, p); err != nil {
			return err
		}
		if pool.Gateway != "" {
			g, _ := netip.ParseAddr(pool.Gateway)
			if a.Compare(g) <= 0 && b.Compare(g) >= 0 {
				return fail("pool contains configured gateway")
			}
		}
		for _, prev := range pools[:i] {
			x, _ := netip.ParseAddr(prev.Start)
			y, _ := netip.ParseAddr(prev.End)
			if a.Compare(y) <= 0 && b.Compare(x) >= 0 {
				return fail("overlapping pools")
			}
		}
	}
	for _, raw := range l.DHCPExclusions {
		a, b, e := DHCPExclusion(raw)
		p, ok := l.DHCPSubnet(a)
		if e != nil || !ok || !p.Contains(b) {
			return fail("invalid exclusion " + raw)
		}
	}
	macs := map[string]bool{}
	ips := map[netip.Addr]bool{}
	ids := map[string]bool{}
	for _, s := range l.StaticLeases {
		mac, e := net.ParseMAC(s.MAC)
		a, e2 := netip.ParseAddr(s.IP)
		p, ok := l.DHCPSubnet(a)
		if e != nil || len(mac) != 6 || e2 != nil || !ok || !validHost(a, p) || a == p.Addr() || macs[mac.String()] || ips[a] {
			return fail("invalid or duplicate static reservation " + s.IP)
		}
		macs[mac.String()] = true
		ips[a] = true
		if s.Hostname != "" && !dhcpDomainPattern.MatchString(s.Hostname) {
			return fail("invalid hostname")
		}
		if s.ClientID != "" {
			id := strings.ToLower(s.ClientID)
			if !dhcpHexPattern.MatchString(id) || ids[id] {
				return fail("invalid or duplicate client identity")
			}
			ids[id] = true
		}
		if err := checkSettings(s.DHCPPoolSettings, p); err != nil {
			return err
		}
		if len(s.Options) > 0 {
			return fail("static reservation options must use gateway and DNS fields")
		}
	}
	if l.DHCPAccessMode != "" && l.DHCPAccessMode != "none" && l.DHCPAccessMode != "allow" && l.DHCPAccessMode != "deny" {
		return fail("invalid access mode")
	}
	if l.DHCPAccessMode == "allow" && len(l.DHCPMacAllow) == 0 {
		return fail("empty DHCP allowlist")
	}
	if (l.DHCPAccessMode == "allow" && len(l.DHCPMacDeny) > 0) || (l.DHCPAccessMode == "deny" && len(l.DHCPMacAllow) > 0) {
		return fail("conflicting access lists")
	}
	for _, list := range [][]string{l.DHCPMacAllow, l.DHCPMacDeny} {
		seen := map[string]bool{}
		for _, raw := range list {
			m, e := net.ParseMAC(raw)
			if e != nil || len(m) != 6 || seen[m.String()] {
				return fail("invalid or duplicate MAC filter " + raw)
			}
			seen[m.String()] = true
		}
	}
	seenOpt := map[string]bool{}
	for _, o := range l.DHCPOptions {
		key, _, ok := strings.Cut(o, ",")
		code := legacyDHCPCode(key)
		if !ok || strings.ContainsAny(o, "\r\n\x00") || strings.HasPrefix(key, "tag:") || strings.HasPrefix(key, "set:") || seenOpt[code] {
			return fail("invalid or duplicate legacy DHCP option")
		}
		seenOpt[code] = true
	}
	for _, pool := range pools {
		if pool.Gateway != "" && seenOpt["3"] {
			return fail("conflicting legacy router option")
		}
		for _, opt := range pool.Options {
			if seenOpt[strconv.Itoa(opt.Code)] {
				return fail("conflicting legacy DHCP option")
			}
		}
	}
	for _, reservation := range l.StaticLeases {
		if reservation.Gateway == "" {
			continue
		}
		gateway, _ := netip.ParseAddr(reservation.Gateway)
		for _, pool := range pools {
			first, _ := netip.ParseAddr(pool.Start)
			last, _ := netip.ParseAddr(pool.End)
			if gateway.Compare(first) >= 0 && gateway.Compare(last) <= 0 {
				return fail("static reservation gateway is in a dynamic pool")
			}
			subnet, ok := l.DHCPSubnet(first)
			if ok && subnet.Contains(gateway) {
				for _, opt := range pool.Options {
					if opt.Code == 121 {
						return fail("static gateway override conflicts with pool classless routes")
					}
				}
			}
		}
	}
	return nil
}

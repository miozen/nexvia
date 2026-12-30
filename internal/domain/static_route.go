package domain

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"
	"unicode/utf8"
)

const defaultStaticRouteMetric = 1024

func (c BaseConfig) validateStaticRoutes(
	wanByName map[string]WANConfig,
	wanIfaces map[string]string,
	lanByBridge map[string]LANConfig,
) error {
	pppIfaces := map[string]WANConfig{}
	for _, w := range c.WANs {
		if w.Mode == WANModePPPoE {
			pppIfaces[fmt.Sprintf("nxppp%d", w.RouteTable)] = w
		}
	}

	routerAddrs := map[netip.Addr]bool{}
	connectedByIface := map[string][]netip.Prefix{}
	for _, l := range c.LANs {
		for _, raw := range append([]string{l.CIDR}, l.ExtraCIDRs...) {
			if p, err := netip.ParsePrefix(raw); err == nil {
				routerAddrs[p.Addr()] = true
				connectedByIface[l.BridgeName] = append(connectedByIface[l.BridgeName], p.Masked())
			}
		}
	}
	for _, w := range c.WANs {
		if w.Mode == WANModeStatic && w.StaticCIDR != "" {
			if p, err := netip.ParsePrefix(w.StaticCIDR); err == nil {
				routerAddrs[p.Addr()] = true
				connectedByIface[w.Interface] = append(connectedByIface[w.Interface], p.Masked())
			}
		}
		if w.ModemMgmtCIDR != "" {
			if spec, err := ResolveModemMgmt(w.ModemMgmtCIDR); err == nil {
				routerAddrs[spec.RouterPrefix.Addr()] = true
				connectedByIface[w.Interface] = append(connectedByIface[w.Interface], spec.TargetSubnet)
			}
		}
	}

	seenExact := map[string]bool{}
	seenEnabledDestMetric := map[string]string{}

	for idx, r := range c.StaticRoutes {
		label := r.Name
		if label == "" {
			label = r.Destination
		}
		if strings.ContainsAny(r.Name+r.Remark, "\r\n\x00") || utf8.RuneCountInString(r.Name) > 64 || utf8.RuneCountInString(r.Remark) > 256 {
			return fmt.Errorf("static route #%d (%q) has invalid name or remark", idx+1, label)
		}

		pfx, err := netip.ParsePrefix(r.Destination)
		if err != nil || pfx.Addr().Is4In6() || pfx.Addr().Zone() != "" {
			return fmt.Errorf("invalid static route destination %q", r.Destination)
		}
		if pfx != pfx.Masked() {
			return fmt.Errorf("static route destination %q must be a normalized network CIDR (expected %s)", r.Destination, pfx.Masked())
		}
		if pfx.Addr().IsLoopback() || pfx.Addr().IsMulticast() || pfx.Addr().IsLinkLocalUnicast() || pfx.Addr().IsLinkLocalMulticast() {
			return fmt.Errorf("static route destination %q uses a reserved address range", r.Destination)
		}
		if pfx.Bits() > 0 && pfx.Addr().IsUnspecified() {
			return fmt.Errorf("static route destination %q uses an invalid unspecified prefix", r.Destination)
		}

		if pfx.Bits() == 0 && !r.Disabled {
			if c.Policy.DefaultWAN != "" {
				return fmt.Errorf("D79/R08 conflict: manual default route %q conflicts with policy default_wan %q", r.Destination, c.Policy.DefaultWAN)
			}
			if len(c.WANs) > 0 {
				return fmt.Errorf("D79/R08 conflict: manual default route %q conflicts with configured WAN default routing", r.Destination)
			}
		}

		if r.Metric < 0 || r.Metric > 65535 {
			return fmt.Errorf("static route %q has invalid metric %d (must be 0..65535)", label, r.Metric)
		}

		if r.Interface == "" {
			return fmt.Errorf("static route %q must specify an explicit outgoing interface", label)
		}

		_, isLAN := lanByBridge[r.Interface]
		wanName, isWANIface := wanIfaces[r.Interface]
		_, isPPP := pppIfaces[r.Interface]
		if !isLAN && !isWANIface && !isPPP {
			return fmt.Errorf("static route %q references unknown outgoing interface %q", label, r.Interface)
		}
		if isWANIface {
			w := wanByName[wanName]
			if w.Mode == WANModePPPoE && w.ModemMgmtCIDR == "" {
				return fmt.Errorf("static route %q targets PPPoE carrier %q; use PPP session interface %q or configure modem_mgmt_cidr", label, r.Interface, fmt.Sprintf("nxppp%d", w.RouteTable))
			}
		}

		// Connected subnet exact-match conflict check
		for _, connPfx := range connectedByIface[r.Interface] {
			if connPfx == pfx {
				return fmt.Errorf("static route %q duplicates directly connected subnet %s on %s", label, connPfx, r.Interface)
			}
		}

		normGW := ""
		if r.Gateway != "" {
			gw, err := netip.ParseAddr(r.Gateway)
			if err != nil || gw.Is4In6() || gw.Zone() != "" || gw.Is4() != pfx.Addr().Is4() {
				return fmt.Errorf("invalid static route gateway %q for %q", r.Gateway, r.Destination)
			}
			if gw.IsUnspecified() || gw.IsLoopback() || gw.IsMulticast() || gw.IsLinkLocalMulticast() {
				return fmt.Errorf("static route %q gateway %q is not a valid next-hop address", label, r.Gateway)
			}
			if gw.Is4() && gw == netip.AddrFrom4([4]byte{255, 255, 255, 255}) {
				return fmt.Errorf("static route %q gateway %q cannot be broadcast", label, r.Gateway)
			}
			if routerAddrs[gw] {
				return fmt.Errorf("static route %q gateway %q points to a local router address (routing loop)", label, r.Gateway)
			}
			// For interfaces with known static IPv4 subnets, ensure IPv4 gateway is directly reachable on that interface.
			if gw.Is4() {
				if isLAN {
					if !ipInAnyPrefix(gw, connectedByIface[r.Interface]) {
						return fmt.Errorf("static route %q gateway %q is outside LAN %s subnets", label, r.Gateway, r.Interface)
					}
				} else if isWANIface {
					w := wanByName[wanName]
					if w.Mode == WANModeStatic || w.Mode == WANModePPPoE {
						if !ipInAnyPrefix(gw, connectedByIface[r.Interface]) {
							return fmt.Errorf("static route %q gateway %q is outside WAN %s subnets", label, r.Gateway, w.Name)
						}
					}
				}
			}
			normGW = gw.String()
		}

		exactKey := fmt.Sprintf("%s|%s|%s|%d", pfx.String(), normGW, r.Interface, r.Metric)
		if seenExact[exactKey] {
			return fmt.Errorf("duplicate static route %q (%s via %s dev %s metric %d)", label, pfx.String(), normGW, r.Interface, r.Metric)
		}
		seenExact[exactKey] = true

		if !r.Disabled {
			effMetric := r.Metric
			if effMetric == 0 {
				effMetric = defaultStaticRouteMetric
			}
			dmKey := fmt.Sprintf("%s|%d", pfx.String(), effMetric)
			if prev, dup := seenEnabledDestMetric[dmKey]; dup {
				return fmt.Errorf("static route %q conflicts with %q: same destination %s and effective metric %d (ECMP is not supported; use distinct metrics)", label, prev, pfx.String(), effMetric)
			}
			seenEnabledDestMetric[dmKey] = label
		}
	}
	return nil
}

func ipInAnyPrefix(addr netip.Addr, prefixes []netip.Prefix) bool {
	for _, p := range prefixes {
		if !p.Contains(addr) {
			continue
		}
		if addr.Is4() && p.Bits() < 31 {
			if addr == p.Masked().Addr() || addr == ipv4Broadcast(p) {
				continue
			}
		}
		return true
	}
	return false
}

func ipv4Broadcast(p netip.Prefix) netip.Addr {
	b := p.Masked().Addr().As4()
	hostBits := 32 - p.Bits()
	mask := uint32(0)
	if hostBits == 32 {
		mask = 0xffffffff
	} else if hostBits > 0 {
		mask = (uint32(1) << hostBits) - 1
	}
	v := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	v |= mask
	return netip.AddrFrom4([4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)})
}

// managementStaticRouteChanged returns true when enabled static routes overlapping
// the management LAN subnet(s) or default route (0.0.0.0/0, ::/0) are added,
// removed, or altered, requiring the 120s independent trial-apply safeguard.
func managementStaticRouteChanged(prev, next BaseConfig, oldMgmt, newMgmt LANConfig) bool {
	mgmtPrefixes := make([]netip.Prefix, 0, 4)
	for _, l := range []LANConfig{oldMgmt, newMgmt} {
		for _, raw := range append([]string{l.CIDR}, l.ExtraCIDRs...) {
			if p, err := netip.ParsePrefix(raw); err == nil {
				mgmtPrefixes = append(mgmtPrefixes, p.Masked())
			}
		}
	}
	touchesMgmt := func(r StaticRoute) bool {
		if r.Disabled {
			return false
		}
		p, err := netip.ParsePrefix(r.Destination)
		if err != nil {
			return false
		}
		if p.Bits() == 0 {
			return true
		}
		pm := p.Masked()
		for _, mp := range mgmtPrefixes {
			if mp.Addr().Is4() == pm.Addr().Is4() && mp.Overlaps(pm) {
				return true
			}
		}
		return false
	}
	snapshot := func(c BaseConfig) string {
		var rows []string
		for _, r := range c.StaticRoutes {
			if !touchesMgmt(r) {
				continue
			}
			rows = append(rows, fmt.Sprintf("%s|%s|%s|%d", r.Destination, r.Gateway, r.Interface, r.Metric))
		}
		sort.Strings(rows)
		return strings.Join(rows, "\n")
	}
	return snapshot(prev) != snapshot(next)
}

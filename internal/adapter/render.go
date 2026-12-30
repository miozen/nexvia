// Package adapter renders deterministic, Debian 13 PoC-proven system configs
// for systemd-networkd (WAN DHCP/PPPoE/Static, IPv6-PD/RA, LAN bridges & members,
// 802.1Q VLANs, static routes, multi-WAN policy rules, static neighbors), pppd,
// nftables (SEC-01..07, DNAT/Hairpin, DNS-06), dnsmasq (LAN DNS/DHCP/SEC-06/DNS-04),
// dnsdist, and unbound (/etc/unbound/ AppArmor compliant, DNSSEC).
package adapter

import (
	"crypto/sha256"
	"fmt"
	"net/netip"
	"sort"
	"strings"
	"time"

	"encoding/json"
	"github.com/miozen/nexvia/internal/adapter/dnsassociation"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/iplist"
)

// RenderNetworkd generates systemd-networkd .netdev and .network units covering
// NET-02..07, POL-02..03, SEC-05, N01 (router default route), N02 (unified port topology),
// N03 (PPPoE IPv6-PD), and L01 (strict line rules before default/backup fallback).
func RenderNetworkd(cfg domain.BaseConfig) map[string]string {
	files := map[string]string{}

	lanBridgeByName := map[string]string{}
	for _, l := range cfg.LANs {
		lanBridgeByName[l.Name] = l.BridgeName
	}
	lines := lineEntries(cfg)

	wanOrder := orderedWANs(cfg)
	pdUplink := preferredPDUplink(wanOrder)

	// Group static routes & static neighbors by interface
	routesByIface := map[string][]domain.StaticRoute{}
	for _, sr := range cfg.StaticRoutes {
		if sr.Disabled || sr.Interface == "" {
			continue
		}
		routesByIface[sr.Interface] = append(routesByIface[sr.Interface], sr)
	}
	neighByIface := map[string][]domain.StaticNeighbor{}
	for _, sn := range cfg.Security.StaticNeighbors {
		if sn.Interface != "" {
			neighByIface[sn.Interface] = append(neighByIface[sn.Interface], sn)
		}
	}

	// N02: Unified per-physical-interface topology compilation (zero duplicate .network matches)
	type physPortPlan struct {
		nativeBridge string
		vlanSubIfs   []string
	}
	physPlans := map[string]*physPortPlan{}
	getPlan := func(iface string) *physPortPlan {
		if p, ok := physPlans[iface]; ok {
			return p
		}
		p := &physPortPlan{}
		physPlans[iface] = p
		return p
	}
	// A native VLAN is represented by the physical port itself. Tagged
	// VLANs are terminated on Linux VLAN devices before joining their LAN.
	nativeVID := cfg.NativeVLANs()
	wanVLANs := map[string]bool{}
	for _, w := range cfg.WANs {
		wanVLANs[w.Interface] = true
	}
	for _, v := range cfg.VLANs {
		if v.Disabled {
			continue
		}
		pp := getPlan(v.ParentIface)
		if nativeVID[v.ParentIface] == v.VID {
			pp.nativeBridge = lanBridgeByName[v.LANName]
			continue
		}
		vlanIf := fmt.Sprintf("%s.%d", v.ParentIface, v.VID)
		pp.vlanSubIfs = append(pp.vlanSubIfs, vlanIf)
		files[fmt.Sprintf("12-nexvia-vlan-%s-%d.netdev", v.ParentIface, v.VID)] = fmt.Sprintf(
			"[NetDev]\nName=%s\nKind=vlan\n\n[VLAN]\nId=%d\n", vlanIf, v.VID)
		if br := lanBridgeByName[v.LANName]; br != "" {
			files[fmt.Sprintf("16-nexvia-vlan-%s-%d.network", v.ParentIface, v.VID)] = fmt.Sprintf(
				"[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\nBridge=%s\n", vlanIf, br)
		} else if !wanVLANs[vlanIf] {
			// An unbound tag is a layer-2 device, never an implicit routed WAN.
			files[fmt.Sprintf("16-nexvia-vlan-%s-%d.network", v.ParentIface, v.VID)] = fmt.Sprintf(
				"[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\nDHCP=no\nIPv6AcceptRA=no\nLinkLocalAddressing=no\n", vlanIf)
		}
	}

	// 2. LAN bridges, physical member plans, IPv6 RA/PD, policy rules, routes & neighbors
	for _, l := range cfg.LANs {
		for _, m := range l.Members {
			pp := getPlan(m)
			pp.nativeBridge = l.BridgeName
		}

		var nd strings.Builder
		fmt.Fprintf(&nd, "[NetDev]\nName=%s\nKind=bridge\n", l.BridgeName)
		nd.WriteString("\n[Bridge]\nVLANFiltering=no\n")
		files[fmt.Sprintf("10-nexvia-%s.netdev", l.BridgeName)] = nd.String()

		var b strings.Builder
		fmt.Fprintf(&b, "[Match]\nName=%s\n\n[Link]\nActivationPolicy=always-up\nRequiredForOnline=no-carrier\n\n[Network]\nAddress=%s\nConfigureWithoutCarrier=yes\n", l.BridgeName, l.CIDR)
		for _, extra := range l.ExtraCIDRs {
			fmt.Fprintf(&b, "Address=%s\n", extra)
		}
		if l.EnableIPv6RA {
			b.WriteString("IPv6SendRA=yes\nIPv6AcceptRA=no\n")
			if pdUplink != "" {
				// The live PD controller enables delegation after verifying the
				// selected provider's lease. Boot and configuration recovery start closed.
				b.WriteString("DHCPPrefixDelegation=no\n")
			}
			subID := l.IPv6SubnetID
			if subID == "" {
				subID = "auto"
			}
			if pdUplink != "" {
				fmt.Fprintf(&b, "\n[DHCPPrefixDelegation]\nUplinkInterface=%s\nSubnetId=%s\nAssign=yes\n", pdUplink, subID)
			}
			b.WriteString("\n[IPv6SendRA]\nEmitDNS=yes\n")
			if len(l.IPv6DNSServers) == 0 {
				b.WriteString("DNS=_link_local\n")
			} else {
				fmt.Fprintf(&b, "DNS=%s\n", strings.Join(l.IPv6DNSServers, " "))
			}
			b.WriteString("RouterLifetimeSec=0\n")
		}

		// Line selectors precede the common default and reserve a distinct
		// priority for dynamic health decisions.
		for _, entry := range lines {
			writeLineSelection(&b, l.BridgeName, entry)
		}

		if cfg.Policy.EnableLevel1CNv4 || cfg.Policy.EnableLevel1CNv6 {
			fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nFirewallMark=0x%x\nTable=%d\nPriority=%d\nFamily=both\n", contract.DefaultProxyFWMark, contract.DefaultProxyRouteTable, proxyRulePriority)
		}

		// Install the common policy once per configuration. The rules are
		// global so router-originated traffic and forwarded traffic agree.
		if l.BridgeName == cfg.LANs[0].BridgeName && len(wanOrder) > 0 {
			writeWANFallback(&b, wanOrder)
		}

		for _, sr := range routesByIface[l.BridgeName] {
			writeStaticRouteSection(&b, sr)
		}
		for _, sn := range neighByIface[l.BridgeName] {
			fmt.Fprintf(&b, "\n[Neighbor]\nAddress=%s\nLinkLayerAddress=%s\n", sn.IP, sn.MAC)
		}
		files[fmt.Sprintf("20-nexvia-%s.network", l.BridgeName)] = b.String()
	}

	// Emit ONE unified .network file per physical LAN/VLAN interface (N02)
	for iface, pp := range physPlans {
		var pb strings.Builder
		fmt.Fprintf(&pb, "[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\n", iface)
		if pp.nativeBridge != "" {
			fmt.Fprintf(&pb, "Bridge=%s\n", pp.nativeBridge)
		} else {
			// A tag-only physical parent must not acquire untagged RA,
			// DHCP addresses, or routes competing with the VLAN child.
			pb.WriteString("DHCP=no\nIPv6AcceptRA=no\nLinkLocalAddressing=no\n")
		}
		for _, vif := range pp.vlanSubIfs {
			fmt.Fprintf(&pb, "VLAN=%s\n", vif)
		}

		files[fmt.Sprintf("15-nexvia-port-%s.network", iface)] = pb.String()
	}

	// 3. WAN interfaces (NET-02 / NET-04 / N01 / N03)
	for _, w := range cfg.WANs {
		var b strings.Builder
		fmt.Fprintf(&b, "[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\n", w.Interface)
		switch w.Mode {
		case domain.WANModeDHCP:
			if w.EnableIPv6PD {
				b.WriteString("DHCP=yes\nIPv6AcceptRA=yes\n")
			} else {
				b.WriteString("DHCP=ipv4\n")
			}
			if w.ModemMgmtCIDR != "" {
				if spec, err := domain.ResolveModemMgmt(w.ModemMgmtCIDR); err == nil {
					fmt.Fprintf(&b, "Address=%s\n", spec.RouterPrefix.String())
				}
			}
			// Let networkd perform RFC 5227 address conflict detection and
			// reject a DHCP lease whose address is already in use.
			fmt.Fprintf(&b, "\n[DHCPv4]\nRouteTable=%d\nUseDNS=no\nSendDecline=yes\n", w.RouteTable)
			if w.EnableIPv6PD {
				writeWANPD(&b, w)
			}

		case domain.WANModeStatic:
			fmt.Fprintf(&b, "Address=%s\n", w.StaticCIDR)
			if w.ModemMgmtCIDR != "" {
				if spec, err := domain.ResolveModemMgmt(w.ModemMgmtCIDR); err == nil {
					fmt.Fprintf(&b, "Address=%s\n", spec.RouterPrefix.String())
				}
			}
			for _, d := range w.DNSServers {
				fmt.Fprintf(&b, "DNS=%s\n", d)
			}
			if w.Gateway != "" {
				fmt.Fprintf(&b, "\n[Route]\nGateway=%s\nTable=%d\n", w.Gateway, w.RouteTable)
			}
		case domain.WANModePPPoE:
			b.WriteString("DHCP=no\nIPv6AcceptRA=no\nLinkLocalAddressing=no\n")
			if w.ModemMgmtCIDR != "" {
				if spec, err := domain.ResolveModemMgmt(w.ModemMgmtCIDR); err == nil {
					fmt.Fprintf(&b, "Address=%s\n", spec.RouterPrefix.String())
				}
			}
			var ppp strings.Builder
			fmt.Fprintf(&ppp, "[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\nKeepConfiguration=yes\n", wanSessionInterface(w))
			if w.EnableIPv6PD {
				ppp.WriteString("DHCP=ipv6\nIPv6AcceptRA=yes\n")
			}
			writeBoundWANLookup(&ppp, w)
			if w.EnableIPv6PD {
				writeWANPD(&ppp, w)
			}
			for _, sr := range routesByIface[wanSessionInterface(w)] {
				writeStaticRouteSection(&ppp, sr)
			}
			files[fmt.Sprintf("26-nexvia-ppp-%s.network", w.Name)] = ppp.String()
		}
		if w.Mode != domain.WANModePPPoE {
			writeBoundWANLookup(&b, w)
		}

		if w.MTU > 0 && w.Mode != domain.WANModePPPoE {
			fmt.Fprintf(&b, "\n[Link]\nMTUBytes=%d\n", w.MTU)
		}
		for _, sr := range routesByIface[w.Interface] {
			writeStaticRouteSection(&b, sr)
		}
		for _, sn := range neighByIface[w.Interface] {
			fmt.Fprintf(&b, "\n[Neighbor]\nAddress=%s\nLinkLayerAddress=%s\n", sn.IP, sn.MAC)
		}
		files[fmt.Sprintf("25-nexvia-wan-%s.network", w.Name)] = b.String()
	}

	// L03: Base-side px_in handoff table 100 default routes when Level-1 split is enabled
	if cfg.Policy.EnableLevel1CNv4 || cfg.Policy.EnableLevel1CNv6 {
		var px strings.Builder
		px.WriteString("[Match]\nName=px_in\n\n[Network]\nConfigureWithoutCarrier=yes\n")
		if cfg.Policy.EnableLevel1CNv4 {
			fmt.Fprintf(&px, "\n[Route]\nDestination=0.0.0.0/0\nTable=%d\n", contract.DefaultProxyRouteTable)
		}
		if cfg.Policy.EnableLevel1CNv6 {
			fmt.Fprintf(&px, "\n[Route]\nDestination=::/0\nTable=%d\n", contract.DefaultProxyRouteTable)
		}
		files["27-nexvia-px-in.network"] = px.String()
	}

	// Catch-all for unbound physical Ethernet interfaces so they remain silent and never block boot.
	files["99-nexvia-unused.network"] = "[Match]\nType=ether\n\n[Link]\nUnmanaged=yes\nRequiredForOnline=no\n"

	return files
}

func expandLineCIDRs(cidr, group string, obj domain.ObjectCatalog) []string {
	var raw []string
	if cidr != "" {
		raw = append(raw, cidr)
	}
	if group != "" {
		raw = append(raw, obj.IPGroups[group]...)
		if len(raw) == 0 {
			return nil // Empty group matches zero traffic (V01/L01)
		}
	} else if len(raw) == 0 {
		return []string{""}
	}
	var out []string
	for _, item := range raw {
		out = append(out, expandRangeToCIDRs(item)...)
	}
	return out
}

func expandRangeToCIDRs(item string) []string {
	if !strings.Contains(item, "-") {
		return []string{item}
	}
	parts := strings.SplitN(item, "-", 2)
	start, err1 := netip.ParseAddr(strings.TrimSpace(parts[0]))
	end, err2 := netip.ParseAddr(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || start.Is4() != end.Is4() || start.Compare(end) > 0 {
		return nil
	}
	if start.Is4() {
		s4 := start.As4()
		e4 := end.As4()
		cur := uint64(s4[0])<<24 | uint64(s4[1])<<16 | uint64(s4[2])<<8 | uint64(s4[3])
		last := uint64(e4[0])<<24 | uint64(e4[1])<<16 | uint64(e4[2])<<8 | uint64(e4[3])
		var out []string
		for cur <= last {
			maxBits := 32
			for maxBits > 0 {
				step := uint64(1) << (32 - (maxBits - 1))
				if cur%step != 0 || cur+step-1 > last {
					break
				}
				maxBits--
			}
			a := netip.AddrFrom4([4]byte{byte(cur >> 24), byte(cur >> 16), byte(cur >> 8), byte(cur)})
			out = append(out, netip.PrefixFrom(a, maxBits).String())
			cur += uint64(1) << (32 - maxBits)
		}
		return out
	}
	// IPv6 range: decompose up to 64 prefixes safely
	var out []string
	cur := start
	for cur.Compare(end) <= 0 && len(out) < 64 {
		best := 128
		for bits := 127; bits >= 0; bits-- {
			p := netip.PrefixFrom(cur, bits)
			if p.Masked().Addr() != cur {
				break
			}
			lastAddr := prefixLastAddr(p)
			if lastAddr.Compare(end) > 0 {
				break
			}
			best = bits
		}
		p := netip.PrefixFrom(cur, best)
		out = append(out, p.String())
		lastAddr := prefixLastAddr(p)
		if lastAddr == end || !lastAddr.Next().IsValid() {
			break
		}
		cur = lastAddr.Next()
	}
	return out
}

func prefixLastAddr(p netip.Prefix) netip.Addr {
	b := p.Masked().Addr().As16()
	hostBits := 128 - p.Bits()
	for i := 15; i >= 0 && hostBits > 0; i-- {
		if hostBits >= 8 {
			b[i] = 0xff
			hostBits -= 8
		} else {
			b[i] |= byte((1 << hostBits) - 1)
			hostBits = 0
		}
	}
	return netip.AddrFrom16(b)
}

func writeStaticRouteSection(b *strings.Builder, sr domain.StaticRoute) {
	fmt.Fprintf(b, "\n[Route]\nDestination=%s\n", sr.Destination)
	if sr.Gateway != "" {
		fmt.Fprintf(b, "Gateway=%s\n", sr.Gateway)
	} else if p, err := netip.ParsePrefix(sr.Destination); err == nil && p.Addr().Is4() {
		b.WriteString("Scope=link\n")
	}
	if sr.Metric > 0 {
		fmt.Fprintf(b, "Metric=%d\n", sr.Metric)
	}
}

// PPPoEArtifacts holds rendered pppd peer files and chap-secrets content.
type PPPoEArtifacts struct {
	Peers       map[string]string
	ChapSecrets string
}

// RenderPPPoE generates pppd peer configs and chap-secrets for PPPoE WANs (NET-02).
func RenderPPPoE(cfg domain.BaseConfig) PPPoEArtifacts {
	res := PPPoEArtifacts{Peers: map[string]string{}}
	var chap strings.Builder
	chap.WriteString("# Managed by Nexvia (NET-02 PPPoE)\n")

	for _, w := range cfg.WANs {
		if w.Mode != domain.WANModePPPoE {
			continue
		}
		mtu := w.MTU
		if mtu <= 0 || mtu > 1492 {
			mtu = 1492
		}
		user := w.PPPoEUser
		if user == "" {
			user = "nexvia-pppoe"
		}
		var b strings.Builder
		fmt.Fprintf(&b, "# Managed by Nexvia WAN %s\n", w.Name)
		b.WriteString("plugin pppoe.so\n")
		fmt.Fprintf(&b, "nic-%s\nifname %s\nipparam nexvia-wan-%d\n", w.Interface, wanSessionInterface(w), w.RouteTable)
		fmt.Fprintf(&b, "user %q\n", user)
		if w.PPPoEService != "" {
			fmt.Fprintf(&b, "rp_pppoe_service %q\n", w.PPPoEService)
		}
		fmt.Fprintf(&b, "mtu %d\nmru %d\n", mtu, mtu)
		if w.EnableIPv6PD {
			b.WriteString("+ipv6\nipv6cp-use-ipaddr\n")
		}
		b.WriteString("noauth\nnodefaultroute\nnodefaultroute6\nnoipdefault\npersist\nmaxfail 0\nholdoff 5\n")
		res.Peers[fmt.Sprintf("nexvia-%s", w.Name)] = b.String()

		if w.PPPoEUser != "" && w.PPPoEPass != "" {
			fmt.Fprintf(&chap, "%q * %q *\n", w.PPPoEUser, w.PPPoEPass)
		}
	}
	res.ChapSecrets = chap.String()
	return res
}

// EffectiveEmergencyDirect evaluates EmergencyDirect honoring EmergencyDirectUntil expiry (L03).
func EffectiveEmergencyDirect(p domain.PolicyConfig, now time.Time) bool {
	if !p.EmergencyDirect {
		return false
	}
	if p.EmergencyDirectUntil != "" {
		if exp, err := time.Parse(time.RFC3339, p.EmergencyDirectUntil); err == nil && now.After(exp) {
			return false
		}
	}
	return true
}

// RenderNftables generates Debian 13 nftables rules assuming both IPv4 & IPv6 proxy paths are deliverable.
func RenderNftables(cfg domain.BaseConfig) string {
	return RenderNftablesWithHandoff(cfg, true, true)
}

// RenderNftablesWithHandoff generates Debian 13 nftables rules with per-family D56/D79 deliverability
// (v4Deliverable/v6Deliverable) and LAN-scoped fwmark 0x10 anti-loop protection (L03).
func RenderNftablesWithHandoff(cfg domain.BaseConfig, v4Deliverable, v6Deliverable bool) string {
	var b strings.Builder
	b.WriteString("table inet nexvia_base {\n")
	b.WriteString(dnsassociation.KernelSetDefinitions + "\n")
	b.WriteString("    chain dns_assoc_grants {\n        iifname . ip saddr . ip daddr @dns_assoc_v4 accept\n        iifname . ip6 saddr . ip6 daddr @dns_assoc_v6 accept\n    }\n")
	b.WriteString("    set cn_ip_v4 {\n        type ipv4_addr\n        flags interval\n    }\n\n")
	b.WriteString("    set cn_ip_v6 {\n        type ipv6_addr\n        flags interval\n    }\n\n")
	for _, libID := range cfg.Policy.ReferencedIPListIDs() {
		fmt.Fprintf(&b, "    set %s {\n        type ipv4_addr\n        flags interval\n    }\n\n", iplist.IPListSetName(libID, "v4"))
		fmt.Fprintf(&b, "    set %s {\n        type ipv6_addr\n        flags interval\n    }\n\n", iplist.IPListSetName(libID, "v6"))
	}
	if preferredPDUplink(orderedWANs(cfg)) != "" {
		b.WriteString("    set pd_forward_sources {\n        type ifname . ifname . ipv6_addr\n        flags interval,timeout\n    }\n\n")
		b.WriteString("    set pd_output_sources {\n        type ifname . ipv6_addr\n        flags timeout\n    }\n\n")
	}
	for _, w := range portForwardWANs(cfg) {
		fmt.Fprintf(&b, "    set %s {\n        type ipv4_addr\n        flags timeout\n    }\n\n", wanAddressSet(w))
	}
	if cfg.Security.ConnLimitPerIP > 0 {
		b.WriteString("    set connlimit_v4 {\n        type ipv4_addr\n        flags dynamic\n    }\n\n    set connlimit_v6 {\n        type ipv6_addr\n        flags dynamic\n    }\n\n")
	}
	// N05: Per-client domain block sets (scoped SEC-06, never global collateral block)
	for idx, ar := range cfg.Security.AccessRestrictions {
		if ar.Enabled && ar.ClientIP != "" && len(ar.BlockDomains) > 0 {
			addr, err := netip.ParseAddr(ar.ClientIP)
			if err != nil {
				continue
			}
			addrType := "ipv4_addr"
			if addr.Is6() {
				addrType = "ipv6_addr"
			}
			fmt.Fprintf(&b, "    set blk_dom_%d {\n        type %s\n        flags timeout\n        timeout 300s\n    }\n\n", idx, addrType)
		}
	}

	wanByName := map[string]domain.WANConfig{}
	wanIface := map[string]string{}
	for _, w := range cfg.WANs {
		wanIface[w.Name] = w.Interface
		wanByName[w.Name] = w
	}

	nowUTC := time.Now().UTC()
	// Native timeout sets are armed only after a trusted time observation.
	// Until then temporary permissions are closed and restrictions retained.
	if hasTimedACL(cfg.Security.ACLRules) {
		b.WriteString("    set acl_time_ready { type nf_proto; }\n")
		for i, acl := range cfg.Security.ACLRules {
			if acl.ExpiresAt == "" {
				continue
			}
			fmt.Fprintf(&b, "    set acl_time_%d { type nf_proto; flags timeout;", i)
			if acl.Action != "accept" {
				b.WriteString(" elements = { ipv4, ipv6 };")
			}
			b.WriteString(" }\n")
		}
	}

	// N05: Management LAN isolation in input_guard (only management LANs & lo may reach 443/22)
	b.WriteString("    chain input_guard {\n")
	b.WriteString("        type filter hook input priority 0; policy accept;\n")
	b.WriteString("        iifname \"lo\" accept\n")
	b.WriteString("        meta l4proto { tcp, udp } th dport 1053 drop\n")
	var dnsLANs []string
	for _, iface := range DNSAssociationPolicy(cfg).Interfaces {
		dnsLANs = append(dnsLANs, fmt.Sprintf("%q", iface))
	}
	if len(dnsLANs) > 0 {
		fmt.Fprintf(&b, "        iifname != { %s } meta l4proto { tcp, udp } th dport 53 drop\n", strings.Join(dnsLANs, ", "))
	} else {
		b.WriteString("        meta l4proto { tcp, udp } th dport 53 drop\n")
	}
	var managementBridges []string
	for _, lan := range cfg.LANs {
		if lan.IsManagement {
			managementBridges = append(managementBridges, fmt.Sprintf("%q", lan.BridgeName))
		}
	}
	if len(managementBridges) > 0 {
		fmt.Fprintf(&b, "        iifname != { %s } tcp dport { 443, 22 } drop\n", strings.Join(managementBridges, ", "))
	} else {
		b.WriteString("        tcp dport { 443, 22 } drop\n")
	}
	for i, acl := range cfg.Security.ACLRules {
		if acl.Direction == "input" {
			writeACLRule(&b, acl, cfg.Objects, i)
		}
	}
	b.WriteString("        ct state established,related accept\n")
	for _, l := range cfg.LANs {
		if l.IsManagement {
			fmt.Fprintf(&b, "        iifname %q tcp dport { 443, 22 } accept\n", l.BridgeName)
		} else {
			fmt.Fprintf(&b, "        iifname %q tcp dport { 443, 22 } drop\n", l.BridgeName)
		}
	}
	for _, w := range cfg.WANs {
		if w.EnableIPv6PD && w.Mode != domain.WANModeStatic {
			iface := wanSessionInterface(w)
			fmt.Fprintf(&b, "        iifname %q ip6 saddr fe80::/10 icmpv6 type nd-router-advert accept\n", iface)
			fmt.Fprintf(&b, "        iifname %q ip6 saddr fe80::/10 udp sport 547 udp dport 546 accept\n", iface)
		}
		fmt.Fprintf(&b, "        iifname %q icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, packet-too-big, time-exceeded, parameter-problem } accept\n", w.Interface)
		fmt.Fprintf(&b, "        iifname %q drop\n", w.Interface)
		if w.Mode == domain.WANModePPPoE {
			fmt.Fprintf(&b, "        iifname %q icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, packet-too-big, time-exceeded, parameter-problem } accept\n", wanSessionInterface(w))
			fmt.Fprintf(&b, "        iifname %q drop\n", wanSessionInterface(w))
		}
	}
	b.WriteString("    }\n\n")

	b.WriteString("    chain forward_guard {\n")
	b.WriteString("        type filter hook forward priority 0; policy accept;\n")
	if preferredPDUplink(orderedWANs(cfg)) != "" {
		for _, w := range cfg.WANs {
			fmt.Fprintf(&b, "        oifname %q meta nfproto ipv6 jump pd_source_guard\n", wanSessionInterface(w))
			if w.Mode == domain.WANModePPPoE {
				fmt.Fprintf(&b, "        oifname %q meta nfproto ipv6 jump pd_source_guard\n", w.Interface)
			}
		}
	}

	// SEC-06 quick WAN & per-client domain restrictions (before established,related to cut existing flows)
	for idx, ar := range cfg.Security.AccessRestrictions {
		if !ar.Enabled || ar.ClientIP == "" {
			continue
		}
		if addr, err := netip.ParseAddr(ar.ClientIP); err == nil {
			fam := "ip"
			if addr.Is6() {
				fam = "ip6"
			}
			if ar.BlockWAN {
				for _, w := range cfg.WANs {
					fmt.Fprintf(&b, "        %s saddr %s oifname %q drop\n", fam, ar.ClientIP, w.Interface)
					if w.Mode == domain.WANModePPPoE {
						fmt.Fprintf(&b, "        %s saddr %s oifname %q drop\n", fam, ar.ClientIP, wanSessionInterface(w))
					}
				}
			}
			if len(ar.BlockDomains) > 0 {
				fmt.Fprintf(&b, "        %s saddr %s %s daddr @blk_dom_%d drop\n", fam, ar.ClientIP, fam, idx)
			}
		}
	}

	// DNS-06 optional block external port 53
	if cfg.DNS.BlockExternalDNS53 {
		for _, w := range cfg.WANs {
			fmt.Fprintf(&b, "        oifname %q meta l4proto { tcp, udp } th dport 53 drop\n", w.Interface)
			if w.Mode == domain.WANModePPPoE {
				fmt.Fprintf(&b, "        oifname %q meta l4proto { tcp, udp } th dport 53 drop\n", wanSessionInterface(w))
			}
		}
	}

	// N05: SEC-02 custom ACL rules compiled in EXACT visible first-match order (NEVER split accept/drop!)
	// Placed before established,related so deny/reject cuts matching existing flows immediately while
	// earlier accept rules are preserved over later deny rules.
	for i, acl := range cfg.Security.ACLRules {
		if acl.Direction == "" || acl.Direction == "forward" {
			writeACLRule(&b, acl, cfg.Objects, i)
		}
	}

	// SEC-07 optional per-IP connection limit
	if cfg.Security.ConnLimitPerIP > 0 {
		fmt.Fprintf(&b, "        ct state new add @connlimit_v4 { ip saddr ct count over %d } drop\n", cfg.Security.ConnLimitPerIP)
		fmt.Fprintf(&b, "        ct state new add @connlimit_v6 { ip6 saddr ct count over %d } drop\n", cfg.Security.ConnLimitPerIP)
	}

	b.WriteString("        ct state established,related accept\n")

	// Accept an IPv4 forward only once conntrack confirms destination NAT.
	// IPv6 uses native explicit ingress permission, with no NAT66.
	for _, pf := range cfg.Security.PortForwards {
		w, ok := wanByName[pf.WANName]
		addr, err := netip.ParseAddr(pf.IntIP)
		if !ok || err != nil {
			continue
		}
		proto := pf.Proto
		if proto != "udp" {
			proto = "tcp"
		}
		if addr.Is4() {
			fmt.Fprintf(&b, "        iifname %q ct status dnat ct original ip daddr @%s ct original proto-dst %d ip daddr %s %s dport %d ct mark set 0x40 accept\n", wanSessionInterface(w), wanAddressSet(w), pf.ExtPort, addr, proto, pf.IntPort)
		} else if pf.ExtPort == pf.IntPort {
			fmt.Fprintf(&b, "        iifname %q ip6 daddr %s %s dport %d ct mark set 0x40 accept\n", wanSessionInterface(w), addr, proto, pf.IntPort)
		}
	}

	if cfg.Security.CrossLANIsolated && len(cfg.LANs) > 1 {
		for _, a := range cfg.LANs {
			for _, c := range cfg.LANs {
				if a.BridgeName != c.BridgeName {
					fmt.Fprintf(&b, "        iifname %q oifname %q drop\n", a.BridgeName, c.BridgeName)
				}
			}
		}
	}
	for _, w := range cfg.WANs {
		if w.Mode == domain.WANModePPPoE && w.MSSClamp > 0 {
			fmt.Fprintf(&b, "        oifname %q tcp flags syn tcp option maxseg size set %d\n", w.Interface, w.MSSClamp)
			fmt.Fprintf(&b, "        oifname %q tcp flags syn tcp option maxseg size set %d\n", wanSessionInterface(w), w.MSSClamp)
		}
		fmt.Fprintf(&b, "        iifname %q ct mark set 0x40\n", w.Interface)
		fmt.Fprintf(&b, "        iifname %q drop\n", w.Interface)
		if w.Mode == domain.WANModePPPoE {
			fmt.Fprintf(&b, "        iifname %q ct mark set 0x40\n", wanSessionInterface(w))
			fmt.Fprintf(&b, "        iifname %q drop\n", wanSessionInterface(w))
		}
	}
	b.WriteString("    }\n\n")
	if preferredPDUplink(orderedWANs(cfg)) != "" {
		b.WriteString("    chain pd_source_guard {\n        iifname . oifname . ip6 saddr @pd_forward_sources return\n        drop\n    }\n\n")
		b.WriteString("    chain pd_output_guard {\n        type filter hook output priority 0; policy accept;\n")
		for _, w := range cfg.WANs {
			fmt.Fprintf(&b, "        oifname %q meta nfproto ipv6 jump pd_local_source_guard\n", wanSessionInterface(w))
			if w.Mode == domain.WANModePPPoE {
				fmt.Fprintf(&b, "        oifname %q meta nfproto ipv6 jump pd_local_source_guard\n", w.Interface)
			}
		}
		b.WriteString("    }\n\n    chain pd_local_source_guard {\n        ip6 saddr { ::, fe80::/10 } ip6 daddr { fe80::/10, ff00::/8 } return\n        oifname . ip6 saddr @pd_output_sources return\n        drop\n    }\n\n")
	}

	emergDirect := EffectiveEmergencyDirect(cfg.Policy, nowUTC)
	if !emergDirect && cfg.Policy.EnableLevel1CNv4 && v4Deliverable {
		b.WriteString("    chain level1_mark_v4 {\n")
		b.WriteString("        ip daddr @cn_ip_v4 return\n")
		b.WriteString("        meta mark set 0x10\n")
		b.WriteString("    }\n\n")
	}
	if !emergDirect && cfg.Policy.EnableLevel1CNv6 && v6Deliverable {
		b.WriteString("    chain level1_mark_v6 {\n")
		b.WriteString("        ip6 daddr @cn_ip_v6 return\n")
		b.WriteString("        meta mark set 0x10\n")
		b.WriteString("    }\n\n")
	}

	// L03: Build LAN bridge ingress match so only legitimate LAN-origin traffic can receive fwmark 0x10 (outer anti-loop)
	lanBridges := make([]string, 0, len(cfg.LANs))
	for _, l := range cfg.LANs {
		if l.BridgeName != "" {
			lanBridges = append(lanBridges, fmt.Sprintf("%q", l.BridgeName))
		}
	}
	lanIifMatch := ""
	if len(lanBridges) == 1 {
		lanIifMatch = "iifname " + lanBridges[0] + " "
	} else if len(lanBridges) > 1 {
		lanIifMatch = "iifname { " + strings.Join(lanBridges, ", ") + " } "
	}

	hasLineIPList := false
	for _, lr := range cfg.Policy.LineRules {
		if lr.DstIPList != "" {
			hasLineIPList = true
			break
		}
	}
	if hasLineIPList {
		b.WriteString("    chain prerouting_line_mark {\n")
		b.WriteString("        type filter hook prerouting priority mangle - 5; policy accept;\n")
		for _, lr := range cfg.Policy.LineRules {
			if lr.DstIPList == "" {
				continue
			}
			w, ok := wanByName[lr.TargetWAN]
			if !ok || w.RouteTable <= 0 {
				continue
			}
			mark := lineRouteMark(w.RouteTable)
			setV4 := iplist.IPListSetName(lr.DstIPList, "v4")
			setV6 := iplist.IPListSetName(lr.DstIPList, "v6")
			srcs := expandLineCIDRs(lr.SrcCIDR, lr.SrcGroup, cfg.Objects)
			if len(srcs) == 0 {
				continue
			}
			for _, s := range srcs {
				if s == "" {
					fmt.Fprintf(&b, "        %sip daddr @%s meta mark set 0x%x accept\n", lanIifMatch, setV4, mark)
					fmt.Fprintf(&b, "        %sip6 daddr @%s meta mark set 0x%x accept\n", lanIifMatch, setV6, mark)
				} else if strings.Contains(s, ":") {
					fmt.Fprintf(&b, "        %sip6 saddr %s ip6 daddr @%s meta mark set 0x%x accept\n", lanIifMatch, s, setV6, mark)
				} else {
					fmt.Fprintf(&b, "        %sip saddr %s ip daddr @%s meta mark set 0x%x accept\n", lanIifMatch, s, setV4, mark)
				}
			}
		}
		b.WriteString("    }\n\n")
	}

	b.WriteString("    chain prerouting_divert {\n")
	b.WriteString("        type filter hook prerouting priority mangle; policy accept;\n")
	b.WriteString("        ct mark 0x40 accept\n")
	b.WriteString("        ip6 daddr ff00::/8 accept\n")
	b.WriteString("        ip6 daddr { ::1/128, fc00::/7, fe80::/10 } accept\n")
	b.WriteString("        ip daddr { 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255 } accept\n")
	b.WriteString("        ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 } accept\n")
	for _, w := range cfg.WANs {
		if w.ModemMgmtCIDR == "" {
			continue
		}
		if spec, err := domain.ResolveModemMgmt(w.ModemMgmtCIDR); err == nil {
			fmt.Fprintf(&b, "        ip daddr %s accept\n", spec.TargetSubnet.String())
		}
	}
	if !emergDirect {
		// POL-04 custom path rules (evaluated before default Level-1 CN IP split, LAN-scoped for proxy_tun/inherit_default)
		for _, cp := range cfg.Policy.CustomPaths {
			if !cp.Enabled {
				continue
			}
			writeCustomPathRule(&b, cp, cfg.Objects, cfg.Policy, lanIifMatch, v4Deliverable, v6Deliverable)
		}
		// No permissive verdict for an unmatched address. Continue the
		// original path in this chain when the scoped lookup does not match.
		b.WriteString("        meta nfproto @dns_assoc_ready jump dns_assoc_grants\n")
		// POL-01 / L03: dual-stack Level-1 CN IP split (LAN-only ingress + per-family D56/D79 deliverability)
		if cfg.Policy.EnableLevel1CNv4 && v4Deliverable {
			fmt.Fprintf(&b, "        %smeta nfproto ipv4 jump level1_mark_v4\n", lanIifMatch)
		}
		if cfg.Policy.EnableLevel1CNv6 && v6Deliverable {
			fmt.Fprintf(&b, "        %smeta nfproto ipv6 jump level1_mark_v6\n", lanIifMatch)
		}
	}
	b.WriteString("    }\n\n")

	// SEC-04 / N06: DNAT prerouting chain (WAN ingress + PPPoE ppp* + Hairpin LAN-side DNAT)
	if len(cfg.Security.PortForwards) > 0 {
		b.WriteString("    chain prerouting_dnat {\n")
		b.WriteString("        type nat hook prerouting priority dstnat; policy accept;\n")
		for _, pf := range cfg.Security.PortForwards {
			if pf.IntIP == "" {
				continue
			}
			addr, err := netip.ParseAddr(pf.IntIP)
			if err != nil || !addr.Is4() {
				continue
			}
			proto := pf.Proto
			if proto != "udp" {
				proto = "tcp"
			}
			w, ok := wanByName[pf.WANName]
			if !ok {
				continue
			}
			match := fmt.Sprintf("ip daddr @%s fib daddr type local", wanAddressSet(w))
			if pf.WANIP != "" {
				target, err := netip.ParseAddr(pf.WANIP)
				if err != nil || !target.Is4() {
					continue
				}
				match += fmt.Sprintf(" ip daddr %s", target)
			}
			fmt.Fprintf(&b, "        iifname %q %s %s dport %d dnat ip to %s:%d\n", wanSessionInterface(w), match, proto, pf.ExtPort, addr, pf.IntPort)
			if pf.HairpinNAT {
				for _, l := range cfg.LANs {
					fmt.Fprintf(&b, "        iifname %q %s %s dport %d dnat ip to %s:%d\n", l.BridgeName, match, proto, pf.ExtPort, addr, pf.IntPort)
				}
			}
		}
		b.WriteString("    }\n\n")
	}

	b.WriteString("    chain postrouting_nat {\n")
	b.WriteString("        type nat hook postrouting priority srcnat; policy accept;\n")
	// Hairpin NAT SNAT for explicitly enabled port forwards (covers primary + ExtraCIDRs)
	for _, pf := range cfg.Security.PortForwards {
		if !pf.HairpinNAT || pf.IntIP == "" {
			continue
		}
		addr, err := netip.ParseAddr(pf.IntIP)
		if err != nil || !addr.Is4() {
			continue
		}
		w, ok := wanByName[pf.WANName]
		if !ok {
			continue
		}
		proto := pf.Proto
		if proto != "udp" {
			proto = "tcp"
		}
		for _, l := range cfg.LANs {
			for _, cidr := range append([]string{l.CIDR}, l.ExtraCIDRs...) {
				if p, err := netip.ParsePrefix(cidr); err == nil && p.Addr().Is4() {
					fmt.Fprintf(&b, "        iifname %q oifname %q ct status dnat ct original ip daddr @%s ct original proto-dst %d ip saddr %s ip daddr %s %s dport %d masquerade\n", l.BridgeName, l.BridgeName, wanAddressSet(w), pf.ExtPort, cidr, pf.IntIP, proto, pf.IntPort)
				}
			}
		}
	}
	for _, nr := range cfg.Security.NATRules {
		w, hasW := wanByName[nr.OutWAN]
		oif := wanIface[nr.OutWAN]
		if oif == "" {
			oif = nr.OutWAN
		}
		if oif == "" || nr.SrcCIDR == "" {
			continue
		}
		emitNAT := func(outIf string) {
			switch nr.Action {
			case "exempt":
				fmt.Fprintf(&b, "        oifname %q ip saddr %s return\n", outIf, nr.SrcCIDR)
			case "snat":
				if nr.SNATIP != "" {
					fmt.Fprintf(&b, "        oifname %q ip saddr %s snat to %s\n", outIf, nr.SrcCIDR, nr.SNATIP)
				}
			case "masquerade":
				fmt.Fprintf(&b, "        oifname %q ip saddr %s masquerade\n", outIf, nr.SrcCIDR)
			}
		}
		emitNAT(oif)
		if hasW && w.Mode == domain.WANModePPPoE {
			emitNAT(wanSessionInterface(w))
		}
	}
	// N06: Auto IPv4 NAT covers BOTH primary CIDR and ExtraCIDRs (IPv4 only; zero NAT66)
	if cfg.Security.IsAutoIPv4NATEnabled() {
		for _, w := range cfg.WANs {
			for _, l := range cfg.LANs {
				for _, cidr := range append([]string{l.CIDR}, l.ExtraCIDRs...) {
					if p, err := netip.ParsePrefix(cidr); err == nil && p.Addr().Is4() {
						fmt.Fprintf(&b, "        oifname %q ip saddr %s masquerade\n", w.Interface, cidr)
						if w.Mode == domain.WANModePPPoE {
							fmt.Fprintf(&b, "        oifname %q ip saddr %s masquerade\n", wanSessionInterface(w), cidr)
						}
					}
				}
			}
		}
	}
	b.WriteString("    }\n")
	b.WriteString("}\n")
	return b.String()
}

func writeCustomPathRule(b *strings.Builder, cp domain.CustomPathRule, obj domain.ObjectCatalog, pol domain.PolicyConfig, lanIifMatch string, v4Deliverable, v6Deliverable bool) {
	// Resolve source IP/CIDR selectors (OBJ-01 device group + OBJ-02 IP group + SrcCIDR)
	var srcs []string
	var macs []string
	if cp.SrcCIDR != "" {
		srcs = append(srcs, cp.SrcCIDR)
	}
	if cp.SrcGroup != "" {
		members := obj.IPGroups[cp.SrcGroup]
		if len(members) == 0 && cp.SrcCIDR == "" && cp.SrcDeviceGroup == "" && cp.SrcMACGroup == "" {
			return // Empty IP group matches zero traffic
		}
		srcs = append(srcs, members...)
	}
	if cp.SrcDeviceGroup != "" {
		devNames := obj.DeviceGroups[cp.SrcDeviceGroup]
		if len(devNames) == 0 {
			return // Empty device group matches zero traffic
		}
		devByName := map[string]domain.DeviceEntry{}
		for _, d := range obj.Devices {
			devByName[d.Name] = d
		}
		matchedAny := false
		for _, dn := range devNames {
			if d, ok := devByName[dn]; ok {
				if d.IP != "" {
					srcs = append(srcs, d.IP)
					matchedAny = true
				} else if d.MAC != "" {
					macs = append(macs, strings.ToLower(d.MAC))
					matchedAny = true
				}
			}
		}
		if !matchedAny {
			return
		}
	}
	if cp.SrcMACGroup != "" {
		mg := obj.MACGroups[cp.SrcMACGroup]
		if len(mg) == 0 {
			return // Empty MAC group matches zero traffic
		}
		for _, m := range mg {
			macs = append(macs, strings.ToLower(strings.TrimSpace(m)))
		}
	}
	if len(srcs) == 0 {
		srcs = []string{""}
	}

	// Resolve destination selectors (OBJ-02 IP group + DstCIDR + OBJ-08 IP library)
	type dstSpec struct {
		fam  string // "ip", "ip6", or ""
		expr string // e.g. "1.1.1.0/24" or "@iplist_cu_ipv4_v4"
	}
	var dsts []dstSpec
	if cp.DstCIDR != "" {
		fam := "ip"
		if strings.Contains(cp.DstCIDR, ":") {
			fam = "ip6"
		}
		dsts = append(dsts, dstSpec{fam: fam, expr: cp.DstCIDR})
	}
	if cp.DstGroup != "" {
		members := obj.IPGroups[cp.DstGroup]
		if len(members) == 0 && cp.DstCIDR == "" && cp.DstIPList == "" {
			return // Empty IP group matches zero traffic
		}
		for _, m := range members {
			fam := "ip"
			if strings.Contains(m, ":") {
				fam = "ip6"
			}
			dsts = append(dsts, dstSpec{fam: fam, expr: m})
		}
	}
	if cp.DstIPList != "" {
		dsts = append(dsts,
			dstSpec{fam: "ip", expr: "@" + iplist.IPListSetName(cp.DstIPList, "v4")},
			dstSpec{fam: "ip6", expr: "@" + iplist.IPListSetName(cp.DstIPList, "v6")},
		)
	}
	if len(dsts) == 0 {
		dsts = []dstSpec{{fam: "", expr: ""}}
	}

	// Resolve OBJ-06 protocol group
	protoClause := ""
	allowedProtos := map[string]bool{}
	if cp.ProtocolGroup != "" {
		protos := obj.ProtocolGroups[cp.ProtocolGroup]
		if len(protos) == 0 {
			return // Empty protocol group matches zero traffic
		}
		lower := make([]string, len(protos))
		for i, p := range protos {
			lp := strings.ToLower(strings.TrimSpace(p))
			lower[i] = lp
			allowedProtos[lp] = true
		}
		if len(lower) == 1 {
			protoClause = "meta l4proto " + lower[0]
		} else {
			protoClause = "meta l4proto { " + strings.Join(lower, ", ") + " }"
		}
	}

	// Resolve OBJ-05 port group into tcp/udp clauses (intersecting with ProtocolGroup when both are set;
	// tcp/udp dport already implies meta l4proto tcp/udp so protoClause is omitted when pc != "").
	var portClauses []string
	if cp.PortGroup != "" {
		entries := obj.PortGroups[cp.PortGroup]
		if len(entries) == 0 {
			return // Empty port group matches zero traffic
		}
		var tcpPorts, udpPorts []string
		for _, raw := range entries {
			s := strings.ToLower(strings.TrimSpace(raw))
			switch {
			case strings.HasPrefix(s, "tcp:"):
				tcpPorts = append(tcpPorts, strings.TrimPrefix(s, "tcp:"))
			case strings.HasPrefix(s, "udp:"):
				udpPorts = append(udpPorts, strings.TrimPrefix(s, "udp:"))
			case strings.HasPrefix(s, "both:"):
				p := strings.TrimPrefix(s, "both:")
				tcpPorts = append(tcpPorts, p)
				udpPorts = append(udpPorts, p)
			default:
				tcpPorts = append(tcpPorts, s)
				udpPorts = append(udpPorts, s)
			}
		}
		if len(tcpPorts) > 0 && (len(allowedProtos) == 0 || allowedProtos["tcp"]) {
			portClauses = append(portClauses, "tcp dport { "+strings.Join(tcpPorts, ", ")+" }")
		}
		if len(udpPorts) > 0 && (len(allowedProtos) == 0 || allowedProtos["udp"]) {
			portClauses = append(portClauses, "udp dport { "+strings.Join(udpPorts, ", ")+" }")
		}
		if len(portClauses) == 0 {
			return
		}
	} else {
		portClauses = []string{""}
	}

	// Resolve OBJ-07 time group into nftables meta day/hour clauses
	var timeClauses []string
	if cp.TimeGroup != "" {
		var tg *domain.TimeGroup
		for i := range obj.TimeGroups {
			if obj.TimeGroups[i].Name == cp.TimeGroup {
				tg = &obj.TimeGroups[i]
				break
			}
		}
		if tg == nil || len(tg.Days) == 0 {
			return // Empty or missing time group matches zero traffic
		}
		dayFull := map[string]string{
			"Sun": `"Sunday"`, "Mon": `"Monday"`, "Tue": `"Tuesday"`,
			"Wed": `"Wednesday"`, "Thu": `"Thursday"`, "Fri": `"Friday"`, "Sat": `"Saturday"`,
		}
		nextDayMap := map[string]string{
			"Sun": `"Monday"`, "Mon": `"Tuesday"`, "Tue": `"Wednesday"`,
			"Wed": `"Thursday"`, "Thu": `"Friday"`, "Fri": `"Saturday"`, "Sat": `"Sunday"`,
		}
		var days, nextDays []string
		for _, d := range tg.Days {
			if f, ok := dayFull[d]; ok {
				days = append(days, f)
				nextDays = append(nextDays, nextDayMap[d])
			}
		}
		if len(days) == 0 {
			return
		}
		dayExpr := "meta day { " + strings.Join(days, ", ") + " }"
		if tg.StartTime != "" && tg.EndTime != "" {
			if tg.StartTime < tg.EndTime {
				timeClauses = append(timeClauses, fmt.Sprintf(`%s meta hour %q-%q`, dayExpr, tg.StartTime, tg.EndTime))
			} else {
				// Cross-midnight window split cleanly across current day evening + next day morning
				timeClauses = append(timeClauses,
					fmt.Sprintf(`%s meta hour >= %q`, dayExpr, tg.StartTime),
					fmt.Sprintf(`meta day { %s } meta hour < %q`, strings.Join(nextDays, ", "), tg.EndTime),
				)
			}
		} else {
			timeClauses = append(timeClauses, dayExpr)
		}
	} else {
		timeClauses = []string{""}
	}

	macClause := ""
	if len(macs) == 1 {
		macClause = "ether saddr " + macs[0]
	} else if len(macs) > 1 {
		macClause = "ether saddr { " + strings.Join(macs, ", ") + " }"
	}

	emitVerdict := func(fam string, matchStr string) {
		famDeliverable := v4Deliverable
		if fam == "ip6" {
			famDeliverable = v6Deliverable
		}
		switch cp.Action {
		case "strict_proxy":
			if famDeliverable {
				fmt.Fprintf(b, "        %s%s meta mark set 0x10 accept\n", lanIifMatch, matchStr)
			} else {
				// AUD-P1-003: strict_proxy MUST fail-closed (drop), never silently fall back to direct WAN
				fmt.Fprintf(b, "        %s%s drop\n", lanIifMatch, matchStr)
			}
		case "proxy_tun":
			if famDeliverable {
				fmt.Fprintf(b, "        %s%s meta mark set 0x10 accept\n", lanIifMatch, matchStr)
			}
		case "inherit_default":
			if fam == "ip" && pol.EnableLevel1CNv4 && v4Deliverable {
				fmt.Fprintf(b, "        %s%s goto level1_mark_v4\n", lanIifMatch, matchStr)
			} else if fam == "ip6" && pol.EnableLevel1CNv6 && v6Deliverable {
				fmt.Fprintf(b, "        %s%s goto level1_mark_v6\n", lanIifMatch, matchStr)
			} else {
				fmt.Fprintf(b, "        %s accept\n", matchStr)
			}
		default:
			fmt.Fprintf(b, "        %s accept\n", matchStr)
		}
	}

	for _, s := range srcs {
		sFam := ""
		if s != "" {
			if strings.Contains(s, ":") {
				sFam = "ip6"
			} else {
				sFam = "ip"
			}
		}
		for _, d := range dsts {
			if sFam != "" && d.fam != "" && sFam != d.fam {
				continue
			}
			fams := []string{sFam}
			if sFam == "" && d.fam != "" {
				fams = []string{d.fam}
			} else if sFam == "" && d.fam == "" {
				fams = []string{"ip", "ip6"}
			}
			for _, fam := range fams {
				for _, pc := range portClauses {
					for _, tc := range timeClauses {
						var parts []string
						if macClause != "" {
							parts = append(parts, macClause)
						}
						if s != "" {
							parts = append(parts, fmt.Sprintf("%s saddr %s", sFam, s))
						}
						if d.expr != "" {
							parts = append(parts, fmt.Sprintf("%s daddr %s", d.fam, d.expr))
						}
						if pc != "" {
							parts = append(parts, pc)
						} else if protoClause != "" {
							parts = append(parts, protoClause)
						}
						if tc != "" {
							parts = append(parts, tc)
						}
						if len(parts) == 0 {
							continue
						}
						if s == "" && d.expr == "" {
							nf := "ipv4"
							if fam == "ip6" {
								nf = "ipv6"
							}
							parts = append([]string{"meta nfproto " + nf}, parts...)
						}
						emitVerdict(fam, strings.Join(parts, " "))
					}
				}
			}
		}
	}
}

func writeACLRule(b *strings.Builder, acl domain.ACLRule, obj domain.ObjectCatalog, index int) {
	if acl.Disabled {
		return
	}
	// V01: Distinguish "no group selected" vs "group selected with 0 members".
	// An empty object group MUST match ZERO traffic (never drop saddr/daddr to match all!).
	var srcs []string
	if acl.SrcCIDR != "" {
		srcs = append(srcs, acl.SrcCIDR)
	}
	if acl.SrcGroup != "" {
		members := obj.IPGroups[acl.SrcGroup]
		if len(members) == 0 && acl.SrcCIDR == "" && acl.SrcDeviceGroup == "" {
			return // Selected SrcGroup is empty -> zero-match rule
		}
		srcs = append(srcs, members...)
	}
	if acl.SrcDeviceGroup != "" {
		devNames := obj.DeviceGroups[acl.SrcDeviceGroup]
		if len(devNames) == 0 {
			return
		}
		devByName := map[string]domain.DeviceEntry{}
		for _, d := range obj.Devices {
			devByName[d.Name] = d
		}
		matched := false
		for _, dn := range devNames {
			if d, ok := devByName[dn]; ok && d.IP != "" {
				srcs = append(srcs, d.IP)
				matched = true
			}
		}
		if !matched {
			return
		}
	}
	if len(srcs) == 0 {
		srcs = []string{""}
	}

	var dsts []string
	if acl.DstCIDR != "" {
		dsts = append(dsts, acl.DstCIDR)
	}
	if acl.DstGroup != "" {
		dsts = append(dsts, obj.IPGroups[acl.DstGroup]...)
		if len(dsts) == 0 {
			return // Selected DstGroup is empty -> zero-match rule
		}
	} else if len(dsts) == 0 {
		dsts = []string{""}
	}

	// Resolve optional OBJ-05 port group
	var portGroupClauses []string
	if acl.PortGroup != "" {
		entries := obj.PortGroups[acl.PortGroup]
		if len(entries) == 0 {
			return
		}
		var tcpPorts, udpPorts []string
		for _, raw := range entries {
			s := strings.ToLower(strings.TrimSpace(raw))
			switch {
			case strings.HasPrefix(s, "tcp:"):
				tcpPorts = append(tcpPorts, strings.TrimPrefix(s, "tcp:"))
			case strings.HasPrefix(s, "udp:"):
				udpPorts = append(udpPorts, strings.TrimPrefix(s, "udp:"))
			case strings.HasPrefix(s, "both:"):
				p := strings.TrimPrefix(s, "both:")
				tcpPorts = append(tcpPorts, p)
				udpPorts = append(udpPorts, p)
			default:
				tcpPorts = append(tcpPorts, s)
				udpPorts = append(udpPorts, s)
			}
		}
		if len(tcpPorts) > 0 && (acl.Proto == "" || acl.Proto == "any" || acl.Proto == "tcp") {
			portGroupClauses = append(portGroupClauses, "tcp dport { "+strings.Join(tcpPorts, ", ")+" }")
		}
		if len(udpPorts) > 0 && (acl.Proto == "" || acl.Proto == "any" || acl.Proto == "udp") {
			portGroupClauses = append(portGroupClauses, "udp dport { "+strings.Join(udpPorts, ", ")+" }")
		}
		if len(portGroupClauses) == 0 {
			return
		}
	} else {
		portGroupClauses = []string{""}
	}

	// Resolve optional OBJ-07 time group
	var timeClauses []string
	if acl.TimeGroup != "" {
		var tg *domain.TimeGroup
		for i := range obj.TimeGroups {
			if obj.TimeGroups[i].Name == acl.TimeGroup {
				tg = &obj.TimeGroups[i]
				break
			}
		}
		if tg == nil || len(tg.Days) == 0 {
			return
		}
		dayFull := map[string]string{
			"Sun": `"Sunday"`, "Mon": `"Monday"`, "Tue": `"Tuesday"`,
			"Wed": `"Wednesday"`, "Thu": `"Thursday"`, "Fri": `"Friday"`, "Sat": `"Saturday"`,
		}
		nextDayMap := map[string]string{
			"Sun": `"Monday"`, "Mon": `"Tuesday"`, "Tue": `"Wednesday"`,
			"Wed": `"Thursday"`, "Thu": `"Friday"`, "Fri": `"Saturday"`, "Sat": `"Sunday"`,
		}
		var days, nextDays []string
		for _, d := range tg.Days {
			if f, ok := dayFull[d]; ok {
				days = append(days, f)
				nextDays = append(nextDays, nextDayMap[d])
			}
		}
		if len(days) == 0 {
			return
		}
		dayExpr := "meta day { " + strings.Join(days, ", ") + " }"
		if tg.StartTime != "" && tg.EndTime != "" {
			if tg.StartTime < tg.EndTime {
				timeClauses = append(timeClauses, fmt.Sprintf(`%s meta hour %q-%q`, dayExpr, tg.StartTime, tg.EndTime))
			} else {
				timeClauses = append(timeClauses,
					fmt.Sprintf(`%s meta hour >= %q`, dayExpr, tg.StartTime),
					fmt.Sprintf(`meta day { %s } meta hour < %q`, strings.Join(nextDays, ", "), tg.EndTime),
				)
			}
		} else {
			timeClauses = append(timeClauses, dayExpr)
		}
	} else {
		timeClauses = []string{""}
	}

	for _, s := range srcs {
		sFam := ""
		if s != "" {
			sFam = "ip"
			if strings.Contains(s, ":") {
				sFam = "ip6"
			}
		}
		for _, d := range dsts {
			dFam := ""
			if d != "" {
				dFam = "ip"
				if strings.Contains(d, ":") {
					dFam = "ip6"
				}
			}
			// Skip mismatched IPv4/IPv6 combinations
			if sFam != "" && dFam != "" && sFam != dFam {
				continue
			}
			for _, pgc := range portGroupClauses {
				for _, tc := range timeClauses {
					var parts []string
					if s != "" {
						parts = append(parts, fmt.Sprintf("%s saddr %s", sFam, s))
					}
					if d != "" {
						parts = append(parts, fmt.Sprintf("%s daddr %s", dFam, d))
					}
					if pgc != "" {
						parts = append(parts, pgc)
					} else if acl.Proto == "tcp" || acl.Proto == "udp" {
						if acl.DstPort > 0 {
							parts = append(parts, fmt.Sprintf("%s dport %d", acl.Proto, acl.DstPort))
						} else {
							parts = append(parts, fmt.Sprintf("meta l4proto %s", acl.Proto))
						}
					} else {
						switch acl.Proto {
						case "icmp":
							if sFam == "ip6" || dFam == "ip6" {
								continue
							}
							parts = append(parts, "meta l4proto icmp")
						case "icmpv6":
							if sFam == "ip" || dFam == "ip" {
								continue
							}
							parts = append(parts, "meta l4proto ipv6-icmp")
						case "", "any":
						default:
							continue
						}
					}
					if tc != "" {
						parts = append(parts, tc)
					}
					if len(parts) == 0 {
						continue
					}
					if acl.ExpiresAt != "" {
						parts = append(parts, fmt.Sprintf("meta nfproto @acl_time_%d", index))
					}
					fmt.Fprintf(b, "        %s %s\n", strings.Join(parts, " "), acl.Action)
				}
			}
		}
	}
}

// RenderUnbound generates an AppArmor-compliant (/etc/unbound/) unbound config
// honoring N07: IsPrimary ordering, strict NoPlaintextFallback (zero plaintext when true),
// real TLS CA bundle verification, and optional DNSSEC (DNS-06).
func RenderUnbound(cfg domain.BaseConfig) string {
	dir := cfg.DNS.UnboundConfigDir
	if dir == "" {
		dir = "/etc/unbound/nexvia"
	}
	modCfg := "iterator"
	if cfg.DNS.EnableDNSSEC {
		modCfg = "validator iterator"
	}
	var b strings.Builder
	// The existing configuration transaction restarts Unbound when its
	// effective configuration changes. Invalidate cached answers when the
	// selected upstream set, protocol or scheme changes.
	fmt.Fprintf(&b, "# Active upstream configuration: %x\n", sha256.Sum256([]byte(RenderDnsdist(cfg))))
	fmt.Fprintf(&b, "server:\n    interface: 127.0.0.1\n    port: 5335\n    do-daemonize: no\n    directory: %q\n    pidfile: \"\"\n    module-config: %q\n    access-control: 127.0.0.0/8 allow\n", dir, modCfg)
	if cfg.DNS.EnableDNSSEC {
		b.WriteString("    auto-trust-anchor-file: \"/usr/share/dns/root.key\"\n")
	}
	// The ingress now sends ordinary public queries directly to Unbound.
	// Keep rebinding protection on that path as well as the local dnsmasq path.
	if cfg.DNS.IsRebindProtectionEnabled() {
		for _, prefix := range []string{"0.0.0.0/8", "10.0.0.0/8", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.168.0.0/16", "::/128", "::1/128", "fc00::/7", "fe80::/10", "::ffff:10.0.0.0/104", "::ffff:127.0.0.0/104", "::ffff:169.254.0.0/112", "::ffff:172.16.0.0/108", "::ffff:192.168.0.0/112"} {
			fmt.Fprintf(&b, "    private-address: %s\n", prefix)
		}
	}
	// Local liveness probe is independent of upstream health and cache state.
	b.WriteString("    local-zone: \"nexvia-dns-health.invalid.\" static\n")

	// Unbound owns recursion, cache and optional DNSSEC validation. The
	// loopback DNS dispatcher owns ordered, authenticated upstream selection.
	b.WriteString("    do-not-query-localhost: no\n")
	// The only forwarder is the local dispatcher. Keep probing it after a
	// transient all-upstream outage instead of waiting for stale infra state.
	b.WriteString("    infra-keep-probing: yes\n")
	b.WriteString("\nforward-zone:\n    name: \".\"\n    forward-addr: 127.0.0.1@5354\n    forward-first: no\n")
	if cfg.DNS.EnableDNSSEC {
		// Explicit domain forwarders must still pass the validator. dnsmasq
		// retains the policy's local refusal for disallowed plaintext.
		for _, policy := range cfg.DNS.ResolvePolicies {
			if policy.Upstream == "" {
				continue
			}
			address, err := policy.UpstreamAddress()
			if err != nil || (cfg.DNS.NoPlaintextFallback && !address.IsLoopback()) {
				continue
			}
			port := "53"
			if _, configured, ok := strings.Cut(policy.Upstream, "#"); ok {
				port = configured
			}
			fmt.Fprintf(&b, "\nforward-zone:\n    name: %q\n    forward-addr: %s@%s\n    forward-first: no\n", strings.TrimSuffix(policy.Domain, ".")+".", address, port)
		}
	}
	return b.String()
}

// DNSAssociationPolicy carries only the LAN and domain metadata required
// by the confined association writer, without credentials or other config.
type dnsIngressBinding struct {
	interfaceName string
	address       string
}

// DHCP interfaces were implicitly included by dnsmasq; RA also advertises
// the router as DNS server. Other LANs require an explicit listening address.
func dnsIngressBindings(cfg domain.BaseConfig) []dnsIngressBinding {
	var bindings []dnsIngressBinding
	for _, lan := range cfg.LANs {
		dhcp := lan.DHCPEnabled && ((lan.DHCPStart != "" && lan.DHCPEnd != "") || len(lan.DHCPPools) > 0)
		if dhcp {
			bindings = append(bindings, dnsIngressBinding{lan.BridgeName, "0.0.0.0:53"})
		}
		if dhcp || lan.EnableIPv6RA {
			bindings = append(bindings, dnsIngressBinding{lan.BridgeName, "[::]:53"})
		}
		for _, raw := range cfg.DNS.ListenAddrs {
			addr, err := netip.ParseAddr(raw)
			if err != nil || addr.IsLoopback() || dhcp || (addr.Is6() && lan.EnableIPv6RA) {
				continue
			}
			for _, network := range append([]string{lan.CIDR}, lan.ExtraCIDRs...) {
				if prefix, err := netip.ParsePrefix(network); err == nil && prefix.Addr() == addr {
					bindings = append(bindings, dnsIngressBinding{lan.BridgeName, netip.AddrPortFrom(addr, 53).String()})
					break
				}
			}
		}
	}
	return bindings
}

func DNSAssociationPolicy(cfg domain.BaseConfig) dnsassociation.Policy {
	policy := dnsassociation.Policy{Domains: append([]string(nil), cfg.DNS.NFTSetDirectDomain...)}
	for _, binding := range dnsIngressBindings(cfg) {
		found := false
		for _, iface := range policy.Interfaces {
			if iface == binding.interfaceName {
				found = true
				break
			}
		}
		if !found {
			policy.Interfaces = append(policy.Interfaces, binding.interfaceName)
		}
	}
	for _, rule := range cfg.DNS.ResolvePolicies {
		if rule.DirectNFTSet {
			policy.Domains = append(policy.Domains, rule.Domain)
		}
	}
	return policy
}

func RenderDNSAssociationPolicy(cfg domain.BaseConfig) string {
	raw, _ := json.Marshal(DNSAssociationPolicy(cfg))
	return string(raw) + "\n"
}

func RenderDNSIngress(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("-- Managed by Nexvia, R05 client DNS ingress\nsetSecurityPollSuffix(\"\")\n")
	b.WriteString("setLocal(\"127.0.0.1:53\", {interface=\"lo\",reusePort=true})\naddLocal(\"[::1]:53\", {interface=\"lo\",reusePort=true})\n")
	// Binding by interface keeps IPv6 link-local and changing PD addresses
	// reachable without reconfiguring the DNS service on each prefix update.
	for _, binding := range dnsIngressBindings(cfg) {
		fmt.Fprintf(&b, "addLocal(%q, {interface=%q,reusePort=true})\n", binding.address, binding.interfaceName)
	}
	// Physical ingress and the nft input guard restrict the listeners to LAN.
	// The IPv6 delegated prefix is not known until networkd obtains the PD.
	b.WriteString("setACL({\"0.0.0.0/0\",\"::/0\"})\n")
	b.WriteString("setServFailWhenNoServer(true)\nnewServer({address=\"127.0.0.1:1053\",name=\"local-dnsmasq\",pool=\"local\",checkInterval=3,checkName=\"nexvia.home.arpa.\",checkType=\"A\"})\n")
	b.WriteString("newServer({address=\"127.0.0.1:5335\",name=\"public-unbound\",checkInterval=3,checkName=\"nexvia-dns-health.invalid.\",checkType=\"SOA\"})\n")
	// dnsmasq still owns local names, reverse lookup, explicit forwarding and
	// existing domain ACL nftset rules. The default public path skips it.
	b.WriteString("addAction(QNameLabelsCountRule(2,127), PoolAction(\"local\"))\n")
	domains := []string{"home.arpa", "in-addr.arpa", "ip6.arpa", cfg.DNS.LocalDomain}
	for _, record := range cfg.DNS.LocalRecords {
		domains = append(domains, record.Name)
	}
	for _, lan := range cfg.LANs {
		for _, lease := range lan.StaticLeases {
			domains = append(domains, lease.Hostname)
		}
	}
	for _, policy := range cfg.DNS.ResolvePolicies {
		if policy.Upstream != "" {
			domains = append(domains, policy.Domain)
		}
	}
	for _, restriction := range cfg.Security.AccessRestrictions {
		if restriction.Enabled {
			domains = append(domains, restriction.BlockDomains...)
		}
	}
	for _, raw := range domains {
		name := strings.Trim(strings.TrimPrefix(raw, "*."), ".")
		if raw == "" {
			continue
		}
		if name == "" || strings.ContainsAny(name, "*?") {
			// Preserve legacy wildcard semantics instead of bypassing an ACL.
			b.WriteString("addAction(AllRule(), PoolAction(\"local\"))\n")
			break
		}
		fmt.Fprintf(&b, "addAction(QNameSuffixRule(%q), PoolAction(\"local\"))\n", name+".")
	}
	if len(DNSAssociationPolicy(cfg).Domains) > 0 {
		b.WriteString("dofile(\"/usr/share/nexvia/dns-association/ingress.lua\")\n")
	}
	return b.String()
}

// RenderDnsdist delegates ordered upstream selection, health and TLS to dnsdist.
func RenderDnsdist(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("-- Managed by Nexvia (DNS-01 / N07)\n")
	b.WriteString("setSecurityPollSuffix(\"\")\n")
	b.WriteString("setLocal(\"127.0.0.1:5354\")\n")
	b.WriteString("setACL({\"127.0.0.0/8\", \"::1/128\"})\n")
	b.WriteString("setServerPolicy(firstAvailable)\nsetServFailWhenNoServer(true)\nsetVerboseHealthChecks(true)\n")
	var ordered []domain.UpstreamDNS
	for _, primary := range []bool{true, false} {
		for _, upstream := range cfg.DNS.Upstreams {
			if !upstream.Disabled && upstream.EffectiveGroup() == cfg.DNS.EffectiveUpstreamGroup() && upstream.IsPrimary == primary && (!cfg.DNS.NoPlaintextFallback || upstream.Encrypted()) {
				ordered = append(ordered, upstream)
			}
		}
	}
	for index, upstream := range ordered {
		address, err := netip.ParseAddr(upstream.Address)
		if err != nil || upstream.Port < 1 || upstream.Port > 65535 {
			continue
		}
		var dohHost, dohPath string
		if upstream.EffectiveProtocol() == "doh" {
			dohHost, dohPath, err = upstream.DoHURLParts()
			if err != nil {
				continue
			}
		}
		endpoint := netip.AddrPortFrom(address, uint16(upstream.Port)).String()
		fmt.Fprintf(&b, "newServer({address=%q, name=%q, order=%d, checkName=\".\", checkType=\"SOA\", checkInterval=3, maxCheckFailures=2, rise=2, reconnectOnUp=true", endpoint, upstream.Name, index+1)
		if upstream.EffectiveProtocol() == "tcp" {
			b.WriteString(", tcpOnly=true, checkTCP=true")
		}
		if upstream.Encrypted() {
			// A fresh TLS health check can take longer than a regular query
			// over a reused connection. Allow it to finish within the 3s
			// probe interval before declaring the upstream unavailable.
			b.WriteString(", checkTimeout=2500, tls=\"openssl\", validateCertificates=true, caStore=\"/etc/ssl/certs/ca-certificates.crt\"")
			if upstream.EffectiveProtocol() == "doh" {
				fmt.Fprintf(&b, ", subjectName=%q, dohPath=%q", dohHost, dohPath)
			} else if upstream.TLSName != "" {
				fmt.Fprintf(&b, ", subjectName=%q", upstream.TLSName)
			} else {
				fmt.Fprintf(&b, ", subjectAddr=%q", address.String())
			}
		}
		b.WriteString("})\n")
	}
	return b.String()
}

// Split the configured pool around explicit exclusions. dnsmasq continues
// to own allocation, conflict detection and lease persistence.
func writeDHCPRange(b *strings.Builder, tag, start, end, lease string, exclusions []string) {
	first, err1 := netip.ParseAddr(start)
	last, err2 := netip.ParseAddr(end)
	if err1 != nil || err2 != nil || !first.Is4() || !last.Is4() || first.Compare(last) > 0 {
		return
	}
	type interval struct{ first, last netip.Addr }
	var excluded []interval
	for _, raw := range exclusions {
		a, b, err := domain.DHCPExclusion(raw)
		if err == nil && a.Compare(last) <= 0 && b.Compare(first) >= 0 {
			excluded = append(excluded, interval{a, b})
		}
	}
	sort.Slice(excluded, func(i, j int) bool { return excluded[i].first.Compare(excluded[j].first) < 0 })
	wrote := false
	cursor := first
	for _, ex := range excluded {
		if ex.last.Compare(cursor) < 0 {
			continue
		}
		if ex.first.Compare(cursor) > 0 {
			fmt.Fprintf(b, "dhcp-range=set:%s,%s,%s,%s\n", tag, cursor, ex.first.Prev(), lease)
			wrote = true
		}
		cursor = ex.last.Next()
		if !cursor.IsValid() || cursor.Compare(last) > 0 {
			break
		}
	}
	if cursor.IsValid() && cursor.Compare(last) <= 0 {
		fmt.Fprintf(b, "dhcp-range=set:%s,%s,%s,%s\n", tag, cursor, last, lease)
		wrote = true
	}
	if !wrote {
		fmt.Fprintf(b, "dhcp-range=set:%s,%s,static,%s\n", tag, first, lease)
	}
}

// RenderDnsmasq generates LAN-bound DNS and per-LAN DHCP configuration.
func RenderDnsmasq(cfg domain.BaseConfig) string {
	var b strings.Builder
	// AUD-FIELD-001 defensive hardening: use bind-dynamic + dhcp-authoritative + explicit leasefile
	// so LAN bridge/interface link flaps or systemd-networkd reloads never detach UDP 67 sockets.
	b.WriteString("bind-dynamic\ndhcp-authoritative\ndhcp-leasefile=/var/lib/misc/dnsmasq.leases\nno-resolv\nno-hosts\ndomain-needed\nbogus-priv\nport=1053\nlisten-address=127.0.0.1\n")
	b.WriteString("cache-size=0\n")
	if cfg.DNS.EnableDNSSEC {
		b.WriteString("proxy-dnssec\n")
	}
	if cfg.DNS.IsRebindProtectionEnabled() {
		b.WriteString("stop-dns-rebind\n")
	}
	for _, addr := range cfg.DNS.ListenAddrs {
		fmt.Fprintf(&b, "listen-address=%s\n", addr)
	}
	if cfg.DNS.LocalDomain != "" {
		fmt.Fprintf(&b, "local=/%s/\ndomain=%s\n", cfg.DNS.LocalDomain, cfg.DNS.LocalDomain)
	}
	// N07 / D45: Always keep home.arpa local and map default management FQDN to management LAN IP
	b.WriteString("local=/home.arpa/\n")
	for _, l := range cfg.LANs {
		if l.IsManagement {
			if pfx, err := netip.ParsePrefix(l.CIDR); err == nil {
				fmt.Fprintf(&b, "address=/nexvia.home.arpa/%s\n", pfx.Addr().String())
			}
			break
		}
	}
	for _, rec := range cfg.DNS.LocalRecords {
		if strings.EqualFold(rec.Type, "CNAME") {
			fmt.Fprintf(&b, "cname=%s,%s\n", rec.Name, rec.Value)
		} else {
			fmt.Fprintf(&b, "host-record=%s,%s\n", rec.Name, rec.Value)
		}
	}

	// N05: SEC-06 domain blocks — per-client uses scoped nftset (zero collateral impact on other clients);
	// only unscoped global blocks emit server=/dom/
	for idx, ar := range cfg.Security.AccessRestrictions {
		if !ar.Enabled {
			continue
		}
		for _, dom := range ar.BlockDomains {
			d := strings.TrimSpace(dom)
			if d == "" {
				continue
			}
			if ar.ClientIP != "" {
				addr, err := netip.ParseAddr(ar.ClientIP)
				if err != nil {
					continue
				}
				family := 4
				if addr.Is6() {
					family = 6
				}
				fmt.Fprintf(&b, "nftset=/%s/%d#inet#nexvia_base#blk_dom_%d\n", d, family, idx)
			} else {
				fmt.Fprintf(&b, "server=/%s/\n", d)
			}
		}
	}

	// N04: Per-LAN DHCP pools strictly governed by l.DHCPEnabled (preserves saved pool settings when disabled)
	for _, l := range cfg.LANs {
		if !l.DHCPEnabled {
			continue
		}
		pools := l.Pools()
		active := false
		subnetPools := map[netip.Prefix]bool{}
		for _, p := range pools {
			if !p.Disabled {
				active = true
				addr, err := netip.ParseAddr(p.Start)
				if err == nil {
					if subnet, ok := l.DHCPSubnet(addr); ok {
						subnetPools[subnet.Masked()] = true
					}
				}
			}
		}
		var staticSubnets []netip.Prefix
		for _, sl := range l.StaticLeases {
			if sl.Disabled {
				continue
			}
			addr, err := netip.ParseAddr(sl.IP)
			if err != nil {
				continue
			}
			if subnet, ok := l.DHCPSubnet(addr); ok && !subnetPools[subnet.Masked()] {
				staticSubnets = append(staticSubnets, subnet)
				subnetPools[subnet.Masked()] = true
				active = true
			}
		}
		if !active {
			continue
		}
		lease := l.DHCPLeaseTime
		if lease == "" {
			lease = "12h"
		}
		fmt.Fprintf(&b, "interface=%s\n", l.BridgeName)
		emittedTags := map[string]bool{}
		for i, pool := range pools {
			if pool.Disabled {
				continue
			}
			tag := l.Name
			if i > 0 && (pool.Gateway != "" || len(pool.DNSServers) > 0 || len(pool.Options) > 0 || l.DHCPPrimary.Gateway != "" || len(l.DHCPPrimary.DNSServers) > 0 || len(l.DHCPPrimary.Options) > 0) {
				tag = fmt.Sprintf("nx_pool_%s_%d", l.BridgeName, i)
			}
			pl := pool.LeaseTime
			if pl == "" {
				pl = lease
			}
			writeDHCPRange(&b, tag, pool.Start, pool.End, pl, l.DHCPExclusions)
			if emittedTags[tag] {
				continue
			}
			emittedTags[tag] = true
			servers := pool.DNSServers
			if len(servers) == 0 {
				servers = l.DHCPDNSServers
			}
			hasLegacyDNS := false
			for _, opt := range l.DHCPOptions {
				hasLegacyDNS = hasLegacyDNS || domain.IsDHCPDNSOption(opt)
			}
			if len(servers) > 0 {
				fmt.Fprintf(&b, "dhcp-option=tag:%s,option:dns-server,%s\n", tag, strings.Join(servers, ","))
			} else if !hasLegacyDNS {
				fmt.Fprintf(&b, "dhcp-option=tag:%s,option:dns-server,0.0.0.0\n", tag)
			}
			for _, opt := range l.DHCPOptions {
				if domain.IsDHCPDNSOption(opt) && len(servers) > 0 {
					continue
				}
				if o := strings.TrimSpace(opt); o != "" {
					fmt.Fprintf(&b, "dhcp-option=tag:%s,%s\n", tag, o)
				}
			}
			if pool.Gateway != "" {
				fmt.Fprintf(&b, "dhcp-option=tag:%s,option:router,%s\n", tag, pool.Gateway)
			}
			addr, _ := netip.ParseAddr(pool.Start)
			subnet, ok := l.DHCPSubnet(addr)
			if ok {
				for _, opt := range pool.Options {
					value, err := domain.DHCPOptionText(opt, subnet)
					if err != nil {
						continue
					}
					if opt.Code == 121 {
						gateway := pool.Gateway
						if gateway == "" {
							gateway = subnet.Addr().String()
						}
						value += ",0.0.0.0/0," + gateway
					}
					fmt.Fprintf(&b, "dhcp-option=tag:%s,%s\n", tag, value)
				}
			}
		}
		// Native static-only ranges serve reservations even when no dynamic pool
		// is enabled for the subnet. No unreserved address can be allocated.
		for i, subnet := range staticSubnets {
			tag := fmt.Sprintf("nx_static_%s_%d", l.BridgeName, i)
			fmt.Fprintf(&b, "dhcp-range=set:%s,%s,static,%s\n", tag, subnet.Addr(), lease)
			servers := l.DHCPDNSServers
			hasLegacyDNS := false
			for _, opt := range l.DHCPOptions {
				hasLegacyDNS = hasLegacyDNS || domain.IsDHCPDNSOption(opt)
				fmt.Fprintf(&b, "dhcp-option=tag:%s,%s\n", tag, opt)
			}
			if len(servers) > 0 {
				fmt.Fprintf(&b, "dhcp-option=tag:%s,option:dns-server,%s\n", tag, strings.Join(servers, ","))
			} else if !hasLegacyDNS {
				fmt.Fprintf(&b, "dhcp-option=tag:%s,option:dns-server,0.0.0.0\n", tag)
			}
		}
		if l.DHCPAccessMode != "none" {
			for _, denyMAC := range l.DHCPMacDeny {
				fmt.Fprintf(&b, "dhcp-mac=set:deny_%s,%s\n", l.Name, denyMAC)
			}
			if len(l.DHCPMacDeny) > 0 {
				fmt.Fprintf(&b, "dhcp-ignore=tag:%s,tag:deny_%s\n", l.BridgeName, l.Name)
			}
			if len(l.DHCPMacAllow) > 0 {
				for _, allowMAC := range l.DHCPMacAllow {
					fmt.Fprintf(&b, "dhcp-mac=set:allow_%s,%s\n", l.Name, allowMAC)
				}
				fmt.Fprintf(&b, "dhcp-ignore=tag:%s,tag:!allow_%s\n", l.BridgeName, l.Name)
			}
		}
		for i, sl := range l.StaticLeases {
			if sl.Disabled {
				continue
			}
			identity := sl.MAC
			if sl.ClientID != "" {
				identity += ",id:" + sl.ClientID
			}
			if sl.Gateway != "" || len(sl.DNSServers) > 0 {
				tag := fmt.Sprintf("nx_host_%s_%d", l.BridgeName, i)
				identity += ",set:" + tag
				if sl.Gateway != "" {
					fmt.Fprintf(&b, "dhcp-option=tag:%s,option:router,%s\n", tag, sl.Gateway)
				}
				if len(sl.DNSServers) > 0 {
					fmt.Fprintf(&b, "dhcp-option=tag:%s,option:dns-server,%s\n", tag, strings.Join(sl.DNSServers, ","))
				}
			}
			fmt.Fprintf(&b, "dhcp-host=tag:%s,%s,%s", l.BridgeName, identity, sl.IP)
			if sl.Hostname != "" {
				fmt.Fprintf(&b, ",%s", sl.Hostname)
			}
			b.WriteString("\n")
		}

	}

	b.WriteString("server=127.0.0.1#5335\n")

	// DNS-04 / N07 resolve policies (when NoPlaintextFallback=true, block non-loopback plaintext upstreams)
	for _, rp := range cfg.DNS.ResolvePolicies {
		d := strings.TrimSpace(rp.Domain)
		if d == "" {
			continue
		}
		if rp.Upstream != "" {
			if addr, err := rp.UpstreamAddress(); err == nil && (!cfg.DNS.NoPlaintextFallback || addr.IsLoopback()) {
				if cfg.DNS.EnableDNSSEC {
					fmt.Fprintf(&b, "server=/%s/127.0.0.1#5335\n", d)
				} else {
					fmt.Fprintf(&b, "server=/%s/%s\n", d, rp.Upstream)
				}
			} else {
				// An explicit upstream disallowed by encrypted-only policy must
				// not silently send that domain to a different resolver.
				fmt.Fprintf(&b, "server=/%s/\n", d)
			}
		}
	}
	return b.String()
}

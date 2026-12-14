// Package adapter renders deterministic, Debian 13 PoC-proven system configs
// for systemd-networkd (WAN DHCP/PPPoE/Static, IPv6-PD/RA, LAN bridges & members,
// 802.1Q VLANs, static routes, multi-WAN policy rules, static neighbors), pppd,
// nftables (SEC-01..07, DNAT/Hairpin, DNS-06), dnsmasq (LAN DNS/DHCP/SEC-06/DNS-04),
// dnsdist, and unbound (/etc/unbound/ AppArmor compliant, DNSSEC).
package adapter

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
)

// RenderNetworkd generates systemd-networkd .netdev and .network units covering
// NET-02..07, POL-02..03, and SEC-05 static neighbors.
func RenderNetworkd(cfg domain.BaseConfig) map[string]string {
	files := map[string]string{}

	lanBridgeByName := map[string]string{}
	for _, l := range cfg.LANs {
		lanBridgeByName[l.Name] = l.BridgeName
	}
	wanTableByName := map[string]int{}
	for _, w := range cfg.WANs {
		wanTableByName[w.Name] = w.RouteTable
	}

	// Group static routes & static neighbors by interface
	routesByIface := map[string][]domain.StaticRoute{}
	for _, sr := range cfg.StaticRoutes {
		if sr.Interface != "" {
			routesByIface[sr.Interface] = append(routesByIface[sr.Interface], sr)
		}
	}
	neighByIface := map[string][]domain.StaticNeighbor{}
	for _, sn := range cfg.Security.StaticNeighbors {
		if sn.Interface != "" {
			neighByIface[sn.Interface] = append(neighByIface[sn.Interface], sn)
		}
	}

	// 1. 802.1Q VLAN netdevs & bridge bindings (NET-06)
	vlansByParent := map[string][]string{}
	for _, v := range cfg.VLANs {
		vlanIf := fmt.Sprintf("%s.%d", v.ParentIface, v.VID)
		vlansByParent[v.ParentIface] = append(vlansByParent[v.ParentIface], vlanIf)
		files[fmt.Sprintf("12-nexvia-vlan-%s-%d.netdev", v.ParentIface, v.VID)] = fmt.Sprintf(
			"[NetDev]\nName=%s\nKind=vlan\n\n[VLAN]\nId=%d\n",
			vlanIf, v.VID,
		)
		if br := lanBridgeByName[v.LANName]; br != "" {
			files[fmt.Sprintf("16-nexvia-vlan-%s-%d.network", v.ParentIface, v.VID)] = fmt.Sprintf(
				"[Match]\nName=%s\n\n[Network]\nBridge=%s\n",
				vlanIf, br,
			)
		}
	}
	for parent, vlanIfs := range vlansByParent {
		var pb strings.Builder
		fmt.Fprintf(&pb, "[Match]\nName=%s\n\n[Network]\n", parent)
		for _, vif := range vlanIfs {
			fmt.Fprintf(&pb, "VLAN=%s\n", vif)
		}
		files[fmt.Sprintf("14-nexvia-vlan-parent-%s.network", parent)] = pb.String()
	}

	// 2. LAN bridges, physical members, IPv6 RA/PD, policy rules, routes & neighbors
	for _, l := range cfg.LANs {
		files[fmt.Sprintf("10-nexvia-%s.netdev", l.BridgeName)] = fmt.Sprintf(
			"[NetDev]\nName=%s\nKind=bridge\n",
			l.BridgeName,
		)

		for _, m := range l.Members {
			files[fmt.Sprintf("15-nexvia-%s-%s.network", l.BridgeName, m)] = fmt.Sprintf(
				"[Match]\nName=%s\n\n[Network]\nBridge=%s\n",
				m, l.BridgeName,
			)
		}

		var b strings.Builder
		fmt.Fprintf(&b, "[Match]\nName=%s\n\n[Network]\nAddress=%s\nConfigureWithoutCarrier=yes\n", l.BridgeName, l.CIDR)
		for _, extra := range l.ExtraCIDRs {
			fmt.Fprintf(&b, "Address=%s\n", extra)
		}
		if l.EnableIPv6RA {
			b.WriteString("IPv6SendRA=yes\nDHCPPrefixDelegation=yes\n")
			subID := l.IPv6SubnetID
			if subID == "" {
				subID = "auto"
			}
			fmt.Fprintf(&b, "\n[DHCPPrefixDelegation]\nSubnetId=%s\nAssign=yes\n", subID)
			b.WriteString("\n[IPv6SendRA]\nEmitDNS=yes\n")
		}

		// Primary & backup WAN policy routing (POL-02)
		if len(cfg.WANs) > 0 {
			primaryTable := cfg.WANs[0].RouteTable
			if t, ok := wanTableByName[cfg.Policy.DefaultWAN]; ok {
				primaryTable = t
			}
			fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nIncomingInterface=%s\nTable=%d\nPriority=103\n", l.BridgeName, primaryTable)
			for idx, bw := range cfg.Policy.BackupWANs {
				if bt, ok := wanTableByName[bw]; ok && bt != primaryTable {
					fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nIncomingInterface=%s\nTable=%d\nPriority=%d\n", l.BridgeName, bt, 104+idx)
				}
			}
		}

		// Custom line routing rules (POL-03)
		for idx, lr := range cfg.Policy.LineRules {
			tbl, ok := wanTableByName[lr.TargetWAN]
			if !ok {
				continue
			}
			if lr.SrcCIDR != "" || lr.DstCIDR != "" {
				fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nIncomingInterface=%s\n", l.BridgeName)
				if lr.SrcCIDR != "" {
					fmt.Fprintf(&b, "From=%s\n", lr.SrcCIDR)
				}
				if lr.DstCIDR != "" {
					fmt.Fprintf(&b, "To=%s\n", lr.DstCIDR)
				}
				fmt.Fprintf(&b, "Table=%d\nPriority=%d\n", tbl, 110+idx*2)
				if lr.Strict {
					// Strict WAN binding: block fallback to lower-priority tables
					fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nIncomingInterface=%s\n", l.BridgeName)
					if lr.SrcCIDR != "" {
						fmt.Fprintf(&b, "From=%s\n", lr.SrcCIDR)
					}
					if lr.DstCIDR != "" {
						fmt.Fprintf(&b, "To=%s\n", lr.DstCIDR)
					}
					fmt.Fprintf(&b, "Type=blackhole\nPriority=%d\n", 111+idx*2)
				}
			}
		}

		if cfg.Policy.EnableLevel1CNv4 || cfg.Policy.EnableLevel1CNv6 {
			fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nFirewallMark=0x%x\nTable=%d\nPriority=100\n", contract.DefaultProxyFWMark, contract.DefaultProxyRouteTable)
		}

		for _, sr := range routesByIface[l.BridgeName] {
			writeStaticRouteSection(&b, sr)
		}
		for _, sn := range neighByIface[l.BridgeName] {
			fmt.Fprintf(&b, "\n[Neighbor]\nAddress=%s\nLinkLayerAddress=%s\n", sn.IP, sn.MAC)
		}
		files[fmt.Sprintf("20-nexvia-%s.network", l.BridgeName)] = b.String()
	}

	// 3. WAN interfaces (NET-02 / NET-04)
	for _, w := range cfg.WANs {
		var b strings.Builder
		fmt.Fprintf(&b, "[Match]\nName=%s\n\n[Network]\n", w.Interface)
		switch w.Mode {
		case domain.WANModeDHCP:
			if w.EnableIPv6PD {
				b.WriteString("DHCP=yes\nIPv6AcceptRA=yes\n")
			} else {
				b.WriteString("DHCP=ipv4\n")
			}
			if w.ModemMgmtCIDR != "" {
				fmt.Fprintf(&b, "Address=%s\n", w.ModemMgmtCIDR)
			}
			fmt.Fprintf(&b, "\n[DHCPv4]\nRouteTable=%d\nUseDNS=no\n", w.RouteTable)
			if w.EnableIPv6PD {
				hint := w.IPv6PDHint
				if hint == "" {
					hint = "::/56"
				}
				fmt.Fprintf(&b, "\n[DHCPv6]\nWithoutRA=solicit\nPrefixDelegationHint=%s\nUseDNS=no\n", hint)
			}
		case domain.WANModeStatic:
			fmt.Fprintf(&b, "Address=%s\n", w.StaticCIDR)
			if w.ModemMgmtCIDR != "" {
				fmt.Fprintf(&b, "Address=%s\n", w.ModemMgmtCIDR)
			}
			for _, d := range w.DNSServers {
				fmt.Fprintf(&b, "DNS=%s\n", d)
			}
			if w.Gateway != "" {
				fmt.Fprintf(&b, "\n[Route]\nGateway=%s\nTable=%d\n", w.Gateway, w.RouteTable)
			}
		case domain.WANModePPPoE:
			b.WriteString("DHCP=no\nLinkLocalAddressing=no\n")
			if w.ModemMgmtCIDR != "" {
				fmt.Fprintf(&b, "Address=%s\n", w.ModemMgmtCIDR)
			}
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

	return files
}

func writeStaticRouteSection(b *strings.Builder, sr domain.StaticRoute) {
	fmt.Fprintf(b, "\n[Route]\nDestination=%s\n", sr.Destination)
	if sr.Gateway != "" {
		fmt.Fprintf(b, "Gateway=%s\n", sr.Gateway)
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
		b.WriteString("plugin rp-pppoe.so\n")
		fmt.Fprintf(&b, "nic-%s\n", w.Interface)
		fmt.Fprintf(&b, "user %q\n", user)
		if w.PPPoEService != "" {
			fmt.Fprintf(&b, "rp_pppoe_service %q\n", w.PPPoEService)
		}
		fmt.Fprintf(&b, "mtu %d\nmru %d\n", mtu, mtu)
		b.WriteString("noauth\ndefaultroute\nreplacedefaultroute\nnoipdefault\npersist\nmaxfail 0\nholdoff 5\n")
		res.Peers[fmt.Sprintf("nexvia-%s", w.Name)] = b.String()

		if w.PPPoEUser != "" && w.PPPoEPass != "" {
			fmt.Fprintf(&chap, "%q * %q *\n", w.PPPoEUser, w.PPPoEPass)
		}
	}
	res.ChapSecrets = chap.String()
	return res
}

// RenderNftables generates Debian 13 nftables rules enforcing SEC-01..07, DNS-06,
// PPPoE MSS clamping, DNAT/Hairpin with ct mark zero-TUN bypass, and zero NAT66.
func RenderNftables(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("table inet nexvia_base {\n")
	b.WriteString("    set dom_direct_v4 {\n        type ipv4_addr\n        flags timeout\n        timeout 300s\n    }\n\n")
	b.WriteString("    set cn_ip_v4 {\n        type ipv4_addr\n        flags interval\n    }\n\n")
	b.WriteString("    set cn_ip_v6 {\n        type ipv6_addr\n        flags interval\n    }\n\n")
	if cfg.Security.ConnLimitPerIP > 0 {
		b.WriteString("    set connlimit_v4 {\n        type ipv4_addr\n        flags dynamic\n    }\n\n")
	}

	wanIface := map[string]string{}
	for _, w := range cfg.WANs {
		wanIface[w.Name] = w.Interface
	}

	b.WriteString("    chain input_guard {\n")
	b.WriteString("        type filter hook input priority 0; policy accept;\n")
	b.WriteString("        iifname \"lo\" accept\n")
	b.WriteString("        ct state established,related accept\n")
	for _, w := range cfg.WANs {
		fmt.Fprintf(&b, "        iifname %q icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, packet-too-big, time-exceeded, parameter-problem } accept\n", w.Interface)
		fmt.Fprintf(&b, "        iifname %q drop\n", w.Interface)
		if w.Mode == domain.WANModePPPoE {
			b.WriteString("        iifname \"ppp*\" icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, packet-too-big, time-exceeded, parameter-problem } accept\n")
			b.WriteString("        iifname \"ppp*\" drop\n")
		}
	}
	b.WriteString("    }\n\n")

	b.WriteString("    chain forward_guard {\n")
	b.WriteString("        type filter hook forward priority 0; policy accept;\n")

	// SEC-06 quick WAN access restrictions (before established,related to cut existing flows immediately)
	for _, ar := range cfg.Security.AccessRestrictions {
		if ar.Enabled && ar.BlockWAN && ar.ClientIP != "" {
			if addr, err := netip.ParseAddr(ar.ClientIP); err == nil {
				fam := "ip"
				if addr.Is6() {
					fam = "ip6"
				}
				for _, w := range cfg.WANs {
					fmt.Fprintf(&b, "        %s saddr %s oifname %q drop\n", fam, ar.ClientIP, w.Interface)
				}
			}
		}
	}

	// SEC-02 custom ACL deny/reject rules BEFORE established,related (immediate enforcement per D34/T02-09)
	for _, acl := range cfg.Security.ACLRules {
		if acl.Action == "drop" || acl.Action == "reject" {
			writeACLRule(&b, acl, cfg.Objects)
		}
	}

	// SEC-07 optional per-IP connection limit
	if cfg.Security.ConnLimitPerIP > 0 {
		fmt.Fprintf(&b, "        ct state new add @connlimit_v4 { ip saddr ct count over %d } drop\n", cfg.Security.ConnLimitPerIP)
	}

	// DNS-06 optional block external port 53
	if cfg.DNS.BlockExternalDNS53 {
		for _, w := range cfg.WANs {
			fmt.Fprintf(&b, "        oifname %q meta l4proto { tcp, udp } th dport 53 drop\n", w.Interface)
		}
	}

	b.WriteString("        ct state established,related accept\n")

	// SEC-02 custom ACL accept rules
	for _, acl := range cfg.Security.ACLRules {
		if acl.Action == "accept" {
			writeACLRule(&b, acl, cfg.Objects)
		}
	}

	// SEC-04 allow inbound port-forwarded traffic + mark ct 0x40 (zero TUN entry)
	for _, pf := range cfg.Security.PortForwards {
		if pf.IntIP == "" {
			continue
		}
		if addr, err := netip.ParseAddr(pf.IntIP); err == nil {
			proto := pf.Proto
			if proto != "udp" {
				proto = "tcp"
			}
			fam := "ip"
			if addr.Is6() {
				fam = "ip6"
			}
			fmt.Fprintf(&b, "        %s daddr %s %s dport %d ct mark set 0x40 accept\n", fam, pf.IntIP, proto, pf.IntPort)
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
			fmt.Fprintf(&b, "        oifname \"ppp*\" tcp flags syn tcp option maxseg size set %d\n", w.MSSClamp)
		}
		fmt.Fprintf(&b, "        iifname %q ct mark set 0x40\n", w.Interface)
		fmt.Fprintf(&b, "        iifname %q drop\n", w.Interface)
		if w.Mode == domain.WANModePPPoE {
			b.WriteString("        iifname \"ppp*\" ct mark set 0x40\n")
			b.WriteString("        iifname \"ppp*\" drop\n")
		}
	}
	b.WriteString("    }\n\n")

	if !cfg.Policy.EmergencyDirect && cfg.Policy.EnableLevel1CNv4 {
		b.WriteString("    chain level1_mark_v4 {\n")
		b.WriteString("        ip daddr @cn_ip_v4 return\n")
		b.WriteString("        meta mark set 0x10\n")
		b.WriteString("    }\n\n")
	}
	if !cfg.Policy.EmergencyDirect && cfg.Policy.EnableLevel1CNv6 {
		b.WriteString("    chain level1_mark_v6 {\n")
		b.WriteString("        ip6 daddr @cn_ip_v6 return\n")
		b.WriteString("        meta mark set 0x10\n")
		b.WriteString("    }\n\n")
	}

	b.WriteString("    chain prerouting_divert {\n")
	b.WriteString("        type filter hook prerouting priority mangle; policy accept;\n")
	b.WriteString("        ct mark 0x40 accept\n")
	b.WriteString("        ip6 daddr ff00::/8 accept\n")
	b.WriteString("        ip6 daddr { ::1/128, fc00::/7, fe80::/10 } accept\n")
	b.WriteString("        ip daddr { 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255 } accept\n")
	b.WriteString("        ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 } accept\n")
	b.WriteString("        ip daddr @dom_direct_v4 accept\n")
	if !cfg.Policy.EmergencyDirect {
		// POL-04 custom path rules (evaluated before default Level-1 CN IP split)
		for _, cp := range cfg.Policy.CustomPaths {
			if !cp.Enabled {
				continue
			}
			var parts []string
			if cp.SrcCIDR != "" {
				if p, err := netip.ParsePrefix(cp.SrcCIDR); err == nil {
					fam := "ip"
					if p.Addr().Is6() {
						fam = "ip6"
					}
					parts = append(parts, fmt.Sprintf("%s saddr %s", fam, p.String()))
				}
			}
			if cp.DstCIDR != "" {
				if p, err := netip.ParsePrefix(cp.DstCIDR); err == nil {
					fam := "ip"
					if p.Addr().Is6() {
						fam = "ip6"
					}
					parts = append(parts, fmt.Sprintf("%s daddr %s", fam, p.String()))
				}
			}
			if len(parts) > 0 {
				if cp.Action == "proxy_tun" {
					fmt.Fprintf(&b, "        %s meta mark set 0x10 accept\n", strings.Join(parts, " "))
				} else {
					fmt.Fprintf(&b, "        %s accept\n", strings.Join(parts, " "))
				}
			}
		}
		// POL-01 dual-stack Level-1 CN IP split (marks non-CN traffic with fwmark 0x10 for px_in)
		if cfg.Policy.EnableLevel1CNv4 {
			b.WriteString("        meta nfproto ipv4 jump level1_mark_v4\n")
		}
		if cfg.Policy.EnableLevel1CNv6 {
			b.WriteString("        meta nfproto ipv6 jump level1_mark_v6\n")
		}
	}
	b.WriteString("    }\n\n")

	// SEC-04 DNAT prerouting chain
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
			iif := wanIface[pf.WANName]
			if iif == "" {
				iif = pf.WANName
			}
			if iif != "" {
				fmt.Fprintf(&b, "        iifname %q %s dport %d dnat ip to %s:%d\n", iif, proto, pf.ExtPort, pf.IntIP, pf.IntPort)
			}
		}
		b.WriteString("    }\n\n")
	}

	b.WriteString("    chain postrouting_nat {\n")
	b.WriteString("        type nat hook postrouting priority srcnat; policy accept;\n")
	// Hairpin NAT SNAT for explicitly enabled port forwards (default false, relies on bridge-nf-call-iptables=0)
	for _, pf := range cfg.Security.PortForwards {
		if !pf.HairpinNAT || pf.IntIP == "" {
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
		for _, l := range cfg.LANs {
			fmt.Fprintf(&b, "        ip saddr %s ip daddr %s %s dport %d masquerade\n", l.CIDR, pf.IntIP, proto, pf.IntPort)
		}
	}
	for _, nr := range cfg.Security.NATRules {
		oif := wanIface[nr.OutWAN]
		if oif == "" {
			oif = nr.OutWAN
		}
		if oif == "" || nr.SrcCIDR == "" {
			continue
		}
		switch nr.Action {
		case "exempt":
			fmt.Fprintf(&b, "        oifname %q ip saddr %s return\n", oif, nr.SrcCIDR)
		case "snat":
			if nr.SNATIP != "" {
				fmt.Fprintf(&b, "        oifname %q ip saddr %s snat to %s\n", oif, nr.SrcCIDR, nr.SNATIP)
			}
		case "masquerade":
			fmt.Fprintf(&b, "        oifname %q ip saddr %s masquerade\n", oif, nr.SrcCIDR)
		}
	}
	if cfg.Security.IsAutoIPv4NATEnabled() {
		for _, w := range cfg.WANs {
			for _, l := range cfg.LANs {
				fmt.Fprintf(&b, "        oifname %q ip saddr %s masquerade\n", w.Interface, l.CIDR)
				if w.Mode == domain.WANModePPPoE {
					fmt.Fprintf(&b, "        oifname \"ppp*\" ip saddr %s masquerade\n", l.CIDR)
				}
			}
		}
	}
	b.WriteString("    }\n")
	b.WriteString("}\n")
	return b.String()
}

func writeACLRule(b *strings.Builder, acl domain.ACLRule, obj domain.ObjectCatalog) {
	// V01: Distinguish "no group selected" vs "group selected with 0 members".
	// An empty object group MUST match ZERO traffic (never drop saddr/daddr to match all!).
	var srcs []string
	if acl.SrcCIDR != "" {
		srcs = append(srcs, acl.SrcCIDR)
	}
	if acl.SrcGroup != "" {
		srcs = append(srcs, obj.IPGroups[acl.SrcGroup]...)
		if len(srcs) == 0 {
			return // Selected SrcGroup is empty -> zero-match rule
		}
	} else if len(srcs) == 0 {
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
			var parts []string
			if s != "" {
				parts = append(parts, fmt.Sprintf("%s saddr %s", sFam, s))
			}
			if d != "" {
				parts = append(parts, fmt.Sprintf("%s daddr %s", dFam, d))
			}
			if acl.Proto == "tcp" || acl.Proto == "udp" {
				if acl.DstPort > 0 {
					parts = append(parts, fmt.Sprintf("%s dport %d", acl.Proto, acl.DstPort))
				} else {
					parts = append(parts, fmt.Sprintf("meta l4proto %s", acl.Proto))
				}
			}
			if len(parts) == 0 {
				continue
			}
			fmt.Fprintf(b, "        %s %s\n", strings.Join(parts, " "), acl.Action)
		}
	}
}

// RenderUnbound generates an AppArmor-compliant (/etc/unbound/) unbound config
// with DoT upstream enforcement and optional DNSSEC (DNS-06).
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
	fmt.Fprintf(&b, "server:\n    interface: 127.0.0.1\n    port: 5335\n    do-daemonize: no\n    directory: %q\n    pidfile: \"\"\n    module-config: %q\n    access-control: 127.0.0.0/8 allow\n", dir, modCfg)
	if cfg.DNS.EnableDNSSEC {
		b.WriteString("    auto-trust-anchor-file: \"/usr/share/dns/root.key\"\n")
	}
	b.WriteString("\nforward-zone:\n    name: \".\"\n")
	for _, u := range cfg.DNS.Upstreams {
		if u.DoT {
			b.WriteString("    forward-tls-upstream: yes\n")
			if u.TLSName != "" {
				fmt.Fprintf(&b, "    forward-addr: %s@%d#%s\n", u.Address, u.Port, u.TLSName)
			} else {
				fmt.Fprintf(&b, "    forward-addr: %s@%d\n", u.Address, u.Port)
			}
		} else {
			fmt.Fprintf(&b, "    forward-addr: %s@%d\n", u.Address, u.Port)
		}
	}
	return b.String()
}

// RenderDnsdist generates Debian 13 dnsdist 2.1.4 config forwarding 127.0.0.1:5354 -> unbound 127.0.0.1:5335.
func RenderDnsdist(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("-- Managed by Nexvia (DNS-01)\n")
	b.WriteString("setLocal(\"127.0.0.1:5354\")\n")
	b.WriteString("setACL({\"127.0.0.0/8\", \"::1/128\"})\n")
	b.WriteString("newServer({address=\"127.0.0.1:5335\", name=\"nexvia-unbound\", checkType=\"A\", checkName=\"localhost.\", checkInterval=15})\n")
	b.WriteString("setServerPolicy(firstAvailable)\n")
	return b.String()
}

// RenderDnsmasq generates a LAN-bound dnsmasq config with .lan zero-leak,
// DNS-06 rebind protection, SEC-06 domain restrictions, DNS-04 resolve policies,
// DNS-05 local A/AAAA/CNAME records, NET-05 per-LAN DHCP pools & static leases,
// and --nftset forwarding to dnsdist.
func RenderDnsmasq(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("bind-interfaces\nno-resolv\nno-hosts\ndomain-needed\nbogus-priv\nport=53\n")
	if cfg.DNS.IsRebindProtectionEnabled() {
		b.WriteString("stop-dns-rebind\nrebind-localhost-ok\n")
	}
	for _, addr := range cfg.DNS.ListenAddrs {
		fmt.Fprintf(&b, "listen-address=%s\n", addr)
	}
	if cfg.DNS.LocalDomain != "" {
		fmt.Fprintf(&b, "local=/%s/\ndomain=%s\n", cfg.DNS.LocalDomain, cfg.DNS.LocalDomain)
	}
	for _, rec := range cfg.DNS.LocalRecords {
		if strings.EqualFold(rec.Type, "CNAME") {
			fmt.Fprintf(&b, "cname=%s,%s\n", rec.Name, rec.Value)
		} else {
			fmt.Fprintf(&b, "address=/%s/%s\n", rec.Name, rec.Value)
		}
	}

	// SEC-06 domain blocks (local-only block without upstream leak)
	for _, ar := range cfg.Security.AccessRestrictions {
		if !ar.Enabled {
			continue
		}
		for _, dom := range ar.BlockDomains {
			d := strings.TrimSpace(dom)
			if d != "" {
				fmt.Fprintf(&b, "server=/%s/\n", d)
			}
		}
	}

	// Per-LAN DHCP pools & static reservations (NET-05)
	for _, l := range cfg.LANs {
		if l.DHCPStart == "" || l.DHCPEnd == "" {
			continue
		}
		lease := l.DHCPLeaseTime
		if lease == "" {
			lease = "12h"
		}
		fmt.Fprintf(&b, "interface=%s\n", l.BridgeName)
		fmt.Fprintf(&b, "dhcp-range=set:%s,%s,%s,%s\n", l.Name, l.DHCPStart, l.DHCPEnd, lease)
		if pfx, err := netip.ParsePrefix(l.CIDR); err == nil {
			lanIP := pfx.Addr().String()
			fmt.Fprintf(&b, "dhcp-option=tag:%s,option:router,%s\n", l.Name, lanIP)
			fmt.Fprintf(&b, "dhcp-option=tag:%s,option:dns-server,%s\n", l.Name, lanIP)
		}
		for _, sl := range l.StaticLeases {
			if sl.Hostname != "" {
				fmt.Fprintf(&b, "dhcp-host=%s,%s,%s\n", sl.MAC, sl.IP, sl.Hostname)
			} else {
				fmt.Fprintf(&b, "dhcp-host=%s,%s\n", sl.MAC, sl.IP)
			}
		}
	}

	b.WriteString("server=127.0.0.1#5354\n")

	// DNS-04 resolve policies
	for _, rp := range cfg.DNS.ResolvePolicies {
		d := strings.TrimSpace(rp.Domain)
		if d == "" {
			continue
		}
		if rp.Upstream != "" {
			fmt.Fprintf(&b, "server=/%s/%s\n", d, rp.Upstream)
		}
		if rp.DirectNFTSet {
			fmt.Fprintf(&b, "nftset=/%s/4#inet#nexvia_base#dom_direct_v4\n", d)
		}
	}
	for _, dom := range cfg.DNS.NFTSetDirectDomain {
		fmt.Fprintf(&b, "nftset=/%s/4#inet#nexvia_base#dom_direct_v4\n", dom)
	}
	return b.String()
}

// Package adapter renders deterministic, Debian 13 PoC-proven system configs
// for systemd-networkd (WAN DHCP/PPPoE/Static, LAN bridges & members), pppd,
// nftables, dnsmasq (LAN DNS + DHCP pools + static leases), dnsdist, and
// unbound (/etc/unbound/ AppArmor compliant).
package adapter

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
)

// RenderNetworkd generates systemd-networkd .netdev and .network units for:
//   - LAN bridges (10-nexvia-<bridge>.netdev)
//   - LAN physical member bindings (15-nexvia-<bridge>-<member>.network)
//   - LAN bridge L3 addressing & [RoutingPolicyRule] (20-nexvia-<bridge>.network)
//   - WAN interfaces for DHCP, Static, and PPPoE underlying NIC + modem access (25-nexvia-wan-<name>.network)
func RenderNetworkd(cfg domain.BaseConfig) map[string]string {
	files := map[string]string{}

	for _, l := range cfg.LANs {
		// 1. Bridge netdev
		files[fmt.Sprintf("10-nexvia-%s.netdev", l.BridgeName)] = fmt.Sprintf(
			"[NetDev]\nName=%s\nKind=bridge\n",
			l.BridgeName,
		)

		// 2. Physical member port bindings
		for _, m := range l.Members {
			files[fmt.Sprintf("15-nexvia-%s-%s.network", l.BridgeName, m)] = fmt.Sprintf(
				"[Match]\nName=%s\n\n[Network]\nBridge=%s\n",
				m, l.BridgeName,
			)
		}

		// 3. Bridge L3 network & policy routing rules
		var b strings.Builder
		fmt.Fprintf(&b, "[Match]\nName=%s\n\n[Network]\nAddress=%s\nConfigureWithoutCarrier=yes\n", l.BridgeName, l.CIDR)
		for _, extra := range l.ExtraCIDRs {
			fmt.Fprintf(&b, "Address=%s\n", extra)
		}
		if len(cfg.WANs) > 0 {
			fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nIncomingInterface=%s\nTable=%d\nPriority=103\n", l.BridgeName, cfg.WANs[0].RouteTable)
		}
		if cfg.Policy.EnableLevel1CNv4 || cfg.Policy.EnableLevel1CNv6 {
			fmt.Fprintf(&b, "\n[RoutingPolicyRule]\nFirewallMark=0x%x\nTable=%d\nPriority=100\n", contract.DefaultProxyFWMark, contract.DefaultProxyRouteTable)
		}
		files[fmt.Sprintf("20-nexvia-%s.network", l.BridgeName)] = b.String()
	}

	// 4. WAN interfaces (NET-02)
	for _, w := range cfg.WANs {
		var b strings.Builder
		fmt.Fprintf(&b, "[Match]\nName=%s\n\n[Network]\n", w.Interface)
		switch w.Mode {
		case domain.WANModeDHCP:
			if w.EnableIPv6PD {
				b.WriteString("DHCP=yes\n")
			} else {
				b.WriteString("DHCP=ipv4\n")
			}
			if w.ModemMgmtCIDR != "" {
				fmt.Fprintf(&b, "Address=%s\n", w.ModemMgmtCIDR)
			}
			fmt.Fprintf(&b, "\n[DHCPv4]\nRouteTable=%d\nUseDNS=no\n", w.RouteTable)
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
		files[fmt.Sprintf("25-nexvia-wan-%s.network", w.Name)] = b.String()
	}

	return files
}

// PPPoEArtifacts holds rendered pppd peer files and chap-secrets content.
type PPPoEArtifacts struct {
	Peers       map[string]string // filename (e.g. "nexvia-wan1") -> peer config
	ChapSecrets string            // 0600 chap-secrets lines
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

// RenderNftables generates Debian 13 nftables rules enforcing:
//   - WAN default drop & cross-LAN isolation (SEC-01)
//   - PPPoE MSS clamping on WAN & ppp* interfaces (NET-02)
//   - ff00::/8 multicast & local/RFC1918 protection before TUN divert (PoC-02W)
//   - ct mark inbound bypass so WAN DNAT / IPv6 return never enters TUN (PoC-02V/H)
//   - dom_direct_v4 timeout set for dnsmasq --nftset (PoC-03V/H)
//   - Custom NAT rules (exempt/SNAT) + automatic IPv4 masquerade, Zero NAT66 (SEC-03)
func RenderNftables(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("table inet nexvia_base {\n")
	b.WriteString("    set dom_direct_v4 {\n        type ipv4_addr\n        flags timeout\n        timeout 300s\n    }\n\n")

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
	b.WriteString("        ct state established,related accept\n")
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

	b.WriteString("    chain prerouting_divert {\n")
	b.WriteString("        type filter hook prerouting priority mangle; policy accept;\n")
	b.WriteString("        ct mark 0x40 accept\n")
	b.WriteString("        ip6 daddr ff00::/8 accept\n")
	b.WriteString("        ip daddr { 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255 } accept\n")
	b.WriteString("        ip daddr @dom_direct_v4 accept\n")
	b.WriteString("    }\n\n")

	// Map WAN name -> interface for custom NAT rules
	wanIface := map[string]string{}
	for _, w := range cfg.WANs {
		wanIface[w.Name] = w.Interface
	}

	b.WriteString("    chain postrouting_nat {\n")
	b.WriteString("        type nat hook postrouting priority srcnat; policy accept;\n")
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

// RenderUnbound generates an AppArmor-compliant (/etc/unbound/) unbound config
// with DoT upstream enforcement (PoC-03V/H verified).
func RenderUnbound(cfg domain.BaseConfig) string {
	dir := cfg.DNS.UnboundConfigDir
	if dir == "" {
		dir = "/etc/unbound/nexvia"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "server:\n    interface: 127.0.0.1\n    port: 5335\n    do-daemonize: no\n    directory: %q\n    pidfile: \"\"\n    module-config: \"iterator\"\n    access-control: 127.0.0.0/8 allow\n\n", dir)
	b.WriteString("forward-zone:\n    name: \".\"\n")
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

// RenderDnsdist generates Debian 13 dnsdist 2.1.4 config forwarding 127.0.0.1:5354 -> unbound 127.0.0.1:5335 (DNS-01).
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
// local A/AAAA/CNAME records (DNS-05), per-LAN DHCP pools & static leases (NET-05),
// and --nftset forwarding to dnsdist (127.0.0.1#5354).
func RenderDnsmasq(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("bind-interfaces\nno-resolv\nno-hosts\ndomain-needed\nbogus-priv\nport=53\n")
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
	for _, dom := range cfg.DNS.NFTSetDirectDomain {
		fmt.Fprintf(&b, "nftset=/%s/4#inet#nexvia_base#dom_direct_v4\n", dom)
	}
	return b.String()
}

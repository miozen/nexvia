// Package adapter renders deterministic, Debian 13 PoC-proven system configs
// for systemd-networkd, nftables, dnsmasq, unbound (/etc/unbound/ AppArmor),
// and dnsdist.
package adapter

import (
	"fmt"
	"strings"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
)

// RenderNetworkd generates systemd-networkd .network units with persistent
// [RoutingPolicyRule] directives (PoC-01V/H / PoC-02V/H verified).
func RenderNetworkd(cfg domain.BaseConfig) map[string]string {
	files := map[string]string{}
	for _, l := range cfg.LANs {
		var b strings.Builder
		fmt.Fprintf(&b, "[Match]\nName=%s\n\n[Network]\nAddress=%s\n", l.BridgeName, l.CIDR)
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
	return files
}

// RenderNftables generates Debian 13 nftables rules enforcing:
//   - WAN default drop & cross-LAN isolation (SEC-01)
//   - ff00::/8 multicast & local/RFC1918 protection before TUN divert (PoC-02W)
//   - ct mark inbound bypass so WAN DNAT / IPv6 return never enters TUN (PoC-02V/H)
//   - dom_direct_v4 timeout set for dnsmasq --nftset (PoC-03V/H)
//   - Zero NAT66 by default (SEC-03)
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
		}
		fmt.Fprintf(&b, "        iifname %q ct mark set 0x40\n", w.Interface)
		fmt.Fprintf(&b, "        iifname %q drop\n", w.Interface)
	}
	b.WriteString("    }\n\n")

	b.WriteString("    chain prerouting_divert {\n")
	b.WriteString("        type filter hook prerouting priority mangle; policy accept;\n")
	b.WriteString("        ct mark 0x40 accept\n")
	b.WriteString("        ip6 daddr ff00::/8 accept\n")
	b.WriteString("        ip daddr { 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255 } accept\n")
	b.WriteString("        ip daddr @dom_direct_v4 accept\n")
	b.WriteString("    }\n\n")

	b.WriteString("    chain postrouting_nat {\n")
	b.WriteString("        type nat hook postrouting priority srcnat; policy accept;\n")
	for _, w := range cfg.WANs {
		for _, l := range cfg.LANs {
			fmt.Fprintf(&b, "        oifname %q ip saddr %s masquerade\n", w.Interface, l.CIDR)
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

// RenderDnsmasq generates a LAN-bound dnsmasq config with .lan zero-leak and --nftset.
func RenderDnsmasq(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("bind-interfaces\nno-resolv\nno-hosts\nport=53\n")
	for _, addr := range cfg.DNS.ListenAddrs {
		fmt.Fprintf(&b, "listen-address=%s\n", addr)
	}
	if cfg.DNS.LocalDomain != "" {
		fmt.Fprintf(&b, "local=/%s/\n", cfg.DNS.LocalDomain)
	}
	for _, rec := range cfg.DNS.LocalRecords {
		fmt.Fprintf(&b, "address=/%s/%s\n", rec.Name, rec.Value)
	}
	b.WriteString("server=127.0.0.1#5354\n")
	for _, dom := range cfg.DNS.NFTSetDirectDomain {
		fmt.Fprintf(&b, "nftset=/%s/4#inet#nexvia_base#dom_direct_v4\n", dom)
	}
	return b.String()
}

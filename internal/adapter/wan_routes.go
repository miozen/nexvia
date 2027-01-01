package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/netip"
	"strconv"
	"strings"

	"github.com/miozen/nexvia/internal/domain"
)

const (
	lineRuleBase      = 1000
	proxyRulePriority = 10000
	wanFallbackBase   = 12000
	wanRuleProtocol   = "196"
)

func wanSessionInterface(w domain.WANConfig) string {
	if w.Mode == domain.WANModePPPoE {
		return fmt.Sprintf("nxppp%d", w.RouteTable)
	}
	return w.Interface
}

// WANSessionInterface returns the managed data-plane interface for a WAN.
func WANSessionInterface(w domain.WANConfig) string { return wanSessionInterface(w) }

func orderedWANs(cfg domain.BaseConfig) []domain.WANConfig {
	if len(cfg.WANs) == 0 {
		return nil
	}
	index := make(map[string]domain.WANConfig, len(cfg.WANs))
	for _, wan := range cfg.WANs {
		index[wan.Name] = wan
	}
	first := cfg.WANs[0]
	if primary, ok := index[cfg.Policy.DefaultWAN]; ok {
		first = primary
	}
	result := []domain.WANConfig{first}
	seen := map[string]bool{first.Name: true}
	for _, name := range cfg.Policy.BackupWANs {
		if backup, ok := index[name]; ok && !seen[name] {
			result = append(result, backup)
			seen[name] = true
		}
	}
	return result
}

func preferredPDUplink(wans []domain.WANConfig) string {
	for _, wan := range wans {
		if wan.EnableIPv6PD && wan.Mode != domain.WANModeStatic {
			return wanSessionInterface(wan)
		}
	}
	return ""
}

func writeBoundWANLookup(b *strings.Builder, w domain.WANConfig) {
	// Device-bound local probes must still be able to use the affected WAN
	// while it is skipped by the normal default selection.
	fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=both\nOutgoingInterface=%s\nTable=%d\nPriority=80\n", wanSessionInterface(w), w.RouteTable)
}

func writeWANPD(b *strings.Builder, w domain.WANConfig) {
	hint := w.IPv6PDHint
	if hint == "" {
		hint = "::/56"
	}
	fmt.Fprintf(b, "\n[DHCPv6]\nWithoutRA=solicit\nPrefixDelegationHint=%s\nUseDNS=no\n", hint)
	fmt.Fprintf(b, "\n[IPv6AcceptRA]\nRouteTable=%d\nUseDNS=no\n", w.RouteTable)
}

func writeWANFallback(b *strings.Builder, wans []domain.WANConfig) {
	// Non-strict selectors fall through the proxy-mark policy before the
	// common WAN fallback, including when proxy is disabled.
	fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=both\nType=nop\nPriority=%d\n", proxyRulePriority)
	// Connected and more-specific routes (including modem management) live
	// in main. Do not use an unrelated main-table default as fallback.
	fmt.Fprint(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nTable=main\nSuppressPrefixLength=0\nPriority=11000\n")
	// Router-originated traffic to a directly reachable upstream (notably an
	// ISP DNS server) must use that WAN's non-default routes even when another
	// WAN is preferred. Keep forwarded line selectors and proxy policy intact.
	for i, w := range wans {
		fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=both\nIncomingInterface=lo\nTable=%d\nSuppressPrefixLength=0\nPriority=%d\n", w.RouteTable, 11001+i)
	}
	for i, w := range wans {
		p := wanFallbackBase + 2*i
		// A permanent nop rule provides a stable goto target without changing
		// routing. The health controller owns only its own protocol rules.
		fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nType=nop\nPriority=%d\n", p)
		fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nTable=%d\nPriority=%d\n", w.RouteTable, p+1)
	}
	terminal := wanFallbackBase + 2*len(wans)
	fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nType=nop\nPriority=%d\n", terminal)
	// When all WANs are unhealthy, loose reverse-path validation still needs
	// a route to an explicitly configured IPv4 health probe's reply source.
	// The kernel's reverse lookup lacks the ICMP protocol selector. Limit
	// this last-resort lookup to root's local traffic and the exact configured
	// probe destination; forwarded and unprivileged service traffic remain
	// unreachable. Device-bound probes retain priority 80.
	for i, w := range wans {
		if target, err := netip.ParseAddr(w.HealthProbeTarget); err == nil && target.Is4() {
			fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nIncomingInterface=lo\nTo=%s/32\nUser=0\nTable=%d\nPriority=%d\n", target, w.RouteTable, terminal+1+i)
		}
	}
	fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nType=unreachable\nPriority=%d\n", terminal+1+len(wans))
	// The PD controller installs either a local-only IPv6 lookup with a
	// usable WAN default or a forwarding lookup with an eligible PD. The
	// terminal rule prevents unrelated defaults during boot or handoff.
	fmt.Fprint(b, "\n[RoutingPolicyRule]\nFamily=ipv6\nTable=main\nSuppressPrefixLength=0\nPriority=11000\n")
	fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv6\nType=unreachable\nPriority=%d\n", wanFallbackBase+2)
}

// ApplyWANHealthRules changes the ordered fallback without deleting any WAN
// route owned by networkd. IPv6 is coordinated separately with PD ownership.
func ApplyWANHealthRules(ctx context.Context, runner CommandRunner, cfg domain.BaseConfig, statuses []WANHealthStatus) error {
	order := orderedWANs(cfg)
	v4 := make(map[int]int)
	// A probe failure alone cannot select a better default without a backup.
	// Keep the sole WAN's routes under networkd/pppd ownership, including for
	// loose reverse-path validation. With no actual default the terminal
	// unreachable rule still applies. Reconcile removes any older skip rule.
	if len(order) < 2 {
		return errors.Join(reconcileWANRules(ctx, runner, "-4", v4), reconcileWANRules(ctx, runner, "-6", map[int]int{}))
	}
	for _, st := range statuses {
		if st.State != "UNHEALTHY" {
			continue
		}
		for i, wan := range order {
			if wan.Name != st.WANName {
				continue
			}
			if st.Family == 4 {
				p := wanFallbackBase + 2*i
				v4[p] = p + 2
			}
		}
	}
	// Remove only our earlier IPv6 skip rules when upgrading a running WIP.
	return errors.Join(reconcileWANRules(ctx, runner, "-4", v4), reconcileWANRules(ctx, runner, "-6", map[int]int{}))
}

func reconcileWANRules(ctx context.Context, runner CommandRunner, family string, want map[int]int) error {
	// iproute2's rule listing does not reliably filter on protocol. Read
	// numeric protocol IDs and check ownership before inspecting each rule.
	out, err := runner.Run(ctx, "ip", family, "-N", "-j", "rule", "show")
	if err != nil {
		return fmt.Errorf("read owned %s WAN policy rules: %w: %s", family, err, strings.TrimSpace(string(out)))
	}
	var existing []struct {
		Priority int    `json:"priority"`
		Target   int    `json:"goto"`
		Protocol string `json:"protocol"`
	}
	if err := json.Unmarshal(out, &existing); err != nil {
		return fmt.Errorf("parse %s WAN policy rules: %w", family, err)
	}
	for _, rule := range existing {
		if rule.Protocol != wanRuleProtocol {
			continue
		}
		if rule.Target > rule.Priority && want[rule.Priority] == rule.Target {
			delete(want, rule.Priority)
			continue
		}
		if rule.Priority < wanFallbackBase || rule.Target != rule.Priority+2 {
			return fmt.Errorf("unexpected rule for %s WAN protocol at priority %d", family, rule.Priority)
		}
		if err := updateWANRule(ctx, runner, family, "delete", rule.Priority, rule.Target); err != nil {
			return err
		}
	}
	for p, target := range want {
		if err := updateWANRule(ctx, runner, family, "add", p, target); err != nil {
			return err
		}
	}
	return nil
}

func updateWANRule(ctx context.Context, runner CommandRunner, family, op string, from, to int) error {
	out, err := runner.Run(ctx, "ip", family, "rule", op, "pref", strconv.Itoa(from), "goto", strconv.Itoa(to), "protocol", wanRuleProtocol)
	if err != nil {
		return fmt.Errorf("%s %s WAN policy rule %d: %w: %s", op, family, from, err, strings.TrimSpace(string(out)))
	}
	log.Printf("WAN default policy %s family=%s priority=%d goto=%d protocol=%s", op, family, from, to, wanRuleProtocol)
	return nil
}

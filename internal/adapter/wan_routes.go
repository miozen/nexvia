package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

func writeWANFallback(b *strings.Builder, wans []domain.WANConfig, pdUplink string) {
	// Connected and more-specific routes (including modem management) live
	// in main. Do not use an unrelated main-table default as fallback.
	fmt.Fprint(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nTable=main\nSuppressPrefixLength=0\nPriority=11000\n")
	for i, w := range wans {
		p := wanFallbackBase + 2*i
		// A permanent nop rule provides a stable goto target without changing
		// routing. The health controller owns only its own protocol rules.
		fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nType=nop\nPriority=%d\n", p)
		fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nTable=%d\nPriority=%d\n", w.RouteTable, p+1)
	}
	fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv4\nType=unreachable\nPriority=%d\n", wanFallbackBase+2*len(wans))
	// Forward only through the currently assigned PD provider. Routing an
	// address delegated by one upstream through a different upstream is unsafe.
	for _, w := range wans {
		if pdUplink != "" && wanSessionInterface(w) == pdUplink {
			fmt.Fprint(b, "\n[RoutingPolicyRule]\nFamily=ipv6\nTable=main\nSuppressPrefixLength=0\nPriority=11000\n")
			fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv6\nType=nop\nPriority=%d\n", wanFallbackBase)
			fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv6\nTable=%d\nPriority=%d\n", w.RouteTable, wanFallbackBase+1)
			fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv6\nType=unreachable\nPriority=%d\n", wanFallbackBase+2)
			break
		}
	}
}

// ApplyWANHealthRules changes the ordered fallback without deleting any WAN
// route owned by networkd. IPv6 may only use the provider of its delegated
// prefix. A failed provider is skipped even if it still advertises a default.
func ApplyWANHealthRules(ctx context.Context, runner CommandRunner, cfg domain.BaseConfig, statuses []WANHealthStatus) error {
	order := orderedWANs(cfg)
	v4, v6 := make(map[int]int), make(map[int]int)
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
			} else if st.Family == 6 && wanSessionInterface(wan) == preferredPDUplink(order) {
				v6[wanFallbackBase] = wanFallbackBase + 2
			}
		}
	}
	return errors.Join(reconcileWANRules(ctx, runner, "-4", v4), reconcileWANRules(ctx, runner, "-6", v6))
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
	return nil
}

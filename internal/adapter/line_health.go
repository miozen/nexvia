package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/miozen/nexvia/internal/domain"
)

const (
	lineHealthProtocol = "198"
	lineMarkBase       = 0x2000
)

func lineRouteMark(routeTable int) uint32 {
	return uint32(lineMarkBase + routeTable)
}

type lineEntry struct {
	Priority int
	Family   int
	WAN      string
	Table    int
	Src      string
	Dst      string
	Fwmark   uint32
	Strict   bool
}

func canonicalLineCIDR(value string) string {
	if value == "" || value == "all" {
		return ""
	}
	if prefix, err := netip.ParsePrefix(value); err == nil {
		if prefix.Bits() == 0 {
			return ""
		}
		return prefix.Masked().String()
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		return netip.PrefixFrom(addr, addr.BitLen()).String()
	}
	return value
}

// iproute2 -N -j reports a non-host selector as an address and a
// separate prefix length (e.g. src:10.10.30.0, srclen:24).
func lineRuleSelector(value string, length *int) (string, error) {
	if value == "" || value == "all" {
		return "", nil
	}
	if length == nil {
		return canonicalLineCIDR(value), nil
	}
	addr, err := netip.ParseAddr(value)
	if err != nil || *length < 0 || *length > addr.BitLen() {
		return "", fmt.Errorf("invalid line health selector %q/%d", value, *length)
	}
	if *length == 0 {
		return "", nil
	}
	return netip.PrefixFrom(addr, *length).Masked().String(), nil
}

// Each selector reserves three priorities: health decision, configured
// lookup, and its strict rejection or authorized default/backup fallback.
func lineEntries(cfg domain.BaseConfig) []lineEntry {
	tables := map[string]int{}
	for _, w := range cfg.WANs {
		tables[w.Name] = w.RouteTable
	}
	var entries []lineEntry
	for _, rule := range cfg.Policy.LineRules {
		table, ok := tables[rule.TargetWAN]
		if !ok {
			continue
		}
		if rule.DstIPList != "" {
			mark := lineRouteMark(table)
			entries = append(entries,
				lineEntry{lineRuleBase + 3*len(entries), 4, rule.TargetWAN, table, "", "", mark, rule.Strict},
				lineEntry{lineRuleBase + 3*(len(entries)+1), 6, rule.TargetWAN, table, "", "", mark, rule.Strict},
			)
			continue
		}
		for _, source := range expandLineCIDRs(rule.SrcCIDR, rule.SrcGroup, cfg.Objects) {
			for _, destination := range expandLineCIDRs(rule.DstCIDR, rule.DstGroup, cfg.Objects) {
				if (source == "" && destination == "") || (source != "" && destination != "" && strings.Contains(source, ":") != strings.Contains(destination, ":")) {
					continue
				}
				family := 4
				if strings.Contains(source, ":") || strings.Contains(destination, ":") {
					family = 6
				}
				entries = append(entries, lineEntry{lineRuleBase + 3*len(entries), family, rule.TargetWAN, table, canonicalLineCIDR(source), canonicalLineCIDR(destination), 0, rule.Strict})
			}
		}
	}
	return entries
}

func writeLineSelection(b *strings.Builder, lan string, entry lineEntry) {
	writeMatch := func() {
		fmt.Fprintf(b, "\n[RoutingPolicyRule]\nFamily=ipv%d\nIncomingInterface=%s\n", entry.Family, lan)
		if entry.Src != "" {
			fmt.Fprintf(b, "From=%s\n", entry.Src)
		}
		if entry.Dst != "" {
			fmt.Fprintf(b, "To=%s\n", entry.Dst)
		}
		if entry.Fwmark != 0 {
			fmt.Fprintf(b, "FirewallMark=%d\n", entry.Fwmark)
		}
	}
	writeMatch()
	fmt.Fprintf(b, "Table=%d\nPriority=%d\n", entry.Table, entry.Priority+1)
	if entry.Strict {
		writeMatch()
		fmt.Fprintf(b, "Type=blackhole\nPriority=%d\n", entry.Priority+2)
	} else {
		writeMatch()
		fmt.Fprintf(b, "GoTo=%d\nPriority=%d\n", proxyRulePriority, entry.Priority+2)
	}
}

type lineHealthRule struct {
	Priority int
	IIF      string
	Src      string
	Dst      string
	Fwmark   uint32
	Target   int
	Action   string
}

func lineRuleArgs(r lineHealthRule) []string {
	args := []string{"pref", strconv.Itoa(r.Priority), "iif", r.IIF}
	if r.Src != "" {
		args = append(args, "from", r.Src)
	}
	if r.Dst != "" {
		args = append(args, "to", r.Dst)
	}
	if r.Fwmark != 0 {
		args = append(args, "fwmark", fmt.Sprintf("0x%x", r.Fwmark))
	}
	if r.Target != 0 {
		args = append(args, "goto", strconv.Itoa(r.Target))
	} else {
		args = append(args, "blackhole")
	}
	return append(args, "protocol", lineHealthProtocol)
}

// Reconcile only controller-owned selectors, preserving the exact configured
// first-match order. Explicitly strict traffic cannot use an alternate WAN.
func ApplyLineHealthRules(ctx context.Context, runner CommandRunner, cfg domain.BaseConfig, status []WANHealthStatus, activePD string) error {
	failed := map[string]map[int]bool{}
	for _, s := range status {
		if failed[s.WANName] == nil {
			failed[s.WANName] = map[int]bool{}
		}
		failed[s.WANName][s.Family] = s.State == "UNHEALTHY"
	}
	entries := lineEntries(cfg)
	pdEnabled := preferredPDUplink(orderedWANs(cfg)) != ""
	for _, family := range []int{4, 6} {
		want := map[lineHealthRule]bool{}
		for _, e := range entries {
			if e.Family != family {
				continue
			}
			if family == 6 && !pdEnabled {
				continue
			}
			if !failed[e.WAN][family] && !(family == 6 && e.WAN != activePD) {
				continue
			}
			for _, l := range cfg.LANs {
				r := lineHealthRule{Priority: e.Priority, IIF: l.BridgeName, Src: e.Src, Dst: e.Dst, Fwmark: e.Fwmark, Action: "6"}
				if !e.Strict {
					r.Target = proxyRulePriority
					r.Action = ""
				}
				want[r] = true
			}
		}
		if err := reconcileLineHealth(ctx, runner, "-"+strconv.Itoa(family), want); err != nil {
			return err
		}
	}
	return nil
}

func reconcileLineHealth(ctx context.Context, runner CommandRunner, family string, want map[lineHealthRule]bool) error {
	out, err := runner.Run(ctx, "ip", family, "-N", "-j", "rule", "show")
	if err != nil {
		return fmt.Errorf("read %s line health rules: %w: %s", family, err, out)
	}
	var actual []struct {
		Priority int    `json:"priority"`
		IIF      string `json:"iif"`
		Src      string `json:"src"`
		SrcLen   *int   `json:"srclen"`
		Dst      string `json:"dst"`
		DstLen   *int   `json:"dstlen"`
		Fwmark   string `json:"fwmark"`
		Target   int    `json:"goto"`
		Action   string `json:"action"`
		Protocol string `json:"protocol"`
	}
	if err := json.Unmarshal(out, &actual); err != nil {
		return err
	}
	for _, r := range actual {
		if r.Protocol != lineHealthProtocol {
			continue
		}
		if r.Priority < lineRuleBase || r.Priority >= proxyRulePriority || r.IIF == "" || (r.Target != proxyRulePriority && r.Action != "6") {
			return fmt.Errorf("unexpected owned line health rule at %d", r.Priority)
		}
		src, err := lineRuleSelector(r.Src, r.SrcLen)
		if err != nil {
			return err
		}
		dst, err := lineRuleSelector(r.Dst, r.DstLen)
		if err != nil {
			return err
		}
		var fwmark uint32
		if r.Fwmark != "" {
			if parsed, pErr := strconv.ParseUint(r.Fwmark, 0, 32); pErr == nil {
				fwmark = uint32(parsed)
			}
		}
		action := r.Action
		if r.Target != 0 {
			action = ""
		}
		entry := lineHealthRule{r.Priority, r.IIF, src, dst, fwmark, r.Target, action}
		if want[entry] {
			delete(want, entry)
			continue
		}
		if out, err := runner.Run(ctx, "ip", append([]string{family, "rule", "delete"}, lineRuleArgs(entry)...)...); err != nil {
			return fmt.Errorf("remove line health rule: %w: %s", err, out)
		}
	}
	for entry := range want {
		if out, err := runner.Run(ctx, "ip", append([]string{family, "rule", "add"}, lineRuleArgs(entry)...)...); err != nil {
			return fmt.Errorf("install line health rule: %w: %s", err, out)
		}
	}
	return nil
}

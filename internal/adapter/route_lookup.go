package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var routeLookupIfaceRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,15}$`)

// RouteLookupRequest models a read-only kernel FIB query (NET-08 / UI §17.3).
type RouteLookupRequest struct {
	Dst  string `json:"dst"`
	From string `json:"from,omitempty"`
	Iif  string `json:"iif,omitempty"`
	Mark string `json:"mark,omitempty"`
}

// RouteLookupResult reports pure kernel route lookup results without sending packets.
type RouteLookupResult struct {
	QueriedAtUTC string           `json:"queried_at_utc"`
	Family       string           `json:"family"`
	Dst          string           `json:"dst"`
	From         string           `json:"from,omitempty"`
	Iif          string           `json:"iif,omitempty"`
	Mark         string           `json:"mark,omitempty"`
	Assumptions  []string         `json:"assumptions"`
	Matched      bool             `json:"matched"`
	Action       string           `json:"action"`
	Routes       []map[string]any `json:"routes"`
	Error        string           `json:"error,omitempty"`
}

// LookupRoute performs a read-only Linux FIB lookup via `ip -4/-6 -j route get`.
// It sends zero probe packets and never alters kernel routing state.
func LookupRoute(ctx context.Context, runner CommandRunner, req RouteLookupRequest) (RouteLookupResult, error) {
	if runner == nil {
		runner = OSRunner{}
	}
	dstStr := strings.TrimSpace(req.Dst)
	dst, err := netip.ParseAddr(dstStr)
	if err != nil || dst.Is4In6() || dst.Zone() != "" {
		return RouteLookupResult{}, fmt.Errorf("invalid destination IP %q", req.Dst)
	}
	family := "ipv4"
	famFlag := "-4"
	if dst.Is6() {
		family = "ipv6"
		famFlag = "-6"
	}

	args := []string{famFlag, "-j", "route", "get", dst.String()}
	var assumptions []string

	fromStr := strings.TrimSpace(req.From)
	if fromStr != "" {
		from, err := netip.ParseAddr(fromStr)
		if err != nil || from.Is4In6() || from.Zone() != "" || from.Is4() != dst.Is4() {
			return RouteLookupResult{}, fmt.Errorf("invalid source IP %q for %s lookup", req.From, family)
		}
		args = append(args, "from", from.String())
		fromStr = from.String()
	} else {
		assumptions = append(assumptions, "未指定源地址：按路由器本机出站上下文查询，不代表 LAN 终端实际转发路径")
	}

	iifStr := strings.TrimSpace(req.Iif)
	if iifStr != "" {
		if fromStr == "" {
			return RouteLookupResult{}, fmt.Errorf("specifying incoming interface %q requires a source IP (from)", iifStr)
		}
		if !routeLookupIfaceRe.MatchString(iifStr) {
			return RouteLookupResult{}, fmt.Errorf("invalid incoming interface %q", req.Iif)
		}
		args = append(args, "iif", iifStr)
	} else {
		assumptions = append(assumptions, "未指定入接口：未模拟特定 LAN/WAN 入口的策略规则")
	}

	markStr := strings.TrimSpace(req.Mark)
	if markStr != "" {
		val, err := strconv.ParseUint(markStr, 0, 32)
		if err != nil {
			return RouteLookupResult{}, fmt.Errorf("invalid fwmark %q (use hex like 0x10 or decimal)", req.Mark)
		}
		markStr = fmt.Sprintf("0x%x", val)
		args = append(args, "mark", markStr)
	} else {
		assumptions = append(assumptions, "未指定防火墙标记：不推演一级分流/ACL/域名规则，完整业务推演请前往 POL-06")
	}

	res := RouteLookupResult{
		QueriedAtUTC: time.Now().UTC().Format(time.RFC3339),
		Family:       family,
		Dst:          dst.String(),
		From:         fromStr,
		Iif:          iifStr,
		Mark:         markStr,
		Assumptions:  assumptions,
		Routes:       []map[string]any{},
	}

	if _, err := runner.LookPath("ip"); err != nil {
		res.Action = "unknown"
		res.Error = "ip command not available"
		return res, nil
	}

	out, runErr := runner.Run(ctx, "ip", args...)
	if runErr != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = runErr.Error()
		}
		low := strings.ToLower(msg)
		switch {
		case strings.Contains(low, "blackhole") || strings.Contains(low, "invalid argument"):
			res.Action = "reject"
		case strings.Contains(low, "unreachable") || strings.Contains(low, "no route"):
			res.Action = "unreachable"
		default:
			res.Action = "no_route"
		}
		res.Error = msg
		return res, nil
	}

	var parsed []map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil {
		res.Action = "unknown"
		res.Error = fmt.Sprintf("parse ip route get output: %v", err)
		return res, nil
	}
	res.Routes = parsed
	if len(parsed) == 0 {
		res.Action = "no_route"
		return res, nil
	}
	res.Matched = true
	res.Action = classifyLookupAction(parsed[0])
	return res, nil
}

func classifyLookupAction(r map[string]any) string {
	typ, _ := r["type"].(string)
	switch typ {
	case "local":
		return "local"
	case "blackhole", "unreachable", "prohibit":
		return "reject"
	}
	dev, _ := r["dev"].(string)
	if dev == "px_in" || dev == "tun0" || fmt.Sprint(r["table"]) == "100" {
		return "tun_handoff"
	}
	if gw, _ := r["gateway"].(string); gw != "" {
		return "gateway"
	}
	if dev != "" {
		return "direct"
	}
	return "unknown"
}

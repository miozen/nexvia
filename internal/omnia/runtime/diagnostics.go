package runtime

import (
	"regexp"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/contract"
)

type DiagnosticsReport struct {
	TimestampUTC       string              `json:"timestamp_utc"`
	BaseWANReachable   bool                `json:"base_wan_reachable"`
	OmniaProcessUp     bool                `json:"omnia_process_up"`
	ProxyNodeReachable bool                `json:"proxy_node_reachable"`
	FaultState         contract.FaultState `json:"fault_state"`
	Summary            string              `json:"summary"`
}

// DiagnoseFault enforces D56/D79 fault semantics (PRO-07/PRO-08):
// real ISP/WAN failure is never misclassified as proxy node failure, and
// node failure is cleanly isolated from base network health.
func DiagnoseFault(baseWANReachable, omniaProcessUp, proxyNodeReachable bool) DiagnosticsReport {
	rep := DiagnosticsReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		BaseWANReachable:   baseWANReachable,
		OmniaProcessUp:     omniaProcessUp,
		ProxyNodeReachable: proxyNodeReachable,
	}
	switch {
	case !baseWANReachable:
		rep.FaultState = contract.FaultUnknown
		rep.Summary = "base WAN/ISP access unavailable (real access fault, not a proxy node fault)"
	case !omniaProcessUp:
		rep.FaultState = contract.FaultTUNUnavailable
		rep.Summary = "Omnia/sing-box TUN unavailable (restore Level-1 direct for affected family only)"
	case !proxyNodeReachable:
		rep.FaultState = contract.FaultTUNHealthyNodesDead
		rep.Summary = "upstream proxy node unreachable while TUN healthy (D56/D79: NEVER auto-direct)"
	default:
		rep.FaultState = contract.FaultNone
		rep.Summary = "base WAN, Omnia process, and proxy node healthy"
	}
	return rep
}

var secretPattern = regexp.MustCompile(`(?i)(password|token|secret|uuid|authorization)[=:\s"]+[^\s",}&]+`)

type NotifyEvent struct {
	Key        string `json:"key"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	EmittedUTC string `json:"emitted_utc"`
}

// NotifyDispatcher deduplicates repeated alerts and redacts credentials (PRO-09).
type NotifyDispatcher struct {
	mu        sync.Mutex
	Window    time.Duration
	lastSent  map[string]time.Time
	delivered []NotifyEvent
}

func NewNotifyDispatcher(window time.Duration) *NotifyDispatcher {
	return &NotifyDispatcher{
		Window:   window,
		lastSent: map[string]time.Time{},
	}
}

func (n *NotifyDispatcher) Emit(key, severity, rawMsg string, now time.Time) (NotifyEvent, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if prev, ok := n.lastSent[key]; ok && now.Sub(prev) < n.Window {
		return NotifyEvent{}, false
	}
	redacted := secretPattern.ReplaceAllString(rawMsg, "$1=[REDACTED]")
	ev := NotifyEvent{
		Key:        key,
		Severity:   severity,
		Message:    redacted,
		EmittedUTC: now.UTC().Format(time.RFC3339),
	}
	n.lastSent[key] = now
	n.delivered = append(n.delivered, ev)
	return ev, true
}

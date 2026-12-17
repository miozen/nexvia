package adapter

import (
	"context"
	"encoding/json"
	"net/netip"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/domain"
)

// readIPv6Prefixes parses `ip -6 -j addr show` to expose real IPv6-PD lifetimes and deprecated flags (N03).
func readIPv6Prefixes(ctx context.Context, runner CommandRunner) []IPv6PrefixStatus {
	if _, err := runner.LookPath("ip"); err != nil {
		return nil
	}
	out, err := runner.Run(ctx, "ip", "-6", "-j", "addr", "show")
	if err != nil {
		return nil
	}
	var ifaces []struct {
		IfName   string `json:"ifname"`
		AddrInfo []struct {
			Local             string `json:"local"`
			PrefixLen         int    `json:"prefixlen"`
			Scope             string `json:"scope"`
			PreferredLifeTime int64  `json:"preferred_life_time"`
			ValidLifeTime     int64  `json:"valid_life_time"`
			Deprecated        bool   `json:"deprecated"`
		} `json:"addr_info"`
	}
	if err := json.Unmarshal(out, &ifaces); err != nil {
		return nil
	}
	var res []IPv6PrefixStatus
	for _, iface := range ifaces {
		for _, a := range iface.AddrInfo {
			if a.Scope == "host" || a.Scope == "link" {
				continue
			}
			res = append(res, IPv6PrefixStatus{
				Interface:         iface.IfName,
				Address:           a.Local,
				PrefixLen:         a.PrefixLen,
				Scope:             a.Scope,
				PreferredLifeTime: a.PreferredLifeTime,
				ValidLifeTime:     a.ValidLifeTime,
				Deprecated:        a.Deprecated || a.PreferredLifeTime == 0,
			})
		}
	}
	return res
}

// WANHealthStatus reports per-WAN debounced IPv4/IPv6 probe status (L01).
type WANHealthStatus struct {
	WANName       string `json:"wan_name"`
	Interface     string `json:"interface"`
	ProbeTarget   string `json:"probe_target"`
	IntervalSec   int    `json:"interval_sec"`
	Healthy       bool   `json:"healthy"`
	State         string `json:"state"` // HEALTHY | DEGRADED | UNHEALTHY | UNKNOWN (AUD-P1-002)
	ConsecFail    int    `json:"consec_fail"`
	ConsecSuccess int    `json:"consec_success"`
	LastCheckUTC  string `json:"last_check_utc,omitempty"`
	LastError     string `json:"last_error,omitempty"`
}

// WANHealthMonitor executes debounced per-WAN health probes bound to each WAN interface (L01).
// Thresholds: 3 consecutive failures -> DOWN; 2 consecutive successes -> UP (anti-flap debounce).
type WANHealthMonitor struct {
	mu       sync.Mutex
	runner   CommandRunner
	statuses map[string]*WANHealthStatus
}

func NewWANHealthMonitor(runner CommandRunner) *WANHealthMonitor {
	if runner == nil {
		runner = OSRunner{}
	}
	return &WANHealthMonitor{
		runner:   runner,
		statuses: map[string]*WANHealthStatus{},
	}
}

// ProbeOnce runs a single debounced probe cycle for all configured WANs.
func (m *WANHealthMonitor) ProbeOnce(ctx context.Context, wans []domain.WANConfig) []WANHealthStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	out := make([]WANHealthStatus, 0, len(wans))
	for _, w := range wans {
		target := w.HealthProbeTarget
		if target == "" {
			target = w.Gateway
		}
		st, ok := m.statuses[w.Name]
		if !ok {
			initHealthy := target != ""
			initState := "UNKNOWN"
			if initHealthy {
				initState = "HEALTHY"
			}
			st = &WANHealthStatus{
				WANName:     w.Name,
				Interface:   w.Interface,
				ProbeTarget: target,
				IntervalSec: w.HealthIntervalSec,
				Healthy:     initHealthy,
				State:       initState,
			}
			m.statuses[w.Name] = st
		}
		probeIface := w.Interface
		if w.Mode == domain.WANModePPPoE {
			probeIface = "ppp0"
		}
		st.Interface = probeIface
		st.ProbeTarget = target
		st.IntervalSec = w.HealthIntervalSec
		st.LastCheckUTC = now

		if target == "" {
			st.State = "UNKNOWN"
			st.LastError = "no_probe_target"
			out = append(out, *st)
			continue
		}
		pingBin := "ping"
		args := []string{"-c", "1", "-W", "2", "-I", probeIface, target}
		if addr, err := netip.ParseAddr(target); err == nil && addr.Is6() {
			args = []string{"-6", "-c", "1", "-W", "2", "-I", probeIface, target}
		}
		if _, err := m.runner.LookPath(pingBin); err != nil {
			st.State = "UNKNOWN"
			st.LastError = "ping_not_installed"
			out = append(out, *st)
			continue
		}
		_, err := m.runner.Run(ctx, pingBin, args...)
		if err != nil {
			st.ConsecFail++
			st.ConsecSuccess = 0
			st.LastError = err.Error()
			if st.ConsecFail >= 3 {
				st.Healthy = false
				st.State = "UNHEALTHY"
			} else {
				st.State = "DEGRADED"
			}
		} else {
			st.ConsecSuccess++
			st.ConsecFail = 0
			st.LastError = ""
			if st.ConsecSuccess >= 2 {
				st.Healthy = true
				st.State = "HEALTHY"
			} else if !st.Healthy {
				st.State = "DEGRADED"
			}
		}
		out = append(out, *st)
	}
	return out
}

// Snapshot returns the latest per-WAN health statuses.
func (m *WANHealthMonitor) Snapshot() []WANHealthStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]WANHealthStatus, 0, len(m.statuses))
	for _, s := range m.statuses {
		out = append(out, *s)
	}
	return out
}

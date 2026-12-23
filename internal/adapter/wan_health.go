package adapter

import (
	"context"
	"encoding/json"
	"log"
	"net/netip"
	"sort"
	"strconv"
	"strings"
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

// WANHealthStatus reports a single address family's probe and qualified link state.
type WANHealthStatus struct {
	WANName       string `json:"wan_name"`
	Interface     string `json:"interface"`
	Family        int    `json:"family"`
	ProbeTarget   string `json:"probe_target"`
	IntervalSec   int    `json:"interval_sec"`
	Healthy       bool   `json:"healthy"`
	State         string `json:"state"`
	ConsecFail    int    `json:"consec_fail"`
	ConsecSuccess int    `json:"consec_success"`
	LastCheckUTC  string `json:"last_check_utc,omitempty"`
	LastError     string `json:"last_error,omitempty"`
	lastProbe     time.Time
	recoveringAt  time.Time
	probeConfig   wanProbeConfig
}

// Use only health-relevant settings in the probe identity.
type wanProbeConfig struct {
	table                                   int
	mode                                    domain.WANMode
	target, gateway, address, user, service string
}

const wanRecoveryHold = 60 * time.Second

type healthKey struct {
	wan    string
	family int
}

// WANHealthMonitor qualifies failures after three probes and recovery after two.
type WANHealthMonitor struct {
	mu          sync.Mutex
	runner      CommandRunner
	statuses    map[healthKey]*WANHealthStatus
	policyError string
	now         func() time.Time
}

func NewWANHealthMonitor(runner CommandRunner) *WANHealthMonitor {
	if runner == nil {
		runner = OSRunner{}
	}
	return &WANHealthMonitor{runner: runner, statuses: map[healthKey]*WANHealthStatus{}, now: time.Now}
}

func (m *WANHealthMonitor) ProbeOnce(ctx context.Context, wans []domain.WANConfig) []WANHealthStatus {
	return m.probe(ctx, wans, false)
}

func (m *WANHealthMonitor) ProbeDue(ctx context.Context, wans []domain.WANConfig) []WANHealthStatus {
	return m.probe(ctx, wans, true)
}

func (m *WANHealthMonitor) probe(ctx context.Context, wans []domain.WANConfig, respectInterval bool) []WANHealthStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	previous := make(map[healthKey]WANHealthStatus, len(m.statuses))
	for key, status := range m.statuses {
		previous[key] = *status
	}
	want := make(map[healthKey]*WANHealthStatus, len(wans)*2)
	for _, w := range wans {
		for _, family := range []int{4, 6} {
			if family == 6 && !w.EnableIPv6PD {
				continue
			}
			k := healthKey{w.Name, family}
			st := m.statuses[k]
			probe := wanProbeConfig{w.RouteTable, w.Mode, w.HealthProbeTarget, w.Gateway, w.StaticCIDR, w.PPPoEUser, w.PPPoEService}
			if st == nil || st.Interface != wanSessionInterface(w) || st.probeConfig != probe {
				st = &WANHealthStatus{WANName: w.Name, Interface: wanSessionInterface(w), Family: family, State: "UNKNOWN", probeConfig: probe}
			}

			want[k] = st
			st.IntervalSec = w.HealthIntervalSec
			if st.IntervalSec == 0 {
				st.IntervalSec = 10
			}
			now := m.now()
			if respectInterval && now.Sub(st.lastProbe) < time.Duration(st.IntervalSec)*time.Second {
				continue
			}
			if ctx.Err() != nil {
				continue
			}
			st.lastProbe, st.LastCheckUTC = now, now.UTC().Format(time.RFC3339)
			target := m.probeTarget(ctx, w, family)
			if st.ProbeTarget != target && st.ProbeTarget != "" {
				st.State, st.Healthy, st.ConsecSuccess, st.ConsecFail = "UNKNOWN", false, 0, 0
				st.recoveringAt = time.Time{}
			}
			st.ProbeTarget = target
			if target == "" {
				if st.State != "UNHEALTHY" {
					st.State, st.Healthy = "UNKNOWN", false
				}
				st.ConsecSuccess, st.ConsecFail, st.LastError = 0, 0, "no_probe_target"
				st.recoveringAt = time.Time{}
				continue
			}
			if _, err := m.runner.LookPath("ping"); err != nil {
				if st.State != "UNHEALTHY" {
					st.State, st.Healthy = "UNKNOWN", false
				}
				st.ConsecSuccess, st.ConsecFail, st.LastError = 0, 0, "ping_not_installed"
				st.recoveringAt = time.Time{}
				continue
			}
			if output, err := m.runner.Run(ctx, "ping", "-"+strconv.Itoa(family), "-n", "-c", "1", "-W", "2", "-I", st.Interface, target); err != nil {
				if ctx.Err() != nil {
					continue
				}
				st.ConsecFail++
				st.ConsecSuccess = 0
				st.recoveringAt = time.Time{}
				st.LastError = err.Error() + ": " + strings.TrimSpace(string(output))
				if st.ConsecFail >= 3 || st.State == "UNHEALTHY" {
					st.State, st.Healthy = "UNHEALTHY", false
				} else {
					st.State = "DEGRADED"
				}
			} else {
				st.ConsecSuccess++
				st.ConsecFail = 0
				st.LastError = ""
				if st.State == "UNHEALTHY" && st.recoveringAt.IsZero() {
					st.recoveringAt = now
				}
				if st.ConsecSuccess >= 2 && (st.State != "UNHEALTHY" || now.Sub(st.recoveringAt) >= wanRecoveryHold) {
					st.State, st.Healthy = "HEALTHY", true
				} else if st.State != "UNHEALTHY" {
					st.State = "DEGRADED"
				}
			}
		}
	}
	for key, status := range want {
		old := previous[key]
		if old.State != status.State || old.ProbeTarget != status.ProbeTarget {
			log.Printf("WAN probe state wan=%q interface=%q family=%d table=%d target=%q state=%s previous=%s failures=%d successes=%d error=%q", status.WANName, status.Interface, status.Family, status.probeConfig.table, status.ProbeTarget, status.State, old.State, status.ConsecFail, status.ConsecSuccess, status.LastError)
		}
	}
	m.statuses = want
	return m.snapshotLocked()
}

func (m *WANHealthMonitor) probeTarget(ctx context.Context, w domain.WANConfig, family int) string {
	for _, candidate := range []string{w.HealthProbeTarget, w.Gateway} {
		if addr, err := netip.ParseAddr(candidate); err == nil && addr.Is4() == (family == 4) {
			return candidate
		}
	}
	var routes []struct {
		Gateway string `json:"gateway"`
	}
	out, err := m.runner.Run(ctx, "ip", "-"+strconv.Itoa(family), "-j", "route", "show", "table", strconv.Itoa(w.RouteTable), "default", "dev", wanSessionInterface(w))
	if err == nil && json.Unmarshal(out, &routes) == nil {
		for _, route := range routes {
			if addr, err := netip.ParseAddr(route.Gateway); err == nil {
				return addr.String()
			}
		}
	}
	if family == 4 && w.Mode == domain.WANModePPPoE {
		var links []struct {
			Addresses []struct {
				Peer string `json:"peer"`
			} `json:"addr_info"`
		}
		out, err := m.runner.Run(ctx, "ip", "-4", "-j", "addr", "show", "dev", wanSessionInterface(w))
		if err == nil && json.Unmarshal(out, &links) == nil {
			for _, link := range links {
				for _, addr := range link.Addresses {
					peer, _, _ := strings.Cut(addr.Peer, "/")
					if parsed, err := netip.ParseAddr(peer); err == nil {
						return parsed.String()
					}
				}
			}
		}
	}
	return ""
}

func (m *WANHealthMonitor) SetPolicyError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policyError = ""
	if err != nil {
		m.policyError = err.Error()
	}
}

func (m *WANHealthMonitor) PolicyError() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.policyError
}

func (m *WANHealthMonitor) Snapshot() []WANHealthStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}

func (m *WANHealthMonitor) snapshotLocked() []WANHealthStatus {
	out := make([]WANHealthStatus, 0, len(m.statuses))
	for _, st := range m.statuses {
		report := *st
		// Never expose a configuration snapshot, even to local callers.
		report.probeConfig = wanProbeConfig{}
		out = append(out, report)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].WANName == out[j].WANName {
			return out[i].Family < out[j].Family
		}
		return out[i].WANName < out[j].WANName
	})
	return out
}

package diagnostics

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
)

var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// RedactLogLine strips ANSI escape codes and redacts sensitive key material (aligned with upstream diagnostics.uc).
func RedactLogLine(line string) string {
	clean := strings.TrimRight(ansiRegexp.ReplaceAllString(line, ""), "\r\n")
	lower := strings.ToLower(clean)
	for _, kw := range []string{"password", "private_key", "token", "uuid", "secret", "authorization"} {
		if strings.Contains(lower, kw) {
			return "[redacted sensitive line]"
		}
	}
	return clean
}

// ReadRecentLogs reads up to limit redacted lines from logFile or systemd journal (Debian native).
func ReadRecentLogs(ctx context.Context, logFile string, limit int) ([]string, string) {
	return readUnitOrFileLogs(ctx, logFile, []string{"nexproxy-sing-box", "nexproxy"}, limit)
}

// ReadSingBoxLogs reads redacted sing-box core logs (kernel/data-plane runtime logs).
func ReadSingBoxLogs(ctx context.Context, logFile string, limit int) ([]string, string) {
	return readUnitOrFileLogs(ctx, logFile, []string{"nexproxy-sing-box"}, limit)
}

// ReadServiceLogs reads redacted NexProxy daemon/scheduler control logs.
func ReadServiceLogs(ctx context.Context, logFile string, limit int) ([]string, string) {
	return readUnitOrFileLogs(ctx, logFile, []string{"nexproxy"}, limit)
}

func readUnitOrFileLogs(ctx context.Context, logFile string, units []string, limit int) ([]string, string) {
	if limit <= 0 || limit > 500 {
		limit = 120
	}
	if strings.TrimSpace(logFile) != "" {
		if raw, err := os.ReadFile(logFile); err == nil {
			return sliceRedactedLines(string(raw), limit), logFile
		}
	}
	if _, err := exec.LookPath("journalctl"); err == nil {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		args := []string{}
		for _, u := range units {
			args = append(args, "-u", u)
		}
		args = append(args, "-n", fmt.Sprintf("%d", limit), "--no-pager")
		out, err := exec.CommandContext(cctx, "journalctl", args...).CombinedOutput()
		if err == nil && len(strings.TrimSpace(string(out))) > 0 {
			return sliceRedactedLines(string(out), limit), "journalctl"
		}
	}
	return []string{}, "none"
}

func sliceRedactedLines(raw string, limit int) []string {
	parts := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var out []string
	for _, p := range parts {
		if strings.TrimSpace(p) == "" {
			continue
		}
		out = append(out, RedactLogLine(p))
	}
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}

// ProbeTarget defines one HTTP connectivity test endpoint.
type ProbeTarget struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Mode string `json:"mode"` // strict_proxy | direct_wan
}

// ProbeResult captures real HTTP probe outcome and latency.
type ProbeResult struct {
	Name       string `json:"name"`
	URL        string `json:"url"`
	Mode       string `json:"mode"`
	Reachable  bool   `json:"reachable"`
	HTTPStatus int    `json:"http_status,omitempty"`
	LatencyMS  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
}

// DefaultProbeTargets aligns with upstream multi-target connectivity verification.
func DefaultProbeTargets() []ProbeTarget {
	return []ProbeTarget{
		{Name: "Google (代理)", URL: "https://www.google.com/generate_204", Mode: "strict_proxy"},
		{Name: "GitHub (代理)", URL: "https://api.github.com/zen", Mode: "strict_proxy"},
		{Name: "Cloudflare (代理)", URL: "https://cp.cloudflare.com/generate_204", Mode: "strict_proxy"},
		{Name: "国内直连 (直连)", URL: "https://connect.rom.miui.com/generate_204", Mode: "direct_wan"},
	}
}

// ProbeConnectivity concurrently probes each target using strict outbound isolation.
func ProbeConnectivity(ctx context.Context, targets []ProbeTarget, proxyURL string) []ProbeResult {
	if len(targets) == 0 {
		targets = DefaultProbeTargets()
	}
	if strings.TrimSpace(proxyURL) == "" {
		proxyURL = "http://127.0.0.1:7890"
	}
	results := make([]ProbeResult, len(targets))
	var wg sync.WaitGroup
	for i, tgt := range targets {
		wg.Add(1)
		go func(idx int, t ProbeTarget) {
			defer wg.Done()
			mode := t.Mode
			if mode != "direct_wan" {
				mode = "strict_proxy"
			}
			res := ProbeResult{Name: t.Name, URL: t.URL, Mode: mode}
			client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
				Mode:     mode,
				ProxyURL: proxyURL,
			}, 5*time.Second)
			if err != nil {
				res.Error = err.Error()
				results[idx] = res
				return
			}
			start := time.Now()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
			if err != nil {
				res.Error = err.Error()
				results[idx] = res
				return
			}
			resp, err := client.Do(req)
			res.LatencyMS = time.Since(start).Milliseconds()
			if err != nil {
				res.Error = err.Error()
				results[idx] = res
				return
			}
			_ = resp.Body.Close()
			res.HTTPStatus = resp.StatusCode
			res.Reachable = resp.StatusCode >= 200 && resp.StatusCode < 400
			if !res.Reachable {
				res.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
			results[idx] = res
		}(i, tgt)
	}
	wg.Wait()
	return results
}

// ReadinessReport mirrors upstream connectivity.uc readiness checks + D56 layered fault boundary.
type ReadinessReport struct {
	TUNName        string `json:"tun_name"`
	RuntimeRunning bool   `json:"runtime_running"`
	TUNPresent     bool   `json:"tun_present"`
	TUNUp          bool   `json:"tun_up"`
	ClashAPIReady  bool   `json:"clash_api_ready"`
	Route1111      string `json:"route_1_1_1_1,omitempty"`
	Ready          bool   `json:"ready"`
	FaultLayer     string `json:"fault_layer"` // none | proxy_stopped | clash_api_unreachable | tun_not_ready
	Summary        string `json:"summary"`
}

// ProbeTUNReadiness observes real local interface and routing state without altering host routes.
func ProbeTUNReadiness(ctx context.Context, tunName string, runtimeRunning bool, clashReady bool) ReadinessReport {
	if strings.TrimSpace(tunName) == "" {
		tunName = "tun0"
	}
	rep := ReadinessReport{
		TUNName:        tunName,
		RuntimeRunning: runtimeRunning,
		ClashAPIReady:  clashReady,
	}
	if iface, err := net.InterfaceByName(tunName); err == nil {
		rep.TUNPresent = true
		rep.TUNUp = (iface.Flags & net.FlagUp) != 0
	}
	if _, err := exec.LookPath("ip"); err == nil {
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(cctx, "ip", "route", "get", "1.1.1.1").CombinedOutput(); err == nil {
			rep.Route1111 = strings.TrimSpace(string(out))
		}
	}

	switch {
	case !runtimeRunning:
		rep.FaultLayer = "proxy_stopped"
		rep.Summary = "代理核心未运行（基础路由器普通直连上网不受影响）"
	case !clashReady:
		rep.FaultLayer = "clash_api_unreachable"
		rep.Summary = "代理进程运行中但 Clash API 控制面不可达"
	case !rep.TUNPresent || !rep.TUNUp:
		rep.FaultLayer = "tun_not_ready"
		rep.Summary = fmt.Sprintf("TUN 接口 %s 未就绪或未 UP", tunName)
	default:
		rep.Ready = true
		rep.FaultLayer = "none"
		rep.Summary = "代理核心、控制面与 TUN 接口均已就绪"
	}
	return rep
}

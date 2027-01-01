package appplatform

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultCloudflaredConfigDir = "/etc/nexvia/apps/cloudflared"
	DefaultCloudflaredDataDir   = "/var/lib/nexvia/apps/cloudflared"
)

// CloudflaredConfig stores managed runtime parameters for the native cloudflared systemd service.
type CloudflaredConfig struct {
	Protocol      string `json:"protocol"`        // auto | quic | http2
	EdgeIPVersion string `json:"edge_ip_version"` // auto | 4 | 6
}

// CloudflaredStatusSnapshot reports live cloudflared service status, tunnel connectivity,
// masked token status, runtime options, and externalized update source.
type CloudflaredStatusSnapshot struct {
	ServiceInstalled  bool            `json:"service_installed"`
	ServiceState      string          `json:"service_state"` // running | stopped | failed | not-installed
	Enabled           bool            `json:"enabled"`
	Version           string          `json:"version,omitempty"`
	TunnelState       string          `json:"tunnel_state"` // connected | reconnecting | disconnected
	TunnelDetail      string          `json:"tunnel_detail,omitempty"`
	Uptime            string          `json:"uptime,omitempty"`
	CPUPercent        string          `json:"cpu_percent,omitempty"`
	MemoryUsage       string          `json:"memory_usage,omitempty"`
	TokenConfigured   bool            `json:"token_configured"`
	TokenMasked       string          `json:"token_masked,omitempty"`
	Protocol          string          `json:"protocol"`
	EdgeIPVersion     string          `json:"edge_ip_version"`
	ConfigDir         string          `json:"config_dir"`
	DataDir           string          `json:"data_dir"`
	UpdateSource      AppUpdateSource `json:"update_source"`
	UpdateSourceError string          `json:"update_source_error,omitempty"`
}

// CloudflaredSaveRequest updates tunnel token (optional if keeping existing) and transport options.
type CloudflaredSaveRequest struct {
	Token         string `json:"token,omitempty"`
	ClearToken    bool   `json:"clear_token,omitempty"`
	Protocol      string `json:"protocol"`
	EdgeIPVersion string `json:"edge_ip_version"`
}

// CloudflaredDiagRequest runs read-only diagnostics or fetches redacted journal logs.
type CloudflaredDiagRequest struct {
	Action string `json:"action"` // probe | logs
	Lines  int    `json:"lines,omitempty"`
	Filter string `json:"filter,omitempty"`
}

// CloudflaredDiagResult holds bounded diagnostic or redacted log output.
type CloudflaredDiagResult struct {
	Action    string `json:"action"`
	OK        bool   `json:"ok"`
	LatencyMS int64  `json:"latency_ms"`
	Output    string `json:"output"`
	Error     string `json:"error,omitempty"`
}

var cfTokenRe = regexp.MustCompile(`eyJ[A-Za-z0-9_-]{16,}\.?[A-Za-z0-9_.-]*`)

// MaskCloudflaredToken masks a tunnel token for safe UI display.
func MaskCloudflaredToken(tok string) string {
	t := strings.TrimSpace(tok)
	if t == "" {
		return ""
	}
	if len(t) <= 12 {
		return "********"
	}
	return t[:6] + "••••••••" + t[len(t)-4:]
}

// RedactCloudflaredSecrets scrubs tunnel tokens from diagnostic logs.
func RedactCloudflaredSecrets(text, configuredToken string) string {
	out := cfTokenRe.ReplaceAllString(text, "***REDACTED_TOKEN***")
	if tok := strings.TrimSpace(configuredToken); len(tok) >= 8 {
		out = strings.ReplaceAll(out, tok, "***REDACTED_TOKEN***")
	}
	return out
}

func LoadCloudflaredConfig(configDir string) (CloudflaredConfig, string) {
	if strings.TrimSpace(configDir) == "" {
		configDir = DefaultCloudflaredConfigDir
	}
	cfg := CloudflaredConfig{Protocol: "auto", EdgeIPVersion: "auto"}
	if raw, err := os.ReadFile(filepath.Join(configDir, "config.json")); err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	if cfg.Protocol != "quic" && cfg.Protocol != "http2" {
		cfg.Protocol = "auto"
	}
	if cfg.EdgeIPVersion != "4" && cfg.EdgeIPVersion != "6" {
		cfg.EdgeIPVersion = "auto"
	}
	tokBytes, _ := os.ReadFile(filepath.Join(configDir, "token"))
	return cfg, strings.TrimSpace(string(tokBytes))
}

func SaveCloudflaredConfig(configDir string, req CloudflaredSaveRequest) (CloudflaredConfig, string, error) {
	if strings.TrimSpace(configDir) == "" {
		configDir = DefaultCloudflaredConfigDir
	}
	proto := strings.TrimSpace(req.Protocol)
	if proto == "" {
		proto = "auto"
	}
	if proto != "auto" && proto != "quic" && proto != "http2" {
		return CloudflaredConfig{}, "", fmt.Errorf("invalid protocol %q (allowed: auto, quic, http2)", proto)
	}
	ipVer := strings.TrimSpace(req.EdgeIPVersion)
	if ipVer == "" {
		ipVer = "auto"
	}
	if ipVer != "auto" && ipVer != "4" && ipVer != "6" {
		return CloudflaredConfig{}, "", fmt.Errorf("invalid edge_ip_version %q (allowed: auto, 4, 6)", ipVer)
	}
	if err := os.MkdirAll(configDir, 0o750); err != nil {
		return CloudflaredConfig{}, "", err
	}
	tokPath := filepath.Join(configDir, "token")
	if req.ClearToken {
		_ = os.Remove(tokPath)
	} else if tok := strings.TrimSpace(req.Token); tok != "" {
		if strings.ContainsAny(tok, "\r\n\t ") {
			return CloudflaredConfig{}, "", fmt.Errorf("tunnel token must not contain whitespace")
		}
		if err := os.WriteFile(tokPath, []byte(tok+"\n"), 0o600); err != nil {
			return CloudflaredConfig{}, "", err
		}
	}
	cfg := CloudflaredConfig{Protocol: proto, EdgeIPVersion: ipVer}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), append(b, '\n'), 0o640); err != nil {
		return CloudflaredConfig{}, "", err
	}
	// Write environment file consumed by systemd unit override when cloudflared is installed.
	envLines := []string{
		fmt.Sprintf("CLOUDFLARED_PROTOCOL=%s", cfg.Protocol),
		fmt.Sprintf("CLOUDFLARED_EDGE_IP_VERSION=%s", cfg.EdgeIPVersion),
	}
	_ = os.WriteFile(filepath.Join(configDir, "env"), []byte(strings.Join(envLines, "\n")+"\n"), 0o640)
	_, curTok := LoadCloudflaredConfig(configDir)
	return cfg, curTok, nil
}

func probeSystemdUnit(ctx context.Context, unit string) (installed bool, state string, enabled bool) {
	systemctl, err := exec.LookPath("systemctl")
	if err != nil {
		return false, "not-installed", false
	}
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, systemctl, "show", unit, "--property=LoadState,ActiveState,UnitFileState").Output()
	if err != nil {
		return false, "not-installed", false
	}
	var loadState, activeState, unitFileState string
	for _, line := range strings.Split(string(out), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch k {
		case "LoadState":
			loadState = v
		case "ActiveState":
			activeState = v
		case "UnitFileState":
			unitFileState = v
		}
	}
	if loadState == "" || loadState == "not-found" {
		return false, "not-installed", false
	}
	switch activeState {
	case "active":
		state = "running"
	case "failed":
		state = "failed"
	default:
		state = "stopped"
	}
	return true, state, unitFileState == "enabled"
}

func CollectCloudflaredStatus(ctx context.Context, configDir string, sourceStore *UpdateSourceStore) CloudflaredStatusSnapshot {
	if strings.TrimSpace(configDir) == "" {
		configDir = DefaultCloudflaredConfigDir
	}
	if sourceStore == nil {
		sourceStore = NewUpdateSourceStore("")
	}
	cfg, tok := LoadCloudflaredConfig(configDir)
	installed, state, enabled := probeSystemdUnit(ctx, "cloudflared.service")

	snap := CloudflaredStatusSnapshot{
		ServiceInstalled: installed,
		ServiceState:     state,
		Enabled:          enabled,
		TunnelState:      "disconnected",
		TokenConfigured:  tok != "",
		TokenMasked:      MaskCloudflaredToken(tok),
		Protocol:         cfg.Protocol,
		EdgeIPVersion:    cfg.EdgeIPVersion,
		ConfigDir:        configDir,
		DataDir:          DefaultCloudflaredDataDir,
	}

	if src, err := sourceStore.Get("cloudflared"); err != nil {
		snap.UpdateSourceError = err.Error()
	} else {
		snap.UpdateSource = src
	}
	if bin, err := exec.LookPath("cloudflared"); err == nil {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		if out, err := exec.CommandContext(cctx, bin, "--version").CombinedOutput(); err == nil {
			snap.Version = strings.TrimSpace(strings.Split(string(out), "\n")[0])
		}
		cancel()
	}

	if state == "running" {
		snap.TunnelState, snap.TunnelDetail = detectCloudflaredTunnelState(ctx)
		m := CollectSystemdMetrics(ctx, "cloudflared.service")
		snap.Uptime = m.Uptime
		snap.CPUPercent = m.CPUPercent
		snap.MemoryUsage = m.MemoryUsage
	} else if !installed {
		snap.TunnelDetail = "未安装 cloudflared 服务"
	} else {
		snap.TunnelDetail = "服务未启动"
	}
	return snap
}

func detectCloudflaredTunnelState(ctx context.Context) (string, string) {
	jctl, err := exec.LookPath("journalctl")
	if err != nil {
		return "reconnecting", "无法读取系统日志以确认隧道握手状态"
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, jctl, "-u", "cloudflared.service", "-n", "40", "--no-pager").CombinedOutput()
	if err != nil {
		return "reconnecting", "等待隧道连接事件"
	}
	lines := strings.Split(string(out), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.ToLower(lines[i])
		if strings.Contains(l, "registered tunnel connection") {
			return "connected", "已建立 Cloudflare 边缘隧道连接"
		}
		if strings.Contains(l, "unregistered tunnel connection") || strings.Contains(l, "failed to dial") || strings.Contains(l, "retrying connection") {
			return "reconnecting", "隧道连接中断或正在重连，请检查日志与出站策略"
		}
	}
	return "reconnecting", "服务已启动，等待隧道握手完成"
}

func RunCloudflaredDiag(ctx context.Context, configDir string, req CloudflaredDiagRequest) CloudflaredDiagResult {
	start := time.Now()
	_, tok := LoadCloudflaredConfig(configDir)
	switch req.Action {
	case "probe":
		snap := CollectCloudflaredStatus(ctx, configDir, nil)
		ok := snap.ServiceState == "running" && snap.TunnelState == "connected"
		return CloudflaredDiagResult{
			Action:    "probe",
			OK:        ok,
			LatencyMS: time.Since(start).Milliseconds(),
			Output:    fmt.Sprintf("服务状态：%s；隧道状态：%s（%s）", snap.ServiceState, snap.TunnelState, snap.TunnelDetail),
		}
	case "logs":
		lines := req.Lines
		if lines <= 0 || lines > 500 {
			lines = 100
		}
		jctl, err := exec.LookPath("journalctl")
		if err != nil {
			return CloudflaredDiagResult{Action: "logs", OK: false, LatencyMS: time.Since(start).Milliseconds(), Error: "journalctl 不可用"}
		}
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		out, err := exec.CommandContext(cctx, jctl, "-u", "cloudflared.service", "-n", strconv.Itoa(lines), "--no-pager").CombinedOutput()
		text := RedactCloudflaredSecrets(string(out), tok)
		if filter := strings.TrimSpace(req.Filter); filter != "" {
			var kept []string
			lf := strings.ToLower(filter)
			for _, line := range strings.Split(text, "\n") {
				if strings.Contains(strings.ToLower(line), lf) {
					kept = append(kept, line)
				}
			}
			text = strings.Join(kept, "\n")
		}
		if len(text) > 32768 {
			text = text[len(text)-32768:]
		}
		res := CloudflaredDiagResult{
			Action:    "logs",
			OK:        err == nil,
			LatencyMS: time.Since(start).Milliseconds(),
			Output:    strings.TrimSpace(text),
		}
		if err != nil && res.Output == "" {
			res.Error = err.Error()
		}
		return res
	default:
		return CloudflaredDiagResult{Action: req.Action, OK: false, Error: fmt.Sprintf("不支持的诊断动作: %s", req.Action)}
	}
}

package appplatform

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultDDNSConfigDir = "/etc/nexvia/apps/ddns"
	DefaultDDNSDataDir   = "/var/lib/nexvia/apps/ddns"
	DefaultDDNSPort      = 9876
	DefaultDDNSSyncSec   = 300
)

// DDNSConfig stores managed runtime options for native ddns-go (LAN-only web UI).
type DDNSConfig struct {
	ListenPort      int `json:"listen_port"`
	SyncIntervalSec int `json:"sync_interval_sec"`
}

// WANInterfaceAddr summarizes a host network interface's IPv4/IPv6 addresses and CGNAT/private-IP warnings
// so users configuring ddns-go can pick the exact WAN interface without guessing.
type WANInterfaceAddr struct {
	Name        string   `json:"name"`
	IPv4        []string `json:"ipv4"`
	IPv6        []string `json:"ipv6"`
	IsCGNAT     bool     `json:"is_cgnat"`
	IsPrivateV4 bool     `json:"is_private_v4"`
	Note        string   `json:"note,omitempty"`
}

// DDNSStatusSnapshot reports live ddns-go service status, LAN web UI link, WAN IP reference, and update source.
type DDNSStatusSnapshot struct {
	ServiceInstalled bool               `json:"service_installed"`
	ServiceState     string             `json:"service_state"` // running | stopped | failed | not-installed
	Enabled          bool               `json:"enabled"`
	Version          string             `json:"version,omitempty"`
	HTTPProbeOK      bool               `json:"http_probe_ok"`
	HTTPProbeDetail  string             `json:"http_probe_detail,omitempty"`
	Uptime           string             `json:"uptime,omitempty"`
	CPUPercent       string             `json:"cpu_percent,omitempty"`
	MemoryUsage      string             `json:"memory_usage,omitempty"`
	ListenPort       int                `json:"listen_port"`
	SyncIntervalSec  int                `json:"sync_interval_sec"`
	LANBaseURL       string             `json:"lan_base_url"`
	OpenURL          string             `json:"open_url"`
	WANInterfaces    []WANInterfaceAddr `json:"wan_interfaces"`
	ConfigDir        string             `json:"config_dir"`
	DataDir          string             `json:"data_dir"`
	UpdateSource     AppUpdateSource    `json:"update_source"`
}

// DDNSDiagRequest runs HTTP probe or fetches redacted journal logs for ddns-go.
type DDNSDiagRequest struct {
	Action string `json:"action"` // probe | logs
	Lines  int    `json:"lines,omitempty"`
	Filter string `json:"filter,omitempty"`
}

// DDNSDiagResult holds bounded diagnostic or redacted log output.
type DDNSDiagResult struct {
	Action    string `json:"action"`
	OK        bool   `json:"ok"`
	LatencyMS int64  `json:"latency_ms"`
	Output    string `json:"output"`
	Error     string `json:"error,omitempty"`
}

var (
	_, cgnatNet, _ = net.ParseCIDR("100.64.0.0/10")
	ddnsSecretRe   = regexp.MustCompile(`(?i)(secret|token|apikey|api_key|password)\s*[:=]\s*[^\s,"']+`)
)

// ClassifyIPv4Address checks whether an IPv4 address is CGNAT (100.64.0.0/10) or RFC1918 private.
func ClassifyIPv4Address(ip net.IP) (isCGNAT bool, isPrivate bool) {
	v4 := ip.To4()
	if v4 == nil {
		return false, false
	}
	if cgnatNet != nil && cgnatNet.Contains(v4) {
		return true, false
	}
	if v4.IsPrivate() || v4.IsLinkLocalUnicast() || v4.IsLoopback() {
		return false, true
	}
	return false, false
}

// RedactDDNSSecrets masks DNS provider secrets/tokens in ddns-go logs.
func RedactDDNSSecrets(text string) string {
	return ddnsSecretRe.ReplaceAllString(text, "$1=***REDACTED***")
}

func LoadDDNSConfig(configDir string) DDNSConfig {
	if strings.TrimSpace(configDir) == "" {
		configDir = DefaultDDNSConfigDir
	}
	cfg := DDNSConfig{ListenPort: DefaultDDNSPort, SyncIntervalSec: DefaultDDNSSyncSec}
	if raw, err := os.ReadFile(filepath.Join(configDir, "config.json")); err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	if cfg.ListenPort < 1024 || cfg.ListenPort > 65535 {
		cfg.ListenPort = DefaultDDNSPort
	}
	if cfg.SyncIntervalSec < 30 || cfg.SyncIntervalSec > 86400 {
		cfg.SyncIntervalSec = DefaultDDNSSyncSec
	}
	return cfg
}

func SaveDDNSConfig(configDir, lanIP string, cfg DDNSConfig) (DDNSConfig, error) {
	if strings.TrimSpace(configDir) == "" {
		configDir = DefaultDDNSConfigDir
	}
	if cfg.ListenPort < 1024 || cfg.ListenPort > 65535 {
		return DDNSConfig{}, fmt.Errorf("listen_port must be between 1024 and 65535")
	}
	if cfg.SyncIntervalSec < 30 || cfg.SyncIntervalSec > 86400 {
		return DDNSConfig{}, fmt.Errorf("sync_interval_sec must be between 30 and 86400")
	}
	if err := os.MkdirAll(configDir, 0o750); err != nil {
		return DDNSConfig{}, err
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), append(b, '\n'), 0o640); err != nil {
		return DDNSConfig{}, err
	}
	bindIP := strings.TrimSpace(lanIP)
	if bindIP == "" || net.ParseIP(bindIP) == nil {
		bindIP = "127.0.0.1"
	}
	envLines := []string{
		fmt.Sprintf("DDNS_GO_LISTEN=%s:%d", bindIP, cfg.ListenPort),
		fmt.Sprintf("DDNS_GO_INTERVAL=%d", cfg.SyncIntervalSec),
	}
	_ = os.WriteFile(filepath.Join(configDir, "env"), []byte(strings.Join(envLines, "\n")+"\n"), 0o640)
	return cfg, nil
}

// CollectHostInterfaceAddrs returns non-loopback host interfaces with IPv4/IPv6 addresses and CGNAT flags.
func CollectHostInterfaceAddrs() []WANInterfaceAddr {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []WANInterfaceAddr
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		if strings.HasPrefix(iface.Name, "docker") || strings.HasPrefix(iface.Name, "veth") || strings.HasPrefix(iface.Name, "br-") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil || len(addrs) == 0 {
			continue
		}
		entry := WANInterfaceAddr{Name: iface.Name}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil || ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() {
				continue
			}
			if v4 := ipNet.IP.To4(); v4 != nil {
				entry.IPv4 = append(entry.IPv4, v4.String())
				cgnat, priv := ClassifyIPv4Address(v4)
				if cgnat {
					entry.IsCGNAT = true
				}
				if priv {
					entry.IsPrivateV4 = true
				}
			} else {
				entry.IPv6 = append(entry.IPv6, ipNet.IP.String())
			}
		}
		if len(entry.IPv4) == 0 && len(entry.IPv6) == 0 {
			continue
		}
		switch {
		case entry.IsCGNAT:
			entry.Note = "检测到运营商 CGNAT 地址 (100.64.0.0/10)，IPv4 公网直连受限，建议优先使用 IPv6 或 cloudflared"
		case entry.IsPrivateV4 && len(entry.IPv6) == 0:
			entry.Note = "当前为私网 IPv4 地址，请确认是否为内网口或光猫桥接前地址"
		default:
			entry.Note = "可用于 ddns-go 网卡取 IP"
		}
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func probeLocalHTTP(ctx context.Context, targetURL string) (bool, string) {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return false, err.Error()
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err.Error()
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 500, fmt.Sprintf("HTTP %d", resp.StatusCode)
}

func CollectDDNSStatus(ctx context.Context, configDir, lanIP string, sourceStore *UpdateSourceStore) DDNSStatusSnapshot {
	if strings.TrimSpace(configDir) == "" {
		configDir = DefaultDDNSConfigDir
	}
	if sourceStore == nil {
		sourceStore = NewUpdateSourceStore("")
	}
	cfg := LoadDDNSConfig(configDir)
	ip := strings.TrimSpace(lanIP)
	if ip == "" || net.ParseIP(ip) == nil {
		ip = "10.10.10.1"
	}
	installed, state, enabled := probeSystemdUnit(ctx, "ddns-go.service")
	baseURL := fmt.Sprintf("http://%s:%d", ip, cfg.ListenPort)

	snap := DDNSStatusSnapshot{
		ServiceInstalled: installed,
		ServiceState:     state,
		Enabled:          enabled,
		ListenPort:       cfg.ListenPort,
		SyncIntervalSec:  cfg.SyncIntervalSec,
		LANBaseURL:       baseURL,
		OpenURL:          baseURL + "/",
		WANInterfaces:    CollectHostInterfaceAddrs(),
		ConfigDir:        configDir,
		DataDir:          DefaultDDNSDataDir,
		UpdateSource:     sourceStore.Get("ddns"),
	}

	if bin, err := exec.LookPath("ddns-go"); err == nil {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		if out, err := exec.CommandContext(cctx, bin, "-v").CombinedOutput(); err == nil {
			snap.Version = strings.TrimSpace(strings.Split(string(out), "\n")[0])
		}
		cancel()
	}

	if state == "running" {
		snap.HTTPProbeOK, snap.HTTPProbeDetail = probeLocalHTTP(ctx, snap.OpenURL)
		m := CollectSystemdMetrics(ctx, "ddns-go.service")
		snap.Uptime = m.Uptime
		snap.CPUPercent = m.CPUPercent
		snap.MemoryUsage = m.MemoryUsage
	}
	return snap
}

func RunDDNSDiag(ctx context.Context, configDir, lanIP string, req DDNSDiagRequest) DDNSDiagResult {
	start := time.Now()
	cfg := LoadDDNSConfig(configDir)
	ip := strings.TrimSpace(lanIP)
	if ip == "" || net.ParseIP(ip) == nil {
		ip = "10.10.10.1"
	}
	switch req.Action {
	case "probe":
		target := fmt.Sprintf("http://%s:%d/", ip, cfg.ListenPort)
		ok, detail := probeLocalHTTP(ctx, target)
		return DDNSDiagResult{
			Action:    "probe",
			OK:        ok,
			LatencyMS: time.Since(start).Milliseconds(),
			Output:    fmt.Sprintf("目标 %s：%s", target, detail),
		}
	case "logs":
		lines := req.Lines
		if lines <= 0 || lines > 500 {
			lines = 100
		}
		jctl, err := exec.LookPath("journalctl")
		if err != nil {
			return DDNSDiagResult{Action: "logs", OK: false, LatencyMS: time.Since(start).Milliseconds(), Error: "journalctl 不可用"}
		}
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		out, err := exec.CommandContext(cctx, jctl, "-u", "ddns-go.service", "-n", strconv.Itoa(lines), "--no-pager").CombinedOutput()
		text := RedactDDNSSecrets(string(out))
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
		res := DDNSDiagResult{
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
		return DDNSDiagResult{Action: req.Action, OK: false, Error: fmt.Sprintf("不支持的诊断动作: %s", req.Action)}
	}
}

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
	DefaultDDNSConfigDir  = "/etc/nexvia/apps/ddns"
	DefaultDDNSComposeDir = "/etc/nexvia/apps/ddns/compose"
	DefaultDDNSDataDir    = "/var/lib/nexvia/apps/ddns"
	DefaultDDNSPort       = 9876
	DefaultDDNSSyncSec    = 300
)

// RenderDDNSTemplate renders the official jeessy/ddns-go:latest Docker Compose YAML using the
// router's management LAN IP (strictly LAN-only + loopback, never 0.0.0.0 WAN exposure).
func RenderDDNSTemplate(lanIP string) string {
	ip := strings.TrimSpace(lanIP)
	if ip == "" || net.ParseIP(ip) == nil {
		ip = "10.10.10.1"
	}
	return fmt.Sprintf(`services:
  ddns-go:
    image: jeessy/ddns-go:latest
    container_name: ddns-go
    restart: unless-stopped
    command: ["-l", "0.0.0.0:9876", "-f", "300"]
    ports:
      # 仅绑定本机回环与路由器内网管理 IP（严禁 0.0.0.0 暴露到 WAN）
      - "127.0.0.1:9876:9876/tcp"
      - "%s:9876:9876/tcp"
    environment:
      - TZ=Asia/Shanghai
    volumes:
      - /var/lib/nexvia/apps/ddns:/root
`, ip)
}

// DDNSConfig stores managed runtime options for ddns-go (retained for API compatibility).
type DDNSConfig struct {
	ListenPort      int `json:"listen_port"`
	SyncIntervalSec int `json:"sync_interval_sec"`
}

// WANInterfaceAddr summarizes a host network interface's IPv4/IPv6 addresses and CGNAT/private-IP warnings.
type WANInterfaceAddr struct {
	Name        string   `json:"name"`
	IPv4        []string `json:"ipv4"`
	IPv6        []string `json:"ipv6"`
	IsCGNAT     bool     `json:"is_cgnat"`
	IsPrivateV4 bool     `json:"is_private_v4"`
	Note        string   `json:"note,omitempty"`
}

// DDNSStatusSnapshot reports live ddns-go Docker container status, digest, metrics, LAN URL, and Compose YAML.
type DDNSStatusSnapshot struct {
	DockerInstalled bool               `json:"docker_installed"`
	ContainerFound  bool               `json:"container_found"`
	ContainerName   string             `json:"container_name,omitempty"`
	ContainerState  string             `json:"container_state"` // running | exited | not-installed
	ImageRef        string             `json:"image_ref,omitempty"`
	ImageDigest     string             `json:"image_digest,omitempty"`
	HTTPProbeOK     bool               `json:"http_probe_ok"`
	HTTPProbeDetail string             `json:"http_probe_detail,omitempty"`
	Uptime          string             `json:"uptime,omitempty"`
	CPUPercent      string             `json:"cpu_percent,omitempty"`
	MemoryUsage     string             `json:"memory_usage,omitempty"`
	Endpoints       []string           `json:"endpoints"`
	ListenPort      int                `json:"listen_port"`
	SyncIntervalSec int                `json:"sync_interval_sec"`
	LANBaseURL      string             `json:"lan_base_url"`
	OpenURL         string             `json:"open_url"`
	WANInterfaces   []WANInterfaceAddr `json:"wan_interfaces"`
	DataDir         string             `json:"data_dir"`
	ComposeYAML     string             `json:"compose_yaml"`
	ComposeFromDisk bool               `json:"compose_from_disk"`
}

// DDNSDiagRequest runs HTTP probe or fetches redacted container logs for ddns-go.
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
			entry.Note = "检测到运营商 CGNAT 地址 (100.64.0.0/10)，建议优先使用 IPv6 或 cloudflared"
		case entry.IsPrivateV4 && len(entry.IPv6) == 0:
			entry.Note = "私网 IPv4 地址（容器模式下请在 ddns-go 中选择「通过接口获取」公网 IP）"
		default:
			entry.Note = "具备公网地址"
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
	resp, err := (&http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		return false, err.Error()
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 500, fmt.Sprintf("HTTP %d", resp.StatusCode)
}

func findDDNSContainer(ctx context.Context) (string, bool) {
	return findManagedContainer(ctx, "ddns", "ddns-go")
}

func CollectDDNSStatus(ctx context.Context, dataDir, composeDir, lanIP string) DDNSStatusSnapshot {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultDDNSDataDir
	}
	if strings.TrimSpace(composeDir) == "" {
		composeDir = DefaultDDNSComposeDir
	}
	ip := strings.TrimSpace(lanIP)
	if ip == "" || net.ParseIP(ip) == nil {
		ip = "10.10.10.1"
	}
	baseURL := fmt.Sprintf("http://%s:%d", ip, DefaultDDNSPort)
	snap := DDNSStatusSnapshot{
		ContainerState:  "not-installed",
		Endpoints:       []string{fmt.Sprintf("127.0.0.1:%d", DefaultDDNSPort), fmt.Sprintf("%s:%d", ip, DefaultDDNSPort)},
		ListenPort:      DefaultDDNSPort,
		SyncIntervalSec: DefaultDDNSSyncSec,
		LANBaseURL:      baseURL,
		OpenURL:         baseURL + "/",
		WANInterfaces:   CollectHostInterfaceAddrs(),
		DataDir:         dataDir,
		ComposeYAML:     RenderDDNSTemplate(ip),
	}
	for _, cand := range []string{
		filepath.Join(composeDir, "docker-compose.yml"),
		filepath.Join(composeDir, ".resolved.yml"),
	} {
		if raw, err := os.ReadFile(cand); err == nil && strings.TrimSpace(string(raw)) != "" {
			snap.ComposeYAML = string(raw)
			snap.ComposeFromDisk = true
			break
		}
	}

	dockerBin, err := exec.LookPath("docker")
	if err != nil {
		return snap
	}
	snap.DockerInstalled = true
	cname, found := findDDNSContainer(ctx)
	if !found {
		return snap
	}
	snap.ContainerFound = true
	snap.ContainerName = cname

	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, dockerBin, "inspect", cname).Output()
	if err == nil {
		var arr []struct {
			Name  string `json:"Name"`
			Image string `json:"Image"`
			State struct {
				Status  string `json:"Status"`
				Running bool   `json:"Running"`
			} `json:"State"`
			Config struct {
				Image string `json:"Image"`
			} `json:"Config"`
			NetworkSettings struct {
				Ports map[string][]struct {
					HostIP   string `json:"HostIp"`
					HostPort string `json:"HostPort"`
				} `json:"Ports"`
			} `json:"NetworkSettings"`
		}
		if json.Unmarshal(out, &arr) == nil && len(arr) > 0 {
			c := arr[0]
			if c.Name != "" {
				snap.ContainerName = strings.TrimPrefix(c.Name, "/")
			}
			snap.ContainerState = c.State.Status
			if c.State.Running {
				snap.ContainerState = "running"
			}
			snap.ImageRef = c.Config.Image
			snap.ImageDigest = c.Image
			if c.State.Running {
				m := CollectContainerMetrics(ctx, cname)
				snap.Uptime = m.Uptime
				snap.CPUPercent = m.CPUPercent
				snap.MemoryUsage = m.MemoryUsage
				if endpoint, err := managedDiagnosticEndpoint(ctx, "ddns", cname, "tcp", "127.0.0.1:"+strconv.Itoa(DefaultDDNSPort)); err == nil {
					snap.HTTPProbeOK, snap.HTTPProbeDetail = probeLocalHTTP(ctx, "http://"+endpoint+"/")
				} else {
					snap.HTTPProbeDetail = err.Error()
				}
			}
		}
	}
	return snap
}

func RunDDNSDiag(ctx context.Context, lanIP string, req DDNSDiagRequest) DDNSDiagResult {
	start := time.Now()
	ip := strings.TrimSpace(lanIP)
	if ip == "" || net.ParseIP(ip) == nil {
		ip = "10.10.10.1"
	}
	switch req.Action {
	case "probe":
		container, found := findDDNSContainer(ctx)
		if !found {
			return DDNSDiagResult{Action: "probe", Error: "未检测到受管 DDNS 容器"}
		}
		endpoint, err := managedDiagnosticEndpoint(ctx, "ddns", container, "tcp", net.JoinHostPort(ip, strconv.Itoa(DefaultDDNSPort)))
		if err != nil {
			endpoint, err = managedDiagnosticEndpoint(ctx, "ddns", container, "tcp", "127.0.0.1:"+strconv.Itoa(DefaultDDNSPort))
		}
		if err != nil {
			return DDNSDiagResult{Action: "probe", Error: err.Error()}
		}
		target := "http://" + endpoint + "/"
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
		dockerBin, err := exec.LookPath("docker")
		if err != nil {
			return DDNSDiagResult{Action: "logs", OK: false, LatencyMS: time.Since(start).Milliseconds(), Error: "未检测到 Docker 运行环境"}
		}
		cname, found := findDDNSContainer(ctx)
		if !found {
			return DDNSDiagResult{Action: "logs", OK: false, LatencyMS: time.Since(start).Milliseconds(), Error: "未检测到 ddns-go 容器"}
		}
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		out, err := exec.CommandContext(cctx, dockerBin, "logs", "--tail", strconv.Itoa(lines), cname).CombinedOutput()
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

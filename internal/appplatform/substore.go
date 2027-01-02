package appplatform

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultSubStoreDataDir    = "/var/lib/nexvia/apps/substore/data"
	DefaultSubStoreComposeDir = "/etc/nexvia/apps/substore/compose"
)

// GenerateSubStoreBackendPath generates a cryptographically random 64-char hex secret path prefixed with '/'.
func GenerateSubStoreBackendPath() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("/substore-%d", time.Now().UnixNano())
	}
	return "/" + hex.EncodeToString(buf)
}

// RenderSubStoreTemplate renders the official xream/sub-store:http-meta Compose YAML using the router's
// actual management LAN IP. Defaults to /api for seamless zero-friction LAN access (built-in frontend
// connects to backend automatically without manual URL assembly).
func RenderSubStoreTemplate(lanIP, backendPath string) string {
	ip := strings.TrimSpace(lanIP)
	if ip == "" || net.ParseIP(ip) == nil {
		ip = "10.10.10.1"
	}
	path := strings.TrimSpace(backendPath)
	if path == "" || !strings.HasPrefix(path, "/") {
		path = "/api"
	}
	return fmt.Sprintf(`services:
  sub-store:
    image: xream/sub-store:http-meta
    container_name: sub-store
    restart: unless-stopped
    ports:
      # 仅绑定本机回环与路由器内网管理 IP（严禁 0.0.0.0 暴露到 WAN）
      - "127.0.0.1:3001:3001/tcp"
      - "%s:3001:3001/tcp"
    environment:
      - TZ=Asia/Shanghai
      - SUB_STORE_FRONTEND_HOST=0.0.0.0
      - SUB_STORE_FRONTEND_PORT=3001
      - SUB_STORE_BACKEND_API_HOST=127.0.0.1
      - SUB_STORE_BACKEND_API_PORT=3001
      - SUB_STORE_BACKEND_MERGE=true
      # 内网使用默认 /api 即可自动直连后端；若穿透到公网建议改为自定义长路径并配合 Access 验证
      - SUB_STORE_FRONTEND_BACKEND_PATH=%s
      - SUB_STORE_BACKEND_SYNC_CRON=55 23 * * *
      # http-meta 仅在容器内部回环运行，不占用宿主机端口
      - HOST=127.0.0.1
      - PORT=9876
      # 仅使用外置独立前端域名时按需取消注释：
      # - SUB_STORE_CORS_ALLOWED_ORIGINS=https://your-frontend.example.com
    volumes:
      - /var/lib/nexvia/apps/substore/data:/opt/app/data
`, ip, path)
}

var subStorePathLineRe = regexp.MustCompile(`SUB_STORE_FRONTEND_BACKEND_PATH\s*[:=]\s*["']?([^\s"']+)["']?`)

// ExtractSubStoreBackendPath parses SUB_STORE_FRONTEND_BACKEND_PATH from Compose YAML if present.
func ExtractSubStoreBackendPath(composeYAML string) string {
	m := subStorePathLineRe.FindStringSubmatch(composeYAML)
	if len(m) >= 2 && strings.HasPrefix(m[1], "/") {
		return m[1]
	}
	return ""
}

// RedactSubStoreSecret masks the configured backend secret path in log/diagnostic outputs.
func RedactSubStoreSecret(text, secretPath string) string {
	p := strings.TrimSpace(secretPath)
	if p == "" || p == "/" || p == "/api" {
		return text
	}
	return strings.ReplaceAll(text, p, "/***REDACTED_PATH***")
}

// SubStoreStatusSnapshot reports live Sub-Store container, digest, LAN entry URL, and Compose YAML.
type SubStoreStatusSnapshot struct {
	DockerInstalled bool     `json:"docker_installed"`
	ContainerFound  bool     `json:"container_found"`
	ContainerName   string   `json:"container_name,omitempty"`
	ContainerState  string   `json:"container_state"`
	ImageRef        string   `json:"image_ref,omitempty"`
	ImageDigest     string   `json:"image_digest,omitempty"`
	HTTPProbeOK     bool     `json:"http_probe_ok"`
	HTTPProbeDetail string   `json:"http_probe_detail,omitempty"`
	Uptime          string   `json:"uptime,omitempty"`
	CPUPercent      string   `json:"cpu_percent,omitempty"`
	MemoryUsage     string   `json:"memory_usage,omitempty"`
	Endpoints       []string `json:"endpoints"`
	LANBaseURL      string   `json:"lan_base_url"`
	OpenURL         string   `json:"open_url"`
	BackendPathSet  bool     `json:"backend_path_set"`
	DataDir         string   `json:"data_dir"`
	ComposeYAML     string   `json:"compose_yaml"`
	ComposeFromDisk bool     `json:"compose_from_disk"`
}

func findSubStoreContainer(ctx context.Context) (string, bool) {
	return findManagedContainer(ctx, "substore", "sub-store")
}

// ReadSubStoreStatus inspects real Sub-Store container, image digest, bound ports, and Compose YAML.
func ReadSubStoreStatus(ctx context.Context, dataDir, composeDir, lanIP string) SubStoreStatusSnapshot {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultSubStoreDataDir
	}
	if strings.TrimSpace(composeDir) == "" {
		composeDir = DefaultSubStoreComposeDir
	}
	ip := strings.TrimSpace(lanIP)
	if ip == "" {
		ip = "10.10.10.1"
	}
	snap := SubStoreStatusSnapshot{
		ContainerState: "not-installed",
		Endpoints:      []string{"127.0.0.1:3001", net.JoinHostPort(ip, "3001")},
		LANBaseURL:     fmt.Sprintf("http://%s:3001", ip),
		OpenURL:        fmt.Sprintf("http://%s:3001", ip),
		DataDir:        dataDir,
		ComposeYAML:    RenderSubStoreTemplate(ip, "/api"),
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

	secretPath := ExtractSubStoreBackendPath(snap.ComposeYAML)
	if secretPath != "" {
		snap.BackendPathSet = true
	}

	dockerBin, err := exec.LookPath("docker")
	if err != nil {
		return snap
	}
	snap.DockerInstalled = true
	cname, found := findSubStoreContainer(ctx)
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
				Image string   `json:"Image"`
				Env   []string `json:"Env"`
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
			snap.ImageRef = c.Config.Image
			snap.ImageDigest = c.Image
			for _, kv := range c.Config.Env {
				if strings.HasPrefix(kv, "SUB_STORE_FRONTEND_BACKEND_PATH=") {
					v := strings.TrimPrefix(kv, "SUB_STORE_FRONTEND_BACKEND_PATH=")
					if strings.HasPrefix(v, "/") {
						secretPath = v
						snap.BackendPathSet = true
					}
				}
			}
			seen := map[string]bool{}
			eps := []string{}
			lanHostPort := ""
			for _, bindings := range c.NetworkSettings.Ports {
				for _, b := range bindings {
					if b.HostPort == "" {
						continue
					}
					h := b.HostIP
					if h == "" || h == "0.0.0.0" {
						h = "127.0.0.1"
					}
					ep := net.JoinHostPort(h, b.HostPort)
					if !seen[ep] {
						seen[ep] = true
						eps = append(eps, ep)
					}
					if h != "127.0.0.1" && h != "::1" && lanHostPort == "" {
						lanHostPort = ep
					}
				}
			}
			if len(eps) > 0 {
				snap.Endpoints = eps
				if lanHostPort != "" {
					snap.LANBaseURL = "http://" + lanHostPort
					snap.OpenURL = snap.LANBaseURL
				}
				if c.State.Running {
					m := CollectContainerMetrics(ctx, cname)
					snap.Uptime = m.Uptime
					snap.CPUPercent = m.CPUPercent
					snap.MemoryUsage = m.MemoryUsage
					ok, detail := probeSubStoreHTTP(ctx, "http://"+eps[0]+"/")
					snap.HTTPProbeOK = ok
					snap.HTTPProbeDetail = detail
				}
			}
		}
	}
	return snap
}

func probeSubStoreHTTP(ctx context.Context, url string) (bool, string) {
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err.Error()
	}
	resp, err := (&http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		return false, "端口暂不可达：" + err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return true, fmt.Sprintf("HTTP %d 正常响应 (%s)", resp.StatusCode, url)
	}
	return false, fmt.Sprintf("HTTP %d 异常响应 (%s)", resp.StatusCode, url)
}

// SubStoreDiagRequest models a read-only Sub-Store probe or redacted log fetch.
type SubStoreDiagRequest struct {
	Action   string `json:"action"` // probe | logs
	Endpoint string `json:"endpoint,omitempty"`
	Lines    int    `json:"lines,omitempty"`
	Filter   string `json:"filter,omitempty"`
}

// SubStoreDiagResult returns read-only Sub-Store diagnostic output.
type SubStoreDiagResult struct {
	Action    string `json:"action"`
	OK        bool   `json:"ok"`
	Output    string `json:"output"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

// RunSubStoreDiag runs read-only connectivity probe or secret-redacted container log retrieval.
func RunSubStoreDiag(ctx context.Context, req SubStoreDiagRequest, composeDir string) (SubStoreDiagResult, error) {
	start := time.Now()
	action := strings.TrimSpace(strings.ToLower(req.Action))
	secretPath := ""
	if strings.TrimSpace(composeDir) == "" {
		composeDir = DefaultSubStoreComposeDir
	}
	if raw, err := os.ReadFile(filepath.Join(composeDir, "docker-compose.yml")); err == nil {
		secretPath = ExtractSubStoreBackendPath(string(raw))
	}

	switch action {
	case "probe":
		ep := strings.TrimSpace(req.Endpoint)
		if ep == "" {
			ep = "127.0.0.1:3001"
		}
		container, found := findSubStoreContainer(ctx)
		if !found {
			return SubStoreDiagResult{}, fmt.Errorf("managed Sub-Store container unavailable")
		}
		target, err := managedDiagnosticEndpoint(ctx, "substore", container, "tcp", ep)
		if err != nil {
			return SubStoreDiagResult{}, err
		}
		ok, detail := probeSubStoreHTTP(ctx, "http://"+target+"/")
		return SubStoreDiagResult{
			Action:    action,
			OK:        ok,
			Output:    detail,
			LatencyMS: time.Since(start).Milliseconds(),
		}, nil

	case "logs":
		dockerBin, err := exec.LookPath("docker")
		if err != nil {
			return SubStoreDiagResult{Action: action, OK: false, Error: "Docker 未安装"}, nil
		}
		cname, found := findSubStoreContainer(ctx)
		if !found {
			return SubStoreDiagResult{Action: action, OK: false, Error: "未检测到 Sub-Store 容器"}, nil
		}
		lines := req.Lines
		if lines <= 0 {
			lines = 100
		}
		if lines > 500 {
			lines = 500
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		out, err := exec.CommandContext(cctx, dockerBin, "logs", "--tail", strconv.Itoa(lines), cname).CombinedOutput()
		text := RedactSubStoreSecret(strings.TrimSpace(string(out)), secretPath)
		if runtimePath := readManagedSubStoreBackendPath(ctx, cname); runtimePath != "" {
			text = RedactSubStoreSecret(text, runtimePath)
		}
		if flt := strings.TrimSpace(strings.ToLower(req.Filter)); flt != "" && text != "" {
			var matched []string
			for _, line := range strings.Split(text, "\n") {
				if strings.Contains(strings.ToLower(line), flt) {
					matched = append(matched, line)
				}
			}
			text = strings.Join(matched, "\n")
		}
		res := SubStoreDiagResult{
			Action:    action,
			OK:        err == nil,
			Output:    text,
			LatencyMS: time.Since(start).Milliseconds(),
		}
		if err != nil {
			res.Error = err.Error()
		}
		return res, nil

	default:
		return SubStoreDiagResult{}, fmt.Errorf("unsupported substore diagnostic action %q", req.Action)
	}
}

func readManagedSubStoreBackendPath(ctx context.Context, container string) string {
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "docker", "container", "inspect", "--format", "{{json .Config.Env}}", container).Output()
	if err != nil {
		return ""
	}
	var env []string
	if json.Unmarshal(out, &env) != nil {
		return ""
	}
	for _, entry := range env {
		if strings.HasPrefix(entry, "SUB_STORE_FRONTEND_BACKEND_PATH=") {
			return strings.TrimPrefix(entry, "SUB_STORE_FRONTEND_BACKEND_PATH=")
		}
	}
	return ""
}

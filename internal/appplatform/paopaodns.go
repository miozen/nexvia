package appplatform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
	"golang.org/x/sys/unix"
)

const (
	DefaultPaoPaoDataDir    = "/var/lib/nexvia/apps/paopaodns/data"
	DefaultPaoPaoComposeDir = "/etc/nexvia/apps/paopaodns/compose"
	maxPaoPaoRuleBytes      = 512 * 1024
)

// PaoPaoRuleFileMeta describes an official PaoPaoDNS /data customization file.
type PaoPaoRuleFileMeta struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
	SyntaxHint  string `json:"syntax_hint"`
	Exists      bool   `json:"exists"`
	SizeBytes   int64  `json:"size_bytes"`
	ModifiedAt  string `json:"modified_at,omitempty"`
	Content     string `json:"content"`
	Error       string `json:"error,omitempty"`
}

var paopaoRuleWhitelist = []PaoPaoRuleFileMeta{
	{
		Name:        "force_recurse_list.txt",
		Label:       "强制本地递归名单",
		Description: "命中域名强制走本地递归解析（不受 CNFALL 影响），适合修正被误判的国内域名。",
		SyntaxHint:  "每行一条：domain:example.com | full:a.example.com | keyword:test | regexp:^.+\\.cn$",
	},
	{
		Name:        "force_dnscrypt_list.txt",
		Label:       "强制加密查询名单",
		Description: "命中域名强制走 dnscrypt 加密查询（或经 SOCKS5 代理），防止污染。",
		SyntaxHint:  "每行一条：domain:example.com | full:a.example.com | keyword:test | regexp:^.+\\.org$",
	},
	{
		Name:        "force_forward_list.txt",
		Label:       "强制转发名单",
		Description: "仅在配置 CUSTOM_FORWARD 时生效，命中域名强制转发至自定义上游 DNS。",
		SyntaxHint:  "每行一条：domain:example.com | full:a.example.com | keyword:test | regexp:^.+\\.lan$",
	},
	{
		Name:        "force_ttl_rules.txt",
		Label:       "自定义 TTL 规则",
		Description: "为指定域名覆盖最小/最大缓存 TTL 策略。",
		SyntaxHint:  "按官方文档每行一条 TTL 规则，注释以 # 开头。",
	},
	{
		Name:        "custom_mod.yaml",
		Label:       "高级自定义模块 (custom_mod.yaml)",
		Description: "官方高级扩展模块（如自定义域 zones、IP 优选替换 swaps 等）。",
		SyntaxHint:  "标准 YAML 格式；修改异常可点击「恢复默认」由容器重启重建。",
	},
}

func isAllowedPaoPaoRuleFile(name string) (PaoPaoRuleFileMeta, bool) {
	clean := strings.TrimSpace(name)
	if clean == "" || strings.ContainsAny(clean, `/\`) || strings.Contains(clean, "..") {
		return PaoPaoRuleFileMeta{}, false
	}
	for _, meta := range paopaoRuleWhitelist {
		if meta.Name == clean {
			return meta, true
		}
	}
	return PaoPaoRuleFileMeta{}, false
}

// Open only regular files within the managed data directory. The container can
// write this directory, so symlinks and FIFOs must never be followed by root.
func readPaoPaoRuleFile(dataDir, name string) ([]byte, os.FileInfo, error) {
	dirInfo, err := os.Lstat(dataDir)
	if err != nil {
		return nil, nil, err
	}
	if !dirInfo.IsDir() {
		return nil, nil, fmt.Errorf("PaoPaoDNS data directory is not a real directory")
	}
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	f, err := root.OpenFile(name, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxPaoPaoRuleBytes {
		return nil, nil, fmt.Errorf("PaoPaoDNS rule must be a bounded regular file")
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxPaoPaoRuleBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(raw) > maxPaoPaoRuleBytes {
		return nil, nil, fmt.Errorf("rule file exceeds limit")
	}
	return raw, info, nil
}

// ListPaoPaoRuleFiles reads the whitelisted official /data rule files.
func ListPaoPaoRuleFiles(dataDir string) []PaoPaoRuleFileMeta {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultPaoPaoDataDir
	}
	out := make([]PaoPaoRuleFileMeta, 0, len(paopaoRuleWhitelist))
	for _, meta := range paopaoRuleWhitelist {
		item := meta
		raw, info, err := readPaoPaoRuleFile(dataDir, meta.Name)
		if err == nil {
			item.Exists = true
			item.SizeBytes = info.Size()
			item.ModifiedAt = info.ModTime().UTC().Format(time.RFC3339)
			item.Content = string(raw)
		} else if !os.IsNotExist(err) {
			item.Error = "规则文件无法安全读取"
		}
		out = append(out, item)
	}
	return out
}

// SavePaoPaoRuleFile validates and atomically writes a whitelisted /data rule file using LF line endings.
func SavePaoPaoRuleFile(dataDir, name, content string) (PaoPaoRuleFileMeta, error) {
	meta, ok := isAllowedPaoPaoRuleFile(name)
	if !ok {
		return PaoPaoRuleFileMeta{}, fmt.Errorf("rule file %q is not in PaoPaoDNS whitelist", name)
	}
	if strings.ContainsRune(content, '\x00') {
		return PaoPaoRuleFileMeta{}, errors.New("rule file content contains NUL byte")
	}
	// Normalize CRLF/CR to LF (avoid Windows notepad CRLF issues warned by PaoPaoDNS official docs).
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	if len(normalized) > maxPaoPaoRuleBytes {
		return PaoPaoRuleFileMeta{}, fmt.Errorf("rule file exceeds %d bytes limit", maxPaoPaoRuleBytes)
	}
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultPaoPaoDataDir
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return PaoPaoRuleFileMeta{}, err
	}
	target := filepath.Join(dataDir, meta.Name)
	if old, _, err := readPaoPaoRuleFile(dataDir, meta.Name); err == nil {
		if err := store.AtomicWriteFile(target+".bak", old, 0o600); err != nil {
			return PaoPaoRuleFileMeta{}, err
		}
	} else if !os.IsNotExist(err) {
		return PaoPaoRuleFileMeta{}, fmt.Errorf("cannot safely back up rule file: %w", err)
	}
	if err := store.AtomicWriteFile(target, []byte(normalized), 0o644); err != nil {
		return PaoPaoRuleFileMeta{}, err
	}
	fi, _ := os.Stat(target)
	meta.Exists = true
	meta.Content = normalized
	if fi != nil {
		meta.SizeBytes = fi.Size()
		meta.ModifiedAt = fi.ModTime().UTC().Format(time.RFC3339)
	}
	return meta, nil
}

// ResetPaoPaoRuleFile backs up and removes a whitelisted /data rule file so PaoPaoDNS recreates defaults on restart.
func ResetPaoPaoRuleFile(dataDir, name string) (PaoPaoRuleFileMeta, error) {
	meta, ok := isAllowedPaoPaoRuleFile(name)
	if !ok {
		return PaoPaoRuleFileMeta{}, fmt.Errorf("rule file %q is not in PaoPaoDNS whitelist", name)
	}
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultPaoPaoDataDir
	}
	target := filepath.Join(dataDir, meta.Name)
	if old, _, err := readPaoPaoRuleFile(dataDir, meta.Name); err == nil {
		if err := store.AtomicWriteFile(target+".bak", old, 0o600); err != nil {
			return PaoPaoRuleFileMeta{}, err
		}
	} else if !os.IsNotExist(err) {
		return PaoPaoRuleFileMeta{}, fmt.Errorf("cannot safely back up rule file: %w", err)
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return PaoPaoRuleFileMeta{}, err
	}
	meta.Exists = false
	meta.SizeBytes = 0
	meta.Content = ""
	return meta, nil
}

// PaoPaoStatusSnapshot reports live host container, image digest, bound endpoints, and Compose YAML.
type PaoPaoStatusSnapshot struct {
	DockerInstalled bool     `json:"docker_installed"`
	ContainerFound  bool     `json:"container_found"`
	ContainerName   string   `json:"container_name,omitempty"`
	ContainerState  string   `json:"container_state"`
	ImageRef        string   `json:"image_ref,omitempty"`
	ImageDigest     string   `json:"image_digest,omitempty"`
	DNSProbeOK      bool     `json:"dns_probe_ok"`
	DNSProbeDetail  string   `json:"dns_probe_detail,omitempty"`
	Uptime          string   `json:"uptime,omitempty"`
	CPUPercent      string   `json:"cpu_percent,omitempty"`
	MemoryUsage     string   `json:"memory_usage,omitempty"`
	Endpoints       []string `json:"endpoints"`
	SingBoxSnippet  string   `json:"singbox_snippet,omitempty"`
	DataDir         string   `json:"data_dir"`
	ComposeYAML     string   `json:"compose_yaml"`
	ComposeFromDisk bool     `json:"compose_from_disk"`
}

func findPaoPaoContainer(ctx context.Context) (string, bool) {
	return findManagedContainer(ctx, "paopaodns", "paopaodns")
}

// ReadPaoPaoStatus inspects real PaoPaoDNS container, image digest, bound endpoints, and live DNS health.
func ReadPaoPaoStatus(ctx context.Context, dataDir, composeDir, lanIP string) PaoPaoStatusSnapshot {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultPaoPaoDataDir
	}
	if strings.TrimSpace(composeDir) == "" {
		composeDir = DefaultPaoPaoComposeDir
	}
	snap := PaoPaoStatusSnapshot{
		ContainerState: "not-installed",
		Endpoints:      []string{"127.0.0.1:5353"},
		DataDir:        dataDir,
	}
	if tpl, ok := BuiltinComposeTemplates()["paopaodns"]; ok {
		snap.ComposeYAML = tpl.ComposeYAML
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
	cname, found := findPaoPaoContainer(ctx)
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
			snap.ImageRef = c.Config.Image
			snap.ImageDigest = c.Image
			seenEP := map[string]bool{}
			eps := []string{}
			for _, bindings := range c.NetworkSettings.Ports {
				for _, b := range bindings {
					if b.HostPort == "" {
						continue
					}
					ip := b.HostIP
					if ip == "" || ip == "0.0.0.0" {
						ip = "127.0.0.1"
					}
					ep := net.JoinHostPort(ip, b.HostPort)
					if !seenEP[ep] {
						seenEP[ep] = true
						eps = append(eps, ep)
					}
				}
			}
			if len(eps) > 0 {
				snap.Endpoints = eps
			}
			if c.State.Running {
				m := CollectContainerMetrics(ctx, cname)
				snap.Uptime = m.Uptime
				snap.CPUPercent = m.CPUPercent
				snap.MemoryUsage = m.MemoryUsage
			}
			if c.State.Running && len(snap.Endpoints) > 0 {
				ok, detail := probeDNSEndpoint(ctx, snap.Endpoints[0])
				snap.DNSProbeOK = ok
				snap.DNSProbeDetail = detail
			}
		}
	}

	singServer := lanIP
	if singServer == "" {
		singServer = "127.0.0.1"
	}
	portNum := 5353
	if len(snap.Endpoints) > 0 {
		if h, p, err := net.SplitHostPort(snap.Endpoints[0]); err == nil {
			if pn, perr := strconv.Atoi(p); perr == nil && pn > 0 {
				portNum = pn
			}
			if h != "127.0.0.1" && h != "::1" {
				singServer = h
			}
		}
	}
	snap.SingBoxSnippet = fmt.Sprintf("{\n  \"tag\": \"paopao-dns\",\n  \"type\": \"udp\",\n  \"server\": %q,\n  \"server_port\": %d\n}", singServer, portNum)
	return snap
}

func probeDNSEndpoint(ctx context.Context, endpoint string) (bool, string) {
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(cctx, "tcp", endpoint)
	if err == nil {
		_ = conn.Close()
		return true, "TCP/UDP 端点可达 (" + endpoint + ")"
	}
	return false, "端点暂不可达 (" + endpoint + "): " + err.Error()
}

// PaoPaoDiagRequest models an official PaoPaoDNS diagnostic invocation.
type PaoPaoDiagRequest struct {
	Action   string `json:"action"` // test_sh | whoami | dig | logs
	Domain   string `json:"domain,omitempty"`
	QType    string `json:"qtype,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
	Lines    int    `json:"lines,omitempty"`
	Filter   string `json:"filter,omitempty"`
}

// PaoPaoDiagResult returns raw output and structured metadata for official PaoPaoDNS diagnostics.
type PaoPaoDiagResult struct {
	Action    string `json:"action"`
	OK        bool   `json:"ok"`
	Command   string `json:"command"`
	Output    string `json:"output"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

var (
	safeDomainRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,253}$`)
	allowedQType = map[string]bool{"A": true, "AAAA": true, "TXT": true, "CNAME": true, "NS": true, "MX": true}
)

// RunPaoPaoDiag executes read-only official PaoPaoDNS diagnostic tools (test.sh, whoami.03k.org, dig, logs).
func RunPaoPaoDiag(ctx context.Context, req PaoPaoDiagRequest) (PaoPaoDiagResult, error) {
	start := time.Now()
	action := strings.TrimSpace(strings.ToLower(req.Action))
	endpoint := strings.TrimSpace(req.Endpoint)
	if endpoint == "" {
		endpoint = "127.0.0.1:5353"
	}
	host, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return PaoPaoDiagResult{}, fmt.Errorf("invalid diagnostic endpoint %q", endpoint)
	}
	if ip := net.ParseIP(host); ip == nil {
		return PaoPaoDiagResult{}, fmt.Errorf("invalid diagnostic endpoint host %q", host)
	}
	if pn, err := strconv.Atoi(port); err != nil || pn < 1 || pn > 65535 {
		return PaoPaoDiagResult{}, fmt.Errorf("invalid diagnostic endpoint port %q", port)
	}

	switch action {
	case "test_sh":
		dockerBin, err := exec.LookPath("docker")
		if err != nil {
			return PaoPaoDiagResult{Action: action, OK: false, Error: "Docker 未安装"}, nil
		}
		cname, found := findPaoPaoContainer(ctx)
		if !found {
			return PaoPaoDiagResult{Action: action, OK: false, Error: "未检测到运行中的 PaoPaoDNS 容器"}, nil
		}
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		out, err := exec.CommandContext(cctx, dockerBin, "exec", cname, "test.sh").CombinedOutput()
		res := PaoPaoDiagResult{
			Action:    action,
			OK:        err == nil,
			Command:   fmt.Sprintf("docker exec %s test.sh", cname),
			Output:    strings.TrimSpace(string(out)),
			LatencyMS: time.Since(start).Milliseconds(),
		}
		if err != nil {
			res.Error = err.Error()
		}
		return res, nil

	case "whoami", "dig":
		domain := strings.TrimSpace(req.Domain)
		qtype := strings.ToUpper(strings.TrimSpace(req.QType))
		if action == "whoami" {
			if domain == "" {
				domain = "whoami.03k.org"
			}
			if qtype == "" {
				qtype = "TXT"
			}
		} else {
			if domain == "" {
				return PaoPaoDiagResult{}, errors.New("domain is required for dig diagnostic")
			}
			if qtype == "" {
				qtype = "A"
			}
		}
		if !safeDomainRe.MatchString(domain) || strings.HasPrefix(domain, "-") {
			return PaoPaoDiagResult{}, fmt.Errorf("invalid domain %q", domain)
		}
		if !allowedQType[qtype] {
			return PaoPaoDiagResult{}, fmt.Errorf("unsupported query type %q", qtype)
		}
		container, found := findPaoPaoContainer(ctx)
		if !found {
			return PaoPaoDiagResult{Action: action, OK: false, Error: "未检测到受管 PaoPaoDNS 容器"}, nil
		}
		target, err := managedDiagnosticEndpoint(ctx, "paopaodns", container, "udp", endpoint)
		if err != nil {
			return PaoPaoDiagResult{}, err
		}
		host, port, err = net.SplitHostPort(target)
		if err != nil {
			return PaoPaoDiagResult{}, err
		}

		digBin, err := exec.LookPath("dig")
		if err != nil {
			return PaoPaoDiagResult{Action: action, OK: false, Error: "系统未安装 dig 工具（dnsutils / bind9-dnsutils）"}, nil
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		args := []string{"@" + host, "-p", port, domain, qtype, "+time=5", "+tries=1"}
		out, err := exec.CommandContext(cctx, digBin, args...).CombinedOutput()
		res := PaoPaoDiagResult{
			Action:    action,
			OK:        err == nil,
			Command:   "dig " + strings.Join(args, " "),
			Output:    strings.TrimSpace(string(out)),
			LatencyMS: time.Since(start).Milliseconds(),
		}
		if err != nil {
			res.Error = err.Error()
		}
		return res, nil

	case "logs":
		dockerBin, err := exec.LookPath("docker")
		if err != nil {
			return PaoPaoDiagResult{Action: action, OK: false, Error: "Docker 未安装"}, nil
		}
		cname, found := findPaoPaoContainer(ctx)
		if !found {
			return PaoPaoDiagResult{Action: action, OK: false, Error: "未检测到 PaoPaoDNS 容器"}, nil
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
		text := strings.TrimSpace(string(out))
		if flt := strings.TrimSpace(strings.ToLower(req.Filter)); flt != "" && text != "" {
			var matched []string
			for _, line := range strings.Split(text, "\n") {
				if strings.Contains(strings.ToLower(line), flt) {
					matched = append(matched, line)
				}
			}
			text = strings.Join(matched, "\n")
		}
		res := PaoPaoDiagResult{
			Action:    action,
			OK:        err == nil,
			Command:   fmt.Sprintf("docker logs --tail %d %s", lines, cname),
			Output:    text,
			LatencyMS: time.Since(start).Milliseconds(),
		}
		if err != nil {
			res.Error = err.Error()
		}
		return res, nil

	default:
		return PaoPaoDiagResult{}, fmt.Errorf("unsupported paopaodns diagnostic action %q", req.Action)
	}
}

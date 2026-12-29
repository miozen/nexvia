package ops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultManagedAPTSourcesPath = "/etc/apt/sources.list.d/nexvia-managed.list"
	MaxDEBDownloadBytes          = 128 << 20 // 128 MiB
)

var safeAPTTokenRe = regexp.MustCompile(`^[a-zA-Z0-9._/+-]+$`)

// APTSourceEntry represents a single Debian APT source line managed or observed by SYS-05.
type APTSourceEntry struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Types      string `json:"types"`      // deb | deb-src
	URI        string `json:"uri"`        // https://... | http://... | file:...
	Suites     string `json:"suites"`     // e.g. trixie, trixie-updates, trixie-security
	Components string `json:"components"` // e.g. main contrib non-free-firmware
	Enabled    bool   `json:"enabled"`
	Managed    bool   `json:"managed"`
	Origin     string `json:"origin,omitempty"`
}

// ValidateAPTSourceEntry validates an APT source entry to prevent sources.list injection.
func ValidateAPTSourceEntry(e APTSourceEntry) error {
	t := strings.TrimSpace(e.Types)
	if t == "" {
		t = "deb"
	}
	if t != "deb" && t != "deb-src" {
		return fmt.Errorf("invalid APT type %q (must be deb or deb-src)", e.Types)
	}
	uri := strings.TrimSpace(e.URI)
	if uri == "" || strings.ContainsAny(uri, " \t\r\n") {
		return fmt.Errorf("invalid APT URI %q", e.URI)
	}
	if !strings.HasPrefix(uri, "https://") && !strings.HasPrefix(uri, "http://") && !strings.HasPrefix(uri, "file:") {
		return fmt.Errorf("unsupported APT URI scheme %q (must be https://, http://, or file:)", uri)
	}
	if strings.HasPrefix(uri, "https://") || strings.HasPrefix(uri, "http://") {
		u, err := url.Parse(uri)
		if err != nil || u.Host == "" {
			return fmt.Errorf("malformed APT URI %q", uri)
		}
	}
	suites := strings.TrimSpace(e.Suites)
	if suites == "" || !safeAPTTokenRe.MatchString(suites) {
		return fmt.Errorf("invalid APT suite %q", e.Suites)
	}
	comps := strings.Fields(strings.TrimSpace(e.Components))
	if len(comps) == 0 {
		return fmt.Errorf("APT components cannot be empty")
	}
	for _, c := range comps {
		if !safeAPTTokenRe.MatchString(c) {
			return fmt.Errorf("invalid APT component %q", c)
		}
	}
	if strings.ContainsAny(e.Name, "\r\n") {
		return fmt.Errorf("invalid APT source name")
	}
	return nil
}

// splitAPTTokens splits an APT sources.list line into whitespace-delimited tokens
// while keeping bracketed blocks (like [signed-by=...] or cdrom:[Debian GNU/Linux ...]) intact.
func splitAPTTokens(s string) []string {
	var tokens []string
	var cur strings.Builder
	inBracket := false
	for _, r := range s {
		switch r {
		case '[':
			inBracket = true
			cur.WriteRune(r)
		case ']':
			inBracket = false
			cur.WriteRune(r)
		case ' ', '\t':
			if inBracket {
				cur.WriteRune(r)
			} else if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	return tokens
}

// ParseAPTSourcesList parses a classic .list file into structured APTSourceEntry items.
func ParseAPTSourcesList(content string, managed bool, origin string) []APTSourceEntry {
	out := []APTSourceEntry{}
	pendingName := ""
	idx := 0
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			pendingName = ""
			continue
		}
		if strings.HasPrefix(line, "# nexvia-name:") {
			pendingName = strings.TrimSpace(strings.TrimPrefix(line, "# nexvia-name:"))
			continue
		}
		enabled := true
		body := line
		if strings.HasPrefix(body, "#") {
			candidate := strings.TrimSpace(strings.TrimPrefix(body, "#"))
			if strings.HasPrefix(candidate, "deb ") || strings.HasPrefix(candidate, "deb-src ") {
				if !managed {
					pendingName = ""
					continue
				}
				enabled = false
				body = candidate
			} else {
				pendingName = ""
				continue
			}
		}
		fields := splitAPTTokens(body)
		if len(fields) < 4 {
			pendingName = ""
			continue
		}
		typ := fields[0]
		if typ != "deb" && typ != "deb-src" {
			pendingName = ""
			continue
		}
		pos := 1
		if strings.HasPrefix(fields[pos], "[") && strings.HasSuffix(fields[pos], "]") {
			pos++
		}
		if pos+2 >= len(fields) {
			pendingName = ""
			continue
		}
		idx++
		uri := fields[pos]
		suite := fields[pos+1]
		comps := strings.Join(fields[pos+2:], " ")
		name := pendingName
		if name == "" {
			if strings.HasPrefix(uri, "cdrom:") {
				name = fmt.Sprintf("本地安装介质 (%s)", suite)
			} else {
				name = fmt.Sprintf("%s (%s)", uri, suite)
			}
		}
		out = append(out, APTSourceEntry{
			ID:         fmt.Sprintf("%s-%d", filepath.Base(origin), idx),
			Name:       name,
			Types:      typ,
			URI:        uri,
			Suites:     suite,
			Components: comps,
			Enabled:    enabled,
			Managed:    managed,
			Origin:     origin,
		})
		pendingName = ""
	}
	return out
}

// RenderManagedAPTSources renders managed APT source entries into a clean .list file.
func RenderManagedAPTSources(entries []APTSourceEntry) (string, error) {
	var buf strings.Builder
	buf.WriteString("# Managed by NexVia (SYS-05). Do not hand-edit.\n")
	for _, e := range entries {
		if err := ValidateAPTSourceEntry(e); err != nil {
			return "", err
		}
		typ := strings.TrimSpace(e.Types)
		if typ == "" {
			typ = "deb"
		}
		name := strings.TrimSpace(e.Name)
		if name != "" {
			buf.WriteString("# nexvia-name: " + name + "\n")
		}
		prefix := ""
		if !e.Enabled {
			prefix = "# "
		}
		comps := strings.Join(strings.Fields(strings.TrimSpace(e.Components)), " ")
		buf.WriteString(fmt.Sprintf("%s%s %s %s %s\n", prefix, typ, strings.TrimSpace(e.URI), strings.TrimSpace(e.Suites), comps))
	}
	return buf.String(), nil
}

// SaveManagedAPTSources writes the managed APT sources file with backup and rollback on apt-get update failure.
func SaveManagedAPTSources(ctx context.Context, managedPath string, entries []APTSourceEntry, verifyUpdate bool) (string, error) {
	if managedPath == "" {
		managedPath = DefaultManagedAPTSourcesPath
	}
	rendered, err := RenderManagedAPTSources(entries)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(managedPath), 0o755); err != nil {
		return "", fmt.Errorf("prepare apt sources dir: %w", err)
	}
	prevBytes, prevErr := os.ReadFile(managedPath)
	hadPrev := prevErr == nil

	if err := os.WriteFile(managedPath, []byte(rendered), 0o644); err != nil {
		return "", fmt.Errorf("write managed apt sources: %w", err)
	}
	rollback := func() {
		if hadPrev {
			_ = os.WriteFile(managedPath, prevBytes, 0o644)
		} else {
			_ = os.Remove(managedPath)
		}
	}

	if verifyUpdate {
		if bin, err := exec.LookPath("apt-get"); err == nil {
			cmdCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			out, uerr := exec.CommandContext(cmdCtx, bin, "update", "-o", "Acquire::Retries=1", "-o", "Acquire::http::Timeout=10", "-o", "Acquire::https::Timeout=10").CombinedOutput()
			if uerr != nil {
				rollback()
				return "", fmt.Errorf("apt-get update 校验失败，已自动回退原软件源: %s", strings.TrimSpace(string(out)))
			}
			return strings.TrimSpace(string(out)), nil
		}
	}
	return "ok", nil
}

// ReadStructuredAPTSources collects managed + system APT source entries for SYS-05 UI.
func ReadStructuredAPTSources(managedPath string) []APTSourceEntry {
	if managedPath == "" {
		managedPath = DefaultManagedAPTSourcesPath
	}
	all := []APTSourceEntry{}
	if b, err := os.ReadFile(managedPath); err == nil {
		all = append(all, ParseAPTSourcesList(string(b), true, managedPath)...)
	}
	if b, err := os.ReadFile("/etc/apt/sources.list"); err == nil {
		all = append(all, ParseAPTSourcesList(string(b), false, "/etc/apt/sources.list")...)
	}
	if entries, err := os.ReadDir("/etc/apt/sources.list.d"); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			full := filepath.Join("/etc/apt/sources.list.d", e.Name())
			if full == managedPath || !strings.HasSuffix(e.Name(), ".list") {
				continue
			}
			if b, err := os.ReadFile(full); err == nil {
				all = append(all, ParseAPTSourcesList(string(b), false, full)...)
			}
		}
	}
	return all
}

// DockerHostStatus represents live host Docker runtime state for SYS-03/SYS-04.
type DockerHostStatus struct {
	Installed          bool   `json:"installed"`
	DockerVersion      string `json:"docker_version,omitempty"`
	ComposeVersion     string `json:"compose_version,omitempty"`
	ServiceState       string `json:"service_state"`
	BridgeNfIsolated   bool   `json:"bridge_nf_isolated"`
	BridgeNfValue      string `json:"bridge_nf_value"`
	DataRoot           string `json:"data_root"`
	InstallSource      string `json:"install_source"`
}

// ReadDockerHostStatus inspects real host Docker & Compose installation state.
func ReadDockerHostStatus(ctx context.Context) DockerHostStatus {
	st := DockerHostStatus{
		ServiceState:  "not-installed",
		BridgeNfValue: "unknown",
		DataRoot:      "/var/lib/docker",
		InstallSource: "Debian 官方/镜像软件源 (APT)",
	}
	if b, err := os.ReadFile("/proc/sys/net/bridge/bridge-nf-call-iptables"); err == nil {
		v := strings.TrimSpace(string(b))
		st.BridgeNfValue = v
		st.BridgeNfIsolated = v == "0"
	} else {
		st.BridgeNfValue = "br_netfilter 未加载（默认隔离）"
		st.BridgeNfIsolated = true
	}
	if bin, err := exec.LookPath("docker"); err == nil {
		st.Installed = true
		if out, err := exec.CommandContext(ctx, bin, "--version").CombinedOutput(); err == nil {
			st.DockerVersion = strings.TrimSpace(string(out))
		}
		if out, err := exec.CommandContext(ctx, bin, "compose", "version").CombinedOutput(); err == nil {
			st.ComposeVersion = strings.TrimSpace(string(out))
		} else if cbin, err := exec.LookPath("docker-compose"); err == nil {
			if out, err := exec.CommandContext(ctx, cbin, "--version").CombinedOutput(); err == nil {
				st.ComposeVersion = strings.TrimSpace(string(out))
			}
		}
		if sbin, err := exec.LookPath("systemctl"); err == nil {
			out, _ := exec.CommandContext(ctx, sbin, "is-active", "docker").CombinedOutput()
			s := strings.TrimSpace(string(out))
			if s != "" {
				st.ServiceState = s
			}
		}
	}
	return st
}

// InstallDockerFromAPT installs Docker + Compose via configured Debian APT sources (SYS-D01).
func InstallDockerFromAPT(ctx context.Context) (map[string]any, error) {
	bin, err := exec.LookPath("apt-get")
	if err != nil {
		return nil, errors.New("apt-get not available")
	}
	// Preserve bridge-nf-call-iptables=0 firewall isolation before starting docker.
	_ = os.MkdirAll("/etc/sysctl.d", 0o755)
	_ = os.WriteFile("/etc/sysctl.d/90-nexvia-docker-isolation.conf", []byte("net.bridge.bridge-nf-call-iptables = 0\nnet.bridge.bridge-nf-call-ip6tables = 0\n"), 0o644)

	var combined strings.Builder
	updOut, uerr := exec.CommandContext(ctx, bin, "update").CombinedOutput()
	combined.WriteString(string(updOut))
	if uerr != nil {
		return nil, fmt.Errorf("apt-get update 失败: %s", strings.TrimSpace(string(updOut)))
	}
	cmd := exec.CommandContext(ctx, bin, "install", "-y", "--no-install-recommends", "docker.io", "docker-compose")
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	instOut, ierr := cmd.CombinedOutput()
	combined.WriteString("\n")
	combined.WriteString(string(instOut))
	if ierr != nil {
		return nil, fmt.Errorf("通过 Debian 软件源安装 Docker 失败: %s", strings.TrimSpace(string(instOut)))
	}
	if sbin, err := exec.LookPath("systemctl"); err == nil {
		_, _ = exec.CommandContext(ctx, sbin, "enable", "--now", "docker").CombinedOutput()
	}
	st := ReadDockerHostStatus(ctx)
	return map[string]any{
		"ok":     true,
		"status": st,
		"output": strings.TrimSpace(combined.String()),
	}, nil
}

// DEBInspectResult holds auto-extracted Debian package metadata and SHA256 (SYS-D01).
type DEBInspectResult struct {
	Package      string `json:"package"`
	Version      string `json:"version"`
	Architecture string `json:"architecture"`
	Maintainer   string `json:"maintainer,omitempty"`
	Description  string `json:"description,omitempty"`
	SizeBytes    int64  `json:"size_bytes"`
	SHA256       string `json:"sha256"`
	SourceURL    string `json:"source_url,omitempty"`
	ArchOK       bool   `json:"arch_ok"`
	Warning      string `json:"warning,omitempty"`
}

// InspectDEBBytes extracts Package/Version/Architecture/Description and SHA256 from raw .deb bytes.
func InspectDEBBytes(ctx context.Context, raw []byte) (DEBInspectResult, error) {
	if len(raw) == 0 {
		return DEBInspectResult{}, errors.New("empty .deb payload")
	}
	if len(raw) > MaxDEBDownloadBytes {
		return DEBInspectResult{}, fmt.Errorf(".deb exceeds max size (%d MiB)", MaxDEBDownloadBytes>>20)
	}
	sum := sha256.Sum256(raw)
	shaHex := hex.EncodeToString(sum[:])

	tmp, err := os.CreateTemp("", "nexvia-deb-inspect-*.deb")
	if err != nil {
		return DEBInspectResult{}, err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return DEBInspectResult{}, err
	}
	_ = tmp.Close()

	bin, err := exec.LookPath("dpkg-deb")
	if err != nil {
		return DEBInspectResult{}, errors.New("dpkg-deb not available on host")
	}
	out, err := exec.CommandContext(ctx, bin, "-f", tmpPath, "Package", "Version", "Architecture", "Maintainer", "Description").CombinedOutput()
	if err != nil {
		return DEBInspectResult{}, fmt.Errorf("无效的 .deb 安装包: %s", strings.TrimSpace(string(out)))
	}
	res := DEBInspectResult{
		SizeBytes: int64(len(raw)),
		SHA256:    shaHex,
	}
	for _, line := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok {
			val := strings.TrimSpace(v)
			switch strings.TrimSpace(k) {
			case "Package":
				res.Package = val
			case "Version":
				res.Version = val
			case "Architecture":
				res.Architecture = val
			case "Maintainer":
				res.Maintainer = val
			case "Description":
				res.Description = val
			}
		}
	}
	if res.Package == "" || res.Version == "" {
		return DEBInspectResult{}, errors.New("DEB 缺少 Package 或 Version 元数据")
	}
	res.ArchOK = res.Architecture == "amd64" || res.Architecture == "all"
	if !res.ArchOK {
		res.Warning = fmt.Sprintf("包架构为 %s，当前 NexVia 仅支持 amd64/all", res.Architecture)
	}
	return res, nil
}

// InspectDEBFromURL fetches a .deb from an HTTP/HTTPS URL (e.g. GitHub Release) using explicit outbound policy.
func InspectDEBFromURL(ctx context.Context, rawURL, outboundMode, proxyURL string) (DEBInspectResult, []byte, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return DEBInspectResult{}, nil, fmt.Errorf("无效的下载地址（仅支持 http:// 或 https://）: %q", rawURL)
	}
	transport := &http.Transport{}
	mode := strings.TrimSpace(outboundMode)
	if mode == "" {
		mode = "direct_wan"
	}
	if mode == "strict_proxy" {
		pu, perr := url.Parse(strings.TrimSpace(proxyURL))
		if perr != nil || pu.Scheme == "" || pu.Host == "" {
			return DEBInspectResult{}, nil, errors.New("严格代理出站未配置有效代理地址，拒绝降级直连")
		}
		transport.Proxy = http.ProxyURL(pu)
	} else {
		transport.Proxy = nil
	}
	client := &http.Client{Transport: transport, Timeout: 60 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return DEBInspectResult{}, nil, err
	}
	req.Header.Set("User-Agent", "NexVia-AppCenter/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return DEBInspectResult{}, nil, fmt.Errorf("拉取远程安装包失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return DEBInspectResult{}, nil, fmt.Errorf("远程下载地址返回 HTTP %d", resp.StatusCode)
	}
	var buf bytes.Buffer
	n, err := io.Copy(&buf, io.LimitReader(resp.Body, MaxDEBDownloadBytes+1))
	if err != nil {
		return DEBInspectResult{}, nil, fmt.Errorf("读取下载流失败: %w", err)
	}
	if n > MaxDEBDownloadBytes {
		return DEBInspectResult{}, nil, fmt.Errorf("远程安装包超过最大限制 (%d MiB)", MaxDEBDownloadBytes>>20)
	}
	res, err := InspectDEBBytes(ctx, buf.Bytes())
	if err != nil {
		return DEBInspectResult{}, nil, err
	}
	res.SourceURL = u.String()
	return res, buf.Bytes(), nil
}

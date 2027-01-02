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
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/store"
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

// APT source edits and Docker installation share the same APT state.
var aptOperationMu sync.Mutex

type managedFileSnapshot struct {
	data   []byte
	mode   os.FileMode
	exists bool
}

func snapshotManagedFile(path string) (managedFileSnapshot, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return managedFileSnapshot{}, nil
	}
	if err != nil {
		return managedFileSnapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return managedFileSnapshot{}, fmt.Errorf("managed file is not a regular file: %s", path)
	}
	data, err := os.ReadFile(path)
	return managedFileSnapshot{data: data, mode: info.Mode().Perm(), exists: true}, err
}

func (s managedFileSnapshot) restore(path string) error {
	current, err := snapshotManagedFile(path)
	if err != nil {
		return err
	}
	if s.exists == current.exists && s.mode == current.mode && bytes.Equal(s.data, current.data) {
		return nil
	}
	if s.exists {
		return store.AtomicWriteFile(path, s.data, s.mode)
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func strictAPTUpdate(ctx context.Context, bin string, options ...string) ([]byte, error) {
	args := []string{"update", "-o", "APT::Update::Error-Mode=any", "-o", "Acquire::Retries=1", "-o", "Acquire::http::Timeout=10", "-o", "Acquire::https::Timeout=10"}
	return exec.CommandContext(ctx, bin, append(args, options...)...).CombinedOutput()
}

// verifyAPTSources checks the candidate together with the existing unmanaged sources,
// without replacing the live managed file or deleting indexes of the previous sources.
func verifyAPTSources(ctx context.Context, managedPath, candidate string) ([]byte, error) {
	bin, err := exec.LookPath("apt-get")
	if err != nil {
		return nil, fmt.Errorf("apt-get 校验工具不可用: %w", err)
	}
	dir := filepath.Dir(managedPath)
	staging, err := os.MkdirTemp(dir, ".nexvia-apt-verify-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(staging)
	if err := os.Chmod(staging, 0o755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == filepath.Base(managedPath) || entry.IsDir() ||
			(!strings.HasSuffix(name, ".list") && !strings.HasSuffix(name, ".sources")) {
			continue
		}
		if err := os.Symlink(filepath.Join(dir, name), filepath.Join(staging, name)); err != nil {
			return nil, err
		}
	}
	if err := store.AtomicWriteFile(filepath.Join(staging, filepath.Base(managedPath)), []byte(candidate), 0o644); err != nil {
		return nil, err
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	return strictAPTUpdate(verifyCtx, bin, "-o", "Dir::Etc::sourceparts="+staging, "-o", "APT::Get::List-Cleanup=0")
}

// SaveManagedAPTSources validates staged APT sources before atomically publishing them.
func SaveManagedAPTSources(ctx context.Context, managedPath string, entries []APTSourceEntry, verifyUpdate bool) (string, error) {
	if !aptOperationMu.TryLock() {
		return "", errors.New("另一个 APT 操作正在执行，请稍后重试")
	}
	defer aptOperationMu.Unlock()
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
	previous, err := snapshotManagedFile(managedPath)
	if err != nil {
		return "", fmt.Errorf("读取原软件源失败: %w", err)
	}
	output := "ok"
	if verifyUpdate {
		out, verifyErr := verifyAPTSources(ctx, managedPath, rendered)
		if verifyErr != nil {
			return "", fmt.Errorf("apt-get update 校验失败，原软件源未替换: %w: %s", verifyErr, strings.TrimSpace(string(out)))
		}
		output = strings.TrimSpace(string(out))
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := store.AtomicWriteFile(managedPath, []byte(rendered), 0o644); err != nil {
		// AtomicWriteFile may have renamed before reporting a directory fsync error.
		current, readErr := snapshotManagedFile(managedPath)
		if readErr == nil && previous.exists == current.exists && previous.mode == current.mode && bytes.Equal(previous.data, current.data) {
			return "", fmt.Errorf("提交软件源失败，原软件源保留: %w", err)
		}
		if rollbackErr := previous.restore(managedPath); rollbackErr != nil {
			return "", errors.Join(fmt.Errorf("提交软件源失败: %w", err), fmt.Errorf("恢复原软件源失败: %w", rollbackErr))
		}
		return "", fmt.Errorf("提交软件源失败，已恢复原软件源: %w", err)
	}
	return output, nil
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

// DEBInspectResult holds auto-extracted Debian package metadata and SHA256 (SYS-D01).
type DEBInspectResult struct {
	Package      string   `json:"package"`
	Version      string   `json:"version"`
	Architecture string   `json:"architecture"`
	Maintainer   string   `json:"maintainer,omitempty"`
	Description  string   `json:"description,omitempty"`
	SizeBytes    int64    `json:"size_bytes"`
	SHA256       string   `json:"sha256"`
	SourceURL    string   `json:"source_url,omitempty"`
	ArchOK       bool     `json:"arch_ok"`
	Warning      string   `json:"warning,omitempty"`
	SystemdUnits []string `json:"systemd_units,omitempty"`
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
	contents, err := exec.CommandContext(ctx, bin, "--contents", tmpPath).CombinedOutput()
	if err != nil {
		return DEBInspectResult{}, fmt.Errorf("DEB contents inspection failed: %w", err)
	}
	units := map[string]bool{}
	for _, line := range strings.Split(string(contents), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		for _, field := range fields[5:] {
			field = strings.TrimPrefix(field, ".")
			if (strings.HasPrefix(field, "/lib/systemd/system/") || strings.HasPrefix(field, "/usr/lib/systemd/system/")) && strings.HasSuffix(field, ".service") {
				name := filepath.Base(field)
				if !strings.Contains(name, "@") {
					units[name] = true
				}
			}
		}
	}
	for name := range units {
		res.SystemdUnits = append(res.SystemdUnits, name)
	}
	sort.Strings(res.SystemdUnits)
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
	switch strings.TrimSpace(outboundMode) {
	case "direct_wan":
		// Deliberately ignore environment proxy settings for explicit direct WAN.
	case "strict_proxy":
		pu, perr := url.Parse(strings.TrimSpace(proxyURL))
		if perr != nil || pu.Hostname() == "" ||
			(pu.Scheme != "http" && pu.Scheme != "https" && pu.Scheme != "socks5" && pu.Scheme != "socks5h") {
			return DEBInspectResult{}, nil, errors.New("严格代理出站未配置有效代理地址，拒绝降级直连")
		}
		transport.Proxy = http.ProxyURL(pu)
	default:
		return DEBInspectResult{}, nil, errors.New("无效出站模式，仅支持 direct_wan 或 strict_proxy，拒绝直连")
	}
	defer transport.CloseIdleConnections()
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

package ops

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/adapter"
)

// LineCheckLayer represents one of the 6 structured line diagnostic layers (OPS-05).
type LineCheckLayer struct {
	Layer     string `json:"layer"`  // physical_link | address_acquisition | gateway_reachability | ipv4_internet | dns_resolution | ipv6_connectivity
	Label     string `json:"label"`
	Status    string `json:"status"` // ok | warn | fail | unsupported
	Detail    string `json:"detail"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
}

type LayeredLineCheckReport struct {
	CheckedAtUTC string           `json:"checked_at_utc"`
	Overall      string           `json:"overall"` // ok | degraded | fail
	Layers       []LineCheckLayer `json:"layers"`
}

// RunLayeredLineDiagnostics executes the 6-layer OPS-05 line check instead of a single Ping.
func RunLayeredLineDiagnostics(ctx context.Context) LayeredLineCheckReport {
	rep := LayeredLineCheckReport{
		CheckedAtUTC: time.Now().UTC().Format(time.RFC3339),
		Overall:      "ok",
		Layers:       make([]LineCheckLayer, 0, 6),
	}

	// 1. Physical link (AUD-P2-004: verify actual kernel carrier=/sys/class/net/<if>/carrier, not merely admin FlagUp)
	ifaces, _ := net.Interfaces()
	upCount := 0
	carrierUpCount := 0
	var upNames []string
	var v4Addrs, v6Global []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if iface.Flags&net.FlagUp != 0 {
			upCount++
			carrier := readIfaceCarrier(iface.Name)
			if carrier == "1" {
				carrierUpCount++
				upNames = append(upNames, iface.Name+"(carrier=1)")
			} else {
				upNames = append(upNames, iface.Name+"(carrier="+carrier+")")
			}
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil || ipNet.IP.IsLoopback() {
				continue
			}
			if ipNet.IP.To4() != nil {
				v4Addrs = append(v4Addrs, fmt.Sprintf("%s:%s", iface.Name, ipNet.String()))
			} else if ipNet.IP.IsGlobalUnicast() {
				v6Global = append(v6Global, fmt.Sprintf("%s:%s", iface.Name, ipNet.String()))
			}
		}
	}
	if carrierUpCount > 0 {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer:  "physical_link",
			Label:  "1. 物理链路状态",
			Status: "ok",
			Detail: fmt.Sprintf("检测到 %d 个物理载波 UP 网口 (%s)", carrierUpCount, strings.Join(upNames, ", ")),
		})
	} else if upCount > 0 {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer:  "physical_link",
			Label:  "1. 物理链路状态",
			Status: "warn",
			Detail: fmt.Sprintf("存在 %d 个管理 UP 网口但未检测到物理载波 (%s)", upCount, strings.Join(upNames, ", ")),
		})
	} else {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer:  "physical_link",
			Label:  "1. 物理链路状态",
			Status: "fail",
			Detail: "未检测到处于 UP 状态的非回环网口",
		})
	}

	// 2. Address acquisition (IPv4 + IPv6-PD/global)
	if len(v4Addrs) > 0 || len(v6Global) > 0 {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer:  "address_acquisition",
			Label:  "2. 地址获取（IPv4 / IPv6）",
			Status: "ok",
			Detail: fmt.Sprintf("IPv4=%d, IPv6全局=%d", len(v4Addrs), len(v6Global)),
		})
	} else {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer:  "address_acquisition",
			Label:  "2. 地址获取（IPv4 / IPv6）",
			Status: "fail",
			Detail: "未获取到有效 IPv4 或全局 IPv6 地址",
		})
	}

	// 3. Gateway reachability
	gwOut, gwErr := runBoundedCmd(ctx, 2*time.Second, "ip", "route", "show", "default")
	gwIP := ""
	for _, f := range strings.Fields(gwOut) {
		if net.ParseIP(f) != nil {
			gwIP = f
			break
		}
	}
	if gwErr == nil && gwIP != "" {
		// AUD-P2-004: Verify actual gateway reachability via ping -c 1 -W 1 instead of assuming route == reachable
		tGw := time.Now()
		_, pingErr := runBoundedCmd(ctx, 2*time.Second, "ping", "-c", "1", "-W", "1", gwIP)
		msGw := time.Since(tGw).Milliseconds()
		if pingErr == nil {
			rep.Layers = append(rep.Layers, LineCheckLayer{
				Layer:     "gateway_reachability",
				Label:     "3. 默认网关可达性",
				Status:    "ok",
				Detail:    fmt.Sprintf("默认网关 %s ICMP 可达", gwIP),
				LatencyMs: msGw,
			})
		} else {
			rep.Layers = append(rep.Layers, LineCheckLayer{
				Layer:     "gateway_reachability",
				Label:     "3. 默认网关可达性",
				Status:    "warn",
				Detail:    fmt.Sprintf("默认网关 %s 路由存在但 ICMP 探测未响应（可能禁 Ping 或网关异常）", gwIP),
				LatencyMs: msGw,
			})
		}
	} else {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer:  "gateway_reachability",
			Label:  "3. 默认网关可达性",
			Status: "warn",
			Detail: "未检测到默认 IPv4 网关路由",
		})
	}

	// 4. IPv4 Internet reachability (TCP 443 dial to 1.1.1.1)
	t0 := time.Now()
	d4 := net.Dialer{Timeout: 2 * time.Second}
	c4, err4 := d4.DialContext(ctx, "tcp4", "1.1.1.1:443")
	ms4 := time.Since(t0).Milliseconds()
	if err4 == nil {
		_ = c4.Close()
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer: "ipv4_internet", Label: "4. IPv4 互联网连通性", Status: "ok",
			Detail: "TCP4 1.1.1.1:443 连通", LatencyMs: ms4,
		})
	} else {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer: "ipv4_internet", Label: "4. IPv4 互联网连通性", Status: "warn",
			Detail: fmt.Sprintf("未连通或离线环境: %v", err4), LatencyMs: ms4,
		})
	}

	// 5. DNS resolution
	t1 := time.Now()
	rCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	ips, errDNS := net.DefaultResolver.LookupHost(rCtx, "cloudflare.com")
	cancel()
	msDNS := time.Since(t1).Milliseconds()
	if errDNS == nil && len(ips) > 0 {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer: "dns_resolution", Label: "5. DNS 解析能力", Status: "ok",
			Detail: fmt.Sprintf("解析成功 (%s)", ips[0]), LatencyMs: msDNS,
		})
	} else {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer: "dns_resolution", Label: "5. DNS 解析能力", Status: "warn",
			Detail: fmt.Sprintf("解析未就绪或离线: %v", errDNS), LatencyMs: msDNS,
		})
	}

	// 6. IPv6 connectivity
	if len(v6Global) == 0 {
		rep.Layers = append(rep.Layers, LineCheckLayer{
			Layer: "ipv6_connectivity", Label: "6. IPv6 连通性", Status: "warn",
			Detail: "当前无全局 IPv6 地址（未分配 IPv6-PD 或未启用）",
		})
	} else {
		t2 := time.Now()
		d6 := net.Dialer{Timeout: 2 * time.Second}
		c6, err6 := d6.DialContext(ctx, "tcp6", "[2606:4700:4700::1111]:443")
		ms6 := time.Since(t2).Milliseconds()
		if err6 == nil {
			_ = c6.Close()
			rep.Layers = append(rep.Layers, LineCheckLayer{
				Layer: "ipv6_connectivity", Label: "6. IPv6 连通性", Status: "ok",
				Detail: "TCP6 [2606:4700:4700::1111]:443 连通", LatencyMs: ms6,
			})
		} else {
			rep.Layers = append(rep.Layers, LineCheckLayer{
				Layer: "ipv6_connectivity", Label: "6. IPv6 连通性", Status: "warn",
				Detail: fmt.Sprintf("IPv6 外网未连通: %v", err6), LatencyMs: ms6,
			})
		}
	}

	hasFail, hasWarn := false, false
	for _, l := range rep.Layers {
		if l.Status == "fail" {
			hasFail = true
		} else if l.Status == "warn" {
			hasWarn = true
		}
	}
	if hasFail {
		rep.Overall = "fail"
	} else if hasWarn {
		rep.Overall = "degraded"
	}
	return rep
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(password|passwd|secret|token|passphrase|api_key|apikey|bot_token|private_key)\s*[:=]\s*["']?[^\s"',;}]+["']?`),
	regexp.MustCompile(`(?i)(Authorization|Cookie|Set-Cookie)\s*:\s*[^\r\n]+`),
	regexp.MustCompile(`(?i)(https?://)([^:@/\s]+):([^@/\s]+)@`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`),
}

// RedactSensitiveText strips PPPoE passwords, tokens, secrets, cookies, URL credentials,
// and PEM private keys before exporting any diagnostic bundle (OPS-07).
func RedactSensitiveText(in string) (string, int) {
	out := in
	count := 0
	for i, re := range secretPatterns {
		matches := re.FindAllString(out, -1)
		if len(matches) == 0 {
			continue
		}
		count += len(matches)
		if i == 2 {
			out = re.ReplaceAllString(out, "${1}***REDACTED***@")
		} else if i == 3 {
			out = re.ReplaceAllString(out, "[REDACTED_PRIVATE_KEY]")
		} else {
			out = re.ReplaceAllStringFunc(out, func(m string) string {
				if idx := strings.IndexAny(m, ":="); idx >= 0 {
					return m[:idx+1] + " ***REDACTED***"
				}
				return "***REDACTED***"
			})
		}
	}
	return out, count
}

type DiagBundleResult struct {
	Filename      string   `json:"filename"`
	SHA256        string   `json:"sha256"`
	SizeBytes     int      `json:"size_bytes"`
	Files         []string `json:"files"`
	RedactedCount int      `json:"redacted_count"`
	GeneratedUTC  string   `json:"generated_at_utc"`
	ArchiveBase64 string   `json:"archive_base64"`
}

// GenerateRedactedDiagBundle creates an on-demand, redacted .tar.gz support bundle (OPS-07).
// Never auto-uploads, never enables SSH, strictly bounded commands.
func GenerateRedactedDiagBundle(ctx context.Context, nexviaVersion string, extraFiles map[string]string) (DiagBundleResult, error) {
	now := time.Now().UTC()
	files := map[string]string{}

	summaryRaw, _ := json.MarshalIndent(map[string]any{
		"product":          "NexVia",
		"version":          nexviaVersion,
		"generated_at_utc": now.Format(time.RFC3339),
		"host_resources":   adapter.ReadHostResources(),
		"line_check":       RunLayeredLineDiagnostics(ctx),
	}, "", "  ")
	files["summary.json"] = string(summaryRaw)

	diskRaw, _ := json.MarshalIndent(adapter.ReadDiskStorageReport(), "", "  ")
	files["disk_storage.json"] = string(diskRaw)

	if out, err := runBoundedCmd(ctx, 2*time.Second, "ip", "-br", "addr"); err == nil {
		files["interfaces.txt"] = out
	}
	if out, err := runBoundedCmd(ctx, 2*time.Second, "ip", "route", "show", "table", "all"); err == nil {
		files["routes.txt"] = out
	}
	if out, err := runBoundedCmd(ctx, 2*time.Second, "nft", "list", "tables"); err == nil {
		files["nft_summary.txt"] = out
	}
	if out, err := runBoundedCmd(ctx, 2*time.Second, "journalctl", "-n", "120", "--no-pager"); err == nil {
		files["recent_logs.txt"] = out
	}
	for k, v := range extraFiles {
		clean := strings.TrimPrefix(strings.ReplaceAll(k, "..", ""), "/")
		if clean != "" {
			files[clean] = v
		}
	}

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	totalRedacted := 0
	names := make([]string, 0, len(files))

	for name, content := range files {
		redacted, n := RedactSensitiveText(content)
		totalRedacted += n
		data := []byte(redacted)
		hdr := &tar.Header{
			Name:    "nexvia-diag/" + name,
			Mode:    0o640,
			Size:    int64(len(data)),
			ModTime: now,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return DiagBundleResult{}, err
		}
		if _, err := tw.Write(data); err != nil {
			return DiagBundleResult{}, err
		}
		names = append(names, name)
	}
	if err := tw.Close(); err != nil {
		return DiagBundleResult{}, err
	}
	if err := gz.Close(); err != nil {
		return DiagBundleResult{}, err
	}
	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	return DiagBundleResult{
		Filename:      fmt.Sprintf("nexvia-diag-%s.tar.gz", now.Format("20060102T150405Z")),
		SHA256:        hex.EncodeToString(sum[:]),
		SizeBytes:     len(raw),
		Files:         names,
		RedactedCount: totalRedacted,
		GeneratedUTC:  now.Format(time.RFC3339),
		ArchiveBase64: base64.StdEncoding.EncodeToString(raw),
	}, nil
}

func readIfaceCarrier(name string) string {
	b, err := os.ReadFile(filepath.Join("/sys/class/net", name, "carrier"))
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(b))
}

func runBoundedCmd(ctx context.Context, timeout time.Duration, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	s := out.String()
	if len(s) > 65536 {
		s = s[:65536] + "\n...[truncated]..."
	}
	return s, err
}

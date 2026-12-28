// Multi-library OBJ-08 registry, per-source independent outbound fetcher,
// layered validation (CIDR / family / abnormal coverage / local content fingerprint
// vs upstream trusted digest), deduplicated 3-version retention, and scheduled updates.
package iplist

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

const (
	MaxRemotePayloadBytes = 16 * 1024 * 1024 // 16 MiB safety bound
	DefaultFetchTimeout   = 20 * time.Second
)

// SourceEntry configures a single complete download URL and its own independent outbound.
// URLs are NEVER split into repo/branch/path/CDN fields and NEVER rewritten by backend/frontend.
type SourceEntry struct {
	URL            string `json:"url"`
	Outbound       string `json:"outbound"`                  // direct_wan | strict_proxy
	ExpectedSHA256 string `json:"expected_sha256,omitempty"` // optional upstream trusted digest
}

type LibraryVersionMeta struct {
	VersionID              string `json:"version_id"`
	Source                 string `json:"source"` // remote_update | manual_import | file_import
	SourceURL              string `json:"source_url,omitempty"`
	Outbound               string `json:"outbound"` // direct_wan | strict_proxy | manual_import
	IPv4Count              int    `json:"ipv4_count"`
	IPv6Count              int    `json:"ipv6_count"`
	ContentSHA256          string `json:"content_sha256"`           // local content fingerprint (dedup & local integrity)
	UpstreamDigestVerified bool   `json:"upstream_digest_verified"` // true only if ExpectedSHA256 matched raw download
	CreatedUTC             string `json:"created_utc"`
}

type LibrarySnapshot struct {
	Meta LibraryVersionMeta `json:"meta"`
	IPv4 []string           `json:"ipv4"`
	IPv6 []string           `json:"ipv6"`
}

type LibraryConfig struct {
	ID             string               `json:"id"`
	Name           string               `json:"name"`
	Kind           string               `json:"kind"`   // domestic | operator | custom
	Family         string               `json:"family"` // ipv4 | ipv6 | dual
	BuiltIn        bool                 `json:"built_in"`
	Enabled        bool                 `json:"enabled"`
	PrimarySource  SourceEntry          `json:"primary_source"`
	BackupSources  []SourceEntry        `json:"backup_sources"`
	ActiveID       string               `json:"active_id"`
	LastUpdatedUTC string               `json:"last_updated_utc,omitempty"`
	LastStatus     string               `json:"last_status"` // NEVER | OK | UNCHANGED | FAILED
	LastError      string               `json:"last_error,omitempty"`
	LastSourceUsed string               `json:"last_source_used,omitempty"`
	Versions       []LibraryVersionMeta `json:"versions"`
}

type UpdateSchedule struct {
	Enabled        bool   `json:"enabled"`
	IntervalDays   int    `json:"interval_days"` // default 7 (weekly)
	Weekday        int    `json:"weekday"`       // 0=Sun..6=Sat, default 1 (Mon)
	Hour           int    `json:"hour"`          // 0..23, default 4
	Minute         int    `json:"minute"`        // 0..59, default 0
	Timezone       string `json:"timezone"`      // default Asia/Shanghai
	LastAutoRunUTC string `json:"last_auto_run_utc,omitempty"`
}

type Registry struct {
	Schedule  UpdateSchedule  `json:"schedule"`
	Libraries []LibraryConfig `json:"libraries"`
}

type SourceTestResult struct {
	OK                     bool   `json:"ok"`
	URL                    string `json:"url"`
	Outbound               string `json:"outbound"`
	HTTPStatus             int    `json:"http_status,omitempty"`
	LatencyMS              int64  `json:"latency_ms"`
	IPv4Count              int    `json:"ipv4_count"`
	IPv6Count              int    `json:"ipv6_count"`
	ContentSHA256          string `json:"content_sha256,omitempty"`
	UpstreamDigestVerified bool   `json:"upstream_digest_verified"`
	Detail                 string `json:"detail"`
	Error                  string `json:"error,omitempty"`
}

type LibraryUpdateResult struct {
	LibraryID              string              `json:"library_id"`
	Name                   string              `json:"name"`
	Status                 string              `json:"status"` // OK | UNCHANGED | FAILED | SKIPPED
	Unchanged              bool                `json:"unchanged,omitempty"`
	SourceUsed             string              `json:"source_used,omitempty"`
	OutboundUsed           string              `json:"outbound_used,omitempty"`
	Meta                   *LibraryVersionMeta `json:"meta,omitempty"`
	Error                  string              `json:"error,omitempty"`
	MergedDomesticSynced   bool                `json:"merged_domestic_synced,omitempty"`
}

type UpdateAllResult struct {
	Total     int                   `json:"total"`
	Succeeded int                   `json:"succeeded"`
	Unchanged int                   `json:"unchanged"`
	Failed    int                   `json:"failed"`
	Skipped   int                   `json:"skipped"`
	Results   []LibraryUpdateResult `json:"results"`
}

// FetchFunc fetches raw bytes from an exact URL using the specified outbound ("direct_wan" | "strict_proxy").
// Implementations MUST fail closed when outbound=="strict_proxy" and proxy is unavailable (never silently fall back to direct).
type FetchFunc func(ctx context.Context, exactURL string, outbound string) (body []byte, httpStatus int, err error)

// ProxyResolver returns the local HTTP/SOCKS proxy URL when Omnia proxy is installed and running,
// or returns a non-nil error if strict_proxy is unavailable.
type ProxyResolver func(ctx context.Context) (proxyURL string, err error)

var validLibraryIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,39}$`)

// DefaultBuiltInLibraries returns editable preconfigured libraries (D85/D86).
// Candidate default URLs are verified reachable and strictly editable / resettable by users.
func DefaultBuiltInLibraries() []LibraryConfig {
	return []LibraryConfig{
		{
			ID:      "cn_ipv4",
			Name:    "国内 IPv4 地址库",
			Kind:    "domestic",
			Family:  "ipv4",
			BuiltIn: true,
			Enabled: true,
			PrimarySource: SourceEntry{
				URL:      "https://testingcf.jsdelivr.net/gh/gaoyifan/china-operator-ip@ip-lists/china.txt",
				Outbound: "direct_wan",
			},
			BackupSources: []SourceEntry{
				{
					URL:      "https://raw.githubusercontent.com/gaoyifan/china-operator-ip/ip-lists/china.txt",
					Outbound: "strict_proxy",
				},
			},
			LastStatus: "NEVER",
			Versions:   []LibraryVersionMeta{},
		},
		{
			ID:      "cn_ipv6",
			Name:    "国内 IPv6 地址库",
			Kind:    "domestic",
			Family:  "ipv6",
			BuiltIn: true,
			Enabled: true,
			PrimarySource: SourceEntry{
				URL:      "https://testingcf.jsdelivr.net/gh/gaoyifan/china-operator-ip@ip-lists/china6.txt",
				Outbound: "direct_wan",
			},
			BackupSources: []SourceEntry{
				{
					URL:      "https://raw.githubusercontent.com/gaoyifan/china-operator-ip/ip-lists/china6.txt",
					Outbound: "strict_proxy",
				},
			},
			LastStatus: "NEVER",
			Versions:   []LibraryVersionMeta{},
		},
		{
			ID:      "ct_ipv4",
			Name:    "中国电信 IPv4 地址库",
			Kind:    "operator",
			Family:  "ipv4",
			BuiltIn: true,
			Enabled: false,
			PrimarySource: SourceEntry{
				URL:      "https://testingcf.jsdelivr.net/gh/gaoyifan/china-operator-ip@ip-lists/chinanet.txt",
				Outbound: "direct_wan",
			},
			BackupSources: []SourceEntry{},
			LastStatus:    "NEVER",
			Versions:      []LibraryVersionMeta{},
		},
		{
			ID:      "cu_ipv4",
			Name:    "中国联通 IPv4 地址库",
			Kind:    "operator",
			Family:  "ipv4",
			BuiltIn: true,
			Enabled: false,
			PrimarySource: SourceEntry{
				URL:      "https://testingcf.jsdelivr.net/gh/gaoyifan/china-operator-ip@ip-lists/unicom.txt",
				Outbound: "direct_wan",
			},
			BackupSources: []SourceEntry{},
			LastStatus:    "NEVER",
			Versions:      []LibraryVersionMeta{},
		},
		{
			ID:      "cmcc_ipv4",
			Name:    "中国移动 IPv4 地址库",
			Kind:    "operator",
			Family:  "ipv4",
			BuiltIn: true,
			Enabled: false,
			PrimarySource: SourceEntry{
				URL:      "https://testingcf.jsdelivr.net/gh/gaoyifan/china-operator-ip@ip-lists/cmcc.txt",
				Outbound: "direct_wan",
			},
			BackupSources: []SourceEntry{},
			LastStatus:    "NEVER",
			Versions:      []LibraryVersionMeta{},
		},
	}
}

func DefaultSchedule() UpdateSchedule {
	return UpdateSchedule{
		Enabled:      true,
		IntervalDays: 7,
		Weekday:      1,
		Hour:         4,
		Minute:       0,
		Timezone:     "Asia/Shanghai",
	}
}

func (m *Manager) registryPath() string { return filepath.Join(m.Dir, "libraries.json") }
func (m *Manager) libSnapPath(libID, versionID string) string {
	return filepath.Join(m.Dir, "libraries", libID, versionID+".json")
}

// DefaultHTTPFetch creates a real HTTP FetchFunc enforcing per-source outbound isolation.
func DefaultHTTPFetch(proxyResolver ProxyResolver) FetchFunc {
	return func(ctx context.Context, exactURL string, outbound string) ([]byte, int, error) {
		if err := ValidateSourceURL(exactURL); err != nil {
			return nil, 0, err
		}
		ob := normalizeOutbound(outbound)
		transport := &http.Transport{
			Proxy:               nil, // explicit direct by default; never inherit random env proxies
			TLSHandshakeTimeout: 10 * time.Second,
		}
		if ob == "strict_proxy" {
			if proxyResolver == nil {
				return nil, 0, errors.New("strict_proxy_unavailable: 代理组件未安装或未运行，已拒绝降级为直连")
			}
			pxRaw, err := proxyResolver(ctx)
			if err != nil || strings.TrimSpace(pxRaw) == "" {
				if err == nil {
					err = errors.New("代理地址为空")
				}
				return nil, 0, fmt.Errorf("strict_proxy_unavailable: 代理出站不可用（严禁降级为直连）：%w", err)
			}
			pxURL, err := url.Parse(strings.TrimSpace(pxRaw))
			if err != nil {
				return nil, 0, fmt.Errorf("strict_proxy_unavailable: 代理地址格式无效：%w", err)
			}
			transport.Proxy = http.ProxyURL(pxURL)
		}

		client := &http.Client{
			Transport: transport,
			Timeout:   DefaultFetchTimeout,
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, exactURL, nil)
		if err != nil {
			return nil, 0, fmt.Errorf("构造请求失败: %w", err)
		}
		req.Header.Set("User-Agent", "Nexvia-IPList-Updater/1.0")
		resp, err := client.Do(req)
		if err != nil {
			return nil, 0, fmt.Errorf("下载失败（出站=%s）: %w", ob, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, resp.StatusCode, fmt.Errorf("远端返回异常状态码 HTTP %d", resp.StatusCode)
		}
		limited := io.LimitReader(resp.Body, MaxRemotePayloadBytes+1)
		data, err := io.ReadAll(limited)
		if err != nil {
			return nil, resp.StatusCode, fmt.Errorf("读取响应体失败: %w", err)
		}
		if len(data) > MaxRemotePayloadBytes {
			return nil, resp.StatusCode, fmt.Errorf("响应体超过安全上限（%d MiB）", MaxRemotePayloadBytes/(1024*1024))
		}
		return data, resp.StatusCode, nil
	}
}

func normalizeOutbound(ob string) string {
	if strings.TrimSpace(ob) == "strict_proxy" {
		return "strict_proxy"
	}
	return "direct_wan"
}

// ValidateSourceURL verifies a complete http/https URL without modifying or rewriting it.
func ValidateSourceURL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("下载地址不能为空")
	}
	if trimmed != raw {
		return errors.New("下载地址首尾不能包含空白字符")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("无效的完整下载 URL（仅支持 http:// 或 https://）: %q", raw)
	}
	return nil
}

// ValidateLibraryPayload performs layered validation:
// 1. CIDR syntax check
// 2. Abnormal coverage check (forbids 0.0.0.0/0, ::/0, and over-broad prefixes IPv4</4 or IPv6</10)
// 3. Address family check (ipv4 / ipv6 / dual)
// 4. Deterministic canonicalization + local content SHA256 fingerprint
func ValidateLibraryPayload(raw string, family string) (v4 []string, v6 []string, contentSHA256 string, err error) {
	seen4 := map[string]bool{}
	seen6 := map[string]bool{}
	for idx, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		pfx, parseErr := netip.ParsePrefix(s)
		if parseErr != nil {
			return nil, nil, "", fmt.Errorf("OBJ-08: 第 %d 行 CIDR 格式无效: %q", idx+1, s)
		}
		if pfx.Bits() == 0 {
			return nil, nil, "", fmt.Errorf("OBJ-08: 禁止包含默认路由前缀 %q（异常覆盖拦截）", s)
		}
		if pfx.Addr().Is4() && pfx.Bits() < 4 {
			return nil, nil, "", fmt.Errorf("OBJ-08: IPv4 前缀 %q 覆盖范围过大（异常覆盖拦截）", s)
		}
		if pfx.Addr().Is6() && pfx.Bits() < 10 {
			return nil, nil, "", fmt.Errorf("OBJ-08: IPv6 前缀 %q 覆盖范围过大（异常覆盖拦截）", s)
		}
		canon := pfx.Masked().String()
		if pfx.Addr().Is4() {
			if !seen4[canon] {
				seen4[canon] = true
				v4 = append(v4, canon)
			}
		} else {
			if !seen6[canon] {
				seen6[canon] = true
				v6 = append(v6, canon)
			}
		}
	}
	switch family {
	case "ipv4":
		if len(v6) > 0 {
			return nil, nil, "", fmt.Errorf("OBJ-08: IPv4 地址库中发现 %d 条 IPv6 条目（地址族不匹配）", len(v6))
		}
		if len(v4) == 0 {
			return nil, nil, "", errors.New("OBJ-08: 未解析到任何有效 IPv4 CIDR（旧版已保留）")
		}
	case "ipv6":
		if len(v4) > 0 {
			return nil, nil, "", fmt.Errorf("OBJ-08: IPv6 地址库中发现 %d 条 IPv4 条目（地址族不匹配）", len(v4))
		}
		if len(v6) == 0 {
			return nil, nil, "", errors.New("OBJ-08: 未解析到任何有效 IPv6 CIDR（旧版已保留）")
		}
	default: // dual
		if len(v4) == 0 && len(v6) == 0 {
			return nil, nil, "", errors.New("OBJ-08: 未解析到任何有效 CIDR（旧版已保留）")
		}
	}
	sort.Strings(v4)
	sort.Strings(v6)
	payloadBytes, _ := json.Marshal(struct {
		V4 []string `json:"v4"`
		V6 []string `json:"v6"`
	}{V4: v4, V6: v6})
	sum := sha256.Sum256(payloadBytes)
	return v4, v6, hex.EncodeToString(sum[:]), nil
}

func verifyUpstreamDigest(rawBytes []byte, expectedSHA256 string) (bool, error) {
	exp := strings.ToLower(strings.TrimSpace(expectedSHA256))
	if exp == "" {
		return false, nil
	}
	sum := sha256.Sum256(rawBytes)
	got := hex.EncodeToString(sum[:])
	if got != exp {
		return false, fmt.Errorf("上游可信摘要校验失败（期望 %s，实际 %s）", exp, got)
	}
	return true, nil
}

func (m *Manager) loadRegistryLocked() (Registry, error) {
	b, err := os.ReadFile(m.registryPath())
	if os.IsNotExist(err) {
		return Registry{
			Schedule:  DefaultSchedule(),
			Libraries: DefaultBuiltInLibraries(),
		}, nil
	}
	if err != nil {
		return Registry{}, err
	}
	var reg Registry
	if err := json.Unmarshal(b, &reg); err != nil {
		return Registry{}, err
	}
	if reg.Schedule.IntervalDays <= 0 {
		reg.Schedule.IntervalDays = 7
	}
	if reg.Schedule.Timezone == "" {
		reg.Schedule.Timezone = "Asia/Shanghai"
	}
	if len(reg.Libraries) == 0 {
		reg.Libraries = DefaultBuiltInLibraries()
	}
	for i := range reg.Libraries {
		if reg.Libraries[i].BackupSources == nil {
			reg.Libraries[i].BackupSources = []SourceEntry{}
		}
		if reg.Libraries[i].Versions == nil {
			reg.Libraries[i].Versions = []LibraryVersionMeta{}
		}
		if reg.Libraries[i].LastStatus == "" {
			reg.Libraries[i].LastStatus = "NEVER"
		}
	}
	return reg, nil
}

func (m *Manager) saveRegistryLocked(reg Registry) error {
	b, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(m.registryPath(), b, 0o600)
}

func (m *Manager) GetRegistry() (Registry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadRegistryLocked()
}

// UpsertLibrary creates a custom library or updates an existing library's editable metadata/sources.
func (m *Manager) UpsertLibrary(in LibraryConfig) (LibraryConfig, error) {
	id := strings.TrimSpace(in.ID)
	if !validLibraryIDRe.MatchString(id) {
		return LibraryConfig{}, fmt.Errorf("无效的地址库标识 %q（仅允许小写字母、数字、下划线和连字符，长度 2-40）", id)
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return LibraryConfig{}, errors.New("地址库名称不能为空")
	}
	family := in.Family
	if family != "ipv4" && family != "ipv6" && family != "dual" {
		return LibraryConfig{}, fmt.Errorf("无效的地址族 %q（仅支持 ipv4/ipv6/dual）", family)
	}
	if in.PrimarySource.URL != "" {
		if err := ValidateSourceURL(in.PrimarySource.URL); err != nil {
			return LibraryConfig{}, fmt.Errorf("主来源错误: %w", err)
		}
	}
	in.PrimarySource.Outbound = normalizeOutbound(in.PrimarySource.Outbound)
	cleanBackups := make([]SourceEntry, 0, len(in.BackupSources))
	for i, bs := range in.BackupSources {
		if strings.TrimSpace(bs.URL) == "" {
			continue
		}
		if err := ValidateSourceURL(bs.URL); err != nil {
			return LibraryConfig{}, fmt.Errorf("备用来源 #%d 错误: %w", i+1, err)
		}
		cleanBackups = append(cleanBackups, SourceEntry{
			URL:            bs.URL,
			Outbound:       normalizeOutbound(bs.Outbound),
			ExpectedSHA256: strings.TrimSpace(bs.ExpectedSHA256),
		})
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return LibraryConfig{}, err
	}
	for i := range reg.Libraries {
		if reg.Libraries[i].ID == id {
			reg.Libraries[i].Name = name
			reg.Libraries[i].Enabled = in.Enabled
			if !reg.Libraries[i].BuiltIn {
				reg.Libraries[i].Family = family
			}
			reg.Libraries[i].PrimarySource = SourceEntry{
				URL:            in.PrimarySource.URL,
				Outbound:       in.PrimarySource.Outbound,
				ExpectedSHA256: strings.TrimSpace(in.PrimarySource.ExpectedSHA256),
			}
			reg.Libraries[i].BackupSources = cleanBackups
			if err := m.saveRegistryLocked(reg); err != nil {
				return LibraryConfig{}, err
			}
			return reg.Libraries[i], nil
		}
	}
	kind := in.Kind
	if kind == "" {
		kind = "custom"
	}
	created := LibraryConfig{
		ID:      id,
		Name:    name,
		Kind:    kind,
		Family:  family,
		BuiltIn: false,
		Enabled: in.Enabled,
		PrimarySource: SourceEntry{
			URL:            in.PrimarySource.URL,
			Outbound:       in.PrimarySource.Outbound,
			ExpectedSHA256: strings.TrimSpace(in.PrimarySource.ExpectedSHA256),
		},
		BackupSources: cleanBackups,
		LastStatus:    "NEVER",
		Versions:      []LibraryVersionMeta{},
	}
	reg.Libraries = append(reg.Libraries, created)
	if err := m.saveRegistryLocked(reg); err != nil {
		return LibraryConfig{}, err
	}
	return created, nil
}

// DeleteCustomLibrary removes a user-defined library (built-in libraries cannot be deleted).
func (m *Manager) DeleteCustomLibrary(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return err
	}
	idx := -1
	for i, lib := range reg.Libraries {
		if lib.ID == id {
			if lib.BuiltIn {
				return errors.New("内置地址库不可删除，可停用或编辑来源")
			}
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("未找到地址库 %q", id)
	}
	reg.Libraries = append(reg.Libraries[:idx], reg.Libraries[idx+1:]...)
	if err := m.saveRegistryLocked(reg); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(m.Dir, "libraries", id))
	return nil
}

// ResetLibraryDefault restores a built-in library's default editable URLs and outbound settings
// while preserving its active snapshot and version history.
func (m *Manager) ResetLibraryDefault(id string) (LibraryConfig, error) {
	defaults := DefaultBuiltInLibraries()
	var def *LibraryConfig
	for i := range defaults {
		if defaults[i].ID == id {
			def = &defaults[i]
			break
		}
	}
	if def == nil {
		return LibraryConfig{}, fmt.Errorf("地址库 %q 没有内置默认配置", id)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return LibraryConfig{}, err
	}
	for i := range reg.Libraries {
		if reg.Libraries[i].ID == id {
			reg.Libraries[i].Name = def.Name
			reg.Libraries[i].PrimarySource = def.PrimarySource
			reg.Libraries[i].BackupSources = append([]SourceEntry{}, def.BackupSources...)
			if err := m.saveRegistryLocked(reg); err != nil {
				return LibraryConfig{}, err
			}
			return reg.Libraries[i], nil
		}
	}
	return LibraryConfig{}, fmt.Errorf("未找到地址库 %q", id)
}

func (m *Manager) UpdateSchedule(s UpdateSchedule) (UpdateSchedule, error) {
	if s.IntervalDays < 1 || s.IntervalDays > 30 {
		return UpdateSchedule{}, errors.New("自动更新间隔天数必须在 1~30 之间")
	}
	if s.Weekday < 0 || s.Weekday > 6 {
		return UpdateSchedule{}, errors.New("星期参数无效（0=周日..6=周六）")
	}
	if s.Hour < 0 || s.Hour > 23 || s.Minute < 0 || s.Minute > 59 {
		return UpdateSchedule{}, errors.New("更新时间无效")
	}
	if strings.TrimSpace(s.Timezone) == "" {
		s.Timezone = "Asia/Shanghai"
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return UpdateSchedule{}, fmt.Errorf("无效时区 %q: %w", s.Timezone, err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return UpdateSchedule{}, err
	}
	s.LastAutoRunUTC = reg.Schedule.LastAutoRunUTC
	reg.Schedule = s
	if err := m.saveRegistryLocked(reg); err != nil {
		return UpdateSchedule{}, err
	}
	return reg.Schedule, nil
}

// TestSource tests a single exact source URL using its own configured outbound and family validation.
func (m *Manager) TestSource(ctx context.Context, src SourceEntry, family string, fetch FetchFunc) SourceTestResult {
	start := time.Now()
	ob := normalizeOutbound(src.Outbound)
	res := SourceTestResult{
		URL:      src.URL,
		Outbound: ob,
	}
	if err := ValidateSourceURL(src.URL); err != nil {
		res.Error = err.Error()
		res.Detail = "URL 格式校验未通过"
		return res
	}
	body, status, err := fetch(ctx, src.URL, ob)
	res.LatencyMS = time.Since(start).Milliseconds()
	res.HTTPStatus = status
	if err != nil {
		res.Error = err.Error()
		res.Detail = "来源连通性测试失败"
		return res
	}
	verified, dErr := verifyUpstreamDigest(body, src.ExpectedSHA256)
	if dErr != nil {
		res.Error = dErr.Error()
		res.Detail = "上游可信摘要校验失败"
		return res
	}
	v4, v6, contentSHA, vErr := ValidateLibraryPayload(string(body), family)
	if vErr != nil {
		res.Error = vErr.Error()
		res.Detail = "内容格式/地址族校验失败"
		return res
	}
	res.OK = true
	res.IPv4Count = len(v4)
	res.IPv6Count = len(v6)
	res.ContentSHA256 = contentSHA
	res.UpstreamDigestVerified = verified
	res.Detail = fmt.Sprintf("测试通过：HTTP %d，IPv4=%d，IPv6=%d，耗时 %dms", status, len(v4), len(v6), res.LatencyMS)
	return res
}

// ImportLibraryRaw manually or via file imports raw CIDRs into a specific library,
// deduplicating unchanged content and syncing domestic libraries to the merged nftables snapshot.
func (m *Manager) ImportLibraryRaw(libID, raw, source string, activateMergedFn func(Snapshot) error) (LibraryUpdateResult, error) {
	if source == "" {
		source = "manual_import"
	}
	m.mu.Lock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		m.mu.Unlock()
		return LibraryUpdateResult{}, err
	}
	idx := -1
	for i := range reg.Libraries {
		if reg.Libraries[i].ID == libID {
			idx = i
			break
		}
	}
	if idx < 0 {
		m.mu.Unlock()
		return LibraryUpdateResult{}, fmt.Errorf("未找到地址库 %q", libID)
	}
	lib := reg.Libraries[idx]
	m.mu.Unlock()

	v4, v6, contentSHA, err := ValidateLibraryPayload(raw, lib.Family)
	if err != nil {
		return LibraryUpdateResult{LibraryID: lib.ID, Name: lib.Name, Status: "FAILED", Error: err.Error()}, err
	}
	return m.commitLibraryVersion(lib.ID, v4, v6, contentSHA, source, "", "manual_import", false, activateMergedFn)
}

// UpdateLibrary remotely fetches a single library trying PrimarySource then BackupSources in order.
// Each source uses its own configured outbound; if unchanged, no duplicate version is generated.
func (m *Manager) UpdateLibrary(ctx context.Context, libID string, fetch FetchFunc, activateMergedFn func(Snapshot) error) (LibraryUpdateResult, error) {
	m.mu.Lock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		m.mu.Unlock()
		return LibraryUpdateResult{}, err
	}
	var lib *LibraryConfig
	for i := range reg.Libraries {
		if reg.Libraries[i].ID == libID {
			cp := reg.Libraries[i]
			lib = &cp
			break
		}
	}
	m.mu.Unlock()
	if lib == nil {
		return LibraryUpdateResult{}, fmt.Errorf("未找到地址库 %q", libID)
	}

	sources := make([]SourceEntry, 0, 1+len(lib.BackupSources))
	if strings.TrimSpace(lib.PrimarySource.URL) != "" {
		sources = append(sources, lib.PrimarySource)
	}
	for _, bs := range lib.BackupSources {
		if strings.TrimSpace(bs.URL) != "" {
			sources = append(sources, bs)
		}
	}
	if len(sources) == 0 {
		err := errors.New("未配置任何有效的下载来源 URL")
		m.recordLibraryFailure(lib.ID, err.Error())
		return LibraryUpdateResult{LibraryID: lib.ID, Name: lib.Name, Status: "FAILED", Error: err.Error()}, err
	}

	var errs []string
	for idx, src := range sources {
		ob := normalizeOutbound(src.Outbound)
		body, _, fErr := fetch(ctx, src.URL, ob)
		if fErr != nil {
			errs = append(errs, fmt.Sprintf("来源#%d(%s): %v", idx+1, ob, fErr))
			continue
		}
		verified, dErr := verifyUpstreamDigest(body, src.ExpectedSHA256)
		if dErr != nil {
			errs = append(errs, fmt.Sprintf("来源#%d: %v", idx+1, dErr))
			continue
		}
		v4, v6, contentSHA, vErr := ValidateLibraryPayload(string(body), lib.Family)
		if vErr != nil {
			errs = append(errs, fmt.Sprintf("来源#%d: %v", idx+1, vErr))
			continue
		}
		return m.commitLibraryVersion(lib.ID, v4, v6, contentSHA, "remote_update", src.URL, ob, verified, activateMergedFn)
	}

	combined := strings.Join(errs, "；")
	m.recordLibraryFailure(lib.ID, combined)
	return LibraryUpdateResult{
		LibraryID: lib.ID,
		Name:      lib.Name,
		Status:    "FAILED",
		Error:     combined,
	}, errors.New(combined)
}

// UpdateAll updates all enabled libraries independently; failure of one library never blocks others.
func (m *Manager) UpdateAll(ctx context.Context, fetch FetchFunc, activateMergedFn func(Snapshot) error) (UpdateAllResult, error) {
	reg, err := m.GetRegistry()
	if err != nil {
		return UpdateAllResult{}, err
	}
	out := UpdateAllResult{Results: make([]LibraryUpdateResult, 0, len(reg.Libraries))}
	for _, lib := range reg.Libraries {
		out.Total++
		if !lib.Enabled || strings.TrimSpace(lib.PrimarySource.URL) == "" {
			out.Skipped++
			out.Results = append(out.Results, LibraryUpdateResult{
				LibraryID: lib.ID,
				Name:      lib.Name,
				Status:    "SKIPPED",
			})
			continue
		}
		res, uErr := m.UpdateLibrary(ctx, lib.ID, fetch, activateMergedFn)
		if uErr != nil {
			out.Failed++
		} else if res.Unchanged {
			out.Unchanged++
		} else {
			out.Succeeded++
		}
		out.Results = append(out.Results, res)
	}
	return out, nil
}

// RollbackLibrary switches a specific library to a retained snapshot and re-syncs domestic nftables if applicable.
func (m *Manager) RollbackLibrary(libID, versionID string, activateMergedFn func(Snapshot) error) (LibraryVersionMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return LibraryVersionMeta{}, err
	}
	idx := -1
	for i := range reg.Libraries {
		if reg.Libraries[i].ID == libID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return LibraryVersionMeta{}, fmt.Errorf("未找到地址库 %q", libID)
	}
	lib := &reg.Libraries[idx]
	var target *LibraryVersionMeta
	for i := range lib.Versions {
		if lib.Versions[i].VersionID == versionID {
			cp := lib.Versions[i]
			target = &cp
			break
		}
	}
	if target == nil {
		return LibraryVersionMeta{}, fmt.Errorf("历史版本 %q 不存在", versionID)
	}
	snap, err := m.loadLibSnapshotLocked(libID, versionID)
	if err != nil {
		return LibraryVersionMeta{}, err
	}
	if err := verifyLibSnapshotSHA(snap); err != nil {
		return LibraryVersionMeta{}, err
	}
	prevActive := lib.ActiveID
	lib.ActiveID = versionID
	lib.LastStatus = "OK"
	lib.LastError = ""
	if lib.ID == "cn_ipv4" || lib.ID == "cn_ipv6" {
		if err := m.syncMergedDomesticLocked(reg, activateMergedFn); err != nil {
			lib.ActiveID = prevActive
			return LibraryVersionMeta{}, fmt.Errorf("同步国内分流集合失败（已保留旧版）: %w", err)
		}
	}
	if err := m.saveRegistryLocked(reg); err != nil {
		return LibraryVersionMeta{}, err
	}
	return *target, nil
}

func (m *Manager) recordLibraryFailure(libID, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return
	}
	for i := range reg.Libraries {
		if reg.Libraries[i].ID == libID {
			reg.Libraries[i].LastStatus = "FAILED"
			reg.Libraries[i].LastError = errMsg
			reg.Libraries[i].LastUpdatedUTC = time.Now().UTC().Format(time.RFC3339)
			_ = m.saveRegistryLocked(reg)
			return
		}
	}
}

func (m *Manager) commitLibraryVersion(
	libID string,
	v4, v6 []string,
	contentSHA, source, sourceURL, outbound string,
	upstreamVerified bool,
	activateMergedFn func(Snapshot) error,
) (LibraryUpdateResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return LibraryUpdateResult{}, err
	}
	idx := -1
	for i := range reg.Libraries {
		if reg.Libraries[i].ID == libID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return LibraryUpdateResult{}, fmt.Errorf("未找到地址库 %q", libID)
	}
	lib := &reg.Libraries[idx]
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	// Deduplication: if content hash matches currently active version, do NOT create a duplicate version (D86).
	if lib.ActiveID != "" {
		for _, v := range lib.Versions {
			if v.VersionID == lib.ActiveID && v.ContentSHA256 == contentSHA {
				lib.LastUpdatedUTC = nowStr
				lib.LastStatus = "UNCHANGED"
				lib.LastError = ""
				if sourceURL != "" {
					lib.LastSourceUsed = sourceURL
				}
				_ = m.saveRegistryLocked(reg)
				cp := v
				return LibraryUpdateResult{
					LibraryID:    lib.ID,
					Name:         lib.Name,
					Status:       "UNCHANGED",
					Unchanged:    true,
					SourceUsed:   sourceURL,
					OutboundUsed: outbound,
					Meta:         &cp,
				}, nil
			}
		}
	}

	verID := now.Format("20060102T150405.000000000Z")
	meta := LibraryVersionMeta{
		VersionID:              verID,
		Source:                 source,
		SourceURL:              sourceURL,
		Outbound:               outbound,
		IPv4Count:              len(v4),
		IPv6Count:              len(v6),
		ContentSHA256:          contentSHA,
		UpstreamDigestVerified: upstreamVerified,
		CreatedUTC:             nowStr,
	}
	snap := LibrarySnapshot{Meta: meta, IPv4: v4, IPv6: v6}
	snapBytes, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return LibraryUpdateResult{}, err
	}
	if err := store.AtomicWriteFile(m.libSnapPath(lib.ID, verID), snapBytes, 0o600); err != nil {
		return LibraryUpdateResult{}, err
	}

	prevActive := lib.ActiveID
	prevVersions := append([]LibraryVersionMeta{}, lib.Versions...)
	lib.ActiveID = verID
	lib.Versions = append(lib.Versions, meta)
	lib.LastUpdatedUTC = nowStr
	lib.LastStatus = "OK"
	lib.LastError = ""
	lib.LastSourceUsed = sourceURL

	mergedSynced := false
	if lib.ID == "cn_ipv4" || lib.ID == "cn_ipv6" {
		if err := m.syncMergedDomesticLocked(reg, activateMergedFn); err != nil {
			lib.ActiveID = prevActive
			lib.Versions = prevVersions
			_ = os.Remove(m.libSnapPath(lib.ID, verID))
			lib.LastStatus = "FAILED"
			lib.LastError = err.Error()
			_ = m.saveRegistryLocked(reg)
			return LibraryUpdateResult{LibraryID: lib.ID, Name: lib.Name, Status: "FAILED", Error: err.Error()}, err
		}
		mergedSynced = true
	}

	for len(lib.Versions) > MaxRetainedVersions {
		old := lib.Versions[0]
		lib.Versions = lib.Versions[1:]
		if old.VersionID != lib.ActiveID {
			_ = os.Remove(m.libSnapPath(lib.ID, old.VersionID))
		}
	}
	if err := m.saveRegistryLocked(reg); err != nil {
		return LibraryUpdateResult{}, err
	}
	return LibraryUpdateResult{
		LibraryID:            lib.ID,
		Name:                 lib.Name,
		Status:               "OK",
		SourceUsed:           sourceURL,
		OutboundUsed:         outbound,
		Meta:                 &meta,
		MergedDomesticSynced: mergedSynced,
	}, nil
}

func (m *Manager) loadLibSnapshotLocked(libID, verID string) (LibrarySnapshot, error) {
	b, err := os.ReadFile(m.libSnapPath(libID, verID))
	if err != nil {
		return LibrarySnapshot{}, err
	}
	var snap LibrarySnapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return LibrarySnapshot{}, err
	}
	return snap, nil
}

func verifyLibSnapshotSHA(snap LibrarySnapshot) error {
	payloadBytes, _ := json.Marshal(struct {
		V4 []string `json:"v4"`
		V6 []string `json:"v6"`
	}{V4: snap.IPv4, V6: snap.IPv6})
	sum := sha256.Sum256(payloadBytes)
	got := hex.EncodeToString(sum[:])
	if snap.Meta.ContentSHA256 != "" && got != snap.Meta.ContentSHA256 {
		return fmt.Errorf("快照 %s 本地 SHA256 校验失败", snap.Meta.VersionID)
	}
	return nil
}

// syncMergedDomesticLocked merges active cn_ipv4 and cn_ipv6 libraries into the primary dual-stack
// OBJ-08 catalog snapshot and activates nftables sets atomically.
func (m *Manager) syncMergedDomesticLocked(reg Registry, activateFn func(Snapshot) error) error {
	var mergedV4 []string
	var mergedV6 []string
	for _, lib := range reg.Libraries {
		if lib.ID == "cn_ipv4" && lib.ActiveID != "" {
			if s, err := m.loadLibSnapshotLocked(lib.ID, lib.ActiveID); err == nil {
				mergedV4 = append(mergedV4, s.IPv4...)
			}
		}
		if lib.ID == "cn_ipv6" && lib.ActiveID != "" {
			if s, err := m.loadLibSnapshotLocked(lib.ID, lib.ActiveID); err == nil {
				mergedV6 = append(mergedV6, s.IPv6...)
			}
		}
	}
	if len(mergedV4) == 0 && len(mergedV6) == 0 {
		return nil
	}
	sort.Strings(mergedV4)
	sort.Strings(mergedV6)
	now := time.Now().UTC()
	id := now.Format("20060102T150405.000000000Z")
	payloadBytes, _ := json.Marshal(struct {
		V4 []string `json:"v4"`
		V6 []string `json:"v6"`
	}{V4: mergedV4, V6: mergedV6})
	sum := sha256.Sum256(payloadBytes)
	meta := VersionMeta{
		VersionID:  id,
		Source:     "multi_library_sync",
		Outbound:   "direct_wan",
		IPv4Count:  len(mergedV4),
		IPv6Count:  len(mergedV6),
		SHA256:     hex.EncodeToString(sum[:]),
		CreatedUTC: now.Format(time.RFC3339),
	}
	snap := Snapshot{Meta: meta, IPv4: mergedV4, IPv6: mergedV6}
	snapBytes, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	if err := store.AtomicWriteFile(m.snapPath(id), snapBytes, 0o600); err != nil {
		return err
	}
	if activateFn != nil {
		if err := activateFn(snap); err != nil {
			_ = os.Remove(m.snapPath(id))
			return err
		}
	}
	cat, err := m.loadCatalogLocked()
	if err != nil {
		_ = os.Remove(m.snapPath(id))
		return err
	}
	cat.Versions = append(cat.Versions, meta)
	cat.ActiveID = id
	for len(cat.Versions) > MaxRetainedVersions {
		old := cat.Versions[0]
		cat.Versions = cat.Versions[1:]
		_ = os.Remove(m.snapPath(old.VersionID))
	}
	return m.saveCatalogLocked(cat)
}

// ShouldRunScheduledUpdate determines if the weekly/periodic auto-update should trigger now
// under the configured device timezone without duplicating runs on timezone display shifts.
func ShouldRunScheduledUpdate(s UpdateSchedule, nowUTC time.Time) bool {
	if !s.Enabled {
		return false
	}
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	localNow := nowUTC.In(loc)
	if int(localNow.Weekday()) != s.Weekday || localNow.Hour() != s.Hour {
		return false
	}
	if s.LastAutoRunUTC != "" {
		if last, err := time.Parse(time.RFC3339, s.LastAutoRunUTC); err == nil {
			minGap := time.Duration(max(1, s.IntervalDays)*24-12) * time.Hour
			if nowUTC.Sub(last) < minGap {
				return false
			}
		}
	}
	return true
}

func (m *Manager) MarkAutoRun(nowUTC time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return
	}
	reg.Schedule.LastAutoRunUTC = nowUTC.Format(time.RFC3339)
	_ = m.saveRegistryLocked(reg)
}

// ActiveLibrarySnapshot returns the active CIDRs for a specific OBJ-08 library ID.
// If the library exists but has not been populated yet, it returns an empty LibrarySnapshot (zero match).
func (m *Manager) ActiveLibrarySnapshot(libID string) (LibrarySnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reg, err := m.loadRegistryLocked()
	if err != nil {
		return LibrarySnapshot{}, err
	}
	for _, lib := range reg.Libraries {
		if lib.ID == libID {
			if lib.ActiveID == "" {
				return LibrarySnapshot{}, nil
			}
			snap, err := m.loadLibSnapshotLocked(libID, lib.ActiveID)
			if err != nil {
				return LibrarySnapshot{}, err
			}
			return snap, nil
		}
	}
	return LibrarySnapshot{}, fmt.Errorf("unknown IP library %q", libID)
}

// ResolvePolicySnapshots builds the Level-1 domestic Snapshot (from selected v4/v6 library IDs)
// plus any extra OBJ-08 library snapshots referenced by POL-03/POL-04.
func (m *Manager) ResolvePolicySnapshots(v4ListID, v6ListID string, extraIDs []string) (Snapshot, map[string]LibrarySnapshot) {
	if v4ListID == "" {
		v4ListID = "cn_ipv4"
	}
	if v6ListID == "" {
		v6ListID = "cn_ipv6"
	}
	var level1 Snapshot
	legacy, legacyErr := m.ActiveSnapshot()
	if s4, err := m.ActiveLibrarySnapshot(v4ListID); err == nil && len(s4.IPv4) > 0 {
		level1.IPv4 = s4.IPv4
		level1.Meta.VersionID = s4.Meta.VersionID
	} else if v4ListID == "cn_ipv4" && legacyErr == nil {
		level1.IPv4 = legacy.IPv4
		if level1.Meta.VersionID == "" {
			level1.Meta.VersionID = legacy.Meta.VersionID
		}
	}
	if s6, err := m.ActiveLibrarySnapshot(v6ListID); err == nil && len(s6.IPv6) > 0 {
		level1.IPv6 = s6.IPv6
		if level1.Meta.VersionID == "" {
			level1.Meta.VersionID = s6.Meta.VersionID
		}
	} else if v6ListID == "cn_ipv6" && legacyErr == nil {
		level1.IPv6 = legacy.IPv6
		if level1.Meta.VersionID == "" {
			level1.Meta.VersionID = legacy.Meta.VersionID
		}
	}
	extras := make(map[string]LibrarySnapshot, len(extraIDs))
	for _, id := range extraIDs {
		if id == "" {
			continue
		}
		if s, err := m.ActiveLibrarySnapshot(id); err == nil {
			if id == "cn_ipv4" && len(s.IPv4) == 0 && legacyErr == nil {
				s.IPv4 = legacy.IPv4
			}
			if id == "cn_ipv6" && len(s.IPv6) == 0 && legacyErr == nil {
				s.IPv6 = legacy.IPv6
			}
			extras[id] = s
		} else {
			extras[id] = LibrarySnapshot{}
		}
	}
	return level1, extras
}

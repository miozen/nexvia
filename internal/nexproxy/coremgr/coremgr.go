package coremgr

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

// Default official SagerNet sing-box release API (non-hardcoded: editable & resettable in UI).
const (
	DefaultSingBoxReleaseAPI = "https://api.github.com/repos/SagerNet/sing-box/releases"
	DefaultDashboardURL      = "https://github.com/Zephyruso/zashboard/releases/download/v3.22.0/dist-sarasa-only.zip"
)

// SingBoxSourceConfig stores editable sing-box binary update source & channel lifecycle.
type SingBoxSourceConfig struct {
	Channel      string `json:"channel"` // stable | beta | offline
	SourceType   string `json:"source_type"`
	URL          string `json:"url"`
	MirrorPrefix string `json:"mirror_prefix,omitempty"`
	OutboundMode string `json:"outbound_mode"` // direct_wan | strict_proxy
	IsCustom     bool   `json:"is_custom"`
}

func DefaultSingBoxSource() SingBoxSourceConfig {
	return SingBoxSourceConfig{
		Channel:      "stable",
		SourceType:   "github_release",
		URL:          DefaultSingBoxReleaseAPI,
		OutboundMode: "strict_proxy",
		IsCustom:     false,
	}
}

// PanelSettings stores Clash API, sing-box API service, and external Dashboard settings.
// Note: TUN settings live in main-profile.json (template-driven) and are NOT duplicated here.
type PanelSettings struct {
	ClashAPIEnabled   bool   `json:"clash_api_enabled"`
	ClashAPIListen    string `json:"clash_api_listen"`
	ClashAPISecret    string `json:"clash_api_secret,omitempty"`
	DefaultMode       string `json:"default_mode"` // rule | direct | global
	DashboardEnabled  bool   `json:"dashboard_enabled"`
	DashboardURL      string `json:"dashboard_url,omitempty"`
	SingBoxAPIEnabled bool   `json:"singbox_api_enabled"`
	SingBoxAPIListen  string `json:"singbox_api_listen,omitempty"`
}

func DefaultPanelSettings() PanelSettings {
	return PanelSettings{
		ClashAPIEnabled:   true,
		ClashAPIListen:    "127.0.0.1:9090",
		DefaultMode:       "rule",
		DashboardEnabled:  false,
		DashboardURL:      DefaultDashboardURL,
		SingBoxAPIEnabled: true,
		SingBoxAPIListen:  "127.0.0.1:20123",
	}
}

// BinaryUpgradeResult summarizes a sing-box binary upgrade or rollback operation.
type BinaryUpgradeResult struct {
	OK              bool   `json:"ok"`
	RolledBack      bool   `json:"rolled_back"`
	CurrentVersion  string `json:"current_version,omitempty"`
	PreviousVersion string `json:"previous_version,omitempty"`
	BinaryPath      string `json:"binary_path"`
	BackupExists    bool   `json:"backup_exists"`
	SHA256          string `json:"sha256,omitempty"`
	Message         string `json:"message"`
}

// CoreRuntimeSettings is kept as a lightweight alias for legacy callers during transition.
type CoreRuntimeSettings = PanelSettings

func DefaultCoreRuntimeSettings() PanelSettings { return DefaultPanelSettings() }

// Manager owns sing-box update source, panel settings, and atomic binary upgrade/rollback.
type Manager struct {
	Store      *storage.DomainStore
	BinaryPath string
	mu         sync.Mutex
}

func NewManager(ds *storage.DomainStore) *Manager {
	return &Manager{
		Store:      ds,
		BinaryPath: "/usr/local/bin/sing-box",
	}
}

func (m *Manager) backupBinaryPath() string {
	return m.BinaryPath + ".prev"
}

func (m *Manager) GetSource() SingBoxSourceConfig {
	cfg := DefaultSingBoxSource()
	if m.Store != nil {
		_, _ = m.Store.Load("core_source", &cfg)
	}
	return cfg
}

func (m *Manager) SaveSource(in SingBoxSourceConfig) (SingBoxSourceConfig, error) {
	if in.Channel != "beta" && in.Channel != "offline" {
		in.Channel = "stable"
	}
	if in.OutboundMode != "direct_wan" {
		in.OutboundMode = "strict_proxy"
	}
	in.URL = strings.TrimSpace(in.URL)
	if in.URL == "" {
		in.URL = DefaultSingBoxReleaseAPI
		in.IsCustom = false
	} else {
		u, err := url.Parse(in.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return SingBoxSourceConfig{}, fmt.Errorf("更新源 URL 必须为有效的 http(s) 地址")
		}
		in.IsCustom = in.URL != DefaultSingBoxReleaseAPI || strings.TrimSpace(in.MirrorPrefix) != ""
	}
	if in.SourceType != "custom_url" {
		in.SourceType = "github_release"
	}
	if err := m.Store.Save("core_source", in); err != nil {
		return SingBoxSourceConfig{}, err
	}
	return in, nil
}

func (m *Manager) ResetSource() (SingBoxSourceConfig, error) {
	def := DefaultSingBoxSource()
	if err := m.Store.Save("core_source", def); err != nil {
		return SingBoxSourceConfig{}, err
	}
	return def, nil
}

func (m *Manager) GetRuntimeSettings() PanelSettings {
	cfg := DefaultPanelSettings()
	if m.Store != nil {
		_, _ = m.Store.Load("panel_settings", &cfg)
	}
	return cfg
}

// NormalizeClashAddress accepts only numeric private/loopback hosts and a numeric TCP port.
// localhost is pinned to the loopback address instead of being resolved through DNS.
func NormalizeClashAddress(listen string) (string, error) {
	host, port, err := net.SplitHostPort(strings.TrimSpace(listen))
	if err != nil {
		return "", fmt.Errorf("invalid Clash API listen address")
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return "", fmt.Errorf("invalid Clash API port")
	}
	if host == "localhost" {
		host = "127.0.0.1"
	}
	ip := net.ParseIP(host)
	if ip == nil || (!ip.IsLoopback() && !ip.IsPrivate()) {
		return "", fmt.Errorf("Clash API address must be loopback or private IP")
	}
	return net.JoinHostPort(ip.String(), port), nil
}

func (m *Manager) SaveRuntimeSettings(in PanelSettings) (PanelSettings, error) {
	in.ClashAPIListen = strings.TrimSpace(in.ClashAPIListen)
	if in.ClashAPIListen == "" {
		in.ClashAPIListen = "127.0.0.1:9090"
	}
	listen, err := NormalizeClashAddress(in.ClashAPIListen)
	if err != nil {
		return PanelSettings{}, err
	}
	in.ClashAPIListen = listen
	if in.ClashAPISecret == "***CONFIGURED***" {
		in.ClashAPISecret = m.GetRuntimeSettings().ClashAPISecret
	}
	if in.ClashAPISecret == "__CLEAR__" {
		in.ClashAPISecret = ""
	}
	if in.SingBoxAPIListen != "" {
		in.SingBoxAPIListen = strings.TrimSpace(in.SingBoxAPIListen)
		if strings.HasPrefix(in.SingBoxAPIListen, "0.0.0.0:") || strings.HasPrefix(in.SingBoxAPIListen, "[::]:") || strings.HasPrefix(in.SingBoxAPIListen, ":") {
			return PanelSettings{}, fmt.Errorf("安全边界：sing-box API 禁止监听全网 0.0.0.0")
		}
	}
	if in.DefaultMode != "direct" && in.DefaultMode != "global" {
		in.DefaultMode = "rule"
	}
	if err := m.Store.Save("panel_settings", in); err != nil {
		return PanelSettings{}, err
	}
	return in, nil
}

// ProbeBinary inspects the configured or PATH sing-box binary and reports version & backup availability.
func (m *Manager) ProbeBinary(ctx context.Context, explicitPath string) (present bool, binPath string, version string, hasBackup bool) {
	p := strings.TrimSpace(explicitPath)
	if p == "" {
		p = m.BinaryPath
	}
	if _, err := os.Stat(p); err != nil {
		if lp, lerr := exec.LookPath("sing-box"); lerr == nil {
			p = lp
		} else {
			_, bErr := os.Stat(m.backupBinaryPath())
			return false, p, "", bErr == nil
		}
	}
	_, bErr := os.Stat(p + ".prev")
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, p, "version").CombinedOutput()
	if err != nil {
		return true, p, "", bErr == nil
	}
	firstLine := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	return true, p, firstLine, bErr == nil
}

// VerifySHA256 checks the expected digest before any executable file is written or run.
func VerifySHA256(data []byte, expected string) error {
	expected = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(expected)), "sha256:")
	decoded, err := hex.DecodeString(expected)
	if err != nil || len(decoded) != sha256.Size {
		return fmt.Errorf("缺少有效的预期 SHA256")
	}
	actual := sha256.Sum256(data)
	if !bytes.Equal(actual[:], decoded) {
		return fmt.Errorf("SHA256 校验失败")
	}
	return nil
}

// UpgradeBinaryFromBytes atomically installs a new sing-box binary, verifies `sing-box version`
// (and optional active config check), and automatically rolls back to `.prev` if verification fails.
func (m *Manager) UpgradeBinaryFromBytes(ctx context.Context, newBin []byte, activeConfigPath, expectedSHA256 string) (BinaryUpgradeResult, error) {
	if err := VerifySHA256(newBin, expectedSHA256); err != nil {
		return BinaryUpgradeResult{}, err
	}
	if len(newBin) < 8 {
		return BinaryUpgradeResult{}, fmt.Errorf("内核二进制内容无效或过短")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	target := m.BinaryPath
	backup := m.backupBinaryPath()
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return BinaryUpgradeResult{}, err
	}

	prevExists := false
	var prevVer string
	if curBytes, err := os.ReadFile(target); err == nil && len(curBytes) > 0 {
		_, _, prevVer, _ = m.ProbeBinary(ctx, target)
		if err := os.WriteFile(backup+".tmp", curBytes, 0o755); err != nil {
			return BinaryUpgradeResult{}, fmt.Errorf("备份旧内核失败: %w", err)
		}
		if err := os.Rename(backup+".tmp", backup); err != nil {
			return BinaryUpgradeResult{}, fmt.Errorf("落盘旧内核备份失败: %w", err)
		}
		prevExists = true
	}

	tmp := target + ".new"
	if err := os.WriteFile(tmp, newBin, 0o755); err != nil {
		return BinaryUpgradeResult{}, fmt.Errorf("写入新内核临时文件失败: %w", err)
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return BinaryUpgradeResult{}, fmt.Errorf("原子替换内核失败: %w", err)
	}

	// Verify new binary runs `version` (and `check -c activeConfigPath` if active config exists)
	verifyErr := func() error {
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(cctx, target, "version").CombinedOutput(); err != nil {
			return fmt.Errorf("新内核 version 自检失败: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		if activeConfigPath != "" {
			if _, statErr := os.Stat(activeConfigPath); statErr == nil {
				if out, err := exec.CommandContext(cctx, target, "check", "-c", activeConfigPath).CombinedOutput(); err != nil {
					return fmt.Errorf("新内核无法通过当前生效配置校验: %v (%s)", err, strings.TrimSpace(string(out)))
				}
			}
		}
		return nil
	}()

	if verifyErr != nil {
		rolledBack := false
		if !prevExists {
			if removeErr := os.Remove(target); removeErr != nil {
				verifyErr = fmt.Errorf("%v; 清理未验证首次安装内核失败: %w", verifyErr, removeErr)
			}
		}
		if prevExists {
			if prevBytes, rErr := os.ReadFile(backup); rErr == nil {
				if wErr := os.WriteFile(tmp, prevBytes, 0o755); wErr == nil {
					if renErr := os.Rename(tmp, target); renErr == nil {
						rolledBack = true
					}
				}
			}
		}
		return BinaryUpgradeResult{
			OK:              false,
			RolledBack:      rolledBack,
			CurrentVersion:  prevVer,
			PreviousVersion: prevVer,
			BinaryPath:      target,
			BackupExists:    prevExists,
			Message:         verifyErr.Error(),
		}, verifyErr
	}

	_, _, newVer, hasBak := m.ProbeBinary(ctx, target)
	sum := sha256.Sum256(newBin)
	return BinaryUpgradeResult{
		OK:              true,
		RolledBack:      false,
		CurrentVersion:  newVer,
		PreviousVersion: prevVer,
		BinaryPath:      target,
		BackupExists:    hasBak,
		SHA256:          hex.EncodeToString(sum[:]),
		Message:         fmt.Sprintf("sing-box 内核已升级至 %s", newVer),
	}, nil
}

// RollbackBinary atomically restores the backed-up `.prev` sing-box binary.
func (m *Manager) RollbackBinary(ctx context.Context) (BinaryUpgradeResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	target := m.BinaryPath
	backup := m.backupBinaryPath()
	prevBytes, err := os.ReadFile(backup)
	if err != nil || len(prevBytes) == 0 {
		return BinaryUpgradeResult{}, fmt.Errorf("暂无可回滚的上一版本内核备份")
	}

	tmp := target + ".rb"
	if err := os.WriteFile(tmp, prevBytes, 0o755); err != nil {
		return BinaryUpgradeResult{}, err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return BinaryUpgradeResult{}, err
	}
	_, _, curVer, hasBak := m.ProbeBinary(ctx, target)
	sum := sha256.Sum256(prevBytes)
	return BinaryUpgradeResult{
		OK:             true,
		RolledBack:     true,
		CurrentVersion: curVer,
		BinaryPath:     target,
		BackupExists:   hasBak,
		SHA256:         hex.EncodeToString(sum[:]),
		Message:        fmt.Sprintf("已回滚至上一版本内核：%s", curVer),
	}, nil
}

// ReleaseInfo describes a resolved upstream sing-box release artifact.
type ReleaseInfo struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name,omitempty"`
	Prerelease  bool   `json:"prerelease"`
	PublishedAt string `json:"published_at,omitempty"`
	AssetName   string `json:"asset_name"`
	DownloadURL string `json:"download_url"`
	AssetSize   int64  `json:"asset_size,omitempty"`
	AssetDigest string `json:"asset_digest,omitempty"`
	Channel     string `json:"channel"`
}

type ghReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
}

type ghRelease struct {
	TagName     string           `json:"tag_name"`
	Name        string           `json:"name"`
	Draft       bool             `json:"draft"`
	Prerelease  bool             `json:"prerelease"`
	PublishedAt string           `json:"published_at"`
	Assets      []ghReleaseAsset `json:"assets"`
}

func (m *Manager) buildSourceClient(src SingBoxSourceConfig, explicitProxyURL string, timeout time.Duration) (*http.Client, error) {
	proxyURL := strings.TrimSpace(explicitProxyURL)
	if src.OutboundMode == "strict_proxy" && proxyURL == "" {
		proxyURL = "http://127.0.0.1:7890"
	}
	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     src.OutboundMode,
		ProxyURL: proxyURL,
	}, timeout)
	if err != nil {
		return nil, fmt.Errorf("出站策略 %s 不可用（拒绝降级）: %w", src.OutboundMode, err)
	}
	return client, nil
}

func applyMirrorPrefix(rawURL, mirrorPrefix string) string {
	mp := strings.TrimSpace(mirrorPrefix)
	if mp == "" || strings.HasPrefix(rawURL, mp) {
		return rawURL
	}
	if !strings.HasSuffix(mp, "/") {
		mp += "/"
	}
	return mp + rawURL
}

func pickLinuxAMD64Asset(assets []ghReleaseAsset) *ghReleaseAsset {
	var fallback *ghReleaseAsset
	for i := range assets {
		name := strings.ToLower(assets[i].Name)
		if !strings.Contains(name, "linux-amd64") || !strings.HasSuffix(name, ".tar.gz") {
			continue
		}
		if strings.Contains(name, "musl") || strings.Contains(name, "legacy") || strings.Contains(name, "v3") {
			if fallback == nil {
				fallback = &assets[i]
			}
			continue
		}
		return &assets[i]
	}
	return fallback
}

// CheckLatestRelease queries the configured sing-box release source using strict outbound isolation.
func trustedReleaseURL(u *url.URL) bool {
	if u == nil || u.User != nil || u.Hostname() == "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	ip := net.ParseIP(u.Hostname())
	return u.Scheme == "http" && ip != nil && ip.IsLoopback()
}

func (m *Manager) CheckLatestRelease(ctx context.Context, explicitProxyURL string) (ReleaseInfo, error) {
	src := m.GetSource()
	if src.Channel == "offline" {
		return ReleaseInfo{}, fmt.Errorf("当前更新通道为仅离线安装，请切换为稳定版或测试版后再在线检查")
	}
	client, err := m.buildSourceClient(src, explicitProxyURL, 20*time.Second)
	if err != nil {
		return ReleaseInfo{}, err
	}

	reqURL := strings.TrimSpace(src.URL)
	if reqURL == "" {
		reqURL = DefaultSingBoxReleaseAPI
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return ReleaseInfo{}, err
	}
	if !trustedReleaseURL(req.URL) {
		return ReleaseInfo{}, fmt.Errorf("更新源必须使用 HTTPS 或显式本机地址")
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "NexProxy/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return ReleaseInfo{}, fmt.Errorf("检查最新内核版本失败: %w", err)
	}
	defer resp.Body.Close()
	if !trustedReleaseURL(resp.Request.URL) {
		return ReleaseInfo{}, fmt.Errorf("不可信的更新源重定向")
	}
	if resp.StatusCode != http.StatusOK {
		return ReleaseInfo{}, fmt.Errorf("更新源返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return ReleaseInfo{}, err
	}

	var releases []ghRelease
	if err := json.Unmarshal(body, &releases); err != nil {
		var single ghRelease
		if err2 := json.Unmarshal(body, &single); err2 != nil || single.TagName == "" {
			return ReleaseInfo{}, fmt.Errorf("无法解析更新源 JSON: %w", err)
		}
		releases = []ghRelease{single}
	}

	for _, rel := range releases {
		if rel.Draft {
			continue
		}
		if src.Channel == "stable" && rel.Prerelease {
			continue
		}
		asset := pickLinuxAMD64Asset(rel.Assets)
		if asset == nil {
			continue
		}
		return ReleaseInfo{
			TagName:     rel.TagName,
			Name:        rel.Name,
			Prerelease:  rel.Prerelease,
			PublishedAt: rel.PublishedAt,
			AssetName:   asset.Name,
			DownloadURL: applyMirrorPrefix(asset.BrowserDownloadURL, src.MirrorPrefix),
			AssetSize:   asset.Size,
			AssetDigest: asset.Digest,
			Channel:     src.Channel,
		}, nil
	}
	return ReleaseInfo{}, fmt.Errorf("未在更新源中找到适用于 linux-amd64 的 %s 通道发行包", src.Channel)
}

func extractSingBoxFromTarGz(raw []byte) ([]byte, error) {
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("解压 gzip 失败: %w", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("解析 tar 归档失败: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if filepath.Base(hdr.Name) == "sing-box" {
			data, err := io.ReadAll(io.LimitReader(tr, 128<<20))
			if err != nil {
				return nil, err
			}
			if len(data) == 0 {
				return nil, fmt.Errorf("归档中的 sing-box 二进制为空")
			}
			return data, nil
		}
	}
	return nil, fmt.Errorf("归档中未找到 sing-box 可执行文件")
}

// UpgradeOnline checks the latest release, downloads the linux-amd64 tarball via strict outbound
// isolation, extracts sing-box, and atomically upgrades with verification & auto-rollback.
func (m *Manager) UpgradeOnline(ctx context.Context, activeConfigPath, explicitProxyURL string) (BinaryUpgradeResult, ReleaseInfo, error) {
	rel, err := m.CheckLatestRelease(ctx, explicitProxyURL)
	if err != nil {
		return BinaryUpgradeResult{}, ReleaseInfo{}, err
	}
	digest := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(rel.AssetDigest)), "sha256:")
	decoded, digestErr := hex.DecodeString(digest)
	if digestErr != nil || len(decoded) != sha256.Size {
		return BinaryUpgradeResult{}, rel, fmt.Errorf("发行包缺少可信 SHA256，已拒绝升级")
	}
	src := m.GetSource()
	client, err := m.buildSourceClient(src, explicitProxyURL, 120*time.Second)
	if err != nil {
		return BinaryUpgradeResult{}, rel, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.DownloadURL, nil)
	if err != nil {
		return BinaryUpgradeResult{}, rel, err
	}
	if !trustedReleaseURL(req.URL) {
		return BinaryUpgradeResult{}, rel, fmt.Errorf("下载地址必须使用 HTTPS 或显式本机地址")
	}
	req.Header.Set("User-Agent", "NexProxy/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return BinaryUpgradeResult{}, rel, fmt.Errorf("下载内核发行包失败: %w", err)
	}
	defer resp.Body.Close()
	if !trustedReleaseURL(resp.Request.URL) {
		return BinaryUpgradeResult{}, rel, fmt.Errorf("不可信的下载重定向")
	}
	if resp.StatusCode != http.StatusOK {
		return BinaryUpgradeResult{}, rel, fmt.Errorf("下载内核返回 HTTP %d", resp.StatusCode)
	}
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 128<<20))
	if err != nil || len(payload) == 0 {
		return BinaryUpgradeResult{}, rel, fmt.Errorf("内核发行包读取失败或为空")
	}

	if err := VerifySHA256(payload, rel.AssetDigest); err != nil {
		return BinaryUpgradeResult{}, rel, err
	}
	var binBytes []byte
	if strings.HasSuffix(strings.ToLower(rel.AssetName), ".tar.gz") || strings.HasSuffix(strings.ToLower(rel.DownloadURL), ".tgz") {
		binBytes, err = extractSingBoxFromTarGz(payload)
		if err != nil {
			return BinaryUpgradeResult{}, rel, err
		}
	} else {
		binBytes = payload
	}

	binDigest := sha256.Sum256(binBytes)
	res, err := m.UpgradeBinaryFromBytes(ctx, binBytes, activeConfigPath, hex.EncodeToString(binDigest[:]))
	return res, rel, err
}

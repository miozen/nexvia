package coremgr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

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
		SingBoxAPIEnabled: false,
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

func (m *Manager) SaveRuntimeSettings(in PanelSettings) (PanelSettings, error) {
	in.ClashAPIListen = strings.TrimSpace(in.ClashAPIListen)
	if in.ClashAPIListen == "" {
		in.ClashAPIListen = "127.0.0.1:9090"
	}
	if strings.HasPrefix(in.ClashAPIListen, "0.0.0.0:") || strings.HasPrefix(in.ClashAPIListen, "[::]:") || strings.HasPrefix(in.ClashAPIListen, ":") {
		return PanelSettings{}, fmt.Errorf("安全边界：控制面板接口禁止监听全网 0.0.0.0，请绑定 127.0.0.1 或内网管理 IP")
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

// UpgradeBinaryFromBytes atomically installs a new sing-box binary, verifies `sing-box version`
// (and optional active config check), and automatically rolls back to `.prev` if verification fails.
func (m *Manager) UpgradeBinaryFromBytes(ctx context.Context, newBin []byte, activeConfigPath string) (BinaryUpgradeResult, error) {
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

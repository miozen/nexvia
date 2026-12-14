package components

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/store"
)

// ComponentConfig holds persisted per-component settings for SYS-03/04, DNS-02, EXT-01..03.
type ComponentConfig struct {
	Enabled         bool              `json:"enabled"`
	RuntimeOutbound OutboundPolicy    `json:"runtime_outbound"`
	UpdaterOutbound OutboundPolicy    `json:"updater_outbound"`
	Settings        map[string]string `json:"settings,omitempty"`
}

// PersistedComponentsState stores user-configured component settings and outbound policies.
type PersistedComponentsState struct {
	Configs map[string]ComponentConfig `json:"configs"`
}

// HostExecutor manages real host probing, config rendering, sysctl/dpkg/systemd execution.
type HostExecutor struct {
	StateDir     string
	ConfigDir    string // e.g. /etc/nexvia/components
	SysctlPath   string // e.g. /etc/sysctl.d/99-nexvia-docker.conf
	LocalRepoDir string // e.g. /var/lib/nexvia/local-repo
	CacheDir     string // e.g. /var/cache/nexvia/components
	OmniaSocket  string
	ApplySystem  bool
	Manager      *Manager
}

func NewHostExecutor(stateDir string, applySystem bool) *HostExecutor {
	return &HostExecutor{
		StateDir:     stateDir,
		ConfigDir:    "/etc/nexvia/components",
		SysctlPath:   "/etc/sysctl.d/99-nexvia-docker.conf",
		LocalRepoDir: "/var/lib/nexvia/local-repo",
		CacheDir:     "/var/cache/nexvia/components",
		OmniaSocket:  contract.OmniaSocketPath,
		ApplySystem:  applySystem,
		Manager:      NewManager(),
	}
}

func (e *HostExecutor) statePath() string {
	return filepath.Join(e.StateDir, "components_state.json")
}

func (e *HostExecutor) LoadState() PersistedComponentsState {
	b, err := os.ReadFile(e.statePath())
	if err != nil {
		return PersistedComponentsState{Configs: map[string]ComponentConfig{}}
	}
	var st PersistedComponentsState
	if err := json.Unmarshal(b, &st); err != nil || st.Configs == nil {
		return PersistedComponentsState{Configs: map[string]ComponentConfig{}}
	}
	return st
}

func (e *HostExecutor) SaveState(st PersistedComponentsState) error {
	if st.Configs == nil {
		st.Configs = map[string]ComponentConfig{}
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(e.statePath(), b, 0o600)
}

// ComponentStatusView combines catalog metadata, persisted config, and real OS probe status.
type ComponentStatusView struct {
	ComponentRecord
	Settings     map[string]string `json:"settings,omitempty"`
	SystemdUnit  string            `json:"systemd_unit,omitempty"`
	DebianPkg    string            `json:"debian_pkg,omitempty"`
	ProbeDetail  string            `json:"probe_detail,omitempty"`
	CGNATWarning bool              `json:"cgnat_warning,omitempty"`
}

func componentSystemMeta(id string) (pkgName, unitName string) {
	switch id {
	case "omnia":
		return "nexvia-omnia", "nexvia-omnia.service"
	case "docker":
		return "docker.io", "docker.service"
	case "cloudflared":
		return "cloudflared", "cloudflared.service"
	case "ddns":
		return "ddns-go", "ddns-go.service"
	case "paopaodns":
		return "nexvia-paopaodns", "nexvia-paopaodns.service"
	case "substore":
		return "nexvia-substore", "nexvia-substore.service"
	default:
		return "", ""
	}
}

func probeDpkgVersion(ctx context.Context, pkg string) (bool, string) {
	if pkg == "" {
		return false, ""
	}
	bin, err := exec.LookPath("dpkg-query")
	if err != nil {
		return false, ""
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "-W", "-f=${Status}|${Version}", pkg).CombinedOutput()
	if err != nil {
		return false, ""
	}
	parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 2)
	if len(parts) == 2 && strings.Contains(parts[0], "install ok installed") {
		return true, parts[1]
	}
	return false, ""
}

func probeSystemdActive(ctx context.Context, unit string) string {
	if unit == "" {
		return ""
	}
	bin, err := exec.LookPath("systemctl")
	if err != nil {
		return ""
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(cctx, bin, "is-active", unit).CombinedOutput()
	return strings.TrimSpace(string(out))
}

// ListWithProbe returns real OS-probed component statuses merged with persisted configs.
func (e *HostExecutor) ListWithProbe(ctx context.Context) []ComponentStatusView {
	st := e.LoadState()
	base := e.Manager.List()
	out := make([]ComponentStatusView, 0, len(base))

	for _, rec := range base {
		pkg, unit := componentSystemMeta(rec.ID)
		view := ComponentStatusView{
			ComponentRecord: rec,
			SystemdUnit:     unit,
			DebianPkg:       pkg,
			Settings:        map[string]string{},
		}
		if cfg, ok := st.Configs[rec.ID]; ok {
			if cfg.RuntimeOutbound.Mode != "" {
				view.RuntimeOutbound = cfg.RuntimeOutbound
			}
			if cfg.UpdaterOutbound.Mode != "" {
				view.UpdaterOutbound = cfg.UpdaterOutbound
			}
			for k, v := range cfg.Settings {
				// Mask sensitive tokens/secrets in read responses
				lower := strings.ToLower(k)
				if strings.Contains(lower, "token") || strings.Contains(lower, "secret") || strings.Contains(lower, "password") {
					if v != "" {
						view.Settings[k] = "***CONFIGURED***"
					}
				} else {
					view.Settings[k] = v
				}
			}
		}

		// Real OS probe
		installed, ver := probeDpkgVersion(ctx, pkg)
		if installed {
			view.Installed = true
			view.Version = ver
			view.State = StateStopped
			view.ProbeDetail = "dpkg installed " + ver
		}
		if rec.ID == "omnia" {
			sock := e.OmniaSocket
			if sock == "" {
				sock = contract.OmniaSocketPath
			}
			if _, err := os.Stat(sock); err == nil {
				view.Installed = true
				view.State = StateRunning
				view.ProbeDetail = "UDS active: " + sock
			}
		} else if unit != "" {
			if act := probeSystemdActive(ctx, unit); act == "active" {
				view.Installed = true
				view.State = StateRunning
				view.ProbeDetail = "systemd active"
			}
		}
		if rec.ID == "ddns" {
			if wanIP := view.Settings["detected_wan_ip"]; wanIP != "" && IsCGNAT(wanIP) {
				view.CGNATWarning = true
			}
		}
		out = append(out, view)
	}
	return out
}

// Configure persists component settings & outbound policies, and writes real Linux config/sysctl files.
func (e *HostExecutor) Configure(ctx context.Context, id string, cfg ComponentConfig) (map[string]any, error) {
	if _, unit := componentSystemMeta(id); unit == "" {
		return nil, fmt.Errorf("unknown component %q", id)
	}
	if cfg.RuntimeOutbound.Mode != "" && cfg.RuntimeOutbound.Mode != OutboundDirectWAN && cfg.RuntimeOutbound.Mode != OutboundStrictProxy {
		return nil, fmt.Errorf("invalid runtime_outbound mode %q", cfg.RuntimeOutbound.Mode)
	}
	if cfg.UpdaterOutbound.Mode != "" && cfg.UpdaterOutbound.Mode != OutboundDirectWAN && cfg.UpdaterOutbound.Mode != OutboundStrictProxy {
		return nil, fmt.Errorf("invalid updater_outbound mode %q", cfg.UpdaterOutbound.Mode)
	}

	st := e.LoadState()
	prev := st.Configs[id]
	if cfg.RuntimeOutbound.Mode == "" {
		cfg.RuntimeOutbound = prev.RuntimeOutbound
	}
	if cfg.UpdaterOutbound.Mode == "" {
		cfg.UpdaterOutbound = prev.UpdaterOutbound
	}
	mergedSettings := map[string]string{}
	for k, v := range prev.Settings {
		mergedSettings[k] = v
	}
	for k, v := range cfg.Settings {
		if v != "***CONFIGURED***" {
			mergedSettings[k] = v
		}
	}
	cfg.Settings = mergedSettings
	st.Configs[id] = cfg
	if err := e.SaveState(st); err != nil {
		return nil, err
	}

	writtenFiles := []string{}
	if e.ApplySystem {
		cfgPath := filepath.Join(e.ConfigDir, id+".json")
		raw, _ := json.MarshalIndent(cfg, "", "  ")
		if err := store.AtomicWriteFile(cfgPath, raw, 0o600); err != nil {
			return nil, fmt.Errorf("write component config %s: %w", cfgPath, err)
		}
		writtenFiles = append(writtenFiles, cfgPath)

		// SYS-04 Docker governance: enforce net.bridge.bridge-nf-call-iptables=0 for Hairpin/LAN isolation
		if id == "docker" {
			sysctlContent := "# Managed by Nexvia SYS-04 Docker Governance\nnet.bridge.bridge-nf-call-iptables = 0\nnet.bridge.bridge-nf-call-ip6tables = 0\n"
			if err := store.AtomicWriteFile(e.SysctlPath, []byte(sysctlContent), 0o644); err != nil {
				return nil, fmt.Errorf("write docker sysctl: %w", err)
			}
			writtenFiles = append(writtenFiles, e.SysctlPath)
			if bin, err := exec.LookPath("sysctl"); err == nil {
				_, _ = exec.CommandContext(ctx, bin, "-p", e.SysctlPath).CombinedOutput()
			}
		}
	}

	res := map[string]any{
		"id":            id,
		"saved":         true,
		"written_files": writtenFiles,
	}
	if id == "ddns" {
		if ip := cfg.Settings["detected_wan_ip"]; ip != "" {
			res["cgnat_warning"] = IsCGNAT(ip)
		}
	}
	return res, nil
}

// InstallFromLocalRepo installs a component DEB from local repo after disk headroom check & cleans cache.
func (e *HostExecutor) InstallFromLocalRepo(ctx context.Context, id string, freeMiB int64) (map[string]any, error) {
	if freeMiB < MinFreeSpaceMiB {
		return nil, fmt.Errorf("insufficient disk space: %d MiB free < %d MiB required (J4125 16GB guard)", freeMiB, MinFreeSpaceMiB)
	}
	pkg, _ := componentSystemMeta(id)
	if pkg == "" {
		return nil, fmt.Errorf("unknown component %q", id)
	}
	// Search local repo for matching .deb
	matches, _ := filepath.Glob(filepath.Join(e.LocalRepoDir, pkg+"*.deb"))
	if len(matches) == 0 {
		return nil, fmt.Errorf("local package for %s (%s*.deb) not found in %s; attach offline repo or run apt-get on target host", id, pkg, e.LocalRepoDir)
	}
	debPath := matches[0]
	bin, err := exec.LookPath("dpkg")
	if err != nil {
		return nil, errors.New("dpkg binary not found on host")
	}
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "-i", debPath).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("dpkg -i %s failed: %s", filepath.Base(debPath), strings.TrimSpace(string(out)))
	}
	_ = CleanInstallCache(e.CacheDir)
	return map[string]any{"id": id, "installed": true, "deb": filepath.Base(debPath), "cache_cleaned": true}, nil
}

// UninstallComponent removes a component package via dpkg and cleans its staging cache.
func (e *HostExecutor) UninstallComponent(ctx context.Context, id string) (map[string]any, error) {
	pkg, _ := componentSystemMeta(id)
	if pkg == "" {
		return nil, fmt.Errorf("unknown component %q", id)
	}
	installed, _ := probeDpkgVersion(ctx, pkg)
	if !installed {
		return map[string]any{"id": id, "uninstalled": true, "note": "package not installed"}, nil
	}
	bin, err := exec.LookPath("dpkg")
	if err != nil {
		return nil, errors.New("dpkg binary not found on host")
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "-r", pkg).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("dpkg -r %s failed: %s", pkg, strings.TrimSpace(string(out)))
	}
	_ = CleanInstallCache(e.CacheDir)
	return map[string]any{"id": id, "uninstalled": true, "cache_cleaned": true}, nil
}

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
	"github.com/miozen/nexvia/internal/ipc"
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
		lower := strings.ToLower(k)
		isSecret := strings.Contains(lower, "token") || strings.Contains(lower, "secret") || strings.Contains(lower, "password")
		// L05: Never overwrite existing secrets with placeholder or empty form string
		if v == "***CONFIGURED***" || (isSecret && strings.TrimSpace(v) == "") {
			continue
		}
		mergedSettings[k] = v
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

		// L05: Component-specific native adapter artifacts (consumed by systemd EnvironmentFile / daemon)
		if envContent := renderComponentNativeEnv(id, cfg); envContent != "" {
			envPath := filepath.Join(e.ConfigDir, id+".env")
			if err := store.AtomicWriteFile(envPath, []byte(envContent), 0o600); err != nil {
				return nil, fmt.Errorf("write component env %s: %w", envPath, err)
			}
			writtenFiles = append(writtenFiles, envPath)
		}

		// SYS-04 Docker governance: enforce net.bridge.bridge-nf-call-iptables=0 for Hairpin/LAN isolation
		if id == "docker" {
			sysctlContent := "# Managed by Nexvia SYS-04 Docker Governance\nnet.bridge.bridge-nf-call-iptables = 0\nnet.bridge.bridge-nf-call-ip6tables = 0\n"
			if err := store.AtomicWriteFile(e.SysctlPath, []byte(sysctlContent), 0o644); err != nil {
				return nil, fmt.Errorf("write docker sysctl: %w", err)
			}
			writtenFiles = append(writtenFiles, e.SysctlPath)
			if bin, err := exec.LookPath("sysctl"); err == nil {
				if out, err := exec.CommandContext(ctx, bin, "-p", e.SysctlPath).CombinedOutput(); err != nil {
					if !strings.Contains(string(out), "bridge-nf-call") {
						return nil, fmt.Errorf("apply docker sysctl failed: %w: %s", err, strings.TrimSpace(string(out)))
					}
				}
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

func renderComponentNativeEnv(id string, cfg ComponentConfig) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Managed by Nexvia L05 adapter (%s)\n", id)
	fmt.Fprintf(&b, "NEXVIA_RUNTIME_OUTBOUND=%s\n", cfg.RuntimeOutbound.Mode)
	fmt.Fprintf(&b, "NEXVIA_UPDATER_OUTBOUND=%s\n", cfg.UpdaterOutbound.Mode)
	if cfg.RuntimeOutbound.TargetWAN != "" {
		fmt.Fprintf(&b, "NEXVIA_RUNTIME_WAN=%s\n", cfg.RuntimeOutbound.TargetWAN)
	}
	switch id {
	case "paopaodns":
		b.WriteString("PAOPAODNS_LISTEN=127.0.0.1:5353\n")
		if v := cfg.Settings["upstream_dns"]; v != "" {
			fmt.Fprintf(&b, "PAOPAODNS_UPSTREAM=%s\n", v)
		}
	case "substore":
		b.WriteString("SUB_STORE_BACKEND_HOST=127.0.0.1\nSUB_STORE_BACKEND_PORT=3001\n")
	case "cloudflared":
		if v := cfg.Settings["tunnel_token"]; v != "" {
			fmt.Fprintf(&b, "TUNNEL_TOKEN=%s\n", v)
		}
	case "ddns":
		b.WriteString("DDNS_LISTEN=127.0.0.1:9876\n")
		if v := cfg.Settings["provider"]; v != "" {
			fmt.Fprintf(&b, "DDNS_PROVIDER=%s\n", v)
		}
	case "docker":
		b.WriteString("DOCKER_BRIDGE_NF_CALL_IPTABLES=0\n")
	default:
		return ""
	}
	return b.String()
}

// ResolveTaskOutbound enforces L04 runtime/updater outbound policy before task execution.
// When strict_proxy is selected and Omnia proxy is uninstalled or unhealthy, it FAILS CLOSED
// and NEVER silently falls back to direct_wan.
func (e *HostExecutor) ResolveTaskOutbound(ctx context.Context, id string, isUpdater bool) (OutboundPolicy, ComponentState, error) {
	if _, unit := componentSystemMeta(id); unit == "" {
		return OutboundPolicy{}, StateFailed, fmt.Errorf("unknown component %q", id)
	}
	st := e.LoadState()
	pol := OutboundPolicy{Mode: OutboundDirectWAN}
	for _, rec := range e.Manager.List() {
		if rec.ID == id {
			if isUpdater {
				pol = rec.UpdaterOutbound
			} else {
				pol = rec.RuntimeOutbound
			}
			break
		}
	}
	if cfg, ok := st.Configs[id]; ok {
		if isUpdater && cfg.UpdaterOutbound.Mode != "" {
			pol = cfg.UpdaterOutbound
		} else if !isUpdater && cfg.RuntimeOutbound.Mode != "" {
			pol = cfg.RuntimeOutbound
		}
	}
	if pol.Mode != OutboundStrictProxy {
		return pol, StateRunning, nil
	}
	sock := e.OmniaSocket
	if sock == "" {
		sock = contract.OmniaSocketPath
	}
	if _, err := os.Stat(sock); err != nil {
		return pol, StatePendingConfig, fmt.Errorf("strict_proxy_unavailable: Omnia proxy not installed (zero silent direct fallback for %s)", id)
	}
	resp, err := ipc.Call(sock, ipc.Request{Action: "health"}, 2*time.Second)
	if err != nil || !resp.OK {
		return pol, StateFailed, fmt.Errorf("strict_proxy_unavailable: Omnia proxy unhealthy (refusing silent downgrade to direct for %s)", id)
	}
	var hr contract.HealthReport
	if err := json.Unmarshal(resp.Data, &hr); err != nil || !hr.Running {
		return pol, StateFailed, fmt.Errorf("strict_proxy_unavailable: Omnia sing-box not running (refusing silent downgrade to direct for %s)", id)
	}
	return pol, StateRunning, nil
}

// ControlService executes real systemd start/stop/restart for an installed optional component (L05).
func (e *HostExecutor) ControlService(ctx context.Context, id, action string) (map[string]any, error) {
	_, unit := componentSystemMeta(id)
	if unit == "" {
		return nil, fmt.Errorf("unknown component %q", id)
	}
	if action != "start" && action != "stop" && action != "restart" {
		return nil, fmt.Errorf("invalid service action %q (allowed: start, stop, restart)", action)
	}
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return nil, fmt.Errorf("systemd is not running as PID 1; cannot %s %s", action, unit)
	}
	bin, err := exec.LookPath("systemctl")
	if err != nil {
		return nil, errors.New("systemctl binary not found")
	}
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, action, unit).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("systemctl %s %s failed: %s", action, unit, strings.TrimSpace(string(out)))
	}
	active := probeSystemdActive(ctx, unit)
	return map[string]any{
		"id":           id,
		"unit":         unit,
		"action":       action,
		"active_state": active,
	}, nil
}

// InstallFromLocalRepo installs a component DEB from local repo after disk headroom check & cleans cache.
func (e *HostExecutor) InstallFromLocalRepo(ctx context.Context, id string, freeMiB int64) (map[string]any, error) {
	if freeMiB < MinFreeSpaceMiB {
		return nil, fmt.Errorf("insufficient disk space: %d MiB free < %d MiB required (storage headroom guard)", freeMiB, MinFreeSpaceMiB)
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
	cacheErr := CleanInstallCache(e.CacheDir)
	res := map[string]any{"id": id, "installed": true, "deb": filepath.Base(debPath), "cache_cleaned": cacheErr == nil}
	if cacheErr != nil {
		res["cache_error"] = cacheErr.Error()
	}
	return res, nil
}

// UninstallComponent checks dependent components, stops systemd unit, removes DEB, and cleans staging cache (L05).
func (e *HostExecutor) UninstallComponent(ctx context.Context, id string) (map[string]any, error) {
	pkg, unit := componentSystemMeta(id)
	if pkg == "" {
		return nil, fmt.Errorf("unknown component %q", id)
	}
	// L05: Prevent removing docker while container-based components are still installed
	if id == "docker" {
		for _, depID := range []string{"paopaodns", "substore"} {
			depPkg, _ := componentSystemMeta(depID)
			if depInst, _ := probeDpkgVersion(ctx, depPkg); depInst {
				return nil, fmt.Errorf("component_dependency_conflict: cannot uninstall docker while %s is installed", depID)
			}
		}
	}
	installed, _ := probeDpkgVersion(ctx, pkg)
	if !installed {
		return map[string]any{"id": id, "uninstalled": true, "note": "package not installed"}, nil
	}
	if unit != "" {
		if _, err := os.Stat("/run/systemd/system"); err == nil {
			if sysBin, err := exec.LookPath("systemctl"); err == nil {
				_, _ = exec.CommandContext(ctx, sysBin, "disable", "--now", unit).CombinedOutput()
			}
		}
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
	cacheErr := CleanInstallCache(e.CacheDir)
	res := map[string]any{"id": id, "uninstalled": true, "cache_cleaned": cacheErr == nil}
	if cacheErr != nil {
		res["cache_error"] = cacheErr.Error()
	}
	return res, nil
}

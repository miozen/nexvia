package components

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	DisplayName     *string           `json:"display_name,omitempty"`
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
	DefaultDisplayName string            `json:"default_display_name,omitempty"`
	CustomDisplayName  string            `json:"custom_display_name,omitempty"`
	Settings           map[string]string `json:"settings,omitempty"`
	SystemdUnit        string            `json:"systemd_unit,omitempty"`
	DebianPkg          string            `json:"debian_pkg,omitempty"`
	ProbeDetail        string            `json:"probe_detail,omitempty"`
	CGNATWarning       bool              `json:"cgnat_warning,omitempty"`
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
			ComponentRecord:    rec,
			DefaultDisplayName: rec.DisplayName,
			SystemdUnit:        unit,
			DebianPkg:          pkg,
			Settings:           map[string]string{},
		}
		if cfg, ok := st.Configs[rec.ID]; ok {
			if cfg.DisplayName != nil {
				if custom := strings.TrimSpace(*cfg.DisplayName); custom != "" {
					view.CustomDisplayName = custom
					view.DisplayName = custom
				}
			}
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
	if cfg.DisplayName == nil {
		cfg.DisplayName = prev.DisplayName
	} else {
		trimmed := strings.TrimSpace(*cfg.DisplayName)
		if len([]rune(trimmed)) > 48 {
			return nil, fmt.Errorf("custom display_name exceeds 48 characters")
		}
		if trimmed == "" {
			cfg.DisplayName = nil
		} else {
			cfg.DisplayName = &trimmed
		}
	}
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

// CheckStorageHeadroom enforces I05/D81 generic storage governance across BOTH / and /var mounts,
// accounting for unpack/rollback peak write headroom (freeMiB - peakMiB >= MinFreeSpaceMiB).
func CheckStorageHeadroom(rootFreeMiB, varFreeMiB, requiredPeakMiB int64) error {
	if requiredPeakMiB < 0 {
		requiredPeakMiB = 0
	}
	if rootFreeMiB-requiredPeakMiB < MinFreeSpaceMiB {
		return fmt.Errorf("insufficient root (/) disk headroom: %d MiB free - %d MiB peak < %d MiB required", rootFreeMiB, requiredPeakMiB, MinFreeSpaceMiB)
	}
	if varFreeMiB > 0 && varFreeMiB-requiredPeakMiB < MinFreeSpaceMiB {
		return fmt.Errorf("insufficient /var disk headroom: %d MiB free - %d MiB peak < %d MiB required", varFreeMiB, requiredPeakMiB, MinFreeSpaceMiB)
	}
	return nil
}

// ResolveVerifiedLocalDeb locates a package .deb in repoDir and verifies its SHA256 against
// repo-manifest.json when present (I01: refuses tampered or unlisted artifacts).
func ResolveVerifiedLocalDeb(repoDir, pkg string) (string, string, error) {
	manPath := filepath.Join(repoDir, "repo-manifest.json")
	if _, err := os.Stat(manPath); err != nil {
		// Also check parent dir (e.g. /opt/nexvia-repo/repo-manifest.json when repoDir is pool/)
		alt := filepath.Join(filepath.Dir(repoDir), "repo-manifest.json")
		if _, err2 := os.Stat(alt); err2 == nil {
			manPath = alt
		}
	}
	if rawMan, err := os.ReadFile(manPath); err == nil {
		var man struct {
			Artifacts []struct {
				Package  string `json:"package"`
				Filename string `json:"filename"`
				SHA256   string `json:"sha256"`
			} `json:"artifacts"`
		}
		if err := json.Unmarshal(rawMan, &man); err != nil {
			return "", "", fmt.Errorf("corrupt repo-manifest.json: %w", err)
		}
		for _, a := range man.Artifacts {
			if a.Package == pkg {
				cand := filepath.Join(filepath.Dir(manPath), a.Filename)
				if _, err := os.Stat(cand); err != nil {
					cand = filepath.Join(repoDir, filepath.Base(a.Filename))
				}
				rawDeb, err := os.ReadFile(cand)
				if err != nil {
					return "", "", fmt.Errorf("manifest artifact %s missing: %w", cand, err)
				}
				sum := sha256.Sum256(rawDeb)
				got := hex.EncodeToString(sum[:])
				if got != a.SHA256 {
					return "", "", fmt.Errorf("I01 sha256_mismatch for %s: got %s, manifest expects %s", pkg, got, a.SHA256)
				}
				return cand, got, nil
			}
		}
		return "", "", fmt.Errorf("I01 package %q not listed in %s", pkg, manPath)
	}

	// Fallback when no manifest exists (e.g. ad-hoc staging dir): require exact single match
	matches, _ := filepath.Glob(filepath.Join(repoDir, pkg+"_*.deb"))
	if len(matches) == 0 {
		return "", "", fmt.Errorf("local package for %s not found in %s", pkg, repoDir)
	}
	if len(matches) > 1 {
		return "", "", fmt.Errorf("ambiguous local packages for %s in %s (provide repo-manifest.json)", pkg, repoDir)
	}
	rawDeb, err := os.ReadFile(matches[0])
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(rawDeb)
	return matches[0], hex.EncodeToString(sum[:]), nil
}

// InstallFromLocalRepo installs a component DEB from local repo after dual-mount storage & SHA256 checks (I01/I05).
func (e *HostExecutor) InstallFromLocalRepo(ctx context.Context, id string, freeMiB int64) (map[string]any, error) {
	return e.InstallFromLocalRepoWithVar(ctx, id, freeMiB, 0)
}

func (e *HostExecutor) InstallFromLocalRepoWithVar(ctx context.Context, id string, rootFreeMiB, varFreeMiB int64) (map[string]any, error) {
	pkg, _ := componentSystemMeta(id)
	if pkg == "" {
		return nil, fmt.Errorf("unknown component %q", id)
	}
	debPath, debSHA, err := ResolveVerifiedLocalDeb(e.LocalRepoDir, pkg)
	if err != nil {
		return nil, err
	}
	// Estimate peak unpack + rollback overhead as 3x deb size (min 32 MiB)
	var peakMiB int64 = 32
	if fi, err := os.Stat(debPath); err == nil {
		est := (fi.Size() * 3) / (1024 * 1024)
		if est > peakMiB {
			peakMiB = est
		}
	}
	if err := CheckStorageHeadroom(rootFreeMiB, varFreeMiB, peakMiB); err != nil {
		return nil, err
	}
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
	res := map[string]any{"id": id, "installed": true, "deb": filepath.Base(debPath), "sha256": debSHA, "cache_cleaned": cacheErr == nil}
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

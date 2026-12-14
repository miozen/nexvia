// Command nexvia-ctl is Nexvia's privileged base-network control daemon.
// It listens on a 0660 Unix Domain Socket, enforces kernel SO_PEERCRED identity
// (UID/GID whitelist) and strict action whitelisting, commits authoritative
// BaseConfig to SQLite WAL, applies real Debian 13 networkd/nftables/dnsmasq/
// unbound/sysctl configs via adapter.SystemApplier, and arms independent 120s
// rollback supervision via nexvia-rescue.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/miozen/nexvia/internal/adapter"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/iplist"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/tx"
)

const version = "0.5.0-r2"

func main() {
	sockPath := flag.String("socket", "/run/nexvia/ctl.sock", "Unix Domain Socket path (0660)")
	sockGroup := flag.String("socket-group", "", "Optional OS group allowed to connect over UDS (e.g. nexvia)")
	stateDir := flag.String("state-dir", "/var/lib/nexvia", "Authoritative SQLite and artifact directory")
	renderDir := flag.String("render-dir", "", "Optional staging root dir (overrides /etc paths for isolated tests)")
	applySystem := flag.Bool("apply-system", false, "Apply rendered configs to live Linux subsystems (nft/sysctl/networkd/dns)")
	rescueBin := flag.String("rescue-bin", "/usr/local/sbin/nexvia-rescue", "Path to standalone nexvia-rescue binary for 120s watchdog")
	showVersion := flag.Bool("version", false, "Print version and contract version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-ctl %s (contract %s)\n", version, contract.ContractVersion)
		return
	}

	cfgStore, err := store.OpenConfigStore(filepath.Join(*stateDir, "config.db"))
	if err != nil {
		log.Fatalf("open config store: %v", err)
	}
	defer cfgStore.Close()

	paths := resolvePaths(*renderDir)
	applier := adapter.NewSystemApplier(paths, *applySystem)

	artStore := store.ArtifactStore{Dir: filepath.Join(*stateDir, "last-good")}
	ipListMgr := &iplist.Manager{Dir: filepath.Join(*stateDir, "iplist")}
	trialCoord := tx.NewTrialCoordinator(artStore)

	// On boot/startup, reconcile any leftover unconfirmed trial marker by
	// ACTUALLY re-applying verified last-good config to Linux (never auto-confirm!).
	if restored, env, err := tx.ReconcileWithApply(artStore, func(cfg domain.BaseConfig) error {
		_, applyErr := applier.Apply(context.Background(), cfg)
		return applyErr
	}); err != nil {
		log.Printf("WARN boot reconcile: %v", err)
	} else if restored {
		log.Printf("boot reconciled unconfirmed trial -> restored & applied verified last-good v%d", env.Version)
	}

	uid := uint32(os.Getuid())
	allowedGIDs := map[uint32]bool{}
	if *sockGroup != "" {
		gid, err := ipc.ResolveGroupID(*sockGroup)
		if err != nil {
			log.Fatalf("resolve socket group %q: %v", *sockGroup, err)
		}
		allowedGIDs[gid] = true
	}

	srv := &ipc.Server{
		SocketPath:  *sockPath,
		SocketGroup: *sockGroup,
		AllowedUIDs: map[uint32]bool{uid: true},
		AllowedGIDs: allowedGIDs,
		Handlers: map[string]ipc.Handler{
			"health": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{
					"service":          "nexvia-ctl",
					"version":          version,
					"contract_version": contract.ContractVersion,
					"peer_uid":         peer.UID,
					"peer_gid":         peer.GID,
					"apply_system":     *applySystem,
				}, nil
			},
			"get_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				cfg, err := cfgStore.CurrentConfig()
				if errors.Is(err, store.ErrNotFound) {
					return map[string]any{
						"configured": false,
						"boundaries": artStore.BoundaryState(),
					}, nil
				}
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"configured": true,
					"config":     cfg,
					"boundaries": artStore.BoundaryState(),
				}, nil
			},
			"get_runtime_state": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				rt := adapter.ReadRuntimeState(ctx, applier.Runner)
				return map[string]any{
					"runtime":    rt,
					"boundaries": artStore.BoundaryState(),
				}, nil
			},
			"locate_interface": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Interface string `json:"interface"`
					Seconds   int    `json:"seconds"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				supported, detail, err := adapter.LocateInterface(ctx, applier.Runner, p.Interface, p.Seconds)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"interface": p.Interface,
					"supported": supported,
					"detail":    detail,
				}, nil
			},
			"read_dhcp_leases": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				type Lease struct {
					ExpiresAt string `json:"expires_at"`
					MAC       string `json:"mac"`
					IP        string `json:"ip"`
					Hostname  string `json:"hostname"`
				}
				leases := []Lease{}
				raw, err := os.ReadFile("/var/lib/misc/dnsmasq.leases")
				if err == nil {
					for _, line := range strings.Split(string(raw), "\n") {
						fields := strings.Fields(line)
						if len(fields) >= 4 {
							leases = append(leases, Lease{
								ExpiresAt: fields[0],
								MAC:       fields[1],
								IP:        fields[2],
								Hostname:  fields[3],
							})
						}
					}
				}
				return map[string]any{"leases": leases}, nil
			},
			"read_routes": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadRoutes(ctx, applier.Runner), nil
			},
			"read_neighbors": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadNeighbors(ctx, applier.Runner), nil
			},
			"get_host_resources": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadHostResources(), nil
			},
			"get_hardware_info": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadHardwareInfo(), nil
			},
			"iplist_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return ipListMgr.Status()
			},
			"iplist_import": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Raw      string `json:"raw"`
					Source   string `json:"source"`
					Outbound string `json:"outbound"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				meta, err := ipListMgr.Import(p.Raw, p.Source, p.Outbound)
				if err != nil {
					return nil, err
				}
				snap, _ := ipListMgr.ActiveSnapshot()
				nftApplied := applyIPListNft(ctx, applier, paths.NftablesDir, snap)
				return map[string]any{"meta": meta, "nft_applied": nftApplied}, nil
			},
			"iplist_rollback": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					VersionID string `json:"version_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				meta, err := ipListMgr.Rollback(p.VersionID)
				if err != nil {
					return nil, err
				}
				snap, _ := ipListMgr.ActiveSnapshot()
				nftApplied := applyIPListNft(ctx, applier, paths.NftablesDir, snap)
				return map[string]any{"meta": meta, "nft_applied": nftApplied}, nil
			},
			"maintenance_rollback": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				env, err := artStore.LoadVerifiedLastGood()
				if err != nil {
					return nil, err
				}
				rep, err := applier.Apply(ctx, env.Config)
				if err != nil {
					return nil, err
				}
				_, _ = artStore.SaveApplied(env.Config)
				_ = os.Remove(artStore.TrialMarkerPath())
				return map[string]any{"restored_version": env.Version, "sha256": env.SHA256, "apply_report": rep}, nil
			},
			"maintenance_emergency": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Enter bool `json:"enter"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				flagPath := filepath.Join(artStore.Dir, "manual_emergency.flag")
				if p.Enter {
					payload := fmt.Sprintf("manual_emergency=true\nentered_at=%s\n", time.Now().UTC().Format(time.RFC3339))
					if err := store.AtomicWriteFile(flagPath, []byte(payload), 0o600); err != nil {
						return nil, err
					}
				} else {
					_ = os.Remove(flagPath)
				}
				return map[string]any{"manual_emergency": p.Enter}, nil
			},
			"commit_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ExpectedVersion int64             `json:"expected_version"`
					Config          domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, fmt.Errorf("decode payload: %w", err)
				}
				if err := p.Config.Validate(); err != nil {
					return nil, err
				}
				// 1. Stage candidate first (never touch last_good before real apply succeeds).
				if _, err := artStore.SaveCandidate(p.Config); err != nil {
					return nil, err
				}
				// 2. Real Linux preflight + atomic write + live apply (auto-rolls back files on error).
				applyRep, err := applier.Apply(ctx, p.Config)
				if err != nil {
					return nil, err
				}
				// 3. Commit authoritative version to SQLite WAL only after real apply succeeds.
				ver, err := cfgStore.CommitConfig(p.ExpectedVersion, req.OpID, p.Config)
				if err != nil {
					return nil, err
				}
				p.Config.Version = ver
				// 4. Promote to verified + last-good recovery point ONLY after apply + commit succeed.
				env, err := artStore.SaveLastGood(p.Config)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"version":         ver,
					"artifact_sha256": env.SHA256,
					"apply_report":    applyRep,
					"boundaries":      artStore.BoundaryState(),
				}, nil
			},
			"begin_trial": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					TrialID        string            `json:"trial_id"`
					ExpectedEntry  string            `json:"expected_entry"`
					TimeoutSeconds int               `json:"timeout_seconds"`
					Config         domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if err := p.Config.Validate(); err != nil {
					return nil, err
				}
				timeoutSec := p.TimeoutSeconds
				if timeoutSec <= 0 {
					timeoutSec = 120
				}
				timeout := time.Duration(timeoutSec) * time.Second
				// Persist candidate & trial_unconfirmed.json BEFORE modifying Linux state.
				if err := trialCoord.BeginTrial(p.TrialID, p.ExpectedEntry, timeout, p.Config); err != nil {
					return nil, err
				}
				// Apply candidate to Linux; on failure abort trial and keep last_good intact.
				applyRep, err := applier.Apply(ctx, p.Config)
				if err != nil {
					trialCoord.CancelTrial(p.TrialID)
					return nil, fmt.Errorf("trial apply failed (last_good preserved): %w", err)
				}
				watchdogMode := armWatchdog(*rescueBin, artStore.Dir, *renderDir, *applySystem, p.TrialID, timeoutSec)
				return map[string]any{
					"status":        tx.StatusTrialPending,
					"trial_id":      p.TrialID,
					"timeout_sec":   timeoutSec,
					"watchdog_mode": watchdogMode,
					"apply_report":  applyRep,
					"boundaries":    artStore.BoundaryState(),
				}, nil
			},
			"confirm_trial": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					TrialID         string            `json:"trial_id"`
					AuthEntry       string            `json:"auth_entry"`
					Authenticated   bool              `json:"authenticated"`
					ExpectedVersion int64             `json:"expected_version"`
					Config          domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if err := trialCoord.Confirm(p.TrialID, p.AuthEntry, p.Authenticated, p.Config); err != nil {
					return nil, err
				}
				stopWatchdog(p.TrialID)
				if ver, err := cfgStore.CommitConfig(p.ExpectedVersion, req.OpID, p.Config); err == nil {
					p.Config.Version = ver
					_, _ = artStore.SaveLastGood(p.Config)
				}
				return map[string]any{
					"status":     tx.StatusCommitted,
					"trial_id":   p.TrialID,
					"boundaries": artStore.BoundaryState(),
				}, nil
			},
		},
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("nexvia-ctl %s listening on %s (group=%q, apply_system=%v, contract=%s)", version, *sockPath, *sockGroup, *applySystem, contract.ContractVersion)
	if err := srv.ListenAndServe(ctx); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func resolvePaths(renderDir string) adapter.SystemPaths {
	if renderDir == "" {
		return adapter.DefaultDebianPaths()
	}
	return adapter.SystemPaths{
		NetworkdDir: filepath.Join(renderDir, "networkd"),
		NftablesDir: filepath.Join(renderDir, "nftables.d"),
		UnboundDir:  filepath.Join(renderDir, "unbound.conf.d"),
		DnsmasqDir:  filepath.Join(renderDir, "dnsmasq.d"),
		DnsdistDir:  filepath.Join(renderDir, "dnsdist"),
		PPPPeersDir: filepath.Join(renderDir, "ppp", "peers"),
		PPPDir:      filepath.Join(renderDir, "ppp"),
		ChronyDir:   filepath.Join(renderDir, "chrony", "conf.d"),
		SysctlDir:   filepath.Join(renderDir, "sysctl.d"),
	}
}

func applyIPListNft(ctx context.Context, applier *adapter.SystemApplier, nftDir string, snap iplist.Snapshot) bool {
	if nftDir == "" {
		return false
	}
	nftContent := iplist.RenderNftablesSets(snap)
	target := filepath.Join(nftDir, "nexvia_cn_ip.nft")
	if err := store.AtomicWriteFile(target, []byte(nftContent), 0o644); err != nil {
		return false
	}
	if !applier.ApplySystem {
		return false
	}
	if _, err := applier.Runner.LookPath("nft"); err != nil {
		return false
	}
	if _, err := applier.Runner.Run(ctx, "nft", "-c", "-f", target); err != nil {
		return false
	}
	if _, err := applier.Runner.Run(ctx, "nft", "-f", target); err != nil {
		return false
	}
	return true
}

// armWatchdog launches an independent rollback supervisor that survives nexvia-api crashes.
func armWatchdog(rescueBin, artDir, renderDir string, applySystem bool, trialID string, timeoutSec int) string {
	if _, err := os.Stat(rescueBin); err != nil {
		return "none_rescue_bin_missing"
	}
	rescueArgs := []string{
		"-artifact-dir", artDir,
		"-mode", "watch-trial",
		"-wait-ms", strconv.Itoa(timeoutSec * 1000),
	}
	if renderDir != "" {
		rescueArgs = append(rescueArgs, "-render-dir", renderDir)
	}
	if applySystem {
		rescueArgs = append(rescueArgs, "-apply-system")
	}

	// Prefer independent systemd-run transient timer when systemd is PID 1.
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		if sysRun, err := exec.LookPath("systemd-run"); err == nil {
			unit := "nexvia-trial-" + trialID
			args := []string{
				"--unit=" + unit,
				fmt.Sprintf("--on-active=%ds", timeoutSec),
				"--timer-property=AccuracySec=1s",
				rescueBin,
				"-artifact-dir", artDir,
				"-mode", "watch-trial",
				"-wait-ms", "0",
			}
			if renderDir != "" {
				args = append(args, "-render-dir", renderDir)
			}
			if applySystem {
				args = append(args, "-apply-system")
			}
			if err := exec.Command(sysRun, args...).Run(); err == nil {
				return "systemd-run:" + unit
			}
		}
	}

	// Fallback: detached independent nexvia-rescue process (own session, survives API crash).
	cmd := exec.Command(rescueBin, rescueArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		log.Printf("WARN failed to start detached rescue watchdog: %v", err)
		return "failed"
	}
	return fmt.Sprintf("detached-pid:%d", cmd.Process.Pid)
}

func stopWatchdog(trialID string) {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return
	}
	if sc, err := exec.LookPath("systemctl"); err == nil {
		unit := "nexvia-trial-" + trialID + ".timer"
		_ = exec.Command(sc, "stop", unit).Run()
	}
}

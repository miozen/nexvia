// Command nexvia-ctl is Nexvia's privileged base-network control daemon.
// It listens on a 0660 Unix Domain Socket, enforces kernel SO_PEERCRED identity
// and strict action whitelisting, commits authoritative BaseConfig to SQLite WAL,
// renders Debian 13 networkd/nftables/dnsmasq/unbound configs, and persists
// standalone verified last-good artifacts for nexvia-rescue.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/miozen/nexvia/internal/adapter"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/tx"
)

const version = "0.1.0-m1"

func main() {
	sockPath := flag.String("socket", "/run/nexvia/ctl.sock", "Unix Domain Socket path (0660)")
	stateDir := flag.String("state-dir", "/var/lib/nexvia", "Authoritative SQLite and artifact directory")
	renderDir := flag.String("render-dir", "", "Optional directory to write rendered Debian configs (dry-run/test)")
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

	artStore := store.ArtifactStore{Dir: filepath.Join(*stateDir, "last-good")}
	trialCoord := tx.NewTrialCoordinator(artStore)

	// On boot/startup, reconcile any leftover unconfirmed trial marker (never auto-confirm!)
	if restored, env, err := tx.ReconcileUnconfirmedOnBoot(artStore); err != nil {
		log.Printf("WARN boot reconcile: %v", err)
	} else if restored {
		log.Printf("boot reconciled unconfirmed trial -> restored verified last-good v%d", env.Version)
	}

	uid := uint32(os.Getuid())
	srv := &ipc.Server{
		SocketPath:  *sockPath,
		AllowedUIDs: map[uint32]bool{uid: true},
		Handlers: map[string]ipc.Handler{
			"health": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{
					"service":          "nexvia-ctl",
					"version":          version,
					"contract_version": contract.ContractVersion,
					"peer_uid":         peer.UID,
				}, nil
			},
			"commit_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ExpectedVersion int64             `json:"expected_version"`
					Config          domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, fmt.Errorf("decode payload: %w", err)
				}
				ver, err := cfgStore.CommitConfig(p.ExpectedVersion, req.OpID, p.Config)
				if err != nil {
					return nil, err
				}
				p.Config.Version = ver
				env, err := artStore.SaveLastGood(p.Config)
				if err != nil {
					return nil, err
				}
				if *renderDir != "" {
					if err := writeRendered(*renderDir, p.Config); err != nil {
						return nil, err
					}
				}
				return map[string]any{"version": ver, "artifact_sha256": env.SHA256}, nil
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
				timeout := time.Duration(p.TimeoutSeconds) * time.Second
				if timeout <= 0 {
					timeout = 120 * time.Second
				}
				if err := trialCoord.BeginTrial(p.TrialID, p.ExpectedEntry, timeout, p.Config); err != nil {
					return nil, err
				}
				return map[string]any{"status": tx.StatusTrialPending, "trial_id": p.TrialID}, nil
			},
			"confirm_trial": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					TrialID       string            `json:"trial_id"`
					AuthEntry     string            `json:"auth_entry"`
					Authenticated bool              `json:"authenticated"`
					Config        domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if err := trialCoord.Confirm(p.TrialID, p.AuthEntry, p.Authenticated, p.Config); err != nil {
					return nil, err
				}
				return map[string]any{"status": tx.StatusCommitted, "trial_id": p.TrialID}, nil
			},
		},
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("nexvia-ctl %s listening on %s (contract %s)", version, *sockPath, contract.ContractVersion)
	if err := srv.ListenAndServe(ctx); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func writeRendered(dir string, cfg domain.BaseConfig) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for name, content := range adapter.RenderNetworkd(cfg) {
		if err := store.AtomicWriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	if err := store.AtomicWriteFile(filepath.Join(dir, "nexvia_base.nft"), []byte(adapter.RenderNftables(cfg)), 0o644); err != nil {
		return err
	}
	if err := store.AtomicWriteFile(filepath.Join(dir, "unbound.conf"), []byte(adapter.RenderUnbound(cfg)), 0o644); err != nil {
		return err
	}
	if err := store.AtomicWriteFile(filepath.Join(dir, "dnsmasq.conf"), []byte(adapter.RenderDnsmasq(cfg)), 0o644); err != nil {
		return err
	}
	return nil
}

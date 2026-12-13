// Command nexvia-rescue is Nexvia's standalone 120s rollback supervisor and
// offline local console rescue binary (SYS-11). It has ZERO dependency on
// nexvia-api, SQLite, Web UI, Docker, Omnia, or internet connectivity.
// When rolling back or restoring, it re-renders and re-applies real Linux
// network/nftables/DNS/sysctl configurations via adapter.SystemApplier.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/adapter"
	"github.com/miozen/nexvia/internal/backup"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/tx"
)

const version = "0.5.0-r1a"

func manualEmergencyPath(artDir string) string {
	return filepath.Join(artDir, "manual_emergency.flag")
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
		SysctlDir:   filepath.Join(renderDir, "sysctl.d"),
	}
}

func main() {
	artDir := flag.String("artifact-dir", "/var/lib/nexvia/last-good", "Standalone verified last-good artifact directory")
	renderDir := flag.String("render-dir", "", "Optional staging root dir (overrides /etc paths for isolated tests)")
	applySystem := flag.Bool("apply-system", false, "Re-apply restored configs to live Linux subsystems")
	mode := flag.String("mode", "status", "Mode: status | watch-trial | boot-reconcile | emergency-restore | emergency-enter | emergency-exit | decrypt-verify")
	waitMs := flag.Int("wait-ms", 120000, "Monotonic wait duration in ms for watch-trial mode")
	backupFile := flag.String("backup-file", "", "Path to .age encrypted backup file (for decrypt-verify)")
	passFile := flag.String("passphrase-file", "", "Path to file containing backup passphrase (for decrypt-verify)")
	stagingDir := flag.String("staging-dir", "", "Safe staging directory for decrypt-verify extraction")
	showVersion := flag.Bool("version", false, "Print version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-rescue %s (contract %s)\n", version, contract.ContractVersion)
		return
	}

	art := store.ArtifactStore{Dir: *artDir}
	applier := adapter.NewSystemApplier(resolvePaths(*renderDir), *applySystem)
	applyFn := func(cfg domain.BaseConfig) error {
		if *renderDir == "" && !*applySystem {
			return nil
		}
		_, err := applier.Apply(context.Background(), cfg)
		return err
	}

	_, manualEmergErr := os.Stat(manualEmergencyPath(*artDir))
	inManualEmergency := manualEmergErr == nil

	switch *mode {
	case "status":
		env, err := art.LoadVerifiedLastGood()
		if err != nil {
			fmt.Fprintf(os.Stderr, "last-good unavailable: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(map[string]any{
			"service":          "nexvia-rescue",
			"version":          version,
			"last_good_ver":    env.Version,
			"last_good_sha":    env.SHA256,
			"boundaries":       art.BoundaryState(),
			"manual_emergency": inManualEmergency,
		}, "", "  ")
		fmt.Println(string(out))

	case "emergency-enter":
		if err := os.MkdirAll(*artDir, 0o700); err != nil {
			fmt.Fprintf(os.Stderr, "emergency-enter failed: %v\n", err)
			os.Exit(1)
		}
		payload := fmt.Sprintf("manual_emergency=true\nentered_at=%s\n", time.Now().UTC().Format(time.RFC3339))
		if err := store.AtomicWriteFile(manualEmergencyPath(*artDir), []byte(payload), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "emergency-enter write failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("manual_emergency=true (will NOT auto-exit on timer or boot-reconcile)")

	case "emergency-exit":
		_ = os.Remove(manualEmergencyPath(*artDir))
		fmt.Println("manual_emergency=false (operator explicitly exited emergency mode)")

	case "watch-trial":
		if inManualEmergency {
			fmt.Println("watch-trial skipped: manual_emergency=true (preserved)")
			return
		}
		if *waitMs > 0 {
			time.Sleep(time.Duration(*waitMs) * time.Millisecond)
		}
		restored, env, err := tx.ReconcileWithApply(art, applyFn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "watch-trial rollback failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("watch-trial completed: restored=%v version=%d apply_system=%v\n", restored, env.Version, *applySystem)

	case "boot-reconcile":
		if inManualEmergency {
			fmt.Println("boot-reconcile preserved manual_emergency=true (no auto-exit)")
			return
		}
		restored, env, err := tx.ReconcileWithApply(art, applyFn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "boot-reconcile failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("boot-reconcile completed: restored=%v version=%d apply_system=%v\n", restored, env.Version, *applySystem)

	case "emergency-restore":
		env, err := art.LoadVerifiedLastGood()
		if err != nil {
			fmt.Fprintf(os.Stderr, "emergency-restore failed: %v\n", err)
			os.Exit(1)
		}
		if err := applyFn(env.Config); err != nil {
			fmt.Fprintf(os.Stderr, "emergency-restore system apply failed: %v\n", err)
			os.Exit(1)
		}
		if _, err := art.SaveApplied(env.Config); err != nil {
			fmt.Fprintf(os.Stderr, "write applied failed: %v\n", err)
			os.Exit(1)
		}
		_ = os.Remove(art.TrialMarkerPath())
		fmt.Printf("emergency-restore succeeded: version=%d sha256=%s apply_system=%v\n", env.Version, env.SHA256, *applySystem)

	case "decrypt-verify":
		if *backupFile == "" || *passFile == "" || *stagingDir == "" {
			fmt.Fprintln(os.Stderr, "decrypt-verify requires -backup-file, -passphrase-file, and -staging-dir")
			os.Exit(2)
		}
		enc, err := os.ReadFile(*backupFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read backup failed: %v\n", err)
			os.Exit(1)
		}
		passBytes, err := os.ReadFile(*passFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read passphrase failed: %v\n", err)
			os.Exit(1)
		}
		tgz, err := backup.DecryptArchive(enc, strings.TrimSpace(string(passBytes)))
		if err != nil {
			fmt.Fprintf(os.Stderr, "decrypt failed: %v\n", err)
			os.Exit(1)
		}
		manifest, files, err := backup.SafeExtractTarGz(tgz, *stagingDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "safe extract failed: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(map[string]any{
			"verified":        true,
			"scope":           manifest.Scope,
			"source_hostname": manifest.SourceHostname,
			"nic_roles":       manifest.NICRoles,
			"file_count":      len(files),
		}, "", "  ")
		fmt.Println(string(out))

	default:
		fmt.Fprintf(os.Stderr, "unknown mode %q\n", *mode)
		os.Exit(2)
	}
}

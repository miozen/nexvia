// Command nexproxy is the unified D3 optional Debian Go daemon for NexProxy
// (migrated from Omnia). It owns /var/lib/nexvia/apps/nexproxy independently,
// performs lossless pre-backed-up migration from legacy /var/lib/nexvia-omnia
// when present, manages sing-box stable/beta lifecycles, and serves
// /run/nexvia/nexproxy.sock (0660 UDS, SO_PEERCRED).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/omnia"
)

func main() {
	sockPath := flag.String("socket", contract.NexProxySocketPath, "Unix Domain Socket path (0660)")
	sockGroup := flag.String("socket-group", "nexvia", "Optional group name allowed to connect to nexproxy UDS (0660)")
	ctlSock := flag.String("ctl-socket", "/run/nexvia/ctl.sock", "NexVia core controller UDS path for unified notifications")
	dataDir := flag.String("data-dir", contract.NexProxyDataDir, "Independent NexProxy data directory (D3/D75)")
	configDir := flag.String("config-dir", contract.NexProxyConfigDir, "Independent NexProxy config directory (D3)")
	singBoxBin := flag.String("singbox-bin", "", "Optional sing-box binary path for check validation")
	autoMigrate := flag.Bool("migrate-legacy", true, "Automatically migrate legacy /var/lib/nexvia-omnia on first start")
	showVersion := flag.Bool("version", false, "Print version and contract version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexproxy %s (contract %s, app_id=%s)\n", omnia.OmniaVersion, contract.ContractVersion, contract.NexProxyAppID)
		return
	}

	if *autoMigrate {
		res, err := omnia.MigrateLegacyOmniaToNexProxy(omnia.MigrationOptions{
			TargetDataDir:   *dataDir,
			TargetConfigDir: *configDir,
			TargetSocket:    *sockPath,
		})
		if err != nil {
			log.Fatalf("D3 legacy migration failed (legacy data preserved): %v", err)
		}
		if res.Status == "MIGRATED" {
			log.Printf("D3 migrated %d legacy omnia files to %s (pre-backup=%s)", res.MigratedFiles, *dataDir, res.PreBackupPath)
		}
	}

	d := omnia.NewDaemon(*sockPath, *dataDir, *singBoxBin)
	d.SocketGroup = *sockGroup
	d.CtlSocketPath = *ctlSock
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go d.StartScheduler(ctx)

	log.Printf("nexproxy %s listening on %s (data=%s, contract=%s)", omnia.OmniaVersion, *sockPath, *dataDir, contract.ContractVersion)
	if err := d.Server().ListenAndServe(ctx); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

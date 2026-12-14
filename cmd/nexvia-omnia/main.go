// Command nexvia-omnia is the independent optional Debian Go daemon for Omnia.
// It replaces OpenWrt procd/UCI/rpcd/ucode with zero OpenWrt dependencies,
// owns /var/lib/nexvia-omnia independently (D75), manages sing-box stable/beta
// & online/offline lifecycles, and serves /run/nexvia/omnia.sock (0660 UDS).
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
	sockPath := flag.String("socket", contract.OmniaSocketPath, "Unix Domain Socket path (0660)")
	sockGroup := flag.String("socket-group", "nexvia", "Optional group name allowed to connect to omnia UDS (0660)")
	dataDir := flag.String("data-dir", contract.OmniaDataDir, "Independent Omnia data directory (D75)")
	singBoxBin := flag.String("singbox-bin", "", "Optional sing-box binary path for check validation")
	showVersion := flag.Bool("version", false, "Print version and contract version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-omnia %s (contract %s)\n", omnia.OmniaVersion, contract.ContractVersion)
		return
	}

	d := omnia.NewDaemon(*sockPath, *dataDir, *singBoxBin)
	d.SocketGroup = *sockGroup
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("nexvia-omnia %s listening on %s (data=%s, contract=%s)", omnia.OmniaVersion, *sockPath, *dataDir, contract.ContractVersion)
	if err := d.Server().ListenAndServe(ctx); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

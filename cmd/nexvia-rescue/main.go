// Command nexvia-rescue is Nexvia's standalone 120s rollback supervisor,
// local trusted management port binder (A01), and offline local console rescue
// binary (SYS-11 / A06). It has ZERO dependency on nexvia-api, SQLite, Web UI,
// Docker, Omnia, or internet connectivity.
//
// Execution safety contract (A06):
//   - Read-only diagnosis: status, decrypt-verify (never mutate system)
//   - Mutating modes default to PREVIEW (--dry-run) unless --execute is explicitly passed.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/adapter"
	"github.com/miozen/nexvia/internal/backup"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/tx"
)

const version = "0.6.0-prf1"

var safeIfaceRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,15}$`)

func manualEmergencyPath(artDir string) string {
	return filepath.Join(artDir, "manual_emergency.flag")
}

func isInManualEmergency(artDir string) bool {
	_, err := os.Stat(manualEmergencyPath(artDir))
	return err == nil
}

func resolvePaths(renderDir string) adapter.SystemPaths {
	if renderDir == "" {
		return adapter.DefaultDebianPaths()
	}
	return adapter.SystemPaths{
		NetworkdDir:    filepath.Join(renderDir, "networkd"),
		NftablesDir:    filepath.Join(renderDir, "nftables.d"),
		UnboundDir:     filepath.Join(renderDir, "unbound.conf.d"),
		DnsmasqDir:     filepath.Join(renderDir, "dnsmasq.d"),
		DnsdistDir:     filepath.Join(renderDir, "dnsdist"),
		PPPPeersDir:    filepath.Join(renderDir, "ppp", "peers"),
		PPPDir:         filepath.Join(renderDir, "ppp"),
		ChronyDir:      filepath.Join(renderDir, "chrony"),
		SysctlDir:      filepath.Join(renderDir, "sysctl.d"),
		APIDefaultFile: filepath.Join(renderDir, "nexvia-api.default"),
	}
}

func main() {
	artDir := flag.String("artifact-dir", "/var/lib/nexvia/last-good", "Standalone verified last-good artifact directory")
	renderDir := flag.String("render-dir", "", "Optional staging root dir (overrides /etc paths for isolated tests)")
	applySystem := flag.Bool("apply-system", false, "Re-apply restored configs to live Linux subsystems")
	execute := flag.Bool("execute", false, "Explicitly authorize mutating operations (otherwise runs in read-only preview mode)")
	dryRun := flag.Bool("dry-run", false, "Force preview-only output without modifying files or system state")
	mode := flag.String("mode", "status", "Mode: status | decrypt-verify | watch-trial | boot-reconcile | emergency-restore | emergency-enter | emergency-exit | bind-mgmt-port | console")
	waitMs := flag.Int("wait-ms", 120000, "Monotonic wait duration in ms for watch-trial mode")
	bindIface := flag.String("iface", "", "Physical NIC name to bind to management bridge br_lan1 (for bind-mgmt-port)")
	wanIface := flag.String("wan-iface", "", "Optional physical NIC name to bind to WAN1 (default DHCP, for bind-mgmt-port)")
	wanMode := flag.String("wan-mode", "dhcp", "WAN1 initial mode: dhcp (default) | none")
	lanCIDR := flag.String("lan-cidr", "10.10.10.1/24", "Management LAN CIDR (for bind-mgmt-port)")
	backupFile := flag.String("backup-file", "", "Path to .age encrypted backup file (for decrypt-verify)")
	passFile := flag.String("passphrase-file", "", "Path to file containing backup passphrase (for decrypt-verify)")
	stagingDir := flag.String("staging-dir", "", "Safe staging directory for decrypt-verify extraction")
	showVersion := flag.Bool("version", false, "Print version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-rescue %s (contract %s)\n", version, contract.ContractVersion)
		return
	}

	// Backward-compatible explicit execution: --apply-system without --dry-run also implies explicit intent for systemd boot/watchdog units.
	doExecute := (*execute || *applySystem) && !*dryRun

	art := store.ArtifactStore{Dir: *artDir}
	paths := resolvePaths(*renderDir)
	applier := adapter.NewSystemApplier(paths, *applySystem)
	applyFn := func(cfg domain.BaseConfig) error {
		if *renderDir == "" && !*applySystem {
			return nil
		}
		_, err := applier.Apply(context.Background(), cfg)
		return err
	}

	switch *mode {
	case "status":
		// Strictly read-only diagnosis (A06)
		env, err := art.LoadVerifiedLastGood()
		if err != nil {
			fmt.Fprintf(os.Stderr, "last-good unavailable: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(map[string]any{
			"service":          "nexvia-rescue",
			"version":          version,
			"mode":             "read_only",
			"last_good_ver":    env.Version,
			"last_good_sha":    env.SHA256,
			"boundaries":       art.BoundaryState(),
			"manual_emergency": isInManualEmergency(*artDir),
		}, "", "  ")
		fmt.Println(string(out))

	case "emergency-enter":
		if !doExecute {
			fmt.Printf("PREVIEW (pass -execute to apply): would write %s\n", manualEmergencyPath(*artDir))
			return
		}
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
		if !doExecute {
			fmt.Printf("PREVIEW (pass -execute to apply): would remove %s\n", manualEmergencyPath(*artDir))
			return
		}
		if err := os.Remove(manualEmergencyPath(*artDir)); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "emergency-exit failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("manual_emergency=false (operator explicitly exited emergency mode)")

	case "watch-trial":
		if !doExecute {
			fmt.Printf("PREVIEW (pass -execute to arm): would wait %dms and reconcile %s\n", *waitMs, art.TrialMarkerPath())
			return
		}
		if isInManualEmergency(*artDir) {
			fmt.Println("watch-trial skipped: manual_emergency=true (preserved)")
			return
		}
		if *waitMs > 0 {
			time.Sleep(time.Duration(*waitMs) * time.Millisecond)
		}
		// Re-check manual_emergency after sleep so operator override during window is respected (A06)
		if isInManualEmergency(*artDir) {
			fmt.Println("watch-trial skipped after wait: manual_emergency=true (preserved)")
			return
		}
		restored, env, err := tx.ReconcileWithApply(art, applyFn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "watch-trial rollback failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("watch-trial completed: restored=%v version=%d apply_system=%v\n", restored, env.Version, *applySystem)

	case "boot-reconcile":
		if !doExecute {
			fmt.Printf("PREVIEW (pass -execute to apply): would reconcile %s against %s\n", art.TrialMarkerPath(), art.LastGoodPath())
			return
		}
		if isInManualEmergency(*artDir) {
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
		if !doExecute {
			fmt.Printf("PREVIEW (pass -execute to apply): would restore last_good v%d sha256=%s (apply_system=%v)\n", env.Version, env.SHA256, *applySystem)
			return
		}
		if err := applyFn(env.Config); err != nil {
			fmt.Fprintf(os.Stderr, "emergency-restore system apply failed: %v\n", err)
			os.Exit(1)
		}
		if _, err := art.SaveApplied(env.Config); err != nil {
			fmt.Fprintf(os.Stderr, "write applied failed: %v\n", err)
			os.Exit(1)
		}
		if err := os.Remove(art.TrialMarkerPath()); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "clear trial marker failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("emergency-restore succeeded: version=%d sha256=%s apply_system=%v\n", env.Version, env.SHA256, *applySystem)

	case "bind-mgmt-port":
		// A01 / D82: Local console trusted physical NIC binder for LAN (10.10.10.1/24) + optional WAN (default DHCP)
		// with basic first-boot security isolation (HTTPS 443 on br_lan1 only; WAN input dropped).
		if !safeIfaceRe.MatchString(*bindIface) || *bindIface == "lo" {
			fmt.Fprintf(os.Stderr, "bind-mgmt-port requires a valid physical -iface (not empty or lo), got %q\n", *bindIface)
			os.Exit(2)
		}
		if *wanIface != "" {
			if !safeIfaceRe.MatchString(*wanIface) || *wanIface == "lo" || *wanIface == *bindIface {
				fmt.Fprintf(os.Stderr, "bind-mgmt-port requires a valid distinct -wan-iface, got %q\n", *wanIface)
				os.Exit(2)
			}
		}
		pfx, err := netip.ParsePrefix(*lanCIDR)
		if err != nil || !pfx.Addr().Is4() {
			fmt.Fprintf(os.Stderr, "bind-mgmt-port requires a valid IPv4 -lan-cidr, got %q\n", *lanCIDR)
			os.Exit(2)
		}
		mgmtIP := pfx.Addr().String()
		plan := map[string]any{
			"mode":          "bind-mgmt-port",
			"execute":       doExecute,
			"iface":         *bindIface,
			"wan_iface":     *wanIface,
			"wan_mode":      *wanMode,
			"bridge":        "br_lan1",
			"lan_cidr":      *lanCIDR,
			"https_listen":  mgmtIP + ":443",
			"isolation":     "nftables input_guard allows TCP 443 + DHCP/DNS ONLY on br_lan1 and lo; drops all WAN/other interfaces",
			"networkd_dir":  paths.NetworkdDir,
			"nftables_dir":  paths.NftablesDir,
			"api_defaults":  paths.APIDefaultFile,
		}
		if !doExecute {
			b, _ := json.MarshalIndent(plan, "", "  ")
			fmt.Printf("PREVIEW (pass -execute to apply):\n%s\n", string(b))
			return
		}
		if err := applyBindPorts(paths, *bindIface, *wanIface, *wanMode, *lanCIDR, mgmtIP, *applySystem); err != nil {
			fmt.Fprintf(os.Stderr, "bind-mgmt-port failed: %v\n", err)
			os.Exit(1)
		}
		b, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Println(string(b))

	case "console":
		// D82: Trusted local console helper (no public default password, no root shell).
		runLocalConsole(paths, art, *artDir, *applySystem)

	case "decrypt-verify":
		// Strictly read-only verification (A06)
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

func applyBindPorts(paths adapter.SystemPaths, lanIface, wanIface, wanMode, lanCIDR, mgmtIP string, applySystem bool) error {
	netdev := "[NetDev]\nName=br_lan1\nKind=bridge\n"
	memberNet := fmt.Sprintf("[Match]\nName=%s\n\n[Network]\nBridge=br_lan1\n", lanIface)
	bridgeNet := fmt.Sprintf("[Match]\nName=br_lan1\n\n[Network]\nAddress=%s\nConfigureWithoutCarrier=yes\n", lanCIDR)

	forwardBlock := ""
	natBlock := ""
	if wanIface != "" && wanMode != "none" {
		forwardBlock = fmt.Sprintf(`        ct state established,related accept
        iifname "br_lan1" oifname "%s" accept`, wanIface)
		natBlock = fmt.Sprintf(`
    chain postrouting_nat {
        type nat hook postrouting priority srcnat; policy accept;
        oifname "%s" masquerade
    }`, wanIface)
	}

	bootstrapNft := fmt.Sprintf(`#!/usr/sbin/nft -f
table inet nexvia_base
flush table inet nexvia_base

table inet nexvia_base {
    chain input_guard {
        type filter hook input priority 0; policy drop;
        iifname "lo" accept
        ct state established,related accept
        iifname "br_lan1" tcp dport 443 accept
        iifname "br_lan1" udp dport { 53, 67 } accept
        iifname "br_lan1" tcp dport 53 accept
        iifname "br_lan1" icmp type echo-request accept
    }
    chain forward_guard {
        type filter hook forward priority 0; policy drop;
%s
    }%s
}
`, forwardBlock, natBlock)

	apiDef := fmt.Sprintf("# Managed by Nexvia bind-mgmt-port (A01/D82 explicit management LAN IP only, never 0.0.0.0)\nNEXVIA_API_LISTEN=\"%s:443\"\nNEXVIA_API_EXTRA_ARGS=\"\"\n", mgmtIP)

	files := map[string]string{
		filepath.Join(paths.NetworkdDir, "10-nexvia-br_lan1.netdev"):                             netdev,
		filepath.Join(paths.NetworkdDir, fmt.Sprintf("15-nexvia-br_lan1-%s.network", lanIface)): memberNet,
		filepath.Join(paths.NetworkdDir, "20-nexvia-br_lan1.network"):                            bridgeNet,
		filepath.Join(paths.NftablesDir, "nexvia_base.nft"):                                      bootstrapNft,
		paths.APIDefaultFile:                                                                     apiDef,
	}
	if wanIface != "" && wanMode != "none" {
		files[filepath.Join(paths.NetworkdDir, "25-nexvia-wan1.network")] = fmt.Sprintf("[Match]\nName=%s\n\n[Network]\nDHCP=yes\nIPv6AcceptRA=yes\n", wanIface)
	}
	for p, content := range files {
		if p == "" {
			continue
		}
		if err := store.AtomicWriteFile(p, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", p, err)
		}
	}
	if applySystem {
		if bin, err := exec.LookPath("sysctl"); err == nil && wanIface != "" {
			_, _ = exec.Command(bin, "-w", "net.ipv4.ip_forward=1").CombinedOutput()
			_, _ = exec.Command(bin, "-w", "net.ipv6.conf.all.forwarding=1").CombinedOutput()
		}
		if bin, err := exec.LookPath("nft"); err == nil {
			if out, err := exec.Command(bin, "-f", filepath.Join(paths.NftablesDir, "nexvia_base.nft")).CombinedOutput(); err != nil {
				return fmt.Errorf("nft apply failed: %w: %s", err, strings.TrimSpace(string(out)))
			}
		}
		if _, err := os.Stat("/run/systemd/system"); err == nil {
			if bin, err := exec.LookPath("networkctl"); err == nil {
				_, _ = exec.Command(bin, "reload").CombinedOutput()
			}
			if bin, err := exec.LookPath("systemctl"); err == nil {
				_, _ = exec.Command(bin, "restart", "nexvia-api.service", "nexvia-dnsmasq.service").CombinedOutput()
			}
		}
	}
	return nil
}

func runLocalConsole(paths adapter.SystemPaths, art store.ArtifactStore, artDir string, applySystem bool) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n============================================================")
		fmt.Println("  Nexvia Local Trusted Console (D82 · Offline & No Default Password)")
		fmt.Println("============================================================")
		if out, err := exec.Command("ip", "-br", "link").CombinedOutput(); err == nil {
			fmt.Println("Detected interfaces:")
			fmt.Print(string(out))
		}
		fmt.Println("------------------------------------------------------------")
		fmt.Println("1) Bind LAN & WAN ports (default LAN 10.10.10.1/24, WAN DHCP)")
		fmt.Println("2) Show last-good & emergency status")
		fmt.Println("3) Emergency restore last-good configuration")
		fmt.Println("q) Exit console menu")
		fmt.Print("Select [1/2/3/q]: ")
		choice, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		switch strings.TrimSpace(choice) {
		case "1":
			fmt.Print("Enter LAN physical NIC name (e.g. enp1s0 or ens3): ")
			lanIn, _ := reader.ReadString('\n')
			lanIface := strings.TrimSpace(lanIn)
			if !safeIfaceRe.MatchString(lanIface) || lanIface == "lo" {
				fmt.Printf("Invalid LAN interface: %q\n", lanIface)
				continue
			}
			fmt.Print("Enter WAN physical NIC name (optional, Enter to skip, default DHCP): ")
			wanIn, _ := reader.ReadString('\n')
			wanIface := strings.TrimSpace(wanIn)
			if wanIface != "" && (!safeIfaceRe.MatchString(wanIface) || wanIface == "lo" || wanIface == lanIface) {
				fmt.Printf("Invalid WAN interface: %q\n", wanIface)
				continue
			}
			if err := applyBindPorts(paths, lanIface, wanIface, "dhcp", "10.10.10.1/24", "10.10.10.1", applySystem); err != nil {
				fmt.Printf("Bind failed: %v\n", err)
			} else {
				fmt.Printf("Bound LAN=%s (br_lan1 10.10.10.1/24) WAN=%q (DHCP). Open https://10.10.10.1 from LAN.\n", lanIface, wanIface)
			}
		case "2":
			fmt.Printf("manual_emergency=%v boundaries=%+v\n", isInManualEmergency(artDir), art.BoundaryState())
		case "3":
			fmt.Print("Confirm emergency restore of verified last-good? [yes/NO]: ")
			ans, _ := reader.ReadString('\n')
			if strings.TrimSpace(ans) != "yes" {
				fmt.Println("Cancelled.")
				continue
			}
			env, err := art.LoadVerifiedLastGood()
			if err != nil {
				fmt.Printf("Load last-good failed: %v\n", err)
				continue
			}
			applier := adapter.NewSystemApplier(paths, applySystem)
			if _, err := applier.Apply(context.Background(), env.Config); err != nil {
				fmt.Printf("Restore failed: %v\n", err)
			} else {
				fmt.Printf("Restored last-good v%d (sha256=%s)\n", env.Version, env.SHA256)
			}
		case "q", "Q":
			return
		}
	}
}

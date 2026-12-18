// Command nexvia-rescue is Nexvia's standalone 120s rollback supervisor,
// local trusted management port binder (A01), and offline local console rescue
// binary (SYS-11 / A06). Watchdog and emergency rendering remain independent
// of the Web API, Docker, Omnia, and Internet access. Explicit local account
// recovery uses its SQLite database; encrypted backup restore uses nexvia-ctl.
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
	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/backup"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/iplist"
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
	mode := flag.String("mode", "status", "Mode: status | decrypt-verify | restore-backup | reset-web-account | watch-trial | boot-reconcile | emergency-restore | emergency-enter | emergency-exit | bind-mgmt-port | console")
	trialID := flag.String("trial-id", "", "Trial ID for a one-shot watchdog")
	waitMs := flag.Int("wait-ms", 120000, "Monotonic wait duration in ms for watch-trial mode")
	bindIface := flag.String("iface", "", "Physical NIC name to bind to management bridge br_lan1 (for bind-mgmt-port)")
	wanIface := flag.String("wan-iface", "", "Optional physical NIC name to bind to WAN1 (default DHCP, for bind-mgmt-port)")
	wanMode := flag.String("wan-mode", "dhcp", "WAN1 initial mode: dhcp (default) | none")
	lanCIDR := flag.String("lan-cidr", "10.10.10.1/24", "Management LAN CIDR (for bind-mgmt-port)")
	backupFile := flag.String("backup-file", "", "Path to .age encrypted backup file (for decrypt-verify)")
	passFile := flag.String("passphrase-file", "", "Path to protected file containing passphrase or replacement password")
	username := flag.String("username", "", "Existing enabled Web account for local credential reset")
	nicMapFile := flag.String("nic-map-file", "", "Optional JSON source-interface to destination-interface mapping for local backup restore")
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
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if _, err := applier.Recover(ctx, cfg); err != nil {
			return err
		}
		lists := iplist.Manager{Dir: filepath.Join(filepath.Dir(art.Dir), "iplist")}
		if snap, err := lists.ActiveSnapshot(); err == nil {
			return adapter.ApplyIPListNft(ctx, applier, paths.NftablesDir, snap)
		}
		return nil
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
		restored, env, err := tx.ReconcileTrialWithApply(art, *trialID, applyFn)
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
		if tx.ConfigRecoveryPending(art) {
			fmt.Fprintln(os.Stderr, "config recovery pending: resolve the journal through boot-reconcile before using last-good")
			os.Exit(1)
		}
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
			"mode":         "bind-mgmt-port",
			"execute":      doExecute,
			"iface":        *bindIface,
			"wan_iface":    *wanIface,
			"wan_mode":     *wanMode,
			"bridge":       "br_lan1",
			"lan_cidr":     *lanCIDR,
			"https_listen": mgmtIP + ":443",
			"isolation":    "nftables input_guard allows TCP 443 + DHCP/DNS ONLY on br_lan1 and lo; drops all WAN/other interfaces",
			"networkd_dir": paths.NetworkdDir,
			"nftables_dir": paths.NftablesDir,
			"api_defaults": paths.APIDefaultFile,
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

	case "restore-backup":
		if !doExecute || os.Geteuid() != 0 || *backupFile == "" || *passFile == "" {
			fmt.Fprintln(os.Stderr, "restore-backup requires trusted root, -execute, -backup-file and -passphrase-file")
			os.Exit(2)
		}
		pass, err := readProtectedSecret(*passFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		nicMap := map[string]string{}
		if *nicMapFile != "" {
			data, err := os.ReadFile(*nicMapFile)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if err := json.Unmarshal(data, &nicMap); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		name := filepath.Base(*backupFile)
		if *backupFile != name && filepath.Clean(*backupFile) != filepath.Join("/var/lib/nexvia/backups", name) {
			fmt.Fprintln(os.Stderr, "restore-backup requires an archive in /var/lib/nexvia/backups")
			os.Exit(2)
		}
		payload, _ := json.Marshal(map[string]any{"name": name, "passphrase": pass, "nic_map": nicMap, "local_recovery": true})
		reply, err := ipc.Call("/run/nexvia/ctl.sock", ipc.Request{Action: "backup_restore", OpID: fmt.Sprintf("local-restore-%d", time.Now().UnixNano()), Payload: payload}, 60*time.Second)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if !reply.OK {
			fmt.Fprintln(os.Stderr, reply.Error)
			os.Exit(1)
		}
		fmt.Println(string(reply.Data))

	case "reset-web-account":
		if !doExecute || os.Geteuid() != 0 || *username == "" || *passFile == "" {
			fmt.Fprintln(os.Stderr, "reset-web-account requires trusted root, -execute, -username and -passphrase-file")
			os.Exit(2)
		}
		if status, _ := exec.Command("systemctl", "is-active", "nexvia-api.service").Output(); strings.TrimSpace(string(status)) != "inactive" {
			fmt.Fprintln(os.Stderr, "stop nexvia-api.service before resetting local credentials")
			os.Exit(1)
		}
		pass, err := readProtectedSecret(*passFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		dbPath := "/var/lib/nexvia-api/auth.db"
		if _, err := os.Stat(dbPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		manager, err := auth.OpenPersistentManager(dbPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer manager.Close()
		if err := manager.ResetLocalCredentials(*username, pass); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Local Web credential reset succeeded; start nexvia-api.service and enroll TOTP again.")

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

func readProtectedSecret(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("secret file must be regular and private (0600)")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

func applyBindPorts(paths adapter.SystemPaths, lanIface, wanIface, wanMode, lanCIDR, mgmtIP string, applySystem bool) error {
	// Support single or comma-separated physical NICs for LAN1 (first + bridged members)
	var lanIfaces []string
	for _, part := range strings.Split(lanIface, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			lanIfaces = append(lanIfaces, p)
		}
	}
	if len(lanIfaces) == 0 {
		return fmt.Errorf("at least one physical LAN interface is required")
	}
	primaryLAN := lanIfaces[0]
	netdev := "[NetDev]\nName=br_lan1\nKind=bridge\n"
	bridgeNet := fmt.Sprintf("[Match]\nName=br_lan1\n\n[Link]\nActivationPolicy=always-up\nRequiredForOnline=no-carrier\n\n[Network]\nAddress=%s\nConfigureWithoutCarrier=yes\n", lanCIDR)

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

	// N3710-D02: Keep bootstrap dnsmasq DHCP pool & listen-address synchronized with custom management CIDR
	dhcpLine := ""
	if pfx, err := netip.ParsePrefix(lanCIDR); err == nil && pfx.Addr().Is4() && pfx.Bits() == 24 {
		b4 := pfx.Masked().Addr().As4()
		startIP := netip.AddrFrom4([4]byte{b4[0], b4[1], b4[2], 100}).String()
		endIP := netip.AddrFrom4([4]byte{b4[0], b4[1], b4[2], 199}).String()
		dhcpLine = fmt.Sprintf("dhcp-range=%s,%s,12h\ndhcp-option=option:router,%s\ndhcp-option=option:dns-server,%s\n", startIP, endIP, mgmtIP, mgmtIP)
	}
	bootstrapDnsmasq := fmt.Sprintf(
		"# Managed by Nexvia bind-mgmt-port (N3710-D02)\nbind-interfaces\nno-resolv\nno-hosts\ndomain-needed\nbogus-priv\nport=53\ninterface=br_lan1\nlisten-address=%s\nserver=127.0.0.1#5335\nlocal=/home.arpa/\naddress=/nexvia.home.arpa/%s\n%sdhcp-leasefile=/var/lib/misc/dnsmasq.leases\n",
		mgmtIP, mgmtIP, dhcpLine,
	)

	files := map[string]string{
		filepath.Join(paths.NetworkdDir, "10-nexvia-br_lan1.netdev"):  netdev,
		filepath.Join(paths.NetworkdDir, "20-nexvia-br_lan1.network"): bridgeNet,
		filepath.Join(paths.NetworkdDir, "99-nexvia-unused.network"):  "[Match]\nType=ether\n\n[Link]\nUnmanaged=yes\nRequiredForOnline=no\n",
		filepath.Join(paths.NftablesDir, "nexvia_base.nft"):           bootstrapNft,
		paths.APIDefaultFile: apiDef,
	}
	for _, li := range lanIfaces {
		files[filepath.Join(paths.NetworkdDir, fmt.Sprintf("15-nexvia-br_lan1-%s.network", li))] = fmt.Sprintf("[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\nBridge=br_lan1\n", li)
	}
	if paths.DnsmasqDir != "" {
		files[filepath.Join(paths.DnsmasqDir, "nexvia.conf")] = bootstrapDnsmasq
	}
	if wanIface != "" && wanMode != "none" {
		files[filepath.Join(paths.NetworkdDir, "25-nexvia-wan1.network")] = fmt.Sprintf("[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\nDHCP=yes\nIPv6AcceptRA=yes\n", wanIface)
	}
	// N3710-D01: Persist structured console port binding so Web InitWizard inherits LAN/WAN/CIDR seamlessly
	bootMeta, _ := json.MarshalIndent(map[string]any{
		"lan_iface":  primaryLAN,
		"lan_ifaces": lanIfaces,
		"wan_iface":  wanIface,
		"wan_mode":   wanMode,
		"lan_cidr":   lanCIDR,
		"mgmt_ip":    mgmtIP,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	}, "", "  ")
	bootMetaPath := "/var/lib/nexvia/bootstrap_ports.json"
	if paths.NetworkdDir != "/etc/systemd/network" {
		bootMetaPath = filepath.Join(filepath.Dir(paths.NetworkdDir), "bootstrap_ports.json")
	}
	files[bootMetaPath] = string(bootMeta) + "\n"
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
			if bin, err := exec.LookPath("systemctl"); err == nil {
				// Restart systemd-networkd so ports transitioning from 99-nexvia-unused.network (Unmanaged=yes)
				// bind immediately without blocking on unplugged WAN carrier.
				_, _ = exec.Command(bin, "restart", "systemd-networkd.service").CombinedOutput()
				time.Sleep(1500 * time.Millisecond)
				_, _ = exec.Command(bin, "restart", "nexvia-api.service", "nexvia-dnsmasq.service").CombinedOutput()
			} else if bin, err := exec.LookPath("networkctl"); err == nil {
				_, _ = exec.Command(bin, "reload").CombinedOutput()
			}
		}
	}
	return nil
}

func formatLANProductSummary(zh bool, members []string, cidr string) string {
	if len(members) == 0 {
		if zh {
			return fmt.Sprintf("LAN1：未绑定物理网口，管理 IP %s", cidr)
		}
		return fmt.Sprintf("LAN1: unbound, Mgmt IP %s", cidr)
	}
	if len(members) == 1 {
		if zh {
			return fmt.Sprintf("LAN1：绑定 %s，共 1 个物理网口，管理 IP %s", members[0], cidr)
		}
		return fmt.Sprintf("LAN1: bound %s (1 physical port), Mgmt IP %s", members[0], cidr)
	}
	if zh {
		return fmt.Sprintf("LAN1：绑定 %s，桥接 %s，共 %d 个物理网口，管理 IP %s", members[0], strings.Join(members[1:], "、"), len(members), cidr)
	}
	return fmt.Sprintf("LAN1: bound %s, bridged %s (%d physical ports), Mgmt IP %s", members[0], strings.Join(members[1:], ", "), len(members), cidr)
}

func formatSpeedLabel(zh bool, carrier bool, mbps int) string {
	if !carrier {
		if zh {
			return "未插线"
		}
		return "NO-LINK"
	}
	if mbps >= 1000 && mbps%1000 == 0 {
		return fmt.Sprintf("%dG", mbps/1000)
	}
	if mbps > 0 {
		return fmt.Sprintf("%dM", mbps)
	}
	if zh {
		return "已连接"
	}
	return "LINK-UP"
}

func printPhysicalNICs(zh bool, lanMembers []string, wanBound string) {
	st := adapter.ReadRuntimeState(context.Background(), nil)
	lanSet := map[string]bool{}
	for _, m := range lanMembers {
		lanSet[m] = true
	}
	if zh {
		fmt.Println("物理网卡状态:")
	} else {
		fmt.Println("Physical NICs:")
	}
	count := 0
	for _, nic := range st.Interfaces {
		if !nic.IsPhysical {
			continue
		}
		count++
		role := "未绑定"
		if !zh {
			role = "Unbound"
		}
		if wanBound != "" && nic.Name == wanBound {
			role = "WAN1"
		} else if lanSet[nic.Name] {
			role = "LAN1"
		}
		fmt.Printf("  %-10s %-8s %-8s %s\n", nic.Name, role, formatSpeedLabel(zh, nic.Carrier, nic.SpeedMbps), nic.MAC)
	}
	if count == 0 {
		if zh {
			fmt.Println("  （暂未检测到物理以太网口）")
		} else {
			fmt.Println("  (No physical Ethernet NICs detected)")
		}
	}
}

func runLocalConsole(paths adapter.SystemPaths, art store.ArtifactStore, artDir string, applySystem bool) {
	reader := bufio.NewReader(os.Stdin)
	zh := strings.ToLower(os.Getenv("NEXVIA_CONSOLE_LANG")) != "en"
	tr := func(cn, en string) string {
		if zh {
			return cn
		}
		return en
	}
	readPrompt := func(prompt string) (string, bool) {
		fmt.Print(prompt)
		s, err := reader.ReadString('\n')
		if err != nil {
			return "", false
		}
		return strings.TrimSpace(s), true
	}
	for {
		fmt.Println("\n======================================================================")
		fmt.Println(tr(
			"  Nexvia 本地可信控制台（离线维护 · 无默认密码 · 不开放底层 Shell）",
			"  Nexvia Local Trusted Console (Offline · No Default Password · No Root Shell)",
		))
		fmt.Println("======================================================================")
		host, _ := os.Hostname()
		mgmtAddr := "10.10.10.1/24"
		var lanMembers []string
		wanBound, wanMode := "", "dhcp"
		if raw, err := os.ReadFile("/var/lib/nexvia/bootstrap_ports.json"); err == nil {
			var bm struct {
				LANIface  string   `json:"lan_iface"`
				LANIfaces []string `json:"lan_ifaces"`
				WANIface  string   `json:"wan_iface"`
				WANMode   string   `json:"wan_mode"`
				LANCIDR   string   `json:"lan_cidr"`
			}
			if json.Unmarshal(raw, &bm) == nil {
				if bm.LANCIDR != "" {
					mgmtAddr = bm.LANCIDR
				}
				if len(bm.LANIfaces) > 0 {
					lanMembers = bm.LANIfaces
				} else if bm.LANIface != "" {
					lanMembers = []string{bm.LANIface}
				}
				wanBound = bm.WANIface
				if bm.WANMode != "" {
					wanMode = bm.WANMode
				}
			}
		}
		lanBound := ""
		if len(lanMembers) > 0 {
			lanBound = lanMembers[0]
		}
		fmt.Printf(tr("主机: %s | 管理入口: https://%s\n", "Host: %s | Web Mgmt: https://%s\n"),
			host, strings.Split(mgmtAddr, "/")[0])
		fmt.Println("  " + formatLANProductSummary(zh, lanMembers, mgmtAddr))
		if wanBound != "" && wanMode != "none" {
			fmt.Printf(tr("  WAN1：绑定 %s，接入方式 %s\n", "  WAN1: bound %s, mode %s\n"), wanBound, strings.ToUpper(wanMode))
		} else {
			fmt.Println(tr("  WAN1：未绑定", "  WAN1: unbound"))
		}
		printPhysicalNICs(zh, lanMembers, wanBound)
		fmt.Println("----------------------------------------------------------------------")
		fmt.Println(tr("1) 绑定 LAN1 / WAN1 物理网口与管理地址（支持逗号多口桥接，默认 10.10.10.1/24）", "1) Bind LAN1 / WAN1 physical NICs & Mgmt CIDR (comma-separated for bridge)"))
		fmt.Println(tr("2) 查看物理网口详情与网卡闪灯识别 (ethtool -p)", "2) Physical NIC details & LED blink identify (ethtool -p)"))
		fmt.Println(tr("3) 基础外网设置（WAN1 切换 DHCP / 静态 IP / PPPoE）", "3) Basic WAN1 setup (DHCP / Static IP / PPPoE)"))
		fmt.Println(tr("4) 检查核心网络服务状态与本地 DNS 连通性", "4) Check core network services & local DNS health"))
		fmt.Println(tr("5) 恢复管理访问（重置 LAN1 管理地址为 10.10.10.1/24 并重启网关）", "5) Restore management access (reset LAN1 to 10.10.10.1/24)"))
		fmt.Println(tr("6) 恢复上次正常配置 (最近有效恢复点)", "6) Restore last verified configuration"))
		fmt.Println(tr("7) 恢复出厂配置（仅清除 Nexvia 业务配置，不擦除系统盘）", "7) Factory reset Nexvia config (preserves Debian OS)"))
		fmt.Println(tr("8) 重启系统 / 关机", "8) Reboot / Poweroff"))
		fmt.Println(tr("L) 切换显示语言 (中文 / English)    q) 退出菜单", "L) Switch Language (zh/en)    q) Exit menu"))

		choice, ok := readPrompt(tr("请选择操作 [1-8/L/q]: ", "Select [1-8/L/q]: "))
		if !ok {
			return
		}
		switch strings.ToLower(choice) {
		case "l":
			zh = !zh
		case "1":
			lanInput, ok := readPrompt(tr("请输入 LAN1 物理网口名（多口桥接用逗号分隔，如 enp1s0 或 enp1s0,enp2s0）: ", "Enter LAN1 physical NIC(s) (comma-separated, e.g. enp1s0,enp2s0): "))
			if !ok {
				return
			}
			var parsedLAN []string
			validLAN := true
			for _, part := range strings.Split(lanInput, ",") {
				p := strings.TrimSpace(part)
				if p == "" {
					continue
				}
				if !safeIfaceRe.MatchString(p) || !adapter.IsPhysicalNIC(p) {
					fmt.Printf(tr("无效或非物理网卡名称（禁止绑定网桥/虚拟口）: %q\n", "Invalid or non-physical NIC (bridges/virtual interfaces forbidden): %q\n"), p)
					validLAN = false
					break
				}
				parsedLAN = append(parsedLAN, p)
			}
			if !validLAN || len(parsedLAN) == 0 {
				continue
			}
			wanIface, ok := readPrompt(tr("请输入 WAN1 物理网口名（可选，直接回车跳过，默认 DHCP）: ", "Enter WAN1 physical NIC (optional, Enter to skip, default DHCP): "))
			if !ok {
				return
			}
			if wanIface != "" {
				inLAN := false
				for _, m := range parsedLAN {
					if m == wanIface {
						inLAN = true
					}
				}
				if !safeIfaceRe.MatchString(wanIface) || !adapter.IsPhysicalNIC(wanIface) || inLAN {
					fmt.Printf(tr("无效的 WAN1 物理网卡名或与 LAN1 冲突: %q\n", "Invalid WAN1 physical NIC or conflicts with LAN1: %q\n"), wanIface)
					continue
				}
			}
			lanCIDR, ok := readPrompt(tr("请输入 LAN1 管理网段 [默认 10.10.10.1/24]: ", "Enter LAN1 Management CIDR [10.10.10.1/24]: "))
			if !ok {
				return
			}
			if lanCIDR == "" {
				lanCIDR = "10.10.10.1/24"
			}
			pfx, err := netip.ParsePrefix(lanCIDR)
			if err != nil || !pfx.Addr().Is4() {
				fmt.Printf(tr("无效的 IPv4 网段: %q\n", "Invalid IPv4 LAN CIDR: %q\n"), lanCIDR)
				continue
			}
			mgmtIP := pfx.Addr().String()
			if err := applyBindPorts(paths, strings.Join(parsedLAN, ","), wanIface, "dhcp", lanCIDR, mgmtIP, applySystem); err != nil {
				fmt.Printf(tr("绑定失败: %v\n", "Bind failed: %v\n"), err)
			} else {
				fmt.Println(tr("绑定成功：", "Bound successfully: ") + formatLANProductSummary(zh, parsedLAN, lanCIDR))
				fmt.Printf(tr("请从局域网访问 https://%s 完成初始化。\n", "Open https://%s from LAN to finish initialization.\n"), mgmtIP)
			}
		case "2":
			printPhysicalNICs(zh, lanMembers, wanBound)
			nic, ok := readPrompt(tr("输入要闪灯识别 10 秒的物理网口名（回车返回）: ", "Enter physical NIC name to blink LED for 10s (Enter to skip): "))
			if !ok {
				return
			}
			if nic != "" && safeIfaceRe.MatchString(nic) && adapter.IsPhysicalNIC(nic) {
				if out, err := exec.Command("ethtool", "-p", nic, "10").CombinedOutput(); err != nil {
					fmt.Printf(tr("闪灯识别不支持或失败（部分网卡驱动如 r8169 不支持闪灯，可单口插拔网线识别）: %v %s\n",
						"LED blink unsupported/failed: %v %s\n"), err, strings.TrimSpace(string(out)))
				} else {
					fmt.Println(tr("闪灯识别完成。", "LED blink completed."))
				}
			}
		case "3":
			wIf, ok := readPrompt(tr("请输入 WAN1 物理网口名: ", "Enter WAN1 physical NIC: "))
			if !ok {
				return
			}
			if !safeIfaceRe.MatchString(wIf) || !adapter.IsPhysicalNIC(wIf) {
				fmt.Printf(tr("无效或非物理网卡: %q\n", "Invalid or non-physical NIC: %q\n"), wIf)
				continue
			}
			modeIn, ok := readPrompt(tr("请选择 WAN1 模式 [1=DHCP / 2=静态IP / 3=PPPoE]: ", "Select WAN1 mode [1=DHCP / 2=Static / 3=PPPoE]: "))
			if !ok {
				return
			}
			switch modeIn {
			case "1":
				content := fmt.Sprintf("[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\nDHCP=yes\nIPv6AcceptRA=yes\n", wIf)
				if err := store.AtomicWriteFile(filepath.Join(paths.NetworkdDir, "25-nexvia-wan1.network"), []byte(content), 0o644); err != nil {
					fmt.Printf("write failed: %v\n", err)
				} else if applySystem {
					_, _ = exec.Command("systemctl", "restart", "systemd-networkd.service").CombinedOutput()
					fmt.Println(tr("WAN1 已切换为 DHCP 模式。", "WAN1 switched to DHCP."))
				}
			case "2":
				cidr, _ := readPrompt(tr("静态 IP/掩码（如 192.168.1.2/24）: ", "Static IP/CIDR (e.g. 192.168.1.2/24): "))
				gw, _ := readPrompt(tr("默认网关（如 192.168.1.1）: ", "Gateway (e.g. 192.168.1.1): "))
				if _, err := netip.ParsePrefix(cidr); err != nil {
					fmt.Println(tr("无效 CIDR。", "Invalid CIDR."))
					continue
				}
				if _, err := netip.ParseAddr(gw); err != nil {
					fmt.Println(tr("无效网关 IP。", "Invalid gateway IP."))
					continue
				}
				content := fmt.Sprintf("[Match]\nName=%s\n\n[Link]\nRequiredForOnline=no\n\n[Network]\nAddress=%s\nGateway=%s\n", wIf, cidr, gw)
				if err := store.AtomicWriteFile(filepath.Join(paths.NetworkdDir, "25-nexvia-wan1.network"), []byte(content), 0o644); err != nil {
					fmt.Printf("write failed: %v\n", err)
				} else if applySystem {
					_, _ = exec.Command("systemctl", "restart", "systemd-networkd.service").CombinedOutput()
					fmt.Println(tr("WAN1 静态 IP 已应用。", "WAN1 Static IP applied."))
				}
			case "3":
				user, _ := readPrompt(tr("PPPoE 宽带账号: ", "PPPoE username: "))
				pass, _ := readPrompt(tr("PPPoE 宽带密码: ", "PPPoE password: "))
				if user == "" || pass == "" {
					fmt.Println(tr("账号和密码不能为空。", "Username and password required."))
					continue
				}
				peer := fmt.Sprintf("plugin pppoe.so %s\nuser %q\nnoauth\ndefaultroute\nreplacedefaultroute\npersist\nmaxfail 0\nholdoff 5\nmtu 1492\nmru 1492\n+ipv6\nipv6cp-use-ipaddr\n", wIf, user)
				secret := fmt.Sprintf("%q * %q *\n", user, pass)
				_ = store.AtomicWriteFile(filepath.Join(paths.PPPPeersDir, "nexvia-wan1"), []byte(peer), 0o600)
				_ = store.AtomicWriteFile(filepath.Join(paths.PPPDir, "chap-secrets"), []byte(secret), 0o600)
				_ = store.AtomicWriteFile(filepath.Join(paths.PPPDir, "pap-secrets"), []byte(secret), 0o600)
				if applySystem {
					_, _ = exec.Command("systemctl", "enable", "--now", "nexvia-pppoe@wan1.service").CombinedOutput()
				}
				fmt.Println(tr("WAN1 PPPoE 拨号已启动。", "WAN1 PPPoE dialer started."))
			}
		case "4":
			fmt.Println(tr("--- 核心网络与管理服务状态 ---", "--- Core Services Status ---"))
			for _, u := range []string{"systemd-networkd", "nftables", "unbound", "dnsdist", "nexvia-dnsmasq", "nexvia-ctl", "nexvia-api"} {
				out, _ := exec.Command("systemctl", "is-active", u).CombinedOutput()
				fmt.Printf("  %-20s : %s\n", u, strings.TrimSpace(string(out)))
			}
			fmt.Printf("  manual_emergency=%v boundaries=%+v\n", isInManualEmergency(artDir), art.BoundaryState())
		case "5":
			ans, _ := readPrompt(tr("确认将管理地址重置为 10.10.10.1/24 并重启管理服务？[yes/NO]: ", "Confirm reset mgmt IP to 10.10.10.1/24? [yes/NO]: "))
			if ans != "yes" {
				fmt.Println(tr("已取消。", "Cancelled."))
				continue
			}
			targetLAN := lanBound
			if targetLAN == "" || targetLAN == "-" {
				targetLAN, _ = readPrompt(tr("请输入 LAN 物理网口名: ", "Enter LAN physical NIC: "))
			}
			if !safeIfaceRe.MatchString(targetLAN) || targetLAN == "lo" {
				fmt.Println(tr("无效 LAN 网口。", "Invalid LAN NIC."))
				continue
			}
			if err := applyBindPorts(paths, targetLAN, "", "none", "10.10.10.1/24", "10.10.10.1", applySystem); err != nil {
				fmt.Printf(tr("恢复失败: %v\n", "Restore failed: %v\n"), err)
			} else {
				fmt.Println(tr("管理访问已重置为 https://10.10.10.1。", "Management access restored to https://10.10.10.1."))
			}
		case "6":
			ans, _ := readPrompt(tr("确认恢复最近一次有效配置 (last_good)？[yes/NO]: ", "Confirm restore verified last-good? [yes/NO]: "))
			if ans != "yes" {
				fmt.Println(tr("已取消。", "Cancelled."))
				continue
			}
			env, err := art.LoadVerifiedLastGood()
			if err != nil {
				fmt.Printf(tr("读取恢复点失败: %v\n", "Load last-good failed: %v\n"), err)
				continue
			}
			applier := adapter.NewSystemApplier(paths, applySystem)
			if _, err := applier.Apply(context.Background(), env.Config); err != nil {
				fmt.Printf(tr("恢复失败: %v\n", "Restore failed: %v\n"), err)
			} else {
				fmt.Printf(tr("已恢复至有效配置 v%d (sha256=%s)\n", "Restored last-good v%d (sha256=%s)\n"), env.Version, env.SHA256)
			}
		case "7":
			ans, _ := readPrompt(tr("高风险：将清除 Nexvia 业务配置与 Web 管理员账号（不擦除系统盘）。请输入 FACTORY 确认: ",
				"HIGH RISK: Clears Nexvia config & Web admin (OS intact). Type FACTORY to confirm: "))
			if ans != "FACTORY" {
				fmt.Println(tr("已取消。", "Cancelled."))
				continue
			}
			if applySystem {
				_, _ = exec.Command("systemctl", "stop", "nexvia-api.service", "nexvia-ctl.service").CombinedOutput()
				for _, p := range []string{"/var/lib/nexvia-api", "/var/lib/nexvia/nexvia.db", "/var/lib/nexvia/nexvia.db-wal", "/var/lib/nexvia/nexvia.db-shm", "/var/lib/nexvia/last-good", "/var/lib/nexvia/bootstrap_ports.json"} {
					_ = os.RemoveAll(p)
				}
				_ = os.MkdirAll("/var/lib/nexvia-api", 0o750)
				_ = os.MkdirAll("/var/lib/nexvia/last-good", 0o700)
				_, _ = exec.Command("systemctl", "start", "nexvia-ctl.service", "nexvia-api.service").CombinedOutput()
			}
			fmt.Println(tr("出厂配置重置完成，请重新绑定网口并访问 Web 初始化。", "Factory config reset complete. Re-bind ports and initialize via Web."))
		case "8":
			act, _ := readPrompt(tr("输入 reboot 重启系统，或输入 poweroff 关机（其他取消）: ", "Type 'reboot' or 'poweroff' (other to cancel): "))
			if act == "reboot" && applySystem {
				_, _ = exec.Command("systemctl", "reboot").CombinedOutput()
			} else if act == "poweroff" && applySystem {
				_, _ = exec.Command("systemctl", "poweroff").CombinedOutput()
			} else {
				fmt.Println(tr("已取消。", "Cancelled."))
			}
		case "q":
			return
		}
	}
}

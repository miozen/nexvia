package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
	"golang.org/x/sys/unix"
)

// CommandRunner executes fixed OS commands with explicit argument slices (zero shell).
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
	LookPath(file string) (string, error)
}

// OSRunner executes real Linux commands via os/exec.
type OSRunner struct{}

func (OSRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

func (OSRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

// SystemPaths defines the real Debian 13 target paths managed by Nexvia.
type SystemPaths struct {
	NetworkdDir        string // /etc/systemd/network
	RuntimeNetworkdDir string // /run/systemd/network (PD runtime drop-ins)
	NftablesDir        string // /etc/nftables.d
	UnboundDir         string // /etc/unbound/unbound.conf.d
	DnsmasqDir         string // /etc/dnsmasq.d
	DnsdistDir         string // /etc/dnsdist
	PPPPeersDir        string // /etc/ppp/peers
	PPPDir             string // /etc/ppp
	ChronyDir          string // /etc/chrony/conf.d
	SysctlDir          string // /etc/sysctl.d
	APIDefaultFile     string // /etc/default/nexvia-api (optional; syncs explicit LAN IP)
}

// DefaultDebianPaths returns standard Debian 13 (trixie) managed config locations.
func DefaultDebianPaths() SystemPaths {
	return SystemPaths{
		NetworkdDir:        "/etc/systemd/network",
		RuntimeNetworkdDir: "/run/systemd/network",
		NftablesDir:        "/etc/nftables.d",
		UnboundDir:         "/etc/unbound/unbound.conf.d",
		DnsmasqDir:         "/etc/dnsmasq.d",
		DnsdistDir:         "/etc/dnsdist",
		PPPPeersDir:        "/etc/ppp/peers",
		PPPDir:             "/etc/ppp",
		ChronyDir:          "/etc/chrony/conf.d",
		SysctlDir:          "/etc/sysctl.d",
		APIDefaultFile:     "/etc/default/nexvia-api",
	}
}

// ApplyReport captures the real execution outcome of applying a BaseConfig to Linux.
type ApplyReport struct {
	FilesWritten  []string `json:"files_written"`
	CommandsRun   []string `json:"commands_run"`
	PreflightOK   bool     `json:"preflight_ok"`
	AppliedLive   bool     `json:"applied_live"`
	RolledBack    bool     `json:"rolled_back"`
	RollbackError string   `json:"rollback_error,omitempty"`
	AppliedAtUTC  string   `json:"applied_at_utc"`
}

// SystemApplier renders, pre-flight checks, atomically writes, and applies
// Nexvia base network/firewall/DNS/sysctl configs on Linux with automatic
// snapshot rollback on failure.
type SystemApplier struct {
	Paths       SystemPaths
	Runner      CommandRunner
	ApplySystem bool // When true, execute live nft/sysctl/networkctl/systemctl reloads
}

func NewSystemApplier(paths SystemPaths, applySystem bool) *SystemApplier {
	return &SystemApplier{
		Paths:       paths,
		Runner:      OSRunner{},
		ApplySystem: applySystem,
	}
}

// RenderSysctl generates kernel forwarding and bridge-netfilter isolation sysctls.
func RenderSysctl(cfg domain.BaseConfig) string {
	var b strings.Builder
	b.WriteString("# Managed by Nexvia (R1-A)\n")
	b.WriteString("net.ipv4.ip_forward = 1\n")
	b.WriteString("net.ipv6.conf.all.forwarding = 1\n")
	if cfg.Policy.DisableBridgeNF {
		b.WriteString("net.bridge.bridge-nf-call-iptables = 0\n")
		b.WriteString("net.bridge.bridge-nf-call-ip6tables = 0\n")
	}
	return b.String()
}

// RenderNftablesAtomic wraps RenderNftables with an idempotent table declaration
// so `nft -f` atomically replaces only table inet nexvia_base without flushing
// unrelated tables.
func RenderNftablesAtomic(cfg domain.BaseConfig) string {
	return RenderNftablesAtomicWithHandoff(cfg, true, true)
}

// RenderNftablesAtomicWithHandoff renders atomic nftables with real per-family
// proxy handoff deliverability (AUD-P1-003).
func RenderNftablesAtomicWithHandoff(cfg domain.BaseConfig, v4Deliverable, v6Deliverable bool) string {
	var b strings.Builder
	b.WriteString("#!/usr/sbin/nft -f\n")
	b.WriteString("table inet nexvia_base\n")
	b.WriteString("flush table inet nexvia_base\n\n")
	// Inactive association generations must never survive config application.
	b.WriteString("add set inet nexvia_base dns_assoc_v4 { type ifname . ipv4_addr . ipv4_addr; flags timeout; }\nflush set inet nexvia_base dns_assoc_v4\n")
	b.WriteString("add set inet nexvia_base dns_assoc_v6 { type ifname . ipv6_addr . ipv6_addr; flags timeout; }\nflush set inet nexvia_base dns_assoc_v6\n")
	b.WriteString("add set inet nexvia_base dns_assoc_ready { type nf_proto; flags timeout; }\nflush set inet nexvia_base dns_assoc_ready\n")
	// nft flush table preserves named sets and their elements. A new ACL
	// policy must reset the readiness marker and old timed permissions.
	if hasTimedACL(cfg.Security.ACLRules) {
		b.WriteString("add set inet nexvia_base acl_time_ready { type nf_proto; }\nflush set inet nexvia_base acl_time_ready\n")
		for i, acl := range cfg.Security.ACLRules {
			if acl.ExpiresAt == "" {
				continue
			}
			fmt.Fprintf(&b, "add set inet nexvia_base acl_time_%d { type nf_proto; flags timeout; }\nflush set inet nexvia_base acl_time_%d\n", i, i)
		}
	}
	b.WriteString(RenderNftablesWithHandoff(cfg, v4Deliverable, v6Deliverable))
	// A logical LAN bridge contains only untagged traffic. Configured tagged
	// VLANs are demultiplexed by the VLAN device before the bridge hook;
	// residual tags must not cross into a native LAN (including hybrid ports).
	b.WriteString("\ntable bridge nexvia_lan_l2\nflush table bridge nexvia_lan_l2\n")
	b.WriteString("table bridge nexvia_lan_l2 {\n    chain ingress_guard {\n        type filter hook prerouting priority -300; policy accept;\n")
	for _, lan := range cfg.LANs {
		fmt.Fprintf(&b, "        meta ibrname %q ether type { 0x8100, 0x88a8 } drop\n", lan.BridgeName)
	}
	b.WriteString("    }\n}\n")
	return b.String()
}

// ProbeProxyHandoffDeliverability probes real Linux table 100 & px_in readiness per address family (AUD-P1-003).
func ProbeProxyHandoffDeliverability(ctx context.Context, runner CommandRunner) (v4OK, v6OK bool) {
	if runner == nil {
		return false, false
	}
	if out, err := runner.Run(ctx, "ip", "link", "show", "dev", "px_in"); err != nil || !strings.Contains(string(out), "UP") {
		return false, false
	}
	if out, err := runner.Run(ctx, "ip", "-4", "route", "show", "table", "100"); err == nil && strings.Contains(string(out), "px_in") {
		v4OK = true
	}
	if out, err := runner.Run(ctx, "ip", "-6", "route", "show", "table", "100"); err == nil && strings.Contains(string(out), "px_in") {
		v6OK = true
	}
	return v4OK, v6OK
}

type fileSnapshot struct {
	path    string
	existed bool
	content []byte
	mode    os.FileMode
}

// A physical port entering/leaving a managed role may be stuck in the
// Unmanaged=yes catch-all until networkd is restarted. Ordinary edits to a
// configured link can use networkctl reload without stopping other clients.
func physicalNetworkBinding(path, content string) string {
	name := filepath.Base(path)
	if !strings.HasPrefix(name, "15-nexvia-port-") && !strings.HasPrefix(name, "25-nexvia-wan-") {
		return ""
	}
	match, ok := strings.CutPrefix(content, "[Match]\nName=")
	if !ok {
		return ""
	}
	iface, _, _ := strings.Cut(match, "\n")
	return iface
}

// networkd reloads removed configuration files but deliberately retains
// their kernel netdevs. Delete only our removed bridge/VLAN definitions.
func removeManagedNetdev(ctx context.Context, runner CommandRunner, content string) error {
	var name, kind, section string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		if section != "[NetDev]" {
			continue
		}
		if key, value, ok := strings.Cut(line, "="); ok {
			switch key {
			case "Name":
				name = value
			case "Kind":
				kind = value
			}
		}
	}
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, "*?[] \t\r\n") || (kind != "bridge" && kind != "vlan") {
		return errors.New("invalid managed netdev definition")
	}
	if _, err := os.Stat(filepath.Join("/sys/class/net", name)); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	out, err := runner.Run(ctx, "networkctl", "--json=short", "status", name)
	if err != nil {
		return fmt.Errorf("inspect removed netdev %s: %w", name, err)
	}
	var link struct {
		Name string
		Kind string
	}
	if err := json.Unmarshal(out, &link); err != nil {
		return err
	}
	if link.Name != name || link.Kind != kind {
		return fmt.Errorf("removed netdev %s does not match managed kind %s", name, kind)
	}
	if out, err := runner.Run(ctx, "networkctl", "delete", name); err != nil {
		return fmt.Errorf("delete removed netdev %s: %w: %s", name, err, out)
	}
	return nil
}

// Apply validates cfg, runs pre-flight checks, atomically writes managed files,
// and reloads Linux subsystems when ApplySystem is enabled. Any failure restores
// the exact previous file snapshot and attempts to re-apply it.
func (a *SystemApplier) Apply(ctx context.Context, cfg domain.BaseConfig) (ApplyReport, error) {
	return a.apply(ctx, cfg, false)
}

// Recover reapplies live state even when an interrupted operation restored the
// files without subsequently restoring the running services.
func (a *SystemApplier) Recover(ctx context.Context, cfg domain.BaseConfig) (ApplyReport, error) {
	return a.apply(ctx, cfg, true)
}

func (a *SystemApplier) apply(ctx context.Context, cfg domain.BaseConfig, recovering bool) (ApplyReport, error) {
	if err := cfg.Validate(); err != nil {
		return ApplyReport{}, fmt.Errorf("config validation failed: %w", err)
	}
	if len(lineEntries(cfg)) > (proxyRulePriority-lineRuleBase)/3 {
		return ApplyReport{}, errors.New("expanded WAN line rules exceed the available policy priority range")
	}
	runner := a.Runner
	if runner == nil {
		runner = OSRunner{}
	}

	// Build target file map with strict path containment.
	targets := map[string]string{}
	for name, content := range RenderNetworkd(cfg) {
		p, err := safeJoin(a.Paths.NetworkdDir, name)
		if err != nil {
			return ApplyReport{}, err
		}
		targets[p] = content
	}
	nftPath, err := safeJoin(a.Paths.NftablesDir, "nexvia_base.nft")
	if err != nil {
		return ApplyReport{}, err
	}
	v4Deliv, v6Deliv := true, true
	if a.ApplySystem {
		v4Deliv, v6Deliv = ProbeProxyHandoffDeliverability(ctx, runner)
	}
	targets[nftPath] = RenderNftablesAtomicWithHandoff(cfg, v4Deliv, v6Deliv)

	ubPath, err := safeJoin(a.Paths.UnboundDir, "nexvia.conf")
	if err != nil {
		return ApplyReport{}, err
	}
	targets[ubPath] = RenderUnbound(cfg)

	dmPath, err := safeJoin(a.Paths.DnsmasqDir, "nexvia.conf")
	if err != nil {
		return ApplyReport{}, err
	}
	targets[dmPath] = RenderDnsmasq(cfg)

	var ddPath, ingressPath, associationPath string
	if a.Paths.DnsdistDir != "" {
		ddPath, err = safeJoin(a.Paths.DnsdistDir, "dnsdist.conf")
		if err != nil {
			return ApplyReport{}, err
		}
		targets[ddPath] = RenderDnsdist(cfg)
		ingressPath, err = safeJoin(a.Paths.DnsdistDir, "dnsdist-ingress.conf")
		if err != nil {
			return ApplyReport{}, err
		}
		associationPath, err = safeJoin(a.Paths.DnsdistDir, "nexvia-association.json")
		if err != nil {
			return ApplyReport{}, err
		}
		targets[ingressPath] = RenderDNSIngress(cfg)
		targets[associationPath] = RenderDNSAssociationPolicy(cfg)
	}

	secretFiles := map[string]bool{}
	pppoe := RenderPPPoE(cfg)
	if a.Paths.PPPPeersDir != "" && len(pppoe.Peers) > 0 {
		for name, content := range pppoe.Peers {
			pp, err := safeJoin(a.Paths.PPPPeersDir, name)
			if err != nil {
				return ApplyReport{}, err
			}
			targets[pp] = content
		}
		if a.Paths.PPPDir != "" {
			cp, err := safeJoin(a.Paths.PPPDir, "chap-secrets")
			if err != nil {
				return ApplyReport{}, err
			}
			targets[cp] = pppoe.ChapSecrets
			secretFiles[cp] = true
		}
	}

	sysPath, err := safeJoin(a.Paths.SysctlDir, "90-nexvia.conf")
	if err != nil {
		return ApplyReport{}, err
	}
	targets[sysPath] = RenderSysctl(cfg)

	// A07: Track stale chrony file for deletion when NTPServers is cleared
	var staleChronyPath, chronyConfigPath string
	if a.Paths.ChronyDir != "" {
		if chrPath, err := safeJoin(a.Paths.ChronyDir, "nexvia.conf"); err == nil {
			chronyConfigPath = chrPath
			if len(cfg.System.NTPServers) > 0 {
				var cb strings.Builder
				cb.WriteString("# Managed by Nexvia (SYS-01 chrony NTP)\n")
				for _, s := range cfg.System.NTPServers {
					fmt.Fprintf(&cb, "pool %s iburst\n", s)
				}
				targets[chrPath] = cb.String()
			} else if _, statErr := os.Stat(chrPath); statErr == nil {
				staleChronyPath = chrPath
			}
		}
	}

	// Sync explicit management LAN listen IP (HTTPS 443 per PRODUCT_REQUIREMENTS §65 / A01, never 0.0.0.0)
	var prevAPIDefault []byte
	if a.Paths.APIDefaultFile != "" {
		prevAPIDefault, _ = os.ReadFile(a.Paths.APIDefaultFile)
		for _, l := range cfg.LANs {
			if l.IsManagement && l.CIDR != "" {
				if ip, _, err := net.ParseCIDR(l.CIDR); err == nil && ip != nil {
					targets[a.Paths.APIDefaultFile] = fmt.Sprintf("# Managed by Nexvia (explicit management LAN IP only, never 0.0.0.0)\nNEXVIA_API_LISTEN=\"%s:443\"\nNEXVIA_API_EXTRA_ARGS=\"\"\n", ip.String())
				}
				break
			}
		}
	}

	// Track explicit managed networkd file ownership manifest (A06) instead of broad substring matching.
	manifestPath := filepath.Join(a.Paths.NetworkdDir, ".nexvia-managed-networkd.json")
	newNetdNames := []string{}
	for name := range RenderNetworkd(cfg) {
		newNetdNames = append(newNetdNames, name)
	}
	sort.Strings(newNetdNames)
	stalePaths := []string{}
	if rawMan, err := os.ReadFile(manifestPath); err == nil {
		var prevNames []string
		if json.Unmarshal(rawMan, &prevNames) == nil {
			for _, name := range prevNames {
				if full, err := safeJoin(a.Paths.NetworkdDir, name); err == nil {
					if _, keep := targets[full]; !keep {
						if _, statErr := os.Stat(full); statErr == nil {
							stalePaths = append(stalePaths, full)
						}
					}
				}
			}
		}
	} else if entries, err := os.ReadDir(a.Paths.NetworkdDir); err == nil {
		// Legacy upgrade fallback before first manifest exists
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.Contains(name, "-nexvia-") {
				continue
			}
			if !strings.HasSuffix(name, ".network") && !strings.HasSuffix(name, ".netdev") {
				continue
			}
			full := filepath.Join(a.Paths.NetworkdDir, name)
			if _, keep := targets[full]; !keep {
				stalePaths = append(stalePaths, full)
			}
		}
	}
	// A05: Track managed PPPoE peer ownership manifest so deleted/renamed/mode-changed WANs
	// clean up stale peer files and stop their templated nexvia-pppoe@<wan>.service instances.
	stalePPPoEWans := []string{}
	pppoeChanged := map[string]bool{}
	chapChanged := false
	if a.Paths.PPPDir != "" {
		if chapPath, err := safeJoin(a.Paths.PPPDir, "chap-secrets"); err == nil {
			prevChap, _ := os.ReadFile(chapPath)
			if newChap, ok := targets[chapPath]; ok && string(prevChap) != newChap {
				chapChanged = true
			}
		}
	}
	if a.Paths.PPPPeersDir != "" {
		pppManifestPath := filepath.Join(a.Paths.PPPPeersDir, ".nexvia-managed-pppoe.json")
		newPeerNames := []string{}
		for _, w := range cfg.WANs {
			if w.Mode == domain.WANModePPPoE {
				peerName := fmt.Sprintf("nexvia-%s", w.Name)
				newPeerNames = append(newPeerNames, peerName)
				if full, err := safeJoin(a.Paths.PPPPeersDir, peerName); err == nil {
					prevPeer, _ := os.ReadFile(full)
					if newPeer, ok := targets[full]; ok && (string(prevPeer) != newPeer || chapChanged) {
						pppoeChanged[w.Name] = true
					}
				}
			}
		}
		sort.Strings(newPeerNames)
		if rawPPPMan, err := os.ReadFile(pppManifestPath); err == nil {
			var prevPeers []string
			if json.Unmarshal(rawPPPMan, &prevPeers) == nil {
				for _, pname := range prevPeers {
					if full, err := safeJoin(a.Paths.PPPPeersDir, pname); err == nil {
						if _, keep := targets[full]; !keep {
							if _, statErr := os.Stat(full); statErr == nil {
								stalePaths = append(stalePaths, full)
							}
							stalePPPoEWans = append(stalePPPoEWans, strings.TrimPrefix(pname, "nexvia-"))
						}
					}
				}
			}
		}
		pppManBytes, _ := json.MarshalIndent(newPeerNames, "", "  ")
		targets[pppManifestPath] = string(pppManBytes) + "\n"
	}
	if staleChronyPath != "" {
		stalePaths = append(stalePaths, staleChronyPath)
	}
	sort.Strings(stalePaths)
	manBytes, _ := json.MarshalIndent(newNetdNames, "", "  ")
	targets[manifestPath] = string(manBytes) + "\n"

	rep := ApplyReport{
		AppliedAtUTC: time.Now().UTC().Format(time.RFC3339),
	}

	// Pre-flight syntax checks in a private staging directory before touching live paths (A03: fail closed when ApplySystem=true).
	if a.ApplySystem {
		stageDir, err := os.MkdirTemp("", "nexvia-preflight-*")
		if err != nil {
			return rep, fmt.Errorf("create preflight dir: %w", err)
		}
		defer os.RemoveAll(stageDir)

		if _, err := runner.LookPath("nft"); err != nil {
			return rep, fmt.Errorf("required preflight binary missing: nft: %w", err)
		}
		stagedNft := filepath.Join(stageDir, "nexvia_base.nft")
		if err := os.WriteFile(stagedNft, []byte(targets[nftPath]), 0o600); err != nil {
			return rep, err
		}
		if out, err := runner.Run(ctx, "nft", "-c", "-f", stagedNft); err != nil {
			return rep, fmt.Errorf("nft preflight failed: %w: %s", err, strings.TrimSpace(string(out)))
		}
		rep.CommandsRun = append(rep.CommandsRun, "nft -c -f <staged>")

		if _, err := runner.LookPath("dnsmasq"); err != nil {
			return rep, fmt.Errorf("required preflight binary missing: dnsmasq: %w", err)
		}
		stagedDM := filepath.Join(stageDir, "dnsmasq.conf")
		if err := os.WriteFile(stagedDM, []byte(targets[dmPath]), 0o600); err != nil {
			return rep, err
		}
		if out, err := runner.Run(ctx, "dnsmasq", "--test", "--conf-file="+stagedDM); err != nil {
			return rep, fmt.Errorf("dnsmasq preflight failed: %w: %s", err, strings.TrimSpace(string(out)))
		}
		rep.CommandsRun = append(rep.CommandsRun, "dnsmasq --test <staged>")

		if ddPath != "" {
			if _, err := runner.LookPath("dnsdist"); err == nil {
				for _, path := range []string{ddPath, ingressPath} {
					stagedDD := filepath.Join(stageDir, filepath.Base(path))
					if err := os.WriteFile(stagedDD, []byte(targets[path]), 0o600); err != nil {
						return rep, err
					}
					if out, err := runner.Run(ctx, "dnsdist", "--check-config", "-C", stagedDD); err != nil {
						return rep, fmt.Errorf("dnsdist preflight failed: %w: %s", err, strings.TrimSpace(string(out)))
					}
					rep.CommandsRun = append(rep.CommandsRun, "dnsdist --check-config "+filepath.Base(path))
				}
			}
		}
	}
	rep.PreflightOK = true

	// Snapshot existing files for atomic rollback on apply failure.
	keys := make([]string, 0, len(targets))
	for k := range targets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	snaps := make([]fileSnapshot, 0, len(keys)+len(stalePaths))
	for _, p := range keys {
		st, statErr := os.Stat(p)
		if statErr == nil {
			raw, readErr := os.ReadFile(p)
			if readErr != nil {
				return rep, fmt.Errorf("snapshot read %s: %w", p, readErr)
			}
			snaps = append(snaps, fileSnapshot{path: p, existed: true, content: raw, mode: st.Mode().Perm()})
		} else {
			snaps = append(snaps, fileSnapshot{path: p, existed: false})
		}
	}
	for _, p := range stalePaths {
		if st, statErr := os.Stat(p); statErr == nil {
			if raw, readErr := os.ReadFile(p); readErr == nil {
				snaps = append(snaps, fileSnapshot{path: p, existed: true, content: raw, mode: st.Mode().Perm()})
			}
		}
	}

	changed := make(map[string]bool)
	networkChanged := false
	physicalBindingChanged := false
	networkDir, _ := filepath.Abs(a.Paths.NetworkdDir)
	for _, snapshot := range snaps {
		desired, kept := targets[snapshot.path]
		if (snapshot.existed && kept && string(snapshot.content) == desired) || (!snapshot.existed && !kept) {
			continue
		}
		changed[snapshot.path] = true
		if filepath.Dir(snapshot.path) == networkDir {
			networkChanged = true
			if physicalNetworkBinding(snapshot.path, string(snapshot.content)) != physicalNetworkBinding(snapshot.path, desired) {
				physicalBindingChanged = true
			}
		}
	}
	// networkd compares file identity/metadata on reload. Preserve unchanged
	// .network and .netdev files, so a LAN edit cannot reconfigure a WAN.
	networkFilesUnchanged := make(map[string]bool)
	for _, snapshot := range snaps {
		if filepath.Dir(snapshot.path) == networkDir && snapshot.existed && !changed[snapshot.path] && snapshot.mode == 0o644 {
			networkFilesUnchanged[snapshot.path] = true
		}
	}

	var touchedDNSUnits []string
	var bindingApplyAttempted bool
	// Stop both sides of the association generation before changing files or
	// replacing kernel sets. This also serializes the independent rescue path.
	managedIngress := a.ApplySystem && ingressPath != "" && isSystemdRunning()
	var ingressWasActive, associationWasActive bool
	if managedIngress {
		ingressWasActive = isSystemdUnitActive(ctx, runner, "dnsdist@ingress.service")
		associationWasActive = isSystemdUnitActive(ctx, runner, "nexvia-dns-association.service")
	}
	stopAssociation := func(stopCtx context.Context) error {
		for _, unit := range []string{"dnsdist@ingress.service", "nexvia-dns-association.service"} {
			if out, err := runner.Run(stopCtx, "systemctl", "stop", unit); err != nil {
				return fmt.Errorf("stop %s: %w: %s", unit, err, strings.TrimSpace(string(out)))
			}
		}
		return nil
	}
	restoreSnaps := func() {
		var rbErrs []string
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if managedIngress {
			if err := stopAssociation(rollbackCtx); err != nil {
				rbErrs = append(rbErrs, err.Error())
			}
		}
		for _, s := range snaps {
			if networkFilesUnchanged[s.path] {
				continue
			}
			if s.existed {
				if err := store.AtomicWriteFile(s.path, s.content, s.mode); err != nil {
					rbErrs = append(rbErrs, fmt.Sprintf("restore %s: %v", s.path, err))
				}
			} else {
				if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
					rbErrs = append(rbErrs, fmt.Sprintf("remove %s: %v", s.path, err))
				}
			}
		}
		if a.ApplySystem {
			for _, s := range snaps {
				if s.existed || filepath.Dir(s.path) != networkDir || !strings.HasSuffix(s.path, ".netdev") {
					continue
				}
				if content, ok := targets[s.path]; ok {
					if err := removeManagedNetdev(rollbackCtx, runner, content); err != nil {
						rbErrs = append(rbErrs, err.Error())
					}
				}
			}
			if _, err := os.Stat(sysPath); err == nil {
				if _, err := runner.LookPath("sysctl"); err == nil {
					_, _ = runner.Run(rollbackCtx, "sysctl", "-p", sysPath)
				}
			}
			if _, err := os.Stat(nftPath); err == nil {
				if _, err := runner.LookPath("nft"); err == nil {
					if out, err := runner.Run(rollbackCtx, "nft", "-f", nftPath); err != nil {
						rbErrs = append(rbErrs, fmt.Sprintf("rollback nft: %v: %s", err, strings.TrimSpace(string(out))))
					}
				}
			}
			if isSystemdRunning() {
				if _, err := runner.LookPath("networkctl"); err == nil {
					if out, err := runner.Run(rollbackCtx, "networkctl", "reload"); err != nil {
						rbErrs = append(rbErrs, fmt.Sprintf("rollback networkctl reload: %v: %s", err, strings.TrimSpace(string(out))))
					}
					if bindingApplyAttempted {
						if out, err := runner.Run(rollbackCtx, "systemctl", "restart", "systemd-networkd.service"); err != nil {
							rbErrs = append(rbErrs, fmt.Sprintf("rollback networkd restart: %v: %s", err, strings.TrimSpace(string(out))))
						}
					}
				}
			}
			// Restoring files alone leaves a restarted DNS service running the
			// rejected configuration. Reapply the restored configuration to
			// every DNS service that was touched by this transaction.
			for _, unit := range touchedDNSUnits {
				if out, err := runner.Run(rollbackCtx, "systemctl", "restart", unit); err != nil {
					rbErrs = append(rbErrs, fmt.Sprintf("rollback %s: %v: %s", unit, err, strings.TrimSpace(string(out))))
				}
			}
			for _, service := range []struct {
				unit      string
				wasActive bool
			}{{"nexvia-dns-association.service", associationWasActive}, {"dnsdist@ingress.service", ingressWasActive}} {
				if service.wasActive {
					if out, err := runner.Run(rollbackCtx, "systemctl", "start", service.unit); err != nil {
						rbErrs = append(rbErrs, fmt.Sprintf("restore %s: %v: %s", service.unit, err, strings.TrimSpace(string(out))))
					}
				}
			}
		}
		if len(rbErrs) > 0 {
			rep.RollbackError = strings.Join(rbErrs, "; ")
			rep.RolledBack = false
		} else {
			rep.RolledBack = true
		}
	}

	if managedIngress {
		if err := stopAssociation(ctx); err != nil {
			restoreSnaps()
			return rep, err
		}
	}

	// Atomically write all rendered files (0600 for secret files like chap-secrets).
	for _, p := range keys {
		if networkFilesUnchanged[p] {
			continue
		}
		perm := os.FileMode(0o644)
		if secretFiles[p] {
			perm = 0o600
		}
		if err := store.AtomicWriteFile(p, []byte(targets[p]), perm); err != nil {
			restoreSnaps()
			return rep, fmt.Errorf("atomic write %s: %w", p, err)
		}
		rep.FilesWritten = append(rep.FilesWritten, p)
	}
	for _, p := range stalePaths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			restoreSnaps()
			return rep, fmt.Errorf("remove stale managed file %s: %w", p, err)
		}
	}

	if !a.ApplySystem {
		return rep, nil
	}

	// Apply live kernel & service state.
	if _, err := runner.LookPath("sysctl"); err == nil {
		if out, err := runner.Run(ctx, "sysctl", "-p", sysPath); err != nil {
			// Ignore missing br_netfilter sysctl when bridge module is not loaded.
			if !strings.Contains(string(out), "bridge-nf-call") {
				restoreSnaps()
				return rep, fmt.Errorf("sysctl apply failed: %w: %s", err, strings.TrimSpace(string(out)))
			}
		}
		rep.CommandsRun = append(rep.CommandsRun, "sysctl -p "+sysPath)
	}

	if _, err := runner.LookPath("nft"); err == nil {
		if out, err := runner.Run(ctx, "nft", "-f", nftPath); err != nil {
			restoreSnaps()
			return rep, fmt.Errorf("nft apply failed: %w: %s", err, strings.TrimSpace(string(out)))
		}
		rep.CommandsRun = append(rep.CommandsRun, "nft -f "+nftPath)
	}
	// The newly loaded base policy closes PD forwarding. Remove volatile
	// selection overrides when applying a different network or recovering an
	// interrupted transaction so they cannot override the candidate topology.
	if a.Paths.RuntimeNetworkdDir != "" && (networkChanged || recovering) {
		cleared, err := resetPDNetworkOverrides(a.Paths.RuntimeNetworkdDir)
		if err != nil {
			restoreSnaps()
			return rep, fmt.Errorf("reset PD runtime overrides: %w", err)
		}
		networkChanged = networkChanged || cleared
		if err := reconcilePDRoute(ctx, runner, 0, false); err != nil {
			restoreSnaps()
			return rep, err
		}
		for _, family := range []string{"-4", "-6"} {
			if err := reconcileLineHealth(ctx, runner, family, nil); err != nil {
				restoreSnaps()
				return rep, err
			}
		}
	}

	hasSystemd := isSystemdRunning()
	startInactive := func(unit string) error {
		if recovering {
			// Clear a previous bounded start failure for this recovery attempt.
			// Automatic service restart limits remain configured by systemd.
			_, _ = runner.Run(ctx, "systemctl", "reset-failed", unit)
		}
		if out, err := runner.Run(ctx, "systemctl", "start", unit); err != nil {
			return fmt.Errorf("start %s failed: %w: %s", unit, err, strings.TrimSpace(string(out)))
		}
		rep.CommandsRun = append(rep.CommandsRun, "systemctl start "+unit)
		return nil
	}
	if _, err := runner.LookPath("networkctl"); err == nil {
		const networkd = "systemd-networkd.service"
		active := isSystemdUnitActive(ctx, runner, networkd)
		if hasSystemd && !active {
			if recovering {
				_, _ = runner.Run(ctx, "systemctl", "reset-failed", "systemd-networkd.socket")
			}
			bindingApplyAttempted = physicalBindingChanged
			if err := startInactive(networkd); err != nil {
				restoreSnaps()
				return rep, err
			}
		} else if active && (networkChanged || recovering) {
			bindingApplyAttempted = physicalBindingChanged
			if out, err := runner.Run(ctx, "networkctl", "reload"); err != nil {
				restoreSnaps()
				return rep, fmt.Errorf("networkctl reload failed: %w: %s", err, strings.TrimSpace(string(out)))
			}
			rep.CommandsRun = append(rep.CommandsRun, "networkctl reload")
			// A port leaving Unmanaged=yes needs a fresh networkd activation.
			if hasSystemd && physicalBindingChanged {
				if out, err := runner.Run(ctx, "systemctl", "restart", networkd); err != nil {
					restoreSnaps()
					return rep, fmt.Errorf("restart %s failed: %w: %s", networkd, err, strings.TrimSpace(string(out)))
				}
				rep.CommandsRun = append(rep.CommandsRun, "systemctl restart "+networkd)
			}
		}
	}
	for _, s := range snaps {
		if !s.existed || filepath.Dir(s.path) != networkDir || !strings.HasSuffix(s.path, ".netdev") {
			continue
		}
		if _, keep := targets[s.path]; keep {
			continue
		}
		if err := removeManagedNetdev(ctx, runner, string(s.content)); err != nil {
			restoreSnaps()
			return rep, err
		}
	}

	for _, service := range []struct{ unit, config, action string }{
		{"unbound.service", ubPath, "restart"},
		{"dnsdist.service", ddPath, "restart"},
		{"nexvia-dnsmasq.service", dmPath, "restart"},
		{"chrony.service", chronyConfigPath, "reload-or-restart"},
	} {
		active := isSystemdUnitActive(ctx, runner, service.unit)
		isDNS := service.unit == "unbound.service" || service.unit == "dnsdist.service" || service.unit == "nexvia-dnsmasq.service"
		if hasSystemd && !active {
			if isDNS {
				touchedDNSUnits = append(touchedDNSUnits, service.unit)
			}
			if err := startInactive(service.unit); err != nil {
				restoreSnaps()
				return rep, err
			}
			continue
		}
		if !active || (!recovering && !changed[service.config]) {
			continue
		}
		if isDNS {
			touchedDNSUnits = append(touchedDNSUnits, service.unit)
		}
		if out, err := runner.Run(ctx, "systemctl", service.action, service.unit); err != nil {
			restoreSnaps()
			return rep, fmt.Errorf("%s %s failed: %w: %s", service.action, service.unit, err, strings.TrimSpace(string(out)))
		}
		rep.CommandsRun = append(rep.CommandsRun, "systemctl "+service.action+" "+service.unit)
	}

	if managedIngress {
		// networkd reload creates bridges asynchronously; wait only for the
		// interface to exist, not for carrier or a delegated prefix.
		for _, lan := range cfg.LANs {
			deadline := time.Now().Add(5 * time.Second)
			for {
				if _, err := net.InterfaceByName(lan.BridgeName); err == nil {
					break
				}
				if time.Now().After(deadline) || ctx.Err() != nil {
					restoreSnaps()
					return rep, fmt.Errorf("DNS ingress interface %s unavailable", lan.BridgeName)
				}
				time.Sleep(50 * time.Millisecond)
			}
		}
		for _, unit := range []string{"nexvia-dns-association.service", "dnsdist@ingress.service"} {
			if err := startInactive(unit); err != nil {
				restoreSnaps()
				return rep, err
			}
		}
	}

	// A05: Differential PPPoE lifecycle: stop/disable removed or renamed WANs, restart active WANs when credentials/peer changed.
	if hasSystemd {
		for _, oldWan := range stalePPPoEWans {
			if oldWan == "" {
				continue
			}
			unit := fmt.Sprintf("nexvia-pppoe@%s.service", oldWan)
			_, _ = runner.Run(ctx, "systemctl", "disable", "--now", unit)
			rep.CommandsRun = append(rep.CommandsRun, "systemctl disable --now "+unit)
		}
		for _, w := range cfg.WANs {
			unit := fmt.Sprintf("nexvia-pppoe@%s.service", w.Name)
			if w.Mode == domain.WANModePPPoE {
				if isSystemdUnitActive(ctx, runner, unit) && pppoeChanged[w.Name] {
					if out, err := runner.Run(ctx, "systemctl", "restart", unit); err != nil {
						restoreSnaps()
						return rep, fmt.Errorf("restart %s failed: %w: %s", unit, err, strings.TrimSpace(string(out)))
					}
					rep.CommandsRun = append(rep.CommandsRun, "systemctl restart "+unit)
				} else {
					if out, err := runner.Run(ctx, "systemctl", "enable", "--now", unit); err != nil {
						restoreSnaps()
						return rep, fmt.Errorf("start %s failed: %w: %s", unit, err, strings.TrimSpace(string(out)))
					}
					rep.CommandsRun = append(rep.CommandsRun, "systemctl enable --now "+unit)
				}
			} else if isSystemdUnitActive(ctx, runner, unit) {
				_, _ = runner.Run(ctx, "systemctl", "disable", "--now", unit)
				rep.CommandsRun = append(rep.CommandsRun, "systemctl disable --now "+unit)
			}
		}
		if cfg.System.Hostname != "" {
			if _, err := runner.LookPath("hostnamectl"); err == nil {
				if out, err := runner.Run(ctx, "hostnamectl", "set-hostname", cfg.System.Hostname); err != nil {
					restoreSnaps()
					return rep, fmt.Errorf("hostnamectl set-hostname failed: %w: %s", err, strings.TrimSpace(string(out)))
				}
				rep.CommandsRun = append(rep.CommandsRun, "hostnamectl set-hostname "+cfg.System.Hostname)
			}
		}
		if cfg.System.Timezone != "" {
			if _, err := runner.LookPath("timedatectl"); err == nil {
				if out, err := runner.Run(ctx, "timedatectl", "set-timezone", cfg.System.Timezone); err != nil {
					restoreSnaps()
					return rep, fmt.Errorf("timedatectl set-timezone failed: %w: %s", err, strings.TrimSpace(string(out)))
				}
				rep.CommandsRun = append(rep.CommandsRun, "timedatectl set-timezone "+cfg.System.Timezone)
			}
		}
	}
	// Recovery must also reconcile the running listener when the file was
	// already restored. The rescue process may exit immediately after apply,
	// so queue the restart in systemd before returning. --no-block also
	// avoids waiting on the API's boot dependency on nexvia-rescue-boot.
	if a.Paths.APIDefaultFile != "" && (hasSystemd || isSystemdUnitActive(ctx, runner, "nexvia-api.service")) {
		if recovering {
			// A DNS-only rollback must not tear down the API request that is
			// reporting failure. On management rollback, however, the live
			// process may still use the rejected address despite restored files.
			if !apiListenerMatches(ctx, runner, targets[a.Paths.APIDefaultFile]) {
				if out, err := runner.Run(ctx, "systemctl", "restart", "--no-block", "nexvia-api.service"); err != nil {
					restoreSnaps()
					return rep, fmt.Errorf("restart nexvia-api.service failed: %w: %s", err, strings.TrimSpace(string(out)))
				}
				rep.CommandsRun = append(rep.CommandsRun, "systemctl restart --no-block nexvia-api.service")
			}
		} else if newVal, ok := targets[a.Paths.APIDefaultFile]; ok && extractListenLine(string(prevAPIDefault)) != extractListenLine(newVal) {
			// Let the API finish writing its response before changing listeners.
			go func(r CommandRunner) {
				time.Sleep(500 * time.Millisecond)
				_, _ = r.Run(context.Background(), "systemctl", "restart", "--no-block", "nexvia-api.service")
			}(runner)
			rep.CommandsRun = append(rep.CommandsRun, "systemctl restart --no-block nexvia-api.service (deferred 500ms)")
		}
	}

	rep.AppliedLive = true
	return rep, nil
}

func isSystemdRunning() bool {
	st, err := os.Stat("/run/systemd/system")
	return err == nil && st.IsDir()
}

func extractListenLine(content string) string {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "NEXVIA_API_LISTEN=") {
			return t
		}
	}
	return ""
}

// apiListenerMatches checks the actual running process arguments, rather
// than assuming the restored environment file describes live state.
func apiListenerMatches(ctx context.Context, runner CommandRunner, config string) bool {
	line := extractListenLine(config)
	expected, err := strconv.Unquote(strings.TrimPrefix(line, "NEXVIA_API_LISTEN="))
	if err != nil || expected == "" {
		return false
	}
	out, err := runner.Run(ctx, "systemctl", "show", "--property=MainPID", "--value", "nexvia-api.service")
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || pid <= 0 {
		return false
	}
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline"))
	if err != nil {
		return false
	}
	args := strings.Split(string(raw), "\x00")
	for i, arg := range args {
		if (arg == "-listen" || arg == "--listen") && i+1 < len(args) {
			return args[i+1] == expected
		}
		if value, ok := strings.CutPrefix(arg, "-listen="); ok {
			return value == expected
		}
		if value, ok := strings.CutPrefix(arg, "--listen="); ok {
			return value == expected
		}
	}
	return false
}

func isSystemdUnitActive(ctx context.Context, runner CommandRunner, unit string) bool {
	if _, err := runner.LookPath("systemctl"); err != nil {
		return false
	}
	out, err := runner.Run(ctx, "systemctl", "is-active", unit)
	return err == nil && strings.TrimSpace(string(out)) == "active"
}

func safeJoin(dir, name string) (string, error) {
	if dir == "" {
		return "", errors.New("target directory must not be empty")
	}
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
		return "", fmt.Errorf("unsafe target filename %q", name)
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	full := filepath.Join(absDir, name)
	if !strings.HasPrefix(full, absDir+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escape rejected: %s", full)
	}
	return full, nil
}

// InterfaceSnapshot reports real Linux network interface state (never fabricated).
type InterfaceSnapshot struct {
	TopologyKnown bool     `json:"topology_known"`
	Kind          string   `json:"kind,omitempty"`
	Parent        string   `json:"parent,omitempty"`
	Master        string   `json:"master,omitempty"`
	VLANID        *int     `json:"vlan_id,omitempty"`
	VLANFiltering *int     `json:"vlan_filtering,omitempty"`
	Name          string   `json:"name"`
	MAC           string   `json:"mac,omitempty"`
	MTU           int      `json:"mtu,omitempty"`
	Up            bool     `json:"up"`
	Carrier       bool     `json:"carrier"`
	SpeedMbps     int      `json:"speed_mbps,omitempty"`
	Duplex        string   `json:"duplex,omitempty"`
	Driver        string   `json:"driver,omitempty"`
	PCISlot       string   `json:"pci_slot,omitempty"`
	RxBytes       uint64   `json:"rx_bytes,omitempty"`
	TxBytes       uint64   `json:"tx_bytes,omitempty"`
	RxErrors      uint64   `json:"rx_errors,omitempty"`
	TxErrors      uint64   `json:"tx_errors,omitempty"`
	IsPhysical    bool     `json:"is_physical"`
	Addrs         []string `json:"addrs"`
}

// IsPhysicalNIC returns true only for real physical Ethernet NICs (backed by a
// kernel device in /sys/class/net/<name>/device) and excludes bridges, loopback,
// Docker, TUN/TAP, veth, PPP, WireGuard, and VLAN sub-interfaces.
func IsPhysicalNIC(name string) bool {
	if name == "" || name == "lo" {
		return false
	}
	for _, pfx := range []string{"br_", "br-", "docker", "veth", "tun", "tap", "virbr", "ppp", "px_", "wg", "sit", "gre", "ip6tnl"} {
		if strings.HasPrefix(name, pfx) {
			return false
		}
	}
	if strings.Contains(name, ".") {
		return false
	}
	if _, err := os.Stat(filepath.Join("/sys/class/net", name, "device")); err == nil {
		return true
	}
	return false
}

// ReadNICCarrier reads real physical link carrier state (1 = cable plugged & linked).
func ReadNICCarrier(name string) bool {
	b, err := os.ReadFile(filepath.Join("/sys/class/net", name, "carrier"))
	return err == nil && strings.TrimSpace(string(b)) == "1"
}

// ReadNICSpeedMbps reads real negotiated Ethernet link speed in Mbps (0 if unknown/down).
func ReadNICSpeedMbps(name string) int {
	b, err := os.ReadFile(filepath.Join("/sys/class/net", name, "speed"))
	if err != nil {
		return 0
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || v <= 0 {
		return 0
	}
	return v
}

func readNICDuplex(name string) string {
	b, err := os.ReadFile(filepath.Join("/sys/class/net", name, "duplex"))
	if err != nil {
		return ""
	}
	v := strings.TrimSpace(string(b))
	if v == "full" || v == "half" {
		return v
	}
	return ""
}

func readNICDriverAndSlot(name string) (driver, slot string) {
	if target, err := os.Readlink(filepath.Join("/sys/class/net", name, "device", "driver")); err == nil {
		driver = filepath.Base(target)
	}
	if target, err := os.Readlink(filepath.Join("/sys/class/net", name, "device")); err == nil {
		slot = filepath.Base(target)
	}
	return driver, slot
}

func readNICStatUint64(name, stat string) uint64 {
	b, err := os.ReadFile(filepath.Join("/sys/class/net", name, "statistics", stat))
	if err != nil {
		return 0
	}
	v, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// IPv6PrefixStatus captures live kernel IPv6 address/prefix lifetimes & deprecated state (N03).
type IPv6PrefixStatus struct {
	Interface         string `json:"interface"`
	Address           string `json:"address"`
	PrefixLen         int    `json:"prefix_len"`
	Scope             string `json:"scope"`
	PreferredLifeTime int64  `json:"preferred_life_time"`
	ValidLifeTime     int64  `json:"valid_life_time"`
	Deprecated        bool   `json:"deprecated"`
}

// RuntimeState captures live Linux host, interface, forwarding, IPv6-PD, and service status.
type RuntimeState struct {
	Hostname           string              `json:"hostname"`
	UptimeSeconds      int64               `json:"uptime_seconds"`
	IPv4Forward        string              `json:"ipv4_forward"` // "1" | "0" | "UNKNOWN"
	IPv6Forward        string              `json:"ipv6_forward"` // "1" | "0" | "UNKNOWN"
	Interfaces         []InterfaceSnapshot `json:"interfaces"`
	IPv6Prefixes       []IPv6PrefixStatus  `json:"ipv6_prefixes,omitempty"`
	ChronyStatus       string              `json:"chrony_status,omitempty"`
	DNSAssociationGate string              `json:"dns_association_gate"`
	DNSUpstreamHealth  []DNSUpstreamHealth `json:"dns_upstream_health,omitempty"`
	Services           map[string]string   `json:"services"`
	SampledAtUTC       string              `json:"sampled_at_utc"`
}

type DNSUpstreamHealth struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Protocol string `json:"protocol"`
	Status   string `json:"status"`
}

// readDNSUpstreamHealth reads only the current dispatcher process's reported
// states. Missing events remain unknown (never infer health from config).
func readDNSUpstreamHealth(ctx context.Context, runner CommandRunner) []DNSUpstreamHealth {
	out, err := runner.Run(ctx, "systemctl", "show", "dnsdist.service", "-p", "MainPID", "--value")
	pid, parseErr := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || parseErr != nil || pid <= 0 {
		return nil
	}
	out, err = runner.Run(ctx, "journalctl", "-b", "-u", "dnsdist.service", "_PID="+strconv.Itoa(pid), "-g", "backend.health_check.status=", "-n", "250", "--reverse", "-o", "cat", "--no-pager")
	if err != nil {
		return nil
	}
	field := func(line, key string) string {
		_, value, ok := strings.Cut(line, key+"=\"")
		if !ok {
			return ""
		}
		value, _, ok = strings.Cut(value, "\"")
		if !ok {
			return ""
		}
		return value
	}
	var states []DNSUpstreamHealth
	seen := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		s := DNSUpstreamHealth{Name: field(line, "backend.name"), Address: field(line, "backend.address"), Protocol: field(line, "backend.protocol"), Status: field(line, "backend.health_check.status")}
		key := s.Name + "\x00" + s.Address + "\x00" + s.Protocol
		if s.Name == "" || s.Address == "" || (s.Status != "up" && s.Status != "down") || seen[key] {
			continue
		}
		seen[key] = true
		states = append(states, s)
	}
	return states
}

// ReadRuntimeState reads live OS state directly from Linux kernel/netlink/systemd.
func ReadRuntimeState(ctx context.Context, runner CommandRunner) RuntimeState {
	if runner == nil {
		runner = OSRunner{}
	}
	host, _ := os.Hostname()
	st := RuntimeState{
		Hostname:      host,
		UptimeSeconds: readProcUptime(),
		IPv4Forward:   readSysctlFlag("/proc/sys/net/ipv4/ip_forward"),
		IPv6Forward:   readSysctlFlag("/proc/sys/net/ipv6/conf/all/forwarding"),
		Services:      map[string]string{},
		SampledAtUTC:  time.Now().UTC().Format(time.RFC3339),
	}

	if ifaces, err := net.Interfaces(); err == nil {
		sort.Slice(ifaces, func(i, j int) bool { return ifaces[i].Name < ifaces[j].Name })
		for _, iface := range ifaces {
			driver, pciSlot := readNICDriverAndSlot(iface.Name)
			snap := InterfaceSnapshot{
				Name:       iface.Name,
				MAC:        iface.HardwareAddr.String(),
				MTU:        iface.MTU,
				Up:         iface.Flags&net.FlagUp != 0,
				Carrier:    ReadNICCarrier(iface.Name),
				SpeedMbps:  ReadNICSpeedMbps(iface.Name),
				Duplex:     readNICDuplex(iface.Name),
				Driver:     driver,
				PCISlot:    pciSlot,
				RxBytes:    readNICStatUint64(iface.Name, "rx_bytes"),
				TxBytes:    readNICStatUint64(iface.Name, "tx_bytes"),
				RxErrors:   readNICStatUint64(iface.Name, "rx_errors"),
				TxErrors:   readNICStatUint64(iface.Name, "tx_errors"),
				IsPhysical: IsPhysicalNIC(iface.Name),
				Addrs:      []string{},
			}
			if addrs, err := iface.Addrs(); err == nil {
				for _, a := range addrs {
					snap.Addrs = append(snap.Addrs, a.String())
				}
			}
			st.Interfaces = append(st.Interfaces, snap)
		}
	}

	readInterfaceTopology(ctx, runner, st.Interfaces)

	// N03: Read live kernel IPv6 prefix lifetimes & deprecated status via ip -6 -j addr show
	st.IPv6Prefixes = readIPv6Prefixes(ctx, runner)
	// A07: Read live chrony sync tracking status
	st.ChronyStatus = "UNKNOWN"
	if _, err := runner.LookPath("chronyc"); err == nil {
		if out, err := runner.Run(ctx, "chronyc", "tracking"); err == nil {
			st.ChronyStatus = strings.TrimSpace(string(out))
		}
	}

	st.DNSAssociationGate = "UNKNOWN"
	if out, err := runner.Run(ctx, "nft", "-j", "list", "set", "inet", "nexvia_base", "dns_assoc_ready"); err == nil {
		var data struct {
			Nftables []struct {
				Set *struct {
					Name string
					Elem []json.RawMessage
				}
			}
		}
		if json.Unmarshal(out, &data) == nil {
			for _, item := range data.Nftables {
				if item.Set == nil || item.Set.Name != "dns_assoc_ready" {
					continue
				}
				st.DNSAssociationGate = "CLOSED"
				if len(item.Set.Elem) > 0 {
					st.DNSAssociationGate = "ARMED"
				}
			}
		}
	}

	// A04: Query dedicated nexvia-dnsmasq.service (not legacy dnsmasq.service)
	for _, unit := range []string{"nexvia-ctl.service", "nexvia-api.service", "systemd-networkd.service", "nftables.service", "nexvia-dnsmasq.service", "unbound.service", "dnsdist.service", "dnsdist@ingress.service", "nexvia-dns-association.service"} {
		if _, err := runner.LookPath("systemctl"); err != nil {
			st.Services[unit] = "UNKNOWN"
			continue
		}
		out, err := runner.Run(ctx, "systemctl", "is-active", unit)
		val := strings.TrimSpace(string(out))
		if val == "" {
			if err != nil {
				val = "UNKNOWN"
			} else {
				val = "active"
			}
		}
		st.Services[unit] = val
	}
	if st.Services["dnsdist.service"] == "active" {
		st.DNSUpstreamHealth = readDNSUpstreamHealth(ctx, runner)
	}
	return st
}

// ReadRoutes queries live IPv4/IPv6 routes and policy rules via iproute2 JSON (NET-07 / NET-08).
func ReadRoutes(ctx context.Context, runner CommandRunner) map[string]any {
	if runner == nil {
		runner = OSRunner{}
	}
	var errs []string
	query := func(label string, args ...string) any {
		if _, err := runner.LookPath("ip"); err != nil {
			errs = append(errs, label+": ip not found")
			return []any{}
		}
		out, err := runner.Run(ctx, "ip", args...)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", label, err))
			return []any{}
		}
		var parsed any
		if err := json.Unmarshal(out, &parsed); err != nil {
			errs = append(errs, fmt.Sprintf("%s: parse error", label))
			return []any{}
		}
		return parsed
	}
	res := map[string]any{
		"ipv4_routes":    query("ipv4_routes", "-j", "route", "show", "table", "all"),
		"ipv6_routes":    query("ipv6_routes", "-6", "-j", "route", "show", "table", "all"),
		"ipv4_rules":     query("ipv4_rules", "-4", "-N", "-j", "rule", "show"),
		"ipv6_rules":     query("ipv6_rules", "-6", "-N", "-j", "rule", "show"),
		"sampled_at_utc": time.Now().UTC().Format(time.RFC3339),
	}
	if len(errs) > 0 {
		res["error"] = strings.Join(errs, "; ")
	}
	return res
}

// ReadNeighbors queries live IPv4 ARP and IPv6 NDP neighbor tables via iproute2 JSON (SEC-05).
func ReadNeighbors(ctx context.Context, runner CommandRunner) map[string]any {
	if runner == nil {
		runner = OSRunner{}
	}
	query := func(args ...string) any {
		if _, err := runner.LookPath("ip"); err != nil {
			return []any{}
		}
		out, err := runner.Run(ctx, "ip", args...)
		if err != nil {
			return []any{}
		}
		var parsed any
		if err := json.Unmarshal(out, &parsed); err != nil {
			return []any{}
		}
		return parsed
	}
	return map[string]any{
		"arp": query("-4", "-j", "neigh", "show"),
		"ndp": query("-6", "-j", "neigh", "show"),
	}
}

// LocateInterface blinks a physical NIC LED via ethtool -p (NET-01 / D16).
// When hardware/driver does not support LED locate (e.g. r8169), it returns
// supported=false with an explicit message rather than faking success.
func LocateInterface(ctx context.Context, runner CommandRunner, ifaceName string, seconds int) (supported bool, detail string, err error) {
	if runner == nil {
		runner = OSRunner{}
	}
	if seconds <= 0 || seconds > 10 {
		seconds = 3
	}
	if _, err := runner.LookPath("ethtool"); err != nil {
		return false, "ethtool not installed", nil
	}
	out, runErr := runner.Run(ctx, "ethtool", "-p", ifaceName, strconv.Itoa(seconds))
	msg := strings.TrimSpace(string(out))
	if runErr != nil {
		low := strings.ToLower(msg)
		if strings.Contains(low, "operation not supported") || strings.Contains(low, "not supported") {
			return false, "硬件/驱动不支持网卡定位灯（建议采用单口插拔识别物理口）", nil
		}
		return false, msg, fmt.Errorf("ethtool -p %s failed: %w", ifaceName, runErr)
	}
	return true, fmt.Sprintf("接口 %s 定位灯已闪烁 %d 秒", ifaceName, seconds), nil
}

// NetDevCounter holds 64-bit RX/TX byte counters from /proc/net/dev (OVW-04).
type NetDevCounter struct {
	Interface string `json:"interface"`
	RxBytes   uint64 `json:"rx_bytes"`
	TxBytes   uint64 `json:"tx_bytes"`
}

// HostResources holds real Linux CPU, load, memory, and disk headroom (OVW-07).
type HostResources struct {
	CPUCores      int                `json:"cpu_cores"`
	LoadAvg       string             `json:"load_avg"`
	MemTotalMiB   uint64             `json:"mem_total_mib"`
	MemAvailMiB   uint64             `json:"mem_avail_mib"`
	RootTotalMiB  uint64             `json:"root_total_mib"`
	RootFreeMiB   uint64             `json:"root_free_mib"`
	VarFreeMiB    uint64             `json:"var_free_mib"`
	DiskStorage   *DiskStorageReport `json:"disk_storage,omitempty"`
	Traffic       []NetDevCounter    `json:"traffic"`
	KernelRelease string             `json:"kernel_release"`
	OSPrettyName  string             `json:"os_pretty_name"`
}

// ReadHostResources reads live Linux resource telemetry without fabricating values.
func ReadHostResources() HostResources {
	res := HostResources{
		CPUCores:      runtime.NumCPU(),
		LoadAvg:       readFirstLine("/proc/loadavg", "UNKNOWN"),
		KernelRelease: readFirstLine("/proc/sys/kernel/osrelease", "UNKNOWN"),
		OSPrettyName:  readOSPrettyName(),
		Traffic:       ReadNetDevCounters(),
	}
	res.MemTotalMiB, res.MemAvailMiB = readMemInfoMiB()
	res.RootTotalMiB, res.RootFreeMiB = statfsMiB("/")
	_, res.VarFreeMiB = statfsMiB("/var")
	ds := ReadDiskStorageReport()
	res.DiskStorage = &ds
	return res
}

// ReadNetDevCounters reads 64-bit interface byte counters from /proc/net/dev.
func ReadNetDevCounters() []NetDevCounter {
	raw, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return []NetDevCounter{}
	}
	var out []NetDevCounter
	for _, line := range strings.Split(string(raw), "\n") {
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue
		}
		name := strings.TrimSpace(line[:idx])
		fields := strings.Fields(line[idx+1:])
		if len(fields) < 9 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		out = append(out, NetDevCounter{Interface: name, RxBytes: rx, TxBytes: tx})
	}
	return out
}

// NICDriverInfo captures read-only physical NIC driver details (SYS-02).
type NICDriverInfo struct {
	Name   string `json:"name"`
	MAC    string `json:"mac,omitempty"`
	Driver string `json:"driver"`
	Up     bool   `json:"up"`
}

// HardwareInfo captures read-only host hardware details (SYS-02).
type HardwareInfo struct {
	Arch          string             `json:"arch"`
	CPUModel      string             `json:"cpu_model"`
	CPUCores      int                `json:"cpu_cores"`
	MemTotalMiB   uint64             `json:"mem_total_mib"`
	RootTotalMiB  uint64             `json:"root_total_mib"`
	RootFreeMiB   uint64             `json:"root_free_mib"`
	DiskStorage   *DiskStorageReport `json:"disk_storage,omitempty"`
	BootMode      string             `json:"boot_mode"` // UEFI | BIOS/Legacy
	KernelRelease string             `json:"kernel_release"`
	OSPrettyName  string             `json:"os_pretty_name"`
	NICs          []NICDriverInfo    `json:"nics"`
}

func ReadHardwareInfo() HardwareInfo {
	memTotal, _ := readMemInfoMiB()
	rootTotal, rootFree := statfsMiB("/")
	bootMode := "BIOS/Legacy"
	if _, err := os.Stat("/sys/firmware/efi"); err == nil {
		bootMode = "UEFI"
	}
	ds := ReadDiskStorageReport()
	info := HardwareInfo{
		Arch:          runtime.GOARCH,
		CPUModel:      readCPUModel(),
		CPUCores:      runtime.NumCPU(),
		MemTotalMiB:   memTotal,
		RootTotalMiB:  rootTotal,
		RootFreeMiB:   rootFree,
		DiskStorage:   &ds,
		BootMode:      bootMode,
		KernelRelease: readFirstLine("/proc/sys/kernel/osrelease", "UNKNOWN"),
		OSPrettyName:  readOSPrettyName(),
		NICs:          []NICDriverInfo{},
	}
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			drv := "unknown"
			if target, err := os.Readlink(filepath.Join("/sys/class/net", iface.Name, "device", "driver")); err == nil {
				drv = filepath.Base(target)
			}
			info.NICs = append(info.NICs, NICDriverInfo{
				Name:   iface.Name,
				MAC:    iface.HardwareAddr.String(),
				Driver: drv,
				Up:     iface.Flags&net.FlagUp != 0,
			})
		}
	}
	return info
}

func readFirstLine(path, fallback string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}
	line := strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0])
	if line == "" {
		return fallback
	}
	return line
}

func readOSPrettyName() string {
	b, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "UNKNOWN"
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
		}
	}
	return "UNKNOWN"
}

func readCPUModel() string {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return "UNKNOWN"
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "model name") {
			if idx := strings.IndexByte(line, ':'); idx >= 0 {
				return strings.TrimSpace(line[idx+1:])
			}
		}
	}
	return "UNKNOWN"
}

func readMemInfoMiB() (totalMiB, availMiB uint64) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(fields[1], 10, 64)
		switch fields[0] {
		case "MemTotal:":
			totalMiB = v / 1024
		case "MemAvailable:":
			availMiB = v / 1024
		}
	}
	return totalMiB, availMiB
}

func statfsMiB(path string) (totalMiB, freeMiB uint64) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, 0
	}
	bsize := uint64(st.Bsize)
	return (st.Blocks * bsize) / (1024 * 1024), (st.Bavail * bsize) / (1024 * 1024)
}

func readProcUptime() int64 {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return -1
	}
	fields := strings.Fields(string(b))
	if len(fields) == 0 {
		return -1
	}
	parts := strings.SplitN(fields[0], ".", 2)
	v, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return -1
	}
	return v
}

func readSysctlFlag(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "UNKNOWN"
	}
	return strings.TrimSpace(string(b))
}

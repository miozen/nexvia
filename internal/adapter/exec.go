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
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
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
	NetworkdDir string // /etc/systemd/network
	NftablesDir string // /etc/nftables.d
	UnboundDir  string // /etc/unbound/unbound.conf.d
	DnsmasqDir  string // /etc/dnsmasq.d
	DnsdistDir  string // /etc/dnsdist
	PPPPeersDir string // /etc/ppp/peers
	PPPDir      string // /etc/ppp
	SysctlDir   string // /etc/sysctl.d
}

// DefaultDebianPaths returns standard Debian 13 (trixie) managed config locations.
func DefaultDebianPaths() SystemPaths {
	return SystemPaths{
		NetworkdDir: "/etc/systemd/network",
		NftablesDir: "/etc/nftables.d",
		UnboundDir:  "/etc/unbound/unbound.conf.d",
		DnsmasqDir:  "/etc/dnsmasq.d",
		DnsdistDir:  "/etc/dnsdist",
		PPPPeersDir: "/etc/ppp/peers",
		PPPDir:      "/etc/ppp",
		SysctlDir:   "/etc/sysctl.d",
	}
}

// ApplyReport captures the real execution outcome of applying a BaseConfig to Linux.
type ApplyReport struct {
	FilesWritten []string `json:"files_written"`
	CommandsRun  []string `json:"commands_run"`
	PreflightOK  bool     `json:"preflight_ok"`
	AppliedLive  bool     `json:"applied_live"`
	RolledBack   bool     `json:"rolled_back"`
	AppliedAtUTC string   `json:"applied_at_utc"`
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
	var b strings.Builder
	b.WriteString("#!/usr/sbin/nft -f\n")
	b.WriteString("table inet nexvia_base\n")
	b.WriteString("flush table inet nexvia_base\n\n")
	b.WriteString(RenderNftables(cfg))
	return b.String()
}

type fileSnapshot struct {
	path    string
	existed bool
	content []byte
	mode    os.FileMode
}

// Apply validates cfg, runs pre-flight checks, atomically writes managed files,
// and reloads Linux subsystems when ApplySystem is enabled. Any failure restores
// the exact previous file snapshot and attempts to re-apply it.
func (a *SystemApplier) Apply(ctx context.Context, cfg domain.BaseConfig) (ApplyReport, error) {
	if err := cfg.Validate(); err != nil {
		return ApplyReport{}, fmt.Errorf("config validation failed: %w", err)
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
	targets[nftPath] = RenderNftablesAtomic(cfg)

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

	var ddPath string
	if a.Paths.DnsdistDir != "" {
		ddPath, err = safeJoin(a.Paths.DnsdistDir, "dnsdist.conf")
		if err != nil {
			return ApplyReport{}, err
		}
		targets[ddPath] = RenderDnsdist(cfg)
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

	rep := ApplyReport{
		AppliedAtUTC: time.Now().UTC().Format(time.RFC3339),
	}

	// Pre-flight syntax checks in a private staging directory before touching live paths.
	if a.ApplySystem {
		stageDir, err := os.MkdirTemp("", "nexvia-preflight-*")
		if err != nil {
			return rep, fmt.Errorf("create preflight dir: %w", err)
		}
		defer os.RemoveAll(stageDir)

		if _, err := runner.LookPath("nft"); err == nil {
			stagedNft := filepath.Join(stageDir, "nexvia_base.nft")
			if err := os.WriteFile(stagedNft, []byte(targets[nftPath]), 0o600); err != nil {
				return rep, err
			}
			if out, err := runner.Run(ctx, "nft", "-c", "-f", stagedNft); err != nil {
				return rep, fmt.Errorf("nft preflight failed: %w: %s", err, strings.TrimSpace(string(out)))
			}
			rep.CommandsRun = append(rep.CommandsRun, "nft -c -f <staged>")
		}
		if _, err := runner.LookPath("dnsmasq"); err == nil {
			stagedDM := filepath.Join(stageDir, "dnsmasq.conf")
			if err := os.WriteFile(stagedDM, []byte(targets[dmPath]), 0o600); err != nil {
				return rep, err
			}
			if out, err := runner.Run(ctx, "dnsmasq", "--test", "--conf-file="+stagedDM); err != nil {
				return rep, fmt.Errorf("dnsmasq preflight failed: %w: %s", err, strings.TrimSpace(string(out)))
			}
			rep.CommandsRun = append(rep.CommandsRun, "dnsmasq --test <staged>")
		}
		if ddPath != "" {
			if _, err := runner.LookPath("dnsdist"); err == nil {
				stagedDD := filepath.Join(stageDir, "dnsdist.conf")
				if err := os.WriteFile(stagedDD, []byte(targets[ddPath]), 0o600); err != nil {
					return rep, err
				}
				if out, err := runner.Run(ctx, "dnsdist", "--check-config", "-C", stagedDD); err != nil {
					return rep, fmt.Errorf("dnsdist preflight failed: %w: %s", err, strings.TrimSpace(string(out)))
				}
				rep.CommandsRun = append(rep.CommandsRun, "dnsdist --check-config <staged>")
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

	snaps := make([]fileSnapshot, 0, len(keys))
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

	restoreSnaps := func() {
		for _, s := range snaps {
			if s.existed {
				_ = store.AtomicWriteFile(s.path, s.content, s.mode)
			} else {
				_ = os.Remove(s.path)
			}
		}
		if a.ApplySystem {
			if _, err := os.Stat(nftPath); err == nil {
				if _, err := runner.LookPath("nft"); err == nil {
					_, _ = runner.Run(ctx, "nft", "-f", nftPath)
				}
			}
		}
		rep.RolledBack = true
	}

	// Atomically write all rendered files (0600 for secret files like chap-secrets).
	for _, p := range keys {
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

	if _, err := runner.LookPath("networkctl"); err == nil {
		if isSystemdUnitActive(ctx, runner, "systemd-networkd.service") {
			if out, err := runner.Run(ctx, "networkctl", "reload"); err != nil {
				restoreSnaps()
				return rep, fmt.Errorf("networkctl reload failed: %w: %s", err, strings.TrimSpace(string(out)))
			}
			rep.CommandsRun = append(rep.CommandsRun, "networkctl reload")
		}
	}

	for _, unit := range []string{"unbound.service", "dnsdist.service", "dnsmasq.service"} {
		if isSystemdUnitActive(ctx, runner, unit) {
			if out, err := runner.Run(ctx, "systemctl", "reload-or-restart", unit); err != nil {
				restoreSnaps()
				return rep, fmt.Errorf("reload %s failed: %w: %s", unit, err, strings.TrimSpace(string(out)))
			}
			rep.CommandsRun = append(rep.CommandsRun, "systemctl reload-or-restart "+unit)
		}
	}

	rep.AppliedLive = true
	return rep, nil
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
	Name  string   `json:"name"`
	MAC   string   `json:"mac,omitempty"`
	Up    bool     `json:"up"`
	Addrs []string `json:"addrs"`
}

// RuntimeState captures live Linux host, interface, forwarding, and service status.
type RuntimeState struct {
	Hostname      string              `json:"hostname"`
	UptimeSeconds int64               `json:"uptime_seconds"`
	IPv4Forward   string              `json:"ipv4_forward"` // "1" | "0" | "UNKNOWN"
	IPv6Forward   string              `json:"ipv6_forward"` // "1" | "0" | "UNKNOWN"
	Interfaces    []InterfaceSnapshot `json:"interfaces"`
	Services      map[string]string   `json:"services"`
	SampledAtUTC  string              `json:"sampled_at_utc"`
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
			snap := InterfaceSnapshot{
				Name:  iface.Name,
				MAC:   iface.HardwareAddr.String(),
				Up:    iface.Flags&net.FlagUp != 0,
				Addrs: []string{},
			}
			if addrs, err := iface.Addrs(); err == nil {
				for _, a := range addrs {
					snap.Addrs = append(snap.Addrs, a.String())
				}
			}
			st.Interfaces = append(st.Interfaces, snap)
		}
	}

	for _, unit := range []string{"nexvia-ctl.service", "nexvia-api.service", "systemd-networkd.service", "nftables.service", "dnsmasq.service", "unbound.service"} {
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
	return st
}

// ReadRoutes queries live IPv4/IPv6 routes and policy rules via iproute2 JSON (NET-08).
func ReadRoutes(ctx context.Context, runner CommandRunner) map[string]any {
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
		"ipv4_routes": query("-j", "route", "show", "table", "all"),
		"ipv6_routes": query("-6", "-j", "route", "show", "table", "all"),
		"ipv4_rules":  query("-j", "rule", "show"),
		"ipv6_rules":  query("-6", "-j", "rule", "show"),
	}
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

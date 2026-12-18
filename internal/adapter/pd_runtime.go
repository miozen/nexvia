package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
	"golang.org/x/sys/unix"
)

const (
	pdRuleProtocol = "197"
	pdRulePriority = wanFallbackBase + 1
	pdDropinName   = "90-nexvia-pd.conf"
)

// PDStatus reports the selected provider and the source prefixes confirmed in
// Linux. The selected WAN can be waiting for its LAN addresses to become ready.
type PDStatus struct {
	ActiveWAN   string              `json:"active_wan,omitempty"`
	State       string              `json:"state"`
	LANPrefixes map[string][]string `json:"lan_prefixes,omitempty"`
	Error       string              `json:"error,omitempty"`
}

type pdLease struct {
	Prefix     netip.Prefix
	ValidUntil uint64
}

type pdAddress struct {
	Address    netip.Addr
	Prefix     netip.Prefix
	ValidUntil uint64
	Source     string
}

type pdLink struct {
	Leases    []pdLease
	Addresses []pdAddress
}

// networkd v257 exposes lease expiry timestamps relative to CLOCK_BOOTTIME,
// as well as the source of each installed address, through networkctl's JSON.
func readPDLink(ctx context.Context, runner CommandRunner, iface string, now uint64) (pdLink, error) {
	out, err := runner.Run(ctx, "networkctl", "--json=short", "status", iface)
	if err != nil {
		return pdLink{}, fmt.Errorf("read networkd link %s: %w", iface, err)
	}
	var data struct {
		Name         string
		DHCPv6Client struct {
			Prefixes []struct {
				Prefix                []byte
				PrefixLength          int
				PreferredLifetimeUSec *uint64
				ValidLifetimeUSec     *uint64
			}
		}
		Addresses []struct {
			Family                int
			Address               []byte
			PrefixLength          int
			ConfigSource          string
			ConfigState           string
			Flags                 uint32
			PreferredLifetimeUSec *uint64
			ValidLifetimeUSec     *uint64
		}
	}
	if err := json.Unmarshal(out, &data); err != nil {
		return pdLink{}, fmt.Errorf("invalid networkd link description for %s: %w", iface, err)
	}
	if data.Name != iface {
		return pdLink{}, fmt.Errorf("unexpected networkd link name %q for %s", data.Name, iface)
	}
	var result pdLink
	for _, lease := range data.DHCPv6Client.Prefixes {
		addr, ok := netip.AddrFromSlice(lease.Prefix)
		if !ok || !addr.Is6() || !addr.IsGlobalUnicast() || lease.PrefixLength < 1 || lease.PrefixLength > 64 ||
			pdTimestamp(lease.PreferredLifetimeUSec) <= now || pdTimestamp(lease.ValidLifetimeUSec) <= now {
			continue
		}
		result.Leases = append(result.Leases, pdLease{netip.PrefixFrom(addr, lease.PrefixLength).Masked(), pdTimestamp(lease.ValidLifetimeUSec)})
	}
	for _, a := range data.Addresses {
		addr, ok := netip.AddrFromSlice(a.Address)
		if !ok || a.Family != unix.AF_INET6 || !addr.Is6() || !addr.IsGlobalUnicast() || a.PrefixLength < 1 || a.PrefixLength > 128 ||
			a.ConfigState != "configured" || a.Flags&(unix.IFA_F_TENTATIVE|unix.IFA_F_DADFAILED) != 0 || pdTimestamp(a.ValidLifetimeUSec) <= now {
			continue
		}
		result.Addresses = append(result.Addresses, pdAddress{addr, netip.PrefixFrom(addr, a.PrefixLength).Masked(), pdTimestamp(a.ValidLifetimeUSec), a.ConfigSource})
	}
	return result, nil
}

func pdTimestamp(value *uint64) uint64 {
	if value == nil {
		return ^uint64(0)
	}
	return *value
}

func pdBootUsec() (uint64, error) {
	var t unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &t); err != nil {
		return 0, err
	}
	return uint64(t.Sec)*1_000_000 + uint64(t.Nsec)/1000, nil
}

// Keep previously announced prefixes through a process or host restart so they
// can be withdrawn. Remembered prefixes never grant forwarding authorization.
type pdHistory struct {
	ActiveWAN string                      `json:"active_wan"`
	Prefixes  map[string]map[string]int64 `json:"prefixes"`
}

type PDController struct {
	runner        CommandRunner
	runNetworkDir string
	statePath     string
	mu            sync.RWMutex
	status        PDStatus
	needsReload   bool
}

func NewPDController(runner CommandRunner, runNetworkDir, statePath string) *PDController {
	return &PDController{runner: runner, runNetworkDir: runNetworkDir, statePath: statePath, status: PDStatus{State: "UNKNOWN"}}
}

func (p *PDController) Snapshot() PDStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.status
}

func (p *PDController) setStatus(status PDStatus, err error) {
	if err != nil {
		status.State = "ERROR"
		status.Error = err.Error()
	}
	p.mu.Lock()
	p.status = status
	p.mu.Unlock()
}

func (p *PDController) readHistory() (pdHistory, error) {
	history := pdHistory{Prefixes: map[string]map[string]int64{}}
	data, err := os.ReadFile(p.statePath)
	if os.IsNotExist(err) {
		return history, nil
	}
	if err != nil {
		return history, err
	}
	if err := json.Unmarshal(data, &history); err != nil {
		return pdHistory{}, err
	}
	if history.Prefixes == nil {
		history.Prefixes = map[string]map[string]int64{}
	}
	return history, nil
}

func (p *PDController) saveHistory(history pdHistory) error {
	data, err := json.Marshal(history)
	if err != nil {
		return err
	}
	old, _ := os.ReadFile(p.statePath)
	if string(old) == string(data) {
		return nil
	}
	return store.AtomicWriteFile(p.statePath, data, 0o600)
}

func pdExpirySeconds(expiry, now uint64) uint64 {
	if expiry <= now {
		return 0
	}
	return (expiry - now) / 1_000_000
}

func pdRemaining(expiry, now uint64) uint64 {
	// nft timeout bounds authorization to the observed lease or address. An
	// infinite lease is refreshed with a bounded lifetime by the controller.
	return min(pdExpirySeconds(expiry, now), 30)
}

func pdPrefixLease(prefix netip.Prefix, leases []pdLease) (pdLease, bool) {
	for _, l := range leases {
		if l.Prefix.Bits() <= prefix.Bits() && l.Prefix.Contains(prefix.Addr()) {
			return l, true
		}
	}
	return pdLease{}, false
}

func pdHasUsableLANPrefix(lans []domain.LANConfig, leases []pdLease) bool {
	enabled := false
	for _, lan := range lans {
		if !lan.EnableIPv6RA {
			continue
		}
		enabled = true
		if lan.IPv6SubnetID == "" || lan.IPv6SubnetID == "auto" {
			return len(leases) > 0
		}
		id, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(lan.IPv6SubnetID), "0x"), 16, 63)
		if err != nil {
			continue
		}
		for _, lease := range leases {
			if id < uint64(1)<<(64-lease.Prefix.Bits()) {
				return true
			}
		}
	}
	return !enabled && len(leases) > 0
}

func pdHealthy(statuses []WANHealthStatus, wan, active string) bool {
	for _, s := range statuses {
		if s.WANName == wan && s.Family == 6 {
			return s.State == "HEALTHY" || (wan == active && s.State == "DEGRADED")
		}
	}
	return false
}

func pdHasDefault(ctx context.Context, runner CommandRunner, wan domain.WANConfig) bool {
	out, err := runner.Run(ctx, "ip", "-6", "-j", "route", "show", "table", strconv.Itoa(wan.RouteTable), "default", "dev", wanSessionInterface(wan))
	var routes []struct {
		Dst  string `json:"dst"`
		Dev  string `json:"dev"`
		Type string `json:"type"`
	}
	if err != nil || json.Unmarshal(out, &routes) != nil {
		return false
	}
	for _, route := range routes {
		// iproute2 may omit dev for a referenced nexthop (nhid). The
		// kernel route dump has already been filtered by the WAN device.
		if route.Dst == "default" && (route.Dev == "" || route.Dev == wanSessionInterface(wan)) && (route.Type == "" || route.Type == "unicast") {
			return true
		}
	}
	return false
}

func pdDropinPath(runNetworkDir, bridge string) string {
	return filepath.Join(runNetworkDir, "20-nexvia-"+bridge+".network.d", pdDropinName)
}

// resetPDNetworkOverrides is called by the configuration applier after closing
// the forwarding gate. Only controller-owned drop-ins are removed.
func resetPDNetworkOverrides(dir string) (bool, error) {
	if dir == "" {
		return false, nil
	}
	paths, err := filepath.Glob(filepath.Join(dir, "20-nexvia-*.network.d", pdDropinName))
	if err != nil {
		return false, err
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return false, err
		}
	}
	return len(paths) > 0, nil
}

func renderPDDropin(iface string, deprecated []string) string {
	var b strings.Builder
	b.WriteString("# Managed by Nexvia PD runtime\n[Network]\n")
	if iface == "" {
		b.WriteString("DHCPPrefixDelegation=no\n\n[IPv6SendRA]\nRouterLifetimeSec=0\n")
	} else {
		fmt.Fprintf(&b, "DHCPPrefixDelegation=yes\n\n[DHCPPrefixDelegation]\nUplinkInterface=%s\n\n[IPv6SendRA]\nRouterLifetimeSec=1800\n", iface)
	}
	for _, prefix := range deprecated {
		fmt.Fprintf(&b, "\n[IPv6Prefix]\nPrefix=%s\nAssign=no\nPreferredLifetimeSec=0\nValidLifetimeSec=0\n", prefix)
	}
	return b.String()
}

func writePDDropin(path, content string) (bool, error) {
	old, err := os.ReadFile(path)
	if err == nil && string(old) == content {
		return false, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, store.AtomicWriteFile(path, []byte(content), 0o644)
}

// reconcilePDRoute owns a single IPv6 lookup rule. The permanent terminal
// unreachable rule remains in networkd, even if this controller is stopped.
func reconcilePDRoute(ctx context.Context, runner CommandRunner, table int) error {
	out, err := runner.Run(ctx, "ip", "-6", "-N", "-j", "rule", "show")
	if err != nil {
		return fmt.Errorf("read IPv6 PD policy: %w: %s", err, out)
	}
	var rules []struct {
		Priority int
		Protocol string
		Table    string
	}
	if err := json.Unmarshal(out, &rules); err != nil {
		return err
	}
	found := false
	for _, rule := range rules {
		if rule.Protocol != pdRuleProtocol {
			continue
		}
		if rule.Priority != pdRulePriority {
			return fmt.Errorf("unexpected PD policy priority %d", rule.Priority)
		}
		if rule.Table == strconv.Itoa(table) && table != 0 && !found {
			found = true
			continue
		}
		if _, err := strconv.ParseUint(rule.Table, 10, 32); err != nil {
			return fmt.Errorf("invalid PD policy table: %s", rule.Table)
		}
		if out, err := runner.Run(ctx, "ip", "-6", "rule", "delete", "pref", strconv.Itoa(pdRulePriority), "lookup", rule.Table, "protocol", pdRuleProtocol); err != nil {
			return fmt.Errorf("remove PD policy: %w: %s", err, out)
		}
	}
	if table != 0 && !found {
		if out, err := runner.Run(ctx, "ip", "-6", "rule", "add", "pref", strconv.Itoa(pdRulePriority), "lookup", strconv.Itoa(table), "protocol", pdRuleProtocol); err != nil {
			return fmt.Errorf("install PD policy: %w: %s", err, out)
		}
	}
	return nil
}

// The two sets are replaced in one nft transaction. Existing connections pass
// through the same source check before the established/related shortcut.
func applyPDGate(ctx context.Context, runner CommandRunner, forward, output []string) error {
	var b strings.Builder
	b.WriteString("flush set inet nexvia_base pd_forward_sources\nflush set inet nexvia_base pd_output_sources\n")
	for name, elements := range map[string][]string{"pd_forward_sources": forward, "pd_output_sources": output} {
		if len(elements) != 0 {
			fmt.Fprintf(&b, "add element inet nexvia_base %s { %s }\n", name, strings.Join(elements, ", "))
		}
	}
	return applyNftBatch(ctx, runner, b.String())
}

func applyNftBatch(ctx context.Context, runner CommandRunner, content string) error {
	f, err := os.CreateTemp("", "nexvia-runtime-*.nft")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.WriteString(content)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	if out, err := runner.Run(ctx, "nft", "-f", f.Name()); err != nil {
		return fmt.Errorf("apply runtime nft batch: %w: %s", err, out)
	}
	return nil
}

// withdrawInactivePD retains zero-lifetime advertisements for still-enabled
// LAN RAs when the last PD WAN is removed from the configuration.
func (p *PDController) withdrawInactivePD(ctx context.Context, cfg domain.BaseConfig) error {
	if err := reconcilePDRoute(ctx, p.runner, 0); err != nil {
		return err
	}
	if p.runNetworkDir == "" {
		return nil
	}
	history, err := p.readHistory()
	if err != nil {
		return err
	}
	if len(history.Prefixes) == 0 {
		return nil
	}
	history.ActiveWAN = ""
	now := time.Now().Unix()
	for _, lan := range cfg.LANs {
		if !lan.EnableIPv6RA {
			continue
		}
		var deprecated []string
		for raw, expiry := range history.Prefixes[lan.BridgeName] {
			if expiry <= now {
				delete(history.Prefixes[lan.BridgeName], raw)
				continue
			}
			prefix, err := netip.ParsePrefix(raw)
			if err != nil || !prefix.Addr().Is6() || prefix.Bits() != 64 {
				return fmt.Errorf("invalid remembered PD prefix %q", raw)
			}
			deprecated = append(deprecated, prefix.String())
		}
		if len(deprecated) == 0 {
			continue
		}
		sort.Strings(deprecated)
		changed, err := writePDDropin(pdDropinPath(p.runNetworkDir, lan.BridgeName), renderPDDropin("", deprecated))
		if err != nil {
			return err
		}
		p.needsReload = p.needsReload || changed
	}
	if p.needsReload {
		if out, err := p.runner.Run(ctx, "networkctl", "reload"); err != nil {
			return fmt.Errorf("withdraw inactive PD: %w: %s", err, out)
		}
		p.needsReload = false
	}
	return p.saveHistory(history)
}

// Reconcile runs under the same configuration lock as the base applier. A
// failed transition leaves the gate closed and is retried from live state.
func (p *PDController) Reconcile(ctx context.Context, cfg domain.BaseConfig, statuses []WANHealthStatus) (err error) {
	status := PDStatus{State: "NO_HEALTHY_PROVIDER", LANPrefixes: map[string][]string{}}
	defer func() { p.setStatus(status, err) }()
	order := orderedWANs(cfg)
	if preferredPDUplink(order) == "" {
		status.State = "DISABLED"
		return p.withdrawInactivePD(ctx, cfg)
	}
	if p.runNetworkDir == "" {
		return errors.New("PD runtime directory is unavailable")
	}
	// If a later operation fails, do not leave an obsolete provider authorized.
	var wanOutput []string
	defer func() {
		if err != nil {
			closeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			err = errors.Join(err, applyPDGate(closeCtx, p.runner, nil, wanOutput), reconcilePDRoute(closeCtx, p.runner, 0))
		}
	}()
	now, err := pdBootUsec()
	if err != nil {
		return err
	}
	wallNow := time.Now().Unix()
	history, err := p.readHistory()
	if err != nil {
		return err
	}
	links := map[string]pdLink{}
	for _, w := range cfg.WANs {
		iface := wanSessionInterface(w)
		link, linkErr := readPDLink(ctx, p.runner, iface, now)
		if linkErr != nil {
			continue
		}
		links[iface] = link
		for _, addr := range link.Addresses {
			if ttl := pdRemaining(addr.ValidUntil, now); ttl > 0 {
				wanOutput = append(wanOutput, fmt.Sprintf("%q . %s timeout %ds", iface, addr.Address, ttl))
			}
		}
	}
	var selected domain.WANConfig
	var activeIface string
	var leases []pdLease
	for _, w := range order {
		iface := wanSessionInterface(w)
		if w.EnableIPv6PD && w.Mode != domain.WANModeStatic && pdHasUsableLANPrefix(cfg.LANs, links[iface].Leases) && pdHealthy(statuses, w.Name, history.ActiveWAN) && pdHasDefault(ctx, p.runner, w) {
			selected, activeIface, leases = w, iface, links[iface].Leases
			break
		}
	}
	status.ActiveWAN = selected.Name
	// Observe actual DHCP-PD addresses and retain prior prefixes for explicit
	// zero-lifetime announcements, without using history as authorization.
	lanLinks := map[string]pdLink{}
	for _, lan := range cfg.LANs {
		if !lan.EnableIPv6RA {
			continue
		}
		link, linkErr := readPDLink(ctx, p.runner, lan.BridgeName, now)
		if linkErr == nil {
			lanLinks[lan.BridgeName] = link
		}
		known := history.Prefixes[lan.BridgeName]
		if known == nil {
			known = map[string]int64{}
		}
		for prefix, expiry := range known {
			if expiry <= wallNow {
				delete(known, prefix)
			}
		}
		for _, addr := range link.Addresses {
			if addr.Source != "DHCP-PD" || addr.Prefix.Bits() != 64 {
				continue
			}
			// Round the retention deadline up to reduce flash writes on each
			// poll. It is solely the expiry of a zero-lifetime withdrawal.
			expiry := wallNow + int64(min(pdExpirySeconds(addr.ValidUntil, now), 4294967295))
			known[addr.Prefix.String()] = (expiry + 59) / 60 * 60
		}
		history.Prefixes[lan.BridgeName] = known
	}
	previousWAN := history.ActiveWAN
	history.ActiveWAN = selected.Name
	if err := p.saveHistory(history); err != nil {
		return err
	}
	changed := false
	for _, lan := range cfg.LANs {
		if !lan.EnableIPv6RA {
			continue
		}
		var deprecated []string
		actual := map[string]bool{}
		for _, addr := range lanLinks[lan.BridgeName].Addresses {
			if lease, ok := pdPrefixLease(addr.Prefix, leases); ok && addr.Source == "DHCP-PD" && lease.ValidUntil > now {
				actual[addr.Prefix.String()] = true
			}
		}
		for key := range history.Prefixes[lan.BridgeName] {
			prefix, parseErr := netip.ParsePrefix(key)
			if parseErr != nil || !prefix.Addr().Is6() || prefix.Bits() != 64 {
				return fmt.Errorf("invalid remembered PD prefix: %q", key)
			}
			_, owned := pdPrefixLease(prefix, leases)
			if !owned || (previousWAN == selected.Name && len(actual) > 0 && !actual[key]) {
				deprecated = append(deprecated, key)
			}
		}
		sort.Strings(deprecated)
		path := pdDropinPath(p.runNetworkDir, lan.BridgeName)
		content := renderPDDropin(activeIface, deprecated)
		old, readErr := os.ReadFile(path)
		if readErr == nil && string(old) == content {
			continue
		}
		if !changed {
			if err := applyPDGate(ctx, p.runner, nil, wanOutput); err != nil {
				return err
			}
			if err := reconcilePDRoute(ctx, p.runner, 0); err != nil {
				return err
			}
		}
		if _, err := writePDDropin(path, content); err != nil {
			return err
		}
		changed = true
		p.needsReload = true
	}
	if p.needsReload {
		status.State = "WAITING_PREFIX"
		if !changed {
			if err := applyPDGate(ctx, p.runner, nil, wanOutput); err != nil {
				return err
			}
			if err := reconcilePDRoute(ctx, p.runner, 0); err != nil {
				return err
			}
		}
		if out, err := p.runner.Run(ctx, "networkctl", "reload"); err != nil {
			return fmt.Errorf("reload PD delegation: %w: %s", err, out)
		}
		p.needsReload = false
		return nil
	}
	if activeIface == "" {
		if err := applyPDGate(ctx, p.runner, nil, wanOutput); err != nil {
			return err
		}
		return reconcilePDRoute(ctx, p.runner, 0)
	}
	var forward []string
	output := append([]string(nil), wanOutput...)
	ready := 0
	requested := 0
	for _, lan := range cfg.LANs {
		if !lan.EnableIPv6RA {
			continue
		}
		requested++
		for _, addr := range lanLinks[lan.BridgeName].Addresses {
			lease, ok := pdPrefixLease(addr.Prefix, leases)
			if !ok || addr.Source != "DHCP-PD" || addr.Prefix.Bits() != 64 {
				continue
			}
			ttl := pdRemaining(min(addr.ValidUntil, lease.ValidUntil), now)
			if ttl == 0 {
				continue
			}
			forward = append(forward, fmt.Sprintf("%q . %q . %s timeout %ds", lan.BridgeName, activeIface, addr.Prefix, ttl))
			output = append(output, fmt.Sprintf("%q . %s timeout %ds", activeIface, addr.Address, ttl))
			status.LANPrefixes[lan.BridgeName] = append(status.LANPrefixes[lan.BridgeName], addr.Prefix.String())
		}
		if len(status.LANPrefixes[lan.BridgeName]) > 0 {
			ready++
		}
	}
	// The output lookup can be used by router-originated traffic as soon as
	// the provider lease is valid; LAN forwarding requires a verified /64.
	if err := reconcilePDRoute(ctx, p.runner, selected.RouteTable); err != nil {
		return err
	}
	if err := applyPDGate(ctx, p.runner, forward, output); err != nil {
		return err
	}
	status.State = "ACTIVE"
	if ready == 0 && requested > 0 {
		status.State = "WAITING_PREFIX"
	} else if ready < requested {
		status.State = "PARTIAL"
	}
	return nil
}

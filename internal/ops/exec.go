package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/iplist"
	"github.com/miozen/nexvia/internal/notify"
	"github.com/miozen/nexvia/internal/store"
	"golang.org/x/sys/unix"
)

var (
	safeHostRe  = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	safeIfaceRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,15}$`)
)

// RunPing executes a bounded real ICMP ping (DIA-01, zero shell).
func RunPing(ctx context.Context, target, iface string, count int) (string, error) {
	if !safeHostRe.MatchString(target) {
		return "", fmt.Errorf("DIA-01: invalid target %q", target)
	}
	if iface != "" && !safeIfaceRe.MatchString(iface) {
		return "", fmt.Errorf("DIA-01: invalid interface %q", iface)
	}
	if count <= 0 || count > 10 {
		count = 4
	}
	bin, err := exec.LookPath("ping")
	if err != nil {
		return "", errors.New("DIA-01: ping binary not installed")
	}
	args := []string{"-c", strconv.Itoa(count), "-W", "2"}
	if iface != "" {
		args = append(args, "-I", iface)
	}
	args = append(args, target)
	cctx, cancel := context.WithTimeout(ctx, time.Duration(count*3+3)*time.Second)
	defer cancel()
	out, runErr := exec.CommandContext(cctx, bin, args...).CombinedOutput()
	return ipc.RedactSecrets(string(out)), runErr
}

// RunTraceroute executes a bounded real traceroute/tracepath (DIA-02, zero shell).
func RunTraceroute(ctx context.Context, target, iface string) (string, error) {
	if !safeHostRe.MatchString(target) {
		return "", fmt.Errorf("DIA-02: invalid target %q", target)
	}
	if iface != "" && !safeIfaceRe.MatchString(iface) {
		return "", fmt.Errorf("DIA-02: invalid interface %q", iface)
	}
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if bin, err := exec.LookPath("traceroute"); err == nil {
		args := []string{"-m", "15", "-w", "2", "-n"}
		if iface != "" {
			args = append(args, "-i", iface)
		}
		args = append(args, target)
		out, err := exec.CommandContext(cctx, bin, args...).CombinedOutput()
		return ipc.RedactSecrets(string(out)), err
	}
	if bin, err := exec.LookPath("tracepath"); err == nil {
		out, err := exec.CommandContext(cctx, bin, "-m", "15", "-n", target).CombinedOutput()
		return ipc.RedactSecrets(string(out)), err
	}
	return "", errors.New("DIA-02: neither traceroute nor tracepath is installed")
}

// DNSLookupResult is returned by DIA-03 / DNS-07.
type DNSLookupResult struct {
	Domain    string   `json:"domain"`
	Server    string   `json:"server"`
	Type      string   `json:"type"`
	Answers   []string `json:"answers"`
	LatencyMs int64    `json:"latency_ms"`
	Status    string   `json:"status"` // OK | NODATA | NXDOMAIN | REFUSED | SERVFAIL | TIMEOUT | ERROR | INVALID
	Error     string   `json:"error,omitempty"`
}

// RunDNSLookup uses Debian's DNS client to preserve wire response codes,
// explicit IPv6 endpoints and automatic TCP retry for truncated responses.
func RunDNSLookup(ctx context.Context, domain, server, qtype string) DNSLookupResult {
	res := DNSLookupResult{Domain: domain, Server: server, Type: strings.ToUpper(qtype), Answers: []string{}}
	if res.Type == "" {
		res.Type = "A"
	}
	if !safeHostRe.MatchString(domain) || strings.Contains(domain, ":") || strings.HasPrefix(domain, "-") {
		res.Status, res.Error = "INVALID", "invalid domain name"
		return res
	}
	switch res.Type {
	case "A", "AAAA", "CNAME", "TXT", "PTR":
	default:
		res.Status, res.Error = "INVALID", "unsupported DNS record type"
		return res
	}
	args := []string{"+time=2", "+tries=1", "+noall", "+comments", "+answer", "-q", domain, "-t", res.Type}
	if server != "" {
		host, port := server, "53"
		if _, err := netip.ParseAddr(server); err != nil {
			if h, p, splitErr := net.SplitHostPort(server); splitErr == nil {
				host, port = h, p
			}
		}
		portNumber, portErr := strconv.Atoi(port)
		if !safeHostRe.MatchString(host) || portErr != nil || portNumber < 1 || portNumber > 65535 {
			res.Status, res.Error = "INVALID", "invalid DNS server endpoint"
			return res
		}
		args = append(args, "@"+host, "-p", port)
	}
	qctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	start := time.Now()
	out, err := exec.CommandContext(qctx, "dig", args...).CombinedOutput()
	res.LatencyMs = time.Since(start).Milliseconds()
	for _, line := range strings.Split(string(out), "\n") {
		if _, tail, found := strings.Cut(line, "status: "); found && strings.HasPrefix(line, ";; ->>HEADER<<-") {
			res.Status, _, _ = strings.Cut(tail, ",")
		}
		fields := strings.Fields(line)
		if len(fields) >= 5 && !strings.HasPrefix(line, ";") && fields[2] == "IN" && fields[3] == res.Type {
			res.Answers = append(res.Answers, strings.Join(fields[4:], " "))
		}
	}
	if res.Status == "NOERROR" {
		res.Status = "OK"
		if len(res.Answers) == 0 {
			res.Status = "NODATA"
		}
	} else if res.Status == "" {
		res.Status = "ERROR"
		if errors.Is(qctx.Err(), context.DeadlineExceeded) || strings.Contains(string(out), "timed out") {
			res.Status = "TIMEOUT"
		}
		if err != nil {
			res.Error = err.Error()
		}
		if detail := strings.TrimSpace(string(out)); detail != "" {
			res.Error = detail
		}
	}
	return res
}

// RunBoundedCapture runs a strictly time- and packet-bounded tcpdump capture (DIA-04 / T05-14).
func RunBoundedCapture(ctx context.Context, iface string, reqSec, reqPkts int) (string, error) {
	if !safeIfaceRe.MatchString(iface) {
		return "", fmt.Errorf("DIA-04: invalid interface %q", iface)
	}
	sec, pkts := ClampCaptureBounds(reqSec, reqPkts)
	bin, err := exec.LookPath("tcpdump")
	if err != nil {
		return "", errors.New("DIA-04: tcpdump not installed")
	}
	cctx, cancel := context.WithTimeout(ctx, time.Duration(sec)*time.Second)
	defer cancel()
	out, runErr := exec.CommandContext(cctx, bin, "-i", iface, "-c", strconv.Itoa(pkts), "-nn", "-l").CombinedOutput()
	if cctx.Err() == context.DeadlineExceeded {
		return ipc.RedactSecrets(string(out)), nil
	}
	return ipc.RedactSecrets(string(out)), runErr
}

// SendWOL sends a real 102-byte Wake-on-LAN Magic Packet over UDP port 9 (DIA-07).
func SendWOL(macStr, broadcastIP string) error {
	hw, err := net.ParseMAC(macStr)
	if err != nil || len(hw) != 6 {
		return fmt.Errorf("DIA-07: invalid 6-byte MAC %q", macStr)
	}
	if broadcastIP == "" {
		broadcastIP = "255.255.255.255"
	}
	if _, err := netip.ParseAddr(broadcastIP); err != nil {
		return fmt.Errorf("DIA-07: invalid broadcast IP %q", broadcastIP)
	}
	packet := make([]byte, 102)
	for i := 0; i < 6; i++ {
		packet[i] = 0xff
	}
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:], hw)
	}
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(broadcastIP), Port: 9})
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write(packet)
	return err
}

// IPLookupResult is returned by DIA-09 local OBJ-08 IP library lookup (no external GeoIP guess).
type IPLookupResult struct {
	IP            string `json:"ip"`
	InDomesticSet bool   `json:"in_domestic_set"`
	MatchedPrefix string `json:"matched_prefix,omitempty"`
	LibraryVerID  string `json:"library_version_id,omitempty"`
}

func LookupIPInLibrary(ipStr string, snap *iplist.Snapshot) (IPLookupResult, error) {
	addr, err := netip.ParseAddr(strings.TrimSpace(ipStr))
	if err != nil {
		return IPLookupResult{}, fmt.Errorf("DIA-09: invalid IP %q", ipStr)
	}
	res := IPLookupResult{IP: addr.String()}
	if snap == nil {
		return res, nil
	}
	res.LibraryVerID = snap.Meta.VersionID
	list := snap.IPv4
	if addr.Is6() {
		list = snap.IPv6
	}
	for _, raw := range list {
		if pfx, err := netip.ParsePrefix(raw); err == nil && pfx.Contains(addr) {
			res.InDomesticSet = true
			res.MatchedPrefix = raw
			break
		}
	}
	return res, nil
}

// HealthCheckItem represents one read-only router health check finding (DIA-06).
type HealthCheckItem struct {
	Check  string `json:"check"`
	Status string `json:"status"` // PASS | WARN | FAIL
	Detail string `json:"detail"`
}

// RunRouterHealthCheck performs read-only comprehensive checks without modifying config (DIA-06).
func RunRouterHealthCheck(ctx context.Context, artStore store.ArtifactStore) []HealthCheckItem {
	items := []HealthCheckItem{}

	// 1. IPv4/IPv6 forwarding
	v4, _ := os.ReadFile("/proc/sys/net/ipv4/ip_forward")
	if strings.TrimSpace(string(v4)) == "1" {
		items = append(items, HealthCheckItem{Check: "ipv4_forward", Status: "PASS", Detail: "net.ipv4.ip_forward=1"})
	} else {
		items = append(items, HealthCheckItem{Check: "ipv4_forward", Status: "WARN", Detail: "net.ipv4.ip_forward=" + strings.TrimSpace(string(v4))})
	}

	// 2. last_good recovery point integrity
	if env, err := artStore.LoadVerifiedLastGood(); err == nil {
		items = append(items, HealthCheckItem{Check: "last_good_integrity", Status: "PASS", Detail: fmt.Sprintf("v%d sha256=%s", env.Version, env.SHA256[:12])})
	} else {
		items = append(items, HealthCheckItem{Check: "last_good_integrity", Status: "WARN", Detail: err.Error()})
	}

	// 3. Disk headroom (J4125 16GB guard: >= 1024 MiB)
	var st unix.Statfs_t
	if err := unix.Statfs("/", &st); err == nil {
		freeMiB := (st.Bavail * uint64(st.Bsize)) / (1024 * 1024)
		if freeMiB >= 1024 {
			items = append(items, HealthCheckItem{Check: "disk_headroom", Status: "PASS", Detail: fmt.Sprintf("%d MiB free on /", freeMiB)})
		} else {
			items = append(items, HealthCheckItem{Check: "disk_headroom", Status: "FAIL", Detail: fmt.Sprintf("low disk space: %d MiB < 1024 MiB", freeMiB)})
		}
	}

	// 4. nftables nexvia_base table loaded
	if bin, err := exec.LookPath("nft"); err == nil {
		if _, err := exec.CommandContext(ctx, bin, "list", "table", "inet", "nexvia_base").CombinedOutput(); err == nil {
			items = append(items, HealthCheckItem{Check: "nftables_base", Status: "PASS", Detail: "table inet nexvia_base active in kernel"})
		} else {
			items = append(items, HealthCheckItem{Check: "nftables_base", Status: "WARN", Detail: "table inet nexvia_base not loaded"})
		}
	}
	return items
}

// ReadConntrack reads bounded active conntrack tuples (MON-03).
func ReadConntrack(ctx context.Context, limit int) ([]string, string) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	bin, err := exec.LookPath("conntrack")
	if err != nil {
		return []string{}, "conntrack tool not installed"
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "-L").CombinedOutput()
	if err != nil {
		return []string{}, strings.TrimSpace(string(out))
	}
	lines := []string{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l != "" {
			lines = append(lines, l)
			if len(lines) >= limit {
				break
			}
		}
	}
	return lines, ""
}

// ReadJournalLogs queries bounded redacted journald logs by scope (LOG-01..03).
func ReadJournalLogs(ctx context.Context, scope string, limit int) ([]string, string) {
	if limit <= 0 || limit > 200 {
		limit = 80
	}
	bin, err := exec.LookPath("journalctl")
	if err != nil {
		return []string{}, "journalctl unavailable in this environment"
	}
	args := []string{"-n", strconv.Itoa(limit), "--no-pager", "-o", "short-iso"}
	switch scope {
	case "network":
		args = append(args, "-u", "systemd-networkd", "-u", "nexvia-dnsmasq", "-u", "nftables")
	case "components":
		args = append(args, "-u", "nexvia-omnia", "-u", "docker")
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, args...).CombinedOutput()
	if err != nil {
		return []string{}, ipc.RedactSecrets(strings.TrimSpace(string(out)))
	}
	lines := []string{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l != "" {
			lines = append(lines, ipc.RedactSecrets(l))
		}
	}
	return lines, ""
}

// ReadAPTAndKernelStatus reads Debian APT sources & installed kernels (SYS-05).
func ReadAPTAndKernelStatus(ctx context.Context) map[string]any {
	runningKernel := "UNKNOWN"
	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		runningKernel = strings.TrimSpace(string(b))
	}
	sources := []string{}
	if b, err := os.ReadFile("/etc/apt/sources.list"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			s := strings.TrimSpace(l)
			if s != "" && !strings.HasPrefix(s, "#") {
				sources = append(sources, s)
			}
		}
	}
	if entries, err := os.ReadDir("/etc/apt/sources.list.d"); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				sources = append(sources, "/etc/apt/sources.list.d/"+e.Name())
			}
		}
	}
	kernels := []string{}
	if bin, err := exec.LookPath("dpkg-query"); err == nil {
		out, err := exec.CommandContext(ctx, bin, "-W", "-f=${Package}\n", "linux-image-*").CombinedOutput()
		if err == nil {
			for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				if l != "" {
					kernels = append(kernels, l)
				}
			}
		}
	}
	return map[string]any{
		"running_kernel":    runningKernel,
		"installed_kernels": kernels,
		"apt_sources":       sources,
		"sources":           ReadStructuredAPTSources(DefaultManagedAPTSourcesPath),
		"auto_reboot":       false,
	}
}

// AlertRecord is a persisted deduplicated alert (LOG-05).
type AlertRecord struct {
	ID           string `json:"id"`
	Key          string `json:"key"`
	Severity     string `json:"severity"`
	Message      string `json:"message"`
	Acknowledged bool   `json:"acknowledged"`
	CreatedUTC   string `json:"created_utc"`
}

// NotifyChannelConfig stores unified notification settings (NexBot primary + direct Telegram/Webhook fallback, LOG-06).
type NotifyChannelConfig = notify.Config

type OpsStateStore struct {
	mu  sync.Mutex
	Dir string
}

type PersistedOpsState struct {
	Alerts        []AlertRecord       `json:"alerts"`
	NotifyChannel NotifyChannelConfig `json:"notify_channel"`
	Schedules     []ScheduledTask     `json:"schedules"`
}

func (s *OpsStateStore) path() string { return filepath.Join(s.Dir, "ops_state.json") }

func (s *OpsStateStore) Load() PersistedOpsState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadUnlocked()
}

func (s *OpsStateStore) loadUnlocked() PersistedOpsState {
	b, err := os.ReadFile(s.path())
	if err != nil {
		return PersistedOpsState{
			Alerts:        []AlertRecord{},
			NotifyChannel: notify.DefaultConfig(),
			Schedules: []ScheduledTask{
				{Name: "cn_ip_weekly_refresh", Idempotent: true, AllowCatch: true},
				{Name: "config_age_backup", Idempotent: true, AllowCatch: false},
			},
		}
	}
	var st PersistedOpsState
	if err := json.Unmarshal(b, &st); err != nil {
		return PersistedOpsState{Alerts: []AlertRecord{}, NotifyChannel: notify.DefaultConfig(), Schedules: []ScheduledTask{}}
	}
	if st.Alerts == nil {
		st.Alerts = []AlertRecord{}
	}
	if st.Schedules == nil {
		st.Schedules = []ScheduledTask{}
	}
	if st.NotifyChannel.DeviceName == "" {
		def := notify.DefaultConfig()
		st.NotifyChannel = notify.Normalize(st.NotifyChannel, def)
	}
	return st
}

func (s *OpsStateStore) Save(st PersistedOpsState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveUnlocked(st)
}

func (s *OpsStateStore) saveUnlocked(st PersistedOpsState) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(s.path(), b, 0o600)
}

// Update serializes read-modify-write against concurrent notification and alert mutations.
func (s *OpsStateStore) Update(fn func(*PersistedOpsState)) (PersistedOpsState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if raw, err := os.ReadFile(s.path()); err == nil {
		var check PersistedOpsState
		if err := json.Unmarshal(raw, &check); err != nil {
			return PersistedOpsState{}, err
		}
	} else if !os.IsNotExist(err) {
		return PersistedOpsState{}, err
	}
	st := s.loadUnlocked()
	fn(&st)
	return st, s.saveUnlocked(st)
}

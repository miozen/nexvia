package ops

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/iplist"
)

// MetricSample records one timestamped host/traffic telemetry point (M01).
type MetricSample struct {
	TimeUTC  string  `json:"time_utc"`
	UnixSec  int64   `json:"unix_sec"`
	MemUsed  uint64  `json:"mem_used_mib"`
	RxBytes  uint64  `json:"rx_bytes"`
	TxBytes  uint64  `json:"tx_bytes"`
	Load1    float64 `json:"load_1m"`
}

// MetricsRing keeps bounded in-memory telemetry for 1h/24h/7d/30d queries (M01).
type MetricsRing struct {
	mu      sync.Mutex
	maxLen  int
	samples []MetricSample
}

func NewMetricsRing(maxLen int) *MetricsRing {
	if maxLen <= 0 {
		maxLen = 4096
	}
	return &MetricsRing{maxLen: maxLen, samples: make([]MetricSample, 0, 128)}
}

func (r *MetricsRing) Record(s MetricSample) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s.UnixSec == 0 {
		now := time.Now().UTC()
		s.UnixSec = now.Unix()
		s.TimeUTC = now.Format(time.RFC3339)
	}
	r.samples = append(r.samples, s)
	if len(r.samples) > r.maxLen {
		r.samples = r.samples[len(r.samples)-r.maxLen:]
	}
}

func (r *MetricsRing) QueryWindow(window string) map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	var dur time.Duration
	switch window {
	case "24h":
		dur = 24 * time.Hour
	case "7d":
		dur = 7 * 24 * time.Hour
	case "30d":
		dur = 30 * 24 * time.Hour
	default:
		window = "1h"
		dur = time.Hour
	}
	cutoff := time.Now().UTC().Add(-dur).Unix()
	filtered := []MetricSample{}
	var sumRx, sumTx uint64
	for _, s := range r.samples {
		if s.UnixSec >= cutoff {
			filtered = append(filtered, s)
			sumRx += s.RxBytes
			sumTx += s.TxBytes
		}
	}
	return map[string]any{
		"window":       window,
		"sample_count": len(filtered),
		"total_rx":     sumRx,
		"total_tx":     sumTx,
		"samples":      filtered,
	}
}

// ReadConntrackPaged streams /proc/net/nf_conntrack with bounded limit/offset & filter (M01).
func ReadConntrackPaged(filter string, limit, offset int) map[string]any {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	f, err := os.Open("/proc/net/nf_conntrack")
	if err != nil {
		return map[string]any{"read_ok": false, "read_error": err.Error(), "entries": []string{}, "total": 0}
	}
	defer f.Close()
	entries := []string{}
	total := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if filter != "" && !strings.Contains(line, filter) {
			continue
		}
		if total >= offset && len(entries) < limit {
			entries = append(entries, line)
		}
		total++
		if total >= 20000 {
			break // hard safety cap against unbounded memory/CPU
		}
	}
	return map[string]any{
		"read_ok": true,
		"entries": entries,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	}
}

// LookupIPInLibraryLPM finds the Longest Prefix Match (LPM) in the active OBJ-08 snapshot (M02).
func LookupIPInLibraryLPM(ipStr string, snap *iplist.Snapshot) (map[string]any, error) {
	addr, err := netip.ParseAddr(strings.TrimSpace(ipStr))
	if err != nil {
		return nil, fmt.Errorf("invalid IP %q: %w", ipStr, err)
	}
	bestBits := -1
	bestCIDR := ""
	if snap != nil {
		list := snap.IPv4
		if addr.Is6() {
			list = snap.IPv6
		}
		for _, c := range list {
			if pfx, err := netip.ParsePrefix(c); err == nil && pfx.Contains(addr) {
				if pfx.Bits() > bestBits {
					bestBits = pfx.Bits()
					bestCIDR = pfx.String()
				}
			}
		}
	}
	return map[string]any{
		"ip":               addr.String(),
		"in_domestic_set":  bestBits >= 0,
		"matched_cidr_lpm": bestCIDR,
		"matched_bits":     bestBits,
	}, nil
}

// CaptureTask models a bounded, cancellable async tcpdump capture (M02).
type CaptureTask struct {
	ID         string `json:"id"`
	Iface      string `json:"iface"`
	Seconds    int    `json:"seconds"`
	Packets    int    `json:"packets"`
	Status     string `json:"status"` // RUNNING | COMPLETED | CANCELLED | FAILED
	PCAPPath   string `json:"pcap_path,omitempty"`
	Error      string `json:"error,omitempty"`
	StartedUTC string `json:"started_utc"`
	cancelFn   context.CancelFunc
}

type CaptureManager struct {
	mu    sync.Mutex
	dir   string
	tasks map[string]*CaptureTask
}

func NewCaptureManager(dir string) *CaptureManager {
	return &CaptureManager{dir: dir, tasks: map[string]*CaptureTask{}}
}

func (cm *CaptureManager) Start(iface string, seconds, packets int) (*CaptureTask, error) {
	if iface == "" || strings.ContainsAny(iface, " /\\;|$`") {
		return nil, errors.New("invalid capture interface")
	}
	if seconds <= 0 || seconds > 60 {
		seconds = 15
	}
	if packets <= 0 || packets > 1000 {
		packets = 200
	}
	bin, err := exec.LookPath("tcpdump")
	if err != nil {
		return nil, errors.New("tcpdump not installed")
	}
	if err := os.MkdirAll(cm.dir, 0o750); err != nil {
		return nil, err
	}
	id := fmt.Sprintf("cap-%d", time.Now().UTC().UnixNano())
	pcap := filepath.Join(cm.dir, id+".pcap")
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second)
	t := &CaptureTask{
		ID:         id,
		Iface:      iface,
		Seconds:    seconds,
		Packets:    packets,
		Status:     "RUNNING",
		PCAPPath:   pcap,
		StartedUTC: time.Now().UTC().Format(time.RFC3339),
		cancelFn:   cancel,
	}
	cm.mu.Lock()
	cm.tasks[id] = t
	cm.mu.Unlock()

	go func() {
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, "-i", iface, "-c", fmt.Sprintf("%d", packets), "-w", pcap)
		out, runErr := cmd.CombinedOutput()
		cm.mu.Lock()
		defer cm.mu.Unlock()
		if t.Status == "CANCELLED" {
			return
		}
		if runErr != nil && ctx.Err() != context.DeadlineExceeded {
			t.Status = "FAILED"
			t.Error = strings.TrimSpace(string(out))
			if t.Error == "" {
				t.Error = runErr.Error()
			}
		} else {
			t.Status = "COMPLETED"
		}
	}()
	return t, nil
}

func (cm *CaptureManager) Cancel(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	t, ok := cm.tasks[id]
	if !ok {
		return fmt.Errorf("capture task %q not found", id)
	}
	t.Status = "CANCELLED"
	if t.cancelFn != nil {
		t.cancelFn()
	}
	return nil
}

func (cm *CaptureManager) Get(id string) (*CaptureTask, bool) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	t, ok := cm.tasks[id]
	if !ok {
		return nil, false
	}
	cp := *t
	cp.cancelFn = nil
	return &cp, true
}

// LoadOpsStateStrict reads PersistedOpsState and returns an explicit error on corrupt JSON (M03, never silent fallback).
func LoadOpsStateStrict(path string) (PersistedOpsState, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return PersistedOpsState{Alerts: []AlertRecord{}, Schedules: []ScheduledTask{}}, nil
	}
	if err != nil {
		return PersistedOpsState{}, err
	}
	var st PersistedOpsState
	if err := json.Unmarshal(b, &st); err != nil {
		return PersistedOpsState{}, fmt.Errorf("ops state file %s is corrupt: %w", path, err)
	}
	return st, nil
}

// SendWebhookNotification delivers a real HTTP POST notification with strict timeout (M03).
func SendWebhookNotification(ctx context.Context, webhookURL, message string) error {
	if webhookURL == "" || (!strings.HasPrefix(webhookURL, "https://") && !strings.HasPrefix(webhookURL, "http://127.0.0.1")) {
		return errors.New("webhook_url must use https:// (or loopback for test)")
	}
	body, _ := json.Marshal(map[string]string{"source": "nexvia", "message": message, "time_utc": time.Now().UTC().Format(time.RFC3339)})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	return nil
}

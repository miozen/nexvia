// Package ops implements MON-01..05 (counter deltas, UNKNOWN state), DIA-01..09
// (bounded diagnostic pool, subnet calculator), LOG-01..06 (256 MiB budget,
// alert debounce, secret redaction), and SYS-10 (task mutex & NTP catch-up guard).
package ops

import (
	"errors"
	"fmt"
	"net/netip"
	"sync"

	"github.com/miozen/nexvia/internal/ipc"
)

const (
	MaxCaptureSeconds = 30
	MaxCapturePackets = 1000
	MaxLogBudgetMiB   = 256
)

// DeltaU64 computes non-negative 64-bit interface counter delta across resets (T05-13).
func DeltaU64(prev, cur uint64) uint64 {
	if cur >= prev {
		return cur - prev
	}
	return cur
}

// ClampCaptureBounds enforces T05-14 bounded packet capture limits.
func ClampCaptureBounds(reqSec, reqPkts int) (int, int) {
	if reqSec <= 0 || reqSec > MaxCaptureSeconds {
		reqSec = MaxCaptureSeconds
	}
	if reqPkts <= 0 || reqPkts > MaxCapturePackets {
		reqPkts = MaxCapturePackets
	}
	return reqSec, reqPkts
}

// SubnetInfo is returned by DIA-08 offline dual-stack CIDR calculator.
type SubnetInfo struct {
	CIDR       string `json:"cidr"`
	Network    string `json:"network"`
	PrefixBits int    `json:"prefix_bits"`
	Family     string `json:"family"`
}

func CalculateSubnet(cidr string) (SubnetInfo, error) {
	p, err := netip.ParsePrefix(cidr)
	if err != nil {
		return SubnetInfo{}, fmt.Errorf("invalid CIDR %q: %w", cidr, err)
	}
	fam := "ipv4"
	if p.Addr().Is6() {
		fam = "ipv6"
	}
	return SubnetInfo{
		CIDR:       p.String(),
		Network:    p.Masked().Addr().String(),
		PrefixBits: p.Bits(),
		Family:     fam,
	}, nil
}

// PruneLogBudget drops oldest log segments until total size <= MaxLogBudgetMiB (256 MiB).
func PruneLogBudget(sizesMiB []int) []int {
	out := append([]int(nil), sizesMiB...)
	total := 0
	for _, s := range out {
		total += s
	}
	for total > MaxLogBudgetMiB && len(out) > 1 {
		total -= out[0]
		out = out[1:]
	}
	return out
}

// AlertDeduper deduplicates repeated alerts and redacts notification secrets (LOG-05/06).
type AlertDeduper struct {
	mu      sync.Mutex
	lastKey string
}

func (a *AlertDeduper) Emit(key, rawMessage string) (emitted bool, safeMessage string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if key == a.lastKey {
		return false, ""
	}
	a.lastKey = key
	return true, ipc.RedactSecrets(rawMessage)
}

// ScheduledTask models SYS-10 with catch-up & NTP-untrusted safety (T05-05).
type ScheduledTask struct {
	Name       string `json:"name"`
	Idempotent bool   `json:"idempotent"`
	AllowCatch bool   `json:"allow_catchup"`
}

// PlanMissedCatchup filters missed scheduled firings after downtime or NTP jump:
// non-idempotent tasks (reboot/redial) NEVER catch up; idempotent tasks run at most once.
func PlanMissedCatchup(missed []ScheduledTask) []string {
	seen := map[string]bool{}
	var toRun []string
	for _, t := range missed {
		if t.Idempotent && t.AllowCatch && !seen[t.Name] {
			seen[t.Name] = true
			toRun = append(toRun, t.Name)
		}
	}
	return toRun
}

// BoundedPool enforces max concurrent diagnostics (T04-13).
type BoundedPool struct {
	sem chan struct{}
}

func NewBoundedPool(max int) *BoundedPool {
	return &BoundedPool{sem: make(chan struct{}, max)}
}

func (b *BoundedPool) TryRun(fn func()) error {
	select {
	case b.sem <- struct{}{}:
		go func() {
			defer func() { <-b.sem }()
			fn()
		}()
		return nil
	default:
		return errors.New("diagnostic worker pool busy")
	}
}

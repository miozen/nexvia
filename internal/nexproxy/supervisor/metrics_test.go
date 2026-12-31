package supervisor

import (
	"os"
	"testing"
	"time"
)

func TestCollectProcessMetricsSelf(t *testing.T) {
	m := CollectProcessMetrics(os.Getpid(), time.Now().Add(-15*time.Minute), "nonexistent-tun99")
	if m.Uptime == "" || m.MemoryUsage == "" {
		t.Fatalf("expected non-empty uptime and memory usage for self pid, got %+v", m)
	}
	if m.TUNIPv4Up || m.TUNIPv6Up {
		t.Fatalf("expected nonexistent tun interface to report down")
	}
}

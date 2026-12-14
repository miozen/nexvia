package ops

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/iplist"
)

func TestM01M02M03MetricsRingLPMStrictLoadAndWebhook(t *testing.T) {
	// M01: MetricsRing 1h vs 30d window
	ring := NewMetricsRing(16)
	now := time.Now().UTC()
	ring.Record(MetricSample{UnixSec: now.Add(-48 * time.Hour).Unix(), RxBytes: 1000, TxBytes: 500})
	ring.Record(MetricSample{UnixSec: now.Unix(), RxBytes: 200, TxBytes: 100})

	q1h := ring.QueryWindow("1h")
	if q1h["sample_count"].(int) != 1 || q1h["total_rx"].(uint64) != 200 {
		t.Fatalf("M01 1h window mismatch: %+v", q1h)
	}
	q30d := ring.QueryWindow("30d")
	if q30d["sample_count"].(int) != 2 || q30d["total_rx"].(uint64) != 1200 {
		t.Fatalf("M01 30d window mismatch: %+v", q30d)
	}

	// M02: Longest Prefix Match (LPM)
	snap := &iplist.Snapshot{IPv4: []string{"1.0.0.0/16", "1.0.1.0/24", "1.0.1.128/25"}}
	res, err := LookupIPInLibraryLPM("1.0.1.200", snap)
	if err != nil || res["matched_cidr_lpm"].(string) != "1.0.1.128/25" || res["matched_bits"].(int) != 25 {
		t.Fatalf("M02 LPM mismatch: res=%+v err=%v", res, err)
	}

	// M03: Corrupt JSON must return explicit error (never silent fallback)
	corrupt := filepath.Join(t.TempDir(), "ops_state.json")
	if err := os.WriteFile(corrupt, []byte("{corrupt-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOpsStateStrict(corrupt); err == nil {
		t.Fatalf("M03 violation: corrupt ops_state.json did not return error")
	}

	// M03: Real HTTP webhook delivery
	received := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = true
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()
	if err := SendWebhookNotification(context.Background(), ts.URL, "test-alert"); err != nil || !received {
		t.Fatalf("M03 webhook delivery failed: err=%v received=%v", err, received)
	}
}

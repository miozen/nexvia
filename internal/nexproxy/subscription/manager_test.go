package subscription

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestSubscriptionFetchTrafficFailSafeAndStrictProxy(t *testing.T) {
	var failMode atomic.Bool
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if failMode.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Subscription-Userinfo", "upload=100; download=200; total=1000; expire=1798761600")
		_, _ = w.Write([]byte("trojan://secret@hk.example.com:443#HongKong-01\nvless://11111111-1111-1111-1111-111111111111@jp.example.com:443?security=tls#Japan-01\n"))
	}))
	defer srv.Close()

	mgr := NewManager(storage.NewDomainStore(t.TempDir()))
	sub, err := mgr.Save(Subscription{
		Name:         "Primary",
		URL:          srv.URL,
		Enabled:      true,
		OutboundMode: "direct_wan",
		Operators:    []convert.OperatorSpec{{Type: "flag", Mode: "add"}},
	})
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 1. Successful fetch parses nodes + traffic header
	res, err := mgr.Fetch(context.Background(), sub.ID, "")
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}
	if res.FinalCount != 2 || res.Traffic == nil || res.Traffic.Used != 300 || res.Traffic.Remaining != 700 {
		t.Fatalf("unexpected fetch result: %+v", res)
	}
	if len(mgr.ListAllNodes()) != 2 {
		t.Fatalf("expected 2 saved nodes")
	}

	// 2. Subsequent upstream failure MUST preserve previous 2 good nodes!
	failMode.Store(true)
	failRes, err := mgr.Fetch(context.Background(), sub.ID, "")
	if err == nil || !failRes.KeptOldBackup {
		t.Fatalf("expected failure with KeptOldBackup=true, got err=%v res=%+v", err, failRes)
	}
	if len(mgr.ListAllNodes()) != 2 {
		t.Fatalf("old good snapshot was wiped on fetch failure!")
	}

	// 3. strict_proxy with unreachable proxy MUST fail closed with ZERO direct hits!
	beforeHits := hits.Load()
	strictSub, err := mgr.Save(Subscription{
		Name:         "StrictProxySub",
		URL:          srv.URL,
		Enabled:      true,
		OutboundMode: "strict_proxy",
	})
	if err != nil {
		t.Fatalf("Save strict sub: %v", err)
	}
	if _, err := mgr.Fetch(context.Background(), strictSub.ID, "http://127.0.0.1:19998"); err == nil {
		t.Fatalf("expected dead strict_proxy to fail closed")
	}
	if hits.Load() != beforeHits {
		t.Fatalf("strict_proxy leaked request to direct server!")
	}
}

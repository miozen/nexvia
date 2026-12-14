package ops

import (
	"context"
	"testing"

	"github.com/miozen/nexvia/internal/iplist"
	"github.com/miozen/nexvia/internal/store"
)

func TestR3DiagnosticsLookupHealthCheckAndOpsStore(t *testing.T) {
	// DIA-09 local IP library lookup
	snap := &iplist.Snapshot{
		Meta: iplist.VersionMeta{VersionID: "v-test"},
		IPv4: []string{"1.0.1.0/24"},
		IPv6: []string{"240e::/20"},
	}
	hit, err := LookupIPInLibrary("1.0.1.42", snap)
	if err != nil || !hit.InDomesticSet || hit.MatchedPrefix != "1.0.1.0/24" {
		t.Fatalf("expected IPv4 domestic hit, got %+v err=%v", hit, err)
	}
	miss, err := LookupIPInLibrary("8.8.8.8", snap)
	if err != nil || miss.InDomesticSet {
		t.Fatalf("expected 8.8.8.8 miss, got %+v err=%v", miss, err)
	}

	// DIA-06 read-only health check
	items := RunRouterHealthCheck(context.Background(), store.ArtifactStore{Dir: t.TempDir()})
	if len(items) < 2 {
		t.Fatalf("expected health check items, got %+v", items)
	}

	// DIA-07 WOL invalid MAC rejected
	if err := SendWOL("not-a-mac", "255.255.255.255"); err == nil {
		t.Fatal("expected invalid MAC rejected")
	}

	// OpsStateStore persistence
	st := &OpsStateStore{Dir: t.TempDir()}
	loaded := st.Load()
	loaded.Alerts = append(loaded.Alerts, AlertRecord{ID: "a1", Key: "wan1", Severity: "warn", Message: "test"})
	if err := st.Save(loaded); err != nil {
		t.Fatalf("save ops state: %v", err)
	}
	reloaded := st.Load()
	if len(reloaded.Alerts) != 1 || reloaded.Alerts[0].ID != "a1" {
		t.Fatalf("expected persisted alert, got %+v", reloaded.Alerts)
	}
}

package profile

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestProfileSeedValidateSaveRollbackAndRuleSetExtraction(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir, storage.NewDomainStore(dir))

	snap, err := mgr.Get()
	if err != nil || !snap.Valid || snap.HasBackup {
		t.Fatalf("unexpected seeded snapshot: %+v err=%v", snap, err)
	}

	declared, err := mgr.ExtractDeclaredRuleSets()
	if err != nil || len(declared) < 20 {
		t.Fatalf("expected >=20 declared rulesets from default template, got %d err=%v", len(declared), err)
	}

	// Reject invalid profile without tun
	if _, err := mgr.Save(`{"inbounds":[],"outbounds":[{"type":"direct","tag":"direct"}],"route":{}}`); err == nil {
		t.Fatalf("expected profile without tun to be rejected")
	}

	// Save modified valid profile -> backup created -> rollback restores original
	modified := strings.Replace(snap.Content, `"level": "info"`, `"level": "warn"`, 1)
	snap2, err := mgr.Save(modified)
	if err != nil || !snap2.HasBackup || !strings.Contains(snap2.Content, `"level": "warn"`) {
		t.Fatalf("save modified failed: %+v err=%v", snap2, err)
	}

	rb, err := mgr.Rollback()
	if err != nil || !strings.Contains(rb.Content, `"level": "info"`) {
		t.Fatalf("rollback did not restore original profile: %+v err=%v", rb, err)
	}
}

func TestProfileRemoteSyncAndStrictProxyFailClosed(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir, storage.NewDomainStore(dir))

	remoteProfile := strings.Replace(DefaultMainProfileJSON, `"mtu": 1500`, `"mtu": 1400`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(remoteProfile))
	}))
	defer srv.Close()

	// Strict proxy with dead proxy must fail closed
	if _, err := mgr.SaveSource(SourceConfig{URL: srv.URL, OutboundMode: "strict_proxy"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := mgr.SyncRemote(context.Background(), "http://127.0.0.1:1"); err == nil {
		t.Fatalf("expected strict_proxy sync to fail closed")
	}

	// Direct WAN sync succeeds and validates
	if _, err := mgr.SaveSource(SourceConfig{URL: srv.URL, OutboundMode: "direct_wan"}); err != nil {
		t.Fatal(err)
	}
	snap, src, err := mgr.SyncRemote(context.Background(), "")
	if err != nil || !strings.Contains(snap.Content, `"mtu": 1400`) || src.UpdatedAt == "" {
		t.Fatalf("direct_wan sync failed: err=%v src=%+v", err, src)
	}
}

func TestRemoteRuleSetTraversalRejected(t *testing.T) {
	for _, tag := range []string{"../outside", "/tmp/outside", "a/b", "a\\b", ".."} {
		if err := ValidateRuleSetTag(tag); err == nil {
			t.Fatalf("accepted unsafe tag %q", tag)
		}
	}
	if err := ValidateRuleSetTag("geosite-cn"); err != nil {
		t.Fatal(err)
	}
}

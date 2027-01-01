package ruleset

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestRuleSetSyncAndStrictProxyFailClosed(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`{"version":1,"rules":[{"domain":["example.invalid"]}]}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	mgr := NewManager(filepath.Join(dir, "rulesets"), storage.NewDomainStore(dir))
	mgr.SingBoxBin = filepath.Join(dir, "checker")
	if err := os.WriteFile(mgr.SingBoxBin, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}

	item, err := mgr.Save(RuleSetItem{
		Tag:          "custom-cn",
		Format:       "source",
		Action:       "direct",
		URL:          srv.URL + "/cn.srs",
		OutboundMode: "direct_wan",
		Enabled:      true,
	})
	if err != nil {
		t.Fatalf("Save ruleset: %v", err)
	}
	synced, err := mgr.Sync(context.Background(), item.ID, "")
	if err != nil || synced.SHA256 == "" || synced.LocalPath == "" {
		t.Fatalf("Sync failed: synced=%+v err=%v", synced, err)
	}
	if _, err := os.Stat(synced.LocalPath); err != nil {
		t.Fatalf("cached srs missing: %v", err)
	}

	// Verify strict_proxy dead proxy never leaks direct request
	before := hits.Load()
	strictItem, _ := mgr.Save(RuleSetItem{
		Tag:          "strict-rs",
		Format:       "source",
		Action:       "proxy",
		URL:          srv.URL + "/strict.srs",
		OutboundMode: "strict_proxy",
		Enabled:      true,
	})
	if _, err := mgr.Sync(context.Background(), strictItem.ID, "http://127.0.0.1:19997"); err == nil {
		t.Fatalf("expected dead strict_proxy to fail closed")
	}
	if hits.Load() != before {
		t.Fatalf("strict_proxy leaked request to direct server")
	}
}

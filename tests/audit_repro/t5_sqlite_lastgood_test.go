//go:build audit_repro

package audit_repro

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/tx"
)

// TestT5IndependentConfirmationWriteFailure reconstructs Codex Re-Audit Experiment T5 (AUD-P1-001).
// Uses an identity-independent, root-proof POSIX fault: replaces last_good.json with a non-empty
// directory so os.Rename(tmpFile, lastGoodPath) deterministically fails under BOTH root (uid=0)
// and non-root execution. On baseline 57878c3 this test HONESTLY FAILS (exit 1), proving SQLite
// advances to generation=2 while last_good persistence fails and trial remains pending=true
// (until FIX-02 fixes cross-store transactional reconciliation).
func TestT5IndependentConfirmationWriteFailure(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "nexvia.db")
	artDir := filepath.Join(tmp, "last-good")

	cfgStore, err := store.OpenConfigStore(dbPath)
	if err != nil {
		t.Fatalf("open sqlite store: %v", err)
	}
	defer cfgStore.Close()

	baseCfg := domain.BaseConfig{
		Version:  1,
		WANs:     []domain.WANConfig{{Name: "wan0", Interface: "enp1s0", Mode: domain.WANModeDHCP, RouteTable: 101}},
		LANs:     []domain.LANConfig{{Name: "lan0", BridgeName: "br-lan0", CIDR: "192.168.10.1/24", Members: []string{"enp2s0"}, IsManagement: true}},
		DNS:      domain.BaseDNSConfig{LocalDomain: "lan", ListenAddrs: []string{"192.168.10.1"}, Upstreams: []domain.UpstreamDNS{{Name: "ali", Address: "223.5.5.5", Port: 853, DoT: true, TLSName: "dns.alidns.com", IsPrimary: true}}},
		Security: domain.SecurityConfig{WANDefaultDrop: true},
	}
	v1, err := cfgStore.CommitConfig(0, "t5-seed-v1", baseCfg)
	if err != nil {
		t.Fatalf("commit v1: %v", err)
	}
	baseCfg.Version = v1
	artStore := store.ArtifactStore{Dir: artDir}
	if _, err := artStore.SaveLastGood(baseCfg); err != nil {
		t.Fatalf("save initial last-good v1: %v", err)
	}

	coord := tx.NewTrialCoordinator(artStore)
	candCfg := baseCfg
	candCfg.LANs = []domain.LANConfig{{Name: "lan0", BridgeName: "br-lan0", CIDR: "192.168.20.1/24", Members: []string{"enp2s0"}, IsManagement: true}}
	sha, err := coord.BeginTrialWithVersion("t5-trial-v2", "192.168.10.1", v1, 120*time.Second, candCfg)
	if err != nil {
		t.Fatalf("begin trial: %v", err)
	}

	// Identity-independent fault injection (works identically for root uid=0 and non-root):
	// replacing last_good.json with a non-empty directory guarantees os.Rename fails with EISDIR/file exists.
	lgPath := artStore.LastGoodPath()
	origLG, err := os.ReadFile(lgPath)
	if err != nil {
		t.Fatalf("read initial last_good.json: %v", err)
	}
	if err := os.Remove(lgPath); err != nil {
		t.Fatalf("remove last_good.json for fault injection: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(lgPath, "blocker"), 0o755); err != nil {
		t.Fatalf("create blocker dir at last_good.json: %v", err)
	}

	_, confirmErr := coord.ConfirmAtomicVersioned("t5-trial-v2", "192.168.10.1", sha, true, func(c domain.BaseConfig) (int64, error) {
		return cfgStore.CommitConfig(v1, "t5-op-v2", c)
	})

	// Restore original v1 last_good.json after fault injection so post-fault state can be inspected cleanly
	_ = os.RemoveAll(lgPath)
	_ = os.WriteFile(lgPath, origLG, 0o600)

	if confirmErr == nil {
		t.Fatalf("expected ConfirmAtomicVersioned to fail when last_good.json rename is blocked")
	}
	if !strings.Contains(confirmErr.Error(), "persist last_good failed") {
		t.Fatalf("unexpected confirmation error (must come from persist last_good): %v", confirmErr)
	}

	curCfg, err := cfgStore.CurrentConfig()
	if err != nil {
		t.Fatalf("load current sqlite config: %v", err)
	}
	lg, err := artStore.LoadVerifiedLastGood()
	if err != nil {
		t.Fatalf("load last-good: %v", err)
	}
	pending := coord.IsTrialPending()

	// Strict invariant (AUD-P1-001): failed confirmation MUST NOT leave SQLite at gen 2 while last-good stays at gen 1!
	if curCfg.Version != lg.Config.Version {
		t.Fatalf("T5 AUD-P1-001 REPRODUCED: confirmation rejected (%v); database generation=%d previous=%d pending=%v",
			confirmErr, curCfg.Version, lg.Config.Version, pending)
	}
}

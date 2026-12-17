//go:build audit_repro

package audit_repro

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/tx"
)

// TestT5IndependentConfirmationWriteFailure reconstructs Codex Re-Audit Experiment T5 (AUD-P1-001):
// Real SQLite store commits gen 1 & valid candidate, then last_good.json atomic write is blocked
// before calling ConfirmAtomicVersioned. If confirmation fails, SQLite generation MUST NOT diverge
// from last_good.json. On baseline 57878c3 this test HONESTLY FAILS (proving AUD-P1-001 is open
// until FIX-02 fixes cross-store transactional reconciliation).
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
		Version: 1,
		WANs:    []domain.WANConfig{{Name: "wan0", Interface: "enp1s0", Mode: domain.WANModeDHCP, RouteTable: 101}},
		LANs:    []domain.LANConfig{{Name: "lan0", BridgeName: "br-lan0", CIDR: "192.168.10.1/24", Members: []string{"enp2s0"}, IsManagement: true}},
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

	// Inject atomic write failure on last_good.json by making artDir read-only (0500)
	if err := os.Chmod(artDir, 0o500); err != nil {
		t.Fatalf("chmod artDir read-only: %v", err)
	}
	defer os.Chmod(artDir, 0o750)

	_, confirmErr := coord.ConfirmAtomicVersioned("t5-trial-v2", "192.168.10.1", sha, true, func(c domain.BaseConfig) (int64, error) {
		return cfgStore.CommitConfig(v1, "t5-op-v2", c)
	})
	_ = os.Chmod(artDir, 0o750)

	if confirmErr == nil {
		t.Fatalf("expected ConfirmAtomicVersioned to fail when last_good.json write is blocked")
	}

	curCfg, err := cfgStore.CurrentConfig()
	if err != nil {
		t.Fatalf("load current sqlite config: %v", err)
	}
	curVer := curCfg.Version
	lg, err := artStore.LoadVerifiedLastGood()
	if err != nil {
		t.Fatalf("load last-good: %v", err)
	}
	pending := coord.IsTrialPending()

	// Strict invariant (AUD-P1-001): failed confirmation MUST NOT leave SQLite at gen 2 while last-good stays at gen 1!
	if curVer != lg.Config.Version {
		t.Fatalf("T5 AUD-P1-001 REPRODUCED: confirmation rejected (%v); database generation=%d previous=%d pending=%v",
			confirmErr, curVer, lg.Config.Version, pending)
	}
}

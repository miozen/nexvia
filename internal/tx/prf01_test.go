package tx

import (
	"os"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
)

func sampleCfg(ver int64, cidr string) domain.BaseConfig {
	return domain.BaseConfig{
		Version: ver,
		LANs: []domain.LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", Members: []string{"eth0"}, CIDR: cidr, IsManagement: true},
		},
		Security: domain.SecurityConfig{WANDefaultDrop: true},
		DNS: domain.BaseDNSConfig{
			LocalDomain: "lan",
			ListenAddrs: []string{"10.10.10.1"},
			Upstreams:   []domain.UpstreamDNS{{Name: "dot1", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com"}},
		},
	}
}

// TestA02ConfirmAtomicOrderAndSHA256Guard verifies A02:
// 1. ConfirmAtomic rejects mismatched candidate_sha256.
// 2. ConfirmAtomic invokes commitFn INSIDE flock BEFORE deleting trial_unconfirmed.json.
func TestA02ConfirmAtomicOrderAndSHA256Guard(t *testing.T) {
	dir := t.TempDir()
	arts := store.ArtifactStore{Dir: dir}
	if _, err := arts.SaveLastGood(sampleCfg(1, "10.10.10.1/24")); err != nil {
		t.Fatal(err)
	}
	tc := NewTrialCoordinator(arts)
	cand := sampleCfg(2, "10.20.30.1/24")

	candSHA, err := tc.BeginTrialWithVersion("t-atomic", "10.20.30.1:443", 1, 120*time.Second, cand)
	if err != nil {
		t.Fatalf("BeginTrialWithVersion: %v", err)
	}

	if _, err := tc.ConfirmAtomic("t-atomic", "10.20.30.1:443", "deadbeef", true, func(domain.BaseConfig) error { return nil }); err == nil {
		t.Fatalf("expected error on candidate_sha256 mismatch")
	}
	if _, err := os.Stat(arts.TrialMarkerPath()); err != nil {
		t.Fatalf("trial marker should still exist after rejected confirm: %v", err)
	}

	markerSeenDuringCommit := false
	committed, err := tc.ConfirmAtomic("t-atomic", "10.20.30.1:443", candSHA, true, func(c domain.BaseConfig) error {
		if _, statErr := os.Stat(arts.TrialMarkerPath()); statErr == nil {
			markerSeenDuringCommit = true
		}
		if c.LANs[0].CIDR != "10.20.30.1/24" {
			t.Fatalf("commitFn received wrong candidate CIDR: %s", c.LANs[0].CIDR)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("ConfirmAtomic failed: %v", err)
	}
	if !markerSeenDuringCommit {
		t.Fatalf("A02 violation: trial marker was deleted BEFORE commitFn ran")
	}
	if committed.LANs[0].CIDR != "10.20.30.1/24" {
		t.Fatalf("unexpected committed config CIDR: %s", committed.LANs[0].CIDR)
	}
	if _, err := os.Stat(arts.TrialMarkerPath()); !os.IsNotExist(err) {
		t.Fatalf("trial marker should be removed after ConfirmAtomic succeeds")
	}
}

// TestA02ReconcileWithApplyRestoresLastGood verifies A02/A06:
// ReconcileWithApply restores verified last_good via applyFn BEFORE removing trial_unconfirmed.json.
func TestA02ReconcileWithApplyRestoresLastGood(t *testing.T) {
	dir := t.TempDir()
	arts := store.ArtifactStore{Dir: dir}
	if _, err := arts.SaveLastGood(sampleCfg(1, "10.10.10.1/24")); err != nil {
		t.Fatal(err)
	}
	tc := NewTrialCoordinator(arts)
	if _, err := tc.BeginTrialWithVersion("t-rec", "10.20.30.1:443", 1, 120*time.Second, sampleCfg(2, "10.20.30.1/24")); err != nil {
		t.Fatal(err)
	}
	markerSeenDuringRollback := false
	restored, env, err := ReconcileWithApply(arts, func(c domain.BaseConfig) error {
		if _, statErr := os.Stat(arts.TrialMarkerPath()); statErr == nil {
			markerSeenDuringRollback = true
		}
		if c.LANs[0].CIDR != "10.10.10.1/24" {
			t.Fatalf("expected last_good CIDR 10.10.10.1/24, got %s", c.LANs[0].CIDR)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("ReconcileWithApply failed: %v", err)
	}
	if !restored || !markerSeenDuringRollback || env.Config.Version != 1 {
		t.Fatalf("unexpected reconcile result: restored=%v markerSeen=%v ver=%d", restored, markerSeenDuringRollback, env.Config.Version)
	}
	if _, err := os.Stat(arts.TrialMarkerPath()); !os.IsNotExist(err) {
		t.Fatalf("trial marker should be removed after successful rollback")
	}
}

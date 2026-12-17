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

// TestA02ConfirmSHA256Guard verifies that a trial cannot commit a substituted candidate.
func TestA02ConfirmSHA256Guard(t *testing.T) {
	arts, db, _, cand := configFixture(t)
	tc := NewTrialCoordinator(arts)
	candSHA, err := tc.BeginTrialWithVersion("t-atomic", "10.20.30.1:443", 1, 120*time.Second, cand)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tc.ConfirmConfig(db, "t-atomic", "10.20.30.1:443", "deadbeef", "wrong", 1, true, nil); err == nil {
		t.Fatal("expected error on candidate_sha256 mismatch")
	}
	if !tc.IsTrialPending() {
		t.Fatal("trial marker should still exist after rejected confirm")
	}
	committed, err := tc.ConfirmConfig(db, "t-atomic", "10.20.30.1:443", candSHA, "ok", 1, true, nil)
	if err != nil || committed.Config.LANs[0].CIDR != cand.LANs[0].CIDR {
		t.Fatalf("wrong config committed: %v", err)
	}
	assertConfigVersion(t, arts, db, 2)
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

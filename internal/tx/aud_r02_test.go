package tx

import (
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
)

func TestAUDP1001TrialPendingExclusionAndVersionedLastGood(t *testing.T) {
	art := store.ArtifactStore{Dir: t.TempDir()}
	cfg := domain.BaseConfig{Version: 1}
	if _, err := art.SaveLastGood(cfg); err != nil {
		t.Fatal(err)
	}

	tc := NewTrialCoordinator(art)
	if tc.IsTrialPending() {
		t.Fatalf("expected no trial pending initially")
	}

	next := cfg
	next.System.Hostname = "nexvia-trial"
	sha, err := tc.BeginTrialWithVersion("trial-1", "10.10.10.1", 1, 30*time.Second, next)
	if err != nil {
		t.Fatalf("BeginTrialWithVersion failed: %v", err)
	}
	if !tc.IsTrialPending() {
		t.Fatalf("expected IsTrialPending=true while trial is active")
	}

	// ConfirmAtomicVersioned MUST stamp committed SQLite version (2) onto last_good.json
	committed, err := tc.ConfirmAtomicVersioned("trial-1", "10.10.10.1", sha, true, func(c domain.BaseConfig) (int64, error) {
		return 2, nil
	})
	if err != nil {
		t.Fatalf("ConfirmAtomicVersioned failed: %v", err)
	}
	if committed.Version != 2 {
		t.Fatalf("expected committed.Version=2, got %d", committed.Version)
	}
	lg, err := art.LoadVerifiedLastGood()
	if err != nil {
		t.Fatal(err)
	}
	if lg.Config.Version != 2 {
		t.Fatalf("AUD-P1-001 violation: last_good.json version diverged from SQLite (want 2, got %d)", lg.Config.Version)
	}
	if tc.IsTrialPending() {
		t.Fatalf("expected IsTrialPending=false after confirmation")
	}
}

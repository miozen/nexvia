package tx

import (
	"testing"
	"time"
)

func TestAUDP1001TrialPendingExclusionAndVersionedLastGood(t *testing.T) {
	art, db, _, next := configFixture(t)

	tc := NewTrialCoordinator(art)
	if tc.IsTrialPending() {
		t.Fatalf("expected no trial pending initially")
	}

	next.System.Hostname = "nexvia-trial"
	sha, err := tc.BeginTrialWithVersion("trial-1", "10.10.10.1", 1, 30*time.Second, next)
	if err != nil {
		t.Fatalf("BeginTrialWithVersion failed: %v", err)
	}
	if !tc.IsTrialPending() {
		t.Fatalf("expected IsTrialPending=true while trial is active")
	}

	committed, err := tc.ConfirmConfig(db, "trial-1", "10.10.10.1", sha, "confirm-v2", 1, true, nil)
	if err != nil {
		t.Fatalf("ConfirmConfig failed: %v", err)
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

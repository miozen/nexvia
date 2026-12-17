package tx

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
)

func TestRunStagedScopedRollback(t *testing.T) {
	var log []string
	status, err := RunStaged(context.Background(), []Step{
		{
			Name:     "step1_net",
			Apply:    func(ctx context.Context) error { log = append(log, "apply1"); return nil },
			Rollback: func(ctx context.Context) error { log = append(log, "rb1"); return nil },
		},
		{
			Name:  "step2_nft",
			Apply: func(ctx context.Context) error { log = append(log, "apply2_fail"); return errors.New("syntax") },
		},
	})
	if status != StatusRolledBack || err == nil {
		t.Fatalf("expected rolled back, got %s err=%v", status, err)
	}
	if len(log) != 3 || log[2] != "rb1" {
		t.Fatalf("expected scoped rollback of step1 only, got %v", log)
	}
}

func TestTrialCoordinatorAuthAndBootReconcile(t *testing.T) {
	art := store.ArtifactStore{Dir: t.TempDir()}
	base := domain.BaseConfig{Version: 1}
	if _, err := art.SaveLastGood(base); err != nil {
		t.Fatal(err)
	}

	tc := NewTrialCoordinator(art)
	cand := domain.BaseConfig{Version: 2}
	if err := tc.BeginTrial("tr-1", "10.20.10.2", 5*time.Second, cand); err != nil {
		t.Fatalf("begin trial: %v", err)
	}

	// Unauthenticated or wrong-entry confirmation MUST be rejected
	if _, err := tc.ConfirmConfig(nil, "tr-1", "10.20.10.1", "", "", 0, true, nil); err == nil {
		t.Fatal("expected old-entry confirmation to be rejected")
	}
	if _, err := tc.ConfirmConfig(nil, "tr-1", "10.20.10.2", "", "", 0, false, nil); err == nil {
		t.Fatal("expected unauthenticated confirmation to be rejected")
	}

	// Simulate crash / power loss before confirmation -> boot reconciler restores v1
	restored, env, err := ReconcileUnconfirmedOnBoot(art)
	if err != nil || !restored || env.Version != 1 {
		t.Fatalf("expected boot reconcile restore v1, got restored=%v ver=%d err=%v", restored, env.Version, err)
	}
}

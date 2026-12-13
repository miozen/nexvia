// Package tx implements Nexvia's cross-resource staged transaction coordinator
// and monotonic 120s high-risk management trial-apply state machine (T02-13, T04-08..11).
package tx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
)

// CommitStatus faithfully distinguishes COMMITTED, ROLLED_BACK, TRIAL_PENDING, and UNKNOWN.
type CommitStatus string

const (
	StatusCommitted    CommitStatus = "COMMITTED"
	StatusRolledBack   CommitStatus = "ROLLED_BACK"
	StatusTrialPending CommitStatus = "TRIAL_PENDING"
	StatusUnknown      CommitStatus = "UNKNOWN"
)

// Step represents one ordered resource apply unit with its scoped rollback action.
type Step struct {
	Name     string
	Apply    func(ctx context.Context) error
	Rollback func(ctx context.Context) error
}

// RunStaged executes steps in order. If step k fails, ONLY steps k-1..0 are
// rolled back in reverse order (zero global flush, unrelated resources untouched).
func RunStaged(ctx context.Context, steps []Step) (CommitStatus, error) {
	applied := make([]Step, 0, len(steps))
	for _, st := range steps {
		if err := st.Apply(ctx); err != nil {
			for i := len(applied) - 1; i >= 0; i-- {
				if applied[i].Rollback != nil {
					_ = applied[i].Rollback(ctx)
				}
			}
			return StatusRolledBack, fmt.Errorf("step %q failed (scoped rollback executed): %w", st.Name, err)
		}
		applied = append(applied, st)
	}
	return StatusCommitted, nil
}

// TrialMarker is persisted on disk BEFORE applying a high-risk management change so
// an independent supervisor (nexvia-rescue) or boot reconciler can roll back even if
// Web/API/DB crashes or power is lost.
type TrialMarker struct {
	TrialID        string `json:"trial_id"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	ArmedUTC       string `json:"armed_utc"`
	ExpectedEntry  string `json:"expected_entry"` // New management address requiring fresh re-auth
}

// TrialCoordinator arbitrates confirm vs timeout under a single mutex using monotonic time.
type TrialCoordinator struct {
	mu        sync.Mutex
	artifacts store.ArtifactStore
	active    *TrialMarker
	armedAt   time.Time
	timeout   time.Duration
}

func NewTrialCoordinator(artifacts store.ArtifactStore) *TrialCoordinator {
	return &TrialCoordinator{artifacts: artifacts}
}

// BeginTrial persists the unconfirmed trial marker BEFORE applying the candidate config.
func (tc *TrialCoordinator) BeginTrial(trialID, expectedEntry string, timeout time.Duration, candidate domain.BaseConfig) error {
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.active != nil {
		return errors.New("another trial-apply is already pending")
	}
	m := TrialMarker{
		TrialID:        trialID,
		TimeoutSeconds: int(timeout.Seconds()),
		ArmedUTC:       time.Now().UTC().Format(time.RFC3339),
		ExpectedEntry:  expectedEntry,
	}
	mb, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if _, err := tc.artifacts.SaveCandidate(candidate); err != nil {
		return err
	}
	if err := store.AtomicWriteFile(tc.artifacts.TrialMarkerPath(), mb, 0o600); err != nil {
		return err
	}
	if _, err := tc.artifacts.SaveApplied(candidate); err != nil {
		return err
	}
	tc.active = &m
	tc.armedAt = time.Now() // Go time.Now() carries CLOCK_MONOTONIC reading
	tc.timeout = timeout
	return nil
}

// Confirm requires matching trialID, authenticated new entry, and unexpired monotonic window.
func (tc *TrialCoordinator) Confirm(trialID, authEntry string, authenticated bool, cfg domain.BaseConfig) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.active == nil || tc.active.TrialID != trialID {
		return errors.New("no matching pending trial")
	}
	if !authenticated || authEntry != tc.active.ExpectedEntry {
		return errors.New("confirmation requires fresh authentication from the new management entry")
	}
	if time.Since(tc.armedAt) > tc.timeout {
		return errors.New("trial window expired; rollback required")
	}
	if _, err := tc.artifacts.SaveLastGood(cfg); err != nil {
		return err
	}
	_ = os.Remove(tc.artifacts.TrialMarkerPath())
	tc.active = nil
	return nil
}

// CancelTrial aborts a pending trial when live system application fails before
// the trial window is entered, leaving last_good untouched.
func (tc *TrialCoordinator) CancelTrial(trialID string) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.active != nil && tc.active.TrialID == trialID {
		tc.active = nil
	}
	_ = os.Remove(tc.artifacts.TrialMarkerPath())
}

// ReconcileUnconfirmedOnBoot checks for a leftover trial_unconfirmed.json marker after
// crash or power loss and restores verified last_good.json without ever auto-confirming.
func ReconcileUnconfirmedOnBoot(artifacts store.ArtifactStore) (restored bool, env store.ArtifactEnvelope, err error) {
	return ReconcileWithApply(artifacts, nil)
}

// ReconcileWithApply checks for an unconfirmed trial marker, verifies last_good.json,
// executes applyFn (if provided) to restore real Linux system configuration BEFORE
// clearing the trial marker, and updates applied/active state.
func ReconcileWithApply(artifacts store.ArtifactStore, applyFn func(domain.BaseConfig) error) (restored bool, env store.ArtifactEnvelope, err error) {
	if _, statErr := os.Stat(artifacts.TrialMarkerPath()); os.IsNotExist(statErr) {
		return false, store.ArtifactEnvelope{}, nil
	}
	env, err = artifacts.LoadVerifiedLastGood()
	if err != nil {
		return false, store.ArtifactEnvelope{}, err
	}
	if applyFn != nil {
		if err := applyFn(env.Config); err != nil {
			return false, store.ArtifactEnvelope{}, fmt.Errorf("rollback system apply failed: %w", err)
		}
	}
	b, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return false, store.ArtifactEnvelope{}, err
	}
	if err := store.AtomicWriteFile(artifacts.AppliedPath(), b, 0o600); err != nil {
		return false, store.ArtifactEnvelope{}, err
	}
	if err := store.AtomicWriteFile(artifacts.ActivePath(), b, 0o600); err != nil {
		return false, store.ArtifactEnvelope{}, err
	}
	_ = os.Remove(artifacts.TrialMarkerPath())
	return true, env, nil
}

// Package tx implements Nexvia's cross-resource staged transaction coordinator
// and monotonic 120s high-risk management trial-apply state machine (T02-13, T04-08..11).
package tx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/unix"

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
	TrialID         string `json:"trial_id"`
	TimeoutSeconds  int    `json:"timeout_seconds"`
	ArmedUTC        string `json:"armed_utc"`
	ExpectedEntry   string `json:"expected_entry"` // New management address requiring fresh re-auth
	CandidateSHA256 string `json:"candidate_sha256,omitempty"`
	ExpectedVersion int64  `json:"expected_version,omitempty"`
}

func withTrialLock(dir string, fn func() error) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	lockPath := filepath.Join(dir, "trial.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open trial lock: %w", err)
	}
	defer f.Close()
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		return fmt.Errorf("acquire trial flock: %w", err)
	}
	defer unix.Flock(int(f.Fd()), unix.LOCK_UN)
	return fn()
}

// TrialCoordinator arbitrates confirm vs timeout under both in-process mutex and cross-process flock (A02).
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

// syncActiveWithDiskLocked releases stale in-memory active state if an external watchdog already rolled back.
func (tc *TrialCoordinator) syncActiveWithDiskLocked() {
	if _, err := os.Stat(tc.artifacts.TrialMarkerPath()); os.IsNotExist(err) {
		tc.active = nil
	}
}

// BeginTrial persists candidate + unconfirmed trial marker BEFORE applying the candidate config (A02).
func (tc *TrialCoordinator) BeginTrial(trialID, expectedEntry string, timeout time.Duration, candidate domain.BaseConfig) error {
	_, err := tc.BeginTrialWithVersion(trialID, expectedEntry, 0, timeout, candidate)
	return err
}

// BeginTrialWithVersion persists candidate + marker under cross-process flock and returns candidate SHA256.
func (tc *TrialCoordinator) BeginTrialWithVersion(trialID, expectedEntry string, expectedVersion int64, timeout time.Duration, candidate domain.BaseConfig) (string, error) {
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	tc.mu.Lock()
	defer tc.mu.Unlock()
	var candSHA string
	err := withTrialLock(tc.artifacts.Dir, func() error {
		if err := RequireNoConfigRecovery(tc.artifacts); err != nil {
			return err
		}
		tc.syncActiveWithDiskLocked()
		if tc.active != nil {
			return errors.New("another trial-apply is already pending")
		}
		if _, err := os.Stat(tc.artifacts.TrialMarkerPath()); err == nil {
			return errors.New("another trial-apply marker is already pending on disk")
		}
		env, err := tc.artifacts.SaveCandidate(candidate)
		if err != nil {
			return err
		}
		candSHA = env.SHA256
		m := TrialMarker{
			TrialID:         trialID,
			TimeoutSeconds:  int(timeout.Seconds()),
			ArmedUTC:        time.Now().UTC().Format(time.RFC3339),
			ExpectedEntry:   expectedEntry,
			CandidateSHA256: env.SHA256,
			ExpectedVersion: expectedVersion,
		}
		mb, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			return err
		}
		if err := store.AtomicWriteFile(tc.artifacts.TrialMarkerPath(), mb, 0o600); err != nil {
			return err
		}
		tc.active = &m
		tc.armedAt = time.Now() // CLOCK_MONOTONIC
		tc.timeout = timeout
		return nil
	})
	return candSHA, err
}

// IsTrialPending returns true if an unconfirmed trial marker currently exists (AUD-P1-001 mutual exclusion).
func (tc *TrialCoordinator) IsTrialPending() bool {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.syncActiveWithDiskLocked()
	if tc.active != nil {
		return true
	}
	_, err := os.Lstat(tc.artifacts.TrialMarkerPath())
	return !os.IsNotExist(err)
}

func (tc *TrialCoordinator) withVerifiedTrial(trialID, authEntry, expectedSHA string, authenticated bool, commit func(TrialMarker, domain.BaseConfig) error) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return withTrialLock(tc.artifacts.Dir, func() error {
		if err := RequireNoConfigRecovery(tc.artifacts); err != nil {
			return err
		}
		tc.syncActiveWithDiskLocked()
		if tc.active == nil || tc.active.TrialID != trialID {
			return errors.New("no matching pending trial (may have already timed out and rolled back)")
		}
		if !authenticated || authEntry != tc.active.ExpectedEntry {
			return errors.New("confirmation requires fresh authentication from the new management entry")
		}
		if time.Since(tc.armedAt) > tc.timeout {
			return errors.New("trial window expired; rollback required")
		}
		if expectedSHA != "" && tc.active.CandidateSHA256 != "" && expectedSHA != tc.active.CandidateSHA256 {
			return errors.New("candidate sha256 mismatch")
		}
		candEnv, err := tc.artifacts.LoadVerifiedCandidate()
		if err != nil {
			return fmt.Errorf("read verified candidate: %w", err)
		}
		if tc.active.CandidateSHA256 != "" && candEnv.SHA256 != tc.active.CandidateSHA256 {
			return errors.New("disk candidate sha256 tampered or mismatched")
		}
		err = commit(*tc.active, candEnv.Config)
		tc.syncActiveWithDiskLocked()
		return err
	})
}

// CancelTrial aborts a pending trial when live system application or watchdog arming fails,
// leaving last_good untouched.
func (tc *TrialCoordinator) CancelTrial(trialID string) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return withTrialLock(tc.artifacts.Dir, func() error {
		tc.syncActiveWithDiskLocked()
		if tc.active == nil || tc.active.TrialID != trialID {
			return errors.New("no matching trial to cancel")
		}
		if err := removeState(tc.artifacts.TrialMarkerPath()); err != nil {
			return err
		}
		tc.active = nil
		return nil
	})
}

// ReconcileUnconfirmedOnBoot checks for a leftover trial_unconfirmed.json marker after
// crash or power loss and restores verified last_good.json without ever auto-confirming.
func ReconcileUnconfirmedOnBoot(artifacts store.ArtifactStore) (restored bool, env store.ArtifactEnvelope, err error) {
	return ReconcileWithApply(artifacts, nil)
}

// ReconcileWithApply arbitrates rollback under cross-process flock, verifies last_good.json,
// executes applyFn (if provided) to restore real Linux system configuration BEFORE
// clearing the trial marker, and updates applied/active state.
func ReconcileWithApply(artifacts store.ArtifactStore, applyFn func(domain.BaseConfig) error) (bool, store.ArtifactEnvelope, error) {
	return ReconcileTrialWithApply(artifacts, "", applyFn)
}

// ReconcileTrialWithApply restricts timer-triggered recovery to the trial that
// armed the timer. A delayed old watchdog must never roll back a newer trial.
func ReconcileTrialWithApply(artifacts store.ArtifactStore, trialID string, applyFn func(domain.BaseConfig) error) (restored bool, env store.ArtifactEnvelope, err error) {
	lockErr := withTrialLock(artifacts.Dir, func() error {
		if trialID != "" {
			blob, err := os.ReadFile(artifacts.TrialMarkerPath())
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			var marker TrialMarker
			if err := json.Unmarshal(blob, &marker); err != nil {
				return err
			}
			if marker.TrialID != trialID {
				return nil
			}
		}
		if _, flagErr := os.Lstat(filepath.Join(artifacts.Dir, "manual_emergency.flag")); !os.IsNotExist(flagErr) {
			return errors.Join(ErrConfigRecoveryRequired, errors.New("manual emergency mode is active or could not be read"), flagErr)
		}
		if pending, journalErr := readCommit(artifacts); journalErr == nil {
			db, openErr := store.OpenConfigStore(filepath.Join(filepath.Dir(artifacts.Dir), "config.db"))
			if openErr != nil {
				return errors.Join(ErrConfigRecoveryRequired, openErr)
			}
			defer db.Close()
			env, err = settleCommit(artifacts, db, pending, applyFn)
			restored = err == nil
			if err != nil {
				return errors.Join(ErrConfigRecoveryRequired, err)
			}
			return nil
		} else if !os.IsNotExist(journalErr) {
			return errors.Join(ErrConfigRecoveryRequired, journalErr)
		}
		if _, statErr := os.Stat(artifacts.TrialMarkerPath()); os.IsNotExist(statErr) {
			return nil
		}
		loaded, lErr := artifacts.LoadVerifiedLastGood()
		if lErr != nil {
			return lErr
		}
		if applyFn != nil {
			if aErr := applyFn(loaded.Config); aErr != nil {
				return fmt.Errorf("rollback system apply failed: %w", aErr)
			}
		}
		b, mErr := json.MarshalIndent(loaded, "", "  ")
		if mErr != nil {
			return mErr
		}
		if wErr := store.AtomicWriteFile(artifacts.AppliedPath(), b, 0o600); wErr != nil {
			return wErr
		}
		if wErr := store.AtomicWriteFile(artifacts.ActivePath(), b, 0o600); wErr != nil {
			return wErr
		}
		if rErr := removeState(artifacts.TrialMarkerPath()); rErr != nil {
			return rErr
		}
		restored = true
		env = loaded
		return nil
	})
	return restored, env, lockErr
}

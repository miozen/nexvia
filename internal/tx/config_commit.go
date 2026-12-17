package tx

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
)

// ConfigCommit records both sides of the mutation before applying or promoting
// anything. SQLite is the commit point. Recovery checks the actual version and
// payload before selecting which config to reapply.
type configCommit struct {
	Previous  *domain.BaseConfig `json:"previous,omitempty"`
	Candidate domain.BaseConfig  `json:"candidate"`
	TrialID   string             `json:"trial_id,omitempty"`
}

var ErrConfigRecoveryRequired = errors.New("config_recovery_required")

func journalPath(art store.ArtifactStore) string {
	return filepath.Join(art.Dir, "config-commit.json")
}

func ConfigRecoveryPending(art store.ArtifactStore) bool {
	_, err := os.Lstat(journalPath(art))
	return !os.IsNotExist(err)
}

func RequireNoConfigRecovery(art store.ArtifactStore) error {
	_, err := os.Lstat(journalPath(art))
	if !os.IsNotExist(err) {
		return errors.Join(ErrConfigRecoveryRequired, err)
	}
	if _, err := os.Lstat(filepath.Join(art.Dir, "manual_emergency.flag")); !os.IsNotExist(err) {
		return errors.Join(ErrConfigRecoveryRequired, errors.New("manual emergency mode is active or its state could not be read"), err)
	}
	return nil
}

func readCommit(art store.ArtifactStore) (configCommit, error) {
	var pending configCommit
	blob, err := os.ReadFile(journalPath(art))
	if err != nil {
		return pending, err
	}
	if err = json.Unmarshal(blob, &pending); err != nil {
		return pending, err
	}
	expected := int64(1)
	if pending.Previous != nil {
		if pending.Previous.Version <= 0 {
			return pending, errors.New("invalid prior version in config journal")
		}
		expected = pending.Previous.Version + 1
	}
	if pending.Candidate.Version != expected {
		return pending, errors.New("invalid candidate version in config journal")
	}
	return pending, pending.Candidate.Validate()
}

func equalConfig(a, b domain.BaseConfig) bool {
	left, errA := json.Marshal(a)
	right, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(left) == string(right)
}

// WithRuntimeConfig serializes derived network state with commits, trial
// application and the separate watchdog process. During a trial only the
// verified, actually applied candidate may drive the runtime controller.
func (tc *TrialCoordinator) WithRuntimeConfig(db *store.ConfigStore, expected *domain.BaseConfig, fn func(domain.BaseConfig) error) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return withTrialLock(tc.artifacts.Dir, func() error {
		if err := RequireNoConfigRecovery(tc.artifacts); err != nil {
			return err
		}
		cfg, err := db.CurrentConfig()
		if err != nil {
			return err
		}
		if _, err := os.Stat(tc.artifacts.TrialMarkerPath()); err == nil {
			markerData, err := os.ReadFile(tc.artifacts.TrialMarkerPath())
			if err != nil {
				return err
			}
			var marker TrialMarker
			if err := json.Unmarshal(markerData, &marker); err != nil {
				return err
			}
			candidate, err := tc.artifacts.LoadVerifiedCandidate()
			if err != nil {
				return err
			}
			applied, err := tc.artifacts.LoadVerifiedApplied()
			if err != nil {
				return err
			}
			if marker.CandidateSHA256 != candidate.SHA256 || candidate.SHA256 != applied.SHA256 {
				return errors.New("trial candidate not yet applied")
			}
			cfg = candidate.Config
		} else if !os.IsNotExist(err) {
			return err
		}
		if expected != nil && !equalConfig(cfg, *expected) {
			return errors.New("runtime configuration changed during probe")
		}
		return fn(cfg)
	})
}

// removeState synchronizes the removal so a completed rollback never exposes a
// reappeared trial marker without its journal after a power cut.
func removeState(path string) error {
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func settleCommit(art store.ArtifactStore, db *store.ConfigStore, pending configCommit, apply func(domain.BaseConfig) error) (store.ArtifactEnvelope, error) {
	current, err := db.CurrentConfig()
	switch {
	case errors.Is(err, store.ErrNotFound) && pending.Previous == nil:
		// There was no configuration to roll back to. Preserve the journal
		// for an explicit retry of the exact first-boot request.
		return store.ArtifactEnvelope{}, errors.New("no prior configuration; retry the identical initial configuration from the local management entry")
	case err != nil:
		return store.ArtifactEnvelope{}, err
	case equalConfig(current, pending.Candidate):
	case pending.Previous != nil && equalConfig(current, *pending.Previous):
	default:
		return store.ArtifactEnvelope{}, fmt.Errorf("SQLite generation %d does not match either journal configuration", current.Version)
	}
	if apply == nil {
		return store.ArtifactEnvelope{}, errors.New("Linux apply callback is required for persistent config recovery")
	}
	if err := apply(current); err != nil {
		return store.ArtifactEnvelope{}, fmt.Errorf("reapply SQLite generation %d: %w", current.Version, err)
	}
	return finishCommit(art, current, pending.TrialID)
}

func finishCommit(art store.ArtifactStore, cfg domain.BaseConfig, trialID string) (store.ArtifactEnvelope, error) {
	env, err := art.SaveLastGood(cfg)
	if err != nil {
		return env, fmt.Errorf("persist last_good failed: %w", err)
	}
	return env, clearCommit(art, trialID)
}

func clearCommit(art store.ArtifactStore, trialID string) error {
	if trialID != "" {
		if err := removeState(art.TrialMarkerPath()); err != nil {
			return fmt.Errorf("clear trial marker: %w", err)
		}
	}
	return removeState(journalPath(art))
}

func (tc *TrialCoordinator) runConfigCommit(db *store.ConfigStore, expected int64, opID, trialID string, cfg domain.BaseConfig, apply, recoverApply func(domain.BaseConfig) error) (store.ArtifactEnvelope, error) {
	var pending configCommit
	cfg.Version = expected + 1
	if err := cfg.Validate(); err != nil {
		return store.ArtifactEnvelope{}, err
	}
	if err := RequireNoConfigRecovery(tc.artifacts); err != nil {
		// The fresh bootstrap may have no pre-existing SQLite configuration.
		// After the operator corrects the failure, allow only the exact same
		// initial request to continue. Respect manual emergency independently.
		prior, readErr := readCommit(tc.artifacts)
		_, currentErr := db.CurrentConfig()
		_, emergencyErr := os.Lstat(filepath.Join(tc.artifacts.Dir, "manual_emergency.flag"))
		if expected != 0 || trialID != "" || !os.IsNotExist(emergencyErr) || !errors.Is(currentErr, store.ErrNotFound) ||
			readErr != nil || prior.Previous != nil || prior.TrialID != "" || !equalConfig(prior.Candidate, cfg) {
			return store.ArtifactEnvelope{}, err
		}
	}
	repeat, version, err := db.CheckVersionAndIdempotency(expected, opID)
	if err != nil {
		return store.ArtifactEnvelope{}, err
	}
	if repeat {
		if trialID != "" {
			return store.ArtifactEnvelope{}, errors.New("conflict: trial confirmation operation was already committed")
		}
		env, loadErr := tc.artifacts.LoadVerifiedLastGood()
		if loadErr != nil || env.Version != version {
			return store.ArtifactEnvelope{}, errors.Join(ErrConfigRecoveryRequired, loadErr)
		}
		return env, nil
	}
	if current, err := db.CurrentConfig(); err == nil {
		if current.Version != expected {
			return store.ArtifactEnvelope{}, store.ErrVersionConflict
		}
		pending.Previous = &current
	} else if !errors.Is(err, store.ErrNotFound) || expected != 0 {
		return store.ArtifactEnvelope{}, err
	}
	pending.Candidate, pending.TrialID = cfg, trialID
	blob, err := json.Marshal(pending)
	if err != nil {
		return store.ArtifactEnvelope{}, err
	}
	if err := store.AtomicWriteFile(journalPath(tc.artifacts), blob, 0o600); err != nil {
		return store.ArtifactEnvelope{}, fmt.Errorf("persist config journal: %w", err)
	}

	onFailure := func(cause error) (store.ArtifactEnvelope, error) {
		if _, err := settleCommit(tc.artifacts, db, pending, recoverApply); err != nil {
			return store.ArtifactEnvelope{}, errors.Join(cause, ErrConfigRecoveryRequired, err)
		}
		return store.ArtifactEnvelope{}, cause
	}
	if trialID == "" {
		if _, err := tc.artifacts.SaveCandidate(cfg); err != nil {
			return onFailure(fmt.Errorf("persist candidate: %w", err))
		}
	}
	if err := apply(cfg); err != nil {
		return onFailure(fmt.Errorf("apply candidate: %w", err))
	}
	// Test filesystem promotion before committing SQLite. Any partial
	// promotion is covered by the journal, including an unsuccessful fsync.
	env, err := tc.artifacts.SaveLastGood(cfg)
	if err != nil {
		return onFailure(fmt.Errorf("persist last_good failed: %w", err))
	}
	ver, err := db.CommitConfig(expected, opID, cfg)
	if err != nil {
		return onFailure(fmt.Errorf("commit SQLite: %w", err))
	}
	if ver != cfg.Version {
		return onFailure(fmt.Errorf("unexpected SQLite generation %d (expected %d)", ver, cfg.Version))
	}
	if err := clearCommit(tc.artifacts, trialID); err != nil {
		return env, errors.Join(ErrConfigRecoveryRequired, err)
	}
	return env, nil
}

// CommitConfig shares the recovery lock with watchdog and trial confirmation.
func (tc *TrialCoordinator) CommitConfig(db *store.ConfigStore, expected int64, opID string, cfg domain.BaseConfig, apply, recoverApply func(domain.BaseConfig) error) (env store.ArtifactEnvelope, err error) {
	err = withTrialLock(tc.artifacts.Dir, func() error {
		if _, err := os.Lstat(tc.artifacts.TrialMarkerPath()); !os.IsNotExist(err) {
			return errors.Join(errors.New("conflict: active trial pending confirmation"), err)
		}
		env, err = tc.runConfigCommit(db, expected, opID, "", cfg, apply, recoverApply)
		return err
	})
	return env, err
}

// ConfirmConfig verifies the persisted trial and its requested generation under
// the same lock as the watchdog before attempting the authoritative commit.
func (tc *TrialCoordinator) ConfirmConfig(db *store.ConfigStore, trialID, entry, sha, opID string, expected int64, authenticated bool, recoverApply func(domain.BaseConfig) error) (env store.ArtifactEnvelope, err error) {
	err = tc.withVerifiedTrial(trialID, entry, sha, authenticated, func(marker TrialMarker, cfg domain.BaseConfig) error {
		if expected != 0 && expected != marker.ExpectedVersion {
			return store.ErrVersionConflict
		}
		env, err = tc.runConfigCommit(db, marker.ExpectedVersion, opID, trialID, cfg, func(domain.BaseConfig) error { return nil }, recoverApply)
		return err
	})
	return env, err
}

// ApplyTrial holds the recovery lock while Linux installs the pending candidate.
func (tc *TrialCoordinator) ApplyTrial(trialID string, apply func() error) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return withTrialLock(tc.artifacts.Dir, func() error {
		tc.syncActiveWithDiskLocked()
		if tc.active == nil || tc.active.TrialID != trialID {
			return errors.New("conflict: trial is no longer pending")
		}
		cand, err := tc.artifacts.LoadVerifiedCandidate()
		if err != nil || cand.SHA256 != tc.active.CandidateSHA256 {
			return errors.Join(errors.New("trial candidate changed before Linux apply"), err)
		}
		if err := apply(); err != nil {
			return err
		}
		_, err = tc.artifacts.SaveApplied(cand.Config)
		return err
	})
}

package tx

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
)

func configFixture(t *testing.T) (store.ArtifactStore, *store.ConfigStore, domain.BaseConfig, domain.BaseConfig) {
	t.Helper()
	dir := t.TempDir()
	art := store.ArtifactStore{Dir: filepath.Join(dir, "last-good")}
	db, err := store.OpenConfigStore(filepath.Join(dir, "config.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	old := sampleCfg(1, "10.10.10.1/24")
	next := sampleCfg(1, "10.10.20.1/24")
	if _, err := db.CommitConfig(0, "seed", old); err != nil {
		t.Fatal(err)
	}
	if _, err := art.SaveLastGood(old); err != nil {
		t.Fatal(err)
	}
	return art, db, old, next
}

func assertConfigVersion(t *testing.T, art store.ArtifactStore, db *store.ConfigStore, want int64) {
	t.Helper()
	cur, err := db.CurrentConfig()
	if err != nil || cur.Version != want {
		t.Fatalf("SQLite generation %d, want %d: %v", cur.Version, want, err)
	}
	lg, err := art.LoadVerifiedLastGood()
	if err != nil || lg.Version != want || !equalConfig(cur, lg.Config) {
		t.Fatalf("last-good generation %d does not match SQLite v%d: %v", lg.Version, want, err)
	}
	if ConfigRecoveryPending(art) || NewTrialCoordinator(art).IsTrialPending() {
		t.Fatal("unexpected unresolved commit or trial")
	}
}

func TestRuntimeConfigFollowsAppliedTrialAndRollback(t *testing.T) {
	art, db, old, next := configFixture(t)
	tc := NewTrialCoordinator(art)
	check := func(want domain.BaseConfig) {
		t.Helper()
		if err := tc.WithRuntimeConfig(db, nil, func(actual domain.BaseConfig) error {
			if !equalConfig(actual, want) {
				t.Fatalf("runtime received wrong configuration: %+v", actual.LANs)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	check(old)
	if _, err := tc.BeginTrialWithVersion("runtime", "10.10.20.1", 1, time.Minute, next); err != nil {
		t.Fatal(err)
	}
	if err := tc.WithRuntimeConfig(db, nil, func(domain.BaseConfig) error { t.Fatal("unapplied trial used by runtime"); return nil }); err == nil {
		t.Fatal("runtime accepted unapplied trial")
	}
	if err := tc.ApplyTrial("runtime", func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	check(next)
	if err := tc.WithRuntimeConfig(db, &old, func(domain.BaseConfig) error { t.Fatal("stale runtime probe applied to trial"); return nil }); err == nil {
		t.Fatal("runtime accepted stale probe")
	}
	if restored, _, err := ReconcileTrialWithApply(art, "runtime", func(domain.BaseConfig) error { return nil }); err != nil || !restored {
		t.Fatalf("watchdog recovery: restored=%v err=%v", restored, err)
	}
	check(old)
}

func TestConfigCommitT5LastGoodRenameAndBootRecovery(t *testing.T) {
	art, db, old, next := configFixture(t)
	tc := NewTrialCoordinator(art)
	sha, err := tc.BeginTrialWithVersion("t5", "10.10.20.1", 1, time.Minute, next)
	if err != nil {
		t.Fatal(err)
	}
	live := old
	apply := func(cfg domain.BaseConfig) error { live = cfg; return nil }
	if err := tc.ApplyTrial("t5", func() error { return apply(next) }); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(art.LastGoodPath()); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(art.LastGoodPath(), "blocker"), 0700); err != nil {
		t.Fatal(err)
	}
	_, err = tc.ConfirmConfig(db, "t5", "10.10.20.1", sha, "confirm", 1, true, apply)
	if !errors.Is(err, ErrConfigRecoveryRequired) || !strings.Contains(err.Error(), "persist last_good failed") {
		t.Fatalf("wanted genuine last-good rename failure with recovery required, got %v", err)
	}
	cur, err := db.CurrentConfig()
	if err != nil || !equalConfig(cur, old) || !equalConfig(live, old) || !ConfigRecoveryPending(art) || !tc.IsTrialPending() {
		t.Fatalf("failure must preserve old SQLite/Linux and durable recovery evidence: generation=%d live=%d pending=%v error=%v", cur.Version, live.Version, tc.IsTrialPending(), err)
	}
	if err := os.RemoveAll(art.LastGoodPath()); err != nil {
		t.Fatal(err)
	}
	restored, _, err := ReconcileWithApply(art, apply)
	if err != nil || !restored || !equalConfig(live, old) {
		t.Fatalf("boot recovery did not restore prior config: restored=%v err=%v", restored, err)
	}
	assertConfigVersion(t, art, db, 1)
	t.Log("T5: last-good rename rejected, SQLite and live state stayed v1; boot recovery rebuilt last-good v1 and removed both markers")
}

func TestConfigCommitSQLiteFailureAndBlockingTrial(t *testing.T) {
	art, db, old, next := configFixture(t)
	tc := NewTrialCoordinator(art)
	live := old
	apply := func(cfg domain.BaseConfig) error { live = cfg; return nil }
	broken, err := sql.Open("sqlite", filepath.Join(filepath.Dir(art.Dir), "config.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer broken.Close()
	if _, err = broken.Exec("CREATE TRIGGER fail_commit BEFORE UPDATE ON config_state BEGIN SELECT RAISE(FAIL,'injected SQLite failure'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err = tc.CommitConfig(db, 1, "fault", next, apply, apply); err == nil || !strings.Contains(err.Error(), "injected SQLite failure") {
		t.Fatalf("expected real SQLite write failure: %v", err)
	}
	assertConfigVersion(t, art, db, 1)
	if !equalConfig(live, old) {
		t.Fatal("SQLite failure did not compensate live state")
	}
	if _, err = broken.Exec("DROP TRIGGER fail_commit"); err != nil {
		t.Fatal(err)
	}
	sha, err := tc.BeginTrialWithVersion("current", "10.10.20.1", 1, time.Minute, next)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tc.CommitConfig(db, 1, "blocked", next, apply, apply); err == nil {
		t.Fatal("ordinary write passed a pending trial")
	}
	if ok, _, err := ReconcileTrialWithApply(art, "stale", apply); err != nil || ok || !tc.IsTrialPending() {
		t.Fatalf("stale watchdog touched a newer trial: ok=%v err=%v", ok, err)
	}
	if _, err := tc.ConfirmConfig(db, "current", "10.10.20.1", sha, "wrong", 7, true, apply); !errors.Is(err, store.ErrVersionConflict) {
		t.Fatalf("wrong expected generation: %v", err)
	}
	if _, err := tc.ConfirmConfig(db, "current", "10.10.20.1", sha, "seed", 1, true, apply); err == nil || !tc.IsTrialPending() {
		t.Fatalf("a previous operation ID must not confirm a pending trial: %v", err)
	}
	if err := tc.ApplyTrial("current", func() error { return apply(next) }); err != nil {
		t.Fatal(err)
	}
	if _, err := tc.ConfirmConfig(db, "current", "10.10.20.1", sha, "ok", 1, true, apply); err != nil {
		t.Fatal(err)
	}
	assertConfigVersion(t, art, db, 2)
}

func TestConfigCommitProcessExitAndRecovery(t *testing.T) {
	if dir := os.Getenv("NEXVIA_TX_EXIT_FIXTURE"); dir != "" {
		db, err := store.OpenConfigStore(filepath.Join(dir, "config.db"))
		if err != nil {
			t.Fatal(err)
		}
		tc := NewTrialCoordinator(store.ArtifactStore{Dir: filepath.Join(dir, "last-good")})
		candidate := sampleCfg(1, "10.10.20.1/24")
		_, err = tc.CommitConfig(db, 1, "exit", candidate, func(cfg domain.BaseConfig) error {
			if err := os.WriteFile(filepath.Join(dir, "live"), []byte(cfg.LANs[0].CIDR), 0600); err != nil {
				return err
			}
			os.Exit(77)
			return nil
		}, nil)
		t.Fatalf("process should exit after applying candidate: %v", err)
	}
	art, db, old, next := configFixture(t)
	dir := filepath.Dir(art.Dir)
	cmd := exec.Command(os.Args[0], "-test.run=^TestConfigCommitProcessExitAndRecovery$")
	cmd.Env = append(os.Environ(), "NEXVIA_TX_EXIT_FIXTURE="+dir)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 77 {
		t.Fatalf("expected injected process exit 77: %v, %s", err, out)
	}
	live, err := os.ReadFile(filepath.Join(dir, "live"))
	if err != nil || string(live) != next.LANs[0].CIDR || !ConfigRecoveryPending(art) {
		t.Fatalf("process must leave candidate applied with durable journal: %s, %v", live, err)
	}
	restored, _, err := ReconcileWithApply(art, func(cfg domain.BaseConfig) error {
		return os.WriteFile(filepath.Join(dir, "live"), []byte(cfg.LANs[0].CIDR), 0600)
	})
	if err != nil || !restored {
		t.Fatalf("expected boot recovery: %v", err)
	}
	live, err = os.ReadFile(filepath.Join(dir, "live"))
	if err != nil || string(live) != old.LANs[0].CIDR {
		t.Fatalf("process recovery did not apply old state: %s %v", live, err)
	}
	assertConfigVersion(t, art, db, 1)
}

func TestConfigCommitRecoveryUsesCommittedSQLiteGeneration(t *testing.T) {
	art, db, before, candidate := configFixture(t)
	candidate.Version = 2
	blob, err := json.Marshal(configCommit{Previous: &before, Candidate: candidate})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AtomicWriteFile(journalPath(art), blob, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CommitConfig(1, "committed-before-process-exit", candidate); err != nil {
		t.Fatal(err)
	}
	var live domain.BaseConfig
	restored, env, err := ReconcileWithApply(art, func(cfg domain.BaseConfig) error {
		live = cfg
		return nil
	})
	if err != nil || !restored || env.Version != 2 || !equalConfig(live, candidate) {
		t.Fatalf("recovery lost the committed SQLite generation: restored=%v env=v%d live=v%d err=%v", restored, env.Version, live.Version, err)
	}
	assertConfigVersion(t, art, db, 2)
}

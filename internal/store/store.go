// Package store provides Nexvia's authoritative SQLite WAL configuration store
// and its standalone, SQLite-independent verified last-good artifact store for
// base boot autonomy and 120s rescue rollback.
package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/domain"
	_ "modernc.org/sqlite"
)

var (
	ErrVersionConflict = errors.New("optimistic version conflict")
	ErrNotFound        = errors.New("record not found")
)

// AtomicWriteFile writes data via temp file + fsync(file) + rename + fsync(dir).
func AtomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".nexvia-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("open parent dir for fsync: %w", err)
	}
	syncErr := d.Sync()
	closeErr := d.Close()
	if syncErr != nil {
		return fmt.Errorf("fsync parent dir: %w", syncErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close parent dir: %w", closeErr)
	}
	return nil
}

// ArtifactEnvelope is persisted independently of SQLite so nexvia-rescue can
// verify SHA256 and restore last-good network/firewall state even if DB/Web is dead.
type ArtifactEnvelope struct {
	Version    int64             `json:"version"`
	UpdatedUTC string            `json:"updated_utc"`
	SHA256     string            `json:"sha256"`
	Config     domain.BaseConfig `json:"config"`
}

// ArtifactStore manages standalone verified last-good & trial-marker files.
type ArtifactStore struct {
	Dir string
}

func (a ArtifactStore) CandidatePath() string { return filepath.Join(a.Dir, "candidate.json") }
func (a ArtifactStore) AppliedPath() string   { return filepath.Join(a.Dir, "applied.json") }
func (a ArtifactStore) VerifiedPath() string  { return filepath.Join(a.Dir, "verified.json") }
func (a ArtifactStore) LastGoodPath() string  { return filepath.Join(a.Dir, "last_good.json") }
func (a ArtifactStore) ActivePath() string    { return filepath.Join(a.Dir, "active.json") }
func (a ArtifactStore) TrialMarkerPath() string {
	return filepath.Join(a.Dir, "trial_unconfirmed.json")
}

// SaveCandidate stages a candidate configuration without touching applied or last-good recovery points.
func (a ArtifactStore) SaveCandidate(cfg domain.BaseConfig) (ArtifactEnvelope, error) {
	return a.saveEnvelope(a.CandidatePath(), cfg)
}

// SaveApplied records a configuration that has been applied to Linux (not yet promoted to verified/last-good).
func (a ArtifactStore) SaveApplied(cfg domain.BaseConfig) (ArtifactEnvelope, error) {
	env, err := a.saveEnvelope(a.AppliedPath(), cfg)
	if err != nil {
		return ArtifactEnvelope{}, err
	}
	b, _ := json.MarshalIndent(env, "", "  ")
	if err := AtomicWriteFile(a.ActivePath(), b, 0o600); err != nil {
		return ArtifactEnvelope{}, err
	}
	return env, nil
}

func (a ArtifactStore) saveEnvelope(path string, cfg domain.BaseConfig) (ArtifactEnvelope, error) {
	h, err := hashConfig(cfg)
	if err != nil {
		return ArtifactEnvelope{}, err
	}
	env := ArtifactEnvelope{
		Version:    cfg.Version,
		UpdatedUTC: time.Now().UTC().Format(time.RFC3339),
		SHA256:     h,
		Config:     cfg,
	}
	b, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return ArtifactEnvelope{}, err
	}
	if err := AtomicWriteFile(path, b, 0o600); err != nil {
		return ArtifactEnvelope{}, err
	}
	return env, nil
}

// ConfigBoundaryState summarizes the four explicit configuration boundaries.
type ConfigBoundaryState struct {
	HasCandidate    bool   `json:"has_candidate"`
	CandidateSHA256 string `json:"candidate_sha256,omitempty"`
	HasApplied      bool   `json:"has_applied"`
	AppliedVersion  int64  `json:"applied_version,omitempty"`
	AppliedSHA256   string `json:"applied_sha256,omitempty"`
	HasVerified     bool   `json:"has_verified"`
	VerifiedVersion int64  `json:"verified_version,omitempty"`
	HasLastGood     bool   `json:"has_last_good"`
	LastGoodVersion int64  `json:"last_good_version,omitempty"`
	LastGoodSHA256  string `json:"last_good_sha256,omitempty"`
	TrialPending    bool   `json:"trial_pending"`
}

func readEnvelopeMeta(path string) (ArtifactEnvelope, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return ArtifactEnvelope{}, false
	}
	var env ArtifactEnvelope
	if err := json.Unmarshal(b, &env); err != nil {
		return ArtifactEnvelope{}, false
	}
	return env, true
}

func (a ArtifactStore) BoundaryState() ConfigBoundaryState {
	var s ConfigBoundaryState
	if e, ok := readEnvelopeMeta(a.CandidatePath()); ok {
		s.HasCandidate, s.CandidateSHA256 = true, e.SHA256
	}
	if e, ok := readEnvelopeMeta(a.AppliedPath()); ok {
		s.HasApplied, s.AppliedVersion, s.AppliedSHA256 = true, e.Version, e.SHA256
	}
	if e, ok := readEnvelopeMeta(a.VerifiedPath()); ok {
		s.HasVerified, s.VerifiedVersion = true, e.Version
	}
	if e, ok := readEnvelopeMeta(a.LastGoodPath()); ok {
		s.HasLastGood, s.LastGoodVersion, s.LastGoodSHA256 = true, e.Version, e.SHA256
	}
	_, err := os.Stat(a.TrialMarkerPath())
	s.TrialPending = err == nil
	return s
}

func hashConfig(cfg domain.BaseConfig) (string, error) {
	b, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func (a ArtifactStore) SaveLastGood(cfg domain.BaseConfig) (ArtifactEnvelope, error) {
	h, err := hashConfig(cfg)
	if err != nil {
		return ArtifactEnvelope{}, err
	}
	env := ArtifactEnvelope{
		Version:    cfg.Version,
		UpdatedUTC: time.Now().UTC().Format(time.RFC3339),
		SHA256:     h,
		Config:     cfg,
	}
	b, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return ArtifactEnvelope{}, err
	}
	if err := AtomicWriteFile(a.LastGoodPath(), b, 0o600); err != nil {
		return ArtifactEnvelope{}, err
	}
	if err := AtomicWriteFile(a.VerifiedPath(), b, 0o600); err != nil {
		return ArtifactEnvelope{}, err
	}
	if err := AtomicWriteFile(a.AppliedPath(), b, 0o600); err != nil {
		return ArtifactEnvelope{}, err
	}
	if err := AtomicWriteFile(a.ActivePath(), b, 0o600); err != nil {
		return ArtifactEnvelope{}, err
	}
	return env, nil
}

func (a ArtifactStore) LoadVerifiedLastGood() (ArtifactEnvelope, error) {
	return loadVerifiedEnvelope(a.LastGoodPath())
}

func (a ArtifactStore) LoadVerifiedCandidate() (ArtifactEnvelope, error) {
	return loadVerifiedEnvelope(a.CandidatePath())
}

func (a ArtifactStore) LoadVerifiedApplied() (ArtifactEnvelope, error) {
	return loadVerifiedEnvelope(a.AppliedPath())
}

func loadVerifiedEnvelope(path string) (ArtifactEnvelope, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return ArtifactEnvelope{}, err
	}
	var env ArtifactEnvelope
	if err := json.Unmarshal(b, &env); err != nil {
		return ArtifactEnvelope{}, err
	}
	actual, err := hashConfig(env.Config)
	if err != nil {
		return ArtifactEnvelope{}, err
	}
	if actual != env.SHA256 {
		return ArtifactEnvelope{}, fmt.Errorf("artifact integrity mismatch in %s: got %s, expected %s", filepath.Base(path), actual, env.SHA256)
	}
	return env, nil
}

// ConfigStore wraps SQLite WAL (synchronous=FULL, foreign_keys=ON) with single-writer serialization.
type ConfigStore struct {
	mu sync.Mutex
	db *sql.DB
}

func OpenConfigStore(dbPath string) (*ConfigStore, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return nil, err
	}
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return &ConfigStore{db: db}, nil
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS config_state (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			version INTEGER NOT NULL,
			payload_json TEXT NOT NULL,
			updated_utc TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS idempotency_log (
			op_id TEXT PRIMARY KEY,
			status TEXT NOT NULL,
			result_json TEXT NOT NULL,
			created_utc TEXT NOT NULL
		);
	`)
	return err
}

func (s *ConfigStore) Close() error {
	return s.db.Close()
}

// CheckVersionAndIdempotency validates expectedVersion and opID BEFORE any Linux side effects (A03).
func (s *ConfigStore) CheckVersionAndIdempotency(expectedVersion int64, opID string) (alreadyApplied bool, curVer int64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if opID != "" {
		var prevStatus string
		if qErr := s.db.QueryRow("SELECT status FROM idempotency_log WHERE op_id = ?", opID).Scan(&prevStatus); qErr == nil {
			_ = s.db.QueryRow("SELECT version FROM config_state WHERE id = 1").Scan(&curVer)
			return true, curVer, nil
		}
	}

	err = s.db.QueryRow("SELECT version FROM config_state WHERE id = 1").Scan(&curVer)
	if errors.Is(err, sql.ErrNoRows) {
		curVer = 0
		err = nil
	} else if err != nil {
		return false, 0, err
	}
	if curVer != expectedVersion {
		return false, curVer, fmt.Errorf("%w: expected %d, current %d", ErrVersionConflict, expectedVersion, curVer)
	}
	return false, curVer, nil
}

// CommitConfig persists BaseConfig with optimistic locking against expectedVersion and optional idempotency key.
func (s *ConfigStore) CommitConfig(expectedVersion int64, opID string, cfg domain.BaseConfig) (int64, error) {
	if err := cfg.Validate(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if opID != "" {
		var prevStatus string
		if err := s.db.QueryRow("SELECT status FROM idempotency_log WHERE op_id = ?", opID).Scan(&prevStatus); err == nil {
			var curVer int64
			_ = s.db.QueryRow("SELECT version FROM config_state WHERE id = 1").Scan(&curVer)
			return curVer, nil
		}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var curVer int64
	err = tx.QueryRow("SELECT version FROM config_state WHERE id = 1").Scan(&curVer)
	if errors.Is(err, sql.ErrNoRows) {
		curVer = 0
	} else if err != nil {
		return 0, err
	}
	if curVer != expectedVersion {
		return 0, fmt.Errorf("%w: expected %d, current %d", ErrVersionConflict, expectedVersion, curVer)
	}

	nextVer := curVer + 1
	cfg.Version = nextVer
	payload, err := json.Marshal(cfg)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339)

	if curVer == 0 {
		_, err = tx.Exec("INSERT INTO config_state (id, version, payload_json, updated_utc) VALUES (1, ?, ?, ?)", nextVer, string(payload), now)
	} else {
		_, err = tx.Exec("UPDATE config_state SET version = ?, payload_json = ?, updated_utc = ? WHERE id = 1", nextVer, string(payload), now)
	}
	if err != nil {
		return 0, err
	}

	if opID != "" {
		_, err = tx.Exec(
			"INSERT INTO idempotency_log (op_id, status, result_json, created_utc) VALUES (?, 'COMMITTED', ?, ?)",
			opID, fmt.Sprintf(`{"version":%d}`, nextVer), now,
		)
		if err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return nextVer, nil
}

func (s *ConfigStore) CurrentConfig() (domain.BaseConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw string
	if err := s.db.QueryRow("SELECT payload_json FROM config_state WHERE id = 1").Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.BaseConfig{}, ErrNotFound
		}
		return domain.BaseConfig{}, err
	}
	var cfg domain.BaseConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return domain.BaseConfig{}, err
	}
	return cfg, nil
}

// OnlineBackup executes consistent SQLite VACUUM INTO backup.
func (s *ConfigStore) OnlineBackup(destPath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	escaped := strings.ReplaceAll(destPath, "'", "''")
	_, err := s.db.Exec(fmt.Sprintf("VACUUM INTO '%s'", escaped))
	return err
}

package auth

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// InitMetadata captures persisted first-boot initialization state (SYS-07).
type InitMetadata struct {
	Initialized    bool   `json:"initialized"`
	LANPrefix      string `json:"lan_prefix,omitempty"`
	MgmtListen     string `json:"mgmt_listen,omitempty"`
	InitializedUTC string `json:"initialized_utc,omitempty"`
}

// OpenPersistentManager opens (or creates) a SQLite WAL auth/init/audit database
// so admin accounts, active sessions, audit entries, and first-boot state survive restarts.
func OpenPersistentManager(dbPath string) (*Manager, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(dbPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := errors.Join(file.Chmod(0o600), file.Close()); err != nil {
		return nil, err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.Chmod(dbPath+suffix, 0o600); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migrateAuthDB(db); err != nil {
		db.Close()
		return nil, err
	}
	m := NewManager()
	m.db = db
	if err := m.loadFromDB(); err != nil {
		db.Close()
		return nil, err
	}
	return m, nil
}

func migrateAuthDB(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			username TEXT PRIMARY KEY,
			role TEXT NOT NULL,
			salt_hex TEXT NOT NULL,
			hash_hex TEXT NOT NULL,
			created_utc TEXT NOT NULL,
			disabled INTEGER NOT NULL DEFAULT 0,
			totp_secret TEXT NOT NULL DEFAULT '',
			recovery_codes_json TEXT NOT NULL DEFAULT '[]',
			totp_confirmed INTEGER NOT NULL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			username TEXT NOT NULL,
			role TEXT NOT NULL,
			csrf_token TEXT NOT NULL,
			expires_utc TEXT NOT NULL,
			last_seen_utc TEXT NOT NULL DEFAULT ''
		);
		CREATE TABLE IF NOT EXISTS audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			time_utc TEXT NOT NULL,
			actor TEXT NOT NULL,
			role TEXT NOT NULL,
			action TEXT NOT NULL,
			result TEXT NOT NULL,
			detail TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS init_state (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			initialized INTEGER NOT NULL,
			lan_prefix TEXT NOT NULL,
			mgmt_listen TEXT NOT NULL,
			initialized_utc TEXT NOT NULL
		);
	`)
	if err != nil {
		return err
	}
	// Idempotent schema migrations for pre-PRF01 auth databases.
	for _, stmt := range []string{
		`ALTER TABLE users ADD COLUMN disabled INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN totp_secret TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN recovery_codes_json TEXT NOT NULL DEFAULT '[]'`,
		`ALTER TABLE sessions ADD COLUMN last_seen_utc TEXT NOT NULL DEFAULT ''`,
	} {
		_, _ = db.Exec(stmt)
	}
	// Older builds stored a setup secret but never enforced a second factor.
	// Invalidate such legacy enrollment only when migrating the old schema.
	if _, err := db.Exec(`ALTER TABLE users ADD COLUMN totp_confirmed INTEGER NOT NULL DEFAULT 0`); err == nil {
		if _, err := db.Exec(`UPDATE users SET totp_secret='', recovery_codes_json='[]'`); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) loadFromDB() error {
	// Load users
	rows, err := m.db.Query("SELECT username, role, salt_hex, hash_hex, COALESCE(disabled, 0), COALESCE(totp_secret, ''), COALESCE(recovery_codes_json, '[]'), totp_confirmed FROM users")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var uName, roleStr, saltHex, hashHex, totpSec, recJSON string
		var disabledInt, totpConfirmed int
		if err := rows.Scan(&uName, &roleStr, &saltHex, &hashHex, &disabledInt, &totpSec, &recJSON, &totpConfirmed); err != nil {
			return err
		}
		salt, err := hex.DecodeString(saltHex)
		if err != nil {
			return err
		}
		hash, err := hex.DecodeString(hashHex)
		if err != nil {
			return err
		}
		var recCodes []string
		_ = json.Unmarshal([]byte(recJSON), &recCodes)
		m.users[uName] = &User{
			Username:      uName,
			Role:          Role(roleStr),
			Disabled:      disabledInt != 0,
			TOTPEnabled:   totpSec != "" && totpConfirmed != 0,
			salt:          salt,
			hash:          hash,
			totpSecret:    totpSec,
			recoveryCodes: recCodes,
		}
	}

	// Load unexpired sessions
	now := time.Now().UTC()
	sRows, err := m.db.Query("SELECT id, username, role, csrf_token, expires_utc, last_seen_utc FROM sessions")
	if err != nil {
		return err
	}
	defer sRows.Close()
	for sRows.Next() {
		var id, uName, roleStr, csrf, expStr, lastSeenStr string
		if err := sRows.Scan(&id, &uName, &roleStr, &csrf, &expStr, &lastSeenStr); err != nil {
			return err
		}
		exp, err := time.Parse(time.RFC3339, expStr)
		lastSeen, lastErr := time.Parse(time.RFC3339, lastSeenStr)
		user := m.users[uName]
		if err != nil || lastErr != nil || now.After(exp) || now.Sub(lastSeen) > SessionIdleTimeout || user == nil || user.Disabled || user.Role != Role(roleStr) {
			continue
		}
		m.sessions[id] = &Session{
			ID:         id,
			Username:   uName,
			Role:       Role(roleStr),
			CSRFToken:  csrf,
			ExpiresAt:  exp,
			LastSeenAt: lastSeen,
		}
	}

	// Load recent audit entries
	aRows, err := m.db.Query("SELECT time_utc, actor, role, action, result, detail FROM audit_log ORDER BY id DESC LIMIT 500")
	if err != nil {
		return err
	}
	defer aRows.Close()
	var rev []AuditEntry
	for aRows.Next() {
		var e AuditEntry
		var roleStr string
		if err := aRows.Scan(&e.TimeUTC, &e.Actor, &roleStr, &e.Action, &e.Result, &e.Detail); err != nil {
			return err
		}
		e.Role = Role(roleStr)
		rev = append(rev, e)
	}
	for i := len(rev) - 1; i >= 0; i-- {
		m.audit = append(m.audit, rev[i])
	}

	// Load init_state
	var initFlag int
	var lanPfx, mgmtListen, initUTC string
	err = m.db.QueryRow("SELECT initialized, lan_prefix, mgmt_listen, initialized_utc FROM init_state WHERE id = 1").Scan(&initFlag, &lanPfx, &mgmtListen, &initUTC)
	if err == nil {
		m.initMeta = InitMetadata{
			Initialized:    initFlag == 1,
			LANPrefix:      lanPfx,
			MgmtListen:     mgmtListen,
			InitializedUTC: initUTC,
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return nil
}

func (m *Manager) Close() error {
	if m.db != nil {
		return m.db.Close()
	}
	return nil
}

func (m *Manager) InitStatus() InitMetadata {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.initMeta.Initialized {
		return m.initMeta
	}
	// If bootstrapped via CLI flags (superadmin exists), treat as initialized.
	for _, u := range m.users {
		if u.Role == RoleSuperAdmin {
			return InitMetadata{Initialized: true, LANPrefix: m.initMeta.LANPrefix}
		}
	}
	return InitMetadata{Initialized: false}
}

func (m *Manager) MarkInitialized(lanPrefix, mgmtListen string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	m.initMeta = InitMetadata{
		Initialized:    true,
		LANPrefix:      lanPrefix,
		MgmtListen:     mgmtListen,
		InitializedUTC: now,
	}
	if m.db != nil {
		_, err := m.db.Exec(
			`INSERT INTO init_state (id, initialized, lan_prefix, mgmt_listen, initialized_utc)
			 VALUES (1, 1, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET initialized=1, lan_prefix=excluded.lan_prefix, mgmt_listen=excluded.mgmt_listen, initialized_utc=excluded.initialized_utc`,
			lanPrefix, mgmtListen, now,
		)
		return err
	}
	return nil
}

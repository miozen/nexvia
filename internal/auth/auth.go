// Package auth implements Nexvia's SYS-09 authentication, 3-fixed-role RBAC
// (superadmin, operator, readonly), Argon2id password hashing, HttpOnly/SameSite
// sessions, CSRF validation, login rate limiting, and redacted audit logging.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/ipc"
	"golang.org/x/crypto/argon2"
)

type Role string

const (
	RoleSuperAdmin Role = "superadmin"
	RoleOperator   Role = "operator"
	RoleReadOnly   Role = "readonly"
)

var (
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrLastSuperAdmin = errors.New("cannot delete or demote the last superadmin")
	ErrRateLimited    = errors.New("too many failed login attempts")
	ErrInvalidRole    = errors.New("invalid role; only superadmin, operator, readonly are allowed")
	ErrTOTPRequired   = errors.New("totp_required")
	ErrWeakPassword   = errors.New("password must be at least 10 characters")
)

const SessionIdleTimeout = 30 * time.Minute

type User struct {
	Username      string `json:"username"`
	Role          Role   `json:"role"`
	Disabled      bool   `json:"disabled"`
	TOTPEnabled   bool   `json:"totp_enabled"`
	salt          []byte
	hash          []byte
	totpSecret    string
	recoveryCodes []string
}

type Session struct {
	ID         string    `json:"-"`
	Username   string    `json:"username"`
	Role       Role      `json:"role"`
	CSRFToken  string    `json:"csrf_token"`
	ExpiresAt  time.Time `json:"expires_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type AuditEntry struct {
	TimeUTC string `json:"time_utc"`
	Actor   string `json:"actor"`
	Role    Role   `json:"role"`
	Action  string `json:"action"`
	Result  string `json:"result"`
	Detail  string `json:"detail"`
}

type Manager struct {
	mu       sync.Mutex
	db       *sql.DB
	initMeta InitMetadata
	users    map[string]*User
	sessions map[string]*Session
	failures map[string][]time.Time
	audit    []AuditEntry
}

func NewManager() *Manager {
	return &Manager{
		users:    map[string]*User{},
		sessions: map[string]*Session{},
		failures: map[string][]time.Time{},
	}
}

func validRole(r Role) bool {
	return r == RoleSuperAdmin || r == RoleOperator || r == RoleReadOnly
}

func hashPassword(pw string, salt []byte) []byte {
	return argon2.IDKey([]byte(pw), salt, 1, 32*1024, 1, 32)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// CreateUser registers a user with Argon2id salted hash (no default passwords).
func (m *Manager) CreateUser(username, password string, role Role) error {
	if username == "" {
		return errors.New("username required")
	}
	if len(password) < 10 {
		return ErrWeakPassword
	}
	if !validRole(role) {
		return ErrInvalidRole
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	h := hashPassword(password, salt)

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.users[username]; exists {
		return fmt.Errorf("user %q already exists", username)
	}
	if m.db != nil {
		now := time.Now().UTC().Format(time.RFC3339)
		if _, err := m.db.Exec(
			`INSERT INTO users (username, role, salt_hex, hash_hex, created_utc) VALUES (?, ?, ?, ?, ?)`,
			username, string(role), hex.EncodeToString(salt), hex.EncodeToString(h), now,
		); err != nil {
			return err
		}
	}
	m.users[username] = &User{Username: username, Role: role, salt: salt, hash: h}
	return nil
}

// DeleteUser enforces the last-superadmin guard (T04-06).
func (m *Manager) DeleteUser(target string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[target]
	if !ok {
		return fmt.Errorf("user %q not found", target)
	}
	if u.Role == RoleSuperAdmin && !u.Disabled {
		count := 0
		for _, other := range m.users {
			if other.Role == RoleSuperAdmin && !other.Disabled {
				count++
			}
		}
		if count <= 1 {
			return ErrLastSuperAdmin
		}
	}
	if err := m.updateUserAndRevokeLocked(target, "DELETE FROM users WHERE username = ?", target); err != nil {
		return err
	}
	delete(m.users, target)
	return nil
}

// Login authenticates username/password with per-client rate limiting.
func (m *Manager) Login(clientKey, username, password string, factor ...string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-1 * time.Minute)
	recent := m.failures[clientKey][:0]
	for _, ts := range m.failures[clientKey] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	m.failures[clientKey] = recent
	if len(recent) >= 5 {
		m.recordAuditLocked(username, "", "login", "RATE_LIMITED", "client="+clientKey)
		return nil, ErrRateLimited
	}

	u, ok := m.users[username]
	if !ok || u.Disabled || subtle.ConstantTimeCompare(hashPassword(password, u.salt), u.hash) != 1 {
		m.failures[clientKey] = append(m.failures[clientKey], now)
		detail := "invalid_credentials"
		if ok && u.Disabled {
			detail = "user_disabled"
		}
		m.recordAuditLocked(username, "", "login", "FAILED", detail)
		return nil, ErrUnauthorized
	}

	if u.TOTPEnabled {
		if len(factor) == 0 || factor[0] == "" {
			return nil, ErrTOTPRequired
		}
		if !m.verifyFactorLocked(u, factor[0], now) {
			m.failures[clientKey] = append(m.failures[clientKey], now)
			m.recordAuditLocked(username, u.Role, "login", "FAILED", "invalid_second_factor")
			return nil, ErrUnauthorized
		}
	}

	sess := &Session{
		ID:         randomHex(24),
		Username:   u.Username,
		Role:       u.Role,
		CSRFToken:  randomHex(16),
		ExpiresAt:  now.Add(24 * time.Hour),
		LastSeenAt: now,
	}
	if m.db != nil {
		if _, err := m.db.Exec(
			"INSERT INTO sessions (id, username, role, csrf_token, expires_utc, last_seen_utc) VALUES (?, ?, ?, ?, ?, ?)",
			sess.ID, sess.Username, string(sess.Role), sess.CSRFToken, sess.ExpiresAt.UTC().Format(time.RFC3339), now.UTC().Format(time.RFC3339),
		); err != nil {
			return nil, err
		}
	}
	m.sessions[sess.ID] = sess
	m.recordAuditLocked(u.Username, u.Role, "login", "OK", "session_issued")
	copy := *sess
	return &copy, nil
}

func (m *Manager) ValidateSession(sid string) (*Session, error) {
	if sid == "" {
		return nil, ErrUnauthorized
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sid]
	now := time.Now()
	if !ok || now.After(s.ExpiresAt) || (!s.LastSeenAt.IsZero() && now.Sub(s.LastSeenAt) > SessionIdleTimeout) {
		delete(m.sessions, sid)
		if m.db != nil {
			_, _ = m.db.Exec("DELETE FROM sessions WHERE id = ?", sid)
		}
		return nil, ErrUnauthorized
	}
	if u, exists := m.users[s.Username]; !exists || u.Disabled || u.Role != s.Role {
		delete(m.sessions, sid)
		if m.db != nil {
			_, _ = m.db.Exec("DELETE FROM sessions WHERE id = ?", sid)
		}
		return nil, ErrUnauthorized
	}
	if m.db != nil {
		if _, err := m.db.Exec("UPDATE sessions SET last_seen_utc = ? WHERE id = ?", now.UTC().Format(time.RFC3339), sid); err != nil {
			return nil, err
		}
	}
	s.LastSeenAt = now
	copy := *s
	return &copy, nil
}

func (m *Manager) RevokeSession(sid string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.revokeSessionLocked(sid)
}

func (m *Manager) revokeSessionLocked(sid string) error {
	if m.db != nil {
		if _, err := m.db.Exec("DELETE FROM sessions WHERE id = ?", sid); err != nil {
			return err
		}
	}
	delete(m.sessions, sid)
	return nil
}

func (m *Manager) ListUsers() []User {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, User{
			Username:    u.Username,
			Role:        u.Role,
			Disabled:    u.Disabled,
			TOTPEnabled: u.TOTPEnabled,
		})
	}
	return out
}

func (m *Manager) RecordAudit(actor string, role Role, action, result, detail string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recordAuditLocked(actor, role, action, result, detail)
}

func (m *Manager) recordAuditLocked(actor string, role Role, action, result, detail string) {
	entry := AuditEntry{
		TimeUTC: time.Now().UTC().Format(time.RFC3339),
		Actor:   actor,
		Role:    role,
		Action:  action,
		Result:  result,
		Detail:  ipc.RedactSecrets(detail),
	}
	m.audit = append(m.audit, entry)
	if len(m.audit) > 500 {
		m.audit = m.audit[len(m.audit)-500:]
	}
	if m.db != nil {
		_, _ = m.db.Exec(
			"INSERT INTO audit_log (time_utc, actor, role, action, result, detail) VALUES (?, ?, ?, ?, ?, ?)",
			entry.TimeUTC, entry.Actor, string(entry.Role), entry.Action, entry.Result, entry.Detail,
		)
	}
}

func (m *Manager) AuditLog() []AuditEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]AuditEntry, len(m.audit))
	copy(cp, m.audit)
	return cp
}

// MaskForRole masks sensitive strings for readonly users (T04-06).
func MaskForRole(role Role, secret string) string {
	if role == RoleReadOnly {
		return "***MASKED***"
	}
	return secret
}

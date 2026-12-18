package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// certCoversHosts verifies that a PEM certificate includes all requested IP/DNS hosts in SAN (A01).
func certCoversHosts(certPEM []byte, hosts []string) bool {
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return false
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return false
	}
	for _, h := range hosts {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		if ip := net.ParseIP(h); ip != nil {
			found := false
			for _, cip := range cert.IPAddresses {
				if cip.Equal(ip) {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		} else {
			found := false
			for _, dns := range cert.DNSNames {
				if strings.EqualFold(dns, h) {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	return true
}

// GenerateTOTPSecret creates a 20-byte RFC 6238 Base32 secret and 4 offline recovery codes (A08).
func GenerateTOTPSecret() (string, []string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf)
	codes := make([]string, 4)
	for i := range codes {
		codes[i] = strings.ToUpper(randomHex(16))
	}
	return secret, codes, nil
}

// ComputeTOTPCode calculates a 6-digit RFC 6238 TOTP code for the given 30s time step.
func ComputeTOTPCode(secretBase32 string, at time.Time) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(secretBase32)))
	if err != nil {
		return "", err
	}
	counter := uint64(at.Unix() / 30)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[offset]&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])) % 1000000
	return fmt.Sprintf("%06d", code), nil
}

// VerifyTOTPCode checks a 6-digit TOTP code with ±1 30s step tolerance.
func VerifyTOTPCode(secretBase32, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	for _, delta := range []time.Duration{-30 * time.Second, 0, 30 * time.Second} {
		expected, err := ComputeTOTPCode(secretBase32, now.Add(delta))
		if err == nil && subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// VerifyPassword checks credentials for an existing enabled user without creating a new session (A02 re-auth).
func (m *Manager) VerifyPassword(username, password string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[username]
	if !ok || u.Disabled {
		return ErrUnauthorized
	}
	cand := hashPassword(password, u.salt)
	if subtle.ConstantTimeCompare(cand, u.hash) != 1 {
		return ErrUnauthorized
	}
	return nil
}

// SetUserDisabled disables or enables a user, enforcing last-enabled-superadmin guard and immediately revoking sessions (A08).
func (m *Manager) SetUserDisabled(username string, disabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[username]
	if !ok {
		return fmt.Errorf("user %q not found", username)
	}
	if u.Disabled == disabled {
		return nil
	}
	if disabled && u.Role == RoleSuperAdmin {
		enabledAdmins := 0
		for _, other := range m.users {
			if other.Role == RoleSuperAdmin && !other.Disabled {
				enabledAdmins++
			}
		}
		if enabledAdmins <= 1 && !u.Disabled {
			return ErrLastSuperAdmin
		}
	}
	flag := 0
	if disabled {
		flag = 1
	}
	if err := m.updateUserAndRevokeLocked(username, `UPDATE users SET disabled = ? WHERE username = ?`, flag, username); err != nil {
		return err
	}
	u.Disabled = disabled
	return nil
}

// ChangePassword updates a user's Argon2id password hash and immediately revokes all active sessions (A08).
func (m *Manager) ChangePassword(username, newPassword string) error {
	if len(newPassword) < 10 {
		return ErrWeakPassword
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	h := hashPassword(newPassword, salt)

	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[username]
	if !ok {
		return fmt.Errorf("user %q not found", username)
	}
	if err := m.updateUserAndRevokeLocked(username, `UPDATE users SET salt_hex=?, hash_hex=? WHERE username=?`, hexEncode(salt), hexEncode(h), username); err != nil {
		return err
	}
	u.salt = salt
	u.hash = h
	return nil
}

// ResetLocalCredentials is for the trusted local rescue process while the API
// is stopped. Password and second factor are replaced together, and sessions
// are revoked in the same durable transaction.
func (m *Manager) ResetLocalCredentials(username, password string) error {
	if len(password) < 10 {
		return ErrWeakPassword
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash := hashPassword(password, salt)
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[username]
	if !ok || u.Disabled {
		return ErrUnauthorized
	}
	if err := m.updateUserAndRevokeLocked(username, `UPDATE users SET salt_hex=?, hash_hex=?, totp_secret='', recovery_codes_json='[]', totp_confirmed=0 WHERE username=?`, hexEncode(salt), hexEncode(hash), username); err != nil {
		return err
	}
	u.salt, u.hash = salt, hash
	u.totpSecret, u.recoveryCodes, u.TOTPEnabled = "", nil, false
	m.recordAuditLocked(username, u.Role, "local_credential_reset", "OK", "sessions_revoked")
	return nil
}

// SetupTOTP enrolls a user in RFC 6238 TOTP and returns the Base32 secret and offline recovery codes (A08).
func (m *Manager) SetupTOTP(username string) (string, []string, error) {
	sec, codes, err := GenerateTOTPSecret()
	if err != nil {
		return "", nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[username]
	if !ok {
		return "", nil, errors.New("user not found")
	}
	if u.Disabled || u.TOTPEnabled {
		return "", nil, errors.New("TOTP already enabled or user disabled")
	}
	hashes := make([]string, len(codes))
	for i, code := range codes {
		hashes[i] = recoveryHash(code)
	}
	if m.db != nil {
		recBytes, _ := json.Marshal(hashes)
		if _, err := m.db.Exec(`UPDATE users SET totp_secret=?, recovery_codes_json=?, totp_confirmed=0 WHERE username=?`, sec, string(recBytes), username); err != nil {
			return "", nil, err
		}
	}
	u.totpSecret = sec
	u.recoveryCodes = hashes
	return sec, codes, nil
}

func recoveryHash(code string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(code)))))
}

// VerifyUserTOTP confirms a pending enrollment using its authenticator code.
// Confirmed accounts may also verify and consume one-time recovery codes.
func (m *Manager) VerifyUserTOTP(username, code string, now time.Time) bool {
	return m.verifyOrConfirmTOTP(username, code, now, false)
}

func (m *Manager) ConfirmTOTP(username, code string, now time.Time) bool {
	return m.verifyOrConfirmTOTP(username, code, now, true)
}

func (m *Manager) verifyOrConfirmTOTP(username, code string, now time.Time, confirmationOnly bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[username]
	if !ok || u.Disabled || u.totpSecret == "" {
		return false
	}
	if u.TOTPEnabled {
		if confirmationOnly {
			return false
		}
		return m.verifyFactorLocked(u, code, now)
	}
	if !VerifyTOTPCode(u.totpSecret, code, now) {
		return false
	}
	if err := m.updateUserAndRevokeLocked(username, `UPDATE users SET totp_confirmed=1 WHERE username=?`, username); err != nil {
		return false
	}
	u.TOTPEnabled = true
	return true
}

func (m *Manager) verifyFactorLocked(u *User, code string, now time.Time) bool {
	if VerifyTOTPCode(u.totpSecret, code, now) {
		return true
	}
	candidate := recoveryHash(code)
	for i, hash := range u.recoveryCodes {
		if subtle.ConstantTimeCompare([]byte(hash), []byte(candidate)) != 1 {
			continue
		}
		remaining := append([]string(nil), u.recoveryCodes[:i]...)
		remaining = append(remaining, u.recoveryCodes[i+1:]...)
		if m.db != nil {
			recBytes, _ := json.Marshal(remaining)
			if _, err := m.db.Exec(`UPDATE users SET recovery_codes_json=? WHERE username=?`, string(recBytes), u.Username); err != nil {
				return false
			}
		}
		u.recoveryCodes = remaining
		return true
	}
	return false
}

type SessionSummary struct {
	Reference  string    `json:"reference"`
	Username   string    `json:"username"`
	Role       Role      `json:"role"`
	ExpiresAt  time.Time `json:"expires_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

func sessionReference(sid string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(sid)))
}

// ListSessions returns only public session metadata, never authentication secrets.
func (m *Manager) ListSessions() []SessionSummary {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	out := []SessionSummary{}
	for _, s := range m.sessions {
		if now.Before(s.ExpiresAt) && now.Sub(s.LastSeenAt) <= SessionIdleTimeout {
			out = append(out, SessionSummary{Reference: sessionReference(s.ID), Username: s.Username, Role: s.Role, ExpiresAt: s.ExpiresAt, LastSeenAt: s.LastSeenAt})
		}
	}
	return out
}

func (m *Manager) RevokeSessionReference(actor *Session, reference string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, s := range m.sessions {
		if sessionReference(id) == reference {
			if actor.Role != RoleSuperAdmin && actor.Username != s.Username {
				return ErrForbidden
			}
			return m.revokeSessionLocked(id)
		}
	}
	return ErrUnauthorized
}

// Persist the user mutation and session deletion in one transaction before
// publishing either change in memory.
func (m *Manager) updateUserAndRevokeLocked(username, query string, args ...any) error {
	if m.db != nil {
		tx, err := m.db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.Exec(query, args...); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM sessions WHERE username=?", username); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	for id, s := range m.sessions {
		if s.Username == username {
			delete(m.sessions, id)
		}
	}
	return nil
}

func hexEncode(b []byte) string {
	return fmt.Sprintf("%x", b)
}

package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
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
		codes[i] = strings.ToUpper(randomHex(5))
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
	if m.db != nil {
		flag := 0
		if disabled {
			flag = 1
		}
		if _, err := m.db.Exec(`UPDATE users SET disabled = ? WHERE username = ?`, flag, username); err != nil {
			return err
		}
	}
	u.Disabled = disabled
	if disabled {
		m.revokeUserSessionsLocked(username)
	}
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
	if m.db != nil {
		if _, err := m.db.Exec(
			`UPDATE users SET salt_hex=?, hash_hex=? WHERE username=?`,
			hexEncode(salt), hexEncode(h), username,
		); err != nil {
			return err
		}
	}
	u.salt = salt
	u.hash = h
	m.revokeUserSessionsLocked(username)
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
	if m.db != nil {
		recBytes, _ := json.Marshal(codes)
		if _, err := m.db.Exec(`UPDATE users SET totp_secret = ?, recovery_codes_json = ? WHERE username = ?`, sec, string(recBytes), username); err != nil {
			return "", nil, err
		}
	}
	u.totpSecret = sec
	u.TOTPEnabled = true
	u.recoveryCodes = codes
	return sec, codes, nil
}

// VerifyUserTOTP validates either a 6-digit TOTP code or a single-use offline recovery code (A08).
func (m *Manager) VerifyUserTOTP(username, code string, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[username]
	if !ok || u.totpSecret == "" {
		return false
	}
	if VerifyTOTPCode(u.totpSecret, code, now) {
		return true
	}
	norm := strings.ToUpper(strings.TrimSpace(code))
	for i, rc := range u.recoveryCodes {
		if subtle.ConstantTimeCompare([]byte(rc), []byte(norm)) == 1 {
			// Consume single-use offline recovery code
			u.recoveryCodes = append(u.recoveryCodes[:i], u.recoveryCodes[i+1:]...)
			if m.db != nil {
				recBytes, _ := json.Marshal(u.recoveryCodes)
				_, _ = m.db.Exec(`UPDATE users SET recovery_codes_json = ? WHERE username = ?`, string(recBytes), username)
			}
			return true
		}
	}
	return false
}

// ListSessions returns active non-expired sessions (without exposing raw session IDs) (A08).
func (m *Manager) ListSessions() []Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	out := []Session{}
	for _, s := range m.sessions {
		if now.Before(s.ExpiresAt) {
			out = append(out, *s)
		}
	}
	return out
}

func (m *Manager) revokeUserSessionsLocked(username string) int {
	n := 0
	for id, s := range m.sessions {
		if s.Username == username {
			delete(m.sessions, id)
			n++
		}
	}
	if m.db != nil {
		_, _ = m.db.Exec(`DELETE FROM sessions WHERE username = ?`, username)
	}
	return n
}

func hexEncode(b []byte) string {
	return fmt.Sprintf("%x", b)
}

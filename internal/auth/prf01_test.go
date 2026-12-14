package auth

import (
	"crypto/x509"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestA01EnsureSelfSignedCertRegeneratesOnIPChange verifies A01:
// Changing management LAN IP regenerates the TLS cert so the new IP is in SAN.
func TestA01EnsureSelfSignedCertRegeneratesOnIPChange(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "server.crt")
	keyPath := filepath.Join(dir, "server.key")

	if err := EnsureSelfSignedCert(certPath, keyPath, []string{"10.10.10.1"}); err != nil {
		t.Fatalf("initial cert gen failed: %v", err)
	}
	pem1, _ := os.ReadFile(certPath)
	if !certCoversHosts(pem1, []string{"10.10.10.1"}) {
		t.Fatalf("initial cert missing 10.10.10.1")
	}

	// Same IP should NOT regenerate
	if err := EnsureSelfSignedCert(certPath, keyPath, []string{"10.10.10.1"}); err != nil {
		t.Fatalf("second cert check failed: %v", err)
	}
	pem2, _ := os.ReadFile(certPath)
	if string(pem1) != string(pem2) {
		t.Fatalf("cert unexpectedly regenerated for identical host")
	}

	// New management IP MUST regenerate and include the new IP in SAN
	if err := EnsureSelfSignedCert(certPath, keyPath, []string{"10.20.30.1"}); err != nil {
		t.Fatalf("regen for new IP failed: %v", err)
	}
	pem3, _ := os.ReadFile(certPath)
	blk, _ := pem.Decode(pem3)
	cert, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatalf("parse regenerated cert: %v", err)
	}
	found := false
	for _, ip := range cert.IPAddresses {
		if ip.Equal(net.ParseIP("10.20.30.1")) {
			found = true
		}
	}
	if !found {
		t.Fatalf("A01 violation: regenerated cert SAN does not contain 10.20.30.1 (got %v)", cert.IPAddresses)
	}
}

// TestA08UserLifecycleSessionRevocationAndTOTP verifies A08:
// - Disabling a user immediately revokes sessions and blocks login, while protecting last enabled superadmin
// - Changing password immediately revokes sessions and persists across SQLite reopen
// - Idle timeout (30m) invalidates stale sessions
// - RFC 6238 TOTP and single-use offline recovery codes work and persist
func TestA08UserLifecycleSessionRevocationAndTOTP(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "auth.db")
	m, err := OpenPersistentManager(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	if err := m.CreateUser("admin", "AdminPass12345!", RoleSuperAdmin); err != nil {
		t.Fatal(err)
	}
	if err := m.CreateUser("op1", "OperatorPass123!", RoleOperator); err != nil {
		t.Fatal(err)
	}

	// Cannot disable last enabled superadmin
	if err := m.SetUserDisabled("admin", true); err != ErrLastSuperAdmin {
		t.Fatalf("expected ErrLastSuperAdmin disabling sole superadmin, got %v", err)
	}

	// Operator login + disable immediately revokes session
	opSess, err := m.Login("10.10.10.2", "op1", "OperatorPass123!")
	if err != nil {
		t.Fatalf("op1 login: %v", err)
	}
	if err := m.SetUserDisabled("op1", true); err != nil {
		t.Fatalf("disable op1: %v", err)
	}
	if _, err := m.ValidateSession(opSess.ID); err != ErrUnauthorized {
		t.Fatalf("A08 violation: disabled user session remained valid")
	}
	if _, err := m.Login("10.10.10.2", "op1", "OperatorPass123!"); err != ErrUnauthorized {
		t.Fatalf("A08 violation: disabled user could log in")
	}

	// Re-enable op1, login, change password -> immediate session revocation
	if err := m.SetUserDisabled("op1", false); err != nil {
		t.Fatal(err)
	}
	opSess2, err := m.Login("10.10.10.2", "op1", "OperatorPass123!")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.ChangePassword("op1", "NewOperatorPass999!"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ValidateSession(opSess2.ID); err != ErrUnauthorized {
		t.Fatalf("A08 violation: session survived password change")
	}

	// Idle timeout check
	admSess, err := m.Login("10.10.10.2", "admin", "AdminPass12345!")
	if err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.sessions[admSess.ID].LastSeenAt = time.Now().Add(-(SessionIdleTimeout + time.Minute))
	m.mu.Unlock()
	if _, err := m.ValidateSession(admSess.ID); err != ErrUnauthorized {
		t.Fatalf("A08 violation: idle session (>30m) was not expired")
	}

	// TOTP enrollment + verification + single-use offline recovery code
	sec, codes, err := m.SetupTOTP("admin")
	if err != nil || sec == "" || len(codes) < 4 {
		t.Fatalf("SetupTOTP failed: sec=%q codes=%v err=%v", sec, codes, err)
	}
	now := time.Now()
	code, err := ComputeTOTPCode(sec, now)
	if err != nil {
		t.Fatal(err)
	}
	if !m.VerifyUserTOTP("admin", code, now) {
		t.Fatalf("valid TOTP code rejected")
	}
	if m.VerifyUserTOTP("admin", "000000", now) {
		// Only fail if 000000 isn't the actual code
		if code != "000000" {
			t.Fatalf("invalid TOTP code accepted")
		}
	}
	// Single-use recovery code succeeds once, fails second time
	rec := codes[0]
	if !m.VerifyUserTOTP("admin", rec, now) {
		t.Fatalf("valid offline recovery code rejected")
	}
	if m.VerifyUserTOTP("admin", rec, now) {
		t.Fatalf("A08 violation: single-use recovery code was accepted twice")
	}
	m.Close()

	// Reopen SQLite and verify password change + TOTP persistence
	m2, err := OpenPersistentManager(dbPath)
	if err != nil {
		t.Fatalf("reopen db: %v", err)
	}
	defer m2.Close()
	if err := m2.VerifyPassword("op1", "NewOperatorPass999!"); err != nil {
		t.Fatalf("changed password did not persist across restart: %v", err)
	}
	if !m2.VerifyUserTOTP("admin", code, now) {
		t.Fatalf("TOTP secret did not persist across restart")
	}
	if m2.VerifyUserTOTP("admin", rec, now) {
		t.Fatalf("consumed recovery code came back after restart")
	}
}

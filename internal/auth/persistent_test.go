package auth

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
)

func TestPersistentAuthSurvivesRestartAndTLSCertGen(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "auth.db")

	m1, err := OpenPersistentManager(dbPath)
	if err != nil {
		t.Fatalf("open db 1: %v", err)
	}
	if m1.InitStatus().Initialized {
		t.Fatal("fresh db must not be initialized")
	}
	if err := m1.CreateUser("admin", "StrongAdminPass#2026!", RoleSuperAdmin); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := m1.MarkInitialized("10.10.10.1/24", "10.10.10.1:8443"); err != nil {
		t.Fatalf("mark initialized: %v", err)
	}
	sess, err := m1.Login("10.10.10.50", "admin", "StrongAdminPass#2026!")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := m1.Close(); err != nil {
		t.Fatalf("close db 1: %v", err)
	}

	// Re-open in a fresh Manager instance (simulates nexvia-api service restart)
	m2, err := OpenPersistentManager(dbPath)
	if err != nil {
		t.Fatalf("open db 2: %v", err)
	}
	defer m2.Close()

	if st := m2.InitStatus(); !st.Initialized || st.LANPrefix != "10.10.10.1/24" {
		t.Fatalf("expected persisted init status, got %+v", st)
	}
	if got, err := m2.ValidateSession(sess.ID); err != nil || got.Username != "admin" {
		t.Fatalf("expected persisted session valid after restart, got %+v err=%v", got, err)
	}
	if len(m2.AuditLog()) == 0 {
		t.Fatal("expected persisted audit entries after restart")
	}

	// Verify self-signed LAN HTTPS cert generation
	certPath := filepath.Join(dir, "tls", "server.crt")
	keyPath := filepath.Join(dir, "tls", "server.key")
	if err := EnsureSelfSignedCert(certPath, keyPath, []string{"10.10.10.1"}); err != nil {
		t.Fatalf("EnsureSelfSignedCert: %v", err)
	}
	rawCert, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode(rawCert)
	if blk == nil {
		t.Fatal("failed to decode cert PEM")
	}
	parsed, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	if len(parsed.IPAddresses) < 2 {
		t.Fatalf("expected LAN & loopback SAN IPs, got %v", parsed.IPAddresses)
	}
}

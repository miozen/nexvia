package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestAuthArgon2idRBACLastSuperAdminAndRateLimit(t *testing.T) {
	m := NewManager()
	if err := m.CreateUser("admin", "short", RoleSuperAdmin); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("expected ErrWeakPassword, got %v", err)
	}
	if err := m.CreateUser("admin", "SuperAdmin#2026", RoleSuperAdmin); err != nil {
		t.Fatal(err)
	}
	if err := m.CreateUser("op", "Operator#2026!", RoleOperator); err != nil {
		t.Fatal(err)
	}
	if err := m.CreateUser("ro", "ReadOnly#2026!", RoleReadOnly); err != nil {
		t.Fatal(err)
	}

	// Last superadmin guard
	if err := m.DeleteUser("admin"); !errors.Is(err, ErrLastSuperAdmin) {
		t.Fatalf("expected ErrLastSuperAdmin, got %v", err)
	}

	// Valid login
	s, err := m.Login("10.10.10.50", "admin", "SuperAdmin#2026")
	if err != nil || s.CSRFToken == "" {
		t.Fatalf("expected login success, got %v", err)
	}

	// Readonly masking
	if got := MaskForRole(RoleReadOnly, "real_secret"); got != "***MASKED***" {
		t.Fatalf("expected masked secret, got %q", got)
	}

	// Rate limit after 5 failed attempts
	for i := 0; i < 5; i++ {
		_, _ = m.Login("10.10.10.99", "admin", "WrongPassword123")
	}
	if _, err := m.Login("10.10.10.99", "admin", "SuperAdmin#2026"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}

	// Audit log redaction
	m.RecordAudit("admin", RoleSuperAdmin, "update", "OK", "password=LeakMe999 token=tok_xyz")
	logs := m.AuditLog()
	last := logs[len(logs)-1]
	if strings.Contains(last.Detail, "LeakMe999") || strings.Contains(last.Detail, "tok_xyz") {
		t.Fatalf("secret leaked in audit log: %s", last.Detail)
	}
}

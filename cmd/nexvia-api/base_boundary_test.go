package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/contract"
)

func TestBaseRouterDisablesOptionalDeliveryAndAppOrigin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("optional pane"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXVIA_NEXPROXY_WEB_DIR", dir)
	am := auth.NewManager()
	if err := am.CreateUser("admin", "BaseTest#123456!", auth.RoleSuperAdmin); err != nil {
		t.Fatal(err)
	}
	session, err := am.Login("127.0.0.1", "admin", "BaseTest#123456!")
	if err != nil {
		t.Fatal(err)
	}

	h := (&Server{Auth: am, WebDir: dir, CtlSocketPath: filepath.Join(dir, "unavailable.sock")}).Handler()
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/apps/install"},
		{http.MethodPost, "/api/v1/apps/url/install"},
		{http.MethodPost, "/api/v1/apps/repo/sync"},
		{http.MethodPost, "/api/v1/apps/control"},
		{http.MethodPost, "/api/v1/apps/backup/restore"},
		{http.MethodPost, "/api/v1/components/install"},
		{http.MethodPost, "/api/v1/components/control"},
		{http.MethodGet, "/app-ui/nexproxy/"},
		{http.MethodGet, "/app-ui/third-party/"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader("{}"))
			req.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: session.ID})
			req.Header.Set("X-CSRF-Token", session.CSRFToken)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), contract.OptionalOperationDisabled) {
				t.Fatalf("expected base-router policy denial, got %d %s", rec.Code, rec.Body.String())
			}
		})
	}

	// Read-only compose validate must NOT be blocked by BASE-D08 optional_operation_disabled for superadmin/operator
	// (hits unavailable ctl socket -> 502 instead of 403 optional_operation_disabled), while readonly still gets 403 forbidden.
	if err := am.CreateUser("auditor", "AuditTest#123456!", auth.RoleReadOnly); err != nil {
		t.Fatal(err)
	}
	roSess, err := am.Login("127.0.0.1", "auditor", "AuditTest#123456!")
	if err != nil {
		t.Fatal(err)
	}
	reqAdmin := httptest.NewRequest(http.MethodPost, "/api/v1/apps/compose/validate", strings.NewReader(`{"app_id":"substore","compose_yaml":"services: {}"}`))
	reqAdmin.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: session.ID})
	reqAdmin.Header.Set("X-CSRF-Token", session.CSRFToken)
	recAdmin := httptest.NewRecorder()
	h.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code == http.StatusForbidden {
		t.Fatalf("expected compose validate to bypass BASE-D08 write gate for superadmin, got %d %s", recAdmin.Code, recAdmin.Body.String())
	}

	reqRO := httptest.NewRequest(http.MethodPost, "/api/v1/apps/compose/validate", strings.NewReader(`{"app_id":"substore","compose_yaml":"services: {}"}`))
	reqRO.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: roSess.ID})
	reqRO.Header.Set("X-CSRF-Token", roSess.CSRFToken)
	recRO := httptest.NewRecorder()
	h.ServeHTTP(recRO, reqRO)
	if recRO.Code != http.StatusForbidden || strings.Contains(recRO.Body.String(), contract.OptionalOperationDisabled) {
		t.Fatalf("expected RBAC 403 (not BASE-D08) for readonly user on compose validate, got %d %s", recRO.Code, recRO.Body.String())
	}
}

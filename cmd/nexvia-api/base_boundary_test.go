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
}

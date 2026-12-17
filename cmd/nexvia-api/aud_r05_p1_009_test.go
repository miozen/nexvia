package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/miozen/nexvia/internal/auth"
)

func TestAUDP1009NexProxyWebUISymlinkEscapeBlocked(t *testing.T) {
	tmp := t.TempDir()
	webRoot := filepath.Join(tmp, "web")
	if err := os.MkdirAll(webRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	secretFile := filepath.Join(tmp, "secret.txt")
	if err := os.WriteFile(secretFile, []byte("TOP-SECRET"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webRoot, "index.html"), []byte("<html>ok</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretFile, filepath.Join(webRoot, "leak.txt")); err != nil {
		t.Fatal(err)
	}

	t.Setenv("NEXVIA_NEXPROXY_WEB_DIR", webRoot)
	am := auth.NewManager()
	if err := am.CreateUser("admin", "AdminPass#2026!", auth.RoleSuperAdmin); err != nil {
		t.Fatal(err)
	}
	sess, err := am.Login("127.0.0.1", "admin", "AdminPass#2026!")
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{Auth: am}
	cookie := &http.Cookie{Name: "nexvia_sid", Value: sess.ID}

	// Symlink escape MUST be rejected with 403 Forbidden
	req := httptest.NewRequest(http.MethodGet, "/app-ui/nexproxy/leak.txt", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	srv.requireAuth(false, nil, srv.serveNexProxyWeb)(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("AUD-P1-009 violation: symlink escape expected 403, got %d (body=%q)", rec.Code, rec.Body.String())
	}

	// Legitimate root /app-ui/nexproxy/ MUST succeed with 200
	reqOK := httptest.NewRequest(http.MethodGet, "/app-ui/nexproxy/", nil)
	reqOK.AddCookie(cookie)
	recOK := httptest.NewRecorder()
	srv.requireAuth(false, nil, srv.serveNexProxyWeb)(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 for legitimate index.html, got %d", recOK.Code)
	}
}

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/ipc"
)

func TestExtensionCredentialProjectionThroughHTTPAndUDS(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sock := filepath.Join(t.TempDir(), "ctl.sock")
	var diagnostics atomic.Int32
	secretYAML := "services:\n  app:\n    environment:\n      - PROVIDER_TOKEN=fixture-secret-YAML"
	sourceURL := "https://fixture-user:fixture-password@example.test/artifact?token=fixture-source-token"
	server := &ipc.Server{SocketPath: sock, AllowedUIDs: map[uint32]bool{uint32(os.Getuid()): true}, Handlers: map[string]ipc.Handler{
		"app_substore_status": func(context.Context, ipc.PeerCred, ipc.Request) (any, error) {
			return map[string]any{"container_state": "running", "compose_yaml": secretYAML, "open_url": "http://10.10.10.1:3001"}, nil
		},
		"app_ddns_status": func(context.Context, ipc.PeerCred, ipc.Request) (any, error) {
			return map[string]any{"compose_yaml": secretYAML, "container_state": "running"}, nil
		},
		"app_sources_list": func(context.Context, ipc.PeerCred, ipc.Request) (any, error) {
			return map[string]any{"sources": map[string]any{"cloudflared": map[string]string{"source_type": "custom_url", "custom_url": sourceURL}}}, nil
		},
		"app_cloudflared_status": func(context.Context, ipc.PeerCred, ipc.Request) (any, error) {
			return map[string]any{"update_source": map[string]string{"custom_url": sourceURL}, "token_configured": true}, nil
		},
		"app_paopaodns_rules_get": func(context.Context, ipc.PeerCred, ipc.Request) (any, error) {
			return map[string]any{"files": []map[string]string{{"name": "custom_mod.yaml", "content": "fixture-rule-secret"}}}, nil
		},
		"app_substore_diag": func(context.Context, ipc.PeerCred, ipc.Request) (any, error) {
			diagnostics.Add(1)
			return map[string]any{"ok": true, "output": "GET " + sourceURL}, nil
		},
	}}
	go server.ListenAndServe(ctx)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(sock); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("UDS fixture not ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	manager := auth.NewManager()
	h := (&Server{Auth: manager, CtlSocketPath: sock}).Handler()
	const password = "FixturePass#2027!"
	for _, role := range []auth.Role{auth.RoleReadOnly, auth.RoleOperator, auth.RoleSuperAdmin} {
		name := string(role)
		if err := manager.CreateUser(name, password, role); err != nil {
			t.Fatal(err)
		}
		session, err := manager.Login("127.0.0.1", name, password)
		if err != nil {
			t.Fatal(err)
		}
		call := func(method, path, body string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: session.ID})
			req.Header.Set("X-CSRF-Token", session.CSRFToken)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			return rec
		}
		for _, endpoint := range []string{"/api/v1/apps/substore/status", "/api/v1/apps/ddns/status", "/api/v1/apps/sources", "/api/v1/apps/cloudflared/status", "/api/v1/apps/paopaodns/rules"} {
			rec := call(http.MethodGet, endpoint, "")
			if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("%s %s status=%d", role, endpoint, rec.Code)
			}
			if role != auth.RoleSuperAdmin {
				for _, secret := range []string{"fixture-secret-YAML", "fixture-password", "fixture-source-token", "fixture-rule-secret"} {
					if strings.Contains(rec.Body.String(), secret) {
						t.Fatalf("%s leaked credentials at %s", role, endpoint)
					}
				}
			} else if endpoint == "/api/v1/apps/substore/status" && !strings.Contains(rec.Body.String(), "fixture-secret-YAML") {
				t.Fatal("superadmin deployment editor lost its own config")
			}
		}
		before := diagnostics.Load()
		log := call(http.MethodPost, "/api/v1/apps/substore/diag", `{"action":"logs"}`)
		if role != auth.RoleSuperAdmin {
			if log.Code != http.StatusForbidden || diagnostics.Load() != before {
				t.Fatalf("ordinary role fetched raw logs: %d", log.Code)
			}
		} else if log.Code != 200 || strings.Contains(log.Body.String(), "fixture-source-token") || strings.Contains(log.Body.String(), "fixture-password") {
			t.Fatal("admin diagnostic did not redact URL credentials")
		}
		probe := call(http.MethodPost, "/api/v1/apps/substore/diag", `{"action":"probe"}`)
		if probe.Code != 200 || strings.Contains(probe.Body.String(), "fixture-source-token") {
			t.Fatalf("safe diagnostic failed: %d", probe.Code)
		}
	}
}

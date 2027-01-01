package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/ipc"
)

func TestClashProxyRejectsUntrustedTargetAndForwardsSafeTarget(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "Bearer fixture-secret" || r.URL.Path != "/version" {
			t.Errorf("unexpected forwarded request path or credentials")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sock := filepath.Join(dir, "nexproxy.sock")
	addresses := make(chan string, 1)
	srv := &ipc.Server{SocketPath: sock, AllowedUIDs: map[uint32]bool{uint32(os.Getuid()): true}, Handlers: map[string]ipc.Handler{
		"np_zashboard_runtime_meta": func(ctx context.Context, _ ipc.PeerCred, _ ipc.Request) (any, error) {
			select {
			case address := <-addresses:
				return zashboardRuntimeInfo{ClashAPIEnabled: true, RuntimeRunning: true, ClashAPIListen: address, ClashAPISecret: "fixture-secret"}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	}}
	go srv.ListenAndServe(ctx)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(sock); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fixture socket not ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	manager := auth.NewManager()
	if err := manager.CreateUser("admin", "FixturePass#2027!", auth.RoleSuperAdmin); err != nil {
		t.Fatal(err)
	}
	session, err := manager.Login("127.0.0.1", "admin", "FixturePass#2027!")
	if err != nil {
		t.Fatal(err)
	}
	handler := (&Server{Auth: manager, OmniaSocket: sock}).Handler()
	for _, tc := range []struct {
		address string
		status  int
	}{
		{"127.0.0.1:80@example.invalid", http.StatusBadGateway},
		{strings.TrimPrefix(upstream.URL, "http://"), http.StatusOK},
	} {
		addresses <- tc.address
		req := httptest.NewRequest(http.MethodGet, "/api/v1/nexproxy/clash-api/version", nil)
		req.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: session.ID})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%q expected %d got %d: %s", tc.address, tc.status, rec.Code, rec.Body.String())
		}
	}
	// Fixed dashboard cannot be replaced, including by the superadmin.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nexproxy/zashboard/install", strings.NewReader(`{"zip_base64":"fixture"}`))
	req.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: session.ID})
	req.Header.Set("X-CSRF-Token", session.CSRFToken)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("dashboard replacement status=%d", rec.Code)
	}
}

func TestScheduleAuthorityDerivedFromSession(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "ctl.sock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	approvals := make(chan bool, 3)
	srv := &ipc.Server{SocketPath: sock, AllowedUIDs: map[uint32]bool{uint32(os.Getuid()): true}, Handlers: map[string]ipc.Handler{
		"sys_sched_run": func(_ context.Context, _ ipc.PeerCred, req ipc.Request) (any, error) {
			var p struct {
				Authorized bool `json:"authorized_disruptive"`
			}
			if err := json.Unmarshal(req.Payload, &p); err != nil {
				return nil, err
			}
			approvals <- p.Authorized
			return map[string]bool{"approved": p.Authorized}, nil
		},
	}}
	go srv.ListenAndServe(ctx)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(sock); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fixture socket not ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	manager := auth.NewManager()
	for _, user := range []struct {
		name string
		role auth.Role
	}{{"admin", auth.RoleSuperAdmin}, {"operator", auth.RoleOperator}} {
		if err := manager.CreateUser(user.name, "FixturePass#2027!", user.role); err != nil {
			t.Fatal(err)
		}
	}
	handler := (&Server{Auth: manager, CtlSocketPath: sock}).Handler()
	for _, tc := range []struct {
		user, body string
		code       int
		approved   bool
	}{
		{"operator", `{"id":"reboot","authorized_disruptive":true}`, 200, false},
		{"operator", `{"id":"reboot","reauth_password":"FixturePass#2027!"}`, 403, false},
		{"admin", `{"id":"reboot","reauth_password":"wrong"}`, 403, false},
		{"admin", `{"id":"reboot","reauth_password":"FixturePass#2027!"}`, 200, true},
	} {
		session, err := manager.Login("127.0.0.1", tc.user, "FixturePass#2027!")
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/system/schedules/run", strings.NewReader(tc.body))
		req.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: session.ID})
		req.Header.Set("X-CSRF-Token", session.CSRFToken)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Fatalf("%s expected %d got %d: %s", tc.user, tc.code, rec.Code, rec.Body.String())
		}
		if tc.code == 200 {
			if got := <-approvals; got != tc.approved {
				t.Fatalf("incorrect authority: %v", got)
			}
		}
	}
}

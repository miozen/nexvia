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

func TestNexviaAPIAuthRBACCSRFAndCtlProxy(t *testing.T) {
	// Start mock nexvia-ctl UDS server
	sock := filepath.Join(t.TempDir(), "ctl.sock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctlSrv := &ipc.Server{
		SocketPath:  sock,
		AllowedUIDs: map[uint32]bool{uint32(os.Getuid()): true},
		Handlers: map[string]ipc.Handler{
			"health": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]string{"status": "ok"}, nil
			},
			"commit_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"version": 1, "op_id": req.OpID}, nil
			},
		},
	}
	go ctlSrv.ListenAndServe(ctx)
	time.Sleep(50 * time.Millisecond)

	mgr := auth.NewManager()
	_ = mgr.CreateUser("admin", "AdminPass#2026!", auth.RoleSuperAdmin)
	_ = mgr.CreateUser("ro", "ReadOnly#2026!", auth.RoleReadOnly)

	api := &Server{Auth: mgr, CtlSocketPath: sock, CookieSecure: true}
	ts := httptest.NewServer(api.Handler())
	defer ts.Close()

	// 1. Forged X-Forwarded-User must be rejected with 401
	reqForge, _ := http.NewRequest("GET", ts.URL+"/api/v1/overview", nil)
	reqForge.Header.Set("X-Forwarded-User", "admin")
	resForge, _ := http.DefaultClient.Do(reqForge)
	if resForge.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on forged header, got %d", resForge.StatusCode)
	}

	login := func(u, p string) (string, string, string) {
		res, err := http.Post(ts.URL+"/api/v1/auth/login", "application/json", strings.NewReader(`{"username":"`+u+`","password":"`+p+`"}`))
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("login %s failed: %v %d", u, err, res.StatusCode)
		}
		var out map[string]string
		_ = json.NewDecoder(res.Body).Decode(&out)
		rawCookie := res.Header.Get("Set-Cookie")
		sid := strings.Split(strings.TrimPrefix(rawCookie, "nexvia_sid="), ";")[0]
		return sid, out["csrf_token"], rawCookie
	}

	adminSID, adminCSRF, adminSetCookie := login("admin", "AdminPass#2026!")
	roSID, roCSRF, _ := login("ro", "ReadOnly#2026!")

	if !strings.Contains(adminSetCookie, "HttpOnly") || !strings.Contains(adminSetCookie, "SameSite=Strict") || !strings.Contains(adminSetCookie, "Secure") {
		t.Fatalf("missing required cookie flags: %s", adminSetCookie)
	}

	doReq := func(method, path, sid, csrf, body string) *http.Response {
		req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		req.Header.Set("Cookie", "nexvia_sid="+sid)
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		req.Header.Set("Idempotency-Key", "op-m2-1")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	// 2. Readonly secret masking
	resRO := doReq("GET", "/api/v1/overview", roSID, "", "")
	var ovw map[string]any
	_ = json.NewDecoder(resRO.Body).Decode(&ovw)
	if ovw["backup_key_hint"] != "***MASKED***" {
		t.Fatalf("expected readonly masking, got %+v", ovw)
	}

	// 3. Missing CSRF rejected with 403
	if res := doReq("POST", "/api/v1/config/base", adminSID, "", `{}`); res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 missing CSRF, got %d", res.StatusCode)
	}

	// 4. Readonly mutation rejected with 403
	if res := doReq("POST", "/api/v1/config/base", roSID, roCSRF, `{}`); res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 readonly mutate, got %d", res.StatusCode)
	}

	// 5. Last superadmin delete rejected with 409
	if res := doReq("DELETE", "/api/v1/users/admin", adminSID, adminCSRF, ""); res.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 last superadmin guard, got %d", res.StatusCode)
	}

	// 6. Valid admin commit proxied cleanly to nexvia-ctl UDS
	resOK := doReq("POST", "/api/v1/config/base", adminSID, adminCSRF, `{}`)
	if resOK.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 ctl proxy commit, got %d", resOK.StatusCode)
	}
}

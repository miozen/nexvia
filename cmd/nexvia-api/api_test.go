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
	"github.com/miozen/nexvia/internal/domain"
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

func TestR1AFirstBootInitPersistenceAndListenGuard(t *testing.T) {
	if err := validateMgmtListenAddr("0.0.0.0:8443"); err == nil {
		t.Fatal("expected wildcard 0.0.0.0:8443 listen to be rejected")
	}
	if err := validateMgmtListenAddr("[::]:8443"); err == nil {
		t.Fatal("expected wildcard [::]:8443 listen to be rejected")
	}
	if err := validateMgmtListenAddr("10.10.10.1:8443"); err != nil {
		t.Fatalf("expected explicit LAN listen allowed, got %v", err)
	}

	sock := filepath.Join(t.TempDir(), "ctl.sock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	initialConfig := make(chan domain.BaseConfig, 1)
	ctlSrv := &ipc.Server{
		SocketPath:  sock,
		AllowedUIDs: map[uint32]bool{uint32(os.Getuid()): true},
		Handlers: map[string]ipc.Handler{
			"health": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"service": "nexvia-ctl"}, nil
			},
			"commit_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var payload struct {
					Config domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &payload); err != nil {
					return nil, err
				}
				initialConfig <- payload.Config
				return map[string]any{"version": 1}, nil
			},
			"get_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"configured": true}, nil
			},
			"get_runtime_state": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"runtime": map[string]any{"hostname": "test-router"}}, nil
			},
		},
	}
	go ctlSrv.ListenAndServe(ctx)
	time.Sleep(50 * time.Millisecond)

	dbPath := filepath.Join(t.TempDir(), "auth.db")
	mgr, err := auth.OpenPersistentManager(dbPath)
	if err != nil {
		t.Fatalf("open persistent auth: %v", err)
	}
	defer mgr.Close()

	api := &Server{Auth: mgr, CtlSocketPath: sock, ListenAddr: "10.10.10.1:8443", CookieSecure: true}
	ts := httptest.NewServer(api.Handler())
	defer ts.Close()

	// 1. Before init -> initialized=false
	stRes, err := http.Get(ts.URL + "/api/v1/init/status")
	if err != nil || stRes.StatusCode != 200 {
		t.Fatalf("init status failed: %v %d", err, stRes.StatusCode)
	}
	var stBody map[string]any
	_ = json.NewDecoder(stRes.Body).Decode(&stBody)
	if stBody["initialized"] != false {
		t.Fatalf("expected initialized=false, got %+v", stBody)
	}

	// 2. Apply first-boot init
	applyRes, err := http.Post(ts.URL+"/api/v1/init/apply", "application/json", strings.NewReader(`{
		"admin_username": "admin",
		"admin_password": "StrongRouterPass#2026!",
		"lan_prefix": "10.10.10.1/24",
		"bound_ports": ["enp2s0"],
		"all_physical_ports": ["enp1s0", "enp2s0"]
	}`))
	if err != nil || applyRes.StatusCode != 200 {
		t.Fatalf("init apply failed: %v %d", err, applyRes.StatusCode)
	}
	select {
	case cfg := <-initialConfig:
		upstreams := cfg.DNS.Upstreams
		if !cfg.DNS.NoPlaintextFallback || len(upstreams) != 2 ||
			!upstreams[0].DoT || !upstreams[0].IsPrimary || upstreams[0].Address != "1.1.1.1" ||
			!upstreams[1].DoT || upstreams[1].IsPrimary || upstreams[1].Address != "1.0.0.1" ||
			upstreams[1].TLSName != "one.one.one.one" {
			t.Fatalf("initial DNS must have primary and alternate authenticated DoT endpoints: %+v", cfg.DNS)
		}
	default:
		t.Fatal("initial configuration was not committed")
	}
	rawCookie := applyRes.Header.Get("Set-Cookie")
	sid := strings.Split(strings.TrimPrefix(rawCookie, "nexvia_sid="), ";")[0]

	// 3. Re-init rejected with 409
	reInitRes, err := http.Post(ts.URL+"/api/v1/init/apply", "application/json", strings.NewReader(`{"admin_username":"x","admin_password":"StrongRouterPass#2026!"}`))
	if err != nil || reInitRes.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 on re-init, got %d err=%v", reInitRes.StatusCode, err)
	}

	// 4. Authenticated runtime status & GET base config succeed
	reqRT, _ := http.NewRequest("GET", ts.URL+"/api/v1/runtime/status", nil)
	reqRT.Header.Set("Cookie", "nexvia_sid="+sid)
	rtRes, err := http.DefaultClient.Do(reqRT)
	if err != nil || rtRes.StatusCode != 200 {
		t.Fatalf("runtime status failed: %v %d", err, rtRes.StatusCode)
	}
	reqCfg, _ := http.NewRequest("GET", ts.URL+"/api/v1/config/base", nil)
	reqCfg.Header.Set("Cookie", "nexvia_sid="+sid)
	cfgRes, err := http.DefaultClient.Do(reqCfg)
	if err != nil || cfgRes.StatusCode != 200 {
		t.Fatalf("get base config failed: %v %d", err, cfgRes.StatusCode)
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/auth"
)

// TestV05OpenAPIRouteZeroDiff enforces bidirectional zero-diff parity between
// all /api/v1/* routes registered in cmd/nexvia-api/main.go and api/openapi.yaml (V05).
func TestV05OpenAPIRouteZeroDiff(t *testing.T) {
	mainSrc, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	specPath := filepath.Join("..", "..", "api", "openapi.yaml")
	specSrc, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}

	routeRe := regexp.MustCompile(`mux\.HandleFunc\("(/api/v1/[^"]+)"`)
	goRoutes := map[string]bool{}
	for _, m := range routeRe.FindAllStringSubmatch(string(mainSrc), -1) {
		p := m[1]
		if p == "/api/v1/users/" {
			p = "/api/v1/users/{username}"
		}
		goRoutes[p] = true
	}

	specRe := regexp.MustCompile(`(?m)^  (/api/v1/[^\s:]+):`)
	specRoutes := map[string]bool{}
	for _, m := range specRe.FindAllStringSubmatch(string(specSrc), -1) {
		specRoutes[m[1]] = true
	}

	t.Logf("OpenAPI unique routes: Go=%d, specification=%d", len(goRoutes), len(specRoutes))

	var missingInSpec []string
	for r := range goRoutes {
		if !specRoutes[r] {
			missingInSpec = append(missingInSpec, r)
		}
	}
	var extraInSpec []string
	for r := range specRoutes {
		if !goRoutes[r] {
			extraInSpec = append(extraInSpec, r)
		}
	}
	sort.Strings(missingInSpec)
	sort.Strings(extraInSpec)
	if len(missingInSpec) > 0 || len(extraInSpec) > 0 {
		t.Fatalf("V05 OpenAPI parity violation:\nmissing in api/openapi.yaml (%d): %s\nextra in api/openapi.yaml (%d): %s",
			len(missingInSpec), strings.Join(missingInSpec, ", "),
			len(extraInSpec), strings.Join(extraInSpec, ", "))
	}
}

// TestAUDP2002RestContractMethodAndRBACEnforcement verifies real HTTP 401/403/405 behavior
// across readonly, operator, and superadmin roles on critical UPG/OPS/APP endpoints (AUD-P2-002).
func TestAUDP2002RestContractMethodAndRBACEnforcement(t *testing.T) {
	am := auth.NewManager()
	_ = am.CreateUser("admin", "AdminPass#2026!", auth.RoleSuperAdmin)
	_ = am.CreateUser("op", "OperPass#2026!", auth.RoleOperator)
	_ = am.CreateUser("ro", "ReadPass#2026!", auth.RoleReadOnly)

	sAdmin, _ := am.Login("127.0.0.1", "admin", "AdminPass#2026!")
	sOp, _ := am.Login("127.0.0.1", "op", "OperPass#2026!")
	sRo, _ := am.Login("127.0.0.1", "ro", "ReadPass#2026!")

	srv := &Server{Auth: am}
	h := srv.Handler()

	doReq := func(method, path string, sess *auth.Session) int {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		if sess != nil {
			req.AddCookie(&http.Cookie{Name: "nexvia_sid", Value: sess.ID})
			req.Header.Set("X-CSRF-Token", sess.CSRFToken)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	// 1. Unauthenticated MUST return 401
	for _, ep := range []string{"/api/v1/system/upgrade/settings", "/api/v1/apps", "/api/v1/system/maint-ssh"} {
		if code := doReq(http.MethodGet, ep, nil); code != http.StatusUnauthorized {
			t.Fatalf("AUD-P2-002: unauthenticated GET %s expected 401, got %d", ep, code)
		}
	}

	// 2. readonly MUST receive 403 on mutating superadmin/operator endpoints
	for _, ep := range []string{"/api/v1/system/upgrade/offline", "/api/v1/apps/install", "/api/v1/system/maint-ssh"} {
		if code := doReq(http.MethodPost, ep, sRo); code != http.StatusForbidden {
			t.Fatalf("AUD-P2-002: readonly POST %s expected 403, got %d", ep, code)
		}
	}

	// 3. operator MUST receive 403 on superadmin-only endpoints
	for _, ep := range []string{"/api/v1/system/upgrade/offline", "/api/v1/apps/install", "/api/v1/system/maint-ssh"} {
		if code := doReq(http.MethodPost, ep, sOp); code != http.StatusForbidden {
			t.Fatalf("AUD-P2-002: operator POST %s expected 403, got %d", ep, code)
		}
	}

	// 4. Wrong HTTP method on GET-only or POST-only endpoints MUST return 405
	if code := doReq(http.MethodGet, "/api/v1/system/upgrade/offline", sAdmin); code != http.StatusMethodNotAllowed {
		t.Fatalf("AUD-P2-002: GET /api/v1/system/upgrade/offline expected 405, got %d", code)
	}
	if code := doReq(http.MethodDelete, "/api/v1/apps/install", sAdmin); code != http.StatusMethodNotAllowed {
		t.Fatalf("AUD-P2-002: DELETE /api/v1/apps/install expected 405, got %d", code)
	}
}

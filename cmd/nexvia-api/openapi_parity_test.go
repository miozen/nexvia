package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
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

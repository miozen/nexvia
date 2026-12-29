package ops

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAPTSourcesRoundTripAndValidation(t *testing.T) {
	entries := []APTSourceEntry{
		{
			Name:       "清华大学镜像源 (TUNA)",
			Types:      "deb",
			URI:        "https://mirrors.tuna.tsinghua.edu.cn/debian",
			Suites:     "trixie",
			Components: "main contrib non-free-firmware",
			Enabled:    true,
		},
		{
			Name:       "中科大镜像源 (已停用)",
			Types:      "deb",
			URI:        "https://mirrors.ustc.edu.cn/debian",
			Suites:     "trixie-updates",
			Components: "main contrib non-free-firmware",
			Enabled:    false,
		},
	}

	tmp := filepath.Join(t.TempDir(), "nexvia-managed.list")
	if _, err := SaveManagedAPTSources(context.Background(), tmp, entries, false); err != nil {
		t.Fatalf("SaveManagedAPTSources failed: %v", err)
	}

	parsed := ReadStructuredAPTSources(tmp)
	foundManaged := 0
	for _, e := range parsed {
		if !e.Managed {
			continue
		}
		foundManaged++
		if foundManaged == 1 {
			if e.Name != "清华大学镜像源 (TUNA)" || !e.Enabled || e.Suites != "trixie" {
				t.Fatalf("unexpected first entry: %+v", e)
			}
		}
		if foundManaged == 2 {
			if e.Name != "中科大镜像源 (已停用)" || e.Enabled || e.Suites != "trixie-updates" {
				t.Fatalf("unexpected second entry: %+v", e)
			}
		}
	}
	if foundManaged != 2 {
		t.Fatalf("expected 2 managed entries, got %d", foundManaged)
	}

	// Reject injection / bad scheme
	badCases := []APTSourceEntry{
		{Types: "deb", URI: "ftp://bad.example/debian", Suites: "trixie", Components: "main", Enabled: true},
		{Types: "exec", URI: "https://deb.debian.org/debian", Suites: "trixie", Components: "main", Enabled: true},
		{Types: "deb", URI: "https://deb.debian.org/debian", Suites: "trixie;rm -rf /", Components: "main", Enabled: true},
		{Types: "deb", URI: "https://deb.debian.org/debian", Suites: "trixie", Components: "", Enabled: true},
	}
	for i, bad := range badCases {
		if err := ValidateAPTSourceEntry(bad); err == nil {
			t.Fatalf("case %d: expected validation error for %+v", i, bad)
		}
	}
}

func TestParseAPTSourcesListCdromWithSpaces(t *testing.T) {
	line := "deb cdrom:[Debian GNU/Linux 13.4.0 _Trixie_ - Official amd64 DVD Binary-1 20260314-09:50]/ trixie contrib main non-free-firmware\n"
	parsed := ParseAPTSourcesList(line, false, "/etc/apt/sources.list")
	if len(parsed) != 1 {
		t.Fatalf("expected 1 cdrom entry, got %d", len(parsed))
	}
	if !strings.HasPrefix(parsed[0].URI, "cdrom:[Debian GNU/Linux") || parsed[0].Suites != "trixie" || parsed[0].Components != "contrib main non-free-firmware" {
		t.Fatalf("unexpected cdrom parse result: %+v", parsed[0])
	}
}

func TestInspectDEBFromURLStrictProxyRejectsEmptyProxy(t *testing.T) {
	_, _, err := InspectDEBFromURL(context.Background(), "https://github.com/example/app/releases/download/v1.0/app.deb", "strict_proxy", "")
	if err == nil || !strings.Contains(err.Error(), "拒绝降级直连") {
		t.Fatalf("expected strict_proxy rejection without proxy URL, got: %v", err)
	}
}

func TestInspectDEBURLOutboundModesAndRedirect(t *testing.T) {
	var directHits, proxyHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		directHits.Add(1)
		http.Error(w, "fixture", http.StatusBadRequest)
	}))
	defer target.Close()
	for _, mode := range []string{"", "strict-proxy", "direct", "unknown"} {
		if _, _, err := InspectDEBFromURL(context.Background(), target.URL, mode, ""); err == nil {
			t.Fatalf("invalid mode %q accepted", mode)
		}
	}
	for _, proxy := range []string{"", "file:///bad", "http://127.0.0.1:0"} {
		if _, _, err := InspectDEBFromURL(context.Background(), target.URL, "strict_proxy", proxy); err == nil {
			t.Fatalf("invalid or unavailable proxy %q accepted", proxy)
		}
	}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if proxyHits.Add(1) == 1 {
			http.Redirect(w, r, target.URL+"/redirected", http.StatusFound)
			return
		}
		http.Error(w, "proxy failure", http.StatusBadGateway)
	}))
	defer proxy.Close()
	if _, _, err := InspectDEBFromURL(context.Background(), target.URL, "strict_proxy", proxy.URL); err == nil {
		t.Fatal("failed proxy redirect reported success")
	}
	if directHits.Load() != 0 || proxyHits.Load() != 2 {
		t.Fatalf("unexpected direct=%d proxy=%d hits", directHits.Load(), proxyHits.Load())
	}
	_, _, _ = InspectDEBFromURL(context.Background(), target.URL, "direct_wan", "")
	if directHits.Load() != 1 {
		t.Fatalf("explicit direct request not observed: %d", directHits.Load())
	}
}

func TestSaveManagedAPTSourcesMissingVerifier(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nexvia-managed.list")
	original := []byte("# original source\n")
	if err := os.WriteFile(path, original, 0o640); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	entries := []APTSourceEntry{{URI: "https://deb.debian.org/debian", Suites: "trixie", Components: "main", Enabled: true}}
	if _, err := SaveManagedAPTSources(context.Background(), path, entries, true); err == nil {
		t.Fatal("missing apt verifier was accepted")
	}
	current, err := os.ReadFile(path)
	if err != nil || string(current) != string(original) {
		t.Fatalf("original source not preserved: %q, %v", current, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("original source permissions not preserved: %v, %v", info, err)
	}
}

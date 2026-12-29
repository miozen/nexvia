package ops

import (
	"context"
	"path/filepath"
	"strings"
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

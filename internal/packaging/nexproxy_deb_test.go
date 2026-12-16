package packaging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNexProxyUnifiedDEBPackagingInvariants(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "packaging", "deb", "build_debs.sh"))
	if err != nil {
		t.Fatalf("read build_debs.sh: %v", err)
	}
	script := string(raw)
	for _, want := range []string{
		"Package: nexproxy",
		"Replaces: nexvia-omnia",
		"Conflicts: nexvia-omnia",
		"nexproxy.service",
		"-migrate-legacy=true",
		"/usr/share/nexvia/apps/nexproxy/app-manifest.json",
		"/var/lib/nexvia/apps/nexproxy",
		"/etc/nexvia/apps/nexproxy",
		"cap.proxy.level2_handoff",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("build_debs.sh missing D3/O04 nexproxy DEB requirement %q", want)
		}
	}
}

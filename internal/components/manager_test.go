package components

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/contract"
)

func TestComponentLifecycleDiskGuardDualOutboundAndCGNAT(t *testing.T) {
	m := NewManager()

	// All optional components MUST be uninstalled by default
	for _, c := range m.List() {
		if c.Installed || c.State != StateNotInstalled {
			t.Fatalf("optional component %s must default to NOT_INSTALLED", c.ID)
		}
	}

	// J4125 16GB disk guard rejects low free space
	if err := m.Install("substore", "2.44.51", contract.SourceOnlineOfficial, strings.Repeat("a", 64), 512, ""); err == nil {
		t.Fatal("expected install to fail when free space < 1024 MiB")
	}

	// Successful install cleans cache dir
	cacheDir := t.TempDir()
	cachedPkg := filepath.Join(cacheDir, "substore.tmp")
	_ = os.WriteFile(cachedPkg, []byte("cached"), 0o600)
	if err := m.Install("substore", "2.44.51", contract.SourceOnlineOfficial, strings.Repeat("b", 64), 4096, cacheDir); err != nil {
		t.Fatalf("install substore: %v", err)
	}
	if _, err := os.Stat(cachedPkg); !os.IsNotExist(err) {
		t.Fatal("expected install cache to be cleaned automatically")
	}

	// T03-11: strict_proxy updater with Omnia uninstalled -> PENDING_CONFIG, zero direct fallback
	_, st, err := m.ResolveUpdaterOutbound("substore", false)
	if err == nil || st != StatePendingConfig {
		t.Fatalf("expected PENDING_CONFIG when Omnia absent, got st=%s err=%v", st, err)
	}

	// Install Omnia, proxy still dead -> FAILED, zero direct fallback
	_ = m.Install("omnia", "0.1.0", contract.SourceISOSnapshot, strings.Repeat("c", 64), 4096, "")
	_, st2, err2 := m.ResolveUpdaterOutbound("substore", false)
	if err2 == nil || st2 != StateFailed {
		t.Fatalf("expected FAILED when Omnia proxy dead, got st=%s err=%v", st2, err2)
	}

	// CGNAT detection for DDNS (EXT-03)
	if !IsCGNAT("100.64.12.34") || IsCGNAT("203.0.113.2") {
		t.Fatal("CGNAT detection failed")
	}
}

package coremgr

import (
	"github.com/miozen/nexvia/internal/nexproxy/storage"
	"os"
	"path/filepath"
	"testing"
)

func TestZashboardIgnoresLegacyWritableResource(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "zashboard")
	if err := os.Mkdir(old, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "index.html"), []byte("untrusted"), 0600); err != nil {
		t.Fatal(err)
	}
	manager := NewManager(storage.NewDomainStore(dir))
	if selected, source := manager.ResolveZashboardDir(dir); selected == old || source == "data" {
		t.Fatal("writable resource selected")
	}
}

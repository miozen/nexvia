package coremgr

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func makeTestZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestZashboardInstallFromZipAndOnline(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))

	// Initially not installed in temp dataDir (unless host happens to have /usr/share/nexproxy/zashboard)
	zipPayload := makeTestZip(t, map[string]string{
		"dist/index.html":        "<!doctype html><html><body>zashboard</body></html>",
		"dist/assets/app.js":     "console.log('ok');",
		"dist/assets/style.css":  "body{}",
	})

	st, err := mgr.InstallZashboardFromZip(zipPayload, dir)
	if err != nil || !st.Installed || st.Source != "data" || st.AssetCount != 3 {
		t.Fatalf("InstallZashboardFromZip failed: %+v err=%v", st, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "zashboard", "index.html")); err != nil {
		t.Fatalf("expected stripped index.html in zashboard root: %v", err)
	}

	// Online install via httptest server
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(zipPayload)
	}))
	defer srv.Close()

	if _, err := mgr.SaveSource(SingBoxSourceConfig{
		Channel:      "stable",
		URL:          DefaultSingBoxReleaseAPI,
		OutboundMode: "direct_wan",
	}); err != nil {
		t.Fatalf("SaveSource: %v", err)
	}
	ps := mgr.GetRuntimeSettings()
	ps.DashboardURL = srv.URL + "/dist-sarasa-only.zip"
	if _, err := mgr.SaveRuntimeSettings(ps); err != nil {
		t.Fatalf("SaveRuntimeSettings: %v", err)
	}

	dir2 := t.TempDir()
	st2, err := mgr.InstallZashboardOnline(context.Background(), dir2, "")
	if err != nil || !st2.Installed || st2.AssetCount != 3 {
		t.Fatalf("InstallZashboardOnline failed: %+v err=%v", st2, err)
	}
}

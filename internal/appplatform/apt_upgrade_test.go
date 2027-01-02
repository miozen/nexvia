package appplatform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAppAPTProxyConfiguration(t *testing.T) {
	dir := t.TempDir()
	if _, err := os.Stat("/usr/lib/apt/methods/http"); err != nil {
		t.Skip("requires Debian-compatible APT")
	}
	source := filepath.Join(dir, "sources.list")
	parts := filepath.Join(dir, "sources")
	if err := os.Mkdir(parts, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("deb https://example.test/debian stable main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parts, "nexvia-offline.list"), []byte("deb [trusted=yes] file:/opt/nexvia-repo ./\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	config, err := writeAppAPTConfig(filepath.Join(dir, "stage"), source, parts, "strict_proxy", "http://127.0.0.1:7890")
	if err != nil {
		t.Fatal(err)
	}
	// APT reads -c after its default configuration. Inject per-host overrides
	// to verify that the final effective configuration clears them.
	inherited := filepath.Join(dir, "inherited.conf")
	if err := os.WriteFile(inherited, []byte(`Acquire::http::Proxy::example.test "DIRECT"; Acquire::https::Proxy-Auto-Detect "/bin/false";`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APT_CONFIG", inherited)
	out, err := (OSCommandRunner{}).Run(context.Background(), "apt-config", "-c", config, "dump")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `Acquire::http::Proxy "http://127.0.0.1:7890";`) || strings.Contains(out, "Proxy::example.test") || strings.Contains(out, `Proxy-Auto-Detect "/bin/false"`) {
		t.Fatal("APT proxy inheritance not isolated")
	}
	if _, err := os.Stat(filepath.Join(dir, "stage", "sources.list.d", "nexvia-offline.list")); !os.IsNotExist(err) {
		t.Fatal("unsigned installation-only offline repository entered online APT upgrade")
	}
	if err := os.WriteFile(filepath.Join(parts, "disabled.sources"), []byte("Types: deb\nURIs: https://example.test/debian\nSuites: stable\nComponents: main\nEnabled: no\nTrusted: yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	directConfig, err := writeAppAPTConfig(filepath.Join(dir, "direct"), source, parts, "direct_wan", "http://ignored.test:8080")
	if err != nil {
		t.Fatal(err)
	}
	directOut, err := (OSCommandRunner{}).Run(context.Background(), "apt-config", "-c", directConfig, "dump")
	if err != nil || !strings.Contains(directOut, `Acquire::http::Proxy "DIRECT";`) || !strings.Contains(directOut, `Acquire::https::Proxy "DIRECT";`) {
		t.Fatal("direct APT proxy isolation failed")
	}
	info, err := os.Stat(filepath.Join(dir, "direct", "sources.list.d", "disabled.sources"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("restricted source permissions were broadened")
	}

	if err := os.WriteFile(filepath.Join(parts, "untrusted.list"), []byte("deb [trusted=yes] https://bad.test/ stable main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := writeAppAPTConfig(filepath.Join(dir, "bad-stage"), source, parts, "direct_wan", ""); err == nil {
		t.Fatal("unsigned network repository accepted")
	}
}

func TestIsolatedAPTComponentUpgrade(t *testing.T) {
	if os.Getenv("NEXVIA_ISOLATED_APT_TEST") != "1" {
		t.Skip("requires disposable Debian VM and signed local APT fixture")
	}
	fixture := os.Getenv("NEXVIA_APT_FIXTURE_DIR")
	if !strings.HasPrefix(fixture, "/tmp/nexvia-apt-fixture.") {
		t.Fatal("requires isolated APT fixture directory")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	pkg := "sample-apt-upgrade"
	oldPath := filepath.Join(fixture, "good", pkg+"_1.0.0-1_amd64.deb")
	oldBytes, err := os.ReadFile(oldPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(oldBytes)
	dir := t.TempDir()
	pm := NewPlatformManager(filepath.Join(dir, "state"))
	d := NewHostDriver(pm)
	d.ConfigRoot = filepath.Join(dir, "config")
	d.DataRoot = filepath.Join(dir, "data")
	m := AppManifest{
		SchemaVersion: SupportedSchemaVersion, ContractVersion: CurrentContractVersion,
		AppID: pkg, DisplayName: "APT fixture", Summary: "Isolated signed APT package", Version: "1.0.0-1", VersionScheme: "deb",
		Publisher:    PublisherSpec{ID: "fixture", Name: "Fixture", License: "MIT"},
		NexViaCompat: NexViaCompat{MinVersion: "0.1.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
		DeployType:   "deb", Deb: &DebSpec{PackageName: pkg, SystemdUnit: pkg + ".service"},
		Artifacts: ArtifactsSpec{SourceType: "manual_offline", Files: []ArtifactFile{{Path: filepath.Base(oldPath), SHA256: hex.EncodeToString(sum[:])}}, Signature: SignatureSpec{Scheme: "none"}},
		Runtime:   RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "systemd", Target: pkg + ".service"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "strict_proxy"}},
		UIEntry:   UIEntrySpec{Mode: "standard_schema", MenuSlot: "extensions"},
		Data:      DataSpec{ConfigDir: "/etc/nexvia/apps/" + pkg, DataDir: "/var/lib/nexvia/apps/" + pkg, UninstallKeepDataDefault: true},
	}
	if _, err := d.InstallOrUpgrade(ctx, HostInstallRequest{Manifest: &m, DebFilePath: oldPath, ExpectedSHA: m.Artifacts.Files[0].SHA256, ConfirmedSHA256: m.Artifacts.Files[0].SHA256, AdminRiskConfirmed: true}); err != nil {
		t.Fatalf("initial real DEB install: %v", err)
	}
	var directHits, proxyHits atomic.Int32
	var broken, tamperSignature atomic.Bool
	repo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-NexVia-Fixture-Proxy") == "" {
			directHits.Add(1)
		}
		name := "good"
		if broken.Load() {
			name = "bad"
		}
		if tamperSignature.Load() && strings.HasSuffix(r.URL.Path, "/InRelease") {
			data, err := os.ReadFile(filepath.Join(fixture, name, "InRelease"))
			if err != nil {
				http.Error(w, "fixture unavailable", 500)
				return
			}
			_, _ = w.Write(bytes.Replace(data, []byte("Origin: NexVia isolated test fixture"), []byte("Origin: tampered fixture"), 1))
			return
		}
		http.FileServer(http.Dir(filepath.Join(fixture, name))).ServeHTTP(w, r)
	}))
	defer repo.Close()
	// A real HTTP proxy receives APT's absolute request URIs, then forwards only
	// to the local signed test archive. No external endpoint exists.
	transport := &http.Transport{Proxy: nil}
	defer transport.CloseIdleConnections()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		if !strings.HasPrefix(r.RequestURI, repo.URL+"/") {
			http.Error(w, "unexpected destination", 400)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, r.RequestURI, nil)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		req.Header.Set("X-NexVia-Fixture-Proxy", "yes")
		response, err := transport.RoundTrip(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer response.Body.Close()
		for name, values := range response.Header {
			for _, value := range values {
				w.Header().Add(name, value)
			}
		}
		w.WriteHeader(response.StatusCode)
		_, _ = io.Copy(w, response.Body)
	}))
	defer proxy.Close()
	d.aptSourceList = filepath.Join(dir, "sources.list")
	d.aptSourceParts = filepath.Join(dir, "sources")
	if err := os.MkdirAll(d.aptSourceParts, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.aptSourceList, []byte(fmt.Sprintf("deb [signed-by=%s] %s ./\n", filepath.Join(fixture, "key.gpg"), repo.URL)), 0o644); err != nil {
		t.Fatal(err)
	}
	sources := NewUpdateSourceStore(filepath.Join(dir, "update-sources.json"))
	if _, err := sources.Save(AppUpdateSource{AppID: pkg, SourceType: "apt", APTPackage: pkg}); err != nil {
		t.Fatal(err)
	}
	req := AppUpgradeRequest{AppID: pkg, OutboundMode: "strict_proxy", ProxyURL: proxy.URL, Preview: true}
	dead := req
	dead.ProxyURL = "http://127.0.0.1:1"
	if _, err := d.UpgradeFromSource(ctx, sources, dead); err == nil || directHits.Load() != 0 {
		t.Fatal("unavailable strict APT proxy did not fail closed")
	}
	tamperSignature.Store(true)
	if _, err := d.UpgradeFromSource(ctx, sources, req); err == nil {
		t.Fatal("tampered signed APT metadata accepted")
	}
	tamperSignature.Store(false)
	if version, err := d.installedDEBVersion(ctx, pkg); err != nil || version != "1.0.0-1" {
		t.Fatalf("negative APT preview changed package: %s %v", version, err)
	}
	preview, err := d.UpgradeFromSource(ctx, sources, req)
	if err != nil || preview.TargetVersion != "2.0.0-1" || preview.ArtifactSHA256 == "" {
		t.Fatalf("signed APT upgrade preview: %+v %v", preview, err)
	}
	req.Preview = false
	if _, err := d.UpgradeFromSource(ctx, sources, req); err == nil {
		t.Fatal("unconfirmed APT upgrade accepted")
	}
	req.ConfirmedSHA256 = preview.ArtifactSHA256
	result, err := d.UpgradeFromSource(ctx, sources, req)
	if err != nil || result.TargetVersion != "2.0.0-1" {
		t.Fatalf("real signed APT upgrade: %+v %v", result, err)
	}
	if version, err := d.installedDEBVersion(ctx, pkg); err != nil || version != "2.0.0-1" {
		t.Fatalf("actual package version: %s %v", version, err)
	}
	broken.Store(true)
	req.Preview = true
	bad, err := d.UpgradeFromSource(ctx, sources, req)
	if err != nil || bad.TargetVersion != "3.0.0-1" {
		t.Fatalf("broken package preview: %+v %v", bad, err)
	}
	req.Preview, req.ConfirmedSHA256 = false, bad.ArtifactSHA256
	if _, err := d.UpgradeFromSource(ctx, sources, req); err == nil {
		t.Fatal("bad package start accepted")
	}
	if version, err := d.installedDEBVersion(ctx, pkg); err != nil || version != "2.0.0-1" {
		t.Fatalf("automatic APT recovery version: %s %v", version, err)
	}
	rec, _ := pm.GetApp(pkg)
	if rec.InstalledVersion != "2.0.0-1" || rec.RunState != RunRunning {
		t.Fatalf("registry after APT recovery: %+v", rec)
	}
	if _, err := d.RollbackApp(ctx, pkg); err != nil {
		t.Fatal(err)
	}
	if version, err := d.installedDEBVersion(ctx, pkg); err != nil || version != "1.0.0-1" {
		t.Fatalf("manual APT recovery version: %s %v", version, err)
	}
	if directHits.Load() != 0 || proxyHits.Load() == 0 {
		t.Fatalf("strict proxy traffic direct=%d proxy=%d", directHits.Load(), proxyHits.Load())
	}
	t.Logf("real signed APT upgrade and recovery: strict proxy requests=%d, direct=%d", proxyHits.Load(), directHits.Load())
}

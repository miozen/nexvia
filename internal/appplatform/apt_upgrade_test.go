package appplatform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/miozen/nexvia/internal/ipc"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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
	_, _ = (OSCommandRunner{}).Run(ctx, "dpkg", "-r", pkg)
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

// Native local DEB install needs a signed dependency that is absent from the
// disposable guest. The exact same signed fixture used by the APT upgrade test
// supplies it, via a real loopback HTTP proxy only.
func TestIsolatedNativeDEBDependencies(t *testing.T) {
	if os.Getenv("NEXVIA_ISOLATED_APT_TEST") != "1" {
		t.Skip("requires disposable Debian VM")
	}
	fixture := os.Getenv("NEXVIA_APT_FIXTURE_DIR")
	if !strings.HasPrefix(fixture, "/tmp/nexvia-apt-fixture.") {
		t.Fatal("requires signed fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	dir := t.TempDir()
	pm := NewPlatformManager(filepath.Join(dir, "state"))
	d := NewHostDriver(pm)
	d.ConfigRoot, d.DataRoot = filepath.Join(dir, "config"), filepath.Join(dir, "data")
	dependency := "sample-apt-upgrade"
	// These are uniquely named fixture packages in this disposable guest.
	for _, pkg := range []string{"sample-native-real", "sample-native-bad", dependency} {
		_, _ = d.Runner.Run(ctx, "dpkg", "-r", pkg)
	}
	defer func() {
		for _, pkg := range []string{"sample-native-real", "sample-native-bad", dependency} {
			_, _ = d.Runner.Run(context.Background(), "dpkg", "-r", pkg)
		}
	}()
	var direct, via atomic.Int32
	repo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-NexVia-Fixture-Proxy") == "" {
			direct.Add(1)
		}
		http.FileServer(http.Dir(filepath.Join(fixture, "good"))).ServeHTTP(w, r)
	}))
	defer repo.Close()
	transport := &http.Transport{Proxy: nil}
	defer transport.CloseIdleConnections()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		via.Add(1)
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
		for k, values := range response.Header {
			for _, v := range values {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(response.StatusCode)
		_, _ = io.Copy(w, response.Body)
	}))
	defer proxy.Close()
	d.aptSourceList, d.aptSourceParts = filepath.Join(dir, "sources.list"), filepath.Join(dir, "sources")
	if err := os.MkdirAll(d.aptSourceParts, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.aptSourceList, []byte(fmt.Sprintf("deb [signed-by=%s] %s ./\n", filepath.Join(fixture, "key.gpg"), repo.URL)), 0644); err != nil {
		t.Fatal(err)
	}
	build := func(pkg, version string, broken bool) (AppManifest, string) {
		t.Helper()
		root := filepath.Join(dir, pkg+"-"+version)
		for _, p := range []string{"DEBIAN", "lib/systemd/system"} {
			if err := os.MkdirAll(filepath.Join(root, p), 0755); err != nil {
				t.Fatal(err)
			}
		}
		ctrl := fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: amd64\nMaintainer: NexVia test <test@example.org>\nDepends: %s (>= 2.0.0-1)\nDescription: isolated native dependency fixture\n", pkg, version, dependency)
		if err := os.WriteFile(filepath.Join(root, "DEBIAN", "control"), []byte(ctrl), 0644); err != nil {
			t.Fatal(err)
		}
		command := "/bin/sleep infinity"
		if broken {
			command = "/nonexistent-native-service"
		}
		unit := fmt.Sprintf("[Service]\nType=exec\nExecStart=%s\n[Install]\nWantedBy=multi-user.target\n", command)
		if err := os.WriteFile(filepath.Join(root, "lib/systemd/system", pkg+".service"), []byte(unit), 0644); err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(dir, pkg+"-"+version+".deb")
		if out, err := d.Runner.Run(ctx, "dpkg-deb", "--build", root, dest); err != nil {
			t.Fatalf("build fixture: %v %s", err, out)
		}
		raw, err := os.ReadFile(dest)
		if err != nil {
			t.Fatal(err)
		}
		m := sampleDynamicDEBManifest(version, sha256Hex(raw))
		m.AppID, m.DisplayName = pkg, pkg
		m.Deb = &DebSpec{PackageName: pkg, SystemdUnit: pkg + ".service"}
		m.Artifacts.Files[0].Path = filepath.Base(dest)
		m.Runtime.HealthCheck.Target = pkg + ".service"
		m.Data.ConfigDir, m.Data.DataDir = "/etc/nexvia/apps/"+pkg, "/var/lib/nexvia/apps/"+pkg
		return m, dest
	}
	m, p := build("sample-native-real", "1.0.0-1", false)
	req := HostInstallRequest{Manifest: &m, DebFilePath: p, AdminRiskConfirmed: true, OutboundMode: "strict_proxy", ProxyURL: "http://127.0.0.1:1"}
	if _, err := d.InstallOrUpgrade(ctx, req); err == nil {
		t.Fatal("dead proxy permitted dependency repair")
	}
	if _, err := d.installedDEBVersion(ctx, m.AppID); err == nil {
		t.Fatal("failed dependency preflight installed target")
	}
	if _, err := d.installedDEBVersion(ctx, dependency); err == nil {
		t.Fatal("failed dependency preflight installed dependency")
	}
	req.ProxyURL = proxy.URL
	res, err := d.InstallOrUpgrade(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.App.RunState != RunRunning {
		t.Fatal("actual native service not running")
	}
	if version, err := d.installedDEBVersion(ctx, dependency); err != nil || version != "2.0.0-1" {
		t.Fatalf("dependency not installed: %s %v", version, err)
	}
	if direct.Load() != 0 || via.Load() == 0 {
		t.Fatalf("strict proxy direct=%d via=%d", direct.Load(), via.Load())
	}
	t.Logf("actual signed dependency installation passed, strict proxy=%d direct=%d", via.Load(), direct.Load())
	bad, bp := build("sample-native-bad", "1.0.0-1", true)
	badReq := HostInstallRequest{Manifest: &bad, DebFilePath: bp, AdminRiskConfirmed: true, OutboundMode: "strict_proxy", ProxyURL: proxy.URL}
	if _, err := d.InstallOrUpgrade(ctx, badReq); err == nil {
		t.Fatal("bad systemd service accepted")
	}
	if _, err := d.installedDEBVersion(ctx, bad.AppID); err == nil {
		t.Fatal("failed initial package remained installed")
	}
	if _, ok := pm.GetApp(bad.AppID); ok {
		t.Fatal("failed initial package registered")
	}
	badUpdate, bp := build(m.AppID, "2.0.0-1", true)
	badReq.Manifest, badReq.DebFilePath = &badUpdate, bp
	if _, err := d.InstallOrUpgrade(ctx, badReq); err == nil {
		t.Fatal("bad native update accepted")
	}
	if version, err := d.installedDEBVersion(ctx, m.AppID); err != nil || version != m.Version {
		t.Fatalf("native rollback version %s %v", version, err)
	}
	if state, err := d.Runner.Run(ctx, "systemctl", "is-active", m.Deb.SystemdUnit); err != nil || state != "active" {
		t.Fatalf("native rollback runtime: %s %v", state, err)
	}
	t.Log("actual native failed initial systemd activation cleaned target, failed upgrade restored old service and version")

	// Exercise the real ctl entry points from the Web upload and URL workflows.
	ctlBinary := os.Getenv("NEXVIA_NATIVE_CTL")
	if ctlBinary == "" || !strings.HasPrefix(ctlBinary, "/tmp/") {
		t.Fatal("staged isolated ctl binary required")
	}
	for _, pkg := range []string{"sample-native-ingress", "sample-native-url"} {
		_, _ = d.Runner.Run(ctx, "dpkg", "-r", pkg)
	}
	defer func() {
		for _, pkg := range []string{"sample-native-ingress", "sample-native-url"} {
			_, _ = d.Runner.Run(context.Background(), "dpkg", "-r", pkg)
		}
	}()
	socket := filepath.Join(dir, "native-ctl.sock")
	ctlCtx, stop := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctlCtx, ctlBinary, "--socket", socket, "--state-dir", filepath.Join(dir, "ctl-state"), "--render-dir", filepath.Join(dir, "ctl-render"))
	log, err := os.Create(filepath.Join(dir, "ctl.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { stop(); _ = cmd.Wait() }()
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(socket); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("native ctl socket unavailable")
		}
		time.Sleep(100 * time.Millisecond)
	}
	call := func(action string, payload any) ipc.Response {
		t.Helper()
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := ipc.Call(socket, ipc.Request{Action: action, Payload: raw}, 40*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	upload, uploadPath := build("sample-native-ingress", "1.0.0-1", false)
	uploadBytes, err := os.ReadFile(uploadPath)
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(uploadBytes)
	inspect := call("app_deb_inspect", map[string]any{"deb_base64": encoded})
	if !inspect.OK {
		t.Fatalf("actual DEB inspect failed: %v", inspect.Error)
	}
	var meta struct {
		SystemdUnits []string `json:"systemd_units"`
	}
	if err := json.Unmarshal(inspect.Data, &meta); err != nil || len(meta.SystemdUnits) != 1 || meta.SystemdUnits[0] != upload.Deb.SystemdUnit {
		t.Fatalf("actual service detection: %v %v", meta, err)
	}
	uploadRequest := map[string]any{"manifest": map[string]any{"schema_version": "1.0", "app_id": upload.AppID, "display_name": upload.AppID, "version": upload.Version, "deploy_type": "deb", "summary": "native ingress"}, "deb_base64": encoded, "expected_sha256": sha256Hex(uploadBytes), "confirmed_sha256": sha256Hex(uploadBytes), "admin_risk_confirmed": true}
	if resp := call("app_install", uploadRequest); resp.OK || resp.Error != "optional_operation_disabled" {
		t.Fatalf("BASE-D08 upload gate failed: %+v", resp)
	}
	urlManifest, urlPath := build("sample-native-url", "1.0.0-1", false)
	urlBytes, err := os.ReadFile(urlPath)
	if err != nil {
		t.Fatal(err)
	}
	urlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(urlBytes) }))
	defer urlServer.Close()
	urlRequest := map[string]any{"url": urlServer.URL + "/package.deb", "outbound_mode": "direct_wan", "expected_sha256": sha256Hex(urlBytes), "risk_accepted": true}
	if resp := call("app_url_inspect", urlRequest); !resp.OK {
		t.Fatalf("actual URL inspection failed: %v", resp.Error)
	}
	if resp := call("app_url_install", urlRequest); resp.OK || resp.Error != "optional_operation_disabled" {
		t.Fatalf("BASE-D08 URL install gate failed: %+v", resp)
	}
	if _, err := d.installedDEBVersion(ctx, urlManifest.AppID); err == nil {
		t.Fatal("gated URL package installed")
	}
	if _, err := d.installedDEBVersion(ctx, upload.AppID); err == nil {
		t.Fatal("gated upload package installed")
	}
	t.Log("actual UDS package service detection and URL read-only inspection passed; BASE-D08 refused both install mutations")
}

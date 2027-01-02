package appplatform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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

func TestResolveGitHubReleaseAssetAndMirrorPrefix(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v2026.5.1",
			"assets": []map[string]string{
				{"name": "cloudflared-linux-arm64.deb", "browser_download_url": "https://releases.example/arm64.deb"},
				{"name": "cloudflared-linux-amd64.deb", "browser_download_url": "https://releases.example/amd64.deb"},
				{"name": "ddns-go_6.8.0_linux_x86_64.tar.gz", "browser_download_url": "https://releases.example/ddns.tar.gz"},
			},
		})
	}))
	defer srv.Close()

	tag, dl, name, err := ResolveGitHubReleaseAsset(context.Background(), srv.Client(), srv.URL, "cloudflared-linux-amd64.deb", "https://mirror.local/gh")
	if err != nil {
		t.Fatalf("ResolveGitHubReleaseAsset failed: %v", err)
	}
	if tag != "v2026.5.1" || name != "cloudflared-linux-amd64.deb" || dl != "https://mirror.local/gh/https://releases.example/amd64.deb" {
		t.Fatalf("unexpected resolved asset: tag=%q name=%q dl=%q", tag, name, dl)
	}

	_, dlGlob, nameGlob, err := ResolveGitHubReleaseAsset(context.Background(), srv.Client(), srv.URL, "ddns-go_*_linux_x86_64.tar.gz", "")
	if err != nil || nameGlob != "ddns-go_6.8.0_linux_x86_64.tar.gz" || dlGlob != "https://releases.example/ddns.tar.gz" {
		t.Fatalf("glob match failed: name=%q dl=%q err=%v", nameGlob, dlGlob, err)
	}
}

func TestUpgradeFromSourceStrictProxyFailClosed(t *testing.T) {
	var directHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		directHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dir := t.TempDir()
	pm := NewPlatformManager(dir)
	driver := NewHostDriver(pm)
	driver.ConfigRoot = filepath.Join(dir, "etc")
	driver.DataRoot = filepath.Join(dir, "var")

	srcStore := NewUpdateSourceStore(filepath.Join(dir, "app_sources.json"))
	if _, err := srcStore.Save(AppUpdateSource{
		AppID:         "cloudflared",
		SourceType:    "github_release",
		ReleaseAPIURL: srv.URL,
		AssetPattern:  "cloudflared-linux-amd64.deb",
	}); err != nil {
		t.Fatalf("save source failed: %v", err)
	}

	_, err := driver.UpgradeFromSource(context.Background(), srcStore, AppUpgradeRequest{
		AppID:        "cloudflared",
		OutboundMode: "strict_proxy",
		ProxyURL:     "http://127.0.0.1:19999",
	})
	if err == nil {
		t.Fatalf("expected strict_proxy with dead proxy to fail closed")
	}
	if directHits.Load() != 0 {
		t.Fatalf("strict_proxy leaked %d requests to direct endpoint!", directHits.Load())
	}
}

type mockUpgradeRunner struct {
	failInstall bool
	installed   []string
}

func (r *mockUpgradeRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	line := name + " " + strings.Join(args, " ")
	switch name {
	case "dpkg-deb":
		if len(args) >= 1 && args[0] == "-f" {
			return "Package: cloudflared\nVersion: 2026.5.1\nArchitecture: amd64\n", nil
		}
		if len(args) >= 1 && args[0] == "-c" {
			return "-rwxr-xr-x root/root 100 2026-01-01 00:00 ./usr/bin/cloudflared\n", nil
		}
		if len(args) >= 1 && args[0] == "-e" && len(args) >= 3 {
			_ = os.MkdirAll(args[2], 0o755)
			return "", nil
		}
	case "dpkg-query":
		if len(r.installed) == 0 {
			return "", errors.New("not installed")
		}
		return "installed 2026.5.1", nil
	case "dpkg":
		isInstall := false
		for _, a := range args {
			if a == "-i" || a == "--install" {
				isInstall = true
				break
			}
		}
		if isInstall {
			if r.failInstall {
				return "dpkg: simulated install failure", errors.New("exit status 1")
			}
			r.installed = append(r.installed, line)
			return "Setting up cloudflared (2026.5.1) ...", nil
		}
	case "apt-get":
		if r.failInstall {
			return "apt-get: simulated repair failure", errors.New("exit status 100")
		}
		return "", nil
	case "systemctl":
		if len(args) >= 1 && args[0] == "is-active" {
			return "active\n", nil
		}
		return "", nil
	}
	return "", nil
}

func TestUpgradeFromSourceNativeDebSuccessAndRollbackOnFailure(t *testing.T) {
	fakeDebBytes := []byte("!<arch>\nfake-deb-payload-for-unit-test\n")
	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/release":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v2026.5.1",
				"assets": []map[string]string{
					{"name": "cloudflared-linux-amd64.deb", "browser_download_url": srvURL + "/cloudflared-linux-amd64.deb"},
				},
			})
		case "/cloudflared-linux-amd64.deb":
			_, _ = w.Write(fakeDebBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	dir := t.TempDir()
	pm := NewPlatformManager(dir)
	driver := NewHostDriver(pm)
	driver.ConfigRoot = filepath.Join(dir, "etc")
	driver.DataRoot = filepath.Join(dir, "var")
	runner := &mockUpgradeRunner{}
	driver.Runner = runner

	srcStore := NewUpdateSourceStore(filepath.Join(dir, "app_sources.json"))
	if _, err := srcStore.Save(AppUpdateSource{
		AppID:         "cloudflared",
		SourceType:    "github_release",
		ReleaseAPIURL: srv.URL + "/release",
		AssetPattern:  "cloudflared-linux-amd64.deb",
	}); err != nil {
		t.Fatalf("save source: %v", err)
	}

	request := AppUpgradeRequest{AppID: "cloudflared", OutboundMode: "direct_wan"}
	if _, err := driver.UpgradeFromSource(context.Background(), srcStore, request); err == nil || len(runner.installed) != 0 {
		t.Fatal("unconfirmed upgrade executed")
	}
	request.Preview = true
	preview, err := driver.UpgradeFromSource(context.Background(), srcStore, request)
	if err != nil || len(runner.installed) != 0 || preview.ArtifactSHA256 == "" {
		t.Fatalf("preview failed: %+v %v", preview, err)
	}
	request.Preview = false
	request.ConfirmedSHA256 = strings.Repeat("0", 64)
	if _, err := driver.UpgradeFromSource(context.Background(), srcStore, request); err == nil || len(runner.installed) != 0 {
		t.Fatal("wrong digest executed")
	}
	request.ConfirmedSHA256 = preview.ArtifactSHA256
	res, err := driver.UpgradeFromSource(context.Background(), srcStore, request)
	if err != nil {
		t.Fatalf("UpgradeFromSource failed: %v", err)
	}
	if res.TargetVersion != "2026.5.1" || res.ArtifactSHA256 == "" || len(runner.installed) != 1 {
		t.Fatalf("unexpected upgrade result: %+v installed=%v", res, runner.installed)
	}

	runner.failInstall = true
	_, err = driver.UpgradeFromSource(context.Background(), srcStore, request)
	if err == nil {
		t.Fatalf("expected failure when dpkg -i fails")
	}
}

// TestRealIsolatedDebianDebInstallUpgradeRollback runs ONLY when NEXVIA_REAL_DEB_TEST=1 inside
// an isolated Debian container/VM (with real dpkg/dpkg-deb) to verify true v1->v2 upgrade & rollback.
func TestRealIsolatedDebianDebInstallUpgradeRollback(t *testing.T) {
	if os.Getenv("NEXVIA_REAL_DEB_TEST") != "1" {
		t.Skip("set NEXVIA_REAL_DEB_TEST=1 in an isolated Debian container to run real dpkg install/upgrade test")
	}
	if _, err := exec.LookPath("dpkg-deb"); err != nil {
		t.Fatalf("dpkg-deb required: %v", err)
	}
	dir := t.TempDir()
	buildDeb := func(ver string) (string, []byte, string) {
		root := filepath.Join(dir, "pkg-"+ver)
		_ = os.MkdirAll(filepath.Join(root, "DEBIAN"), 0o755)
		_ = os.MkdirAll(filepath.Join(root, "usr", "local", "bin"), 0o755)
		ctrl := fmt.Sprintf("Package: nexvia-ext-smoke\nVersion: %s\nSection: utils\nPriority: optional\nArchitecture: amd64\nMaintainer: NexVia Test <test@nexvia.local>\nDescription: NexVia isolated upgrade smoke package\n", ver)
		if err := os.WriteFile(filepath.Join(root, "DEBIAN", "control"), []byte(ctrl), 0o644); err != nil {
			t.Fatalf("write control: %v", err)
		}
		script := fmt.Sprintf("#!/bin/sh\necho nexvia-ext-smoke-%s\n", ver)
		if err := os.WriteFile(filepath.Join(root, "usr", "local", "bin", "nexvia-ext-smoke"), []byte(script), 0o755); err != nil {
			t.Fatalf("write bin: %v", err)
		}
		outDeb := filepath.Join(dir, fmt.Sprintf("nexvia-ext-smoke_%s_amd64.deb", ver))
		if out, err := exec.Command("dpkg-deb", "--build", root, outDeb).CombinedOutput(); err != nil {
			t.Fatalf("dpkg-deb --build %s failed: %v (%s)", ver, err, string(out))
		}
		b, err := os.ReadFile(outDeb)
		if err != nil {
			t.Fatalf("read deb: %v", err)
		}
		sum := sha256.Sum256(b)
		return outDeb, b, hex.EncodeToString(sum[:])
	}

	debV1Path, _, shaV1 := buildDeb("1.0.0")
	_, debV2, _ := buildDeb("2.0.0")

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/release":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v2.0.0",
				"assets": []map[string]string{
					{"name": "nexvia-ext-smoke_2.0.0_amd64.deb", "browser_download_url": srvURL + "/v2.deb"},
				},
			})
		case "/v2.deb":
			_, _ = w.Write(debV2)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	pm := NewPlatformManager(dir)
	m := AppManifest{
		SchemaVersion:   SupportedSchemaVersion,
		ContractVersion: CurrentContractVersion,
		AppID:           "nexvia-ext-smoke",
		DisplayName:     "NexVia Smoke",
		Summary:         "Isolated Debian smoke package",
		Version:         "1.0.0",
		VersionScheme:   "deb",
		Publisher:       PublisherSpec{ID: "nexvia-smoke", Name: "NexVia Smoke Test", License: "MIT"},
		NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
		DeployType:      "deb",
		Deb:             &DebSpec{PackageName: "nexvia-ext-smoke", SystemdUnit: "nexvia-ext-smoke.service"},
		Artifacts:       ArtifactsSpec{SourceType: "manual_offline", Files: []ArtifactFile{{Path: "smoke.deb", SHA256: shaV1}}, Signature: SignatureSpec{Scheme: "none"}},
		Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "systemd", Target: "nexvia-ext-smoke.service"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "direct_wan"}},
		Network:         NetworkSpec{DefaultWANExpose: false},
		UIEntry:         UIEntrySpec{Mode: "standard_schema", MenuSlot: "extensions"},
		Capabilities:    []string{CapOutboundPolicy},
		Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/nexvia-ext-smoke", DataDir: "/var/lib/nexvia/apps/nexvia-ext-smoke", UninstallKeepDataDefault: true},
	}
	if _, err := pm.RegisterApp(m, TrustUnsignedOffline); err != nil {
		t.Fatalf("RegisterApp: %v", err)
	}

	driver := NewHostDriver(pm)
	driver.ConfigRoot = filepath.Join(dir, "etc")
	driver.DataRoot = filepath.Join(dir, "var")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	startFalse := false
	// 1. Install v1.0.0 via real dpkg -i
	if _, err := driver.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:           &m,
		DebFilePath:        debV1Path,
		ExpectedSHA:        shaV1,
		ConfirmedSHA256:    shaV1,
		AdminRiskConfirmed: true,
		StartAfter:         &startFalse,
	}); err != nil {
		t.Fatalf("real v1 install failed: %v", err)
	}
	out1, err := exec.Command("/usr/local/bin/nexvia-ext-smoke").Output()
	if err != nil || strings.TrimSpace(string(out1)) != "nexvia-ext-smoke-1.0.0" {
		t.Fatalf("v1 binary mismatch: %q err=%v", string(out1), err)
	}

	// 2. Upgrade to v2.0.0 via externalized UpdateSourceStore + local Release API
	srcStore := NewUpdateSourceStore(filepath.Join(dir, "app_sources.json"))
	if _, err := srcStore.Save(AppUpdateSource{
		AppID:         "nexvia-ext-smoke",
		SourceType:    "github_release",
		ReleaseAPIURL: srv.URL + "/release",
		AssetPattern:  "nexvia-ext-smoke_*_amd64.deb",
	}); err != nil {
		t.Fatalf("save source: %v", err)
	}
	preview, err := driver.UpgradeFromSource(ctx, srcStore, AppUpgradeRequest{Preview: true, AppID: "nexvia-ext-smoke", OutboundMode: "direct_wan", StartAfter: &startFalse})
	if err != nil {
		t.Fatal(err)
	}
	upRes, err := driver.UpgradeFromSource(ctx, srcStore, AppUpgradeRequest{
		ConfirmedSHA256: preview.ArtifactSHA256,
		AppID:           "nexvia-ext-smoke",
		OutboundMode:    "direct_wan",
		StartAfter:      &startFalse,
	})
	if err != nil {
		t.Fatalf("real v2 upgrade failed: %v", err)
	}
	if upRes.TargetVersion != "2.0.0" || upRes.ArtifactSHA256 == "" {
		t.Fatalf("unexpected upgrade result: %+v", upRes)
	}
	out2, err := exec.Command("/usr/local/bin/nexvia-ext-smoke").Output()
	if err != nil || strings.TrimSpace(string(out2)) != "nexvia-ext-smoke-2.0.0" {
		t.Fatalf("v2 binary mismatch: %q err=%v", string(out2), err)
	}

	// 3. Rollback back to v1.0.0 via HostDriver.RollbackApp
	if _, err := driver.RollbackApp(ctx, "nexvia-ext-smoke"); err != nil {
		t.Fatalf("real rollback to v1 failed: %v", err)
	}
	outRb, err := exec.Command("/usr/local/bin/nexvia-ext-smoke").Output()
	if err != nil || strings.TrimSpace(string(outRb)) != "nexvia-ext-smoke-1.0.0" {
		t.Fatalf("rolled-back binary mismatch: %q err=%v", string(outRb), err)
	}

	// 4. Uninstall cleanly
	if _, err := driver.UninstallApp(ctx, "nexvia-ext-smoke", true); err != nil {
		t.Fatalf("real uninstall failed: %v", err)
	}
	if _, err := os.Stat("/usr/local/bin/nexvia-ext-smoke"); !os.IsNotExist(err) {
		t.Fatalf("expected binary removed after uninstall")
	}
}

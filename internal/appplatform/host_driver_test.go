package appplatform

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeHostRunner struct {
	cmds    []string
	handler func(name string, args ...string) (string, error)
}

func (f *fakeHostRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	line := name + " " + strings.Join(args, " ")
	f.cmds = append(f.cmds, line)
	if f.handler != nil {
		return f.handler(name, args...)
	}
	return "ok", nil
}

func sampleDynamicDEBManifest(ver, sha string) AppManifest {
	return AppManifest{
		SchemaVersion:   SupportedSchemaVersion,
		ContractVersion: CurrentContractVersion,
		AppID:           "sample-netprobe",
		DisplayName:     "Sample NetProbe",
		Icon:            "activity",
		Summary:         "Zero-core-change dynamic DEB sample app",
		Version:         ver,
		VersionScheme:   "deb",
		Publisher:       PublisherSpec{ID: "community.sample", Name: "Community Sample", License: "MIT"},
		NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{"amd64"}},
		DeployType:      "deb",
		Deb:             &DebSpec{PackageName: "sample-netprobe", SystemdUnit: "sample-netprobe.service"},
		Artifacts:       ArtifactsSpec{SourceType: "manual_offline", Files: []ArtifactFile{{Path: "sample-netprobe.deb", SHA256: sha}}, Signature: SignatureSpec{Scheme: "none"}},
		Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "systemd", Target: "sample-netprobe.service"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "direct_wan"}},
		Network:         NetworkSpec{DefaultWANExpose: false},
		UIEntry:         UIEntrySpec{Mode: "standard_schema", MenuSlot: "extensions"},
		Capabilities:    []string{CapOutboundPolicy, CapHealthReport},
		Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/sample-netprobe", DataDir: "/var/lib/nexvia/apps/sample-netprobe", UninstallKeepDataDefault: true},
	}
}

func TestHostDriverDEBLifecycleUpgradeRollbackAndUninstall(t *testing.T) {
	tmp := t.TempDir()
	pm := NewPlatformManager(filepath.Join(tmp, "state"))
	drv := NewHostDriver(pm)
	drv.ConfigRoot = filepath.Join(tmp, "etc")
	drv.DataRoot = filepath.Join(tmp, "var")
	drv.RollbackRoot = filepath.Join(tmp, "rollback")
	drv.BackupRoot = filepath.Join(tmp, "backups")

	debV1 := []byte("fake-deb-v1-payload")
	sumV1 := sha256.Sum256(debV1)
	shaV1 := hex.EncodeToString(sumV1[:])

	debV2 := []byte("fake-deb-v2-payload")
	sumV2 := sha256.Sum256(debV2)
	shaV2 := hex.EncodeToString(sumV2[:])

	installedVersion := ""
	runner := &fakeHostRunner{
		handler: func(name string, args ...string) (string, error) {
			if name == "dpkg-deb" && len(args) > 0 && args[0] == "--contents" {
				return "-rwxr-xr-x root/root 1024 2026-12-17 ./usr/bin/sample-netprobe\n", nil
			}
			if name == "dpkg-deb" && len(args) > 0 && args[0] == "-f" {
				// Return version matching whichever deb is passed
				b, _ := os.ReadFile(args[1])
				ver := "1.0.0-1"
				if string(b) == string(debV2) {
					ver = "1.1.0-1"
				}
				return fmt.Sprintf("Package: sample-netprobe\nVersion: %s\nArchitecture: amd64\n", ver), nil
			}
			if name == "dpkg" && len(args) > 0 && args[0] == "-i" {
				payload, _ := os.ReadFile(args[len(args)-1])
				installedVersion = "1.0.0-1"
				if string(payload) == string(debV2) {
					installedVersion = "1.1.0-1"
				}
			}
			if name == "dpkg-query" {
				return "installed " + installedVersion, nil
			}
			if name == "systemctl" && len(args) > 0 && args[0] == "is-active" {
				return "active", nil
			}
			return "ok", nil
		},
	}
	drv.Runner = runner

	ctx := context.Background()
	m1 := sampleDynamicDEBManifest("1.0.0-1", shaV1)

	// 1. Unsigned offline DEB without risk confirmation MUST be rejected
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:  &m1,
		DebBase64: base64.StdEncoding.EncodeToString(debV1),
		Eval:      TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: false},
	}); err == nil {
		t.Fatalf("expected unsigned offline DEB without admin risk confirmation to be rejected")
	}

	// 2. Digest mismatch MUST be rejected even with risk confirmation
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:    &m1,
		DebBase64:   base64.StdEncoding.EncodeToString([]byte("corrupted")),
		ExpectedSHA: shaV1,
		Eval:        TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: true},
	}); err == nil {
		t.Fatalf("expected digest mismatch to be rejected")
	}

	// 3. Valid unsigned offline DEB with admin risk confirmation succeeds
	res1, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:  &m1,
		DebBase64: base64.StdEncoding.EncodeToString(debV1),
		Eval:      TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: true},
	})
	if err != nil {
		t.Fatalf("v1 install failed: %v", err)
	}
	if res1.Action != "install" || res1.App.InstallState != InstallInstalled || res1.App.RunState != RunRunning {
		t.Fatalf("unexpected v1 install result: %+v", res1)
	}
	if res1.SecurityNotice == "" || (res1.DebRiskReport != nil && res1.DebRiskReport.IsSandbox) {
		t.Fatalf("expected honest non-sandbox DEB disclosure")
	}

	// 4. Save & apply config persists .env (0600) and restarts running service
	cfgRes, err := drv.SaveAndApplyConfig(ctx, "sample-netprobe", map[string]string{"PROBE_TARGET": "1.1.1.1"}, true)
	if err != nil || cfgRes["applied"] != true {
		t.Fatalf("SaveAndApplyConfig failed: %v %+v", err, cfgRes)
	}
	envBytes, err := os.ReadFile(filepath.Join(drv.ConfigRoot, "sample-netprobe", ".env"))
	if err != nil || !strings.Contains(string(envBytes), "PROBE_TARGET=1.1.1.1") {
		t.Fatalf("expected .env to contain PROBE_TARGET, got %q err=%v", string(envBytes), err)
	}

	// Write a data file to verify persistence across upgrade & uninstall
	if err := os.WriteFile(filepath.Join(drv.DataRoot, "sample-netprobe", "state.dat"), []byte("keep-me"), 0o600); err != nil {
		t.Fatal(err)
	}

	// 5. Upgrade to v1.1.0-1 with pre-upgrade age backup
	m2 := sampleDynamicDEBManifest("1.1.0-1", shaV2)
	res2, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:         &m2,
		DebBase64:        base64.StdEncoding.EncodeToString(debV2),
		BackupPassphrase: "test-passphrase-123",
		Eval:             TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: true},
	})
	if err != nil {
		t.Fatalf("v2 upgrade failed: %v", err)
	}
	if res2.Action != "upgrade" || res2.PreBackupFile == "" {
		t.Fatalf("expected upgrade with pre_backup_file, got %+v", res2)
	}

	// List & restore backup
	bks, err := drv.ListBackups("sample-netprobe")
	if err != nil || len(bks) == 0 {
		t.Fatalf("expected >=1 backup, got %v err=%v", bks, err)
	}
	if _, err := drv.RestoreBackup(ctx, "sample-netprobe", bks[0].File, "test-passphrase-123"); err != nil {
		t.Fatalf("RestoreBackup failed: %v", err)
	}

	// 6. Rollback to v1.0.0-1
	rbRes, err := drv.RollbackApp(ctx, "sample-netprobe")
	if err != nil || rbRes["restored_version"] != "1.0.0-1" {
		t.Fatalf("RollbackApp failed: %v %+v", err, rbRes)
	}

	// 7. Stop (sets manual_stopped=true)
	stopped, err := drv.ControlApp(ctx, "sample-netprobe", "stop")
	if err != nil || !stopped.ManualStopped || stopped.RunState != RunStopped {
		t.Fatalf("ControlApp stop failed: %v %+v", err, stopped)
	}

	// 8. Uninstall preserving data by default
	unRes, err := drv.UninstallApp(ctx, "sample-netprobe", false)
	if err != nil || unRes["data_preserved"] != true {
		t.Fatalf("UninstallApp failed: %v %+v", err, unRes)
	}
	if _, err := os.Stat(filepath.Join(drv.DataRoot, "sample-netprobe", "state.dat")); err != nil {
		t.Fatalf("expected app data to be preserved on default uninstall: %v", err)
	}
}

func TestHostDriverGenericComposeSecurityAndStrictProxy(t *testing.T) {
	tmp := t.TempDir()
	pm := NewPlatformManager(filepath.Join(tmp, "state"))
	drv := NewHostDriver(pm)
	drv.ConfigRoot = filepath.Join(tmp, "etc")
	drv.DataRoot = filepath.Join(tmp, "var")
	drv.RollbackRoot = filepath.Join(tmp, "rollback")

	runner := &fakeHostRunner{
		handler: func(name string, args ...string) (string, error) {
			joined := strings.Join(args, " ")
			if name == "docker" && (strings.Contains(joined, "image inspect") || strings.Contains(joined, "container inspect")) {
				return "sha256:" + strings.Repeat("a", 64), nil
			}
			if name == "docker" && strings.Contains(joined, "config --format json") {
				return `{"services":{"web":{"image":"docker.io/library/nginx@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","ports":[{"host_ip":"127.0.0.1","published":"18080","target":80,"protocol":"tcp"}]}}}`, nil
			}
			if name == "docker" && strings.HasSuffix(joined, "config") {
				return "services:\n  web:\n    image: docker.io/library/nginx@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n", nil
			}
			if name == "docker" && strings.Contains(joined, "ps --status running") {
				return "deadbeef1234", nil
			}
			return "ok", nil
		},
	}
	drv.Runner = runner

	ctx := context.Background()
	request := HostInstallRequest{
		GenericCompose: &GenericComposeInput{
			AppID:       "custom-nginx",
			DisplayName: "Custom Nginx",
			ComposeYAML: "services:\n  web:\n    image: nginx@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n",
			WebPort:     18080,
		},
		Eval: TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: true},
	}
	request.Preview = true
	preview, err := drv.InstallOrUpgrade(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	request.Preview, request.ConfirmedSHA256 = false, preview.ArtifactSHA256
	res, err := drv.InstallOrUpgrade(ctx, request)
	if err != nil {
		t.Fatalf("generic compose deploy failed: %v", err)
	}
	if res.ComposeSHA256 == "" || res.App.RunState != RunRunning {
		t.Fatalf("unexpected compose deploy result: %+v", res)
	}
	// Verify --pull=never --no-build was passed to docker compose up
	foundPullNever := false
	for _, c := range runner.cmds {
		if strings.Contains(c, "up -d --pull=never --no-build") {
			foundPullNever = true
			break
		}
	}
	if !foundPullNever {
		t.Fatalf("expected docker compose up --pull=never --no-build, cmds=%v", runner.cmds)
	}

	// Verify strict_proxy with empty proxy_url refuses silent downgrade
	if _, err := drv.downloadWithOutboundPolicy(ctx, "http://127.0.0.1:9/test.deb", "strict_proxy", ""); err == nil {
		t.Fatalf("expected strict_proxy with empty proxy_url to fail without silent downgrade")
	}
}

// TestHostDriverRealDebianDEB executes real dpkg-deb, dpkg -i, upgrade, rollback, and dpkg -r
// on a genuine Debian 13 (debian:trixie) container using OSCommandRunner (no mocks!).
func TestHostDriverRealDebianDEB(t *testing.T) {
	if os.Getenv("NEXVIA_REAL_DEBIAN_E2E") != "1" {
		t.Skip("set NEXVIA_REAL_DEBIAN_E2E=1 inside Debian container to run real dpkg E2E")
	}
	tmp := t.TempDir()
	buildDeb := func(ver, marker string) (string, string) {
		root := filepath.Join(tmp, "pkg-"+ver)
		if err := os.MkdirAll(filepath.Join(root, "DEBIAN"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "usr", "share", "sample-netprobe"), 0o755); err != nil {
			t.Fatal(err)
		}
		unitDir := filepath.Join(root, "lib", "systemd", "system")
		if err := os.MkdirAll(unitDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(unitDir, "sample-netprobe.service"), []byte("[Service]\nType=exec\nExecStart=/bin/sleep infinity\n[Install]\nWantedBy=multi-user.target\n"), 0644); err != nil {
			t.Fatal(err)
		}
		ctrl := fmt.Sprintf("Package: sample-netprobe\nVersion: %s\nArchitecture: amd64\nMaintainer: NexVia Test <test@nexvia.local>\nDescription: Non-builtin dynamic sample app\n", ver)
		if err := os.WriteFile(filepath.Join(root, "DEBIAN", "control"), []byte(ctrl), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "usr", "share", "sample-netprobe", "version.txt"), []byte(marker), 0o644); err != nil {
			t.Fatal(err)
		}
		outDeb := filepath.Join(tmp, fmt.Sprintf("sample-netprobe_%s_amd64.deb", ver))
		if out, err := (OSCommandRunner{}).Run(context.Background(), "dpkg-deb", "--build", root, outDeb); err != nil {
			t.Fatalf("dpkg-deb --build failed: %v (%s)", err, out)
		}
		raw, err := os.ReadFile(outDeb)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		return outDeb, hex.EncodeToString(sum[:])
	}

	deb1, sha1 := buildDeb("1.0.0-1", "v1-payload")
	deb2, sha2 := buildDeb("1.1.0-1", "v2-payload")

	pm := NewPlatformManager(filepath.Join(tmp, "state"))
	drv := NewHostDriver(pm)
	drv.ConfigRoot = filepath.Join(tmp, "etc")
	drv.DataRoot = filepath.Join(tmp, "var")
	drv.RollbackRoot = filepath.Join(tmp, "rollback")
	drv.BackupRoot = filepath.Join(tmp, "backups")

	ctx := context.Background()
	m1 := sampleDynamicDEBManifest("1.0.0-1", sha1)

	// 1. Real dpkg -i install v1.0.0-1
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:    &m1,
		DebFilePath: deb1,
		Eval:        TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: true},
	}); err != nil {
		t.Fatalf("real dpkg install v1 failed: %v", err)
	}
	got1, err := os.ReadFile("/usr/share/sample-netprobe/version.txt")
	if err != nil || string(got1) != "v1-payload" {
		t.Fatalf("expected v1-payload installed on host fs, got %q err=%v", string(got1), err)
	}

	// 2. Persist config + data
	if _, err := drv.SaveAndApplyConfig(ctx, "sample-netprobe", map[string]string{"TARGET": "8.8.8.8"}, false); err != nil {
		t.Fatalf("SaveAndApplyConfig failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(drv.DataRoot, "sample-netprobe", "user.db"), []byte("important-data"), 0o600); err != nil {
		t.Fatal(err)
	}

	// 3. Real dpkg -i upgrade to v1.1.0-1
	m2 := sampleDynamicDEBManifest("1.1.0-1", sha2)
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:         &m2,
		DebFilePath:      deb2,
		BackupPassphrase: "real-e2e-pass",
		Eval:             TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: true},
	}); err != nil {
		t.Fatalf("real dpkg upgrade v2 failed: %v", err)
	}
	got2, err := os.ReadFile("/usr/share/sample-netprobe/version.txt")
	if err != nil || string(got2) != "v2-payload" {
		t.Fatalf("expected v2-payload after upgrade, got %q err=%v", string(got2), err)
	}

	// 4. Real dpkg -i rollback to v1.0.0-1
	if _, err := drv.RollbackApp(ctx, "sample-netprobe"); err != nil {
		t.Fatalf("real dpkg rollback failed: %v", err)
	}
	gotRb, err := os.ReadFile("/usr/share/sample-netprobe/version.txt")
	if err != nil || string(gotRb) != "v1-payload" {
		t.Fatalf("expected v1-payload after rollback, got %q err=%v", string(gotRb), err)
	}

	// 5. Real dpkg -r uninstall preserving app data
	if _, err := drv.UninstallApp(ctx, "sample-netprobe", false); err != nil {
		t.Fatalf("real dpkg -r uninstall failed: %v", err)
	}
	if _, err := os.Stat("/usr/share/sample-netprobe/version.txt"); !os.IsNotExist(err) {
		t.Fatalf("expected package file removed after dpkg -r")
	}
	if b, err := os.ReadFile(filepath.Join(drv.DataRoot, "sample-netprobe", "user.db")); err != nil || string(b) != "important-data" {
		t.Fatalf("expected app data preserved after default uninstall, got %q err=%v", string(b), err)
	}
}

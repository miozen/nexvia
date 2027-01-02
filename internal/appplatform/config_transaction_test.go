package appplatform

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

func TestIsolatedComponentConfigTransaction(t *testing.T) {
	if os.Getenv("NEXVIA_ISOLATED_CONFIG_TRANSACTION") != "1" {
		t.Skip("requires separate disposable Debian VM and Docker daemon")
	}
	if os.Geteuid() != 0 || !strings.HasPrefix(os.Getenv("DOCKER_HOST"), "unix:///tmp/nexvia-private-docker.") {
		t.Fatal("requires private Docker socket in disposable VM")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	root := t.TempDir()
	pm := NewPlatformManager(filepath.Join(root, "state"))
	d := NewHostDriver(pm)
	d.ConfigRoot = filepath.Join(root, "config")
	run := func(name string, args ...string) string {
		t.Helper()
		out, err := d.Runner.Run(ctx, name, args...)
		if err != nil {
			t.Fatalf("%s %v: %v (%s)", name, args, err, out)
		}
		return out
	}
	worker, err := os.ReadFile(os.Getenv("NEXVIA_COMPOSE_TEST_WORKER"))
	if err != nil {
		t.Fatal(err)
	}
	var layer bytes.Buffer
	tw := tar.NewWriter(&layer)
	if err := tw.WriteHeader(&tar.Header{Name: "worker", Mode: 0o755, Size: int64(len(worker))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(worker); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	image := "nexvia-config-txn-fixture:local"
	cmd := exec.CommandContext(ctx, "docker", "import", "-", image)
	cmd.Stdin = &layer
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("import fixture: %v %s", err, out)
	}
	defer d.Runner.Run(context.Background(), "docker", "image", "rm", image)

	const appID = "config-txn-real"
	raw := fmt.Sprintf("services:\n  web:\n    image: %s\n    command: [\"${COMMAND}\"]\n    environment:\n      VALUE: \"${VALUE}\"\n    network_mode: none\n", image)
	m, err := GenerateGenericComposeManifest(GenericComposeInput{AppID: appID, DisplayName: "Config transaction", ComposeYAML: raw})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := pm.InstallAppRecord(*m, TrustDecision{Allowed: true, Category: TrustUnsignedOffline})
	if err != nil {
		t.Fatal(err)
	}
	rec.ComposeImages = map[string]ComposeImageIdentity{"web": {SourceRef: image, LocalRef: image, ImageID: run("docker", "image", "inspect", "--format", "{{.Id}}", image)}}
	rec.RunState, rec.EnableState = RunRunning, EnableEnabled
	if err := pm.UpdateAppRecord(*rec); err != nil {
		t.Fatal(err)
	}
	cfg := d.appConfigDir(appID)
	if err := store.AtomicWriteFile(filepath.Join(cfg, "docker-compose.yml"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := pm.SaveAppConfig(appID, map[string]string{"COMMAND": "/worker", "VALUE": "old"}); err != nil {
		t.Fatal(err)
	}
	if err := store.AtomicWriteFile(filepath.Join(cfg, ".env"), RenderDotEnv(map[string]string{"COMMAND": "/worker", "VALUE": "old"}), 0o600); err != nil {
		t.Fatal(err)
	}
	resolvedPath := filepath.Join(cfg, ".resolved.yml")
	resolved := run("docker", "compose", "-f", filepath.Join(cfg, "docker-compose.yml"), "--env-file", filepath.Join(cfg, ".env"), "config")
	if err := store.AtomicWriteFile(resolvedPath, []byte(resolved), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeComposeLock(cfg, sha256Hex([]byte(resolved))); err != nil {
		t.Fatal(err)
	}
	if err := d.startVerifiedCompose(ctx, *rec, resolvedPath); err != nil {
		t.Fatal(err)
	}
	defer d.Runner.Run(context.Background(), "docker", "compose", "-p", composeProject(*m), "-f", resolvedPath, "down")
	check := func(want string) {
		t.Helper()
		vals, err := pm.LoadAppConfigRaw(appID)
		if err != nil || vals["VALUE"] != want || vals["COMMAND"] != "/worker" {
			t.Fatalf("persisted config mismatch: %v %v", vals, err)
		}
		env, err := os.ReadFile(filepath.Join(cfg, ".env"))
		if err != nil || !strings.Contains(string(env), "VALUE="+want) {
			t.Fatalf("env mismatch: %v", err)
		}
		if err := verifyComposeLock(cfg, resolvedPath); err != nil {
			t.Fatal(err)
		}
		id := run("docker", "compose", "-p", composeProject(*m), "-f", resolvedPath, "ps", "--status", "running", "-q", "web")
		var vars []string
		if err := json.Unmarshal([]byte(run("docker", "inspect", "--format", "{{json .Config.Env}}", id)), &vars); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(vars, "\n"), "VALUE="+want) {
			t.Fatalf("runtime environment mismatch: %v", vars)
		}
		if updated, _ := pm.GetApp(appID); updated.RunState != RunRunning {
			t.Fatal("registry did not retain running state")
		}
		if _, err := os.Stat(pm.configTransactionPath(appID)); !os.IsNotExist(err) {
			t.Fatal("recovery journal not cleared")
		}
	}
	check("old")
	if _, err := d.SaveAndApplyConfig(ctx, appID, map[string]string{"VALUE": "new"}, true); err != nil {
		t.Fatal(err)
	}
	check("new")
	if _, err := d.SaveAndApplyConfig(ctx, appID, map[string]string{"COMMAND": "/nonexistent-worker", "VALUE": "bad"}, true); err == nil {
		t.Fatal("real startup failure was accepted")
	}
	check("new")
	t.Log("actual Compose positive update and failed startup restored params, env, lock, registry and Docker runtime")

	// Recover a durable interrupted transaction with actual changed runtime.
	previous, _ := pm.GetApp(appID)
	txn, err := d.beginConfigTransaction(appID, previous, true)
	if err != nil {
		t.Fatal(err)
	}
	txn.RuntimeTouched, txn.WasRunning = true, true
	if err := d.writeConfigTransaction(appID, txn); err != nil {
		t.Fatal(err)
	}
	if _, err := pm.SaveAppConfig(appID, map[string]string{"VALUE": "interrupted"}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(cfg, ".env"), resolvedPath} {
		old, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.AtomicWriteFile(path, []byte(strings.ReplaceAll(string(old), "new", "interrupted")), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	resolvedBytes, err := os.ReadFile(resolvedPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeComposeLock(cfg, sha256Hex(resolvedBytes)); err != nil {
		t.Fatal(err)
	}
	if err := d.startVerifiedCompose(ctx, previous, resolvedPath); err != nil {
		t.Fatal(err)
	}
	if _, err := pm.BeginTask(appID, "upgrade"); err == nil {
		t.Fatal("pending recovery did not block mutation")
	}
	if visible, err := pm.LoadAppConfig(appID); err != nil || visible["VALUE"] != "new" {
		t.Fatalf("pending candidate exposed to config readers: %v %v", visible, err)
	}
	// A new platform/driver instance models restart without reusing in-memory state.
	pm = NewPlatformManager(filepath.Join(root, "state"))
	d.PM = pm
	if err := d.ReconcileConfigTransactions(ctx); err != nil {
		t.Fatal(err)
	}
	check("new")
	t.Log("durable interrupted transaction restored actual Docker runtime and persistent configuration")

	// A real read-only bind mount fails .env and rollback writes after params
	// have been persisted. Retain the recovery journal and block further writes.
	run("mount", "--bind", cfg, cfg)
	defer func() { _, _ = d.Runner.Run(context.Background(), "umount", cfg) }()
	run("mount", "-o", "remount,bind,ro", cfg)
	if _, err := d.SaveAndApplyConfig(ctx, appID, map[string]string{"VALUE": "disk-failure"}, true); err == nil {
		t.Fatal("read-only configuration write was accepted")
	}
	if _, err := os.Stat(pm.configTransactionPath(appID)); err != nil {
		t.Fatalf("failed rollback lost durable journal: %v", err)
	}
	if _, err := pm.BeginTask(appID, "upgrade"); err == nil {
		t.Fatal("unresolved rollback did not block mutation")
	}
	run("umount", cfg)
	if err := d.ReconcileConfigTransactions(ctx); err != nil {
		t.Fatal(err)
	}
	check("new")
	t.Log("actual read-only filesystem failure retained recovery journal, blocked mutation and converged after unmount")

	const debID = "sample-netprobe"
	manifest := sampleDynamicDEBManifest("1.0", strings.Repeat("a", 64))
	manifest.Deb.SystemdUnit = "nexvia-config-txn-fixture.service"
	debRec, err := pm.InstallAppRecord(manifest, TrustDecision{Allowed: true, Category: TrustUnsignedOffline})
	if err != nil {
		t.Fatal(err)
	}
	debRec.RunState, debRec.EnableState = RunRunning, EnableEnabled
	if err := pm.UpdateAppRecord(*debRec); err != nil {
		t.Fatal(err)
	}
	unit := "/run/systemd/system/" + manifest.Deb.SystemdUnit
	envPath := filepath.Join(d.appConfigDir(debID), ".env")
	if err := store.AtomicWriteFile(envPath, []byte("MODE=good\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := pm.SaveAppConfig(debID, map[string]string{"MODE": "good"}); err != nil {
		t.Fatal(err)
	}
	unitText := fmt.Sprintf("[Service]\nType=exec\nEnvironmentFile=%s\nExecStartPre=/bin/sh -c 'test \"$$MODE\" != broken'\nExecStart=/bin/sleep infinity\n", envPath)
	if err := os.WriteFile(unit, []byte(unitText), 0o644); err != nil {
		t.Fatal(err)
	}
	defer func() {
		d.Runner.Run(context.Background(), "systemctl", "stop", manifest.Deb.SystemdUnit)
		os.Remove(unit)
		d.Runner.Run(context.Background(), "systemctl", "daemon-reload")
	}()
	run("systemctl", "daemon-reload")
	run("systemctl", "start", manifest.Deb.SystemdUnit)
	if _, err := d.SaveAndApplyConfig(ctx, debID, map[string]string{"MODE": "broken"}, true); err == nil {
		t.Fatal("systemd failure was accepted")
	}
	if run("systemctl", "is-active", manifest.Deb.SystemdUnit) != "active" {
		t.Fatal("previous systemd service not restored")
	}
	vals, err := pm.LoadAppConfigRaw(debID)
	if err != nil || vals["MODE"] != "good" {
		t.Fatal("systemd app parameter not restored")
	}
	env, err := os.ReadFile(envPath)
	if err != nil || string(env) != "MODE=good\n" {
		t.Fatal("systemd app env not restored")
	}
	t.Log("real systemd ExecStartPre failure rejected and old active service/config restored")
}

package appplatform

import (
	"context"
	"encoding/json"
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

	"github.com/miozen/nexvia/internal/ipc"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == ComposeValidationWorkerFlag {
		if err := RunComposeValidationWorker(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// Run against the real ctl worker in a disposable standard Debian VM.
func TestIsolatedComposeValidationSandbox(t *testing.T) {
	binary := os.Getenv("NEXVIA_COMPOSE_SANDBOX_CTL")
	if os.Getenv("NEXVIA_ISOLATED_COMPOSE_SANDBOX") != "1" {
		t.Skip("requires disposable Debian guest and real ctl binary")
	}
	if os.Geteuid() != 0 || !strings.HasPrefix(binary, "/tmp/") {
		t.Fatal("requires root in the isolated guest and staged ctl binary")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	dir := t.TempDir()
	socket := filepath.Join(dir, "ctl.sock")
	cmd := exec.CommandContext(ctx, binary, "--socket", socket, "--state-dir", filepath.Join(dir, "state"), "--render-dir", filepath.Join(dir, "render"))
	log, err := os.Create(filepath.Join(dir, "ctl.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(socket); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("ctl socket unavailable")
		}
		time.Sleep(100 * time.Millisecond)
	}
	call := func(yaml string) (ipc.Response, bool) {
		raw, _ := json.Marshal(map[string]any{"app_id": "sample-app", "compose_yaml": yaml})
		resp, err := ipc.Call(socket, ipc.Request{Action: "app_compose_validate", Payload: raw}, 25*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		var report struct {
			Admitted bool `json:"admitted"`
		}
		_ = json.Unmarshal(resp.Data, &report)
		return resp, resp.OK && report.Admitted
	}
	valid, ok := call("services:\n  web:\n    image: nginx:1.27\n")
	if !ok {
		t.Fatalf("valid Compose rejected: %+v", valid)
	}
	sentinel, err := os.CreateTemp("/tmp", "nexvia-validation-sentinel-*.env")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(sentinel.Name())
	if err := sentinel.Chmod(0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := sentinel.WriteString("PRIVATE=SENTINEL_PRIVATE\n"); err != nil {
		t.Fatal(err)
	}
	if err := sentinel.Close(); err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, "services:\n  web:\n    image: nginx:1.27\n")
	}))
	defer remote.Close()
	for name, yaml := range map[string]string{
		"root file":           "services:\n  web:\n    image: nginx:1.27\n    env_file: /etc/shadow\n",
		"world-readable file": fmt.Sprintf("services:\n  web:\n    image: nginx:1.27\n    env_file: %s\n", sentinel.Name()),
		"remote include":      fmt.Sprintf("include:\n  - %s/compose.yml\nservices:\n  web:\n    image: nginx:1.27\n", remote.URL),
	} {
		resp, admitted := call(yaml)
		if admitted || strings.Contains(string(resp.Data), "SENTINEL_PRIVATE") || strings.Contains(resp.Error, "SENTINEL_PRIVATE") {
			t.Fatalf("sandbox accepted or leaked %s: %+v", name, resp)
		}
		t.Logf("%s rejected", name)
	}
	if hits.Load() != 0 {
		t.Fatalf("remote include crossed network namespace: %d", hits.Load())
	}
	t.Log("valid Compose admitted; root and public file reads rejected; remote include received zero requests")
}

// Real Compose config plus the guard used by install/update, on the independent VM.
func TestIsolatedHostComposeParserSecurity(t *testing.T) {
	if os.Getenv("NEXVIA_ISOLATED_CONFIG_TRANSACTION") != "1" {
		t.Skip("requires disposable Debian guest")
	}
	if os.Geteuid() != 0 {
		t.Fatal("requires root in isolated guest")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	root := t.TempDir()
	d := NewHostDriver(NewPlatformManager(filepath.Join(root, "state")))
	d.ConfigRoot, d.DataRoot = filepath.Join(root, "config"), filepath.Join(root, "data")
	const appID = "parser-real"
	cfg := d.appConfigDir(appID)
	if err := os.MkdirAll(cfg, 0o750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cfg, "docker-compose.yml")
	parse := func(raw string) (string, error) {
		t.Helper()
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		return d.resolveCompose(ctx, path, "", true)
	}
	base := "services:\n  web:\n    image: nginx:1.27\n"
	positive, err := parse(base + "    volumes:\n      - data:/data\nvolumes:\n  data: {}\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := InspectResolvedComposeJSON([]byte(positive), ComposePolicyOptions{AppID: appID, AllowMutableTag: true}); err != nil {
		t.Fatalf("app-owned named volume/network rejected: %v", err)
	}
	if !strings.Contains(positive, "nexvia-app-parser-real_data") || !strings.Contains(positive, "nexvia-app-parser-real_default") {
		t.Fatalf("resolved resources not scoped to app: %s", positive)
	}
	t.Log("real Compose generated isolated app-specific volume and network names")
	sentinel, err := os.CreateTemp("/tmp", "nexvia-parser-test-*.env")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(sentinel.Name())
	if err := sentinel.Chmod(0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := sentinel.WriteString("SECRET=PARSER_SENTINEL_VALUE\n"); err != nil {
		t.Fatal(err)
	}
	if err := sentinel.Close(); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		base + "    env_file: /etc/shadow\n",
		base + "    env_file: " + sentinel.Name() + "\n",
	} {
		out, err := parse(raw)
		if err == nil || strings.Contains(out, "PARSER_SENTINEL_VALUE") || strings.Contains(err.Error(), "PARSER_SENTINEL_VALUE") {
			t.Fatal("privileged host-file parse accepted or leaked secret")
		}
	}
	t.Log("actual lifecycle parser rejected root and public external env_file reads")
	for name, raw := range map[string]string{
		"volume driver mount": base + "    volumes:\n      - data:/data\nvolumes:\n  data:\n    driver: local\n    driver_opts:\n      type: none\n      o: bind\n      device: /etc\n",
		"external network":    base + "    networks: [shared]\nnetworks:\n  shared:\n    external: true\n",
		"external config":     base + "    configs: [sensitive]\nconfigs:\n  sensitive:\n    file: /etc/shadow\n",
		"container namespace": base + "    network_mode: container:other-app\n",
	} {
		out, err := parse(raw)
		if err != nil {
			t.Fatalf("actual Compose parser did not resolve %s fixture: %v", name, err)
		}
		if _, err := InspectResolvedComposeJSON([]byte(out), ComposePolicyOptions{AppID: appID, AllowMutableTag: true}); err == nil {
			t.Fatalf("guard accepted %s", name)
		}
		t.Logf("resolved %s rejected", name)
	}
	// Exercise the initial host entry using the exact split fields sent by Web.
	_, err = d.InstallOrUpgrade(ctx, HostInstallRequest{
		GenericCompose:     &GenericComposeInput{AppID: "parser-install", DisplayName: "Parser install"},
		ComposeYAML:        base + "    env_file: /etc/shadow\n",
		AdminRiskConfirmed: true,
	})
	if err == nil || !strings.Contains(err.Error(), "isolated Compose validation failed") {
		t.Fatalf("initial install did not reach isolated parser: %v", err)
	}
	t.Log("Web split-field request reached isolated initial deployment parser and failed closed")
}

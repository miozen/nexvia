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

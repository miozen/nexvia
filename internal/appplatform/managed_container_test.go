package appplatform

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestManagedComponentDiagnosticTargets(t *testing.T) {
	id := strings.Repeat("a", 64)
	other := strings.Repeat("b", 64)
	if selected, ok := selectManagedContainer(id+"\tsub-store\n"+other+"\tother", "sub-store"); !ok || selected != id {
		t.Fatal("exact managed service not selected")
	}
	if _, ok := selectManagedContainer(id+"\tfirst\n"+other+"\tsecond", "sub-store"); ok {
		t.Fatal("ambiguous project selected arbitrary container")
	}
	ports := map[string][]publishedContainerPort{"3001/tcp": {{HostIP: "127.0.0.1", HostPort: "3001"}, {HostIP: "192.168.10.1", HostPort: "4001"}}}
	local := map[string]bool{"127.0.0.1": true, "192.168.10.1": true}
	for _, target := range []string{"127.0.0.1:3001", "192.168.10.1:4001"} {
		if _, err := selectDiagnosticEndpoint(ports, local, "tcp", target); err != nil {
			t.Fatal(err)
		}
	}
	for _, target := range []string{"127.0.0.1:22", "169.254.169.254:80", "192.168.10.99:4001"} {
		if _, err := selectDiagnosticEndpoint(ports, local, "tcp", target); err == nil {
			t.Fatalf("unowned diagnostic target accepted: %s", target)
		}
	}
	var hits atomic.Int32
	offTarget := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer offTarget.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, offTarget.URL, http.StatusFound) }))
	defer source.Close()
	ok, _ := probeSubStoreHTTP(context.Background(), source.URL)
	if !ok || hits.Load() != 0 {
		t.Fatal("diagnostic HTTP redirect followed")
	}
	_, _ = probeLocalHTTP(context.Background(), source.URL)
	if hits.Load() != 0 {
		t.Fatal("DDNS diagnostic redirect followed")
	}
}

// This test must run in a disposable Debian guest, never against the host's
// shared Docker daemon. It verifies the actual published port and log binding.
func TestIsolatedManagedExtensionProbe(t *testing.T) {
	if os.Getenv("NEXVIA_ISOLATED_EXTENSION_PROBE") != "1" {
		t.Skip("requires disposable Debian Docker guest")
	}
	if !strings.HasPrefix(os.Getenv("DOCKER_HOST"), "unix:///tmp/nexvia-private-docker.") {
		t.Fatal("requires dedicated guest Docker socket")
	}
	worker, err := os.ReadFile(os.Getenv("NEXVIA_EXTENSION_TEST_WORKER"))
	if err != nil {
		t.Fatal(err)
	}
	var layer bytes.Buffer
	tw := tar.NewWriter(&layer)
	if err := tw.WriteHeader(&tar.Header{Name: "worker", Mode: 0o755, Size: int64(len(worker)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(worker); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	layerID := "sha256:" + sha256Hex(layer.Bytes())
	config, _ := json.Marshal(map[string]any{
		"architecture": "amd64", "os": "linux",
		"config": map[string]any{"Cmd": []string{"/worker"}},
		"rootfs": map[string]any{"type": "layers", "diff_ids": []string{layerID}},
	})
	configID := "sha256:" + sha256Hex(config)
	manifest, _ := json.Marshal(map[string]any{
		"schemaVersion": 2,
		"config":        map[string]any{"digest": configID, "size": len(config)},
		"layers":        []map[string]any{{"digest": layerID, "size": layer.Len()}},
	})
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/manifests/"):
			_, _ = w.Write(manifest)
		case strings.HasSuffix(r.URL.Path, "/blobs/"+configID):
			_, _ = w.Write(config)
		case strings.HasSuffix(r.URL.Path, "/blobs/"+layerID):
			_, _ = w.Write(layer.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer registry.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	result, err := pullImageWithOutbound(ctx, strings.TrimPrefix(registry.URL, "http://")+"/fixture:latest", OutboundPullPolicy{Mode: "direct_wan", AllowInsecureHTTP: true}, filepath.Join(t.TempDir(), "fixture.tar"), true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadImageTarIntoDocker(ctx, result.TarPath); err != nil {
		t.Fatal(err)
	}
	runner := OSCommandRunner{}
	// Real decoy with a familiar name and a different project, followed by the
	// managed service. Use different host ports, both bound to loopback only.
	decoy, err := runner.Run(ctx, "docker", "run", "-d", "--name", "decoy-substore-probe", "--label", "com.docker.compose.project=unrelated-project", "-p", "127.0.0.1:33002:3001", result.LocalRef)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Run(context.Background(), "docker", "rm", "-f", strings.TrimSpace(decoy))
	owned, err := runner.Run(ctx, "docker", "run", "-d", "--name", "owned-substore-probe", "--label", "com.docker.compose.project=nexvia-app-substore", "--label", "com.docker.compose.service=sub-store", "-e", "SUB_STORE_FRONTEND_BACKEND_PATH=/fixture-runtime-secret", "-p", "127.0.0.1:33001:3001", result.LocalRef)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Run(context.Background(), "docker", "rm", "-f", strings.TrimSpace(owned))
	var probe SubStoreDiagResult
	deadline := time.Now().Add(10 * time.Second)
	for {
		probe, err = RunSubStoreDiag(ctx, SubStoreDiagRequest{Action: "probe", Endpoint: "127.0.0.1:33001"}, t.TempDir())
		if err == nil && probe.OK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("owned actual probe: %+v %v", probe, err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if _, err := RunSubStoreDiag(ctx, SubStoreDiagRequest{Action: "probe", Endpoint: "127.0.0.1:33002"}, t.TempDir()); err == nil {
		t.Fatal("decoy service endpoint accepted")
	}
	logs, err := RunSubStoreDiag(ctx, SubStoreDiagRequest{Action: "logs", Lines: 20}, t.TempDir())
	if err != nil || !logs.OK || strings.Contains(logs.Output, "fixture-runtime-secret") || !strings.Contains(logs.Output, "REDACTED") {
		t.Fatalf("actual running container log projection failed: %v %+v", err, logs)
	}
	t.Log("owned running HTTP service probe passed; unrelated endpoint refused; real runtime secret redacted")
}

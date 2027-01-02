package appplatform

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsolatedComposeInitialInstall(t *testing.T) {
	if os.Getenv("NEXVIA_ISOLATED_DOCKER_COMPOSE") != "1" {
		t.Skip("requires disposable Debian Docker guest")
	}
	if !strings.HasPrefix(os.Getenv("DOCKER_HOST"), "unix:///tmp/nexvia-private-docker.") {
		t.Fatal("requires isolated Docker socket")
	}
	worker, err := os.ReadFile(os.Getenv("NEXVIA_COMPOSE_TEST_WORKER"))
	if err != nil {
		t.Fatal(err)
	}
	var layerBuffer bytes.Buffer
	tw := tar.NewWriter(&layerBuffer)
	if err := tw.WriteHeader(&tar.Header{Name: "worker", Mode: 0755, Size: int64(len(worker)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(worker); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	layer := layerBuffer.Bytes()
	layerDigest := "sha256:" + sha256Hex(layer)
	blobs := map[string][]byte{layerDigest: layer}
	manifests := map[string][]byte{}
	for _, service := range []string{"web", "worker"} {
		for _, version := range []string{"latest", "changed", "broken"} {
			command := "/worker"
			if version == "broken" && service == "worker" {
				command = "/nonexistent-worker"
			}
			config, _ := json.Marshal(map[string]any{"architecture": "amd64", "os": "linux", "config": map[string]any{"Cmd": []string{command}, "Labels": map[string]string{"service": service, "version": version}}, "rootfs": map[string]any{"type": "layers", "diff_ids": []string{layerDigest}}})
			digest := "sha256:" + sha256Hex(config)
			blobs[digest] = config
			manifests[service+"/"+version], _ = json.Marshal(map[string]any{"schemaVersion": 2, "config": map[string]any{"digest": digest, "size": len(config)}, "layers": []map[string]any{{"digest": layerDigest, "size": len(layer)}}})
		}
	}
	var direct, via atomic.Int32
	var version atomic.Value
	version.Store("latest")
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Proxy") == "yes" {
			via.Add(1)
		} else {
			direct.Add(1)
		}
		parts := strings.Split(r.URL.Path, "/")
		var data []byte
		if len(parts) == 5 && parts[3] == "manifests" {
			data = manifests[parts[2]+"/"+version.Load().(string)]
		} else if len(parts) == 5 && parts[3] == "blobs" {
			data = blobs[parts[4]]
		}
		if data == nil {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	defer registry.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), r.Method, registry.URL+r.URL.RequestURI(), nil)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		req.Header.Set("X-Test-Proxy", "yes")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		buf := new(bytes.Buffer)
		_, err = buf.ReadFrom(resp.Body)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(buf.Bytes())
	}))
	defer proxy.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	root := t.TempDir()
	pm := NewPlatformManager(filepath.Join(root, "state"))
	d := NewHostDriver(pm)
	d.ConfigRoot, d.DataRoot = filepath.Join(root, "config"), filepath.Join(root, "data")
	d.pullComposeImage = func(ctx context.Context, ref string, pol OutboundPullPolicy, p string, immutable bool) (*PulledImageResult, error) {
		pol.AllowInsecureHTTP = true
		return pullImageWithOutbound(ctx, ref, pol, p, immutable)
	}
	regHost := strings.TrimPrefix(registry.URL, "http://")
	raw := fmt.Sprintf("services:\n  web:\n    image: %s/web:latest\n    network_mode: none\n  worker:\n    image: %s/worker:latest\n    network_mode: none\n", regHost, regHost)
	request := func(id string) HostInstallRequest {
		return HostInstallRequest{GenericCompose: &GenericComposeInput{AppID: id, DisplayName: id}, ComposeYAML: raw, OutboundMode: "strict_proxy", ProxyURL: proxy.URL, AdminRiskConfirmed: true}
	}
	preview := func(req HostInstallRequest) HostInstallRequest {
		t.Helper()
		req.Preview = true
		res, err := d.InstallOrUpgrade(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Images) == 0 || len(res.ArtifactSHA256) != 64 {
			t.Fatal("incomplete preview")
		}
		req.Preview = false
		req.ConfirmedSHA256 = res.ArtifactSHA256
		return req
	}
	dead := request("initial-dead")
	dead.Preview, dead.ProxyURL = true, "http://127.0.0.1:1"
	if _, err := d.InstallOrUpgrade(ctx, dead); err == nil || direct.Load() != 0 {
		t.Fatal("dead strict proxy did not fail closed")
	}
	req := preview(request("initial-real"))
	if _, ok := pm.GetApp("initial-real"); ok {
		t.Fatal("preview registered app")
	}
	if _, err := os.Stat(d.appConfigDir("initial-real")); !os.IsNotExist(err) {
		t.Fatal("preview changed config")
	}
	version.Store("changed")
	if _, err := d.InstallOrUpgrade(ctx, req); err == nil {
		t.Fatal("changed digest accepted")
	}
	version.Store("latest")
	res, err := d.InstallOrUpgrade(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.App.ComposeImages) != 2 {
		t.Fatal("missing verified identities")
	}
	old := res.App
	resolved := filepath.Join(d.appConfigDir("initial-real"), ".resolved.yml")
	defer d.Runner.Run(context.Background(), "docker", "compose", "-p", composeProject(old.Manifest), "-f", resolved, "down")
	if err := d.verifyComposeContainers(ctx, old, resolved); err != nil {
		t.Fatal(err)
	}
	t.Log("real strict proxy two-service initial deployment and digest-drift refusal passed")
	version.Store("broken")
	bad := preview(request("initial-bad"))
	if _, err := d.InstallOrUpgrade(ctx, bad); err == nil {
		t.Fatal("failed startup accepted")
	}
	if _, ok := pm.GetApp("initial-bad"); ok {
		t.Fatal("failed initial install registered")
	}
	ids, err := d.Runner.Run(ctx, "docker", "ps", "-aq", "--filter", "label=com.docker.compose.project=nexvia-app-initial-bad")
	if err != nil || ids != "" {
		t.Fatalf("failed initial install left containers: %q %v", ids, err)
	}
	bad = preview(request("initial-real"))
	if _, err := d.InstallOrUpgrade(ctx, bad); err == nil {
		t.Fatal("failed redeploy accepted")
	}
	restored, _ := pm.GetApp("initial-real")
	if restored.ComposeImages["worker"].ImageID != old.ComposeImages["worker"].ImageID {
		t.Fatal("old image identity not restored")
	}
	if err := d.verifyComposeContainers(ctx, restored, resolved); err != nil {
		t.Fatal(err)
	}
	if via.Load() == 0 || direct.Load() != 0 {
		t.Fatalf("proxy=%d direct=%d", via.Load(), direct.Load())
	}
	t.Logf("actual partial startup and redeploy rollback passed; proxy=%d direct=%d", via.Load(), direct.Load())
	offlineTag := "nexvia-test-offline:fixture"
	if _, err := d.Runner.Run(ctx, "docker", "tag", old.ComposeImages["web"].LocalRef, offlineTag); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "offline.tar")
	if _, err := d.Runner.Run(ctx, "docker", "save", "-o", archive, offlineTag); err != nil {
		t.Fatal(err)
	}
	offline := HostInstallRequest{GenericCompose: &GenericComposeInput{AppID: "initial-offline", DisplayName: "Offline"}, ComposeYAML: "services:\n  web:\n    image: " + offlineTag + "\n    network_mode: none\n", ImageTarPath: archive, OutboundMode: "strict_proxy", AdminRiskConfirmed: true}
	beforeOffline := via.Load()
	offline = preview(offline)
	offlineResult, err := d.InstallOrUpgrade(ctx, offline)
	if err != nil {
		t.Fatal(err)
	}
	offlinePath := filepath.Join(d.appConfigDir("initial-offline"), ".resolved.yml")
	defer d.Runner.Run(context.Background(), "docker", "compose", "-p", composeProject(offlineResult.App.Manifest), "-f", offlinePath, "down")
	if err := d.verifyComposeContainers(ctx, offlineResult.App, offlinePath); err != nil {
		t.Fatal(err)
	}
	if via.Load() != beforeOffline || direct.Load() != 0 {
		t.Fatal("offline archive hit registry")
	}
	t.Log("actual offline Docker save archive confirmed, isolated tags loaded and runtime verified")
	link := filepath.Join(root, "redirected")
	if err := os.Symlink("/etc", link); err != nil {
		t.Fatal(err)
	}
	bindJSON := fmt.Sprintf(`{"services":{"web":{"volumes":[{"type":"bind","source":%q}]}}}`, filepath.Join(link, "shadow"))
	if err := validateComposeBindPaths([]byte(bindJSON)); err == nil {
		t.Fatal("bind symlink accepted")
	}
	t.Log("real symbolic link bind path rejected")
}

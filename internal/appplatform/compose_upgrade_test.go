package appplatform

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

type composeUpgradeRunner struct {
	images    map[string]string
	active    map[string]string
	loads     int
	failLoad  int
	failStart bool
}

// Use the actual Compose parser for config and override processing. Only the
// Docker Engine operations are simulated, to avoid sharing the host engine.
func (r *composeUpgradeRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	if name != "docker" {
		return "", fmt.Errorf("unexpected command %s", name)
	}
	joined := strings.Join(args, " ")
	if strings.Contains(joined, " config") {
		return (OSCommandRunner{}).Run(ctx, name, args...)
	}
	if args[0] == "load" {
		r.loads++
		if r.failLoad == r.loads {
			return "", errors.New("injected second image load failure")
		}
		f, err := os.Open(args[2])
		if err != nil {
			return "", err
		}
		defer f.Close()
		tr := tar.NewReader(f)
		files := map[string][]byte{}
		for {
			h, err := tr.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return "", err
			}
			files[h.Name], err = io.ReadAll(tr)
			if err != nil {
				return "", err
			}
		}
		var manifests []struct {
			Config   string
			RepoTags []string
		}
		if err := json.Unmarshal(files["manifest.json"], &manifests); err != nil {
			return "", err
		}
		for _, m := range manifests {
			for _, tag := range m.RepoTags {
				r.images[tag] = "sha256:" + sha256Hex(files[m.Config])
			}
		}
		return "loaded", nil
	}
	if args[0] == "image" && args[1] == "inspect" {
		id := r.images[args[len(args)-1]]
		if id == "" {
			return "", errors.New("image missing")
		}
		return id, nil
	}
	if args[0] == "container" && args[1] == "inspect" {
		return r.active[args[len(args)-1]], nil
	}
	if strings.Contains(joined, " ps --all -q ") {
		svc := args[len(args)-1]
		if r.active[svc] == "" {
			return "", nil
		}
		return svc, nil
	}
	if strings.Contains(joined, " ps --status running -q") {
		var services []string
		for svc := range r.active {
			services = append(services, svc)
		}
		return strings.Join(services, "\n"), nil
	}
	if strings.Contains(joined, " up -d ") {
		if r.failStart {
			r.failStart = false
			return "", errors.New("injected new Compose startup failure")
		}
		var path string
		for i, arg := range args {
			if arg == "-f" {
				path = args[i+1]
				break
			}
		}
		out, err := (OSCommandRunner{}).Run(ctx, "docker", "compose", "-f", path, "config", "--format", "json")
		if err != nil {
			return "", err
		}
		refs, err := composeServiceImages(out)
		if err != nil {
			return "", err
		}
		r.active = map[string]string{}
		for service, ref := range refs {
			if r.images[ref] == "" {
				return "", fmt.Errorf("image not loaded for %s", service)
			}
			r.active[service] = r.images[ref]
		}
		return "started", nil
	}
	if strings.HasSuffix(joined, " stop") {
		r.active = map[string]string{}
		return "stopped", nil
	}
	return "", fmt.Errorf("unexpected Docker operation %s", joined)
}

func TestComposeUpgradeAllImagesConfirmationAndRollback(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("Docker Compose parser required")
	}
	if _, err := (OSCommandRunner{}).Run(context.Background(), "docker", "compose", "version"); err != nil {
		t.Skip("Docker Compose parser required")
	}
	layer := MakeMinimalValidImageTar()
	layerID := "sha256:" + sha256Hex(layer)
	blobs := map[string][]byte{layerID: layer}
	manifests := map[string][]byte{}
	for _, service := range []string{"web", "worker"} {
		cfg := []byte(fmt.Sprintf(`{"architecture":"amd64","os":"linux","config":{"Labels":{"service":%q}},"rootfs":{"type":"layers","diff_ids":[%q]}}`, service, layerID))
		cfgID := "sha256:" + sha256Hex(cfg)
		blobs[cfgID] = cfg
		manifest, _ := json.Marshal(map[string]any{
			"schemaVersion": 2,
			"config":        map[string]any{"digest": cfgID, "size": len(cfg)},
			"layers":        []map[string]any{{"digest": layerID, "size": len(layer)}},
		})
		manifests[service] = manifest
	}
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		var data []byte
		if len(parts) == 5 && parts[3] == "manifests" {
			data = manifests[parts[2]]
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

	root := t.TempDir()
	pm := NewPlatformManager(filepath.Join(root, "state"))
	d := NewHostDriver(pm)
	d.ConfigRoot, d.DataRoot = filepath.Join(root, "config"), filepath.Join(root, "data")
	runner := &composeUpgradeRunner{images: map[string]string{}, active: map[string]string{}}
	d.Runner = runner
	d.pullComposeImage = func(ctx context.Context, ref string, pol OutboundPullPolicy, path string, immutable bool) (*PulledImageResult, error) {
		pol.AllowInsecureHTTP = true
		return pullImageWithOutbound(ctx, ref, pol, path, immutable)
	}
	regHost := strings.TrimPrefix(registry.URL, "http://")
	raw := fmt.Sprintf("services:\n  web:\n    image: %s/web:latest\n  worker:\n    image: %s/worker:latest\n", regHost, regHost)
	m, err := GenerateGenericComposeManifest(GenericComposeInput{AppID: "dual-service", DisplayName: "Dual Service", ComposeYAML: raw, WebPort: 18080})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := pm.InstallAppRecord(*m, TrustDecision{Allowed: true, Category: TrustUnsignedOffline})
	if err != nil {
		t.Fatal(err)
	}
	rec.RunState, rec.EnableState = RunRunning, EnableEnabled
	if err := pm.UpdateAppRecord(*rec); err != nil {
		t.Fatal(err)
	}
	cfg := d.appConfigDir(m.AppID)
	if err := os.MkdirAll(cfg, 0o700); err != nil {
		t.Fatal(err)
	}
	paths := []string{filepath.Join(cfg, "docker-compose.yml"), filepath.Join(cfg, ".resolved.yml")}
	for _, path := range paths {
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeComposeLock(cfg, sha256Hex([]byte(raw))); err != nil {
		t.Fatal(err)
	}
	for _, service := range []string{"web", "worker"} {
		id := "sha256:" + sha256Hex([]byte("old-"+service))
		runner.images[regHost+"/"+service+":latest"] = id
		runner.active[service] = id
	}
	oldWeb, oldWorker := runner.active["web"], runner.active["worker"]
	req := AppUpgradeRequest{AppID: m.AppID, OutboundMode: "direct_wan", Preview: true}
	src := NewUpdateSourceStore(filepath.Join(root, "sources.json"))
	preview, err := d.UpgradeFromSource(context.Background(), src, req)
	if err != nil || runner.loads != 0 || len(preview.Images) != 2 {
		t.Fatalf("preview: %+v %v loads=%d", preview, err, runner.loads)
	}
	req.Preview = false
	if _, err := d.UpgradeFromSource(context.Background(), src, req); err == nil || runner.loads != 0 {
		t.Fatal("unconfirmed image list executed")
	}
	req.ConfirmedSHA256 = preview.ArtifactSHA256
	runner.failLoad = 2
	if _, err := d.UpgradeFromSource(context.Background(), src, req); err == nil || runner.active["web"] != oldWeb || runner.active["worker"] != oldWorker {
		t.Fatalf("partial load failure changed runtime: %v %+v", err, runner.active)
	}
	runner.failLoad = 0
	runner.failStart = true
	if _, err := d.UpgradeFromSource(context.Background(), src, req); err == nil || runner.active["web"] != oldWeb || runner.active["worker"] != oldWorker {
		t.Fatalf("startup failure did not restore runtime: %v %+v", err, runner.active)
	}

	result, err := d.UpgradeFromSource(context.Background(), src, req)
	if err != nil || len(result.Images) != 2 {
		t.Fatalf("upgrade: %+v %v", result, err)
	}
	for service, identity := range result.Images {
		if runner.active[service] != identity.ImageID || !strings.HasPrefix(identity.LocalRef, "nexvia-local/image:sha256-") {
			t.Fatalf("wrong active image for %s: %+v", service, identity)
		}
	}
	saved, _ := pm.GetApp(m.AppID)
	if len(saved.ComposeImages) != 2 {
		t.Fatalf("image identity not persisted: %+v", saved)
	}
	verifiedConfig, err := os.ReadFile(paths[1])
	if err != nil {
		t.Fatal(err)
	}
	// A freshly hashed file using original source tags must still be rejected.
	if err := os.WriteFile(paths[1], []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeComposeLock(cfg, sha256Hex([]byte(raw))); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ControlApp(context.Background(), m.AppID, "start"); err == nil {
		t.Fatal("verified image binding bypassed by updated Compose file")
	}
	if err := os.WriteFile(paths[1], verifiedConfig, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeComposeLock(cfg, sha256Hex(verifiedConfig)); err != nil {
		t.Fatal(err)
	}

	if _, err := d.RollbackApp(context.Background(), m.AppID); err != nil || runner.active["web"] != oldWeb || runner.active["worker"] != oldWorker {
		t.Fatalf("manual rollback failed: %v %+v", err, runner.active)
	}
	restored, _ := pm.GetApp(m.AppID)
	if restored.ComposeImages["web"].ImageID != oldWeb || restored.ComposeImages["worker"].ImageID != oldWorker {
		t.Fatalf("rollback registry inconsistent: %+v", restored)
	}
}

// Opt-in only on a disposable Docker daemon in independent user, mount, PID
// and network namespaces. No test image is downloaded from the internet.
func TestIsolatedDockerComposeUpgrade(t *testing.T) {
	if os.Getenv("NEXVIA_ISOLATED_DOCKER_COMPOSE") != "1" {
		t.Skip("requires isolated Docker daemon and static worker fixture")
	}
	if !strings.HasPrefix(os.Getenv("DOCKER_HOST"), "unix:///tmp/nexvia-private-docker.") {
		t.Fatal("must use disposable private Docker socket")
	}
	worker, err := os.ReadFile(os.Getenv("NEXVIA_COMPOSE_TEST_WORKER"))
	if err != nil {
		t.Fatal(err)
	}
	var layerBuffer bytes.Buffer
	tw := tar.NewWriter(&layerBuffer)
	if err := tw.WriteHeader(&tar.Header{Name: "worker", Mode: 0o755, Size: int64(len(worker)), Typeflag: tar.TypeReg}); err != nil {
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
		for _, version := range []string{"old", "latest", "broken"} {
			command := "/worker"
			if version == "broken" && service == "worker" {
				command = "/nonexistent-worker"
			}
			config, _ := json.Marshal(map[string]any{
				"architecture": "amd64", "os": "linux",
				"config": map[string]any{"Cmd": []string{command}, "Labels": map[string]string{"service": service, "version": version}},
				"rootfs": map[string]any{"type": "layers", "diff_ids": []string{layerDigest}},
			})
			configDigest := "sha256:" + sha256Hex(config)
			blobs[configDigest] = config
			manifests[service+"/"+version], _ = json.Marshal(map[string]any{
				"schemaVersion": 2,
				"config":        map[string]any{"digest": configDigest, "size": len(config)},
				"layers":        []map[string]any{{"digest": layerDigest, "size": len(layer)}},
			})
		}
	}
	var broken atomic.Bool
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		var data []byte
		if len(parts) == 5 && parts[3] == "manifests" {
			version := parts[4]
			if version == "latest" && broken.Load() {
				version = "broken"
			}
			data = manifests[parts[2]+"/"+version]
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

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	root := t.TempDir()
	pm := NewPlatformManager(filepath.Join(root, "state"))
	d := NewHostDriver(pm)
	d.ConfigRoot, d.DataRoot = filepath.Join(root, "config"), filepath.Join(root, "data")
	d.pullComposeImage = func(ctx context.Context, ref string, pol OutboundPullPolicy, path string, immutable bool) (*PulledImageResult, error) {
		pol.AllowInsecureHTTP = true
		return pullImageWithOutbound(ctx, ref, pol, path, immutable)
	}
	regHost := strings.TrimPrefix(registry.URL, "http://")
	raw := fmt.Sprintf("services:\n  web:\n    image: %s/web:latest\n    network_mode: none\n  worker:\n    image: %s/worker:latest\n    network_mode: none\n", regHost, regHost)
	m, err := GenerateGenericComposeManifest(GenericComposeInput{AppID: "dual-real", DisplayName: "Dual Real", ComposeYAML: raw, WebPort: 18080})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := pm.InstallAppRecord(*m, TrustDecision{Allowed: true, Category: TrustUnsignedOffline})
	if err != nil {
		t.Fatal(err)
	}
	rec.ComposeImages = map[string]ComposeImageIdentity{}
	resolved := raw
	for _, service := range []string{"web", "worker"} {
		ref := regHost + "/" + service + ":old"
		pulled, err := d.pullComposeImage(ctx, ref, OutboundPullPolicy{Mode: "direct_wan"}, filepath.Join(root, service+".tar"), true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := LoadImageTarIntoDocker(ctx, pulled.TarPath); err != nil {
			t.Fatal(err)
		}
		rec.ComposeImages[service] = ComposeImageIdentity{SourceRef: ref, LocalRef: pulled.LocalRef, ImageID: pulled.ConfigDigest, ManifestDigest: pulled.ManifestSHA}
		resolved = strings.ReplaceAll(resolved, regHost+"/"+service+":latest", pulled.LocalRef)
	}
	cfg := d.appConfigDir(m.AppID)
	if err := os.MkdirAll(cfg, 0o700); err != nil {
		t.Fatal(err)
	}
	resolvedPath := filepath.Join(cfg, ".resolved.yml")
	if err := os.WriteFile(filepath.Join(cfg, "docker-compose.yml"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(resolvedPath, []byte(resolved), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeComposeLock(cfg, sha256Hex([]byte(resolved))); err != nil {
		t.Fatal(err)
	}
	if err := d.startVerifiedCompose(ctx, *rec, resolvedPath); err != nil {
		t.Fatalf("real initial Compose startup: %v", err)
	}
	rec.RunState, rec.EnableState = RunRunning, EnableEnabled
	if err := pm.UpdateAppRecord(*rec); err != nil {
		t.Fatal(err)
	}
	old := rec.ComposeImages
	src := NewUpdateSourceStore(filepath.Join(root, "sources.json"))
	upgrade := func() (AppUpgradeResult, error) {
		req := AppUpgradeRequest{AppID: m.AppID, OutboundMode: "direct_wan", Preview: true}
		preview, err := d.UpgradeFromSource(ctx, src, req)
		if err != nil {
			return preview, err
		}
		req.Preview, req.ConfirmedSHA256 = false, preview.ArtifactSHA256
		return d.UpgradeFromSource(ctx, src, req)
	}
	result, err := upgrade()
	if err != nil {
		t.Fatalf("real Compose upgrade: %v", err)
	}
	newRec, _ := pm.GetApp(m.AppID)
	if len(result.Images) != 2 || newRec.ComposeImages["web"].ImageID == old["web"].ImageID || newRec.ComposeImages["worker"].ImageID == old["worker"].ImageID {
		t.Fatalf("real Compose did not install both new identities: %+v", result)
	}
	if err := d.verifyComposeContainers(ctx, newRec, resolvedPath); err != nil {
		t.Fatal(err)
	}
	broken.Store(true)
	if _, err := upgrade(); err == nil {
		t.Fatal("broken worker unexpectedly started")
	}
	restored, _ := pm.GetApp(m.AppID)
	if restored.ComposeImages["worker"].ImageID != newRec.ComposeImages["worker"].ImageID {
		t.Fatal("startup failure did not restore registry")
	}
	if err := d.verifyComposeContainers(ctx, restored, resolvedPath); err != nil {
		t.Fatalf("real Compose compensation: %v", err)
	}
	t.Log("real two-service image upgrade and failed-start compensation verified")
}

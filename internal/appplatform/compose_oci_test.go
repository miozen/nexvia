package appplatform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestAPP03PreGateConcurrentDirectAndStrictProxyOCIPull(t *testing.T) {
	// Prepare valid OCI config & layer blobs
	layerBytes := MakeMinimalValidImageTar()
	layerSum := sha256.Sum256(layerBytes)
	layerDigest := "sha256:" + hex.EncodeToString(layerSum[:])

	cfgBytes := []byte(`{"architecture":"amd64","os":"linux","rootfs":{"type":"layers","diff_ids":["` + layerDigest + `"]}}`)
	cfgSum := sha256.Sum256(cfgBytes)
	cfgDigest := "sha256:" + hex.EncodeToString(cfgSum[:])

	manObj := map[string]any{
		"schemaVersion": 2,
		"mediaType":     "application/vnd.docker.distribution.manifest.v2+json",
		"config":        map[string]any{"mediaType": "application/vnd.docker.container.image.v1+json", "size": len(cfgBytes), "digest": cfgDigest},
		"layers":        []map[string]any{{"mediaType": "application/vnd.docker.image.rootfs.diff.tar", "size": len(layerBytes), "digest": layerDigest}},
	}
	manBytes, _ := json.Marshal(manObj)

	var directHits atomic.Int64
	var tamperBlob atomic.Bool
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Via-Test-Proxy") == "" {
			directHits.Add(1)
		}
		switch {
		case strings.Contains(r.URL.Path, "/manifests/"):
			w.Header().Set("Content-Type", "application/vnd.docker.distribution.manifest.v2+json")
			_, _ = w.Write(manBytes)
		case strings.HasSuffix(r.URL.Path, "/blobs/"+cfgDigest):
			_, _ = w.Write(cfgBytes)
		case strings.HasSuffix(r.URL.Path, "/blobs/"+layerDigest):
			if tamperBlob.Load() {
				_, _ = w.Write([]byte("corrupted-tampered-layer"))
				return
			}
			_, _ = w.Write(layerBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer registry.Close()

	var proxyHits atomic.Int64
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		targetReq, err := http.NewRequestWithContext(r.Context(), r.Method, r.RequestURI, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		targetReq.Header = r.Header.Clone()
		targetReq.Header.Set("X-Via-Test-Proxy", "1")
		resp, err := http.DefaultTransport.RoundTrip(targetReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for k, vs := range resp.Header {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}))
	defer proxySrv.Close()

	regHost := strings.TrimPrefix(registry.URL, "http://")
	imgRef := regHost + "/nexvia/testapp:1.0.0"
	dir := t.TempDir()

	// 1. Concurrent mixed pull: App A (direct_wan) + App B (strict_proxy) in parallel with ZERO dockerd proxy mutation
	var wg sync.WaitGroup
	var resDirect, resProxy *PulledImageResult
	var errDirect, errProxy error

	wg.Add(2)
	go func() {
		defer wg.Done()
		resDirect, errDirect = PullImageWithOutbound(context.Background(), imgRef, OutboundPullPolicy{
			Mode:              "direct_wan",
			AllowInsecureHTTP: true,
		}, filepath.Join(dir, "appA.tar"))
	}()
	go func() {
		defer wg.Done()
		resProxy, errProxy = PullImageWithOutbound(context.Background(), imgRef, OutboundPullPolicy{
			Mode:              "strict_proxy",
			ProxyURL:          proxySrv.URL,
			AllowInsecureHTTP: true,
			ProxyHealthCheck:  func() error { return nil },
		}, filepath.Join(dir, "appB.tar"))
	}()
	wg.Wait()

	if errDirect != nil || resDirect == nil || resDirect.ViaProxy {
		t.Fatalf("direct_wan pull failed: res=%+v err=%v", resDirect, errDirect)
	}
	if errProxy != nil || resProxy == nil || !resProxy.ViaProxy {
		t.Fatalf("strict_proxy pull failed: res=%+v err=%v", resProxy, errProxy)
	}
	if resDirect.ManifestSHA != resProxy.ManifestSHA || proxyHits.Load() < 3 {
		t.Fatalf("expected identical verified digest and >=3 proxy hits, got direct=%s proxy=%s hits=%d", resDirect.ManifestSHA, resProxy.ManifestSHA, proxyHits.Load())
	}

	// 2. strict_proxy fail-closed when NexProxy is unhealthy -> ZERO direct hits allowed
	beforeDirect := directHits.Load()
	_, err := PullImageWithOutbound(context.Background(), imgRef, OutboundPullPolicy{
		Mode:              "strict_proxy",
		ProxyURL:          proxySrv.URL,
		AllowInsecureHTTP: true,
		ProxyHealthCheck:  func() error { return errors.New("nexproxy stopped") },
	}, filepath.Join(dir, "appC.tar"))
	if err == nil || !strings.Contains(err.Error(), "ERR_STRICT_PROXY_UNAVAILABLE") {
		t.Fatalf("expected ERR_STRICT_PROXY_UNAVAILABLE, got %v", err)
	}
	if directHits.Load() != beforeDirect {
		t.Fatalf("SECURITY VIOLATION: strict_proxy leaked direct traffic (%d -> %d)", beforeDirect, directHits.Load())
	}

	// 3. Tampered layer digest -> hard reject
	tamperBlob.Store(true)
	_, err = PullImageWithOutbound(context.Background(), imgRef, OutboundPullPolicy{
		Mode:              "direct_wan",
		AllowInsecureHTTP: true,
	}, filepath.Join(dir, "appTamper.tar"))
	if err == nil || !strings.Contains(err.Error(), "ERR_DIGEST_MISMATCH") {
		t.Fatalf("expected ERR_DIGEST_MISMATCH on tampered blob, got %v", err)
	}
}

func TestComposeResolvedSecurityAndAntiDriftLock(t *testing.T) {
	// 1. Valid resolved PaoPaoDNS config passes & locks cleanly
	validJSON := []byte(`{
		"services": {
			"paopaodns": {
				"image": "public.ecr.aws/sliamb/paopaodns@sha256:2222222222222222222222222222222222222222222222222222222222222222",
				"ports": [{"host_ip": "127.0.0.1", "published": "5353", "target": 53, "protocol": "udp"}],
				"volumes": [{"type": "bind", "source": "/var/lib/nexvia/apps/paopaodns/data", "target": "/data"}]
			}
		}
	}`)
	rep, err := InspectResolvedComposeJSON(validJSON, ComposePolicyOptions{
		AppID:               "paopaodns",
		RequirePinnedDigest: true,
	})
	if err != nil || !rep.Admitted || rep.IsFullSecuritySandbox {
		t.Fatalf("expected valid paopaodns admitted with IsFullSecuritySandbox=false, got %+v, %v", rep, err)
	}

	// Lock & anti-drift verification
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	_ = os.WriteFile(envPath, RenderDotEnv(BuiltinComposeTemplates()["paopaodns"].DefaultEnv), 0o600)
	resolvedYAML := []byte("services:\n  paopaodns:\n    image: public.ecr.aws/sliamb/paopaodns@sha256:2222222222222222222222222222222222222222222222222222222222222222\n")
	if _, err := LockResolvedCompose(dir, ComposeModeTemplateParams, resolvedYAML, validJSON, rep, []string{envPath}); err != nil {
		t.Fatalf("LockResolvedCompose failed: %v", err)
	}
	if _, err := VerifyComposeLockConsistent(dir); err != nil {
		t.Fatalf("VerifyComposeLockConsistent failed: %v", err)
	}
	// Mutating external .env MUST trigger ERR_COMPOSE_LOCK_DRIFT
	_ = os.WriteFile(envPath, []byte("PAOPAO_PORT=53\n"), 0o600)
	if _, err := VerifyComposeLockConsistent(dir); err == nil || !strings.Contains(err.Error(), "ERR_COMPOSE_LOCK_DRIFT") {
		t.Fatalf("expected ERR_COMPOSE_LOCK_DRIFT on .env change, got %v", err)
	}

	// Verify safe ComposeUpArgs enforce --pull=never --no-build
	args := strings.Join(ComposeUpArgs("nexvia-app-paopaodns", filepath.Join(dir, ".resolved.yml")), " ")
	if !strings.Contains(args, "--pull=never") || !strings.Contains(args, "--no-build") {
		t.Fatalf("ComposeUpArgs missing --pull=never/--no-build: %s", args)
	}

	// 2. Negative security cases on resolved Compose JSON
	negCases := []struct {
		name     string
		jsonBody string
		wantCode string
	}{
		{
			name:     "mutable latest tag",
			jsonBody: `{"services":{"a":{"image":"nginx:latest"}}}`,
			wantCode: "ERR_COMPOSE_MUTABLE_TAG",
		},
		{
			name:     "build directive forbidden",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","build":{"context":"."}}}}`,
			wantCode: "ERR_COMPOSE_BUILD_FORBIDDEN",
		},
		{
			name:     "privileged container forbidden",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","privileged":true}}}`,
			wantCode: "ERR_COMPOSE_PRIVILEGED_FORBIDDEN",
		},
		{
			name:     "host network forbidden",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","network_mode":"host"}}}`,
			wantCode: "ERR_COMPOSE_HOST_NETWORK",
		},
		{
			name:     "dangerous linux cap SYS_ADMIN",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","cap_add":["SYS_ADMIN"]}}}`,
			wantCode: "ERR_COMPOSE_DANGEROUS_CAP",
		},
		{
			name:     "docker.sock mount forbidden",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","volumes":[{"type":"bind","source":"/var/run/docker.sock","target":"/var/run/docker.sock"}]}}}`,
			wantCode: "ERR_COMPOSE_DOCKER_SOCK_FORBIDDEN",
		},
		{
			name:     "cross-app mount forbidden",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","volumes":[{"type":"bind","source":"/var/lib/nexvia/apps/nexproxy","target":"/steal"}]}}}`,
			wantCode: "ERR_COMPOSE_FORBIDDEN_MOUNT",
		},
		{
			name:     "wildcard WAN port bind forbidden",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","ports":[{"host_ip":"0.0.0.0","published":"8080","target":80}]}}}`,
			wantCode: "ERR_COMPOSE_WAN_BIND_FORBIDDEN",
		},
		{
			name:     "NexVia core port 53 conflict",
			jsonBody: `{"services":{"a":{"image":"foo:1.0","ports":[{"host_ip":"127.0.0.1","published":"53","target":53}]}}}`,
			wantCode: "ERR_COMPOSE_CORE_PORT_CONFLICT",
		},
	}

	for _, tc := range negCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := InspectResolvedComposeJSON([]byte(tc.jsonBody), ComposePolicyOptions{AppID: "substore"})
			if err == nil || !strings.Contains(err.Error(), tc.wantCode) {
				t.Fatalf("case %s: expected %s, got %v", tc.name, tc.wantCode, err)
			}
		})
	}
}

func TestRegistryBearerAndAMD64ManifestIndex(t *testing.T) {
	layer := MakeMinimalValidImageTar()
	layerDigest := "sha256:" + sha256Hex(layer)
	config := []byte(`{"architecture":"amd64","os":"linux","rootfs":{"type":"layers","diff_ids":["` + layerDigest + `"]}}`)
	cfgDigest := "sha256:" + sha256Hex(config)
	child, _ := json.Marshal(map[string]any{
		"schemaVersion": 2,
		"config":        map[string]any{"digest": cfgDigest, "size": len(config)},
		"layers":        []map[string]any{{"digest": layerDigest, "size": len(layer)}},
	})
	childDigest := "sha256:" + sha256Hex(child)
	index, _ := json.Marshal(map[string]any{
		"schemaVersion": 2,
		"manifests": []any{
			map[string]any{"digest": "sha256:" + strings.Repeat("0", 64), "platform": map[string]string{"os": "linux", "architecture": "arm64"}},
			map[string]any{"digest": childDigest, "size": len(child), "platform": map[string]string{"os": "linux", "architecture": "amd64"}},
		},
	})
	var tokenHits, registryHits atomic.Int32
	var serverURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			tokenHits.Add(1)
			if r.URL.Query().Get("scope") != "repository:example/test:pull" || r.URL.Query().Get("service") != "example-registry" {
				http.Error(w, "bad token request", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"fixture-token"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer fixture-token" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="`+serverURL+`/token",service="example-registry",scope="repository:example/test:pull"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		registryHits.Add(1)
		switch {
		case strings.HasSuffix(r.URL.Path, "/manifests/latest"):
			w.Header().Set("Docker-Content-Digest", "sha256:"+sha256Hex(index))
			_, _ = w.Write(index)
		case strings.HasSuffix(r.URL.Path, "/manifests/"+childDigest):
			_, _ = w.Write(child)
		case strings.HasSuffix(r.URL.Path, "/blobs/"+cfgDigest):
			_, _ = w.Write(config)
		case strings.HasSuffix(r.URL.Path, "/blobs/"+layerDigest):
			_, _ = w.Write(layer)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	serverURL = srv.URL
	ref := strings.TrimPrefix(srv.URL, "http://") + "/example/test:latest"
	result, err := pullImageWithOutbound(context.Background(), ref, OutboundPullPolicy{Mode: "direct_wan", AllowInsecureHTTP: true}, filepath.Join(t.TempDir(), "image.tar"), true)
	if err != nil || result.ManifestSHA != childDigest || result.ConfigDigest != cfgDigest || tokenHits.Load() != 1 || registryHits.Load() != 4 {
		t.Fatalf("Bearer/index pull: %+v %v token=%d registry=%d", result, err, tokenHits.Load(), registryHits.Load())
	}
	if os.Getenv("NEXVIA_ISOLATED_DOCKER_LOAD") == "1" {
		if !strings.HasPrefix(os.Getenv("DOCKER_HOST"), "unix:///tmp/nexvia-private-docker.") {
			t.Fatal("requires the dedicated disposable Docker daemon socket")
		}
		if out, err := LoadImageTarIntoDocker(context.Background(), result.TarPath); err != nil {
			t.Fatalf("real Docker image load failed: %s %v", out, err)
		}
		driver := &HostDriver{Runner: OSCommandRunner{}}
		id, err := driver.inspectImageID(context.Background(), result.LocalRef)
		if err != nil || id != cfgDigest {
			t.Fatalf("real Docker image identity: %s %v", id, err)
		}
		t.Logf("real Docker image load verified %s -> %s", result.LocalRef, id)
		// A similarly named unrelated container must never be selected.
		runner := OSCommandRunner{}
		_, err = runner.Run(context.Background(), "docker", "create", "--name", "decoy-substore", "--network", "none", "--label", "com.docker.compose.project=unrelated-project", "--label", "com.docker.compose.service=sub-store", result.LocalRef, "/missing")
		if err != nil {
			t.Fatal(err)
		}
		owned, err := runner.Run(context.Background(), "docker", "create", "--name", "owned-substore", "--network", "none", "--label", "com.docker.compose.project=nexvia-app-substore", "--label", "com.docker.compose.service=sub-store", result.LocalRef, "/missing")
		if err != nil {
			t.Fatal(err)
		}
		found, ok := findSubStoreContainer(context.Background())
		if !ok || found != strings.TrimSpace(owned) {
			t.Fatalf("real Docker owned service selection failed: %s", found)
		}
		if _, err := managedDiagnosticEndpoint(context.Background(), "substore", found, "tcp", "127.0.0.1:3001"); err == nil {
			t.Fatal("stopped container diagnostic endpoint accepted")
		}
		t.Log("real Docker project ownership verified; stopped container probe refused")

	}
}

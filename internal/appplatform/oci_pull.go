package appplatform

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// OutboundPullPolicy governs how an OCI image is pulled WITHOUT ever mutating
// global dockerd proxy settings (R05: Candidate A bypass OCI pull + docker load).
type OutboundPullPolicy struct {
	Mode              string       `json:"mode"` // direct_wan | strict_proxy
	ProxyURL          string       `json:"proxy_url,omitempty"`
	AllowInsecureHTTP bool         `json:"allow_insecure_http,omitempty"` // For local test registries only
	ProxyHealthCheck  func() error `json:"-"`
}

// PulledImageResult records the verified digest and docker-loadable archive path.
type PulledImageResult struct {
	ImageRef     string `json:"image_ref"`
	LocalRef     string `json:"local_ref,omitempty"` // digest-specific local tag for managed upgrades
	PinnedRef    string `json:"pinned_ref"`          // repo@sha256:...
	ManifestSHA  string `json:"manifest_sha256"`
	ConfigDigest string `json:"config_digest"`
	LayerCount   int    `json:"layer_count"`
	TarPath      string `json:"tar_path"`
	OutboundMode string `json:"outbound_mode"`
	ViaProxy     bool   `json:"via_proxy"`
}

type ociManifestV2 struct {
	SchemaVersion int    `json:"schemaVersion"`
	MediaType     string `json:"mediaType"`
	Config        struct {
		MediaType string `json:"mediaType"`
		Size      int64  `json:"size"`
		Digest    string `json:"digest"`
	} `json:"config"`
	Layers []struct {
		MediaType string `json:"mediaType"`
		Size      int64  `json:"size"`
		Digest    string `json:"digest"`
	} `json:"layers"`
}

// BuildIsolatedHTTPClient constructs a per-task http.Client with strict outbound isolation.
// When Mode == "strict_proxy", it checks ProxyHealthCheck first and FAILS CLOSED (zero direct dial).
func BuildIsolatedHTTPClient(pol OutboundPullPolicy, timeout time.Duration) (*http.Client, bool, error) {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	mode := strings.TrimSpace(pol.Mode)
	if mode == "" {
		mode = "direct_wan"
	}
	switch mode {
	case "direct_wan":
		tr := &http.Transport{
			Proxy: nil, // Explicit zero proxy inheritance from host env
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
		}
		return &http.Client{Transport: tr, Timeout: timeout}, false, nil

	case "strict_proxy":
		if pol.ProxyHealthCheck != nil {
			if err := pol.ProxyHealthCheck(); err != nil {
				return nil, false, verr("ERR_STRICT_PROXY_UNAVAILABLE", "updater_outbound", fmt.Sprintf("strict_proxy unavailable (refusing silent downgrade to direct): %v", err))
			}
		}
		if strings.TrimSpace(pol.ProxyURL) == "" {
			return nil, false, verr("ERR_STRICT_PROXY_UNAVAILABLE", "updater_outbound", "strict_proxy selected but NexProxy local proxy endpoint is not configured (zero direct leak)")
		}
		u, err := url.Parse(pol.ProxyURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5") {
			return nil, false, verr("ERR_STRICT_PROXY_UNAVAILABLE", "updater_outbound", fmt.Sprintf("invalid proxy_url %q", pol.ProxyURL))
		}
		tr := &http.Transport{
			Proxy: http.ProxyURL(u),
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
		}
		return &http.Client{Transport: tr, Timeout: timeout}, true, nil

	default:
		return nil, false, verr("ERR_OUTBOUND_MODE", "updater_outbound", fmt.Sprintf("invalid outbound mode %q", mode))
	}
}

// parseImageRef splits "registry/repo:tag" or "registry/repo@sha256:..." into components.
func parseImageRef(ref string) (registry, repo, tagOrDigest string, err error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", "", "", fmt.Errorf("empty image ref")
	}
	if idx := strings.Index(ref, "@"); idx > 0 {
		tagOrDigest = ref[idx+1:]
		ref = ref[:idx]
	} else {
		lastSlash := strings.LastIndex(ref, "/")
		lastColon := strings.LastIndex(ref, ":")
		if lastColon > lastSlash {
			tagOrDigest = ref[lastColon+1:]
			ref = ref[:lastColon]
		} else {
			tagOrDigest = "latest"
		}
	}
	parts := strings.SplitN(ref, "/", 2)
	if len(parts) == 2 && (strings.Contains(parts[0], ".") || strings.Contains(parts[0], ":") || parts[0] == "localhost") {
		registry = parts[0]
		if registry == "docker.io" || registry == "index.docker.io" {
			registry = "registry-1.docker.io"
		}
		return registry, parts[1], tagOrDigest, nil
	}
	if len(parts) == 1 {
		return "registry-1.docker.io", "library/" + parts[0], tagOrDigest, nil
	}
	return "registry-1.docker.io", ref, tagOrDigest, nil
}

// PullImageWithOutbound pulls an OCI/Docker v2 image using a per-task isolated HTTP client,
// verifies SHA256 digests of manifest, config, and all layers, and writes a docker-loadable tar.
// Concurrent direct_wan and strict_proxy pulls NEVER touch global dockerd proxy config.
func PullImageWithOutbound(ctx context.Context, imageRef string, pol OutboundPullPolicy, destTarPath string) (*PulledImageResult, error) {
	return pullImageWithOutbound(ctx, imageRef, pol, destTarPath, false)
}

func pullImageWithOutbound(ctx context.Context, imageRef string, pol OutboundPullPolicy, destTarPath string, immutableLocalTag bool) (*PulledImageResult, error) {
	client, viaProxy, err := BuildIsolatedHTTPClient(pol, 2*time.Minute)
	if err != nil {
		return nil, err
	}
	registry, repo, reference, err := parseImageRef(imageRef)
	if err != nil {
		return nil, err
	}
	scheme := "https"
	if pol.AllowInsecureHTTP {
		scheme = "http"
	}

	// 1. Resolve the image manifest over the selected outbound (including
	// anonymous bearer token exchange and linux/amd64 manifest indexes).
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || req.URL.User != nil || (req.URL.Scheme != "https" && !(pol.AllowInsecureHTTP && req.URL.Scheme == "http")) {
			return fmt.Errorf("registry redirect rejected")
		}
		if req.URL.Host != registry {
			req.Header.Del("Authorization")
		}
		return nil
	}
	session := &registrySession{client: client, registry: registry, repo: repo, scheme: scheme}
	manBytes, manSHA, err := session.resolveImageManifest(ctx, reference)
	if err != nil {
		if viaProxy {
			return nil, verr("ERR_STRICT_PROXY_PULL_FAILED", "updater_outbound", fmt.Sprintf("strict_proxy pull failed (zero direct fallback): %v", err))
		}
		return nil, err
	}

	var man ociManifestV2
	if err := json.Unmarshal(manBytes, &man); err != nil {
		return nil, fmt.Errorf("parse OCI manifest: %w", err)
	}
	if man.Config.Digest == "" {
		return nil, fmt.Errorf("OCI manifest missing config digest")
	}

	fetchVerifiedBlob := func(digest string) ([]byte, error) {
		if !strings.HasPrefix(digest, "sha256:") {
			return nil, fmt.Errorf("unsupported digest format %q", digest)
		}
		blobURL := fmt.Sprintf("%s://%s/v2/%s/blobs/%s", scheme, registry, repo, digest)
		bresp, err := session.get(ctx, blobURL, "")
		if err != nil {
			return nil, err
		}
		defer bresp.Body.Close()
		if bresp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("blob %s HTTP %d", digest, bresp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(bresp.Body, 512*1024*1024))
		if err != nil {
			return nil, err
		}
		got := sha256.Sum256(data)
		if "sha256:"+hex.EncodeToString(got[:]) != digest {
			return nil, verr("ERR_DIGEST_MISMATCH", "image.blob", fmt.Sprintf("blob digest mismatch for %s", digest))
		}
		return data, nil
	}

	cfgBytes, err := fetchVerifiedBlob(man.Config.Digest)
	if err != nil {
		return nil, err
	}
	var imageConfig struct {
		OS           string `json:"os"`
		Architecture string `json:"architecture"`
	}
	if err := json.Unmarshal(cfgBytes, &imageConfig); err != nil || imageConfig.OS != "linux" || imageConfig.Architecture != "amd64" {
		return nil, fmt.Errorf("image config does not match linux/amd64")
	}

	// 2. Write standard docker-loadable tar archive
	if err := os.MkdirAll(filepath.Dir(destTarPath), 0o750); err != nil {
		return nil, err
	}
	tmpTar := destTarPath + ".tmp"
	f, err := os.OpenFile(tmpTar, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	tw := tar.NewWriter(f)

	writeEntry := func(name string, data []byte) error {
		hdr := &tar.Header{
			Name:     name,
			Mode:     0o644,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
			ModTime:  time.Now().UTC(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}

	cfgFile := strings.TrimPrefix(man.Config.Digest, "sha256:") + ".json"
	if err := writeEntry(cfgFile, cfgBytes); err != nil {
		tw.Close()
		f.Close()
		_ = os.Remove(tmpTar)
		return nil, err
	}

	layerFiles := make([]string, 0, len(man.Layers))
	for _, layer := range man.Layers {
		ldata, err := fetchVerifiedBlob(layer.Digest)
		if err != nil {
			tw.Close()
			f.Close()
			_ = os.Remove(tmpTar)
			return nil, err
		}
		lname := strings.TrimPrefix(layer.Digest, "sha256:") + "/layer.tar"
		if err := writeEntry(lname, ldata); err != nil {
			tw.Close()
			f.Close()
			_ = os.Remove(tmpTar)
			return nil, err
		}
		layerFiles = append(layerFiles, lname)
	}

	// docker save/load manifest.json
	repoTag := imageRef
	if idx := strings.Index(repoTag, "@"); idx > 0 {
		repoTag = repoTag[:idx] + ":pinned"
	}
	if immutableLocalTag {
		repoTag = "nexvia-local/image:sha256-" + strings.TrimPrefix(manSHA, "sha256:")
	}
	dockerMan := []map[string]any{
		{
			"Config":   cfgFile,
			"RepoTags": []string{repoTag},
			"Layers":   layerFiles,
		},
	}
	dmBytes, _ := json.Marshal(dockerMan)
	if err := writeEntry("manifest.json", dmBytes); err != nil {
		tw.Close()
		f.Close()
		_ = os.Remove(tmpTar)
		return nil, err
	}
	if err := tw.Close(); err != nil {
		f.Close()
		_ = os.Remove(tmpTar)
		return nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpTar)
		return nil, err
	}
	if err := os.Rename(tmpTar, destTarPath); err != nil {
		_ = os.Remove(tmpTar)
		return nil, err
	}

	return &PulledImageResult{
		ImageRef:     imageRef,
		LocalRef:     repoTag,
		PinnedRef:    fmt.Sprintf("%s/%s@%s", registry, repo, manSHA),
		ManifestSHA:  manSHA,
		ConfigDigest: man.Config.Digest,
		LayerCount:   len(layerFiles),
		TarPath:      destTarPath,
		OutboundMode: pol.Mode,
		ViaProxy:     viaProxy,
	}, nil
}

// LoadImageTarIntoDocker imports a verified OCI/Docker tarball into local dockerd via `docker load -i`.
func LoadImageTarIntoDocker(ctx context.Context, tarPath string) (string, error) {
	bin, err := exec.LookPath("docker")
	if err != nil {
		return "", fmt.Errorf("docker binary not found")
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "load", "-i", tarPath).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker load -i failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// MakeMinimalValidImageTar creates a tiny valid empty-layer tarball payload for OCI registry tests.
func MakeMinimalValidImageTar() []byte {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	data := []byte("nexvia-oci-test-layer\n")
	_ = tw.WriteHeader(&tar.Header{Name: "hello.txt", Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(data)
	_ = tw.Close()
	return buf.Bytes()
}

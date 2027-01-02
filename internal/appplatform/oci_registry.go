package appplatform

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// An anonymous registry session uses the same isolated HTTP transport for
// manifests, token exchange, redirects and blobs.
type registrySession struct {
	client   *http.Client
	registry string
	repo     string
	scheme   string
	token    string
}

var bearerParameter = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9_-]*)="([^"]*)"`)

func (s *registrySession) get(ctx context.Context, endpoint, accept string) (*http.Response, error) {
	do := func() (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		if s.token != "" {
			req.Header.Set("Authorization", "Bearer "+s.token)
		}
		return s.client.Do(req)
	}
	resp, err := do()
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}
	challenge := resp.Header.Get("WWW-Authenticate")
	resp.Body.Close()
	if err := s.authorize(ctx, challenge); err != nil {
		return nil, err
	}
	return do()
}

func (s *registrySession) authorize(ctx context.Context, challenge string) error {
	if !strings.HasPrefix(strings.ToLower(challenge), "bearer ") {
		return fmt.Errorf("registry requires unsupported authentication")
	}
	params := map[string]string{}
	for _, match := range bearerParameter.FindAllStringSubmatch(challenge, -1) {
		params[strings.ToLower(match[1])] = match[2]
	}
	realm, err := url.Parse(params["realm"])
	if err != nil || realm.Host == "" || realm.User != nil || realm.Fragment != "" || (realm.Scheme != "https" && !(s.scheme == "http" && realm.Scheme == "http")) {
		return fmt.Errorf("registry authentication realm is invalid")
	}
	q := realm.Query()
	if service := params["service"]; service != "" {
		q.Set("service", service)
	}
	q.Set("scope", "repository:"+s.repo+":pull")
	realm.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, realm.String(), nil)
	if err != nil {
		return err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("registry token endpoint returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return err
	}
	if result.Token == "" {
		result.Token = result.AccessToken
	}
	if result.Token == "" || strings.ContainsAny(result.Token, "\r\n") {
		return fmt.Errorf("registry token response is invalid")
	}
	s.token = result.Token
	return nil
}

const registryManifestAccept = "application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json"

func (s *registrySession) manifest(ctx context.Context, reference string) ([]byte, string, error) {
	endpoint := fmt.Sprintf("%s://%s/v2/%s/manifests/%s", s.scheme, s.registry, s.repo, reference)
	resp, err := s.get(ctx, endpoint, registryManifestAccept)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("manifest HTTP %d for %s/%s", resp.StatusCode, s.repo, reference)
	}
	const maxManifest = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxManifest+1))
	if err != nil {
		return nil, "", err
	}
	if len(raw) > maxManifest {
		return nil, "", fmt.Errorf("registry manifest exceeds size limit")
	}
	digest := "sha256:" + sha256Hex(raw)
	if strings.HasPrefix(reference, "sha256:") && reference != digest {
		return nil, "", verr("ERR_DIGEST_MISMATCH", "image.manifest", fmt.Sprintf("manifest digest mismatch: got %s, want %s", digest, reference))
	}
	if claimed := resp.Header.Get("Docker-Content-Digest"); claimed != "" && claimed != digest {
		return nil, "", verr("ERR_DIGEST_MISMATCH", "image.manifest", "registry manifest digest header mismatch")
	}
	return raw, digest, nil
}

func (s *registrySession) resolveImageManifest(ctx context.Context, reference string) ([]byte, string, error) {
	raw, digest, err := s.manifest(ctx, reference)
	if err != nil {
		return nil, "", err
	}
	var index struct {
		Manifests []struct {
			Digest   string `json:"digest"`
			Size     int    `json:"size"`
			Platform struct {
				OS           string `json:"os"`
				Architecture string `json:"architecture"`
			} `json:"platform"`
		} `json:"manifests"`
	}
	if err := json.Unmarshal(raw, &index); err != nil {
		return nil, "", err
	}
	if len(index.Manifests) == 0 {
		return raw, digest, nil
	}
	for _, candidate := range index.Manifests {
		if candidate.Platform.OS == "linux" && candidate.Platform.Architecture == "amd64" && strings.HasPrefix(candidate.Digest, "sha256:") {
			child, childDigest, err := s.manifest(ctx, candidate.Digest)
			if err != nil {
				return nil, "", err
			}
			if candidate.Size > 0 && candidate.Size != len(child) {
				return nil, "", verr("ERR_DIGEST_MISMATCH", "image.manifest", "child manifest size mismatch")
			}
			return child, childDigest, nil
		}
	}
	return nil, "", fmt.Errorf("registry image index has no linux/amd64 manifest")
}

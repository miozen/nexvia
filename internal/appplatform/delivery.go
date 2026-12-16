package appplatform

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

// OnlineRepoIndex represents a signed NexVia app repository catalog.
type OnlineRepoIndex struct {
	SchemaVersion  string        `json:"schema_version"`
	RepoName       string        `json:"repo_name"`
	UpdatedAtUTC   string        `json:"updated_at_utc"`
	PublisherKeyID string        `json:"publisher_key_id"`
	Apps           []AppManifest `json:"apps"`
}

// FetchOnlineRepoIndex downloads an online repository index and its .minisig signature using
// the configured outbound policy (direct_wan or strict_proxy fail-closed), verifies the signature
// against an active non-revoked key in TrustStore, and returns the parsed catalog.
func FetchOnlineRepoIndex(ctx context.Context, indexURL, sigURL string, pol OutboundPullPolicy, ts *TrustStore) (*OnlineRepoIndex, error) {
	if strings.TrimSpace(indexURL) == "" || strings.TrimSpace(sigURL) == "" {
		return nil, verr("ERR_REPO_URL_REQUIRED", "repo", "online repository requires both index_url and sig_url")
	}
	client, _, err := BuildIsolatedHTTPClient(pol, 30*time.Second)
	if err != nil {
		return nil, err
	}
	fetch := func(u string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, u)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	}

	idxBytes, err := fetch(indexURL)
	if err != nil {
		return nil, fmt.Errorf("fetch repo index: %w", err)
	}
	sigBytes, err := fetch(sigURL)
	if err != nil {
		return nil, verr("ERR_OFFICIAL_SIGNATURE_REQUIRED", "repo.signature", fmt.Sprintf("fetch repo signature failed: %v", err))
	}

	var idx OnlineRepoIndex
	if err := json.Unmarshal(idxBytes, &idx); err != nil {
		return nil, verr("ERR_REPO_INDEX_CORRUPT", "repo.index", err.Error())
	}
	if strings.TrimSpace(idx.PublisherKeyID) == "" {
		return nil, verr("ERR_OFFICIAL_SIGNATURE_REQUIRED", "repo.publisher_key_id", "repo index missing publisher_key_id")
	}

	// Locate active trusted publisher key
	var activeKey *PublisherKey
	for _, k := range ts.ListKeys() {
		if k.KeyID == idx.PublisherKeyID {
			if k.Revoked {
				return nil, verr("ERR_KEY_REVOKED", "repo.publisher_key_id", fmt.Sprintf("publisher key %q has been revoked", k.KeyID))
			}
			cp := k
			activeKey = &cp
			break
		}
	}
	if activeKey == nil {
		return nil, verr("ERR_UNTRUSTED_OFFICIAL_KEY", "repo.publisher_key_id", fmt.Sprintf("unknown publisher key %q", idx.PublisherKeyID))
	}
	if err := VerifyMinisign(idxBytes, string(sigBytes), activeKey.PublicKey); err != nil {
		return nil, verr("ERR_SIGNATURE_INVALID", "repo.signature", err.Error())
	}
	return &idx, nil
}

// OfflineBundleInspectionResult holds the full integrity, closure, and trust verdict for an offline bundle.
type OfflineBundleInspectionResult struct {
	Manifest          AppManifest   `json:"manifest"`
	IntegrityValid    bool          `json:"integrity_valid"`
	SignaturePresent  bool          `json:"signature_present"`
	SignatureValid    bool          `json:"signature_valid"`
	ComposeImagesOK   bool          `json:"compose_images_ok"`
	Trust             TrustDecision `json:"trust"`
}

// InspectOfflineBundle safely extracts a `.nexvia-app.tar.gz` offline bundle (rejecting traversal/symlinks),
// validates app-manifest.json, verifies SHA256 of EVERY declared artifact file, enforces Compose offline
// image tarball closure (single YAML is NEVER accepted), verifies optional minisign signature, and
// returns the 6-category TrustDecision (supporting unsigned offline risk-confirmed autonomous install).
func InspectOfflineBundle(bundleTarGz []byte, ts *TrustStore, eval TrustEvalInput) (*OfflineBundleInspectionResult, error) {
	files, err := safeReadTarGzInMemory(bundleTarGz)
	if err != nil {
		return nil, verr("ERR_BUNDLE_CORRUPT", "bundle", err.Error())
	}
	manBytes, ok := files["app-manifest.json"]
	if !ok {
		return nil, verr("ERR_MANIFEST_MISSING", "app-manifest.json", "offline bundle missing app-manifest.json")
	}
	var m AppManifest
	if err := json.Unmarshal(manBytes, &m); err != nil {
		return nil, verr("ERR_MANIFEST_INVALID", "app-manifest.json", err.Error())
	}
	if err := ValidateManifest(&m); err != nil {
		return nil, err
	}

	res := &OfflineBundleInspectionResult{
		Manifest:        m,
		IntegrityValid:  true,
		ComposeImagesOK: true,
	}

	// 1. Verify SHA256 of every declared artifact file in the bundle
	for _, af := range m.Artifacts.Files {
		raw, exists := files[af.Path]
		if !exists {
			res.IntegrityValid = false
			break
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != strings.ToLower(af.SHA256) {
			res.IntegrityValid = false
			break
		}
	}

	// 2. Compose offline image closure redline (D91): must contain image tarballs, not just YAML
	if m.DeployType == "docker_compose" {
		if m.Compose == nil || len(m.Compose.Images) == 0 {
			res.ComposeImagesOK = false
			res.IntegrityValid = false
		} else {
			hasImageTar := false
			for name := range files {
				if strings.HasPrefix(name, "images/") && strings.HasSuffix(name, ".tar") {
					hasImageTar = true
					break
				}
			}
			if !hasImageTar {
				res.ComposeImagesOK = false
				return res, verr("ERR_OFFLINE_IMAGE_MISSING", "images/", "offline Compose bundle missing images/*.tar (single YAML is not a complete offline package)")
			}
		}
	}

	// 3. Optional minisign cryptographic verification
	if m.Artifacts.Signature.Scheme == "minisign" {
		sigFile := m.Artifacts.Signature.File
		if sigFile == "" {
			sigFile = "app-manifest.json.minisig"
		}
		sigBytes, hasSig := files[sigFile]
		res.SignaturePresent = hasSig
		if hasSig {
			for _, k := range ts.ListKeys() {
				if k.KeyID == m.Artifacts.Signature.KeyID && !k.Revoked {
					if err := VerifyMinisign(manBytes, string(sigBytes), k.PublicKey); err == nil {
						res.SignatureValid = true
					}
					break
				}
			}
		}
	}

	eval.IntegrityValid = res.IntegrityValid
	eval.SignatureCryptValid = res.SignatureValid
	res.Trust = ts.EvaluateTrust(&m, eval)
	return res, nil
}

func safeReadTarGzInMemory(tgz []byte) (map[string][]byte, error) {
	gzr, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return nil, fmt.Errorf("invalid gzip: %w", err)
	}
	defer gzr.Close()
	tr := tar.NewReader(gzr)
	out := map[string][]byte{}
	count := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("corrupt tar: %w", err)
		}
		count++
		if count > 512 {
			return nil, fmt.Errorf("bundle exceeds max entry count")
		}
		if hdr.Typeflag == tar.TypeDir {
			continue
		}
		if hdr.Typeflag != tar.TypeReg {
			return nil, fmt.Errorf("forbidden non-regular tar entry %q (type=%v)", hdr.Name, hdr.Typeflag)
		}
		clean := filepath.ToSlash(filepath.Clean(hdr.Name))
		if strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
			return nil, fmt.Errorf("path traversal rejected: %q", hdr.Name)
		}
		data, err := io.ReadAll(io.LimitReader(tr, 64*1024*1024))
		if err != nil {
			return nil, err
		}
		out[clean] = data
	}
	return out, nil
}

// UpgradeRequest describes an atomic app upgrade or authorized rollback operation.
type UpgradeRequest struct {
	Current                     AppManifest
	Target                      AppManifest
	AllowAuthorizedRollback     bool
	ConfirmIrreversibleMigrate  bool
	BackupPassphrase            string
	ConfigDir                   string
	DataDir                     string
}

// UpgradeOutcome reports upgrade or automatic rollback results honestly.
type UpgradeOutcome struct {
	AppID           string `json:"app_id"`
	FromVersion     string `json:"from_version"`
	ToVersion       string `json:"to_version"`
	Succeeded       bool   `json:"succeeded"`
	RolledBack      bool   `json:"rolled_back"`
	PreBackupSHA256 string `json:"pre_backup_sha256,omitempty"`
	Error           string `json:"error,omitempty"`
}

// ExecuteAtomicUpgrade enforces anti-downgrade, irreversible-migration pre-backup gating,
// apply + real health verification, and automatic rollback on failure (when migration is reversible).
func ExecuteAtomicUpgrade(
	pm *PlatformManager,
	req UpgradeRequest,
	applyFn func(AppManifest) error,
	healthFn func(AppManifest) error,
) (*UpgradeOutcome, error) {
	if err := ValidateManifest(&req.Target); err != nil {
		return nil, err
	}
	if req.Current.AppID != req.Target.AppID {
		return nil, verr("ERR_APP_ID_CONFLICT", "app_id", "upgrade target app_id mismatch")
	}
	// Anti-downgrade unless explicitly authorized rollback
	if req.Current.VersionScheme == req.Target.VersionScheme {
		cmp, err := CompareVersions(req.Target.VersionScheme, req.Target.Version, req.Current.Version)
		if err != nil {
			return nil, err
		}
		if cmp < 0 && !req.AllowAuthorizedRollback {
			return nil, verr("ERR_VERSION_DOWNGRADE", "version", fmt.Sprintf("refusing downgrade %s -> %s without explicit rollback authorization", req.Current.Version, req.Target.Version))
		}
	}

	irreversible := req.Target.Upgrade != nil && req.Target.Upgrade.IrreversibleDataMigration
	out := &UpgradeOutcome{
		AppID:       req.Target.AppID,
		FromVersion: req.Current.Version,
		ToVersion:   req.Target.Version,
	}

	// Irreversible migration pre-backup mandatory gate (R07)
	if irreversible {
		if !req.ConfirmIrreversibleMigrate || len(req.BackupPassphrase) < 8 {
			return nil, verr("ERR_MIGRATION_BACKUP_REQUIRED", "upgrade", "irreversible data migration requires explicit admin confirmation and pre-migration age backup passphrase (>=8 chars)")
		}
		_, sha, err := CreateAppBackup(req.Current.AppID, req.Current.Version, req.ConfigDir, req.DataDir, req.BackupPassphrase)
		if err != nil {
			return nil, fmt.Errorf("pre-migration backup failed: %w", err)
		}
		out.PreBackupSHA256 = sha
	}

	task, err := pm.BeginTask(req.Target.AppID, "upgrade")
	if err != nil {
		return nil, err
	}

	applyErr := applyFn(req.Target)
	var healthErr error
	if applyErr == nil && healthFn != nil {
		healthErr = healthFn(req.Target)
	}
	if applyErr == nil && healthErr == nil {
		out.Succeeded = true
		pm.FinishTask(task.TaskID, req.Target.AppID, nil)
		return out, nil
	}

	failErr := applyErr
	if failErr == nil {
		failErr = healthErr
	}
	out.Error = failErr.Error()

	// Attempt automatic rollback ONLY if migration is reversible
	if !irreversible {
		if rbErr := applyFn(req.Current); rbErr == nil {
			out.RolledBack = true
		} else {
			out.Error = fmt.Sprintf("upgrade failed (%v) AND rollback failed (%v)", failErr, rbErr)
		}
	}
	pm.FinishTask(task.TaskID, req.Target.AppID, failErr)
	return out, failErr
}

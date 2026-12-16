package appplatform

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func buildTestTarGz(files map[string][]byte) []byte {
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	for name, data := range files {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg})
		_, _ = tw.Write(data)
	}
	_ = tw.Close()
	_ = gzw.Close()
	return buf.Bytes()
}

func TestMinisignCryptoAndOnlineRepoSync(t *testing.T) {
	pub, keyID, priv, err := GenerateMinisignKeypair()
	if err != nil {
		t.Fatalf("GenerateMinisignKeypair failed: %v", err)
	}
	payload := []byte(`{"schema_version":"1.0","repo_name":"nexvia-official","publisher_key_id":"` + keyID + `","apps":[]}`)
	sig, err := SignMinisign(payload, keyID, priv, "nexvia-repo-index-2026")
	if err != nil {
		t.Fatalf("SignMinisign failed: %v", err)
	}
	if err := VerifyMinisign(payload, sig, pub); err != nil {
		t.Fatalf("VerifyMinisign valid failed: %v", err)
	}
	// Tampered payload MUST fail cryptographic verification
	if err := VerifyMinisign(append(payload, ' '), sig, pub); err == nil {
		t.Fatalf("expected VerifyMinisign to fail on tampered payload")
	}

	// Online repo HTTP server
	ts := NewTrustStore(t.TempDir())
	_ = ts.ImportKey(PublisherKey{
		KeyID:       keyID,
		PublisherID: OfficialPublisherID,
		Name:        "NexVia Official",
		Scheme:      "minisign",
		PublicKey:   pub,
		Official:    true,
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.json":
			_, _ = w.Write(payload)
		case "/index.json.minisig":
			_, _ = w.Write([]byte(sig))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// 1. Valid signed online repo sync over direct_wan
	idx, err := FetchOnlineRepoIndex(context.Background(), srv.URL+"/index.json", srv.URL+"/index.json.minisig", OutboundPullPolicy{Mode: "direct_wan"}, ts)
	if err != nil || idx.RepoName != "nexvia-official" {
		t.Fatalf("FetchOnlineRepoIndex valid failed: idx=%+v err=%v", idx, err)
	}

	// 2. strict_proxy unavailable -> fail closed
	_, err = FetchOnlineRepoIndex(context.Background(), srv.URL+"/index.json", srv.URL+"/index.json.minisig", OutboundPullPolicy{
		Mode:             "strict_proxy",
		ProxyHealthCheck: func() error { return errors.New("nexproxy down") },
	}, ts)
	if err == nil || !strings.Contains(err.Error(), "ERR_STRICT_PROXY_UNAVAILABLE") {
		t.Fatalf("expected ERR_STRICT_PROXY_UNAVAILABLE, got %v", err)
	}

	// 3. Revoked publisher key -> hard reject
	_ = ts.RevokeKey(keyID)
	_, err = FetchOnlineRepoIndex(context.Background(), srv.URL+"/index.json", srv.URL+"/index.json.minisig", OutboundPullPolicy{Mode: "direct_wan"}, ts)
	if err == nil || !strings.Contains(err.Error(), "ERR_KEY_REVOKED") {
		t.Fatalf("expected ERR_KEY_REVOKED after revocation, got %v", err)
	}
}

func TestOfflineComposeBundleClosureAndUnsignedAutonomy(t *testing.T) {
	ts := NewTrustStore(t.TempDir())
	composeBytes := []byte("services:\n  demo:\n    image: demo@sha256:1111111111111111111111111111111111111111111111111111111111111111\n")
	imgTarBytes := MakeMinimalValidImageTar()
	cSum := sha256.Sum256(composeBytes)
	iSum := sha256.Sum256(imgTarBytes)

	m := AppManifest{
		SchemaVersion:   "1.0",
		ContractVersion: "1.0.0",
		AppID:           "sample-compose",
		DisplayName:     "离线容器示例",
		Summary:         "验证离线 Compose 包镜像闭环与未签名自主安装",
		Version:         "1.0.0",
		VersionScheme:   "semver",
		Publisher:       PublisherSpec{ID: "self-dev", Name: "Self Dev", License: "MIT"},
		NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{"amd64"}},
		DeployType:      "docker_compose",
		Compose: &ComposeSpec{
			ProjectName:  "nexvia-app-sample-compose",
			TemplateFile: "docker-compose.yml",
			Images:       []ComposeImageRef{{Ref: "demo:1.0", Digest: "sha256:" + hex.EncodeToString(iSum[:])}},
		},
		Artifacts: ArtifactsSpec{
			SourceType: "manual_offline",
			Files: []ArtifactFile{
				{Path: "docker-compose.yml", SizeBytes: int64(len(composeBytes)), SHA256: hex.EncodeToString(cSum[:])},
				{Path: "images/demo.tar", SizeBytes: int64(len(imgTarBytes)), SHA256: hex.EncodeToString(iSum[:])},
			},
			Signature: SignatureSpec{Scheme: "none"},
		},
		Runtime: RuntimeSpec{
			HealthCheck:      HealthCheckSpec{Type: "compose", Target: "nexvia-app-sample-compose"},
			OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "direct_wan"},
		},
		Network:      NetworkSpec{DefaultWANExpose: false},
		UIEntry:      UIEntrySpec{Mode: "background_service", MenuSlot: "none"},
		Capabilities: []string{CapOutboundPolicy, CapHealthReport},
		Data:         DataSpec{ConfigDir: "/etc/nexvia/apps/sample-compose", DataDir: "/var/lib/nexvia/apps/sample-compose", UninstallKeepDataDefault: true},
	}
	manBytes, _ := json.Marshal(m)

	// 1. Complete offline Compose bundle -> UNSIGNED_OFFLINE allowed after admin risk confirm
	goodBundle := buildTestTarGz(map[string][]byte{
		"app-manifest.json":  manBytes,
		"docker-compose.yml": composeBytes,
		"images/demo.tar":    imgTarBytes,
	})
	res, err := InspectOfflineBundle(goodBundle, ts, TrustEvalInput{AdminRiskConfirmed: true})
	if err != nil || !res.IntegrityValid || !res.ComposeImagesOK || !res.Trust.Allowed || res.Trust.Category != TrustUnsignedOffline {
		t.Fatalf("expected complete unsigned offline Compose bundle allowed, got %+v, %v", res, err)
	}

	// 2. Single YAML without images/*.tar -> hard reject ERR_OFFLINE_IMAGE_MISSING
	badNoImg := buildTestTarGz(map[string][]byte{
		"app-manifest.json":  manBytes,
		"docker-compose.yml": composeBytes,
	})
	_, err = InspectOfflineBundle(badNoImg, ts, TrustEvalInput{AdminRiskConfirmed: true})
	if err == nil || !strings.Contains(err.Error(), "ERR_OFFLINE_IMAGE_MISSING") {
		t.Fatalf("expected ERR_OFFLINE_IMAGE_MISSING when images/*.tar missing, got %v", err)
	}

	// 3. Tampered image file -> hard reject INTEGRITY_OR_SIG_INVALID even with AdminRiskConfirmed=true
	badTamper := buildTestTarGz(map[string][]byte{
		"app-manifest.json":  manBytes,
		"docker-compose.yml": composeBytes,
		"images/demo.tar":    []byte("tampered-image"),
	})
	resTamper, err := InspectOfflineBundle(badTamper, ts, TrustEvalInput{AdminRiskConfirmed: true})
	if err != nil || resTamper.IntegrityValid || resTamper.Trust.Allowed || resTamper.Trust.Category != TrustIntegrityOrSigInvalid {
		t.Fatalf("expected hard reject on tampered offline bundle, got %+v, %v", resTamper, err)
	}
}

func TestAtomicUpgradeAutoRollbackAndIrreversibleMigrationGate(t *testing.T) {
	dir := t.TempDir()
	pm := NewPlatformManager(dir)
	cur := sampleSelfDevDebManifest()
	v11 := sampleSelfDevDebManifest()
	v11.Version = "1.1.0"

	// 1. Health check fails on 1.1.0 -> automatic rollback to 1.0.0
	var activeVer string
	out, err := ExecuteAtomicUpgrade(
		pm,
		UpgradeRequest{Current: cur, Target: v11},
		func(m AppManifest) error { activeVer = m.Version; return nil },
		func(m AppManifest) error { return errors.New("health probe 500") },
	)
	if err == nil || !out.RolledBack || activeVer != "1.0.0" {
		t.Fatalf("expected auto rollback to 1.0.0, got activeVer=%s out=%+v err=%v", activeVer, out, err)
	}

	// 2. Irreversible migration without pre-backup confirmation -> blocked
	v20 := sampleSelfDevDebManifest()
	v20.Version = "2.0.0"
	v20.Upgrade = &UpgradeSpec{IrreversibleDataMigration: true, BackupRequiredBeforeMigrate: true}
	_, err = ExecuteAtomicUpgrade(
		pm,
		UpgradeRequest{Current: cur, Target: v20, ConfirmIrreversibleMigrate: false},
		func(m AppManifest) error { return nil },
		func(m AppManifest) error { return nil },
	)
	if err == nil || !strings.Contains(err.Error(), "ERR_MIGRATION_BACKUP_REQUIRED") {
		t.Fatalf("expected ERR_MIGRATION_BACKUP_REQUIRED, got %v", err)
	}

	// 3. Irreversible migration WITH confirmation + passphrase creates age backup & succeeds
	out2, err := ExecuteAtomicUpgrade(
		pm,
		UpgradeRequest{
			Current:                    cur,
			Target:                     v20,
			ConfirmIrreversibleMigrate: true,
			BackupPassphrase:           "StrongPass#2026",
			ConfigDir:                  dir,
			DataDir:                    dir,
		},
		func(m AppManifest) error { return nil },
		func(m AppManifest) error { return nil },
	)
	if err != nil || !out2.Succeeded || len(out2.PreBackupSHA256) != 64 {
		t.Fatalf("expected irreversible upgrade with age backup to succeed, got %+v, %v", out2, err)
	}
}

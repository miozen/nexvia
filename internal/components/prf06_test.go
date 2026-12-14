package components

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestI01ManifestSHA256AndI05DualMountStorageGuard(t *testing.T) {
	// I05: Both / and /var must retain >= 1024 MiB AFTER subtracting peak write overhead
	if err := CheckStorageHeadroom(2048, 2048, 128); err != nil {
		t.Fatalf("expected sufficient headroom, got %v", err)
	}
	if err := CheckStorageHeadroom(1050, 2048, 64); err == nil {
		t.Fatalf("I05 violation: root headroom below 1024 MiB after peak should fail")
	}
	if err := CheckStorageHeadroom(4096, 1050, 64); err == nil {
		t.Fatalf("I05 violation: /var headroom below 1024 MiB after peak should fail")
	}

	// I01: Verified local deb resolution via repo-manifest.json
	repo := t.TempDir()
	pool := filepath.Join(repo, "pool")
	if err := os.MkdirAll(pool, 0o755); err != nil {
		t.Fatal(err)
	}
	debBytes := []byte("fake-deb-content-v1")
	debPath := filepath.Join(pool, "nexvia-omnia_0.5.0-r5_amd64.deb")
	if err := os.WriteFile(debPath, debBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(debBytes)
	goodSHA := hex.EncodeToString(sum[:])

	man, _ := json.Marshal(map[string]any{
		"schema_version": 2,
		"artifacts": []map[string]any{
			{"package": "nexvia-omnia", "filename": "pool/nexvia-omnia_0.5.0-r5_amd64.deb", "sha256": goodSHA},
		},
	})
	if err := os.WriteFile(filepath.Join(repo, "repo-manifest.json"), man, 0o644); err != nil {
		t.Fatal(err)
	}

	gotPath, gotSHA, err := ResolveVerifiedLocalDeb(repo, "nexvia-omnia")
	if err != nil || gotSHA != goodSHA || gotPath != debPath {
		t.Fatalf("expected verified deb match, got path=%s sha=%s err=%v", gotPath, gotSHA, err)
	}

	// Tampering the .deb MUST trigger I01 sha256_mismatch
	if err := os.WriteFile(debPath, []byte("tampered-deb-content"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ResolveVerifiedLocalDeb(repo, "nexvia-omnia"); err == nil || !strings.Contains(err.Error(), "sha256_mismatch") {
		t.Fatalf("I01 violation: tampered deb was not rejected, got %v", err)
	}
}

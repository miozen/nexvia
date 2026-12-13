package upgrade

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUpgradeArtifactGuardsZeroDropUIAndRollback(t *testing.T) {
	dir := t.TempDir()
	payload := filepath.Join(dir, "nexvia-0.4.0.deb")
	data := []byte("nexvia-deb-payload-sample")
	if err := os.WriteFile(payload, data, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	goodSHA := hex.EncodeToString(sum[:])

	// 1. T05-09: wrong arch rejected
	if err := ValidateArtifact(ArtifactSpec{
		Component: "control", Version: "0.4.0", Arch: "arm64", SHA256: goodSHA,
		SizeBytes: int64(len(data)), PayloadPath: payload, SignatureOK: true,
	}, 2*1024*1024*1024); err == nil {
		t.Fatal("expected arm64 artifact to be rejected")
	}

	// 2. T05-09: digest mismatch rejected
	if err := ValidateArtifact(ArtifactSpec{
		Component: "control", Version: "0.4.0", Arch: "amd64", SHA256: "deadbeef",
		SizeBytes: int64(len(data)), PayloadPath: payload, SignatureOK: true,
	}, 2*1024*1024*1024); err == nil {
		t.Fatal("expected sha256 mismatch to be rejected")
	}

	// 3. T05-09: J4125 16GB disk margin guard
	if err := ValidateArtifact(ArtifactSpec{
		Component: "control", Version: "0.4.0", Arch: "amd64", SHA256: goodSHA,
		SizeBytes: 100 * 1024 * 1024, PayloadPath: payload, SignatureOK: true,
	}, 400*1024*1024); err == nil {
		t.Fatal("expected insufficient disk margin to be rejected")
	}

	// 4. SYS-05: untrusted APT source & auto-reboot rejected, kernel preservation enforced
	if err := ValidateArtifact(ArtifactSpec{
		Component: "debian-apt", Version: "13.8", Arch: "amd64", SignatureOK: true, TrustedRepo: false,
	}, 2*1024*1024*1024); err == nil {
		t.Fatal("expected untrusted APT source to be rejected")
	}
	if err := CheckKernelPreservation([]string{"6.12.115", "6.12.117"}, "6.12.117", []string{"6.12.117"}); err == nil {
		t.Fatal("expected running kernel removal to be rejected")
	}
	if err := CheckKernelPreservation([]string{"6.12.115", "6.12.117"}, "6.12.117", []string{"6.12.115"}); err == nil {
		t.Fatal("expected dropping below 2 preserved kernels to be rejected")
	}

	// 5. SYS-06: zero-drop UI symlink swap
	uiV1 := filepath.Join(dir, "ui-v1")
	uiV2 := filepath.Join(dir, "ui-v2")
	_ = os.MkdirAll(uiV1, 0o755)
	_ = os.MkdirAll(uiV2, 0o755)
	curr := filepath.Join(dir, "current-ui")
	if err := SwapUISymlink(curr, uiV1); err != nil {
		t.Fatal(err)
	}
	if err := SwapUISymlink(curr, uiV2); err != nil {
		t.Fatal(err)
	}
	target, err := os.Readlink(curr)
	if err != nil || target != uiV2 {
		t.Fatalf("expected symlink -> %s, got %s (%v)", uiV2, target, err)
	}

	// 6. SYS-06 + T05-09: control upgrade rollback on health failure & UNKNOWN interrupted detection
	mgr := Manager{StateDir: filepath.Join(dir, "state")}
	rolled := false
	res, err := mgr.ApplyControlUpgrade("0.3.0", "0.4.0",
		func() error { return nil },
		func() error { return errors.New("nexvia-ctl health timeout") },
		func() error { rolled = true; return nil },
	)
	if err == nil || !res.RolledBack || !rolled || res.State != StateRolledBack {
		t.Fatalf("expected rollback on health failure, got %+v err=%v", res, err)
	}

	// Simulate mid-flight crash -> UNKNOWN state
	_ = os.WriteFile(mgr.stateFile(), []byte(StateInProgress), 0o600)
	if mgr.DetectInterrupted() != StateUnknown {
		t.Fatalf("expected UNKNOWN state after crash, got %s", mgr.DetectInterrupted())
	}
}

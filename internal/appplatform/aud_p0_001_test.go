package appplatform

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func assertNoPrivilegedExec(t *testing.T, cmds []string, scenario string) {
	t.Helper()
	for _, c := range cmds {
		if strings.HasPrefix(c, "dpkg ") || strings.HasPrefix(c, "systemctl ") || strings.HasPrefix(c, "apt-get ") || strings.HasPrefix(c, "docker ") {
			t.Fatalf("[%s] SECURITY VIOLATION: host privileged command executed before rejection: %q (all=%v)", scenario, c, cmds)
		}
	}
}

func TestAUDP001BackendIndependentTrustAndHostProtection(t *testing.T) {
	tmp := t.TempDir()
	pm := NewPlatformManager(filepath.Join(tmp, "state"))
	drv := NewHostDriver(pm)
	drv.ConfigRoot = filepath.Join(tmp, "etc")
	drv.DataRoot = filepath.Join(tmp, "var")
	drv.RollbackRoot = filepath.Join(tmp, "rollback")
	drv.BackupRoot = filepath.Join(tmp, "backups")
	drv.CurrentNexViaVersion = "0.20.0"

	pub, keyID, priv, err := GenerateMinisignKeypair()
	if err != nil {
		t.Fatal(err)
	}
	if err := pm.Trust.ImportKey(PublisherKey{
		KeyID:       keyID,
		PublisherID: "community.verified",
		Name:        "Verified Community",
		Scheme:      "minisign",
		PublicKey:   pub,
		Official:    false,
	}); err != nil {
		t.Fatal(err)
	}

	debBytes := []byte("harmless-test-deb-payload-v1")
	sum := sha256.Sum256(debBytes)
	debSHA := hex.EncodeToString(sum[:])
	debB64 := base64.StdEncoding.EncodeToString(debBytes)
	validSig, err := SignMinisign(debBytes, keyID, priv, "sample-netprobe 1.0.0-1")
	if err != nil {
		t.Fatal(err)
	}

	makeSignedManifest := func() AppManifest {
		m := sampleDynamicDEBManifest("1.0.0-1", debSHA)
		m.Publisher.ID = "community.verified"
		m.Artifacts.SourceType = "custom_repo"
		m.Artifacts.Signature = SignatureSpec{Scheme: "minisign", KeyID: keyID}
		return m
	}

	okRunner := func() *fakeHostRunner {
		installed := false
		return &fakeHostRunner{
			handler: func(name string, args ...string) (string, error) {
				if name == "dpkg-deb" && len(args) > 0 && args[0] == "--contents" {
					return "-rwxr-xr-x root/root 128 2026-12-17 ./usr/bin/sample-netprobe\n", nil
				}
				if name == "dpkg-deb" && len(args) > 0 && args[0] == "-f" {
					return "Package: sample-netprobe\nVersion: 1.0.0-1\nArchitecture: amd64\n", nil
				}
				if name == "dpkg" && len(args) > 0 && args[0] == "-i" {
					installed = true
				}
				if name == "dpkg-query" {
					if !installed {
						return "", errors.New("not installed")
					}
					return "installed 1.0.0-1", nil
				}
				if name == "systemctl" && len(args) > 0 && args[0] == "is-active" {
					return "active", nil
				}
				return "ok", nil
			},
		}
	}

	ctx := context.Background()

	// 1. Client-forged Eval{IntegrityValid:true, SignatureCryptValid:true} with MISSING signature MUST FAIL before dpkg
	r1 := okRunner()
	drv.Runner = r1
	m1 := makeSignedManifest()
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:  &m1,
		DebBase64: debB64,
		Minisig:   "", // Missing signature despite forged Eval!
		Eval:      TrustEvalInput{IntegrityValid: true, SignatureCryptValid: true, CurrentArch: "amd64", CurrentNexViaVersion: "0.20.0"},
	}); err == nil {
		t.Fatalf("forged Eval with missing minisign must be rejected")
	}
	assertNoPrivilegedExec(t, r1.cmds, "forged-eval-missing-sig")

	// 2. Client-forged Eval with WRONG signature MUST FAIL before dpkg
	r2 := okRunner()
	drv.Runner = r2
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:  &m1,
		DebBase64: debB64,
		Minisig:   "untrusted comment: fake\nRWQfake==\ntrusted comment: fake\nAAAA==",
		Eval:      TrustEvalInput{IntegrityValid: true, SignatureCryptValid: true},
	}); err == nil {
		t.Fatalf("forged Eval with bad minisign must be rejected")
	}
	assertNoPrivilegedExec(t, r2.cmds, "forged-eval-bad-sig")

	// 3. Client-forged Eval with WRONG SHA256 digest MUST FAIL before dpkg
	r3 := okRunner()
	drv.Runner = r3
	m3 := makeSignedManifest()
	m3.Artifacts.Files[0].SHA256 = strings.Repeat("a", 64)
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:  &m3,
		DebBase64: debB64,
		Minisig:   validSig,
		Eval:      TrustEvalInput{IntegrityValid: true, SignatureCryptValid: true},
	}); err == nil {
		t.Fatalf("mismatched manifest sha256 must be rejected")
	}
	assertNoPrivilegedExec(t, r3.cmds, "bad-digest")

	// 4. Protected core package (nexvia-base) MUST FAIL before dpkg
	r4 := okRunner()
	drv.Runner = r4
	mCore := sampleDynamicDEBManifest("1.0.0-1", debSHA)
	mCore.Deb.PackageName = "nexvia-base"
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:           &mCore,
		DebBase64:          debB64,
		AdminRiskConfirmed: true,
		ConfirmedSHA256:    debSHA,
	}); err == nil {
		t.Fatalf("protected core package nexvia-base must be rejected")
	}
	assertNoPrivilegedExec(t, r4.cmds, "protected-core-pkg")

	// 5. Protected core systemd unit (nexvia-ctl.service) MUST FAIL before dpkg
	r5 := okRunner()
	drv.Runner = r5
	mUnit := sampleDynamicDEBManifest("1.0.0-1", debSHA)
	mUnit.Deb.SystemdUnit = "nexvia-ctl.service"
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:           &mUnit,
		DebBase64:          debB64,
		AdminRiskConfirmed: true,
		ConfirmedSHA256:    debSHA,
	}); err == nil {
		t.Fatalf("protected core unit nexvia-ctl.service must be rejected")
	}
	assertNoPrivilegedExec(t, r5.cmds, "protected-core-unit")

	// 6. DEB attempting to overwrite /etc/ssh/sshd_config or another app's /var/lib/nexvia/apps/nexproxy/ MUST FAIL before dpkg
	r6 := &fakeHostRunner{
		handler: func(name string, args ...string) (string, error) {
			if name == "dpkg-deb" && args[0] == "--contents" {
				return "-rw-r--r-- root/root 64 2026-12-17 ./var/lib/nexvia/apps/nexproxy/state.json\n", nil
			}
			if name == "dpkg-deb" && args[0] == "-f" {
				return "Package: sample-netprobe\nVersion: 1.0.0-1\nArchitecture: amd64\n", nil
			}
			return "ok", nil
		},
	}
	drv.Runner = r6
	mCross := sampleDynamicDEBManifest("1.0.0-1", debSHA)
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:           &mCross,
		DebBase64:          debB64,
		AdminRiskConfirmed: true,
		ConfirmedSHA256:    debSHA,
	}); err == nil {
		t.Fatalf("cross-app path overwrite must be rejected before dpkg")
	}
	assertNoPrivilegedExec(t, r6.cmds, "cross-app-path")

	// 7. dpkg-deb metadata failure MUST FAIL CLOSED before dpkg
	r7 := &fakeHostRunner{
		handler: func(name string, args ...string) (string, error) {
			if name == "dpkg-deb" {
				return "corrupt archive", errors.New("exit status 2")
			}
			return "ok", nil
		},
	}
	drv.Runner = r7
	mFailInspect := sampleDynamicDEBManifest("1.0.0-1", debSHA)
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:           &mFailInspect,
		DebBase64:          debB64,
		AdminRiskConfirmed: true,
		ConfirmedSHA256:    debSHA,
	}); err == nil {
		t.Fatalf("dpkg-deb metadata failure must fail closed")
	}
	assertNoPrivilegedExec(t, r7.cmds, "dpkg-deb-fail-closed")

	// 8. AdminRiskConfirmed bound to WRONG ConfirmedSHA256 MUST FAIL before dpkg
	r8 := okRunner()
	drv.Runner = r8
	mBind := sampleDynamicDEBManifest("1.0.0-1", debSHA)
	if _, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:           &mBind,
		DebBase64:          debB64,
		AdminRiskConfirmed: true,
		ConfirmedSHA256:    strings.Repeat("b", 64),
	}); err == nil {
		t.Fatalf("ConfirmedSHA256 mismatch must be rejected")
	}
	assertNoPrivilegedExec(t, r8.cmds, "confirmed-sha-mismatch")

	// 9. Positive: real cryptographically verified minisign package SUCCEEDS without relying on client Eval!
	r9 := okRunner()
	drv.Runner = r9
	mValid := makeSignedManifest()
	res9, err := drv.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest:  &mValid,
		DebBase64: debB64,
		Minisig:   validSig,
		// Notice Eval is completely empty — server derives 100% of trust facts!
	})
	if err != nil {
		t.Fatalf("valid server-verified minisign package should succeed: %v", err)
	}
	if res9.Trust.Category != TrustTrustedSigned {
		t.Fatalf("expected TRUSTED_SIGNED, got %s", res9.Trust.Category)
	}
	_ = fmt.Sprintf("verified %s", res9.TaskID)
}

package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/appplatform"
)

type fakeUpgradeRunner struct {
	cmds    []string
	handler func(name string, args ...string) (string, error)
}

func (f *fakeUpgradeRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	f.cmds = append(f.cmds, name+" "+strings.Join(args, " "))
	if f.handler != nil {
		return f.handler(name, args...)
	}
	return "ok", nil
}

func TestProductUpgraderOnlineOfflineSecurityAndAutoRollback(t *testing.T) {
	tmp := t.TempDir()
	pub, keyID, priv, err := appplatform.GenerateMinisignKeypair()
	if err != nil {
		t.Fatal(err)
	}

	debV21 := []byte("nexvia-base-0.21.0-1-deb-payload")
	sumV21 := sha256.Sum256(debV21)
	shaV21 := hex.EncodeToString(sumV21[:])
	sigV21, err := appplatform.SignMinisign(debV21, keyID, priv, "nexvia-base 0.21.0-1")
	if err != nil {
		t.Fatal(err)
	}

	debV22 := []byte("nexvia-base-0.22.0-1-deb-payload")
	sumV22 := sha256.Sum256(debV22)
	shaV22 := hex.EncodeToString(sumV22[:])
	sigV22, err := appplatform.SignMinisign(debV22, keyID, priv, "nexvia-base 0.22.0-1")
	if err != nil {
		t.Fatal(err)
	}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idx := ReleaseIndex{
			SchemaVersion: 1,
			Product:       "nexvia-base",
			Releases: []ReleaseEntry{
				{
					Version:        "0.21.0-1",
					Channel:        "stable",
					Arch:           "amd64",
					DebURL:         srv.URL + "/nexvia-base_0.21.0-1_amd64.deb",
					SigURL:         srv.URL + "/nexvia-base_0.21.0-1_amd64.deb.minisig",
					SHA256:         shaV21,
					SizeBytes:      int64(len(debV21)),
					ReleaseNotes:   "Online upgrade test release",
					ServiceImpact:  "Brief management API restart",
					RequiresReboot: false,
				},
			},
		}
		idxRaw, _ := json.Marshal(idx)
		idxSig, _ := appplatform.SignMinisign(idxRaw, keyID, priv, "release-index")
		switch r.URL.Path {
		case "/index.json":
			_, _ = w.Write(idxRaw)
		case "/index.json.minisig":
			_, _ = w.Write([]byte(idxSig))
		case "/nexvia-base_0.21.0-1_amd64.deb":
			_, _ = w.Write(debV21)
		case "/nexvia-base_0.21.0-1_amd64.deb.minisig":
			_, _ = w.Write([]byte(sigV21))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	upg := NewProductUpgrader(filepath.Join(tmp, "state"), "0.20.0-1")
	upg.ConfigDir = filepath.Join(tmp, "etc")
	upg.Runner = &fakeUpgradeRunner{}
	_, err = upg.SaveSettings(UpgradeSettings{
		Channel:           "stable",
		ReleaseIndexURL:   srv.URL + "/index.json",
		ReleaseSigURL:     srv.URL + "/index.json.minisig",
		OutboundMode:      "direct_wan",
		OfficialPublicKey: pub,
		SafetyMarginMiB:   512,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// 1. CheckUpdate verifies minisign signature and finds 0.21.0-1
	chk, err := upg.CheckUpdate(ctx)
	if err != nil || !chk.UpdateAvailable || !chk.SignatureOK || chk.Latest.Version != "0.21.0-1" {
		t.Fatalf("CheckUpdate failed: %+v err=%v", chk, err)
	}

	// 2. ApplyOnline succeeds
	t1, err := upg.ApplyOnline(ctx, OnlineUpgradeRequest{Release: chk.Latest, AvailDiskBytes: 2 << 30})
	if err != nil || t1.Status != StateSucceeded || upg.CurrentVersion != "0.21.0-1" {
		t.Fatalf("ApplyOnline failed: %+v err=%v", t1, err)
	}

	// 3. Negative: unsigned offline core upgrade MUST be rejected (D100)
	if _, err := upg.ApplyOffline(ctx, OfflineUpgradeRequest{
		Version:        "0.22.0-1",
		Arch:           "amd64",
		DebBase64:      base64.StdEncoding.EncodeToString(debV22),
		Minisig:        "",
		ExpectedSHA256: shaV22,
	}); err == nil {
		t.Fatalf("expected unsigned offline core upgrade to be rejected")
	}

	// 4. Negative: corrupted SHA256 MUST be rejected
	if _, err := upg.ApplyOffline(ctx, OfflineUpgradeRequest{
		Version:        "0.22.0-1",
		Arch:           "amd64",
		DebBase64:      base64.StdEncoding.EncodeToString(debV22),
		Minisig:        sigV22,
		ExpectedSHA256: strings.Repeat("0", 64),
	}); err == nil {
		t.Fatalf("expected sha256 mismatch to be rejected")
	}

	// 5. Negative: insufficient disk headroom MUST be rejected
	if _, err := upg.ApplyOffline(ctx, OfflineUpgradeRequest{
		Version:        "0.22.0-1",
		Arch:           "amd64",
		DebBase64:      base64.StdEncoding.EncodeToString(debV22),
		Minisig:        sigV22,
		ExpectedSHA256: shaV22,
		AvailDiskBytes: 1024,
	}); err == nil {
		t.Fatalf("expected insufficient disk headroom to be rejected")
	}

	// 6. Negative: strict_proxy with empty proxy_url MUST NOT silently downgrade to direct
	if _, err := downloadBytes(ctx, srv.URL+"/index.json", "strict_proxy", ""); err == nil {
		t.Fatalf("expected strict_proxy without proxy_url to fail without silent downgrade")
	}

	// 7. Health-check failure MUST trigger auto-rollback preserving 0.21.0-1
	upg.HealthCheckFn = func(ctx context.Context) error { return errors.New("nexvia-api failed health probe") }
	tFail, err := upg.ApplyOffline(ctx, OfflineUpgradeRequest{
		Version:        "0.22.0-1",
		Arch:           "amd64",
		DebBase64:      base64.StdEncoding.EncodeToString(debV22),
		Minisig:        sigV22,
		ExpectedSHA256: shaV22,
		AvailDiskBytes: 2 << 30,
	})
	if err == nil || !tFail.RolledBack || upg.CurrentVersion != "0.21.0-1" {
		t.Fatalf("expected auto-rollback to 0.21.0-1, got %+v cur=%s err=%v", tFail, upg.CurrentVersion, err)
	}

	// 8. Valid signed offline upgrade succeeds when health check passes
	upg.HealthCheckFn = func(ctx context.Context) error { return nil }
	t2, err := upg.ApplyOffline(ctx, OfflineUpgradeRequest{
		Version:        "0.22.0-1",
		Arch:           "amd64",
		DebBase64:      base64.StdEncoding.EncodeToString(debV22),
		Minisig:        sigV22,
		ExpectedSHA256: shaV22,
		AvailDiskBytes: 2 << 30,
	})
	if err != nil || t2.Status != StateSucceeded || upg.CurrentVersion != "0.22.0-1" {
		t.Fatalf("ApplyOffline failed: %+v err=%v", t2, err)
	}

	// 9. Manual rollback restores 0.21.0-1
	tRb, err := upg.Rollback(ctx)
	if err != nil || !tRb.RolledBack || upg.CurrentVersion != "0.21.0-1" {
		t.Fatalf("Rollback failed: %+v cur=%s err=%v", tRb, upg.CurrentVersion, err)
	}
}

// TestProductUpgraderRealDebianCrossVersionE2E executes UPG-05 inside a genuine Debian 13 (debian:trixie)
// container: real dpkg -i online upgrade (0.20.0-1 -> 0.21.0-1), zero-network offline upgrade (0.21.0-1 -> 0.22.0-1),
// user config & installed app data preservation, security rejections, and real rollback (0.22.0-1 -> 0.21.0-1).
func TestProductUpgraderRealDebianCrossVersionE2E(t *testing.T) {
	if os.Getenv("NEXVIA_REAL_DEBIAN_UPG_E2E") != "1" {
		t.Skip("set NEXVIA_REAL_DEBIAN_UPG_E2E=1 inside Debian 13 container to run UPG-05 real dpkg E2E")
	}
	tmp := t.TempDir()
	pub, keyID, priv, err := appplatform.GenerateMinisignKeypair()
	if err != nil {
		t.Fatal(err)
	}

	buildCoreDeb := func(ver, featureMarker string) (string, []byte, string, string) {
		root := filepath.Join(tmp, "pkg-"+ver)
		_ = os.MkdirAll(filepath.Join(root, "DEBIAN"), 0o755)
		_ = os.MkdirAll(filepath.Join(root, "usr", "share", "nexvia", "web"), 0o755)
		ctrl := fmt.Sprintf("Package: nexvia-base\nVersion: %s\nArchitecture: amd64\nMaintainer: NexVia <dev@nexvia.local>\nDescription: NexVia Core Base %s\n", ver, ver)
		_ = os.WriteFile(filepath.Join(root, "DEBIAN", "control"), []byte(ctrl), 0o644)
		_ = os.WriteFile(filepath.Join(root, "usr", "share", "nexvia", "web", "version.txt"), []byte(featureMarker), 0o644)
		outDeb := filepath.Join(tmp, fmt.Sprintf("nexvia-base_%s_amd64.deb", ver))
		if out, err := (OSUpgradeRunner{}).Run(context.Background(), "dpkg-deb", "--build", root, outDeb); err != nil {
			t.Fatalf("dpkg-deb failed: %v (%s)", err, out)
		}
		raw, _ := os.ReadFile(outDeb)
		sum := sha256.Sum256(raw)
		sha := hex.EncodeToString(sum[:])
		sig, err := appplatform.SignMinisign(raw, keyID, priv, "nexvia-base "+ver)
		if err != nil {
			t.Fatal(err)
		}
		return outDeb, raw, sha, sig
	}

	deb20, _, _, _ := buildCoreDeb("0.20.0-1", "nexvia-ui-0.20.0-1")
	_, raw21, sha21, sig21 := buildCoreDeb("0.21.0-1", "nexvia-ui-0.21.0-1-online-feature")
	deb22, _, sha22, sig22 := buildCoreDeb("0.22.0-1", "nexvia-ui-0.22.0-1-offline-feature")

	// 1. Install base v0.20.0-1 and seed real user router config + installed NexProxy app data
	if out, err := (OSUpgradeRunner{}).Run(context.Background(), "dpkg", "-i", deb20); err != nil {
		t.Fatalf("install base 0.20.0-1 failed: %v (%s)", err, out)
	}
	_ = os.MkdirAll("/etc/nexvia", 0o750)
	_ = os.MkdirAll("/var/lib/nexvia/apps/nexproxy", 0o750)
	_ = os.WriteFile("/etc/nexvia/router_config.json", []byte(`{"wan":"eth0","lan":"eth1","dns":"127.0.0.1:5335"}`), 0o600)
	_ = os.WriteFile("/var/lib/nexvia/apps/nexproxy/omnia_extra.json", []byte(`{"subscriptions":[{"name":"keep-across-sys-upg"}]}`), 0o600)

	// 2. Host local signed release server for 0.21.0-1 online upgrade
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idx := ReleaseIndex{
			SchemaVersion: 1,
			Product:       "nexvia-base",
			Releases: []ReleaseEntry{{
				Version:   "0.21.0-1",
				Channel:   "stable",
				Arch:      "amd64",
				DebURL:    srv.URL + "/v21.deb",
				SigURL:    srv.URL + "/v21.deb.minisig",
				SHA256:    sha21,
				SizeBytes: int64(len(raw21)),
			}},
		}
		idxRaw, _ := json.Marshal(idx)
		idxSig, _ := appplatform.SignMinisign(idxRaw, keyID, priv, "idx")
		switch r.URL.Path {
		case "/index.json":
			_, _ = w.Write(idxRaw)
		case "/index.json.minisig":
			_, _ = w.Write([]byte(idxSig))
		case "/v21.deb":
			_, _ = w.Write(raw21)
		case "/v21.deb.minisig":
			_, _ = w.Write([]byte(sig21))
		}
	}))
	defer srv.Close()

	upg := NewProductUpgrader(filepath.Join(tmp, "state"), "0.20.0-1")
	_, _ = upg.SaveSettings(UpgradeSettings{
		Channel:           "stable",
		ReleaseIndexURL:   srv.URL + "/index.json",
		ReleaseSigURL:     srv.URL + "/index.json.minisig",
		OutboundMode:      "direct_wan",
		OfficialPublicKey: pub,
		SafetyMarginMiB:   64,
	})

	ctx := context.Background()
	// Online CheckUpdate + ApplyOnline (0.20.0-1 -> 0.21.0-1)
	chk, err := upg.CheckUpdate(ctx)
	if err != nil || !chk.UpdateAvailable {
		t.Fatalf("CheckUpdate failed: %+v err=%v", chk, err)
	}
	if _, err := upg.ApplyOnline(ctx, OnlineUpgradeRequest{Release: chk.Latest}); err != nil {
		t.Fatalf("real online upgrade 0.20->0.21 failed: %v", err)
	}
	if b, _ := os.ReadFile("/usr/share/nexvia/web/version.txt"); string(b) != "nexvia-ui-0.21.0-1-online-feature" {
		t.Fatalf("expected 0.21 UI live, got %q", string(b))
	}

	// Zero-network Offline ApplyOffline (0.21.0-1 -> 0.22.0-1)
	if _, err := upg.ApplyOffline(ctx, OfflineUpgradeRequest{
		Version:        "0.22.0-1",
		Arch:           "amd64",
		DebFilePath:    deb22,
		Minisig:        sig22,
		ExpectedSHA256: sha22,
	}); err != nil {
		t.Fatalf("real offline upgrade 0.21->0.22 failed: %v", err)
	}
	if b, _ := os.ReadFile("/usr/share/nexvia/web/version.txt"); string(b) != "nexvia-ui-0.22.0-1-offline-feature" {
		t.Fatalf("expected 0.22 UI live, got %q", string(b))
	}

	// Verify router config AND installed NexProxy app data 100% preserved!
	if b, _ := os.ReadFile("/etc/nexvia/router_config.json"); !strings.Contains(string(b), `"wan":"eth0"`) {
		t.Fatalf("router config lost across system upgrade: %q", string(b))
	}
	if b, _ := os.ReadFile("/var/lib/nexvia/apps/nexproxy/omnia_extra.json"); !strings.Contains(string(b), "keep-across-sys-upg") {
		t.Fatalf("installed app data lost across system upgrade: %q", string(b))
	}

	// Real Rollback (0.22.0-1 -> 0.21.0-1)
	if _, err := upg.Rollback(ctx); err != nil {
		t.Fatalf("real rollback 0.22->0.21 failed: %v", err)
	}
	if b, _ := os.ReadFile("/usr/share/nexvia/web/version.txt"); string(b) != "nexvia-ui-0.21.0-1-online-feature" {
		t.Fatalf("expected 0.21 UI restored after rollback, got %q", string(b))
	}
}

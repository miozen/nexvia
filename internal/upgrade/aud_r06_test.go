package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/appplatform"
)

type audR06Runner struct {
	ctrlOut string
	dpkgErr error
	cmds    []string
}

func (r *audR06Runner) Run(_ context.Context, name string, args ...string) (string, error) {
	cmd := name + " " + strings.Join(args, " ")
	r.cmds = append(r.cmds, cmd)
	if name == "dpkg-deb" {
		return r.ctrlOut, nil
	}
	if name == "dpkg" && r.dpkgErr != nil {
		return "dpkg error", r.dpkgErr
	}
	if name == "dpkg-query" {
		return "install ok installed", nil
	}
	return "ok", nil
}

func TestAUDP1011AndP1013RollbackUnknownAndDebControlBinding(t *testing.T) {
	tmp := t.TempDir()

	// 1. AUD-P1-011: When BOTH apply/health AND rollback fail, state MUST be StateUnknown (NEVER StateRolledBack!)
	mgr := Manager{StateDir: filepath.Join(tmp, "mgr")}
	res, err := mgr.ApplyControlUpgrade("0.20.0-1", "0.21.0-1",
		func() error { return nil },
		func() error { return errors.New("health check failed") },
		func() error { return errors.New("rollback dpkg failed") },
	)
	if err == nil || res.State != StateUnknown || res.RolledBack {
		t.Fatalf("AUD-P1-011 violation: failed rollback MUST yield StateUnknown & RolledBack=false, got state=%s rolledBack=%v err=%v", res.State, res.RolledBack, err)
	}
	if mgr.DetectInterrupted() != StateUnknown {
		t.Fatalf("expected persisted upgrade.state == UNKNOWN after failed rollback, got %s", mgr.DetectInterrupted())
	}

	// 2. AUD-P1-013: Signed DEB with wrong Package in Control metadata MUST be rejected BEFORE dpkg -i
	pub, keyID, priv, err := appplatform.GenerateMinisignKeypair()
	if err != nil {
		t.Fatal(err)
	}
	cfgDir := filepath.Join(tmp, "etc")
	_ = os.MkdirAll(cfgDir, 0o755)
	_ = os.WriteFile(filepath.Join(cfgDir, "base.conf"), []byte("ok=1\n"), 0o600)

	debBytes := []byte("signed-wrong-pkg-deb")
	sum := sha256.Sum256(debBytes)
	sig, err := appplatform.SignMinisign(debBytes, keyID, priv, "wrong-pkg")
	if err != nil {
		t.Fatal(err)
	}

	upg := NewProductUpgrader(filepath.Join(tmp, "upg"), "0.20.0-1")
	upg.ConfigDir = cfgDir
	runner := &audR06Runner{ctrlOut: "Package: evil-pkg\nVersion: 0.21.0-1\nArchitecture: amd64\n"}
	upg.Runner = runner
	if _, err := upg.SaveSettings(UpgradeSettings{
		Channel: "stable", OutboundMode: "direct_wan", OfficialPublicKey: pub, SafetyMarginMiB: 16,
	}); err != nil {
		t.Fatal(err)
	}

	_, err = upg.ApplyOffline(context.Background(), OfflineUpgradeRequest{
		Version:        "0.21.0-1",
		Arch:           "amd64",
		DebBase64:      base64.StdEncoding.EncodeToString(debBytes),
		Minisig:        sig,
		ExpectedSHA256: hex.EncodeToString(sum[:]),
	})
	if err == nil || !strings.Contains(err.Error(), "Package mismatch") {
		t.Fatalf("AUD-P1-013 violation: expected Package mismatch rejection, got %v", err)
	}
	for _, c := range runner.cmds {
		if strings.HasPrefix(c, "dpkg -i") {
			t.Fatalf("AUD-P1-013 violation: dpkg -i executed despite wrong Package: %s", c)
		}
	}
}

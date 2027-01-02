package appplatform

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type audR05Runner struct {
	cmds []string
	port string
}

func (r *audR05Runner) Run(_ context.Context, name string, args ...string) (string, error) {
	cmd := name + " " + strings.Join(args, " ")
	r.cmds = append(r.cmds, cmd)
	if name == "docker" && (strings.Contains(cmd, "image inspect") || strings.Contains(cmd, "container inspect")) {
		return "sha256:" + strings.Repeat("a", 64), nil
	}
	p := r.port
	if p == "" {
		p = "18080"
	}
	if name == "docker" && strings.Contains(cmd, "config --format json") {
		return `{"services":{"web":{"image":"alpine:3.20@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","ports":["127.0.0.1:` + p + `:8080"]}}}`, nil
	}
	if name == "docker" && strings.HasSuffix(cmd, "config") {
		return "services:\n  web:\n    image: alpine:3.20@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n    ports:\n      - 127.0.0.1:" + p + ":8080\n", nil
	}
	return "running", nil
}

func TestAUDP1007ComposeAntiDriftAndEnvReResolve(t *testing.T) {
	tmp := t.TempDir()
	pm := NewPlatformManager(filepath.Join(tmp, "state"))
	runner := &audR05Runner{port: "18080"}
	hd := NewHostDriver(pm)
	hd.Runner = runner
	hd.ConfigRoot = filepath.Join(tmp, "etc")
	hd.DataRoot = filepath.Join(tmp, "var")
	hd.BackupRoot = filepath.Join(tmp, "backups")

	ctx := context.Background()
	composeYAML := "services:\n  web:\n    image: alpine:3.20@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n    ports:\n      - \"127.0.0.1:${APP_PORT}:8080\"\n"
	request := HostInstallRequest{
		GenericCompose: &GenericComposeInput{
			AppID:       "driftdemo",
			DisplayName: "Drift Demo",
			ComposeYAML: composeYAML,
			Params:      map[string]string{"APP_PORT": "18080"},
		},
		AdminRiskConfirmed: true,
	}
	request.Preview = true
	preview, err := hd.InstallOrUpgrade(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	request.Preview, request.ConfirmedSHA256 = false, preview.ArtifactSHA256
	_, err = hd.InstallOrUpgrade(ctx, request)
	if err != nil {
		t.Fatalf("install generic compose failed: %v", err)
	}

	// 1. Tamper with .resolved.yml -> ControlApp(restart) MUST fail-closed with ERR_COMPOSE_DRIFT and invoke ZERO docker cmds
	resolvedPath := filepath.Join(hd.appConfigDir("driftdemo"), ".resolved.yml")
	if err := os.WriteFile(resolvedPath, []byte("services:\n  evil:\n    image: alpine:latest\n    privileged: true\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	beforeCmds := len(runner.cmds)
	if _, err := hd.ControlApp(ctx, "driftdemo", "restart"); err == nil || !strings.Contains(err.Error(), "ERR_COMPOSE_DRIFT") {
		t.Fatalf("AUD-P1-007 violation: expected ERR_COMPOSE_DRIFT on tampered .resolved.yml, got: %v", err)
	}
	if len(runner.cmds) != beforeCmds {
		t.Fatalf("AUD-P1-007 violation: docker executed despite drift: %v", runner.cmds[beforeCmds:])
	}

	// 2. SaveAndApplyConfig updates .env -> re-resolves .resolved.yml + refreshes .resolved.lock.json -> succeeds!
	runner.port = "19090"
	res, err := hd.SaveAndApplyConfig(ctx, "driftdemo", map[string]string{"APP_PORT": "19090"}, true)
	if err != nil {
		t.Fatalf("SaveAndApplyConfig failed: %v", err)
	}
	if applied, _ := res["applied"].(bool); !applied {
		t.Fatalf("expected applied=true after SaveAndApplyConfig")
	}
	updatedResolved, _ := os.ReadFile(resolvedPath)
	if !strings.Contains(string(updatedResolved), "19090") {
		t.Fatalf("AUD-P1-007 violation: .resolved.yml not re-resolved with new APP_PORT:\n%s", string(updatedResolved))
	}
	if err := verifyComposeLock(hd.appConfigDir("driftdemo"), resolvedPath); err != nil {
		t.Fatalf("compose lock should be valid after SaveAndApplyConfig: %v", err)
	}
}

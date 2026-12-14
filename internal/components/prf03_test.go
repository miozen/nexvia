package components

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestL04StrictProxyFailClosedAndL05SecretPreservation(t *testing.T) {
	tmp := t.TempDir()
	exec := &HostExecutor{
		StateDir:     tmp,
		ConfigDir:    filepath.Join(tmp, "etc"),
		SysctlPath:   filepath.Join(tmp, "sysctl.conf"),
		LocalRepoDir: filepath.Join(tmp, "repo"),
		CacheDir:     filepath.Join(tmp, "cache"),
		OmniaSocket:  filepath.Join(tmp, "nonexistent-omnia.sock"),
		ApplySystem:  true,
		Manager:      NewManager(),
	}

	// L04: Default updater outbound for paopaodns, cloudflared, ddns must be strict_proxy & fail closed when Omnia missing
	for _, id := range []string{"paopaodns", "cloudflared", "ddns"} {
		_, st, err := exec.ResolveTaskOutbound(context.Background(), id, true)
		if err == nil || !strings.Contains(err.Error(), "strict_proxy_unavailable") {
			t.Fatalf("L04 violation: %s updater should fail closed without Omnia, got state=%s err=%v", id, st, err)
		}
	}

	// L05: Configure cloudflared with secret token -> writes native .env; empty token on re-save preserves secret
	res, err := exec.Configure(context.Background(), "cloudflared", ComponentConfig{
		Enabled:  true,
		Settings: map[string]string{"tunnel_token": "cf-secret-token-xyz"},
	})
	if err != nil {
		t.Fatalf("Configure cloudflared failed: %v", err)
	}
	envPath := filepath.Join(exec.ConfigDir, "cloudflared.env")
	b, err := os.ReadFile(envPath)
	if err != nil || !strings.Contains(string(b), "TUNNEL_TOKEN=cf-secret-token-xyz") {
		t.Fatalf("L05 violation: cloudflared.env missing token (res=%v, err=%v): %s", res, err, string(b))
	}
	// Re-save with blank tunnel_token MUST preserve existing secret
	if _, err := exec.Configure(context.Background(), "cloudflared", ComponentConfig{
		Enabled:  true,
		Settings: map[string]string{"tunnel_token": ""},
	}); err != nil {
		t.Fatalf("second Configure failed: %v", err)
	}
	b2, _ := os.ReadFile(envPath)
	if !strings.Contains(string(b2), "TUNNEL_TOKEN=cf-secret-token-xyz") {
		t.Fatalf("L05 violation: blank form field wiped saved tunnel_token:\n%s", string(b2))
	}
}

package appplatform

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateSourceStoreDefaultsOverrideAndReset(t *testing.T) {
	dir := t.TempDir()
	store := NewUpdateSourceStore(filepath.Join(dir, "app_sources.json"))

	// Default official sources are populated without writing anything yet.
	cf, err := store.Get("cloudflared")
	if err != nil {
		t.Fatal(err)
	}
	if cf.SourceType != "github_release" || !strings.Contains(cf.ReleaseAPIURL, "cloudflare/cloudflared") || !cf.IsDefault {
		t.Fatalf("unexpected default cloudflared source: %+v", cf)
	}
	ddns, err := store.Get("ddns")
	if err != nil {
		t.Fatal(err)
	}
	if ddns.SourceType != "compose_yaml" || !ddns.IsDefault {
		t.Fatalf("unexpected default ddns source: %+v", ddns)
	}
	ddnsYAML := RenderDDNSTemplate("10.10.10.1")
	if !strings.Contains(ddnsYAML, "jeessy/ddns-go:latest") || !strings.Contains(ddnsYAML, "10.10.10.1:9876:9876/tcp") {
		t.Fatalf("unexpected ddns compose template: %s", ddnsYAML)
	}

	// User overrides cloudflared to a custom mirror URL without code changes.
	saved, err := store.Save(AppUpdateSource{
		AppID:      "cloudflared",
		SourceType: "custom_url",
		CustomURL:  "https://mirror.example.org/packages/cloudflared_amd64.deb",
	})
	if err != nil {
		t.Fatalf("save custom source failed: %v", err)
	}
	if saved.IsDefault || saved.CustomURL != "https://mirror.example.org/packages/cloudflared_amd64.deb" {
		t.Fatalf("unexpected saved source: %+v", saved)
	}
	reloaded, err := store.Get("cloudflared")
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.SourceType != "custom_url" || reloaded.CustomURL != saved.CustomURL || reloaded.IsDefault {
		t.Fatalf("reloaded source mismatch: %+v", reloaded)
	}

	// Reject invalid URLs.
	if _, err := store.Save(AppUpdateSource{AppID: "cloudflared", SourceType: "custom_url", CustomURL: "ftp://bad.example/file.deb"}); err == nil {
		t.Fatalf("expected ftp scheme to be rejected")
	}

	// Reset restores official default.
	reset, err := store.ResetToDefault("cloudflared")
	if err != nil {
		t.Fatalf("reset failed: %v", err)
	}
	if !reset.IsDefault || reset.SourceType != "github_release" || !strings.Contains(reset.ReleaseAPIURL, "cloudflare/cloudflared") {
		t.Fatalf("unexpected reset source: %+v", reset)
	}
}

func TestCloudflaredConfigAndSecretRedaction(t *testing.T) {
	dir := t.TempDir()
	fakeTok := "eyJhIjoiYWJjZGVmZ2hpamtsbW5vcCIsInQiOiIxMjM0NTY3ODkwIn0.secretpart"
	cfg, tok, err := SaveCloudflaredConfig(dir, CloudflaredSaveRequest{
		Token:         fakeTok,
		Protocol:      "http2",
		EdgeIPVersion: "4",
	})
	if err != nil {
		t.Fatalf("SaveCloudflaredConfig failed: %v", err)
	}
	if cfg.Protocol != "http2" || cfg.EdgeIPVersion != "4" || tok != fakeTok {
		t.Fatalf("unexpected saved config: %+v", cfg)
	}
	info, err := os.Stat(filepath.Join(dir, "token"))
	if err != nil {
		t.Fatalf("token file missing: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected token file mode 0600, got %o", info.Mode().Perm())
	}
	masked := MaskCloudflaredToken(tok)
	if strings.Contains(masked, "YWJjZGVm") || !strings.HasPrefix(masked, "eyJhIj") {
		t.Fatalf("unexpected masked token: %q", masked)
	}
	redacted := RedactCloudflaredSecrets("starting tunnel --token "+fakeTok+" ok", tok)
	if strings.Contains(redacted, fakeTok) || !strings.Contains(redacted, "***REDACTED_TOKEN***") {
		t.Fatalf("token was not redacted: %q", redacted)
	}
	if _, _, err := SaveCloudflaredConfig(dir, CloudflaredSaveRequest{Protocol: "bogus"}); err == nil {
		t.Fatalf("expected invalid protocol to fail")
	}
}

func TestDDNSConfigClassificationAndRedaction(t *testing.T) {
	dir := t.TempDir()
	cfg, err := SaveDDNSConfig(dir, "10.10.10.1", DDNSConfig{ListenPort: 9876, SyncIntervalSec: 180})
	if err != nil {
		t.Fatalf("SaveDDNSConfig failed: %v", err)
	}
	if cfg.ListenPort != 9876 || cfg.SyncIntervalSec != 180 {
		t.Fatalf("unexpected ddns config: %+v", cfg)
	}
	loaded := LoadDDNSConfig(dir)
	if loaded != cfg {
		t.Fatalf("loaded ddns config mismatch: %+v", loaded)
	}
	if _, err := SaveDDNSConfig(dir, "10.10.10.1", DDNSConfig{ListenPort: 80, SyncIntervalSec: 180}); err == nil {
		t.Fatalf("expected privileged port 80 to be rejected")
	}

	cgnat, priv := ClassifyIPv4Address(net.ParseIP("100.64.12.34"))
	if !cgnat || priv {
		t.Fatalf("expected 100.64.12.34 to be CGNAT")
	}
	cgnat, priv = ClassifyIPv4Address(net.ParseIP("192.168.1.10"))
	if cgnat || !priv {
		t.Fatalf("expected 192.168.1.10 to be private")
	}
	cgnat, priv = ClassifyIPv4Address(net.ParseIP("1.2.3.4"))
	if cgnat || priv {
		t.Fatalf("expected 1.2.3.4 to be public")
	}

	redacted := RedactDDNSSecrets("calling provider api_key=SUPERSECRET12345 ok")
	if strings.Contains(redacted, "SUPERSECRET12345") {
		t.Fatalf("secret not redacted: %q", redacted)
	}
}

func TestUpdateSourceStoreCorruptDocumentFailsClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sources.json")
	broken := []byte("{invalid")
	if err := os.WriteFile(path, broken, 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewUpdateSourceStore(path)
	if _, err := s.Get("cloudflared"); err == nil {
		t.Fatal("corrupt source silently replaced by default")
	}
	if _, err := s.Save(AppUpdateSource{AppID: "cloudflared", SourceType: "custom_url", CustomURL: "https://example.test/app.deb"}); err == nil {
		t.Fatal("corrupt source silently overwritten")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(broken) {
		t.Fatalf("original source not preserved: %q %v", data, err)
	}
}

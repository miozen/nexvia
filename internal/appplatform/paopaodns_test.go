package appplatform

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPaoPaoLatestMutableTagAllowedWithWarningAndLANBind(t *testing.T) {
	resolved := []byte(`{
		"services": {
			"paopaodns": {
				"image": "sliamb/paopaodns:latest",
				"ports": [
					{"host_ip": "127.0.0.1", "published": "5353", "target": 53, "protocol": "udp"},
					{"host_ip": "10.10.10.1", "published": "5353", "target": 53, "protocol": "udp"}
				],
				"volumes": [{"type": "bind", "source": "/var/lib/nexvia/apps/paopaodns/data", "target": "/data"}]
			}
		}
	}`)
	rep, err := InspectResolvedComposeJSON(resolved, ComposePolicyOptions{
		AppID:             "paopaodns",
		AllowMutableTag:   true,
		AllowedLANBindIPs: []string{"10.10.10.1"},
	})
	if err != nil || !rep.Admitted {
		t.Fatalf("expected sliamb/paopaodns:latest with LAN bind admitted, got rep=%+v err=%v", rep, err)
	}
	if len(rep.Warnings) == 0 || !strings.Contains(rep.Warnings[0], "WARN_COMPOSE_MUTABLE_TAG") {
		t.Fatalf("expected WARN_COMPOSE_MUTABLE_TAG warning, got %+v", rep.Warnings)
	}
}

func TestPaoPaoRuleFilesWhitelistLFNormalizationAndReset(t *testing.T) {
	dir := t.TempDir()

	// List returns all 5 official files initially non-existent
	list := ListPaoPaoRuleFiles(dir)
	if len(list) != 5 {
		t.Fatalf("expected 5 official rule files, got %d", len(list))
	}

	// Reject path traversal & unlisted files
	for _, bad := range []string{"../etc/passwd", "redis_dns.rdb", "sub/force_recurse_list.txt", ""} {
		if _, err := SavePaoPaoRuleFile(dir, bad, "domain:example.com\n"); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}

	// Save with CRLF -> normalized to LF
	saved, err := SavePaoPaoRuleFile(dir, "force_dnscrypt_list.txt", "domain:03k.org\r\nfull:example.com\r\n")
	if err != nil || !saved.Exists {
		t.Fatalf("SavePaoPaoRuleFile failed: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "force_dnscrypt_list.txt"))
	if err != nil || strings.Contains(string(raw), "\r") || string(raw) != "domain:03k.org\nfull:example.com\n" {
		t.Fatalf("expected LF-normalized file, got %q err=%v", string(raw), err)
	}

	// Reset backs up to .bak and removes target
	reset, err := ResetPaoPaoRuleFile(dir, "force_dnscrypt_list.txt")
	if err != nil || reset.Exists {
		t.Fatalf("ResetPaoPaoRuleFile failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "force_dnscrypt_list.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected rule file removed on reset")
	}
	if _, err := os.Stat(filepath.Join(dir, "force_dnscrypt_list.txt.bak")); err != nil {
		t.Fatalf("expected .bak backup created on reset")
	}
}

func TestPaoPaoDiagInputValidation(t *testing.T) {
	if _, err := RunPaoPaoDiag(context.Background(), PaoPaoDiagRequest{Action: "dig", Domain: "-bad;rm"}); err == nil {
		t.Fatalf("expected unsafe domain rejected")
	}
	if _, err := RunPaoPaoDiag(context.Background(), PaoPaoDiagRequest{Action: "dig", Domain: "example.com", QType: "ANY"}); err == nil {
		t.Fatalf("expected unsupported qtype rejected")
	}
	if _, err := RunPaoPaoDiag(context.Background(), PaoPaoDiagRequest{Action: "unknown"}); err == nil {
		t.Fatalf("expected unknown action rejected")
	}
}

func TestPaoPaoRuleFileRejectsContainerSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("outside-sensitive"), 0o600); err != nil {
		t.Fatal(err)
	}
	name := "custom_mod.yaml"
	if err := os.Symlink(outside, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	for _, item := range ListPaoPaoRuleFiles(dir) {
		if item.Name == name && (item.Content != "" || item.Error == "") {
			t.Fatal("unsafe rule was read")
		}
	}
	if _, err := SavePaoPaoRuleFile(dir, name, "replacement"); err == nil {
		t.Fatal("symlink accepted for save")
	}
	if _, err := ResetPaoPaoRuleFile(dir, name); err == nil {
		t.Fatal("symlink accepted for reset")
	}
	if _, err := os.Stat(filepath.Join(dir, name+".bak")); !os.IsNotExist(err) {
		t.Fatal("outside secret copied to backup")
	}
	data, err := os.ReadFile(outside)
	if err != nil || string(data) != "outside-sensitive" {
		t.Fatal("outside file modified")
	}
}

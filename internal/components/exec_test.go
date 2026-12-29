package components

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostExecutorConfigureAndSysctlAndCGNAT(t *testing.T) {
	dir := t.TempDir()
	exec := NewHostExecutor(dir, true)
	exec.ConfigDir = filepath.Join(dir, "etc-components")
	exec.SysctlPath = filepath.Join(dir, "99-nexvia-docker.conf")
	exec.LocalRepoDir = filepath.Join(dir, "repo")
	exec.OmniaSocket = filepath.Join(dir, "nonexistent-omnia.sock")

	// Docker governance writes real bridge-nf sysctl
	res, err := exec.Configure(context.Background(), "docker", ComponentConfig{
		Enabled:         true,
		RuntimeOutbound: OutboundPolicy{Mode: OutboundDirectWAN},
		UpdaterOutbound: OutboundPolicy{Mode: OutboundDirectWAN},
		Settings:        map[string]string{"data_root": "/var/lib/docker"},
	})
	if err != nil {
		t.Fatalf("configure docker failed: %v", err)
	}
	if res["saved"] != true {
		t.Fatalf("expected saved=true, got %+v", res)
	}
	b, err := os.ReadFile(exec.SysctlPath)
	if err != nil || !strings.Contains(string(b), "net.bridge.bridge-nf-call-iptables = 0") {
		t.Fatalf("expected docker sysctl written, got err=%v content=%q", err, string(b))
	}

	// DDNS CGNAT warning & secret masking
	resDDNS, err := exec.Configure(context.Background(), "ddns", ComponentConfig{
		Enabled: true,
		Settings: map[string]string{
			"provider":        "cloudflare",
			"api_token":       "super-secret-cf-token",
			"detected_wan_ip": "100.64.12.34",
		},
	})
	if err != nil {
		t.Fatalf("configure ddns failed: %v", err)
	}
	if resDDNS["cgnat_warning"] != true {
		t.Fatalf("expected cgnat_warning=true for 100.64.12.34")
	}

	list := exec.ListWithProbe(context.Background())
	for _, item := range list {
		if item.ID == "ddns" {
			if item.Settings["api_token"] != "***CONFIGURED***" {
				t.Fatalf("expected masked api_token, got %q", item.Settings["api_token"])
			}
			if !item.CGNATWarning {
				t.Fatalf("expected CGNATWarning=true in probe list")
			}
		}
	}

	// Install rejects missing local repo cleanly (never fakes success)
	if _, err := exec.InstallFromLocalRepo(context.Background(), "omnia", 2048); err == nil {
		t.Fatal("expected error when local repo lacks .deb")
	}
}

func TestCustomDisplayNamePreservesInternalID(t *testing.T) {
	dir := t.TempDir()
	exec := NewHostExecutor(dir, false)
	exec.ConfigDir = filepath.Join(dir, "etc-components")
	exec.OmniaSocket = filepath.Join(dir, "nonexistent-omnia.sock")

	// Default simplified names must have zero internal codes
	for _, item := range exec.ListWithProbe(context.Background()) {
		if strings.Contains(item.DisplayName, "(") || strings.Contains(item.DisplayName, "EXT-") || strings.Contains(item.DisplayName, "SYS-") || strings.Contains(item.DisplayName, "DNS-") {
			t.Fatalf("unexpected verbose/internal code in default display_name for %s: %q", item.ID, item.DisplayName)
		}
	}

	custom := "家庭代理节点"
	if _, err := exec.Configure(context.Background(), "omnia", ComponentConfig{DisplayName: &custom}); err != nil {
		t.Fatalf("set custom display_name failed: %v", err)
	}
	found := false
	for _, item := range exec.ListWithProbe(context.Background()) {
		if item.ID == "omnia" {
			found = true
			if item.DisplayName != custom || item.DefaultDisplayName != "NexProxy" || item.CustomDisplayName != custom {
				t.Fatalf("unexpected display name view: %+v", item)
			}
		}
	}
	if !found {
		t.Fatal("omnia component not found")
	}

	// Empty string resets back to simplified default
	empty := ""
	if _, err := exec.Configure(context.Background(), "omnia", ComponentConfig{DisplayName: &empty}); err != nil {
		t.Fatalf("reset display_name failed: %v", err)
	}
	for _, item := range exec.ListWithProbe(context.Background()) {
		if item.ID == "omnia" && (item.DisplayName != "NexProxy" || item.CustomDisplayName != "") {
			t.Fatalf("expected reset to default display name, got %+v", item)
		}
	}
}

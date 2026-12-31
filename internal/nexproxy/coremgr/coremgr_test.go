package coremgr

import (
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestSingBoxSourceDefaultOverrideAndReset(t *testing.T) {
	mgr := NewManager(storage.NewDomainStore(t.TempDir()))

	def := mgr.GetSource()
	if def.Channel != "stable" || !strings.Contains(def.ReleaseAPIURL, "SagerNet/sing-box") || !def.IsDefault {
		t.Fatalf("unexpected default sing-box source: %+v", def)
	}

	custom, err := mgr.SaveSource(SingBoxSourceConfig{
		Channel:         "beta",
		SourceType:      "custom_url",
		CustomURL:       "https://mirror.example.org/sing-box-linux-amd64.tar.gz",
		UpdaterOutbound: "strict_proxy",
	})
	if err != nil {
		t.Fatalf("SaveSource failed: %v", err)
	}
	if custom.IsDefault || custom.CustomURL != "https://mirror.example.org/sing-box-linux-amd64.tar.gz" {
		t.Fatalf("unexpected saved source: %+v", custom)
	}

	if _, err := mgr.SaveSource(SingBoxSourceConfig{
		Channel:    "stable",
		SourceType: "custom_url",
		CustomURL:  "ftp://invalid.example/sing-box.tar.gz",
	}); err == nil {
		t.Fatalf("expected ftp scheme to be rejected")
	}

	reset, err := mgr.ResetSource("stable")
	if err != nil || !reset.IsDefault || reset.Channel != "stable" {
		t.Fatalf("unexpected reset source: %+v err=%v", reset, err)
	}
}

func TestCoreRuntimeSettingsValidation(t *testing.T) {
	mgr := NewManager(storage.NewDomainStore(t.TempDir()))
	def := mgr.GetRuntimeSettings()
	if !def.TUNEnabled || def.TUNStack != "mixed" || def.ClashAPIListen != "127.0.0.1:9090" {
		t.Fatalf("unexpected default settings: %+v", def)
	}

	// Reject wildcard Clash API exposure to WAN
	bad := def
	bad.ClashAPIListen = "0.0.0.0:9090"
	if _, err := mgr.SaveRuntimeSettings(bad); err == nil {
		t.Fatalf("expected 0.0.0.0 Clash API bind to be rejected")
	}

	good := def
	good.TUNStack = "system"
	good.ClashAPIListen = "10.10.10.1:9090"
	saved, err := mgr.SaveRuntimeSettings(good)
	if err != nil || saved.TUNStack != "system" || saved.ClashAPIListen != "10.10.10.1:9090" {
		t.Fatalf("unexpected saved runtime settings: %+v err=%v", saved, err)
	}
}

package appplatform

import (
	"strings"
	"testing"
)

func TestDynamicServiceEntriesAndCapabilityRevocation(t *testing.T) {
	dir := t.TempDir()
	pm := NewPlatformManager(dir)

	// 1. Fresh state: fixed NexProxy proxy slot exists (uninstalled), dynamic extensions list is EMPTY
	snap0 := BuildServiceEntries(pm.ListApps(), "127.0.0.1:5335")
	if snap0.ProxyEntry.AppID != "nexproxy" || snap0.ProxyEntry.Installed {
		t.Fatalf("expected fixed uninstalled NexProxy entry, got %+v", snap0.ProxyEntry)
	}
	if len(snap0.Extensions) != 0 {
		t.Fatalf("expected 0 uninstalled apps in dynamic extensions menu, got %d", len(snap0.Extensions))
	}
	if len(snap0.DNSDirectory.Providers) != 0 {
		t.Fatalf("expected 0 DNS providers before PaoPaoDNS installed")
	}

	// 2. Install custom self-developed app (NOT in built-in catalog!) -> automatically appears in extensions
	m := sampleSelfDevDebManifest()
	trust := pm.Trust.EvaluateTrust(&m, TrustEvalInput{IntegrityValid: true, AdminRiskConfirmed: true})
	if _, err := pm.InstallAppRecord(m, trust); err != nil {
		t.Fatalf("InstallAppRecord failed: %v", err)
	}
	snap1 := BuildServiceEntries(pm.ListApps(), "127.0.0.1:5335")
	if len(snap1.Extensions) != 1 || snap1.Extensions[0].AppID != "sample-netprobe" || snap1.Extensions[0].Mode != "standard_schema" {
		t.Fatalf("expected sample-netprobe dynamically registered in extensions, got %+v", snap1.Extensions)
	}

	// 3. Uninstall sample-netprobe -> immediately revoked from extensions, data preserved by default
	res, err := pm.UninstallAppRecord("sample-netprobe")
	if err != nil || res["entry_revoked"] != true || res["data_preserved"] != true {
		t.Fatalf("UninstallAppRecord failed: res=%+v err=%v", res, err)
	}
	snap2 := BuildServiceEntries(pm.ListApps(), "127.0.0.1:5335")
	if len(snap2.Extensions) != 0 {
		t.Fatalf("expected sample-netprobe revoked from extensions after uninstall, got %+v", snap2.Extensions)
	}

	// 4. Independent Web UI same-origin mounting violation rejected (D2 / R01)
	badWeb := sampleSelfDevDebManifest()
	badWeb.UIEntry = UIEntrySpec{
		Mode:          "independent_webui",
		MenuSlot:      "extensions",
		ManagementURL: map[string]any{"origin_mode": "core_same_origin", "path": "/api/v1/hijack"},
	}
	if err := ValidateIndependentWebEntry(&badWeb); err == nil || !strings.Contains(err.Error(), "ERR_ORIGIN_ISOLATION_VIOLATION") {
		t.Fatalf("expected ERR_ORIGIN_ISOLATION_VIOLATION, got %v", err)
	}

	// 5. Real declarative app config persistence & secret masking (DEF-APP-01 fix)
	mSec := sampleSelfDevDebManifest()
	mSec.Config = &ConfigSpec{SecretFields: []string{"api_token"}}
	_, _ = pm.RegisterApp(mSec, TrustUnsignedOffline)
	saved, err := pm.SaveAppConfig("sample-netprobe", map[string]string{"target_host": "8.8.8.8", "api_token": "super-secret"})
	if err != nil || saved["target_host"] != "8.8.8.8" || saved["api_token"] != "***CONFIGURED***" {
		t.Fatalf("expected masked secret and persisted target_host, got %+v, %v", saved, err)
	}
	loaded, err := pm.LoadAppConfig("sample-netprobe")
	if err != nil || loaded["target_host"] != "8.8.8.8" || loaded["api_token"] != "***CONFIGURED***" {
		t.Fatalf("expected persisted values on reload, got %+v, %v", loaded, err)
	}
}

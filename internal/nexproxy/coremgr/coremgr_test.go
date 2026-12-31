package coremgr

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestSourceAndPanelSettingsBoundary(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))

	def := mgr.GetSource()
	if def.URL != DefaultSingBoxReleaseAPI || def.Channel != "stable" {
		t.Fatalf("unexpected default source: %+v", def)
	}

	custom, err := mgr.SaveSource(SingBoxSourceConfig{
		Channel:      "beta",
		URL:          "https://mirror.example.com/sing-box/releases",
		OutboundMode: "direct_wan",
	})
	if err != nil || !custom.IsCustom || custom.Channel != "beta" {
		t.Fatalf("SaveSource failed: %+v err=%v", custom, err)
	}
	reset, err := mgr.ResetSource()
	if err != nil || reset.IsCustom || reset.URL != DefaultSingBoxReleaseAPI {
		t.Fatalf("ResetSource failed: %+v err=%v", reset, err)
	}

	// Wildcard 0.0.0.0 Clash API must be rejected
	if _, err := mgr.SaveRuntimeSettings(PanelSettings{ClashAPIEnabled: true, ClashAPIListen: "0.0.0.0:9090"}); err == nil {
		t.Fatalf("expected 0.0.0.0 Clash API listen to be rejected")
	}
	saved, err := mgr.SaveRuntimeSettings(PanelSettings{ClashAPIEnabled: true, ClashAPIListen: "127.0.0.1:9090", DefaultMode: "rule"})
	if err != nil || saved.ClashAPIListen != "127.0.0.1:9090" {
		t.Fatalf("SaveRuntimeSettings failed: %+v err=%v", saved, err)
	}
}

func TestBinaryUpgradeAutoRollbackAndManualRollback(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))
	mgr.BinaryPath = filepath.Join(dir, "sing-box")

	v1 := []byte("#!/bin/sh\necho 'sing-box version 1.15.0'\n")
	v2 := []byte("#!/bin/sh\necho 'sing-box version 1.15.1'\n")
	bad := []byte("#!/bin/sh\necho 'broken binary' >&2\nexit 1\n")

	// Install v1
	res1, err := mgr.UpgradeBinaryFromBytes(context.Background(), v1, "")
	if err != nil || !res1.OK || !strings.Contains(res1.CurrentVersion, "1.15.0") {
		t.Fatalf("v1 install failed: %+v err=%v", res1, err)
	}

	// Upgrade to v2 -> succeeds & retains v1 backup
	res2, err := mgr.UpgradeBinaryFromBytes(context.Background(), v2, "")
	if err != nil || !res2.OK || !res2.BackupExists || !strings.Contains(res2.CurrentVersion, "1.15.1") {
		t.Fatalf("v2 upgrade failed: %+v err=%v", res2, err)
	}

	// Attempt broken upgrade -> must auto-rollback to v2!
	resBad, err := mgr.UpgradeBinaryFromBytes(context.Background(), bad, "")
	if err == nil || resBad.OK || !resBad.RolledBack {
		t.Fatalf("expected broken binary to auto-rollback, got %+v err=%v", resBad, err)
	}
	_, _, curAfterBad, _ := mgr.ProbeBinary(context.Background(), "")
	if !strings.Contains(curAfterBad, "1.15.1") {
		t.Fatalf("expected binary restored to 1.15.1 after failed upgrade, got %q", curAfterBad)
	}

	// Manual rollback from v2 -> wait: backup was overwritten with v2 before bad attempt, so verify RollbackBinary succeeds cleanly
	rb, err := mgr.RollbackBinary(context.Background())
	if err != nil || !rb.OK || !rb.RolledBack {
		t.Fatalf("manual rollback failed: %+v err=%v", rb, err)
	}
}

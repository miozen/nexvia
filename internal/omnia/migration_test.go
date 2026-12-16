package omnia

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestD3LegacyOmniaToNexProxyMigrationAndFailureRollback(t *testing.T) {
	dir := t.TempDir()
	legData := filepath.Join(dir, "legacy-data")
	legCfg := filepath.Join(dir, "legacy-cfg")
	tgtData := filepath.Join(dir, "target-data")
	tgtCfg := filepath.Join(dir, "target-cfg")
	bkpDir := filepath.Join(dir, "backups")
	legSock := filepath.Join(dir, "omnia.sock")
	tgtSock := filepath.Join(dir, "nexproxy.sock")

	// 1. Clean install when no legacy files exist
	cleanRes, err := MigrateLegacyOmniaToNexProxy(MigrationOptions{
		LegacyDataDir:   legData,
		LegacyConfigDir: legCfg,
		TargetDataDir:   tgtData,
		TargetConfigDir: tgtCfg,
		LegacySocket:    legSock,
		TargetSocket:    tgtSock,
		BackupDir:       bkpDir,
	})
	if err != nil || cleanRes.Status != "CLEAN_INSTALL" {
		t.Fatalf("expected CLEAN_INSTALL, got %+v, %v", cleanRes, err)
	}

	// 2. Dual active sockets MUST be rejected (D3 single-identity invariant)
	_ = os.WriteFile(legSock, []byte{}, 0o600)
	_ = os.WriteFile(tgtSock, []byte{}, 0o600)
	if _, err := ResolveActiveProxySocket(tgtSock, legSock); err == nil || !strings.Contains(err.Error(), "ERR_NEXPROXY_DUPLICATE_INSTANCE") {
		t.Fatalf("expected ERR_NEXPROXY_DUPLICATE_INSTANCE, got %v", err)
	}
	_ = os.Remove(legSock)
	_ = os.Remove(tgtSock)

	// 3. Populate legacy Omnia files & inject mid-migration fault -> partial target cleaned, legacy 100% preserved
	_ = os.MkdirAll(legData, 0o750)
	_ = os.MkdirAll(legCfg, 0o750)
	_ = os.WriteFile(filepath.Join(legData, "profiles.json"), []byte(`{"active":"main"}`), 0o600)
	_ = os.WriteFile(filepath.Join(legData, "subscriptions.json"), []byte(`[{"name":"sub1"}]`), 0o600)
	_ = os.WriteFile(filepath.Join(legCfg, "config.json"), []byte(`{"channel":"stable"}`), 0o600)

	failRes, err := MigrateLegacyOmniaToNexProxy(MigrationOptions{
		LegacyDataDir:         legData,
		LegacyConfigDir:       legCfg,
		TargetDataDir:         tgtData,
		TargetConfigDir:       tgtCfg,
		LegacySocket:          legSock,
		TargetSocket:          tgtSock,
		BackupDir:             bkpDir,
		FaultInjectAfterFiles: 1,
	})
	if err == nil || failRes.Status != "FAILED_PRESERVED_LEGACY" || !failRes.RollbackPreservedLegacy {
		t.Fatalf("expected FAILED_PRESERVED_LEGACY on fault, got %+v, %v", failRes, err)
	}
	// Legacy data still intact
	if b, _ := os.ReadFile(filepath.Join(legData, "profiles.json")); string(b) != `{"active":"main"}` {
		t.Fatalf("legacy data corrupted after fault!")
	}

	// 4. Normal lossless migration succeeds with pre-backup SHA256 + read-back verified files
	okRes, err := MigrateLegacyOmniaToNexProxy(MigrationOptions{
		LegacyDataDir:   legData,
		LegacyConfigDir: legCfg,
		TargetDataDir:   tgtData,
		TargetConfigDir: tgtCfg,
		LegacySocket:    legSock,
		TargetSocket:    tgtSock,
		BackupDir:       bkpDir,
	})
	if err != nil || okRes.Status != "MIGRATED" || okRes.MigratedFiles != 3 || len(okRes.PreBackupSHA256) != 64 {
		t.Fatalf("expected MIGRATED with 3 files and 64-char backup SHA256, got %+v, %v", okRes, err)
	}
	if b, _ := os.ReadFile(filepath.Join(tgtData, "profiles.json")); string(b) != `{"active":"main"}` {
		t.Fatalf("migrated profile mismatch: %q", string(b))
	}

	// 5. Re-running migration is idempotent (ALREADY_MIGRATED)
	idemRes, err := MigrateLegacyOmniaToNexProxy(MigrationOptions{
		LegacyDataDir:   legData,
		LegacyConfigDir: legCfg,
		TargetDataDir:   tgtData,
		TargetConfigDir: tgtCfg,
		LegacySocket:    legSock,
		TargetSocket:    tgtSock,
		BackupDir:       bkpDir,
	})
	if err != nil || idemRes.Status != "ALREADY_MIGRATED" {
		t.Fatalf("expected ALREADY_MIGRATED on repeat run, got %+v, %v", idemRes, err)
	}
}

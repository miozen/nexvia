package omnia

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/store"
)

// MigrationOptions controls D3 lossless migration from legacy omnia/nexvia-omnia
// to unified NexProxy identifiers (/var/lib/nexvia/apps/nexproxy, /etc/nexvia/apps/nexproxy).
type MigrationOptions struct {
	LegacyDataDir   string
	LegacyConfigDir string
	TargetDataDir   string
	TargetConfigDir string
	LegacySocket    string
	TargetSocket    string
	BackupDir       string
	// FaultInjectAfterFiles is used ONLY by failure-injection tests to verify zero corruption.
	FaultInjectAfterFiles int
}

// MigrationResult records the audited outcome of legacy omnia -> nexproxy migration.
type MigrationResult struct {
	Status                  string `json:"status"` // CLEAN_INSTALL | ALREADY_MIGRATED | MIGRATED | FAILED_PRESERVED_LEGACY
	FromAppID               string `json:"from_app_id"`
	ToAppID                 string `json:"to_app_id"`
	MigratedFiles           int    `json:"migrated_files"`
	PreBackupPath           string `json:"pre_backup_path,omitempty"`
	PreBackupSHA256         string `json:"pre_backup_sha256,omitempty"`
	RollbackPreservedLegacy bool   `json:"rollback_preserved_legacy"`
	MigratedAtUTC           string `json:"migrated_at_utc"`
}

func defaultMigrationOptions(opts MigrationOptions) MigrationOptions {
	if opts.LegacyDataDir == "" {
		opts.LegacyDataDir = contract.OmniaDataDir
	}
	if opts.LegacyConfigDir == "" {
		opts.LegacyConfigDir = contract.OmniaConfigDir
	}
	if opts.TargetDataDir == "" {
		opts.TargetDataDir = contract.NexProxyDataDir
	}
	if opts.TargetConfigDir == "" {
		opts.TargetConfigDir = contract.NexProxyConfigDir
	}
	if opts.LegacySocket == "" {
		opts.LegacySocket = contract.OmniaSocketPath
	}
	if opts.TargetSocket == "" {
		opts.TargetSocket = contract.NexProxySocketPath
	}
	if opts.BackupDir == "" {
		opts.BackupDir = filepath.Join(filepath.Dir(opts.TargetDataDir), ".migration-backups")
	}
	return opts
}

// ResolveActiveProxySocket enforces single-identity anti-duplication (D3):
// refuses dual active sockets and prefers unified /run/nexvia/nexproxy.sock.
func ResolveActiveProxySocket(targetSocket, legacySocket string) (string, error) {
	_, errNew := os.Stat(targetSocket)
	_, errOld := os.Stat(legacySocket)
	if errNew == nil && errOld == nil {
		return "", errors.New("ERR_NEXPROXY_DUPLICATE_INSTANCE: both nexproxy.sock and legacy omnia.sock are active simultaneously")
	}
	if errNew == nil {
		return targetSocket, nil
	}
	if errOld == nil {
		return legacySocket, nil
	}
	return targetSocket, nil
}

// MigrateLegacyOmniaToNexProxy performs lossless, pre-backed-up, SHA256-verified data & config
// migration from legacy nexvia-omnia directories to unified NexProxy directories.
// On ANY error, partial target files are cleaned up and legacy directories remain untouched.
func MigrateLegacyOmniaToNexProxy(opts MigrationOptions) (*MigrationResult, error) {
	opts = defaultMigrationOptions(opts)
	now := time.Now().UTC().Format(time.RFC3339)

	// 1. Refuse dual active instances (D3 single-identity rule)
	if _, err := ResolveActiveProxySocket(opts.TargetSocket, opts.LegacySocket); err != nil {
		return nil, err
	}

	markerPath := filepath.Join(opts.TargetDataDir, ".migrated_from_omnia.json")
	if _, err := os.Stat(markerPath); err == nil {
		return &MigrationResult{
			Status:        "ALREADY_MIGRATED",
			FromAppID:     contract.LegacyOmniaAppID,
			ToAppID:       contract.NexProxyAppID,
			MigratedAtUTC: now,
		}, nil
	}

	hasLegacyData := dirHasFiles(opts.LegacyDataDir)
	hasLegacyCfg := dirHasFiles(opts.LegacyConfigDir)
	if !hasLegacyData && !hasLegacyCfg {
		_ = os.MkdirAll(opts.TargetDataDir, 0o750)
		_ = os.MkdirAll(opts.TargetConfigDir, 0o750)
		return &MigrationResult{
			Status:        "CLEAN_INSTALL",
			FromAppID:     contract.LegacyOmniaAppID,
			ToAppID:       contract.NexProxyAppID,
			MigratedAtUTC: now,
		}, nil
	}

	// 2. Mandatory pre-migration backup snapshot BEFORE writing to target
	bkpPath, bkpSHA, err := createPreMigrationSnapshot(opts.LegacyDataDir, opts.LegacyConfigDir, opts.BackupDir)
	if err != nil {
		return &MigrationResult{
			Status:                  "FAILED_PRESERVED_LEGACY",
			FromAppID:               contract.LegacyOmniaAppID,
			ToAppID:                 contract.NexProxyAppID,
			RollbackPreservedLegacy: true,
			MigratedAtUTC:           now,
		}, fmt.Errorf("pre-migration backup failed (legacy preserved): %w", err)
	}

	// 3. Verified copy with atomic cleanup on failure
	copiedPaths := []string{}
	copiedCount := 0
	cleanupPartial := func() {
		for _, p := range copiedPaths {
			_ = os.Remove(p)
		}
	}

	copyTree := func(srcRoot, dstRoot string) error {
		if !dirHasFiles(srcRoot) {
			return nil
		}
		return filepath.WalkDir(srcRoot, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
				return err
			}
			if opts.FaultInjectAfterFiles > 0 && copiedCount >= opts.FaultInjectAfterFiles {
				return errors.New("injected_migration_fault")
			}
			rel, err := filepath.Rel(srcRoot, p)
			if err != nil || strings.Contains(rel, "..") {
				return fmt.Errorf("unsafe path %q", rel)
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			srcSum := sha256.Sum256(raw)
			dst := filepath.Join(dstRoot, rel)
			if err := store.AtomicWriteFile(dst, raw, 0o600); err != nil {
				return err
			}
			// Read-back SHA256 verification
			verifyRaw, err := os.ReadFile(dst)
			if err != nil {
				return err
			}
			if sha256.Sum256(verifyRaw) != srcSum {
				return fmt.Errorf("sha256 verify mismatch on %s", dst)
			}
			copiedPaths = append(copiedPaths, dst)
			copiedCount++
			return nil
		})
	}

	if err := copyTree(opts.LegacyDataDir, opts.TargetDataDir); err != nil {
		cleanupPartial()
		return &MigrationResult{
			Status:                  "FAILED_PRESERVED_LEGACY",
			FromAppID:               contract.LegacyOmniaAppID,
			ToAppID:                 contract.NexProxyAppID,
			PreBackupPath:           bkpPath,
			PreBackupSHA256:         bkpSHA,
			RollbackPreservedLegacy: true,
			MigratedAtUTC:           now,
		}, fmt.Errorf("data migration failed (partial target cleaned, legacy preserved): %w", err)
	}
	if err := copyTree(opts.LegacyConfigDir, opts.TargetConfigDir); err != nil {
		cleanupPartial()
		return &MigrationResult{
			Status:                  "FAILED_PRESERVED_LEGACY",
			FromAppID:               contract.LegacyOmniaAppID,
			ToAppID:                 contract.NexProxyAppID,
			PreBackupPath:           bkpPath,
			PreBackupSHA256:         bkpSHA,
			RollbackPreservedLegacy: true,
			MigratedAtUTC:           now,
		}, fmt.Errorf("config migration failed (partial target cleaned, legacy preserved): %w", err)
	}

	res := &MigrationResult{
		Status:                  "MIGRATED",
		FromAppID:               contract.LegacyOmniaAppID,
		ToAppID:                 contract.NexProxyAppID,
		MigratedFiles:           copiedCount,
		PreBackupPath:           bkpPath,
		PreBackupSHA256:         bkpSHA,
		RollbackPreservedLegacy: true,
		MigratedAtUTC:           now,
	}
	markerRaw, _ := json.MarshalIndent(res, "", "  ")
	if err := store.AtomicWriteFile(markerPath, markerRaw, 0o600); err != nil {
		cleanupPartial()
		return nil, err
	}
	return res, nil
}

func dirHasFiles(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

func createPreMigrationSnapshot(legacyData, legacyCfg, backupDir string) (string, string, error) {
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	addTree := func(root, prefix string) error {
		if !dirHasFiles(root) {
			return nil
		}
		return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			hdr := &tar.Header{
				Name:     filepath.ToSlash(filepath.Join(prefix, rel)),
				Mode:     0o600,
				Size:     int64(len(raw)),
				Typeflag: tar.TypeReg,
				ModTime:  time.Now().UTC(),
			}
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			_, err = tw.Write(raw)
			return err
		})
	}
	if err := addTree(legacyData, "data"); err != nil {
		return "", "", err
	}
	if err := addTree(legacyCfg, "config"); err != nil {
		return "", "", err
	}
	if err := tw.Close(); err != nil {
		return "", "", err
	}
	if err := gzw.Close(); err != nil {
		return "", "", err
	}
	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	sha := hex.EncodeToString(sum[:])
	outPath := filepath.Join(backupDir, fmt.Sprintf("omnia-pre-migration-%s.tar.gz", time.Now().UTC().Format("20060102T150405Z")))
	if err := store.AtomicWriteFile(outPath, raw, 0o600); err != nil {
		return "", "", err
	}
	return outPath, sha, nil
}

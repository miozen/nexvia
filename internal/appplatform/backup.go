package appplatform

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/backup"
	"github.com/miozen/nexvia/internal/store"
)

// CreateAppBackup packs an app's isolated configDir and dataDir into an age-encrypted archive,
// strictly separated from the NexVia base system backup (D75 generalized).
func CreateAppBackup(appID, appVersion, configDir, dataDir, passphrase string) ([]byte, string, error) {
	if !reAppID.MatchString(appID) {
		return nil, "", verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id for backup")
	}
	files := map[string][]byte{}
	collectDir := func(root, prefix string) error {
		if root == "" {
			return nil
		}
		if _, err := os.Stat(root); err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil // Never pack symlinks
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			files[filepath.ToSlash(filepath.Join(prefix, rel))] = raw
			return nil
		})
	}
	if err := collectDir(configDir, "config"); err != nil {
		return nil, "", fmt.Errorf("collect app config: %w", err)
	}
	if err := collectDir(dataDir, "data"); err != nil {
		return nil, "", fmt.Errorf("collect app data: %w", err)
	}
	meta := map[string]string{
		"app_id":         appID,
		"app_version":    appVersion,
		"created_at_utc": time.Now().UTC().Format(time.RFC3339),
	}
	metaRaw, _ := json.MarshalIndent(meta, "", "  ")
	files["app_meta.json"] = metaRaw

	manifest := backup.Manifest{
		SchemaVersion:  1,
		CreatedAtUTC:   time.Now().UTC().Format(time.RFC3339),
		Scope:          "app:" + appID,
		SourceHostname: "nexvia-app-backup",
	}
	return backup.CreateEncryptedArchive(manifest, files, passphrase)
}

// RestoreAppBackup decrypts an age app backup, verifies Scope == "app:<appID>", safely extracts
// into a staging directory (anti-traversal/symlink defense), and atomically writes config & data.
func RestoreAppBackup(appID string, encrypted []byte, passphrase, targetConfigDir, targetDataDir string) (int, error) {
	if !reAppID.MatchString(appID) {
		return 0, verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id for restore")
	}
	rawTarGz, err := backup.DecryptArchive(encrypted, passphrase)
	if err != nil {
		return 0, err
	}
	stagingDir, err := os.MkdirTemp("", "nexvia-app-restore-*")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(stagingDir)

	man, _, err := backup.SafeExtractTarGz(rawTarGz, stagingDir)
	if err != nil {
		return 0, err
	}
	wantScope := "app:" + appID
	if man.Scope != wantScope {
		return 0, verr("ERR_BACKUP_SCOPE_MISMATCH", "scope", fmt.Sprintf("backup scope %q does not match app %q", man.Scope, wantScope))
	}

	restored := 0
	copyBack := func(srcSub, dstRoot string) error {
		srcDir := filepath.Join(stagingDir, srcSub)
		if _, err := os.Stat(srcDir); err != nil {
			return nil
		}
		return filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(srcDir, p)
			if err != nil {
				return err
			}
			if strings.Contains(rel, "..") {
				return fmt.Errorf("unsafe relative path %q", rel)
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if err := store.AtomicWriteFile(filepath.Join(dstRoot, rel), raw, 0o600); err != nil {
				return err
			}
			restored++
			return nil
		})
	}
	if err := copyBack("config", targetConfigDir); err != nil {
		return restored, err
	}
	if err := copyBack("data", targetDataDir); err != nil {
		return restored, err
	}
	return restored, nil
}

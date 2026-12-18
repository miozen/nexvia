// Package backup implements Nexvia's authenticated age-encrypted backup/restore
// (SYS-08), 7-copy retention, strict malicious tar.gz staging defense,
// heterogeneous NIC rebinding (eth0..3 -> enp1s0..4), base-first restore order,
// and D75 independent component backup boundary.
package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/store"
)

const (
	MaxRetentionCopies = 7
	MaxEncryptedBytes  = 65 * 1024 * 1024
	MaxArchiveBytes    = 64 * 1024 * 1024 // 64 MiB safety cap for config backups
	MaxEntryCount      = 2048
)

// Manifest is stored inside every Nexvia base backup archive as manifest.json.
type Manifest struct {
	SchemaVersion      int               `json:"schema_version"`
	CreatedAtUTC       string            `json:"created_at_utc"`
	Scope              string            `json:"scope"` // "base" (D75: excludes optional components)
	SourceHostname     string            `json:"source_hostname"`
	NICRoles           map[string]string `json:"nic_roles"` // logical role -> source NIC (e.g. wan1 -> eth0)
	OptionalComponents []string          `json:"optional_components_excluded"`
}

// LoadBaseConfig verifies the manifest, configuration, and the matching
// verified recovery artifact when present in the archive.
func LoadBaseConfig(manifest Manifest, dir string) (domain.BaseConfig, error) {
	var cfg domain.BaseConfig
	if manifest.Scope != "base" || manifest.SchemaVersion != 1 {
		return cfg, errors.New("unsupported base backup scope or schema")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "base_config.json"))
	if err != nil {
		return cfg, fmt.Errorf("backup missing base_config.json: %w", err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, err
	}
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	art := store.ArtifactStore{Dir: dir}
	if _, err := os.Stat(art.LastGoodPath()); err == nil {
		env, err := art.LoadVerifiedLastGood()
		if err != nil {
			return cfg, err
		}
		actual, err := json.Marshal(cfg)
		if err != nil {
			return cfg, err
		}
		verified, err := json.Marshal(env.Config)
		if err != nil {
			return cfg, err
		}
		if !bytes.Equal(actual, verified) || cfg.Version != env.Version {
			return cfg, errors.New("backup base configuration and last-good differ")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return cfg, err
	}
	return cfg, nil
}

// CreateEncryptedArchive packs files (relative path -> content) into a gzip tar
// and encrypts it with age scrypt passphrase authentication.
func CreateEncryptedArchive(manifest Manifest, files map[string][]byte, passphrase string) ([]byte, string, error) {
	if len(passphrase) < 8 {
		return nil, "", errors.New("SYS-08: backup passphrase must be at least 8 characters")
	}
	if manifest.Scope == "" {
		manifest.Scope = "base"
	}
	if manifest.SchemaVersion == 0 {
		manifest.SchemaVersion = 1
	}
	if manifest.CreatedAtUTC == "" {
		manifest.CreatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	}

	var tarBuf bytes.Buffer
	gzw := gzip.NewWriter(&tarBuf)
	tw := tar.NewWriter(gzw)

	mBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, "", err
	}
	all := make(map[string][]byte, len(files)+1)
	for k, v := range files {
		if err := validateRelPath(k); err != nil {
			return nil, "", err
		}
		// D75 boundary (generalized in APP-02): base backup must not bundle optional component/app runtime data.
		if manifest.Scope == "base" && (strings.HasPrefix(k, "components/omnia/") ||
			strings.HasPrefix(k, "var/lib/nexvia-omnia/") ||
			strings.HasPrefix(k, "var/lib/nexvia/apps/") ||
			strings.HasPrefix(k, "etc/nexvia/apps/")) {
			return nil, "", fmt.Errorf("D75: base backup must not embed independent optional app path %q", k)
		}
		all[k] = v
	}
	all["manifest.json"] = mBytes

	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, name := range keys {
		data := all[name]
		hdr := &tar.Header{
			Name:     name,
			Mode:     0o600,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
			ModTime:  time.Now().UTC(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, "", err
		}
		if _, err := tw.Write(data); err != nil {
			return nil, "", err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, "", err
	}
	if err := gzw.Close(); err != nil {
		return nil, "", err
	}

	recipient, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, "", err
	}
	var encBuf bytes.Buffer
	w, err := age.Encrypt(&encBuf, recipient)
	if err != nil {
		return nil, "", err
	}
	if _, err := w.Write(tarBuf.Bytes()); err != nil {
		return nil, "", err
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}

	out := encBuf.Bytes()
	sum := sha256.Sum256(out)
	return out, hex.EncodeToString(sum[:]), nil
}

// DecryptArchive decrypts an age scrypt-encrypted backup payload.
func DecryptArchive(encrypted []byte, passphrase string) ([]byte, error) {
	id, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, err
	}
	r, err := age.Decrypt(bytes.NewReader(encrypted), id)
	if err != nil {
		return nil, fmt.Errorf("SYS-08: age decrypt failed (wrong passphrase or tampered archive): %w", err)
	}
	raw, err := io.ReadAll(io.LimitReader(r, MaxArchiveBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxArchiveBytes {
		return nil, errors.New("SYS-08: decrypted archive exceeds size cap")
	}
	return raw, nil
}

// SafeExtractTarGz validates every tar entry before extracting into stagingDir.
// Strictly rejects ../ traversal, absolute paths, symlinks, hardlinks, FIFOs,
// and device nodes so malicious archives cannot escape stagingDir.
func SafeExtractTarGz(tgz []byte, stagingDir string) (Manifest, map[string]string, error) {
	gzr, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("invalid gzip: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	absStage, err := filepath.Abs(stagingDir)
	if err != nil {
		return Manifest{}, nil, err
	}
	if err := os.MkdirAll(absStage, 0o700); err != nil {
		return Manifest{}, nil, err
	}

	extracted := make(map[string]string)
	var totalBytes int64
	count := 0

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, nil, fmt.Errorf("corrupt tar stream: %w", err)
		}
		count++
		if count > MaxEntryCount {
			return Manifest{}, nil, errors.New("SYS-08: archive entry count exceeds limit")
		}

		switch hdr.Typeflag {
		case tar.TypeReg, tar.TypeRegA:
			// allowed
		case tar.TypeDir:
			if err := validateRelPath(hdr.Name); err != nil {
				return Manifest{}, nil, err
			}
			continue
		case tar.TypeSymlink, tar.TypeLink, tar.TypeChar, tar.TypeBlock, tar.TypeFifo:
			return Manifest{}, nil, fmt.Errorf("SYS-08: forbidden tar entry type %q for %q", string(hdr.Typeflag), hdr.Name)
		default:
			return Manifest{}, nil, fmt.Errorf("SYS-08: unsupported tar entry type %d for %q", hdr.Typeflag, hdr.Name)
		}

		if err := validateRelPath(hdr.Name); err != nil {
			return Manifest{}, nil, err
		}
		dest := filepath.Clean(filepath.Join(absStage, hdr.Name))
		if !strings.HasPrefix(dest, absStage+string(os.PathSeparator)) {
			return Manifest{}, nil, fmt.Errorf("SYS-08: path escape blocked for %q", hdr.Name)
		}
		if hdr.Size < 0 || totalBytes+hdr.Size > MaxArchiveBytes {
			return Manifest{}, nil, errors.New("SYS-08: archive unpacked size exceeds safety limit")
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
			return Manifest{}, nil, err
		}
		f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return Manifest{}, nil, err
		}
		n, copyErr := io.Copy(f, io.LimitReader(tr, hdr.Size+1))
		closeErr := f.Close()
		if copyErr != nil {
			return Manifest{}, nil, copyErr
		}
		if closeErr != nil {
			return Manifest{}, nil, closeErr
		}
		if n != hdr.Size {
			return Manifest{}, nil, fmt.Errorf("SYS-08: truncated entry %q", hdr.Name)
		}
		totalBytes += n
		extracted[hdr.Name] = dest
	}

	mPath, ok := extracted["manifest.json"]
	if !ok {
		return Manifest{}, nil, errors.New("SYS-08: backup archive missing manifest.json")
	}
	rawM, err := os.ReadFile(mPath)
	if err != nil {
		return Manifest{}, nil, err
	}
	var m Manifest
	if err := json.Unmarshal(rawM, &m); err != nil {
		return Manifest{}, nil, fmt.Errorf("invalid manifest.json: %w", err)
	}
	return m, extracted, nil
}

func validateRelPath(p string) error {
	if p == "" {
		return errors.New("empty path")
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") {
		return fmt.Errorf("SYS-08: absolute path rejected: %q", p)
	}
	clean := filepath.ToSlash(filepath.Clean(p))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return fmt.Errorf("SYS-08: path traversal rejected: %q", p)
	}
	return nil
}

// RebindHeterogeneousNICs maps source NIC roles (e.g. eth0..eth3) to target host
// NICs (e.g. enp1s0..enp4s0) for cross-machine restore (SYS-08), ensuring every
// required role maps to a unique existing target NIC.
func RebindHeterogeneousNICs(sourceRoles map[string]string, targetNICs []string, explicitMap map[string]string) (map[string]string, error) {
	avail := make(map[string]bool, len(targetNICs))
	for _, n := range targetNICs {
		avail[n] = true
	}
	used := make(map[string]bool)
	rebound := make(map[string]string, len(sourceRoles))

	roles := make([]string, 0, len(sourceRoles))
	for r := range sourceRoles {
		roles = append(roles, r)
	}
	sort.Strings(roles)

	for _, role := range roles {
		src := sourceRoles[role]
		dst := src
		if mapped, ok := explicitMap[src]; ok && mapped != "" {
			dst = mapped
		} else if mappedByRole, ok := explicitMap[role]; ok && mappedByRole != "" {
			dst = mappedByRole
		}
		if !avail[dst] {
			return nil, fmt.Errorf("SYS-08: target NIC %q for role %q not found on host", dst, role)
		}
		if used[dst] {
			return nil, fmt.Errorf("SYS-08: duplicate target NIC %q assignment for role %q", dst, role)
		}
		used[dst] = true
		rebound[role] = dst
	}
	return rebound, nil
}

// ReadEncrypted returns only a regular, bounded archive from the managed repository.
func (s RetentionStore) ReadEncrypted(name string) ([]byte, error) {
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, "\\/\r\n") || strings.Contains(name, "..") || !strings.HasSuffix(name, ".age") {
		return nil, errors.New("invalid backup name")
	}
	path := filepath.Join(s.Dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxEncryptedBytes {
		return nil, errors.New("invalid or oversized backup archive")
	}
	return os.ReadFile(path)
}

// RetentionStore keeps at most MaxRetentionCopies (7) verified backups and
// preserves all existing copies if a new write fails (SYS-08).
type RetentionStore struct {
	Dir string
}

func (s RetentionStore) SaveWithRetention(name string, encrypted []byte) (string, error) {
	if len(encrypted) == 0 {
		return "", errors.New("empty backup payload")
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", err
	}
	finalPath := filepath.Join(s.Dir, name)
	if err := store.AtomicWriteFile(finalPath, encrypted, 0o600); err != nil {
		return "", err
	}

	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return finalPath, nil
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".age") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > MaxRetentionCopies {
		_ = os.Remove(filepath.Join(s.Dir, names[0]))
		names = names[1:]
	}
	return finalPath, nil
}

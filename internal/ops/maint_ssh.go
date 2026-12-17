package ops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

const DefaultMaintUser = "nexvia-maint"

var validMaintUserRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{2,24}$`)

// SSHKeySummary provides safe read-only metadata for a configured OpenSSH public key (AUD-FIELD-002).
type SSHKeySummary struct {
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"` // SHA256:<base64>
	Comment     string `json:"comment,omitempty"`
	Raw         string `json:"raw"`
}

// MaintSSHConfig models the independent Debian maintenance account & on-demand SSH policy (SYS-09 / D82 / AUD-FIELD-002).
// Web administrators and Debian maintenance accounts are strictly separated.
// Supports both OpenSSH public-key authentication and password authentication (independently configurable).
type MaintSSHConfig struct {
	Enabled             bool            `json:"enabled"`
	Username            string          `json:"username"`
	PubkeyAuthEnabled   bool            `json:"pubkey_auth_enabled"`
	PasswordAuthEnabled bool            `json:"password_auth_enabled"`
	PasswordSet         bool            `json:"password_set"`
	NewPassword         string          `json:"new_password,omitempty"` // Write-only; NEVER persisted or returned
	AuthorizedKeys      []string        `json:"authorized_keys"`
	KeyFingerprints     []SSHKeySummary `json:"key_fingerprints,omitempty"`
	SudoEnabled         bool            `json:"sudo_enabled"`
	ListenLANOnly       bool            `json:"listen_lan_only"`
	ServiceStatus       string          `json:"service_status,omitempty"`
	UpdatedAt           string          `json:"updated_at,omitempty"`
}

// MaintSSHPaths allows overriding system paths in isolated unit tests.
type MaintSSHPaths struct {
	StateFile     string
	SSHDropInFile string
	SudoersFile   string
	HomeBaseDir   string
}

func DefaultMaintSSHPaths() MaintSSHPaths {
	return MaintSSHPaths{
		StateFile:     "/var/lib/nexvia/maint_ssh.json",
		SSHDropInFile: "/etc/ssh/sshd_config.d/90-nexvia-maint.conf",
		SudoersFile:   "/etc/sudoers.d/90-nexvia-maint",
		HomeBaseDir:   "/home",
	}
}

var allowedKeyTypes = map[string]bool{
	"ssh-ed25519":                        true,
	"ssh-rsa":                            true,
	"ecdsa-sha2-nistp256":                true,
	"ecdsa-sha2-nistp384":                true,
	"ecdsa-sha2-nistp521":                true,
	"sk-ssh-ed25519@openssh.com":         true,
	"sk-ecdsa-sha2-nistp256@openssh.com": true,
}

// ParseSSHPublicKey validates a single-line OpenSSH public key and computes its SHA256 fingerprint.
func ParseSSHPublicKey(raw string) (SSHKeySummary, error) {
	k := strings.TrimSpace(raw)
	if k == "" {
		return SSHKeySummary{}, errors.New("empty SSH public key")
	}
	if strings.ContainsAny(k, "\r\n") {
		return SSHKeySummary{}, errors.New("authorized key must be single-line")
	}
	if strings.Contains(k, "PRIVATE KEY") {
		return SSHKeySummary{}, errors.New("refusing private key material; upload OpenSSH public key only")
	}
	fields := strings.Fields(k)
	if len(fields) < 2 {
		return SSHKeySummary{}, fmt.Errorf("invalid SSH public key format (expected '<type> <base64> [comment]'): %q", k)
	}
	keyType := fields[0]
	if !allowedKeyTypes[keyType] {
		return SSHKeySummary{}, fmt.Errorf("unsupported SSH public key type %q", keyType)
	}
	blob, err := base64.StdEncoding.DecodeString(fields[1])
	if err != nil || len(blob) < 16 {
		return SSHKeySummary{}, fmt.Errorf("invalid base64 SSH public key payload for type %q", keyType)
	}
	sum := sha256.Sum256(blob)
	fp := "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
	comment := ""
	if len(fields) >= 3 {
		comment = strings.Join(fields[2:], " ")
	}
	return SSHKeySummary{
		Type:        keyType,
		Fingerprint: fp,
		Comment:     comment,
		Raw:         k,
	}, nil
}

func ValidateMaintSSHConfig(cfg *MaintSSHConfig) error {
	if cfg.Username == "" {
		cfg.Username = DefaultMaintUser
	}
	if cfg.Username == "root" || cfg.Username == "nexvia" || !validMaintUserRe.MatchString(cfg.Username) {
		return fmt.Errorf("invalid Debian maintenance username %q (must be dedicated non-root account)", cfg.Username)
	}
	// Default PubkeyAuthEnabled=true when neither flag is explicitly set and keys exist
	if !cfg.PubkeyAuthEnabled && !cfg.PasswordAuthEnabled && len(cfg.AuthorizedKeys) > 0 {
		cfg.PubkeyAuthEnabled = true
	}

	cleaned := make([]string, 0, len(cfg.AuthorizedKeys))
	summaries := make([]SSHKeySummary, 0, len(cfg.AuthorizedKeys))
	seenFP := map[string]bool{}
	for _, raw := range cfg.AuthorizedKeys {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		s, err := ParseSSHPublicKey(raw)
		if err != nil {
			return err
		}
		if seenFP[s.Fingerprint] {
			continue // Deduplicate identical keys cleanly
		}
		seenFP[s.Fingerprint] = true
		cleaned = append(cleaned, s.Raw)
		summaries = append(summaries, s)
	}
	cfg.AuthorizedKeys = cleaned
	cfg.KeyFingerprints = summaries

	if cfg.NewPassword != "" && len(cfg.NewPassword) < 10 {
		return errors.New("maintenance account password must be at least 10 characters")
	}

	if cfg.Enabled {
		hasPubkey := cfg.PubkeyAuthEnabled && len(cfg.AuthorizedKeys) > 0
		hasPassword := cfg.PasswordAuthEnabled && (cfg.PasswordSet || cfg.NewPassword != "")
		if !hasPubkey && !hasPassword {
			return errors.New("enabling Debian maintenance SSH requires at least one enabled authentication method: either >=1 SSH public key (with pubkey auth enabled) or a configured maintenance password (with password auth enabled)")
		}
	}
	return nil
}

func LoadMaintSSHConfig(paths MaintSSHPaths) MaintSSHConfig {
	def := MaintSSHConfig{
		Enabled:             false,
		Username:            DefaultMaintUser,
		PubkeyAuthEnabled:   true,
		PasswordAuthEnabled: false,
		ListenLANOnly:       true,
	}
	raw, err := os.ReadFile(paths.StateFile)
	if err != nil {
		return def
	}
	var cfg MaintSSHConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return def
	}
	if cfg.Username == "" {
		cfg.Username = DefaultMaintUser
	}
	cfg.NewPassword = "" // Never expose password
	// Recompute fingerprints on load
	summaries := make([]SSHKeySummary, 0, len(cfg.AuthorizedKeys))
	for _, k := range cfg.AuthorizedKeys {
		if s, err := ParseSSHPublicKey(k); err == nil {
			summaries = append(summaries, s)
		}
	}
	cfg.KeyFingerprints = summaries
	return cfg
}

// RenderSSHDDropIn generates the hardened OpenSSH drop-in config (AUD-FIELD-002).
// Always enforces PermitRootLogin no and PermitEmptyPasswords no.
func RenderSSHDDropIn(cfg MaintSSHConfig) string {
	pwAuth := "no"
	if cfg.PasswordAuthEnabled {
		pwAuth = "yes"
	}
	pkAuth := "no"
	if cfg.PubkeyAuthEnabled {
		pkAuth = "yes"
	}
	return fmt.Sprintf(
		"# Managed by NexVia SYS-09 (D82 / AUD-FIELD-002 independent Debian maintenance account)\n"+
			"PermitRootLogin no\n"+
			"PermitEmptyPasswords no\n"+
			"PasswordAuthentication %s\n"+
			"KbdInteractiveAuthentication no\n"+
			"PubkeyAuthentication %s\n"+
			"AllowUsers %s\n",
		pwAuth,
		pkAuth,
		cfg.Username,
	)
}

// ApplyMaintSSH persists and (when applySystem=true) enforces the independent Debian
// maintenance account, dual pubkey/password SSH config with `sshd -t` preflight & rollback,
// atomic authorized_keys persistence (preserved even when SSH is toggled off), and optional sudoers.
func ApplyMaintSSH(ctx context.Context, paths MaintSSHPaths, cfg MaintSSHConfig, applySystem bool) (MaintSSHConfig, error) {
	prev := LoadMaintSSHConfig(paths)
	if !cfg.PasswordSet && prev.PasswordSet {
		cfg.PasswordSet = true
	}
	if err := ValidateMaintSSHConfig(&cfg); err != nil {
		return MaintSSHConfig{}, err
	}
	newPass := cfg.NewPassword
	cfg.NewPassword = "" // Never persist plaintext password to JSON!
	if newPass != "" {
		cfg.PasswordSet = true
	}
	cfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	// Always ensure maintenance user home & authorized_keys are written atomically when keys exist
	// (fixes AUD-FIELD-002 bug where saving keys while SSH was disabled wiped authorized_keys).
	if applySystem {
		if err := exec.CommandContext(ctx, "id", cfg.Username).Run(); err != nil {
			if out, err := exec.CommandContext(ctx, "useradd", "-m", "-s", "/bin/bash", cfg.Username).CombinedOutput(); err != nil {
				return MaintSSHConfig{}, fmt.Errorf("create maintenance user %s: %w: %s", cfg.Username, err, strings.TrimSpace(string(out)))
			}
		}
		if newPass != "" {
			chCmd := exec.CommandContext(ctx, "chpasswd")
			chCmd.Stdin = bytes.NewBufferString(fmt.Sprintf("%s:%s\n", cfg.Username, newPass))
			if out, err := chCmd.CombinedOutput(); err != nil {
				return MaintSSHConfig{}, fmt.Errorf("set maintenance password for %s: %w: %s", cfg.Username, err, strings.TrimSpace(string(out)))
			}
		} else if cfg.Enabled && !cfg.PasswordAuthEnabled && !cfg.PasswordSet {
			// Unlock account expiry (-e "") and shadow lock (-p '*') for pubkey-only login
			_ = exec.CommandContext(ctx, "usermod", "-p", "*", "-e", "", "-s", "/bin/bash", cfg.Username).Run()
		}
	}

	sshDir := filepath.Join(paths.HomeBaseDir, cfg.Username, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		return MaintSSHConfig{}, fmt.Errorf("create .ssh dir: %w", err)
	}
	_ = os.Chmod(sshDir, 0o700)
	akPath := filepath.Join(sshDir, "authorized_keys")
	if len(cfg.AuthorizedKeys) > 0 {
		akBody := strings.Join(cfg.AuthorizedKeys, "\n") + "\n"
		if err := store.AtomicWriteFile(akPath, []byte(akBody), 0o600); err != nil {
			return MaintSSHConfig{}, fmt.Errorf("write authorized_keys: %w", err)
		}
	} else {
		_ = os.Remove(akPath)
	}
	if applySystem {
		if out, err := exec.CommandContext(ctx, "chown", "-R", cfg.Username+":"+cfg.Username, sshDir).CombinedOutput(); err != nil {
			return MaintSSHConfig{}, fmt.Errorf("chown %s: %w: %s", sshDir, err, strings.TrimSpace(string(out)))
		}
	}

	if cfg.Enabled {
		if applySystem {
			// Ensure openssh-server is installed; report clear error instead of silently ignoring!
			if _, err := exec.LookPath("sshd"); err != nil {
				if _, statErr := os.Stat("/etc/apt/sources.list.d/nexvia-offline.list"); statErr == nil {
					if out, aptErr := exec.CommandContext(ctx, "apt-get", "-o", "Dir::Etc::sourcelist=/etc/apt/sources.list.d/nexvia-offline.list", "-o", "Dir::Etc::sourceparts=-", "install", "-y", "--no-install-recommends", "openssh-server").CombinedOutput(); aptErr != nil {
						return MaintSSHConfig{}, fmt.Errorf("openssh-server offline install failed: %w: %s", aptErr, strings.TrimSpace(string(out)))
					}
				}
				if _, err := exec.LookPath("sshd"); err != nil {
					return MaintSSHConfig{}, errors.New("openssh-server (sshd) is not installed on host; please install openssh-server before enabling SSH")
				}
			}
			_ = exec.CommandContext(ctx, "usermod", "-e", "", "-s", "/bin/bash", cfg.Username).Run()
		}

		// Save previous drop-in for atomic rollback if `sshd -t` fails
		prevDropIn, hadPrevDropIn := readFileIfExists(paths.SSHDropInFile)
		sshdConf := RenderSSHDDropIn(cfg)
		if err := os.MkdirAll(filepath.Dir(paths.SSHDropInFile), 0o755); err != nil {
			return MaintSSHConfig{}, err
		}
		if err := store.AtomicWriteFile(paths.SSHDropInFile, []byte(sshdConf), 0o644); err != nil {
			return MaintSSHConfig{}, err
		}

		if applySystem {
			_ = os.MkdirAll("/run/sshd", 0o755)
			ensureSSHHostKeys(ctx)
			// Mandatory `sshd -t` preflight check with automatic rollback on failure (AUD-FIELD-002)
			if sshdBin, err := exec.LookPath("sshd"); err == nil {
				if out, err := exec.CommandContext(ctx, sshdBin, "-t").CombinedOutput(); err != nil {
					if hadPrevDropIn {
						_ = store.AtomicWriteFile(paths.SSHDropInFile, prevDropIn, 0o644)
					} else {
						_ = os.Remove(paths.SSHDropInFile)
					}
					return MaintSSHConfig{}, fmt.Errorf("sshd -t validation failed (rolled back previous config): %w: %s", err, strings.TrimSpace(string(out)))
				}
			}
		}

		if cfg.SudoEnabled {
			if err := os.MkdirAll(filepath.Dir(paths.SudoersFile), 0o750); err != nil {
				return MaintSSHConfig{}, err
			}
			sudoLine := fmt.Sprintf("# Managed by NexVia SYS-09 (on-demand maintenance sudo)\n%s ALL=(ALL) NOPASSWD: ALL\n", cfg.Username)
			if err := store.AtomicWriteFile(paths.SudoersFile, []byte(sudoLine), 0o440); err != nil {
				return MaintSSHConfig{}, err
			}
			if applySystem {
				if visudo, err := exec.LookPath("visudo"); err == nil {
					if out, err := exec.CommandContext(ctx, visudo, "-cf", paths.SudoersFile).CombinedOutput(); err != nil {
						_ = os.Remove(paths.SudoersFile)
						return MaintSSHConfig{}, fmt.Errorf("visudo validation failed: %w: %s", err, strings.TrimSpace(string(out)))
					}
				}
			}
		} else {
			_ = os.Remove(paths.SudoersFile)
		}

		if applySystem {
			if _, err := os.Stat("/run/systemd/system"); err == nil {
				_ = exec.CommandContext(ctx, "systemctl", "disable", "--now", "ssh.socket").Run()
				if out, err := exec.CommandContext(ctx, "systemctl", "enable", "--now", "ssh.service").CombinedOutput(); err != nil {
					return MaintSSHConfig{}, fmt.Errorf("enable ssh.service: %w: %s", err, strings.TrimSpace(string(out)))
				}
				_ = exec.CommandContext(ctx, "systemctl", "reload-or-restart", "ssh.service").Run()
			}
			cfg.ServiceStatus = probeSSHServiceStatus(ctx)
		}
	} else {
		// Disable SSH service and remove sshd drop-in / sudoers, while PRESERVING saved keys in state & authorized_keys
		if applySystem {
			if _, err := os.Stat("/run/systemd/system"); err == nil {
				_ = exec.CommandContext(ctx, "systemctl", "disable", "--now", "ssh.service", "ssh.socket").Run()
			}
		}
		_ = os.Remove(paths.SudoersFile)
		_ = os.Remove(paths.SSHDropInFile)
		cfg.ServiceStatus = "inactive"
	}

	stateRaw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return MaintSSHConfig{}, err
	}
	if err := store.AtomicWriteFile(paths.StateFile, stateRaw, 0o600); err != nil {
		return MaintSSHConfig{}, err
	}
	return cfg, nil
}

func readFileIfExists(p string) ([]byte, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	return b, true
}

func ensureSSHHostKeys(ctx context.Context) {
	if fi, err := os.Stat("/etc/ssh/ssh_host_ed25519_key"); err != nil || fi.Size() == 0 {
		if matches, _ := filepath.Glob("/etc/ssh/ssh_host_*_key*"); len(matches) > 0 {
			for _, m := range matches {
				if mfi, merr := os.Stat(m); merr == nil && mfi.Size() == 0 {
					_ = os.Remove(m)
				}
			}
		}
		if kg, err := exec.LookPath("ssh-keygen"); err == nil {
			_ = exec.CommandContext(ctx, kg, "-A").Run()
		}
	}
}

func probeSSHServiceStatus(ctx context.Context) string {
	if _, err := exec.LookPath("sshd"); err != nil {
		return "not_installed"
	}
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		out, err := exec.CommandContext(ctx, "systemctl", "is-active", "ssh.service").CombinedOutput()
		if err == nil {
			return strings.TrimSpace(string(out))
		}
		return strings.TrimSpace(string(out))
	}
	return "unknown"
}

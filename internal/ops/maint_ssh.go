package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
	"golang.org/x/crypto/ssh"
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
		SSHDropInFile: "/etc/ssh/sshd_config.d/00-nexvia-maint.conf",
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
	key, comment, options, rest, err := ssh.ParseAuthorizedKey([]byte(k))
	if err != nil || len(options) != 0 || len(bytes.TrimSpace(rest)) != 0 || key.Type() != keyType {
		return SSHKeySummary{}, fmt.Errorf("invalid OpenSSH public key for type %q", keyType)
	}
	fp := ssh.FingerprintSHA256(key)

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

	if cfg.NewPassword != "" && (len(cfg.NewPassword) < 10 || strings.ContainsAny(cfg.NewPassword, "\r\n\x00")) {
		return errors.New("maintenance account password must be at least 10 characters and contain no line breaks or NUL")
	}

	cfg.ListenLANOnly = true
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
func RenderSSHDDropIn(cfg MaintSSHConfig, authorizedKeys string) string {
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
			"AuthorizedKeysFile %s\n"+
			"AllowUsers %s\n",
		pwAuth,
		pkAuth,
		authorizedKeys,
		cfg.Username,
	)
}

// ApplyMaintSSH persists and (when applySystem=true) enforces the independent Debian
// maintenance account, dual pubkey/password SSH config with `sshd -t` preflight & rollback,
// atomic authorized_keys persistence (preserved even when SSH is toggled off), and optional sudoers.
func ApplyMaintSSH(ctx context.Context, paths MaintSSHPaths, cfg MaintSSHConfig, applySystem bool) (result MaintSSHConfig, retErr error) {
	prev := LoadMaintSSHConfig(paths)
	if cfg.Username == "" {
		cfg.Username = DefaultMaintUser
	}
	if _, err := os.Stat(paths.StateFile); err == nil && cfg.Username != prev.Username {
		return MaintSSHConfig{}, errors.New("maintenance account name is fixed after its initial configuration")
	}
	cfg.PasswordSet = prev.Username == cfg.Username && prev.PasswordSet
	if err := ValidateMaintSSHConfig(&cfg); err != nil {
		return MaintSSHConfig{}, err
	}
	newPass := cfg.NewPassword
	cfg.NewPassword = "" // Never persist plaintext password to JSON!
	if newPass != "" {
		cfg.PasswordSet = true
	}
	cfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if applySystem {
		// A Linux account that was not created for NexVia must never be adopted.
		if out, err := exec.CommandContext(ctx, "getent", "passwd", cfg.Username).Output(); err == nil {
			fields := strings.Split(strings.TrimSpace(string(out)), ":")
			if len(fields) != 7 {
				return MaintSSHConfig{}, errors.New("invalid maintenance account record")
			}
			uid, uidErr := strconv.Atoi(fields[2])
			_, priorErr := os.Stat(paths.StateFile)
			owned := fields[4] == "NexVia maintenance account" || (priorErr == nil && prev.Username == cfg.Username)
			if uidErr != nil || uid < 1000 || fields[5] != filepath.Join(paths.HomeBaseDir, cfg.Username) || !owned {
				return MaintSSHConfig{}, errors.New("refusing to adopt an existing non-maintenance Linux account")
			}
		}
	}

	// Write and check the native OpenSSH configuration before modifying account credentials.
	previousDrop, hadDrop := readFileIfExists(paths.SSHDropInFile)
	legacyPath := filepath.Join(filepath.Dir(paths.SSHDropInFile), "90-nexvia-maint.conf")
	legacyDrop, hadLegacy := readFileIfExists(legacyPath)
	hadLegacy = legacyPath != paths.SSHDropInFile && hadLegacy && bytes.Contains(legacyDrop, []byte("Managed by NexVia SYS-09"))
	keyPath := filepath.Join(filepath.Dir(paths.SSHDropInFile), "nexvia-maint.keys")
	previousKeys, hadKeys := readFileIfExists(keyPath)
	previousSudo, hadSudo := readFileIfExists(paths.SudoersFile)
	previousState, hadState := readFileIfExists(paths.StateFile)
	var oldShadow string
	var passwordChanged, resourcesChanged, serviceChanged bool
	var oldServiceActive, oldSocketActive, oldServiceEnabled, oldSocketEnabled bool
	if applySystem {
		if raw, err := exec.CommandContext(ctx, "getent", "shadow", cfg.Username).Output(); err == nil {
			fields := strings.Split(strings.TrimSpace(string(raw)), ":")
			if len(fields) >= 2 {
				oldShadow = fields[1]
			}
		}
		oldServiceActive = exec.CommandContext(ctx, "systemctl", "is-active", "--quiet", "ssh.service").Run() == nil
		oldSocketActive = exec.CommandContext(ctx, "systemctl", "is-active", "--quiet", "ssh.socket").Run() == nil
		oldServiceEnabled = exec.CommandContext(ctx, "systemctl", "is-enabled", "--quiet", "ssh.service").Run() == nil
		oldSocketEnabled = exec.CommandContext(ctx, "systemctl", "is-enabled", "--quiet", "ssh.socket").Run() == nil
	}
	defer func() {
		if retErr == nil {
			return
		}
		retErr = errors.Join(retErr, restoreMaintFile(paths.SSHDropInFile, previousDrop, hadDrop, 0o644))
		if hadLegacy {
			retErr = errors.Join(retErr, restoreMaintFile(legacyPath, legacyDrop, true, 0o644))
		}
		if resourcesChanged {
			retErr = errors.Join(retErr, restoreMaintFile(keyPath, previousKeys, hadKeys, 0o644), restoreMaintFile(paths.SudoersFile, previousSudo, hadSudo, 0o440), restoreMaintFile(paths.StateFile, previousState, hadState, 0o600))
		}
		if applySystem && (passwordChanged || serviceChanged) {
			rollbackCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if passwordChanged {
				if oldShadow == "" {
					oldShadow = "!"
				}
				chCmd := exec.CommandContext(rollbackCtx, "chpasswd", "-e")
				chCmd.Stdin = strings.NewReader(cfg.Username + ":" + oldShadow + "\n")
				retErr = errors.Join(retErr, chCmd.Run())
			}
			if serviceChanged {
				for _, unit := range []struct {
					name            string
					active, enabled bool
				}{{"ssh.service", oldServiceActive, oldServiceEnabled}, {"ssh.socket", oldSocketActive, oldSocketEnabled}} {
					enable := "disable"
					if unit.enabled {
						enable = "enable"
					}
					retErr = errors.Join(retErr, exec.CommandContext(rollbackCtx, "systemctl", enable, unit.name).Run())
					action := "stop"
					if unit.active {
						action = "reload-or-restart"
					}
					retErr = errors.Join(retErr, exec.CommandContext(rollbackCtx, "systemctl", action, unit.name).Run())
				}
			}
		}
	}()

	if cfg.Enabled {
		if err := os.MkdirAll(filepath.Dir(paths.SSHDropInFile), 0o755); err != nil {
			return MaintSSHConfig{}, err
		}
		if err := store.AtomicWriteFile(paths.SSHDropInFile, []byte(RenderSSHDDropIn(cfg, keyPath)), 0o644); err != nil {
			return MaintSSHConfig{}, err
		}
		if hadLegacy {
			if err := os.Remove(legacyPath); err != nil {
				return MaintSSHConfig{}, err
			}
		}
		if applySystem {
			if err := ensureMaintSSHD(ctx); err != nil {
				return MaintSSHConfig{}, err
			}
			if err := checkMaintSSHD(ctx, cfg); err != nil {
				return MaintSSHConfig{}, err
			}
		}
	}
	if applySystem {
		if err := exec.CommandContext(ctx, "id", cfg.Username).Run(); err != nil {
			if out, err := exec.CommandContext(ctx, "useradd", "-m", "-c", "NexVia maintenance account", "-s", "/bin/bash", cfg.Username).CombinedOutput(); err != nil {
				return MaintSSHConfig{}, fmt.Errorf("create maintenance user %s: %w: %s", cfg.Username, err, strings.TrimSpace(string(out)))
			}
		}
		if newPass != "" {
			passwordChanged = true
			chCmd := exec.CommandContext(ctx, "chpasswd")
			chCmd.Stdin = bytes.NewBufferString(fmt.Sprintf("%s:%s\n", cfg.Username, newPass))
			if out, err := chCmd.CombinedOutput(); err != nil {
				return MaintSSHConfig{}, fmt.Errorf("set maintenance password for %s: %w: %s", cfg.Username, err, strings.TrimSpace(string(out)))
			}
		} else if cfg.Enabled && !cfg.PasswordAuthEnabled && !cfg.PasswordSet {
			passwordChanged = true
			if out, err := exec.CommandContext(ctx, "usermod", "-p", "*", cfg.Username).CombinedOutput(); err != nil {
				return MaintSSHConfig{}, fmt.Errorf("prepare maintenance account: %w: %s", err, out)
			}
		}
	}

	// Public keys are owned exclusively by the privileged management service.
	// The maintenance shell cannot change its own authorized key list or redirect
	// privileged writes through a user-owned home directory.
	resourcesChanged = true
	if len(cfg.AuthorizedKeys) > 0 {
		if err := os.MkdirAll(filepath.Dir(keyPath), 0o755); err != nil {
			return MaintSSHConfig{}, err
		}
		if err := store.AtomicWriteFile(keyPath, []byte(strings.Join(cfg.AuthorizedKeys, "\n")+"\n"), 0o644); err != nil {
			return MaintSSHConfig{}, err
		}
	} else if err := os.Remove(keyPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return MaintSSHConfig{}, err
	}

	if cfg.Enabled {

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
				serviceChanged = true
				_ = exec.CommandContext(ctx, "systemctl", "disable", "--now", "ssh.socket").Run()
				if out, err := exec.CommandContext(ctx, "systemctl", "enable", "--now", "ssh.service").CombinedOutput(); err != nil {
					return MaintSSHConfig{}, fmt.Errorf("enable ssh.service: %w: %s", err, strings.TrimSpace(string(out)))
				}
				if out, err := exec.CommandContext(ctx, "systemctl", "reload-or-restart", "ssh.service").CombinedOutput(); err != nil {
					return MaintSSHConfig{}, fmt.Errorf("reload SSH: %w: %s", err, out)
				}
			}
			cfg.ServiceStatus = probeSSHServiceStatus(ctx)
		}
	} else {
		// Disable SSH service and remove sshd drop-in / sudoers, while PRESERVING saved keys in state & authorized_keys
		if applySystem {
			if _, err := os.Stat("/run/systemd/system"); err == nil {
				serviceChanged = true
				if out, err := exec.CommandContext(ctx, "systemctl", "disable", "--now", "ssh.service", "ssh.socket").CombinedOutput(); err != nil {
					return MaintSSHConfig{}, fmt.Errorf("disable SSH: %w: %s", err, out)
				}
			}
		}
		_ = os.Remove(paths.SudoersFile)
		_ = os.Remove(paths.SSHDropInFile)
		if hadLegacy {
			_ = os.Remove(legacyPath)
		}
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

func ensureMaintSSHD(ctx context.Context) error {
	if _, err := exec.LookPath("sshd"); err != nil {
		if _, statErr := os.Stat("/etc/apt/sources.list.d/nexvia-offline.list"); statErr == nil {
			cmd := exec.CommandContext(ctx, "apt-get", "-o", "Dir::Etc::sourcelist=/etc/apt/sources.list.d/nexvia-offline.list", "-o", "Dir::Etc::sourceparts=-", "install", "-y", "--no-install-recommends", "openssh-server")
			cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
			if out, aptErr := cmd.CombinedOutput(); aptErr != nil {
				return fmt.Errorf("openssh-server offline install failed: %w: %s", aptErr, out)
			}
		}
		if _, err := exec.LookPath("sshd"); err != nil {
			return errors.New("openssh-server (sshd) is not installed")
		}
	}
	if err := os.MkdirAll("/run/sshd", 0o755); err != nil {
		return err
	}
	ensureSSHHostKeys(ctx)
	return nil
}

// ProbeMaintSSHServiceStatus returns the live systemd status of ssh.service for readback.
func ProbeMaintSSHServiceStatus(ctx context.Context) string {
	return probeSSHServiceStatus(ctx)
}

func checkMaintSSHD(ctx context.Context, cfg MaintSSHConfig) error {
	if out, err := exec.CommandContext(ctx, "sshd", "-t").CombinedOutput(); err != nil {
		return fmt.Errorf("sshd -t validation failed: %w: %s", err, out)
	}
	out, err := exec.CommandContext(ctx, "sshd", "-T", "-C", "user="+cfg.Username+",host=localhost,addr=127.0.0.1").CombinedOutput()
	if err != nil {
		return fmt.Errorf("read effective SSH configuration: %w: %s", err, out)
	}
	for key, enabled := range map[string]bool{"passwordauthentication": cfg.PasswordAuthEnabled, "pubkeyauthentication": cfg.PubkeyAuthEnabled} {
		value := "no"
		if enabled {
			value = "yes"
		}
		if !strings.Contains(string(out), key+" "+value+"\n") {
			return fmt.Errorf("effective sshd configuration conflicts with %s", key)
		}
	}
	for _, expected := range []string{"permitrootlogin no", "kbdinteractiveauthentication no", "allowusers " + cfg.Username} {
		if !strings.Contains(string(out), expected+"\n") {
			return fmt.Errorf("effective sshd setting differs: %s", expected)
		}
	}
	return nil
}

func restoreMaintFile(path string, content []byte, existed bool, mode os.FileMode) error {
	if existed {
		return store.AtomicWriteFile(path, content, mode)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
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

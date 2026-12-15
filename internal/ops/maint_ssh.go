package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const DefaultMaintUser = "nexvia-maint"

var validMaintUserRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{2,24}$`)

// MaintSSHConfig models the independent Debian maintenance account & on-demand SSH policy (SYS-09 / D82).
// Web administrators and Debian maintenance accounts are strictly separated.
// SSH is disabled by default and enabled only on demand with public-key auth and optional sudo.
type MaintSSHConfig struct {
	Enabled        bool     `json:"enabled"`
	Username       string   `json:"username"`
	AuthorizedKeys []string `json:"authorized_keys"`
	SudoEnabled    bool     `json:"sudo_enabled"`
	ListenLANOnly  bool     `json:"listen_lan_only"`
	UpdatedAt      string   `json:"updated_at,omitempty"`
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

func ValidateMaintSSHConfig(cfg *MaintSSHConfig) error {
	if cfg.Username == "" {
		cfg.Username = DefaultMaintUser
	}
	if cfg.Username == "root" || cfg.Username == "nexvia" || !validMaintUserRe.MatchString(cfg.Username) {
		return fmt.Errorf("invalid Debian maintenance username %q (must be dedicated non-root account)", cfg.Username)
	}
	cleaned := make([]string, 0, len(cfg.AuthorizedKeys))
	for _, raw := range cfg.AuthorizedKeys {
		k := strings.TrimSpace(raw)
		if k == "" {
			continue
		}
		if strings.ContainsAny(k, "\r\n") {
			return errors.New("authorized key must be single-line")
		}
		if !(strings.HasPrefix(k, "ssh-ed25519 ") ||
			strings.HasPrefix(k, "ssh-rsa ") ||
			strings.HasPrefix(k, "ecdsa-sha2-nistp256 ") ||
			strings.HasPrefix(k, "ecdsa-sha2-nistp384 ") ||
			strings.HasPrefix(k, "ecdsa-sha2-nistp521 ") ||
			strings.HasPrefix(k, "sk-ssh-ed25519@openssh.com ")) {
			return fmt.Errorf("unsupported SSH public key format: %q", k)
		}
		cleaned = append(cleaned, k)
	}
	cfg.AuthorizedKeys = cleaned
	if cfg.Enabled && len(cfg.AuthorizedKeys) == 0 {
		return errors.New("enabling Debian maintenance SSH requires at least one SSH public key (password login is forbidden)")
	}
	return nil
}

func LoadMaintSSHConfig(paths MaintSSHPaths) MaintSSHConfig {
	def := MaintSSHConfig{
		Enabled:       false,
		Username:      DefaultMaintUser,
		ListenLANOnly: true,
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
	return cfg
}

// ApplyMaintSSH persists and (when applySystem=true) enforces the independent Debian
// maintenance account, key-only SSH daemon config, and optional sudoers drop-in.
func ApplyMaintSSH(ctx context.Context, paths MaintSSHPaths, cfg MaintSSHConfig, applySystem bool) (MaintSSHConfig, error) {
	if err := ValidateMaintSSHConfig(&cfg); err != nil {
		return MaintSSHConfig{}, err
	}
	cfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := os.MkdirAll(filepath.Dir(paths.StateFile), 0o750); err != nil {
		return MaintSSHConfig{}, err
	}
	stateRaw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return MaintSSHConfig{}, err
	}

	if cfg.Enabled {
		sshdConf := fmt.Sprintf(
			"# Managed by Nexvia SYS-09 (D82 independent Debian maintenance account)\n"+
				"PermitRootLogin no\n"+
				"PasswordAuthentication no\n"+
				"KbdInteractiveAuthentication no\n"+
				"PubkeyAuthentication yes\n"+
				"AllowUsers %s\n",
			cfg.Username,
		)
		if err := os.MkdirAll(filepath.Dir(paths.SSHDropInFile), 0o755); err != nil {
			return MaintSSHConfig{}, err
		}
		if err := os.WriteFile(paths.SSHDropInFile, []byte(sshdConf), 0o644); err != nil {
			return MaintSSHConfig{}, err
		}

		if applySystem {
			// On-demand offline install of openssh-server from /opt/nexvia-repo if not yet installed (D82: SSH not installed/enabled by default)
			if _, err := exec.LookPath("sshd"); err != nil {
				if _, statErr := os.Stat("/etc/apt/sources.list.d/nexvia-offline.list"); statErr == nil {
					_ = exec.CommandContext(ctx, "apt-get", "-o", "Dir::Etc::sourcelist=/etc/apt/sources.list.d/nexvia-offline.list", "-o", "Dir::Etc::sourceparts=-", "install", "-y", "--no-install-recommends", "openssh-server").Run()
				}
			}
			// Ensure independent non-root Debian account exists and is unlocked for pubkey login (password remains locked).
			if err := exec.CommandContext(ctx, "id", cfg.Username).Run(); err != nil {
				if out, err := exec.CommandContext(ctx, "useradd", "-m", "-s", "/bin/bash", cfg.Username).CombinedOutput(); err != nil {
					return MaintSSHConfig{}, fmt.Errorf("create maintenance user %s: %w: %s", cfg.Username, err, strings.TrimSpace(string(out)))
				}
			}
			// Unlock account expiry (-e "") and shadow lock (-p '*') for pubkey login while keeping password login impossible.
			_ = exec.CommandContext(ctx, "usermod", "-p", "*", "-e", "", "-s", "/bin/bash", cfg.Username).Run()
		}

		sshDir := filepath.Join(paths.HomeBaseDir, cfg.Username, ".ssh")
		if err := os.MkdirAll(sshDir, 0o700); err != nil {
			return MaintSSHConfig{}, err
		}
		akPath := filepath.Join(sshDir, "authorized_keys")
		if err := os.WriteFile(akPath, []byte(strings.Join(cfg.AuthorizedKeys, "\n")+"\n"), 0o600); err != nil {
			return MaintSSHConfig{}, err
		}
		if applySystem {
			_ = exec.CommandContext(ctx, "chown", "-R", cfg.Username+":"+cfg.Username, sshDir).Run()
		}

		if cfg.SudoEnabled {
			if err := os.MkdirAll(filepath.Dir(paths.SudoersFile), 0o750); err != nil {
				return MaintSSHConfig{}, err
			}
			sudoLine := fmt.Sprintf("# Managed by Nexvia SYS-09 (on-demand maintenance sudo)\n%s ALL=(ALL) NOPASSWD: ALL\n", cfg.Username)
			if err := os.WriteFile(paths.SudoersFile, []byte(sudoLine), 0o440); err != nil {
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
			_ = os.MkdirAll("/run/sshd", 0o755)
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
			if _, err := os.Stat("/run/systemd/system"); err == nil {
				_ = exec.CommandContext(ctx, "systemctl", "disable", "--now", "ssh.socket").Run()
				if out, err := exec.CommandContext(ctx, "systemctl", "enable", "--now", "ssh.service").CombinedOutput(); err != nil {
					return MaintSSHConfig{}, fmt.Errorf("enable ssh.service: %w: %s", err, strings.TrimSpace(string(out)))
				}
			}
		}
	} else {
		// Revoke: disable SSH service and socket, remove authorized_keys & sudoers, lock maintenance account.
		if applySystem {
			if _, err := os.Stat("/run/systemd/system"); err == nil {
				_ = exec.CommandContext(ctx, "systemctl", "disable", "--now", "ssh.service", "ssh.socket").Run()
			}
			if err := exec.CommandContext(ctx, "id", cfg.Username).Run(); err == nil {
				_ = exec.CommandContext(ctx, "usermod", "-L", "-e", "1", "-s", "/usr/sbin/nologin", cfg.Username).Run()
			}
		}
		_ = os.Remove(filepath.Join(paths.HomeBaseDir, cfg.Username, ".ssh", "authorized_keys"))
		_ = os.Remove(paths.SudoersFile)
		_ = os.Remove(paths.SSHDropInFile)
	}

	if err := os.WriteFile(paths.StateFile, stateRaw, 0o600); err != nil {
		return MaintSSHConfig{}, err
	}
	return cfg, nil
}

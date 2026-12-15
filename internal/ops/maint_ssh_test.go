package ops

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaintSSHEnableAndRevoke(t *testing.T) {
	tmp := t.TempDir()
	paths := MaintSSHPaths{
		StateFile:     filepath.Join(tmp, "var", "maint_ssh.json"),
		SSHDropInFile: filepath.Join(tmp, "etc", "ssh", "90-nexvia-maint.conf"),
		SudoersFile:   filepath.Join(tmp, "etc", "sudoers.d", "90-nexvia-maint"),
		HomeBaseDir:   filepath.Join(tmp, "home"),
	}

	// Default must be disabled
	def := LoadMaintSSHConfig(paths)
	if def.Enabled {
		t.Fatalf("expected default maint SSH to be disabled")
	}

	// Reject root user
	if _, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:        true,
		Username:       "root",
		AuthorizedKeys: []string{"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAITestKey user@host"},
	}, false); err == nil {
		t.Fatalf("expected root username to be rejected")
	}

	// Reject enable without public key
	if _, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:  true,
		Username: DefaultMaintUser,
	}, false); err == nil {
		t.Fatalf("expected enabling without SSH public key to fail")
	}

	// Enable with valid key + sudo
	applied, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:        true,
		Username:       DefaultMaintUser,
		AuthorizedKeys: []string{"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAITestKey ops@workstation"},
		SudoEnabled:    true,
		ListenLANOnly:  true,
	}, false)
	if err != nil {
		t.Fatalf("enable maint SSH failed: %v", err)
	}
	if !applied.Enabled || !applied.SudoEnabled {
		t.Fatalf("unexpected applied state: %+v", applied)
	}
	sshdRaw, err := os.ReadFile(paths.SSHDropInFile)
	if err != nil || !strings.Contains(string(sshdRaw), "PasswordAuthentication no") || !strings.Contains(string(sshdRaw), "AllowUsers nexvia-maint") {
		t.Fatalf("invalid sshd drop-in: %v %s", err, string(sshdRaw))
	}
	if _, err := os.Stat(paths.SudoersFile); err != nil {
		t.Fatalf("expected sudoers file to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.HomeBaseDir, DefaultMaintUser, ".ssh", "authorized_keys")); err != nil {
		t.Fatalf("expected authorized_keys to exist: %v", err)
	}

	// Revoke must remove drop-in, sudoers, and authorized_keys
	revoked, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:  false,
		Username: DefaultMaintUser,
	}, false)
	if err != nil {
		t.Fatalf("revoke maint SSH failed: %v", err)
	}
	if revoked.Enabled {
		t.Fatalf("expected revoked state enabled=false")
	}
	if _, err := os.Stat(paths.SSHDropInFile); !os.IsNotExist(err) {
		t.Fatalf("expected sshd drop-in removed on revoke")
	}
	if _, err := os.Stat(paths.SudoersFile); !os.IsNotExist(err) {
		t.Fatalf("expected sudoers removed on revoke")
	}
	if _, err := os.Stat(filepath.Join(paths.HomeBaseDir, DefaultMaintUser, ".ssh", "authorized_keys")); !os.IsNotExist(err) {
		t.Fatalf("expected authorized_keys removed on revoke")
	}
}

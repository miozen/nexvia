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
		AuthorizedKeys: []string{"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl ops@workstation"},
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
	if _, err := os.Stat(filepath.Join(filepath.Dir(paths.SSHDropInFile), "nexvia-maint.keys")); err != nil {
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
	if _, err := os.Stat(filepath.Join(filepath.Dir(paths.SSHDropInFile), "nexvia-maint.keys")); !os.IsNotExist(err) {
		t.Fatalf("expected authorized_keys removed on revoke")
	}
}

func TestMaintSSHDualAuthFingerprintsAndNoPlaintextStorage(t *testing.T) {
	tmp := t.TempDir()
	paths := MaintSSHPaths{
		StateFile:     filepath.Join(tmp, "var", "maint_ssh.json"),
		SSHDropInFile: filepath.Join(tmp, "etc", "ssh", "90-nexvia-maint.conf"),
		SudoersFile:   filepath.Join(tmp, "etc", "sudoers.d", "90-nexvia-maint"),
		HomeBaseDir:   filepath.Join(tmp, "home"),
	}

	validEd := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl ops@n3710"

	// 1. Private key material MUST be rejected
	if _, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:        false,
		AuthorizedKeys: []string{"-----BEGIN OPENSSH PRIVATE KEY-----"},
	}, false); err == nil {
		t.Fatalf("expected private key upload to be rejected")
	}

	// 2. Saving keys while SSH is disabled MUST persist keys + deduplicate + compute SHA256 fingerprint
	savedOff, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:           false,
		PubkeyAuthEnabled: true,
		AuthorizedKeys:    []string{validEd, validEd},
	}, false)
	if err != nil {
		t.Fatalf("saving keys while disabled failed: %v", err)
	}
	if len(savedOff.AuthorizedKeys) != 1 || len(savedOff.KeyFingerprints) != 1 || !strings.HasPrefix(savedOff.KeyFingerprints[0].Fingerprint, "SHA256:") {
		t.Fatalf("expected 1 deduplicated key with SHA256 fingerprint, got %+v", savedOff)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(paths.SSHDropInFile), "nexvia-maint.keys")); err != nil {
		t.Fatalf("expected authorized_keys preserved when saving keys with enabled=false: %v", err)
	}

	// 3. Short password (<10 chars) MUST be rejected
	if _, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:             true,
		PasswordAuthEnabled: true,
		NewPassword:         "short",
	}, false); err == nil {
		t.Fatalf("expected short password to be rejected")
	}

	// 4. Enable dual pubkey + password auth: sshd drop-in allows both, enforces PermitRootLogin no & PermitEmptyPasswords no,
	//    and NEVER stores plaintext password in maint_ssh.json!
	dual, err := ApplyMaintSSH(context.Background(), paths, MaintSSHConfig{
		Enabled:             true,
		PubkeyAuthEnabled:   true,
		PasswordAuthEnabled: true,
		NewPassword:         "SyntheticMaintPass#2026",
		AuthorizedKeys:      []string{validEd},
		SudoEnabled:         true,
		ListenLANOnly:       true,
	}, false)
	if err != nil {
		t.Fatalf("dual auth enable failed: %v", err)
	}
	if !dual.PasswordSet || dual.NewPassword != "" {
		t.Fatalf("expected PasswordSet=true and NewPassword cleared, got %+v", dual)
	}
	dropIn, _ := os.ReadFile(paths.SSHDropInFile)
	for _, want := range []string{"PermitRootLogin no", "PermitEmptyPasswords no", "PasswordAuthentication yes", "PubkeyAuthentication yes", "AllowUsers nexvia-maint"} {
		if !strings.Contains(string(dropIn), want) {
			t.Fatalf("sshd drop-in missing %q:\n%s", want, string(dropIn))
		}
	}
	stateRaw, _ := os.ReadFile(paths.StateFile)
	if strings.Contains(string(stateRaw), "SyntheticMaintPass#2026") {
		t.Fatalf("SECURITY VIOLATION: plaintext maintenance password persisted in maint_ssh.json!")
	}
}

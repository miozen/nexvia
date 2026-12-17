// Package upgrade implements Nexvia's Debian Stable APT guard (SYS-05),
// zero-drop UI / atomic control-plane self-upgrade & rollback (SYS-06),
// and artifact/arch/disk-margin/interrupted-state safety checks (T05-09).
package upgrade

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	RequiredArch        = "amd64"
	MinFreeMarginBytes  = 512 * 1024 * 1024 // J4125 16GB SSD safety reserve
	MinPreservedKernels = 2
)

type State string

const (
	StateIdle       State = "IDLE"
	StateInProgress State = "IN_PROGRESS"
	StateSucceeded  State = "SUCCEEDED"
	StateRolledBack State = "ROLLED_BACK"
	StateUnknown    State = "UNKNOWN"
)

// ArtifactSpec describes a Nexvia upgrade package to verify before applying.
type ArtifactSpec struct {
	Component    string `json:"component"` // "ui" | "control" | "debian-apt"
	Version      string `json:"version"`
	Arch         string `json:"arch"`
	SHA256       string `json:"sha256"`
	SizeBytes    int64  `json:"size_bytes"`
	PayloadPath  string `json:"payload_path"`
	SignatureOK  bool   `json:"signature_ok"`
	TrustedRepo  bool   `json:"trusted_repo"`
	AutoReboot   bool   `json:"auto_reboot"`
}

// ValidateArtifact enforces T05-09 and SYS-05 pre-flight checks.
func ValidateArtifact(spec ArtifactSpec, availDiskBytes int64) error {
	if spec.Arch != RequiredArch {
		return fmt.Errorf("T05-09: unsupported architecture %q (only %s allowed)", spec.Arch, RequiredArch)
	}
	if !spec.SignatureOK {
		return errors.New("SYS-05/T05-09: package signature verification failed")
	}
	if spec.Component == "debian-apt" && !spec.TrustedRepo {
		return errors.New("SYS-05: untrusted Debian APT source rejected")
	}
	if spec.AutoReboot {
		return errors.New("SYS-05: unattended auto-reboot is forbidden; require explicit operator confirmation")
	}
	needed := spec.SizeBytes*2 + MinFreeMarginBytes
	if availDiskBytes < needed {
		return fmt.Errorf("T05-09: insufficient disk space (avail=%d, need=%d including 512MiB J4125 reserve)", availDiskBytes, needed)
	}
	if spec.PayloadPath != "" {
		raw, err := os.ReadFile(spec.PayloadPath)
		if err != nil {
			return fmt.Errorf("read payload: %w", err)
		}
		sum := sha256.Sum256(raw)
		got := hex.EncodeToString(sum[:])
		if !strings.EqualFold(got, spec.SHA256) {
			return fmt.Errorf("T05-09: sha256 mismatch (got=%s, expected=%s)", got, spec.SHA256)
		}
	}
	return nil
}

// CheckKernelPreservation ensures Debian APT upgrades never purge the running/fallback kernel (SYS-05).
func CheckKernelPreservation(installedKernels []string, runningKernel string, toRemove []string) error {
	rem := make(map[string]bool, len(toRemove))
	for _, k := range toRemove {
		rem[k] = true
	}
	if rem[runningKernel] {
		return fmt.Errorf("SYS-05: refusing to remove running kernel %q", runningKernel)
	}
	remaining := 0
	for _, k := range installedKernels {
		if !rem[k] {
			remaining++
		}
	}
	if remaining < MinPreservedKernels && len(installedKernels) >= MinPreservedKernels {
		return fmt.Errorf("SYS-05: must preserve at least %d kernels (remaining=%d)", MinPreservedKernels, remaining)
	}
	return nil
}

// SwapUISymlink performs a zero-drop atomic UI directory switch (SYS-06).
// Forwarding and nexvia-ctl are untouched.
func SwapUISymlink(currentLink, newTargetDir string) error {
	if _, err := os.Stat(newTargetDir); err != nil {
		return fmt.Errorf("new UI target missing: %w", err)
	}
	tmpLink := currentLink + ".next"
	_ = os.Remove(tmpLink)
	if err := os.Symlink(newTargetDir, tmpLink); err != nil {
		return fmt.Errorf("create staging symlink: %w", err)
	}
	if err := os.Rename(tmpLink, currentLink); err != nil {
		_ = os.Remove(tmpLink)
		return fmt.Errorf("atomic rename symlink: %w", err)
	}
	return nil
}

// ControlUpgradeResult captures the outcome of a control-plane/schema upgrade.
type ControlUpgradeResult struct {
	State          State  `json:"state"`
	ActiveVersion  string `json:"active_version"`
	PreviousVersion string `json:"previous_version"`
	RolledBack     bool   `json:"rolled_back"`
	Reason         string `json:"reason,omitempty"`
}

// Manager coordinates transactional control-plane upgrades with interrupted-state detection.
type Manager struct {
	StateDir string
}

func (m Manager) stateFile() string {
	return filepath.Join(m.StateDir, "upgrade.state")
}

// DetectInterrupted checks whether a previous upgrade crashed mid-flight (T05-09).
func (m Manager) DetectInterrupted() State {
	b, err := os.ReadFile(m.stateFile())
	if err != nil {
		return StateIdle
	}
	s := State(strings.TrimSpace(string(b)))
	if s == StateInProgress {
		return StateUnknown
	}
	return s
}

// ApplyControlUpgrade runs applyFn + healthCheckFn; on failure it invokes rollbackFn.
func (m Manager) ApplyControlUpgrade(
	prevVersion, nextVersion string,
	applyFn func() error,
	healthCheckFn func() error,
	rollbackFn func() error,
) (ControlUpgradeResult, error) {
	if err := os.MkdirAll(m.StateDir, 0o750); err != nil {
		return ControlUpgradeResult{}, err
	}
	if m.DetectInterrupted() == StateUnknown {
		return ControlUpgradeResult{
			State:          StateUnknown,
			ActiveVersion:  prevVersion,
			PreviousVersion: prevVersion,
			Reason:         "previous upgrade interrupted; explicit reconciliation required",
		}, errors.New("T05-09: upgrade state is UNKNOWN")
	}
	if err := os.WriteFile(m.stateFile(), []byte(StateInProgress), 0o600); err != nil {
		return ControlUpgradeResult{}, err
	}

	if err := applyFn(); err != nil {
		if rbErr := rollbackFn(); rbErr != nil {
			_ = os.WriteFile(m.stateFile(), []byte(StateUnknown), 0o600)
			return ControlUpgradeResult{
				State:           StateUnknown,
				ActiveVersion:   prevVersion,
				PreviousVersion: prevVersion,
				RolledBack:      false,
				Reason:          fmt.Sprintf("apply failed (%v) AND rollback failed (%v)", err, rbErr),
			}, fmt.Errorf("apply failed (%w); rollback also failed (%v)", err, rbErr)
		}
		_ = os.WriteFile(m.stateFile(), []byte(StateRolledBack), 0o600)
		return ControlUpgradeResult{
			State:           StateRolledBack,
			ActiveVersion:   prevVersion,
			PreviousVersion: prevVersion,
			RolledBack:      true,
			Reason:          "apply failed: " + err.Error(),
		}, err
	}

	if err := healthCheckFn(); err != nil {
		if rbErr := rollbackFn(); rbErr != nil {
			_ = os.WriteFile(m.stateFile(), []byte(StateUnknown), 0o600)
			return ControlUpgradeResult{
				State:           StateUnknown,
				ActiveVersion:   prevVersion,
				PreviousVersion: prevVersion,
				RolledBack:      false,
				Reason:          fmt.Sprintf("health check failed (%v) AND rollback failed (%v)", err, rbErr),
			}, fmt.Errorf("health check failed (%w); rollback also failed (%v)", err, rbErr)
		}
		_ = os.WriteFile(m.stateFile(), []byte(StateRolledBack), 0o600)
		return ControlUpgradeResult{
			State:           StateRolledBack,
			ActiveVersion:   prevVersion,
			PreviousVersion: prevVersion,
			RolledBack:      true,
			Reason:          "health check failed: " + err.Error(),
		}, err
	}

	_ = os.WriteFile(m.stateFile(), []byte(StateSucceeded), 0o600)
	return ControlUpgradeResult{
		State:          StateSucceeded,
		ActiveVersion:  nextVersion,
		PreviousVersion: prevVersion,
		RolledBack:     false,
	}, nil
}

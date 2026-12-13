// Package packaging validates Nexvia's offline DEB artifacts, ISO local
// component repository integrity, J4125 16GB SSD disk budget, base-excludes-optional
// boundary, and dual-hardware (N3710 + J4125) delivery acceptance criteria (M5).
package packaging

import (
	"errors"
	"fmt"
	"strings"
)

const (
	RequiredArch          = "amd64"
	RequiredDebianRelease = "trixie"
	J4125TotalDiskBytes   = 16 * 1024 * 1024 * 1024
	MaxISOBaseAndRepoSize = 2 * 1024 * 1024 * 1024 // <= 2 GiB so J4125 16GB keeps >= 12 GiB free
)

// DebArtifact describes a built .deb package in the offline local repository.
type DebArtifact struct {
	Package    string   `json:"package"`
	Version    string   `json:"version"`
	Arch       string   `json:"arch"`
	Filename   string   `json:"filename"`
	SHA256     string   `json:"sha256"`
	SizeBytes  int64    `json:"size_bytes"`
	Optional   bool     `json:"optional"`
	Depends    []string `json:"depends,omitempty"`
}

// LocalRepoManifest describes /opt/nexvia-repo embedded in the Nexvia Debian 13 ISO.
type LocalRepoManifest struct {
	SchemaVersion            int           `json:"schema_version"`
	DebianRelease            string        `json:"debian_release"`
	BaseOfflineReady         bool          `json:"base_offline_ready"`
	OptionalDefaultInstalled bool          `json:"optional_default_installed"`
	Artifacts                []DebArtifact `json:"artifacts"`
	DualTargets              []string      `json:"dual_targets"` // e.g. ["N3710-64GB", "J4125-16GB"]
}

var forbiddenBaseDeps = []string{"nexvia-omnia", "sing-box", "docker.io", "paopaodns"}

// Validate enforces M5 packaging, offline ISO, and J4125 16GB delivery invariants.
func (m LocalRepoManifest) Validate() error {
	if m.DebianRelease != RequiredDebianRelease {
		return fmt.Errorf("M5: expected Debian release %q, got %q", RequiredDebianRelease, m.DebianRelease)
	}
	if !m.BaseOfflineReady {
		return errors.New("M5: base ISO must complete offline install and basic networking without internet")
	}
	if m.OptionalDefaultInstalled {
		return errors.New("M5: optional components must NOT be installed by default in base ISO")
	}
	if len(m.Artifacts) == 0 {
		return errors.New("M5: local repository manifest has no DEB artifacts")
	}

	var totalSize int64
	hasBase := false
	hasOmnia := false

	for _, a := range m.Artifacts {
		if a.Arch != RequiredArch {
			return fmt.Errorf("M5: artifact %q has unsupported arch %q", a.Package, a.Arch)
		}
		if len(a.SHA256) != 64 {
			return fmt.Errorf("M5: artifact %q missing 64-char sha256", a.Package)
		}
		if a.SizeBytes <= 0 {
			return fmt.Errorf("M5: artifact %q has invalid size %d", a.Package, a.SizeBytes)
		}
		totalSize += a.SizeBytes

		if a.Package == "nexvia-base" {
			hasBase = true
			if a.Optional {
				return errors.New("M5: nexvia-base must not be marked optional")
			}
			for _, dep := range a.Depends {
				low := strings.ToLower(dep)
				for _, bad := range forbiddenBaseDeps {
					if strings.Contains(low, bad) {
						return fmt.Errorf("M5: nexvia-base must NOT depend on optional component %q", dep)
					}
				}
			}
		}
		if a.Package == "nexvia-omnia" {
			hasOmnia = true
			if !a.Optional {
				return errors.New("M5: nexvia-omnia MUST be marked optional (independent lifecycle)")
			}
		}
	}

	if !hasBase {
		return errors.New("M5: missing required nexvia-base artifact")
	}
	if !hasOmnia {
		return errors.New("M5: missing optional nexvia-omnia artifact in ISO local component repo")
	}
	if totalSize > MaxISOBaseAndRepoSize {
		return fmt.Errorf("M5: total DEB repo size %d exceeds J4125 16GB budget (%d)", totalSize, MaxISOBaseAndRepoSize)
	}

	hasN3710, hasJ4125 := false, false
	for _, t := range m.DualTargets {
		u := strings.ToUpper(t)
		if strings.Contains(u, "N3710") {
			hasN3710 = true
		}
		if strings.Contains(u, "J4125") {
			hasJ4125 = true
		}
	}
	if !hasN3710 || !hasJ4125 {
		return errors.New("M5: delivery acceptance plan must cover both N3710 and J4125 independently")
	}
	return nil
}

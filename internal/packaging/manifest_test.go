package packaging

import (
	"strings"
	"testing"
)

func TestLocalRepoManifestAndDualHardwareInvariants(t *testing.T) {
	goodSHA := strings.Repeat("a", 64)
	valid := LocalRepoManifest{
		SchemaVersion:            1,
		DebianRelease:            "trixie",
		BaseOfflineReady:         true,
		OptionalDefaultInstalled: false,
		DualTargets:              []string{"N3710-64GB", "J4125-16GB"},
		Artifacts: []DebArtifact{
			{
				Package:   "nexvia-base",
				Version:   "0.5.0",
				Arch:      "amd64",
				Filename:  "nexvia-base_0.5.0_amd64.deb",
				SHA256:    goodSHA,
				SizeBytes: 24 * 1024 * 1024,
				Optional:  false,
				Depends:   []string{"nftables", "dnsmasq-base", "ppp", "chrony"},
			},
			{
				Package:   "nexvia-omnia",
				Version:   "0.3.0",
				Arch:      "amd64",
				Filename:  "nexvia-omnia_0.3.0_amd64.deb",
				SHA256:    goodSHA,
				SizeBytes: 8 * 1024 * 1024,
				Optional:  true,
			},
		},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid manifest to pass: %v", err)
	}

	// Reject optional installed by default
	badDefault := valid
	badDefault.OptionalDefaultInstalled = true
	if err := badDefault.Validate(); err == nil {
		t.Fatal("expected OptionalDefaultInstalled=true to fail")
	}

	// Reject nexvia-base depending on nexvia-omnia
	badDep := valid
	badDep.Artifacts = append([]DebArtifact(nil), valid.Artifacts...)
	badDep.Artifacts[0].Depends = []string{"nftables", "nexvia-omnia"}
	if err := badDep.Validate(); err == nil {
		t.Fatal("expected nexvia-base depending on nexvia-omnia to fail")
	}

	// Reject oversized J4125 repo
	badSize := valid
	badSize.Artifacts = append([]DebArtifact(nil), valid.Artifacts...)
	badSize.Artifacts[1].SizeBytes = MaxISOBaseAndRepoSize + 1
	if err := badSize.Validate(); err == nil {
		t.Fatal("expected oversized repo exceeding J4125 budget to fail")
	}
}

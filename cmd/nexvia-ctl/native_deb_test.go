package main

import (
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/ops"
)

func TestNativeDEBManifestFromInspectedService(t *testing.T) {
	info := ops.DEBInspectResult{Package: "sample-native", Version: "1.0.0-1", ArchOK: true, Architecture: "amd64", SHA256: strings.Repeat("a", 64), SystemdUnits: []string{"sample-native.service"}}
	m, err := nativeDEBManifest(info, "strict_proxy")
	if err != nil || m.Deb.SystemdUnit != "sample-native.service" || m.Artifacts.Files[0].SHA256 != info.SHA256 || m.Runtime.OutboundDefaults.Updater != "strict_proxy" {
		t.Fatalf("generated manifest invalid: %+v %v", m, err)
	}
	info.SystemdUnits = []string{"other-a.service", "other-b.service"}
	if _, err := nativeDEBManifest(info, "strict_proxy"); err == nil {
		t.Fatal("ambiguous service accepted")
	}
}

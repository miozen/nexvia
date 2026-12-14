package packaging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreseedAndISORecipeSecurityInvariants(t *testing.T) {
	root := filepath.Join("..", "..")
	preseedBytes, err := os.ReadFile(filepath.Join(root, "packaging", "iso", "preseed-nexvia.cfg"))
	if err != nil {
		t.Fatalf("read preseed-nexvia.cfg: %v", err)
	}
	preseed := string(preseedBytes)

	// Strip comment lines before checking active preseed directives
	var activeLines []string
	for _, line := range strings.Split(preseed, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		activeLines = append(activeLines, trimmed)
	}
	activePreseed := strings.Join(activeLines, "\n")

	// SYS-07: interactive disk selection MUST be enforced (never auto-confirm disk wipe)
	for _, forbidden := range []string{
		"partman/confirm boolean true",
		"confirm_write_new_label boolean true",
		"partman/confirm_nooverwrite boolean true",
	} {
		if strings.Contains(activePreseed, forbidden) {
			t.Fatalf("SYS-07 violation: preseed must not contain %q", forbidden)
		}
	}
	if !strings.Contains(activePreseed, "partman/confirm boolean false") {
		t.Fatalf("SYS-07 violation: preseed must explicitly set partman/confirm boolean false")
	}

	// D76 / SYS-09: SSH must NOT be installed/enabled by default
	if strings.Contains(activePreseed, "ssh-server") {
		t.Fatalf("D76/SYS-09 violation: preseed must not install ssh-server by default")
	}

	// Base offline install only (zero optional components)
	if !strings.Contains(activePreseed, "nexvia-base_*_amd64.deb") {
		t.Fatalf("preseed must install nexvia-base_*_amd64.deb in late_command")
	}
	if strings.Contains(activePreseed, "dpkg -i /opt/nexvia-repo/pool/nexvia-omnia") {
		t.Fatalf("preseed must NOT install optional nexvia-omnia by default")
	}

	recipeBytes, err := os.ReadFile(filepath.Join(root, "packaging", "iso", "build_iso_recipe.sh"))
	if err != nil {
		t.Fatalf("read build_iso_recipe.sh: %v", err)
	}
	recipe := string(recipeBytes)
	if !strings.Contains(recipe, "preseed/file=/cdrom/preseed.cfg") {
		t.Fatalf("build_iso_recipe.sh must inject preseed/file=/cdrom/preseed.cfg into bootloader config")
	}
}

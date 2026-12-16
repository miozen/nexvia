package packaging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestINST01To04BrandingAndSafetyInvariants(t *testing.T) {
	isoRecipePath := filepath.Join("..", "..", "packaging", "iso", "build_iso_recipe.sh")
	preseedPath := filepath.Join("..", "..", "packaging", "iso", "preseed-nexvia.cfg")

	recipeRaw, err := os.ReadFile(isoRecipePath)
	if err != nil {
		t.Fatalf("read build_iso_recipe.sh: %v", err)
	}
	recipe := string(recipeRaw)
	for _, want := range []string{
		"NexVia 离线安装（简体中文 · 交互选择系统盘）",
		"NexVia Offline Installer (English Fallback",
		"NexVia 离线安装（串口控制台 ttyS0",
		"NexVia 救援模式",
		"label nexvia-en",
		"label nexvia-rescue",
		"preseed/file=/cdrom/preseed.cfg",
	} {
		if !strings.Contains(recipe, want) {
			t.Fatalf("build_iso_recipe.sh missing INST-01/02 entry %q", want)
		}
	}

	preseedRaw, err := os.ReadFile(preseedPath)
	if err != nil {
		t.Fatalf("read preseed-nexvia.cfg: %v", err)
	}
	preseed := string(preseedRaw)
	// Strip comment lines before checking forbidden active directives
	var activeLines []string
	for _, line := range strings.Split(preseed, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		activeLines = append(activeLines, trimmed)
	}
	activePreseed := strings.Join(activeLines, "\n")
	// Mandatory safety guards: NEVER auto-confirm disk wipe, NEVER install ssh-server by default
	for _, forbidden := range []string{
		"partman/confirm boolean true",
		"confirm_write_new_label boolean true",
		"partman/confirm_nooverwrite boolean true",
		"ssh-server",
	} {
		if strings.Contains(activePreseed, forbidden) {
			t.Fatalf("SECURITY VIOLATION: preseed-nexvia.cfg active directive contains forbidden %q", forbidden)
		}
	}
	for _, required := range []string{
		"locale string zh_CN.UTF-8",
		"zh_CN.UTF-8, en_US.UTF-8",
		"passwd/make-user boolean false",
		`GRUB_DISTRIBUTOR=\"NexVia\"`,
		"passwd -l root",
	} {
		if !strings.Contains(preseed, required) {
			t.Fatalf("preseed-nexvia.cfg missing required INST-02 setting %q", required)
		}
	}
}

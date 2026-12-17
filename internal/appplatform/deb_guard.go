package appplatform

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ProtectedCorePathPrefixes are NexVia base system paths that NO optional app DEB may overwrite.
var ProtectedCorePathPrefixes = []string{
	"/etc/nexvia/core",
	"/etc/systemd/network/",
	"/etc/nftables.conf",
	"/etc/ssh/",
	"/etc/sudoers",
	"/etc/dnsmasq.d/",
	"/usr/sbin/nexvia-",
	"/usr/bin/nexvia-",
	"/boot/",
	"/var/lib/nexvia/config.db",
	"/lib/systemd/system/nexvia-ctl.service",
	"/lib/systemd/system/nexvia-api.service",
	"/lib/systemd/system/nexvia-dnsmasq.service",
	"/lib/systemd/system/nexvia-rescue-boot.service",
	"/lib/systemd/system/nexvia-console.service",
	"/lib/systemd/system/ssh.service",
}

// ProtectedCorePackages are base OS / NexVia core packages that NO optional app DEB may claim or replace (AUD-P0-001).
var ProtectedCorePackages = map[string]bool{
	"nexvia-base":    true,
	"nexvia-ctl":     true,
	"nexvia-api":     true,
	"nexvia-rescue":  true,
	"systemd":        true,
	"openssh-server": true,
	"nftables":       true,
	"dnsmasq-base":   true,
	"unbound":        true,
	"dnsdist":        true,
	"libc6":          true,
}

// ProtectedCoreUnits are core systemd services that NO optional app may claim or manage (AUD-P0-001).
var ProtectedCoreUnits = map[string]bool{
	"nexvia-ctl.service":         true,
	"nexvia-api.service":         true,
	"nexvia-dnsmasq.service":     true,
	"nexvia-rescue-boot.service": true,
	"nexvia-console.service":     true,
	"systemd-networkd.service":   true,
	"nftables.service":           true,
	"unbound.service":            true,
	"dnsdist.service":            true,
	"ssh.service":                true,
}

// DebInspectionInput represents metadata extracted from a candidate .deb package before dpkg -i.
type DebInspectionInput struct {
	ControlPackage    string   `json:"control_package"`
	ControlVersion    string   `json:"control_version"`
	ControlArch       string   `json:"control_arch"`
	FilePaths         []string `json:"file_paths"`
	MaintainerScripts []string `json:"maintainer_scripts,omitempty"` // e.g. preinst, postinst, prerm, postrm
}

// DebInspectionResult is the admission verdict for a candidate DEB package.
// Explicitly records IsSandbox=false (R03: static inspection is risk identification, NOT a security sandbox).
type DebInspectionResult struct {
	Admitted                 bool     `json:"admitted"`
	IsSandbox                bool     `json:"is_sandbox"` // Always false
	MaintainerScriptsPresent bool     `json:"maintainer_scripts_present"`
	HighPrivilegeWarning     string   `json:"high_privilege_warning,omitempty"`
	RejectedPaths            []string `json:"rejected_paths,omitempty"`
}

// InspectDebAdmission enforces R03 DEB admission rules:
// 1. Strict binding between .deb Control fields and app-manifest.json.
// 2. Hard rejection of any file path overwriting NexVia protected core directories/binaries.
// 3. Honest flagging of maintainer scripts (high-privilege install execution, not a sandbox).
func InspectDebAdmission(m *AppManifest, deb DebInspectionInput) (*DebInspectionResult, error) {
	if m == nil || m.DeployType != "deb" || m.Deb == nil {
		return nil, verr("ERR_DEB_BINDING_MISMATCH", "deb", "manifest deploy_type must be deb with deb spec")
	}
	if ProtectedCorePackages[strings.TrimSpace(deb.ControlPackage)] || ProtectedCorePackages[strings.TrimSpace(m.Deb.PackageName)] {
		return nil, verr("ERR_CORE_PACKAGE_PROTECTED", "deb.package_name", fmt.Sprintf("package %q is a protected core system package", deb.ControlPackage))
	}
	if ProtectedCoreUnits[strings.TrimSpace(m.Deb.SystemdUnit)] {
		return nil, verr("ERR_CORE_UNIT_PROTECTED", "deb.systemd_unit", fmt.Sprintf("systemd unit %q is a protected core service", m.Deb.SystemdUnit))
	}
	if strings.TrimSpace(deb.ControlPackage) != m.Deb.PackageName {
		return nil, verr("ERR_DEB_BINDING_MISMATCH", "deb.package_name", fmt.Sprintf("deb Control Package %q != manifest %q", deb.ControlPackage, m.Deb.PackageName))
	}
	if strings.TrimSpace(deb.ControlVersion) != m.Version {
		return nil, verr("ERR_DEB_BINDING_MISMATCH", "version", fmt.Sprintf("deb Control Version %q != manifest %q", deb.ControlVersion, m.Version))
	}
	archOK := false
	for _, a := range m.NexViaCompat.Arch {
		if a == deb.ControlArch || deb.ControlArch == "all" {
			archOK = true
			break
		}
	}
	if !archOK {
		return nil, verr("ERR_PLATFORM_INCOMPATIBLE", "deb.arch", fmt.Sprintf("deb Architecture %q incompatible with %v", deb.ControlArch, m.NexViaCompat.Arch))
	}

	res := &DebInspectionResult{
		Admitted:  true,
		IsSandbox: false,
	}
	for _, rawPath := range deb.FilePaths {
		p := filepath.Clean("/" + strings.TrimPrefix(strings.TrimSpace(rawPath), "./"))
		if strings.Contains(rawPath, "..") {
			res.Admitted = false
			res.RejectedPaths = append(res.RejectedPaths, rawPath)
			continue
		}
		for _, prefix := range ProtectedCorePathPrefixes {
			if p == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(p, prefix) {
				res.Admitted = false
				res.RejectedPaths = append(res.RejectedPaths, p)
				break
			}
		}
		// Cross-app data/config isolation: forbid touching another app's isolated directories (AUD-P0-001)
		for _, appBase := range []string{"/etc/nexvia/apps/", "/var/lib/nexvia/apps/"} {
			if strings.HasPrefix(p, appBase) {
				rest := strings.TrimPrefix(p, appBase)
				owner := strings.SplitN(rest, "/", 2)[0]
				if owner != "" && owner != m.AppID {
					res.Admitted = false
					res.RejectedPaths = append(res.RejectedPaths, p)
				}
			}
		}
	}
	if !res.Admitted {
		return res, verr("ERR_DEB_FORBIDDEN_PATH", "deb.files", fmt.Sprintf("package attempts to write protected NexVia core paths: %s", strings.Join(res.RejectedPaths, ", ")))
	}
	if len(deb.MaintainerScripts) > 0 {
		res.MaintainerScriptsPresent = true
		res.HighPrivilegeWarning = fmt.Sprintf(
			"该 DEB 包含维护脚本（%s），安装时以宿主机高权限执行，不属于安全沙箱；静态路径检查仅作准入风险识别。",
			strings.Join(deb.MaintainerScripts, ", "),
		)
	}
	return res, nil
}

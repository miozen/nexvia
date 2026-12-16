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
	"/usr/sbin/nexvia-",
	"/usr/bin/nexvia-",
	"/boot/",
	"/lib/systemd/system/nexvia-ctl.service",
	"/lib/systemd/system/nexvia-api.service",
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

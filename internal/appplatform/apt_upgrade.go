package appplatform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// Keep APT's index and archive writes local to the upgrade, and override
// inherited per-host proxies and proxy autodetection explicitly.
func writeAppAPTConfig(dir, sourceList, sourceParts, mode, proxy string) (string, error) {
	selected := "DIRECT"
	switch mode {
	case "direct_wan":
	case "strict_proxy":
		u, err := url.Parse(proxy)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
			(u.Path != "" && u.Path != "/") || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5h") {
			return "", fmt.Errorf("invalid strict APT proxy endpoint")
		}
		selected = u.String()
	default:
		return "", fmt.Errorf("unsupported APT outbound %q", mode)
	}

	for _, name := range []string{"lists", "archives", "methods"} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			return "", err
		}
	}
	// Only HTTP and HTTPS may acquire remote objects. Local APT methods remain
	// available for signed local repositories and index processing.
	for _, method := range []string{"http", "https", "file", "copy", "gpgv", "sqv", "store", "rred"} {
		path := filepath.Join("/usr/lib/apt/methods", method)
		if _, err := os.Stat(path); err != nil {
			if method == "https" || method == "http" || method == "gpgv" {
				return "", err
			}
			continue
		}
		if err := os.Symlink(path, filepath.Join(dir, "methods", method)); err != nil {
			return "", err
		}
	}
	sourceList, sourceParts, err := stageAppAPTSources(dir, sourceList, sourceParts)
	if err != nil {
		return "", err
	}
	config := fmt.Sprintf(`
#clear Acquire::http::Proxy;
#clear Acquire::https::Proxy;
#clear Acquire::http::Proxy-Auto-Detect;
#clear Acquire::https::Proxy-Auto-Detect;
#clear Acquire::http::ProxyAutoDetect;
#clear Acquire::https::ProxyAutoDetect;
#clear Acquire::https::Verify-Peer;
#clear Acquire::https::Verify-Host;
#clear APT::Update::Pre-Invoke;
#clear APT::Update::Post-Invoke;
#clear APT::Update::Post-Invoke-Success;
Acquire::http::Proxy %q;
Acquire::https::Proxy %q;
Acquire::https::Verify-Peer "true";
Acquire::https::Verify-Host "true";
Acquire::EnableSrvRecords "false";
Acquire::AllowInsecureRepositories "false";
Acquire::AllowDowngradeToInsecureRepositories "false";
Acquire::AllowWeakRepositories "false";
APT::Get::AllowUnauthenticated "false";
APT::Update::Error-Mode "any";
Acquire::Retries "1";
Acquire::http::Timeout "15";
Acquire::https::Timeout "15";
Dir::Etc::sourcelist %q;
Dir::Etc::sourceparts %q;
Dir::Bin::Methods %q;
Dir::State::lists %q;
Dir::Cache::archives %q;
Dir::Cache::pkgcache "";
Dir::Cache::srcpkgcache "";
`, selected, selected, sourceList, sourceParts, filepath.Join(dir, "methods"), filepath.Join(dir, "lists"), filepath.Join(dir, "archives"))
	path := filepath.Join(dir, "nexvia-apt.conf")
	return path, store.AtomicWriteFile(path, []byte(config), 0o600)
}

var disabledAppAPTStanza = regexp.MustCompile(`(?im)^\s*Enabled:[ \t]*(no|false|0)[ \t]*$`)
var appAPTStanzaBoundary = regexp.MustCompile(`\n[ \t]*\n`)
var aptEnabledField = regexp.MustCompile(`(?im)^Enabled:`)
var insecureAppAPTSource = regexp.MustCompile(`(?i)\b(trusted|allow-insecure|allow-weak|allow-downgrade-to-insecure)\s*[:=]\s*(yes|true|1|on|enable|with)\b`)

func stageAppAPTSources(dir, sourceList, sourceParts string) (string, string, error) {
	stagedList := filepath.Join(dir, "sources.list")
	stagedParts := filepath.Join(dir, "sources.list.d")
	if err := os.MkdirAll(stagedParts, 0o755); err != nil {
		return "", "", err
	}
	paths := []string{sourceList}
	entries, err := os.ReadDir(sourceParts)
	if err != nil && !os.IsNotExist(err) {
		return "", "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() && (strings.HasSuffix(entry.Name(), ".list") || strings.HasSuffix(entry.Name(), ".sources")) {
			paths = append(paths, filepath.Join(sourceParts, entry.Name()))
		}
	}
	for i, path := range paths {
		raw, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", "", err
		}
		var active []string
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
			if line != "" {
				active = append(active, line)
			}
		}
		// The fixed ISO's hash-verified offline repository has a deliberately
		// unsigned file source. It is independent of signed online app upgrades.
		if filepath.Base(path) == "nexvia-offline.list" && strings.Join(active, "\n") == "deb [trusted=yes] file:/opt/nexvia-repo ./" {
			continue
		}
		if strings.HasSuffix(path, ".sources") {
			for _, stanza := range appAPTStanzaBoundary.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), -1) {
				var fields []string
				for _, line := range strings.Split(stanza, "\n") {
					if !strings.HasPrefix(strings.TrimSpace(line), "#") {
						fields = append(fields, line)
					}
				}
				clean := strings.Join(fields, "\n")
				if len(aptEnabledField.FindAllString(clean, -1)) == 1 && disabledAppAPTStanza.MatchString(clean) {
					continue
				}
				if insecureAppAPTSource.MatchString(strings.Join(strings.Fields(clean), " ")) {
					return "", "", fmt.Errorf("APT source %s explicitly bypasses archive signature verification", filepath.Base(path))
				}
			}
		} else {
			for _, line := range active {
				if insecureAppAPTSource.MatchString(line) {
					return "", "", fmt.Errorf("APT source %s explicitly bypasses archive signature verification", filepath.Base(path))
				}
			}
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", "", err
		}
		target := filepath.Join(stagedParts, filepath.Base(path))
		if i == 0 {
			target = stagedList
		}
		if err := store.AtomicWriteFile(target, raw, info.Mode().Perm()&0o644); err != nil {
			return "", "", err
		}
	}
	if _, err := os.Stat(stagedList); os.IsNotExist(err) {
		if err := store.AtomicWriteFile(stagedList, nil, 0o644); err != nil {
			return "", "", err
		}
	}
	return stagedList, stagedParts, nil
}

var aptLogURL = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)

func safeAPTError(out string) string {
	return truncateLog(aptLogURL.ReplaceAllStringFunc(out, func(value string) string {
		u, err := url.Parse(value)
		if err != nil {
			return "[redacted URL]"
		}
		return u.Scheme + "://" + u.Host
	}))
}

func (d *HostDriver) installedDEBVersion(ctx context.Context, pkg string) (string, error) {
	out, err := d.Runner.Run(ctx, "dpkg-query", "-W", "-f=${db:Status-Status}\\t${Version}", pkg)
	parts := strings.Fields(out)
	if err != nil || len(parts) != 2 || parts[0] != "installed" {
		return "", fmt.Errorf("cannot verify installed package %s: %v (%s)", pkg, err, safeAPTError(out))
	}
	return parts[1], nil
}

func (d *HostDriver) fetchAPTArchive(ctx context.Context, config, archives, pkg string, reinstall bool) (string, error) {
	args := []string{"-c", config, "-o", "Dir::Cache::archives=" + archives, "install", "-y", "--download-only", "--only-upgrade", "--no-remove", "--no-install-recommends"}
	if reinstall {
		args = append(args, "--reinstall")
	}
	out, err := d.Runner.Run(ctx, "apt-get", append(args, pkg)...)
	if err != nil {
		return "", fmt.Errorf("APT archive acquisition failed: %w (%s)", err, safeAPTError(out))
	}
	files, err := filepath.Glob(filepath.Join(archives, "*.deb"))
	if err != nil {
		return "", err
	}
	if len(files) > 1 {
		return "", fmt.Errorf("APT upgrade would acquire additional packages; component update requires independent dependency review")
	}
	if len(files) == 0 {
		return "", nil
	}
	return files[0], nil
}

type aptUpgradeRollback struct {
	record       AppRecord
	archive      []byte
	sha          string
	mutated      bool
	prevMetadata map[string][]byte
}

func (d *HostDriver) upgradeAPTApp(ctx context.Context, rec AppRecord, src AppUpdateSource, mode, proxy string, req AppUpgradeRequest, res AppUpgradeResult) (AppUpgradeResult, error) {
	pkg := strings.TrimSpace(src.APTPackage)
	if pkg == "" && rec.Manifest.Deb != nil {
		pkg = rec.Manifest.Deb.PackageName
	}
	if rec.InstallState != InstallInstalled || rec.Manifest.Deb == nil || pkg != rec.Manifest.Deb.PackageName ||
		ProtectedCorePackages[pkg] || ProtectedCoreUnits[rec.Manifest.Deb.SystemdUnit] || !validDebPackageName(pkg) {
		return res, fmt.Errorf("APT 包必须与已安装组件身份相同")
	}
	if hasCapability(rec.Manifest.Capabilities, CapProxyLevel2Handoff) {
		return res, fmt.Errorf("独立代理组件必须使用其专用可信升级入口")
	}
	current, err := d.installedDEBVersion(ctx, pkg)
	if err != nil {
		return res, err
	}
	if current != rec.InstalledVersion || current != rec.Manifest.Version {
		return res, fmt.Errorf("APT 运行版本 %s 与组件登记版本 %s 不一致", current, rec.InstalledVersion)
	}
	dir, err := os.MkdirTemp("", "nexvia-app-apt-*")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(dir)
	// _apt downloads into private subdirectories; the config itself is root-only.
	if err := os.Chmod(dir, 0o755); err != nil {
		return res, err
	}
	sourceList, sourceParts := "/etc/apt/sources.list", "/etc/apt/sources.list.d"
	if d.aptSourceList != "" {
		sourceList = d.aptSourceList
	}
	if d.aptSourceParts != "" {
		sourceParts = d.aptSourceParts
	}
	config, err := writeAppAPTConfig(dir, sourceList, sourceParts, mode, proxy)
	if err != nil {
		return res, err
	}
	out, err := d.Runner.Run(ctx, "apt-get", "-c", config, "update")
	if err != nil {
		return res, fmt.Errorf("APT source update failed: %w (%s)", err, safeAPTError(out))
	}
	candidateOut, err := d.Runner.Run(ctx, "apt-cache", "-c", config, "show", "--no-all-versions", pkg)
	if err != nil {
		return res, fmt.Errorf("read APT candidate: %w", err)
	}
	candidate := ""
	for _, line := range strings.Split(candidateOut, "\n") {
		if strings.HasPrefix(line, "Version:") {
			candidate = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
			break
		}
	}
	comparison, err := CompareDebianVersion(candidate, current)
	if err != nil || comparison < 0 {
		return res, fmt.Errorf("APT 候选版本不可用或低于已安装版本: %s", candidate)
	}
	if comparison == 0 {
		res.TargetVersion = current
		res.Message = "已安装版本为当前 APT 候选版本"
		return res, nil
	}
	archives := filepath.Join(dir, "archives")
	targetPath, err := d.fetchAPTArchive(ctx, config, archives, pkg+"="+candidate, false)
	if err != nil {
		return res, err
	}
	if targetPath == "" {
		return res, fmt.Errorf("APT 候选更新包未完整下载")
	}
	ctrl, err := d.Runner.Run(ctx, "dpkg-deb", "-f", targetPath, "Package", "Version", "Architecture")
	if err != nil {
		return res, err
	}
	targetVersion := ""
	for _, line := range strings.Split(ctrl, "\n") {
		if strings.HasPrefix(line, "Version:") {
			targetVersion = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
		}
	}
	cmp, err := CompareDebianVersion(targetVersion, current)
	if err != nil || cmp <= 0 || targetVersion != candidate {
		return res, fmt.Errorf("APT 候选版本 %s 不高于已安装版本 %s", targetVersion, current)
	}
	updated := rec.Manifest
	updated.Version = targetVersion
	if _, err := d.inspectStagedDebFailClosed(ctx, &updated, targetPath); err != nil {
		return res, err
	}
	data, err := os.ReadFile(targetPath)
	if err != nil {
		return res, err
	}
	res.TargetVersion = targetVersion
	res.ArtifactSHA256 = sha256Hex(data)
	if req.Preview {
		res.Message = "已通过 APT 仓库获取并检查升级包，请核对摘要后确认"
		return res, nil
	}
	if !strings.EqualFold(req.ConfirmedSHA256, res.ArtifactSHA256) {
		return res, fmt.Errorf("APT 升级包摘要尚未确认或已变化")
	}
	staged := filepath.Join(dir, "target.deb")
	if err := os.Rename(targetPath, staged); err != nil {
		return res, err
	}
	// Require a verified rollback artifact before modifying the installed package.
	oldPath := filepath.Join(d.appRollbackDir(rec.Manifest.AppID), fmt.Sprintf("%s_%s.deb", rec.Manifest.AppID, current))
	oldData, err := os.ReadFile(oldPath)
	expected := ""
	if len(rec.Manifest.Artifacts.Files) > 0 {
		expected = rec.Manifest.Artifacts.Files[0].SHA256
	}
	if err != nil || expected == "" || !strings.EqualFold(sha256Hex(oldData), expected) {
		oldPath, err = d.fetchAPTArchive(ctx, config, archives, pkg+"="+current, true)
		if err != nil || oldPath == "" {
			return res, fmt.Errorf("旧版本恢复制品无法从可信 APT 源取得，升级拒绝: %v", err)
		}
		oldData, err = os.ReadFile(oldPath)
		if err != nil {
			return res, err
		}
	}
	if expected == "" || expected == strings.Repeat("0", 64) || !strings.EqualFold(sha256Hex(oldData), expected) {
		return res, fmt.Errorf("旧版本制品与已登记的可信摘要不匹配，无法安全回退")
	}
	if _, err := d.inspectStagedDebFailClosed(ctx, &rec.Manifest, oldPath); err != nil {
		return res, err
	}
	updated.Artifacts = ArtifactsSpec{SourceType: "manual_offline", Files: []ArtifactFile{{Path: filepath.Base(staged), SHA256: res.ArtifactSHA256}}, Signature: SignatureSpec{Scheme: "none"}}
	inst, err := d.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest: &updated, DebFilePath: staged, ExpectedSHA: res.ArtifactSHA256,
		ConfirmedSHA256: req.ConfirmedSHA256, AdminRiskConfirmed: true,
		OutboundMode: mode, ProxyURL: proxy, StartAfter: req.StartAfter,
		aptRollback: &aptUpgradeRollback{record: rec, archive: oldData, sha: sha256Hex(oldData)},
	})
	res.TaskID = inst.TaskID
	res.CommandLog = append(res.CommandLog, inst.CommandLog...)
	if err != nil {
		return res, err
	}
	res.Message = fmt.Sprintf("已核实 %s 安装版本 %s", pkg, inst.App.InstalledVersion)
	return res, nil
}

func (d *HostDriver) prepareAPTRollback(ctx context.Context, existing AppRecord, plan *aptUpgradeRollback) error {
	if existing.InstalledVersion != plan.record.InstalledVersion || existing.Manifest.Deb.PackageName != plan.record.Manifest.Deb.PackageName {
		return fmt.Errorf("组件登记状态已变化，请重新预览 APT 更新")
	}
	pkg := existing.Manifest.Deb.PackageName
	if version, err := d.installedDEBVersion(ctx, pkg); err != nil || version != existing.InstalledVersion {
		return fmt.Errorf("组件实际版本已变化: %s %v", version, err)
	}
	if sha256Hex(plan.archive) != plan.sha {
		return fmt.Errorf("旧版本恢复制品摘要不符")
	}
	state, stateErr := d.Runner.Run(ctx, "systemctl", "is-active", existing.Manifest.Deb.SystemdUnit)
	switch strings.TrimSpace(state) {
	case "active":
		if stateErr != nil {
			return stateErr
		}
		existing.RunState = RunRunning
	case "inactive", "failed":
		existing.RunState = RunStopped
	default:
		return fmt.Errorf("无法确认旧组件运行态: %s %v", state, stateErr)
	}
	enabled, enabledErr := d.Runner.Run(ctx, "systemctl", "is-enabled", existing.Manifest.Deb.SystemdUnit)
	switch strings.TrimSpace(enabled) {
	case "enabled":
		if enabledErr != nil {
			return enabledErr
		}
		existing.EnableState = EnableEnabled
	case "disabled":
		existing.EnableState = EnableDisabled
	default:
		return fmt.Errorf("无法确认旧组件启用状态: %s %v", enabled, enabledErr)
	}
	plan.record = existing
	plan.prevMetadata = make(map[string][]byte)
	for _, name := range []string{"prev.apt.json", "prev_meta.json"} {
		data, err := os.ReadFile(filepath.Join(d.appRollbackDir(existing.Manifest.AppID), name))
		if err == nil {
			plan.prevMetadata[name] = data
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	oldPath := filepath.Join(d.appRollbackDir(existing.Manifest.AppID), fmt.Sprintf("%s_%s.deb", existing.Manifest.AppID, existing.InstalledVersion))
	return store.AtomicWriteFile(oldPath, plan.archive, 0o600)
}

func (d *HostDriver) restoreAPTRollback(ctx context.Context, plan *aptUpgradeRollback) error {
	rec := plan.record
	oldPath := filepath.Join(d.appRollbackDir(rec.Manifest.AppID), fmt.Sprintf("%s_%s.deb", rec.Manifest.AppID, rec.InstalledVersion))
	raw, err := os.ReadFile(oldPath)
	if err != nil || sha256Hex(raw) != plan.sha {
		return fmt.Errorf("旧版本恢复制品不可用: %v", err)
	}
	out, err := d.Runner.Run(ctx, "dpkg", "-i", "--force-confold", oldPath)
	if err != nil {
		return fmt.Errorf("APT 组件回退失败: %w (%s)", err, safeAPTError(out))
	}
	if ver, err := d.installedDEBVersion(ctx, rec.Manifest.Deb.PackageName); err != nil || ver != rec.InstalledVersion {
		return fmt.Errorf("回退后版本核验失败: %s %v", ver, err)
	}
	unit := rec.Manifest.Deb.SystemdUnit
	if _, err := d.Runner.Run(ctx, "systemctl", "daemon-reload"); err != nil {
		return err
	}
	action := "stop"
	if rec.RunState == RunRunning && !rec.ManualStopped {
		action = "restart"
	}
	if _, err := d.Runner.Run(ctx, "systemctl", action, unit); err != nil {
		return err
	}
	enable := "disable"
	if rec.EnableState == EnableEnabled {
		enable = "enable"
	}
	if _, err := d.Runner.Run(ctx, "systemctl", enable, unit); err != nil {
		return err
	}
	state, stateErr := d.Runner.Run(ctx, "systemctl", "is-active", unit)
	if (action == "restart" && (stateErr != nil || strings.TrimSpace(state) != "active")) ||
		(action == "stop" && strings.TrimSpace(state) != "inactive") {
		return fmt.Errorf("恢复后组件运行态不一致: %s %v", state, stateErr)
	}
	return d.PM.UpdateAppRecord(rec)
}

func (d *HostDriver) verifyAPTInstalled(ctx context.Context, m AppManifest, startAfter bool) error {
	version, err := d.installedDEBVersion(ctx, m.Deb.PackageName)
	if err != nil || version != m.Version {
		return fmt.Errorf("APT 安装版本不一致: %s %v", version, err)
	}
	unit := m.Deb.SystemdUnit
	action := "stop"
	enable := "disable"
	if startAfter {
		action, enable = "restart", "enable"
	}
	if _, err := d.Runner.Run(ctx, "systemctl", "daemon-reload"); err != nil {
		return err
	}
	if _, err := d.Runner.Run(ctx, "systemctl", action, unit); err != nil {
		return err
	}
	if _, err := d.Runner.Run(ctx, "systemctl", enable, unit); err != nil {
		return err
	}
	state, stateErr := d.Runner.Run(ctx, "systemctl", "is-active", unit)
	if startAfter && (stateErr != nil || strings.TrimSpace(state) != "active") {
		return fmt.Errorf("APT 组件服务启动回读失败: %s %v", state, stateErr)
	}
	if !startAfter && strings.TrimSpace(state) != "inactive" {
		return fmt.Errorf("APT 组件服务停止回读失败: %s %v", state, stateErr)
	}
	return nil
}

func (d *HostDriver) writeAPTRollback(plan aptUpgradeRollback) error {
	raw, err := json.Marshal(struct {
		Record AppRecord `json:"record"`
		SHA256 string    `json:"sha256"`
	}{plan.record, plan.sha})
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(filepath.Join(d.appRollbackDir(plan.record.Manifest.AppID), "prev.apt.json"), raw, 0o600)
}

func (d *HostDriver) readAPTRollback(appID string) (*aptUpgradeRollback, error) {
	raw, err := os.ReadFile(filepath.Join(d.appRollbackDir(appID), "prev.apt.json"))
	if err != nil {
		return nil, err
	}
	var doc struct {
		Record AppRecord `json:"record"`
		SHA256 string    `json:"sha256"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if doc.Record.Manifest.AppID != appID || doc.Record.Manifest.Deb == nil || doc.SHA256 == "" {
		return nil, fmt.Errorf("invalid APT rollback record")
	}
	return &aptUpgradeRollback{record: doc.Record, sha: doc.SHA256}, nil
}

func (d *HostDriver) compensateAPTUpgrade(plan *aptUpgradeRollback, cause error) error {
	if plan == nil || !plan.mutated {
		return cause
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := d.restoreAPTRollback(ctx, plan); err != nil {
		rec := plan.record
		rec.RunState = RunFailed
		rec.HealthState = HealthUnknown
		rec.LastError = err.Error()
		return errors.Join(cause, err, d.PM.UpdateAppRecord(rec))
	}
	var persistErr error
	for _, name := range []string{"prev.apt.json", "prev_meta.json"} {
		path := filepath.Join(d.appRollbackDir(plan.record.Manifest.AppID), name)
		if data, ok := plan.prevMetadata[name]; ok {
			persistErr = errors.Join(persistErr, store.AtomicWriteFile(path, data, 0o600))
		} else if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			persistErr = errors.Join(persistErr, err)
		}
	}
	return errors.Join(cause, persistErr)
}

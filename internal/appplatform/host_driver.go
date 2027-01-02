package appplatform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// HostCommandRunner abstracts host OS binary execution so real Debian 13 hosts run actual
// dpkg / systemctl / docker / docker-compose binaries while tests can inject failure modes.
type HostCommandRunner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

type OSCommandRunner struct{}

func (OSCommandRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

// HostDriver executes real host-level lifecycle operations for arbitrary contract-compliant app_id.
// Closes GAP-APP-01 (APP-R01).
type HostDriver struct {
	PM                   *PlatformManager
	Runner               HostCommandRunner
	ConfigRoot           string // default: /etc/nexvia/apps
	DataRoot             string // default: /var/lib/nexvia/apps
	RollbackRoot         string // default: <stateDir>/app-rollback
	BackupRoot           string // default: <stateDir>/app-backups
	aptSourceList        string // isolated APT test source override
	aptSourceParts       string
	pullComposeImage     func(context.Context, string, OutboundPullPolicy, string, bool) (*PulledImageResult, error)
	CurrentNexViaVersion string // default: 0.20.0 (server-owned; NEVER client-supplied)
}

func NewHostDriver(pm *PlatformManager) *HostDriver {
	stateDir := ""
	if pm != nil {
		stateDir = pm.stateDir
	}
	if stateDir == "" {
		stateDir = "/var/lib/nexvia"
	}
	return &HostDriver{
		PM:           pm,
		Runner:       OSCommandRunner{},
		ConfigRoot:   "/etc/nexvia/apps",
		DataRoot:     "/var/lib/nexvia/apps",
		RollbackRoot: filepath.Join(stateDir, "app-rollback"),
		BackupRoot:   filepath.Join(stateDir, "app-backups"),
	}
}

func (d *HostDriver) appConfigDir(appID string) string {
	return filepath.Join(d.ConfigRoot, appID)
}

func (d *HostDriver) appDataDir(appID string) string {
	return filepath.Join(d.DataRoot, appID)
}

func (d *HostDriver) appRollbackDir(appID string) string {
	return filepath.Join(d.RollbackRoot, appID)
}

// HostInstallRequest carries everything needed to install or upgrade a DEB or Compose app
// (online repo URL, offline base64 DEB, offline bundle, or generic Compose YAML).
type HostInstallRequest struct {
	Manifest       *AppManifest         `json:"manifest,omitempty"`
	GenericCompose *GenericComposeInput `json:"generic_compose,omitempty"`
	Eval           TrustEvalInput       `json:"eval"`

	// DEB artifact sources (one of: DebBase64, DebFilePath, DebURL)
	aptRollback        *aptUpgradeRollback // internal APT-verified recovery artifact
	DebBase64          string              `json:"deb_base64,omitempty"`
	DebFilePath        string              `json:"deb_file_path,omitempty"`
	DebURL             string              `json:"deb_url,omitempty"`
	ExpectedSHA        string              `json:"expected_sha256,omitempty"`
	Minisig            string              `json:"minisig,omitempty"`
	AdminRiskConfirmed bool                `json:"admin_risk_confirmed,omitempty"`
	ConfirmedSHA256    string              `json:"confirmed_sha256,omitempty"` // Binds admin risk confirmation to exact artifact digest (AUD-P0-001)

	// Compose artifact sources
	ComposeYAML      string              `json:"compose_yaml,omitempty"`
	ComposeEnv       map[string]string   `json:"compose_env,omitempty"`
	composeUpgrade   *composeUpgradePlan // internal verified online pull, never decoded from IPC
	ImageTarPath     string              `json:"image_tar_path,omitempty"`
	AllowHighRisk    bool                `json:"allow_high_risk,omitempty"`
	OutboundMode     string              `json:"outbound_mode,omitempty"`     // direct_wan | strict_proxy
	ProxyURL         string              `json:"proxy_url,omitempty"`         // used when strict_proxy
	BackupPassphrase string              `json:"backup_passphrase,omitempty"` // optional pre-upgrade age backup passphrase
	StartAfter       *bool               `json:"start_after,omitempty"`       // default true
}

type HostInstallResult struct {
	TaskID         string               `json:"task_id"`
	App            AppRecord            `json:"app"`
	Trust          TrustDecision        `json:"trust"`
	Action         string               `json:"action"` // install | upgrade
	DebRiskReport  *DebInspectionResult `json:"deb_risk_report,omitempty"`
	ComposeSHA256  string               `json:"compose_resolved_sha256,omitempty"`
	PreBackupFile  string               `json:"pre_backup_file,omitempty"`
	CommandLog     []string             `json:"command_log,omitempty"`
	SecurityNotice string               `json:"security_notice,omitempty"`
}

// InstallOrUpgrade executes a real host install or upgrade for any dynamic app_id.
func (d *HostDriver) InstallOrUpgrade(ctx context.Context, req HostInstallRequest) (HostInstallResult, error) {
	if d.PM == nil {
		return HostInstallResult{}, errors.New("platform manager not initialized")
	}

	// 1. Resolve manifest (either explicit manifest or auto-generated from GenericCompose)
	var m AppManifest
	composeYAML := req.ComposeYAML
	composeEnv := req.ComposeEnv
	if req.Manifest != nil {
		m = *req.Manifest
	} else if req.GenericCompose != nil {
		gen, err := GenerateGenericComposeManifest(*req.GenericCompose)
		if err != nil {
			return HostInstallResult{}, err
		}
		m = *gen
		if composeYAML == "" {
			composeYAML = req.GenericCompose.ComposeYAML
		}
		if len(composeEnv) == 0 && len(req.GenericCompose.Params) > 0 {
			composeEnv = req.GenericCompose.Params
		}
	} else {
		return HostInstallResult{}, verr("ERR_MANIFEST_INVALID", "manifest", "manifest or generic_compose is required")
	}

	if err := ValidateManifest(&m); err != nil {
		return HostInstallResult{}, err
	}
	// AUD-P0-001: Hard-block reserved core app_ids, core packages, and core systemd units BEFORE any host action.
	if m.AppID == "nexvia-base" || m.AppID == "nexvia" || m.AppID == "system" || m.AppID == "core" {
		return HostInstallResult{}, verr("ERR_CORE_APPID_PROTECTED", "app_id", fmt.Sprintf("app_id %q is reserved for NexVia core system", m.AppID))
	}
	if m.DeployType == "deb" && m.Deb != nil {
		if ProtectedCorePackages[strings.TrimSpace(m.Deb.PackageName)] {
			return HostInstallResult{}, verr("ERR_CORE_PACKAGE_PROTECTED", "deb.package_name", fmt.Sprintf("package %q is a protected core system package", m.Deb.PackageName))
		}
		if ProtectedCoreUnits[strings.TrimSpace(m.Deb.SystemdUnit)] {
			return HostInstallResult{}, verr("ERR_CORE_UNIT_PROTECTED", "deb.systemd_unit", fmt.Sprintf("systemd unit %q is a protected core service", m.Deb.SystemdUnit))
		}
	}

	// AUD-P0-001: Backend independently stages artifact, computes SHA256, verifies minisign signature,
	// and inspects dpkg-deb metadata. Client-supplied Eval.IntegrityValid / SignatureCryptValid /
	// CurrentArch / CurrentNexViaVersion / MissingDeps are COMPLETELY IGNORED.
	curVer := d.CurrentNexViaVersion
	if curVer == "" {
		curVer = "0.20.0"
	}
	adminConfirmed := req.AdminRiskConfirmed || req.Eval.AdminRiskConfirmed

	var stagedDebPath string
	var stagedDebBytes []byte
	var stagedDebSHA string
	var preInspectedDeb *DebInspectionResult
	defer func() {
		if stagedDebPath != "" {
			_ = os.Remove(stagedDebPath)
		}
	}()

	serverEval := TrustEvalInput{
		IntegrityValid:           false,
		SignatureCryptValid:      false,
		CurrentNexViaVersion:     curVer,
		CurrentArch:              CurrentPlatformArch,
		AdminRiskConfirmed:       adminConfirmed,
		AllowAuthorizedRollback:  req.Eval.AllowAuthorizedRollback,
		AllowDevTestNexProxyAuth: req.Eval.AllowDevTestNexProxyAuth,
	}

	if m.DeployType == "deb" {
		rawDeb, err := d.acquireDebBytes(ctx, req)
		if err != nil {
			return HostInstallResult{}, err
		}
		sum := sha256.Sum256(rawDeb)
		stagedDebSHA = hex.EncodeToString(sum[:])

		// Bind digest against manifest & optional expected_sha256 & optional confirmed_sha256
		expected := strings.TrimSpace(req.ExpectedSHA)
		manifestSHA := ""
		if len(m.Artifacts.Files) > 0 {
			cand := strings.TrimSpace(m.Artifacts.Files[0].SHA256)
			if cand != "" && cand != "0000000000000000000000000000000000000000000000000000000000000000" {
				manifestSHA = cand
			}
		}
		digestOK := true
		if expected != "" && !strings.EqualFold(expected, stagedDebSHA) {
			digestOK = false
		}
		if manifestSHA != "" && !strings.EqualFold(manifestSHA, stagedDebSHA) {
			digestOK = false
		}
		if req.ConfirmedSHA256 != "" && !strings.EqualFold(strings.TrimSpace(req.ConfirmedSHA256), stagedDebSHA) {
			return HostInstallResult{}, verr("ERR_CONFIRM_DIGEST_MISMATCH", "confirmed_sha256", "admin risk confirmation digest does not match actual artifact sha256")
		}
		serverEval.IntegrityValid = digestOK

		// Cryptographically verify minisign signature on exact staged bytes
		if m.Artifacts.Signature.Scheme == "minisign" {
			if strings.TrimSpace(req.Minisig) != "" {
				if k, ok := d.PM.Trust.GetKey(m.Artifacts.Signature.KeyID); ok && !k.Revoked {
					if vErr := VerifyMinisign(rawDeb, req.Minisig, k.PublicKey); vErr == nil {
						serverEval.SignatureCryptValid = true
					}
				}
			}
		}

		// Stage immutable temp file (0600) for dpkg-deb inspection and subsequent dpkg -i (anti-TOCTOU)
		tmpFile, err := os.CreateTemp("", fmt.Sprintf("nexvia-staged-%s-*.deb", m.AppID))
		if err != nil {
			return HostInstallResult{}, err
		}
		stagedDebPath = tmpFile.Name()
		if err := tmpFile.Chmod(0o600); err != nil {
			_ = tmpFile.Close()
			return HostInstallResult{}, err
		}
		if _, err := tmpFile.Write(rawDeb); err != nil {
			_ = tmpFile.Close()
			return HostInstallResult{}, err
		}
		if err := tmpFile.Close(); err != nil {
			return HostInstallResult{}, err
		}
		stagedDebBytes = rawDeb

		// Fail-closed dpkg-deb metadata & path inspection BEFORE Trust admission or any dpkg -i!
		rep, admErr := d.inspectStagedDebFailClosed(ctx, &m, stagedDebPath)
		if admErr != nil {
			return HostInstallResult{}, admErr
		}
		preInspectedDeb = rep
	} else if m.DeployType == "docker_compose" {
		if strings.TrimSpace(composeYAML) == "" {
			return HostInstallResult{}, verr("ERR_COMPOSE_EMPTY", "compose_yaml", "compose_yaml is required for compose deployment")
		}
		cSum := sha256.Sum256([]byte(composeYAML))
		cSHA := hex.EncodeToString(cSum[:])
		if req.ConfirmedSHA256 != "" && !strings.EqualFold(strings.TrimSpace(req.ConfirmedSHA256), cSHA) {
			return HostInstallResult{}, verr("ERR_CONFIRM_DIGEST_MISMATCH", "confirmed_sha256", "admin risk confirmation digest does not match actual compose_yaml sha256")
		}
		serverEval.IntegrityValid = true
		if m.Artifacts.Signature.Scheme == "minisign" && strings.TrimSpace(req.Minisig) != "" {
			if k, ok := d.PM.Trust.GetKey(m.Artifacts.Signature.KeyID); ok && !k.Revoked {
				if vErr := VerifyMinisign([]byte(composeYAML), req.Minisig, k.PublicKey); vErr == nil {
					serverEval.SignatureCryptValid = true
				}
			}
		}
	}

	// 2. Evaluate 6-tier Trust & Capability boundary using SERVER-DERIVED facts ONLY
	decision := d.PM.Trust.EvaluateTrust(&m, serverEval)
	if !decision.Allowed {
		return HostInstallResult{}, fmt.Errorf("%s", decision.Reason)
	}

	// Determine install vs upgrade
	existing, exists := d.PM.GetApp(m.AppID)
	action := "install"
	if exists && existing.InstallState == InstallInstalled {
		action = "upgrade"
	}

	// 3. Acquire persistent per-app concurrency lock
	task, err := d.PM.BeginTask(m.AppID, action)
	if err != nil {
		return HostInstallResult{}, err
	}

	res := HostInstallResult{
		TaskID: task.TaskID,
		Trust:  decision,
		Action: action,
	}

	var opErr error
	defer func() {
		d.PM.FinishTask(task.TaskID, m.AppID, opErr)
	}()

	// 4. Pre-upgrade automatic backup & rollback snapshot (AUD-P1-008: never silently ignore backup failure)
	if req.composeUpgrade != nil {
		current, found := d.PM.GetApp(m.AppID)
		if !found || current.InstallState != InstallInstalled || current.Manifest.DeployType != "docker_compose" {
			opErr = fmt.Errorf("Compose 应用状态在拉取期间已变更")
			return res, opErr
		}
		existing = current
		if err := d.prepareComposeUpgrade(ctx, current, req.composeUpgrade); err != nil {
			opErr = err
			return res, opErr
		}
	} else if action == "upgrade" {
		if req.aptRollback != nil {
			current, found := d.PM.GetApp(m.AppID)
			if !found || current.InstallState != InstallInstalled || current.Manifest.Deb == nil {
				opErr = fmt.Errorf("组件安装状态已变化")
				return res, opErr
			}
			existing = current
			if err := d.prepareAPTRollback(ctx, existing, req.aptRollback); err != nil {
				opErr = err
				return res, opErr
			}
		}
		bFile, bErr := d.createRollbackSnapshot(m.AppID, existing, req.BackupPassphrase)
		if bErr != nil {
			opErr = fmt.Errorf("pre-upgrade rollback/backup snapshot failed: %w", bErr)
			return res, opErr
		}
		res.PreBackupFile = bFile
		if req.aptRollback != nil {
			if err := d.writeAPTRollback(*req.aptRollback); err != nil {
				opErr = err
				return res, opErr
			}
		}
	} else if req.aptRollback != nil {
		opErr = fmt.Errorf("APT 更新仅允许已安装组件")
		return res, opErr
	}

	// Ensure isolated app directories exist
	cfgDir := d.appConfigDir(m.AppID)
	dataDir := d.appDataDir(m.AppID)
	if err := os.MkdirAll(cfgDir, 0o750); err != nil {
		opErr = fmt.Errorf("create app config dir: %w", err)
		return res, opErr
	}
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		opErr = fmt.Errorf("create app data dir: %w", err)
		return res, opErr
	}

	startAfter := true
	if req.StartAfter != nil {
		startAfter = *req.StartAfter
	} else if req.composeUpgrade != nil {
		startAfter = req.composeUpgrade.snapshot.Record.RunState == RunRunning
	} else if req.aptRollback != nil {
		startAfter = req.aptRollback.record.RunState == RunRunning && !req.aptRollback.record.ManualStopped
	}

	switch m.DeployType {
	case "deb":
		res.DebRiskReport = preInspectedDeb
		opErr = d.executeStagedDEBInstall(ctx, &m, stagedDebPath, stagedDebBytes, stagedDebSHA, startAfter, req.aptRollback, &res)
		if req.aptRollback != nil && opErr == nil {
			opErr = d.verifyAPTInstalled(ctx, m, startAfter)
		}
	case "docker_compose":
		if req.composeUpgrade != nil {
			opErr = d.executeVerifiedComposeUpgrade(ctx, existing, req.composeUpgrade, startAfter, &res)
		} else {
			opErr = d.executeComposeInstall(ctx, &m, req, composeYAML, composeEnv, startAfter, &res)
		}
	default:
		opErr = verr("ERR_MANIFEST_INVALID", "deploy_type", "unsupported deploy_type")
	}
	if opErr != nil {
		opErr = d.compensateComposeUpgrade(req.composeUpgrade, opErr)
		opErr = d.compensateAPTUpgrade(req.aptRollback, opErr)
		return res, opErr
	}

	// 5. Commit app record and probe real runtime/health state
	var rec *AppRecord
	if req.composeUpgrade != nil || req.aptRollback != nil {
		updated := existing
		updated.InstalledVersion = m.Version
		updated.Manifest = m
		updated.TrustCategory = decision.Category
		rec = &updated
	} else {
		rec, err = d.PM.InstallAppRecord(m, decision)
	}
	if err != nil {
		opErr = d.compensateAPTUpgrade(req.aptRollback, d.compensateComposeUpgrade(req.composeUpgrade, err))
		return res, opErr
	}
	if req.composeUpgrade != nil {
		rec.ComposeImages = req.composeUpgrade.identities
	}
	if !startAfter {
		rec.RunState = RunStopped
		rec.EnableState = EnableDisabled
		rec.ManualStopped = true
	} else {
		probed := d.probeState(ctx, *rec)
		if req.composeUpgrade != nil && (probed.RunState != RunRunning || probed.HealthState == HealthUnhealthy) {
			opErr = d.compensateComposeUpgrade(req.composeUpgrade, fmt.Errorf("Compose 运行状态复核失败: %s %s", probed.RunState, probed.LastError))
			return res, opErr
		}
		rec.EnableState = EnableEnabled
		rec.ManualStopped = false
		rec.RunState = probed.RunState
		rec.HealthState = probed.HealthState
		rec.LastHealthAtUTC = time.Now().UTC().Format(time.RFC3339)
		rec.LastError = probed.LastError
	}
	if err := d.PM.UpdateAppRecord(*rec); err != nil {
		opErr = d.compensateAPTUpgrade(req.aptRollback, d.compensateComposeUpgrade(req.composeUpgrade, err))
		return res, opErr
	}
	res.App = *rec
	return res, nil
}

func (d *HostDriver) acquireDebBytes(ctx context.Context, req HostInstallRequest) ([]byte, error) {
	if req.DebBase64 != "" {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(req.DebBase64))
		if err != nil {
			return nil, fmt.Errorf("decode deb_base64: %w", err)
		}
		return raw, nil
	}
	if req.DebFilePath != "" {
		raw, err := os.ReadFile(req.DebFilePath)
		if err != nil {
			return nil, fmt.Errorf("read deb_file_path: %w", err)
		}
		return raw, nil
	}
	if req.DebURL != "" {
		raw, err := d.downloadWithOutboundPolicy(ctx, req.DebURL, req.OutboundMode, req.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("download deb: %w", err)
		}
		return raw, nil
	}
	return nil, verr("ERR_DEB_MISSING", "deb_file_path", "DEB installation requires deb_base64, deb_file_path, or deb_url")
}

// inspectStagedDebFailClosed enforces fail-closed dpkg-deb metadata & path inspection (AUD-P0-001).
// Any metadata extraction failure rejects the installation BEFORE dpkg -i.
func (d *HostDriver) inspectStagedDebFailClosed(ctx context.Context, m *AppManifest, debPath string) (*DebInspectionResult, error) {
	contentsOut, err := d.Runner.Run(ctx, "dpkg-deb", "--contents", debPath)
	if err != nil {
		return nil, verr("ERR_DEB_INSPECT_FAILED", "deb", fmt.Sprintf("dpkg-deb --contents failed (fail-closed): %v (%s)", err, truncateLog(contentsOut)))
	}
	ctrlOut, err := d.Runner.Run(ctx, "dpkg-deb", "-f", debPath, "Package", "Version", "Architecture")
	if err != nil {
		return nil, verr("ERR_DEB_INSPECT_FAILED", "deb", fmt.Sprintf("dpkg-deb -f control failed (fail-closed): %v (%s)", err, truncateLog(ctrlOut)))
	}
	var pkgName, ctrlVer, ctrlArch string
	for _, ln := range strings.Split(ctrlOut, "\n") {
		if strings.HasPrefix(ln, "Package:") {
			pkgName = strings.TrimSpace(strings.TrimPrefix(ln, "Package:"))
		} else if strings.HasPrefix(ln, "Version:") {
			ctrlVer = strings.TrimSpace(strings.TrimPrefix(ln, "Version:"))
		} else if strings.HasPrefix(ln, "Architecture:") {
			ctrlArch = strings.TrimSpace(strings.TrimPrefix(ln, "Architecture:"))
		}
	}
	if pkgName == "" || ctrlVer == "" || ctrlArch == "" {
		return nil, verr("ERR_DEB_INSPECT_FAILED", "deb", "incomplete dpkg-deb control metadata (Package/Version/Architecture required)")
	}
	files := parseDpkgContentsPaths(contentsOut)
	return InspectDebAdmission(m, DebInspectionInput{
		ControlPackage: pkgName,
		ControlVersion: ctrlVer,
		ControlArch:    ctrlArch,
		FilePaths:      files,
	})
}

func (d *HostDriver) executeStagedDEBInstall(ctx context.Context, m *AppManifest, debPath string, rawDeb []byte, expectedSHA string, startAfter bool, aptPlan *aptUpgradeRollback, res *HostInstallResult) error {
	// Honest R03 security boundary disclosure
	res.SecurityNotice = "DEB maintainer scripts run with root privileges and are NOT a security sandbox; static inspection provides risk visibility only."

	// Anti-TOCTOU re-verification of staged file digest immediately prior to dpkg -i (AUD-P0-001)
	checkRaw, err := os.ReadFile(debPath)
	if err != nil {
		return fmt.Errorf("re-read staged deb: %w", err)
	}
	reSum := sha256.Sum256(checkRaw)
	if !strings.EqualFold(hex.EncodeToString(reSum[:]), expectedSHA) {
		return verr("ERR_ARTIFACT_DRIFT", "deb", "staged deb digest changed between verification and execution (anti-TOCTOU rejected)")
	}

	// Preserve a copy in rollback cache so rollback can reinstall this exact .deb
	rbDir := d.appRollbackDir(m.AppID)
	_ = os.MkdirAll(rbDir, 0o750)
	if err := store.AtomicWriteFile(filepath.Join(rbDir, fmt.Sprintf("%s_%s.deb", m.AppID, m.Version)), rawDeb, 0o600); err != nil && aptPlan != nil {
		return err
	}

	// Execute real dpkg -i on the verified immutable staged file
	if aptPlan != nil {
		aptPlan.mutated = true
	}
	out, err := d.Runner.Run(ctx, "dpkg", "-i", "--force-confold", debPath)
	res.CommandLog = append(res.CommandLog, fmt.Sprintf("dpkg -i --force-confold %s => %s", filepath.Base(debPath), truncateLog(out)))
	if err != nil {
		if aptPlan != nil {
			return fmt.Errorf("dpkg -i rejected staged APT package: %w (%s)", err, truncateLog(out))
		}
		// Attempt dependency repair via apt-get -f install (no-install-recommends)
		fixOut, fixErr := d.Runner.Run(ctx, "apt-get", "install", "-f", "-y", "--no-install-recommends")
		res.CommandLog = append(res.CommandLog, fmt.Sprintf("apt-get install -f => %s", truncateLog(fixOut)))
		if fixErr != nil {
			return fmt.Errorf("dpkg -i failed: %v (%s); apt-get -f failed: %v", err, out, fixErr)
		}
	}

	// Reload systemd & enable/start service when systemd is present
	if m.Deb != nil && m.Deb.SystemdUnit != "" {
		if out, err := d.Runner.Run(ctx, "systemctl", "daemon-reload"); err == nil {
			res.CommandLog = append(res.CommandLog, "systemctl daemon-reload => ok")
		} else {
			res.CommandLog = append(res.CommandLog, fmt.Sprintf("systemctl daemon-reload => %s", truncateLog(out)))
		}
		if startAfter {
			if out, err := d.Runner.Run(ctx, "systemctl", "enable", "--now", m.Deb.SystemdUnit); err == nil {
				res.CommandLog = append(res.CommandLog, fmt.Sprintf("systemctl enable --now %s => ok", m.Deb.SystemdUnit))
			} else {
				res.CommandLog = append(res.CommandLog, fmt.Sprintf("systemctl enable --now %s => %s", m.Deb.SystemdUnit, truncateLog(out)))
			}
		}
	}
	return nil
}

func (d *HostDriver) executeComposeInstall(ctx context.Context, m *AppManifest, req HostInstallRequest, composeYAML string, composeEnv map[string]string, startAfter bool, res *HostInstallResult) error {
	if strings.TrimSpace(composeYAML) == "" {
		return verr("ERR_COMPOSE_EMPTY", "compose_yaml", "compose_yaml is required for compose deployment")
	}

	cfgDir := d.appConfigDir(m.AppID)
	ymlPath := filepath.Join(cfgDir, "docker-compose.yml")
	envPath := filepath.Join(cfgDir, ".env")

	if err := store.AtomicWriteFile(ymlPath, []byte(composeYAML), 0o640); err != nil {
		return fmt.Errorf("write docker-compose.yml: %w", err)
	}
	if len(composeEnv) > 0 {
		if err := store.AtomicWriteFile(envPath, RenderDotEnv(composeEnv), 0o600); err != nil {
			return fmt.Errorf("write .env: %w", err)
		}
	}

	// 1. Resolve final Compose JSON via `docker compose config --format json` (R04)
	args := []string{"compose", "-f", ymlPath}
	if _, err := os.Stat(envPath); err == nil {
		args = append(args, "--env-file", envPath)
	}
	args = append(args, "config", "--format", "json")
	resolvedJSONStr, err := d.Runner.Run(ctx, "docker", args...)
	if err != nil {
		return fmt.Errorf("docker compose config failed: %v (%s)", err, truncateLog(resolvedJSONStr))
	}

	// 2. Inspect resolved JSON against R04 security guard
	secRep, err := InspectResolvedComposeJSON([]byte(resolvedJSONStr), ComposePolicyOptions{
		AppID:               m.AppID,
		RequirePinnedDigest: true,
		AllowMutableTag:     true,
		AllowBuild:          false,
		AllowPrivileged:     req.AllowHighRisk,
		AllowHostNetwork:    req.AllowHighRisk,
	})
	if err != nil {
		return err
	}
	if !secRep.Admitted {
		return fmt.Errorf("compose security guard rejected deployment: %s", strings.Join(secRep.Violations, "; "))
	}

	// 3. Persist locked .resolved.yml & SHA256
	resolvedYAMLArgs := []string{"compose", "-f", ymlPath}
	if _, err := os.Stat(envPath); err == nil {
		resolvedYAMLArgs = append(resolvedYAMLArgs, "--env-file", envPath)
	}
	resolvedYAMLArgs = append(resolvedYAMLArgs, "config")
	resolvedYAMLStr, err := d.Runner.Run(ctx, "docker", resolvedYAMLArgs...)
	if err != nil {
		return fmt.Errorf("docker compose config (yaml) failed: %v", err)
	}
	resolvedPath := filepath.Join(cfgDir, ".resolved.yml")
	if err := store.AtomicWriteFile(resolvedPath, []byte(resolvedYAMLStr), 0o640); err != nil {
		return err
	}
	rSum := sha256.Sum256([]byte(resolvedYAMLStr))
	res.ComposeSHA256 = hex.EncodeToString(rSum[:])
	// AUD-P1-007: Persist verified resolved SHA256 lock for anti-drift verification on start/restart
	if err := writeComposeLock(cfgDir, res.ComposeSHA256); err != nil {
		return fmt.Errorf("write compose lock: %w", err)
	}

	// Save copy in rollback dir
	rbDir := d.appRollbackDir(m.AppID)
	_ = os.MkdirAll(rbDir, 0o750)
	_ = store.AtomicWriteFile(filepath.Join(rbDir, "docker-compose.yml"), []byte(composeYAML), 0o640)
	_ = store.AtomicWriteFile(filepath.Join(rbDir, ".resolved.yml"), []byte(resolvedYAMLStr), 0o640)

	// 4. Load offline image tar if provided (never bypass outbound policy at startup!)
	if req.ImageTarPath != "" {
		loadOut, loadErr := d.Runner.Run(ctx, "docker", "load", "-i", req.ImageTarPath)
		res.CommandLog = append(res.CommandLog, fmt.Sprintf("docker load -i %s => %s", filepath.Base(req.ImageTarPath), truncateLog(loadOut)))
		if loadErr != nil {
			return fmt.Errorf("docker load failed: %v (%s)", loadErr, loadOut)
		}
	}

	// 5. Execute `docker compose up -d --pull=never --no-build --remove-orphans`
	if startAfter {
		project := "nexvia-app-" + m.AppID
		if m.Compose != nil && m.Compose.ProjectName != "" {
			project = m.Compose.ProjectName
		}
		upOut, upErr := d.Runner.Run(ctx, "docker", "compose", "-p", project, "-f", resolvedPath, "up", "-d", "--pull=never", "--no-build", "--remove-orphans")
		res.CommandLog = append(res.CommandLog, fmt.Sprintf("docker compose -p %s up -d --pull=never --no-build => %s", project, truncateLog(upOut)))
		if upErr != nil {
			return fmt.Errorf("docker compose up failed: %v (%s)", upErr, upOut)
		}
	}
	return nil
}

// ControlApp performs real start/stop/restart/enable/disable/probe for any dynamic app_id.
func (d *HostDriver) ControlApp(ctx context.Context, appID, action string) (AppRecord, error) {
	rec, ok := d.PM.GetApp(appID)
	if !ok || rec.InstallState != InstallInstalled {
		return AppRecord{}, fmt.Errorf("app %q is not installed", appID)
	}

	switch action {
	case "start", "stop", "restart", "enable", "disable", "probe":
	default:
		return AppRecord{}, fmt.Errorf("unsupported control action %q", action)
	}

	if action == "probe" {
		previous := rec
		probed := d.probeState(ctx, rec)
		rec.RunState = probed.RunState
		rec.HealthState = probed.HealthState
		rec.LastHealthAtUTC = time.Now().UTC().Format(time.RFC3339)
		rec.LastError = probed.LastError
		return rec, d.PM.UpdateAppObservation(previous, rec)
	}

	// AUD-P1-008: Acquire per-app lifecycle lock for mutating control actions
	task, err := d.PM.BeginTask(appID, "control:"+action)
	if err != nil {
		return rec, err
	}
	var opErr error
	defer func() {
		d.PM.FinishTask(task.TaskID, appID, opErr)
	}()

	updated, err := d.controlAppLocked(ctx, rec, action)
	opErr = err
	return updated, err
}

func (d *HostDriver) controlAppLocked(ctx context.Context, rec AppRecord, action string) (AppRecord, error) {
	appID := rec.Manifest.AppID
	switch rec.Manifest.DeployType {
	case "deb":
		svc := ""
		if rec.Manifest.Deb != nil {
			svc = rec.Manifest.Deb.SystemdUnit
		}
		if svc != "" {
			if _, err := d.Runner.Run(ctx, "systemctl", action, svc); err != nil {
				return rec, fmt.Errorf("systemctl %s %s failed: %w", action, svc, err)
			}
		}
	case "docker_compose":
		cfgDir := d.appConfigDir(appID)
		resolvedPath := filepath.Join(cfgDir, ".resolved.yml")
		// AUD-P1-007: Enforce anti-drift SHA256 verification against .resolved.lock.json before start/restart
		if action == "start" || action == "enable" || action == "restart" {
			if err := verifyComposeLock(cfgDir, resolvedPath); err != nil {
				return rec, err
			}
			if err := d.verifyResolvedComposeImages(ctx, rec, resolvedPath); err != nil {
				return rec, err
			}
		}
		project := "nexvia-app-" + appID
		if rec.Manifest.Compose != nil && rec.Manifest.Compose.ProjectName != "" {
			project = rec.Manifest.Compose.ProjectName
		}
		var args []string
		switch action {
		case "start", "enable":
			args = []string{"compose", "-p", project, "-f", resolvedPath, "up", "-d", "--pull=never", "--no-build"}
		case "stop", "disable":
			args = []string{"compose", "-p", project, "-f", resolvedPath, "stop"}
		case "restart":
			args = []string{"compose", "-p", project, "-f", resolvedPath, "restart"}
		}
		if len(rec.ComposeImages) != 0 && (action == "start" || action == "enable") {
			if err := d.startVerifiedCompose(ctx, rec, resolvedPath); err != nil {
				return rec, err
			}
		} else {
			if _, err := d.Runner.Run(ctx, "docker", args...); err != nil {
				return rec, fmt.Errorf("docker compose %s failed: %w", action, err)
			}
			if action == "restart" && len(rec.ComposeImages) != 0 {
				if err := d.verifyComposeContainers(ctx, rec, resolvedPath); err != nil {
					return rec, err
				}
			}
		}
	}

	switch action {
	case "stop":
		rec.RunState = RunStopped
		rec.ManualStopped = true
		rec.HealthState = HealthUnknown
	case "disable":
		rec.EnableState = EnableDisabled
		rec.ManualStopped = true
		rec.RunState = RunStopped
	case "enable":
		rec.EnableState = EnableEnabled
		rec.ManualStopped = false
	case "start", "restart":
		rec.EnableState = EnableEnabled
		rec.ManualStopped = false
		probed := d.probeState(ctx, rec)
		rec.RunState = probed.RunState
		rec.HealthState = probed.HealthState
		rec.LastHealthAtUTC = time.Now().UTC().Format(time.RFC3339)
		rec.LastError = probed.LastError
	}
	_ = d.PM.UpdateAppRecord(rec)
	return rec, nil
}

// UninstallApp performs real host uninstallation (dpkg -r or docker compose down),
// preserving /etc/nexvia/apps/<id> and /var/lib/nexvia/apps/<id> by default unless purgeData==true.
func (d *HostDriver) UninstallApp(ctx context.Context, appID string, purgeData bool) (map[string]any, error) {
	rec, ok := d.PM.GetApp(appID)
	if !ok {
		return nil, fmt.Errorf("app %q not found", appID)
	}
	task, err := d.PM.BeginTask(appID, "uninstall")
	if err != nil {
		return nil, err
	}
	var opErr error
	defer func() {
		d.PM.FinishTask(task.TaskID, appID, opErr)
	}()

	var cmdLog []string
	switch rec.Manifest.DeployType {
	case "deb":
		if rec.Manifest.Deb != nil {
			if rec.Manifest.Deb.SystemdUnit != "" {
				out, _ := d.Runner.Run(ctx, "systemctl", "disable", "--now", rec.Manifest.Deb.SystemdUnit)
				cmdLog = append(cmdLog, fmt.Sprintf("systemctl disable --now %s => %s", rec.Manifest.Deb.SystemdUnit, truncateLog(out)))
			}
			if rec.Manifest.Deb.PackageName != "" {
				out, err := d.Runner.Run(ctx, "dpkg", "-r", rec.Manifest.Deb.PackageName)
				cmdLog = append(cmdLog, fmt.Sprintf("dpkg -r %s => %s", rec.Manifest.Deb.PackageName, truncateLog(out)))
				if err != nil {
					opErr = fmt.Errorf("dpkg -r %s failed: %v (%s)", rec.Manifest.Deb.PackageName, err, out)
					return nil, opErr
				}
			}
		}
	case "docker_compose":
		cfgDir := d.appConfigDir(appID)
		resolvedPath := filepath.Join(cfgDir, ".resolved.yml")
		project := "nexvia-app-" + appID
		if rec.Manifest.Compose != nil && rec.Manifest.Compose.ProjectName != "" {
			project = rec.Manifest.Compose.ProjectName
		}
		if _, err := os.Stat(resolvedPath); err == nil {
			out, err := d.Runner.Run(ctx, "docker", "compose", "-p", project, "-f", resolvedPath, "down", "--remove-orphans")
			cmdLog = append(cmdLog, fmt.Sprintf("docker compose -p %s down => %s", project, truncateLog(out)))
			if err != nil {
				opErr = fmt.Errorf("docker compose down failed: %v (%s)", err, out)
				return nil, opErr
			}
		}
	}

	if purgeData {
		_ = os.RemoveAll(d.appConfigDir(appID))
		_ = os.RemoveAll(d.appDataDir(appID))
	}

	unreg, err := d.PM.UninstallAppRecord(appID)
	if err != nil {
		opErr = err
		return nil, opErr
	}
	unreg["task_id"] = task.TaskID
	unreg["data_purged"] = purgeData
	unreg["data_preserved"] = !purgeData
	unreg["command_log"] = cmdLog
	return unreg, nil
}

// RollbackApp restores the previous version snapshot (DEB or Compose .resolved.yml) for app_id.
func (d *HostDriver) RollbackApp(ctx context.Context, appID string) (map[string]any, error) {
	rec, ok := d.PM.GetApp(appID)
	if !ok {
		return nil, fmt.Errorf("app %q not found", appID)
	}
	task, err := d.PM.BeginTask(appID, "rollback")
	if err != nil {
		return nil, err
	}
	var opErr error
	defer func() {
		d.PM.FinishTask(task.TaskID, appID, opErr)
	}()

	rbDir := d.appRollbackDir(appID)
	if rec.Manifest.DeployType == "docker_compose" {
		snapshot, err := d.readComposeRollback(appID)
		if err == nil {
			if err := d.restoreComposeSnapshot(ctx, snapshot); err != nil {
				opErr = err
				return nil, opErr
			}
			return map[string]any{"task_id": task.TaskID, "app_id": appID, "app": snapshot.Record, "rolled_back_from": rec.ComposeImages, "restored_images": snapshot.Record.ComposeImages}, nil
		}
		if !os.IsNotExist(err) {
			opErr = err
			return nil, opErr
		}
	}
	if rec.Manifest.DeployType == "deb" {
		plan, err := d.readAPTRollback(appID)
		if err == nil {
			if err := d.restoreAPTRollback(ctx, plan); err != nil {
				opErr = err
				return nil, opErr
			}
			return map[string]any{"task_id": task.TaskID, "app_id": appID, "restored_version": plan.record.InstalledVersion, "app": plan.record}, nil
		}
		if !os.IsNotExist(err) {
			opErr = err
			return nil, err
		}
	}
	metaPath := filepath.Join(rbDir, "prev_meta.json")
	rawMeta, err := os.ReadFile(metaPath)
	if err != nil {
		opErr = fmt.Errorf("no rollback snapshot available for %q: %w", appID, err)
		return nil, opErr
	}
	var prev AppRecord
	if err := json.Unmarshal(rawMeta, &prev); err != nil {
		opErr = err
		return nil, opErr
	}

	switch prev.Manifest.DeployType {
	case "deb":
		prevDeb := filepath.Join(rbDir, fmt.Sprintf("%s_%s.deb", appID, prev.InstalledVersion))
		if _, err := os.Stat(prevDeb); err != nil {
			opErr = fmt.Errorf("rollback deb missing (%s): %w", prevDeb, err)
			return nil, opErr
		}
		if out, err := d.Runner.Run(ctx, "dpkg", "-i", "--force-confold", prevDeb); err != nil {
			opErr = fmt.Errorf("rollback dpkg -i failed: %v (%s)", err, out)
			return nil, opErr
		}
		if prev.Manifest.Deb != nil && prev.Manifest.Deb.SystemdUnit != "" {
			_, _ = d.Runner.Run(ctx, "systemctl", "restart", prev.Manifest.Deb.SystemdUnit)
		}
	case "docker_compose":
		prevRes := filepath.Join(rbDir, "prev.resolved.yml")
		if _, err := os.Stat(prevRes); err != nil {
			opErr = fmt.Errorf("rollback compose snapshot missing: %w", err)
			return nil, opErr
		}
		b, _ := os.ReadFile(prevRes)
		cfgDir := d.appConfigDir(appID)
		target := filepath.Join(cfgDir, ".resolved.yml")
		if err := store.AtomicWriteFile(target, b, 0o640); err != nil {
			opErr = err
			return nil, opErr
		}
		sum := sha256.Sum256(b)
		_ = writeComposeLock(cfgDir, hex.EncodeToString(sum[:]))
		project := "nexvia-app-" + appID
		if prev.Manifest.Compose != nil && prev.Manifest.Compose.ProjectName != "" {
			project = prev.Manifest.Compose.ProjectName
		}
		if out, err := d.Runner.Run(ctx, "docker", "compose", "-p", project, "-f", target, "up", "-d", "--pull=never", "--no-build", "--remove-orphans"); err != nil {
			opErr = fmt.Errorf("rollback compose up failed: %v (%s)", err, out)
			return nil, opErr
		}
	}

	// AUD-P1-008: Restore previous app config snapshot (.env + prev_config.json) when available
	if prevEnv, err := os.ReadFile(filepath.Join(rbDir, "prev.env")); err == nil {
		_ = store.AtomicWriteFile(filepath.Join(d.appConfigDir(appID), ".env"), prevEnv, 0o600)
	}
	if prevCfgRaw, err := os.ReadFile(filepath.Join(rbDir, "prev_config.json")); err == nil {
		var prevVals map[string]string
		if json.Unmarshal(prevCfgRaw, &prevVals) == nil {
			_, _ = d.PM.SaveAppConfig(appID, prevVals)
		}
	}

	prev.LastHealthAtUTC = time.Now().UTC().Format(time.RFC3339)
	prev.LastError = ""
	_ = d.PM.UpdateAppRecord(prev)
	return map[string]any{
		"task_id":          task.TaskID,
		"app_id":           appID,
		"rolled_back_from": rec.InstalledVersion,
		"restored_version": prev.InstalledVersion,
		"app":              prev,
	}, nil
}

// SaveAndApplyConfig persists app config (with secret preservation), writes .env (0600),
// re-resolves Compose YAML when applicable (AUD-P1-007), and restarts/recreates under per-app lock (AUD-P1-008).
func (d *HostDriver) SaveAndApplyConfig(ctx context.Context, appID string, values map[string]string, applyNow bool) (result map[string]any, opErr error) {
	task, err := d.PM.BeginTask(appID, "config_apply")
	if err != nil {
		return nil, err
	}
	defer func() {
		d.PM.FinishTask(task.TaskID, appID, opErr)
	}()

	rec, exists := d.PM.GetApp(appID)
	snapshot, err := d.beginConfigTransaction(appID, rec, exists)
	if err != nil {
		return nil, err
	}
	defer func() {
		if opErr == nil {
			opErr = d.finishConfigTransaction(appID)
		}
		if opErr != nil {
			opErr = d.compensateConfigTransaction(appID, snapshot, opErr)
			result = nil
		}
	}()

	saved, err := d.PM.SaveAppConfig(appID, values)
	if err != nil {
		opErr = err
		return nil, err
	}
	cfgDir := d.appConfigDir(appID)
	rawVals, err := d.PM.LoadAppConfigRaw(appID)
	if err != nil {
		return nil, err
	}
	if err := store.AtomicWriteFile(filepath.Join(cfgDir, ".env"), RenderDotEnv(rawVals), 0o600); err != nil {
		return nil, err
	}
	applied := false
	if applyNow {
		if exists && rec.InstallState == InstallInstalled && !rec.ManualStopped {
			if rec.Manifest.DeployType == "docker_compose" {
				// AUD-P1-007: Re-resolve docker-compose.yml with updated .env via `docker compose config` + R04 guard
				ymlPath := filepath.Join(cfgDir, "docker-compose.yml")
				envPath := filepath.Join(cfgDir, ".env")
				if _, sErr := os.Stat(ymlPath); sErr == nil {
					cfgArgs := []string{"compose", "-f", ymlPath}
					if _, eErr := os.Stat(envPath); eErr == nil {
						cfgArgs = append(cfgArgs, "--env-file", envPath)
					}
					resolvedJSONStr, cErr := d.Runner.Run(ctx, "docker", append(append([]string{}, cfgArgs...), "config", "--format", "json")...)
					if cErr != nil {
						opErr = fmt.Errorf("docker compose config failed after env update: %v (%s)", cErr, truncateLog(resolvedJSONStr))
						return nil, opErr
					}
					if len(rec.ComposeImages) != 0 {
						refs, err := composeServiceImages(resolvedJSONStr)
						if err != nil || len(refs) != len(rec.ComposeImages) {
							opErr = fmt.Errorf("Compose 镜像来源发生改变，请通过升级入口重新确认")
							return nil, opErr
						}
						overrides := make(map[string]map[string]string, len(refs))
						for service, image := range rec.ComposeImages {
							if refs[service] != image.SourceRef {
								opErr = fmt.Errorf("Compose 服务 %s 镜像来源发生改变，请通过升级入口重新确认", service)
								return nil, opErr
							}
							overrides[service] = map[string]string{"image": image.LocalRef}
						}
						override, err := writeComposeImageOverride(overrides)
						if err != nil {
							opErr = err
							return nil, opErr
						}
						defer os.Remove(override)
						// Insert the override immediately after the primary file, before --env-file.
						cfgArgs = append(append(append([]string{}, cfgArgs[:3]...), "-f", override), cfgArgs[3:]...)
						resolvedJSONStr, cErr = d.Runner.Run(ctx, "docker", append(append([]string{}, cfgArgs...), "config", "--format", "json")...)
						if cErr != nil {
							opErr = cErr
							return nil, opErr
						}
					}
					secRep, sErr := InspectResolvedComposeJSON([]byte(resolvedJSONStr), ComposePolicyOptions{
						AppID:               appID,
						RequirePinnedDigest: len(rec.ComposeImages) == 0,
						AllowMutableTag:     len(rec.ComposeImages) != 0,
						AllowBuild:          false,
					})
					if sErr != nil {
						opErr = sErr
						return nil, opErr
					}
					if !secRep.Admitted {
						opErr = fmt.Errorf("compose security guard rejected updated config: %s", strings.Join(secRep.Violations, "; "))
						return nil, opErr
					}
					resolvedYAMLStr, yErr := d.Runner.Run(ctx, "docker", append(append([]string{}, cfgArgs...), "config")...)
					if yErr != nil {
						opErr = fmt.Errorf("docker compose config yaml failed: %v", yErr)
						return nil, opErr
					}
					resolvedPath := filepath.Join(cfgDir, ".resolved.yml")
					if wErr := store.AtomicWriteFile(resolvedPath, []byte(resolvedYAMLStr), 0o640); wErr != nil {
						opErr = wErr
						return nil, wErr
					}
					rSum := sha256.Sum256([]byte(resolvedYAMLStr))
					if lErr := writeComposeLock(cfgDir, hex.EncodeToString(rSum[:])); lErr != nil {
						opErr = lErr
						return nil, lErr
					}
					if err := d.applyConfigRuntime(ctx, appID, snapshot, rec, "start"); err != nil {
						return nil, err
					}
					applied = true
				} else {
					return nil, fmt.Errorf("Compose source unavailable: %w", sErr)
				}
			} else {
				if err := d.applyConfigRuntime(ctx, appID, snapshot, rec, "restart"); err != nil {
					return nil, err
				}
				applied = true
			}
		}
	}
	return map[string]any{
		"task_id": task.TaskID,
		"app_id":  appID,
		"saved":   true,
		"applied": applied,
		"values":  saved,
	}, nil
}

// ListBackups lists existing age-encrypted independent backups for appID.
type AppBackupItem struct {
	File       string `json:"file"`
	SizeBytes  int64  `json:"size_bytes"`
	ModTimeUTC string `json:"mod_time_utc"`
}

func (d *HostDriver) ListBackups(appID string) ([]AppBackupItem, error) {
	if !reAppID.MatchString(appID) {
		return nil, verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id")
	}
	dir := filepath.Join(d.BackupRoot, appID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []AppBackupItem{}, nil
		}
		return nil, err
	}
	out := make([]AppBackupItem, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".tar.gz.age") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, AppBackupItem{
			File:       e.Name(),
			SizeBytes:  info.Size(),
			ModTimeUTC: info.ModTime().UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModTimeUTC > out[j].ModTimeUTC })
	return out, nil
}

// RestoreBackup decrypts and restores an independent age backup for appID.
func (d *HostDriver) RestoreBackup(ctx context.Context, appID, filename, passphrase string) (map[string]any, error) {
	if !reAppID.MatchString(appID) {
		return nil, verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id")
	}
	if strings.Contains(filename, "/") || strings.Contains(filename, "\\") || strings.Contains(filename, "..") || !strings.HasSuffix(filename, ".tar.gz.age") {
		return nil, verr("ERR_BACKUP_INVALID", "file", "invalid backup filename")
	}
	task, err := d.PM.BeginTask(appID, "restore")
	if err != nil {
		return nil, err
	}
	var opErr error
	defer func() {
		d.PM.FinishTask(task.TaskID, appID, opErr)
	}()

	p := filepath.Join(d.BackupRoot, appID, filename)
	enc, err := os.ReadFile(p)
	if err != nil {
		opErr = err
		return nil, opErr
	}
	restored, err := RestoreAppBackup(appID, enc, passphrase, d.appConfigDir(appID), d.appDataDir(appID))
	if err != nil {
		opErr = err
		return nil, opErr
	}
	return map[string]any{
		"task_id":        task.TaskID,
		"app_id":         appID,
		"file":           filename,
		"restored_files": restored,
	}, nil
}

func (d *HostDriver) createRollbackSnapshot(appID string, prev AppRecord, passphrase string) (string, error) {
	rbDir := d.appRollbackDir(appID)
	if err := os.MkdirAll(rbDir, 0o750); err != nil {
		return "", err
	}
	rawMeta, _ := json.MarshalIndent(prev, "", "  ")
	if err := store.AtomicWriteFile(filepath.Join(rbDir, "prev_meta.json"), rawMeta, 0o640); err != nil {
		return "", err
	}
	// Preserve current .resolved.yml + .env + raw config for rollback (AUD-P1-008)
	if curRes, err := os.ReadFile(filepath.Join(d.appConfigDir(appID), ".resolved.yml")); err == nil {
		_ = store.AtomicWriteFile(filepath.Join(rbDir, "prev.resolved.yml"), curRes, 0o640)
	}
	if curEnv, err := os.ReadFile(filepath.Join(d.appConfigDir(appID), ".env")); err == nil {
		_ = store.AtomicWriteFile(filepath.Join(rbDir, "prev.env"), curEnv, 0o600)
	}
	if curVals, err := d.PM.LoadAppConfigRaw(appID); err == nil && len(curVals) > 0 {
		if rawVals, mErr := json.MarshalIndent(curVals, "", "  "); mErr == nil {
			_ = store.AtomicWriteFile(filepath.Join(rbDir, "prev_config.json"), rawVals, 0o600)
		}
	}
	if prev.Manifest.DeployType == "deb" {
		if err := os.Remove(filepath.Join(rbDir, "prev.apt.json")); err != nil && !os.IsNotExist(err) {
			return "", err
		}
	}
	if prev.Manifest.DeployType == "docker_compose" {
		if err := os.Remove(filepath.Join(rbDir, "prev.compose.json")); err != nil && !os.IsNotExist(err) {
			return "", err
		}
	}
	if strings.TrimSpace(passphrase) != "" {
		enc, _, err := CreateAppBackup(appID, prev.InstalledVersion, d.appConfigDir(appID), d.appDataDir(appID), passphrase)
		if err != nil {
			return "", fmt.Errorf("create encrypted pre-upgrade backup: %w", err)
		}
		fname := fmt.Sprintf("%s-pre-upgrade-%s.tar.gz.age", appID, time.Now().UTC().Format("20060102T150405Z"))
		if err := store.AtomicWriteFile(filepath.Join(d.BackupRoot, appID, fname), enc, 0o600); err != nil {
			return "", fmt.Errorf("persist encrypted pre-upgrade backup: %w", err)
		}
		return fname, nil
	}
	return "", nil
}

type composeLockRecord struct {
	ResolvedSHA256 string `json:"resolved_sha256"`
	LockedAtUTC    string `json:"locked_at_utc"`
}

func writeComposeLock(cfgDir, resolvedSHA string) error {
	raw, _ := json.MarshalIndent(composeLockRecord{
		ResolvedSHA256: resolvedSHA,
		LockedAtUTC:    time.Now().UTC().Format(time.RFC3339),
	}, "", "  ")
	return store.AtomicWriteFile(filepath.Join(cfgDir, ".resolved.lock.json"), raw, 0o640)
}

func verifyComposeLock(cfgDir, resolvedPath string) error {
	lockRaw, err := os.ReadFile(filepath.Join(cfgDir, ".resolved.lock.json"))
	if err != nil {
		return fmt.Errorf("ERR_COMPOSE_DRIFT: compose lock missing (%w)", err)
	}
	var lock composeLockRecord
	if err := json.Unmarshal(lockRaw, &lock); err != nil || lock.ResolvedSHA256 == "" {
		return errors.New("ERR_COMPOSE_DRIFT: compose lock corrupted")
	}
	curBytes, err := os.ReadFile(resolvedPath)
	if err != nil {
		return fmt.Errorf("ERR_COMPOSE_DRIFT: resolved compose file missing (%w)", err)
	}
	sum := sha256.Sum256(curBytes)
	got := hex.EncodeToString(sum[:])
	if !strings.EqualFold(got, lock.ResolvedSHA256) {
		return fmt.Errorf("ERR_COMPOSE_DRIFT: .resolved.yml modified after verification (got=%s, locked=%s)", got, lock.ResolvedSHA256)
	}
	return nil
}

type probeResult struct {
	RunState    RunState
	HealthState HealthState
	LastError   string
}

func (d *HostDriver) probeState(ctx context.Context, rec AppRecord) probeResult {
	res := probeResult{RunState: RunRunning, HealthState: HealthHealthy}
	switch rec.Manifest.DeployType {
	case "deb":
		if rec.Manifest.Deb != nil && rec.Manifest.Deb.SystemdUnit != "" {
			out, err := d.Runner.Run(ctx, "systemctl", "is-active", rec.Manifest.Deb.SystemdUnit)
			st := strings.TrimSpace(out)
			if err != nil {
				if st == "inactive" || st == "deactivating" {
					res.RunState = RunStopped
					res.HealthState = HealthUnknown
					return res
				}
				// In non-systemd container environments, fall back to healthcheck probe below
				if strings.Contains(st, "System has not been booted with systemd") || strings.Contains(st, "not found") {
					res.RunState = RunRunning
				} else {
					res.RunState = RunFailed
					res.HealthState = HealthUnhealthy
					res.LastError = st
					return res
				}
			}
		}
	case "docker_compose":
		project := "nexvia-app-" + rec.Manifest.AppID
		if rec.Manifest.Compose != nil && rec.Manifest.Compose.ProjectName != "" {
			project = rec.Manifest.Compose.ProjectName
		}
		resolvedPath := filepath.Join(d.appConfigDir(rec.Manifest.AppID), ".resolved.yml")
		out, err := d.Runner.Run(ctx, "docker", "compose", "-p", project, "-f", resolvedPath, "ps", "--status", "running", "-q")
		if err != nil {
			res.RunState = RunFailed
			res.HealthState = HealthUnhealthy
			res.LastError = truncateLog(out)
			return res
		}
		if strings.TrimSpace(out) == "" {
			res.RunState = RunStopped
			res.HealthState = HealthUnhealthy
			return res
		}
	}

	// Execute manifest healthcheck if declared
	if rec.Manifest.Runtime.HealthCheck.Target != "" {
		switch rec.Manifest.Runtime.HealthCheck.Type {
		case "tcp":
			conn, err := net.DialTimeout("tcp", rec.Manifest.Runtime.HealthCheck.Target, 2*time.Second)
			if err != nil {
				res.HealthState = HealthDegraded
				res.LastError = err.Error()
			} else {
				_ = conn.Close()
			}
		case "http":
			hc := &http.Client{Timeout: 2 * time.Second}
			resp, err := hc.Get(rec.Manifest.Runtime.HealthCheck.Target)
			if err != nil || (resp != nil && resp.StatusCode >= 500) {
				res.HealthState = HealthDegraded
				if err != nil {
					res.LastError = err.Error()
				}
			}
			if resp != nil {
				_ = resp.Body.Close()
			}
		}
	}
	return res
}

func (d *HostDriver) downloadWithOutboundPolicy(ctx context.Context, rawURL, outboundMode, proxyURL string) ([]byte, error) {
	tr := &http.Transport{
		DialContext: (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
	}
	if outboundMode == "strict_proxy" {
		if strings.TrimSpace(proxyURL) == "" {
			return nil, verr("ERR_STRICT_PROXY_UNAVAILABLE", "outbound_mode", "strict_proxy requested but proxy_url is empty (zero silent downgrade)")
		}
		pu, err := url.Parse(proxyURL)
		if err != nil {
			return nil, verr("ERR_STRICT_PROXY_UNAVAILABLE", "proxy_url", err.Error())
		}
		tr.Proxy = http.ProxyURL(pu)
	}
	client := &http.Client{Transport: tr, Timeout: 60 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		if outboundMode == "strict_proxy" {
			return nil, verr("ERR_STRICT_PROXY_UNAVAILABLE", "outbound_mode", fmt.Sprintf("strict_proxy download failed (zero downgrade): %v", err))
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("download http status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 256<<20))
}

func parseDpkgContentsPaths(out string) []string {
	var paths []string
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		var rawPath string
		if len(fields) >= 6 && strings.HasPrefix(fields[5], ".") {
			rawPath = fields[5]
		} else if len(fields) >= 5 && strings.HasPrefix(fields[4], ".") {
			rawPath = fields[4]
		}
		if rawPath != "" {
			p := strings.TrimPrefix(rawPath, ".")
			if p != "" {
				paths = append(paths, p)
			}
		}
	}
	return paths
}

func truncateLog(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 240 {
		return s[:240] + "..."
	}
	return s
}

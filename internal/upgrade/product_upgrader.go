package upgrade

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
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/store"
)

// UpgradeCommandRunner abstracts host dpkg/systemctl execution for real Debian hosts and failure-injection tests.
type UpgradeCommandRunner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

type OSUpgradeRunner struct{}

func (OSUpgradeRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

// UpgradeSettings persists SYS-06 NexVia core product upgrade preferences (D100).
type UpgradeSettings struct {
	Channel           string `json:"channel"`             // stable | beta
	ReleaseIndexURL   string `json:"release_index_url"`   // configurable GitHub Releases or mirror URL
	ReleaseSigURL     string `json:"release_sig_url"`     // .minisig signature URL
	OutboundMode      string `json:"outbound_mode"`       // direct_wan | strict_proxy
	ProxyURL          string `json:"proxy_url,omitempty"` // used when strict_proxy
	OfficialPublicKey string `json:"official_public_key"` // trusted NexVia official minisign public key
	SafetyMarginMiB   int64  `json:"safety_margin_mib"`   // configurable headroom (no 16GB hard cap)
	AutoCheckOnly     bool   `json:"auto_check_only"`     // true: never auto-install without admin confirmation
}

// ReleaseEntry describes a single signed NexVia base system DEB release.
type ReleaseEntry struct {
	Version                      string `json:"version"`
	Channel                      string `json:"channel"` // stable | beta
	Arch                         string `json:"arch"`    // amd64
	DebURL                       string `json:"deb_url"`
	SigURL                       string `json:"sig_url"`
	SHA256                       string `json:"sha256"`
	SizeBytes                    int64  `json:"size_bytes"`
	MinFromVersion               string `json:"min_from_version,omitempty"`
	ReleaseNotes                 string `json:"release_notes"`
	ServiceImpact                string `json:"service_impact"`
	RequiresReboot               bool   `json:"requires_reboot"`
	IrreversibleMigrationWarning string `json:"irreversible_migration_warning,omitempty"`
	PublishedAtUTC               string `json:"published_at_utc"`
}

// ReleaseIndex is the signed JSON catalog published on GitHub Releases / mirror.
type ReleaseIndex struct {
	SchemaVersion int            `json:"schema_version"`
	Product       string         `json:"product"` // "nexvia-base"
	GeneratedUTC  string         `json:"generated_at_utc"`
	Releases      []ReleaseEntry `json:"releases"`
}

type UpgradeCheckResult struct {
	CurrentVersion  string        `json:"current_version"`
	Channel         string        `json:"channel"`
	UpdateAvailable bool          `json:"update_available"`
	Latest          *ReleaseEntry `json:"latest,omitempty"`
	CheckedAtUTC    string        `json:"checked_at_utc"`
	SignatureOK     bool          `json:"signature_ok"`
}

type UpgradeTaskRecord struct {
	TaskID          string   `json:"task_id"`
	Mode            string   `json:"mode"` // online | offline | rollback
	FromVersion     string   `json:"from_version"`
	TargetVersion   string   `json:"target_version"`
	Status          State    `json:"status"`
	RequiresReboot  bool     `json:"requires_reboot"`
	RebootDeferred  bool     `json:"reboot_deferred"`
	PreBackupPath   string   `json:"pre_backup_path,omitempty"`
	StartedAtUTC    string   `json:"started_at_utc"`
	FinishedAtUTC   string   `json:"finished_at_utc,omitempty"`
	Steps           []string `json:"steps"`
	Error           string   `json:"error,omitempty"`
	RolledBack      bool     `json:"rolled_back"`
}

type OnlineUpgradeRequest struct {
	TargetVersion string `json:"target_version,omitempty"`
	Release       *ReleaseEntry `json:"release,omitempty"`
	AvailDiskBytes int64 `json:"avail_disk_bytes,omitempty"`
}

type OfflineUpgradeRequest struct {
	Version        string `json:"version"`
	Arch           string `json:"arch"`
	DebBase64      string `json:"deb_base64,omitempty"`
	DebFilePath    string `json:"deb_file_path,omitempty"`
	Minisig        string `json:"minisig"`
	ExpectedSHA256 string `json:"expected_sha256"`
	RequiresReboot bool   `json:"requires_reboot"`
	AvailDiskBytes int64  `json:"avail_disk_bytes,omitempty"`
}

// ProductUpgrader orchestrates real NexVia core online/offline DEB upgrades with strict
// official minisign verification (D100: NEVER bypassed by unsigned app risk confirmation).
type ProductUpgrader struct {
	mu             sync.Mutex
	StateDir       string
	ConfigDir      string // default /etc/nexvia
	CurrentVersion string
	Runner         UpgradeCommandRunner
	HealthCheckFn  func(ctx context.Context) error
	activeTaskID   string
}

func NewProductUpgrader(stateDir, currentVersion string) *ProductUpgrader {
	if stateDir == "" {
		stateDir = "/var/lib/nexvia"
	}
	if currentVersion == "" {
		currentVersion = "0.20.0-1"
	}
	return &ProductUpgrader{
		StateDir:       stateDir,
		ConfigDir:      "/etc/nexvia",
		CurrentVersion: currentVersion,
		Runner:         OSUpgradeRunner{},
		HealthCheckFn:  func(ctx context.Context) error { return nil },
	}
}

func (u *ProductUpgrader) settingsPath() string { return filepath.Join(u.StateDir, "upgrade_settings.json") }
func (u *ProductUpgrader) tasksPath() string    { return filepath.Join(u.StateDir, "upgrade_tasks.json") }
func (u *ProductUpgrader) rollbackDir() string  { return filepath.Join(u.StateDir, "system-upgrade-rollback") }

func (u *ProductUpgrader) LoadSettings() UpgradeSettings {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.loadSettingsLocked()
}

func (u *ProductUpgrader) loadSettingsLocked() UpgradeSettings {
	def := UpgradeSettings{
		Channel:         "stable",
		ReleaseIndexURL: "https://github.com/miozen/nexvia/releases/latest/download/nexvia-release-index.json",
		ReleaseSigURL:   "https://github.com/miozen/nexvia/releases/latest/download/nexvia-release-index.json.minisig",
		OutboundMode:    "direct_wan",
		SafetyMarginMiB: 512,
		AutoCheckOnly:   true,
	}
	b, err := os.ReadFile(u.settingsPath())
	if err != nil {
		return def
	}
	var st UpgradeSettings
	if err := json.Unmarshal(b, &st); err != nil {
		return def
	}
	if st.Channel == "" {
		st.Channel = "stable"
	}
	if st.OutboundMode == "" {
		st.OutboundMode = "direct_wan"
	}
	if st.SafetyMarginMiB <= 0 {
		st.SafetyMarginMiB = 512
	}
	st.AutoCheckOnly = true
	return st
}

func (u *ProductUpgrader) SaveSettings(st UpgradeSettings) (UpgradeSettings, error) {
	if st.Channel != "stable" && st.Channel != "beta" {
		return UpgradeSettings{}, errors.New("channel must be stable or beta")
	}
	if st.OutboundMode != "direct_wan" && st.OutboundMode != "strict_proxy" {
		return UpgradeSettings{}, errors.New("outbound_mode must be direct_wan or strict_proxy")
	}
	if st.SafetyMarginMiB <= 0 {
		st.SafetyMarginMiB = 512
	}
	st.AutoCheckOnly = true
	u.mu.Lock()
	defer u.mu.Unlock()
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return UpgradeSettings{}, err
	}
	if err := store.AtomicWriteFile(u.settingsPath(), raw, 0o600); err != nil {
		return UpgradeSettings{}, err
	}
	return st, nil
}

func (u *ProductUpgrader) ListTasks() []UpgradeTaskRecord {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.loadTasksLocked()
}

func (u *ProductUpgrader) loadTasksLocked() []UpgradeTaskRecord {
	b, err := os.ReadFile(u.tasksPath())
	if err != nil {
		return []UpgradeTaskRecord{}
	}
	var out []UpgradeTaskRecord
	if err := json.Unmarshal(b, &out); err != nil {
		return []UpgradeTaskRecord{}
	}
	return out
}

func (u *ProductUpgrader) saveTasksLocked(tasks []UpgradeTaskRecord) {
	if len(tasks) > 100 {
		tasks = tasks[len(tasks)-100:]
	}
	if raw, err := json.MarshalIndent(tasks, "", "  "); err == nil {
		_ = store.AtomicWriteFile(u.tasksPath(), raw, 0o600)
	}
}

// Reconcile clears an UNKNOWN interrupted upgrade state after explicit admin inspection.
func (u *ProductUpgrader) Reconcile() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	mgr := Manager{StateDir: u.StateDir}
	if mgr.DetectInterrupted() == StateUnknown {
		return store.AtomicWriteFile(mgr.stateFile(), []byte(StateIdle), 0o600)
	}
	return nil
}

// CheckUpdate fetches the signed release index over the configured outbound (strict_proxy zero downgrade)
// and verifies its official minisign signature.
func (u *ProductUpgrader) CheckUpdate(ctx context.Context) (UpgradeCheckResult, error) {
	st := u.LoadSettings()
	if strings.TrimSpace(st.OfficialPublicKey) == "" {
		return UpgradeCheckResult{}, errors.New("UPG-04: official_public_key is not configured; cannot verify core release index")
	}
	idxRaw, err := downloadBytes(ctx, st.ReleaseIndexURL, st.OutboundMode, st.ProxyURL)
	if err != nil {
		return UpgradeCheckResult{}, fmt.Errorf("fetch release index: %w", err)
	}
	sigRaw, err := downloadBytes(ctx, st.ReleaseSigURL, st.OutboundMode, st.ProxyURL)
	if err != nil {
		return UpgradeCheckResult{}, fmt.Errorf("fetch release index signature: %w", err)
	}
	if err := appplatform.VerifyMinisign(idxRaw, string(sigRaw), st.OfficialPublicKey); err != nil {
		return UpgradeCheckResult{}, fmt.Errorf("UPG-04: release index minisign verification failed: %w", err)
	}
	var idx ReleaseIndex
	if err := json.Unmarshal(idxRaw, &idx); err != nil {
		return UpgradeCheckResult{}, fmt.Errorf("decode release index: %w", err)
	}
	var latest *ReleaseEntry
	for i := range idx.Releases {
		rel := idx.Releases[i]
		if rel.Arch != RequiredArch {
			continue
		}
		if st.Channel == "stable" && rel.Channel != "stable" {
			continue
		}
		if latest == nil {
			cp := rel
			latest = &cp
		} else if cmp, err := appplatform.CompareDebianVersion(rel.Version, latest.Version); err == nil && cmp > 0 {
			cp := rel
			latest = &cp
		}
	}
	avail := false
	if latest != nil {
		if cmp, err := appplatform.CompareDebianVersion(latest.Version, u.CurrentVersion); err == nil && cmp > 0 {
			avail = true
		}
	}
	return UpgradeCheckResult{
		CurrentVersion:  u.CurrentVersion,
		Channel:         st.Channel,
		UpdateAvailable: avail,
		Latest:          latest,
		CheckedAtUTC:    time.Now().UTC().Format(time.RFC3339),
		SignatureOK:     true,
	}, nil
}

// ApplyOnline downloads a signed core release DEB over the configured outbound and applies it atomically.
func (u *ProductUpgrader) ApplyOnline(ctx context.Context, req OnlineUpgradeRequest) (UpgradeTaskRecord, error) {
	st := u.LoadSettings()
	rel := req.Release
	if rel == nil {
		chk, err := u.CheckUpdate(ctx)
		if err != nil {
			return UpgradeTaskRecord{}, err
		}
		if chk.Latest == nil {
			return UpgradeTaskRecord{}, errors.New("no compatible release found in index")
		}
		rel = chk.Latest
	}
	if rel.Arch != RequiredArch {
		return UpgradeTaskRecord{}, fmt.Errorf("T05-09: unsupported architecture %q", rel.Arch)
	}
	if strings.TrimSpace(st.OfficialPublicKey) == "" {
		return UpgradeTaskRecord{}, errors.New("UPG-04: official_public_key is required for core system upgrade")
	}
	debBytes, err := downloadBytes(ctx, rel.DebURL, st.OutboundMode, st.ProxyURL)
	if err != nil {
		return UpgradeTaskRecord{}, fmt.Errorf("download core deb: %w", err)
	}
	sigBytes, err := downloadBytes(ctx, rel.SigURL, st.OutboundMode, st.ProxyURL)
	if err != nil {
		return UpgradeTaskRecord{}, fmt.Errorf("download core deb signature: %w", err)
	}
	return u.applyVerifiedDeb(ctx, "online", rel.Version, rel.Arch, debBytes, string(sigBytes), rel.SHA256, rel.RequiresReboot, req.AvailDiskBytes, st)
}

// ApplyOffline validates and applies an uploaded offline NexVia core DEB.
// D100: Core upgrades STRICTLY require valid official minisign signature — unsigned core packages are NEVER allowed.
func (u *ProductUpgrader) ApplyOffline(ctx context.Context, req OfflineUpgradeRequest) (UpgradeTaskRecord, error) {
	st := u.LoadSettings()
	if strings.TrimSpace(st.OfficialPublicKey) == "" {
		return UpgradeTaskRecord{}, errors.New("UPG-04: official_public_key is required for offline core system upgrade")
	}
	if strings.TrimSpace(req.Minisig) == "" {
		return UpgradeTaskRecord{}, errors.New("UPG-04: core system upgrade requires valid official minisign signature (unsigned bypass forbidden)")
	}
	var debBytes []byte
	var err error
	if req.DebFilePath != "" {
		debBytes, err = os.ReadFile(req.DebFilePath)
	} else if req.DebBase64 != "" {
		debBytes, err = base64.StdEncoding.DecodeString(strings.TrimSpace(req.DebBase64))
	} else {
		return UpgradeTaskRecord{}, errors.New("deb_base64 or deb_file_path is required")
	}
	if err != nil {
		return UpgradeTaskRecord{}, fmt.Errorf("read offline deb: %w", err)
	}
	arch := req.Arch
	if arch == "" {
		arch = RequiredArch
	}
	return u.applyVerifiedDeb(ctx, "offline", req.Version, arch, debBytes, req.Minisig, req.ExpectedSHA256, req.RequiresReboot, req.AvailDiskBytes, st)
}

func (u *ProductUpgrader) applyVerifiedDeb(
	ctx context.Context,
	mode, targetVer, arch string,
	debBytes []byte,
	minisig, expectedSHA string,
	requiresReboot bool,
	availDiskBytes int64,
	st UpgradeSettings,
) (UpgradeTaskRecord, error) {
	// 1. Concurrency lock & interrupted-state guard
	u.mu.Lock()
	if u.activeTaskID != "" {
		u.mu.Unlock()
		return UpgradeTaskRecord{}, fmt.Errorf("UPG-04: concurrent upgrade already active (%s)", u.activeTaskID)
	}
	mgr := Manager{StateDir: u.StateDir}
	if mgr.DetectInterrupted() == StateUnknown {
		u.mu.Unlock()
		return UpgradeTaskRecord{}, errors.New("T05-09: previous upgrade interrupted (state=UNKNOWN); reconcile before retrying")
	}
	task := UpgradeTaskRecord{
		TaskID:         fmt.Sprintf("sysupg-%d", time.Now().UTC().UnixNano()),
		Mode:           mode,
		FromVersion:    u.CurrentVersion,
		TargetVersion:  targetVer,
		Status:         StateInProgress,
		RequiresReboot: requiresReboot,
		RebootDeferred: requiresReboot,
		StartedAtUTC:   time.Now().UTC().Format(time.RFC3339),
		Steps:          []string{},
	}
	u.activeTaskID = task.TaskID
	u.mu.Unlock()

	finish := func(finalErr error) (UpgradeTaskRecord, error) {
		u.mu.Lock()
		defer u.mu.Unlock()
		u.activeTaskID = ""
		task.FinishedAtUTC = time.Now().UTC().Format(time.RFC3339)
		if finalErr != nil {
			task.Error = finalErr.Error()
			if task.Status == StateInProgress {
				task.Status = StateRolledBack
			}
		} else {
			task.Status = StateSucceeded
			if targetVer != "" {
				u.CurrentVersion = targetVer
			}
		}
		tasks := append(u.loadTasksLocked(), task)
		u.saveTasksLocked(tasks)
		return task, finalErr
	}

	// 2. Verify arch, SHA256, official minisign signature, and disk headroom
	if arch != RequiredArch {
		return finish(fmt.Errorf("T05-09: unsupported architecture %q (only %s allowed)", arch, RequiredArch))
	}
	sum := sha256.Sum256(debBytes)
	gotSHA := hex.EncodeToString(sum[:])
	if strings.TrimSpace(expectedSHA) != "" && !strings.EqualFold(strings.TrimSpace(expectedSHA), gotSHA) {
		return finish(fmt.Errorf("T05-09: sha256 mismatch (got=%s, expected=%s)", gotSHA, expectedSHA))
	}
	if err := appplatform.VerifyMinisign(debBytes, minisig, st.OfficialPublicKey); err != nil {
		return finish(fmt.Errorf("UPG-04: official minisign signature verification failed: %w", err))
	}
	task.Steps = append(task.Steps, "verified arch, sha256, and official minisign signature")

	marginBytes := st.SafetyMarginMiB * 1024 * 1024
	if marginBytes <= 0 {
		marginBytes = MinFreeMarginBytes
	}
	needed := int64(len(debBytes))*2 + marginBytes
	if availDiskBytes > 0 && availDiskBytes < needed {
		return finish(fmt.Errorf("T05-09: insufficient disk headroom (avail=%d, need=%d)", availDiskBytes, needed))
	}
	task.Steps = append(task.Steps, "verified disk headroom")

	// 3. Pre-upgrade config backup snapshot
	rbDir := u.rollbackDir()
	_ = os.MkdirAll(rbDir, 0o750)
	preBackupPath := filepath.Join(rbDir, fmt.Sprintf("pre-upgrade-%s-meta.json", u.CurrentVersion))
	metaRaw, _ := json.MarshalIndent(map[string]any{
		"from_version": u.CurrentVersion,
		"to_version":   targetVer,
		"created_utc":  time.Now().UTC().Format(time.RFC3339),
		"config_dir":   u.ConfigDir,
	}, "", "  ")
	_ = store.AtomicWriteFile(preBackupPath, metaRaw, 0o600)
	task.PreBackupPath = preBackupPath
	task.Steps = append(task.Steps, "created pre-upgrade rollback metadata snapshot")

	// Cache target .deb so future upgrades can roll back to it
	targetDebCache := filepath.Join(rbDir, fmt.Sprintf("nexvia-base_%s_amd64.deb", targetVer))
	if err := store.AtomicWriteFile(targetDebCache, debBytes, 0o644); err != nil {
		return finish(fmt.Errorf("stage deb: %w", err))
	}
	prevDebCache := filepath.Join(rbDir, fmt.Sprintf("nexvia-base_%s_amd64.deb", u.CurrentVersion))

	// 4. Transactional apply + health check + auto-rollback
	res, err := mgr.ApplyControlUpgrade(
		u.CurrentVersion,
		targetVer,
		func() error {
			out, runErr := u.Runner.Run(ctx, "dpkg", "-i", "--force-confold", targetDebCache)
			task.Steps = append(task.Steps, fmt.Sprintf("dpkg -i --force-confold => %s", strings.TrimSpace(out)))
			if runErr != nil {
				return fmt.Errorf("dpkg -i failed: %v (%s)", runErr, out)
			}
			_, _ = u.Runner.Run(ctx, "systemctl", "daemon-reload")
			return nil
		},
		func() error {
			if u.HealthCheckFn != nil {
				if err := u.HealthCheckFn(ctx); err != nil {
					task.Steps = append(task.Steps, "health check FAILED: "+err.Error())
					return err
				}
			}
			task.Steps = append(task.Steps, "post-upgrade health check PASSED")
			return nil
		},
		func() error {
			task.RolledBack = true
			if _, statErr := os.Stat(prevDebCache); statErr == nil {
				out, rbErr := u.Runner.Run(ctx, "dpkg", "-i", "--force-confold", prevDebCache)
				task.Steps = append(task.Steps, fmt.Sprintf("auto-rollback dpkg -i %s => %s", filepath.Base(prevDebCache), strings.TrimSpace(out)))
				return rbErr
			}
			task.Steps = append(task.Steps, "auto-rollback recorded (previous deb not cached locally)")
			return nil
		},
	)
	task.Status = res.State
	task.RolledBack = res.RolledBack
	if err == nil {
		// Record previous version pointer for manual rollback
		_ = store.AtomicWriteFile(filepath.Join(rbDir, "last_good_version.txt"), []byte(u.CurrentVersion), 0o600)
	}
	return finish(err)
}

// Rollback reinstalls the last-good cached nexvia-base .deb snapshot.
func (u *ProductUpgrader) Rollback(ctx context.Context) (UpgradeTaskRecord, error) {
	rbDir := u.rollbackDir()
	b, err := os.ReadFile(filepath.Join(rbDir, "last_good_version.txt"))
	if err != nil {
		return UpgradeTaskRecord{}, fmt.Errorf("no previous version rollback snapshot available: %w", err)
	}
	prevVer := strings.TrimSpace(string(b))
	prevDeb := filepath.Join(rbDir, fmt.Sprintf("nexvia-base_%s_amd64.deb", prevVer))
	if _, err := os.Stat(prevDeb); err != nil {
		return UpgradeTaskRecord{}, fmt.Errorf("rollback deb missing (%s): %w", prevDeb, err)
	}
	task := UpgradeTaskRecord{
		TaskID:        fmt.Sprintf("sysrb-%d", time.Now().UTC().UnixNano()),
		Mode:          "rollback",
		FromVersion:   u.CurrentVersion,
		TargetVersion: prevVer,
		Status:        StateInProgress,
		StartedAtUTC:  time.Now().UTC().Format(time.RFC3339),
	}
	out, err := u.Runner.Run(ctx, "dpkg", "-i", "--force-confold", prevDeb)
	task.Steps = append(task.Steps, fmt.Sprintf("rollback dpkg -i %s => %s", filepath.Base(prevDeb), strings.TrimSpace(out)))
	task.FinishedAtUTC = time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		task.Status = StateUnknown
		task.Error = err.Error()
		return task, err
	}
	_, _ = u.Runner.Run(ctx, "systemctl", "daemon-reload")
	task.Status = StateRolledBack
	task.RolledBack = true
	u.mu.Lock()
	u.CurrentVersion = prevVer
	tasks := append(u.loadTasksLocked(), task)
	u.saveTasksLocked(tasks)
	u.mu.Unlock()
	return task, nil
}

func downloadBytes(ctx context.Context, rawURL, outboundMode, proxyURL string) ([]byte, error) {
	tr := &http.Transport{
		DialContext: (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
	}
	if outboundMode == "strict_proxy" {
		if strings.TrimSpace(proxyURL) == "" {
			return nil, errors.New("ERR_STRICT_PROXY_UNAVAILABLE: strict_proxy selected but proxy_url is empty (zero silent downgrade)")
		}
		pu, err := url.Parse(proxyURL)
		if err != nil {
			return nil, fmt.Errorf("ERR_STRICT_PROXY_UNAVAILABLE: invalid proxy_url: %w", err)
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
			return nil, fmt.Errorf("ERR_STRICT_PROXY_UNAVAILABLE (zero silent downgrade): %w", err)
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 256<<20))
}

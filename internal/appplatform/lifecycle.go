package appplatform

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// Four-dimensional lifecycle states (R07).
type InstallState string
type EnableState string
type RunState string
type HealthState string

const (
	InstallNotInstalled InstallState = "NOT_INSTALLED"
	InstallInstalling   InstallState = "INSTALLING"
	InstallInstalled    InstallState = "INSTALLED"
	InstallUpgrading    InstallState = "UPGRADING"
	InstallUninstalling InstallState = "UNINSTALLING"

	EnableEnabled  EnableState = "ENABLED"
	EnableDisabled EnableState = "DISABLED" // Persistent manual stop: NEVER auto-start on boot

	RunStopped  RunState = "STOPPED"
	RunStarting RunState = "STARTING"
	RunRunning  RunState = "RUNNING"
	RunStopping RunState = "STOPPING"
	RunFailed   RunState = "FAILED"

	HealthHealthy   HealthState = "HEALTHY"
	HealthDegraded  HealthState = "DEGRADED"
	HealthUnhealthy HealthState = "UNHEALTHY"
	HealthUnknown   HealthState = "UNKNOWN"
)

type TaskStatus string

const (
	TaskRunning     TaskStatus = "RUNNING"
	TaskSucceeded   TaskStatus = "SUCCEEDED"
	TaskFailed      TaskStatus = "FAILED"
	TaskInterrupted TaskStatus = "INTERRUPTED" // Reconciled after power loss or daemon crash
)

// AppTask represents a persisted asynchronous lifecycle operation.
type AppTask struct {
	TaskID         string     `json:"task_id"`
	AppID          string     `json:"app_id"`
	Action         string     `json:"action"` // install | upgrade | rollback | uninstall | backup | restore
	Status         TaskStatus `json:"status"`
	StartedAtUTC   string     `json:"started_at_utc"`
	UpdatedAtUTC   string     `json:"updated_at_utc"`
	FinishedAtUTC  string     `json:"finished_at_utc,omitempty"`
	Error          string     `json:"error,omitempty"`
	RecoveryAction string     `json:"recovery_action,omitempty"`
}

// AppRecord combines a registered AppManifest with four-dimensional runtime state.
type AppRecord struct {
	Manifest         AppManifest                     `json:"manifest"`
	InstallState     InstallState                    `json:"install_state"`
	EnableState      EnableState                     `json:"enable_state"`
	RunState         RunState                        `json:"run_state"`
	HealthState      HealthState                     `json:"health_state"`
	TrustCategory    TrustCategory                   `json:"trust_category,omitempty"`
	ManualStopped    bool                            `json:"manual_stopped"`
	LastHealthAtUTC  string                          `json:"last_health_at_utc,omitempty"`
	LastError        string                          `json:"last_error,omitempty"`
	InstalledVersion string                          `json:"installed_version,omitempty"`
	ComposeImages    map[string]ComposeImageIdentity `json:"compose_images,omitempty"`
}

// StoragePolicy configures recommended disk headroom (R07: replaces hardcoded 1024 MiB hard cap).
type StoragePolicy struct {
	RecommendedSafetyMarginMiB int64 `json:"recommended_safety_margin_mib"`
}

func DefaultStoragePolicy() StoragePolicy {
	return StoragePolicy{RecommendedSafetyMarginMiB: 512}
}

// CheckAppStorageHeadroom validates dual-mount (/ and /var) headroom using configurable policy
// + app-declared recommended_free_mib + unpack/rollback peak overhead.
func CheckAppStorageHeadroom(rootFreeMiB, varFreeMiB, appRecommendedMiB, peakMiB int64, pol StoragePolicy) error {
	margin := pol.RecommendedSafetyMarginMiB
	if margin <= 0 {
		margin = DefaultStoragePolicy().RecommendedSafetyMarginMiB
	}
	required := margin + peakMiB
	if appRecommendedMiB > required {
		required = appRecommendedMiB + peakMiB
	}
	if rootFreeMiB < required {
		return verr("ERR_STORAGE_HEADROOM", "storage.root", fmt.Sprintf("root free %d MiB < required %d MiB (margin=%d, peak=%d)", rootFreeMiB, required, margin, peakMiB))
	}
	if varFreeMiB > 0 && varFreeMiB < required {
		return verr("ERR_STORAGE_HEADROOM", "storage.var", fmt.Sprintf("/var free %d MiB < required %d MiB (margin=%d, peak=%d)", varFreeMiB, required, margin, peakMiB))
	}
	return nil
}

// PlatformManager manages the dynamic app registry, trust store, and persistent lifecycle task journal.
type PlatformManager struct {
	mu           sync.Mutex
	stateDir     string
	registryPath string
	tasksPath    string
	Trust        *TrustStore
	activeLocks  map[string]string // app_id -> task_id
}

func NewPlatformManager(stateDir string) *PlatformManager {
	pm := &PlatformManager{
		stateDir:     stateDir,
		registryPath: filepath.Join(stateDir, "app_registry.json"),
		tasksPath:    filepath.Join(stateDir, "app_tasks.json"),
		Trust:        NewTrustStore(stateDir),
		activeLocks:  map[string]string{},
	}
	return pm
}

func (pm *PlatformManager) loadRegistryLocked() map[string]*AppRecord {
	recs := map[string]*AppRecord{}
	b, err := os.ReadFile(pm.registryPath)
	if err == nil {
		_ = json.Unmarshal(b, &recs)
	}
	// Ensure built-in catalog manifests exist if not yet registered
	for _, m := range BuiltinCatalogManifests() {
		if _, ok := recs[m.AppID]; !ok {
			recs[m.AppID] = &AppRecord{
				Manifest:     m,
				InstallState: InstallNotInstalled,
				EnableState:  EnableDisabled,
				RunState:     RunStopped,
				HealthState:  HealthUnknown,
			}
		}
	}
	return recs
}

func (pm *PlatformManager) saveRegistryLocked(recs map[string]*AppRecord) error {
	raw, err := json.MarshalIndent(recs, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(pm.registryPath, raw, 0o600)
}

func (pm *PlatformManager) loadTasksLocked() []AppTask {
	b, err := os.ReadFile(pm.tasksPath)
	if err != nil {
		return []AppTask{}
	}
	var tasks []AppTask
	if err := json.Unmarshal(b, &tasks); err != nil {
		return []AppTask{}
	}
	return tasks
}

func (pm *PlatformManager) saveTasksLocked(tasks []AppTask) error {
	// Keep bounded recent history (max 200 tasks)
	if len(tasks) > 200 {
		tasks = tasks[len(tasks)-200:]
	}
	raw, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(pm.tasksPath, raw, 0o600)
}

// ReconcileInterruptedTasks runs on daemon startup (R07) to transition any orphan RUNNING
// tasks left by power loss or daemon crash into INTERRUPTED with recovery guidance.
func (pm *PlatformManager) ReconcileInterruptedTasks() int {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	tasks := pm.loadTasksLocked()
	recs := pm.loadRegistryLocked()
	now := time.Now().UTC().Format(time.RFC3339)
	reconciled := 0
	for i := range tasks {
		if tasks[i].Status == TaskRunning {
			tasks[i].Status = TaskInterrupted
			tasks[i].UpdatedAtUTC = now
			tasks[i].FinishedAtUTC = now
			tasks[i].Error = "daemon restarted or power lost before lifecycle task finished"
			tasks[i].RecoveryAction = "请核对应用实际状态后选择重试、回滚至上一快照或清理半成品"
			if rec, ok := recs[tasks[i].AppID]; ok {
				if rec.InstallState == InstallInstalling || rec.InstallState == InstallUpgrading || rec.InstallState == InstallUninstalling {
					rec.RunState = RunFailed
					rec.HealthState = HealthUnknown
					rec.LastError = tasks[i].Error
				}
			}
			reconciled++
		}
	}
	if reconciled > 0 {
		_ = pm.saveTasksLocked(tasks)
		_ = pm.saveRegistryLocked(recs)
	}
	return reconciled
}

// BeginTask acquires a per-app_id concurrency lock and persists a RUNNING task.
func (pm *PlatformManager) BeginTask(appID, action string) (AppTask, error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if !reAppID.MatchString(appID) {
		return AppTask{}, fmt.Errorf("invalid app_id")
	}
	if _, err := os.Lstat(pm.configTransactionPath(appID)); !os.IsNotExist(err) {
		return AppTask{}, fmt.Errorf("configuration recovery required for %s", appID)
	}
	if existingID, busy := pm.activeLocks[appID]; busy {
		return AppTask{}, verr("ERR_TASK_CONFLICT", "app_id", fmt.Sprintf("app %q already has active task %s", appID, existingID))
	}
	now := time.Now().UTC()
	task := AppTask{
		TaskID:       fmt.Sprintf("app-%s-%d", appID, now.UnixNano()),
		AppID:        appID,
		Action:       action,
		Status:       TaskRunning,
		StartedAtUTC: now.Format(time.RFC3339),
		UpdatedAtUTC: now.Format(time.RFC3339),
	}
	pm.activeLocks[appID] = task.TaskID
	tasks := append(pm.loadTasksLocked(), task)
	if err := pm.saveTasksLocked(tasks); err != nil {
		delete(pm.activeLocks, appID)
		return AppTask{}, err
	}
	return task, nil
}

// FinishTask releases the per-app_id lock and marks the persisted task SUCCEEDED or FAILED.
func (pm *PlatformManager) FinishTask(taskID, appID string, taskErr error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pm.activeLocks[appID] == taskID {
		delete(pm.activeLocks, appID)
	}
	tasks := pm.loadTasksLocked()
	now := time.Now().UTC().Format(time.RFC3339)
	for i := range tasks {
		if tasks[i].TaskID == taskID {
			tasks[i].UpdatedAtUTC = now
			tasks[i].FinishedAtUTC = now
			if taskErr != nil {
				tasks[i].Status = TaskFailed
				tasks[i].Error = taskErr.Error()
			} else {
				tasks[i].Status = TaskSucceeded
			}
			break
		}
	}
	_ = pm.saveTasksLocked(tasks)
}

// RegisterApp validates and registers a dynamic AppManifest (standard package or auto-generated Compose).
func (pm *PlatformManager) RegisterApp(m AppManifest, trustCat TrustCategory) (*AppRecord, error) {
	if err := ValidateManifest(&m); err != nil {
		return nil, err
	}
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	rec := recs[m.AppID]
	if rec == nil {
		rec = &AppRecord{
			InstallState: InstallNotInstalled,
			EnableState:  EnableDisabled,
			RunState:     RunStopped,
			HealthState:  HealthUnknown,
		}
	}
	rec.Manifest = m
	rec.TrustCategory = trustCat
	recs[m.AppID] = rec
	if err := pm.saveRegistryLocked(recs); err != nil {
		return nil, err
	}
	cp := *rec
	return &cp, nil
}

// SetManualStop persists manual-stop state so reboot never auto-starts a user-stopped app (R07).
func (pm *PlatformManager) SetManualStop(appID string, stopped bool) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	rec, ok := recs[appID]
	if !ok {
		return verr("ERR_APP_NOT_FOUND", "app_id", "unknown app: "+appID)
	}
	rec.ManualStopped = stopped
	if stopped {
		rec.EnableState = EnableDisabled
		rec.RunState = RunStopped
	} else {
		rec.EnableState = EnableEnabled
	}
	return pm.saveRegistryLocked(recs)
}

func (pm *PlatformManager) ListApps() []AppRecord {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	keys := make([]string, 0, len(recs))
	for k := range recs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]AppRecord, 0, len(keys))
	for _, k := range keys {
		out = append(out, *recs[k])
	}
	return out
}

func (pm *PlatformManager) ListTasks() []AppTask {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.loadTasksLocked()
}

// GetApp returns a single AppRecord by app_id.
func (pm *PlatformManager) GetApp(appID string) (AppRecord, bool) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	rec, ok := recs[appID]
	if !ok || rec == nil {
		return AppRecord{}, false
	}
	return *rec, true
}

// UpdateAppRecord atomically updates an existing AppRecord in the registry.
func (pm *PlatformManager) UpdateAppRecord(rec AppRecord) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	cp := rec
	recs[rec.Manifest.AppID] = &cp
	return pm.saveRegistryLocked(recs)
}

func (pm *PlatformManager) removeAppRecord(appID string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	delete(recs, appID)
	return pm.saveRegistryLocked(recs)
}

// UpdateAppObservation applies a probe only when no lifecycle operation has
// started and the record still matches what was observed.
func (pm *PlatformManager) UpdateAppObservation(previous, observed AppRecord) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	appID := previous.Manifest.AppID
	if _, busy := pm.activeLocks[appID]; busy {
		return nil
	}
	if _, err := os.Lstat(pm.configTransactionPath(appID)); !os.IsNotExist(err) {
		return nil
	}
	recs := pm.loadRegistryLocked()
	if current := recs[appID]; current == nil || !reflect.DeepEqual(*current, previous) {
		return nil
	}
	recs[appID] = &observed
	return pm.saveRegistryLocked(recs)
}

// LoadAppConfigRaw reads unmasked persisted app parameters for host .env materialization only.
func (pm *PlatformManager) LoadAppConfigRaw(appID string) (map[string]string, error) {
	if !reAppID.MatchString(appID) {
		return nil, verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id")
	}
	pm.mu.Lock()
	defer pm.mu.Unlock()
	cfgPath := filepath.Join(pm.stateDir, "app-configs", appID+".json")
	vals := map[string]string{}
	if raw, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(raw, &vals); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return vals, nil
}

// SaveAppConfig atomically persists declarative app parameters (0600), preserving
// existing secret values when the client submits the masked placeholder.
func (pm *PlatformManager) SaveAppConfig(appID string, values map[string]string) (map[string]string, error) {
	if !reAppID.MatchString(appID) {
		return nil, verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id")
	}
	pm.mu.Lock()
	defer pm.mu.Unlock()
	cfgPath := filepath.Join(pm.stateDir, "app-configs", appID+".json")
	prev := map[string]string{}
	if raw, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(raw, &prev); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	merged := map[string]string{}
	for k, v := range prev {
		merged[k] = v
	}
	for k, v := range values {
		if v == "***CONFIGURED***" {
			continue
		}
		merged[k] = v
	}
	raw, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := store.AtomicWriteFile(cfgPath, raw, 0o600); err != nil {
		return nil, err
	}
	return pm.maskConfigLocked(appID, merged), nil
}

// LoadAppConfig reads persisted app parameters with secret fields masked.
func (pm *PlatformManager) LoadAppConfig(appID string) (map[string]string, error) {
	if !reAppID.MatchString(appID) {
		return nil, verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id")
	}
	pm.mu.Lock()
	defer pm.mu.Unlock()
	cfgPath := filepath.Join(pm.stateDir, "app-configs", appID+".json")
	vals := map[string]string{}
	raw, err := os.ReadFile(pm.configTransactionPath(appID))
	if err == nil {
		var txn appConfigTransaction
		if err := json.Unmarshal(raw, &txn); err != nil {
			return nil, err
		}
		file, ok := txn.Files["params"]
		if !ok {
			return nil, fmt.Errorf("incomplete configuration recovery journal")
		}
		if file.Exists {
			if err := json.Unmarshal(file.Data, &vals); err != nil {
				return nil, err
			}
		}
	} else if os.IsNotExist(err) {
		if raw, err := os.ReadFile(cfgPath); err == nil {
			if err := json.Unmarshal(raw, &vals); err != nil {
				return nil, err
			}
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	} else {
		return nil, err
	}
	return pm.maskConfigLocked(appID, vals), nil
}

func (pm *PlatformManager) maskConfigLocked(appID string, vals map[string]string) map[string]string {
	recs := pm.loadRegistryLocked()
	secrets := map[string]bool{}
	if rec, ok := recs[appID]; ok && rec.Manifest.Config != nil {
		for _, sf := range rec.Manifest.Config.SecretFields {
			secrets[sf] = true
		}
	}
	out := make(map[string]string, len(vals))
	for k, v := range vals {
		if secrets[k] && v != "" {
			out[k] = "***CONFIGURED***"
		} else {
			out[k] = v
		}
	}
	return out
}

// BuiltinCatalogManifests provides standard manifest definitions for the 6 initial NexVia catalog apps.
func BuiltinCatalogManifests() []AppManifest {
	placeholderDigest := "0000000000000000000000000000000000000000000000000000000000000000"
	return []AppManifest{
		{
			SchemaVersion:   SupportedSchemaVersion,
			ContractVersion: CurrentContractVersion,
			AppID:           "nexproxy",
			DisplayName:     "NexProxy",
			Icon:            "proxy",
			Summary:         "独立代理应用（基于 sing-box 的二级分流与策略管理）",
			Version:         "0.12.0-1",
			VersionScheme:   "deb",
			Publisher:       PublisherSpec{ID: OfficialPublisherID, Name: "NexVia Official", License: "NexVia-Own + GPL-3.0-or-later"},
			NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
			DeployType:      "deb",
			Deb:             &DebSpec{PackageName: "nexproxy", SystemdUnit: "nexproxy.service", RunAsUser: "nexproxy", ReplacesPackages: []string{"nexvia-omnia"}, LegacyAppIDs: []string{"omnia"}},
			Artifacts:       ArtifactsSpec{SourceType: "iso_local", Files: []ArtifactFile{{Path: "pool/nexproxy.deb", SHA256: placeholderDigest}}, Signature: SignatureSpec{Scheme: "apt_release"}},
			Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "uds", Target: "/run/nexvia/nexproxy.sock"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "strict_proxy"}},
			Network:         NetworkSpec{DefaultWANExpose: false},
			UIEntry:         UIEntrySpec{Mode: "independent_webui", MenuSlot: "proxy", ServiceEndpoints: []ServiceEndpoint{{Type: "uds", Address: "/run/nexvia/nexproxy.sock"}}},
			Capabilities:    []string{CapProxyLevel2Handoff, CapOutboundPolicy, CapHealthReport, CapLogsAlerts},
			Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/nexproxy", DataDir: "/var/lib/nexvia/apps/nexproxy", UninstallKeepDataDefault: true},
		},
		{
			SchemaVersion:   SupportedSchemaVersion,
			ContractVersion: CurrentContractVersion,
			AppID:           "paopaodns",
			DisplayName:     "PaoPaoDNS",
			Icon:            "dns",
			Summary:         "可选本地分流与缓存 DNS 容器服务（作为系统 DNS 可选上游）",
			Version:         "1.4.2",
			VersionScheme:   "semver",
			Publisher:       PublisherSpec{ID: OfficialPublisherID, Name: "NexVia Official", License: "GPL-3.0"},
			NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
			DeployType:      "docker_compose",
			Compose:         &ComposeSpec{ProjectName: "nexvia-app-paopaodns", TemplateFile: "docker-compose.yml", AllowCustomYAML: true},
			Dependencies:    &DependenciesSpec{Apps: []AppDependency{{AppID: "docker"}}},
			Artifacts:       ArtifactsSpec{SourceType: "official_online", Files: []ArtifactFile{{Path: "paopaodns.tar.gz", SHA256: placeholderDigest}}, Signature: SignatureSpec{Scheme: "minisign"}},
			Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "tcp", Target: "127.0.0.1:5353"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "strict_proxy"}},
			Network:         NetworkSpec{Listeners: []ListenerSpec{{Bind: "127.0.0.1", Port: 5353, Protocol: "both", Scope: "loopback"}}, DefaultWANExpose: false},
			UIEntry:         UIEntrySpec{Mode: "standard_schema", MenuSlot: "extensions", ServiceEndpoints: []ServiceEndpoint{{Type: "dns", Address: "127.0.0.1:5353", Protocol: "both"}}},
			Capabilities:    []string{CapDNSProvider, CapOutboundPolicy, CapHealthReport, CapLogsAlerts},
			Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/paopaodns", DataDir: "/var/lib/nexvia/apps/paopaodns", UninstallKeepDataDefault: true},
		},
		{
			SchemaVersion:   SupportedSchemaVersion,
			ContractVersion: CurrentContractVersion,
			AppID:           "substore",
			DisplayName:     "Sub-Store",
			Icon:            "layers",
			Summary:         "独立订阅转换与聚合管理服务（保留原生 Web 管理界面）",
			Version:         "2.14.0",
			VersionScheme:   "semver",
			Publisher:       PublisherSpec{ID: OfficialPublisherID, Name: "NexVia Official", License: "AGPL-3.0"},
			NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
			DeployType:      "docker_compose",
			Compose:         &ComposeSpec{ProjectName: "nexvia-app-substore", TemplateFile: "docker-compose.yml", AllowCustomYAML: true},
			Dependencies:    &DependenciesSpec{Apps: []AppDependency{{AppID: "docker"}}},
			Artifacts:       ArtifactsSpec{SourceType: "official_online", Files: []ArtifactFile{{Path: "substore.tar.gz", SHA256: placeholderDigest}}, Signature: SignatureSpec{Scheme: "minisign"}},
			Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "http", Target: "http://127.0.0.1:3001/"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "strict_proxy"}},
			Network:         NetworkSpec{Listeners: []ListenerSpec{{Bind: "127.0.0.1", Port: 3001, Protocol: "tcp", Scope: "loopback"}}, DefaultWANExpose: false},
			UIEntry:         UIEntrySpec{Mode: "independent_webui", MenuSlot: "extensions", ManagementURL: map[string]any{"origin_mode": "isolated_port_or_origin", "port": 3001}},
			Capabilities:    []string{CapOutboundPolicy, CapHealthReport, CapLogsAlerts},
			Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/substore", DataDir: "/var/lib/nexvia/apps/substore", UninstallKeepDataDefault: true},
		},
		{
			SchemaVersion:   SupportedSchemaVersion,
			ContractVersion: CurrentContractVersion,
			AppID:           "cloudflared",
			DisplayName:     "cloudflared",
			Icon:            "cloud",
			Summary:         "Cloudflare Tunnel 内网穿透客户端",
			Version:         "2025.4.0-1",
			VersionScheme:   "deb",
			Publisher:       PublisherSpec{ID: OfficialPublisherID, Name: "NexVia Official", License: "Apache-2.0"},
			NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
			DeployType:      "deb",
			Deb:             &DebSpec{PackageName: "cloudflared", SystemdUnit: "cloudflared.service"},
			Artifacts:       ArtifactsSpec{SourceType: "official_online", Files: []ArtifactFile{{Path: "cloudflared.deb", SHA256: placeholderDigest}}, Signature: SignatureSpec{Scheme: "minisign"}},
			Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "systemd", Target: "cloudflared.service"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "strict_proxy"}},
			Network:         NetworkSpec{DefaultWANExpose: false},
			UIEntry:         UIEntrySpec{Mode: "standard_schema", MenuSlot: "extensions"},
			Capabilities:    []string{CapOutboundPolicy, CapHealthReport, CapLogsAlerts},
			Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/cloudflared", DataDir: "/var/lib/nexvia/apps/cloudflared", UninstallKeepDataDefault: true},
		},
		{
			SchemaVersion:   SupportedSchemaVersion,
			ContractVersion: CurrentContractVersion,
			AppID:           "ddns",
			DisplayName:     "DDNS",
			Icon:            "globe",
			Summary:         "动态域名解析服务（官方 jeessy/ddns-go，保留原生 Web 界面）",
			Version:         "6.7.2",
			VersionScheme:   "semver",
			Publisher:       PublisherSpec{ID: OfficialPublisherID, Name: "NexVia Official", License: "MIT"},
			NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
			DeployType:      "docker_compose",
			Compose:         &ComposeSpec{ProjectName: "nexvia-app-ddns", TemplateFile: "docker-compose.yml", AllowCustomYAML: true},
			Dependencies:    &DependenciesSpec{Apps: []AppDependency{{AppID: "docker"}}},
			Artifacts:       ArtifactsSpec{SourceType: "official_online", Files: []ArtifactFile{{Path: "docker-compose.yml", SHA256: placeholderDigest}}, Signature: SignatureSpec{Scheme: "none"}},
			Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "http", Target: "http://127.0.0.1:9876/"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "strict_proxy"}},
			Network:         NetworkSpec{Listeners: []ListenerSpec{{Bind: "127.0.0.1", Port: 9876, Protocol: "tcp", Scope: "loopback"}}, DefaultWANExpose: false},
			UIEntry:         UIEntrySpec{Mode: "independent_webui", MenuSlot: "extensions", ManagementURL: map[string]any{"origin_mode": "isolated_port_or_origin", "port": 9876}},
			Capabilities:    []string{CapOutboundPolicy, CapHealthReport, CapLogsAlerts},
			Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/ddns", DataDir: "/var/lib/nexvia/apps/ddns", UninstallKeepDataDefault: true},
		},
		{
			SchemaVersion:   SupportedSchemaVersion,
			ContractVersion: CurrentContractVersion,
			AppID:           "docker",
			DisplayName:     "Docker",
			Icon:            "box",
			Summary:         "按需启用的公共容器运行环境（默认不安装、不常驻）",
			Version:         "26.1.5-1",
			VersionScheme:   "deb",
			Publisher:       PublisherSpec{ID: OfficialPublisherID, Name: "NexVia Official", License: "Apache-2.0"},
			NexViaCompat:    NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{CurrentPlatformArch}},
			DeployType:      "deb",
			Deb:             &DebSpec{PackageName: "docker.io", SystemdUnit: "docker.service"},
			Artifacts:       ArtifactsSpec{SourceType: "official_online", Files: []ArtifactFile{{Path: "docker.io.deb", SHA256: placeholderDigest}}, Signature: SignatureSpec{Scheme: "apt_release"}},
			Runtime:         RuntimeSpec{HealthCheck: HealthCheckSpec{Type: "systemd", Target: "docker.service"}, OutboundDefaults: OutboundDefaults{Runtime: "direct_wan", Updater: "direct_wan"}},
			Network:         NetworkSpec{DefaultWANExpose: false},
			UIEntry:         UIEntrySpec{Mode: "background_service", MenuSlot: "none"},
			Capabilities:    []string{CapOutboundPolicy, CapHealthReport, CapLogsAlerts},
			Data:            DataSpec{ConfigDir: "/etc/nexvia/apps/docker", DataDir: "/var/lib/nexvia/apps/docker", UninstallKeepDataDefault: true},
		},
	}
}

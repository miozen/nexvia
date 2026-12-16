// Package appplatform implements APP-02 (Software Center & Unified App
// Lifecycle), including machine-validatable app-manifest.json schema rules,
// six-category trust classification, DEB admission inspection, four-dimensional
// lifecycle state with crash reconciliation, and independent app age backup.
package appplatform

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	SupportedSchemaVersion  = "1.0"
	SupportedContractMajor  = 1
	CurrentContractVersion  = "1.0.0"
	CurrentPlatformArch     = "amd64"
)

var (
	reAppID   = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)
	reSHA256  = regexp.MustCompile(`^[a-f0-9]{64}$`)
	reSemVer  = regexp.MustCompile(`^([0-9]+)\.([0-9]+)\.([0-9]+)(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)
	reDebVer  = regexp.MustCompile(`^(?:([0-9]+):)?([0-9][0-9A-Za-z.+:~-]*?)(?:-([0-9A-Za-z.+~]+))?$`)
	reIconRef = regexp.MustCompile(`^[a-zA-Z0-9._/-]{1,128}$`)
)

// ValidationError carries a structured APP-01-R error code.
type ValidationError struct {
	Code    string `json:"code"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s (%s): %s", e.Code, e.Field, e.Message)
}

func verr(code, field, msg string) error {
	return &ValidationError{Code: code, Field: field, Message: msg}
}

type PublisherSpec struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Homepage    string `json:"homepage,omitempty"`
	License     string `json:"license"`
	PublicKeyID string `json:"public_key_id,omitempty"`
}

type NexViaCompat struct {
	MinVersion string   `json:"min_version"`
	MaxVersion string   `json:"max_version,omitempty"`
	Arch       []string `json:"arch"`
}

type DebSpec struct {
	PackageName      string   `json:"package_name"`
	SystemdUnit      string   `json:"systemd_unit"`
	RunAsUser        string   `json:"run_as_user,omitempty"`
	ReplacesPackages []string `json:"replaces_packages,omitempty"`
	LegacyAppIDs     []string `json:"legacy_app_ids,omitempty"`
}

type ComposeImageRef struct {
	Ref    string `json:"ref"`
	Digest string `json:"digest,omitempty"`
}

type ComposeSpec struct {
	ProjectName     string            `json:"project_name"`
	TemplateFile    string            `json:"template_file"`
	EnvTemplateFile string            `json:"env_template_file,omitempty"`
	Images          []ComposeImageRef `json:"images,omitempty"`
	AllowCustomYAML bool              `json:"allow_custom_yaml"`
}

type ArtifactFile struct {
	Path      string `json:"path"`
	SizeBytes int64  `json:"size_bytes"`
	SHA256    string `json:"sha256"`
}

type SignatureSpec struct {
	Scheme string `json:"scheme"` // minisign | apt_release | none
	File   string `json:"file,omitempty"`
	KeyID  string `json:"key_id,omitempty"`
}

type ArtifactsSpec struct {
	SourceType string         `json:"source_type"` // official_online | iso_local | custom_repo | manual_offline
	Files      []ArtifactFile `json:"files"`
	Signature  SignatureSpec  `json:"signature"`
}

type AppDependency struct {
	AppID      string `json:"app_id"`
	MinVersion string `json:"min_version,omitempty"`
}

type DependenciesSpec struct {
	Apps               []AppDependency `json:"apps,omitempty"`
	SystemPackages     []string        `json:"system_packages,omitempty"`
	RecommendedFreeMiB int64           `json:"recommended_free_mib,omitempty"`
}

type ConfigSpec struct {
	Schema       []map[string]any  `json:"schema,omitempty"`
	EnvMapping   map[string]string `json:"env_mapping,omitempty"`
	SecretFields []string          `json:"secret_fields,omitempty"`
}

type HealthCheckSpec struct {
	Type        string `json:"type"` // systemd | compose | http | tcp | uds
	Target      string `json:"target"`
	IntervalSec int    `json:"interval_sec,omitempty"`
	TimeoutSec  int    `json:"timeout_sec,omitempty"`
}

type OutboundDefaults struct {
	Runtime string `json:"runtime"` // direct_wan | strict_proxy
	Updater string `json:"updater"` // direct_wan | strict_proxy
}

type RuntimeSpec struct {
	AutoStartDefault bool             `json:"auto_start_default"`
	HealthCheck      HealthCheckSpec  `json:"health_check"`
	OutboundDefaults OutboundDefaults `json:"outbound_defaults"`
}

type ListenerSpec struct {
	Bind     string `json:"bind"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"` // tcp | udp | both
	Scope    string `json:"scope"`    // loopback | lan
}

type NetworkSpec struct {
	Listeners        []ListenerSpec `json:"listeners,omitempty"`
	DefaultWANExpose bool           `json:"default_wan_expose"`
}

type ServiceEndpoint struct {
	Type     string `json:"type"`
	Address  string `json:"address"`
	Protocol string `json:"protocol,omitempty"`
}

type UIEntrySpec struct {
	Mode             string            `json:"mode"`      // standard_schema | independent_webui | background_service
	MenuSlot         string            `json:"menu_slot"` // proxy | extensions | none
	ManagementURL    map[string]any    `json:"management_url,omitempty"`
	ServiceEndpoints []ServiceEndpoint `json:"service_endpoints,omitempty"`
}

type DataSpec struct {
	ConfigDir                string   `json:"config_dir"`
	DataDir                  string   `json:"data_dir"`
	BackupInclude            []string `json:"backup_include,omitempty"`
	BackupExclude            []string `json:"backup_exclude,omitempty"`
	UninstallKeepDataDefault bool     `json:"uninstall_keep_data_default"`
}

type UpgradeSpec struct {
	RollbackSupported           bool   `json:"rollback_supported"`
	IrreversibleDataMigration   bool   `json:"irreversible_data_migration"`
	BackupRequiredBeforeMigrate bool   `json:"backup_required_before_migration,omitempty"`
	MinUpgradeFrom              string `json:"min_upgrade_from,omitempty"`
}

// AppManifest is the canonical APP-01-R machine-validatable app descriptor.
type AppManifest struct {
	SchemaVersion   string            `json:"schema_version"`
	ContractVersion string            `json:"contract_version"`
	AppID           string            `json:"app_id"`
	DisplayName     string            `json:"display_name"`
	Icon            string            `json:"icon,omitempty"`
	Summary         string            `json:"summary"`
	Version         string            `json:"version"`
	VersionScheme   string            `json:"version_scheme"` // deb | semver
	Publisher       PublisherSpec     `json:"publisher"`
	NexViaCompat    NexViaCompat      `json:"nexvia_compat"`
	DeployType      string            `json:"deploy_type"` // deb | docker_compose
	Deb             *DebSpec          `json:"deb,omitempty"`
	Compose         *ComposeSpec      `json:"compose,omitempty"`
	Artifacts       ArtifactsSpec     `json:"artifacts"`
	Dependencies    *DependenciesSpec `json:"dependencies,omitempty"`
	Config          *ConfigSpec       `json:"config,omitempty"`
	Runtime         RuntimeSpec       `json:"runtime"`
	Network         NetworkSpec       `json:"network"`
	UIEntry         UIEntrySpec       `json:"ui_entry"`
	Capabilities    []string          `json:"capabilities,omitempty"`
	Data            DataSpec          `json:"data"`
	Upgrade         *UpgradeSpec      `json:"upgrade,omitempty"`
	AutoGenerated   bool              `json:"auto_generated,omitempty"` // true for Generic Compose Onboarding
}

// ValidateManifest performs full machine validation against APP-01-R rules.
func ValidateManifest(m *AppManifest) error {
	if m == nil {
		return verr("ERR_MANIFEST_INVALID", "manifest", "manifest is nil")
	}
	if m.SchemaVersion != SupportedSchemaVersion {
		return verr("ERR_MANIFEST_SCHEMA", "schema_version", fmt.Sprintf("expected %q, got %q", SupportedSchemaVersion, m.SchemaVersion))
	}
	cm := reSemVer.FindStringSubmatch(strings.TrimSpace(m.ContractVersion))
	if cm == nil {
		return verr("ERR_CONTRACT_INCOMPATIBLE", "contract_version", "must be valid SemVer")
	}
	major, _ := strconv.Atoi(cm[1])
	if major != SupportedContractMajor {
		return verr("ERR_CONTRACT_INCOMPATIBLE", "contract_version", fmt.Sprintf("unsupported contract major %d (expected %d)", major, SupportedContractMajor))
	}
	if !reAppID.MatchString(m.AppID) {
		return verr("ERR_MANIFEST_INVALID", "app_id", "must match ^[a-z][a-z0-9-]{1,31}$")
	}
	if n := len([]rune(strings.TrimSpace(m.DisplayName))); n == 0 || n > 48 {
		return verr("ERR_MANIFEST_INVALID", "display_name", "must be 1..48 characters")
	}
	if m.Icon != "" {
		lower := strings.ToLower(m.Icon)
		if strings.Contains(lower, "http://") || strings.Contains(lower, "https://") || strings.Contains(lower, "<script") || strings.Contains(m.Icon, "..") || !reIconRef.MatchString(m.Icon) {
			return verr("ERR_ICON_UNSAFE", "icon", "external URLs, traversal, or script content forbidden in icon")
		}
	}
	if n := len([]rune(strings.TrimSpace(m.Summary))); n == 0 || n > 120 {
		return verr("ERR_MANIFEST_INVALID", "summary", "must be 1..120 characters")
	}
	switch m.VersionScheme {
	case "semver":
		if !reSemVer.MatchString(strings.TrimSpace(m.Version)) {
			return verr("ERR_VERSION_INVALID", "version", "invalid semver version")
		}
	case "deb":
		if !reDebVer.MatchString(strings.TrimSpace(m.Version)) {
			return verr("ERR_VERSION_INVALID", "version", "invalid Debian version")
		}
	default:
		return verr("ERR_VERSION_SCHEME", "version_scheme", "must be 'deb' or 'semver'")
	}
	if strings.TrimSpace(m.Publisher.ID) == "" || strings.TrimSpace(m.Publisher.Name) == "" || strings.TrimSpace(m.Publisher.License) == "" {
		return verr("ERR_MANIFEST_INVALID", "publisher", "publisher id, name, and license are required")
	}
	if strings.TrimSpace(m.NexViaCompat.MinVersion) == "" || len(m.NexViaCompat.Arch) == 0 {
		return verr("ERR_PLATFORM_INCOMPATIBLE", "nexvia_compat", "min_version and arch are required")
	}
	switch m.DeployType {
	case "deb":
		if m.Deb == nil || strings.TrimSpace(m.Deb.PackageName) == "" || strings.TrimSpace(m.Deb.SystemdUnit) == "" {
			return verr("ERR_DEB_BINDING_MISMATCH", "deb", "deb.package_name and deb.systemd_unit are required for deploy_type=deb")
		}
	case "docker_compose":
		if m.Compose == nil || strings.TrimSpace(m.Compose.TemplateFile) == "" {
			return verr("ERR_MANIFEST_INVALID", "compose", "compose.template_file is required for deploy_type=docker_compose")
		}
		wantProj := "nexvia-app-" + m.AppID
		if m.Compose.ProjectName != wantProj {
			return verr("ERR_MANIFEST_INVALID", "compose.project_name", fmt.Sprintf("must equal %q", wantProj))
		}
		if m.Artifacts.SourceType == "manual_offline" || m.Artifacts.SourceType == "iso_local" {
			if len(m.Compose.Images) == 0 {
				return verr("ERR_OFFLINE_IMAGE_MISSING", "compose.images", "offline Compose package must declare image digests/tarballs (single YAML is not a complete offline bundle)")
			}
		}
	default:
		return verr("ERR_DEPLOY_TYPE", "deploy_type", "must be 'deb' or 'docker_compose'")
	}
	switch m.Artifacts.SourceType {
	case "official_online", "iso_local", "custom_repo", "manual_offline":
	default:
		return verr("ERR_MANIFEST_INVALID", "artifacts.source_type", "invalid source_type")
	}
	if len(m.Artifacts.Files) == 0 {
		return verr("ERR_MANIFEST_INVALID", "artifacts.files", "at least one artifact file is required")
	}
	for i, f := range m.Artifacts.Files {
		if strings.TrimSpace(f.Path) == "" || strings.Contains(f.Path, "..") {
			return verr("ERR_MANIFEST_INVALID", fmt.Sprintf("artifacts.files[%d].path", i), "invalid artifact path")
		}
		if !reSHA256.MatchString(strings.ToLower(strings.TrimSpace(f.SHA256))) {
			return verr("ERR_DIGEST_MISMATCH", fmt.Sprintf("artifacts.files[%d].sha256", i), "sha256 must be a valid 64-char hex digest")
		}
	}
	switch m.Artifacts.Signature.Scheme {
	case "minisign", "apt_release", "none":
	default:
		return verr("ERR_MANIFEST_INVALID", "artifacts.signature.scheme", "must be minisign, apt_release, or none")
	}
	switch m.Runtime.HealthCheck.Type {
	case "systemd", "compose", "http", "tcp", "uds":
		if strings.TrimSpace(m.Runtime.HealthCheck.Target) == "" {
			return verr("ERR_RUNTIME_SPEC", "runtime.health_check.target", "target is required")
		}
	default:
		return verr("ERR_RUNTIME_SPEC", "runtime.health_check.type", "invalid health_check type")
	}
	if !isValidOutbound(m.Runtime.OutboundDefaults.Runtime) || !isValidOutbound(m.Runtime.OutboundDefaults.Updater) {
		return verr("ERR_RUNTIME_SPEC", "runtime.outbound_defaults", "runtime and updater outbound must be direct_wan or strict_proxy")
	}
	if m.Network.DefaultWANExpose {
		return verr("ERR_WAN_EXPOSE_FORBIDDEN", "network.default_wan_expose", "apps must never expose WAN by default")
	}
	for i, l := range m.Network.Listeners {
		if l.Port < 1 || l.Port > 65535 {
			return verr("ERR_MANIFEST_INVALID", fmt.Sprintf("network.listeners[%d].port", i), "port must be 1..65535")
		}
		if l.Protocol != "tcp" && l.Protocol != "udp" && l.Protocol != "both" {
			return verr("ERR_MANIFEST_INVALID", fmt.Sprintf("network.listeners[%d].protocol", i), "protocol must be tcp, udp, or both")
		}
		if l.Scope != "loopback" && l.Scope != "lan" {
			return verr("ERR_WAN_EXPOSE_FORBIDDEN", fmt.Sprintf("network.listeners[%d].scope", i), "scope must be loopback or lan")
		}
	}
	// Apply defaults for ui_entry if omitted
	if m.UIEntry.Mode == "" {
		m.UIEntry.Mode = "background_service"
	}
	if m.UIEntry.MenuSlot == "" {
		m.UIEntry.MenuSlot = "none"
	}
	switch m.UIEntry.Mode {
	case "standard_schema", "independent_webui", "background_service":
	default:
		return verr("ERR_MANIFEST_INVALID", "ui_entry.mode", "invalid ui_entry.mode")
	}
	switch m.UIEntry.MenuSlot {
	case "proxy", "extensions", "none":
	default:
		return verr("ERR_MANIFEST_INVALID", "ui_entry.menu_slot", "invalid ui_entry.menu_slot")
	}
	// Data directory boundary enforcement
	wantCfg := filepath.Clean("/etc/nexvia/apps/" + m.AppID)
	wantData := filepath.Clean("/var/lib/nexvia/apps/" + m.AppID)
	if filepath.Clean(m.Data.ConfigDir) != wantCfg {
		return verr("ERR_PATH_OUT_OF_SCOPE", "data.config_dir", fmt.Sprintf("must equal %q", wantCfg))
	}
	if filepath.Clean(m.Data.DataDir) != wantData {
		return verr("ERR_PATH_OUT_OF_SCOPE", "data.data_dir", fmt.Sprintf("must equal %q", wantData))
	}
	if !m.Data.UninstallKeepDataDefault {
		return verr("ERR_MANIFEST_INVALID", "data.uninstall_keep_data_default", "uninstall_keep_data_default must be true")
	}
	if m.Upgrade != nil && m.Upgrade.IrreversibleDataMigration && !m.Upgrade.BackupRequiredBeforeMigrate {
		return verr("ERR_MIGRATION_POLICY", "upgrade.backup_required_before_migration", "irreversible data migration must require pre-migration backup")
	}
	return nil
}

func isValidOutbound(v string) bool {
	return v == "direct_wan" || v == "strict_proxy"
}

// CheckNexViaCompat verifies current NexVia version and architecture against nexvia_compat.
func CheckNexViaCompat(compat NexViaCompat, currentVersion, currentArch string) error {
	archOK := false
	for _, a := range compat.Arch {
		if a == currentArch {
			archOK = true
			break
		}
	}
	if !archOK {
		return verr("ERR_PLATFORM_INCOMPATIBLE", "nexvia_compat.arch", fmt.Sprintf("architecture %q not in %v", currentArch, compat.Arch))
	}
	// Compare base SemVer portion of NexVia version (strip -prf/-dev suffix for min/max check if needed)
	cmpMin, err := CompareSemVer(normalizeBaseSemVer(currentVersion), normalizeBaseSemVer(compat.MinVersion))
	if err != nil {
		return verr("ERR_PLATFORM_INCOMPATIBLE", "nexvia_compat.min_version", err.Error())
	}
	if cmpMin < 0 {
		return verr("ERR_PLATFORM_INCOMPATIBLE", "nexvia_compat.min_version", fmt.Sprintf("NexVia %s < min_version %s", currentVersion, compat.MinVersion))
	}
	if strings.TrimSpace(compat.MaxVersion) != "" {
		rawMax := strings.TrimSpace(compat.MaxVersion)
		inclusive := false
		if strings.HasPrefix(rawMax, "<=") {
			inclusive = true
			rawMax = strings.TrimSpace(strings.TrimPrefix(rawMax, "<="))
		} else if strings.HasPrefix(rawMax, "<") {
			rawMax = strings.TrimSpace(strings.TrimPrefix(rawMax, "<"))
		} else {
			inclusive = true
		}
		cmpMax, err := CompareSemVer(normalizeBaseSemVer(currentVersion), normalizeBaseSemVer(rawMax))
		if err != nil {
			return verr("ERR_PLATFORM_INCOMPATIBLE", "nexvia_compat.max_version", err.Error())
		}
		if (inclusive && cmpMax > 0) || (!inclusive && cmpMax >= 0) {
			return verr("ERR_PLATFORM_INCOMPATIBLE", "nexvia_compat.max_version", fmt.Sprintf("NexVia %s exceeds max_version %s", currentVersion, compat.MaxVersion))
		}
	}
	return nil
}

func normalizeBaseSemVer(v string) string {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx > 0 {
		return v[:idx]
	}
	return v
}

// CompareVersions compares two versions strictly under the same version_scheme ("deb" or "semver").
func CompareVersions(scheme, a, b string) (int, error) {
	switch scheme {
	case "semver":
		return CompareSemVer(a, b)
	case "deb":
		return CompareDebianVersion(a, b)
	default:
		return 0, verr("ERR_VERSION_SCHEME", "version_scheme", "unsupported version_scheme: "+scheme)
	}
}

// CompareSemVer compares two SemVer 2.0.0 strings.
func CompareSemVer(a, b string) (int, error) {
	ma := reSemVer.FindStringSubmatch(strings.TrimSpace(a))
	mb := reSemVer.FindStringSubmatch(strings.TrimSpace(b))
	if ma == nil || mb == nil {
		return 0, fmt.Errorf("invalid semver comparison: %q vs %q", a, b)
	}
	for i := 1; i <= 3; i++ {
		va, _ := strconv.Atoi(ma[i])
		vb, _ := strconv.Atoi(mb[i])
		if va != vb {
			if va < vb {
				return -1, nil
			}
			return 1, nil
		}
	}
	pa, pb := ma[4], mb[4]
	if pa == pb {
		return 0, nil
	}
	if pa == "" {
		return 1, nil // release > prerelease
	}
	if pb == "" {
		return -1, nil
	}
	partsA := strings.Split(pa, ".")
	partsB := strings.Split(pb, ".")
	for i := 0; i < len(partsA) && i < len(partsB); i++ {
		if partsA[i] == partsB[i] {
			continue
		}
		na, errA := strconv.Atoi(partsA[i])
		nb, errB := strconv.Atoi(partsB[i])
		if errA == nil && errB == nil {
			if na < nb {
				return -1, nil
			}
			return 1, nil
		}
		if errA == nil {
			return -1, nil
		}
		if errB == nil {
			return 1, nil
		}
		if partsA[i] < partsB[i] {
			return -1, nil
		}
		return 1, nil
	}
	if len(partsA) < len(partsB) {
		return -1, nil
	}
	return 1, nil
}

// CompareDebianVersion implements Debian Policy §5.6.12 version comparison
// (epoch:upstream_version-debian_revision, with '~' sorting before everything).
func CompareDebianVersion(a, b string) (int, error) {
	ma := reDebVer.FindStringSubmatch(strings.TrimSpace(a))
	mb := reDebVer.FindStringSubmatch(strings.TrimSpace(b))
	if ma == nil || mb == nil {
		return 0, fmt.Errorf("invalid Debian version comparison: %q vs %q", a, b)
	}
	ea, _ := strconv.Atoi(ma[1])
	eb, _ := strconv.Atoi(mb[1])
	if ea != eb {
		if ea < eb {
			return -1, nil
		}
		return 1, nil
	}
	if c := compareDebSegment(ma[2], mb[2]); c != 0 {
		return c, nil
	}
	return compareDebSegment(ma[3], mb[3]), nil
}

func compareDebSegment(a, b string) int {
	ia, ib := 0, 0
	for ia < len(a) || ib < len(b) {
		// Non-digit prefix comparison
		for (ia < len(a) && !isDigit(a[ia])) || (ib < len(b) && !isDigit(b[ib])) {
			ca := byte(0)
			cb := byte(0)
			if ia < len(a) && !isDigit(a[ia]) {
				ca = a[ia]
				ia++
			}
			if ib < len(b) && !isDigit(b[ib]) {
				cb = b[ib]
				ib++
			}
			if ca != cb {
				return debCharOrder(ca) - debCharOrder(cb)
			}
		}
		// Numeric segment comparison
		sa, sb := ia, ib
		for ia < len(a) && isDigit(a[ia]) {
			ia++
		}
		for ib < len(b) && isDigit(b[ib]) {
			ib++
		}
		na := strings.TrimLeft(a[sa:ia], "0")
		nb := strings.TrimLeft(b[sb:ib], "0")
		if len(na) != len(nb) {
			if len(na) < len(nb) {
				return -1
			}
			return 1
		}
		if na != nb {
			if na < nb {
				return -1
			}
			return 1
		}
	}
	return 0
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func debCharOrder(c byte) int {
	if c == '~' {
		return -1
	}
	if c == 0 {
		return 0
	}
	if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
		return int(c)
	}
	return int(c) + 256
}

// GenericComposeInput lets users onboard third-party Docker apps with just name + YAML + params,
// without hand-writing app-manifest.json.
type GenericComposeInput struct {
	AppID           string            `json:"app_id"`
	DisplayName     string            `json:"display_name"`
	Summary         string            `json:"summary,omitempty"`
	ComposeYAML     string            `json:"compose_yaml"`
	Params          map[string]string `json:"params,omitempty"`
	RuntimeOutbound string            `json:"runtime_outbound,omitempty"`
	UpdaterOutbound string            `json:"updater_outbound,omitempty"`
	WebPort         int               `json:"web_port,omitempty"`
}

// GenerateGenericComposeManifest auto-generates an internal AppManifest from user Compose input.
// The resulting manifest is subject to the exact same validation, security, outbound, and backup gates.
func GenerateGenericComposeManifest(in GenericComposeInput) (*AppManifest, error) {
	id := strings.TrimSpace(in.AppID)
	if !reAppID.MatchString(id) {
		return nil, verr("ERR_MANIFEST_INVALID", "app_id", "must match ^[a-z][a-z0-9-]{1,31}$")
	}
	if strings.TrimSpace(in.ComposeYAML) == "" {
		return nil, verr("ERR_MANIFEST_INVALID", "compose_yaml", "compose_yaml is required")
	}
	disp := strings.TrimSpace(in.DisplayName)
	if disp == "" {
		disp = id
	}
	summary := strings.TrimSpace(in.Summary)
	if summary == "" {
		summary = "用户自定义 Docker Compose 应用"
	}
	rtOut := in.RuntimeOutbound
	if rtOut == "" {
		rtOut = "direct_wan"
	}
	upOut := in.UpdaterOutbound
	if upOut == "" {
		upOut = "direct_wan"
	}
	sum := sha256.Sum256([]byte(in.ComposeYAML))
	digest := hex.EncodeToString(sum[:])

	uiEntry := UIEntrySpec{
		Mode:     "background_service",
		MenuSlot: "none",
	}
	listeners := []ListenerSpec{}
	if in.WebPort > 0 {
		listeners = append(listeners, ListenerSpec{
			Bind:     "127.0.0.1",
			Port:     in.WebPort,
			Protocol: "tcp",
			Scope:    "lan",
		})
		uiEntry = UIEntrySpec{
			Mode:     "independent_webui",
			MenuSlot: "extensions",
			ManagementURL: map[string]any{
				"origin_mode": "isolated_port_or_origin",
				"port":        in.WebPort,
				"auth_note":   "独立端口不等于 Cookie 隔离或统一鉴权，请确保应用自身认证已启用",
			},
		}
	}

	m := &AppManifest{
		SchemaVersion:   SupportedSchemaVersion,
		ContractVersion: CurrentContractVersion,
		AppID:           id,
		DisplayName:     disp,
		Icon:            "cube",
		Summary:         summary,
		Version:         "1.0.0",
		VersionScheme:   "semver",
		Publisher: PublisherSpec{
			ID:      "custom-compose-local",
			Name:    "Local Custom Compose",
			License: "User-Managed",
		},
		NexViaCompat: NexViaCompat{
			MinVersion: "0.12.0",
			MaxVersion: "<1.0.0",
			Arch:       []string{CurrentPlatformArch},
		},
		DeployType: "docker_compose",
		Compose: &ComposeSpec{
			ProjectName:     "nexvia-app-" + id,
			TemplateFile:    "docker-compose.yml",
			AllowCustomYAML: true,
		},
		Artifacts: ArtifactsSpec{
			SourceType: "custom_repo",
			Files: []ArtifactFile{
				{
					Path:      "docker-compose.yml",
					SizeBytes: int64(len(in.ComposeYAML)),
					SHA256:    digest,
				},
			},
			Signature: SignatureSpec{Scheme: "none"},
		},
		Dependencies: &DependenciesSpec{
			Apps: []AppDependency{{AppID: "docker"}},
		},
		Runtime: RuntimeSpec{
			AutoStartDefault: false,
			HealthCheck: HealthCheckSpec{
				Type:        "compose",
				Target:      "nexvia-app-" + id,
				IntervalSec: 30,
				TimeoutSec:  5,
			},
			OutboundDefaults: OutboundDefaults{
				Runtime: rtOut,
				Updater: upOut,
			},
		},
		Network: NetworkSpec{
			Listeners:        listeners,
			DefaultWANExpose: false,
		},
		UIEntry:      uiEntry,
		Capabilities: []string{"cap.outbound.policy", "cap.health.report", "cap.logs.alerts"},
		Data: DataSpec{
			ConfigDir:                "/etc/nexvia/apps/" + id,
			DataDir:                  "/var/lib/nexvia/apps/" + id,
			UninstallKeepDataDefault: true,
		},
		AutoGenerated: true,
	}
	if err := ValidateManifest(m); err != nil {
		return nil, err
	}
	return m, nil
}

package appplatform

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// TrustCategory encodes the APP-01-R six-category installation trust classification.
type TrustCategory string

const (
	TrustTrustedSigned            TrustCategory = "TRUSTED_SIGNED"
	TrustUnsignedOffline          TrustCategory = "UNSIGNED_OFFLINE"
	TrustUntrustedKey             TrustCategory = "UNTRUSTED_KEY"
	TrustIntegrityOrSigInvalid    TrustCategory = "INTEGRITY_OR_SIG_INVALID"
	TrustPlatformOrDepIncompat    TrustCategory = "PLATFORM_OR_DEP_INCOMPATIBLE"
	TrustUnauthorizedCapability   TrustCategory = "UNAUTHORIZED_CAPABILITY"
)

const (
	CapDNSProvider          = "cap.dns.provider"
	CapOutboundPolicy       = "cap.outbound.policy"
	CapHealthReport         = "cap.health.report"
	CapMetricsResource      = "cap.metrics.resource"
	CapLogsAlerts           = "cap.logs.alerts"
	CapSchedulerCron        = "cap.scheduler.cron"
	CapProxyLevel2Handoff   = "cap.proxy.level2_handoff" // Exclusive to verified NexProxy
	OfficialPublisherID     = "nexvia-official"
)

type PublisherKey struct {
	KeyID       string `json:"key_id"`
	PublisherID string `json:"publisher_id"`
	Name        string `json:"name"`
	Scheme      string `json:"scheme"` // minisign | apt_release
	PublicKey   string `json:"public_key"`
	Official    bool   `json:"official"`
	Revoked     bool   `json:"revoked"`
	AddedAtUTC  string `json:"added_at_utc"`
	RevokedAt   string `json:"revoked_at_utc,omitempty"`
}

type AppIdentityBinding struct {
	AppID            string `json:"app_id"`
	PublisherID      string `json:"publisher_id"`
	PublicKeyID      string `json:"public_key_id,omitempty"`
	TrustedOfficial  bool   `json:"trusted_official"`
	InstalledVersion string `json:"installed_version"`
	VersionScheme    string `json:"version_scheme"`
}

type TrustStoreData struct {
	Keys     map[string]PublisherKey       `json:"keys"`
	Bindings map[string]AppIdentityBinding `json:"bindings"`
}

// TrustStore persists trusted publisher public keys and app_id -> publisher bindings.
type TrustStore struct {
	mu       sync.Mutex
	filePath string
}

func NewTrustStore(stateDir string) *TrustStore {
	return &TrustStore{filePath: filepath.Join(stateDir, "app_publishers.json")}
}

func (ts *TrustStore) loadLocked() TrustStoreData {
	b, err := os.ReadFile(ts.filePath)
	if err != nil {
		return TrustStoreData{
			Keys:     map[string]PublisherKey{},
			Bindings: map[string]AppIdentityBinding{},
		}
	}
	var d TrustStoreData
	if err := json.Unmarshal(b, &d); err != nil {
		return TrustStoreData{
			Keys:     map[string]PublisherKey{},
			Bindings: map[string]AppIdentityBinding{},
		}
	}
	if d.Keys == nil {
		d.Keys = map[string]PublisherKey{}
	}
	if d.Bindings == nil {
		d.Bindings = map[string]AppIdentityBinding{}
	}
	return d
}

func (ts *TrustStore) saveLocked(d TrustStoreData) error {
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(ts.filePath, raw, 0o600)
}

func (ts *TrustStore) ImportKey(k PublisherKey) error {
	if strings.TrimSpace(k.KeyID) == "" || strings.TrimSpace(k.PublisherID) == "" || strings.TrimSpace(k.PublicKey) == "" {
		return verr("ERR_KEY_INVALID", "publisher_key", "key_id, publisher_id, and public_key are required")
	}
	if k.Scheme == "" {
		k.Scheme = "minisign"
	}
	if k.AddedAtUTC == "" {
		k.AddedAtUTC = time.Now().UTC().Format(time.RFC3339)
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	d := ts.loadLocked()
	d.Keys[k.KeyID] = k
	return ts.saveLocked(d)
}

func (ts *TrustStore) RevokeKey(keyID string) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	d := ts.loadLocked()
	k, ok := d.Keys[keyID]
	if !ok {
		return verr("ERR_KEY_NOT_FOUND", "key_id", "publisher key not found: "+keyID)
	}
	k.Revoked = true
	k.RevokedAt = time.Now().UTC().Format(time.RFC3339)
	d.Keys[keyID] = k
	return ts.saveLocked(d)
}

func (ts *TrustStore) ListKeys() []PublisherKey {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	d := ts.loadLocked()
	out := make([]PublisherKey, 0, len(d.Keys))
	for _, k := range d.Keys {
		out = append(out, k)
	}
	return out
}

// GetKey returns a trusted publisher key by key_id if present in the TrustStore.
func (ts *TrustStore) GetKey(keyID string) (PublisherKey, bool) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	d := ts.loadLocked()
	k, ok := d.Keys[keyID]
	return k, ok
}

func (ts *TrustStore) RecordBinding(b AppIdentityBinding) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	d := ts.loadLocked()
	d.Bindings[b.AppID] = b
	return ts.saveLocked(d)
}

// TrustEvalInput encapsulates runtime cryptographic & policy verification inputs.
type TrustEvalInput struct {
	IntegrityValid           bool     `json:"integrity_valid"`             // True when all SHA256 artifact digests match
	SignatureCryptValid      bool     `json:"signature_crypt_valid"`       // True when cryptographic signature verified against KeyID
	CurrentNexViaVersion     string   `json:"current_nexvia_version"`      // e.g. "0.12.0-prf5"
	CurrentArch              string   `json:"current_arch"`                // "amd64"
	MissingDeps              []string `json:"missing_deps,omitempty"`
	AdminRiskConfirmed       bool     `json:"admin_risk_confirmed"`        // Explicit authorized admin risk confirmation for unsigned/untrusted offline
	AllowAuthorizedRollback  bool     `json:"allow_authorized_rollback"`   // Explicit authorized admin rollback approval
	AllowDevTestNexProxyAuth bool     `json:"allow_dev_test_nexproxy_auth"` // Separate controlled dev/test switch for unsigned NexProxy test packages
}

// TrustDecision is the structured admission verdict for an app install/upgrade.
type TrustDecision struct {
	Allowed                  bool          `json:"allowed"`
	Category                 TrustCategory `json:"category"`
	RequiresRiskConfirmation bool          `json:"requires_risk_confirmation"`
	DevTestNexProxyMode      bool          `json:"dev_test_nexproxy_mode,omitempty"`
	Reason                   string        `json:"reason"`
	AuditSummary             string        `json:"audit_summary"`
}

// EvaluateTrust classifies an app package under the six-category APP-01-R trust model,
// enforcing anti-spoofing, anti-downgrade, offline unsigned autonomy, and NexProxy identity gating.
func (ts *TrustStore) EvaluateTrust(m *AppManifest, in TrustEvalInput) TrustDecision {
	if err := ValidateManifest(m); err != nil {
		return TrustDecision{
			Allowed:  false,
			Category: TrustIntegrityOrSigInvalid,
			Reason:   err.Error(),
		}
	}
	if !in.IntegrityValid {
		return TrustDecision{
			Allowed:  false,
			Category: TrustIntegrityOrSigInvalid,
			Reason:   "ERR_DIGEST_MISMATCH: artifact SHA256 integrity check failed (cannot be bypassed by risk confirmation)",
		}
	}
	curVer := in.CurrentNexViaVersion
	if curVer == "" {
		curVer = "0.12.0"
	}
	curArch := in.CurrentArch
	if curArch == "" {
		curArch = CurrentPlatformArch
	}
	if err := CheckNexViaCompat(m.NexViaCompat, curVer, curArch); err != nil {
		return TrustDecision{
			Allowed:  false,
			Category: TrustPlatformOrDepIncompat,
			Reason:   err.Error(),
		}
	}
	if len(in.MissingDeps) > 0 {
		return TrustDecision{
			Allowed:  false,
			Category: TrustPlatformOrDepIncompat,
			Reason:   fmt.Sprintf("ERR_DEPENDENCY_MISSING: missing required dependencies: %s", strings.Join(in.MissingDeps, ", ")),
		}
	}

	ts.mu.Lock()
	d := ts.loadLocked()
	ts.mu.Unlock()

	// Determine signature & publisher trust state
	var cat TrustCategory
	var keyOfficial bool
	sig := m.Artifacts.Signature
	switch sig.Scheme {
	case "none":
		if m.Artifacts.SourceType == "official_online" {
			return TrustDecision{
				Allowed:  false,
				Category: TrustIntegrityOrSigInvalid,
				Reason:   "ERR_OFFICIAL_SIGNATURE_REQUIRED: official online repository artifacts must carry a valid trusted signature",
			}
		}
		cat = TrustUnsignedOffline
	case "minisign", "apt_release":
		if !in.SignatureCryptValid {
			return TrustDecision{
				Allowed:  false,
				Category: TrustIntegrityOrSigInvalid,
				Reason:   "ERR_SIGNATURE_INVALID: cryptographic signature verification failed (hard rejected)",
			}
		}
		k, ok := d.Keys[sig.KeyID]
		if !ok || k.Revoked || k.PublisherID != m.Publisher.ID {
			if m.Artifacts.SourceType == "official_online" {
				return TrustDecision{
					Allowed:  false,
					Category: TrustUntrustedKey,
					Reason:   fmt.Sprintf("ERR_UNTRUSTED_OFFICIAL_KEY: key %q is unknown or revoked for official repo", sig.KeyID),
				}
			}
			cat = TrustUntrustedKey
		} else {
			cat = TrustTrustedSigned
			keyOfficial = k.Official
		}
	}

	// Anti-spoofing & anti-downgrade against existing app_id binding
	if existing, ok := d.Bindings[m.AppID]; ok {
		if existing.TrustedOfficial && !(cat == TrustTrustedSigned && keyOfficial) {
			return TrustDecision{
				Allowed:  false,
				Category: TrustUnauthorizedCapability,
				Reason:   fmt.Sprintf("ERR_APP_ID_SPOOFING: cannot overwrite trusted app %q with unsigned or untrusted publisher %q", m.AppID, m.Publisher.ID),
			}
		}
		if existing.PublisherID != "" && existing.PublisherID != m.Publisher.ID && existing.TrustedOfficial {
			return TrustDecision{
				Allowed:  false,
				Category: TrustUnauthorizedCapability,
				Reason:   fmt.Sprintf("ERR_APP_ID_SPOOFING: app_id %q is bound to publisher %q", m.AppID, existing.PublisherID),
			}
		}
		if existing.VersionScheme == m.VersionScheme {
			if cmp, err := CompareVersions(m.VersionScheme, m.Version, existing.InstalledVersion); err == nil && cmp < 0 && !in.AllowAuthorizedRollback {
				return TrustDecision{
					Allowed:  false,
					Category: TrustIntegrityOrSigInvalid,
					Reason:   fmt.Sprintf("ERR_VERSION_DOWNGRADE: %s < installed %s (requires explicit authorized rollback)", m.Version, existing.InstalledVersion),
				}
			}
		}
	}

	// Independent capability policy check (NEVER auto-granted via source risk confirmation)
	devTestMode := false
	for _, capID := range m.Capabilities {
		if capID == CapProxyLevel2Handoff {
			if m.AppID != "nexproxy" {
				return TrustDecision{
					Allowed:  false,
					Category: TrustUnauthorizedCapability,
					Reason:   fmt.Sprintf("ERR_CAPABILITY_DENIED: %s is exclusive to verified NexProxy (rejected for %q)", CapProxyLevel2Handoff, m.AppID),
				}
			}
			if cat == TrustTrustedSigned && keyOfficial && m.Publisher.ID == OfficialPublisherID {
				// Verified official NexProxy release
				continue
			}
			if in.AllowDevTestNexProxyAuth && (cat == TrustUnsignedOffline || cat == TrustUntrustedKey) {
				// Independent controlled dev/test authorization (never impersonates official release)
				devTestMode = true
				continue
			}
			return TrustDecision{
				Allowed:  false,
				Category: TrustUnauthorizedCapability,
				Reason:   "ERR_CAPABILITY_DENIED: cap.proxy.level2_handoff requires verified official NexProxy identity or explicit controlled dev/test authorization (cannot be granted by ordinary source risk confirmation)",
			}
		}
		if !isKnownStandardCapability(capID) {
			return TrustDecision{
				Allowed:  false,
				Category: TrustUnauthorizedCapability,
				Reason:   fmt.Sprintf("ERR_CAPABILITY_UNKNOWN: unknown capability %q", capID),
			}
		}
	}

	// Final admission verdict for unsigned/untrusted offline packages
	if cat == TrustUnsignedOffline || cat == TrustUntrustedKey {
		if !in.AdminRiskConfirmed {
			return TrustDecision{
				Allowed:                  false,
				Category:                 cat,
				RequiresRiskConfirmation: true,
				DevTestNexProxyMode:      devTestMode,
				Reason:                   fmt.Sprintf("package %s (%s) is %s; requires explicit authorized admin risk confirmation", m.AppID, m.Version, cat),
				AuditSummary:             fmt.Sprintf("pending_risk_confirm app=%s ver=%s src=%s cat=%s", m.AppID, m.Version, m.Artifacts.SourceType, cat),
			}
		}
		return TrustDecision{
			Allowed:                  true,
			Category:                 cat,
			RequiresRiskConfirmation: false,
			DevTestNexProxyMode:      devTestMode,
			Reason:                   fmt.Sprintf("allowed via explicit admin risk confirmation (%s; not labeled as official trusted signature)", cat),
			AuditSummary:             fmt.Sprintf("risk_confirmed_install app=%s ver=%s src=%s cat=%s dev_test=%t", m.AppID, m.Version, m.Artifacts.SourceType, cat, devTestMode),
		}
	}

	return TrustDecision{
		Allowed:      true,
		Category:     TrustTrustedSigned,
		Reason:       "trusted publisher signature and SHA256 integrity verified",
		AuditSummary: fmt.Sprintf("trusted_install app=%s ver=%s key=%s", m.AppID, m.Version, sig.KeyID),
	}
}

func isKnownStandardCapability(capID string) bool {
	switch capID {
	case CapDNSProvider, CapOutboundPolicy, CapHealthReport, CapMetricsResource, CapLogsAlerts, CapSchedulerCron:
		return true
	default:
		return false
	}
}

package appplatform

import (
	"fmt"
	"strings"
)

// ServiceMenuEntry is the dynamic navigation & access descriptor consumed by the NexVia Web console.
// Fixed slot "proxy" is always present for NexProxy; "extensions" contains ONLY installed apps
// declaring menu_slot="extensions" (uninstalled ordinary apps never occupy the menu).
type ServiceMenuEntry struct {
	AppID                             string            `json:"app_id"`
	DisplayName                       string            `json:"display_name"`
	Icon                              string            `json:"icon"`
	Summary                           string            `json:"summary"`
	Version                           string            `json:"version"`
	MenuSlot                          string            `json:"menu_slot"` // proxy | extensions
	Mode                              string            `json:"mode"`      // standard_schema | independent_webui | background_service
	Installed                         bool              `json:"installed"`
	InstallState                      InstallState      `json:"install_state"`
	RunState                          RunState          `json:"run_state"`
	HealthState                       HealthState       `json:"health_state"`
	TrustCategory                     TrustCategory     `json:"trust_category,omitempty"`
	ManagementURL                     map[string]any    `json:"management_url,omitempty"`
	ServiceEndpoints                  []ServiceEndpoint `json:"service_endpoints,omitempty"`
	ConfigSchema                      []map[string]any  `json:"config_schema,omitempty"`
	IndependentOriginRequired         bool              `json:"independent_origin_required"`
	IndependentPortNotCookieIsolation bool              `json:"independent_port_not_cookie_isolation"`
	WANExposed                        bool              `json:"wan_exposed"`
}

// DNSEndpointEntry represents a healthy optional DNS provider registered via cap.dns.provider.
type DNSEndpointEntry struct {
	AppID       string      `json:"app_id"`
	DisplayName string      `json:"display_name"`
	Address     string      `json:"address"`
	Protocol    string      `json:"protocol"`
	Healthy     bool        `json:"healthy"`
	HealthState HealthState `json:"health_state"`
}

// DNSEndpointDirectory exposes optional DNS providers to system DNS (DNS-01..07) with explicit
// base-DNS fallback when an optional DNS app stops, fails, or is uninstalled.
type DNSEndpointDirectory struct {
	BaseDNSEndpoint string             `json:"base_dns_endpoint"`
	Providers       []DNSEndpointEntry `json:"providers"`
	FallbackPolicy  string             `json:"fallback_policy"`
}

// ServiceEntriesSnapshot is returned by GET /api/v1/apps/entries.
type ServiceEntriesSnapshot struct {
	ProxyEntry   ServiceMenuEntry     `json:"proxy_entry"`
	Extensions   []ServiceMenuEntry   `json:"extensions"`
	DNSDirectory DNSEndpointDirectory `json:"dns_directory"`
}

// ValidateIndependentWebEntry enforces D2 / R01: independent Web apps must NOT mount under
// core admin console same-origin paths and must NOT expose WAN by default.
func ValidateIndependentWebEntry(m *AppManifest) error {
	if m == nil {
		return verr("ERR_MANIFEST_INVALID", "manifest", "manifest is nil")
	}
	if m.Network.DefaultWANExpose {
		return verr("ERR_WAN_EXPOSE_FORBIDDEN", "network.default_wan_expose", "WAN exposure forbidden by default")
	}
	if m.UIEntry.Mode != "independent_webui" {
		return nil
	}
	if m.UIEntry.ManagementURL != nil {
		if rawPath, ok := m.UIEntry.ManagementURL["path"].(string); ok {
			p := strings.TrimSpace(rawPath)
			if strings.HasPrefix(p, "/api/v1") || p == "/" {
				return verr("ERR_ORIGIN_ISOLATION_VIOLATION", "ui_entry.management_url", "independent_webui must not mount on core admin same-origin root or /api/v1")
			}
		}
		if mode, ok := m.UIEntry.ManagementURL["origin_mode"].(string); ok {
			if mode == "core_same_origin" && m.AppID != "nexproxy" {
				return verr("ERR_ORIGIN_ISOLATION_VIOLATION", "ui_entry.management_url.origin_mode", "untrusted third-party independent_webui must use independent browser origin (port, domain, or isolated proxy)")
			}
		}
	}
	return nil
}

// BuildServiceEntries projects AppRecords into the "应用服务" menu model (fixed proxy + dynamic extensions)
// and the controlled cap.dns.provider endpoint directory.
func BuildServiceEntries(records []AppRecord, baseDNSEndpoint string) ServiceEntriesSnapshot {
	if baseDNSEndpoint == "" {
		baseDNSEndpoint = "127.0.0.1:5335"
	}
	snap := ServiceEntriesSnapshot{
		ProxyEntry: ServiceMenuEntry{
			AppID:       "nexproxy",
			DisplayName: "NexProxy",
			Icon:        "proxy",
			Summary:     "独立代理应用（基于 sing-box 的二级分流与策略管理）",
			MenuSlot:    "proxy",
			Mode:        "independent_webui",
			Installed:   false,
			InstallState: InstallNotInstalled,
			RunState:    RunStopped,
			HealthState: HealthUnknown,
			WANExposed:  false,
		},
		Extensions: []ServiceMenuEntry{},
		DNSDirectory: DNSEndpointDirectory{
			BaseDNSEndpoint: baseDNSEndpoint,
			Providers:       []DNSEndpointEntry{},
			FallbackPolicy:  "应用停用、故障或卸载时自动解除引用并回退底座基础 DNS（不造成基础断网）",
		},
	}

	for _, rec := range records {
		m := rec.Manifest
		installed := rec.InstallState == InstallInstalled
		var schema []map[string]any
		if m.Config != nil {
			schema = m.Config.Schema
		}
		entry := ServiceMenuEntry{
			AppID:                             m.AppID,
			DisplayName:                       m.DisplayName,
			Icon:                              m.Icon,
			Summary:                           m.Summary,
			Version:                           m.Version,
			MenuSlot:                          m.UIEntry.MenuSlot,
			Mode:                              m.UIEntry.Mode,
			Installed:                         installed,
			InstallState:                      rec.InstallState,
			RunState:                          rec.RunState,
			HealthState:                       rec.HealthState,
			TrustCategory:                     rec.TrustCategory,
			ManagementURL:                     m.UIEntry.ManagementURL,
			ServiceEndpoints:                  m.UIEntry.ServiceEndpoints,
			ConfigSchema:                      schema,
			IndependentOriginRequired:         m.UIEntry.Mode == "independent_webui",
			IndependentPortNotCookieIsolation: m.UIEntry.Mode == "independent_webui",
			WANExposed:                        m.Network.DefaultWANExpose,
		}

		// Fixed Proxy entry (NexProxy)
		if m.AppID == "nexproxy" || m.UIEntry.MenuSlot == "proxy" {
			if m.AppID == "nexproxy" {
				snap.ProxyEntry = entry
			}
		} else if installed && m.UIEntry.MenuSlot == "extensions" {
			// Dynamic extensions slot: ONLY installed apps declaring menu_slot=extensions
			snap.Extensions = append(snap.Extensions, entry)
		}

		// Controlled cap.dns.provider endpoint directory
		if installed && hasCapability(m.Capabilities, CapDNSProvider) {
			for _, ep := range m.UIEntry.ServiceEndpoints {
				if strings.EqualFold(ep.Type, "dns") && strings.TrimSpace(ep.Address) != "" {
					snap.DNSDirectory.Providers = append(snap.DNSDirectory.Providers, DNSEndpointEntry{
						AppID:       m.AppID,
						DisplayName: m.DisplayName,
						Address:     ep.Address,
						Protocol:    ep.Protocol,
						Healthy:     rec.RunState == RunRunning && rec.HealthState == HealthHealthy,
						HealthState: rec.HealthState,
					})
				}
			}
		}
	}
	return snap
}

func hasCapability(caps []string, target string) bool {
	for _, c := range caps {
		if c == target {
			return true
		}
	}
	return false
}

// InstallAppRecord registers an admitted manifest as INSTALLED (enabling dynamic menu & capability registration).
func (pm *PlatformManager) InstallAppRecord(m AppManifest, trust TrustDecision) (*AppRecord, error) {
	if !trust.Allowed {
		return nil, verr("ERR_TRUST_NOT_ALLOWED", "trust", fmt.Sprintf("cannot install %s: %s", m.AppID, trust.Reason))
	}
	if err := ValidateIndependentWebEntry(&m); err != nil {
		return nil, err
	}
	if err := ValidateManifest(&m); err != nil {
		return nil, err
	}
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	rec := &AppRecord{
		Manifest:         m,
		InstallState:     InstallInstalled,
		EnableState:      EnableDisabled,
		RunState:         RunStopped,
		HealthState:      HealthUnknown,
		TrustCategory:    trust.Category,
		InstalledVersion: m.Version,
	}
	recs[m.AppID] = rec
	if err := pm.saveRegistryLocked(recs); err != nil {
		return nil, err
	}
	cp := *rec
	return &cp, nil
}

// UninstallAppRecord transitions an app to NOT_INSTALLED, immediately revoking its dynamic menu entry
// and registered DNS/capability endpoints while preserving data by default (R07).
func (pm *PlatformManager) UninstallAppRecord(appID string) (map[string]any, error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	recs := pm.loadRegistryLocked()
	rec, ok := recs[appID]
	if !ok {
		return nil, verr("ERR_APP_NOT_FOUND", "app_id", "unknown app: "+appID)
	}
	// If it's a dynamic non-builtin app, remove from registry; if built-in, reset to NOT_INSTALLED
	isBuiltin := false
	for _, b := range BuiltinCatalogManifests() {
		if b.AppID == appID {
			isBuiltin = true
			break
		}
	}
	if isBuiltin {
		rec.InstallState = InstallNotInstalled
		rec.EnableState = EnableDisabled
		rec.RunState = RunStopped
		rec.HealthState = HealthUnknown
		rec.InstalledVersion = ""
		recs[appID] = rec
	} else {
		delete(recs, appID)
	}
	if err := pm.saveRegistryLocked(recs); err != nil {
		return nil, err
	}
	return map[string]any{
		"app_id":         appID,
		"uninstalled":    true,
		"entry_revoked":  true,
		"data_preserved": true,
	}, nil
}

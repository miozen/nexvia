// Package runtime implements Omnia's Debian Go runtime business modules (OM-3):
// multi-profile management with x_rule preservation & internal DNS engine,
// rule-set snapshot manager with last-good preservation, fault diagnostics
// distinguishing base access vs node failure (D56/D79), and redacted notifications.
package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

type ProfileRecord struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	UpdatedUTC string          `json:"updated_utc"`
	RawConfig  json.RawMessage `json:"raw_config"`
	XRuleCount int             `json:"x_rule_count"`
}

type ProfileCatalog struct {
	ActiveID string                   `json:"active_id"`
	Profiles map[string]ProfileRecord `json:"profiles"`
}

type ProfileManager struct {
	mu      sync.Mutex
	DataDir string
}

func (m *ProfileManager) path() string { return filepath.Join(m.DataDir, "profiles.json") }

func (m *ProfileManager) loadLocked() (ProfileCatalog, error) {
	b, err := os.ReadFile(m.path())
	if os.IsNotExist(err) {
		return ProfileCatalog{Profiles: map[string]ProfileRecord{}}, nil
	}
	if err != nil {
		return ProfileCatalog{}, err
	}
	var cat ProfileCatalog
	if err := json.Unmarshal(b, &cat); err != nil {
		return ProfileCatalog{}, err
	}
	if cat.Profiles == nil {
		cat.Profiles = map[string]ProfileRecord{}
	}
	return cat, nil
}

func (m *ProfileManager) saveLocked(cat ProfileCatalog) error {
	b, err := json.MarshalIndent(cat, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(m.path(), b, 0o600)
}

// RenderWithInternalDNS injects Omnia's isolated internal DNS config (PRO-06)
// referencing Nexvia base_dns while stripping x_rule metadata for sing-box 1.15.
func RenderWithInternalDNS(raw []byte, baseDNSAddr string) ([]byte, int, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, 0, fmt.Errorf("invalid profile JSON: %w", err)
	}
	if baseDNSAddr == "" {
		baseDNSAddr = "127.0.0.1"
	}
	// Strip x_rule metadata while counting preserved custom rules.
	xCount := 0
	route, _ := doc["route"].(map[string]any)
	if route == nil {
		route = map[string]any{}
	}
	if rules, ok := route["rules"].([]any); ok {
		for _, item := range rules {
			if rm, ok := item.(map[string]any); ok {
				if _, has := rm["x_rule"]; has {
					xCount++
					delete(rm, "x_rule")
				}
			}
		}
	}
	// Ensure sing-box 1.15 internal DNS + default_domain_resolver.
	if _, hasDNS := doc["dns"]; !hasDNS {
		doc["dns"] = map[string]any{
			"servers": []map[string]any{
				{"type": "local", "tag": "base_dns"},
			},
			"final": "base_dns",
		}
	}
	if _, hasResolver := route["default_domain_resolver"]; !hasResolver {
		route["default_domain_resolver"] = "base_dns"
	}
	doc["route"] = route
	if _, hasOut := doc["outbounds"]; !hasOut {
		doc["outbounds"] = []map[string]any{{"type": "direct", "tag": "direct"}}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	return out, xCount, err
}

func (m *ProfileManager) SaveProfile(id, name string, raw []byte) (ProfileRecord, error) {
	if id == "" || name == "" {
		return ProfileRecord{}, errors.New("profile id and name required")
	}
	_, xCount, err := RenderWithInternalDNS(raw, "")
	if err != nil {
		return ProfileRecord{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, err := m.loadLocked()
	if err != nil {
		return ProfileRecord{}, err
	}
	rec := ProfileRecord{
		ID:         id,
		Name:       name,
		UpdatedUTC: time.Now().UTC().Format(time.RFC3339),
		RawConfig:  append(json.RawMessage(nil), raw...),
		XRuleCount: xCount,
	}
	cat.Profiles[id] = rec
	if err := m.saveLocked(cat); err != nil {
		return ProfileRecord{}, err
	}
	return rec, nil
}

// ActivateProfile renders and validates the target profile via checkFn before switching ActiveID.
func (m *ProfileManager) ActivateProfile(id string, checkFn func(rendered []byte) error) (ProfileRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, err := m.loadLocked()
	if err != nil {
		return ProfileRecord{}, err
	}
	rec, ok := cat.Profiles[id]
	if !ok {
		return ProfileRecord{}, fmt.Errorf("profile %q not found", id)
	}
	rendered, _, err := RenderWithInternalDNS(rec.RawConfig, "")
	if err != nil {
		return ProfileRecord{}, err
	}
	if checkFn != nil {
		if err := checkFn(rendered); err != nil {
			// Previous ActiveID preserved untouched.
			return ProfileRecord{}, fmt.Errorf("profile pre-flight failed (previous active=%q preserved): %w", cat.ActiveID, err)
		}
	}
	cat.ActiveID = id
	if err := m.saveLocked(cat); err != nil {
		return ProfileRecord{}, err
	}
	return rec, nil
}

func (m *ProfileManager) ActiveID() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, err := m.loadLocked()
	if err != nil {
		return "", err
	}
	return cat.ActiveID, nil
}

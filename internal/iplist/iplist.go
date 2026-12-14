// Package iplist implements OBJ-08: dual-stack domestic IP CIDR library with
// strict validation, atomic versioned activation, 3-version retention (D24),
// corrupt-update preservation of active snapshot, and nftables set rendering.
package iplist

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

const MaxRetainedVersions = 3

type VersionMeta struct {
	VersionID  string `json:"version_id"`
	Source     string `json:"source"`
	Outbound   string `json:"outbound"` // direct_wan | strict_proxy | manual_import
	IPv4Count  int    `json:"ipv4_count"`
	IPv6Count  int    `json:"ipv6_count"`
	SHA256     string `json:"sha256"`
	CreatedUTC string `json:"created_utc"`
}

type Snapshot struct {
	Meta VersionMeta `json:"meta"`
	IPv4 []string    `json:"ipv4"`
	IPv6 []string    `json:"ipv6"`
}

type Catalog struct {
	ActiveID       string        `json:"active_id"`
	WeeklySchedule bool          `json:"weekly_schedule"`
	SourceURL      string        `json:"source_url,omitempty"`
	OutboundMode   string        `json:"outbound_mode"`
	Versions       []VersionMeta `json:"versions"`
}

// Manager manages /var/lib/nexvia/iplist/ atomically.
type Manager struct {
	mu  sync.Mutex
	Dir string
}

func (m *Manager) catalogPath() string { return filepath.Join(m.Dir, "catalog.json") }
func (m *Manager) snapPath(id string) string {
	return filepath.Join(m.Dir, "snapshots", id+".json")
}

func (m *Manager) Status() (Catalog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadCatalogLocked()
}

func (m *Manager) loadCatalogLocked() (Catalog, error) {
	b, err := os.ReadFile(m.catalogPath())
	if os.IsNotExist(err) {
		return Catalog{WeeklySchedule: true, OutboundMode: "direct_wan", Versions: []VersionMeta{}}, nil
	}
	if err != nil {
		return Catalog{}, err
	}
	var cat Catalog
	if err := json.Unmarshal(b, &cat); err != nil {
		return Catalog{}, err
	}
	if cat.Versions == nil {
		cat.Versions = []VersionMeta{}
	}
	return cat, nil
}

func (m *Manager) saveCatalogLocked(cat Catalog) error {
	b, err := json.MarshalIndent(cat, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(m.catalogPath(), b, 0o600)
}

// ParseAndValidateCIDRs parses newline-separated IPv4/IPv6 CIDRs, deduplicates
// them deterministically, and rejects any invalid line so corrupt feeds never
// overwrite the active snapshot.
func ParseAndValidateCIDRs(raw string) (v4 []string, v6 []string, err error) {
	seen4 := map[string]bool{}
	seen6 := map[string]bool{}
	for idx, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		pfx, parseErr := netip.ParsePrefix(s)
		if parseErr != nil {
			return nil, nil, fmt.Errorf("OBJ-08: invalid CIDR at line %d: %q", idx+1, s)
		}
		canon := pfx.Masked().String()
		if pfx.Addr().Is4() {
			if !seen4[canon] {
				seen4[canon] = true
				v4 = append(v4, canon)
			}
		} else {
			if !seen6[canon] {
				seen6[canon] = true
				v6 = append(v6, canon)
			}
		}
	}
	if len(v4) == 0 && len(v6) == 0 {
		return nil, nil, errors.New("OBJ-08: empty IP list rejected (active version preserved)")
	}
	sort.Strings(v4)
	sort.Strings(v6)
	return v4, v6, nil
}

// Import validates a raw CIDR payload, writes an immutable snapshot, activates it,
// and prunes older snapshots beyond MaxRetainedVersions (3).
func (m *Manager) Import(raw, source, outbound string) (VersionMeta, error) {
	v4, v6, err := ParseAndValidateCIDRs(raw)
	if err != nil {
		return VersionMeta{}, err
	}
	if source == "" {
		source = "manual_import"
	}
	if outbound == "" {
		outbound = "direct_wan"
	}

	now := time.Now().UTC()
	id := now.Format("20060102T150405.000000000Z")
	payloadBytes, _ := json.Marshal(struct {
		V4 []string `json:"v4"`
		V6 []string `json:"v6"`
	}{V4: v4, V6: v6})
	sum := sha256.Sum256(payloadBytes)

	meta := VersionMeta{
		VersionID:  id,
		Source:     source,
		Outbound:   outbound,
		IPv4Count:  len(v4),
		IPv6Count:  len(v6),
		SHA256:     hex.EncodeToString(sum[:]),
		CreatedUTC: now.Format(time.RFC3339),
	}
	snap := Snapshot{Meta: meta, IPv4: v4, IPv6: v6}
	snapBytes, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return VersionMeta{}, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if err := store.AtomicWriteFile(m.snapPath(id), snapBytes, 0o600); err != nil {
		return VersionMeta{}, err
	}
	cat, err := m.loadCatalogLocked()
	if err != nil {
		return VersionMeta{}, err
	}
	cat.Versions = append(cat.Versions, meta)
	cat.ActiveID = id
	for len(cat.Versions) > MaxRetainedVersions {
		old := cat.Versions[0]
		cat.Versions = cat.Versions[1:]
		_ = os.Remove(m.snapPath(old.VersionID))
	}
	if err := m.saveCatalogLocked(cat); err != nil {
		return VersionMeta{}, err
	}
	return meta, nil
}

// Rollback switches ActiveID to an existing retained snapshot version.
func (m *Manager) Rollback(targetVersionID string) (VersionMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, err := m.loadCatalogLocked()
	if err != nil {
		return VersionMeta{}, err
	}
	for _, v := range cat.Versions {
		if v.VersionID == targetVersionID {
			if _, err := os.Stat(m.snapPath(targetVersionID)); err != nil {
				return VersionMeta{}, fmt.Errorf("snapshot file missing for %s: %w", targetVersionID, err)
			}
			cat.ActiveID = targetVersionID
			if err := m.saveCatalogLocked(cat); err != nil {
				return VersionMeta{}, err
			}
			return v, nil
		}
	}
	return VersionMeta{}, fmt.Errorf("OBJ-08: version %q not found in retained history", targetVersionID)
}

// ActiveSnapshot loads the currently active domestic CIDR snapshot.
func (m *Manager) ActiveSnapshot() (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, err := m.loadCatalogLocked()
	if err != nil {
		return Snapshot{}, err
	}
	if cat.ActiveID == "" {
		return Snapshot{}, errors.New("OBJ-08: no active IP library version")
	}
	b, err := os.ReadFile(m.snapPath(cat.ActiveID))
	if err != nil {
		return Snapshot{}, err
	}
	var snap Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

// RenderNftablesSets generates a standalone nftables file defining cn_ip_v4 and cn_ip_v6
// interval sets inside table inet nexvia_cn_ip for atomic loading.
func RenderNftablesSets(snap Snapshot) string {
	var b strings.Builder
	b.WriteString("#!/usr/sbin/nft -f\n")
	b.WriteString("table inet nexvia_cn_ip\n")
	b.WriteString("flush table inet nexvia_cn_ip\n\n")
	b.WriteString("table inet nexvia_cn_ip {\n")
	b.WriteString("    set cn_ip_v4 {\n        type ipv4_addr\n        flags interval\n")
	if len(snap.IPv4) > 0 {
		b.WriteString("        elements = { " + strings.Join(snap.IPv4, ", ") + " }\n")
	}
	b.WriteString("    }\n\n")
	b.WriteString("    set cn_ip_v6 {\n        type ipv6_addr\n        flags interval\n")
	if len(snap.IPv6) > 0 {
		b.WriteString("        elements = { " + strings.Join(snap.IPv6, ", ") + " }\n")
	}
	b.WriteString("    }\n")
	b.WriteString("}\n")
	return b.String()
}

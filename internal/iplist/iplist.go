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
		if pfx.Bits() == 0 {
			return nil, nil, fmt.Errorf("OBJ-08: default route prefix %q is forbidden in domestic IP library", s)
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
	return m.ImportWithActivate(raw, source, outbound, nil)
}

// ImportWithActivate serializes candidate validation, kernel/nftables activation (activateFn),
// catalog switch, and history pruning under a single lock (V02).
// If activateFn fails, the candidate is discarded and ActiveID + retained snapshots remain untouched.
func (m *Manager) ImportWithActivate(raw, source, outbound string, activateFn func(Snapshot) error) (VersionMeta, error) {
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
	if activateFn != nil {
		if err := activateFn(snap); err != nil {
			_ = os.Remove(m.snapPath(id))
			return VersionMeta{}, fmt.Errorf("OBJ-08 activation failed (active version preserved): %w", err)
		}
	}
	cat, err := m.loadCatalogLocked()
	if err != nil {
		_ = os.Remove(m.snapPath(id))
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
	return m.RollbackWithActivate(targetVersionID, nil)
}

// RollbackWithActivate verifies snapshot integrity, executes activateFn BEFORE switching ActiveID,
// and preserves the current active version if activation fails (V02).
func (m *Manager) RollbackWithActivate(targetVersionID string, activateFn func(Snapshot) error) (VersionMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, err := m.loadCatalogLocked()
	if err != nil {
		return VersionMeta{}, err
	}
	for _, v := range cat.Versions {
		if v.VersionID == targetVersionID {
			raw, err := os.ReadFile(m.snapPath(targetVersionID))
			if err != nil {
				return VersionMeta{}, fmt.Errorf("snapshot file missing for %s: %w", targetVersionID, err)
			}
			var snap Snapshot
			if err := json.Unmarshal(raw, &snap); err != nil {
				return VersionMeta{}, fmt.Errorf("corrupt snapshot %s: %w", targetVersionID, err)
			}
			if err := verifySnapshotSHA(snap); err != nil {
				return VersionMeta{}, err
			}
			if activateFn != nil {
				if err := activateFn(snap); err != nil {
					return VersionMeta{}, fmt.Errorf("OBJ-08 rollback activation failed (current version preserved): %w", err)
				}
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

func verifySnapshotSHA(snap Snapshot) error {
	payloadBytes, _ := json.Marshal(struct {
		V4 []string `json:"v4"`
		V6 []string `json:"v6"`
	}{V4: snap.IPv4, V6: snap.IPv6})
	sum := sha256.Sum256(payloadBytes)
	got := hex.EncodeToString(sum[:])
	if snap.Meta.SHA256 != "" && got != snap.Meta.SHA256 {
		return fmt.Errorf("OBJ-08: snapshot %s sha256 mismatch (got %s, want %s)", snap.Meta.VersionID, got, snap.Meta.SHA256)
	}
	return nil
}

// ActiveSnapshot loads and SHA256-verifies the currently active domestic CIDR snapshot.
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
	if err := verifySnapshotSHA(snap); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

// IPListSetName returns the deterministic nftables set name for an OBJ-08 library ID and family ("v4" or "v6").
func IPListSetName(libID, family string) string {
	var b strings.Builder
	b.WriteString("iplist_")
	for _, r := range libID {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	b.WriteByte('_')
	b.WriteString(family)
	return b.String()
}

// RenderNftablesSets generates an atomic nftables update targeting the SAME table
// (`table inet nexvia_base`) consumed by Level-1 classification chains (L02).
func RenderNftablesSets(snap Snapshot) string {
	return RenderNftablesSetsWithExtras(snap, nil)
}

// RenderNftablesSetsWithExtras renders cn_ip_v4/v6 plus any OBJ-08 library sets referenced by POL-03/POL-04.
func RenderNftablesSetsWithExtras(snap Snapshot, extras map[string]LibrarySnapshot) string {
	var b strings.Builder
	b.WriteString("#!/usr/sbin/nft -f\n")
	b.WriteString("table inet nexvia_base {\n")
	b.WriteString("    set cn_ip_v4 {\n        type ipv4_addr\n        flags interval\n    }\n")
	b.WriteString("    set cn_ip_v6 {\n        type ipv6_addr\n        flags interval\n    }\n")
	ids := make([]string, 0, len(extras))
	for id := range extras {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "    set %s {\n        type ipv4_addr\n        flags interval\n    }\n", IPListSetName(id, "v4"))
		fmt.Fprintf(&b, "    set %s {\n        type ipv6_addr\n        flags interval\n    }\n", IPListSetName(id, "v6"))
	}
	b.WriteString("}\n")
	b.WriteString("flush set inet nexvia_base cn_ip_v4\n")
	if len(snap.IPv4) > 0 {
		b.WriteString("add element inet nexvia_base cn_ip_v4 { " + strings.Join(snap.IPv4, ", ") + " }\n")
	}
	b.WriteString("flush set inet nexvia_base cn_ip_v6\n")
	if len(snap.IPv6) > 0 {
		b.WriteString("add element inet nexvia_base cn_ip_v6 { " + strings.Join(snap.IPv6, ", ") + " }\n")
	}
	for _, id := range ids {
		ls := extras[id]
		s4 := IPListSetName(id, "v4")
		s6 := IPListSetName(id, "v6")
		fmt.Fprintf(&b, "flush set inet nexvia_base %s\n", s4)
		if len(ls.IPv4) > 0 {
			fmt.Fprintf(&b, "add element inet nexvia_base %s { %s }\n", s4, strings.Join(ls.IPv4, ", "))
		}
		fmt.Fprintf(&b, "flush set inet nexvia_base %s\n", s6)
		if len(ls.IPv6) > 0 {
			fmt.Fprintf(&b, "add element inet nexvia_base %s { %s }\n", s6, strings.Join(ls.IPv6, ", "))
		}
	}
	return b.String()
}

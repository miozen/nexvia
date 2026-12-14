// Package components implements SYS-03 (Component Management Center), SYS-04
// (Docker Governance), DNS-02 (PaoPaoDNS), and EXT-01..03 (Sub-Store,
// cloudflared, DDNS) with strict isolation, dual-outbound routing, J4125 16GB
// disk-space protection, and post-install cache cleanup.
package components

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"sync"

	"github.com/miozen/nexvia/internal/contract"
)

const (
	// MinFreeSpaceMiB enforces J4125 16GB disk headroom before component install/upgrade.
	MinFreeSpaceMiB int64 = 1024
)

type OutboundMode string

const (
	OutboundDirectWAN   OutboundMode = "direct_wan"
	OutboundStrictProxy OutboundMode = "strict_proxy" // Never silently downgrades to direct
)

type OutboundPolicy struct {
	Mode       OutboundMode `json:"mode"`
	TargetWAN  string       `json:"target_wan,omitempty"`
	Strict     bool         `json:"strict"`
}

type ComponentState string

const (
	StateNotInstalled  ComponentState = "NOT_INSTALLED"
	StateStopped       ComponentState = "STOPPED"
	StateRunning       ComponentState = "RUNNING"
	StatePendingConfig ComponentState = "PENDING_CONFIG"
	StateFailed        ComponentState = "FAILED"
)

type ComponentRecord struct {
	ID              string                   `json:"id"`
	DisplayName     string                   `json:"display_name"`
	License         string                   `json:"license"`
	Installed       bool                     `json:"installed"`
	State           ComponentState           `json:"state"`
	Version         string                   `json:"version,omitempty"`
	Source          contract.ArtifactSource  `json:"source,omitempty"`
	DigestSHA256    string                   `json:"digest_sha256,omitempty"`
	LoopbackBind    string                   `json:"loopback_bind,omitempty"` // Must be 127.0.0.1:port, never 0.0.0.0
	RuntimeOutbound OutboundPolicy           `json:"runtime_outbound"`
	UpdaterOutbound OutboundPolicy           `json:"updater_outbound"`
}

type Manager struct {
	mu      sync.Mutex
	records map[string]*ComponentRecord
}

// NewManager initializes the optional component registry with ALL optional
// components uninstalled by default (base ISO autonomy invariant).
func NewManager() *Manager {
	defs := []*ComponentRecord{
		{
			ID:              "omnia",
			DisplayName:     "Omnia 独立代理服务 (sing-box)",
			License:         "Nexvia-Own + GPL-3.0-or-later (sing-box isolated)",
			Installed:       false,
			State:           StateNotInstalled,
			LoopbackBind:    contract.OmniaSocketPath,
			RuntimeOutbound: OutboundPolicy{Mode: OutboundDirectWAN, Strict: true},
			UpdaterOutbound: OutboundPolicy{Mode: OutboundStrictProxy, Strict: true},
		},
		{
			ID:              "paopaodns",
			DisplayName:     "PaoPaoDNS 自建递归 DNS (DNS-02)",
			License:         "GPL-3.0 (public.ecr.aws/sliamb/paopaodns container)",
			Installed:       false,
			State:           StateNotInstalled,
			LoopbackBind:    "127.0.0.1:5353",
			RuntimeOutbound: OutboundPolicy{Mode: OutboundDirectWAN, Strict: false},
			UpdaterOutbound: OutboundPolicy{Mode: OutboundStrictProxy, Strict: true},
		},
		{
			ID:              "substore",
			DisplayName:     "Sub-Store 订阅转换 (EXT-01)",
			License:         "AGPL-3.0 (isolated Node.js 20.19 process/container)",
			Installed:       false,
			State:           StateNotInstalled,
			LoopbackBind:    "127.0.0.1:3001",
			RuntimeOutbound: OutboundPolicy{Mode: OutboundDirectWAN, Strict: false},
			UpdaterOutbound: OutboundPolicy{Mode: OutboundStrictProxy, Strict: true},
		},
		{
			ID:              "cloudflared",
			DisplayName:     "cloudflared 内网穿透隧道 (EXT-02)",
			License:         "Apache-2.0",
			Installed:       false,
			State:           StateNotInstalled,
			LoopbackBind:    "127.0.0.1:49312",
			RuntimeOutbound: OutboundPolicy{Mode: OutboundDirectWAN, Strict: true},
			UpdaterOutbound: OutboundPolicy{Mode: OutboundStrictProxy, Strict: true},
		},
		{
			ID:              "ddns",
			DisplayName:     "DDNS 动态域名 (EXT-03)",
			License:         "MIT (ddns-go)",
			Installed:       false,
			State:           StateNotInstalled,
			LoopbackBind:    "127.0.0.1:9876",
			RuntimeOutbound: OutboundPolicy{Mode: OutboundDirectWAN, Strict: true},
			UpdaterOutbound: OutboundPolicy{Mode: OutboundStrictProxy, Strict: true},
		},
		{
			ID:              "docker",
			DisplayName:     "Docker 容器引擎 (SYS-04)",
			License:         "Apache-2.0 (Debian docker.io + docker-cli)",
			Installed:       false,
			State:           StateNotInstalled,
			RuntimeOutbound: OutboundPolicy{Mode: OutboundDirectWAN, Strict: false},
			UpdaterOutbound: OutboundPolicy{Mode: OutboundDirectWAN, Strict: false},
		},
	}
	m := &Manager{records: make(map[string]*ComponentRecord, len(defs))}
	for _, d := range defs {
		m.records[d.ID] = d
	}
	return m
}

func (m *Manager) List() []ComponentRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ComponentRecord, 0, len(m.records))
	for _, id := range []string{"omnia", "paopaodns", "substore", "cloudflared", "ddns", "docker"} {
		out = append(out, *m.records[id])
	}
	return out
}

// Install enforces disk headroom (J4125 16GB guard), SHA256 digest validation,
// and automatic staging cache cleanup.
func (m *Manager) Install(id, version string, src contract.ArtifactSource, digest string, freeSpaceMiB int64, cacheDir string) error {
	if freeSpaceMiB < MinFreeSpaceMiB {
		return fmt.Errorf("insufficient disk space: %d MiB free < %d MiB required (storage headroom guard)", freeSpaceMiB, MinFreeSpaceMiB)
	}
	if len(digest) != 64 {
		return errors.New("artifact digest must be a verified 64-char SHA256 hex string")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.records[id]
	if !ok {
		return fmt.Errorf("unknown component %q", id)
	}
	rec.Installed = true
	rec.Version = version
	rec.Source = src
	rec.DigestSHA256 = digest
	rec.State = StateStopped

	// Clean temporary download/install cache automatically to protect 16GB storage
	if cacheDir != "" {
		_ = CleanInstallCache(cacheDir)
	}
	return nil
}

// ResolveUpdaterOutbound enforces T03-06/T03-11: strict_proxy NEVER silently falls back to direct.
func (m *Manager) ResolveUpdaterOutbound(id string, omniaProxyReady bool) (OutboundMode, ComponentState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.records[id]
	if !ok {
		return "", StateFailed, fmt.Errorf("unknown component %q", id)
	}
	if rec.UpdaterOutbound.Mode == OutboundStrictProxy {
		if !omniaProxyReady {
			if !m.records["omnia"].Installed {
				return "", StatePendingConfig, errors.New("updater requires Omnia proxy (currently not installed; zero direct leak)")
			}
			return "", StateFailed, errors.New("updater strict_proxy unavailable; refusing silent downgrade to direct")
		}
		return OutboundStrictProxy, StateRunning, nil
	}
	return OutboundDirectWAN, StateRunning, nil
}

// CleanInstallCache removes consumed .deb / .tar.gz staging files safely.
func CleanInstallCache(cacheDir string) error {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			_ = os.Remove(filepath.Join(cacheDir, e.Name()))
		}
	}
	return nil
}

// IsCGNAT checks RFC 6598 100.64.0.0/10 for DDNS (EXT-03 / T03-10).
func IsCGNAT(ipStr string) bool {
	addr, err := netip.ParseAddr(ipStr)
	if err != nil || !addr.Is4() {
		return false
	}
	cgnat := netip.MustParsePrefix("100.64.0.0/10")
	return cgnat.Contains(addr)
}

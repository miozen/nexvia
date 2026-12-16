// Package contract defines the frozen public integration contract between the
// Nexvia base system and independent optional components (especially Omnia).
//
// Once M1 freezes ContractVersion, OM-1..OM-5 may be developed in parallel on
// independent branches/worktrees against these types without modifying base
// system internals.
package contract

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

const (
	// ContractVersion is the semantic version of the Nexvia <-> Omnia contract.
	ContractVersion = "1.0.0"

	// OmniaSocketPath is the legacy Unix Domain Socket (0660, SO_PEERCRED) exposed by nexvia-omnia.
	OmniaSocketPath = "/run/nexvia/omnia.sock"

	// OmniaDataDir is the legacy independent data/backup directory (D75).
	OmniaDataDir = "/var/lib/nexvia-omnia"

	// OmniaConfigDir is the legacy independent config directory.
	OmniaConfigDir = "/etc/nexvia-omnia"

	// D3 unified NexProxy formal identifiers (used by APP-01-R & Track B NexProxy).
	NexProxyAppID          = "nexproxy"
	NexProxyPackageName    = "nexproxy"
	NexProxySystemdUnit    = "nexproxy.service"
	NexProxySocketPath     = "/run/nexvia/nexproxy.sock"
	NexProxyDataDir        = "/var/lib/nexvia/apps/nexproxy"
	NexProxyConfigDir      = "/etc/nexvia/apps/nexproxy"
	LegacyOmniaAppID       = "omnia"
	LegacyOmniaPackageName = "nexvia-omnia"

	// DefaultProxyNetns is the Plan A isolated network namespace for sing-box.
	DefaultProxyNetns = "nexvia_proxy"

	// DefaultProxyFWMark marks Level-1 traffic handed off to Plan A px_in.
	DefaultProxyFWMark uint32 = 0x10

	// DefaultProxyRouteTable is the host policy routing table forwarding to px_in.
	DefaultProxyRouteTable = 100
)

// SingBoxChannel distinguishes recommended stable vs beta sing-box tracks.
type SingBoxChannel string

const (
	ChannelStable SingBoxChannel = "stable" // Recommended default
	ChannelBeta   SingBoxChannel = "beta"
)

// ArtifactSource distinguishes official online downloads vs ISO offline snapshots.
type ArtifactSource string

const (
	SourceOnlineOfficial ArtifactSource = "online_official"
	SourceISOSnapshot    ArtifactSource = "iso_snapshot"
)

// FaultState encodes D56/D79 fault semantics without conflating node outage with TUN outage.
type FaultState string

const (
	FaultNone                FaultState = "HEALTHY"
	FaultTUNHealthyNodesDead FaultState = "TUN_HEALTHY_NODES_DEAD" // Keep sending to TUN; NEVER auto-direct
	FaultTUNUnavailable      FaultState = "TUN_UNAVAILABLE"        // Restore Level-1 direct for affected family only
	FaultStoppedManually     FaultState = "STOPPED_MANUALLY"       // Never auto-start on boot
	FaultUnknown             FaultState = "UNKNOWN"
)

// TrafficHandoffSpec defines Level-1 -> Plan A ns_proxy handoff parameters.
type TrafficHandoffSpec struct {
	NetnsName     string `json:"netns_name"`
	InVethHost    string `json:"in_veth_host"`
	InVethPeer    string `json:"in_veth_peer"`
	OutVethHost   string `json:"out_veth_host"`
	OutVethPeer   string `json:"out_veth_peer"`
	FWMark        uint32 `json:"fwmark"`
	RouteTable    int    `json:"route_table"`
	PreserveSrcIP bool   `json:"preserve_src_ip"` // Must be true (no pre-SNAT on px_in)
}

// Validate checks Plan A anti-loop and source-IP preservation invariants.
func (s TrafficHandoffSpec) Validate() error {
	if strings.TrimSpace(s.NetnsName) == "" {
		return errors.New("netns_name is required")
	}
	if s.InVethHost == "" || s.OutVethHost == "" || s.InVethHost == s.OutVethHost {
		return errors.New("in_veth_host and out_veth_host must be distinct non-empty names")
	}
	if s.FWMark == 0 || s.RouteTable <= 0 {
		return errors.New("fwmark and route_table must be positive")
	}
	if !s.PreserveSrcIP {
		return errors.New("preserve_src_ip must be true to keep original LAN client IP in TUN")
	}
	return nil
}

// DualStackSpec defines IPv4/IPv6 addressing delegated to Plan A px_out (zero NAT66).
type DualStackSpec struct {
	EnableIPv4  bool   `json:"enable_ipv4"`
	EnableIPv6  bool   `json:"enable_ipv6"`
	ZeroNAT66   bool   `json:"zero_nat66"`
	IPv6Prefix  string `json:"ipv6_prefix,omitempty"`  // /64 sub-delegation (from /56 PD) or /128 host address (from single /64)
	IPv4Transit string `json:"ipv4_transit,omitempty"` // e.g. 10.20.98.2/30
}

// Validate enforces zero-NAT66 and valid CIDR syntax when IPv6 is enabled.
func (d DualStackSpec) Validate() error {
	if d.EnableIPv6 && !d.ZeroNAT66 {
		return errors.New("NAT66 is forbidden by architecture baseline; zero_nat66 must be true")
	}
	if d.IPv6Prefix != "" {
		p, err := netip.ParsePrefix(d.IPv6Prefix)
		if err != nil || !p.Addr().Is6() {
			return fmt.Errorf("invalid ipv6_prefix %q", d.IPv6Prefix)
		}
	}
	if d.IPv4Transit != "" {
		p, err := netip.ParsePrefix(d.IPv4Transit)
		if err != nil || !p.Addr().Is4() {
			return fmt.Errorf("invalid ipv4_transit %q", d.IPv4Transit)
		}
	}
	return nil
}

// MultiWANBindingSpec binds Omnia outer egress or updater traffic to a specific WAN table.
type MultiWANBindingSpec struct {
	WANName    string `json:"wan_name"`
	RouteTable int    `json:"route_table"`
	Strict     bool   `json:"strict"` // If true, outage blocks egress; never falls back to another WAN
}

// DNSServiceDirectory exposes read-only base DNS endpoints to optional components (zero loop).
type DNSServiceDirectory struct {
	BaseDNSEndpoint   string `json:"base_dns_endpoint"`             // e.g. 127.0.0.1:5335 (unbound)
	SystemDNSDist     string `json:"system_dnsdist,omitempty"`      // e.g. 127.0.0.1:5354
	OptionalPaoPaoDNS string `json:"optional_paopaodns,omitempty"`  // e.g. 127.0.0.1:5353 when installed
}

// ComponentLifecycleMeta tracks independent version lifecycles for Nexvia, Omnia, and sing-box.
type ComponentLifecycleMeta struct {
	NexviaVersion   string         `json:"nexvia_version"`
	ContractVersion string         `json:"contract_version"`
	OmniaVersion    string         `json:"omnia_version"`
	SingBoxVersion  string         `json:"singbox_version"`
	SingBoxChannel  SingBoxChannel `json:"singbox_channel"`
	SingBoxSource   ArtifactSource `json:"singbox_source"`
	SingBoxSHA256   string         `json:"singbox_sha256"`
	SnapshotDateUTC string         `json:"snapshot_date_utc,omitempty"`
}

// ValidateCompatibility verifies contract major version and channel/source metadata.
func (m ComponentLifecycleMeta) ValidateCompatibility() error {
	if m.ContractVersion != ContractVersion {
		return fmt.Errorf("contract version mismatch: got %q, expected %q", m.ContractVersion, ContractVersion)
	}
	if m.SingBoxChannel != ChannelStable && m.SingBoxChannel != ChannelBeta {
		return fmt.Errorf("invalid sing-box channel %q", m.SingBoxChannel)
	}
	if m.SingBoxSource != SourceOnlineOfficial && m.SingBoxSource != SourceISOSnapshot {
		return fmt.Errorf("invalid sing-box source %q", m.SingBoxSource)
	}
	if len(m.SingBoxSHA256) != 64 {
		return errors.New("singbox_sha256 must be a 64-char hex digest")
	}
	return nil
}

// HealthReport is returned by nexvia-omnia over /run/nexvia/omnia.sock.
type HealthReport struct {
	Installed           bool                   `json:"installed"`
	Running             bool                   `json:"running"`
	TUNIPv4Ready        bool                   `json:"tun_ipv4_ready"`
	TUNIPv6Ready        bool                   `json:"tun_ipv6_ready"`
	FaultState          FaultState             `json:"fault_state"`
	PreserveManualPause bool                   `json:"preserve_manual_pause"`
	Meta                ComponentLifecycleMeta `json:"meta"`
}

// ShouldFallbackLevel1ToDirect implements D56/D79 decision logic for a given address family.
// Returns true ONLY when the TUN/service itself is unavailable; returns false when TUN is
// healthy even if all upstream proxy nodes are dead.
func (h HealthReport) ShouldFallbackLevel1ToDirect(ipv6 bool) bool {
	if h.FaultState == FaultTUNHealthyNodesDead {
		return false
	}
	if !h.Installed || !h.Running || h.FaultState == FaultTUNUnavailable || h.FaultState == FaultStoppedManually {
		return true
	}
	if ipv6 {
		return !h.TUNIPv6Ready
	}
	return !h.TUNIPv4Ready
}

// OmniaServiceClient is the typed RPC boundary consumed by nexvia-api and nexvia-ctl.
type OmniaServiceClient interface {
	Health(ctx context.Context) (HealthReport, error)
	ValidateProfile(ctx context.Context, profileJSON []byte) error
	ApplyHandoff(ctx context.Context, handoff TrafficHandoffSpec, ds DualStackSpec, dns DNSServiceDirectory) error
	BackupData(ctx context.Context, destArchive string) error
}

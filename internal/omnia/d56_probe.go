package omnia

import (
	"fmt"
	"strings"

	"github.com/miozen/nexvia/internal/contract"
)

// ProxyProbeInput captures observed runtime facts for D56/D79 dual-layer fault classification.
type ProxyProbeInput struct {
	Installed      bool
	ProcessRunning bool
	TUNIPv4Ready   bool
	TUNIPv6Ready   bool
	NodesReachable bool // False when all upstream proxy nodes are dead
	ManualPaused   bool // True when operator explicitly stopped NexProxy
	Meta           contract.ComponentLifecycleMeta
}

// ClassifyProxyFault implements D56/D79 fault semantics strictly:
// - Manual pause -> FaultStoppedManually (PreserveManualPause=true, never auto-start on boot)
// - TUN/process healthy but all upstream nodes dead -> FaultTUNHealthyNodesDead
//   (ShouldFallbackLevel1ToDirect returns FALSE for both IPv4 & IPv6: NEVER auto-direct!)
// - Process down or both TUN families down -> FaultTUNUnavailable (fallback to direct)
// - Single family down -> FaultNone with per-family TUNIPv4Ready / TUNIPv6Ready isolation
func ClassifyProxyFault(in ProxyProbeInput) contract.HealthReport {
	hr := contract.HealthReport{
		Installed:           in.Installed,
		Running:             in.ProcessRunning,
		TUNIPv4Ready:        in.TUNIPv4Ready,
		TUNIPv6Ready:        in.TUNIPv6Ready,
		PreserveManualPause: in.ManualPaused,
		Meta:                in.Meta,
	}
	if !in.Installed {
		hr.Running = false
		hr.TUNIPv4Ready = false
		hr.TUNIPv6Ready = false
		hr.FaultState = contract.FaultTUNUnavailable
		return hr
	}
	if in.ManualPaused {
		hr.Running = false
		hr.TUNIPv4Ready = false
		hr.TUNIPv6Ready = false
		hr.FaultState = contract.FaultStoppedManually
		return hr
	}
	if !in.ProcessRunning || (!in.TUNIPv4Ready && !in.TUNIPv6Ready) {
		hr.FaultState = contract.FaultTUNUnavailable
		return hr
	}
	if !in.NodesReachable {
		// D56/D79 critical invariant: TUN is healthy, nodes are dead -> NEVER auto-direct!
		hr.FaultState = contract.FaultTUNHealthyNodesDead
		return hr
	}
	hr.FaultState = contract.FaultNone
	return hr
}

// SelectSingBoxArtifact validates independent sing-box version selection (stable recommended vs beta,
// online_official vs iso_snapshot) with 64-char SHA256 digest and contract compatibility check.
func SelectSingBoxArtifact(nexviaVer, nexproxyVer, singBoxVer string, channel contract.SingBoxChannel, source contract.ArtifactSource, sha256Hex, snapshotDateUTC string) (contract.ComponentLifecycleMeta, error) {
	if channel == "" {
		channel = contract.ChannelStable // Recommended default
	}
	meta := contract.ComponentLifecycleMeta{
		NexviaVersion:   strings.TrimSpace(nexviaVer),
		ContractVersion: contract.ContractVersion,
		OmniaVersion:    strings.TrimSpace(nexproxyVer),
		SingBoxVersion:  strings.TrimSpace(singBoxVer),
		SingBoxChannel:  channel,
		SingBoxSource:   source,
		SingBoxSHA256:   strings.ToLower(strings.TrimSpace(sha256Hex)),
		SnapshotDateUTC: strings.TrimSpace(snapshotDateUTC),
	}
	if meta.SingBoxVersion == "" {
		return contract.ComponentLifecycleMeta{}, fmt.Errorf("singbox_version is required")
	}
	if err := meta.ValidateCompatibility(); err != nil {
		return contract.ComponentLifecycleMeta{}, err
	}
	return meta, nil
}

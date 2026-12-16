package omnia

import (
	"testing"

	"github.com/miozen/nexvia/internal/contract"
)

func TestD56AndD79FaultClassificationInvariants(t *testing.T) {
	// 1. TUN healthy + ALL upstream proxy nodes dead -> NEVER auto-direct (both IPv4 & IPv6)
	hrNodesDead := ClassifyProxyFault(ProxyProbeInput{
		Installed:      true,
		ProcessRunning: true,
		TUNIPv4Ready:   true,
		TUNIPv6Ready:   true,
		NodesReachable: false,
	})
	if hrNodesDead.FaultState != contract.FaultTUNHealthyNodesDead {
		t.Fatalf("expected TUN_HEALTHY_NODES_DEAD, got %s", hrNodesDead.FaultState)
	}
	if hrNodesDead.ShouldFallbackLevel1ToDirect(false) || hrNodesDead.ShouldFallbackLevel1ToDirect(true) {
		t.Fatalf("D56 VIOLATION: nodes dead must NEVER trigger Level-1 auto-direct fallback")
	}

	// 2. Single-family TUN failure (IPv4 healthy, IPv6 down) -> ONLY IPv6 falls back
	hrV6Down := ClassifyProxyFault(ProxyProbeInput{
		Installed:      true,
		ProcessRunning: true,
		TUNIPv4Ready:   true,
		TUNIPv6Ready:   false,
		NodesReachable: true,
	})
	if hrV6Down.ShouldFallbackLevel1ToDirect(false) {
		t.Fatalf("IPv4 is ready and must NOT fall back")
	}
	if !hrV6Down.ShouldFallbackLevel1ToDirect(true) {
		t.Fatalf("IPv6 TUN is unavailable and MUST fall back for IPv6 only")
	}

	// 3. Manual pause -> PreserveManualPause=true and fallback direct
	hrPaused := ClassifyProxyFault(ProxyProbeInput{
		Installed:    true,
		ManualPaused: true,
	})
	if hrPaused.FaultState != contract.FaultStoppedManually || !hrPaused.PreserveManualPause || !hrPaused.ShouldFallbackLevel1ToDirect(false) {
		t.Fatalf("unexpected manual pause report: %+v", hrPaused)
	}

	// 4. Independent sing-box stable (default) vs beta + online/offline selection
	sha := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	metaStable, err := SelectSingBoxArtifact("0.12.0", "1.0.0", "1.12.4", "", contract.SourceISOSnapshot, sha, "2026-12-16")
	if err != nil || metaStable.SingBoxChannel != contract.ChannelStable {
		t.Fatalf("expected default stable channel, got %+v, %v", metaStable, err)
	}
	metaBeta, err := SelectSingBoxArtifact("0.12.0", "1.0.0", "1.13.0-beta.2", contract.ChannelBeta, contract.SourceOnlineOfficial, sha, "")
	if err != nil || metaBeta.SingBoxChannel != contract.ChannelBeta {
		t.Fatalf("expected beta channel, got %+v, %v", metaBeta, err)
	}
}

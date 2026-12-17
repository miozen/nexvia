package adapter

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func basePRF01Config() domain.BaseConfig {
	return domain.BaseConfig{
		Version: 1,
		WANs: []domain.WANConfig{
			{Name: "wan1", Interface: "eth0", Mode: domain.WANModePPPoE, PPPoEUser: "isp_user", PPPoEPass: "super_secret_pppoe_pw", MTU: 1492, RouteTable: 101},
		},
		LANs: []domain.LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", Members: []string{"eth1"}, CIDR: "10.10.10.1/24", DHCPEnabled: true, DHCPStart: "10.10.10.100", DHCPEnd: "10.10.10.199", DHCPLeaseTime: "12h", IsManagement: true},
		},
		Objects: domain.ObjectCatalog{
			IPGroups: map[string][]string{
				"empty_grp":   {},
				"lan_clients": {"10.10.10.50/32", "2001:db8:1::50/128"},
				"dst_servers": {"198.51.100.10/32", "2001:db8:2::10/128"},
			},
		},
		Policy:   domain.PolicyConfig{PreserveNAT66Zero: true, DisableBridgeNF: true},
		Security: domain.SecurityConfig{WANDefaultDrop: true, CrossLANIsolated: true},
		DNS: domain.BaseDNSConfig{
			LocalDomain:         "lan",
			ListenAddrs:         []string{"10.10.10.1"},
			UnboundConfigDir:    "/etc/unbound/nexvia",
			Upstreams:           []domain.UpstreamDNS{{Name: "dot1", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com", IsPrimary: true}},
			NoPlaintextFallback: true,
		},
	}
}

// TestV01EmptyGroupZeroMatchAndDstExpansion verifies V01:
// 1. Selecting an empty SrcGroup or DstGroup emits ZERO nft rules (never drops saddr/daddr to match-all).
// 2. Selecting both SrcGroup and DstGroup expands same-family Cartesian pairs and skips IPv4/IPv6 cross-family pairs.
func TestV01EmptyGroupZeroMatchAndDstExpansion(t *testing.T) {
	cfg := basePRF01Config()
	cfg.Security.ACLRules = []domain.ACLRule{
		{Name: "empty-src", SrcGroup: "empty_grp", Action: "accept"},
		{Name: "empty-dst", DstGroup: "empty_grp", Action: "accept"},
		{Name: "dual-stack-pair", SrcGroup: "lan_clients", DstGroup: "dst_servers", Proto: "tcp", DstPort: 443, Action: "accept"},
	}

	nft := RenderNftables(cfg)

	if strings.Contains(nft, "empty-src") || strings.Contains(nft, "empty-dst") {
		t.Fatalf("V01 violation: empty address group emitted an nft rule:\n%s", nft)
	}
	if !strings.Contains(nft, "ip saddr 10.10.10.50/32 ip daddr 198.51.100.10/32 tcp dport 443 accept") {
		t.Fatalf("V01 violation: missing expanded IPv4 src+dst rule:\n%s", nft)
	}
	if !strings.Contains(nft, "ip6 saddr 2001:db8:1::50/128 ip6 daddr 2001:db8:2::10/128 tcp dport 443 accept") {
		t.Fatalf("V01 violation: missing expanded IPv6 src+dst rule:\n%s", nft)
	}
	if strings.Contains(nft, "ip saddr 10.10.10.50/32 ip6 daddr") || strings.Contains(nft, "ip6 saddr 2001:db8:1::50/128 ip daddr") {
		t.Fatalf("V01 violation: cross-family IPv4/IPv6 pair was emitted:\n%s", nft)
	}
}

// TestV01ReferencedGroupDeleteConflict verifies V01 reference-retention 409 check.
func TestV01ReferencedGroupDeleteConflict(t *testing.T) {
	prev := basePRF01Config()
	prev.Security.ACLRules = []domain.ACLRule{
		{Name: "allow-lan", SrcGroup: "lan_clients", DstGroup: "dst_servers", Action: "accept"},
	}
	next := prev
	next.Objects.IPGroups = map[string][]string{
		"lan_clients": {"10.10.10.50/32"},
	}
	err := domain.ValidateObjectReferenceRetention(prev, next)
	if err == nil || !strings.Contains(err.Error(), "object_in_use_conflict") {
		t.Fatalf("expected object_in_use_conflict when deleting referenced DstGroup, got: %v", err)
	}
}

// TestA06OwnershipManifestProtectsNonNexviaNetworkdFiles verifies A06/A03:
// Apply only removes files recorded in .nexvia-managed-networkd.json and never deletes unrelated system files.
func TestA06OwnershipManifestProtectsNonNexviaNetworkdFiles(t *testing.T) {
	tmp := t.TempDir()
	paths := SystemPaths{
		NetworkdDir:    filepath.Join(tmp, "network"),
		NftablesDir:    filepath.Join(tmp, "nft"),
		UnboundDir:     filepath.Join(tmp, "unbound"),
		DnsmasqDir:     filepath.Join(tmp, "dnsmasq"),
		DnsdistDir:     filepath.Join(tmp, "dnsdist"),
		PPPPeersDir:    filepath.Join(tmp, "ppp", "peers"),
		PPPDir:         filepath.Join(tmp, "ppp"),
		ChronyDir:      filepath.Join(tmp, "chrony"),
		SysctlDir:      filepath.Join(tmp, "sysctl"),
		APIDefaultFile: filepath.Join(tmp, "default", "nexvia-api"),
	}
	if err := os.MkdirAll(paths.NetworkdDir, 0o755); err != nil {
		t.Fatal(err)
	}
	customFile := filepath.Join(paths.NetworkdDir, "99-user-custom.network")
	if err := os.WriteFile(customFile, []byte("[Match]\nName=eth9\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ap := NewSystemApplier(paths, false)
	cfg := basePRF01Config()
	res, err := ap.Apply(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if len(res.FilesWritten) == 0 {
		t.Fatalf("expected non-empty FilesWritten")
	}
	if _, err := os.Stat(customFile); err != nil {
		t.Fatalf("A06 violation: unrelated file %s was deleted: %v", customFile, err)
	}
	if _, err := os.Stat(filepath.Join(paths.NetworkdDir, ".nexvia-managed-networkd.json")); err != nil {
		t.Fatalf("A06 violation: ownership manifest missing: %v", err)
	}
	apiDef, err := os.ReadFile(paths.APIDefaultFile)
	if err != nil {
		t.Fatalf("read APIDefaultFile: %v", err)
	}
	if !strings.Contains(string(apiDef), `NEXVIA_API_LISTEN="10.10.10.1:443"`) {
		t.Fatalf("A01 violation: expected port 443 in APIDefaultFile, got:\n%s", string(apiDef))
	}
}

// TestA02AndA08DomainSecurityHelpers verifies high-risk detection, management scope guard, and secret masking.
func TestA02AndA08DomainSecurityHelpers(t *testing.T) {
	prev := basePRF01Config()

	low := prev
	low.System.Hostname = "nexvia-edge"
	if hr, _ := domain.IsHighRiskChange(prev, low); hr {
		t.Fatalf("hostname-only change should not be high risk")
	}
	if touched, _ := domain.TouchesManagementScope(prev, low); touched {
		t.Fatalf("hostname-only change should not touch management scope")
	}

	high := prev
	high.LANs = append([]domain.LANConfig(nil), prev.LANs...)
	high.LANs[0].CIDR = "10.20.30.1/24"
	if hr, _ := domain.IsHighRiskChange(prev, high); !hr {
		t.Fatalf("A02 violation: management LAN CIDR change must be high risk")
	}
	if touched, _ := domain.TouchesManagementScope(prev, high); !touched {
		t.Fatalf("A08 violation: management LAN CIDR change must touch management scope")
	}

	ro := prev.SanitizedForRole("readonly")
	if ro.WANs[0].PPPoEPass != "***REDACTED***" {
		t.Fatalf("A08 violation: readonly PPPoEPass not masked, got %q", ro.WANs[0].PPPoEPass)
	}
	// AUD-P1-010: ALL roles (including superadmin & operator) receive masked PPPoEPass in normal config reads
	sa := prev.SanitizedForRole("superadmin")
	if sa.WANs[0].PPPoEPass != "***REDACTED***" {
		t.Fatalf("AUD-P1-010: superadmin normal config read should mask PPPoEPass, got %q", sa.WANs[0].PPPoEPass)
	}
}

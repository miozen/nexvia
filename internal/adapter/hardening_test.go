package adapter

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func TestSystemApplierPrunesStaleNetworkdAndSyncsMgmtIP(t *testing.T) {
	dir := t.TempDir()
	paths := SystemPaths{
		NetworkdDir:    filepath.Join(dir, "networkd"),
		NftablesDir:    filepath.Join(dir, "nft"),
		UnboundDir:     filepath.Join(dir, "unbound"),
		DnsmasqDir:     filepath.Join(dir, "dnsmasq"),
		DnsdistDir:     filepath.Join(dir, "dnsdist"),
		PPPPeersDir:    filepath.Join(dir, "ppp-peers"),
		PPPDir:         filepath.Join(dir, "ppp"),
		ChronyDir:      filepath.Join(dir, "chrony"),
		SysctlDir:      filepath.Join(dir, "sysctl"),
		APIDefaultFile: filepath.Join(dir, "nexvia-api.default"),
	}
	if err := os.MkdirAll(paths.NetworkdDir, 0o755); err != nil {
		t.Fatal(err)
	}
	staleFile := filepath.Join(paths.NetworkdDir, "12-nexvia-vlan99.netdev")
	if err := os.WriteFile(staleFile, []byte("[NetDev]\nName=vlan99\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unrelatedFile := filepath.Join(paths.NetworkdDir, "99-user-custom.network")
	if err := os.WriteFile(unrelatedFile, []byte("# user custom\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	applier := NewSystemApplier(paths, false)
	cfg := domain.BaseConfig{
		Version: 1,
		LANs: []domain.LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", Members: []string{"eth0"}, CIDR: "10.20.30.1/24", IsManagement: true},
		},
		Security: domain.SecurityConfig{WANDefaultDrop: true},
		DNS: domain.BaseDNSConfig{
			LocalDomain:      "lan",
			ListenAddrs:      []string{"10.20.30.1"},
			UnboundConfigDir: "/etc/unbound/unbound.conf.d",
			Upstreams:        []domain.UpstreamDNS{{Name: "dot1", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com"}},
		},
	}

	if _, err := applier.Apply(context.Background(), cfg); err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	// Stale managed file MUST be pruned, while unrelated user file MUST be untouched
	if _, err := os.Stat(staleFile); !os.IsNotExist(err) {
		t.Fatalf("expected stale managed networkd file %s to be pruned", staleFile)
	}
	if _, err := os.Stat(unrelatedFile); err != nil {
		t.Fatalf("expected unrelated user networkd file %s to remain untouched", unrelatedFile)
	}

	// Explicit management LAN IP MUST be synced to /etc/default/nexvia-api on port 443 (A01, never 0.0.0.0)
	b, err := os.ReadFile(paths.APIDefaultFile)
	if err != nil {
		t.Fatalf("read APIDefaultFile: %v", err)
	}
	if !strings.Contains(string(b), `NEXVIA_API_LISTEN="10.20.30.1:443"`) {
		t.Fatalf("expected NEXVIA_API_LISTEN synced to 10.20.30.1:443, got:\n%s", string(b))
	}
}

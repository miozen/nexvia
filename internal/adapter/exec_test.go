package adapter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

type fakeRunner struct {
	failCmd  string
	failOnce bool
	failed   bool
	ran      []string
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	if file == "nft" || file == "sysctl" || file == "dnsmasq" {
		return "/usr/sbin/" + file, nil
	}
	return "", errors.New("not found")
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := name + " " + strings.Join(args, " ")
	f.ran = append(f.ran, cmd)
	if f.failCmd != "" && strings.HasPrefix(cmd, f.failCmd) {
		if !f.failOnce || !f.failed {
			f.failed = true
			return []byte("simulated kernel reject"), errors.New("exit status 1")
		}
	}
	return []byte("ok"), nil
}

func sampleCfg(lanCIDR string) domain.BaseConfig {
	return domain.BaseConfig{
		Version: 1,
		LANs: []domain.LANConfig{
			{Name: "lan1", BridgeName: "br_lan1", CIDR: lanCIDR, IsManagement: true},
		},
		Policy:   domain.PolicyConfig{PreserveNAT66Zero: true, DisableBridgeNF: true},
		Security: domain.SecurityConfig{WANDefaultDrop: true, CrossLANIsolated: true},
		DNS: domain.BaseDNSConfig{
			LocalDomain:      "lan",
			ListenAddrs:      []string{"10.10.10.1"},
			UnboundConfigDir: "/etc/unbound/nexvia",
			Upstreams:        []domain.UpstreamDNS{{Name: "dot1", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com"}},
		},
	}
}

func TestSystemApplierApplyAndRollbackOnFailure(t *testing.T) {
	root := t.TempDir()
	paths := SystemPaths{
		NetworkdDir: filepath.Join(root, "networkd"),
		NftablesDir: filepath.Join(root, "nftables.d"),
		UnboundDir:  filepath.Join(root, "unbound.conf.d"),
		DnsmasqDir:  filepath.Join(root, "dnsmasq.d"),
		SysctlDir:   filepath.Join(root, "sysctl.d"),
	}

	// 1. Successful initial apply
	fr1 := &fakeRunner{}
	ap := &SystemApplier{Paths: paths, Runner: fr1, ApplySystem: true}
	rep, err := ap.Apply(context.Background(), sampleCfg("10.10.10.1/24"))
	if err != nil || !rep.AppliedLive || !rep.PreflightOK || rep.RolledBack {
		t.Fatalf("expected clean apply, got rep=%+v err=%v", rep, err)
	}
	netFile := filepath.Join(paths.NetworkdDir, "20-nexvia-br_lan1.network")
	origBytes, err := os.ReadFile(netFile)
	if err != nil || !strings.Contains(string(origBytes), "10.10.10.1/24") {
		t.Fatalf("missing initial networkd file: %v", err)
	}

	// 2a. Failing live nft apply must roll back written files AND restore nft cleanly when rollback succeeds
	fr2 := &fakeRunner{failCmd: "nft -f", failOnce: true}
	ap.Runner = fr2
	rep2, err := ap.Apply(context.Background(), sampleCfg("10.10.99.1/24"))
	if err == nil || !rep2.RolledBack || rep2.RollbackError != "" {
		t.Fatalf("expected clean rollback on nft -f failure, got rep=%+v err=%v", rep2, err)
	}
	afterBytes, err := os.ReadFile(netFile)
	if err != nil || string(afterBytes) != string(origBytes) {
		t.Fatalf("expected networkd file restored to 10.10.10.1/24, got:\n%s", string(afterBytes))
	}

	// 2b. A03: When rollback nft -f ALSO fails, must honestly report RolledBack=false & non-empty RollbackError
	fr3 := &fakeRunner{failCmd: "nft -f", failOnce: false}
	ap.Runner = fr3
	rep3, err := ap.Apply(context.Background(), sampleCfg("10.10.88.1/24"))
	if err == nil || rep3.RolledBack || rep3.RollbackError == "" {
		t.Fatalf("A03 violation: expected RolledBack=false and RollbackError when rollback fails, got rep=%+v err=%v", rep3, err)
	}

	// 3. Real runtime state readback returns real host interfaces
	rt := ReadRuntimeState(context.Background(), fr1)
	if rt.Hostname == "" || len(rt.Interfaces) == 0 {
		t.Fatalf("expected real hostname and interfaces, got %+v", rt)
	}
}

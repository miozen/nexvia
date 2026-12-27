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

type dnsHealthRunner struct{ fakeRunner }

func (r *dnsHealthRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	if name == "systemctl" {
		return []byte("123\n"), nil
	}
	if name == "journalctl" && strings.Contains(strings.Join(args, " "), "--reverse") {
		return []byte("backend.address=\"10.0.0.1:853\" backend.name=\"primary\" backend.protocol=\"DoT\" backend.health_check.status=\"up\"\n" +
			"backend.address=\"10.0.0.1:853\" backend.name=\"primary\" backend.protocol=\"DoT\" backend.health_check.status=\"down\"\n"), nil
	}
	return nil, errors.New("unexpected health query")
}

func TestDNSUpstreamHealthUsesLatestCurrentProcessEvent(t *testing.T) {
	states := readDNSUpstreamHealth(context.Background(), &dnsHealthRunner{})
	if len(states) != 1 || states[0].Status != "up" || states[0].Name != "primary" {
		t.Fatalf("expected newest status only, got %+v", states)
	}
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

type activeServiceRunner struct{ fakeRunner }

func (r *activeServiceRunner) LookPath(file string) (string, error) {
	if file == "networkctl" || file == "systemctl" {
		return "/usr/bin/" + file, nil
	}
	return r.fakeRunner.LookPath(file)
}

func (r *activeServiceRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	output, err := r.fakeRunner.Run(ctx, name, args...)
	if err == nil && name == "systemctl" && len(args) > 0 && args[0] == "is-active" {
		return []byte("active"), nil
	}
	return output, err
}

func TestSystemApplierRestartsOnlyChangedServicesOnOrdinaryEdit(t *testing.T) {
	root := t.TempDir()
	applier := &SystemApplier{
		Paths: SystemPaths{
			NetworkdDir: filepath.Join(root, "networkd"),
			NftablesDir: filepath.Join(root, "nftables"),
			UnboundDir:  filepath.Join(root, "unbound"),
			DnsmasqDir:  filepath.Join(root, "dnsmasq"),
			DnsdistDir:  filepath.Join(root, "dnsdist"),
			SysctlDir:   filepath.Join(root, "sysctl"),
		},
		Runner:      &activeServiceRunner{},
		ApplySystem: true,
	}
	ctx := context.Background()
	cfg := sampleCfg("10.10.10.1/24")
	cfg.WANs = []domain.WANConfig{{Name: "wan1", Interface: "wan0", Mode: domain.WANModeDHCP, RouteTable: 201}}
	if _, err := applier.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	cfg.DNS.LocalRecords = []domain.LocalDNSRecord{{Name: "example.lan", Value: "192.0.2.3"}}
	rep, err := applier.Apply(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	commands := strings.Join(rep.CommandsRun, "\n")
	if !strings.Contains(commands, "systemctl restart nexvia-dnsmasq.service") ||
		strings.Contains(commands, "restart unbound.service") || strings.Contains(commands, "restart dnsdist.service") ||
		strings.Contains(commands, "networkctl reload") {
		t.Fatalf("DNS record edit affected unrelated services:\n%s", commands)
	}
	wanPath := filepath.Join(applier.Paths.NetworkdDir, "25-nexvia-wan-wan1.network")
	before, err := os.Stat(wanPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.LANs[0].ExtraCIDRs = []string{"10.10.30.1/24"}
	rep, err = applier.Apply(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	commands = strings.Join(rep.CommandsRun, "\n")
	if !strings.Contains(commands, "networkctl reload") || strings.Contains(commands, "restart systemd-networkd.service") {
		t.Fatalf("LAN address edit restarted unrelated DHCP clients:\n%s", commands)
	}
	after, err := os.Stat(wanPath)
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("unchanged WAN configuration was replaced: %v", err)
	}
	rep, err = applier.Recover(ctx, cfg)
	if err != nil || !strings.Contains(strings.Join(rep.CommandsRun, "\n"), "restart nexvia-dnsmasq.service") {
		t.Fatalf("recovery must reapply live DNS even if configs already match: %v, %v", rep.CommandsRun, err)
	}
}

func TestRecoveryQueuesManagementListenerRestartBeforeReturning(t *testing.T) {
	root := t.TempDir()
	paths := SystemPaths{
		NetworkdDir:    filepath.Join(root, "networkd"),
		NftablesDir:    filepath.Join(root, "nftables"),
		UnboundDir:     filepath.Join(root, "unbound"),
		DnsmasqDir:     filepath.Join(root, "dnsmasq"),
		DnsdistDir:     filepath.Join(root, "dnsdist"),
		SysctlDir:      filepath.Join(root, "sysctl"),
		APIDefaultFile: filepath.Join(root, "nexvia-api"),
	}
	cfg := sampleCfg("10.10.10.1/24")
	applier := NewSystemApplier(paths, false)
	if _, err := applier.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	// Recovery can start with correct disk files but a stale live listener.
	runner := &activeServiceRunner{}
	applier.Runner, applier.ApplySystem = runner, true
	if _, err := applier.Recover(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(runner.ran, "\n"), "systemctl restart --no-block nexvia-api.service") {
		t.Fatal("recovery returned without submitting the management restart to systemd")
	}
}

package adapter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/domain"
)

func basePRF02Config() domain.BaseConfig {
	return domain.BaseConfig{
		Version: 1,
		WANs: []domain.WANConfig{
			{Name: "wan1", Interface: "eth0", Mode: domain.WANModeDHCP, RouteTable: 201, EnableIPv6PD: true, HealthProbeTarget: "1.1.1.1", HealthIntervalSec: 10},
			{Name: "wan2", Interface: "eth3", Mode: domain.WANModeStatic, StaticCIDR: "203.0.113.2/24", Gateway: "203.0.113.1", RouteTable: 202, HealthProbeTarget: "8.8.8.8", HealthIntervalSec: 10},
		},
		LANs: []domain.LANConfig{
			{
				Name: "lan1", BridgeName: "br_lan1", Members: []string{"eth1"},
				CIDR: "10.10.10.1/24", ExtraCIDRs: []string{"10.10.11.1/24"},
				DHCPEnabled: true, DHCPStart: "10.10.10.100", DHCPEnd: "10.10.10.199", DHCPLeaseTime: "12h",
				DHCPPools:      []domain.DHCPPool{{Start: "10.10.11.50", End: "10.10.11.99", LeaseTime: "6h"}},
				DHCPExclusions: []string{"10.10.10.150"},
				DHCPMacDeny:    []string{"aa:bb:cc:dd:ee:01"},
				DHCPOptions:    []string{"option:ntp-server,10.10.10.1"},
				IsManagement:   true,
			},
			{
				Name: "lan2", BridgeName: "br_lan2", Members: []string{"eth2"},
				CIDR:        "10.20.20.1/24",
				DHCPEnabled: false, DHCPStart: "10.20.20.100", DHCPEnd: "10.20.20.199",
				IsManagement: false,
			},
		},
		VLANs: []domain.VLANConfig{
			{ParentIface: "eth1", VID: 20, Mode: "trunk", LANName: "lan2"},
		},
		Policy: domain.PolicyConfig{
			DefaultWAN: "wan1",
			BackupWANs: []string{"wan2"},
			LineRules: []domain.LineRule{
				{Name: "strict-wan2", SrcCIDR: "10.10.10.50/32", TargetWAN: "wan2", Strict: true},
			},
			PreserveNAT66Zero: true,
			DisableBridgeNF:   true,
		},
		Security: domain.SecurityConfig{
			WANDefaultDrop:   true,
			CrossLANIsolated: true,
			ACLRules: []domain.ACLRule{
				{Name: "allow-vip", SrcCIDR: "10.10.10.10/32", DstCIDR: "198.51.100.0/24", Action: "accept"},
				{Name: "deny-subnet", SrcCIDR: "10.10.10.0/24", DstCIDR: "198.51.100.0/24", Action: "drop"},
			},
			AccessRestrictions: []domain.AccessRestriction{
				{Name: "kid-pc", ClientIP: "10.10.10.88", BlockDomains: []string{"games.example"}, Enabled: true},
			},
			PortForwards: []domain.PortForwardRule{
				{Name: "web-srv", WANName: "wan2", Proto: "tcp", ExtPort: 8443, IntIP: "10.10.10.20", IntPort: 443, HairpinNAT: true},
			},
		},
		DNS: domain.BaseDNSConfig{
			LocalDomain:         "lan",
			ListenAddrs:         []string{"10.10.10.1", "10.20.20.1"},
			UnboundConfigDir:    "/etc/unbound/nexvia",
			NoPlaintextFallback: true,
			Upstreams: []domain.UpstreamDNS{
				{Name: "backup-dot", Address: "9.9.9.9", Port: 853, DoT: true, TLSName: "dns.quad9.net", IsPrimary: false},
				{Name: "plain-ignored", Address: "223.5.5.5", Port: 53, DoT: false, IsPrimary: false},
				{Name: "primary-dot", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com", IsPrimary: true},
			},
		},
	}
}

func TestN01RouterDefaultRouteAndL01StrictPriority(t *testing.T) {
	cfg := basePRF02Config()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("basePRF02Config should be valid: %v", err)
	}
	files := RenderNetworkd(cfg)
	lan1 := files["20-nexvia-br_lan1.network"]
	if !strings.Contains(lan1, "Table=main\nSuppressPrefixLength=0\nPriority=11000") ||
		!strings.Contains(lan1, "Family=ipv4\nTable=201\nPriority=12001") {
		t.Fatalf("default WAN must follow main specific routes: %s", lan1)
	}
	strictIdx := strings.Index(lan1, "Table=202\nPriority=1001")
	bhIdx := strings.Index(lan1, "Type=blackhole\nPriority=1002")
	defIdx := strings.Index(lan1, "Table=201\nPriority=12001")
	if strictIdx < 0 || bhIdx < 0 || defIdx < 0 || !(strictIdx < bhIdx && bhIdx < defIdx) {
		t.Fatalf("L01 violation: strict rule must precede default WAN:\n%s", lan1)
	}
}

func TestN02UnifiedPortTopologyAndConflictValidation(t *testing.T) {
	cfg := basePRF02Config()
	files := RenderNetworkd(cfg)

	// eth1 is both LAN1 member and VLAN20 parent -> MUST produce exactly ONE .network matching Name=eth1
	matchCount := 0
	for name, body := range files {
		if strings.HasSuffix(name, ".network") && strings.Contains(body, "Name=eth1\n") {
			matchCount++
			if !strings.Contains(body, "Bridge=br_lan1") || !strings.Contains(body, "VLAN=eth1.20") {
				t.Fatalf("N02 violation: unified eth1 unit missing Bridge or VLAN:\n%s", body)
			}
		}
	}
	if matchCount != 1 {
		t.Fatalf("N02 violation: expected exactly 1 .network matching eth1, got %d", matchCount)
	}

	// Overlapping ExtraCIDR must fail validation
	bad := basePRF02Config()
	bad.LANs[1].ExtraCIDRs = []string{"10.10.11.0/24"}
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "extra_cidr conflict") {
		t.Fatalf("N02 violation: expected extra_cidr conflict, got %v", err)
	}

	// WAN/LAN interface conflict must fail validation
	bad2 := basePRF02Config()
	bad2.LANs[0].Members = []string{"eth0"}
	if err := bad2.Validate(); err == nil || !strings.Contains(err.Error(), "interface conflict") {
		t.Fatalf("N02 violation: expected WAN/LAN interface conflict, got %v", err)
	}
}

func TestN03PPPoEIPv6PDAndLifetimeParsing(t *testing.T) {
	cfg := basePRF02Config()
	cfg.WANs[0].Mode = domain.WANModePPPoE
	cfg.WANs[0].PPPoEUser = "isp"
	cfg.WANs[0].PPPoEPass = "pw"
	cfg.WANs[0].EnableIPv6PD = true
	cfg.WANs[0].IPv6PDHint = "::/56"

	ppp := RenderPPPoE(cfg)
	if !strings.Contains(ppp.Peers["nexvia-wan1"], "+ipv6\nipv6cp-use-ipaddr") {
		t.Fatalf("N03 violation: PPPoE peer missing +ipv6:\n%s", ppp.Peers["nexvia-wan1"])
	}
	files := RenderNetworkd(cfg)
	if !strings.Contains(files["26-nexvia-ppp-wan1.network"], "Name=nxppp201") || !strings.Contains(files["26-nexvia-ppp-wan1.network"], "PrefixDelegationHint=::/56") {
		t.Fatalf("N03 violation: missing 26-nexvia-ppp-wan1.network:\n%v", files["26-nexvia-ppp-wan1.network"])
	}
}

func TestN04StrictDHCPEnabledAndMultiPool(t *testing.T) {
	cfg := basePRF02Config()
	dm := RenderDnsmasq(cfg)
	if !strings.Contains(dm, "dhcp-range=set:lan1,10.10.10.100,10.10.10.149,12h") {
		t.Fatalf("N04: missing lan1 primary pool:\n%s", dm)
	}
	if !strings.Contains(dm, "dhcp-range=set:lan1,10.10.11.50,10.10.11.99,6h") {
		t.Fatalf("N04: missing lan1 secondary pool:\n%s", dm)
	}
	if !strings.Contains(dm, "dhcp-range=set:lan1,10.10.10.151,10.10.10.199,12h") || !strings.Contains(dm, "dhcp-mac=set:deny_lan1,aa:bb:cc:dd:ee:01") {
		t.Fatalf("N04: missing exclusion or MAC deny:\n%s", dm)
	}
	// lan2 has DHCPEnabled=false -> MUST NOT emit dhcp-range even though DHCPStart/DHCPEnd are saved
	if strings.Contains(dm, "10.20.20.100") {
		t.Fatalf("N04 violation: disabled LAN2 DHCP still emitted dhcp-range:\n%s", dm)
	}
}

func TestN05OrderedACLManagementIsolationAndScopedDomainBlock(t *testing.T) {
	cfg := basePRF02Config()
	nft := RenderNftables(cfg)
	dm := RenderDnsmasq(cfg)

	// Management LAN vs non-management LAN in input_guard
	if !strings.Contains(nft, `iifname "br_lan1" tcp dport { 443, 22 } accept`) || !strings.Contains(nft, `iifname "br_lan2" tcp dport { 443, 22 } drop`) {
		t.Fatalf("N05 violation: missing management LAN isolation in input_guard:\n%s", nft)
	}
	// Ordered first-match ACL: allow-vip (accept) MUST appear BEFORE deny-subnet (drop)
	accIdx := strings.Index(nft, "ip saddr 10.10.10.10/32 ip daddr 198.51.100.0/24 accept")
	dropIdx := strings.Index(nft, "ip saddr 10.10.10.0/24 ip daddr 198.51.100.0/24 drop")
	if accIdx < 0 || dropIdx < 0 || accIdx >= dropIdx {
		t.Fatalf("N05 violation: accept rule must precede later drop rule (acc=%d drop=%d):\n%s", accIdx, dropIdx, nft)
	}
	// Scoped per-client domain block: uses nftset + blk_dom_0 (NOT global server=/games.example/)
	if strings.Contains(dm, "server=/games.example/") {
		t.Fatalf("N05 violation: per-client domain block leaked globally in dnsmasq:\n%s", dm)
	}
	if !strings.Contains(dm, "nftset=/games.example/4#inet#nexvia_base#blk_dom_0") || !strings.Contains(nft, "ip saddr 10.10.10.88 ip daddr @blk_dom_0 drop") {
		t.Fatalf("N05 violation: missing scoped per-client nftset domain block")
	}
}

func TestN06HairpinDNATSNATExtraCIDRsAndPPPoENAT(t *testing.T) {
	cfg := basePRF02Config()
	cfg.WANs[0].Mode = domain.WANModePPPoE
	cfg.Security.NATRules = []domain.NATRule{{Name: "ex1", SrcCIDR: "10.10.10.0/24", OutWAN: "wan1", Action: "exempt"}}

	nft := RenderNftables(cfg)
	// Paired Hairpin DNAT on LAN bridge for wan2 static IP 203.0.113.2
	if !strings.Contains(nft, `iifname "br_lan1" ip daddr @wan4_202 fib daddr type local tcp dport 8443 dnat ip to 10.10.10.20:443`) {
		t.Fatalf("N06 violation: missing LAN-side Hairpin DNAT:\n%s", nft)
	}
	// ExtraCIDR covered in auto IPv4 NAT and Hairpin SNAT
	if !strings.Contains(nft, `oifname "eth3" ip saddr 10.10.11.1/24 masquerade`) {
		t.Fatalf("N06 violation: ExtraCIDR missing from auto IPv4 NAT:\n%s", nft)
	}
	// PPPoE custom NAT exempt rule is scoped to the named session
	if !strings.Contains(nft, `oifname "nxppp201" ip saddr 10.10.10.0/24 return`) {
		t.Fatalf("N06 violation: PPPoE custom NAT rule missing bound PPPoE session match:\n%s", nft)
	}
}

func TestN07DNSPrimaryOrderNoPlaintextFallbackAndHomeArpa(t *testing.T) {
	cfg := basePRF02Config()
	ub := RenderUnbound(cfg)
	if !strings.Contains(ub, "forward-addr: 127.0.0.1@5354") || !strings.Contains(ub, "forward-first: no") {
		t.Fatalf("N07 violation: Unbound must use only its local dispatcher:\n%s", ub)
	}
	dd := RenderDnsdist(cfg)
	if !strings.Contains(dd, `tls="openssl", validateCertificates=true, caStore="/etc/ssl/certs/ca-certificates.crt"`) || strings.Contains(dd, "223.5.5.5") {
		t.Fatalf("N07 violation: dispatcher missing TLS verification or plaintext upstream leaked:\n%s", dd)
	}
	p1 := strings.Index(dd, `address="1.1.1.1:853", name="primary-dot", order=1`)
	p2 := strings.Index(dd, `address="9.9.9.9:853", name="backup-dot", order=2`)
	if p1 < 0 || p2 < 0 || p1 >= p2 {
		t.Fatalf("N07 violation: primary upstream must precede backup (p1=%d p2=%d):\n%s", p1, p2, dd)
	}
	if strings.Count(dd, "checkTimeout=2500") != 2 || !strings.Contains(dd, "setVerboseHealthChecks(true)") {
		t.Fatalf("DoT health checks must use the adjusted timeout and record probe errors:\n%s", dd)
	}
	dm := RenderDnsmasq(cfg)
	if !strings.Contains(dm, "local=/home.arpa/") || !strings.Contains(dm, "address=/nexvia.home.arpa/10.10.10.1") {
		t.Fatalf("N07 violation: missing default home.arpa management record:\n%s", dm)
	}
}

type probeRunner struct{ fail bool }

func (p *probeRunner) LookPath(file string) (string, error) { return "/usr/bin/" + file, nil }
func (p *probeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	if p.fail {
		return []byte("100% packet loss"), errors.New("exit 1")
	}
	return []byte("1 received"), nil
}

func TestA05StalePPPoECleanupAndL01HealthDebounce(t *testing.T) {
	tmp := t.TempDir()
	paths := SystemPaths{
		NetworkdDir: filepath.Join(tmp, "network"),
		NftablesDir: filepath.Join(tmp, "nft"),
		UnboundDir:  filepath.Join(tmp, "unbound"),
		DnsmasqDir:  filepath.Join(tmp, "dnsmasq"),
		DnsdistDir:  filepath.Join(tmp, "dnsdist"),
		PPPPeersDir: filepath.Join(tmp, "ppp", "peers"),
		PPPDir:      filepath.Join(tmp, "ppp"),
		ChronyDir:   filepath.Join(tmp, "chrony"),
		SysctlDir:   filepath.Join(tmp, "sysctl"),
	}
	ap := NewSystemApplier(paths, false)
	cfg := basePRF02Config()
	cfg.WANs[0].Mode = domain.WANModePPPoE
	cfg.WANs[0].PPPoEUser = "u1"
	cfg.WANs[0].PPPoEPass = "p1"
	if _, err := ap.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	peerFile := filepath.Join(paths.PPPPeersDir, "nexvia-wan1")
	if _, err := os.Stat(peerFile); err != nil {
		t.Fatalf("expected peer file created: %v", err)
	}
	// Switch wan1 back to DHCP -> stale peer file MUST be removed (A05)
	cfg.WANs[0].Mode = domain.WANModeDHCP
	if _, err := ap.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(peerFile); !os.IsNotExist(err) {
		t.Fatalf("A05 violation: stale PPPoE peer file was not cleaned up")
	}

	// L01 debounce: 3 consecutive failures -> unhealthy; 2 consecutive successes -> healthy
	pr := &probeRunner{fail: true}
	mon := NewWANHealthMonitor(pr)
	now := time.Now()
	mon.now = func() time.Time { return now }
	wans := []domain.WANConfig{{Name: "wan1", Interface: "eth0", HealthProbeTarget: "1.1.1.1", HealthIntervalSec: 10}}
	for i := 0; i < 2; i++ {
		st := mon.ProbeOnce(context.Background(), wans)
		if st[0].State != "DEGRADED" || st[0].Healthy {
			t.Fatalf("startup must not claim a healthy line before a successful probe")
		}
	}
	if st := mon.ProbeOnce(context.Background(), wans); st[0].Healthy {
		t.Fatalf("L01 violation: should transition to unhealthy after 3 failures")
	}
	pr.fail = false
	if st := mon.ProbeOnce(context.Background(), wans); st[0].Healthy {
		t.Fatalf("should stay unhealthy after only 1 recovery success")
	}
	now = now.Add(time.Second)
	if st := mon.ProbeOnce(context.Background(), wans); st[0].Healthy {
		t.Fatalf("should stay on backup inside the recovery hold")
	}
	now = now.Add(wanRecoveryHold)
	if st := mon.ProbeOnce(context.Background(), wans); !st[0].Healthy {
		t.Fatalf("should recover after successful probes sustain the hold")
	}

}

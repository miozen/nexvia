package adapter

import (
	"context"
	"net/netip"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

type pdJSONRunner struct {
	OSRunner
	response string
}

func (r pdJSONRunner) Run(context.Context, string, ...string) ([]byte, error) {
	return []byte(r.response), nil
}

func TestPDLeaseAndNexthopJSON(t *testing.T) {
	runner := pdJSONRunner{response: `{"Name":"eth1","DHCPv6Client":{"Prefixes":[{"Prefix":[32,1,13,184,3,48,0,0,0,0,0,0,0,0,0,0],"PrefixLength":56,"PreferredLifetimeUSec":438054513,"ValidLifetimeUSec":738054513},{"Prefix":[32,1,13,184,4,64,0,0,0,0,0,0,0,0,0,0],"PrefixLength":56,"PreferredLifetimeUSec":1,"ValidLifetimeUSec":738054513}]}}`}
	link, err := readPDLink(context.Background(), runner, "eth1", 144050000)
	if err != nil || len(link.Leases) != 1 || link.Leases[0].Prefix.String() != "2001:db8:330::/56" {
		t.Fatalf("actual lease: %v %v", link, err)
	}
	if _, ok := pdPrefixLease(netip.MustParsePrefix("2001:db8:330:1::/64"), link.Leases); !ok {
		t.Fatal("assigned subnet not recognized")
	}
	if _, ok := pdPrefixLease(netip.MustParsePrefix("2001:db8:440:1::/64"), link.Leases); ok {
		t.Fatal("expired or foreign prefix authorized")
	}
	runner.response = `[{"dst":"default","nhid":1707935197,"gateway":"fe80::94f3:c8ff:fe43:bb1","protocol":"ra","metric":1024}]`
	if ok, err := pdReadDefault(context.Background(), runner, domain.WANConfig{Interface: "eth1", RouteTable: 201}); !ok || err != nil {
		t.Fatal("device-filtered RA nexthop default was rejected")
	}
	runner.response = `[{"dst":"default","type":"unreachable"}]`
	if ok, err := pdReadDefault(context.Background(), runner, domain.WANConfig{Interface: "eth1", RouteTable: 201}); ok || err != nil {
		t.Fatal("unreachable default accepted")
	}
}

func TestPDDropinWithdrawsOldPrefix(t *testing.T) {
	cfg := renderPDDropin("eth2", true, []string{"2001:db8:330:1::/64"})
	for _, expected := range []string{"UplinkInterface=eth2", "Prefix=2001:db8:330:1::/64", "PreferredLifetimeSec=0", "ValidLifetimeSec=0", "Assign=no"} {
		if !strings.Contains(cfg, expected) {
			t.Fatalf("missing %q:\n%s", expected, cfg)
		}
	}
	if cfg := renderPDDropin("", false, nil); !strings.Contains(cfg, "RouterLifetimeSec=0") || !strings.Contains(cfg, "DHCPPrefixDelegation=no") {
		t.Fatalf("provider loss must disable advertisement:\n%s", cfg)
	}
}

// Cover changing the scope of the owned lookup in both directions. The
// local-only rule must never accidentally remain an unrestricted lookup.
type pdRuleRunner struct {
	OSRunner
	rules   string
	changes [][]string
}

func (r *pdRuleRunner) Run(_ context.Context, _ string, args ...string) ([]byte, error) {
	if strings.Join(args, " ") == "-6 -N -j rule show" {
		return []byte(r.rules), nil
	}
	r.changes = append(r.changes, args)
	return nil, nil
}

func TestPDLocalRouteTransition(t *testing.T) {
	for _, tc := range []struct {
		name, rules string
		local       bool
		want        []string
	}{
		{"PD loss", `[{"priority":12001,"table":"201","protocol":"197"}]`, true, []string{"-6 rule delete pref 12001 lookup 201 protocol 197", "-6 rule add pref 12001 lookup 201 protocol 197 iif lo"}},
		{"PD restored", `[{"priority":12001,"table":"201","protocol":"197","iif":"lo"}]`, false, []string{"-6 rule delete pref 12001 lookup 201 protocol 197 iif lo", "-6 rule add pref 12001 lookup 201 protocol 197"}},
		{"local unchanged", `[{"priority":12001,"table":"201","protocol":"197","iif":"lo"}]`, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := &pdRuleRunner{rules: tc.rules}
			if err := reconcilePDRoute(context.Background(), runner, 201, tc.local); err != nil {
				t.Fatal(err)
			}
			if len(runner.changes) != len(tc.want) {
				t.Fatalf("changes: %v, want %v", runner.changes, tc.want)
			}
			for i, want := range tc.want {
				if got := strings.Join(runner.changes[i], " "); got != want {
					t.Fatalf("command %q, want %q", got, want)
				}
			}
		})
	}
}

func TestPD64SubnetFit(t *testing.T) {
	leases := []pdLease{{Prefix: netip.MustParsePrefix("2001:db8:330::/64")}}
	lan := domain.LANConfig{EnableIPv6RA: true, IPv6SubnetID: "0x1"}
	if pdHasUsableLANPrefix([]domain.LANConfig{lan}, leases) {
		t.Fatal("a /64 cannot accommodate subnet ID 1")
	}
	for _, id := range []string{"auto", "0x0"} {
		lan.IPv6SubnetID = id
		if !pdHasUsableLANPrefix([]domain.LANConfig{lan}, leases) {
			t.Fatalf("a /64 must accommodate subnet ID %q", id)
		}
	}
}

func TestPDWaitingLANDoesNotAnnounceDefault(t *testing.T) {
	cfg := renderPDDropin("eth2", false, nil)
	if !strings.Contains(cfg, "DHCPPrefixDelegation=yes") || !strings.Contains(cfg, "RouterLifetimeSec=0") {
		t.Fatal(cfg)
	}
}

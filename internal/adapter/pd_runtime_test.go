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
	if !pdHasDefault(context.Background(), runner, domain.WANConfig{Interface: "eth1", RouteTable: 201}) {
		t.Fatal("device-filtered RA nexthop default was rejected")
	}
	runner.response = `[{"dst":"default","type":"unreachable"}]`
	if pdHasDefault(context.Background(), runner, domain.WANConfig{Interface: "eth1", RouteTable: 201}) {
		t.Fatal("unreachable default accepted")
	}
}

func TestPDDropinWithdrawsOldPrefix(t *testing.T) {
	cfg := renderPDDropin("eth2", []string{"2001:db8:330:1::/64"})
	for _, expected := range []string{"UplinkInterface=eth2", "Prefix=2001:db8:330:1::/64", "PreferredLifetimeSec=0", "ValidLifetimeSec=0", "Assign=no"} {
		if !strings.Contains(cfg, expected) {
			t.Fatalf("missing %q:\n%s", expected, cfg)
		}
	}
	if cfg := renderPDDropin("", nil); !strings.Contains(cfg, "RouterLifetimeSec=0") || !strings.Contains(cfg, "DHCPPrefixDelegation=no") {
		t.Fatalf("provider loss must disable advertisement:\n%s", cfg)
	}
}

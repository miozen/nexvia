package adapter

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func TestWANLocalReachabilityRules(t *testing.T) {
	var b strings.Builder
	writeWANFallback(&b, []domain.WANConfig{
		{RouteTable: 201, HealthProbeTarget: "198.18.100.10"},
		{RouteTable: 202, HealthProbeTarget: "198.18.100.10"},
	})
	for _, want := range []string{
		"Family=both\nIncomingInterface=lo\nTable=201\nSuppressPrefixLength=0\nPriority=11001",
		"Family=both\nIncomingInterface=lo\nTable=202\nSuppressPrefixLength=0\nPriority=11002",
		"Family=ipv4\nType=nop\nPriority=12004",
		"Family=ipv4\nIncomingInterface=lo\nTo=198.18.100.10/32\nUser=0\nTable=201\nPriority=12005",
		"Family=ipv4\nType=unreachable\nPriority=12007",
	} {
		if !strings.Contains(b.String(), want) {
			t.Fatalf("missing policy rule %q in %s", want, b.String())
		}
	}
}

type wanRuleRunner struct {
	OSRunner
	rules   string
	changes [][]string
}

func (r *wanRuleRunner) Run(_ context.Context, _ string, args ...string) ([]byte, error) {
	if reflect.DeepEqual(args, []string{"-4", "-N", "-j", "rule", "show"}) {
		return []byte(r.rules), nil
	}
	if reflect.DeepEqual(args, []string{"-6", "-N", "-j", "rule", "show"}) {
		return []byte("[]"), nil
	}
	r.changes = append(r.changes, args)
	return nil, nil
}

func TestSingleWANProbeFailureRetainsDefault(t *testing.T) {
	cfg := domain.BaseConfig{WANs: []domain.WANConfig{{Name: "wan1", RouteTable: 201}}}
	statuses := []WANHealthStatus{{WANName: "wan1", Family: 4, State: "UNHEALTHY"}}
	runner := &wanRuleRunner{rules: `[{"priority":12000,"goto":12002,"protocol":"196"},{"priority":12001,"table":"201","protocol":"4"}]`}
	if err := ApplyWANHealthRules(context.Background(), runner, cfg, statuses); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"-4", "rule", "delete", "pref", "12000", "goto", "12002", "protocol", "196"}}
	if !reflect.DeepEqual(runner.changes, want) {
		t.Fatalf("sole WAN must retain its configured default and remove stale skip: %v", runner.changes)
	}
	runner.rules, runner.changes = "[]", nil
	if err := ApplyWANHealthRules(context.Background(), runner, cfg, statuses); err != nil || len(runner.changes) != 0 {
		t.Fatalf("sole WAN probe failure must not install skip: %v, %v", err, runner.changes)
	}
	cfg.WANs = append(cfg.WANs, domain.WANConfig{Name: "wan2", RouteTable: 202})
	if err := ApplyWANHealthRules(context.Background(), runner, cfg, statuses); err != nil || len(runner.changes) != 0 {
		t.Fatalf("an unselected WAN must not become an implicit backup: %v, %v", err, runner.changes)
	}
	cfg.Policy.BackupWANs = []string{"wan2"}
	if err := ApplyWANHealthRules(context.Background(), runner, cfg, statuses); err != nil {
		t.Fatal(err)
	}
	want = [][]string{{"-4", "rule", "add", "pref", "12000", "goto", "12002", "protocol", "196"}}
	if !reflect.DeepEqual(runner.changes, want) {
		t.Fatalf("configured backup must retain failover: %v", runner.changes)
	}
}

func TestReconcileWANRulesPreservesUnownedRules(t *testing.T) {
	runner := &wanRuleRunner{rules: `[
		{"priority":0,"src":"all","table":"255"},
		{"priority":12000,"src":"all","nop":null,"protocol":"4"},
		{"priority":12002,"src":"all","goto":12004,"protocol":"196"},
		{"priority":32766,"src":"all","table":"254"}
	]`}
	if err := reconcileWANRules(context.Background(), runner, "-4", map[int]int{12000: 12002}); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"-4", "rule", "delete", "pref", "12002", "goto", "12004", "protocol", "196"},
		{"-4", "rule", "add", "pref", "12000", "goto", "12002", "protocol", "196"},
	}
	if !reflect.DeepEqual(runner.changes, want) {
		t.Fatalf("unexpected route rule changes: %v", runner.changes)
	}
}

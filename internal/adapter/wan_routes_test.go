package adapter

import (
	"context"
	"reflect"
	"testing"
)

type wanRuleRunner struct {
	OSRunner
	rules   string
	changes [][]string
}

func (r *wanRuleRunner) Run(_ context.Context, _ string, args ...string) ([]byte, error) {
	if reflect.DeepEqual(args, []string{"-4", "-N", "-j", "rule", "show"}) {
		return []byte(r.rules), nil
	}
	r.changes = append(r.changes, args)
	return nil, nil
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

package adapter

import (
	"context"
	"reflect"
	"testing"
)

func TestLineHealthNativePrefixReconciliation(t *testing.T) {
	runner := &wanRuleRunner{rules: `[
 {"priority":1006,"src":"10.10.30.0","srclen":24,"dst":"198.18.0.0","dstlen":15,"iif":"br_lan3","action":"6","protocol":"198"},
 {"priority":1008,"src":"10.10.30.0","srclen":24,"iif":"br_lan3","action":"6","protocol":"4"}
 ]`}
	rule := lineHealthRule{Priority: 1006, IIF: "br_lan3", Src: "10.10.30.0/24", Dst: "198.18.0.0/15", Action: "6"}
	if err := reconcileLineHealth(context.Background(), runner, "-4", map[lineHealthRule]bool{rule: true}); err != nil {
		t.Fatal(err)
	}
	if len(runner.changes) != 0 {
		t.Fatalf("existing rule was changed: %v", runner.changes)
	}
	if err := reconcileLineHealth(context.Background(), runner, "-4", map[lineHealthRule]bool{}); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"-4", "rule", "delete", "pref", "1006", "iif", "br_lan3", "from", "10.10.30.0/24", "to", "198.18.0.0/15", "blackhole", "protocol", "198"}}
	if !reflect.DeepEqual(runner.changes, want) {
		t.Fatalf("incorrect owned rule removal: %v", runner.changes)
	}
	bits := 56
	if s, err := lineRuleSelector("2001:db8:330::", &bits); err != nil || s != "2001:db8:330::/56" {
		t.Fatalf("IPv6 prefix: %q %v", s, err)
	}
}

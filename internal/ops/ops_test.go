package ops

import (
	"strings"
	"testing"
)

func TestOpsCountersSubnetBudgetAlertsAndCatchup(t *testing.T) {
	if d := DeltaU64(1000, 1500); d != 500 {
		t.Fatalf("expected 500, got %d", d)
	}
	if d := DeltaU64(999999, 120); d != 120 {
		t.Fatalf("expected reset delta 120, got %d", d)
	}

	sec, pkts := ClampCaptureBounds(3600, 999999)
	if sec != MaxCaptureSeconds || pkts != MaxCapturePackets {
		t.Fatalf("unexpected clamp: %d %d", sec, pkts)
	}

	sub, err := CalculateSubnet("2001:db8:5600::1/56")
	if err != nil || sub.Family != "ipv6" || sub.Network != "2001:db8:5600::" {
		t.Fatalf("unexpected subnet: %+v err=%v", sub, err)
	}

	pruned := PruneLogBudget([]int{64, 64, 64, 64, 64})
	sum := 0
	for _, x := range pruned {
		sum += x
	}
	if sum > MaxLogBudgetMiB {
		t.Fatalf("log budget exceeded: %d", sum)
	}

	var dedup AlertDeduper
	ok1, msg1 := dedup.Emit("wan1_down", "WAN1 down token=SecretTok999")
	ok2, _ := dedup.Emit("wan1_down", "WAN1 down token=SecretTok999")
	if !ok1 || ok2 || strings.Contains(msg1, "SecretTok999") {
		t.Fatalf("alert dedup/redact failed: ok1=%v ok2=%v msg=%s", ok1, ok2, msg1)
	}

	ran := PlanMissedCatchup([]ScheduledTask{
		{Name: "scheduled_reboot", Idempotent: false, AllowCatch: false},
		{Name: "cn_ip_refresh", Idempotent: true, AllowCatch: true},
		{Name: "cn_ip_refresh", Idempotent: true, AllowCatch: true},
	})
	if len(ran) != 1 || ran[0] != "cn_ip_refresh" {
		t.Fatalf("unexpected catchup list: %v", ran)
	}
}

package syssched

import (
	"context"
	"testing"
	"time"
)

func TestSaveValidationAndDisruptiveCatchupGuard(t *testing.T) {
	mgr := NewManager(t.TempDir())

	// Disruptive reboot task must force allow_catchup=false
	saved, err := mgr.Save(Task{
		Name:         "每周日重启",
		Action:       ActionSystemReboot,
		Enabled:      true,
		Cycle:        CycleWeekly,
		Weekdays:     []int{0},
		TimeOfDay:    "04:30",
		AllowCatchup: true,
	}, true)
	if err != nil {
		t.Fatalf("save reboot task: %v", err)
	}
	if !saved.Disruptive || saved.AllowCatchup {
		t.Fatalf("expected reboot to be disruptive and disallow catchup, got %+v", saved)
	}
	if saved.NextRunAt == "" {
		t.Fatalf("expected next_run_at computed")
	}

	// Built-in tasks cannot be deleted
	if err := mgr.Delete("builtin-auto-backup"); err == nil {
		t.Fatalf("expected built-in task delete to fail")
	}

	// Custom task can be deleted
	if err := mgr.Delete(saved.ID); err != nil {
		t.Fatalf("delete custom task: %v", err)
	}
}

func TestTickDueDedupeAndConflictSkip(t *testing.T) {
	mgr := NewManager(t.TempDir())
	mgr.SetTimezone("Asia/Shanghai")

	runs := 0
	mgr.Exec = func(ctx context.Context, task Task) (string, error) {
		runs++
		return "executed " + task.Name, nil
	}
	mgr.ConflictCheck = func(task Task) string {
		if task.Action == ActionWANRedial {
			return "存在未确认的 120s 配置试生效"
		}
		return ""
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	// Explicitly configure the safe backup task; it is disabled by default until key setup.
	if _, err := mgr.Save(Task{ID: "builtin-auto-backup", Name: "backup", Action: ActionAutoBackup, Enabled: true, Cycle: CycleDaily, TimeOfDay: "03:00"}, false); err != nil {
		t.Fatal(err)
	}
	// Add a daily WAN redial at 03:00 (conflict will skip it)
	_, err := mgr.Save(Task{
		Name:      "WAN1 定时重拨",
		Action:    ActionWANRedial,
		Target:    "wan1",
		Enabled:   true,
		Cycle:     CycleDaily,
		TimeOfDay: "03:00",
	}, true)
	if err != nil {
		t.Fatalf("save wan redial: %v", err)
	}

	tFire := time.Date(2027, 1, 2, 3, 0, 15, 0, loc)
	recs := mgr.TickDue(context.Background(), tFire)
	if len(recs) != 2 {
		t.Fatalf("expected 2 tasks fired at 03:00 (backup + wan redial), got %d: %+v", len(recs), recs)
	}
	if runs != 1 {
		t.Fatalf("expected backup executed (1) and wan redial skipped by conflict, got runs=%d", runs)
	}

	// Same minute slot must NOT fire again (clock-tick dedupe)
	recs2 := mgr.TickDue(context.Background(), tFire.Add(20*time.Second))
	if len(recs2) != 0 {
		t.Fatalf("expected 0 duplicate firings in same minute slot, got %+v", recs2)
	}

	_, hist := mgr.List()
	if len(hist) != 2 {
		t.Fatalf("expected 2 history records persisted, got %d", len(hist))
	}
}

func TestDisruptiveAuthorization(t *testing.T) {
	m := NewManager(t.TempDir())
	task := Task{Name: "reboot", Action: ActionSystemReboot, Cycle: CycleDaily, TimeOfDay: "03:00", Enabled: true, DisruptiveAuthorized: true}
	if _, err := m.Save(task, false); err == nil {
		t.Fatal("caller-supplied approval accepted")
	}
	saved, err := m.Save(task, true)
	if err != nil {
		t.Fatal(err)
	}
	m.Exec = func(context.Context, Task) (string, error) { t.Fatal("unauthorized executor invoked"); return "", nil }
	if _, err := m.RunTask(context.Background(), saved.ID, "manual", "", false); err == nil {
		t.Fatal("unauthorized run accepted")
	}
}

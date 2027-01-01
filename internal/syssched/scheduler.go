package syssched

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ActionType defines the safe allowlist of system-managed scheduled actions (no arbitrary shell).
type ActionType string

const (
	ActionAutoBackup     ActionType = "sys.backup"
	ActionIPListUpdate   ActionType = "obj.iplist_update"
	ActionWANRedial      ActionType = "net.wan_redial"
	ActionServiceRestart ActionType = "sys.service_restart"
	ActionSystemReboot   ActionType = "sys.reboot"
	ActionSystemShutdown ActionType = "sys.shutdown"
)

// CycleType matches iKuai-style intuitive calendar scheduling.
type CycleType string

const (
	CycleOnce    CycleType = "once"
	CycleDaily   CycleType = "daily"
	CycleWeekly  CycleType = "weekly"
	CycleMonthly CycleType = "monthly"
)

// Task defines one persisted system scheduled task.
type Task struct {
	ID                   string     `json:"id"`
	Name                 string     `json:"name"`
	Action               ActionType `json:"action"`
	Target               string     `json:"target,omitempty"` // e.g. wan1 | dns | dhcp | ""
	BuiltIn              bool       `json:"built_in"`
	Disruptive           bool       `json:"disruptive"` // reboot/shutdown/redial/service_restart -> NEVER catch-up
	DisruptiveAuthorized bool       `json:"disruptive_authorized,omitempty"`
	Enabled              bool       `json:"enabled"`
	Cycle                CycleType  `json:"cycle"`                  // once | daily | weekly | monthly
	Date                 string     `json:"date,omitempty"`         // YYYY-MM-DD (for once)
	Weekdays             []int      `json:"weekdays,omitempty"`     // 0=Sun..6=Sat (for weekly)
	DayOfMonth           int        `json:"day_of_month,omitempty"` // 1..28 (for monthly)
	TimeOfDay            string     `json:"time_of_day"`            // "HH:MM" 24-hour
	AllowCatchup         bool       `json:"allow_catchup"`
	Remark               string     `json:"remark,omitempty"`

	// Runtime telemetry
	NextRunAt    string `json:"next_run_at,omitempty"`
	LastRunAt    string `json:"last_run_at,omitempty"`
	LastRunSlot  string `json:"last_run_slot,omitempty"` // YYYY-MM-DD HH:MM dedupe slot
	LastStatus   string `json:"last_status,omitempty"`   // ok | fail | skipped | running
	LastMessage  string `json:"last_message,omitempty"`
	LastDuration int64  `json:"last_duration_ms,omitempty"`
}

// RunRecord persists one execution history item.
type RunRecord struct {
	ID         string     `json:"id"`
	TaskID     string     `json:"task_id"`
	TaskName   string     `json:"task_name"`
	Action     ActionType `json:"action"`
	Target     string     `json:"target,omitempty"`
	Trigger    string     `json:"trigger"` // schedule | manual | catchup
	Status     string     `json:"status"`  // ok | fail | skipped
	Message    string     `json:"message"`
	StartedAt  string     `json:"started_at"`
	FinishedAt string     `json:"finished_at"`
	DurationMs int64      `json:"duration_ms"`
}

type persistedDoc struct {
	Tasks   []Task      `json:"tasks"`
	History []RunRecord `json:"history"`
}

// Executor runs a concrete system action and returns a human-readable summary or error.
type Executor func(ctx context.Context, task Task) (string, error)

// ConflictChecker returns a non-empty reason if a disruptive action must be skipped right now.
type ConflictChecker func(task Task) string

// Manager owns persisted tasks, execution history, per-task mutexes, and schedule matching.
type Manager struct {
	Dir           string
	Exec          Executor
	ConflictCheck ConflictChecker
	OnRunComplete func(task Task, rec RunRecord)
	mu            sync.Mutex
	running       map[string]bool
	timezone      string
}

func NewManager(dir string) *Manager {
	return &Manager{
		Dir:      dir,
		running:  make(map[string]bool),
		timezone: "Asia/Shanghai",
	}
}

func (m *Manager) SetTimezone(tz string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if strings.TrimSpace(tz) != "" {
		m.timezone = strings.TrimSpace(tz)
	}
}

func (m *Manager) location() *time.Location {
	tz := m.timezone
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	if loc, err := time.LoadLocation(tz); err == nil {
		return loc
	}
	return time.Local
}

func (m *Manager) filePath() string {
	return filepath.Join(m.Dir, "sys_schedules.json")
}

// IsDisruptiveAction returns true for actions that disrupt connectivity or power.
func IsDisruptiveAction(a ActionType) bool {
	switch a {
	case ActionWANRedial, ActionServiceRestart, ActionSystemReboot, ActionSystemShutdown:
		return true
	default:
		return false
	}
}

func isValidAction(a ActionType) bool {
	switch a {
	case ActionAutoBackup, ActionIPListUpdate, ActionWANRedial, ActionServiceRestart, ActionSystemReboot, ActionSystemShutdown:
		return true
	default:
		return false
	}
}

// DefaultTasks seeds the two built-in safe maintenance tasks.
func DefaultTasks() []Task {
	return []Task{
		{
			ID:           "builtin-auto-backup",
			Name:         "系统配置自动备份",
			Action:       ActionAutoBackup,
			BuiltIn:      true,
			Disruptive:   false,
			Enabled:      true,
			Cycle:        CycleDaily,
			TimeOfDay:    "03:00",
			AllowCatchup: true,
			Remark:       "每日自动备份基础系统配置，保留最近 7 份",
		},
		{
			ID:           "builtin-iplist-update",
			Name:         "国内 IP 地址库更新",
			Action:       ActionIPListUpdate,
			BuiltIn:      true,
			Disruptive:   false,
			Enabled:      true,
			Cycle:        CycleWeekly,
			Weekdays:     []int{0}, // Sunday
			TimeOfDay:    "04:00",
			AllowCatchup: true,
			Remark:       "每周更新国内 IP 地址库并校验生效",
		},
	}
}

func (m *Manager) loadUnlocked() persistedDoc {
	b, err := os.ReadFile(m.filePath())
	if err != nil {
		return persistedDoc{Tasks: DefaultTasks(), History: []RunRecord{}}
	}
	var doc persistedDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return persistedDoc{Tasks: DefaultTasks(), History: []RunRecord{}}
	}
	if len(doc.Tasks) == 0 {
		doc.Tasks = DefaultTasks()
	}
	for i := range doc.Tasks {
		if IsDisruptiveAction(doc.Tasks[i].Action) && !doc.Tasks[i].DisruptiveAuthorized {
			doc.Tasks[i].Enabled = false
		}
	}
	if doc.History == nil {
		doc.History = []RunRecord{}
	}
	return doc
}

func (m *Manager) saveUnlocked(doc persistedDoc) error {
	if err := os.MkdirAll(m.Dir, 0o750); err != nil {
		return err
	}
	if len(doc.History) > 100 {
		doc.History = doc.History[:100]
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.filePath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.filePath())
}

func parseTimeOfDay(tod string) (hour, minute int, err error) {
	parts := strings.Split(strings.TrimSpace(tod), ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("时间格式须为 HH:MM")
	}
	var h, min int
	if _, err := fmt.Sscanf(parts[0], "%d", &h); err != nil || h < 0 || h > 23 {
		return 0, 0, fmt.Errorf("小时必须在 00～23 之间")
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &min); err != nil || min < 0 || min > 59 {
		return 0, 0, fmt.Errorf("分钟必须在 00～59 之间")
	}
	return h, min, nil
}

// ComputeNextRun calculates the next scheduled execution time strictly after now in loc.
func ComputeNextRun(t Task, now time.Time, loc *time.Location) (time.Time, bool) {
	if !t.Enabled {
		return time.Time{}, false
	}
	h, min, err := parseTimeOfDay(t.TimeOfDay)
	if err != nil {
		return time.Time{}, false
	}
	cur := now.In(loc)

	switch t.Cycle {
	case CycleOnce:
		d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(t.Date), loc)
		if err != nil {
			return time.Time{}, false
		}
		target := time.Date(d.Year(), d.Month(), d.Day(), h, min, 0, 0, loc)
		if !target.After(cur) {
			return time.Time{}, false
		}
		return target, true

	case CycleDaily:
		cand := time.Date(cur.Year(), cur.Month(), cur.Day(), h, min, 0, 0, loc)
		if !cand.After(cur) {
			cand = cand.AddDate(0, 0, 1)
		}
		return cand, true

	case CycleWeekly:
		if len(t.Weekdays) == 0 {
			return time.Time{}, false
		}
		daySet := map[int]bool{}
		for _, wd := range t.Weekdays {
			if wd >= 0 && wd <= 6 {
				daySet[wd] = true
			}
		}
		if len(daySet) == 0 {
			return time.Time{}, false
		}
		for offset := 0; offset <= 7; offset++ {
			cand := time.Date(cur.Year(), cur.Month(), cur.Day()+offset, h, min, 0, 0, loc)
			if daySet[int(cand.Weekday())] && cand.After(cur) {
				return cand, true
			}
		}
		return time.Time{}, false

	case CycleMonthly:
		dom := t.DayOfMonth
		if dom < 1 || dom > 28 {
			dom = 1
		}
		cand := time.Date(cur.Year(), cur.Month(), dom, h, min, 0, 0, loc)
		if !cand.After(cur) {
			cand = time.Date(cur.Year(), cur.Month()+1, dom, h, min, 0, 0, loc)
		}
		return cand, true

	default:
		return time.Time{}, false
	}
}

func (m *Manager) populateNextRuns(tasks []Task, now time.Time) []Task {
	loc := m.location()
	out := make([]Task, len(tasks))
	for i, t := range tasks {
		if next, ok := ComputeNextRun(t, now, loc); ok {
			t.NextRunAt = next.Format("2006-01-02 15:04")
		} else {
			t.NextRunAt = ""
		}
		if m.running[t.ID] {
			t.LastStatus = "running"
		}
		out[i] = t
	}
	return out
}

// List returns all tasks (with computed next_run_at) and execution history.
func (m *Manager) List() ([]Task, []RunRecord) {
	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadUnlocked()
	return m.populateNextRuns(doc.Tasks, time.Now()), append([]RunRecord(nil), doc.History...)
}

// Save creates or updates one scheduled task with strict validation.
func (m *Manager) Save(in Task, authorizeDisruptive bool) (Task, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return Task{}, fmt.Errorf("任务名称不能为空")
	}
	if !isValidAction(in.Action) {
		return Task{}, fmt.Errorf("不支持的任务动作类型: %q", in.Action)
	}
	h, min, err := parseTimeOfDay(in.TimeOfDay)
	if err != nil {
		return Task{}, err
	}
	in.TimeOfDay = fmt.Sprintf("%02d:%02d", h, min)
	in.Target = strings.TrimSpace(in.Target)
	in.Remark = strings.TrimSpace(in.Remark)

	switch in.Cycle {
	case CycleOnce:
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(in.Date)); err != nil {
			return Task{}, fmt.Errorf("单次任务必须指定有效日期（YYYY-MM-DD）")
		}
	case CycleDaily:
		// valid
	case CycleWeekly:
		clean := make([]int, 0, len(in.Weekdays))
		seen := map[int]bool{}
		for _, wd := range in.Weekdays {
			if wd >= 0 && wd <= 6 && !seen[wd] {
				seen[wd] = true
				clean = append(clean, wd)
			}
		}
		sort.Ints(clean)
		if len(clean) == 0 {
			return Task{}, fmt.Errorf("每周任务至少选择一个星期")
		}
		in.Weekdays = clean
	case CycleMonthly:
		if in.DayOfMonth < 1 || in.DayOfMonth > 28 {
			return Task{}, fmt.Errorf("每月执行日期须在 1～28 日之间")
		}
	default:
		return Task{}, fmt.Errorf("不支持的执行周期: %q", in.Cycle)
	}

	// Enforce safety boundary: disruptive actions NEVER catch up!
	in.Disruptive = IsDisruptiveAction(in.Action)
	in.DisruptiveAuthorized = in.Disruptive && authorizeDisruptive
	if in.Disruptive && !authorizeDisruptive {
		return Task{}, fmt.Errorf("中断性任务需要超级管理员重新认证")
	}
	if in.Disruptive {
		in.AllowCatchup = false
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadUnlocked()

	updated := false
	for i := range doc.Tasks {
		if doc.Tasks[i].ID == in.ID && in.ID != "" {
			if IsDisruptiveAction(doc.Tasks[i].Action) && !authorizeDisruptive {
				return Task{}, fmt.Errorf("中断性任务需要超级管理员重新认证")
			}
			in.BuiltIn = doc.Tasks[i].BuiltIn
			if in.BuiltIn {
				in.Action = doc.Tasks[i].Action // built-in task action is immutable
				in.Disruptive = IsDisruptiveAction(in.Action)
				in.DisruptiveAuthorized = in.Disruptive && authorizeDisruptive
			}
			in.LastRunAt = doc.Tasks[i].LastRunAt
			in.LastRunSlot = doc.Tasks[i].LastRunSlot
			in.LastStatus = doc.Tasks[i].LastStatus
			in.LastMessage = doc.Tasks[i].LastMessage
			in.LastDuration = doc.Tasks[i].LastDuration
			doc.Tasks[i] = in
			updated = true
			break
		}
	}
	if !updated {
		if in.ID == "" {
			in.ID = fmt.Sprintf("sched-%d", time.Now().UnixNano())
		}
		in.BuiltIn = false
		doc.Tasks = append(doc.Tasks, in)
	}
	if err := m.saveUnlocked(doc); err != nil {
		return Task{}, err
	}
	enriched := m.populateNextRuns([]Task{in}, time.Now())
	return enriched[0], nil
}

// Delete removes a non-built-in scheduled task.
func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadUnlocked()
	next := make([]Task, 0, len(doc.Tasks))
	found := false
	for _, t := range doc.Tasks {
		if t.ID == id {
			if t.BuiltIn {
				return fmt.Errorf("系统内置任务不可删除，可按需停用或调整周期")
			}
			found = true
			continue
		}
		next = append(next, t)
	}
	if !found {
		return fmt.Errorf("未找到计划任务 %q", id)
	}
	doc.Tasks = next
	return m.saveUnlocked(doc)
}

// RunTask executes one task with per-task reentrancy lock, conflict pre-check, and history persistence.
func (m *Manager) RunTask(ctx context.Context, id, trigger, slot string, authorizeDisruptive bool) (RunRecord, error) {
	m.mu.Lock()
	doc := m.loadUnlocked()
	var target *Task
	for i := range doc.Tasks {
		if doc.Tasks[i].ID == id {
			cp := doc.Tasks[i]
			target = &cp
			break
		}
	}
	if target == nil {
		m.mu.Unlock()
		return RunRecord{}, fmt.Errorf("未找到计划任务 %q", id)
	}
	if IsDisruptiveAction(target.Action) && (!target.DisruptiveAuthorized || (trigger == "manual" && !authorizeDisruptive)) {
		m.mu.Unlock()
		return RunRecord{}, fmt.Errorf("中断性任务需要超级管理员重新认证")
	}
	if trigger == "schedule" && (!target.Enabled || target.LastRunSlot == slot) {
		m.mu.Unlock()
		return RunRecord{}, fmt.Errorf("任务已停用或当前时段已执行")
	}
	target.Disruptive = IsDisruptiveAction(target.Action)
	if m.running[id] {
		m.mu.Unlock()
		return RunRecord{}, fmt.Errorf("任务「%s」正在执行中，已防重入拦截", target.Name)
	}
	m.running[id] = true
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		delete(m.running, id)
		m.mu.Unlock()
	}()

	started := time.Now()
	rec := RunRecord{
		ID:        fmt.Sprintf("run-%d", started.UnixNano()),
		TaskID:    target.ID,
		TaskName:  target.Name,
		Action:    target.Action,
		Target:    target.Target,
		Trigger:   trigger,
		StartedAt: started.UTC().Format(time.RFC3339),
	}

	if target.Disruptive && m.ConflictCheck != nil {
		if reason := strings.TrimSpace(m.ConflictCheck(*target)); reason != "" {
			rec.Status = "skipped"
			rec.Message = "冲突预检跳过：" + reason
			rec.FinishedAt = time.Now().UTC().Format(time.RFC3339)
			rec.DurationMs = time.Since(started).Milliseconds()
			m.recordRun(*target, rec, slot)
			return rec, nil
		}
	}

	var execErr error
	if m.Exec == nil {
		execErr = fmt.Errorf("未注册系统任务执行器")
	} else {
		msg, err := m.Exec(ctx, *target)
		if err != nil {
			execErr = err
			rec.Status = "fail"
			rec.Message = err.Error()
		} else {
			rec.Status = "ok"
			rec.Message = msg
		}
	}
	finished := time.Now()
	rec.FinishedAt = finished.UTC().Format(time.RFC3339)
	rec.DurationMs = finished.Sub(started).Milliseconds()
	m.recordRun(*target, rec, slot)

	if m.OnRunComplete != nil {
		m.OnRunComplete(*target, rec)
	}
	return rec, execErr
}

func (m *Manager) recordRun(task Task, rec RunRecord, slot string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadUnlocked()
	for i := range doc.Tasks {
		if doc.Tasks[i].ID == task.ID {
			doc.Tasks[i].LastRunAt = rec.FinishedAt
			doc.Tasks[i].LastStatus = rec.Status
			doc.Tasks[i].LastMessage = rec.Message
			doc.Tasks[i].LastDuration = rec.DurationMs
			if slot != "" {
				doc.Tasks[i].LastRunSlot = slot
			}
			// Disable one-shot tasks after running
			if doc.Tasks[i].Cycle == CycleOnce && rec.Trigger == "schedule" {
				doc.Tasks[i].Enabled = false
			}
			break
		}
	}
	doc.History = append([]RunRecord{rec}, doc.History...)
	_ = m.saveUnlocked(doc)
}

func matchesMinute(t Task, now time.Time) bool {
	h, min, err := parseTimeOfDay(t.TimeOfDay)
	if err != nil || now.Hour() != h || now.Minute() != min {
		return false
	}
	switch t.Cycle {
	case CycleOnce:
		return now.Format("2006-01-02") == strings.TrimSpace(t.Date)
	case CycleDaily:
		return true
	case CycleWeekly:
		wd := int(now.Weekday())
		for _, d := range t.Weekdays {
			if d == wd {
				return true
			}
		}
		return false
	case CycleMonthly:
		return now.Day() == t.DayOfMonth
	default:
		return false
	}
}

// TickDue checks all enabled tasks against now (in configured timezone) and triggers due tasks once per minute slot.
func (m *Manager) TickDue(ctx context.Context, now time.Time) []RunRecord {
	loc := m.location()
	localNow := now.In(loc)
	slot := localNow.Format("2006-01-02 15:04")

	m.mu.Lock()
	doc := m.loadUnlocked()
	var due []Task
	for _, t := range doc.Tasks {
		if !t.Enabled || t.LastRunSlot == slot {
			continue
		}
		if matchesMinute(t, localNow) {
			due = append(due, t)
		}
	}
	m.mu.Unlock()

	var results []RunRecord
	for _, t := range due {
		rec, _ := m.RunTask(ctx, t.ID, "schedule", slot, false)
		results = append(results, rec)
	}
	return results
}

// StartLoop runs the 30-second background scheduler ticker honoring ctx cancellation.
func (m *Manager) StartLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			_ = m.TickDue(ctx, now)
		}
	}
}

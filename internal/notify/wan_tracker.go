package notify

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// WANObservation represents one WAN interface health sample fed into WANStateTracker.
type WANObservation struct {
	WANName   string
	Interface string
	Family    int    // 4 or 6
	State     string // UP | DOWN | UNKNOWN
	Detail    string
}

type wanTrackEntry struct {
	lastState string
	downSince time.Time
}

// WANStateTracker detects real UP<->DOWN transitions and produces upsert-mode
// sys.link notifications so offline->recovery updates the same Telegram message in place.
type WANStateTracker struct {
	mu       sync.Mutex
	entries  map[string]*wanTrackEntry
	deviceID string
}

func NewWANStateTracker(deviceID ...string) *WANStateTracker {
	tracker := &WANStateTracker{entries: make(map[string]*wanTrackEntry)}
	if len(deviceID) > 0 {
		tracker.deviceID = deviceID[0]
	}
	return tracker
}

func formatDurationCN(d time.Duration) string {
	if d < time.Second {
		return "不足 1 秒"
	}
	secs := int(d.Seconds())
	if secs < 60 {
		return fmt.Sprintf("%d 秒", secs)
	}
	mins := secs / 60
	remSec := secs % 60
	if mins < 60 {
		if remSec == 0 {
			return fmt.Sprintf("%d 分钟", mins)
		}
		return fmt.Sprintf("%d 分 %d 秒", mins, remSec)
	}
	hrs := mins / 60
	remMin := mins % 60
	return fmt.Sprintf("%d 小时 %d 分", hrs, remMin)
}

// Observe inspects a batch of WAN observations and returns notification events for real transitions.
func (t *WANStateTracker) Observe(now time.Time, samples []WANObservation) []Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	if now.IsZero() {
		now = time.Now()
	}

	var events []Event
	for _, s := range samples {
		state := strings.ToUpper(strings.TrimSpace(s.State))
		switch state {
		case "HEALTHY":
			state = "UP"
		case "UNHEALTHY":
			state = "DOWN"
		}
		if state != "UP" && state != "DOWN" {
			continue
		}
		fam := s.Family
		if fam != 6 {
			fam = 4
		}
		key := fmt.Sprintf("%s:v%d", strings.TrimSpace(s.WANName), fam)
		logicalKey := fmt.Sprintf("nexvia:link:%s:v%d", strings.ToLower(strings.TrimSpace(s.WANName)), fam)
		if t.deviceID != "" {
			logicalKey = "nexvia:" + t.deviceID + ":" + strings.TrimPrefix(logicalKey, "nexvia:")
		}

		ent, exists := t.entries[key]
		if !exists {
			ent = &wanTrackEntry{lastState: state}
			if state == "DOWN" {
				ent.downSince = now
			}
			t.entries[key] = ent
			// Baseline UP on boot does not alert; initial DOWN alerts immediately.
			if state == "DOWN" {
				detail := fmt.Sprintf("接口：%s", s.Interface)
				if strings.TrimSpace(s.Detail) != "" {
					detail += "；" + strings.TrimSpace(s.Detail)
				}
				events = append(events, Event{
					Category:          "sys.link",
					TaskTitle:         "WAN 线路监控",
					Status:            "fail",
					Headline:          fmt.Sprintf("%s（IPv%d）线路离线", s.WANName, fam),
					Stage:             "检测到链路不可达",
					Detail:            detail,
					Mode:              "upsert",
					LogicalMessageKey: logicalKey,
					OccurredAt:        now.UTC().Format(time.RFC3339Nano),
				})
			}
			continue
		}

		if ent.lastState == state {
			continue
		}
		prev := ent.lastState
		ent.lastState = state

		if prev == "UP" && state == "DOWN" {
			ent.downSince = now
			detail := fmt.Sprintf("接口：%s", s.Interface)
			if strings.TrimSpace(s.Detail) != "" {
				detail += "；" + strings.TrimSpace(s.Detail)
			}
			events = append(events, Event{
				Category:          "sys.link",
				TaskTitle:         "WAN 线路监控",
				Status:            "fail",
				Headline:          fmt.Sprintf("%s（IPv%d）线路离线", s.WANName, fam),
				Stage:             "已触发链路故障切换",
				Detail:            detail,
				Mode:              "upsert",
				LogicalMessageKey: logicalKey,
				OccurredAt:        now.UTC().Format(time.RFC3339Nano),
			})
		} else if prev == "DOWN" && state == "UP" {
			dur := now.Sub(ent.downSince)
			if ent.downSince.IsZero() || dur < 0 {
				dur = 0
			}
			ent.downSince = time.Time{}
			detail := fmt.Sprintf("接口：%s；中断时长：%s", s.Interface, formatDurationCN(dur))
			events = append(events, Event{
				Category:          "sys.link",
				TaskTitle:         "WAN 线路监控",
				Status:            "ok",
				Headline:          fmt.Sprintf("%s（IPv%d）线路已恢复", s.WANName, fam),
				Stage:             "线路连通性检测通过",
				Detail:            detail,
				Verify:            "通过",
				Mode:              "upsert",
				LogicalMessageKey: logicalKey,
				OccurredAt:        now.UTC().Format(time.RFC3339Nano),
			})
		}
	}
	return events
}

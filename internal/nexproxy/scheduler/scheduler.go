package scheduler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

const TokenMaskedSentinel = "***CONFIGURED***"
const TokenClearSentinel = "__CLEAR__"

// ScheduleConfig aligns with upstream scheduler.uc (hourly subscription refresh + ruleset sync + auto apply).
type ScheduleConfig struct {
	SubEnabled        bool `json:"sub_enabled"`
	SubHour           int  `json:"sub_hour"` // 0..23
	SubRunOnBoot      bool `json:"sub_run_on_boot"`
	RuleSetEnabled    bool `json:"ruleset_enabled"`
	RuleSetHour       int  `json:"ruleset_hour"` // 0..23
	AutoApplyOnChange bool `json:"auto_apply_on_change"`
}

// ScheduleState tracks last execution timestamps and outcomes per resource task.
type ScheduleState struct {
	LastSubRunAt      string `json:"last_sub_run_at,omitempty"`
	LastSubResult     string `json:"last_sub_result,omitempty"`
	LastRuleSetRunAt  string `json:"last_ruleset_run_at,omitempty"`
	LastRuleSetResult string `json:"last_ruleset_result,omitempty"`
	LastError         string `json:"last_error,omitempty"`
}

// NotifyConfig aligns with upstream notify.uc (Telegram + optional Webhook with strict outbound and token masking).
type NotifyConfig struct {
	TelegramEnabled  bool   `json:"telegram_enabled"`
	TelegramMode     string `json:"telegram_mode"` // fail_only | all
	TelegramBotToken string `json:"telegram_bot_token,omitempty"`
	TelegramChatID   string `json:"telegram_chat_id,omitempty"`
	LocationName     string `json:"location_name"`
	OutboundMode     string `json:"outbound_mode"` // strict_proxy | direct_wan
	TimeoutSec       int    `json:"timeout_sec"`   // 5..60
	WebhookEnabled   bool   `json:"webhook_enabled"`
	WebhookURL       string `json:"webhook_url,omitempty"`
	LastAttemptAt    string `json:"last_attempt_at,omitempty"`
	LastSent         bool   `json:"last_sent"`
	LastReason       string `json:"last_reason,omitempty"`
}

func DefaultScheduleConfig() ScheduleConfig {
	return ScheduleConfig{
		SubEnabled:        false,
		SubHour:           4,
		SubRunOnBoot:      false,
		RuleSetEnabled:    false,
		RuleSetHour:       5,
		AutoApplyOnChange: false,
	}
}

func DefaultNotifyConfig() NotifyConfig {
	return NotifyConfig{
		TelegramEnabled: false,
		TelegramMode:    "fail_only",
		LocationName:    "NexProxy",
		OutboundMode:    "strict_proxy",
		TimeoutSec:      15,
	}
}

// Manager owns schedule/notify persistence, per-task locking, deduplication, and strict-outbound delivery.
type Manager struct {
	Store           *storage.DomainStore
	TelegramAPIBase string // defaults to https://api.telegram.org (overridable in unit tests)

	mu        sync.Mutex
	taskLocks map[string]*sync.Mutex
	lastSent  map[string]time.Time
}

func NewManager(ds *storage.DomainStore) *Manager {
	return &Manager{
		Store:           ds,
		TelegramAPIBase: "https://api.telegram.org",
		taskLocks:       map[string]*sync.Mutex{},
		lastSent:        map[string]time.Time{},
	}
}

func (m *Manager) GetSchedule() (ScheduleConfig, ScheduleState) {
	cfg := DefaultScheduleConfig()
	var st ScheduleState
	if m.Store != nil {
		_, _ = m.Store.Load("schedule", &cfg)
		_, _ = m.Store.Load("schedule_state", &st)
	}
	return cfg, st
}

func (m *Manager) SaveSchedule(cfg ScheduleConfig) (ScheduleConfig, error) {
	if cfg.SubHour < 0 || cfg.SubHour > 23 {
		cfg.SubHour = 4
	}
	if cfg.RuleSetHour < 0 || cfg.RuleSetHour > 23 {
		cfg.RuleSetHour = 5
	}
	if err := m.Store.Save("schedule", cfg); err != nil {
		return ScheduleConfig{}, err
	}
	return cfg, nil
}

// RunTaskLocked executes one named task under a non-blocking per-task lock and records telemetry.
func (m *Manager) RunTaskLocked(taskType string, fn func() (string, error)) (ScheduleState, error) {
	m.mu.Lock()
	lk, ok := m.taskLocks[taskType]
	if !ok {
		lk = &sync.Mutex{}
		m.taskLocks[taskType] = lk
	}
	m.mu.Unlock()

	if !lk.TryLock() {
		_, st := m.GetSchedule()
		return st, fmt.Errorf("task %s is already running", taskType)
	}
	defer lk.Unlock()

	summary, runErr := fn()
	now := time.Now().UTC().Format(time.RFC3339)

	_, st := m.GetSchedule()
	if taskType == "subscription.refresh" {
		st.LastSubRunAt = now
		if runErr != nil {
			st.LastSubResult = "error"
			st.LastError = runErr.Error()
		} else {
			st.LastSubResult = summary
			st.LastError = ""
		}
	} else if taskType == "ruleset.sync" {
		st.LastRuleSetRunAt = now
		if runErr != nil {
			st.LastRuleSetResult = "error"
			st.LastError = runErr.Error()
		} else {
			st.LastRuleSetResult = summary
			st.LastError = ""
		}
	}
	_ = m.Store.Save("schedule_state", st)
	return st, runErr
}

func (m *Manager) loadNotifyRaw() NotifyConfig {
	cfg := DefaultNotifyConfig()
	if m.Store != nil {
		_, _ = m.Store.Load("notify", &cfg)
	}
	return cfg
}

func (m *Manager) GetNotifyMasked() NotifyConfig {
	cfg := m.loadNotifyRaw()
	if cfg.TelegramBotToken != "" {
		cfg.TelegramBotToken = TokenMaskedSentinel
	}
	return cfg
}

func (m *Manager) SaveNotify(in NotifyConfig) (NotifyConfig, error) {
	prev := m.loadNotifyRaw()
	if in.TelegramMode != "all" {
		in.TelegramMode = "fail_only"
	}
	if in.OutboundMode != "direct_wan" {
		in.OutboundMode = "strict_proxy"
	}
	if in.TimeoutSec < 5 {
		in.TimeoutSec = 5
	} else if in.TimeoutSec > 60 {
		in.TimeoutSec = 60
	}
	if strings.TrimSpace(in.LocationName) == "" {
		in.LocationName = "NexProxy"
	}
	in.TelegramBotToken = strings.TrimSpace(in.TelegramBotToken)
	switch in.TelegramBotToken {
	case TokenMaskedSentinel:
		in.TelegramBotToken = prev.TelegramBotToken
	case TokenClearSentinel:
		in.TelegramBotToken = ""
	}
	in.TelegramChatID = strings.TrimSpace(in.TelegramChatID)
	in.WebhookURL = strings.TrimSpace(in.WebhookURL)
	in.LastAttemptAt = prev.LastAttemptAt
	in.LastSent = prev.LastSent
	in.LastReason = prev.LastReason

	if err := m.Store.Save("notify", in); err != nil {
		return NotifyConfig{}, err
	}
	return m.GetNotifyMasked(), nil
}

func redactToken(s, token string) string {
	if token == "" {
		return s
	}
	return strings.ReplaceAll(s, token, "***")
}

// SendNotification dispatches to enabled channels over strict outbound isolation, redacting secrets in errors.
func (m *Manager) SendNotification(ctx context.Context, key, title, body, proxyURL string, isTest bool) (bool, string) {
	cfg := m.loadNotifyRaw()
	if !cfg.TelegramEnabled && !cfg.WebhookEnabled {
		return false, "no notification channel enabled"
	}
	if !isTest && key != "" {
		m.mu.Lock()
		if last, ok := m.lastSent[key]; ok && time.Since(last) < 60*time.Second {
			m.mu.Unlock()
			return false, "deduplicated within 60s window"
		}
		m.mu.Unlock()
	}

	if strings.TrimSpace(proxyURL) == "" && cfg.OutboundMode == "strict_proxy" {
		proxyURL = "http://127.0.0.1:7890"
	}
	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     cfg.OutboundMode,
		ProxyURL: proxyURL,
	}, time.Duration(cfg.TimeoutSec)*time.Second)
	if err != nil {
		reason := fmt.Sprintf("outbound %s unavailable: %v", cfg.OutboundMode, err)
		m.recordNotifyState(false, reason)
		return false, reason
	}

	var errs []string
	sentAny := false

	if cfg.TelegramEnabled {
		if cfg.TelegramBotToken == "" || cfg.TelegramChatID == "" {
			errs = append(errs, "telegram bot_token or chat_id missing")
		} else {
			base := strings.TrimRight(m.TelegramAPIBase, "/")
			endpoint := fmt.Sprintf("%s/bot%s/sendMessage", base, cfg.TelegramBotToken)
			payload, _ := json.Marshal(map[string]any{
				"chat_id": cfg.TelegramChatID,
				"text":    fmt.Sprintf("[%s] %s\n%s", cfg.LocationName, title, body),
			})
			req, rErr := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
			if rErr != nil {
				errs = append(errs, redactToken(rErr.Error(), cfg.TelegramBotToken))
			} else {
				req.Header.Set("Content-Type", "application/json")
				resp, dErr := client.Do(req)
				if dErr != nil {
					errs = append(errs, redactToken(dErr.Error(), cfg.TelegramBotToken))
				} else {
					_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
					_ = resp.Body.Close()
					if resp.StatusCode >= 200 && resp.StatusCode < 300 {
						sentAny = true
					} else {
						errs = append(errs, fmt.Sprintf("telegram HTTP %d", resp.StatusCode))
					}
				}
			}
		}
	}

	if cfg.WebhookEnabled && cfg.WebhookURL != "" {
		payload, _ := json.Marshal(map[string]any{
			"source":  cfg.LocationName,
			"title":   title,
			"message": body,
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
		req, rErr := http.NewRequestWithContext(ctx, http.MethodPost, cfg.WebhookURL, bytes.NewReader(payload))
		if rErr != nil {
			errs = append(errs, rErr.Error())
		} else {
			req.Header.Set("Content-Type", "application/json")
			resp, dErr := client.Do(req)
			if dErr != nil {
				errs = append(errs, dErr.Error())
			} else {
				_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
				_ = resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					sentAny = true
				} else {
					errs = append(errs, fmt.Sprintf("webhook HTTP %d", resp.StatusCode))
				}
			}
		}
	}

	if sentAny && key != "" {
		m.mu.Lock()
		m.lastSent[key] = time.Now()
		m.mu.Unlock()
	}

	reason := "ok"
	if len(errs) > 0 {
		reason = strings.Join(errs, "; ")
	}
	m.recordNotifyState(sentAny, reason)
	return sentAny, reason
}

func (m *Manager) recordNotifyState(sent bool, reason string) {
	cfg := m.loadNotifyRaw()
	cfg.LastAttemptAt = time.Now().UTC().Format(time.RFC3339)
	cfg.LastSent = sent
	cfg.LastReason = reason
	_ = m.Store.Save("notify", cfg)
}

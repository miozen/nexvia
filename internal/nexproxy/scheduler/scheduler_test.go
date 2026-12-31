package scheduler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestNotifyTokenMaskingAndStrictOutboundDelivery(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))

	// Save Telegram config with secret token -> verify masked on read & preserved on sentinel save
	saved, err := mgr.SaveNotify(NotifyConfig{
		TelegramEnabled:  true,
		TelegramMode:     "all",
		TelegramBotToken: "123456:SECRET_TOKEN_XYZ",
		TelegramChatID:   "999888",
		LocationName:     "NexProxy-Lab",
		OutboundMode:     "direct_wan",
		TimeoutSec:       10,
	})
	if err != nil {
		t.Fatalf("SaveNotify failed: %v", err)
	}
	if saved.TelegramBotToken != TokenMaskedSentinel {
		t.Fatalf("expected masked token, got %q", saved.TelegramBotToken)
	}

	// Update chat ID with sentinel token -> real token must stay intact
	saved.TelegramChatID = "777666"
	if _, err := mgr.SaveNotify(saved); err != nil {
		t.Fatalf("SaveNotify sentinel update failed: %v", err)
	}

	// Mock Telegram API server
	var hitPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	mgr.TelegramAPIBase = srv.URL

	ok, reason := mgr.SendNotification(context.Background(), "test", "测试标题", "测试内容", "", true)
	if !ok || reason != "ok" {
		t.Fatalf("expected Telegram test delivery ok, got ok=%v reason=%s", ok, reason)
	}
	if !strings.Contains(hitPath, "123456:SECRET_TOKEN_XYZ") {
		t.Fatalf("expected preserved real token in request path, got %q", hitPath)
	}

	// Switch to strict_proxy with dead proxy -> must fail closed and redact secret token
	saved.OutboundMode = "strict_proxy"
	_, _ = mgr.SaveNotify(saved)
	ok2, reason2 := mgr.SendNotification(context.Background(), "test2", "测试", "内容", "http://127.0.0.1:1", true)
	if ok2 || strings.Contains(reason2, "SECRET_TOKEN_XYZ") {
		t.Fatalf("expected strict_proxy fail-closed with token redacted, got ok=%v reason=%s", ok2, reason2)
	}
}

func TestSchedulePersistenceAndTaskExecution(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))

	cfg, err := mgr.SaveSchedule(ScheduleConfig{
		SubEnabled:        true,
		SubHour:           3,
		SubRunOnBoot:      true,
		RuleSetEnabled:    true,
		RuleSetHour:       4,
		AutoApplyOnChange: true,
	})
	if err != nil || cfg.SubHour != 3 || cfg.RuleSetHour != 4 {
		t.Fatalf("SaveSchedule failed: %+v err=%v", cfg, err)
	}

	st, err := mgr.RunTaskLocked("subscription.refresh", func() (string, error) {
		return "refreshed 2 subscriptions", nil
	})
	if err != nil || st.LastSubResult != "refreshed 2 subscriptions" {
		t.Fatalf("RunTaskLocked failed: %+v err=%v", st, err)
	}
}

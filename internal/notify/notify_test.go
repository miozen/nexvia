package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFormatHTMLMatchesReferenceLayout(t *testing.T) {
	txt := FormatHTML("Home", Event{
		Category:   "proxy.ruleset",
		TaskTitle:  "规则集同步任务",
		Status:     "ok",
		Headline:   "规则集同步完成",
		ItemsTitle: "更新清单",
		Items:      []string{"geosite-geolocation-!cn", "geosite-cn"},
		AutoApply:  "成功",
		Stage:      "稳定运行验证成功",
		Detail:     "候选配置已生成、检查并应用，运行稳定性验证已通过。",
		Verify:     "通过，3/3",
		OccurredAt: "2027-01-01 20:40:00",
	})

	for _, want := range []string{
		"<b>[Home] 规则集同步任务</b>",
		"✅ 规则集同步完成",
		"━━━━━━━━━━━━━━━━━━",
		"📝 更新清单:",
		"🔹 <code>geosite-geolocation-!cn</code>",
		"♻️ 自动应用：成功",
		"📍 执行阶段：稳定运行验证成功",
		"🛡️ 运行验证：通过，3/3",
	} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %q in formatted HTML:\n%s", want, txt)
		}
	}
}

func TestNexBotDispatchCreateUpsertAndErrors(t *testing.T) {
	var gotAuth, gotService, gotIdem string
	var gotBody map[string]any
	respCode := http.StatusAccepted

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/gw/v1/messages/dispatch" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		gotService = r.Header.Get("X-NexBot-Service")
		gotIdem = r.Header.Get("Idempotency-Key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(respCode)
		if respCode == http.StatusAccepted {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"jobId": "job_01TEST", "status": "pending", "replayed": false},
			})
		} else {
			_, _ = w.Write([]byte(`{"error":"ROUTE_NOT_READY"}`))
		}
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.DeviceName = "Home"
	cfg.NexBotEnabled = true
	cfg.NexBotBaseURL = srv.URL
	cfg.NexBotAPIToken = "secret-nexbot-token-123"
	cfg.NexBotRouteKey = "nexvia.status"

	res := Send(context.Background(), cfg, Event{
		Category:          "sys.link",
		TaskTitle:         "WAN 线路监控",
		Status:            "ok",
		Headline:          "WAN1 线路已恢复",
		Mode:              "upsert",
		LogicalMessageKey: "nexvia:link:wan1",
		IdempotencyKey:    "nexvia-wan1-up-1",
	}, "")

	if !res.Sent || res.JobID != "job_01TEST" || res.Channel != "nexbot" {
		t.Fatalf("expected NexBot delivery success, got %+v", res)
	}
	if gotAuth != "Bearer secret-nexbot-token-123" || gotService != "nexvia" || gotIdem != "nexvia-wan1-up-1" {
		t.Fatalf("unexpected headers: auth=%q service=%q idem=%q", gotAuth, gotService, gotIdem)
	}
	if gotBody["mode"] != "upsert" || gotBody["logicalMessageKey"] != "nexvia:link:wan1" || gotBody["routeKey"] != "nexvia.status" {
		t.Fatalf("unexpected body: %+v", gotBody)
	}

	// Verify 422 ROUTE_NOT_READY Chinese error translation & token redaction
	respCode = http.StatusUnprocessableEntity
	resErr := Send(context.Background(), cfg, Event{Category: "test", TaskTitle: "测试", Headline: "测试", Force: true}, "")
	if resErr.Sent || !strings.Contains(resErr.Reason, "422") || strings.Contains(resErr.Reason, "secret-nexbot-token-123") {
		t.Fatalf("unexpected 422 error result: %+v", resErr)
	}
}

func TestConfigMaskAndMergeAndEventPolicy(t *testing.T) {
	prev := DefaultConfig()
	prev.NexBotAPIToken = "tok-abc"
	prev.TelegramBotToken = "tg-xyz"

	masked := prev.MaskSecrets()
	if masked.NexBotAPIToken != TokenMaskedSentinel || masked.TelegramBotToken != TokenMaskedSentinel {
		t.Fatalf("expected tokens masked, got %+v", masked)
	}

	// Keep NexBot token, clear Telegram token
	in := masked
	in.TelegramBotToken = TokenClearSentinel
	merged := Normalize(in, prev)
	if merged.NexBotAPIToken != "tok-abc" || merged.TelegramBotToken != "" {
		t.Fatalf("unexpected secret merge: %+v", merged)
	}

	// Event policy check: fail_only drops ok, allows fail
	merged.ProxySubMode = "fail_only"
	if merged.ShouldSend(Event{Category: "proxy.sub", Status: "ok"}) {
		t.Fatalf("fail_only should skip ok event")
	}
	if !merged.ShouldSend(Event{Category: "proxy.sub", Status: "fail"}) {
		t.Fatalf("fail_only should allow fail event")
	}
}

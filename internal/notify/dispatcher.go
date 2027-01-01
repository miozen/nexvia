package notify

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
)

// DispatchResult reports the outcome of a unified notification delivery attempt.
type DispatchResult struct {
	Sent      bool   `json:"sent"`
	Accepted  bool   `json:"accepted,omitempty"`
	Skipped   bool   `json:"skipped,omitempty"`
	Channel   string `json:"channel,omitempty"`
	JobID     string `json:"job_id,omitempty"`
	Replayed  bool   `json:"replayed,omitempty"`
	Reason    string `json:"reason"`
	AttemptAt string `json:"attempt_at"`
}

// boundDirectDialer rejects routes into the TUN and binds the socket to the
// authorized native interface before connect. WAN/public and local/LAN destinations
// are distinguished by the caller-supplied interface classification.
func boundDirectDialer(interfaces map[string]bool) *net.Dialer {
	return &net.Dialer{Timeout: 15 * time.Second, ControlContext: func(ctx context.Context, network, address string, raw syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		ip, err := netip.ParseAddr(host)
		if err != nil {
			return err
		}
		if ip.IsLoopback() {
			return nil
		}
		family := "-6"
		if ip.Is4() {
			family = "-4"
		}
		output, err := exec.CommandContext(ctx, "ip", family, "-j", "route", "get", ip.String()).Output()
		if err != nil {
			return fmt.Errorf("direct_wan route lookup failed: %w", err)
		}
		var routes []struct {
			Dev string `json:"dev"`
		}
		if json.Unmarshal(output, &routes) != nil || len(routes) == 0 {
			return fmt.Errorf("direct_wan route unavailable")
		}
		dev := routes[0].Dev
		wan, allowed := interfaces[dev]
		if !allowed || (!wan && !ip.IsPrivate() && !ip.IsLinkLocalUnicast()) {
			return fmt.Errorf("direct_wan refused non-native route %q", dev)
		}
		var bindErr error
		if err := raw.Control(func(fd uintptr) { bindErr = unix.SetsockoptString(int(fd), unix.SOL_SOCKET, unix.SO_BINDTODEVICE, dev) }); err != nil {
			return err
		}
		return bindErr
	}}
}

func redactSecret(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "***")
}

// Send delivers an Event according to Config (primary NexBot gateway, optional direct Telegram & Webhook)
// strictly respecting outbound isolation (direct_wan or strict_proxy, no silent fallback).
func Send(ctx context.Context, cfg Config, ev Event, explicitProxyURL string, directInterfaces ...map[string]bool) DispatchResult {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	if ev.OccurredAt == "" {
		ev.OccurredAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if !cfg.ShouldSend(ev) {
		return DispatchResult{
			Sent:      false,
			Skipped:   true,
			Reason:    "事件策略未开启，已跳过投递",
			AttemptAt: nowStr,
		}
	}
	if !cfg.NexBotEnabled && !cfg.TelegramEnabled && !cfg.WebhookEnabled {
		return DispatchResult{
			Sent:      false,
			Reason:    "未启用任何外部通知渠道（请先开启 NexBot 网关、Telegram 直连或 Webhook）",
			AttemptAt: nowStr,
		}
	}

	proxyURL := strings.TrimSpace(explicitProxyURL)
	if cfg.OutboundMode == "strict_proxy" && proxyURL == "" {
		return DispatchResult{Reason: "严格代理出站缺少经过核验的代理端点", AttemptAt: nowStr}
	}
	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	if timeout < 5*time.Second {
		timeout = 15 * time.Second
	}
	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     cfg.OutboundMode,
		ProxyURL: proxyURL,
	}, timeout)
	if err != nil {
		return DispatchResult{
			Sent:      false,
			Reason:    fmt.Sprintf("通知出站（%s）不可用：%v", cfg.OutboundMode, err),
			AttemptAt: nowStr,
		}
	}

	if cfg.OutboundMode == "direct_wan" && len(directInterfaces) > 0 {
		transport := client.Transport.(*http.Transport)
		transport.DialContext = boundDirectDialer(directInterfaces[0]).DialContext
	}

	htmlText := FormatHTML(cfg.DeviceName, ev)
	var channels []string
	var errs []string
	var jobID string
	var replayed bool
	var accepted bool

	// 1. Primary: NexBot Gateway (/api/gw/v1/messages/dispatch)
	if cfg.NexBotEnabled {
		jid, rep, delivered, nErr := sendViaNexBot(ctx, client, cfg, ev, htmlText)
		if nErr != nil {
			errs = append(errs, "NexBot: "+redactSecret(nErr.Error(), cfg.NexBotAPIToken))
		} else {
			accepted = true
			if delivered {
				channels = append(channels, "nexbot")
			}
			jobID = jid
			replayed = rep
		}
	}

	// 2. Direct Telegram Bot API (retained optional)
	if cfg.TelegramEnabled {
		if tErr := sendViaTelegramDirect(ctx, client, cfg, htmlText); tErr != nil {
			errs = append(errs, "Telegram 直连: "+redactSecret(tErr.Error(), cfg.TelegramBotToken))
		} else {
			channels = append(channels, "telegram_direct")
		}
	}

	// 3. Generic Webhook (optional)
	if cfg.WebhookEnabled {
		if wErr := sendViaWebhook(ctx, client, cfg, ev, htmlText); wErr != nil {
			errs = append(errs, "Webhook: "+redactSecret(wErr.Error(), cfg.WebhookURL))
		} else {
			channels = append(channels, "webhook")
		}
	}

	if len(channels) > 0 || accepted {
		channel := strings.Join(channels, ",")
		if accepted && channel == "" {
			channel = "nexbot"
		}
		reason := "已送达"
		if jobID != "" {
			if len(channels) == 0 {
				reason = fmt.Sprintf("网关已接受，等待实际投递（任务号 %s）", jobID)
			} else {
				reason = fmt.Sprintf("存在已送达渠道（网关任务号 %s）", jobID)
			}
		}
		if len(errs) > 0 {
			reason += "；部分渠道失败：" + strings.Join(errs, "；")
		}
		return DispatchResult{
			Sent:      len(channels) > 0,
			Accepted:  accepted,
			Channel:   channel,
			JobID:     jobID,
			Replayed:  replayed,
			Reason:    reason,
			AttemptAt: nowStr,
		}
	}

	return DispatchResult{
		Sent:      false,
		Reason:    strings.Join(errs, "；"),
		AttemptAt: nowStr,
	}
}

func sendViaNexBot(ctx context.Context, client *http.Client, cfg Config, ev Event, htmlText string) (jobID string, replayed bool, delivered bool, err error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.NexBotBaseURL), "/")
	if baseURL == "" {
		return "", false, false, fmt.Errorf("未配置 NexBot 网关地址")
	}
	u, uErr := url.Parse(baseURL)
	if uErr != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", false, false, fmt.Errorf("NexBot 网关地址格式无效")
	}
	token := strings.TrimSpace(cfg.NexBotAPIToken)
	if token == "" {
		return "", false, false, fmt.Errorf("未配置 NexBot 应用令牌（API Token）")
	}
	serviceKey := strings.TrimSpace(cfg.NexBotService)
	if serviceKey == "" {
		serviceKey = "nexvia"
	}
	routeKey := strings.TrimSpace(cfg.NexBotRouteKey)
	if routeKey == "" {
		routeKey = "nexvia.status"
	}
	mode := strings.TrimSpace(ev.Mode)
	if mode != "upsert" && mode != "edit_only" {
		mode = "create"
	}
	if mode == "upsert" && strings.TrimSpace(ev.LogicalMessageKey) == "" {
		mode = "create"
	}
	idemKey := strings.TrimSpace(ev.IdempotencyKey)
	if idemKey == "" {
		cat := strings.ReplaceAll(strings.TrimSpace(ev.Category), ".", "-")
		if cat == "" {
			cat = "event"
		}
		eventBytes, _ := json.Marshal(ev)
		digest := sha256.Sum256(append([]byte(cfg.DeviceName+":"+serviceKey+":"+cat+":"), eventBytes...))
		idemKey = fmt.Sprintf("nexvia-%x", digest[:])
	}

	payload := map[string]any{
		"routeKey": routeKey,
		"mode":     mode,
		"content": map[string]any{
			"text":                  htmlText,
			"parseMode":             "HTML",
			"disableWebPagePreview": true,
		},
	}
	if mode == "upsert" || mode == "edit_only" {
		payload["logicalMessageKey"] = strings.TrimSpace(ev.LogicalMessageKey)
	}
	body, _ := json.Marshal(payload)

	endpoint := baseURL + "/api/gw/v1/messages/dispatch"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", false, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-NexBot-Service", serviceKey)
	req.Header.Set("Idempotency-Key", idemKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", false, false, fmt.Errorf("连接网关失败: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))

	if resp.StatusCode == http.StatusAccepted || resp.StatusCode == http.StatusOK {
		var parsed struct {
			Data struct {
				JobID    string `json:"jobId"`
				Status   string `json:"status"`
				Replayed bool   `json:"replayed"`
			} `json:"data"`
		}
		if err := json.Unmarshal(respBody, &parsed); err != nil || parsed.Data.JobID == "" || parsed.Data.Status == "" {
			return "", false, false, fmt.Errorf("网关响应缺少有效任务信息")
		}
		state := strings.ToLower(parsed.Data.Status)
		switch state {
		case "sent", "delivered", "success":
			return parsed.Data.JobID, parsed.Data.Replayed, true, nil
		case "pending", "queued", "accepted", "running":
			return parsed.Data.JobID, parsed.Data.Replayed, false, nil
		default:
			return parsed.Data.JobID, parsed.Data.Replayed, false, fmt.Errorf("网关任务状态: %s", state)
		}
	}

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return "", false, false, fmt.Errorf("应用令牌无效（HTTP 401 UNAUTHORIZED）")
	case http.StatusForbidden:
		return "", false, false, fmt.Errorf("应用未获授权使用用途标识 %q（HTTP 403 FORBIDDEN_SCOPE）", routeKey)
	case http.StatusConflict:
		return "", false, false, fmt.Errorf("幂等键冲突（HTTP 409 IDEMPOTENCY_CONFLICT）")
	case http.StatusUnprocessableEntity:
		return "", false, false, fmt.Errorf("NexBot 后台尚未为用途标识 %q 绑定收发位置（HTTP 422 ROUTE_NOT_READY）", routeKey)
	case http.StatusServiceUnavailable:
		return "", false, false, fmt.Errorf("NexBot 网关当前处于维护模式（HTTP 503 MAINTENANCE_MODE）")
	default:
		msg := strings.TrimSpace(string(respBody))
		if len(msg) > 160 {
			msg = msg[:160]
		}
		return "", false, false, fmt.Errorf("网关返回 HTTP %d（%s）", resp.StatusCode, msg)
	}
}

func sendViaTelegramDirect(ctx context.Context, client *http.Client, cfg Config, htmlText string) error {
	if strings.TrimSpace(cfg.TelegramBotToken) == "" || strings.TrimSpace(cfg.TelegramChatID) == "" {
		return fmt.Errorf("未配置机器人令牌或会话 ID")
	}
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", strings.TrimSpace(cfg.TelegramBotToken))
	payload, _ := json.Marshal(map[string]any{
		"chat_id":                  strings.TrimSpace(cfg.TelegramChatID),
		"text":                     htmlText,
		"parse_mode":               "HTML",
		"disable_web_page_preview": true,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("Telegram API 返回 HTTP %d", resp.StatusCode)
	}
	return nil
}

func sendViaWebhook(ctx context.Context, client *http.Client, cfg Config, ev Event, htmlText string) error {
	u, err := url.Parse(strings.TrimSpace(cfg.WebhookURL))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("Webhook 地址无效")
	}
	payload, _ := json.Marshal(map[string]any{
		"source":     "nexvia",
		"device":     cfg.DeviceName,
		"category":   ev.Category,
		"task_title": ev.TaskTitle,
		"status":     ev.Status,
		"headline":   ev.Headline,
		"text_html":  htmlText,
		"time_utc":   time.Now().UTC().Format(time.RFC3339),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.WebhookURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("Webhook 返回 HTTP %d", resp.StatusCode)
	}
	return nil
}

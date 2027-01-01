package notify

import (
	"strings"
)

const (
	TokenMaskedSentinel = "***CONFIGURED***"
	TokenClearSentinel  = "__CLEAR__"
)

// Config holds the unified notification settings for both NexVia core and NexProxy.
// Primary channel: NexBot gateway (/api/gw/v1/messages/dispatch).
// Retained optional fallbacks: direct Telegram Bot API and generic Webhook.
type Config struct {
	// Basic settings
	DeviceName   string `json:"device_name"`
	InAppEnabled bool   `json:"in_app_enabled"`
	OutboundMode string `json:"outbound_mode"` // direct_wan | strict_proxy
	TimeoutSec   int    `json:"timeout_sec"`

	// NexBot gateway (primary)
	NexBotEnabled  bool   `json:"nexbot_enabled"`
	NexBotBaseURL  string `json:"nexbot_base_url,omitempty"`
	NexBotService  string `json:"nexbot_service,omitempty"`   // X-NexBot-Service, default "nexvia"
	NexBotAPIToken string `json:"nexbot_api_token,omitempty"` // masked on read
	NexBotRouteKey string `json:"nexbot_route_key,omitempty"` // default "nexvia.status"

	// Direct Telegram Bot API (retained optional)
	TelegramEnabled  bool   `json:"telegram_enabled"`
	TelegramBotToken string `json:"telegram_bot_token,omitempty"` // masked on read
	TelegramChatID   string `json:"telegram_chat_id,omitempty"`

	// Generic Webhook (optional)
	WebhookEnabled bool   `json:"webhook_enabled"`
	WebhookURL     string `json:"webhook_url,omitempty"`

	// Unified event policies
	SysLinkEvents    bool   `json:"sys_link_events"`    // WAN up/down
	SysAlertEvents   bool   `json:"sys_alert_events"`   // rollback & critical alerts
	ProxySubMode     string `json:"proxy_sub_mode"`     // off | fail_only | all
	ProxyRuleSetMode string `json:"proxy_ruleset_mode"` // off | fail_only | all
	ProxyCoreEvents  bool   `json:"proxy_core_events"`  // sing-box upgrade / auto-rollback

	// Last delivery telemetry
	LastAttemptAt string `json:"last_attempt_at,omitempty"`
	LastSent      bool   `json:"last_sent"`
	LastAccepted  bool   `json:"last_accepted,omitempty"`
	LastChannel   string `json:"last_channel,omitempty"`
	LastJobID     string `json:"last_job_id,omitempty"`
	LastReason    string `json:"last_reason,omitempty"`
}

// DefaultConfig returns sensible defaults with direct WAN outbound so alerts still deliver if proxy fails.
func DefaultConfig() Config {
	return Config{
		DeviceName:       "NexVia",
		InAppEnabled:     true,
		OutboundMode:     "direct_wan",
		TimeoutSec:       15,
		NexBotEnabled:    false,
		NexBotService:    "nexvia",
		NexBotRouteKey:   "nexvia.status",
		SysLinkEvents:    true,
		SysAlertEvents:   true,
		ProxySubMode:     "fail_only",
		ProxyRuleSetMode: "fail_only",
		ProxyCoreEvents:  true,
	}
}

// Normalize sanitizes values and merges secret sentinels against prev.
func Normalize(in, prev Config) Config {
	out := in
	out.DeviceName = strings.TrimSpace(out.DeviceName)
	if out.DeviceName == "" {
		out.DeviceName = "NexVia"
	}
	if out.OutboundMode == "" {
		out.OutboundMode = prev.OutboundMode
		if out.OutboundMode == "" {
			out.OutboundMode = "direct_wan"
		}
	}
	if out.TimeoutSec < 5 {
		out.TimeoutSec = 15
	} else if out.TimeoutSec > 60 {
		out.TimeoutSec = 60
	}

	out.NexBotBaseURL = strings.TrimRight(strings.TrimSpace(out.NexBotBaseURL), "/")
	out.NexBotService = strings.TrimSpace(out.NexBotService)
	if out.NexBotService == "" {
		out.NexBotService = "nexvia"
	}
	out.NexBotRouteKey = strings.TrimSpace(out.NexBotRouteKey)
	if out.NexBotRouteKey == "" {
		out.NexBotRouteKey = "nexvia.status"
	}

	out.NexBotAPIToken = mergeSecret(out.NexBotAPIToken, prev.NexBotAPIToken)
	out.TelegramBotToken = mergeSecret(out.TelegramBotToken, prev.TelegramBotToken)
	out.TelegramChatID = strings.TrimSpace(out.TelegramChatID)
	out.WebhookURL = mergeSecret(out.WebhookURL, prev.WebhookURL)

	out.ProxySubMode = normalizeMode(out.ProxySubMode, "fail_only")
	out.ProxyRuleSetMode = normalizeMode(out.ProxyRuleSetMode, "fail_only")

	// Preserve telemetry
	out.LastAttemptAt = prev.LastAttemptAt
	out.LastSent = prev.LastSent
	out.LastAccepted = prev.LastAccepted
	out.LastChannel = prev.LastChannel
	out.LastJobID = prev.LastJobID
	out.LastReason = prev.LastReason
	return out
}

func mergeSecret(in, prev string) string {
	s := strings.TrimSpace(in)
	switch s {
	case TokenMaskedSentinel:
		return prev
	case TokenClearSentinel:
		return ""
	default:
		return s
	}
}

func normalizeMode(m, fallback string) string {
	switch strings.TrimSpace(m) {
	case "off", "fail_only", "all":
		return strings.TrimSpace(m)
	default:
		return fallback
	}
}

// MaskSecrets returns a copy safe for API responses.
func (c Config) MaskSecrets() Config {
	out := c
	for _, secret := range []string{c.NexBotAPIToken, c.TelegramBotToken, c.WebhookURL} {
		if secret != "" {
			out.LastReason = strings.ReplaceAll(out.LastReason, secret, "***")
		}
	}
	if out.NexBotAPIToken != "" {
		out.NexBotAPIToken = TokenMaskedSentinel
	}
	if out.TelegramBotToken != "" {
		out.TelegramBotToken = TokenMaskedSentinel
	}
	if out.WebhookURL != "" {
		out.WebhookURL = TokenMaskedSentinel
	}
	return out
}

// ShouldSend checks whether an event passes the configured event policy.
func (c Config) ShouldSend(ev Event) bool {
	if ev.Force || ev.Category == "test" {
		return true
	}
	isFail := ev.Status == "fail" || ev.Status == "warn"
	switch ev.Category {
	case "sys.link":
		return c.SysLinkEvents
	case "sys.alert":
		return c.SysAlertEvents
	case "proxy.sub":
		if c.ProxySubMode == "off" {
			return false
		}
		if c.ProxySubMode == "fail_only" {
			return isFail
		}
		return true
	case "proxy.ruleset":
		if c.ProxyRuleSetMode == "off" {
			return false
		}
		if c.ProxyRuleSetMode == "fail_only" {
			return isFail
		}
		return true
	case "proxy.core":
		return c.ProxyCoreEvents
	default:
		return true
	}
}

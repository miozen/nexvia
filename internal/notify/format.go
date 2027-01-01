package notify

import (
	"fmt"
	"html"
	"strings"
	"time"
)

// Event describes one structured notification emitted by NexVia core or NexProxy.
type Event struct {
	Category          string   `json:"category"`                      // test | sys.link | sys.alert | proxy.sub | proxy.ruleset | proxy.core
	TaskTitle         string   `json:"task_title"`                    // e.g. "规则集同步任务" / "WAN 线路监控"
	Status            string   `json:"status"`                        // ok | warn | fail
	Headline          string   `json:"headline"`                      // e.g. "规则集同步完成"
	ItemsTitle        string   `json:"items_title,omitempty"`         // e.g. "更新清单" / "异常源"
	Items             []string `json:"items,omitempty"`               // rendered as "🔹 item"
	AutoApply         string   `json:"auto_apply,omitempty"`          // e.g. "成功" / "失败" / "未开启"
	Stage             string   `json:"stage,omitempty"`               // e.g. "稳定运行验证成功"
	Detail            string   `json:"detail,omitempty"`              // summary details
	Verify            string   `json:"verify,omitempty"`              // e.g. "通过，3/3"
	Mode              string   `json:"mode,omitempty"`                // create | upsert
	LogicalMessageKey string   `json:"logical_message_key,omitempty"` // for upsert in-place updates
	IdempotencyKey    string   `json:"idempotency_key,omitempty"`
	Force             bool     `json:"force,omitempty"` // bypass event policy (used by test notifications)
	OccurredAt        string   `json:"occurred_at,omitempty"`
}

func statusIcon(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "fail", "error":
		return "❌"
	case "warn", "warning", "partial":
		return "⚠️"
	default:
		return "✅"
	}
}

// FormatHTML renders the structured Telegram/NexBot HTML notification matching the unified template.
func FormatHTML(deviceName string, ev Event) string {
	dev := strings.TrimSpace(deviceName)
	if dev == "" {
		dev = "NexVia"
	}
	task := strings.TrimSpace(ev.TaskTitle)
	if task == "" {
		task = "系统通知"
	}
	headline := strings.TrimSpace(ev.Headline)
	if headline == "" {
		headline = task
	}

	var b strings.Builder
	fmt.Fprintf(&b, "<b>[%s] %s</b>\n", html.EscapeString(dev), html.EscapeString(task))
	fmt.Fprintf(&b, "%s %s\n", statusIcon(ev.Status), html.EscapeString(headline))
	b.WriteString("━━━━━━━━━━━━━━━━━━")

	if len(ev.Items) > 0 {
		itemsTitle := strings.TrimSpace(ev.ItemsTitle)
		if itemsTitle == "" {
			itemsTitle = "更新清单"
		}
		fmt.Fprintf(&b, "\n\n📝 %s:", html.EscapeString(itemsTitle))
		limit := len(ev.Items)
		if limit > 15 {
			limit = 15
		}
		for i := 0; i < limit; i++ {
			item := strings.TrimSpace(ev.Items[i])
			if item != "" {
				fmt.Fprintf(&b, "\n🔹 <code>%s</code>", html.EscapeString(item))
			}
		}
		if len(ev.Items) > limit {
			fmt.Fprintf(&b, "\n🔹 其余 %d 项已省略", len(ev.Items)-limit)
		}
	}

	var meta []string
	if s := strings.TrimSpace(ev.AutoApply); s != "" {
		meta = append(meta, fmt.Sprintf("♻️ 自动应用：%s", html.EscapeString(s)))
	}
	if s := strings.TrimSpace(ev.Stage); s != "" {
		meta = append(meta, fmt.Sprintf("📍 执行阶段：%s", html.EscapeString(s)))
	}
	if s := strings.TrimSpace(ev.Detail); s != "" {
		meta = append(meta, fmt.Sprintf("🧾 详情：%s", html.EscapeString(s)))
	}
	if s := strings.TrimSpace(ev.Verify); s != "" {
		meta = append(meta, fmt.Sprintf("🛡️ 运行验证：%s", html.EscapeString(s)))
	}
	ts := strings.TrimSpace(ev.OccurredAt)
	if ts == "" {
		ts = time.Now().Format("2006-01-02 15:04:05")
	}
	meta = append(meta, fmt.Sprintf("🕒 时间：<code>%s</code>", html.EscapeString(ts)))

	if len(meta) > 0 {
		b.WriteString("\n\n")
		b.WriteString(strings.Join(meta, "\n"))
	}
	return b.String()
}

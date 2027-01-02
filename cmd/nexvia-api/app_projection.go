package main

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/ops"
)

func isAppAction(action string) bool {
	return action == "apps_list" || strings.HasPrefix(action, "app_")
}

func isAppDiagnostic(action string) bool {
	return action == "app_paopaodns_diag" || action == "app_substore_diag" ||
		action == "app_cloudflared_diag" || action == "app_ddns_diag"
}

func appDiagnosticRequiresAdmin(action string, raw json.RawMessage) bool {
	if !isAppDiagnostic(action) {
		return false
	}
	var request struct {
		Action string `json:"action"`
	}
	if json.Unmarshal(raw, &request) != nil {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(request.Action)) {
	case "logs", "test_sh":
		return true
	default:
		return false
	}
}

var appLogURL = regexp.MustCompile(`(?i)https?://[^\s"'<>()]+`)

// Opaque logs may contain credential-bearing paths as well as conventional
// password/token fields. Keep the origin for diagnostics and redact the rest.
func redactAppDiagnosticText(value string) string {
	value, _ = ops.RedactSensitiveText(value)
	return appLogURL.ReplaceAllStringFunc(value, func(raw string) string {
		u, err := url.Parse(raw)
		if err != nil {
			return "[redacted URL]"
		}
		return u.Scheme + "://" + u.Host
	})
}

func projectAppResponse(raw json.RawMessage, action string, role auth.Role) json.RawMessage {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return json.RawMessage("null")
	}
	projectAppFields(value, action, role == auth.RoleSuperAdmin)
	scrubValue(value)
	projected, err := json.Marshal(value)
	if err != nil {
		return json.RawMessage("null")
	}
	return projected
}

func projectAppFields(value any, action string, admin bool) {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			k := strings.ToLower(key)
			// Operational topology is visible to ordinary roles. Opaque
			// editable configuration is available only to the superadmin.
			if !admin {
				switch k {
				case "compose_yaml", "resolved_yaml", "template_yaml", "singbox_snippet",
					"custom_url", "release_api_url", "mirror_prefix", "download_url", "browser_download_url",
					"backend_path", "content", "notes", "minisig", "signature_bytes", "token":
					if action == "app_compose_templates" && (k == "compose_yaml" || k == "template_yaml") {
						// These templates are static, not installed user configuration.
						break
					}
					if text, ok := item.(string); ok && text != "" {
						v[key] = "***CONFIGURED***"
						continue
					}
				case "env", "environment", "config_json", "payload":
					if _, ok := item.(string); ok {
						v[key] = "***CONFIGURED***"
					} else {
						v[key] = map[string]any{}
					}
					continue
				case "default", "example":
					// Schema defaults are not needed for an ordinary-role status projection.
					if action == "apps_list" {
						v[key] = nil
						continue
					}
				case "command_log", "output":
					if action == "app_tasks_list" {
						v[key] = nil
						continue
					}
				}
			}
			if text, ok := item.(string); ok {
				switch k {
				case "error", "last_error":
					if !admin && text != "" && action == "app_tasks_list" {
						v[key] = "操作失败，详细信息仅超级管理员可见"
					} else {
						v[key] = redactAppDiagnosticText(text)
					}
				case "output", "tunnel_detail", "http_probe_detail", "dns_probe_detail":
					v[key] = redactAppDiagnosticText(text)
				}
			}
			projectAppFields(item, action, admin)
		}
	case []any:
		for _, item := range v {
			projectAppFields(item, action, admin)
		}
	}
}

func appRawComposeRequiresAdmin(action string, raw json.RawMessage) bool {
	if action != "app_compose_validate" {
		return false
	}
	var request struct {
		ComposeYAML  string          `json:"compose_yaml"`
		ResolvedJSON json.RawMessage `json:"resolved_json"`
	}
	if json.Unmarshal(raw, &request) != nil {
		return true
	}
	return len(request.ResolvedJSON) == 0 && strings.TrimSpace(request.ComposeYAML) != ""
}

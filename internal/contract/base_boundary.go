package contract

import "strings"

// OptionalOperationDisabled identifies the temporary base-router policy at both server boundaries.
const OptionalOperationDisabled = "optional_operation_disabled"

// IsOptionalOperationDisabled keeps software-center and legacy component write operations
// closed until their delivery and trust checks are accepted. Read-only inventory and dry-run
// inspection/validation endpoints remain available.
func IsOptionalOperationDisabled(action string) bool {
	switch action {
	case "app_compose_templates", "app_compose_validate", "app_publishers_list", "app_tasks_list",
		"app_entries_list", "app_backup_list", "app_deb_inspect", "app_url_inspect",
		"app_sources_list",
		"app_paopaodns_status", "app_paopaodns_rules_get", "app_paopaodns_diag",
		"app_substore_status", "app_substore_diag",
		"app_cloudflared_status", "app_cloudflared_diag",
		"app_ddns_status", "app_ddns_diag":
		return false
	}
	return strings.HasPrefix(action, "app_") || strings.HasPrefix(action, "component_")
}

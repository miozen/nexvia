package contract

import "strings"

// OptionalOperationDisabled identifies the temporary base-router policy at both server boundaries.
const OptionalOperationDisabled = "optional_operation_disabled"

// IsOptionalOperationDisabled keeps software-center and legacy component operations
// closed until their delivery and trust checks are accepted. Read-only inventory remains available.
func IsOptionalOperationDisabled(action string) bool {
	switch action {
	case "app_compose_templates", "app_publishers_list", "app_tasks_list",
		"app_entries_list", "app_backup_list", "app_deb_inspect", "app_url_inspect":
		return false
	}
	return strings.HasPrefix(action, "app_") || strings.HasPrefix(action, "component_")
}

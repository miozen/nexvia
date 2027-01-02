// Command nexvia-api is Nexvia's unprivileged Web/REST API gateway.
// It runs as a dedicated unprivileged user (no root/Docker/nft access), persists
// Argon2id users/sessions/audit/init state in SQLite WAL, enforces HttpOnly/
// SameSite/Secure/CSRF/3-role RBAC, serves the offline Vue 3 SPA over LAN HTTPS,
// refuses wildcard WAN binds by default, and delegates privileged actions
// exclusively over nexvia-ctl's 0660 UDS socket.
package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/miozen/nexvia/internal/adapter"
	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/backup"
	"github.com/miozen/nexvia/internal/components"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/initwizard"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/ops"
)

const version = "0.12.0-prf5"

type Server struct {
	Auth          *auth.Manager
	Components    *components.Manager
	CtlSocketPath string
	OmniaSocket   string
	WebDir        string
	ListenAddr    string
	CookieSecure  bool
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/health", s.handleHealth)
	mux.HandleFunc("/api/v1/init/status", s.handleInitStatus)
	mux.HandleFunc("/api/v1/init/apply", s.handleInitApply)
	mux.HandleFunc("/api/v1/auth/login", s.handleLogin)
	mux.HandleFunc("/api/v1/auth/logout", s.requireAuth(true, nil, s.handleLogout))
	mux.HandleFunc("/api/v1/auth/me", s.requireAuth(false, nil, s.handleMe))
	mux.HandleFunc("/api/v1/auth/sessions", s.requireAuth(false, nil, s.handleSessions))
	mux.HandleFunc("/api/v1/auth/sessions/revoke", s.requireAuth(true, nil, s.handleSessionRevoke))
	mux.HandleFunc("/api/v1/auth/totp/setup", s.requireAuth(true, nil, s.handleTOTPSetup))
	mux.HandleFunc("/api/v1/auth/totp/verify", s.requireAuth(true, nil, s.handleTOTPVerify))
	mux.HandleFunc("/api/v1/overview", s.requireAuth(false, nil, s.handleOverview))
	mux.HandleFunc("/api/v1/overview/full", s.requireAuth(false, nil, s.handleOverviewFull))
	mux.HandleFunc("/api/v1/runtime/status", s.requireAuth(false, nil, s.handleRuntimeStatus))
	mux.HandleFunc("/api/v1/users", s.handleUsers)
	mux.HandleFunc("/api/v1/users/password", s.requireAuth(true, nil, s.handleUserPassword))
	mux.HandleFunc("/api/v1/users/disable", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.handleUserDisable))
	mux.HandleFunc("/api/v1/users/", s.handleUserByName)
	mux.HandleFunc("/api/v1/config/base", s.handleBaseConfig)
	mux.HandleFunc("/api/v1/config/trial-apply", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.handleTrialApply))
	mux.HandleFunc("/api/v1/config/confirm", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.handleConfirmTrial))
	mux.HandleFunc("/api/v1/network/interfaces/locate", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("locate_interface")))
	mux.HandleFunc("/api/v1/network/dhcp/restart", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("restart_dhcp_service")))
	mux.HandleFunc("/api/v1/network/dhcp/leases", s.requireAuth(false, nil, s.handleDHCPLeases))
	mux.HandleFunc("/api/v1/network/routes", s.requireAuth(false, nil, s.proxyCtlGet("read_routes")))
	mux.HandleFunc("/api/v1/network/routes/lookup", s.requireAuth(true, nil, s.proxyCtl("lookup_route")))
	mux.HandleFunc("/api/v1/security/neighbors", s.requireAuth(false, nil, s.proxyCtlGet("read_neighbors")))
	mux.HandleFunc("/api/v1/objects/iplist", s.requireAuth(false, nil, s.proxyCtlGet("iplist_status")))
	mux.HandleFunc("/api/v1/objects/iplist/import", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_import")))
	mux.HandleFunc("/api/v1/objects/iplist/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_rollback")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries", s.requireAuth(false, nil, s.proxyCtlGet("iplist_libraries_get")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries/save", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_library_save")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_library_delete")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries/reset", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_library_reset")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries/test", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_library_test")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries/update", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_library_update")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries/import", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_library_import")))
	mux.HandleFunc("/api/v1/objects/iplist/libraries/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_library_rollback")))
	mux.HandleFunc("/api/v1/objects/iplist/schedule", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("iplist_schedule_save")))
	mux.HandleFunc("/api/v1/system/hardware", s.requireAuth(false, nil, s.proxyCtlGet("get_hardware_info")))
	mux.HandleFunc("/api/v1/system/maintenance/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("maintenance_rollback")))
	mux.HandleFunc("/api/v1/system/maintenance/emergency", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("maintenance_emergency")))
	mux.HandleFunc("/api/v1/system/maint-ssh", s.handleMaintSSH)
	mux.HandleFunc("/api/v1/audit", s.requireAuth(false, nil, s.handleAudit))
	mux.HandleFunc("/api/v1/components", s.requireAuth(false, nil, s.handleComponents))
	mux.HandleFunc("/api/v1/components/omnia/status", s.requireAuth(false, nil, s.handleOmniaStatus))
	mux.HandleFunc("/api/v1/ops/diagnostics/subnet", s.requireAuth(false, nil, s.handleSubnetCalc))
	mux.HandleFunc("/api/v1/monitoring/conntrack", s.requireAuth(false, nil, s.proxyCtlGet("read_conntrack")))
	mux.HandleFunc("/api/v1/monitoring/history", s.requireAuth(true, nil, s.proxyCtl("metrics_history")))
	mux.HandleFunc("/api/v1/ops/diagnostics/ping", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("diag_ping")))
	mux.HandleFunc("/api/v1/ops/diagnostics/traceroute", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("diag_traceroute")))
	mux.HandleFunc("/api/v1/ops/diagnostics/dns", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("diag_dns")))
	mux.HandleFunc("/api/v1/ops/diagnostics/capture", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("diag_capture")))
	mux.HandleFunc("/api/v1/ops/diagnostics/capture/start", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("diag_capture_start")))
	mux.HandleFunc("/api/v1/ops/diagnostics/capture/cancel", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("diag_capture_cancel")))
	mux.HandleFunc("/api/v1/ops/diagnostics/capture/status", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator, auth.RoleReadOnly}, s.proxyCtl("diag_capture_status")))
	mux.HandleFunc("/api/v1/ops/diagnostics/health", s.requireAuth(false, nil, s.proxyCtlGet("diag_health")))
	mux.HandleFunc("/api/v1/ops/diagnostics/line-check", s.requireAuth(true, nil, s.proxyCtl("diag_line_check")))
	mux.HandleFunc("/api/v1/ops/diagnostics/bundle", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("diag_bundle_export")))
	mux.HandleFunc("/api/v1/ops/diagnostics/wol", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("diag_wol")))
	mux.HandleFunc("/api/v1/ops/diagnostics/iplookup", s.requireAuth(false, nil, s.handleIPLookup))
	mux.HandleFunc("/api/v1/logs", s.requireAuth(false, nil, s.handleLogs))
	mux.HandleFunc("/api/v1/logs/alerts", s.requireAuth(false, nil, s.proxyCtlGet("ops_state_get")))
	mux.HandleFunc("/api/v1/logs/alerts/ack", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("ops_alert_ack")))
	mux.HandleFunc("/api/v1/logs/notify", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("ops_notify_save")))
	mux.HandleFunc("/api/v1/logs/notify/test", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("ops_notify_test")))
	mux.HandleFunc("/api/v1/system/apt/status", s.requireAuth(false, nil, s.proxyCtlGet("sys_apt_status")))
	mux.HandleFunc("/api/v1/system/apt/sources", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_apt_sources_save")))
	mux.HandleFunc("/api/v1/system/apt/upgrade", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_apt_upgrade")))
	mux.HandleFunc("/api/v1/system/docker/status", s.requireAuth(false, nil, s.proxyCtlGet("sys_docker_status")))
	mux.HandleFunc("/api/v1/system/docker/install-apt", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_docker_install_apt")))
	mux.HandleFunc("/api/v1/system/upgrade/status", s.requireAuth(false, nil, s.proxyCtlGet("sys_upgrade_status")))
	mux.HandleFunc("/api/v1/system/upgrade/apply", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_upgrade_apply")))
	mux.HandleFunc("/api/v1/system/upgrade/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			s.requireAuth(false, nil, s.proxyCtlGet("sys_upgrade_settings_get"))(w, r)
			return
		}
		s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_upgrade_settings_save"))(w, r)
	})
	mux.HandleFunc("/api/v1/system/upgrade/tasks", s.requireAuth(false, nil, s.proxyCtlGet("sys_upgrade_tasks")))
	mux.HandleFunc("/api/v1/system/upgrade/check", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("sys_upgrade_check")))
	mux.HandleFunc("/api/v1/system/upgrade/online", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_upgrade_online")))
	mux.HandleFunc("/api/v1/system/upgrade/offline", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_upgrade_offline")))
	mux.HandleFunc("/api/v1/system/upgrade/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_upgrade_rollback")))
	mux.HandleFunc("/api/v1/system/upgrade/reconcile", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("sys_upgrade_reconcile")))
	mux.HandleFunc("/api/v1/system/backups", s.requireAuth(false, nil, s.proxyCtlGet("backup_list")))
	mux.HandleFunc("/api/v1/system/backups/create", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("backup_create")))
	mux.HandleFunc("/api/v1/system/backups/download", s.requireAuth(false, []auth.Role{auth.RoleSuperAdmin}, s.handleBackupDownload))
	mux.HandleFunc("/api/v1/system/backups/upload", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.handleBackupUpload))
	mux.HandleFunc("/api/v1/system/backups/verify", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("backup_verify")))
	mux.HandleFunc("/api/v1/system/backups/restore", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("backup_restore")))
	mux.HandleFunc("/api/v1/system/schedules", s.handleSchedules)
	mux.HandleFunc("/api/v1/system/schedules/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("sys_sched_delete")))
	mux.HandleFunc("/api/v1/system/schedules/run", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.handleScheduleMutation("sys_sched_run")))
	mux.HandleFunc("/api/v1/policy/diagnose", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("policy_diagnose")))
	mux.HandleFunc("/api/v1/components/configure", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("component_configure")))
	mux.HandleFunc("/api/v1/components/control", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("component_control")))
	mux.HandleFunc("/api/v1/components/outbound-check", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("component_outbound_check")))
	mux.HandleFunc("/api/v1/components/install", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("component_install")))
	mux.HandleFunc("/api/v1/components/uninstall", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("component_uninstall")))
	// APP-02: Unified Software Center & App Lifecycle endpoints
	mux.HandleFunc("/api/v1/apps", s.requireAuth(false, nil, s.proxyCtlGet("apps_list")))
	mux.HandleFunc("/api/v1/apps/validate-manifest", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("app_validate_manifest")))
	mux.HandleFunc("/api/v1/apps/compose/generate-manifest", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_compose_generate")))
	mux.HandleFunc("/api/v1/apps/compose/templates", s.requireAuth(false, nil, s.proxyCtlGet("app_compose_templates")))
	mux.HandleFunc("/api/v1/apps/compose/validate", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("app_compose_validate")))
	mux.HandleFunc("/api/v1/apps/publishers", s.requireAuth(false, nil, s.proxyCtlGet("app_publishers_list")))
	mux.HandleFunc("/api/v1/apps/publishers/manage", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_publishers_manage")))
	mux.HandleFunc("/api/v1/apps/tasks", s.requireAuth(false, nil, s.proxyCtlGet("app_tasks_list")))
	mux.HandleFunc("/api/v1/apps/backup", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_backup_create")))
	// APP-04: Signed Online Repo Sync & Offline Bundle Inspection
	mux.HandleFunc("/api/v1/apps/repo/sync", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("app_repo_sync")))
	mux.HandleFunc("/api/v1/apps/offline/inspect", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_offline_inspect")))
	mux.HandleFunc("/api/v1/apps/deb/inspect", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_deb_inspect")))
	mux.HandleFunc("/api/v1/apps/url/inspect", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_url_inspect")))
	mux.HandleFunc("/api/v1/apps/url/install", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_url_install")))
	// APP-05: Dynamic Service Entries & Controlled Capability Directory
	mux.HandleFunc("/api/v1/apps/entries", s.requireAuth(false, nil, s.proxyCtlGet("app_entries_list")))
	mux.HandleFunc("/api/v1/apps/register", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_register")))
	mux.HandleFunc("/api/v1/apps/unregister", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_unregister")))
	mux.HandleFunc("/api/v1/apps/config/get", s.requireAuth(true, nil, s.proxyCtl("app_config_get")))
	mux.HandleFunc("/api/v1/apps/config/save", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("app_config_save")))
	// APP-R01: Real host execution lifecycle for dynamic apps
	mux.HandleFunc("/api/v1/apps/install", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_install")))
	mux.HandleFunc("/api/v1/apps/control", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("app_control")))
	mux.HandleFunc("/api/v1/apps/uninstall", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_uninstall")))
	mux.HandleFunc("/api/v1/apps/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_rollback")))
	mux.HandleFunc("/api/v1/apps/backup/list", s.requireAuth(true, nil, s.proxyCtl("app_backup_list")))
	mux.HandleFunc("/api/v1/apps/backup/restore", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_backup_restore")))
	// PaoPaoDNS extension diagnostics, live status & /data rule file management
	mux.HandleFunc("/api/v1/apps/paopaodns/status", s.requireAuth(false, nil, s.proxyCtlGet("app_paopaodns_status")))
	mux.HandleFunc("/api/v1/apps/paopaodns/rules", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.requireAuth(false, nil, s.proxyCtlGet("app_paopaodns_rules_get"))(w, r)
		case http.MethodPost:
			s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_paopaodns_rules_save"))(w, r)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		}
	})
	mux.HandleFunc("/api/v1/apps/paopaodns/diag", s.requireAuth(true, nil, s.proxyCtl("app_paopaodns_diag")))
	// Sub-Store extension status & read-only probe/redacted logs
	mux.HandleFunc("/api/v1/apps/substore/status", s.requireAuth(false, nil, s.proxyCtlGet("app_substore_status")))
	mux.HandleFunc("/api/v1/apps/substore/diag", s.requireAuth(true, nil, s.proxyCtl("app_substore_diag")))
	// Unified non-hardcoded app update sources & upgrade
	mux.HandleFunc("/api/v1/apps/sources", s.requireAuth(false, nil, s.proxyCtlGet("app_sources_list")))
	mux.HandleFunc("/api/v1/apps/source", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_source_save")))
	mux.HandleFunc("/api/v1/apps/upgrade", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_upgrade")))
	// cloudflared extension (EXT-02)
	mux.HandleFunc("/api/v1/apps/cloudflared/status", s.requireAuth(false, nil, s.proxyCtlGet("app_cloudflared_status")))
	mux.HandleFunc("/api/v1/apps/cloudflared/config", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_cloudflared_config")))
	mux.HandleFunc("/api/v1/apps/cloudflared/diag", s.requireAuth(true, nil, s.proxyCtl("app_cloudflared_diag")))
	// DDNS (ddns-go) extension (EXT-03)
	mux.HandleFunc("/api/v1/apps/ddns/status", s.requireAuth(false, nil, s.proxyCtlGet("app_ddns_status")))
	mux.HandleFunc("/api/v1/apps/ddns/config", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("app_ddns_config")))
	mux.HandleFunc("/api/v1/apps/ddns/diag", s.requireAuth(true, nil, s.proxyCtl("app_ddns_diag")))
	// NexProxy modular core endpoints (F1: PRO-01/02)
	mux.HandleFunc("/api/v1/nexproxy/core/status", s.requireAuth(false, nil, s.proxyOmniaGet("core_status")))
	mux.HandleFunc("/api/v1/nexproxy/core/control", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("singbox_control")))
	mux.HandleFunc("/api/v1/nexproxy/core/source", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("core_source_save")))
	mux.HandleFunc("/api/v1/nexproxy/core/settings", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("core_settings_save")))
	// NexProxy modular subscription & conversion endpoints (F2: PRO-03)
	mux.HandleFunc("/api/v1/nexproxy/subscriptions", s.handleOmniaAdminDual("np_subs_list", "np_subs_save"))
	mux.HandleFunc("/api/v1/nexproxy/subscriptions/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_subs_delete")))
	mux.HandleFunc("/api/v1/nexproxy/subscriptions/fetch", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_subs_fetch")))
	mux.HandleFunc("/api/v1/nexproxy/subscriptions/preview", s.requireAuth(true, nil, s.proxyOmniaPost("np_subs_preview")))
	mux.HandleFunc("/api/v1/nexproxy/subscriptions/matrix", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_subs_matrix_save")))
	mux.HandleFunc("/api/v1/nexproxy/subscriptions/test", s.requireAuth(true, nil, s.proxyOmniaPost("np_subs_test")))
	mux.HandleFunc("/api/v1/nexproxy/subscriptions/refresh-all", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_subs_refresh_all")))
	// NexProxy modular node management & delay probe endpoints (F3: PRO-04)
	mux.HandleFunc("/api/v1/nexproxy/nodes", s.requireAuth(false, nil, s.proxyOmniaGet("np_nodes_list")))
	mux.HandleFunc("/api/v1/nexproxy/nodes/manual", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_node_manual_save")))
	mux.HandleFunc("/api/v1/nexproxy/nodes/manual/import", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_node_manual_import")))
	mux.HandleFunc("/api/v1/nexproxy/nodes/manual/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_node_manual_delete")))
	mux.HandleFunc("/api/v1/nexproxy/nodes/probe", s.requireAuth(true, nil, s.proxyOmniaPost("np_node_probe")))
	// NexProxy modular policy groups & dynamic selectors endpoints (F4: PRO-05)
	mux.HandleFunc("/api/v1/nexproxy/selectors", s.handleOmniaDual("np_selectors_list", "np_selectors_save"))
	mux.HandleFunc("/api/v1/nexproxy/selectors/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_selectors_delete")))
	mux.HandleFunc("/api/v1/nexproxy/selectors/switch", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_selectors_switch")))
	// NexProxy modular Profile & sing-box config generator endpoints (F5: PRO-06)
	mux.HandleFunc("/api/v1/nexproxy/profile/status", s.requireAuth(false, nil, s.proxyOmniaGet("np_profile_status")))
	mux.HandleFunc("/api/v1/nexproxy/profile/compile", s.requireAuth(true, nil, s.proxyOmniaPost("np_profile_compile")))
	mux.HandleFunc("/api/v1/nexproxy/profile/apply", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_profile_apply")))
	mux.HandleFunc("/api/v1/nexproxy/profile/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_profile_rollback")))
	mux.HandleFunc("/api/v1/nexproxy/rulesets", s.handleOmniaAdminDual("np_rulesets_list", "np_rulesets_save"))
	mux.HandleFunc("/api/v1/nexproxy/rulesets/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_rulesets_delete")))
	mux.HandleFunc("/api/v1/nexproxy/rulesets/sync", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_rulesets_sync")))
	mux.HandleFunc("/api/v1/nexproxy/dns", s.handleOmniaDual("np_dns_get", "np_dns_save"))
	mux.HandleFunc("/api/v1/nexproxy/diagnostics/overview", s.requireAuth(false, nil, s.proxyOmniaGet("np_diag_overview")))
	mux.HandleFunc("/api/v1/nexproxy/diagnostics/connections", s.requireAuth(false, nil, s.proxyOmniaGet("np_diag_connections")))
	mux.HandleFunc("/api/v1/nexproxy/diagnostics/connections/close", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_diag_connection_close")))
	mux.HandleFunc("/api/v1/nexproxy/diagnostics/probe", s.requireAuth(true, nil, s.proxyOmniaPost("np_diag_probe")))
	mux.HandleFunc("/api/v1/nexproxy/diagnostics/logs", s.requireAuth(false, nil, s.proxyOmniaGet("np_diag_logs")))
	mux.HandleFunc("/api/v1/nexproxy/schedule", s.handleOmniaDual("np_schedule_get", "np_schedule_save"))
	mux.HandleFunc("/api/v1/nexproxy/schedule/run", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_schedule_run")))
	mux.HandleFunc("/api/v1/nexproxy/notify", s.handleOmniaDual("np_notify_get", "np_notify_save"))
	mux.HandleFunc("/api/v1/nexproxy/notify/test", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_notify_test")))
	// NexProxy R1 template-driven engine routes
	mux.HandleFunc("/api/v1/nexproxy/template", s.handleOmniaAdminDual("np_template_get", "np_template_save"))
	mux.HandleFunc("/api/v1/nexproxy/template/validate", s.requireAuth(true, nil, s.proxyOmniaPost("np_template_validate")))
	mux.HandleFunc("/api/v1/nexproxy/template/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_template_rollback")))
	mux.HandleFunc("/api/v1/nexproxy/template/restore-default", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_template_restore_default")))
	mux.HandleFunc("/api/v1/nexproxy/template/source", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_template_source_save")))
	mux.HandleFunc("/api/v1/nexproxy/template/sync", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_template_sync")))
	mux.HandleFunc("/api/v1/nexproxy/ops/generate", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_ops_generate")))
	mux.HandleFunc("/api/v1/nexproxy/ops/check", s.requireAuth(true, nil, s.proxyOmniaPost("np_ops_check")))
	mux.HandleFunc("/api/v1/nexproxy/ops/apply", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_ops_apply")))
	mux.HandleFunc("/api/v1/nexproxy/ops/one-click", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_ops_one_click")))
	mux.HandleFunc("/api/v1/nexproxy/ops/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_ops_rollback")))
	mux.HandleFunc("/api/v1/nexproxy/ops/active-config", s.requireAuth(false, nil, s.proxyOmniaGet("np_ops_active_config")))
	mux.HandleFunc("/api/v1/nexproxy/matrix", s.handleOmniaDual("np_matrix_get", "np_matrix_save"))
	mux.HandleFunc("/api/v1/nexproxy/rulesets/inventory", s.requireAuth(false, nil, s.proxyOmniaGet("np_rulesets_inventory")))
	mux.HandleFunc("/api/v1/nexproxy/rulesets/policy", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_rulesets_policy_save")))
	mux.HandleFunc("/api/v1/nexproxy/rulesets/sync-missing", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_rulesets_sync_missing")))
	mux.HandleFunc("/api/v1/nexproxy/core/upgrade", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("np_core_upgrade")))
	mux.HandleFunc("/api/v1/nexproxy/core/upgrade-online", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("np_core_upgrade_online")))
	mux.HandleFunc("/api/v1/nexproxy/core/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("np_core_rollback")))
	mux.HandleFunc("/api/v1/nexproxy/overview/metrics", s.requireAuth(false, nil, s.proxyOmniaGet("np_overview_metrics")))
	mux.HandleFunc("/api/v1/nexproxy/panel/state", s.handleOmniaDual("np_panel_state", "np_panel_state"))
	mux.HandleFunc("/api/v1/nexproxy/panel/mode", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_panel_mode")))
	mux.HandleFunc("/api/v1/nexproxy/panel/select", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("np_panel_select")))
	mux.HandleFunc("/api/v1/nexproxy/panel/test", s.requireAuth(true, nil, s.proxyOmniaPost("np_panel_test")))
	mux.HandleFunc("/api/v1/nexproxy/zashboard/status", s.requireAuth(false, nil, s.proxyOmniaGet("np_zashboard_status")))
	mux.HandleFunc("/api/v1/nexproxy/zashboard/install", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, func(w http.ResponseWriter, _ *http.Request, _ *auth.Session) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "ZA 面板固定随 NexProxy DEB 交付"})
	}))
	mux.HandleFunc("/api/v1/nexproxy/zashboard/", s.requireAuth(false, nil, s.handleZashboardStatic))
	mux.HandleFunc("/api/v1/nexproxy/clash-api/", s.requireAuth(false, nil, s.handleClashAPIProxy))
	// Omnia independent component UDS proxy layer (PRO-01..10)
	mux.HandleFunc("/api/v1/omnia/health", s.requireAuth(false, nil, s.proxyOmniaGet("health")))
	mux.HandleFunc("/api/v1/omnia/runtime", s.requireAuth(false, nil, s.proxyOmniaGet("runtime_status")))
	mux.HandleFunc("/api/v1/omnia/singbox/control", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("singbox_control")))
	mux.HandleFunc("/api/v1/omnia/singbox/select", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("select_singbox")))
	mux.HandleFunc("/api/v1/omnia/handoff", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("apply_handoff")))
	mux.HandleFunc("/api/v1/omnia/subscriptions", s.handleOmniaDual("subscriptions_list", "subscription_save"))
	mux.HandleFunc("/api/v1/omnia/subscriptions/fetch", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("subscription_fetch")))
	mux.HandleFunc("/api/v1/omnia/subscriptions/convert", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("convert_subscription")))
	mux.HandleFunc("/api/v1/omnia/nodes", s.requireAuth(false, nil, s.proxyOmniaGet("list_nodes")))
	mux.HandleFunc("/api/v1/omnia/policy-groups", s.handleOmniaDual("policy_groups_list", "policy_groups_save"))
	mux.HandleFunc("/api/v1/omnia/profiles", s.handleOmniaDual("profiles_list", "profile_save"))
	mux.HandleFunc("/api/v1/omnia/profiles/activate", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("profile_activate")))
	mux.HandleFunc("/api/v1/omnia/rulesets", s.requireAuth(false, nil, s.proxyOmniaGet("rulesets_list")))
	mux.HandleFunc("/api/v1/omnia/rulesets/sync", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("ruleset_sync")))
	mux.HandleFunc("/api/v1/omnia/dns", s.handleOmniaDual("dns_get", "dns_save"))
	mux.HandleFunc("/api/v1/omnia/diagnostics", s.handleOmniaDual("diagnostics", "diagnostics"))
	mux.HandleFunc("/api/v1/omnia/notify", s.handleOmniaDual("notify_get", "notify_save"))
	mux.HandleFunc("/api/v1/omnia/notify/test", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, func(w http.ResponseWriter, _ *http.Request, _ *auth.Session) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "通知统一由 NexVia 日志与告警配置"})
	}))
	mux.HandleFunc("/api/v1/omnia/backup", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost("backup_data")))
	// NP-04: NexProxy extended business APIs (O01..O03)
	mux.HandleFunc("/api/v1/omnia/subscriptions/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("subscription_delete")))
	mux.HandleFunc("/api/v1/omnia/subscriptions/policy", s.handleOmniaDual("sub_policy_get", "sub_policy_save"))
	mux.HandleFunc("/api/v1/omnia/nodes/save", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("node_save")))
	mux.HandleFunc("/api/v1/omnia/nodes/delete", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("node_delete")))
	mux.HandleFunc("/api/v1/omnia/nodes/probe", s.requireAuth(true, nil, s.proxyOmniaPost("node_probe")))
	mux.HandleFunc("/api/v1/omnia/config/generate", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("config_generate")))
	mux.HandleFunc("/api/v1/omnia/config/rollback", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost("config_rollback")))
	mux.HandleFunc("/api/v1/omnia/dashboard", s.handleOmniaDual("dashboard_get", "dashboard_save"))
	mux.HandleFunc("/api/v1/omnia/rulesets/policy", s.handleOmniaDual("ruleset_policy_get", "ruleset_policy_save"))
	mux.HandleFunc("/api/v1/omnia/connectivity/probe", s.requireAuth(true, nil, s.proxyOmniaPost("connectivity_probe")))

	// Keep optional application documents off the management origin during the base-router phase.
	mux.HandleFunc("/app-ui/", s.requireAuth(false, nil, func(w http.ResponseWriter, r *http.Request, _ *auth.Session) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": contract.OptionalOperationDisabled})
	}))

	if s.WebDir != "" {
		fs := http.FileServer(http.Dir(s.WebDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			clean := filepath.Clean(r.URL.Path)
			target := filepath.Join(s.WebDir, clean)
			if st, err := os.Stat(target); err == nil && !st.IsDir() {
				fs.ServeHTTP(w, r)
				return
			}
			http.ServeFile(w, r, filepath.Join(s.WebDir, "index.html"))
		})
	}
	return mux
}

// serveNexProxyWeb preserves the existing independent frontend implementation.
// It is deliberately not registered on the management router while the app trust boundary is open.
func (s *Server) serveNexProxyWeb(w http.ResponseWriter, r *http.Request, _ *auth.Session) {
	webRoot := os.Getenv("NEXVIA_NEXPROXY_WEB_DIR")
	if webRoot == "" {
		webRoot = "/usr/share/nexvia/apps/nexproxy/web"
	}
	rel := strings.TrimPrefix(r.URL.Path, "/app-ui/nexproxy/")
	if rel == "" {
		rel = "index.html"
	}
	realRoot, rErr := filepath.EvalSymlinks(webRoot)
	if rErr != nil {
		http.NotFound(w, r)
		return
	}
	clean := filepath.Clean("/" + rel)
	target := filepath.Join(realRoot, clean)
	if !strings.HasPrefix(target, realRoot+string(filepath.Separator)) && target != realRoot {
		http.Error(w, "forbidden path", http.StatusForbidden)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'")
	if st, err := os.Stat(target); err == nil && !st.IsDir() {
		// AUD-P1-009: Reject symlinks escaping webRoot
		realTarget, tErr := filepath.EvalSymlinks(target)
		if tErr != nil || (realTarget != realRoot && !strings.HasPrefix(realTarget, realRoot+string(filepath.Separator))) {
			http.Error(w, "forbidden symlink escape", http.StatusForbidden)
			return
		}
		http.ServeFile(w, r, realTarget)
		return
	}
	for _, fallback := range []string{"index.html", "nexproxy.html"} {
		idx := filepath.Join(realRoot, fallback)
		if _, err := os.Stat(idx); err == nil {
			realIdx, iErr := filepath.EvalSymlinks(idx)
			if iErr == nil && (realIdx == realRoot || strings.HasPrefix(realIdx, realRoot+string(filepath.Separator))) {
				http.ServeFile(w, r, realIdx)
				return
			}
		}
	}
	http.NotFound(w, r)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) requireAuth(needCSRF bool, allowed []auth.Role, next func(http.ResponseWriter, *http.Request, *auth.Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Explicitly ignore X-Forwarded-User / X-Auth-User headers (T04-06)
		c, err := r.Cookie("nexvia_sid")
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		sess, err := s.Auth.ValidateSession(c.Value)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if needCSRF && r.Header.Get("X-CSRF-Token") != sess.CSRFToken {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf_failed"})
			return
		}
		if len(allowed) > 0 {
			ok := false
			for _, role := range allowed {
				if sess.Role == role {
					ok = true
					break
				}
			}
			if !ok {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_role"})
				return
			}
		}
		next(w, r, sess)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctlOK := false
	if s.CtlSocketPath != "" {
		if resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "health"}, 2*time.Second); err == nil && resp.OK {
			ctlOK = true
		}
	}
	initSt := s.Auth.InitStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"service":          "nexvia-api",
		"version":          version,
		"contract_version": contract.ContractVersion,
		"ctl_connected":    ctlOK,
		"initialized":      initSt.Initialized,
	})
}

type bootstrapPortsState struct {
	LANIface  string   `json:"lan_iface,omitempty"`
	LANIfaces []string `json:"lan_ifaces,omitempty"`
	WANIface  string   `json:"wan_iface,omitempty"`
	WANMode   string   `json:"wan_mode,omitempty"`
	LANCIDR   string   `json:"lan_cidr,omitempty"`
	MgmtIP    string   `json:"mgmt_ip,omitempty"`
	UpdatedAt string   `json:"updated_at,omitempty"`
}

func readBootstrapPorts() *bootstrapPortsState {
	raw, err := os.ReadFile("/var/lib/nexvia/bootstrap_ports.json")
	if err != nil {
		return nil
	}
	var st bootstrapPortsState
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil
	}
	if st.LANIface == "" && st.WANIface == "" && st.LANCIDR == "" {
		return nil
	}
	return &st
}

func (s *Server) handleInitStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	hostname, _ := os.Hostname()
	initSt := s.Auth.InitStatus()
	ifaces := discoverPhysicalInterfaces()
	boot := readBootstrapPorts()
	defaultLAN := initwizard.DefaultLANSubnet
	if boot != nil && boot.LANCIDR != "" {
		defaultLAN = boot.LANCIDR
	}
	resp := map[string]any{
		"initialized": initSt.Initialized,
		"lan_prefix":  initSt.LANPrefix,
		"default_lan": defaultLAN,
		"hostname":    hostname,
		"interfaces":  ifaces,
		"mgmt_listen": s.ListenAddr,
	}
	if boot != nil {
		resp["console_bound"] = boot
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleInitApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	if s.Auth.InitStatus().Initialized {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "already_initialized"})
		return
	}
	var req initwizard.InitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if len(req.AllPhysicalPorts) == 0 {
		req.AllPhysicalPorts = discoverPhysicalInterfaces()
	}
	// N3710-D01: Inherit console-bound LAN/WAN/CIDR when Web wizard leaves them unspecified
	if boot := readBootstrapPorts(); boot != nil {
		if req.LANPrefix == "" && boot.LANCIDR != "" {
			req.LANPrefix = boot.LANCIDR
		}
		if len(req.BoundPorts) == 0 {
			if len(boot.LANIfaces) > 0 {
				req.BoundPorts = append([]string{}, boot.LANIfaces...)
			} else if boot.LANIface != "" {
				req.BoundPorts = []string{boot.LANIface}
			}
		}
		if req.WANInterface == "" && boot.WANIface != "" {
			req.WANInterface = boot.WANIface
		}
		if req.WANMode == "" && boot.WANMode != "" {
			req.WANMode = boot.WANMode
		}
	}
	mach := initwizard.NewMachine()
	res, err := mach.Apply(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	// Build initial minimal safe BaseConfig (zero optional components, WAN default drop, default .100-.199 DHCP pool).
	lanPfx, _ := netip.ParsePrefix(res.LANPrefix)
	lanIP := lanPfx.Addr().String()
	dhcpStart, dhcpEnd := "", ""
	if lanPfx.Addr().Is4() && lanPfx.Bits() == 24 {
		b4 := lanPfx.Masked().Addr().As4()
		dhcpStart = netip.AddrFrom4([4]byte{b4[0], b4[1], b4[2], 100}).String()
		dhcpEnd = netip.AddrFrom4([4]byte{b4[0], b4[1], b4[2], 199}).String()
	}
	var initialWANs []domain.WANConfig
	if req.WANInterface != "" && req.WANMode != "none" {
		wMode := domain.WANModeDHCP
		if req.WANMode == string(domain.WANModePPPoE) {
			wMode = domain.WANModePPPoE
		} else if req.WANMode == string(domain.WANModeStatic) {
			wMode = domain.WANModeStatic
		}
		initialWANs = append(initialWANs, domain.WANConfig{
			Name:         "wan1",
			Interface:    req.WANInterface,
			Mode:         wMode,
			MTU:          1500,
			RouteTable:   201,
			EnableIPv6PD: true,
		})
	}
	initialCfg := domain.BaseConfig{
		Version: 0,
		WANs:    initialWANs,
		LANs: []domain.LANConfig{
			{
				Name:          "lan1",
				BridgeName:    "br_lan1",
				Members:       req.BoundPorts,
				CIDR:          res.LANPrefix,
				DHCPEnabled:   dhcpStart != "",
				DHCPStart:     dhcpStart,
				DHCPEnd:       dhcpEnd,
				DHCPLeaseTime: "12h",
				IsManagement:  true,
			},
		},
		Policy: domain.PolicyConfig{
			PreserveNAT66Zero: true,
			DisableBridgeNF:   true,
		},
		Security: domain.SecurityConfig{
			WANDefaultDrop:   true,
			CrossLANIsolated: true,
		},
		DNS: domain.BaseDNSConfig{
			LocalDomain:      "lan",
			ListenAddrs:      []string{lanIP},
			UnboundConfigDir: "/etc/unbound/nexvia",
			Upstreams: []domain.UpstreamDNS{
				{Name: "default-dot", Address: "1.1.1.1", Port: 853, DoT: true, TLSName: "cloudflare-dns.com", IsPrimary: true},
				{Name: "default-dot-backup", Address: "1.0.0.1", Port: 853, DoT: true, TLSName: "one.one.one.one"},
			},
			NoPlaintextFallback: true,
		},
	}

	var ctlCommitted bool
	var ctlDetail string
	if s.CtlSocketPath != "" {
		payload, _ := json.Marshal(map[string]any{
			"expected_version": 0,
			"config":           initialCfg,
		})
		resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{
			Action:  "commit_base_config",
			OpID:    "init-wizard-v1",
			Payload: payload,
		}, 10*time.Second)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable: " + err.Error()})
			return
		}
		if !resp.OK {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ctl_commit_rejected: " + resp.Error})
			return
		}
		ctlCommitted = true
		ctlDetail = string(resp.Data)
	}

	if err := s.Auth.CreateUser(req.AdminUsername, req.AdminPassword, auth.RoleSuperAdmin); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := s.Auth.MarkInitialized(res.LANPrefix, s.ListenAddr); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.Auth.RecordAudit(req.AdminUsername, auth.RoleSuperAdmin, "first_boot_init", "OK", "lan="+res.LANPrefix)

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	sess, err := s.Auth.Login(host, req.AdminUsername, req.AdminPassword)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "auto_login_failed"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "nexvia_sid",
		Value:    sess.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"initialized":   true,
		"username":      sess.Username,
		"role":          sess.Role,
		"csrf_token":    sess.CSRFToken,
		"result":        res,
		"ctl_committed": ctlCommitted,
		"ctl_detail":    json.RawMessage(defaultJSON(ctlDetail)),
	})
}

func defaultJSON(s string) string {
	if strings.TrimSpace(s) == "" {
		return "{}"
	}
	return s
}

func discoverPhysicalInterfaces() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return []string{}
	}
	var out []string
	for _, i := range ifaces {
		if !adapter.IsPhysicalNIC(i.Name) {
			continue
		}
		out = append(out, i.Name)
	}
	return out
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		TOTPCode string `json:"totp_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	sess, err := s.Auth.Login(host, body.Username, body.Password, body.TOTPCode)
	if err != nil {
		if errors.Is(err, auth.ErrTOTPRequired) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "totp_required"})
			return
		}
		if errors.Is(err, auth.ErrRateLimited) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_credentials"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "nexvia_sid",
		Value:    sess.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"username":   sess.Username,
		"role":       sess.Role,
		"csrf_token": sess.CSRFToken,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if err := s.Auth.RevokeSession(sess.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session_revoke_failed"})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "logout", "OK", "session_revoked")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	writeJSON(w, http.StatusOK, map[string]any{
		"username":   sess.Username,
		"role":       sess.Role,
		"csrf_token": sess.CSRFToken,
	})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	hostname, _ := os.Hostname()
	initSt := s.Auth.InitStatus()
	ctlOK := false
	if s.CtlSocketPath != "" {
		if resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "health"}, 2*time.Second); err == nil && resp.OK {
			ctlOK = true
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"hostname":         hostname,
		"go_version":       runtime.Version(),
		"api_version":      version,
		"contract_version": contract.ContractVersion,
		"role":             sess.Role,
		"backup_key_hint":  auth.MaskForRole(sess.Role, "age1nexvia-configured"),
		"omnia_installed":  s.omniaInstalled(),
		"ctl_connected":    ctlOK,
		"initialized":      initSt.Initialized,
		"lan_prefix":       initSt.LANPrefix,
	})
}

func (s *Server) handleOverviewFull(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	hostname, _ := os.Hostname()
	initSt := s.Auth.InitStatus()
	ctlOK := false
	callOpt := func(action string) json.RawMessage {
		if s.CtlSocketPath == "" {
			return json.RawMessage("null")
		}
		resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: action}, 4*time.Second)
		if err != nil || !resp.OK || len(resp.Data) == 0 {
			return json.RawMessage("null")
		}
		ctlOK = true
		return resp.Data
	}
	// V03: Query real ctl-probed components_list instead of stale in-memory default catalog
	var compList any = nil
	if rawComp := callOpt("components_list"); string(rawComp) != "null" {
		var env struct {
			Components json.RawMessage `json:"components"`
		}
		if json.Unmarshal(rawComp, &env) == nil && len(env.Components) > 0 {
			compList = env.Components
		}
	}
	quality := "OK"
	if !ctlOK {
		quality = "DEGRADED_CTL_UNAVAILABLE"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"hostname":         hostname,
		"api_version":      version,
		"contract_version": contract.ContractVersion,
		"role":             sess.Role,
		"initialized":      initSt.Initialized,
		"lan_prefix":       initSt.LANPrefix,
		"omnia_installed":  s.omniaInstalled(),
		"ctl_connected":    ctlOK,
		"quality":          quality,
		"sampled_at_utc":   time.Now().UTC().Format(time.RFC3339),
		"components":       compList,
		"audit_count":      len(s.Auth.AuditLog()),
		"runtime_state":    callOpt("get_runtime_state"),
		"resources":        callOpt("get_host_resources"),
		"base_config":      sanitizeBaseConfigPayload(callOpt("get_base_config"), sess.Role),
		"dhcp_leases":      callOpt("read_dhcp_leases"),
		"iplist":           callOpt("iplist_status"),
	})
}

func (s *Server) handleRuntimeStatus(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	if s.CtlSocketPath == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "ctl_socket_not_configured"})
		return
	}
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "get_runtime_state"}, 5*time.Second)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
		return
	}
	if !resp.OK {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": resp.Error})
		return
	}
	writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
}

func sanitizeBaseConfigPayload(raw json.RawMessage, role auth.Role) json.RawMessage {
	if len(raw) == 0 || string(raw) == "null" {
		return raw
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(raw, &env); err != nil {
		return raw
	}
	cfgRaw, ok := env["config"]
	if !ok {
		return raw
	}
	var cfg domain.BaseConfig
	if err := json.Unmarshal(cfgRaw, &cfg); err != nil {
		return raw
	}
	// AUD-P1-010: Project & mask long-term secrets for ALL roles (readonly, operator, superadmin).
	redacted := cfg.SanitizedForRole(string(role))
	if b, err := json.Marshal(redacted); err == nil {
		env["config"] = b
		if out, err := json.Marshal(env); err == nil {
			return out
		}
	}
	return raw
}

func ctlErrorHTTPStatus(errMsg string) int {
	if strings.Contains(errMsg, "config_recovery_required") {
		return http.StatusServiceUnavailable
	}
	if strings.Contains(errMsg, "conflict") || strings.Contains(errMsg, "high_risk_requires_trial") {
		return http.StatusConflict
	}
	return http.StatusBadRequest
}

func (s *Server) checkOperatorMgmtScope(sess *auth.Session, raw json.RawMessage) (int, string) {
	if sess.Role != auth.RoleOperator {
		return 0, ""
	}
	var body struct {
		Config domain.BaseConfig `json:"config"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return http.StatusBadRequest, "invalid_json"
	}
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "get_base_config"}, 5*time.Second)
	if err != nil {
		return http.StatusBadGateway, "control_plane_unavailable"
	}
	if !resp.OK {
		return http.StatusBadRequest, resp.Error
	}
	var curEnv struct {
		Config domain.BaseConfig `json:"config"`
	}
	if err := json.Unmarshal(resp.Data, &curEnv); err == nil {
		if touched, reason := domain.TouchesManagementScope(curEnv.Config, body.Config); touched {
			return http.StatusForbidden, "forbidden_management_scope: " + reason
		}
	}
	return 0, ""
}

func (s *Server) handleBaseConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.requireAuth(false, nil, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
			resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "get_base_config"}, 5*time.Second)
			if err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
				return
			}
			if !resp.OK {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": resp.Error})
				return
			}
			writeJSON(w, http.StatusOK, sanitizeBaseConfigPayload(resp.Data, sess.Role))
		})(w, r)
	case http.MethodPost:
		s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
			var raw json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
				return
			}
			if code, msg := s.checkOperatorMgmtScope(sess, raw); code != 0 {
				s.Auth.RecordAudit(sess.Username, sess.Role, "commit_base_config", "FORBIDDEN", msg)
				writeJSON(w, code, map[string]string{"error": msg})
				return
			}
			opID := r.Header.Get("Idempotency-Key")
			resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "commit_base_config", OpID: opID, Payload: raw}, 15*time.Second)
			if err != nil {
				s.Auth.RecordAudit(sess.Username, sess.Role, "commit_base_config", "CTL_UNAVAILABLE", err.Error())
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
				return
			}
			if !resp.OK {
				s.Auth.RecordAudit(sess.Username, sess.Role, "commit_base_config", "REJECTED", resp.Error)
				writeJSON(w, ctlErrorHTTPStatus(resp.Error), map[string]string{"error": resp.Error})
				return
			}
			s.Auth.RecordAudit(sess.Username, sess.Role, "commit_base_config", "OK", "op_id="+opID)
			writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
		})(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}

func (s *Server) handleTrialApply(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var raw json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if code, msg := s.checkOperatorMgmtScope(sess, raw); code != 0 {
		s.Auth.RecordAudit(sess.Username, sess.Role, "begin_trial", "FORBIDDEN", msg)
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}
	opID := r.Header.Get("Idempotency-Key")
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "begin_trial", OpID: opID, Payload: raw}, 15*time.Second)
	if err != nil {
		s.Auth.RecordAudit(sess.Username, sess.Role, "begin_trial", "CTL_UNAVAILABLE", err.Error())
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
		return
	}
	if !resp.OK {
		s.Auth.RecordAudit(sess.Username, sess.Role, "begin_trial", "REJECTED", resp.Error)
		writeJSON(w, ctlErrorHTTPStatus(resp.Error), map[string]string{"error": resp.Error})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "begin_trial", "OK", "op_id="+opID)
	writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
}

func (s *Server) handleConfirmTrial(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		TrialID         string `json:"trial_id"`
		AuthEntry       string `json:"auth_entry"`
		ExpectedVersion int64  `json:"expected_version"`
		ReauthPassword  string `json:"reauth_password"`
		CandidateSHA256 string `json:"candidate_sha256"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if body.ReauthPassword == "" || s.Auth.VerifyPassword(sess.Username, body.ReauthPassword) != nil {
		s.Auth.RecordAudit(sess.Username, sess.Role, "confirm_trial", "REAUTH_FAILED", "invalid_reauth_password")
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "reauth_failed"})
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"trial_id":         body.TrialID,
		"auth_entry":       body.AuthEntry,
		"expected_version": body.ExpectedVersion,
		"authenticated":    true,
		"candidate_sha256": body.CandidateSHA256,
	})
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "confirm_trial", Payload: payload}, 15*time.Second)
	if err != nil {
		s.Auth.RecordAudit(sess.Username, sess.Role, "confirm_trial", "CTL_UNAVAILABLE", err.Error())
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
		return
	}
	if !resp.OK {
		s.Auth.RecordAudit(sess.Username, sess.Role, "confirm_trial", "REJECTED", resp.Error)
		writeJSON(w, ctlErrorHTTPStatus(resp.Error), map[string]string{"error": resp.Error})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "confirm_trial", "OK", "reauth_verified")
	writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	all := s.Auth.ListSessions()
	if sess.Role != auth.RoleSuperAdmin {
		filtered := make([]auth.SessionSummary, 0)
		for _, item := range all {
			if item.Username == sess.Username {
				filtered = append(filtered, item)
			}
		}
		all = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": all})
}

func (s *Server) handleSessionRevoke(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		Reference string `json:"reference"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Reference == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_session_reference"})
		return
	}
	if err := s.Auth.RevokeSessionReference(sess, body.Reference); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, auth.ErrForbidden) {
			status = http.StatusForbidden
		}
		if errors.Is(err, auth.ErrUnauthorized) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": "session_revoke_failed"})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "revoke_session", "OK", "session_revoked")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleUserPassword(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		Username        string `json:"username"`
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	target := body.Username
	if target == "" {
		target = sess.Username
	}
	if target != sess.Username && sess.Role != auth.RoleSuperAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_role"})
		return
	}
	if err := s.Auth.VerifyPassword(sess.Username, body.CurrentPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_current_password"})
		return
	}
	if err := s.Auth.ChangePassword(target, body.NewPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "change_password", "OK", "target="+target+" sessions_revoked=true")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "username": target, "sessions_revoked": true})
}

func (s *Server) handleUserDisable(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		Username string `json:"username"`
		Disabled bool   `json:"disabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if err := s.Auth.SetUserDisabled(body.Username, body.Disabled); err != nil {
		if errors.Is(err, auth.ErrLastSuperAdmin) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "set_user_disabled", "OK", fmt.Sprintf("target=%s disabled=%v", body.Username, body.Disabled))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "username": body.Username, "disabled": body.Disabled})
}

func (s *Server) handleTOTPSetup(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || s.Auth.VerifyPassword(sess.Username, body.CurrentPassword) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_current_password"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	sec, codes, err := s.Auth.SetupTOTP(sess.Username)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "totp_setup", "OK", "pending_confirmation")
	writeJSON(w, http.StatusOK, map[string]any{
		"username":       sess.Username,
		"secret":         sec,
		"otpauth_uri":    fmt.Sprintf("otpauth://totp/Nexvia:%s?secret=%s&issuer=Nexvia", sess.Username, sec),
		"recovery_codes": codes,
	})
}

func (s *Server) handleTOTPVerify(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if !s.Auth.ConfirmTOTP(sess.Username, body.Code, time.Now()) {
		s.Auth.RecordAudit(sess.Username, sess.Role, "totp_verify", "FAILED", "invalid_code")
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_totp_code"})
		return
	}
	s.Auth.RecordAudit(sess.Username, sess.Role, "totp_verify", "OK", "verified")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "verified": true, "sessions_revoked": true})
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.requireAuth(false, nil, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
			writeJSON(w, http.StatusOK, map[string]any{"users": s.Auth.ListUsers()})
		})(w, r)
	case http.MethodPost:
		s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
			var body struct {
				Username string    `json:"username"`
				Password string    `json:"password"`
				Role     auth.Role `json:"role"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
				return
			}
			if err := s.Auth.CreateUser(body.Username, body.Password, body.Role); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			s.Auth.RecordAudit(sess.Username, sess.Role, "create_user", "OK", "target="+body.Username)
			writeJSON(w, http.StatusCreated, map[string]any{"username": body.Username, "role": body.Role})
		})(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}

func (s *Server) handleUserByName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	target := strings.TrimPrefix(r.URL.Path, "/api/v1/users/")
	s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if err := s.Auth.DeleteUser(target); err != nil {
			if errors.Is(err, auth.ErrLastSuperAdmin) {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		s.Auth.RecordAudit(sess.Username, sess.Role, "delete_user", "OK", "target="+target)
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})(w, r)
}

func (s *Server) handleBackupDownload(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method_not_allowed"})
		return
	}
	name := r.URL.Query().Get("name")
	payload, _ := json.Marshal(map[string]string{"name": name})
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "backup_download", Payload: payload}, 15*time.Second)
	if err != nil || !resp.OK {
		writeJSON(w, 400, map[string]string{"error": "backup_download_failed"})
		return
	}
	var result struct {
		Archive []byte `json:"archive"`
	}
	if err := json.Unmarshal(resp.Data, &result); err != nil || len(result.Archive) == 0 {
		writeJSON(w, 502, map[string]string{"error": "invalid_backup_response"})
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(result.Archive)
	s.Auth.RecordAudit(sess.Username, sess.Role, "backup_download", "OK", "encrypted archive")
}

func (s *Server) handleBackupUpload(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	r.Body = http.MaxBytesReader(w, r.Body, 2*backup.MaxEncryptedBytes)
	s.proxyCtl("backup_upload")(w, r, sess)
}

func (s *Server) proxyCtl(action string) func(http.ResponseWriter, *http.Request, *auth.Session) {
	return func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		if contract.IsOptionalOperationDisabled(action) {
			s.Auth.RecordAudit(sess.Username, sess.Role, action, "REJECTED", contract.OptionalOperationDisabled)
			writeJSON(w, http.StatusForbidden, map[string]string{"error": contract.OptionalOperationDisabled})
			return
		}
		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if isAppAction(action) {
			w.Header().Set("Cache-Control", "no-store")
			if sess.Role != auth.RoleSuperAdmin && (appDiagnosticRequiresAdmin(action, raw) || appRawComposeRequiresAdmin(action, raw)) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "extension_admin_required"})
				return
			}
		}
		opID := r.Header.Get("Idempotency-Key")
		resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: action, OpID: opID, Payload: raw}, ipc.ActionResponseTimeout(action))
		if err != nil {
			s.Auth.RecordAudit(sess.Username, sess.Role, action, "CTL_UNAVAILABLE", err.Error())
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
			return
		}
		if !resp.OK {
			code := ctlErrorHTTPStatus(resp.Error)
			detail := resp.Error
			if isAppAction(action) {
				detail = redactAppDiagnosticText(detail)
			}
			s.Auth.RecordAudit(sess.Username, sess.Role, action, "REJECTED", detail)
			writeJSON(w, code, map[string]string{"error": detail})
			return
		}
		s.Auth.RecordAudit(sess.Username, sess.Role, action, "OK", "op_id="+opID)
		if isAppAction(action) {
			writeJSON(w, http.StatusOK, projectAppResponse(resp.Data, action, sess.Role))
		} else {
			writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
		}
	}
}

func (s *Server) proxyCtlGet(action string) func(http.ResponseWriter, *http.Request, *auth.Session) {
	return func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		if isAppAction(action) {
			w.Header().Set("Cache-Control", "no-store")
		}
		if s.CtlSocketPath == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "ctl_socket_not_configured"})
			return
		}
		resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: action}, 5*time.Second)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
			return
		}
		if !resp.OK {
			cleanErr, _ := ops.RedactSensitiveText(resp.Error)
			if isAppAction(action) {
				cleanErr = redactAppDiagnosticText(resp.Error)
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": cleanErr})
			return
		}
		if isAppAction(action) {
			w.Header().Set("Cache-Control", "no-store")
			writeJSON(w, http.StatusOK, projectAppResponse(resp.Data, action, sess.Role))
		} else {
			writeJSON(w, http.StatusOK, sanitizeJSONSecrets(resp.Data))
		}
	}
}

func (s *Server) handleDHCPLeases(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	if s.CtlSocketPath == "" {
		writeJSON(w, http.StatusOK, map[string]any{"leases": []any{}})
		return
	}
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "read_dhcp_leases"}, 5*time.Second)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
		return
	}
	if !resp.OK {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": resp.Error})
		return
	}
	writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
}

func (s *Server) handleMaintSSH(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.requireAuth(false, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtlGet("maint_ssh_get"))(w, r)
	case http.MethodPost:
		s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyCtl("maint_ssh_save"))(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	writeJSON(w, http.StatusOK, map[string]any{"entries": s.Auth.AuditLog()})
}

func (s *Server) omniaInstalled() bool {
	sock := s.OmniaSocket
	if sock == "" {
		sock = contract.OmniaSocketPath
	}
	_, err := os.Stat(sock)
	return err == nil
}

func (s *Server) handleComponents(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if s.CtlSocketPath != "" {
		if resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "components_list"}, 5*time.Second); err == nil && resp.OK {
			writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
			return
		}
	}
	mgr := s.Components
	if mgr == nil {
		mgr = components.NewManager()
	}
	writeJSON(w, http.StatusOK, map[string]any{"components": mgr.List()})
}

func (s *Server) omniaSocketPath() string {
	if s.OmniaSocket != "" {
		return s.OmniaSocket
	}
	return contract.OmniaSocketPath
}

func (s *Server) proxyOmniaGet(action string) func(http.ResponseWriter, *http.Request, *auth.Session) {
	return func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		if !s.omniaInstalled() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "omnia_not_installed"})
			return
		}
		resp, err := ipc.Call(s.omniaSocketPath(), ipc.Request{Action: action}, 10*time.Second)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "omnia_unavailable"})
			return
		}
		if !resp.OK {
			cleanErr, _ := ops.RedactSensitiveText(resp.Error)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": cleanErr})
			return
		}
		writeJSON(w, http.StatusOK, projectOmniaResponse(resp.Data, sess.Role))
	}
}

// sanitizeJSONSecrets recursively masks sensitive secret/token/password/uuid/private_key keys
// in proxied Omnia/NexProxy API responses (AUD-P1-010).
func sanitizeJSONSecrets(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || string(raw) == "null" {
		return raw
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return raw
	}
	scrubValue(v)
	if out, err := json.Marshal(v); err == nil {
		return out
	}
	return raw
}

func scrubValue(v any) {
	switch cur := v.(type) {
	case map[string]any:
		for k, val := range cur {
			lk := strings.ToLower(k)
			if lk == "password" || lk == "passwd" || lk == "secret" || lk == "uuid" ||
				lk == "telegram_bot_token" || lk == "nexbot_api_token" || lk == "clash_api_secret" || lk == "webhook_url" || lk == "private_key" || lk == "psk" ||
				lk == "api_token" || lk == "passphrase" || lk == "auth_str" {
				if s, ok := val.(string); ok && s != "" {
					cur[k] = "***CONFIGURED***"
					continue
				}
			}
			scrubValue(val)
		}
	case []any:
		for _, item := range cur {
			scrubValue(item)
		}
	}
}

// projectOmniaResponse additionally removes secret-bearing opaque data from ordinary roles.
func projectOmniaResponse(raw json.RawMessage, role auth.Role) json.RawMessage {
	if role == auth.RoleSuperAdmin {
		return sanitizeJSONSecrets(raw)
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return json.RawMessage("null")
	}
	redactOmniaProjection(value)
	scrubValue(value)
	projected, err := json.Marshal(value)
	if err != nil {
		return json.RawMessage("null")
	}
	return projected
}

func redactOmniaProjection(value any) {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			switch strings.ToLower(key) {
			case "payload", "url", "download_url", "browser_download_url", "config_json", "content", "params":
				if text, ok := item.(string); ok && text != "" {
					v[key] = "***CONFIGURED***"
					continue
				}
				if _, ok := item.(map[string]any); ok {
					v[key] = map[string]any{}
					continue
				}
			}
			redactOmniaProjection(item)
		}
	case []any:
		for _, item := range v {
			redactOmniaProjection(item)
		}
	}
}

func (s *Server) proxyOmniaPost(action string) func(http.ResponseWriter, *http.Request, *auth.Session) {
	return func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		if !s.omniaInstalled() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "omnia_not_installed"})
			return
		}
		var raw json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&raw)
		resp, err := ipc.Call(s.omniaSocketPath(), ipc.Request{Action: action, Payload: raw}, 20*time.Second)
		if err != nil {
			s.Auth.RecordAudit(sess.Username, sess.Role, "omnia:"+action, "UNAVAILABLE", err.Error())
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "omnia_unavailable"})
			return
		}
		if !resp.OK {
			cleanErr, _ := ops.RedactSensitiveText(resp.Error)
			s.Auth.RecordAudit(sess.Username, sess.Role, "omnia:"+action, "REJECTED", cleanErr)
			if sess.Role != auth.RoleSuperAdmin {
				cleanErr = "NexProxy 操作失败"
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": cleanErr})
			return
		}
		s.Auth.RecordAudit(sess.Username, sess.Role, "omnia:"+action, "OK", "")
		writeJSON(w, http.StatusOK, projectOmniaResponse(resp.Data, sess.Role))
	}
}

func (s *Server) handleOmniaAdminDual(getAction, postAction string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.requireAuth(false, nil, s.proxyOmniaGet(getAction))(w, r)
		case http.MethodPost:
			s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, s.proxyOmniaPost(postAction))(w, r)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		}
	}
}

func (s *Server) handleOmniaDual(getAction, postAction string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.requireAuth(false, nil, s.proxyOmniaGet(getAction))(w, r)
		case http.MethodPost:
			s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyOmniaPost(postAction))(w, r)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		}
	}
}

func (s *Server) handleSubnetCalc(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	cidr := r.URL.Query().Get("cidr")
	info, err := ops.CalculateSubnet(cidr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleIPLookup(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	payload, _ := json.Marshal(map[string]string{"ip": r.URL.Query().Get("ip")})
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "diag_iplookup", Payload: payload}, 5*time.Second)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
		return
	}
	if !resp.OK {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": resp.Error})
		return
	}
	writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	scope := r.URL.Query().Get("scope")
	if scope == "" {
		scope = "system"
	}
	payload, _ := json.Marshal(map[string]any{"scope": scope, "limit": 80})
	resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "read_logs", Payload: payload}, 8*time.Second)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
		return
	}
	if !resp.OK {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": resp.Error})
		return
	}
	writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
}

// handleScheduleMutation derives permission from the authenticated session and a fresh password.
// The controller rechecks the authoritative task action while holding its manager lock.
func (s *Server) handleScheduleMutation(action string) func(http.ResponseWriter, *http.Request, *auth.Session) {
	return func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		var password string
		_ = json.Unmarshal(payload["reauth_password"], &password)
		delete(payload, "reauth_password")
		delete(payload, "authorized_disruptive")
		authorized := false
		if password != "" {
			if sess.Role != auth.RoleSuperAdmin || s.Auth.VerifyPassword(sess.Username, password) != nil {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "reauth_failed"})
				return
			}
			authorized = true
		}
		payload["authorized_disruptive"], _ = json.Marshal(authorized)
		body, _ := json.Marshal(payload)
		r.Body = io.NopCloser(bytes.NewReader(body))
		s.proxyCtl(action)(w, r, sess)
	}
}

func (s *Server) handleSchedules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.requireAuth(false, nil, s.proxyCtlGet("sys_sched_list"))(w, r)
	case http.MethodPost:
		s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.handleScheduleMutation("sys_sched_save"))(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}

func (s *Server) handleOmniaStatus(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	installed := s.omniaInstalled()
	writeJSON(w, http.StatusOK, map[string]any{
		"installed":        installed,
		"contract_version": contract.ContractVersion,
		"socket":           contract.OmniaSocketPath,
		"status":           map[bool]string{true: "READY", false: "NOT_INSTALLED"}[installed],
	})
}

// validateMgmtListenAddr enforces LAN/loopback-only management binding (never wildcard WAN).
func validateMgmtListenAddr(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid listen address %q: %w", addr, err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "*" {
		return fmt.Errorf("security baseline violation: wildcard listen %q is forbidden (bind explicit LAN or loopback IP only)", addr)
	}
	return nil
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8443", "Listen address (explicit LAN or loopback IP only, never 0.0.0.0/WAN)")
	ctlSock := flag.String("ctl-socket", "/run/nexvia/ctl.sock", "nexvia-ctl UDS socket path")
	stateDir := flag.String("state-dir", "/var/lib/nexvia-api", "Persistent SQLite auth/init & TLS cert directory (owned by nexvia)")
	webDir := flag.String("web-dir", "/usr/share/nexvia/web", "Static Vue 3 dist directory")
	tlsAuto := flag.Bool("tls-auto", true, "Serve HTTPS with auto-generated LAN self-signed TLS cert if cert/key absent")
	tlsCert := flag.String("tls-cert", "", "Optional explicit TLS certificate PEM path")
	tlsKey := flag.String("tls-key", "", "Optional explicit TLS private key PEM path")
	bootstrapUser := flag.String("bootstrap-user", "", "Optional initial superadmin username for isolated test")
	bootstrapPass := flag.String("bootstrap-pass", "", "Optional initial superadmin password (>=10 chars)")
	cookieSecure := flag.Bool("cookie-secure", true, "Set Secure flag on session cookies")
	showVersion := flag.Bool("version", false, "Print version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-api %s (contract %s)\n", version, contract.ContractVersion)
		return
	}

	if err := validateMgmtListenAddr(*listen); err != nil {
		log.Fatalf("%v", err)
	}

	var mgr *auth.Manager
	var err error
	if *stateDir != "" {
		mgr, err = auth.OpenPersistentManager(filepath.Join(*stateDir, "auth.db"))
		if err != nil {
			log.Fatalf("open persistent auth db: %v", err)
		}
		defer mgr.Close()
	} else {
		mgr = auth.NewManager()
	}

	if *bootstrapUser != "" && *bootstrapPass != "" {
		if err := mgr.CreateUser(*bootstrapUser, *bootstrapPass, auth.RoleSuperAdmin); err != nil {
			log.Fatalf("bootstrap user: %v", err)
		}
	}

	srv := &Server{
		Auth:          mgr,
		Components:    components.NewManager(),
		CtlSocketPath: *ctlSock,
		WebDir:        *webDir,
		ListenAddr:    *listen,
		CookieSecure:  *cookieSecure,
	}

	httpSrv := &http.Server{
		Addr:              *listen,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	lc := net.ListenConfig{
		Control: func(network, address string, c syscall.RawConn) error {
			var ctrlErr error
			_ = c.Control(func(fd uintptr) {
				// Allow binding explicit management LAN IP (e.g. 10.10.10.1:8443) during early boot
				// before systemd-networkd finishes bringing up br_lan1.
				ctrlErr = unix.SetsockoptInt(int(fd), unix.SOL_IP, unix.IP_FREEBIND, 1)
			})
			return ctrlErr
		},
	}
	ln, err := lc.Listen(context.Background(), "tcp", *listen)
	if err != nil {
		log.Fatalf("listen %s: %v", *listen, err)
	}

	if *tlsAuto || (*tlsCert != "" && *tlsKey != "") {
		certPath := *tlsCert
		keyPath := *tlsKey
		if certPath == "" {
			certPath = filepath.Join(*stateDir, "tls", "server.crt")
		}
		if keyPath == "" {
			keyPath = filepath.Join(*stateDir, "tls", "server.key")
		}
		host, _, _ := net.SplitHostPort(*listen)
		if err := auth.EnsureSelfSignedCert(certPath, keyPath, []string{host}); err != nil {
			log.Fatalf("ensure tls cert: %v", err)
		}
		httpSrv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
		log.Printf("nexvia-api %s listening HTTPS on https://%s (web=%s, ctl=%s, uid=%d, contract=%s)", version, *listen, *webDir, *ctlSock, os.Getuid(), contract.ContractVersion)
		if err := httpSrv.ServeTLS(ln, certPath, keyPath); err != nil {
			log.Fatalf("listen tls: %v", err)
		}
		return
	}

	log.Printf("nexvia-api %s listening HTTP on http://%s (web=%s, ctl=%s, uid=%d, contract=%s)", version, *listen, *webDir, *ctlSock, os.Getuid(), contract.ContractVersion)
	if err := httpSrv.Serve(ln); err != nil {
		log.Fatalf("listen: %v", err)
	}
}

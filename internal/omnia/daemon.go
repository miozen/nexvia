package omnia

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/ipc"
	npcp "github.com/miozen/nexvia/internal/nexproxy/controlplane"
	npconv "github.com/miozen/nexvia/internal/nexproxy/convert"
	npcore "github.com/miozen/nexvia/internal/nexproxy/coremgr"
	npdiag "github.com/miozen/nexvia/internal/nexproxy/diagnostics"
	npgen "github.com/miozen/nexvia/internal/nexproxy/generator"
	npprof "github.com/miozen/nexvia/internal/nexproxy/profile"
	nprs "github.com/miozen/nexvia/internal/nexproxy/ruleset"
	npsched "github.com/miozen/nexvia/internal/nexproxy/scheduler"
	npsel "github.com/miozen/nexvia/internal/nexproxy/selector"
	npstore "github.com/miozen/nexvia/internal/nexproxy/storage"
	npsub "github.com/miozen/nexvia/internal/nexproxy/subscription"
	npsup "github.com/miozen/nexvia/internal/nexproxy/supervisor"
	"github.com/miozen/nexvia/internal/notify"
	"github.com/miozen/nexvia/internal/omnia/convert"
	omniart "github.com/miozen/nexvia/internal/omnia/runtime"
	"github.com/miozen/nexvia/internal/store"
)

// Daemon implements Nexvia's frozen v1.0.0 contract over /run/nexvia/omnia.sock (0660 UDS).
type Daemon struct {
	SocketPath    string
	SocketGroup   string
	CtlSocketPath string
	SingBoxBin    string
	Store         *DataStore
	Profiles      *omniart.ProfileManager
	RuleSets      *omniart.RuleSetManager
	Notify        *omniart.NotifyDispatcher
	Supervisor    *SingBoxSupervisor
	DomainStore   *npstore.DomainStore
	CoreMgr       *npcore.Manager
	SubMgr        *npsub.Manager
	SelMgr        *npsel.Manager
	ProfMgr       *npprof.Manager
	GenMgr        *npgen.Manager
	RuleSetMgr    *nprs.Manager
	SchedMgr      *npsched.Manager

	mu         sync.Mutex
	faultState contract.FaultState
	tunV4Ready bool
	tunV6Ready bool
}

func NewDaemon(sockPath, dataDir, singBoxBin string) *Daemon {
	ds := npstore.NewDomainStore(filepath.Join(dataDir, "domains"))
	rsManager := nprs.NewManager(filepath.Join(dataDir, "rulesets"), ds)
	rsManager.SingBoxBin = singBoxBin
	return &Daemon{
		SocketPath:  sockPath,
		SingBoxBin:  singBoxBin,
		Store:       &DataStore{DataDir: dataDir},
		Profiles:    &omniart.ProfileManager{DataDir: dataDir},
		RuleSets:    &omniart.RuleSetManager{DataDir: dataDir},
		Notify:      omniart.NewNotifyDispatcher(5 * time.Minute),
		Supervisor:  NewSingBoxSupervisor(singBoxBin),
		DomainStore: ds,
		CoreMgr:     npcore.NewManager(ds),
		SubMgr:      npsub.NewManager(ds),
		SelMgr:      npsel.NewManager(ds),
		ProfMgr:     npprof.NewManager(filepath.Join(dataDir, "profiles"), ds),
		GenMgr:      npgen.NewManager(filepath.Join(dataDir, "generated"), ds),
		RuleSetMgr:  rsManager,
		SchedMgr:    npsched.NewManager(ds),
		faultState:  contract.FaultNone,
	}
}

func (d *Daemon) Server() *ipc.Server {
	uid := uint32(os.Getuid())
	allowedGIDs := map[uint32]bool{}
	if d.SocketGroup != "" {
		if gid, err := ipc.ResolveGroupID(d.SocketGroup); err == nil {
			allowedGIDs[gid] = true
		}
	}
	return &ipc.Server{
		SocketPath:  d.SocketPath,
		SocketGroup: d.SocketGroup,
		AllowedUIDs: map[uint32]bool{uid: true},
		AllowedGIDs: allowedGIDs,
		Handlers: map[string]ipc.Handler{
			"health":               d.handleHealth,
			"runtime_status":       d.handleRuntimeStatus,
			"singbox_control":      d.handleSingBoxControl,
			"apply_handoff":        d.handleApplyHandoff,
			"select_singbox":       d.handleSelectSingBox,
			"validate_profile":     d.handleValidateProfile,
			"convert_subscription": d.handleConvertSubscription,
			"subscriptions_list":   d.handleSubscriptionsList,
			"subscription_save":    d.handleSubscriptionSave,
			"subscription_fetch":   d.handleSubscriptionFetch,
			"list_nodes":           d.handleListNodes,
			"policy_groups_list":   d.handlePolicyGroupsList,
			"policy_groups_save":   d.handlePolicyGroupsSave,
			"profiles_list":        d.handleProfilesList,
			"profile_save":         d.handleProfileSave,
			"profile_activate":     d.handleProfileActivate,
			"rulesets_list":        d.handleRuleSetsList,
			"ruleset_sync":         d.handleRuleSetSync,
			"dns_get":              d.handleDNSGet,
			"dns_save":             d.handleDNSSave,
			"diagnostics":          d.handleDiagnostics,
			"notify_get":           d.handleNotifyGet,
			"notify_save":          d.handleNotifySave,
			"notify_test":          d.handleNotifyTest,
			"backup_data":          d.handleBackupData,
			// NP-04 full Omnia 78ad086 business extensions (O01..O03)
			"subscription_delete": d.handleSubscriptionDelete,
			"sub_policy_get":      d.handleSubPolicyGet,
			"sub_policy_save":     d.handleSubPolicySave,
			"node_save":           d.handleNodeSave,
			"node_delete":         d.handleNodeDelete,
			"node_probe":          d.handleNodeProbe,
			"config_generate":     d.handleConfigGenerate,
			"config_rollback":     d.handleConfigRollback,
			"dashboard_get":       d.handleDashboardGet,
			"dashboard_save":      d.handleDashboardSave,
			"ruleset_policy_get":  d.handleRuleSetPolicyGet,
			"ruleset_policy_save": d.handleRuleSetPolicySave,
			"connectivity_probe":  d.handleConnectivityProbe,
			// NexProxy modular F1 (PRO-01/02): live core status, non-hardcoded sing-box source & TUN/Clash settings
			"core_status":        d.handleCoreStatus,
			"core_source_save":   d.handleCoreSourceSave,
			"core_settings_save": d.handleCoreSettingsSave,
			// NexProxy modular F2 (PRO-03): native conversion & subscription management
			"np_subs_list":        d.handleNPSubsList,
			"np_subs_save":        d.handleNPSubsSave,
			"np_subs_delete":      d.handleNPSubsDelete,
			"np_subs_fetch":       d.handleNPSubsFetch,
			"np_subs_preview":     d.handleNPSubsPreview,
			"np_subs_matrix_save": d.handleNPSubsMatrixSave,
			"np_subs_test":        d.handleNPSubsTest,
			"np_subs_refresh_all": d.handleNPSubsRefreshAll,
			// NexProxy modular F3 (PRO-04): node inventory, manual CRUD/import, and Clash API / TCP delay probe
			"np_nodes_list":         d.handleNPNodesList,
			"np_node_manual_save":   d.handleNPNodeManualSave,
			"np_node_manual_import": d.handleNPNodeManualImport,
			"np_node_manual_delete": d.handleNPNodeManualDelete,
			"np_node_probe":         d.handleNPNodeProbe,
			// NexProxy modular F4 (PRO-05): policy groups, dynamic selectors & live Clash API switching
			"np_selectors_list":   d.handleNPSelectorsList,
			"np_selectors_save":   d.handleNPSelectorsSave,
			"np_selectors_delete": d.handleNPSelectorsDelete,
			"np_selectors_switch": d.handleNPSelectorsSwitch,
			// NexProxy modular F5 (PRO-06): pure sing-box config compiler, check, atomic apply & rollback
			"np_profile_status":   d.handleNPProfileStatus,
			"np_profile_compile":  d.handleNPProfileCompile,
			"np_profile_apply":    d.handleNPProfileApply,
			"np_profile_rollback": d.handleNPProfileRollback,
			// NexProxy modular F6 (PRO-07): editable rule-sets & strict outbound sync
			"np_rulesets_list":   d.handleNPRuleSetsList,
			"np_rulesets_save":   d.handleNPRuleSetsSave,
			"np_rulesets_delete": d.handleNPRuleSetsDelete,
			"np_rulesets_sync":   d.handleNPRuleSetsSync,
			// NexProxy modular F7 (PRO-08 -> merged into PRO-06): proxy internal DNS JSON
			"np_dns_get":  d.handleNPDNSGet,
			"np_dns_save": d.handleNPDNSSave,
			// NexProxy modular F8 (PRO-09): live connections, TUN readiness, connectivity probe & redacted logs
			"np_diag_overview":         d.handleNPDiagOverview,
			"np_diag_connections":      d.handleNPDiagConnections,
			"np_diag_connection_close": d.handleNPDiagConnectionClose,
			"np_diag_probe":            d.handleNPDiagProbe,
			"np_diag_logs":             d.handleNPDiagLogs,
			// NexProxy modular F9 (PRO-10): resource scheduler & strict-outbound notifications
			"np_schedule_get":  d.handleNPScheduleGet,
			"np_schedule_save": d.handleNPScheduleSave,
			"np_schedule_run":  d.handleNPScheduleRun,
			"np_notify_get":    d.handleNPNotifyGet,
			"np_notify_save":   d.handleNPNotifySave,
			"np_notify_test":   d.handleNPNotifyTest,
			// NexProxy R1 template-driven engine: main-profile.json, 4-stage ops, matrix, template rulesets, core upgrade/rollback
			"np_template_get":             d.handleNPTemplateGet,
			"np_template_save":            d.handleNPTemplateSave,
			"np_template_validate":        d.handleNPTemplateValidate,
			"np_template_rollback":        d.handleNPTemplateRollback,
			"np_template_restore_default": d.handleNPTemplateRestoreDefault,
			"np_template_source_save":     d.handleNPTemplateSourceSave,
			"np_template_sync":            d.handleNPTemplateSync,
			"np_ops_generate":             d.handleNPOpsGenerate,
			"np_ops_check":                d.handleNPOpsCheck,
			"np_ops_apply":                d.handleNPOpsApply,
			"np_ops_one_click":            d.handleNPOpsOneClick,
			"np_ops_rollback":             d.handleNPOpsRollback,
			"np_ops_active_config":        d.handleNPOpsActiveConfig,
			"np_matrix_get":               d.handleNPMatrixGet,
			"np_matrix_save":              d.handleNPMatrixSave,
			"np_rulesets_inventory":       d.handleNPRuleSetsInventory,
			"np_rulesets_policy_save":     d.handleNPRuleSetsPolicySave,
			"np_rulesets_sync_missing":    d.handleNPRuleSetsSyncMissing,
			"np_core_upgrade":             d.handleNPCoreUpgrade,
			"np_core_upgrade_online":      d.handleNPCoreUpgradeOnline,
			"np_core_rollback":            d.handleNPCoreRollback,
			"np_overview_metrics":         d.handleNPOverviewMetrics,
			"np_panel_state":              d.handleNPPanelState,
			"np_panel_mode":               d.handleNPPanelMode,
			"np_panel_select":             d.handleNPPanelSelect,
			"np_panel_test":               d.handleNPPanelTest,
			"np_zashboard_status":         d.handleNPZashboardStatus,
			"np_zashboard_install":        d.handleNPZashboardInstall,
			"np_notify_proxy_meta":        d.handleNotifyProxyMeta,
			"np_zashboard_runtime_meta":   d.handleNPZashboardRuntimeMeta,
		},
	}
}

func (d *Daemon) templateTUNInterface() string {
	snap, err := d.ProfMgr.Get()
	if err != nil {
		return "tun0"
	}
	doc, err := npprof.ValidateContent(snap.Content)
	if err != nil {
		return "tun0"
	}
	if inbounds, ok := doc["inbounds"].([]any); ok {
		for _, it := range inbounds {
			if m, ok := it.(map[string]any); ok {
				if t, _ := m["type"].(string); t == "tun" {
					if iface, _ := m["interface_name"].(string); strings.TrimSpace(iface) != "" {
						return strings.TrimSpace(iface)
					}
				}
			}
		}
	}
	return "tun0"
}

func (d *Daemon) buildTemplateCompileInput() npgen.TemplateCompileInput {
	snap, _ := d.ProfMgr.Get()
	subs, _ := d.SubMgr.List()
	enabledIDs := map[string]bool{}
	srcOrder := make([]string, 0, len(subs))
	srcNames := map[string]string{}
	srcRegions := map[string][]string{}
	srcDNS := map[string]*npsub.SourceDNSConfig{}
	for _, s := range subs {
		srcOrder = append(srcOrder, s.ID)
		if !s.Enabled {
			continue
		}
		enabledIDs[s.ID] = true
		srcNames[s.ID] = s.Name
		srcRegions[s.ID] = s.AllowedRegions
		if s.DNS != nil && s.DNS.Mode != "" && s.DNS.Mode != "none" {
			srcDNS[s.ID] = s.DNS
		}
	}
	pol := d.RuleSetMgr.GetPolicy()
	return npgen.TemplateCompileInput{
		ProfileJSON:      snap.Content,
		Nodes:            d.SubMgr.ListAllMergedNodes(),
		EnabledSourceIDs: enabledIDs,
		SourceOrder:      srcOrder,
		SourceNames:      srcNames,
		SourceRegions:    srcRegions,
		SourceDNS:        srcDNS,
		Matrix:           d.GenMgr.GetMatrixPolicy(),
		Panel:            d.CoreMgr.GetRuntimeSettings(),
		RuleSetMode:      pol.Mode,
		RuleSetCacheDir:  d.RuleSetMgr.CacheDir,
	}
}

func (d *Daemon) templateDNSTags() []string {
	snap, err := d.ProfMgr.Get()
	if err != nil {
		return nil
	}
	doc, err := npprof.ValidateContent(snap.Content)
	if err != nil {
		return nil
	}
	dnsObj, _ := doc["dns"].(map[string]any)
	servers, _ := dnsObj["servers"].([]any)
	var tags []string
	for _, s := range servers {
		if m, ok := s.(map[string]any); ok {
			if t, _ := m["tag"].(string); strings.TrimSpace(t) != "" {
				tags = append(tags, t)
			}
		}
	}
	return tags
}

func (d *Daemon) handleNPSubsMatrixSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Rows []npsub.MatrixRowUpdate `json:"rows"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	subs, err := d.SubMgr.SaveMatrix(p.Rows)
	if err != nil {
		return nil, err
	}
	return map[string]any{"subscriptions": subs}, nil
}

func (d *Daemon) handleNPSubsTest(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Type         string `json:"type"`
		URL          string `json:"url"`
		Payload      string `json:"payload"`
		UserAgent    string `json:"user_agent"`
		OutboundMode string `json:"outbound_mode"`
		ProxyURL     string `json:"proxy_url,omitempty"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return d.SubMgr.TestSource(ctx, p.Type, p.URL, p.Payload, p.UserAgent, p.OutboundMode, p.ProxyURL)
}

func (d *Daemon) handleNPSubsRefreshAll(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ProxyURL string `json:"proxy_url,omitempty"`
	}
	if len(req.Payload) > 0 {
		_ = json.Unmarshal(req.Payload, &p)
	}
	subs, err := d.SubMgr.List()
	if err != nil {
		return nil, err
	}
	okCnt, failCnt := 0, 0
	var errs []string
	for _, s := range subs {
		if !s.Enabled {
			continue
		}
		if s.Type == "local" {
			if _, sErr := d.SubMgr.Save(s); sErr != nil {
				failCnt++
				errs = append(errs, fmt.Sprintf("%s: %v", s.Name, sErr))
			} else {
				okCnt++
			}
			continue
		}
		if _, fErr := d.SubMgr.Fetch(ctx, s.ID, p.ProxyURL); fErr != nil {
			failCnt++
			errs = append(errs, fmt.Sprintf("%s: %v", s.Name, fErr))
		} else {
			okCnt++
		}
	}
	updatedSubs, _ := d.SubMgr.List()
	return map[string]any{
		"ok_count":      okCnt,
		"fail_count":    failCnt,
		"errors":        errs,
		"subscriptions": updatedSubs,
		"total_nodes":   len(d.SubMgr.ListAllMergedNodes()),
	}, nil
}

func (d *Daemon) handleNPTemplateGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	snap, err := d.ProfMgr.Get()
	if err != nil {
		return nil, err
	}
	declared, _ := d.ProfMgr.ExtractDeclaredRuleSets()
	return map[string]any{
		"snapshot":          snap,
		"source":            d.ProfMgr.GetSource(),
		"declared_rulesets": declared,
	}, nil
}

func (d *Daemon) handleNPTemplateSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	snap, err := d.ProfMgr.Save(p.Content)
	if err != nil {
		return nil, err
	}
	declared, _ := d.ProfMgr.ExtractDeclaredRuleSets()
	return map[string]any{"snapshot": snap, "declared_rulesets": declared}, nil
}

func (d *Daemon) handleNPTemplateValidate(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if _, err := npprof.ValidateContent(p.Content); err != nil {
		return map[string]any{"valid": false, "error": err.Error()}, nil
	}
	return map[string]any{"valid": true}, nil
}

func (d *Daemon) handleNPTemplateRollback(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	snap, err := d.ProfMgr.Rollback()
	if err != nil {
		return nil, err
	}
	return map[string]any{"snapshot": snap}, nil
}

func (d *Daemon) handleNPTemplateRestoreDefault(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	snap, err := d.ProfMgr.RestoreDefault()
	if err != nil {
		return nil, err
	}
	return map[string]any{"snapshot": snap}, nil
}

func (d *Daemon) handleNPTemplateSourceSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var src npprof.SourceConfig
	if err := json.Unmarshal(req.Payload, &src); err != nil {
		return nil, err
	}
	saved, err := d.ProfMgr.SaveSource(src)
	if err != nil {
		return nil, err
	}
	return map[string]any{"source": saved}, nil
}

func (d *Daemon) handleNPTemplateSync(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ProxyURL string `json:"proxy_url,omitempty"`
	}
	if len(req.Payload) > 0 {
		_ = json.Unmarshal(req.Payload, &p)
	}
	snap, src, err := d.ProfMgr.SyncRemote(ctx, p.ProxyURL)
	if err != nil {
		return nil, err
	}
	return map[string]any{"snapshot": snap, "source": src}, nil
}

func (d *Daemon) handleNPOpsGenerate(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	out, err := d.GenMgr.GenerateCandidate(d.buildTemplateCompileInput())
	if err != nil {
		return nil, err
	}
	return map[string]any{"generated": true, "result": out, "status": d.GenMgr.Status()}, nil
}

func (d *Daemon) handleNPOpsCheck(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	checked, checkOut, err := d.GenMgr.CheckCandidate(ctx, d.SingBoxBin)
	if err != nil {
		return nil, err
	}
	return map[string]any{"valid": true, "checked_by_singbox": checked, "output": checkOut}, nil
}

// Capture the intended running state before any mutation so recovery can restart a stopped process.
func (d *Daemon) runtimeRestartHook() func(context.Context, string) error {
	shouldRun := d.Supervisor.Status().Running
	return func(ctx context.Context, path string) error {
		if !shouldRun {
			return nil
		}
		return d.Supervisor.Start(ctx, path)
	}
}

func (d *Daemon) activeConfigPath() string {
	if d.GenMgr != nil {
		status := d.GenMgr.Status()
		if status.ActiveExists {
			return status.ActivePath
		}
	}
	return filepath.Join(d.Store.DataDir, "active_profile.json")
}

func (d *Daemon) handleNPOpsApply(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.GenMgr.ApplyCandidate(ctx, d.SingBoxBin, d.runtimeRestartHook())
	if err != nil {
		return nil, err
	}
	return map[string]any{"applied": true, "status": st}, nil
}

func (d *Daemon) handleNPOpsOneClick(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	out, st, err := d.GenMgr.OneClickApply(ctx, d.buildTemplateCompileInput(), d.SingBoxBin, d.runtimeRestartHook())
	if err != nil {
		return nil, err
	}
	return map[string]any{"applied": true, "result": out, "status": st}, nil
}

func (d *Daemon) handleNPOpsRollback(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.GenMgr.Rollback(ctx, d.runtimeRestartHook())
	if err != nil {
		return nil, err
	}
	return map[string]any{"rolled_back": true, "status": st}, nil
}

func (d *Daemon) handleNPOpsActiveConfig(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	content, exists := d.GenMgr.GetActiveConfig()
	return map[string]any{"exists": exists, "content": content, "status": d.GenMgr.Status()}, nil
}

func (d *Daemon) handleNPMatrixGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.GenMgr.GetMatrixPolicy(), nil
}

func (d *Daemon) handleNPMatrixSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p npgen.RegionMatrixPolicy
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return d.GenMgr.SaveMatrixPolicy(p)
}

func (d *Daemon) handleNPRuleSetsInventory(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	declared, err := d.ProfMgr.ExtractDeclaredRuleSets()
	if err != nil {
		return nil, err
	}
	return d.RuleSetMgr.InventoryForTemplate(declared), nil
}

func (d *Daemon) handleNPRuleSetsPolicySave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p nprs.RuleSetPolicy
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return d.RuleSetMgr.SavePolicy(p)
}

func (d *Daemon) handleNPRuleSetsSyncMissing(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Tag      string `json:"tag,omitempty"`
		ProxyURL string `json:"proxy_url,omitempty"`
	}
	if len(req.Payload) > 0 {
		_ = json.Unmarshal(req.Payload, &p)
	}
	declared, err := d.ProfMgr.ExtractDeclaredRuleSets()
	if err != nil {
		return nil, err
	}
	inv := d.RuleSetMgr.InventoryForTemplate(declared)
	synced, failed := 0, 0
	var errs []string
	for _, dItem := range declared {
		if p.Tag != "" && dItem.Tag != p.Tag {
			continue
		}
		if p.Tag == "" {
			already := false
			for _, cur := range inv.Items {
				if cur.Tag == dItem.Tag && cur.Ready {
					already = true
					break
				}
			}
			if already {
				continue
			}
		}
		if _, sErr := d.RuleSetMgr.SyncTemplateRuleSet(ctx, dItem, p.ProxyURL); sErr != nil {
			failed++
			errs = append(errs, fmt.Sprintf("%s: %v", dItem.Tag, sErr))
		} else {
			synced++
		}
	}
	return map[string]any{
		"synced":    synced,
		"failed":    failed,
		"errors":    errs,
		"inventory": d.RuleSetMgr.InventoryForTemplate(declared),
	}, nil
}

func (d *Daemon) handleNPCoreUpgrade(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		BinaryBase64 string `json:"binary_base64"`
		SHA256       string `json:"sha256"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(p.BinaryBase64))
	if err != nil {
		return nil, fmt.Errorf("内核二进制 Base64 解码失败: %w", err)
	}
	restart := d.runtimeRestartHook()
	res, err := d.CoreMgr.UpgradeBinaryFromBytes(ctx, raw, d.activeConfigPath(), p.SHA256)
	if err != nil {
		return nil, err
	}
	if err := d.restartCoreOrRollback(ctx, restart); err != nil {
		return nil, err
	}
	return res, nil
}

func (d *Daemon) handleNPCoreUpgradeOnline(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		CheckOnly bool `json:"check_only"`
	}
	if len(req.Payload) > 0 {
		_ = json.Unmarshal(req.Payload, &p)
	}
	if p.CheckOnly {
		rel, err := d.CoreMgr.CheckLatestRelease(ctx, "")
		if err != nil {
			return nil, err
		}
		return map[string]any{"release": rel}, nil
	}
	restart := d.runtimeRestartHook()
	res, rel, err := d.CoreMgr.UpgradeOnline(ctx, d.activeConfigPath(), "")
	if err != nil {
		status := "fail"
		headline := "sing-box 内核在线更新失败"
		if res.RolledBack {
			headline = "sing-box 内核更新失败（已自动回滚）"
		}
		d.dispatchUnifiedNotify(ctx, notify.Event{
			Category:  "proxy.core",
			TaskTitle: "内核更新任务",
			Status:    status,
			Headline:  headline,
			Stage:     "校验与安全回滚",
			Detail:    fmt.Sprintf("目标版本：%s；错误：%v", rel.TagName, err),
		})
		return nil, err
	}
	if err := d.restartCoreOrRollback(ctx, restart); err != nil {
		return nil, err
	}
	d.dispatchUnifiedNotify(ctx, notify.Event{
		Category:  "proxy.core",
		TaskTitle: "内核更新任务",
		Status:    "ok",
		Headline:  "sing-box 内核在线更新完成",
		Stage:     "版本校验与运行切换成功",
		Detail:    res.Message,
		Verify:    "通过",
	})
	return map[string]any{"result": res, "release": rel, "message": res.Message}, nil
}

func (d *Daemon) restartCoreOrRollback(ctx context.Context, restart func(context.Context, string) error) error {
	if err := restart(ctx, d.activeConfigPath()); err != nil {
		recoveryCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, rbErr := d.CoreMgr.RollbackBinary(recoveryCtx); rbErr != nil {
			return errors.Join(err, fmt.Errorf("内核回退失败: %w", rbErr))
		}
		if rbErr := restart(recoveryCtx, d.activeConfigPath()); rbErr != nil {
			return errors.Join(err, fmt.Errorf("旧内核运行恢复失败: %w", rbErr))
		}
		return fmt.Errorf("新内核运行失败，已恢复旧内核: %w", err)
	}
	return nil
}

func (d *Daemon) handleNPCoreRollback(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	restart := d.runtimeRestartHook()
	res, err := d.CoreMgr.RollbackBinary(ctx)
	if err != nil {
		return nil, err
	}
	if err := restart(ctx, d.activeConfigPath()); err != nil {
		return nil, fmt.Errorf("回退文件已恢复但启动失败: %w", err)
	}
	return res, nil
}

func (d *Daemon) handleNPOverviewMetrics(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	sb := d.Supervisor.Status()
	panel := d.CoreMgr.GetRuntimeSettings()
	sbAPIOK := false
	if sb.Running && panel.SingBoxAPIEnabled && strings.TrimSpace(panel.SingBoxAPIListen) != "" {
		if conn, err := net.DialTimeout("tcp", strings.TrimSpace(panel.SingBoxAPIListen), 600*time.Millisecond); err == nil {
			_ = conn.Close()
			sbAPIOK = true
		}
	}
	clashOK := false
	connCount := 0
	var upTotal, downTotal int64
	if sb.Running && panel.ClashAPIEnabled && strings.TrimSpace(panel.ClashAPIListen) != "" {
		cp := npcp.NewClient(panel.ClashAPIListen, panel.ClashAPISecret)
		if snap, err := cp.ListConnections(ctx); err == nil {
			clashOK = true
			connCount = len(snap.Connections)
			upTotal = snap.UploadTotal
			downTotal = snap.DownloadTotal
		}
	}
	sourceAPI := "sing-box API (未运行)"
	if sbAPIOK {
		sourceAPI = "sing-box API"
	} else if clashOK {
		sourceAPI = "Clash API"
	} else if sb.Running {
		sourceAPI = "sing-box API (不可用)"
	}
	return map[string]any{
		"source_api":            sourceAPI,
		"singbox_api_available": sbAPIOK,
		"clash_api_available":   clashOK,
		"available":             sbAPIOK || clashOK,
		"connections": map[string]any{
			"count":          connCount,
			"upload_total":   upTotal,
			"download_total": downTotal,
		},
	}, nil
}

func (d *Daemon) handleNPPanelState(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Backend string `json:"backend,omitempty"`
	}
	if len(req.Payload) > 0 {
		_ = json.Unmarshal(req.Payload, &p)
	}
	sb := d.Supervisor.Status()
	panel := d.CoreMgr.GetRuntimeSettings()
	if !sb.Running {
		return map[string]any{
			"available_apis":     []string{},
			"active_api":         "",
			"mode":               "",
			"modes":              []string{},
			"groups":             []any{},
			"unavailable_reason": "无法连接代理面板：sing-box 核心未运行，请先在「运行概览」启动服务。",
		}, nil
	}

	var avail []string
	var sbGroups []npcp.PanelGroup
	var sbMode npcp.ModeStatus
	if panel.SingBoxAPIEnabled && strings.TrimSpace(panel.SingBoxAPIListen) != "" {
		sc := npcp.NewSingBoxAPIClient(panel.SingBoxAPIListen, panel.ClashAPISecret)
		if g, err := sc.ListGroups(ctx); err == nil {
			avail = append(avail, "singbox")
			sbGroups = g
			if m, mErr := sc.GetMode(ctx); mErr == nil {
				sbMode = m
			}
		}
	}

	var clashGroups []npcp.PanelGroup
	if panel.ClashAPIEnabled && strings.TrimSpace(panel.ClashAPIListen) != "" {
		cc := npcp.NewClient(panel.ClashAPIListen, panel.ClashAPISecret)
		if proxies, err := cc.ListProxies(ctx); err == nil {
			avail = append(avail, "clash")
			for name, pr := range proxies {
				if len(pr.All) == 0 {
					continue
				}
				opts := make([]npcp.PanelGroupItem, 0, len(pr.All))
				for _, m := range pr.All {
					opts = append(opts, npcp.PanelGroupItem{Name: m, Type: proxies[m].Type})
				}
				clashGroups = append(clashGroups, npcp.PanelGroup{
					Name:         name,
					Type:         strings.ToLower(pr.Type),
					Controllable: strings.EqualFold(pr.Type, "Selector"),
					Now:          pr.Now,
					All:          pr.All,
					Options:      opts,
				})
			}
		}
	}

	if len(avail) == 0 {
		return map[string]any{
			"available_apis":     []string{},
			"active_api":         "",
			"mode":               "",
			"modes":              []string{},
			"groups":             []any{},
			"unavailable_reason": "sing-box 运行中，但 sing-box API 与 Clash API 均不可达，请检查「配置管理 → 面板设置」。",
		}, nil
	}

	// Prefer sing-box official API by default unless user explicitly requested clash and clash is available
	activeAPI := avail[0]
	if p.Backend == "clash" {
		for _, a := range avail {
			if a == "clash" {
				activeAPI = "clash"
				break
			}
		}
	}

	if activeAPI == "singbox" {
		return map[string]any{
			"available_apis": avail,
			"active_api":     "singbox",
			"mode":           sbMode.Mode,
			"modes":          sbMode.Modes,
			"groups":         sbGroups,
		}, nil
	}
	return map[string]any{
		"available_apis": avail,
		"active_api":     "clash",
		"mode":           panel.DefaultMode,
		"modes":          []string{"rule", "direct", "global"},
		"groups":         clashGroups,
	}, nil
}

func (d *Daemon) handleNPPanelMode(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Backend string `json:"backend"`
		Mode    string `json:"mode"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	panel := d.CoreMgr.GetRuntimeSettings()
	if p.Backend == "singbox" || p.Backend == "" {
		sc := npcp.NewSingBoxAPIClient(panel.SingBoxAPIListen, panel.ClashAPISecret)
		if err := sc.SetMode(ctx, p.Mode); err != nil {
			return nil, err
		}
		return map[string]any{"mode": p.Mode, "backend": "singbox"}, nil
	}
	return map[string]any{"mode": p.Mode, "backend": "clash"}, nil
}

func (d *Daemon) handleNPPanelSelect(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Backend string `json:"backend"`
		Group   string `json:"group"`
		Node    string `json:"node"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	panel := d.CoreMgr.GetRuntimeSettings()
	if p.Backend == "singbox" || p.Backend == "" {
		sc := npcp.NewSingBoxAPIClient(panel.SingBoxAPIListen, panel.ClashAPISecret)
		if err := sc.SelectOutbound(ctx, p.Group, p.Node); err != nil {
			return nil, err
		}
		return map[string]any{"switched": true, "backend": "singbox", "group": p.Group, "node": p.Node}, nil
	}
	cc := npcp.NewClient(panel.ClashAPIListen, panel.ClashAPISecret)
	if err := cc.SelectProxy(ctx, p.Group, p.Node); err != nil {
		return nil, err
	}
	return map[string]any{"switched": true, "backend": "clash", "group": p.Group, "node": p.Node}, nil
}

func (d *Daemon) handleNPPanelTest(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Backend string `json:"backend"`
		Node    string `json:"node"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	panel := d.CoreMgr.GetRuntimeSettings()
	if p.Backend == "singbox" || p.Backend == "" {
		sc := npcp.NewSingBoxAPIClient(panel.SingBoxAPIListen, panel.ClashAPISecret)
		if err := sc.URLTest(ctx, p.Node); err != nil {
			return nil, err
		}
		return map[string]any{"node": p.Node, "pending": true, "backend": "singbox"}, nil
	}
	cc := npcp.NewClient(panel.ClashAPIListen, panel.ClashAPISecret)
	ms, err := cc.TestNodeDelay(ctx, p.Node, "https://www.gstatic.com/generate_204", 5000)
	if err != nil {
		return nil, err
	}
	return map[string]any{"node": p.Node, "delay": ms, "backend": "clash"}, nil
}

// handleNotifyProxyMeta exposes only the verified running configuration's strict mixed endpoint.
func (d *Daemon) handleNotifyProxyMeta(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st := d.Supervisor.Status()
	if !st.Running || st.ConfigPath == "" {
		return nil, fmt.Errorf("strict proxy unavailable")
	}
	raw, err := os.ReadFile(st.ConfigPath)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	if st.ConfigSHA256 == "" || hex.EncodeToString(sum[:]) != st.ConfigSHA256 {
		return nil, fmt.Errorf("strict proxy running configuration changed or is not ready")
	}
	endpoint, err := strictMixedProxyEndpoint(raw)
	if err != nil {
		return nil, err
	}
	return map[string]string{"proxy_url": endpoint}, nil
}

func strictMixedProxyEndpoint(raw []byte) (string, error) {
	var cfg struct {
		Inbounds []struct {
			Type   string `json:"type"`
			Tag    string `json:"tag"`
			Listen string `json:"listen"`
			Port   int    `json:"listen_port"`
		} `json:"inbounds"`
		Outbounds []struct {
			Type      string   `json:"type"`
			Tag       string   `json:"tag"`
			Server    string   `json:"server"`
			Port      int      `json:"server_port"`
			Outbounds []string `json:"outbounds"`
		} `json:"outbounds"`
		Route struct {
			Rules []map[string]json.RawMessage `json:"rules"`
		} `json:"route"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return "", err
	}
	if len(cfg.Route.Rules) == 0 || len(cfg.Route.Rules[0]) != 3 {
		return "", fmt.Errorf("strict proxy route unavailable")
	}
	first := cfg.Route.Rules[0]
	var inbound, action, target string
	if json.Unmarshal(first["inbound"], &inbound) != nil || json.Unmarshal(first["action"], &action) != nil ||
		json.Unmarshal(first["outbound"], &target) != nil || action != "route" || target == "" {
		return "", fmt.Errorf("strict proxy route unavailable")
	}
	// A selector can be changed via Clash API at runtime, so *every*
	// reachable member must lead to a real remote proxy.
	outboundByTag := make(map[string]int, len(cfg.Outbounds))
	for i, out := range cfg.Outbounds {
		if out.Tag != "" {
			if _, exists := outboundByTag[out.Tag]; exists {
				return "", fmt.Errorf("duplicate outbound tag")
			}
			outboundByTag[out.Tag] = i
		}
	}
	visiting, valid := map[string]bool{}, map[string]bool{}
	var proxyOnly func(string) bool
	proxyOnly = func(tag string) bool {
		if visiting[tag] {
			return false
		}
		if valid[tag] {
			return true
		}
		i, exists := outboundByTag[tag]
		if !exists {
			return false
		}
		out := cfg.Outbounds[i]
		switch out.Type {
		case "selector", "urltest":
			if len(out.Outbounds) == 0 {
				return false
			}
			visiting[tag] = true
			for _, nested := range out.Outbounds {
				if !proxyOnly(nested) {
					return false
				}
			}
			delete(visiting, tag)
		case "shadowsocks", "vmess", "vless", "trojan", "hysteria", "hysteria2", "tuic", "anytls", "socks", "http", "ssh":
			if out.Server == "" || out.Port < 1 || out.Port > 65535 {
				return false
			}
		default:
			return false
		}
		valid[tag] = true
		return true
	}
	if !proxyOnly(target) {
		return "", fmt.Errorf("strict proxy outbound can fall back or is unavailable")
	}
	for _, in := range cfg.Inbounds {
		if in.Type == "mixed" && in.Listen == "127.0.0.1" && in.Port == 7890 && in.Tag == inbound {
			return "http://127.0.0.1:7890", nil
		}
	}
	return "", fmt.Errorf("strict proxy endpoint unavailable")
}

func (d *Daemon) handleNPZashboardStatus(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st := d.CoreMgr.GetZashboardStatus(d.DomainStore.BaseDir)
	ps := d.CoreMgr.GetRuntimeSettings()
	sb := d.Supervisor.Status()
	return map[string]any{
		"zashboard":            st,
		"runtime_running":      sb.Running,
		"clash_api_enabled":    ps.ClashAPIEnabled,
		"clash_api_listen":     ps.ClashAPIListen,
		"clash_api_secret_set": strings.TrimSpace(ps.ClashAPISecret) != "",
	}, nil
}

func (d *Daemon) handleNPZashboardRuntimeMeta(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st := d.CoreMgr.GetZashboardStatus(d.DomainStore.BaseDir)
	ps := d.CoreMgr.GetRuntimeSettings()
	sb := d.Supervisor.Status()
	return map[string]any{
		"installed":         st.Installed,
		"dir":               st.Dir,
		"clash_api_enabled": ps.ClashAPIEnabled,
		"clash_api_listen":  ps.ClashAPIListen,
		"clash_api_secret":  ps.ClashAPISecret,
		"runtime_running":   sb.Running,
	}, nil
}

func (d *Daemon) handleNPZashboardInstall(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return nil, fmt.Errorf("ZA 面板固定随 NexProxy DEB 交付，禁止独立上传或在线替换")
}

func (d *Daemon) handleNPRuleSetsList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return map[string]any{"items": d.RuleSetMgr.List()}, nil
}

func (d *Daemon) handleNPRuleSetsSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var item nprs.RuleSetItem
	if err := json.Unmarshal(req.Payload, &item); err != nil {
		return nil, err
	}
	return d.RuleSetMgr.Save(item)
}

func (d *Daemon) handleNPRuleSetsDelete(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if err := d.RuleSetMgr.Delete(p.ID); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": p.ID}, nil
}

func (d *Daemon) handleNPRuleSetsSync(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID       string `json:"id"`
		ProxyURL string `json:"proxy_url,omitempty"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	item, err := d.RuleSetMgr.Sync(ctx, p.ID, p.ProxyURL)
	if err != nil {
		return nil, err
	}
	return map[string]any{"synced": true, "item": item}, nil
}

func (d *Daemon) handleNPDNSGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return map[string]any{"managed_in_template": true}, nil
}

func (d *Daemon) handleNPDNSSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return map[string]any{"managed_in_template": true}, nil
}

func (d *Daemon) handleNPDiagOverview(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	sb := d.Supervisor.Status()
	core := d.CoreMgr.GetRuntimeSettings()
	sbAPIOK := false
	if sb.Running && core.SingBoxAPIEnabled && strings.TrimSpace(core.SingBoxAPIListen) != "" {
		if conn, err := net.DialTimeout("tcp", strings.TrimSpace(core.SingBoxAPIListen), 600*time.Millisecond); err == nil {
			_ = conn.Close()
			sbAPIOK = true
		}
	}
	clashOK := false
	if core.ClashAPIEnabled && core.ClashAPIListen != "" {
		cp := npcp.NewClient(core.ClashAPIListen, core.ClashAPISecret)
		if _, err := cp.Version(ctx); err == nil {
			clashOK = true
		}
	}
	readiness := npdiag.ProbeTUNReadiness(ctx, d.templateTUNInterface(), sb.Running, sbAPIOK || clashOK)
	return map[string]any{
		"readiness":           readiness,
		"singbox":             sb,
		"singbox_api_enabled": core.SingBoxAPIEnabled,
		"singbox_api_listen":  core.SingBoxAPIListen,
		"clash_api_enabled":   core.ClashAPIEnabled,
		"clash_api_listen":    core.ClashAPIListen,
	}, nil
}

func (d *Daemon) handleNPDiagConnections(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	core := d.CoreMgr.GetRuntimeSettings()
	if !core.ClashAPIEnabled || core.ClashAPIListen == "" {
		return map[string]any{"online": false, "connections": []any{}, "error": "Clash API 控制面未启用"}, nil
	}
	cp := npcp.NewClient(core.ClashAPIListen, core.ClashAPISecret)
	snap, err := cp.ListConnections(ctx)
	if err != nil {
		return map[string]any{"online": false, "connections": []any{}, "error": err.Error()}, nil
	}
	return map[string]any{
		"online":         true,
		"connections":    snap.Connections,
		"upload_total":   snap.UploadTotal,
		"download_total": snap.DownloadTotal,
	}, nil
}

func (d *Daemon) handleNPDiagConnectionClose(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	core := d.CoreMgr.GetRuntimeSettings()
	if !core.ClashAPIEnabled || core.ClashAPIListen == "" {
		return nil, fmt.Errorf("Clash API 控制面未启用")
	}
	cp := npcp.NewClient(core.ClashAPIListen, core.ClashAPISecret)
	if err := cp.CloseConnection(ctx, p.ID); err != nil {
		return nil, err
	}
	return map[string]any{"closed": true, "id": p.ID}, nil
}

func (d *Daemon) handleNPDiagProbe(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Targets  []npdiag.ProbeTarget `json:"targets,omitempty"`
		ProxyURL string               `json:"proxy_url,omitempty"`
	}
	if len(req.Payload) > 0 {
		_ = json.Unmarshal(req.Payload, &p)
	}
	results := npdiag.ProbeConnectivity(ctx, p.Targets, p.ProxyURL)
	return map[string]any{"results": results}, nil
}

func (d *Daemon) handleNPDiagLogs(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	sbLogPath := filepath.Join(d.Store.DataDir, "sing-box.log")
	svcLogPath := filepath.Join(d.Store.DataDir, "nexproxy.log")
	sbLines, sbSrc := npdiag.ReadSingBoxLogs(ctx, sbLogPath, 150)
	svcLines, svcSrc := npdiag.ReadServiceLogs(ctx, svcLogPath, 150)
	return map[string]any{
		"lines":          sbLines,
		"source":         sbSrc,
		"singbox_lines":  sbLines,
		"singbox_source": sbSrc,
		"service_lines":  svcLines,
		"service_source": svcSrc,
	}, nil
}

func (d *Daemon) handleNPScheduleGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	cfg, st := d.SchedMgr.GetSchedule()
	return map[string]any{"config": cfg, "state": st}, nil
}

func (d *Daemon) handleNPScheduleSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cfg npsched.ScheduleConfig
	if err := json.Unmarshal(req.Payload, &cfg); err != nil {
		return nil, err
	}
	saved, err := d.SchedMgr.SaveSchedule(cfg)
	if err != nil {
		return nil, err
	}
	return map[string]any{"config": saved}, nil
}

func (d *Daemon) dispatchUnifiedNotify(ctx context.Context, ev notify.Event) {
	ctlSock := strings.TrimSpace(d.CtlSocketPath)
	if ctlSock == "" {
		ctlSock = "/run/nexvia/ctl.sock"
	}
	raw, err := json.Marshal(ev)
	if err != nil {
		return
	}
	resp, callErr := ipc.Call(ctlSock, ipc.Request{Action: "ops_notify_dispatch", Payload: raw}, 25*time.Second)
	if callErr != nil || !resp.OK {
		log.Printf("unified notification dispatch failed: category=%s", ev.Category)
		return
	}
	var result notify.DispatchResult
	if err := json.Unmarshal(resp.Data, &result); err != nil || (!result.Sent && !result.Accepted && !result.Skipped) {
		log.Printf("unified notification not delivered: category=%s", ev.Category)
	}
}

func (d *Daemon) ExecuteScheduledTask(ctx context.Context, taskType string) (string, any, error) {
	cfg, _ := d.SchedMgr.GetSchedule()
	var summary string
	var updatedItems []string
	var failedItems []string
	var autoApplyStatus string
	var stageText string
	var verifyText string
	var taskFailed bool
	st, err := d.SchedMgr.RunTaskLocked(taskType, func() (string, error) {
		switch taskType {
		case "subscription.refresh":
			subs, _ := d.SubMgr.List()
			okCnt, failCnt := 0, 0
			for _, sub := range subs {
				if !sub.Enabled {
					continue
				}
				if _, fErr := d.SubMgr.Fetch(ctx, sub.ID, ""); fErr != nil {
					failCnt++
					failedItems = append(failedItems, fmt.Sprintf("%s（%v）", sub.Name, fErr))
				} else {
					okCnt++
					updatedItems = append(updatedItems, sub.Name)
				}
			}
			taskFailed = failCnt > 0
			summary = fmt.Sprintf("订阅刷新完成：成功 %d / 失败 %d", okCnt, failCnt)
			if cfg.AutoApplyOnChange && okCnt > 0 {
				if _, _, aErr := d.GenMgr.OneClickApply(ctx, d.buildTemplateCompileInput(), d.SingBoxBin, d.runtimeRestartHook()); aErr == nil {
					autoApplyStatus = "成功"
					stageText = "配置已生成、校验并应用"
					verifyText = "通过"
					summary += "（已自动生效）"
				} else {
					taskFailed = true
					autoApplyStatus = "失败"
					stageText = "自动应用失败（已保留原运行配置）"
					summary += fmt.Sprintf("（自动生效失败：%v）", aErr)
				}
			} else {
				autoApplyStatus = "未开启"
				stageText = "节点快照已更新"
			}
			return summary, nil
		case "ruleset.sync":
			declared, _ := d.ProfMgr.ExtractDeclaredRuleSets()
			okCnt, failCnt := 0, 0
			for _, it := range declared {
				if _, sErr := d.RuleSetMgr.SyncTemplateRuleSet(ctx, it, ""); sErr != nil {
					failCnt++
					failedItems = append(failedItems, fmt.Sprintf("%s（%v）", it.Tag, sErr))
				} else {
					okCnt++
					updatedItems = append(updatedItems, it.Tag)
				}
			}
			taskFailed = failCnt > 0
			summary = fmt.Sprintf("规则集同步完成：成功 %d / 失败 %d", okCnt, failCnt)
			if cfg.AutoApplyOnChange && okCnt > 0 {
				if _, _, aErr := d.GenMgr.OneClickApply(ctx, d.buildTemplateCompileInput(), d.SingBoxBin, d.runtimeRestartHook()); aErr == nil {
					autoApplyStatus = "成功"
					stageText = "稳定运行验证成功"
					verifyText = "通过"
					summary += "（已自动生效）"
				} else {
					taskFailed = true
					autoApplyStatus = "失败"
					stageText = "自动应用失败（已保留原运行配置）"
					summary += fmt.Sprintf("（自动生效失败：%v）", aErr)
				}
			} else {
				autoApplyStatus = "未开启"
				stageText = "本地规则集缓存已同步"
			}
			return summary, nil
		default:
			return "", fmt.Errorf("不支持的调度任务类型 %q", taskType)
		}
	})
	if err != nil {
		d.dispatchUnifiedNotify(ctx, notify.Event{
			Category:  "proxy.sub",
			TaskTitle: "代理定时任务",
			Status:    "fail",
			Headline:  "定时任务执行失败",
			Detail:    fmt.Sprintf("%s: %v", taskType, err),
		})
		return "", st, err
	}
	cat := "proxy.sub"
	title := "订阅刷新任务"
	headline := "订阅刷新完成"
	if taskType == "ruleset.sync" {
		cat = "proxy.ruleset"
		title = "规则集同步任务"
		headline = "规则集同步完成"
	}
	evStatus := "ok"
	itemsTitle := "更新清单"
	items := updatedItems
	if taskFailed {
		evStatus = "warn"
		if len(updatedItems) == 0 {
			evStatus = "fail"
			headline = title + "失败"
		} else {
			headline = title + "部分失败"
		}
		if len(failedItems) > 0 {
			itemsTitle = "异常清单"
			items = failedItems
		}
	}
	d.dispatchUnifiedNotify(ctx, notify.Event{
		Category:   cat,
		TaskTitle:  title,
		Status:     evStatus,
		Headline:   headline,
		ItemsTitle: itemsTitle,
		Items:      items,
		AutoApply:  autoApplyStatus,
		Stage:      stageText,
		Detail:     summary,
		Verify:     verifyText,
	})
	return summary, st, nil
}

// StartScheduler runs the hourly background scheduler loop for automatic subscription refresh
// and rule-set updates, plus optional one-shot boot catch-up, honoring ctx cancellation.
func (d *Daemon) StartScheduler(ctx context.Context) {
	if d.SchedMgr == nil {
		return
	}
	bootTimer := time.NewTimer(30 * time.Second)
	defer bootTimer.Stop()
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	checkAndRun := func(now time.Time) {
		cfg, st := d.SchedMgr.GetSchedule()
		today := now.Format("2006-01-02")
		if cfg.SubEnabled && now.Hour() == cfg.SubHour && !strings.HasPrefix(st.LastSubRunAt, today) {
			_, _, _ = d.ExecuteScheduledTask(ctx, "subscription.refresh")
		}
		if cfg.RuleSetEnabled && now.Hour() == cfg.RuleSetHour && !strings.HasPrefix(st.LastRuleSetRunAt, today) {
			_, _, _ = d.ExecuteScheduledTask(ctx, "ruleset.sync")
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-bootTimer.C:
			cfg, st := d.SchedMgr.GetSchedule()
			if cfg.SubEnabled && cfg.SubRunOnBoot && !strings.HasPrefix(st.LastSubRunAt, time.Now().Format("2006-01-02")) {
				_, _, _ = d.ExecuteScheduledTask(ctx, "subscription.refresh")
			}
		case now := <-ticker.C:
			checkAndRun(now)
		}
	}
}

func (d *Daemon) handleNPScheduleRun(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		TaskType string `json:"task_type"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	summary, st, err := d.ExecuteScheduledTask(ctx, p.TaskType)
	if err != nil {
		return nil, err
	}
	return map[string]any{"summary": summary, "state": st}, nil
}

func (d *Daemon) handleNPNotifyGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return nil, fmt.Errorf("通知统一由 NexVia 日志与告警配置")
}

func (d *Daemon) handleNPNotifySave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return nil, fmt.Errorf("通知统一由 NexVia 日志与告警配置")
}

func (d *Daemon) handleNPNotifyTest(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return nil, fmt.Errorf("通知统一由 NexVia 日志与告警配置")
}

func (d *Daemon) handleNPProfileStatus(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.GenMgr.Status(), nil
}

func (d *Daemon) handleNPProfileCompile(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.GenMgr.GenerateCandidate(d.buildTemplateCompileInput())
}

func (d *Daemon) handleNPProfileApply(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	out, st, err := d.GenMgr.OneClickApply(ctx, d.buildTemplateCompileInput(), d.SingBoxBin, d.runtimeRestartHook())
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"applied": true,
		"result":  out,
		"status":  st,
	}, nil
}

func (d *Daemon) handleNPProfileRollback(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.GenMgr.Rollback(ctx, d.runtimeRestartHook())
	if err != nil {
		return nil, err
	}
	return map[string]any{"rolled_back": true, "status": st}, nil
}

func (d *Daemon) handleNPSelectorsList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	mainSel, groups := d.SelMgr.List()
	nodes := d.SubMgr.ListAllMergedNodes()
	regionGroups, resolvedGroups, unmatched := d.SelMgr.ResolveAll(nodes)

	// Enrich live active selection ("now") when Clash API is reachable
	settings := d.CoreMgr.GetRuntimeSettings()
	liveOnline := false
	if settings.ClashAPIEnabled && settings.ClashAPIListen != "" {
		cp := npcp.NewClient(settings.ClashAPIListen, settings.ClashAPISecret)
		if proxies, err := cp.ListProxies(ctx); err == nil {
			liveOnline = true
			for i := range resolvedGroups {
				if p, ok := proxies[resolvedGroups[i].Tag]; ok {
					resolvedGroups[i].Now = p.Now
				}
			}
			for i := range regionGroups {
				if p, ok := proxies[regionGroups[i].Tag]; ok {
					regionGroups[i].Now = p.Now
				}
			}
		}
	}
	return map[string]any{
		"main_selector":   mainSel,
		"groups":          groups,
		"region_groups":   regionGroups,
		"resolved_groups": resolvedGroups,
		"unmatched_nodes": unmatched,
		"clash_api_live":  liveOnline,
	}, nil
}

func (d *Daemon) handleNPSelectorsSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p npsel.PolicyGroup
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	saved, err := d.SelMgr.Save(p)
	if err != nil {
		return nil, err
	}
	return map[string]any{"group": saved}, nil
}

func (d *Daemon) handleNPSelectorsDelete(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if err := d.SelMgr.Delete(p.ID); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": p.ID}, nil
}

func (d *Daemon) handleNPSelectorsSwitch(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Group string `json:"group"`
		Node  string `json:"node"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	settings := d.CoreMgr.GetRuntimeSettings()
	if !settings.ClashAPIEnabled || settings.ClashAPIListen == "" {
		return nil, fmt.Errorf("Clash API 控制面未启用")
	}
	cp := npcp.NewClient(settings.ClashAPIListen, settings.ClashAPISecret)
	if err := cp.SelectProxy(ctx, p.Group, p.Node); err != nil {
		return nil, err
	}
	return map[string]any{"switched": true, "group": p.Group, "node": p.Node}, nil
}

func (d *Daemon) handleNPNodesList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	nodes := d.SubMgr.ListAllMergedNodes()
	subs, _ := d.SubMgr.List()
	subNames := map[string]string{"manual": "手工节点"}
	for _, s := range subs {
		subNames[s.ID] = s.Name
	}
	return map[string]any{
		"nodes":        nodes,
		"total":        len(nodes),
		"source_names": subNames,
	}, nil
}

func (d *Daemon) handleNPNodeManualSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p npconv.NodeIR
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	saved, err := d.SubMgr.SaveManualNode(p)
	if err != nil {
		return nil, err
	}
	return map[string]any{"node": saved}, nil
}

func (d *Daemon) handleNPNodeManualImport(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Raw string `json:"raw"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	imported, err := d.SubMgr.ImportManualURIs(p.Raw)
	if err != nil {
		return nil, err
	}
	return map[string]any{"nodes": imported, "count": len(imported)}, nil
}

func (d *Daemon) handleNPNodeManualDelete(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if err := d.SubMgr.DeleteManualNode(p.ID); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": p.ID}, nil
}

func (d *Daemon) handleNPNodeProbe(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		NodeIDs   []string `json:"node_ids"`
		TestURL   string   `json:"test_url,omitempty"`
		TimeoutMS int      `json:"timeout_ms,omitempty"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	all := d.SubMgr.ListAllMergedNodes()
	byID := map[string]npconv.NodeIR{}
	for _, n := range all {
		byID[n.ID] = n
	}
	targets := make([]npconv.NodeIR, 0, len(p.NodeIDs))
	if len(p.NodeIDs) == 0 {
		for i := 0; i < len(all) && i < 20; i++ {
			targets = append(targets, all[i])
		}
	} else {
		for _, id := range p.NodeIDs {
			if n, ok := byID[id]; ok {
				targets = append(targets, n)
			}
		}
	}

	settings := d.CoreMgr.GetRuntimeSettings()
	var cpClient *npcp.Client
	if settings.ClashAPIEnabled && settings.ClashAPIListen != "" {
		cand := npcp.NewClient(settings.ClashAPIListen, settings.ClashAPISecret)
		if _, err := cand.Version(ctx); err == nil {
			cpClient = cand
		}
	}

	results := make([]npcp.ProbeResult, 0, len(targets))
	for _, n := range targets {
		pr := npcp.ProbeResult{NodeID: n.ID, NodeName: n.Name}
		if cpClient != nil {
			ms, err := cpClient.TestNodeDelay(ctx, n.Name, p.TestURL, p.TimeoutMS)
			pr.Method = "clash_api"
			if err == nil {
				pr.OK = true
				pr.LatencyMS = ms
			} else {
				pr.Error = err.Error()
			}
		} else {
			ms, err := npcp.ProbeNodeTCP(ctx, n.Server, n.Port, 3*time.Second)
			pr.Method = "tcp_connect"
			if err == nil {
				pr.OK = true
				pr.LatencyMS = ms
			} else {
				pr.Error = err.Error()
			}
		}
		results = append(results, pr)
	}
	return map[string]any{"results": results}, nil
}

func (d *Daemon) handleNPSubsList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	list, err := d.SubMgr.List()
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"subscriptions":    list,
		"total_nodes":      len(d.SubMgr.ListAllMergedNodes()),
		"profile_dns_tags": d.templateDNSTags(),
		"matrix":           d.GenMgr.GetMatrixPolicy(),
	}, nil
}

func (d *Daemon) handleNPSubsSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p npsub.Subscription
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	saved, err := d.SubMgr.Save(p)
	if err != nil {
		return nil, err
	}
	return map[string]any{"subscription": saved}, nil
}

func (d *Daemon) handleNPSubsDelete(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if err := d.SubMgr.Delete(p.ID); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": p.ID}, nil
}

func (d *Daemon) handleNPSubsFetch(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID       string `json:"id"`
		ProxyURL string `json:"proxy_url,omitempty"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return d.SubMgr.Fetch(ctx, p.ID, p.ProxyURL)
}

func (d *Daemon) handleNPSubsPreview(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Raw       string                `json:"raw"`
		Operators []npconv.OperatorSpec `json:"operators,omitempty"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return npconv.RunPipeline(p.Raw, "preview", p.Operators, true)
}

func (d *Daemon) handleCoreStatus(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	supSt := d.Supervisor.Status()
	settings := d.CoreMgr.GetRuntimeSettings()
	source := d.CoreMgr.GetSource()
	binFound, binPath, binVer, binHasBackup := d.CoreMgr.ProbeBinary(ctx, d.SingBoxBin)

	var startedAt time.Time
	if supSt.StartedAtUTC != "" {
		startedAt, _ = time.Parse(time.RFC3339, supSt.StartedAtUTC)
	}
	metrics := npsup.CollectProcessMetrics(supSt.PID, startedAt, d.templateTUNInterface())

	d.mu.Lock()
	fault := d.faultState
	tunV4 := d.tunV4Ready || metrics.TUNIPv4Up
	tunV6 := d.tunV6Ready || metrics.TUNIPv6Up
	d.mu.Unlock()

	subs, _ := d.SubMgr.List()
	allNodes := d.SubMgr.ListAllMergedNodes()
	profSnap, _ := d.ProfMgr.Get()
	declaredRS, _ := d.ProfMgr.ExtractDeclaredRuleSets()
	rsInv := d.RuleSetMgr.InventoryForTemplate(declaredRS)
	return map[string]any{
		"nexproxy_version":   OmniaVersion,
		"contract_version":   contract.ContractVersion,
		"running":            supSt.Running,
		"manual_stopped":     st.ManualStopped,
		"pid":                supSt.PID,
		"uptime":             metrics.Uptime,
		"cpu_percent":        metrics.CPUPercent,
		"memory_usage":       metrics.MemoryUsage,
		"tun_ipv4_ready":     tunV4,
		"tun_ipv6_ready":     tunV6,
		"fault_state":        fault,
		"singbox_found":      binFound,
		"singbox_path":       binPath,
		"singbox_version":    binVer,
		"singbox_has_backup": binHasBackup,
		"singbox_channel":    source.Channel,
		"singbox_source":     source,
		"core_settings":      settings,
		"panel_settings":     settings,
		"profile_valid":      profSnap.Valid,
		"profile_updated_at": profSnap.UpdatedAt,
		"apply_status":       d.GenMgr.Status(),
		"subscriptions":      len(subs),
		"nodes":              len(allNodes),
		"rulesets_required":  rsInv.RequiredCount,
		"rulesets_ready":     rsInv.ReadyCount,
		"rulesets_missing":   rsInv.MissingCount,
	}, nil
}

func (d *Daemon) handleCoreSourceSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Reset  bool                       `json:"reset"`
		Source npcore.SingBoxSourceConfig `json:"source"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if p.Reset {
		saved, err := d.CoreMgr.ResetSource()
		if err != nil {
			return nil, err
		}
		return map[string]any{"singbox_source": saved}, nil
	}
	saved, err := d.CoreMgr.SaveSource(p.Source)
	if err != nil {
		return nil, err
	}
	return map[string]any{"singbox_source": saved}, nil
}

func (d *Daemon) handleCoreSettingsSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p npcore.CoreRuntimeSettings
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	saved, err := d.CoreMgr.SaveRuntimeSettings(p)
	if err != nil {
		return nil, err
	}
	return map[string]any{"core_settings": saved}, nil
}

func (d *Daemon) handleHealth(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return contract.HealthReport{
		Installed:           true,
		Running:             !st.ManualStopped,
		TUNIPv4Ready:        d.tunV4Ready,
		TUNIPv6Ready:        d.tunV6Ready,
		FaultState:          d.faultState,
		PreserveManualPause: true,
		Meta:                st.Lifecycle,
	}, nil
}

func (d *Daemon) handleApplyHandoff(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Handoff   contract.TrafficHandoffSpec  `json:"handoff"`
		DualStack contract.DualStackSpec       `json:"dualstack"`
		DNS       contract.DNSServiceDirectory `json:"dns"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode handoff: %w", err)
	}
	if err := p.Handoff.Validate(); err != nil {
		return nil, err
	}
	if err := p.DualStack.Validate(); err != nil {
		return nil, err
	}
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	st.LastHandoff = &p.Handoff
	st.LastDualStack = &p.DualStack
	st.LastDNSDir = &p.DNS
	if err := d.Store.Save(st); err != nil {
		return nil, err
	}
	d.mu.Lock()
	d.tunV4Ready = p.DualStack.EnableIPv4
	d.tunV6Ready = p.DualStack.EnableIPv6
	d.faultState = contract.FaultNone
	d.mu.Unlock()
	return map[string]any{"applied": true, "contract_version": contract.ContractVersion}, nil
}

func (d *Daemon) handleSelectSingBox(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cand SingBoxCandidate
	if err := json.Unmarshal(req.Payload, &cand); err != nil {
		return nil, err
	}
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	if err := SelectSingBox(&st, cand); err != nil {
		return nil, err
	}
	if err := d.Store.Save(st); err != nil {
		return nil, err
	}
	return st.Lifecycle, nil
}

func (d *Daemon) handleValidateProfile(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	rendered, preserved, err := RenderRuntimeProfile(req.Payload, "base_dns")
	if err != nil {
		return nil, err
	}
	checked := false
	if d.SingBoxBin != "" {
		if err := CheckWithSingBox(ctx, d.SingBoxBin, rendered); err != nil {
			return nil, err
		}
		checked = true
	}
	return map[string]any{
		"valid":                true,
		"x_rule_preserved_cnt": len(preserved),
		"singbox_checked":      checked,
	}, nil
}

func (d *Daemon) handleConvertSubscription(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Source    string                 `json:"source"`
		Raw       string                 `json:"raw"`
		Operators convert.OperatorConfig `json:"operators"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode convert_subscription: %w", err)
	}
	if p.Source == "" {
		p.Source = "subscription"
	}
	res, err := convert.Convert(p.Raw, p.Source, p.Operators)
	if err != nil {
		return nil, err
	}
	checked := false
	if d.SingBoxBin != "" {
		cfgBytes, err := convert.RenderSingBoxCheckConfig(res.Nodes)
		if err != nil {
			return nil, err
		}
		if err := CheckWithSingBox(ctx, d.SingBoxBin, cfgBytes); err != nil {
			return nil, fmt.Errorf("sing-box 校验转换节点失败: %w", err)
		}
		checked = true
	}
	if err := d.Store.SaveNodes(p.Source, res.Nodes); err != nil {
		return nil, err
	}
	return map[string]any{
		"source":          p.Source,
		"node_count":      len(res.Nodes),
		"outbound_count":  len(res.Outbounds),
		"singbox_checked": checked,
		"nodes":           res.Nodes,
	}, nil
}

func (d *Daemon) handleListNodes(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.Store.LoadNodes()
}

func (d *Daemon) handleProfileSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		RawConfig json.RawMessage `json:"raw_config"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return d.Profiles.SaveProfile(p.ID, p.Name, p.RawConfig)
}

func (d *Daemon) handleProfileActivate(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	if d.GenMgr != nil && d.GenMgr.Status().ActiveExists {
		return nil, fmt.Errorf("模板配置已生效，请通过 NexProxy 模板入口操作")
	}
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	var activatedRaw []byte
	checked := false
	rec, err := d.Profiles.ActivateProfile(p.ID, func(rendered []byte) error {
		activatedRaw = append([]byte(nil), rendered...)
		if d.SingBoxBin == "" {
			return nil
		}
		if err := CheckWithSingBox(ctx, d.SingBoxBin, rendered); err != nil {
			return err
		}
		checked = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	// AUD-P1-005: Unify activation -> active_profile.prev.json backup + active_profile.json (exact file read by supervisor)
	activePath := filepath.Join(d.Store.DataDir, "active_profile.json")
	if prevBytes, rErr := os.ReadFile(activePath); rErr == nil && len(prevBytes) > 0 {
		_ = store.AtomicWriteFile(filepath.Join(d.Store.DataDir, "active_profile.prev.json"), prevBytes, 0o600)
	}
	if len(activatedRaw) > 0 {
		if wErr := store.AtomicWriteFile(activePath, activatedRaw, 0o600); wErr != nil {
			return nil, fmt.Errorf("write unified active_profile.json: %w", wErr)
		}
	}
	return map[string]any{"active_id": rec.ID, "name": rec.Name, "singbox_checked": checked, "active_profile": activePath}, nil
}

func (d *Daemon) handleRuleSetSync(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Tag            string `json:"tag"`
		Format         string `json:"format"`
		Payload        string `json:"payload"`
		ExpectedSHA256 string `json:"expected_sha256,omitempty"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return d.RuleSets.SyncRuleSet(p.Tag, p.Format, []byte(p.Payload), p.ExpectedSHA256)
}

func (d *Daemon) handleDiagnostics(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		BaseWANReachable   *bool `json:"base_wan_reachable"`
		OmniaProcessUp     *bool `json:"omnia_process_up"`
		ProxyNodeReachable *bool `json:"proxy_node_reachable"`
	}
	if len(req.Payload) > 0 {
		_ = json.Unmarshal(req.Payload, &p)
	}
	if p.BaseWANReachable != nil && p.OmniaProcessUp != nil && p.ProxyNodeReachable != nil {
		return omniart.DiagnoseFault(*p.BaseWANReachable, *p.OmniaProcessUp, *p.ProxyNodeReachable), nil
	}
	// Real live probe when caller does not pass synthetic booleans
	sb := d.Supervisor.Status()
	st, _ := d.Store.Load()
	omniaUp := !st.ManualStopped && (sb.Running || !sb.BinaryPresent)
	report := omniart.DiagnoseFault(true, omniaUp, sb.ClashAPIReady || sb.Running)
	return map[string]any{
		"report":     report,
		"singbox":    sb,
		"manual_off": st.ManualStopped,
	}, nil
}

func (d *Daemon) handleRuntimeStatus(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	nodes, _ := d.Store.LoadNodes()
	ex := d.Store.LoadExtra()
	return map[string]any{
		"omnia_version":      OmniaVersion,
		"contract_version":   contract.ContractVersion,
		"lifecycle":          st.Lifecycle,
		"manual_stopped":     st.ManualStopped,
		"last_handoff":       st.LastHandoff,
		"last_dualstack":     st.LastDualStack,
		"singbox":            d.Supervisor.Status(),
		"node_count":         len(nodes.Nodes),
		"subscription_count": len(ex.Subscriptions),
		"policy_group_count": len(ex.PolicyGroups),
	}, nil
}

func (d *Daemon) handleSingBoxControl(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Action string `json:"action"` // start | stop | reload | manual_pause | resume
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	switch p.Action {
	case "manual_pause":
		d.Supervisor.Stop()
		st.ManualStopped = true
		_ = d.Store.Save(st)
		return map[string]any{"action": p.Action, "manual_stopped": true, "singbox": d.Supervisor.Status()}, nil
	case "resume":
		st.ManualStopped = false
		_ = d.Store.Save(st)
		return map[string]any{"action": p.Action, "manual_stopped": false, "singbox": d.Supervisor.Status()}, nil
	case "stop":
		d.Supervisor.Stop()
		return map[string]any{"action": p.Action, "singbox": d.Supervisor.Status()}, nil
	case "start", "reload":
		activeCfg := d.activeConfigPath()
		if err := d.Supervisor.Start(ctx, activeCfg); err != nil {
			return nil, err
		}
		st.ManualStopped = false
		_ = d.Store.Save(st)
		return map[string]any{"action": p.Action, "singbox": d.Supervisor.Status()}, nil
	default:
		return nil, fmt.Errorf("unknown singbox_control action %q", p.Action)
	}
}

func (d *Daemon) handleSubscriptionsList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	subs := d.Store.LoadExtra().Subscriptions
	proj := make([]SubscriptionRecord, len(subs))
	for i, s := range subs {
		proj[i] = s
		proj[i].URL = redactSubURL(s.URL)
	}
	return map[string]any{"subscriptions": proj}, nil
}

func redactSubURL(raw string) string {
	if raw == "" {
		return ""
	}
	// Strip user:pass@ and sensitive query parameter values (token/key/password/secret/uuid)
	if idx := strings.Index(raw, "://"); idx >= 0 {
		scheme := raw[:idx+3]
		rest := raw[idx+3:]
		if at := strings.Index(rest, "@"); at >= 0 {
			slash := strings.Index(rest, "/")
			if slash < 0 || at < slash {
				rest = "***REDACTED***@" + rest[at+1:]
			}
		}
		if q := strings.Index(rest, "?"); q >= 0 {
			base := rest[:q]
			parts := strings.Split(rest[q+1:], "&")
			for i, p := range parts {
				kv := strings.SplitN(p, "=", 2)
				if len(kv) == 2 {
					lk := strings.ToLower(kv[0])
					if strings.Contains(lk, "token") || strings.Contains(lk, "key") || strings.Contains(lk, "pass") || strings.Contains(lk, "secret") || strings.Contains(lk, "auth") || strings.Contains(lk, "uuid") {
						parts[i] = kv[0] + "=***CONFIGURED***"
					}
				}
			}
			return scheme + base + "?" + strings.Join(parts, "&")
		}
		return scheme + rest
	}
	return raw
}

func (d *Daemon) handleSubscriptionSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var sub SubscriptionRecord
	if err := json.Unmarshal(req.Payload, &sub); err != nil {
		return nil, err
	}
	if sub.Name == "" || sub.URL == "" {
		return nil, fmt.Errorf("subscription name and url are required")
	}
	if sub.ID == "" {
		sub.ID = fmt.Sprintf("sub-%d", time.Now().Unix())
	}
	if sub.OutboundMode == "" {
		sub.OutboundMode = "direct_wan"
	}
	ex := d.Store.LoadExtra()
	updated := false
	for i := range ex.Subscriptions {
		if ex.Subscriptions[i].ID == sub.ID {
			if strings.Contains(sub.URL, "***CONFIGURED***") || strings.Contains(sub.URL, "***REDACTED***") {
				sub.URL = ex.Subscriptions[i].URL
			}
			ex.Subscriptions[i] = sub
			updated = true
			break
		}
	}
	if !updated {
		ex.Subscriptions = append(ex.Subscriptions, sub)
	}
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	return map[string]any{"subscription": sub, "subscriptions": ex.Subscriptions}, nil
}

func (d *Daemon) handleSubscriptionFetch(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		ID       string `json:"id"`
		ProxyURL string `json:"proxy_url,omitempty"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	idx := -1
	for i := range ex.Subscriptions {
		if ex.Subscriptions[i].ID == p.ID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("未找到订阅源 %q", p.ID)
	}
	sub := ex.Subscriptions[idx]
	raw, err := FetchRemoteURL(ctx, sub.URL, sub.OutboundMode, p.ProxyURL)
	if err != nil {
		ex.Subscriptions[idx].LastError = err.Error()
		_ = d.Store.SaveExtra(ex)
		return nil, fmt.Errorf("拉取订阅 %s 失败（已保留上次可用快照）: %w", sub.Name, err)
	}
	opCfg := convert.OperatorConfig{
		Deduplicate: ex.SubPolicy.Deduplicate || len(ex.SubPolicy.BannedKeywords) == 0,
	}
	if len(ex.SubPolicy.BannedKeywords) > 0 {
		opCfg.ExcludeRegex = strings.Join(ex.SubPolicy.BannedKeywords, "|")
	}
	res, err := convert.Convert(string(raw), sub.Name, opCfg)
	if err != nil {
		ex.Subscriptions[idx].LastError = err.Error()
		_ = d.Store.SaveExtra(ex)
		return nil, err
	}
	if err := d.Store.SaveNodes(sub.Name, res.Nodes); err != nil {
		return nil, err
	}
	ex.Subscriptions[idx].NodeCount = len(res.Nodes)
	ex.Subscriptions[idx].LastSyncUTC = time.Now().UTC().Format(time.RFC3339)
	ex.Subscriptions[idx].LastError = ""
	_ = d.Store.SaveExtra(ex)
	return map[string]any{"subscription": ex.Subscriptions[idx], "node_count": len(res.Nodes)}, nil
}

func (d *Daemon) handlePolicyGroupsList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return map[string]any{"policy_groups": d.Store.LoadExtra().PolicyGroups}, nil
}

func (d *Daemon) handlePolicyGroupsSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		PolicyGroups []PolicyGroupSpec `json:"policy_groups"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	ex.PolicyGroups = p.PolicyGroups
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	return map[string]any{"policy_groups": ex.PolicyGroups}, nil
}

func (d *Daemon) handleProfilesList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	dir := filepath.Join(d.Store.DataDir, "profiles")
	entries, _ := os.ReadDir(dir)
	out := []map[string]any{}
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			if fi, err := e.Info(); err == nil {
				out = append(out, map[string]any{"file": e.Name(), "size_bytes": fi.Size(), "mod_utc": fi.ModTime().UTC().Format(time.RFC3339)})
			}
		}
	}
	return map[string]any{"profiles": out}, nil
}

func (d *Daemon) handleRuleSetsList(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	dir := filepath.Join(d.Store.DataDir, "rulesets")
	entries, _ := os.ReadDir(dir)
	out := []map[string]any{}
	for _, e := range entries {
		if !e.IsDir() {
			if fi, err := e.Info(); err == nil {
				out = append(out, map[string]any{"file": e.Name(), "size_bytes": fi.Size(), "mod_utc": fi.ModTime().UTC().Format(time.RFC3339)})
			}
		}
	}
	return map[string]any{"rulesets": out}, nil
}

func (d *Daemon) handleDNSGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.Store.LoadExtra().ProxyDNS, nil
}

func (d *Daemon) handleDNSSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cfg ProxyDNSConfig
	if err := json.Unmarshal(req.Payload, &cfg); err != nil {
		return nil, err
	}
	if cfg.DefaultDomainResolver == "" {
		cfg.DefaultDomainResolver = "base_dns"
	}
	ex := d.Store.LoadExtra()
	ex.ProxyDNS = cfg
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	return ex.ProxyDNS, nil
}

func (d *Daemon) handleNotifyGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return nil, fmt.Errorf("通知统一由 NexVia 日志与告警配置")
}

func (d *Daemon) handleNotifySave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return nil, fmt.Errorf("通知统一由 NexVia 日志与告警配置")
}

func (d *Daemon) handleNotifyTest(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Key      string `json:"key"`
		Severity string `json:"severity"`
		Message  string `json:"message"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	ev, emitted := d.Notify.Emit(p.Key, p.Severity, p.Message, time.Now().UTC())
	return map[string]any{"emitted": emitted, "event": ev}, nil
}

func (d *Daemon) handleBackupData(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	name := req.Target
	if name == "" {
		name = "omnia-backup.json"
	}
	dest := filepath.Join(d.Store.DataDir, "backups", name)
	sha, err := d.Store.ExportIndependentBackup(dest)
	if err != nil {
		return nil, err
	}
	return map[string]any{"backup_file": dest, "sha256": sha}, nil
}

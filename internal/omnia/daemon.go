package omnia

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/ipc"
	npcp "github.com/miozen/nexvia/internal/nexproxy/controlplane"
	npcore "github.com/miozen/nexvia/internal/nexproxy/coremgr"
	npconv "github.com/miozen/nexvia/internal/nexproxy/convert"
	npdiag "github.com/miozen/nexvia/internal/nexproxy/diagnostics"
	npgen "github.com/miozen/nexvia/internal/nexproxy/generator"
	nprs "github.com/miozen/nexvia/internal/nexproxy/ruleset"
	npsched "github.com/miozen/nexvia/internal/nexproxy/scheduler"
	npsel "github.com/miozen/nexvia/internal/nexproxy/selector"
	npstore "github.com/miozen/nexvia/internal/nexproxy/storage"
	npsub "github.com/miozen/nexvia/internal/nexproxy/subscription"
	npsup "github.com/miozen/nexvia/internal/nexproxy/supervisor"
	"github.com/miozen/nexvia/internal/omnia/convert"
	omniart "github.com/miozen/nexvia/internal/omnia/runtime"
	"github.com/miozen/nexvia/internal/store"
)

// Daemon implements Nexvia's frozen v1.0.0 contract over /run/nexvia/omnia.sock (0660 UDS).
type Daemon struct {
	SocketPath  string
	SocketGroup string
	SingBoxBin  string
	Store       *DataStore
	Profiles    *omniart.ProfileManager
	RuleSets    *omniart.RuleSetManager
	Notify      *omniart.NotifyDispatcher
	Supervisor  *SingBoxSupervisor
	DomainStore *npstore.DomainStore
	CoreMgr     *npcore.Manager
	SubMgr      *npsub.Manager
	SelMgr      *npsel.Manager
	GenMgr      *npgen.Manager
	RuleSetMgr  *nprs.Manager
	SchedMgr    *npsched.Manager

	mu         sync.Mutex
	faultState contract.FaultState
	tunV4Ready bool
	tunV6Ready bool
}

func NewDaemon(sockPath, dataDir, singBoxBin string) *Daemon {
	ds := npstore.NewDomainStore(filepath.Join(dataDir, "domains"))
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
		GenMgr:      npgen.NewManager(filepath.Join(dataDir, "generated"), ds),
		RuleSetMgr:  nprs.NewManager(filepath.Join(dataDir, "rulesets"), ds),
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
			"np_subs_list":    d.handleNPSubsList,
			"np_subs_save":    d.handleNPSubsSave,
			"np_subs_delete":  d.handleNPSubsDelete,
			"np_subs_fetch":   d.handleNPSubsFetch,
			"np_subs_preview": d.handleNPSubsPreview,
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
		},
	}
}

func (d *Daemon) buildCompileInput() npgen.CompileInput {
	nodes := d.SubMgr.ListAllMergedNodes()
	rgs, pgs, _ := d.SelMgr.ResolveAll(nodes)
	mainSel, _ := d.SelMgr.List()
	return npgen.CompileInput{
		Core:         d.CoreMgr.GetRuntimeSettings(),
		Nodes:        nodes,
		RegionGroups: rgs,
		PolicyGroups: pgs,
		RuleSets:     d.RuleSetMgr.CompileRefs(),
		DNS:          d.GenMgr.GetDNSConfig(),
		DefaultFinal: mainSel,
	}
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
	return d.GenMgr.GetDNSConfig(), nil
}

func (d *Daemon) handleNPDNSSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cfg npgen.DNSConfig
	if err := json.Unmarshal(req.Payload, &cfg); err != nil {
		return nil, err
	}
	return d.GenMgr.SaveDNSConfig(cfg)
}

func (d *Daemon) handleNPDiagOverview(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	sb := d.Supervisor.Status()
	core := d.CoreMgr.GetRuntimeSettings()
	clashOK := false
	if core.ClashAPIEnabled && core.ClashAPIListen != "" {
		cp := npcp.NewClient(core.ClashAPIListen, core.ClashAPISecret)
		if _, err := cp.Version(ctx); err == nil {
			clashOK = true
		}
	}
	readiness := npdiag.ProbeTUNReadiness(ctx, core.TUNInterface, sb.Running, clashOK)
	return map[string]any{
		"readiness":         readiness,
		"singbox":           sb,
		"clash_api_enabled": core.ClashAPIEnabled,
		"clash_api_listen":  core.ClashAPIListen,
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
	logPath := filepath.Join(d.Store.DataDir, "sing-box.log")
	lines, src := npdiag.ReadRecentLogs(ctx, logPath, 150)
	return map[string]any{"lines": lines, "source": src}, nil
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

func (d *Daemon) handleNPScheduleRun(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		TaskType string `json:"task_type"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	cfg, _ := d.SchedMgr.GetSchedule()
	var summary string
	st, err := d.SchedMgr.RunTaskLocked(p.TaskType, func() (string, error) {
		switch p.TaskType {
		case "subscription.refresh":
			subs, _ := d.SubMgr.List()
			okCnt, failCnt := 0, 0
			for _, sub := range subs {
				if !sub.Enabled {
					continue
				}
				if _, fErr := d.SubMgr.Fetch(ctx, sub.ID, ""); fErr != nil {
					failCnt++
				} else {
					okCnt++
				}
			}
			summary = fmt.Sprintf("订阅刷新完成：成功 %d / 失败 %d", okCnt, failCnt)
			if cfg.AutoApplyOnChange && okCnt > 0 {
				if _, aErr := d.GenMgr.ApplyAtomic(ctx, d.buildCompileInput(), d.SingBoxBin); aErr == nil {
					summary += "（已自动生效）"
				}
			}
			return summary, nil
		case "ruleset.sync":
			items := d.RuleSetMgr.List()
			okCnt, failCnt := 0, 0
			for _, it := range items {
				if !it.Enabled {
					continue
				}
				if _, sErr := d.RuleSetMgr.Sync(ctx, it.ID, ""); sErr != nil {
					failCnt++
				} else {
					okCnt++
				}
			}
			summary = fmt.Sprintf("规则集同步完成：成功 %d / 失败 %d", okCnt, failCnt)
			if cfg.AutoApplyOnChange && okCnt > 0 {
				if _, aErr := d.GenMgr.ApplyAtomic(ctx, d.buildCompileInput(), d.SingBoxBin); aErr == nil {
					summary += "（已自动生效）"
				}
			}
			return summary, nil
		default:
			return "", fmt.Errorf("unsupported task_type %q", p.TaskType)
		}
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"summary": summary, "state": st}, nil
}

func (d *Daemon) handleNPNotifyGet(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.SchedMgr.GetNotifyMasked(), nil
}

func (d *Daemon) handleNPNotifySave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cfg npsched.NotifyConfig
	if err := json.Unmarshal(req.Payload, &cfg); err != nil {
		return nil, err
	}
	return d.SchedMgr.SaveNotify(cfg)
}

func (d *Daemon) handleNPNotifyTest(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	sent, reason := d.SchedMgr.SendNotification(ctx, "manual-test", "NexProxy 测试通知", "这是一条来自 NexVia 代理服务的连通性测试消息。", "", true)
	return map[string]any{"sent": sent, "reason": reason}, nil
}

func (d *Daemon) handleNPProfileStatus(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.GenMgr.Status(), nil
}

func (d *Daemon) handleNPProfileCompile(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.GenMgr.CompileAndCheck(ctx, d.buildCompileInput(), d.SingBoxBin)
}

func (d *Daemon) handleNPProfileApply(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	out, err := d.GenMgr.ApplyAtomic(ctx, d.buildCompileInput(), d.SingBoxBin)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"applied": true,
		"result":  out,
		"status":  d.GenMgr.Status(),
	}, nil
}

func (d *Daemon) handleNPProfileRollback(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.GenMgr.Rollback()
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
		"subscriptions": list,
		"total_nodes":   len(d.SubMgr.ListAllNodes()),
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
	binPath, binVer, binFound := npcore.ProbeSingBoxBinary(ctx, d.SingBoxBin)

	var startedAt time.Time
	if supSt.StartedAtUTC != "" {
		startedAt, _ = time.Parse(time.RFC3339, supSt.StartedAtUTC)
	}
	metrics := npsup.CollectProcessMetrics(supSt.PID, startedAt, settings.TUNInterface)

	d.mu.Lock()
	fault := d.faultState
	tunV4 := d.tunV4Ready || metrics.TUNIPv4Up
	tunV6 := d.tunV6Ready || metrics.TUNIPv6Up
	d.mu.Unlock()

	nodesSnap, _ := d.Store.LoadNodes()
	ex := d.Store.LoadExtra()
	return map[string]any{
		"nexproxy_version": OmniaVersion,
		"contract_version": contract.ContractVersion,
		"running":          supSt.Running,
		"manual_stopped":   st.ManualStopped,
		"pid":              supSt.PID,
		"uptime":           metrics.Uptime,
		"cpu_percent":      metrics.CPUPercent,
		"memory_usage":     metrics.MemoryUsage,
		"tun_ipv4_ready":   tunV4,
		"tun_ipv6_ready":   tunV6,
		"fault_state":      fault,
		"singbox_found":    binFound,
		"singbox_path":     binPath,
		"singbox_version":  binVer,
		"singbox_channel":  source.Channel,
		"singbox_source":   source,
		"core_settings":    settings,
		"subscriptions":    len(ex.Subscriptions),
		"nodes":            len(nodesSnap.Nodes),
		"policy_groups":    len(ex.PolicyGroups),
	}, nil
}

func (d *Daemon) handleCoreSourceSave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Reset   bool                       `json:"reset"`
		Channel string                     `json:"channel"`
		Source  npcore.SingBoxSourceConfig `json:"source"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	if p.Reset {
		ch := p.Channel
		if ch == "" {
			ch = p.Source.Channel
		}
		saved, err := d.CoreMgr.ResetSource(ch)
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
			return nil, fmt.Errorf("sing-box check converted outbounds failed: %w", err)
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
		activeCfg := filepath.Join(d.Store.DataDir, "active_profile.json")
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
		return nil, fmt.Errorf("subscription %q not found", p.ID)
	}
	sub := ex.Subscriptions[idx]
	raw, err := FetchRemoteURL(ctx, sub.URL, sub.OutboundMode, p.ProxyURL)
	if err != nil {
		ex.Subscriptions[idx].LastError = err.Error()
		_ = d.Store.SaveExtra(ex)
		return nil, fmt.Errorf("fetch subscription %s failed (last-good preserved): %w", sub.Name, err)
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
	cfg := d.Store.LoadExtra().Notify
	if cfg.TelegramBotToken != "" {
		cfg.TelegramBotToken = "***CONFIGURED***"
	}
	return cfg, nil
}

func (d *Daemon) handleNotifySave(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cfg OmniaNotifyConfig
	if err := json.Unmarshal(req.Payload, &cfg); err != nil {
		return nil, err
	}
	ex := d.Store.LoadExtra()
	if cfg.TelegramBotToken == "***CONFIGURED***" {
		cfg.TelegramBotToken = ex.Notify.TelegramBotToken
	} else if cfg.TelegramBotToken == "__CLEAR__" {
		cfg.TelegramBotToken = ""
	}
	ex.Notify = cfg
	if err := d.Store.SaveExtra(ex); err != nil {
		return nil, err
	}
	masked := ex.Notify
	if masked.TelegramBotToken != "" {
		masked.TelegramBotToken = "***CONFIGURED***"
	}
	return masked, nil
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

// Command nexvia-ctl is Nexvia's privileged base-network control daemon.
// It listens on a 0660 Unix Domain Socket, enforces kernel SO_PEERCRED identity
// (UID/GID whitelist) and strict action whitelisting, commits authoritative
// BaseConfig to SQLite WAL, applies real Debian 13 networkd/nftables/dnsmasq/
// unbound/sysctl configs via adapter.SystemApplier, and arms independent 120s
// rollback supervision via nexvia-rescue.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/miozen/nexvia/internal/adapter"
	"github.com/miozen/nexvia/internal/adapter/dnsassociation"
	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/backup"
	"github.com/miozen/nexvia/internal/components"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/domain"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/iplist"
	"github.com/miozen/nexvia/internal/notify"
	"github.com/miozen/nexvia/internal/ops"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/syssched"
	"github.com/miozen/nexvia/internal/tx"
	"github.com/miozen/nexvia/internal/upgrade"
)

const version = "0.12.0-prf6"

func main() {
	if len(os.Args) > 1 && os.Args[1] == appplatform.ComposeValidationWorkerFlag {
		if err := appplatform.RunComposeValidationWorker(os.Args[2:]); err != nil {
			log.Fatalf("Compose validation: %v", err)
		}
		return
	}
	sockPath := flag.String("socket", "/run/nexvia/ctl.sock", "Unix Domain Socket path (0660)")
	sockGroup := flag.String("socket-group", "", "Optional OS group allowed to connect over UDS (e.g. nexvia)")
	stateDir := flag.String("state-dir", "/var/lib/nexvia", "Authoritative SQLite and artifact directory")
	renderDir := flag.String("render-dir", "", "Optional staging root dir (overrides /etc paths for isolated tests)")
	applySystem := flag.Bool("apply-system", false, "Apply rendered configs to live Linux subsystems (nft/sysctl/networkd/dns)")
	rescueBin := flag.String("rescue-bin", "/usr/local/sbin/nexvia-rescue", "Path to standalone nexvia-rescue binary for 120s watchdog")
	dnsAssociation := flag.Bool("dns-association", false, "Run only the confined DNS association writer")
	showVersion := flag.Bool("version", false, "Print version and contract version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-ctl %s (contract %s)\n", version, contract.ContractVersion)
		return
	}

	if *dnsAssociation {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := dnsassociation.Serve(ctx, dnsassociation.PolicyPath, dnsassociation.SocketPath, "nexvia-dns"); err != nil {
			log.Fatalf("DNS association: %v", err)
		}
		return
	}

	cfgStore, err := store.OpenConfigStore(filepath.Join(*stateDir, "config.db"))
	if err != nil {
		log.Fatalf("open config store: %v", err)
	}
	defer cfgStore.Close()

	paths := resolvePaths(*renderDir)
	applier := adapter.NewSystemApplier(paths, *applySystem)

	artStore := store.ArtifactStore{Dir: filepath.Join(*stateDir, "last-good")}
	ipListMgr := &iplist.Manager{Dir: filepath.Join(*stateDir, "iplist")}
	opsStore := &ops.OpsStateStore{Dir: filepath.Join(*stateDir, "ops")}
	backupRet := backup.RetentionStore{Dir: filepath.Join(*stateDir, "backups")}
	upgMgr := upgrade.Manager{StateDir: filepath.Join(*stateDir, "upgrade")}
	productUpgrader := upgrade.NewProductUpgrader(filepath.Join(*stateDir, "upgrade"), version)
	compExec := components.NewHostExecutor(*stateDir, *applySystem)
	appPlatform := appplatform.NewPlatformManager(*stateDir)
	appHostDriver := appplatform.NewHostDriver(appPlatform)
	appHostDriver.ComposeLANBindIPs = func() []string {
		var ips []string
		if cfg, err := cfgStore.CurrentConfig(); err == nil {
			for _, lan := range cfg.LANs {
				if prefix, err := netip.ParsePrefix(lan.CIDR); err == nil {
					ips = append(ips, prefix.Addr().String())
				}
			}
		}
		return ips
	}
	recoveryCtx, cancelRecovery := context.WithTimeout(context.Background(), 90*time.Second)
	if err := appHostDriver.ReconcileConfigTransactions(recoveryCtx); err != nil {
		log.Printf("component configuration recovery: %v", err)
	}
	cancelRecovery()
	if n := appPlatform.ReconcileInterruptedTasks(); n > 0 {
		log.Printf("APP-02 boot reconcile transitioned %d interrupted app lifecycle task(s)", n)
	}
	diagPool := ops.NewBoundedPool(2)
	trialCoord := tx.NewTrialCoordinator(artStore)
	var writeMu sync.Mutex

	resolveRunningStrictProxy := func() (string, error) {
		resp, err := ipc.Call(contract.NexProxySocketPath, ipc.Request{Action: "np_notify_proxy_meta"}, 2*time.Second)
		if err != nil || !resp.OK {
			return "", fmt.Errorf("STRICT_PROXY_UNAVAILABLE")
		}
		var info struct {
			ProxyURL string `json:"proxy_url"`
		}
		if json.Unmarshal(resp.Data, &info) != nil || info.ProxyURL == "" {
			return "", fmt.Errorf("STRICT_PROXY_UNAVAILABLE")
		}
		return info.ProxyURL, nil
	}
	// Unified delivery is ordered for internally generated events and uses one state transaction.
	sendNotification := func(ctx context.Context, cfg notify.Config, ev notify.Event) notify.DispatchResult {
		redact := func(value string) string { clean, _ := ops.RedactSensitiveText(value); return clean }
		ev.Detail = redact(ev.Detail)
		ev.Headline = redact(ev.Headline)
		ev.Stage = redact(ev.Stage)
		for i := range ev.Items {
			ev.Items[i] = redact(ev.Items[i])
		}
		proxyURL := ""
		if cfg.OutboundMode == "strict_proxy" {
			proxyURL, _ = resolveRunningStrictProxy()
		}

		allowed := map[string]bool{}
		if base, err := cfgStore.CurrentConfig(); err == nil {
			for _, wan := range base.WANs {
				allowed[adapter.WANSessionInterface(wan)] = true
			}
			for _, lan := range base.LANs {
				allowed[lan.BridgeName] = false
			}
		}
		return notify.Send(ctx, cfg, ev, proxyURL, allowed)
	}
	saveNotifyResult := func(result notify.DispatchResult) (ops.PersistedOpsState, error) {
		return opsStore.Update(func(st *ops.PersistedOpsState) {
			if !result.Skipped {
				st.NotifyChannel.LastAttemptAt = result.AttemptAt
				st.NotifyChannel.LastSent = result.Sent
				st.NotifyChannel.LastAccepted = result.Accepted
				st.NotifyChannel.LastChannel = result.Channel
				st.NotifyChannel.LastJobID = result.JobID
				st.NotifyChannel.LastReason = result.Reason
			}
		})
	}
	addNotifyAlert := func(severity string, ev notify.Event) (ops.PersistedOpsState, error) {
		return opsStore.Update(func(st *ops.PersistedOpsState) {
			if st.NotifyChannel.InAppEnabled {
				message, _ := ops.RedactSensitiveText(ev.Headline + "：" + ev.Detail)
				st.Alerts = append(st.Alerts, ops.AlertRecord{ID: fmt.Sprintf("alt-%d", time.Now().UnixNano()), Severity: severity, Message: message, CreatedUTC: time.Now().UTC().Format(time.RFC3339)})
				if len(st.Alerts) > 200 {
					st.Alerts = st.Alerts[len(st.Alerts)-200:]
				}
			}
		})
	}
	notifyQueue := make(chan notify.Event, 128)
	go func() {
		for ev := range notifyQueue {
			cfg := opsStore.Load().NotifyChannel
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			result := sendNotification(ctx, cfg, ev)
			cancel()
			if _, err := saveNotifyResult(result); err != nil {
				log.Printf("notification state persistence failed: %v", err)
			}
		}
	}()
	emitSystemNotify := func(severity string, ev notify.Event) {
		if _, err := addNotifyAlert(severity, ev); err != nil {
			log.Printf("alert persistence failed: %v", err)
		}
		select {
		case notifyQueue <- ev:
		default:
			log.Printf("notification queue full: category=%s", ev.Category)
		}
	}

	applyBaseWith := func(ctx context.Context, cfg domain.BaseConfig, apply func(context.Context, domain.BaseConfig) (adapter.ApplyReport, error)) (adapter.ApplyReport, error) {
		rep, err := apply(ctx, cfg)
		if err == nil {
			level1Snap, extras := ipListMgr.ResolvePolicySnapshots(
				cfg.Policy.EffectiveLevel1V4ListID(),
				cfg.Policy.EffectiveLevel1V6ListID(),
				cfg.Policy.ReferencedIPListIDs(),
			)
			if len(level1Snap.IPv4) > 0 || len(level1Snap.IPv6) > 0 || len(extras) > 0 {
				err = adapter.ApplyAllIPListsNft(ctx, applier, paths.NftablesDir, level1Snap, extras)
			}
		}
		return rep, err
	}
	applyBase := func(ctx context.Context, cfg domain.BaseConfig) (adapter.ApplyReport, error) {
		return applyBaseWith(ctx, cfg, applier.Apply)
	}
	recoverBase := func(cfg domain.BaseConfig) error {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		_, err := applyBaseWith(ctx, cfg, applier.Recover)
		return err
	}

	// Unified boot reconcile (A06): respect manual_emergency.flag; on BOTH trial-reconcile
	// and clean boot, ensure last-good AND active OBJ-08 CN IP set are applied consistently.
	manualEmergPath := filepath.Join(artStore.Dir, "manual_emergency.flag")
	if _, err := os.Stat(manualEmergPath); err == nil {
		log.Printf("boot reconcile preserved manual_emergency.flag (no automatic overwrite)")
	} else {
		reapplyIPList := func() {
			cfg, cfgErr := cfgStore.CurrentConfig()
			if cfgErr == nil {
				level1Snap, extras := ipListMgr.ResolvePolicySnapshots(
					cfg.Policy.EffectiveLevel1V4ListID(),
					cfg.Policy.EffectiveLevel1V6ListID(),
					cfg.Policy.ReferencedIPListIDs(),
				)
				if len(level1Snap.IPv4) > 0 || len(level1Snap.IPv6) > 0 || len(extras) > 0 {
					if err := adapter.ApplyAllIPListsNft(context.Background(), applier, paths.NftablesDir, level1Snap, extras); err != nil {
						log.Printf("WARN boot reapply OBJ-08 iplist failed (apply_system=%v): %v", *applySystem, err)
					}
					return
				}
			}
			if snap, err := ipListMgr.ActiveSnapshot(); err == nil {
				if err := adapter.ApplyIPListNft(context.Background(), applier, paths.NftablesDir, snap); err != nil {
					log.Printf("WARN boot reapply OBJ-08 iplist failed (apply_system=%v): %v", *applySystem, err)
				}
			}
		}
		if restored, env, err := tx.ReconcileWithApply(artStore, recoverBase); err != nil {
			log.Printf("WARN boot reconcile: %v", err)
		} else if restored {
			log.Printf("boot reconciled unconfirmed trial -> restored & applied verified last-good v%d", env.Version)
			if *applySystem {
				reapplyIPList()
			}
			emitSystemNotify("warn", notify.Event{Category: "sys.alert", TaskTitle: "配置安全回退", Status: "warn", Headline: "未确认的试生效配置已自动回退", Stage: "启动自检恢复完成", Detail: fmt.Sprintf("已恢复并应用上一份已验证配置（v%d）", env.Version)})

		} else if *applySystem {
			if env, err := artStore.LoadVerifiedLastGood(); err == nil {
				if _, applyErr := applier.Apply(context.Background(), env.Config); applyErr != nil {
					log.Printf("WARN boot apply last-good v%d: %v", env.Version, applyErr)
				} else {
					log.Printf("boot applied verified last-good v%d to Linux subsystems", env.Version)
				}
			}
			reapplyIPList()
		}
	}

	uid := uint32(os.Getuid())
	allowedGIDs := map[uint32]bool{}
	if *sockGroup != "" {
		gid, err := ipc.ResolveGroupID(*sockGroup)
		if err != nil {
			log.Fatalf("resolve socket group %q: %v", *sockGroup, err)
		}
		allowedGIDs[gid] = true
	}

	// M01/M02: Bounded telemetry ring (1h/24h/7d/30d) & cancellable async capture manager
	metricsRing := ops.NewMetricsRing(4096)
	captureMgr := ops.NewCaptureManager(filepath.Join(*stateDir, "captures"))

	// UI-ALIGN-03A: OBJ-08 per-source outbound fetcher (fail-closed strict_proxy, never falls back to direct)
	ipListFetcher := iplist.DefaultHTTPFetch(func(ctx context.Context) (string, error) {
		for _, c := range compExec.ListWithProbe(ctx) {
			if c.ID == "omnia" {
				if !c.Installed || c.State != components.StateRunning {
					return "", fmt.Errorf("NexProxy 代理组件当前状态为 %s（需已安装且运行中）", c.State)
				}
				return "http://127.0.0.1:7890", nil
			}
		}
		return "", errors.New("未找到 NexProxy 代理组件")
	})

	// Weekly/scheduled OBJ-08 auto-updater (respects device timezone; deduped per window)
	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			reg, err := ipListMgr.GetRegistry()
			if err != nil {
				continue
			}
			nowUTC := time.Now().UTC()
			if iplist.ShouldRunScheduledUpdate(reg.Schedule, nowUTC) {
				writeMu.Lock()
				if trialCoord.IsTrialPending() {
					writeMu.Unlock()
					continue
				}
				ipListMgr.MarkAutoRun(nowUTC)
				bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
				res, uErr := ipListMgr.UpdateAll(bgCtx, ipListFetcher, func(snap iplist.Snapshot) error {
					return adapter.ApplyIPListNft(bgCtx, applier, paths.NftablesDir, snap)
				})
				cancel()
				writeMu.Unlock()
				if uErr != nil {
					log.Printf("WARN scheduled OBJ-08 auto-update failed: %v", uErr)
				} else {
					log.Printf("scheduled OBJ-08 auto-update finished: ok=%d unchanged=%d failed=%d skipped=%d",
						res.Succeeded, res.Unchanged, res.Failed, res.Skipped)
				}
			}
		}
	}()
	recordSample := func() {
		hr := adapter.ReadHostResources()
		var memUsed, rxSum, txSum uint64
		if hr.MemTotalMiB >= hr.MemAvailMiB {
			memUsed = hr.MemTotalMiB - hr.MemAvailMiB
		}
		for _, tc := range hr.Traffic {
			rxSum += tc.RxBytes
			txSum += tc.TxBytes
		}
		metricsRing.Record(ops.MetricSample{
			MemUsed: memUsed,
			RxBytes: rxSum,
			TxBytes: txSum,
		})
	}
	recordSample()
	if *applySystem {
		go func() {
			t := time.NewTicker(15 * time.Second)
			defer t.Stop()
			for range t.C {
				recordSample()
			}
		}()
	}

	wanHealth := adapter.NewWANHealthMonitor(applier.Runner)
	deviceIDBytes, _ := os.ReadFile("/etc/machine-id")
	deviceHash := sha256.Sum256(deviceIDBytes)
	wanNotifyTracker := notify.NewWANStateTracker(fmt.Sprintf("%x", deviceHash[:8]))
	pdController := adapter.NewPDController(applier.Runner, paths.RuntimeNetworkdDir, filepath.Join(*stateDir, "pd-runtime.json"))

	createBaseBackup := func(passphrase string) (map[string]any, error) {
		writeMu.Lock()
		defer writeMu.Unlock()
		if trialCoord.IsTrialPending() {
			return nil, errors.New("conflict: active trial pending")
		}
		if err := tx.RequireNoConfigRecovery(artStore); err != nil {
			return nil, err
		}
		files := map[string][]byte{}
		cfg, err := cfgStore.CurrentConfig()
		if err != nil {
			return nil, fmt.Errorf("backup_create requires valid committed base config: %w", err)
		}
		verified, err := artStore.LoadVerifiedLastGood()
		if err != nil {
			return nil, fmt.Errorf("backup_create requires verified last-good: %w", err)
		}
		b, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return nil, err
		}
		verifiedConfig, err := json.MarshalIndent(verified.Config, "", "  ")
		if err != nil {
			return nil, err
		}
		if verified.Version != cfg.Version || !bytes.Equal(b, verifiedConfig) {
			return nil, errors.New("backup_create: SQLite and verified last-good differ")
		}
		files["base_config.json"] = b
		lg, err := json.MarshalIndent(verified, "", "  ")
		if err != nil {
			return nil, err
		}
		files["last_good.json"] = lg
		host, _ := os.Hostname()
		nicRoles := map[string]string{}
		vlanParents := map[string]string{}
		for _, v := range cfg.VLANs {
			vlanParents[v.InterfaceName()] = v.ParentIface
		}
		usedNICs := map[string]bool{}
		register := func(role, iface string) {
			if iface != "" && !usedNICs[iface] {
				nicRoles[role] = iface
				usedNICs[iface] = true
			}
		}
		for _, w := range cfg.WANs {
			iface := w.Interface
			if parent := vlanParents[iface]; parent != "" {
				iface = parent
			}
			register(w.Name, iface)
		}
		for _, l := range cfg.LANs {
			for idx, m := range l.Members {
				role := l.Name
				if idx > 0 {
					role = fmt.Sprintf("%s:%d", l.Name, idx)
				}
				register(role, m)
			}
		}
		for _, v := range cfg.VLANs {
			register("vlan:"+v.ParentIface, v.ParentIface)
		}
		man := backup.Manifest{
			SchemaVersion:      1,
			Scope:              "base",
			SourceHostname:     host,
			NICRoles:           nicRoles,
			OptionalComponents: []string{"omnia", "paopaodns", "substore", "cloudflared", "ddns", "docker"},
		}
		enc, sha, err := backup.CreateEncryptedArchive(man, files, passphrase)
		if err != nil {
			return nil, err
		}
		name := fmt.Sprintf("nexvia-base-%s.tar.gz.age", time.Now().UTC().Format("20060102T150405.000000000Z"))
		savedPath, err := backupRet.SaveWithRetention(name, enc)
		if err != nil {
			return nil, err
		}
		return map[string]any{"name": name, "path": savedPath, "sha256": sha, "size_bytes": len(enc)}, nil
	}
	autoBackupKey := filepath.Join(*stateDir, "auto-backup.key")

	sysSchedMgr := syssched.NewManager(*stateDir)
	sysSchedMgr.TimezoneSource = func() string {
		if cfg, err := cfgStore.CurrentConfig(); err == nil {
			return cfg.System.Timezone
		}
		return ""
	}
	sysSchedMgr.ConflictCheck = func(task syssched.Task) string {
		if trialCoord.IsTrialPending() {
			return "存在未确认的 120s 配置试生效，为防断联已跳过"
		}
		return ""
	}
	sysSchedMgr.Exec = func(ctx context.Context, task syssched.Task) (string, error) {
		if syssched.IsDisruptiveAction(task.Action) {
			writeMu.Lock()
			defer writeMu.Unlock()
			if trialCoord.IsTrialPending() {
				return "", fmt.Errorf("存在未确认的 120s 配置试生效")
			}
		}
		switch task.Action {
		case syssched.ActionAutoBackup:
			key, err := os.ReadFile(autoBackupKey)
			if err != nil || len(key) < 8 {
				return "", fmt.Errorf("未设置自动备份密钥，拒绝生成明文备份")
			}
			res, err := createBaseBackup(string(key))
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("已生成加密备份 %s", res["name"]), nil
		case syssched.ActionIPListUpdate:
			writeMu.Lock()
			defer writeMu.Unlock()
			if trialCoord.IsTrialPending() {
				return "", fmt.Errorf("存在未确认的 120s 配置试生效")
			}
			result, err := ipListMgr.UpdateAll(ctx, ipListFetcher, func(snap iplist.Snapshot) error { return adapter.ApplyIPListNft(ctx, applier, paths.NftablesDir, snap) })
			if err != nil {
				return "", err
			}
			summary := fmt.Sprintf("IP 地址库更新成功 %d、未变化 %d、失败 %d、跳过 %d", result.Succeeded, result.Unchanged, result.Failed, result.Skipped)
			if result.Failed > 0 {
				return "", errors.New(summary)
			}
			return summary, nil
		case syssched.ActionWANRedial:
			cur, err := cfgStore.CurrentConfig()
			if err != nil {
				return "", err
			}
			for _, wan := range cur.WANs {
				if wan.Name != task.Target {
					continue
				}
				if !*applySystem {
					return "", fmt.Errorf("当前未启用真实系统写入")
				}
				switch wan.Mode {
				case domain.WANModePPPoE:
					_, err = applier.Runner.Run(ctx, "systemctl", "restart", "nexvia-pppoe@"+wan.Name+".service")
				case domain.WANModeDHCP:
					_, err = applier.Runner.Run(ctx, "networkctl", "renew", adapter.WANSessionInterface(wan))
				default:
					return "", fmt.Errorf("静态 WAN 不支持重拨")
				}
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("已提交 WAN %s 重连请求", wan.Name), nil
			}
			return "", fmt.Errorf("未知 WAN %q", task.Target)
		case syssched.ActionServiceRestart:
			svc := ""
			switch task.Target {
			case "dnsmasq", "nexvia-dnsmasq.service":
				svc = "nexvia-dnsmasq.service"
			case "systemd-networkd":
				svc = "systemd-networkd.service"
			default:
				return "", fmt.Errorf("不支持的基础服务")
			}
			if !*applySystem {
				return "", fmt.Errorf("当前未启用真实系统写入")
			}
			if _, err := applier.Runner.Run(ctx, "systemctl", "restart", svc); err != nil {
				return "", err
			}
			if out, err := applier.Runner.Run(ctx, "systemctl", "is-active", svc); err != nil || strings.TrimSpace(string(out)) != "active" {
				return "", fmt.Errorf("服务重启后未处于 active")
			}
			return fmt.Sprintf("已重启并回读基础服务 %s", svc), nil
		case syssched.ActionSystemReboot:
			if !*applySystem {
				return "", fmt.Errorf("当前未启用真实系统写入")
			}
			if _, err := applier.Runner.Run(ctx, "systemctl", "--no-block", "reboot"); err != nil {
				return "", err
			}
			return "系统已接受重启请求，实际完成状态需重启后核对", nil
		case syssched.ActionSystemShutdown:
			if !*applySystem {
				return "", fmt.Errorf("当前未启用真实系统写入")
			}
			if _, err := applier.Runner.Run(ctx, "systemctl", "--no-block", "poweroff"); err != nil {
				return "", err
			}
			return "系统已接受关机请求，实际完成状态需重启后核对", nil
		default:
			return "", fmt.Errorf("不支持的任务动作 %q", task.Action)
		}
	}
	sysSchedMgr.OnRunComplete = func(task syssched.Task, rec syssched.RunRecord) {
		if rec.Status == "fail" || rec.Status == "skipped" || (task.Disruptive && (rec.Status == "ok" || rec.Status == "submitted")) {
			sev := "info"
			evStatus := "ok"
			if rec.Status == "skipped" {
				sev = "warn"
				evStatus = "warn"
			}
			if rec.Status == "fail" {
				sev = "critical"
				evStatus = "fail"
			}
			emitSystemNotify(sev, notify.Event{
				Category:  "sys.alert",
				TaskTitle: "计划任务：" + task.Name,
				Status:    evStatus,
				Headline:  fmt.Sprintf("计划任务「%s」执行%s", task.Name, map[string]string{"ok": "完成", "fail": "失败", "skipped": "跳过", "submitted": "已提交"}[rec.Status]),
				Stage:     "计划任务调度",
				Detail:    rec.Message,
			})
		}
	}
	go sysSchedMgr.StartLoop(context.Background())
	if *applySystem {
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for range ticker.C {
				var cur domain.BaseConfig
				if err := trialCoord.WithRuntimeConfig(cfgStore, nil, func(cfg domain.BaseConfig) error {
					cur = cfg
					return nil
				}); err != nil {
					continue
				}
				probeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				status := wanHealth.ProbeDue(probeCtx, cur.WANs)
				cancel()
				obs := make([]notify.WANObservation, 0, len(status))
				for _, s := range status {
					obs = append(obs, notify.WANObservation{
						WANName:   s.WANName,
						Interface: s.Interface,
						Family:    s.Family,
						State:     s.State,
						Detail:    s.LastError,
					})
				}
				for _, ev := range wanNotifyTracker.Observe(time.Now(), obs) {
					sev := "info"
					if ev.Status == "fail" {
						sev = "critical"
					}
					emitSystemNotify(sev, ev)
				}
				if !writeMu.TryLock() {
					continue
				}
				_ = trialCoord.WithRuntimeConfig(cfgStore, &cur, func(cfg domain.BaseConfig) error {
					ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
					defer cancel()
					v4Err := adapter.ApplyWANHealthRules(ctx, applier.Runner, cfg, status)
					pdErr := pdController.Reconcile(ctx, cfg, status)
					lineErr := adapter.ApplyLineHealthRules(ctx, applier.Runner, cfg, status, pdController.Snapshot().ActiveWAN)
					addressErr := adapter.ApplyPortForwardAddresses(ctx, applier.Runner, cfg)
					aclTimeErr := adapter.ReconcileACLExpiry(ctx, applier.Runner, cfg.Security.ACLRules)
					wanHealth.SetPolicyError(errors.Join(v4Err, pdErr, lineErr, addressErr, aclTimeErr))
					return nil
				})
				writeMu.Unlock()
			}
		}()
	}

	srv := &ipc.Server{
		SocketPath:  *sockPath,
		SocketGroup: *sockGroup,
		AllowedUIDs: map[uint32]bool{uid: true},
		AllowedGIDs: allowedGIDs,
		Handlers: map[string]ipc.Handler{
			"health": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{
					"service":          "nexvia-ctl",
					"version":          version,
					"contract_version": contract.ContractVersion,
					"peer_uid":         peer.UID,
					"peer_gid":         peer.GID,
					"apply_system":     *applySystem,
				}, nil
			},
			"get_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				cfg, err := cfgStore.CurrentConfig()
				if errors.Is(err, store.ErrNotFound) {
					return map[string]any{
						"configured":              false,
						"boundaries":              artStore.BoundaryState(),
						"config_recovery_pending": tx.ConfigRecoveryPending(artStore),
					}, nil
				}
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"configured":              true,
					"config":                  cfg,
					"boundaries":              artStore.BoundaryState(),
					"config_recovery_pending": tx.ConfigRecoveryPending(artStore),
				}, nil
			},
			"get_runtime_state": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				rt := adapter.ReadRuntimeState(ctx, applier.Runner)
				return map[string]any{
					"runtime":          rt,
					"wan_health":       wanHealth.Snapshot(),
					"pd_runtime":       pdController.Snapshot(),
					"wan_policy_error": wanHealth.PolicyError(),
					"boundaries":       artStore.BoundaryState(),
				}, nil
			},
			"locate_interface": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Interface string `json:"interface"`
					Seconds   int    `json:"seconds"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				supported, detail, err := adapter.LocateInterface(ctx, applier.Runner, p.Interface, p.Seconds)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"interface": p.Interface,
					"supported": supported,
					"detail":    detail,
				}, nil
			},
			"read_dhcp_leases": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var result map[string]any
				err := trialCoord.WithRuntimeConfig(cfgStore, nil, func(cfg domain.BaseConfig) error {
					state, _ := applier.Runner.Run(ctx, "systemctl", "show", "-p", "ActiveState", "-p", "SubState", "-p", "Result", "nexvia-dnsmasq.service")
					result = readDHCPStatus(cfg, string(state))
					return nil
				})
				return result, err
			},
			"restart_dhcp_service": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				writeMu.Lock()
				defer writeMu.Unlock()
				if !*applySystem {
					return nil, errors.New("live system apply disabled")
				}
				if trialCoord.IsTrialPending() {
					return nil, errors.New("conflict: active trial pending")
				}
				if err := tx.RequireNoConfigRecovery(artStore); err != nil {
					return nil, err
				}
				if _, err := cfgStore.CurrentConfig(); err != nil {
					return nil, err
				}
				restartCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
				defer cancel()
				if out, err := applier.Runner.Run(restartCtx, "dnsmasq", "--test", "--conf-file=/etc/dnsmasq.d/nexvia.conf"); err != nil {
					return nil, fmt.Errorf("DHCP configuration precheck failed: %w: %s", err, out)
				}
				if out, err := applier.Runner.Run(restartCtx, "systemctl", "restart", "nexvia-dnsmasq.service"); err != nil {
					return nil, fmt.Errorf("DHCP restart failed: %w: %s", err, out)
				}
				if out, err := applier.Runner.Run(restartCtx, "systemctl", "is-active", "nexvia-dnsmasq.service"); err != nil || strings.TrimSpace(string(out)) != "active" {
					return nil, fmt.Errorf("DHCP service unhealthy after restart: %s", out)
				}
				return map[string]any{"service": "nexvia-dnsmasq.service", "active": true}, nil
			},
			"read_routes": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadRoutes(ctx, applier.Runner), nil
			},
			"lookup_route": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p adapter.RouteLookupRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, fmt.Errorf("invalid lookup_route payload: %w", err)
				}
				return adapter.LookupRoute(ctx, applier.Runner, p)
			},
			"read_neighbors": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadNeighbors(ctx, applier.Runner), nil
			},
			"get_host_resources": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadHostResources(), nil
			},
			"get_hardware_info": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return adapter.ReadHardwareInfo(), nil
			},
			"iplist_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return ipListMgr.Status()
			},
			"iplist_import": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Raw      string `json:"raw"`
					Source   string `json:"source"`
					Outbound string `json:"outbound"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				// V02: Serialize validation -> kernel nft activation -> catalog switch; failure preserves old active version!
				meta, err := ipListMgr.ImportWithActivate(p.Raw, p.Source, p.Outbound, func(snap iplist.Snapshot) error {
					return adapter.ApplyIPListNft(ctx, applier, paths.NftablesDir, snap)
				})
				if err != nil {
					return nil, err
				}
				return map[string]any{"meta": meta, "nft_applied": *applySystem}, nil
			},
			"iplist_rollback": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					VersionID string `json:"version_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				meta, err := ipListMgr.RollbackWithActivate(p.VersionID, func(snap iplist.Snapshot) error {
					return adapter.ApplyIPListNft(ctx, applier, paths.NftablesDir, snap)
				})
				if err != nil {
					return nil, err
				}
				return map[string]any{"meta": meta, "nft_applied": *applySystem}, nil
			},
			"iplist_libraries_get": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return ipListMgr.GetRegistry()
			},
			"iplist_library_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p iplist.LibraryConfig
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return ipListMgr.UpsertLibrary(p)
			},
			"iplist_library_delete": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if cfg, cfgErr := cfgStore.CurrentConfig(); cfgErr == nil {
					if refs := cfg.Policy.IPListReferences(p.ID); len(refs) > 0 {
						return nil, fmt.Errorf("object_in_use_conflict: IP library %q is referenced by %s", p.ID, strings.Join(refs, ", "))
					}
				}
				if err := ipListMgr.DeleteCustomLibrary(p.ID); err != nil {
					return nil, err
				}
				return map[string]any{"deleted": true, "id": p.ID}, nil
			},
			"iplist_library_reset": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return ipListMgr.ResetLibraryDefault(p.ID)
			},
			"iplist_library_test": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Source iplist.SourceEntry `json:"source"`
					Family string             `json:"family"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.Family == "" {
					p.Family = "dual"
				}
				return ipListMgr.TestSource(ctx, p.Source, p.Family, ipListFetcher), nil
			},
			"iplist_library_update": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if len(req.Payload) > 0 {
					_ = json.Unmarshal(req.Payload, &p)
				}
				activateFn := func(snap iplist.Snapshot) error {
					return adapter.ApplyIPListNft(ctx, applier, paths.NftablesDir, snap)
				}
				if strings.TrimSpace(p.ID) == "" {
					return ipListMgr.UpdateAll(ctx, ipListFetcher, activateFn)
				}
				return ipListMgr.UpdateLibrary(ctx, p.ID, ipListFetcher, activateFn)
			},
			"iplist_library_import": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID     string `json:"id"`
					Raw    string `json:"raw"`
					Source string `json:"source"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return ipListMgr.ImportLibraryRaw(p.ID, p.Raw, p.Source, func(snap iplist.Snapshot) error {
					return adapter.ApplyIPListNft(ctx, applier, paths.NftablesDir, snap)
				})
			},
			"iplist_library_rollback": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID        string `json:"id"`
					VersionID string `json:"version_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				meta, err := ipListMgr.RollbackLibrary(p.ID, p.VersionID, func(snap iplist.Snapshot) error {
					return adapter.ApplyIPListNft(ctx, applier, paths.NftablesDir, snap)
				})
				if err != nil {
					return nil, err
				}
				return map[string]any{"meta": meta, "nft_applied": *applySystem}, nil
			},
			"iplist_schedule_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p iplist.UpdateSchedule
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.Enabled {
					tasks, _ := sysSchedMgr.List()
					for _, task := range tasks {
						if task.Action == syssched.ActionIPListUpdate && task.Enabled {
							return nil, fmt.Errorf("系统计划任务已管理地址库自动更新")
						}
					}
				}
				return ipListMgr.UpdateSchedule(p)
			},
			"maintenance_rollback": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				writeMu.Lock()
				defer writeMu.Unlock()
				restored, env, err := tx.ReconcileWithApply(artStore, recoverBase)
				if err != nil {
					return nil, err
				}
				if restored {
					emitSystemNotify("warn", notify.Event{
						Category:  "sys.alert",
						TaskTitle: "系统配置回退",
						Status:    "warn",
						Headline:  "已执行手动配置回退",
						Stage:     "恢复至上一份可用配置",
						Detail:    fmt.Sprintf("目标版本：v%d", env.Version),
						Verify:    "通过",
					})
					return map[string]any{"restored_version": env.Version, "sha256": env.SHA256}, nil
				}
				env, err = artStore.LoadVerifiedLastGood()
				if err != nil {
					return nil, err
				}
				rep, err := applyBase(ctx, env.Config)
				if err != nil {
					return nil, err
				}
				if _, err := artStore.SaveApplied(env.Config); err != nil {
					return nil, err
				}
				return map[string]any{"restored_version": env.Version, "sha256": env.SHA256, "apply_report": rep}, nil
			},
			"maintenance_emergency": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Enter bool `json:"enter"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				flagPath := filepath.Join(artStore.Dir, "manual_emergency.flag")
				if p.Enter {
					payload := fmt.Sprintf("manual_emergency=true\nentered_at=%s\n", time.Now().UTC().Format(time.RFC3339))
					if err := store.AtomicWriteFile(flagPath, []byte(payload), 0o600); err != nil {
						return nil, err
					}
					emitSystemNotify("critical", notify.Event{
						Category:  "sys.alert",
						TaskTitle: "应急维护模式",
						Status:    "warn",
						Headline:  "路由器已进入手动应急模式",
						Stage:     "维护接管中",
						Detail:    "已写入 manual_emergency.flag，自动配置覆盖已暂停。",
					})
				} else {
					_ = os.Remove(flagPath)
					emitSystemNotify("info", notify.Event{
						Category:  "sys.alert",
						TaskTitle: "应急维护模式",
						Status:    "ok",
						Headline:  "路由器已退出应急模式",
						Stage:     "恢复正常运行",
						Detail:    "manual_emergency.flag 已清除。",
					})
				}
				return map[string]any{"manual_emergency": p.Enter}, nil
			},
			"maint_ssh_get": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				paths := ops.DefaultMaintSSHPaths()
				if *renderDir != "" {
					paths = ops.MaintSSHPaths{
						StateFile:     filepath.Join(*renderDir, "maint_ssh.json"),
						SSHDropInFile: filepath.Join(*renderDir, "ssh", "90-nexvia-maint.conf"),
						SudoersFile:   filepath.Join(*renderDir, "sudoers.d", "90-nexvia-maint"),
						HomeBaseDir:   filepath.Join(*renderDir, "home"),
					}
				}
				cfg := ops.LoadMaintSSHConfig(paths)
				if *applySystem {
					cfg.ServiceStatus = ops.ProbeMaintSSHServiceStatus(ctx)
				}
				return cfg, nil
			},
			"maint_ssh_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				writeMu.Lock()
				defer writeMu.Unlock()
				var cfg ops.MaintSSHConfig
				if err := json.Unmarshal(req.Payload, &cfg); err != nil {
					return nil, err
				}
				paths := ops.DefaultMaintSSHPaths()
				if *renderDir != "" {
					paths = ops.MaintSSHPaths{
						StateFile:     filepath.Join(*renderDir, "maint_ssh.json"),
						SSHDropInFile: filepath.Join(*renderDir, "ssh", "90-nexvia-maint.conf"),
						SudoersFile:   filepath.Join(*renderDir, "sudoers.d", "90-nexvia-maint"),
						HomeBaseDir:   filepath.Join(*renderDir, "home"),
					}
				}
				return ops.ApplyMaintSSH(ctx, paths, cfg, *applySystem)
			},
			"read_conntrack": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				lines, note := ops.ReadConntrack(ctx, 100)
				return map[string]any{"entries": lines, "count": len(lines), "note": note}, nil
			},
			"diag_ping": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Target string `json:"target"`
					Iface  string `json:"iface"`
					Count  int    `json:"count"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				out, err := ops.RunPing(ctx, p.Target, p.Iface, p.Count)
				return map[string]any{"output": out, "ok": err == nil, "error": errString(err)}, nil
			},
			"diag_traceroute": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Target string `json:"target"`
					Iface  string `json:"iface"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				out, err := ops.RunTraceroute(ctx, p.Target, p.Iface)
				return map[string]any{"output": out, "ok": err == nil, "error": errString(err)}, nil
			},
			"diag_dns": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Domain string `json:"domain"`
					Server string `json:"server"`
					Type   string `json:"type"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return ops.RunDNSLookup(ctx, p.Domain, p.Server, p.Type), nil
			},
			"diag_capture": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Iface   string `json:"iface"`
					Seconds int    `json:"seconds"`
					Packets int    `json:"packets"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				var out string
				var capErr error
				done := make(chan struct{})
				if err := diagPool.TryRun(func() {
					defer close(done)
					out, capErr = ops.RunBoundedCapture(ctx, p.Iface, p.Seconds, p.Packets)
				}); err != nil {
					return nil, err
				}
				<-done
				return map[string]any{"output": out, "ok": capErr == nil, "error": errString(capErr)}, nil
			},
			"diag_health": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"checks": ops.RunRouterHealthCheck(ctx, artStore)}, nil
			},
			"diag_line_check": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				cfg, _ := cfgStore.CurrentConfig()
				dnsServer := ""
				if len(cfg.DNS.ListenAddrs) > 0 {
					dnsServer = cfg.DNS.ListenAddrs[0]
				}
				return ops.RunLayeredLineDiagnostics(ctx, dnsServer), nil
			},
			"diag_bundle_export": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				cfg, _ := cfgStore.CurrentConfig()
				dnsServer := ""
				if len(cfg.DNS.ListenAddrs) > 0 {
					dnsServer = cfg.DNS.ListenAddrs[0]
				}
				return ops.GenerateRedactedDiagBundle(ctx, productUpgrader.CurrentVersion, nil, dnsServer)
			},
			"diag_wol": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					MAC       string `json:"mac"`
					Broadcast string `json:"broadcast"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if err := ops.SendWOL(p.MAC, p.Broadcast); err != nil {
					return nil, err
				}
				return map[string]any{"sent": true, "mac": p.MAC}, nil
			},
			"diag_iplookup": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					IP string `json:"ip"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				var snapPtr *iplist.Snapshot
				if snap, err := ipListMgr.ActiveSnapshot(); err == nil {
					snapPtr = &snap
				}
				return ops.LookupIPInLibrary(p.IP, snapPtr)
			},
			"read_logs": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Scope string `json:"scope"`
					Limit int    `json:"limit"`
				}
				_ = json.Unmarshal(req.Payload, &p)
				lines, note := ops.ReadJournalLogs(ctx, p.Scope, p.Limit)
				return map[string]any{"scope": p.Scope, "lines": lines, "note": note, "budget_mib": ops.MaxLogBudgetMiB}, nil
			},
			"ops_state_get": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				st := opsStore.Load()
				st.NotifyChannel = st.NotifyChannel.MaskSecrets()
				return st, nil
			},
			"ops_alert_ack": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				st, err := opsStore.Update(func(st *ops.PersistedOpsState) {
					for i := range st.Alerts {
						if st.Alerts[i].ID == p.ID {
							st.Alerts[i].Acknowledged = true
						}
					}
				})
				if err != nil {
					return nil, err
				}
				st.NotifyChannel = st.NotifyChannel.MaskSecrets()
				return st, nil
			},
			"ops_notify_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var nc ops.NotifyChannelConfig
				if err := json.Unmarshal(req.Payload, &nc); err != nil {
					return nil, err
				}
				if nc.OutboundMode != "direct_wan" && nc.OutboundMode != "strict_proxy" {
					return nil, fmt.Errorf("invalid notification outbound mode")
				}
				st, err := opsStore.Update(func(st *ops.PersistedOpsState) { st.NotifyChannel = notify.Normalize(nc, st.NotifyChannel) })
				if err != nil {
					return nil, err
				}
				return st.NotifyChannel.MaskSecrets(), nil
			},
			"ops_notify_dispatch": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var ev notify.Event
				if err := json.Unmarshal(req.Payload, &ev); err != nil {
					return nil, err
				}
				severity := "info"
				if ev.Status == "fail" {
					severity = "critical"
				} else if ev.Status == "warn" {
					severity = "warn"
				}
				st, err := addNotifyAlert(severity, ev)
				if err != nil {
					return nil, err
				}
				res := sendNotification(ctx, st.NotifyChannel, ev)
				if _, err := saveNotifyResult(res); err != nil {
					return nil, err
				}
				return res, nil
			},
			"sys_sched_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				if cfg, err := cfgStore.CurrentConfig(); err == nil && cfg.System.Timezone != "" {
					sysSchedMgr.SetTimezone(cfg.System.Timezone)
				}
				tasks, hist := sysSchedMgr.List()
				return map[string]any{"tasks": tasks, "history": hist, "schedules": tasks}, nil
			},
			"sys_sched_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					syssched.Task
					Authorized       bool   `json:"authorized_disruptive"`
					BackupPassphrase string `json:"backup_passphrase,omitempty"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.Action == syssched.ActionAutoBackup && p.Enabled {
					if p.BackupPassphrase != "" {
						if !p.Authorized || len(p.BackupPassphrase) < 8 {
							return nil, fmt.Errorf("自动备份密钥设置需要超管重新认证且至少 8 个字符")
						}
						if err := store.AtomicWriteFile(autoBackupKey, []byte(p.BackupPassphrase), 0600); err != nil {
							return nil, err
						}
					} else if key, err := os.ReadFile(autoBackupKey); err != nil || len(key) < 8 {
						return nil, fmt.Errorf("请先设置自动备份密钥")
					}
				}
				if p.Action == syssched.ActionIPListUpdate && p.Enabled {
					if reg, err := ipListMgr.GetRegistry(); err != nil || reg.Schedule.Enabled {
						return nil, fmt.Errorf("请先停用原地址库自动更新计划，避免重复执行")
					}
				}
				saved, err := sysSchedMgr.Save(p.Task, p.Authorized)
				if err != nil {
					return nil, err
				}
				tasks, hist := sysSchedMgr.List()
				return map[string]any{"task": saved, "tasks": tasks, "history": hist}, nil
			},
			"sys_sched_delete": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if err := sysSchedMgr.Delete(p.ID); err != nil {
					return nil, err
				}
				tasks, hist := sysSchedMgr.List()
				return map[string]any{"tasks": tasks, "history": hist}, nil
			},
			"sys_sched_run": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID         string `json:"id"`
					Authorized bool   `json:"authorized_disruptive"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				rec, err := sysSchedMgr.RunTask(ctx, p.ID, "manual", "", p.Authorized)
				tasks, hist := sysSchedMgr.List()
				if err != nil {
					return map[string]any{"record": rec, "tasks": tasks, "history": hist, "error": err.Error()}, err
				}
				return map[string]any{"record": rec, "tasks": tasks, "history": hist}, nil
			},
			"ops_schedules_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Schedules []ops.ScheduledTask `json:"schedules"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				_, err := opsStore.Update(func(st *ops.PersistedOpsState) { st.Schedules = p.Schedules })
				if err != nil {
					return nil, err
				}
				return map[string]any{"schedules": p.Schedules}, nil
			},
			"sys_apt_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return ops.ReadAPTAndKernelStatus(ctx), nil
			},
			"sys_apt_sources_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Sources      []ops.APTSourceEntry `json:"sources"`
					VerifyUpdate bool                 `json:"verify_update"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				out, err := ops.SaveManagedAPTSources(ctx, ops.DefaultManagedAPTSourcesPath, p.Sources, p.VerifyUpdate)
				if err != nil {
					return nil, err
				}
				st := ops.ReadAPTAndKernelStatus(ctx)
				st["ok"] = true
				st["update_output"] = out
				return st, nil
			},
			"sys_docker_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				st := ops.ReadDockerHostStatus(ctx)
				if *applySystem {
					syncDockerAppStatus(ctx, appPlatform, &st)
				}
				return st, nil
			},
			"sys_docker_install_apt": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				res, err := ops.InstallDockerFromAPT(ctx)
				if *applySystem {
					live := ops.ReadDockerHostStatus(ctx)
					syncDockerAppStatus(ctx, appPlatform, &live)
				}
				return res, err
			},
			"sys_upgrade_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				res := adapter.ReadHostResources()
				st := productUpgrader.LoadSettings()
				return map[string]any{
					"ctl_version":      productUpgrader.CurrentVersion,
					"contract_version": contract.ContractVersion,
					"upgrade_state":    upgMgr.DetectInterrupted(),
					"root_free_mib":    res.RootFreeMiB,
					"min_margin_mib":   st.SafetyMarginMiB,
					"auto_reboot":      false,
				}, nil
			},
			"sys_upgrade_settings_get": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return productUpgrader.LoadSettings(), nil
			},
			"sys_upgrade_settings_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var st upgrade.UpgradeSettings
				if err := json.Unmarshal(req.Payload, &st); err != nil {
					return nil, err
				}
				return productUpgrader.SaveSettings(st)
			},
			"sys_upgrade_tasks": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"tasks": productUpgrader.ListTasks()}, nil
			},
			"sys_upgrade_check": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return productUpgrader.CheckUpdate(ctx)
			},
			"sys_upgrade_online": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p upgrade.OnlineUpgradeRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.AvailDiskBytes == 0 {
					p.AvailDiskBytes = int64(adapter.ReadHostResources().RootFreeMiB) * 1024 * 1024
				}
				return productUpgrader.ApplyOnline(ctx, p)
			},
			"sys_upgrade_offline": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p upgrade.OfflineUpgradeRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.AvailDiskBytes == 0 {
					p.AvailDiskBytes = int64(adapter.ReadHostResources().RootFreeMiB) * 1024 * 1024
				}
				return productUpgrader.ApplyOffline(ctx, p)
			},
			"sys_upgrade_rollback": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return productUpgrader.Rollback(ctx)
			},
			"sys_upgrade_reconcile": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				if err := productUpgrader.Reconcile(); err != nil {
					return nil, err
				}
				return map[string]any{"reconciled": true, "upgrade_state": upgMgr.DetectInterrupted()}, nil
			},
			"backup_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				entries, _ := os.ReadDir(backupRet.Dir)
				type item struct {
					Name      string `json:"name"`
					SizeBytes int64  `json:"size_bytes"`
					ModUTC    string `json:"mod_utc"`
				}
				out := []item{}
				for _, e := range entries {
					if !e.IsDir() && strings.HasSuffix(e.Name(), ".age") {
						if fi, err := e.Info(); err == nil {
							out = append(out, item{Name: e.Name(), SizeBytes: fi.Size(), ModUTC: fi.ModTime().UTC().Format(time.RFC3339)})
						}
					}
				}
				return map[string]any{"backups": out, "max_retention": backup.MaxRetentionCopies}, nil
			},
			"backup_create": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Passphrase string `json:"passphrase"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return createBaseBackup(p.Passphrase)
			},

			"backup_download": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Name string `json:"name"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				writeMu.Lock()
				defer writeMu.Unlock()
				data, err := backupRet.ReadEncrypted(p.Name)
				if err != nil {
					return nil, err
				}
				return map[string]any{"archive": data}, nil
			},
			"backup_upload": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Archive    []byte `json:"archive"`
					Passphrase string `json:"passphrase"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if len(p.Archive) == 0 || len(p.Archive) > backup.MaxEncryptedBytes {
					return nil, errors.New("invalid archive size")
				}
				tgz, err := backup.DecryptArchive(p.Archive, p.Passphrase)
				if err != nil {
					return nil, err
				}
				stage, err := os.MkdirTemp("", "nexvia-bkp-upload-*")
				if err != nil {
					return nil, err
				}
				defer os.RemoveAll(stage)
				man, _, err := backup.SafeExtractTarGz(tgz, stage)
				if err != nil {
					return nil, err
				}
				if _, err := backup.LoadBaseConfig(man, stage); err != nil {
					return nil, err
				}
				writeMu.Lock()
				defer writeMu.Unlock()
				name := fmt.Sprintf("nexvia-base-%s-import.tar.gz.age", time.Now().UTC().Format("20060102T150405.000000000Z"))
				if _, err := backupRet.SaveWithRetention(name, p.Archive); err != nil {
					return nil, err
				}
				return map[string]any{"name": name, "manifest": man, "verified": true}, nil
			},
			"backup_verify": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Name       string `json:"name"`
					Passphrase string `json:"passphrase"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.Name == "" || strings.ContainsAny(p.Name, "/\\") || strings.Contains(p.Name, "..") {
					return nil, errors.New("invalid backup name")
				}
				enc, err := backupRet.ReadEncrypted(p.Name)
				if err != nil {
					return nil, err
				}
				tgz, err := backup.DecryptArchive(enc, p.Passphrase)
				if err != nil {
					return nil, err
				}
				stage, err := os.MkdirTemp("", "nexvia-bkp-verify-*")
				if err != nil {
					return nil, err
				}
				defer os.RemoveAll(stage)
				man, extracted, err := backup.SafeExtractTarGz(tgz, stage)
				if err != nil {
					return nil, err
				}
				if _, err := backup.LoadBaseConfig(man, stage); err != nil {
					return nil, err
				}
				return map[string]any{"verified": true, "manifest": man, "file_count": len(extracted)}, nil
			},
			"backup_restore": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				writeMu.Lock()
				defer writeMu.Unlock()
				if trialCoord.IsTrialPending() {
					return nil, errors.New("conflict: active trial pending confirmation; confirm or rollback trial before restoring backup")
				}
				var p struct {
					Name          string            `json:"name"`
					Passphrase    string            `json:"passphrase"`
					NICMap        map[string]string `json:"nic_map,omitempty"`
					LocalRecovery bool              `json:"local_recovery,omitempty"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.LocalRecovery && peer.UID != 0 {
					return nil, errors.New("local recovery requires root peer")
				}
				if p.Name == "" || strings.ContainsAny(p.Name, "/\\") || strings.Contains(p.Name, "..") {
					return nil, errors.New("invalid backup name")
				}
				enc, err := backupRet.ReadEncrypted(p.Name)
				if err != nil {
					return nil, err
				}
				tgz, err := backup.DecryptArchive(enc, p.Passphrase)
				if err != nil {
					return nil, err
				}
				stage, err := os.MkdirTemp("", "nexvia-bkp-restore-*")
				if err != nil {
					return nil, err
				}
				defer os.RemoveAll(stage)
				man, _, err := backup.SafeExtractTarGz(tgz, stage)
				if err != nil {
					return nil, err
				}
				rebound := man.NICRoles
				if len(p.NICMap) > 0 {
					rt := adapter.ReadRuntimeState(ctx, applier.Runner)
					hostNICs := make([]string, 0, len(rt.Interfaces))
					for _, iface := range rt.Interfaces {
						hostNICs = append(hostNICs, iface.Name)
					}
					rebound, err = backup.RebindHeterogeneousNICs(man.NICRoles, hostNICs, p.NICMap)
					if err != nil {
						return nil, err
					}
				}
				restoredCfg, err := backup.LoadBaseConfig(man, stage)
				if err != nil {
					return nil, err
				}
				if len(p.NICMap) > 0 {
					mapping := map[string]string{}
					for key, value := range p.NICMap {
						mapping[key] = value
					}
					for role, source := range man.NICRoles {
						if target := rebound[role]; target != "" {
							mapping[source] = target
						}
					}
					for _, v := range restoredCfg.VLANs {
						if parent := mapping[v.ParentIface]; parent != "" {
							moved := v
							moved.ParentIface = parent
							mapping[v.InterfaceName()] = moved.InterfaceName()
						}
					}
					for i := range restoredCfg.WANs {
						if mapped, ok := mapping[restoredCfg.WANs[i].Interface]; ok && mapped != "" {
							restoredCfg.WANs[i].Interface = mapped
						}
					}
					for i := range restoredCfg.LANs {
						for j := range restoredCfg.LANs[i].Members {
							if mapped, ok := mapping[restoredCfg.LANs[i].Members[j]]; ok && mapped != "" {
								restoredCfg.LANs[i].Members[j] = mapped
							}
						}
					}
					for i := range restoredCfg.VLANs {
						if mapped := mapping[restoredCfg.VLANs[i].ParentIface]; mapped != "" {
							restoredCfg.VLANs[i].ParentIface = mapped
						}
					}
					for i := range restoredCfg.StaticRoutes {
						if mapped := mapping[restoredCfg.StaticRoutes[i].Interface]; mapped != "" {
							restoredCfg.StaticRoutes[i].Interface = mapped
						}
					}
					for i := range restoredCfg.Security.StaticNeighbors {
						if mapped := mapping[restoredCfg.Security.StaticNeighbors[i].Interface]; mapped != "" {
							restoredCfg.Security.StaticNeighbors[i].Interface = mapped
						}
					}

				}
				if err := restoredCfg.Validate(); err != nil {
					return nil, err
				}
				prevCfg, prevErr := cfgStore.CurrentConfig()
				if prevErr != nil && !errors.Is(prevErr, store.ErrNotFound) {
					return nil, prevErr
				}
				if prevErr == nil && !p.LocalRecovery {
					if high, reason := domain.TouchesManagementScope(prevCfg, restoredCfg); high {
						return nil, fmt.Errorf("high_risk_requires_trial: backup changes management scope (%s); use trusted local recovery", reason)
					}
				}
				if restoredCfg.Policy.EnableLevel1CNv4 || restoredCfg.Policy.EnableLevel1CNv6 {
					snap, err := ipListMgr.ActiveSnapshot()
					if err != nil || (restoredCfg.Policy.EnableLevel1CNv4 && len(snap.IPv4) == 0) || (restoredCfg.Policy.EnableLevel1CNv6 && len(snap.IPv6) == 0) {
						return nil, errors.New("level1_iplist_required: backup requires a valid active OBJ-08 library")
					}
				}
				var applyRep adapter.ApplyReport
				env, err := trialCoord.CommitConfig(cfgStore, prevCfg.Version, req.OpID, restoredCfg, func(cfg domain.BaseConfig) error {
					var err error
					applyRep, err = applyBase(ctx, cfg)
					return err
				}, recoverBase)
				if err != nil {
					return nil, err
				}
				return map[string]any{"restored": true, "version": env.Version, "rebound_nics": rebound, "apply_report": applyRep}, nil
			},
			"metrics_history": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Window string `json:"window"`
				}
				_ = json.Unmarshal(req.Payload, &p)
				return metricsRing.QueryWindow(p.Window), nil
			},
			"diag_capture_start": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Iface   string `json:"iface"`
					Seconds int    `json:"seconds"`
					Packets int    `json:"packets"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return captureMgr.Start(p.Iface, p.Seconds, p.Packets)
			},
			"diag_capture_cancel": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID    string `json:"id"`
					JobID string `json:"job_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				id := p.ID
				if id == "" {
					id = p.JobID
				}
				if err := captureMgr.Cancel(id); err != nil {
					return nil, err
				}
				return map[string]any{"cancelled": true, "id": id}, nil
			},
			"diag_capture_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				t, ok := captureMgr.Get(p.ID)
				if !ok {
					return nil, fmt.Errorf("capture task %q not found", p.ID)
				}
				return t, nil
			},
			"ops_notify_test": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				st := opsStore.Load()
				cfg := st.NotifyChannel
				if len(req.Payload) > 0 {
					var incoming notify.Config
					if err := json.Unmarshal(req.Payload, &incoming); err == nil {
						// Allow testing unsaved form edits while keeping masked saved tokens
						if incoming.NexBotEnabled || incoming.TelegramEnabled || incoming.WebhookEnabled || incoming.DeviceName != "" {
							cfg = notify.Normalize(incoming, st.NotifyChannel)
						}
					}
				}
				outLabel := "直连"
				if cfg.OutboundMode == "strict_proxy" {
					outLabel = "代理"
				}
				ev := notify.Event{
					Category:  "test",
					TaskTitle: "统一通知测试",
					Status:    "ok",
					Headline:  "通知链路测试成功",
					Stage:     "测试消息投递完成",
					Detail:    fmt.Sprintf("已通过 %s 出站完成投递（用途标识：%s）。", outLabel, cfg.NexBotRouteKey),
					Verify:    "通过",
					Force:     true,
				}
				res := sendNotification(ctx, cfg, ev)
				st, err := saveNotifyResult(res)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"delivered":      res.Sent,
					"accepted":       res.Accepted,
					"result":         res,
					"notify_channel": st.NotifyChannel.MaskSecrets(),
				}, nil
			},
			"sys_apt_upgrade": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					DryRun bool `json:"dry_run"`
				}
				_ = json.Unmarshal(req.Payload, &p)
				bin, err := exec.LookPath("apt-get")
				if err != nil {
					return nil, errors.New("apt-get not available")
				}
				args := []string{"-o", "Dpkg::Options::=--force-confold", "upgrade", "-y"}
				if p.DryRun {
					args = []string{"-s", "upgrade"}
				}
				out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
				if err != nil {
					return nil, fmt.Errorf("apt-get upgrade failed: %w: %s", err, strings.TrimSpace(string(out)))
				}
				return map[string]any{"ok": true, "dry_run": p.DryRun, "auto_reboot": false, "output": strings.TrimSpace(string(out))}, nil
			},
			"sys_upgrade_apply": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					TargetVersion string `json:"target_version"`
					FreeMiB       int64  `json:"free_mib"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.FreeMiB <= 0 {
					p.FreeMiB = int64(adapter.ReadHostResources().RootFreeMiB)
				}
				if p.FreeMiB < 1024 {
					return nil, fmt.Errorf("insufficient disk headroom for upgrade: %d MiB < 1024 MiB", p.FreeMiB)
				}
				return map[string]any{"ok": true, "current_version": version, "target_version": p.TargetVersion, "preflight_ok": true, "rollback_point_preserved": artStore.BoundaryState().HasLastGood}, nil
			},
			"policy_diagnose": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					SrcIP string `json:"src_ip,omitempty"`
					DstIP string `json:"dst_ip"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				addr, err := netip.ParseAddr(strings.TrimSpace(p.DstIP))
				if err != nil {
					return nil, fmt.Errorf("invalid dst_ip %q: %w", p.DstIP, err)
				}
				var srcAddr netip.Addr
				hasSrc := false
				if strings.TrimSpace(p.SrcIP) != "" {
					sa, sErr := netip.ParseAddr(strings.TrimSpace(p.SrcIP))
					if sErr != nil {
						return nil, fmt.Errorf("invalid src_ip %q: %w", p.SrcIP, sErr)
					}
					srcAddr = sa
					hasSrc = true
				}
				cfg, _ := cfgStore.CurrentConfig()
				level1Snap, extraSnaps := ipListMgr.ResolvePolicySnapshots(
					cfg.Policy.EffectiveLevel1V4ListID(),
					cfg.Policy.EffectiveLevel1V6ListID(),
					cfg.Policy.ReferencedIPListIDs(),
				)
				inCN := false
				if len(level1Snap.IPv4) > 0 || len(level1Snap.IPv6) > 0 {
					if lk, err := ops.LookupIPInLibrary(addr.String(), &level1Snap); err == nil {
						inCN = lk.InDomesticSet
					}
				}
				omniaInstalled := false
				omniaRunning := false
				var hr contract.HealthReport
				if resp, err := ipc.Call(contract.OmniaSocketPath, ipc.Request{Action: "health"}, 2*time.Second); err == nil && resp.OK {
					omniaInstalled = true
					if json.Unmarshal(resp.Data, &hr) == nil {
						omniaRunning = hr.Running
					}
				}
				emergActive := adapter.EffectiveEmergencyDirect(cfg.Policy, time.Now().UTC())
				decision := "DIRECT_WAN"
				matchedRule := "default_direct"
				if addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsMulticast() {
					decision = "LOCAL_OR_LAN_EXEMPT"
					matchedRule = "rfc1918_local_exempt"
				} else if emergActive {
					decision = "EMERGENCY_DIRECT_BYPASS"
					matchedRule = "emergency_direct_enabled"
				} else {
					customMatched := false
					inheritRule := ""
					for _, cp := range cfg.Policy.CustomPaths {
						if !cp.Enabled {
							continue
						}
						if cp.SrcCIDR == "" && cp.DstCIDR == "" && cp.SrcGroup == "" && cp.DstGroup == "" &&
							cp.SrcDeviceGroup == "" && cp.DstIPList == "" {
							continue
						}
						if !matchPolicyCustomSrc(cp, cfg.Objects, srcAddr, hasSrc) {
							continue
						}
						if !matchPolicyCustomDst(cp, cfg.Objects, extraSnaps, addr) {
							continue
						}
						if cp.Action == "inherit_default" {
							inheritRule = cp.Name
							break
						}
						customMatched = true
						matchedRule = "custom_path:" + cp.Name
						if cp.Action == "proxy_tun" {
							decision = "PROXY_TUN_FWMARK_0x10"
						} else {
							decision = "DIRECT_WAN"
						}
						break
					}
					if !customMatched {
						if addr.Is4() && cfg.Policy.EnableLevel1CNv4 && !inCN {
							decision = "PROXY_TUN_FWMARK_0x10"
							matchedRule = "level1_cn_v4_miss"
						} else if addr.Is6() && cfg.Policy.EnableLevel1CNv6 && !inCN {
							decision = "PROXY_TUN_FWMARK_0x10"
							matchedRule = "level1_cn_v6_miss"
						} else if inCN {
							decision = "DIRECT_WAN"
							matchedRule = "level1_cn_ip_hit"
						}
						if inheritRule != "" {
							matchedRule = "custom_path:" + inheritRule + "(inherit_default)->" + matchedRule
						}
					}
				}
				fallbackToDirect := !omniaInstalled || hr.ShouldFallbackLevel1ToDirect(addr.Is6())
				effectiveDecision := decision
				if decision == "PROXY_TUN_FWMARK_0x10" && fallbackToDirect {
					effectiveDecision = "DIRECT_WAN_D56_FALLBACK"
				}
				return map[string]any{
					"src_ip":              strings.TrimSpace(p.SrcIP),
					"dst_ip":              addr.String(),
					"in_cn_ip_set":        inCN,
					"decision":            effectiveDecision,
					"planned_decision":    decision,
					"matched_rule":        matchedRule,
					"emergency_direct":    emergActive,
					"omnia_installed":     omniaInstalled,
					"omnia_running":       omniaRunning,
					"d56_fallback_direct": fallbackToDirect,
				}, nil
			},
			"components_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"components": compExec.ListWithProbe(ctx)}, nil
			},
			// APP-02: Unified Software Center & App Lifecycle endpoints
			"apps_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				if *applySystem {
					syncDockerAppStatus(ctx, appPlatform, nil)
				}
				return map[string]any{
					"contract_version": appplatform.CurrentContractVersion,
					"apps":             appPlatform.ListApps(),
				}, nil
			},
			"app_validate_manifest": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Manifest appplatform.AppManifest    `json:"manifest"`
					Eval     appplatform.TrustEvalInput `json:"eval"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.Eval.CurrentNexViaVersion == "" {
					p.Eval.CurrentNexViaVersion = "0.12.0-prf5"
				}
				if p.Eval.CurrentArch == "" {
					p.Eval.CurrentArch = appplatform.CurrentPlatformArch
				}
				schemaErr := appplatform.ValidateManifest(&p.Manifest)
				decision := appPlatform.Trust.EvaluateTrust(&p.Manifest, p.Eval)
				errMsg := ""
				if schemaErr != nil {
					errMsg = schemaErr.Error()
				}
				return map[string]any{
					"valid":       schemaErr == nil,
					"schema_err":  errMsg,
					"trust":       decision,
					"app_id":      p.Manifest.AppID,
					"deploy_type": p.Manifest.DeployType,
				}, nil
			},
			"app_compose_generate": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var in appplatform.GenericComposeInput
				if err := json.Unmarshal(req.Payload, &in); err != nil {
					return nil, err
				}
				m, err := appplatform.GenerateGenericComposeManifest(in)
				if err != nil {
					return nil, err
				}
				return map[string]any{"manifest": m, "auto_generated": true}, nil
			},
			// APP-03: Generic Compose Templates, Resolved Final Config Validation & Anti-Drift Lock
			"app_compose_templates": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				lanIP := "10.10.10.1"
				if curCfg, err := cfgStore.CurrentConfig(); err == nil {
					for _, l := range curCfg.LANs {
						if pfx, perr := netip.ParsePrefix(l.CIDR); perr == nil {
							lanIP = pfx.Addr().String()
							if l.IsManagement {
								break
							}
						}
					}
				}
				list := appplatform.BuiltinComposeTemplateList()
				for i := range list {
					if list[i].AppID == "substore" {
						yml := appplatform.RenderSubStoreTemplate(lanIP, "/api")
						list[i].ComposeYAML = yml
						list[i].TemplateYAML = yml
					} else if list[i].AppID == "ddns" {
						yml := appplatform.RenderDDNSTemplate(lanIP)
						list[i].ComposeYAML = yml
						list[i].TemplateYAML = yml
					}
				}
				return map[string]any{"templates": list}, nil
			},
			"app_compose_validate": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID               string            `json:"app_id"`
					ComposeYAML         string            `json:"compose_yaml,omitempty"`
					Env                 map[string]string `json:"env,omitempty"`
					ResolvedJSON        json.RawMessage   `json:"resolved_json,omitempty"`
					RequirePinnedDigest bool              `json:"require_pinned_digest"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if strings.TrimSpace(p.AppID) == "" {
					p.AppID = "custom-compose"
				}
				var resJSON []byte
				if len(p.ResolvedJSON) > 0 {
					resJSON = p.ResolvedJSON
				} else if strings.TrimSpace(p.ComposeYAML) != "" {
					tmpDir, err := os.MkdirTemp("", "nexvia-compose-val-*")
					if err != nil {
						return nil, err
					}
					defer os.RemoveAll(tmpDir)
					ymlPath := filepath.Join(tmpDir, "docker-compose.yml")
					envPath := filepath.Join(tmpDir, ".env")
					_ = os.WriteFile(ymlPath, []byte(p.ComposeYAML), 0o600)
					if len(p.Env) > 0 {
						_ = os.WriteFile(envPath, appplatform.RenderDotEnv(p.Env), 0o600)
					}
					rj, _, err := appplatform.ResolveComposeWithCLI(ctx, ymlPath, envPath, p.AppID)
					if err != nil {
						return nil, err
					}
					resJSON = rj
				} else {
					return nil, fmt.Errorf("compose_yaml or resolved_json is required")
				}
				var lanIPs []string
				if curCfg, err := cfgStore.CurrentConfig(); err == nil {
					for _, l := range curCfg.LANs {
						if pfx, perr := netip.ParsePrefix(l.CIDR); perr == nil {
							lanIPs = append(lanIPs, pfx.Addr().String())
						}
					}
				}
				rep, valErr := appplatform.InspectResolvedComposeJSON(resJSON, appplatform.ComposePolicyOptions{
					AppID:               p.AppID,
					RequirePinnedDigest: p.RequirePinnedDigest,
					AllowMutableTag:     !p.RequirePinnedDigest,
					AllowedLANBindIPs:   lanIPs,
				})
				errMsg := ""
				if valErr != nil {
					errMsg = valErr.Error()
				}
				resp := map[string]any{
					"report": rep,
					"error":  errMsg,
				}
				if rep != nil {
					resp["admitted"] = rep.Admitted
					resp["resolved_sha256"] = rep.ResolvedSHA256
					resp["violations"] = rep.Violations
					resp["warnings"] = rep.Warnings
					resp["services"] = rep.Services
					resp["images"] = rep.Images
				}
				return resp, nil
			},
			"app_paopaodns_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				lanIP := ""
				if curCfg, err := cfgStore.CurrentConfig(); err == nil {
					for _, l := range curCfg.LANs {
						if pfx, perr := netip.ParsePrefix(l.CIDR); perr == nil {
							lanIP = pfx.Addr().String()
							if l.IsManagement {
								break
							}
						}
					}
				}
				return appplatform.ReadPaoPaoStatus(ctx, appplatform.DefaultPaoPaoDataDir, appplatform.DefaultPaoPaoComposeDir, lanIP), nil
			},
			"app_paopaodns_rules_get": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{
					"data_dir": appplatform.DefaultPaoPaoDataDir,
					"files":    appplatform.ListPaoPaoRuleFiles(appplatform.DefaultPaoPaoDataDir),
				}, nil
			},
			"app_paopaodns_rules_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Name    string `json:"name"`
					Content string `json:"content"`
					Reset   bool   `json:"reset"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.Reset {
					return appplatform.ResetPaoPaoRuleFile(appplatform.DefaultPaoPaoDataDir, p.Name)
				}
				return appplatform.SavePaoPaoRuleFile(appplatform.DefaultPaoPaoDataDir, p.Name, p.Content)
			},
			"app_paopaodns_diag": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.PaoPaoDiagRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appplatform.RunPaoPaoDiag(ctx, p)
			},
			"app_substore_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				lanIP := ""
				if curCfg, err := cfgStore.CurrentConfig(); err == nil {
					for _, l := range curCfg.LANs {
						if pfx, perr := netip.ParsePrefix(l.CIDR); perr == nil {
							lanIP = pfx.Addr().String()
							if l.IsManagement {
								break
							}
						}
					}
				}
				return appplatform.ReadSubStoreStatus(ctx, appplatform.DefaultSubStoreDataDir, appplatform.DefaultSubStoreComposeDir, lanIP), nil
			},
			"app_substore_diag": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.SubStoreDiagRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appplatform.RunSubStoreDiag(ctx, p, appplatform.DefaultSubStoreComposeDir)
			},
			"app_sources_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				store := appplatform.NewUpdateSourceStore("")
				sources, err := store.LoadAll()
				if err != nil {
					return nil, err
				}
				return map[string]any{"sources": sources}, nil
			},
			"app_source_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID  string                      `json:"app_id"`
					Reset  bool                        `json:"reset"`
					Source appplatform.AppUpdateSource `json:"source"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				store := appplatform.NewUpdateSourceStore("")
				if p.Reset {
					id := p.AppID
					if id == "" {
						id = p.Source.AppID
					}
					src, err := store.ResetToDefault(id)
					if err != nil {
						return nil, err
					}
					return map[string]any{"source": src}, nil
				}
				if p.Source.AppID == "" {
					p.Source.AppID = p.AppID
				}
				src, err := store.Save(p.Source)
				if err != nil {
					return nil, err
				}
				return map[string]any{"source": src}, nil
			},
			"app_upgrade": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.AppUpgradeRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.OutboundMode == "" {
					if app, ok := appPlatform.GetApp(p.AppID); ok {
						p.OutboundMode = app.Manifest.Runtime.OutboundDefaults.Updater
					}
					if p.OutboundMode == "" {
						p.OutboundMode = "strict_proxy"
					}
				}
				switch p.OutboundMode {
				case "strict_proxy":
					endpoint, err := resolveRunningStrictProxy()
					if err != nil {
						return nil, err
					}
					p.ProxyURL = endpoint
				case "direct_wan":
					p.ProxyURL = ""
				default:
					return nil, fmt.Errorf("invalid updater outbound mode")
				}
				return appHostDriver.UpgradeFromSource(ctx, appplatform.NewUpdateSourceStore(""), p)
			},
			"app_cloudflared_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return appplatform.CollectCloudflaredStatus(ctx, appplatform.DefaultCloudflaredConfigDir, appplatform.NewUpdateSourceStore("")), nil
			},
			"app_cloudflared_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.CloudflaredSaveRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				cfg, tok, err := appplatform.SaveCloudflaredConfig(appplatform.DefaultCloudflaredConfigDir, p)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"protocol":         cfg.Protocol,
					"edge_ip_version":  cfg.EdgeIPVersion,
					"token_configured": tok != "",
					"token_masked":     appplatform.MaskCloudflaredToken(tok),
				}, nil
			},
			"app_cloudflared_diag": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.CloudflaredDiagRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appplatform.RunCloudflaredDiag(ctx, appplatform.DefaultCloudflaredConfigDir, p), nil
			},
			"app_ddns_status": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				lanIP := ""
				if curCfg, err := cfgStore.CurrentConfig(); err == nil {
					for _, l := range curCfg.LANs {
						if pfx, perr := netip.ParsePrefix(l.CIDR); perr == nil {
							lanIP = pfx.Addr().String()
							if l.IsManagement {
								break
							}
						}
					}
				}
				return appplatform.CollectDDNSStatus(ctx, appplatform.DefaultDDNSDataDir, appplatform.DefaultDDNSComposeDir, lanIP), nil
			},
			"app_ddns_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.DDNSConfig
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				lanIP := ""
				if curCfg, err := cfgStore.CurrentConfig(); err == nil {
					for _, l := range curCfg.LANs {
						if pfx, perr := netip.ParsePrefix(l.CIDR); perr == nil {
							lanIP = pfx.Addr().String()
							if l.IsManagement {
								break
							}
						}
					}
				}
				cfg, err := appplatform.SaveDDNSConfig(appplatform.DefaultDDNSConfigDir, lanIP, p)
				if err != nil {
					return nil, err
				}
				return cfg, nil
			},
			"app_ddns_diag": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.DDNSDiagRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				lanIP := ""
				if curCfg, err := cfgStore.CurrentConfig(); err == nil {
					for _, l := range curCfg.LANs {
						if pfx, perr := netip.ParsePrefix(l.CIDR); perr == nil {
							lanIP = pfx.Addr().String()
							if l.IsManagement {
								break
							}
						}
					}
				}
				return appplatform.RunDDNSDiag(ctx, lanIP, p), nil
			},
			"app_publishers_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"publishers": appPlatform.Trust.ListKeys()}, nil
			},
			"app_publishers_manage": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Action string                   `json:"action"` // import | revoke
					Key    appplatform.PublisherKey `json:"key"`
					KeyID  string                   `json:"key_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				switch p.Action {
				case "import":
					if err := appPlatform.Trust.ImportKey(p.Key); err != nil {
						return nil, err
					}
					return map[string]any{"imported": true, "key_id": p.Key.KeyID}, nil
				case "revoke":
					id := p.KeyID
					if id == "" {
						id = p.Key.KeyID
					}
					if err := appPlatform.Trust.RevokeKey(id); err != nil {
						return nil, err
					}
					return map[string]any{"revoked": true, "key_id": id}, nil
				default:
					return nil, fmt.Errorf("invalid action %q (allowed: import, revoke)", p.Action)
				}
			},
			"app_tasks_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return map[string]any{"tasks": appPlatform.ListTasks()}, nil
			},
			// APP-04: Signed Online Repo Sync & Offline Bundle Inspection
			"app_repo_sync": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					IndexURL     string `json:"index_url"`
					SigURL       string `json:"sig_url"`
					OutboundMode string `json:"outbound_mode"`
					ProxyURL     string `json:"proxy_url,omitempty"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				pol := appplatform.OutboundPullPolicy{
					Mode:     p.OutboundMode,
					ProxyURL: p.ProxyURL,
				}
				if pol.Mode == "strict_proxy" {
					pol.ProxyHealthCheck = func() error {
						_, _, err := compExec.ResolveTaskOutbound(ctx, "omnia", true)
						return err
					}
				}
				return appplatform.FetchOnlineRepoIndex(ctx, p.IndexURL, p.SigURL, pol, appPlatform.Trust)
			},
			"app_offline_inspect": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					BundlePath string                     `json:"bundle_path"`
					Eval       appplatform.TrustEvalInput `json:"eval"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if strings.TrimSpace(p.BundlePath) == "" || strings.Contains(p.BundlePath, "..") {
					return nil, fmt.Errorf("invalid bundle_path")
				}
				raw, err := os.ReadFile(p.BundlePath)
				if err != nil {
					return nil, err
				}
				return appplatform.InspectOfflineBundle(raw, appPlatform.Trust, p.Eval)
			},
			"app_deb_inspect": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					DebBase64 string `json:"deb_base64"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(p.DebBase64))
				if err != nil {
					return nil, fmt.Errorf("invalid base64 payload: %w", err)
				}
				return ops.InspectDEBBytes(ctx, raw)
			},
			"app_url_inspect": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					URL          string `json:"url"`
					OutboundMode string `json:"outbound_mode"`
					ProxyURL     string `json:"proxy_url"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				p.ProxyURL = ""
				switch p.OutboundMode {
				case "strict_proxy":
					endpoint, err := resolveRunningStrictProxy()
					if err != nil {
						return nil, err
					}
					p.ProxyURL = endpoint
				case "direct_wan":
				default:
					return nil, fmt.Errorf("invalid updater outbound mode")
				}
				res, _, err := ops.InspectDEBFromURL(ctx, p.URL, p.OutboundMode, p.ProxyURL)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
			"app_url_install": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					URL            string `json:"url"`
					OutboundMode   string `json:"outbound_mode"`
					ProxyURL       string `json:"proxy_url"`
					ExpectedSHA256 string `json:"expected_sha256"`
					RiskAccepted   bool   `json:"risk_accepted"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if !p.RiskAccepted {
					return nil, errors.New("在线安装未签名包须显式确认风险")
				}
				p.ProxyURL = ""
				switch p.OutboundMode {
				case "strict_proxy":
					endpoint, err := resolveRunningStrictProxy()
					if err != nil {
						return nil, err
					}
					p.ProxyURL = endpoint
				case "direct_wan":
				default:
					return nil, fmt.Errorf("invalid updater outbound mode")
				}
				res, raw, err := ops.InspectDEBFromURL(ctx, p.URL, p.OutboundMode, p.ProxyURL)
				if err != nil {
					return nil, err
				}
				if !res.ArchOK {
					return nil, fmt.Errorf("架构不兼容: %s", res.Architecture)
				}
				if exp := strings.TrimSpace(strings.ToLower(p.ExpectedSHA256)); exp != res.SHA256 {
					return nil, fmt.Errorf("SHA256 校验不匹配: expected=%s got=%s", exp, res.SHA256)
				}
				manifest, err := nativeDEBManifest(res, p.OutboundMode)
				if err != nil {
					return nil, err
				}
				installReq := appplatform.HostInstallRequest{
					Manifest:           &manifest,
					DebBase64:          base64.StdEncoding.EncodeToString(raw),
					ExpectedSHA:        res.SHA256,
					ConfirmedSHA256:    res.SHA256,
					AdminRiskConfirmed: true,
					OutboundMode:       p.OutboundMode,
					ProxyURL:           p.ProxyURL,
				}
				return appHostDriver.InstallOrUpgrade(ctx, installReq)
			},
			// APP-05: Dynamic Service Entries, Registration/Revocation & Controlled DNS Capability Directory
			"app_entries_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				return appplatform.BuildServiceEntries(appPlatform.ListApps(), "127.0.0.1:5335"), nil
			},
			"app_register": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					Manifest appplatform.AppManifest    `json:"manifest"`
					Eval     appplatform.TrustEvalInput `json:"eval"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				// AUD-P0-001: Never trust client-supplied SignatureCryptValid/CurrentArch/CurrentNexViaVersion
				// on direct metadata registration; official_online or signed packages must go through HostDriver.InstallOrUpgrade.
				serverEval := appplatform.TrustEvalInput{
					IntegrityValid:          true,
					SignatureCryptValid:     false,
					CurrentNexViaVersion:    productUpgrader.CurrentVersion,
					CurrentArch:             appplatform.CurrentPlatformArch,
					AdminRiskConfirmed:      p.Eval.AdminRiskConfirmed,
					AllowAuthorizedRollback: p.Eval.AllowAuthorizedRollback,
				}
				decision := appPlatform.Trust.EvaluateTrust(&p.Manifest, serverEval)
				if !decision.Allowed {
					return nil, fmt.Errorf("%s", decision.Reason)
				}
				task, err := appPlatform.BeginTask(p.Manifest.AppID, "register")
				if err != nil {
					return nil, err
				}
				rec, err := appPlatform.InstallAppRecord(p.Manifest, decision)
				appPlatform.FinishTask(task.TaskID, p.Manifest.AppID, err)
				if err != nil {
					return nil, err
				}
				return map[string]any{"registered": true, "app": rec, "trust": decision}, nil
			},
			"app_unregister": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID string `json:"app_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				task, err := appPlatform.BeginTask(p.AppID, "unregister")
				if err != nil {
					return nil, err
				}
				result, err := appPlatform.UninstallAppRecord(p.AppID)
				appPlatform.FinishTask(task.TaskID, p.AppID, err)
				return result, err
			},
			"app_config_get": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID string `json:"app_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				vals, err := appPlatform.LoadAppConfig(p.AppID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"app_id": p.AppID, "values": vals}, nil
			},
			"app_config_save": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID    string            `json:"app_id"`
					Values   map[string]string `json:"values"`
					ApplyNow bool              `json:"apply_now"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appHostDriver.SaveAndApplyConfig(ctx, p.AppID, p.Values, p.ApplyNow)
			},
			// APP-R01: Real host execution lifecycle for arbitrary dynamic app_id
			"app_install": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p appplatform.HostInstallRequest
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				// The offline upload UI supplies package identity and the inspected
				// SHA rather than an entire manifest. Derive remaining fields on the server.
				if p.Manifest != nil && p.Manifest.DeployType == "deb" && p.Manifest.ContractVersion == "" && p.DebBase64 != "" {
					raw, err := base64.StdEncoding.DecodeString(p.DebBase64)
					if err != nil {
						return nil, err
					}
					info, err := ops.InspectDEBBytes(ctx, raw)
					if err != nil {
						return nil, err
					}
					if !strings.EqualFold(p.ConfirmedSHA256, info.SHA256) || p.Manifest.AppID != info.Package || p.Manifest.Version != info.Version {
						return nil, fmt.Errorf("offline DEB identity or confirmed digest mismatch")
					}
					if p.OutboundMode == "" {
						p.OutboundMode = "strict_proxy"
					}
					manifest, err := nativeDEBManifest(info, p.OutboundMode)
					if err != nil {
						return nil, err
					}
					p.Manifest = &manifest
				}
				if p.GenericCompose != nil || p.Manifest != nil {
					if p.OutboundMode == "" {
						if p.GenericCompose != nil {
							p.OutboundMode = p.GenericCompose.UpdaterOutbound
						} else {
							p.OutboundMode = p.Manifest.Runtime.OutboundDefaults.Updater
						}
					}
					if p.OutboundMode == "" {
						p.OutboundMode = "strict_proxy"
					}
					p.ProxyURL = ""
					switch p.OutboundMode {
					case "strict_proxy":
						if p.ImageTarPath == "" {
							endpoint, err := resolveRunningStrictProxy()
							if err == nil {
								p.ProxyURL = endpoint
							}
						}
					case "direct_wan":
					default:
						return nil, fmt.Errorf("invalid updater outbound mode")
					}

				}
				return appHostDriver.InstallOrUpgrade(ctx, p)
			},
			"app_control": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID  string `json:"app_id"`
					Action string `json:"action"` // start | stop | restart | enable | disable | probe
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appHostDriver.ControlApp(ctx, p.AppID, p.Action)
			},
			"app_uninstall": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID     string `json:"app_id"`
					PurgeData bool   `json:"purge_data"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appHostDriver.UninstallApp(ctx, p.AppID, p.PurgeData)
			},
			"app_rollback": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID string `json:"app_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appHostDriver.RollbackApp(ctx, p.AppID)
			},
			"app_backup_list": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID string `json:"app_id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				items, err := appHostDriver.ListBackups(p.AppID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"app_id": p.AppID, "backups": items}, nil
			},
			"app_backup_restore": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID      string `json:"app_id"`
					File       string `json:"file"`
					Passphrase string `json:"passphrase"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return appHostDriver.RestoreBackup(ctx, p.AppID, p.File, p.Passphrase)
			},
			"app_backup_create": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					AppID      string `json:"app_id"`
					Passphrase string `json:"passphrase"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				task, err := appPlatform.BeginTask(p.AppID, "backup")
				if err != nil {
					return nil, err
				}
				cfgDir := filepath.Join("/etc/nexvia/apps", p.AppID)
				dataDir := filepath.Join("/var/lib/nexvia/apps", p.AppID)
				enc, sha, bErr := appplatform.CreateAppBackup(p.AppID, "current", cfgDir, dataDir, p.Passphrase)
				if bErr != nil {
					appPlatform.FinishTask(task.TaskID, p.AppID, bErr)
					return nil, bErr
				}
				outDir := filepath.Join(*stateDir, "app-backups", p.AppID)
				fname := fmt.Sprintf("%s-%s.tar.gz.age", p.AppID, time.Now().UTC().Format("20060102T150405Z"))
				outPath := filepath.Join(outDir, fname)
				if wErr := store.AtomicWriteFile(outPath, enc, 0o600); wErr != nil {
					appPlatform.FinishTask(task.TaskID, p.AppID, wErr)
					return nil, wErr
				}
				appPlatform.FinishTask(task.TaskID, p.AppID, nil)
				return map[string]any{
					"task_id":    task.TaskID,
					"app_id":     p.AppID,
					"file":       fname,
					"sha256":     sha,
					"size_bytes": len(enc),
				}, nil
			},
			"component_configure": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID     string                     `json:"id"`
					Config components.ComponentConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return compExec.Configure(ctx, p.ID, p.Config)
			},
			"component_control": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID     string `json:"id"`
					Action string `json:"action"` // start | stop | restart
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return compExec.ControlService(ctx, p.ID, p.Action)
			},
			"component_outbound_check": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID        string `json:"id"`
					IsUpdater bool   `json:"is_updater"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				pol, state, err := compExec.ResolveTaskOutbound(ctx, p.ID, p.IsUpdater)
				if err != nil {
					return nil, err
				}
				return map[string]any{"id": p.ID, "is_updater": p.IsUpdater, "outbound": pol, "state": state}, nil
			},
			"component_install": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				res := adapter.ReadHostResources()
				return compExec.InstallFromLocalRepoWithVar(ctx, p.ID, int64(res.RootFreeMiB), int64(res.VarFreeMiB))
			},
			"component_uninstall": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				return compExec.UninstallComponent(ctx, p.ID)
			},
			"commit_base_config": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				writeMu.Lock()
				defer writeMu.Unlock()

				var p struct {
					ExpectedVersion int64             `json:"expected_version"`
					Config          domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, fmt.Errorf("decode payload: %w", err)
				}
				// A03: Check optimistic version & idempotency BEFORE touching Linux state!
				alreadyApplied, curVer, err := cfgStore.CheckVersionAndIdempotency(p.ExpectedVersion, req.OpID)
				if err != nil {
					return nil, err
				}
				if alreadyApplied {
					if err := tx.RequireNoConfigRecovery(artStore); err != nil {
						return nil, err
					}
					if trialCoord.IsTrialPending() {
						return nil, errors.New("conflict: active trial pending confirmation")
					}
					return map[string]any{"version": curVer, "idempotent_replay": true, "boundaries": artStore.BoundaryState()}, nil
				}
				prevCfg, prevErr := cfgStore.CurrentConfig()
				if prevErr == nil {
					p.Config = domain.RestoreRedactedSecrets(prevCfg, p.Config)
					// V01: Reject deleting an object group still referenced by ACL or LineRule (409 conflict).
					if err := domain.ValidateObjectReferenceRetention(prevCfg, p.Config); err != nil {
						return nil, err
					}
					// A02: High-risk management/security changes MUST go through 120s trial-apply (cannot bypass!).
					if hi, reason := domain.IsHighRiskChange(prevCfg, p.Config); hi {
						return nil, fmt.Errorf("high_risk_requires_trial: %s (must use /api/v1/config/trial-apply)", reason)
					}
				}
				if err := p.Config.Validate(); err != nil {
					return nil, err
				}
				if *applySystem {
					if err := validateVLANParents(prevCfg, p.Config); err != nil {
						return nil, err
					}
					if err := validateDHCPReservations(prevCfg, p.Config); err != nil {
						return nil, err
					}
				}
				// L02: Reject enabling Level-1 CN split for a family without a valid active OBJ-08 library
				if p.Config.Policy.EnableLevel1CNv4 || p.Config.Policy.EnableLevel1CNv6 {
					snap, sErr := ipListMgr.ActiveSnapshot()
					if sErr != nil {
						return nil, fmt.Errorf("level1_iplist_required: cannot enable Level-1 CN split without an active OBJ-08 IP library: %w", sErr)
					}
					if p.Config.Policy.EnableLevel1CNv4 && len(snap.IPv4) == 0 {
						return nil, errors.New("level1_iplist_required: active OBJ-08 library has 0 IPv4 CIDRs")
					}
					if p.Config.Policy.EnableLevel1CNv6 && len(snap.IPv6) == 0 {
						return nil, errors.New("level1_iplist_required: active OBJ-08 library has 0 IPv6 CIDRs")
					}
				}
				var applyRep adapter.ApplyReport
				env, err := trialCoord.CommitConfig(cfgStore, p.ExpectedVersion, req.OpID, p.Config, func(cfg domain.BaseConfig) error {
					var err error
					applyRep, err = applyBase(ctx, cfg)
					return err
				}, recoverBase)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"version":         env.Version,
					"artifact_sha256": env.SHA256,
					"apply_report":    applyRep,
					"boundaries":      artStore.BoundaryState(),
				}, nil
			},
			"begin_trial": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				writeMu.Lock()
				defer writeMu.Unlock()

				var p struct {
					TrialID         string            `json:"trial_id"`
					ExpectedEntry   string            `json:"expected_entry"`
					TimeoutSeconds  int               `json:"timeout_seconds"`
					ExpectedVersion int64             `json:"expected_version"`
					Config          domain.BaseConfig `json:"config"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				if p.TrialID == "" || p.ExpectedEntry == "" {
					return nil, errors.New("trial_id and expected_entry are required")
				}
				prevCfg, err := cfgStore.CurrentConfig()
				if err != nil {
					return nil, fmt.Errorf("trial requires a confirmed base configuration: %w", err)
				}
				p.Config = domain.RestoreRedactedSecrets(prevCfg, p.Config)
				if err := domain.ValidateObjectReferenceRetention(prevCfg, p.Config); err != nil {
					return nil, err
				}
				if p.ExpectedVersion != 0 && p.ExpectedVersion != prevCfg.Version {
					return nil, store.ErrVersionConflict
				}
				p.ExpectedVersion = prevCfg.Version
				if err := p.Config.Validate(); err != nil {
					return nil, err
				}
				if *applySystem {
					if err := validateVLANParents(prevCfg, p.Config); err != nil {
						return nil, err
					}
					if err := validateDHCPReservations(prevCfg, p.Config); err != nil {
						return nil, err
					}
				}
				timeoutSec := p.TimeoutSeconds
				if timeoutSec <= 0 {
					timeoutSec = 120
				}
				timeout := time.Duration(timeoutSec) * time.Second
				if p.Config.Policy.EnableLevel1CNv4 || p.Config.Policy.EnableLevel1CNv6 {
					snap, sErr := ipListMgr.ActiveSnapshot()
					if sErr != nil || (p.Config.Policy.EnableLevel1CNv4 && len(snap.IPv4) == 0) || (p.Config.Policy.EnableLevel1CNv6 && len(snap.IPv6) == 0) {
						return nil, errors.New("level1_iplist_required: cannot begin trial enabling Level-1 CN split without active OBJ-08 IP library")
					}
				}
				candSHA, err := trialCoord.BeginTrialWithVersion(p.TrialID, p.ExpectedEntry, p.ExpectedVersion, timeout, p.Config)
				if err != nil {
					return nil, err
				}
				watchdogMode, wErr := armWatchdog(*rescueBin, artStore.Dir, *renderDir, *applySystem, p.TrialID, timeoutSec)
				if wErr != nil {
					return nil, errors.Join(fmt.Errorf("watchdog_arm_failed (aborted before Linux apply): %w", wErr), trialCoord.CancelTrial(p.TrialID))
				}
				var applyRep adapter.ApplyReport
				if err := trialCoord.ApplyTrial(p.TrialID, func() error {
					var applyErr error
					applyRep, applyErr = applyBase(ctx, p.Config)
					return applyErr
				}); err != nil {
					_, _, rollbackErr := tx.ReconcileWithApply(artStore, recoverBase)
					emitSystemNotify("critical", notify.Event{
						Category:  "sys.alert",
						TaskTitle: "配置试生效回退",
						Status:    "fail",
						Headline:  "网络配置试生效失败，已自动回退",
						Stage:     "自动恢复原可用配置",
						Detail:    fmt.Sprintf("试生效编号：%s；失败原因：%v", p.TrialID, err),
					})
					if rollbackErr == nil {
						stopWatchdog(p.TrialID)
					} else {
						rollbackErr = errors.Join(tx.ErrConfigRecoveryRequired, rollbackErr)
					}
					return nil, errors.Join(fmt.Errorf("trial apply failed: %w", err), rollbackErr)
				}
				return map[string]any{
					"status":           tx.StatusTrialPending,
					"trial_id":         p.TrialID,
					"candidate_sha256": candSHA,
					"timeout_sec":      timeoutSec,
					"watchdog_mode":    watchdogMode,
					"apply_report":     applyRep,
					"boundaries":       artStore.BoundaryState(),
				}, nil
			},
			"confirm_trial": func(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
				writeMu.Lock()
				defer writeMu.Unlock()

				var p struct {
					TrialID         string `json:"trial_id"`
					AuthEntry       string `json:"auth_entry"`
					Authenticated   bool   `json:"authenticated"`
					CandidateSHA256 string `json:"candidate_sha256,omitempty"`
					ExpectedVersion int64  `json:"expected_version"`
				}
				if err := json.Unmarshal(req.Payload, &p); err != nil {
					return nil, err
				}
				env, err := trialCoord.ConfirmConfig(cfgStore, p.TrialID, p.AuthEntry, p.CandidateSHA256, req.OpID, p.ExpectedVersion, p.Authenticated, recoverBase)
				if err != nil {
					return nil, err
				}
				stopWatchdog(p.TrialID)
				return map[string]any{
					"status":     tx.StatusCommitted,
					"trial_id":   p.TrialID,
					"version":    env.Version,
					"boundaries": artStore.BoundaryState(),
				}, nil
			},
		},
	}

	for action := range srv.Handlers {
		if contract.IsOptionalOperationDisabled(action) {
			srv.Handlers[action] = rejectOptionalOperation
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("nexvia-ctl %s listening on %s (group=%q, apply_system=%v, contract=%s)", version, *sockPath, *sockGroup, *applySystem, contract.ContractVersion)
	if err := srv.ListenAndServe(ctx); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func rejectOptionalOperation(context.Context, ipc.PeerCred, ipc.Request) (any, error) {
	return nil, errors.New(contract.OptionalOperationDisabled)
}

func resolvePaths(renderDir string) adapter.SystemPaths {
	if renderDir == "" {
		return adapter.DefaultDebianPaths()
	}
	return adapter.SystemPaths{
		NetworkdDir: filepath.Join(renderDir, "networkd"),
		NftablesDir: filepath.Join(renderDir, "nftables.d"),
		UnboundDir:  filepath.Join(renderDir, "unbound.conf.d"),
		DnsmasqDir:  filepath.Join(renderDir, "dnsmasq.d"),
		DnsdistDir:  filepath.Join(renderDir, "dnsdist"),
		PPPPeersDir: filepath.Join(renderDir, "ppp", "peers"),
		PPPDir:      filepath.Join(renderDir, "ppp"),
		ChronyDir:   filepath.Join(renderDir, "chrony", "conf.d"),
		SysctlDir:   filepath.Join(renderDir, "sysctl.d"),
	}
}

// armWatchdog launches an independent rollback supervisor BEFORE Linux apply (A02).
// Returns error if rescueBin is missing or fails to launch so trial-apply aborts safely.
func armWatchdog(rescueBin, artDir, renderDir string, applySystem bool, trialID string, timeoutSec int) (string, error) {
	if _, err := os.Stat(rescueBin); err != nil {
		return "", fmt.Errorf("rescue binary %q unavailable: %w", rescueBin, err)
	}
	rescueArgs := []string{
		"-artifact-dir", artDir,
		"-mode", "watch-trial",
		"-trial-id", trialID,
		"-execute",
		"-wait-ms", strconv.Itoa(timeoutSec * 1000),
	}
	if renderDir != "" {
		rescueArgs = append(rescueArgs, "-render-dir", renderDir)
	}
	if applySystem {
		rescueArgs = append(rescueArgs, "-apply-system")
	}

	// Prefer independent systemd-run transient timer when systemd is PID 1.
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		if sysRun, err := exec.LookPath("systemd-run"); err == nil {
			unit := "nexvia-trial-" + trialID
			args := []string{
				"--unit=" + unit,
				fmt.Sprintf("--on-active=%ds", timeoutSec),
				"--timer-property=AccuracySec=1s",
				rescueBin,
				"-artifact-dir", artDir,
				"-mode", "watch-trial",
				"-trial-id", trialID,
				"-execute",
				"-wait-ms", "0",
			}
			if renderDir != "" {
				args = append(args, "-render-dir", renderDir)
			}
			if applySystem {
				args = append(args, "-apply-system")
			}
			if err := exec.Command(sysRun, args...).Run(); err == nil {
				return "systemd-run:" + unit, nil
			}
		}
	}

	// Fallback: detached independent nexvia-rescue process (own session, survives API crash, reaped cleanly).
	cmd := exec.Command(rescueBin, rescueArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start detached rescue watchdog: %w", err)
	}
	go func(c *exec.Cmd) { _ = c.Wait() }(cmd)
	return fmt.Sprintf("detached-pid:%d", cmd.Process.Pid), nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func stopWatchdog(trialID string) {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return
	}
	if sc, err := exec.LookPath("systemctl"); err == nil {
		unit := "nexvia-trial-" + trialID + ".timer"
		_ = exec.Command(sc, "stop", unit).Run()
	}
}

func matchPolicyCustomSrc(cp domain.CustomPathRule, obj domain.ObjectCatalog, addr netip.Addr, hasAddr bool) bool {
	if cp.SrcCIDR == "" && cp.SrcGroup == "" && cp.SrcDeviceGroup == "" {
		return true
	}
	var members []string
	if cp.SrcCIDR != "" {
		members = append(members, cp.SrcCIDR)
	}
	if cp.SrcGroup != "" {
		members = append(members, obj.IPGroups[cp.SrcGroup]...)
	}
	if cp.SrcDeviceGroup != "" {
		devByName := map[string]domain.DeviceEntry{}
		for _, d := range obj.Devices {
			devByName[d.Name] = d
		}
		for _, dn := range obj.DeviceGroups[cp.SrcDeviceGroup] {
			if d, ok := devByName[dn]; ok && d.IP != "" {
				members = append(members, d.IP)
			}
		}
	}
	if len(members) == 0 || !hasAddr {
		return false
	}
	for _, m := range members {
		if matchPolicyIPMember(m, addr) {
			return true
		}
	}
	return false
}

func matchPolicyCustomDst(cp domain.CustomPathRule, obj domain.ObjectCatalog, extraSnaps map[string]iplist.LibrarySnapshot, addr netip.Addr) bool {
	if cp.DstCIDR == "" && cp.DstGroup == "" && cp.DstIPList == "" {
		return true
	}
	if cp.DstCIDR != "" || cp.DstGroup != "" {
		if matchPolicyIPSide(cp.DstCIDR, cp.DstGroup, obj, addr, true) {
			return true
		}
	}
	if cp.DstIPList != "" {
		if ls, ok := extraSnaps[cp.DstIPList]; ok {
			list := ls.IPv4
			if addr.Is6() {
				list = ls.IPv6
			}
			for _, cidr := range list {
				if matchPolicyIPMember(cidr, addr) {
					return true
				}
			}
		}
	}
	return false
}

func matchPolicyIPSide(cidr, group string, obj domain.ObjectCatalog, addr netip.Addr, hasAddr bool) bool {
	if cidr == "" && group == "" {
		return true
	}
	var members []string
	if cidr != "" {
		members = append(members, cidr)
	}
	if group != "" {
		members = append(members, obj.IPGroups[group]...)
		if len(members) == 0 {
			return false
		}
	}
	if !hasAddr {
		return false
	}
	for _, m := range members {
		if matchPolicyIPMember(m, addr) {
			return true
		}
	}
	return false
}

func matchPolicyIPMember(raw string, addr netip.Addr) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	if strings.Contains(s, "-") {
		parts := strings.SplitN(s, "-", 2)
		a1, err1 := netip.ParseAddr(strings.TrimSpace(parts[0]))
		a2, err2 := netip.ParseAddr(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil || a1.Is4() != a2.Is4() || addr.Is4() != a1.Is4() {
			return false
		}
		return addr.Compare(a1) >= 0 && addr.Compare(a2) <= 0
	}
	if pfx, err := netip.ParsePrefix(s); err == nil {
		return pfx.Contains(addr)
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return a == addr
	}
	return false
}

// syncDockerAppStatus reconciles the "docker" entry in PlatformManager with real host dpkg/systemd/daemon state
// so SYS-03 (apps list) and SYS-04 (Docker host status) always report consistent installed/running status.
func syncDockerAppStatus(ctx context.Context, pm *appplatform.PlatformManager, precomputed *ops.DockerHostStatus) {
	if pm == nil {
		return
	}
	var st ops.DockerHostStatus
	if precomputed != nil {
		st = *precomputed
	} else {
		st = ops.ReadDockerHostStatus(ctx)
	}
	rec, ok := pm.GetApp("docker")
	if !ok {
		return
	}
	previous := rec
	changed := false
	now := time.Now().UTC().Format(time.RFC3339)

	if st.Installed {
		if rec.InstallState != appplatform.InstallInstalled {
			rec.InstallState = appplatform.InstallInstalled
			changed = true
		}
		ver := strings.TrimSpace(st.DockerVersion)
		if ver != "" && rec.InstalledVersion != ver {
			rec.InstalledVersion = ver
			changed = true
		}
		nextEnable := appplatform.EnableEnabled
		if sbin, err := exec.LookPath("systemctl"); err == nil {
			if exec.CommandContext(ctx, sbin, "is-enabled", "--quiet", "docker.service").Run() != nil {
				nextEnable = appplatform.EnableDisabled
			}
		}
		if rec.EnableState != nextEnable {
			rec.EnableState = nextEnable
			changed = true
		}
		nextRun := appplatform.RunStopped
		nextHealth := appplatform.HealthUnknown
		switch st.ServiceState {
		case "active":
			nextRun = appplatform.RunRunning
			if st.BridgeNfIsolated {
				nextHealth = appplatform.HealthHealthy
			} else {
				nextHealth = appplatform.HealthDegraded
			}
		case "activating":
			nextRun = appplatform.RunStarting
		case "deactivating":
			nextRun = appplatform.RunStopping
		case "failed":
			nextRun = appplatform.RunFailed
			nextHealth = appplatform.HealthUnhealthy
		}
		if rec.RunState != nextRun || rec.HealthState != nextHealth {
			rec.RunState = nextRun
			rec.HealthState = nextHealth
			rec.LastHealthAtUTC = now
			changed = true
		}
	} else {
		if rec.InstallState != appplatform.InstallNotInstalled || rec.RunState != appplatform.RunStopped || rec.InstalledVersion != "" {
			rec.InstallState = appplatform.InstallNotInstalled
			rec.EnableState = appplatform.EnableDisabled
			rec.RunState = appplatform.RunStopped
			rec.HealthState = appplatform.HealthUnknown
			rec.InstalledVersion = ""
			rec.LastHealthAtUTC = now
			changed = true
		}
	}

	if changed {
		_ = pm.UpdateAppObservation(previous, rec)
	}
}

// nativeDEBManifest derives the component's standard service binding from
// inspected package contents. Ambiguous packages require an explicit manifest.
func nativeDEBManifest(info ops.DEBInspectResult, mode string) (appplatform.AppManifest, error) {
	if !info.ArchOK {
		return appplatform.AppManifest{}, fmt.Errorf("incompatible DEB architecture")
	}
	unit := ""
	for _, name := range info.SystemdUnits {
		if name == info.Package+".service" {
			unit = name
			break
		}
	}
	if unit == "" && len(info.SystemdUnits) == 1 {
		unit = info.SystemdUnits[0]
	}
	if unit == "" {
		return appplatform.AppManifest{}, fmt.Errorf("DEB must contain one identifiable systemd service; use an explicit component manifest for other packages")
	}
	summary := strings.TrimSpace(info.Description)
	if summary == "" {
		summary = info.Package
	}
	runes := []rune(summary)
	if len(runes) > 120 {
		summary = string(runes[:120])
	}
	publisher := strings.TrimSpace(info.Maintainer)
	if publisher == "" {
		publisher = "Third-Party"
	}
	m := appplatform.AppManifest{
		SchemaVersion: appplatform.SupportedSchemaVersion, ContractVersion: appplatform.CurrentContractVersion,
		AppID: info.Package, DisplayName: info.Package, Summary: summary, Version: info.Version, VersionScheme: "deb",
		Publisher:    appplatform.PublisherSpec{ID: "manual-deb", Name: publisher, License: "Third-Party"},
		NexViaCompat: appplatform.NexViaCompat{MinVersion: "0.12.0", MaxVersion: "<1.0.0", Arch: []string{appplatform.CurrentPlatformArch}},
		DeployType:   "deb", Deb: &appplatform.DebSpec{PackageName: info.Package, SystemdUnit: unit},
		Artifacts: appplatform.ArtifactsSpec{SourceType: "manual_offline", Files: []appplatform.ArtifactFile{{Path: info.Package + ".deb", SHA256: info.SHA256}}, Signature: appplatform.SignatureSpec{Scheme: "none"}},
		Runtime:   appplatform.RuntimeSpec{HealthCheck: appplatform.HealthCheckSpec{Type: "systemd", Target: unit}, OutboundDefaults: appplatform.OutboundDefaults{Runtime: "direct_wan", Updater: mode}},
		Network:   appplatform.NetworkSpec{DefaultWANExpose: false}, UIEntry: appplatform.UIEntrySpec{Mode: "background_service", MenuSlot: "none"},
		Data: appplatform.DataSpec{ConfigDir: "/etc/nexvia/apps/" + info.Package, DataDir: "/var/lib/nexvia/apps/" + info.Package, UninstallKeepDataDefault: true},
	}
	return m, appplatform.ValidateManifest(&m)
}

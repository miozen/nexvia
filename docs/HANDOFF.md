# Nexvia — HANDOFF

日期：2026-12-14
阶段：**已将 `PRF-03` 合入 `dev`（`65f37d2`），并在分支 `fix/prf-05-ops-ui` 完成 `PRF-05：监控、运维及界面完善`（关闭 `V03–V05`、`M01–M05`、`A07`、`A09` 共 10 项缺陷），通过全量 Go `-race`（19/19 包，含 OpenAPI 82 路由零差集门禁）、`npm audit --audit-level=moderate`（0 漏洞）与 Vue 3 零 CDN 构建；等待用户验收并授权合入 `dev` 后进入 `PRF-06：DEB 与离线 ISO 交付闭环`**。

## PRF-05 实际成果（10 项监控、运维与界面缺陷）

1. **`V03`（首页聚合快照与 5s 刷新）**：`handleOverviewFull` 改读 `nexvia-ctl` `components_list` 实探并输出 `quality`/`sampled_at_utc`/`ctl_connected`；`OverviewPanel.vue` 接入 5 秒可调自动刷新开关。
2. **`V04`（菜单分发、切页取数与窄屏适配）**：`App.vue` 显式映射 `SYS-07` 已初始化只读状态页并补齐 `<=768px` 响应式布局；`SystemCorePanel.vue` 修复 `SYS-01` 同组件切页空白。
3. **`V05`（OpenAPI 零差集门禁与前端严格 JSON 校验）**：补全 `api/openapi.yaml` 全部 82 条在用路由，新增 `cmd/nexvia-api/openapi_parity_test.go`（`TestV05OpenAPIRouteZeroDiff` 双向零差集）；`web/src/core/api.ts` 拒绝非 JSON 2xx 响应。
4. **`M01`（历史时序与有界 `conntrack`）**：新增 `MetricsRing`（1h/24h/7d/30d 窗口聚合）与 `/api/v1/monitoring/history`，新增有界流式 `ReadConntrackPaged`。
5. **`M02`（异步可取消抓包与 LPM IP 查询）**：新增 `CaptureManager`（`/api/v1/ops/diagnostics/capture/start|cancel`）与最长前缀匹配 `LookupIPInLibraryLPM`。
6. **`M03`（损坏状态报错与真实 Webhook 投递）**：新增 `LoadOpsStateStrict`（损坏 JSON 显式报错）与 `SendWebhookNotification`（`/api/v1/logs/notify/test`）。
7. **`M04`（受管 APT 更新与产品升级入口）**：接入 `POST /api/v1/system/apt/upgrade`（无自动重启）与 `POST /api/v1/system/upgrade/apply`（含 1024 MiB 预检与回退点保护）。
8. **`M05`（备份一致性 fail-closed 与异机网卡重绑恢复）**：`backup_create` 读错中止；新增 `POST /api/v1/system/backups/restore` 接通解密校验、`RebindHeterogeneousNICs` 异机重绑与基础配置恢复。
9. **`A07`（时区校验、空 NTP 清理、`chronyc` 回读）**：校验 `/usr/share/zoneinfo` 时区库；空 NTP 清理旧 `chrony/nexvia.conf`；传播 `hostnamectl`/`timedatectl` 失败并回滚；`ReadRuntimeState` 回读 `chronyc tracking`。
10. **`A09`（开发依赖漏洞清零）**：升级 `vue-tsc` 至 `^3.4.1`，`npm audit --audit-level=moderate` 通过（**0 vulnerabilities**）。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `65f37d2`（已含 `PRF-01`、`PRF-02`、`PRF-03`）；当前分支 `fix/prf-05-ops-ui`（已推送至远程，CI 状态见本轮汇报第五部分）。

## 下一步与准入结论

- **当前停止点**：等待用户验收 **`PRF-05：监控、运维及界面完善`** 并授权合入 `dev`，随后进入 **`PRF-06：DEB 与离线 ISO 交付闭环`**（关闭 `I01`、`I02`、`I03` 离线闭环、`I04`、`I05`）。

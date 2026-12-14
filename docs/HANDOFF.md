# Nexvia — HANDOFF

日期：2026-12-14
阶段：**`R1-A`～`R2` 均已合入 `dev`（`ccfd12e`）；本轮在 `feature/r3-ops-upgrade-backup` 完成 `R3：监控、诊断、日志告警与系统升级/备份真实执行闭环` 并通过洁净 Debian 13 DEB E2E，具备合入 `dev` 并进入 `R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环` 的准入条件**。

## R3 实际成果与可核实证据

- **核心工程落地（后端真实采集/执行 + REST API + 25 个真实 Vue 3 页面）**：
  - `internal/ops/{exec.go,exec_test.go}`：实现无 shell 注入的 `RunPing`、`RunTraceroute`、`RunDNSLookup`、`RunBoundedCapture`（`ClampCaptureBounds` <=30s/<=1000 包 + `BoundedPool(2)`）、`SendWOL`（102 字节 UDP 魔术包）、`LookupIPInLibrary`（基于 `OBJ-08` 本地双栈国内地址库）、`RunRouterHealthCheck`（只读体检）、`ReadConntrack`、`ReadJournalLogs`（256 MiB 预算 + `ipc.RedactSecrets` 脱敏）、`ReadAPTAndKernelStatus` 及 `OpsStateStore`（告警/通知/计划任务持久化）。
  - `cmd/nexvia-ctl/main.go`（`0.6.0-r3`）、`cmd/nexvia-api/main.go`（`0.8.0-r3`）、`api/openapi.yaml`：新增并暴露 `/api/v1/monitoring/conntrack`、`/api/v1/ops/diagnostics/{ping,traceroute,dns,capture,health,wol,iplookup}`、`/api/v1/logs*`、`/api/v1/system/{apt/status,upgrade/status,backups*,schedules}`（含真实 `filippo.io/age` 加密打包、7 份留存、D75 排除可选组件与解密防恶意 tar 校验；写/抓包/备份接口受 `superadmin` RBAC + CSRF 保护）。
  - `web/src/core/{MonitoringPanel.vue,DiagnosticsPanel.vue,LogsAlertsPanel.vue,SystemOpsPanel.vue}`、`web/src/App.vue`：落地 `MON-01`～`05`、`DIA-01`～`09`、`DNS-07`、`LOG-01`～`06`、`SYS-05`/`06`/`08`/`10` 共 25 个真实业务页，零占位、零样例、零外部 CDN。
  - `packaging/deb/build_debs.sh`：`nexvia-base` 升级至 `0.10.0-r3` 并补齐 `iputils-ping` 依赖。
- **实测验证证据**：
  - Go `-race` 测试（`golang:1.26-bookworm`）：全部 18 个 Go 包 **PASS**（含 `internal/ops` 新增实测）。
  - Vue 3 离线构建：`npm run typecheck && npm run build` + 零外部 CDN 检查 **PASS**。
  - DEB 制品：`nexvia-base_0.10.0-r3_amd64.deb`（`9.1M`，SHA256 `60515d771ab80da17775e0e9efe7d40aa5451eb5454db1f3ae0572f41ae718c5`）、`nexvia-omnia_0.3.0_amd64.deb`（`2.8M`，SHA256 `8f2f72973cf6735bda3e79914add9d4f02a2a063e6ec04a069a14382b8a3c359`）。
  - **洁净 Debian 13 容器实装 E2E**（`debian:trixie` + `--cap-add=NET_ADMIN`）：`packaging/deb/verify_r3_debian_e2e.sh` **PASS（`R3_CLEAN_DEBIAN13_DEB_E2E: PASS`）**——期间真实拦截并修复 `backup_verify` 文件名正则误杀 `.` 的缺陷，复跑通过全部监控/诊断/日志/APT/升级态/`age` 加密备份创建与解密核验/计划任务闭环。
  - 文档校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。
- **尚未完成的范围（不夸大）**：
  - 物理机（N3710/J4125）实机验收仍为 `待实机`；
  - 一级分流协同（`POL-01`/`04`/`05`/`06`）、组件管理中心与扩展服务（`SYS-03`/`04`、`DNS-02`、`EXT-01`～`03`）及 Omnia 完整迁移（`PRO-01`～`10`）安排在 **`R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `ccfd12e`（已合入 `R1-A`～`R2`）；当前分支 `feature/r3-ops-upgrade-backup`（提交与推送状态见本轮汇报第五部分）。

## 下一步与准入结论

- **`R4` 准入结论**：**READY**。
- **唯一推荐下一步（待授权）**：将 `feature/r3-ops-upgrade-backup` 合入 `dev` 后切出 `feature/r4-policy-components-omnia` 启动 **`R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环`**；不提前切 release 分支，不擦盘 N3710，不操作 J4125。

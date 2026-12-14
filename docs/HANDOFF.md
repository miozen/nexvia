# Nexvia — HANDOFF

日期：2026-12-14
阶段：**`R1-A`～`R1-C` 均已合入 `dev`（`1d89b31`）；本轮在 `feature/r2-objects-overview-sys` 完成 `R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环` 并通过洁净 Debian 13 DEB E2E，具备合入 `dev` 并进入 `R3：监控、诊断、日志告警与系统升级/备份真实执行闭环` 的准入条件**。

## R2 实际成果与可核实证据

- **核心工程落地（后端真实采集/执行 + REST API + 21 个真实 Vue 3 页面）**：
  - `internal/domain/{objects.go,network.go}`：补齐 `OBJ-01`～`07`（终端/IP/MAC/域名/端口范围/标准 L4 协议/跨午夜时间组）与 `SYS-01`（`SystemSettings`）校验模型。
  - `internal/iplist/{iplist.go,iplist_test.go}`：实现 `OBJ-08` 双栈国内 IP 地址库管理器（严格 CIDR 校验去重、3 份有效版本留存、坏包拒绝保留旧版、原子回退、`nftables` `table inet nexvia_cn_ip` `cn_ip_v4`/`cn_ip_v6` 渲染与实装）。
  - `internal/adapter/exec.go`：新增 `ReadHostResources`（CPU/负载/内存/根与 `/var` 磁盘余量/`/proc/net/dev` 64 位流量计数）、`ReadHardwareInfo`（CPU 型号/UEFI-BIOS/内存/磁盘/网卡内核驱动）及 `SYS-01` `chrony` 配置渲染。
  - `cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`：新增 `GET /api/v1/overview/full`、`GET/POST /api/v1/objects/iplist*`、`GET /api/v1/system/hardware`、`POST /api/v1/system/maintenance/{rollback,emergency}`。
  - `web/src/core/{OverviewPanel.vue,ObjectsPanel.vue,SystemCorePanel.vue,types.ts}`、`web/src/App.vue`：落地 `OVW-01`～`09`、`OBJ-01`～`08`、`SYS-01`/`02`/`09`/`11` 共 21 个真实业务页，零占位、零样例、零外部 CDN。
- **实测验证证据**：
  - Go `-race` 测试（`golang:1.26-bookworm`）：全部 18 个 Go 包 **PASS**（含 `internal/iplist`）。
  - Vue 3 离线构建：`npm run typecheck && npm run build` + 零外部 CDN 检查 **PASS**。
  - DEB 制品：`nexvia-base_0.9.0-r2_amd64.deb`（`7.8M`，SHA256 `45d2542c55b211ec687dc297d9770dabb07275986307ca60ac9eeff5cf4ac006`）、`nexvia-omnia_0.3.0_amd64.deb`（`2.8M`，SHA256 `4aae61070f5d7702e59f14a6155deda0ad1b2220021747f3e66cf97f2cbd49ca`）。
  - **洁净 Debian 13 容器实装 E2E**（`debian:trixie` + `--cap-add=NET_ADMIN`）：`packaging/deb/verify_r2_debian_e2e.sh` **PASS（`R2_CLEAN_DEBIAN13_DEB_E2E: PASS`）**——验证 `OBJ-08` 导入/坏包 400 拒绝/回退/内核 `nft list table inet nexvia_cn_ip`、`OVW-01`～`09`、`SYS-01` chrony、`SYS-02` 硬件、`SYS-09` 用户 CRUD 与 409 最后超管保护、`SYS-11` 恢复与应急开关。
  - 文档校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。
- **尚未完成的范围（不夸大）**：
  - 物理机（N3710/J4125）实机验收仍为 `待实机`；
  - 监控（`MON-01`～`05`）、诊断（`DIA-01`～`09`）、日志告警（`LOG-01`～`06`）与升级/备份/计划任务（`SYS-05`/`06`/`08`/`10`）安排在 **`R3：监控、诊断、日志告警与系统升级/备份真实执行闭环`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `1d89b31`（已合入 `R1-A`～`R1-C`）；当前分支 `feature/r2-objects-overview-sys`（提交与推送状态见本轮汇报第五部分）。

## 下一步与准入结论

- **`R3` 准入结论**：**READY**。
- **唯一推荐下一步（待授权）**：将 `feature/r2-objects-overview-sys` 合入 `dev` 后切出 `feature/r3-ops-upgrade-backup` 启动 **`R3：监控、诊断、日志告警与系统升级/备份真实执行闭环`**；不提前切 release 分支，不擦盘 N3710，不操作 J4125。

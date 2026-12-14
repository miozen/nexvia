# Nexvia — CURRENT_PLAN

版本：2026-12-14（**`R1-A`～`R4` 均已合入 `dev`（`fc769d9`）；`R5：最终 DEB/ISO 交付与双机产品验收` 的离线交付准备阶段已在 `feature/r5-iso-delivery-prep` 完成并过洁净 Debian 13 离线交付 E2E，进入物理机双机实机验收待授权窗口**）

> **状态基线**：经 `IMPL-REV` 审查确认，早期合入的 M1～M5 与 OM-1～OM-5 仅构成工程骨架与局部模块，不等于完整可替代爱快的正式产品。按修正后的 `R1-A`～`R5` 补齐计划，本轮已在任务分支 `feature/r1a-exec-foundation` 完成 **`R1-A：真实执行基础与首次访问`** 并通过洁净 Debian 13（`trixie`）DEB 实装 E2E 验证。详细 91 项状态矩阵见 [IMPL_REV_AUDIT.md](IMPL_REV_AUDIT.md)。

## 1. 已完成基线

- [x] **G1～G5 PoC 验证**（`27e164b`）：WSL2（`W`）与 N3710 Debian 13.8（`V/H`）技术可行性前置验证收口（仅作技术选型依据，不冒充正式产品验收）。
- [x] **M0：工程蓝图最终收敛（`IMPLEMENTATION-REV` v2.0）**（`405b829`）：91 项实施追溯矩阵、公共集成契约与研发规范冻结。
- [~] **M1～M5 与 OM-1～OM-5 早期研发骨架**（合入至 `5a571fc`）：已完成骨架与 21 项基础单测，经 `IMPL-REV` 核查明确为未闭环状态，纳入 `R1-A`～`R5` 逐批补齐。
- [x] **IMPL-REV：正式产品代码与功能完整性审查**：输出 91 项真实状态矩阵并确立长期真实闭环准出门槛（`ENG-D01`）。
- [x] **R1-A：真实执行基础与首次访问**（已合入 `dev` `3bdae7f`）：
  - 基础 DEB 依赖闭环（`nftables`/`dnsmasq-base`/`unbound`/`dnsdist`/`ppp`/`chrony`/`iproute2`/`conntrack`/`ethtool`/`tcpdump`/`adduser`）、`postinst` 与 systemd 权限隔离（`nexvia-api` `User=nexvia` 非特权、`nexvia-ctl` UDS GID 白名单、`nexvia-rescue-boot.service`）；
  - 真实 Linux 执行框架（`adapter.SystemApplier` 预检/原子写/快照回滚/实读运行态）、四态配置边界（候选/已应用/已验证/最近有效）与独立 120s 试生效真实 Linux 回滚；
  - SQLite 持久化认证/审计/初始化状态、LAN HTTPS 自签证书、禁 `0.0.0.0` 绑定、静态 SPA 挂载及 `InitWizard.vue` 首次初始化闭环；
  - 验证通过：17 个 Go 包 `-race` 全绿、Vue 3 零 CDN 构建全绿、洁净 `debian:trixie` 容器真实 DEB 安装与 E2E 全绿（`R1A_CLEAN_DEBIAN13_DEB_E2E: PASS`）。
- [x] **R1-B：最小基础路由运行闭环**（已合入 `dev` `05995f1`）：
  - 同步实现后端真实渲染/预检/执行、REST API 与真实 Vue 3 业务表单（[BaseRoutingPanel.vue](../web/src/core/BaseRoutingPanel.vue)）：`NET-01`/`02`/`03`/`05`、`SEC-01`/`03`、`DNS-01`/`03`/`05` 及 120s 试生效前端倒计时确认弹窗；通过 17 个 Go 包 `-race`、Vue 3 零 CDN 构建及洁净 Debian 13 DEB E2E（`R1B_CLEAN_DEBIAN13_DEB_E2E: PASS`）。
- [x] **R1-C：完整基础网络能力**（已合入 `dev` `1d89b31`）：
  - 同步实现 `NET-04`/`06`/`07`/`08`、`POL-02`/`03`、`SEC-02`/`04`/`05`/`06`/`07`、`DNS-04`/`06` 真实 Linux 渲染/执行、REST API 与 12 个真实 Vue 3 业务页面，通过 17 个 Go 包 `-race`、Vue 3 构建及洁净 Debian 13 DEB E2E（`R1C_CLEAN_DEBIAN13_DEB_E2E: PASS`）。
- [x] **R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环**（已合入 `dev` `ccfd12e`）：
  - 完成 `OBJ-01`～`07` 全对象校验与持久化、`OBJ-08`（`internal/iplist` 双栈国内 CIDR 库 3 份留存/坏包拒绝/原子回退/`nftables` `cn_ip_v4`+`cn_ip_v6` 内核加载）、`OVW-01`～`09` 真实聚合（`/api/v1/overview/full`）、`SYS-01`（`chrony` NTP 落盘）、`SYS-02`（实读 CPU/内存/磁盘/UEFI/网卡驱动）、`SYS-09`（完整用户管理 UI）、`SYS-11`（在线 `last_good` 恢复与人工应急开关）；
  - 验证通过：18 个 Go 包 `-race` 全绿、Vue 3 零 CDN 构建全绿、洁净 `debian:trixie` 容器真实 `nexvia-base_0.9.0-r2_amd64.deb` 安装与 E2E 全绿（`R2_CLEAN_DEBIAN13_DEB_E2E: PASS`）。
- [x] **R3：监控、诊断、日志告警与系统升级/备份真实执行闭环**（已合入 `dev` `53a5bed`）：
  - 完成 `MON-01`～`05`（真实接口流量/`conntrack`/终端/分流/资源服务监控）、`DIA-01`～`09` 与 `DNS-07`（真实 `ping`/`traceroute`/DNS 查询/有界 `tcpdump` 抓包/只读路由体检/WOL 魔术包/双栈子网/`OBJ-08` 本地 IP 查询）、`LOG-01`～`06`（`journald` 256 MiB 脱敏查询/SQLite 审计/告警/通知渠道）、`SYS-05`/`06`/`08`/`10`（APT 与内核保留状态、升级中断态与磁盘余量、真实 `age` 加密基础备份创建与解密核验、计划任务持久化）；
  - 验证通过：18 个 Go 包 `-race` 全绿、Vue 3 零 CDN 构建全绿、洁净 `debian:trixie` 容器真实 `nexvia-base_0.10.0-r3_amd64.deb` 安装与 E2E 全绿（`R3_CLEAN_DEBIAN13_DEB_E2E: PASS`）。
- [x] **R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环**（已合入 `dev` `fc769d9`）：
  - 完成 `POL-01`/`04`/`05`/`06`（双栈 `cn_ip` 集合 + `level1_mark_v4/v6` `fwmark 0x10` 实装、自定义路径、双出站零静默降级、实时路径推演与 D56/D79 故障边界）、`SYS-03`/`04`（组件中心实探/本地仓 `dpkg` 装卸与缓存清理、Docker `bridge-nf-call-iptables=0` sysctl 落盘）、`DNS-02`（PaoPaoDNS）、`EXT-01`～`03`（Sub-Store/cloudflared/DDNS CGNAT 告警）以及 **Omnia 完整全栈迁移（`PRO-01`～`10`：`SingBoxSupervisor`、远程订阅拉取、策略组/ProxyDNS/通知持久化、`/api/v1/omnia/*` UDS 代理层、去样例化 `OmniaWorkspace.vue`）**；
  - 验证通过：18 个 Go 包 `-race` 全绿、Vue 3 零 CDN 构建全绿、洁净 `debian:trixie` 容器双包实装 E2E 全绿（`R4_CLEAN_DEBIAN13_DUAL_DEB_E2E: PASS`）。
- [~] **R5：最终 DEB/ISO 交付与双机产品验收**（**离线交付准备已在 `feature/r5-iso-delivery-prep` 完成，物理机双机验收待单独授权**）：
  - [x] 修复 `preseed-nexvia.cfg` 强制人工选盘确认（`SYS-07`）与默认移除 `ssh-server`（`D76`/`SYS-09`）、完善 `build_iso_recipe.sh` GRUB/ISOLINUX preseed 引导注入与前置安全门禁、新增 `preseed_test.go` 回归单测、输出 [DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md](DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md)，通过洁净 Debian 13 离线仓交付与 J4125 16GB 空间核算 E2E（实测 `nexvia-base` + 离线仓共 `57 MiB`，`R5_CLEAN_DEBIAN13_OFFLINE_DELIVERY_E2E: PASS`）；
  - [ ] 在获得用户单独物理机操作授权后，先在隔离 N3710（64GB）执行离线 ISO 实机安装与全量 `AT01–12`/`TV01–12` 验收，通过后再择窗在 J4125（16GB）分别验收并归档证据，最终切出 `release/*` 分支。

# Nexvia — CURRENT_PLAN

版本：2026-12-13（**`R1-A` 已合入 `dev`（`3bdae7f`），`R1-B：最小基础路由运行闭环` 已在 `feature/r1b-min-base-routing` 完成并过洁净 Debian 13 DEB E2E**）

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
- [x] **R1-B：最小基础路由运行闭环**（分支 `feature/r1b-min-base-routing`，待合入 `dev`）：
  - 同步实现后端真实渲染/预检/执行、REST API 与真实 Vue 3 业务表单（[BaseRoutingPanel.vue](../web/src/core/BaseRoutingPanel.vue)）：`NET-01`（接口识别/角色映射/`ethtool -p` 定位与不支持提示）、`NET-02`（WAN DHCP/PPPoE `pppd`+`0600` `chap-secrets`/静态/光猫访问）、`NET-03`（LAN `.netdev` 建桥+成员口绑定+120s 试生效倒计时确认弹窗）、`NET-05`（按 LAN DHCP 池/静态保留/实读租约）、`SEC-01`/`03`（WAN/`ppp*` 默认拒绝/跨 LAN 隔离/自定义 NAT 豁免与 SNAT/自动 IPv4 NAT/零 NAT66）、`DNS-01`/`03`/`05`（`dnsmasq`+`dnsdist`+`unbound` 全三段渲染与预检）；
  - 验证通过：17 个 Go 包 `-race` 全绿、Vue 3 零 CDN 构建全绿、洁净 `debian:trixie` 容器真实 `nexvia-base_0.7.0-r1b_amd64.deb` 安装与 E2E 全绿（`R1B_CLEAN_DEBIAN13_DEB_E2E: PASS`）。

## 2. 后续分批补齐计划

- [ ] **R1-C：完整基础网络能力**（**当前唯一推荐下一阶段**）：双栈 IPv6-PD/RA/SLAAC 零 NAT66（`NET-04`）、802.1Q VLAN（`NET-06`）、静态路由与路由表（`NET-07`/`08`）、多 WAN 主备与线路分流（`POL-02`/`03`）、自定义 ACL/端口映射与 Hairpin/ARP-NDP/访问限制/高级安全（`SEC-02`/`04`～`07`）、DNS 解析策略与安全（`DNS-04`/`06`）。
- [ ] **R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环**：`OBJ-01`～`07` + **`OBJ-08`（国内双栈 IP 地址库）**、`OVW-01`～`09`、`SYS-01`/`02`/`09`/`11` 完整业务页面与 API。
- [ ] **R3：监控、诊断、日志告警与系统升级/备份真实执行闭环**：`MON-01`～`05`、`DIA-01`～`09`、`LOG-01`～`06`、`SYS-05`/`06`/`08`/`10` 真实 Linux 采集/执行、API 与前端页面。
- [ ] **R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环**：**`POL-01`/`04`/`05`/`06`**、`SYS-03`/`04`、`DNS-02`、`EXT-01`～`03` 及 **Omnia 完整功能迁移（`PRO-01`～`10`：真实 `sing-box` 守护、`ns_proxy`/`tun0`、远程订阅/规则集、API 代理与去样例化 UI）**。
- [ ] **R5：最终 DEB/ISO 交付与双机产品验收**：修复 `preseed` 选盘确认与默认关闭 SSH、合成 Debian 13 离线 ISO、完成 J4125 16GB 空间压测与 N3710/J4125 双机正式产品验收（当前不提前切 release 分支、不擦盘 N3710、不操作 J4125）。

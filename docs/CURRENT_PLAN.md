# Nexvia — CURRENT_PLAN

已完成 `BASE-01：基础功能收口、可选组件隔离、独立基础制品` 的实际自验。已完成 `BASE-02：配置事务、试生效、持久化及失败回退` 的定向与离线 Debian 自验。用户已确认前两项成果，并授权连续推进 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 至 `BASE-08：SSH、本地维护、备份及恢复`。已通过 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 的隔离 Debian 定向验收，已通过 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 隔离 Debian 定向验收，已通过 `BASE-05：一级分流、对象、防火墙及 NAT` 的隔离 Debian 定向验收，已通过 `BASE-06：基础 DNS、上游切换及线路诊断` 的隔离 Debian 定向验收，已通过 `BASE-07：Web 日常使用、基础权限及凭据安全` 的隔离 Debian 定向验收，已通过 `BASE-08：SSH、本地维护、备份及恢复` 的隔离 Debian 定向验收。用户授权的六项连续开发任务已完成阶段自验，用户已确认前八项成果，正式授权 `BASE-09：基础系统集成、安装制品及隔离长稳`，分为安装、真实浏览器、整系统联动、故障恢复与连续 72 小时隔离长稳。治理依据见 [BASE-D01 至 BASE-D11](DECISIONS.md) 和 [验收契约](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)。

## 当前产品开发主线

1. 好用的软路由。基础网络、路由、一级分流、防火墙、NAT、基础 DNS、Web 管理。
2. 稳定的软路由。配置事务、故障恢复、备份恢复、维护入口、长期稳定运行。前两阶段可按实际依赖协同推进。
3. 增强网络能力。NexProxy、sing-box、二级分流、订阅、策略组及增强 DNS。
4. 丰富扩展能力。软件中心、Docker、Sub-Store、PaoPaoDNS、cloudflared、DDNS 及独立应用交付。
5. 完善系统运维。独立系统升级、可信发布、高级诊断及工程契约。

| 基础开发任务 | 当前状态 |
|---|---|
| BASE-01：基础功能收口、可选组件隔离、独立基础制品 | 正式基础 DEB 与隔离 Debian 基础冒烟通过 |
| BASE-02：配置事务、试生效、持久化及失败回退 | 原 T5 已复现并经离线 Debian 回归，配置故障和重启恢复自验通过 |
| BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换 | 隔离 Debian 定向验收通过：DHCP/静态 IPv4、双 PPPoE、单活双 PD 实包切换和回切、两类服务重启、停用 PD 恢复 |
| BASE-04：LAN、DHCP、网桥及 VLAN 稳定性 | 隔离 Debian 定向验收通过：多 LAN、Access/Trunk/Hybrid、隔离、续租、服务恢复、扩展网段、MAC/排除池和内核 VLAN 清理 |
| BASE-05：一级分流、对象、防火墙及 NAT | 隔离 Debian 定向验收通过：ACL、NAT、DNAT 绕过修复、回流、OBJ-08 内核集合及无代理直连回退 |
| BASE-06：基础 DNS、上游切换及线路诊断 | 隔离 Debian 定向验收通过：有序主备及回切、本地双栈解析、无泄漏、DoT 验证、严格拒绝明文、线路诊断 |
| BASE-07：Web 日常使用、基础权限及凭据安全 | 隔离 Debian HTTPS 定向验收通过：角色、CSRF、凭据、会话、TOTP、恢复码和 API 重启；浏览器逐页待验证 |
| BASE-08：SSH、本地维护、备份及恢复 | 隔离 Debian 定向验收通过：公钥/密码、预检回退、WAN 拒绝、密钥保留、age 加密备份、可信本地恢复、last-good、账号恢复 |
| BASE-09：基础系统集成、安装制品及隔离长稳 | WIP：最终测试 ISO 双启动离线安装、首次使用、基本 IPv4、对象实际浏览器 CRUD、加密备份下载上传及异机 WAN 重绑通过；双 WAN、DNS 主备、PPPoE、静态 IPv4、原生 PD 已实测；发现并修复管理回退及严格代理虚假接受，test5 新候选安装与定向实测通过，test5 长稳 FAIL（50h37m08s、两次 WAN/DNS 联合切换失败、WSL 关机中断）；定向整改真实回归通过，test7 固定源码 589d7bb0、双引导离线安装及真实浏览器/双栈 WAN/DNS 故障冒烟通过；按 BASE-D11 正式 72 小时隔离长稳于 2026-12-22 12:13:29 CST 重新开始，168 小时 N3710 待用户全新安装后开始，两轨均未完成 |
| BASE-10：N3710 实机测试及长稳 | 用户已使用同 test7 ISO 实机运行，发现单 WAN 周期性断流；2026-12-23 获授权开展针对性整改及独立隔离回归，原候选不得据此判通过；test8-preflight 单 WAN IPv4 定向真实回归通过；用户确认 IPv6 专项审查并授权纳入 test8，完成 WAN 本机与 PD 出站解耦、唯一 IPv6 WAN 探测误判保护、运行态读取故障处理及真实 IPv6 回归，详见 [IPv6 定向整改记录](reviews/BASE10_IPV6_PD_REMEDIATION_2026_12_23.md)。test7 原长稳安排保留，建议 test8 固定候选待后续确认新 ISO 及验收安排，未操作 N3710，168 小时最终验收待完成 |

## 基础软路由实际使用验收清单

以下为 `BASE-09：基础系统集成、安装制品及隔离长稳` 和 `BASE-10：N3710 实机测试及长稳` 的目标，全部待按对应环境取证。

- 安装及管理。整盘 ISO 安装与 UEFI/Legacy 启动，默认管理地址 10.10.10.1，断网首次初始化，Web、SSH、本地控制台及重启配置恢复。
- 基础网络。WAN DHCP、静态 IP、PPPoE，LAN 多网口、网桥、DHCP 静态绑定与续租，IPv6-PD、RA、LAN 双栈，VLAN 隔离及光猫管理地址。
- 路由及分流。默认与静态路由，多 WAN 真实故障切换，IPv4/IPv6 出口策略、国内外 IP 一级分流、自定义分流与对象组、严格出口保持。
- 防火墙及 DNS。基础 ACL、WAN 入站保护、NAT、端口映射、基础 DNS 上游切换及本地域名解析，基础系统独立运行。
- 稳定性及维护。终端及线路状态、配置回退、备份恢复，WAN 断线、网桥变化及服务异常恢复，72 小时隔离长稳及 N3710 168 小时实机长稳。禁止用周期性重启掩盖故障。

以下审查阶段和技术交付记录供历史追溯。现行问题归属见 [审查整改追踪](AUD_REV_REMEDIATION_TRACKER.md)。

> **权威入口**：
> - 应用扩展架构、契约与四轨道规划：[APP_ARCHITECTURE.md](APP_ARCHITECTURE.md) | [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) | [APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)
> - 全局 UI 规范与对齐计划：[UI_GLOBAL_STANDARDS.md](UI_GLOBAL_STANDARDS.md) | [UI_TERMINOLOGY.md](UI_TERMINOLOGY.md) | [UI_COMPONENT_MATRIX.md](UI_COMPONENT_MATRIX.md) | [UI_ALIGNMENT_MATRIX.md](UI_ALIGNMENT_MATRIX.md) | [FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md) | [UI_ALIGNMENT_PLAN.md](UI_ALIGNMENT_PLAN.md)
> - UI 全局对齐最终回归报告：[UI_ALIGN_04_CROSS_REGRESSION_REPORT.md](reviews/UI_ALIGN_04_CROSS_REGRESSION_REPORT.md)
> - 产品界面一致性审查与 N3710 实机缺陷清单：[UI_IMPL_REV_AUDIT.md](reviews/UI_IMPL_REV_AUDIT.md)
> - `L4-Full` 离线 ISO 验收报告与 N3710 安装指南：[L4_FULL_OFFLINE_ISO_REPORT.md](reviews/L4_FULL_OFFLINE_ISO_REPORT.md)
> - 归档独立审查报告：[PRE_RELEASE_REVIEW.md](reviews/pre_release_a25edb0/PRE_RELEASE_REVIEW.md)（含 4 份子报告）
> - 同 SHA 交叉回归报告：[PRF_REV_CROSS_REGRESSION_REPORT.md](reviews/PRF_REV_CROSS_REGRESSION_REPORT.md)
> - 强制功能验收契约：[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02`）
> - 40 项缺陷整改计划与追踪矩阵：[PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md)

## 1. 历史基线与审查定界

- [x] **G1～G5 PoC 验证**（`27e164b`）：技术选型可行性前置验证（仅作选型依据，不冒充正式产品验收）。
- [x] **M0：工程蓝图最终收敛（`IMPLEMENTATION-REV` v2.0）**（`405b829`）：91 项追溯矩阵与公共集成契约冻结。
- [~] **R1-A～R5 及基础路由加固**（合入至 `dev` `a25edb0`）：建立了 Debian 控制面/非特权 API/Vue 3 离线页面/独立 Omnia 守护与双 DEB/本地仓基础，但经 `PRE-RELEASE-REV-01` 独立全面审查确认 **完整实现 0、部分实现 73、仅有骨架 16、预留 2**，存在 **40 项已确认缺陷（P0 5、P1 30、P2 5）**，**暂不具备**正式冻结、制盘或实机验收条件。
- [x] **PRF-00：发布前专项整改准备**（已合入 `dev` `5f72418`）：完成五份独立审查报告归档、40 项缺陷逐项源码复核、建立 [IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md) 与 [PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md)，并同步 `D81`/`ENG-D03`（取消 16GB 硬限制、Nexvia 与 Omnia 双轨并行）。

## 2. 发布前专项整改计划（PRF-01～PRF-REV）

- [x] **PRF-01：基础执行机制与安全修复**（已合入 `dev` `cc43925`）：完成 `I03` 门禁修复与 `A03/V01/A02/A06/A01/A08` 全部软件实现与 `L4-Stage` 验证。
- [x] **PRF-02：基础路由真实运行闭环**（已合入 `dev` `6b86bcf`）：关闭 `N01`–`N07`、`A04`、`A05`、`L01` 共 10 项基础路由缺陷并通过 `L3 + L4-Stage` 验证。
- [x] **PRF-03：双级分流与组件运行闭环**（已合入 `dev` `65f37d2`）：关闭 `V02`、`L02`、`L03`、`L04`、`L05` 共 5 项缺陷并通过 `L3 + L4-Stage` 验证。
- [ ] **PRF-04：Omnia 完整业务迁移（独立轨道，`D81`）**：`O01–O04` 继续保留追踪、不关闭不舍弃，但不阻塞 Nexvia 基础系统独立推进 `PRF-06`、ISO 交付与实机验收；完整产品发布仍须完成 Omnia 独立验收及集成验收。
- [x] **PRF-05：监控、运维及界面完善**（已合入 `dev` `576082b`）：关闭 `V03`–`V05`、`M01`–`M05`、`A07`、`A09` 共 10 项缺陷。
- [x] **PRF-06：DEB 与离线 ISO 交付闭环**（已合入 `dev` `41100f1`）：关闭 `I01`、`I02`、`I04`、`I05`（`traceroute` 依赖闭包、`Release` + `repo-manifest.json` SHA256 校验、UEFI+Legacy 强制引导注入与回读、`preseed` `sh -ec` 逐步校验、`/usr/share/nexvia/bootstrap/` 升级零覆盖、`/` + `/var` 双挂载峰值门禁），通过 `PRF06_DEBIAN13_DELIVERY_E2E: PASS`。
- [x] **PRF-REV：整改验收与交叉回归**（基于洁净 `dev` `41100f1` 完成，详见 [PRF_REV_CROSS_REGRESSION_REPORT.md](reviews/PRF_REV_CROSS_REGRESSION_REPORT.md)）：同一洁净提交与制品 SHA256 通过全量 Go `-race`（19/19）、OpenAPI 82 路由零差集、前端 0 漏洞零 CDN、I03 门禁与全部 4 套洁净 `debian:trixie` E2E 零回归，完成 A～I 九项准入重判；待用户授权 **`L4-Full` 断网 KVM 离线 ISO 验收** 或启动 **`PRF-04：Omnia 完整业务迁移（独立轨道，`D81`）`**。

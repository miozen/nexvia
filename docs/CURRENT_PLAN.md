# Nexvia — CURRENT_PLAN

版本：2026-12-14（**基线 `dev` `a25edb0` 经独立全面审查 `PRE-RELEASE-REV-01` 确认 40 项缺陷；`PRF-00：发布前专项整改准备` 已完成，暂缓冻结、正式 ISO 制作与双机实机验收，按 `PRF-01`～`PRF-REV` 逐批整改**）

> **权威入口**：
> - 归档独立审查报告：[PRE_RELEASE_REVIEW.md](reviews/pre_release_a25edb0/PRE_RELEASE_REVIEW.md)（含 4 份子报告）
> - 强制功能验收契约：[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02`）
> - 40 项缺陷整改计划与追踪矩阵：[PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md)

## 1. 历史基线与审查定界

- [x] **G1～G5 PoC 验证**（`27e164b`）：技术选型可行性前置验证（仅作选型依据，不冒充正式产品验收）。
- [x] **M0：工程蓝图最终收敛（`IMPLEMENTATION-REV` v2.0）**（`405b829`）：91 项追溯矩阵与公共集成契约冻结。
- [~] **R1-A～R5 及基础路由加固**（合入至 `dev` `a25edb0`）：建立了 Debian 控制面/非特权 API/Vue 3 离线页面/独立 Omnia 守护与双 DEB/本地仓基础，但经 `PRE-RELEASE-REV-01` 独立全面审查确认 **完整实现 0、部分实现 73、仅有骨架 16、预留 2**，存在 **40 项已确认缺陷（P0 5、P1 30、P2 5）**，**暂不具备**正式冻结、制盘或实机验收条件。
- [x] **PRF-00：发布前专项整改准备**（分支 `fix/prf-00-remediation-prep`）：完成五份独立审查报告归档、40 项缺陷逐项源码复核（40/40 确认成立）、建立 [IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md) 与 [PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md)，同步更新全部治理与接力文档（本轮未写业务修复代码）。

## 2. 发布前专项整改计划（PRF-01～PRF-REV）

- [ ] **PRF-01：基础执行机制与安全修复**（**当前唯一推荐下一阶段，待授权**）：**前置完成 `I03` 测试门禁修复**，随后关闭 `A01`（本地可信选口/HTTPS 443/证书联动）、`A02`（120s 试生效防绕过/先武装看门狗/跨进程裁决）、`A03`（事务锁/版本幂等前置/完整逆向回滚）、`A06`（开机/应急/救援与受管清单统一）、`A08`（角色脱敏投影/按字段授权/会话与 TOTP/受限 SSH）与 `V01`（空对象组零匹配与引用删除拦截）。
- [ ] **PRF-02：基础路由真实运行闭环**：关闭 `N01`、`N02`、`N03`、`N04`、`N05`、`N06`、`N07`、`A04`、`A05`、`L01`，使零可选组件下的基础路由真正具备独立替代爱快的能力。
- [ ] **PRF-03：双级分流与组件运行闭环**：关闭 `V02`、`L02`、`L03`、`L04`、`L05`，打通同表 `cn_ip` 集合、`px_in` 交付路由、逐族 D56/D79 故障控制、运行/更新双出站与组件专属适配。
- [ ] **PRF-04：Omnia 完整业务迁移**：以锁定原仓 `78ad0860` 为基准关闭 `O01`、`O02`、`O03`、`O04`（原默认模板与 16 处 selector `x_rule`、真实 `active_profile.json`、双渠道核心切换与 Clash 面板、分源订阅与全协议转换、远程规则集/通知调度/D75 完整独立备份恢复）。
- [ ] **PRF-05：监控、运维及界面完善**：关闭 `V03`、`V04`、`V05`、`M01`、`M02`、`M03`、`M04`、`M05`、`A07`、`A09`（统一首页与硬件快照、菜单/切页/窄屏与确认保护、OpenAPI 零差集、5s/30d 监控、真实测速与异步抓包、后台事件/通知/调度、受管 APT/产品升级、全量异机备份恢复与 `chrony` 回读）。
- [ ] **PRF-06：DEB 与离线 ISO 交付闭环**：关闭 `I01`、`I02`、`I04`、`I05`（离线依赖闭包与可信签名清单、ISO 引导强制注入与 `late_command` 逐步校验、`postinst` 升级保护与 `/`/`/var` 16GB 峰值门禁）。
- [ ] **PRF-REV：整改验收与交叉回归**：在同一洁净 commit 与制品 SHA256 上执行全量软件、OpenAPI、Omnia 差分与断网标准 Debian 13 虚拟机交叉回归；全部关闭并达到 L4 后，方可提请用户单独授权 N3710 隔离实机验收与 J4125 分别验收（当前不擦盘 N3710、不触碰 J4125、不制作正式 ISO、不切 release 分支）。

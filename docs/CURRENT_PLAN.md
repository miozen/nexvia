# Nexvia — CURRENT_PLAN

版本：2026-12-17（**当前处于 `AUD-R00：审查基线及验收治理` 收口状态** — 已正式归档 Codex 独立全系统交叉审查报告 [CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)（原始审查基线 `7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`，裁决：源码与跨模块集成 **FAIL**，P0 1 / P1 13 / P2 4 / P3 0，证据缺口 4，待核实风险 2），建立统一 `AUD-R00`～`AUD-R07` 整改追踪矩阵与 `AUD-FIELD-001` 现场故障取证方案 [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md)（`D101`），重新打开未通过复核的历史任务，并完成 `AUD-P2-003` Bash 测试门禁断言修复与正负自测；**停在 `AUD-R00` 关口等待用户审阅及裁决后授权进入 `AUD-R01`**；禁止提前构建新版 ISO、操作物理机或正式发布）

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

# AGENTS.md — Nexvia AI 工程规则

正式项目名 Nexvia；GitHub 仓库 `miozen/nexvia`（`main` 稳定、`dev` 集成，`public` 已确认），建议 WSL 路径 `~/projects/nexvia`；G1～G5 PoC（`27e164b`）与 M0 工程蓝图（`405b829`）已收口；`R1-A`～`R5` 及基础路由加固已合入 `dev`（`a25edb0`），经独立发布前全面审查（`PRE-RELEASE-REV-01`，归档于 `docs/reviews/pre_release_a25edb0/`）确认存在 40 项软件与交付缺陷（P0 5、P1 30、P2 5），当前进入 **`PRF-00`～`PRF-REV` 发布前专项整改阶段**（详见 `docs/PRF_REMEDIATION_PLAN.md` 与 `docs/IMPLEMENTATION_ACCEPTANCE_CONTRACT.md`），未获单独授权前不擦盘 N3710、不操作 J4125、不制作正式发布 ISO、不切出 release 分支。

## 现行产品主线（BASE-D01 至 BASE-D11）

以 [CURRENT_PLAN](docs/CURRENT_PLAN.md) 与 [DECISIONS](docs/DECISIONS.md) 的五阶段家庭软路由主线为准。上段发布前专项整改属历史基线。按用户明确授权由执行端接续；2026-12-29 Codex 已按用户授权接续，固定 test8 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h PASS 已获确认；SYS-D01 三项定向整改及真实隔离复验通过；2026-12-29 用户授权 test9 统一候选构建，已于 2026-12-30 启动 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h，用户已同制品全新安装 N3710 并授权启动 `BASE-10：N3710 实机测试及长稳` 168h（LAN IPv6-PD 环境限制保留）。2026-12-30 用户指定 Antigravity 接续其他开发工作及现场问题定向整改，Codex 已交接，固定 test9 双轨由独立脚本监测。两轨验收及未覆盖项目关闭前不合入 dev；详情见 CURRENT_PLAN/HANDOFF。`BASE-01：基础功能收口、可选组件隔离、独立基础制品` 和 `BASE-02：配置事务、试生效、持久化及失败回退` 已获用户确认，本轮授权依次完成 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 至 `BASE-08：SSH、本地维护、备份及恢复`。候选按实际验收、代码自审和定向回归合入，无第二 AI 批次门禁。原始报告、历史裁决及 ISO、实机和生产授权边界保留。 2026-12-22 用户确认 test5 长稳 FAIL，并以 BASE-D11 授权定向整改、真实回归后固定同一候选并行开展 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h 与 `BASE-10：N3710 实机测试及长稳` 168h。N3710 由用户全新安装，两轨验收均通过前不收口基础系统或合入 dev。

## 每次会话开始
1. 读 docs/CURRENT_PLAN.md、docs/HANDOFF.md、docs/DECISIONS.md、docs/DEVELOPMENT.md、docs/POC_PLAN.md。
2. 读 docs/PRODUCT_REQUIREMENTS.md、docs/ARCHITECTURE.md、docs/TECHNICAL_SELECTION.md，以及任务对应 UI、FEATURE_MAP、AT/TV 验收文档；原型仅作交互参考。
3. 如当前已是 Git 工作树，检查 git branch --show-current、git status --short --branch、git log -5 --oneline、git diff --stat、git diff --cached --stat。未初始化时如实报告，不创建仓库除非任务明确授权。
4. 对照 HANDOFF 与实际状态，保护未提交工作，确认当前阶段。只实施用户当前授权的范围。

## 不可擅改
- Debian Stable amd64 自治底座；独立 Omnia/sing-box TUN 模块，真实接入失败与节点失败区分。D56/D79/D80、基础 DNS/组件 DNS、运行/安装更新独立出站、双栈安全、WAN/ACL、独立回退为已确认边界。
- N3710 先隔离实验后生产，J4125 当前生产不可用于破坏性测试；两台最终同一产品、分别验收。WSL2（`W`）优先开展适用局部验证，标准 Debian 虚拟机（`V`）按需引入，N3710（`H`）不再阻塞全部本地 `W` 前置验证但仍保留为后续实验及生产目标；模拟环境通过不等于物理机或生产验收通过。
- 原 `miozen/Omnia` `dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）只读作为业务功能及行为迁移基准；Debian 版本采用 Go 全量重写后端、Vue 重构前端，去除 OpenWrt 运行依赖而不重新定义原有业务功能，作为独立可选组件（独立进程/DEB/数据/备份/生命周期，随 ISO 本地组件仓提供但默认不装），Nexvia / Omnia / `sing-box`（稳定版推荐/测试版、在线/离线快照）三方独立管理版本生命周期；不修改原 Omnia 仓库。
- 基础 ISO 离线可完成安装和管理/普通联网；可选组件默认未装；不需要重新刷 ISO进行日常 WSL/SSH 开发。
- 业务需求与架构变更需明确依据和授权；预留不擅自实现，不能用技术便利性绕过安全、取消 IPv6 或要求可选组件常驻。
- 禁止提前安装/擦盘 N3710、切换 J4125、改 WSL/Windows 网络或开公网管理。此后也要按具体阶段授权、控制台/备份/恢复及最小权限执行。

## 实施与质量
- 优先复用成熟、稳定的 Debian/Linux 原生能力与开源组件。NexVia 自研集中于统一管理、配置模型、策略编排、组件适配和可靠性。按当前任务检查成熟组件能力、重复实现或资源所有权、配置/调用/轻量适配的可行性及不必要依赖。确需自研须有实际产品需求依据，不为复用盲目替换稳定组件或改变已确认架构，不额外启动全项目扫描或专项审查。详见 `docs/DEVELOPMENT.md`。
- 单仓库、模块化架构；`main` 稳定、`dev` 开发集成。按独立技术验证、完整业务模块或开发任务从 `dev` 建立临时分支，命名采用 `poc/*`、`feature/*`、`fix/*`、`release/*`、`hotfix/*`；不为每个页面或小功能强制建分支，不提前创建全部分支；在基础系统架构及 `internal/contract/` 公共集成契约冻结后，Omnia 迁移专项（`OM-1`～`OM-5`，分支 `feature/omnia-*`）支持由不同 AI 在独立分支或 `git worktree` 中与基础系统并行开发，最终统一合入 `dev` 并做全量集成回归；多电脑/多 AI 接力同一任务继续使用同一任务分支；Git 分支隔离不得替代业务模块的架构隔离。确认授权后才创建远程仓、push、merge、release。禁止未授权重置、清理、强推、删分支、覆盖既有数据。
- 源码/配置/依赖按版本和 hash 可复现。任何真实凭据、订阅、敏感日志/抓包不得提交。测试前隔离，回退先准备；不将测试成功、实测通过、可发布、已上线混同。
- 66 项主验收沿 TECH §12.5，环境分级见 `docs/POC_VALIDATION_MATRIX.md`（`W`/`V`/`H`/`P`），不改编号或假称 PASS。CI 与局部 `W`/`V` 模拟均不证明物理机或真实宽带通过，缺环境记录阻塞；正式阶段依据洁净 commit/制品 hash 验收。
- **强制功能验收契约（强制，`ENG-D01` / `ENG-D02`）**：严格遵循 `docs/IMPLEMENTATION_ACCEPTANCE_CONTRACT.md` 六级功能成熟度分级（L1 已建立功能骨架 / L2 部分实现 / L3 软件功能闭环 / L4 标准 Debian 集成验证通过 / L5 正式物理机验收通过 / L6 生产验收通过），全部 91 项产品功能与 40 项整改缺陷须在 `docs/PRF_REMEDIATION_PLAN.md` 与 `docs/IMPL_REV_AUDIT.md` 持续更新；**严禁使用字符串存在、配置保存成功、模拟响应、硬编码样例、纯辅助函数单测、历史 PoC 证据、失效 `! cmd` 脚本断言或 CI 绿灯冒充正式产品功能完成或实机/生产验收通过**；高风险操作须具备真实失败注入、恢复与三方状态一致性验证。
- 阶段完成先测试并检查 diff，再更新 CURRENT_PLAN/HANDOFF；有新决定更新 DECISIONS。`SHA256SUMS`（追溯初始导入提交 `1c896eb`）与 `docs/history/*` 作为历史导入基线原样保留、不因日常文档更新而重新生成；`DECISIONS`、`TECHNICAL_SELECTION`、`TECHNICAL_VALIDATION`、`ARCHITECTURE`、`DEVELOPMENT`、`POC_PLAN`、`AGENTS` 等现行文档按规范持续维护。如未推送不得标跨机同步就绪。报告六部分：目标、实际修改、验证、风险/未决、文档/Git、下一步/人工验收。
- 不提前写最终业务代码。换机或新增开发机按 docs/LOCAL_ENV_AUDIT.md 执行只读本地审查。项目设计已确认的内容不重复提问；仅实质性选择、无授权的外部写入和破坏性操作需额外确认。


## 每轮固定汇报及跨电脑接力（强制）
严格按 docs/DEVELOPMENT.md §8，每轮实质性工作结束汇报以下六部分（无内容也写明）：①目标与范围；②实际变更；③测试与验证；④风险/遗留/待确认；⑤文档、Git 与同步状态（跨电脑接力就绪是/否）；⑥下一步与人工验收。不得以“已完成”代替真实测试结果。
**任务命名规范（强制）**：所有汇报、计划、选项提示及文档中提及阶段或任务时，必须**同时写明任务代号与完整中文任务名称**（如 `M3：可选组件管理中心、扩展服务与监控/诊断/日志运维`、`OM-1：Omnia 独立代理组件 Go 核心守护进程与 sing-box 生命周期底座`），不得仅给出孤立代号。
换电脑/AI 前先核对 origin、正确分支、HEAD、远程状态及现有未提交工作，读最新 CURRENT_PLAN/HANDOFF；仅在干净且明确可快进时同步，不覆盖脏工作树或强推。阶段收尾更新接力文档并在已授权范围提交/推送，实际远程确认可获取且无未说明的本地工作才标跨电脑接力就绪。未同步须明确原因，接力就绪不等于发布通过。普通机器盘点不进仓库；共享的是工程要求、项目锁、实际提交、必要验证证据、接力状态与下一任务。
**阶段性接力检查点机制（强制）**：独立子任务完成后应及时建立 Git 提交，不要求等待整个阶段全部完成才保存工程进度；未完成验收的中间提交须明确标记为 `WIP` 并在提交说明与 `HANDOFF.md` 中记录未完成事项及当前测试状态；跨电脑接力必须核实远程分支已同步；正式合入 `dev` 仍必须满足既有全部验收门禁。

# AGENTS.md — Nexvia AI 工程规则

正式项目名 Nexvia；GitHub 仓库 `miozen/nexvia`（`main` 稳定、`dev` 集成），建议 WSL 路径 `~/projects/nexvia`；当前处于 PoC-00C-W 工程基线阶段，仅允许已授权的准备工作，不允许据此自动开始业务代码、更改仓库可见性或实体路由器初始化。

## 每次会话开始
1. 读 docs/CURRENT_PLAN.md、docs/HANDOFF.md、docs/DECISIONS.md、docs/DEVELOPMENT.md、docs/POC_PLAN.md。
2. 读 docs/PRODUCT_REQUIREMENTS.md、docs/ARCHITECTURE.md、docs/TECHNICAL_SELECTION.md，以及任务对应 UI、FEATURE_MAP、AT/TV 验收文档；原型仅作交互参考。
3. 如当前已是 Git 工作树，检查 git branch --show-current、git status --short --branch、git log -5 --oneline、git diff --stat、git diff --cached --stat。未初始化时如实报告，不创建仓库除非任务明确授权。
4. 对照 HANDOFF 与实际状态，保护未提交工作，确认当前阶段。只实施用户当前授权的范围。

## 不可擅改
- Debian Stable amd64 自治底座；独立 Omnia/sing-box TUN 模块，真实接入失败与节点失败区分。D56/D79/D80、基础 DNS/组件 DNS、运行/安装更新独立出站、双栈安全、WAN/ACL、独立回退为已确认边界。
- N3710 先隔离实验后生产，J4125 当前生产不可用于破坏性测试；两台最终同一产品、分别验收。WSL2（`W`）优先开展适用局部验证，标准 Debian 虚拟机（`V`）按需引入，N3710（`H`）不再阻塞全部本地 `W` 前置验证但仍保留为后续实验及生产目标；模拟环境通过不等于物理机或生产验收通过。
- 原 Omnia dev 只读参考，实施时锁 SHA、许可及现行核心，不自动修改原项目或增添代理策略。
- 基础 ISO 离线可完成安装和管理/普通联网；可选组件默认未装；不需要重新刷 ISO进行日常 WSL/SSH 开发。
- 业务需求与架构变更需明确依据和授权；预留不擅自实现，不能用技术便利性绕过安全、取消 IPv6 或要求可选组件常驻。
- 禁止提前安装/擦盘 N3710、切换 J4125、改 WSL/Windows 网络或开公网管理。此后也要按具体阶段授权、控制台/备份/恢复及最小权限执行。

## 实施与质量
- 单仓库、模块化架构；`main` 稳定、`dev` 开发集成。按独立技术验证、完整业务模块或开发任务从 `dev` 建立临时分支，命名采用 `poc/*`、`feature/*`、`fix/*`、`release/*`、`hotfix/*`；不为每个页面或小功能强制建分支，不提前创建全部分支；临时分支经独立测试、CI、审查及验收后按授权合入 `dev` 并做集成回归；多电脑/多 AI 接力同一任务继续使用同一任务分支；Git 分支隔离不得替代业务模块的架构隔离。确认授权后才创建远程仓、push、merge、release。禁止未授权重置、清理、强推、删分支、覆盖既有数据。
- 源码/配置/依赖按版本和 hash 可复现。任何真实凭据、订阅、敏感日志/抓包不得提交。测试前隔离，回退先准备；不将测试成功、实测通过、可发布、已上线混同。
- 66 项主验收沿 TECH §12.5，环境分级见 `docs/POC_VALIDATION_MATRIX.md`（`W`/`V`/`H`/`P`），不改编号或假称 PASS。CI 与局部 `W`/`V` 模拟均不证明物理机或真实宽带通过，缺环境记录阻塞；正式阶段依据洁净 commit/制品 hash 验收。
- 阶段完成先测试并检查 diff，再更新 CURRENT_PLAN/HANDOFF；有新决定更新 DECISIONS。`SHA256SUMS`（追溯初始导入提交 `1c896eb`）与 `docs/history/*` 作为历史导入基线原样保留、不因日常文档更新而重新生成；`DECISIONS`、`TECHNICAL_SELECTION`、`TECHNICAL_VALIDATION`、`ARCHITECTURE`、`DEVELOPMENT`、`POC_PLAN`、`AGENTS` 等现行文档按规范持续维护。如未推送不得标跨机同步就绪。报告六部分：目标、实际修改、验证、风险/未决、文档/Git、下一步/人工验收。
- 不提前写最终业务代码。换机或新增开发机按 docs/LOCAL_ENV_AUDIT.md 执行只读本地审查。项目设计已确认的内容不重复提问；仅实质性选择、无授权的外部写入和破坏性操作需额外确认。


## 每轮固定汇报及跨电脑接力（强制）
严格按 docs/DEVELOPMENT.md §8，每轮实质性工作结束汇报以下六部分（无内容也写明）：①目标与范围；②实际变更；③测试与验证；④风险/遗留/待确认；⑤文档、Git 与同步状态（跨电脑接力就绪是/否）；⑥下一步与人工验收。不得以“已完成”代替真实测试结果。
换电脑/AI 前先核对 origin、正确分支、HEAD、远程状态及现有未提交工作，读最新 CURRENT_PLAN/HANDOFF；仅在干净且明确可快进时同步，不覆盖脏工作树或强推。阶段收尾更新接力文档并在已授权范围提交/推送，实际远程确认可获取且无未说明的本地工作才标跨电脑接力就绪。未同步须明确原因，接力就绪不等于发布通过。普通机器盘点不进仓库；共享的是工程要求、项目锁、实际提交、必要验证证据、接力状态与下一任务。

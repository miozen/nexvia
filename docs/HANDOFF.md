# Nexvia — HANDOFF

日期：2026-12-13
阶段：**`IMPLEMENTATION-REV` 工程蓝图最终收敛完成，M1 正式开发准入就绪（READY）**（当前分支 `feature/m0-blueprint`，等待合入 `dev` 并授权启动 `feature/m1-base-network`）。

## 事实及证据
- **PoC 全量收口基线**：G1～G5 全部 5 组 PoC（`W` + N3710 `V/H`）均已合入 `dev`（`27e164b`，CI `49107825476` `success`），不再重做已完成的全量 PoC。
- **`IMPLEMENTATION-REV` 核心成果（`POC-D25`）**：
  - [IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md)（v2.0）：确立 Debian Stable 官方源优先（沿用官方 `Node.js 20.19.2`）、4 进程特权边界、9 维度 Nexvia ↔ Omnia 公共集成契约（`internal/contract/`）、Omnia Go 全量重写 + Vue 重构与 `nexvia-omnia.deb` 随 ISO 本地仓按需装卸（缓存清理 + J4125 16GB 预算）、`sing-box` 稳定版（推荐）/测试版与在线/离线快照双选及 Nexvia/Omnia/`sing-box` 三方独立生命周期、M1～M5 与并行 `OM-1`～`OM-5`（`feature/omnia-*` + `git worktree`）；
  - [IMPLEMENTATION_TRACEABILITY_MATRIX.md](IMPLEMENTATION_TRACEABILITY_MATRIX.md)：覆盖全部 **91 个产品功能编号**（`OVW-01..09`～`SYS-01..11`）的责任归属、实施阶段与验收标准；
  - 已同步消除 [AGENTS.md](../AGENTS.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[DEVELOPMENT.md](DEVELOPMENT.md)、[DECISIONS.md](DECISIONS.md) 之间的现行文档矛盾，`SHA256SUMS` 与 `docs/history/*` 保持原样。
- **M1 准入结论**：**READY**（前置 PoC、蓝图、集成契约与 91 项追溯均已齐备，尚未编写正式业务代码）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `27e164b`；当前任务分支 `feature/m0-blueprint`（最新提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `feature/m0-blueprint` 合并至 `dev`；
2. 授权切出 `feature/m1-base-network` 正式启动 **M1（基础网络控制面、`nexvia-ctl`/`nexvia-rescue` 与 `internal/contract/` 公共集成契约代码冻结）**。

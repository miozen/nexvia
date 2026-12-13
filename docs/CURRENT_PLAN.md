# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **`IMPLEMENTATION-REV` 工程蓝图最终收敛（v2.0）与全量 91 项产品功能实施追溯矩阵**，**M1 正式开发准入条件已全部满足（READY）**

## 当前任务

已在分支 `feature/m0-blueprint`（基于 `dev` `27e164b`）完成 **`IMPLEMENTATION-REV`（`POC-D25`）**：
1. [IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md)（v2.0）：落实全部 8 项确认调整——Omnia Go 全量重写后端 + Vue 重构前端、9 维度 Nexvia ↔ Omnia 公共集成契约（`internal/contract/`）、`nexvia-omnia.deb` 随 ISO 本地仓提供（默认不装 + 缓存清理 + J4125 16GB 预算）、`sing-box` 稳定版（推荐）/测试版与在线/离线快照双选及三方独立生命周期、M1～M5 主线与并行专项 `OM-1`～`OM-5`（支持 `git worktree` 多 AI 并行）、Debian Stable 官方源优先（沿用 `Node.js 20.19.2`）。
2. [IMPLEMENTATION_TRACEABILITY_MATRIX.md](IMPLEMENTATION_TRACEABILITY_MATRIX.md)：建立 12 大类、全部 **91 个产品功能编号**的逐项责任归属、实施阶段与验收标准追溯矩阵。
3. 同步更新 [AGENTS.md](../AGENTS.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[DEVELOPMENT.md](DEVELOPMENT.md)、[DECISIONS.md](DECISIONS.md) 与 [HANDOFF.md](HANDOFF.md)，消除现行文档矛盾并保留 `SHA256SUMS` 与 `docs/history/*` 历史归档。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07（含 §17 收敛附注）、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`。
- [x] **G1～G5 全部 5 组 PoC（`W` + N3710 `V/H`）均已通过并合入 `dev`（`27e164b`）**。
- [x] **M0 `IMPLEMENTATION-REV` 工程蓝图最终收敛、公共集成契约与 91 项功能追溯矩阵完成（`POC-D25`）**。
- [ ] **待用户授权放行**：将 `feature/m0-blueprint` 合入 `dev`，并切出 `feature/m1-base-network` 正式启动 **M1（基础网络控制面 `nexvia-ctl` + `nexvia-rescue` + `internal/contract/` 冻结）** 研发。

## 精确下一步

1. 等待用户授权将 `feature/m0-blueprint` 合入 `dev`；
2. 切出 `feature/m1-base-network` 正式启动 M1 研发（完成后解锁 `OM-1`～`OM-5` 独立分支/Worktree 并行开发）。未获授权前不自动合并 `dev`、不写正式业务代码。

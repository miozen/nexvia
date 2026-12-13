# Nexvia — CURRENT_PLAN

版本：2026-12-13，**G1～G5 PoC 已正式合入 `dev`（`27e164b`）收口**；已完成 **M0 正式技术选型收敛、工程蓝图与 `Omnia` Debian 独立迁移设计（[IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md)）**，待用户审阅确认后启动 **M1 正式研发**

## 当前任务

1. **`dev` PoC 收口（`27e164b`）**：`poc/g5-delivery-ops` 已合入 `dev`，`G1～G5` 全量 WSL2 集成回归与 `check_docs.py` / `unittest` 全通过。
2. **M0 蓝图定稿（分支 `feature/m0-blueprint`，`POC-D24`）**：
   - 编制 [IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md) v1.0，涵盖：
     - **正式技术选型冻结清单**（全套 G1～G5 实证结论、许可边界与 Debian 13 实机红线）；
     - **单仓库模块化目录结构与 4 进程特权边界**（`nexvia-api` / `nexvia-ctl` / `nexvia-rescue` / 可选 `nexvia-omnia`）；
     - **`miozen/Omnia`（`dev` `78ad0860`，154 文件）OpenWrt → Debian 独立迁移映射方案**；
     - **M1 → M5 分阶段研发路线图与阶段验收标准**。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`。
- [x] **G1～G5 全部 5 组 PoC（`W` + N3710 `V/H`）均已通过并合入 `dev`（`27e164b`）**。
- [x] **M0 正式技术选型冻结、核心工程蓝图与 `Omnia` Debian 独立迁移设计（[IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md)）**。
- [ ] **待用户审阅确认**：批准 `IMPLEMENTATION_BLUEPRINT.md`，授权合并 `feature/m0-blueprint` 至 `dev` 并启动 **M1（`feature/m1-base-network`：基础网络控制面 `nexvia-ctl` + `nexvia-rescue` + 核心领域/存储/IPC/120s 保护）** 正式业务研发。

## 精确下一步

1. 等待用户审阅 [IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md)（重点确认 4 进程结构、`Omnia` Debian 独立移植方式与 M1～M5 顺序）；
2. 获授权后合并 `feature/m0-blueprint` 至 `dev`，切出 `feature/m1-base-network` 正式启动 M1 研发。未获授权前不自动合并 `dev`、不写正式业务代码。

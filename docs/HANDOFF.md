# Nexvia — HANDOFF

日期：2026-12-16
阶段：**已完成 `UI-ALIGN-FINAL`（合入 `dev` `391c01b`）并在独立设计分支 `feature/app-platform-design` 完成 `APP-00：应用扩展架构与现有组件能力专项审查` 与 `APP-01：统一应用开发、部署及接入契约设计`**（设计分支尚未合入 `dev`，未编写 APP 业务代码、未提前进入 `APP-02`、未重建 ISO、未擦除 N3710 或操作 J4125）。

## 本轮完成摘要

1. **`UI-ALIGN-FINAL` 收口与 `dev` 合并**：
   - 核验 `feature/ui-global-alignment`（`530bbcf`）远端 CI 3/3 全绿（`web-build-check`、`go-test-build`、`Minimal Documentation & Baseline Integrity`），确认 `dev` 无非预期远端变更后以 `--no-ff` 合入 `dev`（最终合并 SHA：`391c01b`）并推送至 `origin/dev`，保留原任务分支与完整历史。
   - 合入后在 `dev`（`391c01b`）复验 `scripts/check_docs.py`、`vue-tsc --noEmit`、`vite build` 全部通过，且 `origin/dev` `391c01b` GitHub Actions CI 3/3 全绿。
2. **`APP-00` 现有组件能力专项审查与产品决策同步**：
   - 基于 `dev`（`391c01b`）建立独立设计分支 `feature/app-platform-design`（遵循仓库 `feature/*` 命名规范）。
   - 定向审查 `internal/components/`、`internal/contract/`、`internal/backup/`、`packaging/repo/`、`api/openapi.yaml` 与 `web/src/core/nav.ts`，建立 12 项现有能力与目标架构对照矩阵（见 [APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)）。
   - 已完整阅读并逐项核对 `Nexvia-DISCUSSION-ADDENDUM-2026-12-16.md`，新增 `D87`～`D92`（Nexvia/NexProxy 命名、组件中心软件中心定位、统一应用扩展契约、「应用服务」菜单组织、在线/离线交付与 Docker 离线包红线、硬盘整体真实容量统计口径、安装配置继承与逐页术语精修）。
3. **`APP-01` 统一应用开发及接入契约与四轨道规划**：
   - 编写 [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)（完整覆盖 A～H 八大契约与零核心修改示例应用 `sample-netprobe` 10 项核心验收标准，列明 3 项实质性待决事项与推荐方案）。
   - 编写 [APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)（规划 `APP-00`～`06`、`NexProxy`/`PRF-04`、`INST-01`～`05` 与 `UI-REFINE` 四条独立并行轨道）。
   - 同步更新 [DECISIONS.md](DECISIONS.md)、[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[UI_SPECIFICATION.md](UI_SPECIFICATION.md)、[FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md) 与 [CURRENT_PLAN.md](CURRENT_PLAN.md)。

## 下一步停止点（等待用户审阅与授权）

- **等待用户审阅** [APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)、[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) 与 [APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)，并对 `APP-01` 中 3 项实质性待决事项（签名工具选型、`proxy_webui` 访问模式、`NexProxy` 底层标识符切换时机）拍板确认。
- **审阅通过后待授权动作**：将 `feature/app-platform-design` 合入 `dev`，并按用户授权选择进入 **`APP-02：软件中心与通用组件生命周期`**、**`NexProxy`（原 `PRF-04`）**、**`INST-01`～`05`** 或 **`UI-REFINE`** 轨道。

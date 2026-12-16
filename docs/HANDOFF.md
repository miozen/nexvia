# Nexvia — HANDOFF

日期：2026-12-16
阶段：**进行中：`UI-ALIGN-02：公共组件及全局交互机制统一实施`（断点恢复与 WIP 检查点）**（分支 `feature/ui-global-alignment`，基于 `dev` `6806e7c`；`UI-ALIGN-01` 与 `UI-ALIGN-01-R` 规范收敛已完成，本阶段尚未完成页面接入与浏览器验收，未合入 `dev`、未重建 ISO、未擦除 N3710 或操作 J4125）。

## 已完成检查点摘要

1. **`UI-ALIGN-01` & `UI-ALIGN-01-R`（`D85 / UI-D43`、`D86 / UI-D44`）**：已完成全局规范、28 类公共组件覆盖矩阵、逐页面差异矩阵、91 项独立功能缺口矩阵与整改路线（确认 `UI-ALIGN-02` 后优先执行 `UI-ALIGN-03A：OBJ-08 IP 地址库远程更新及多库管理专项`），并在 `AGENTS.md` / `DEVELOPMENT.md` 补充阶段性接力检查点机制与 `golang:1.26-bookworm` Docker 开发环境说明。
2. **`UI-ALIGN-02` 公共底座（WIP 检查点，已通过 `vue-tsc --noEmit` 与 `scripts/check_docs.py`）**：
   - 后端组件默认显示名：`internal/components/manager.go`、`exec_test.go`（`Omnia`/`PaoPaoDNS`）；
   - 前端底座模块：`web/src/core/{api.ts,time.ts,notify.ts,GlobalToast.vue,confirm.ts,NxIcon.vue,units.ts,composables.ts,tasks.ts,TrialConfirmDialog.vue,ResourceSourceCard.vue}` 及 `web/src/styles/theme.css`。

## 剩余任务（本轮继续执行）

1. **`App.vue` 全局接入**：挂载 `GlobalToast`、统一会话过期处理、未保存配置离开保护、真实后台任务入口与设备时区同步；
2. **5 个代表性业务页面接入**：`OverviewPanel.vue`、`ObjectsPanel.vue`、`BaseRoutingPanel.vue`、`DiagnosticsPanel.vue`、`ComponentsExtPanel.vue`；
3. **软件与浏览器验收**：通过 `golang:1.26-bookworm` Docker 执行 Go 无缓存 `-race` 测试、前端生产构建与零 CDN 检查，并在 `1440×900`、`1280×720`、`390×844` 三视口执行真实浏览器交互验收与截图留证；
4. **收口文档与推送**：更新覆盖矩阵、缺口矩阵、`CURRENT_PLAN.md`、`HANDOFF.md` 并推送当前分支。

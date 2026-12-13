# Nexvia — HANDOFF

日期：2026-12-13
阶段：**并行完成 Omnia 收官阶段 OM-4（Omnia Vue 3 前端重构与 Nexvia 统一导航集成）与 OM-5（Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收）**（分支 `feature/omnia-vue-ui` 与 `feature/omnia-deb-integration`，等待授权合入 `dev` 完成全部 `M1`～`M5` + `OM-1`～`OM-5` 研发收口）。

## 事实及证据
- **M5 + OM-3 合入基线**：`feature/m5-packaging-iso` 与 `feature/omnia-runtime-ops` 已合入 `dev`（`52566b6`）并推送至 `origin/dev`，全部 17 个 Go 包 `-race`、`check_docs.py --mode all`（`links=116`）与 `unittest`（10/10）全绿。
- **OM-4（`feature/omnia-vue-ui`）交付**：`web/src/modules/omnia/{types.ts,OmniaWorkspace.vue,OmniaMount.vue}`，完整覆盖 `PRO-01`～`PRO-09`，通过 `npm run typecheck && npm run build`，零外部 CDN（`OM4_VUE_BUILD_AND_ZERO_CDN: PASS`）。
- **OM-5（`feature/omnia-deb-integration`）交付**：`internal/omnia/integration_test.go` 与 `packaging/omnia/verify_omnia_deb_e2e.sh`，全生命周期 `-race` 与 DEB 本地仓入仓全通（`OM5_DEB_LOCAL_REPO_E2E: PASS`）。
- **N3710 Debian 13.8 联合实机校验**：`OM4_OM5_N3710_E2E: PASS`（`nexvia-api` 托管离线 SPA 通过、DEB 解包 `nexvia-omnia 0.3.0-om3` 经真实 `sing-box v1.15.0-beta.1 check` 通过、`MGMT invariance: True`）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `52566b6`；并行任务分支 `feature/omnia-vue-ui` 与 `feature/omnia-deb-integration`（最新提交与远程 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `feature/omnia-vue-ui` 与 `feature/omnia-deb-integration` 合并至 `dev` 完成 `M1`～`M5` + `OM-1`～`OM-5` 全量研发收口；
2. 收口后由用户决定后续节奏（切出 `release/v1.0.0-rc1` 发布候选或安排 N3710 隔离实机装机验收；J4125 生产机保持不动）。

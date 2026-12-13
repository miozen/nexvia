# Nexvia — CURRENT_PLAN

版本：2026-12-13，已将 **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收** 与 **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）** 合入 `dev`（`52566b6`），并通过独立分支与 `git worktree` 并行完成最后两项研发阶段：**OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成**（`feature/omnia-vue-ui`）与 **OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收**（`feature/omnia-deb-integration`），双分支均通过本地自动化校验与 N3710 Debian 13.8 实机联合端到端验收。

## 当前任务（Omnia 收官双线均已完成，`OM5-D01`）

1. **OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成**（分支 `feature/omnia-vue-ui`）：
   - `web/src/modules/omnia/{types.ts,OmniaWorkspace.vue,OmniaMount.vue}`：完整实现 `PRO-01`～`PRO-09` 六标签业务视图（`sing-box` 稳定版[推荐]/测试版与 ISO 离线快照/官方在线源双选、纯 Go 原生订阅转换、Profile/RuleSet、内部 DNS 隔离、`D56/D79` 故障诊断、脱敏通知与 `D75` 独立备份），未安装 Omnia 时不影响基础系统页面，通过 `vue-tsc` + `vite build` 且零外部 CDN。
2. **OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收**（分支 `feature/omnia-deb-integration`）：
   - `internal/omnia/integration_test.go`：全生命周期 Contract v1.0.0 `-race` 集成回归；
   - `packaging/omnia/verify_omnia_deb_e2e.sh`：自动构建 `nexvia-base` + `nexvia-omnia` 离线 DEB、本地组件仓入仓与 `SHA256SUMS` 校验、基础包不含 Omnia 依赖校验及解包运行验证（`OM5_DEB_LOCAL_REPO_E2E: PASS`）。
3. **N3710 Debian 13.8 实机联合端到端校验**：实测 `nexvia-api` 托管含 `OmniaWorkspace` 的零 CDN 离线 SPA，以及从 `nexvia-omnia_0.3.0_amd64.deb` 直接解包运行的 `nexvia-omnia 0.3.0-om3` 经真实 `sing-box v1.15.0-beta.1 check` 通过（`OM4_OM5_N3710_E2E: PASS`，`MGMT invariance: True`）。

## 状态

- [x] G1～G5 PoC（`27e164b`）、M0～M5 基础系统全量阶段与 OM-1～OM-3 已合入 `dev`（`52566b6`）。
- [x] **OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成**（`feature/omnia-vue-ui`）与 **OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收**（`feature/omnia-deb-integration`）双线交付并通过 N3710 实机校验。
- [ ] **待用户授权放行**：将 `feature/omnia-vue-ui` 与 `feature/omnia-deb-integration` 合入 `dev` 完成全部 `M1`～`M5` + `OM-1`～`OM-5` 研发集成收口，并按需规划下一阶段（如发布候选 `release/v1.0.0-rc1` 或 N3710 实机装机验收窗口）。

## 精确下一步

1. 等待用户授权将 `feature/omnia-vue-ui` 与 `feature/omnia-deb-integration` 合入 `dev` 并执行全量 Go + Web + 文档 + DEB 集成回归；
2. 全部研发分支收口至 `dev` 后，按用户授权决定是否切出发布候选分支（如 `release/v1.0.0-rc1`）或安排 N3710 独立实机装机与双机交付验收。

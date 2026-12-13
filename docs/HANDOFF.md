# Nexvia — HANDOFF

日期：2026-12-13
阶段：**全部研发阶段（M1～M5 基础系统 + OM-1～OM-5 Omnia 独立代理组件）已完成并全量合入 `dev` 收口**。

## 事实及证据
- **全量集成回归（`dev`）**：
  - `go test -race -count=1 ./internal/... ./cmd/...`：全部 17 个 Go 包 PASS（零竞态）；
  - `web/` `npm run typecheck && npm run build`：通过（含 OM-4 `OmniaWorkspace`，零外部 CDN）；
  - `bash packaging/omnia/verify_omnia_deb_e2e.sh`：构建 `nexvia-base_0.5.0_amd64.deb`（`5.6M`，内嵌最新离线 SPA）与 `nexvia-omnia_0.3.0_amd64.deb`（`2.9M`），本地仓 `SHA256SUMS` 与基础包零 Omnia 依赖校验通过（`OM5_DEB_LOCAL_REPO_E2E: PASS`）；
  - `scripts/check_docs.py`（`baseline`/`current`/`all`）与 `unittest`（10/10）：PASS。
- **N3710 Debian 13.8 实机验证**：G1～G5 PoC、M1～M5 与 OM-1～OM-5 全部实机联调均已 PASS（`MGMT invariance: True`，`enp4s0` 未受任何影响）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` 已合入全部 `M1`～`M5` 与 `OM-1`～`OM-5` 并完成推送（最终提交与远程 CI 状态见本轮汇报）。

## 当前阻塞及下一步
- 研发实现阶段已全面收口，等待用户决定后续节奏（切出 `release/v1.0.0-rc1` 发布候选，或安排 N3710 隔离实机装机与双机交付验收；J4125 生产机保持不动）。

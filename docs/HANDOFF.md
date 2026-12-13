# Nexvia — HANDOFF

日期：2026-12-13
阶段：**M2 平台 Web 网关、OpenAPI 3.1 与 Vue 3 离线 SPA 交付完成并通过 N3710 非特权实机联调**（分支 `feature/m2-platform-web`，等待授权合入 `dev` 并推进 M3 / 并行 `OM-1`）。

## 事实及证据
- **M1 合入基线**：`feature/m1-base-network` 已合入 `dev`（`1636fbd`）。
- **M2 核心交付（`M2-D01`）**：
  - `internal/auth/`（`Argon2id`、3 固定角色、最后超管保护、限频、`readonly` 遮蔽、脱敏审计）、`api/openapi.yaml`（OpenAPI 3.1.1）、`cmd/nexvia-api/`（`6.9M` 静态二进制，SHA256 `c423e66f...`）；`go test -race -v ./internal/... ./cmd/...` 全部通过；
  - `web/`（Vue 3 + TypeScript + Vite + Element Plus，含 12 大类 91 项标准中文导航与 `web/src/modules/omnia/OmniaMount.vue`）；`vue-tsc --noEmit`、`vite build` 及零外链 CDN 扫描全部通过；
  - `.github/workflows/go-ci.yml` 已升级为 Go + Web 双任务 CI（`go-test-build` + `web-build-check`）；
  - N3710 Debian 13.8 非特权实机联调通过：`nexvia-api` + `web/dist/` + `nexvia-ctl` UDS 全链路验证登录/CSRF/概览/Omnia 未安装契约/配置提交（`M2_N3710_E2E: PASS`，`MGMT invariance: True`）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `1636fbd`；当前任务分支 `feature/m2-platform-web`（最新提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `feature/m2-platform-web` 合入 `dev`；
2. 授权推进 **M3（`feature/m3-components-ops`）** 与/或并行启动 **`OM-1`（`feature/omnia-core-contract`）**。

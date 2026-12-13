# Nexvia — HANDOFF

日期：2026-12-13
阶段：**M1 基础网络控制面与公共集成契约 v1.0.0 冻结完成并通过 N3710 实机验证**（分支 `feature/m1-base-network`，等待授权合入 `dev` 并推进 M2 / 并行 `OM-1`）。

## 事实及证据
- **M0 合入基线**：`feature/m0-blueprint` 已合并至 `dev`（`405b829`，CI `49110509772` `success`）。
- **M1 核心交付（`M1-D01`）**：
  - 根目录 Go 模块 `github.com/miozen/nexvia`（`modernc.org/sqlite v1.64.0` + `golang.org/x/sys v0.51.0`，全套 `BSD-3-Clause`）；
  - `internal/contract/`（v1.0.0 冻结，解锁 `OM-1`～`OM-5` 并行开发）、`internal/{domain,store,ipc,tx,adapter}`、`cmd/{nexvia-ctl,nexvia-rescue}` 与 `.github/workflows/go-ci.yml`；
  - `go test -race -v ./internal/... ./cmd/...` 全部 6 个内部包通过、零竞态；静态构建 `nexvia-ctl`（`7.7M`，SHA256 `040038e8...`）与 `nexvia-rescue`（`6.8M`，SHA256 `0f0fa19f...`）均为 `not a dynamic executable`；
  - N3710 Debian 13.8 实机端到端实测通过：真实 UDS `SO_PEERCRED`、SQLite WAL + `last_good.json`、`nft -c -f`、`unbound-checkconf`、`dnsmasq --test` 与 `systemd-run AccuracySec=1s` 抗 `nexvia-ctl SIGKILL` 自动回退（`MGMT invariance: True`）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `405b829`；当前任务分支 `feature/m1-base-network`（最新提交与双 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `feature/m1-base-network` 合入 `dev`；
2. 授权启动 **M2（`feature/m2-platform-web`：`nexvia-api` + OpenAPI 3.1 + RBAC/CSRF + Vue 3 前端）**，同时 `internal/contract/` v1.0.0 已冻结可随时并行启动 **`OM-1`（`feature/omnia-core-contract`）**。

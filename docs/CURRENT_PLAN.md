# Nexvia — CURRENT_PLAN

版本：2026-12-13，已将 **M4：系统升级回退、`age` 加密备份/恶意归档防护/跨机恢复与离线控制台救援** 与 **OM-2：Omnia Go 原生订阅转换引擎（`convert/`）与节点管理重写** 合入 `dev`（`32c5eba`），并通过独立分支与 `git worktree` 并行完成 **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收**（`feature/m5-packaging-iso`）与 **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）**（`feature/omnia-runtime-ops`），双分支均通过本地 `go test -race` 与 N3710 Debian 13.8 实机联合端到端校验。

## 当前任务（并行双线均已完成，`M5-D01`）

1. **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收**（分支 `feature/m5-packaging-iso`）：
   - `internal/packaging`：校验 `amd64` DEB 元数据、本地组件仓完整性、J4125 16GB SSD 空间预算（`<= 2 GiB`）、基础系统严禁依赖可选组件及 `N3710 + J4125` 双机独立验收要求；
   - `packaging/deb/build_debs.sh` 与 `packaging/repo/build_local_repo.sh`：构建真实 `nexvia-base_0.5.0_amd64.deb`（`5.6M`）、独立可选 `nexvia-omnia_0.3.0_amd64.deb`（`2.9M`）与离线 `/opt/nexvia-repo` 本地组件仓（`Packages`/`Packages.gz`/`SHA256SUMS`/`repo-manifest.json`，总计 `8.4M`）；
   - `packaging/iso/{preseed-nexvia.cfg,build_iso_recipe.sh}`：Debian 13（`trixie`）amd64 离线定制 ISO 配方，基础系统离线可装、可选组件随仓提供但默认不装。
2. **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）**（分支 `feature/omnia-runtime-ops`）：
   - `internal/omnia/runtime`：多 Profile 管理（`x_rule` 保留、内部 DNS 与 `route.default_domain_resolver` 注入、预检失败保留原活动 Profile）、RuleSet 快照管理器（坏包/错摘要拦截并保留 last-good）、`D56/D79` 故障诊断（区分 `TUN_HEALTHY_NODES_DEAD` / `TUN_UNAVAILABLE` / 真实基座访问故障）、告警去重与敏感凭据脱敏；
   - `internal/omnia/daemon.go`（`nexvia-omnia 0.3.0-om3`，`7.6M` 静态）：接入 `profile_save`、`profile_activate`、`ruleset_sync`、`diagnostics`、`notify_test` UDS 动作。
3. **N3710 Debian 13.8 实机联合端到端校验**：两枚真实 DEB 在 Debian 13.8 通过 `sha256sum -c`、`dpkg-deb --info` 与无侵扰解包执行；`nexvia-omnia 0.3.0-om3` 经真实 `sing-box v1.15.0-beta.1 check` 与故障诊断/脱敏验证全部通过（`M5_OM3_N3710_E2E: PASS`，`MGMT invariance: True`）。

## 状态

- [x] G1～G5 PoC（`27e164b`）、M0～M4 基础系统全量阶段及 OM-1～OM-2 已合入 `dev`（`32c5eba`）。
- [x] **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收**（`feature/m5-packaging-iso`）与 **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）**（`feature/omnia-runtime-ops`）双线交付并通过 N3710 实机校验。
- [ ] **待用户授权放行**：将 `feature/m5-packaging-iso` 与 `feature/omnia-runtime-ops` 合入 `dev` 并做全量集成回归，随后推进 Omnia 专项收官阶段：**OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成** 与 **OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收**。

## 精确下一步

1. 等待用户授权将 `feature/m5-packaging-iso` 与 `feature/omnia-runtime-ops` 合入 `dev` 并执行全量集成回归；
2. 授权并行启动 **OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成**（`feature/omnia-vue-ui`）与 **OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收**（`feature/omnia-deb-integration`）。

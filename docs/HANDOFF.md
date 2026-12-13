# Nexvia — HANDOFF

日期：2026-12-13
阶段：**并行完成 M5（DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收）与 OM-3（Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份））**（分支 `feature/m5-packaging-iso` 与 `feature/omnia-runtime-ops`，等待授权合入 `dev` 并推进 OM-4 + OM-5 收官）。

## 事实及证据
- **M4 + OM-2 合入基线**：`feature/m4-upgrade-rescue` 与 `feature/omnia-convert-engine` 已合入 `dev`（`32c5eba`）并推送至 `origin/dev`，全部 15 个 Go 包 `-race`、`check_docs.py --mode all`（`links=116`）与 `unittest`（10/10）全绿。
- **M5（`feature/m5-packaging-iso`）交付**：`internal/packaging`、`packaging/deb/build_debs.sh`、`packaging/repo/build_local_repo.sh`、`packaging/iso/{preseed-nexvia.cfg,build_iso_recipe.sh}`；实际构建 `nexvia-base_0.5.0_amd64.deb`（`5.6M`）与 `nexvia-omnia_0.3.0_amd64.deb`（`2.9M`）及离线本地仓（总计 `8.4M`）。
- **OM-3（`feature/omnia-runtime-ops`）交付**：`internal/omnia/runtime/`（Profile/RuleSet/内部 DNS/故障诊断/通知脱敏）与 `nexvia-omnia 0.3.0-om3`（`7.6M` 静态），`go test -race` 全绿。
- **N3710 Debian 13.8 联合实机校验**：`M5_OM3_N3710_E2E: PASS`（两枚 DEB `sha256sum` 与 `dpkg-deb` 校验及解包运行通过、`nexvia-omnia 0.3.0-om3` 经真实 `sing-box v1.15.0-beta.1 check` 通过、`MGMT invariance: True`）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `32c5eba`；并行任务分支 `feature/m5-packaging-iso` 与 `feature/omnia-runtime-ops`（最新提交与远程 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `feature/m5-packaging-iso` 与 `feature/omnia-runtime-ops` 合并至 `dev` 并做集成回归；
2. 授权并行启动 **OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成**（`feature/omnia-vue-ui`）与 **OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收**（`feature/omnia-deb-integration`）。

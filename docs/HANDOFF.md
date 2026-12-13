# Nexvia — HANDOFF

日期：2026-12-13
阶段：**并行完成 M3（可选组件管理中心、扩展服务与监控/诊断/日志运维）与 OM-1（Omnia 独立代理组件 Go 核心守护进程与 `sing-box` 生命周期底座）**（分支 `feature/m3-components-ops` 与 `feature/omnia-core-contract`，等待授权合入 `dev` 并并行推进 M4 + OM-2）。

## 事实及证据
- **M2 合入基线**：`feature/m2-platform-web` 已合入 `dev`（`69999ff`，双 CI `49113934191` / `49113934181` `success`）。
- **M3（`feature/m3-components-ops`）交付**：`internal/components`、`internal/ops`、`cmd/nexvia-api`（`0.3.0-m3`，`6.9M` 静态，SHA256 `62a45126...`），`go test -race` 全绿；并已将“任务代号+完整中文任务名称”强制规则写入 [AGENTS.md](../AGENTS.md) 与 [DEVELOPMENT.md](DEVELOPMENT.md)。
- **OM-1（`feature/omnia-core-contract`）交付**：独立无 OpenWrt 依赖二进制 `cmd/nexvia-omnia`（`0.1.0-om1`，`7.5M` 纯静态，SHA256 `2d55c85f...`）与 `internal/omnia`（独立存储、`D75` 备份、UDS 契约、`sing-box` 稳定版[推荐]/测试版与在线/离线快照双选、`x_rule` 保留与 `sing-box check`），`go test -race` 全绿。
- **N3710 Debian 13.8 联合实机校验**：`M3_OM1_N3710_E2E: PASS`（6 个可选组件默认未装、IPv6 子网计算、真实 `sing-box v1.15.0-beta.1 check` 通过、`D75` 独立备份生成，`MGMT invariance: True`）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `69999ff`；并行任务分支 `feature/m3-components-ops` 与 `feature/omnia-core-contract`（最新提交与各自远程 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `feature/m3-components-ops` 与 `feature/omnia-core-contract` 合并至 `dev` 并做集成回归；
2. 授权并行启动 **M4：系统升级回退、`age` 加密备份/跨机恢复与离线控制台救援**（`feature/m4-upgrade-rescue`）与 **OM-2：Omnia Go 订阅转换引擎与节点管理重写**（`feature/omnia-convert-engine`）。

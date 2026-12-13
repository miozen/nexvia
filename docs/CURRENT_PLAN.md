# Nexvia — CURRENT_PLAN

版本：2026-12-13，已通过独立分支与 `git worktree` 并行完成 **M3：可选组件管理中心、扩展服务与监控/诊断/日志运维**（`feature/m3-components-ops`）与 **OM-1：Omnia 独立代理组件 Go 核心守护进程与 `sing-box` 生命周期底座**（`feature/omnia-core-contract`），并通过本地 `go test -race` 与 N3710 实机联合端到端校验

## 当前任务（并行双线均已完成，`M3-D01`）

1. **M3：可选组件管理中心、扩展服务与监控/诊断/日志运维**（分支 `feature/m3-components-ops`）：
   - 实现 `internal/components`（6 个可选组件默认未装、J4125 16GB 空间守卫、缓存自动清理、运行/更新双出站零降级、CGNAT 识别）、`internal/ops`（64 位计数防负值、有限抓包、双栈子网计算、256 MiB 日志预算、告警去重脱敏、任务互斥）并接入 `nexvia-api 0.3.0-m3`；
   - 落地用户强制规范至 [AGENTS.md](../AGENTS.md) 与 [DEVELOPMENT.md](DEVELOPMENT.md)：所有任务引用须同时写明任务代号与完整中文任务名称。
2. **OM-1：Omnia 独立代理组件 Go 核心守护进程与 `sing-box` 生命周期底座**（分支 `feature/omnia-core-contract`）：
   - 实现独立二进制 `cmd/nexvia-omnia`（`0.1.0-om1`，`7.5M` 纯静态无 OpenWrt 依赖）与 `internal/omnia`（`/var/lib/nexvia-omnia/` 独立存储、`D75` 独立备份、`/run/nexvia/omnia.sock` UDS 契约服务端、`sing-box` 稳定版[推荐]/测试版与官方在线/ISO 离线快照双选及真实 `sing-box check` 预检）。
3. **N3710 实机联合端到端校验**：实测 `nexvia-api 0.3.0-m3` + `nexvia-omnia 0.1.0-om1` + 真实 `sing-box v1.15.0-beta.1` 全链路通过（`M3_OM1_N3710_E2E: PASS`，`MGMT invariance: True`）。

## 状态

- [x] G1～G5 PoC（`27e164b`）、M0 工程蓝图（`405b829`）、M1 基础网络控制面（`1636fbd`）、M2 平台 Web 网关与 Vue 3 离线 SPA（`69999ff`）均已合入 `dev`。
- [x] **M3：可选组件管理中心、扩展服务与监控/诊断/日志运维**（`feature/m3-components-ops`）与 **OM-1：Omnia 独立代理组件 Go 核心守护进程与 `sing-box` 生命周期底座**（`feature/omnia-core-contract`）双线交付并通过 N3710 实机校验。
- [ ] **待用户授权放行**：将 `feature/m3-components-ops` 与 `feature/omnia-core-contract` 依次合入 `dev` 并做集成回归，随后并行推进 **M4：系统升级回退、`age` 加密备份/跨机恢复与离线控制台救援** + **OM-2：Omnia Go 订阅转换引擎（`convert/`）与节点管理重写**。

## 精确下一步

1. 等待用户授权将 `feature/m3-components-ops` 与 `feature/omnia-core-contract` 合入 `dev` 并执行全量集成回归；
2. 授权并行启动 **M4：系统升级回退、`age` 加密备份/跨机恢复与离线控制台救援**（`feature/m4-upgrade-rescue`）与 **OM-2：Omnia Go 订阅转换引擎与节点管理重写**（`feature/omnia-convert-engine`）。

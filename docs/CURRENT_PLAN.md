# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **M1（`feature/m1-base-network`：基础网络控制面 `nexvia-ctl` + `nexvia-rescue` + `internal/contract/` v1.0.0 冻结）** 并通过 `go test -race` 与 N3710 Debian 13.8 实机端到端校验，待授权合入 `dev` 后推进 **M2** 并解锁 **`OM-1`～`OM-5`** 并行开发

## 当前任务

已在分支 `feature/m1-base-network`（基于 `dev` `405b829`）完成 M1 核心实现（`M1-D01`）：
1. **公共集成契约冻结（`internal/contract/` v1.0.0）**：强类型 Go 接口、D56/D79 故障判定、方案 A `ns_proxy` 交接、零 NAT66、三方（Nexvia/Omnia/`sing-box`）生命周期兼容检查与单测，正式解锁 `OM-1`～`OM-5` 独立分支 / `git worktree` 并行研发。
2. **核心领域、存储、IPC、事务与 Debian 13 渲染层**：实现 `internal/{domain,store,ipc,tx,adapter}`，涵盖网段冲突/防锁死/引用保护、SQLite WAL (`synchronous=FULL`) 乐观锁/幂等/`VACUUM INTO`、独立 `fsync+rename` `last_good` 制品、UDS `SO_PEERCRED` + 白名单 + 日志脱敏、跨资源局部回退与 120s 单调计时协调，以及 `systemd-networkd` / `nftables` / `unbound` (`/etc/unbound/`) / `dnsmasq` 确定性配置渲染。
3. **静态双二进制与 N3710 实机校验**：`cmd/nexvia-ctl`（`7.7M`）与 `cmd/nexvia-rescue`（`6.8M`）均为 `CGO_ENABLED=0` 静态 amd64 二进制；在 N3710 实机完成真实 UDS `SO_PEERCRED`、`nft -c -f`、`unbound-checkconf`、`dnsmasq --test` 与 `systemd-run AccuracySec=1s` 抗 `nexvia-ctl SIGKILL` 独立回退（`MGMT invariance: True`）。

## 状态

- [x] G1～G5 全部 PoC 收口（`dev` `27e164b`）及 M0 `IMPLEMENTATION-REV` v2.0 蓝图合入 `dev`（`405b829`）。
- [x] **M1（`feature/m1-base-network`）：`internal/contract/` v1.0.0 冻结、`internal/{domain,store,ipc,tx,adapter}`、`cmd/{nexvia-ctl,nexvia-rescue}`、Go CI 与 N3710 实机端到端验证通过（`M1-D01`）**。
- [ ] **待用户授权放行**：将 `feature/m1-base-network` 合入 `dev`，并按需启动 **M2（`feature/m2-platform-web`：`nexvia-api` + Vue 3 统一框架与核心业务页）** 与/或并行启动 **`OM-1`（`feature/omnia-core-contract`）**。

## 精确下一步

1. 等待用户授权将 `feature/m1-base-network` 合入 `dev`；
2. 切出 `feature/m2-platform-web` 推进 M2（同步可按需在独立分支/Worktree 并行启动 `OM-1`）。未获授权前不自动合并 `dev`。

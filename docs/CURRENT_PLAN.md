# Nexvia — CURRENT_PLAN

版本：2026-12-12，PoC-01B-W（分支 `poc/g1-network`）全部 G1 `W` 子项及 G2 必要前置 `W` 验证完成，等待独立审查与合并 `dev` 授权；不自动初始化物理机

## 当前任务

已在任务分支 `poc/g1-network`（基于 PoC-01A 审查基线 `2710590`）完成 **PoC-01B-W**：
1. 修正 PoC-01A 独立审查意见（负向用例补齐正向对照、VLAN 同域广播接收对照、宿主机不变性纳入实验失败判定、`Run ID` 历史证据保留不覆盖、`T01-09` 区分 L3 口 Hairpin `PASS` 与桥接 Hairpin `BLOCKED` 而标为 `PARTIAL`）；
2. 完成 G1 剩余 `W` 子项（`T01-04` 静态/DHCP 切换与 MSS clamping、`T01-05` 底层光猫接口访问与冲突检测、`T01-07` 静态 IPv6/RA 转发与单族故障双向隔离、`T01-10` 规则预检与快照回滚）及 G2 前置（`T01-08` 双 WAN `fwmark`/严格不越权/主备切换、`T01-11` 万级双栈 `interval set` 原子替换与故障保底），**12 项（5 `W-PASS` + 7 `PARTIAL`）共 42 用例（41 `PASS` + 1 `BLOCKED`）连续两次通过并完成 `SIGTERM` 清理校验**，证据见 `evidence/poc-01/INDEX.md`；
3. 收敛后续必须在标准 Debian 环境验证的 7 项任务清单（`systemd-networkd`、`PPPoE`、`DHCPv6-PD`、默认 LAN 桥接、`br_netfilter` 与桥接 Hairpin NAT、Docker 安装前后网络行为对照、开机自治及故障恢复），明确后续优先由 N3710 裸机承担适用 `V`/`H` 验证，不默认额外创建虚拟机。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；保留未决与未测试边界。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W：仓库基线、基线分离 CI、分支规范（`POC-D11`）、66 项 `W/V/H/P` 分级（`POC-D12`）与 WSL2 能力探测完成。
- [x] PoC-01A & PoC-01B-W（`poc/g1-network`）：环境去重修正（`POC-D13`）、WSL2 G1 全量 `W` 子项（5 `W-PASS` + 5 `PARTIAL`）与 G2 前置 2 项（`PARTIAL`）共 12 项 42 用例（41 `PASS` + 1 `BLOCKED`）通过、重复运行及 `SIGTERM` 清理验证通过、宿主机关键网络状态未变化（`POC-D14`）。
- [ ] `poc/g1-network` 独立审查及授权合并回 `dev`（本轮完成后停止，等待审查与合并授权）。
- [ ] 仓库可见性最终确认：当前远端 `miozen/nexvia` 仍为 Public（`private: false`），待用户确认保持或改回 Private。
- [ ] 下一阶段建议（待授权后推进）：**PoC-00C-H（N3710 隔离实验机安装/控制台与硬件基线准备）** 及 **PoC-01V/H（N3710 Debian 13 基础网络实机验证）**，优先完成已收敛的 7 项标准 Debian 验证（含 `br_netfilter` 关闭与 Docker 安装前后对照、PPPoE 与 DHCPv6-PD），完成 G1 整门关闭后再进入正式 G2。
- [ ] J4125 生产设备保持不动；其余 54 项 `NOT RUN`，已测 12 项均未完成 `V`/`H`/`P` 闭环，不得视为全项 PASS。

## 精确下一步

等待用户对 `poc/g1-network` 进行独立审查并决定：
1. 是否授权将 `poc/g1-network` 合并回 `dev` 并执行集成回归（同时确认仓库 Public/Private 可见性）；
2. 是否授权启动下一阶段 **PoC-00C-H（N3710 隔离准备与 Debian 13 安装）**，随后直接在 N3710 上执行 7 项标准 Debian / `H` 级 G1 验证闭环；在未获明确授权前，不合并 `dev`、不擦盘或初始化物理机、不编写正式业务代码。

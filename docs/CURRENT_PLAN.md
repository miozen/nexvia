# Nexvia — CURRENT_PLAN

版本：2026-12-12，PoC-01A（分支 `poc/g1-network`）首批 G1 `W` 子项验证完成，等待独立审查与合并授权；不自动合入 `dev`

## 当前任务

已在任务分支 `poc/g1-network`（基于 `dev` `4bc5bc2`）完成 **PoC-01A**：
1. 修正 [POC_VALIDATION_MATRIX.md](POC_VALIDATION_MATRIX.md) 环境分级过度约束（标准 Debian 实机可承担适用 `V` 级验证、非硬件依赖项不强制双机逐项重复，保留双设备兼容与生产验收）；
2. 为临时分支（`poc/*`、`feature/*`、`fix/*`、`release/*`、`hotfix/*`）启用 `.github/workflows/docs-check.yml` CI；
3. 建立可重复、默认安全拒绝、支持异常退出清理的无特权 `unshare -Ur`/`unshare -n` 实验套件（`poc/g1/`），完成 `T01-01`、`T03-01`、`T01-06`、`T01-02`、`T01-03`、`T01-09` 共 6 项 `W` 子项真实报文验证（23/23 用例通过）并输出脱敏证据（`evidence/poc-01/`）。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；保留未决与未测试边界。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W：仓库基线、基线分离 CI、分支规范（`POC-D11`）、66 项 `W/V/H/P` 分级（`POC-D12`）与 WSL2 能力探测完成。
- [x] PoC-01A（`poc/g1-network`）：环境分级去重修正（`POC-D13`）、`T01-01/02/03/06/09` 与 `T03-01` 的 `W` 隔离实包验证全部 `W-PASS`（23/23 用例）、重复运行及 `SIGTERM` 清理验证通过、宿主机关键网络状态保持不变。
- [ ] `poc/g1-network` 独立审查及授权合并回 `dev`（本轮完成后停止，等待审查）。
- [ ] 仓库可见性最终确认：当前远端 `miozen/nexvia` 仍为 Public（`private: false`），待用户确认保持或改回 Private。
- [ ] 下一批建议验证任务（PoC-01B，待授权）：
  - 若继续在同一任务分支 `poc/g1-network`（或新授权批）推进 `W` 级预演：覆盖 G1 剩余 `W` 子项（`T01-04` 静态/DHCP 切换与 MSS clamping、`T01-05` 底层光猫接口访问与路由冲突、`T01-07` 静态 IPv6/RA 转发与单族故障隔离、`T01-10` 规则快照回退演练）及 G2 `W` 前置（`T01-08` 双 WAN `fwmark` 严格表、`T01-11` CN 双栈 `interval set` 原子加载）；
  - 或在授权进入标准 Debian 环境（`V` VM 或 `PoC-00C-H` 授权的 N3710 Debian 13 实机）后，优先复测 `systemd-networkd` + `pppd`、DHCPv6-PD 及 `br_netfilter`（`bridge-nf-call-iptables=0`）与桥接 Hairpin NAT 共存。
- [ ] PoC-00C-H（N3710 实机准备，暂缓待授权）与 J4125 生产设备（保持不动）。
- [ ] PoC-01～05：其余 60 项均未执行，已测 6 项仅完成 `W` 子项，完整通过仍须 `V`/`H`/`P` 闭环。

## 精确下一步

等待用户对 `poc/g1-network` 进行独立审查并决定：
1. 是否授权将 `poc/g1-network` 合并回 `dev` 并做集成回归（同时确认仓库 Public/Private 可见性）；
2. 下一轮是否继续开展 **PoC-01B**（其余 G1/G2 `W` 子项或授权开启标准 Debian `V` / N3710 `PoC-00C-H` 验证）。在未获授权前，不自动合并 `dev`、不进入 G2/物理机操作、不编写正式业务代码。

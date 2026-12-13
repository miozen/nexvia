# Nexvia — HANDOFF

日期：2026-12-13
阶段：**PoC-02 G2 阶段（`W` + N3710 Debian 13.8 `V/H`）全部实测通过**（分支 `poc/g2-tproxy`，等待合入 `dev` 及进入 G3 授权）。

## 事实及证据
- **用户关键确认（`POC-D18`）**：`miozen/nexvia` 保持 `public`；`miozen/Omnia` 归属用户本人（后续专题讨论 OpenWrt→Debian 独立迁移方案，当前原仓只读不改）；测试焦点采用 `SagerNet/sing-box v1.15.0-beta.1`（`go1.27.5 CGO=disabled`，`Tags` 不含 `with_gvisor`；tar SHA256 `de79d0b54d1e633072b97500d914ee22917cbe5cd328b01a1d2a74dc6cc1d686`，bin SHA256 `25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645`）。
- **WSL2 `W` 隔离证据（[latest.md](../evidence/poc-02/latest.md)）**：`POC02-W-20261213T014138Z`（`v1.15.0-beta.1`；`v1.14.9` 留档于 `POC02-W-20261213T013114Z`），`T02-01`～`09`、`T02-12` 10 项 22 用例命中（9 `W-PASS` + 1 `PARTIAL` `T02-08`，宿主不变性 `True`）。
- **N3710 `PoC-02V/H` 实机联合证据（[poc-02vh.md](../evidence/poc-02/poc-02vh.md)）**：
  - `POC02-VH-20261213T020517Z`（`enp1s0↔enp2s0` 真铜缆、`6.12.117+deb13-amd64`）：`VH-G2-01`～`06` **全部 6 组 8/8 用例 `PASS`，`MGMT invariance: True`**；
  - 核心实证：Debian 13 `nft_fib_inet` 原生可用且 `sing-box` 无告警；`systemd-networkd` `[RoutingPolicyRule] FirewallMark=` 重启保留；Docker 开启并设 `bridge-nf-call-iptables=0` 下闭环 **`T02-08` 桥接 Hairpin（`peer=10.20.10.1`）与入站 `ct mark` 零入 TUN**；`/56` PD 方案 A 原生 GUA（`2001:db8:5600:ff::2`）零 NAT66；10k+4k CIDR 原子加载 `200.14ms`（`9,756 KiB`）、实线 16 MiB 直连 `103.6 Mbps` vs 方案 A `105.8 Mbps`；真实 `pppd` PPPoE（MTU 1492）下 PMTU、即时 ACL 与 D56/D79 故障语义成立。
  - N3710 实验后只读核查确认：`ip netns` 清空、`enp4s0` `UP`（`10.10.10.107/24`）、`ip_forward=0`、`bridge-nf-call-iptables=1` 全量复原。
- **剩余边界**：真实宽带/单 `/64`/多终端（`P`）、无外网冷重启、J4125（i226 / 16GB）双机验证以及 G3～G5 全部剩余项待测；未写产品业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `2198df2`；`poc/g1-network` = `a67056a`；当前任务分支 `poc/g2-tproxy`（最新提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `poc/g2-tproxy` 合并至 `dev` 并做集成回归；
2. 授权启动 **G3（PoC-03：DNS 与独立组件隔离，分支 `poc/g3-dns-components`）**。

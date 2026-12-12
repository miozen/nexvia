# Nexvia — HANDOFF

日期：2026-12-12
阶段：PoC-01A（分支 `poc/g1-network` 首批 G1 `W` 子项实包验证完成，待独立审查，未合并 `dev`）。

## 事实及证据
- **分支与策略**：从 `dev`（`4bc5bc2`）创建任务分支 `poc/g1-network`；`.github/workflows/docs-check.yml` 已扩展支持 `poc/*`、`feature/*`、`fix/*`、`release/*`、`hotfix/*` 的推送 CI 触发。本轮不自动合并 `dev`。
- **分级矩阵修正（`POC-D13`）**：更新 `docs/POC_VALIDATION_MATRIX.md`，明确标准 Debian 物理机可承担适用 `V` 级验证（不强制额外建 VM），非硬件依赖项（21 项在 `V` 或 `V+P` 闭环、17 项 `H(单机)`）不强制在 N3710/J4125 双机逐项重复，保留 28 项硬件/双设备兼容及生产验收 `H(双机)`。总计仍为 66 项，编号与验收标准未改。
- **PoC-01A 隔离验证实测（`poc/g1/run_g1_w.py`）**：
  - 环境：WSL2 内核 `6.6.87.2-microsoft-standard-WSL2`、Ubuntu 24.04.4、`iproute2-6.1.0`、`nftables v1.0.9`、`dnsmasq 2.90`、`Python 3.12.3`；无特权 `unshare -Ur` + 子 `unshare -n` 隔离运行，实验初始即加载默认拒绝安全策略。
  - **全部 6 项均 `W-PASS`（23/23 正负向真实报文用例通过）**：`T01-01`（4 用例）、`T03-01`（5 用例）、`T01-06`（5 用例，完整 `AF_PACKET` DORA/Option/静态排除/黑白名单/多 LAN/重启租约）、`T01-02`（3 用例）、`T01-03`（2 用例，含 VLAN L2 广播帧零泄漏）、`T01-09`（4 用例，含 ACL 已建立+新连接即时阻断与无关流保持、NAT 豁免、DNAT/Hairpin、IPv6 入站）。详见 `evidence/poc-01/poc-01a-g1-w-report.md` 与 `poc-01a-g1-w-results.json`。
  - **关键技术发现**：WSL2 宿主因 Docker 加载 `br_netfilter`（`net.bridge.bridge-nf-call-iptables=1`），会截获 Linux 网桥上的 L2 帧导致桥接 LAN 口 L3 DNAT Hairpin 回程异常；`T01-09` Hairpin 开关通过非桥接 L3 口 `d_lan_hp` 验证成立，桥接口共存须在 `V`/`H`（关闭 `bridge-nf-call-*` 或隔离配置）复测。
  - **重复性与清理**：重复运行稳定通过；`SIGTERM` 异常退出后确认零残留 `/tmp/nexvia_g1_lab_*` 目录；宿主 IPv4/IPv6 路由、转发 sysctl 及 `/etc/resolv.conf` 均未变化（宿主 `nft list ruleset` 因非 root 如实标注不可核实）。
- **物理与外围边界**：未建 VM、未初始化/擦盘 N3710、未改动 J4125 与宿主网络、未修改 `miozen/Omnia` 与 `SHA256SUMS` / `docs/history/*`，未编写正式业务代码，未冻结候选技术选型。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 仓库可见性提醒：`miozen/nexvia` 仍为 `public`（`private: false`），待用户确认。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `4bc5bc2`；当前任务分支 `poc/g1-network`（待推送至 `origin/poc/g1-network` 并验证 CI，实际 commit SHA 与 CI 状态以六部分汇报为准）。

## 当前阻塞及下一步
- 待独立审查与用户确认：
  1. 审查 `poc/g1-network` 提交内容、实验方法与脱敏证据；
  2. 决定是否授权将 `poc/g1-network` 合并至 `dev` 并做集成回归；
  3. 明确下一批任务范围（建议 `PoC-01B`：继续 G1/G2 剩余 `W` 子项如 `T01-04/05/07/08/10/11`，或在授权开启标准 Debian `V` / `PoC-00C-H` 后复测 `systemd-networkd`、`pppd`、`PD` 与 `bridge-nf-call-iptables=0`）。

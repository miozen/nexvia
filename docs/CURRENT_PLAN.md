# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **PoC-02 G2（`W` + N3710 `V/H` `sing-box v1.15.0-beta.1` 全套实测）**，待授权将 `poc/g2-tproxy` 合并至 `dev` 并进入 G3（DNS 与组件独立）

## 当前任务

已在分支 `poc/g2-tproxy`（基于 `dev` `2198df2`）全面完成 **PoC-02 G2 阶段**：
1. **已落盘决策确认（`POC-D17`～`POC-D19`）**：
   - `miozen/nexvia` 保持 `public`（用户确认）；`miozen/Omnia` 归属用户，后续阶段按独立设计迁移适配 Debian（当前原仓仍只读不改）；代码质量与回归由独立自动化检查、CI 与实机检验把关；
   - 测试核心采用 `SagerNet/sing-box` `v1.15.0-beta.1`（`go1.27.5` `CGO: disabled`，构建 `Tags` 不含 `with_gvisor`；生产最终锁版留待 G5）。
2. **`W` 隔离全套与 `V/H` N3710 实机联合测试全部达成**：
   - `W`（`POC02-W-20261213T014138Z`，[latest.md](../evidence/poc-02/latest.md)）：`T02-01`～`09`、`T02-12` 10 项 22 条断言命中（9 `W-PASS` + 1 `PARTIAL` `T02-08`，宿主不变性 `True`）；
   - **`V/H` N3710 实机（`POC02-VH-20261213T020517Z`，[poc-02vh.md](../evidence/poc-02/poc-02vh.md)）**：`VH-G2-01`～`06` 全部 **6 组 8/8 用例 `PASS`，`MGMT invariance: True`**——关闭 `T02-08` `PARTIAL`（Docker 下设 `bridge-nf-call-iptables=0` 恢复 `hairpin_peer=10.20.10.1` + `ct mark` 零入 TUN），验证 Debian 13 `nft_fib_inet`、`systemd-networkd` `FirewallMark=` 重启保留、`/56` `DHCPv6-PD` 方案 A 零 NAT66（`2001:db8:5600:ff::2`）、14,000 条 CIDR 原子加载（`200.14ms` / `9,756 KiB`）、真铜缆 16 MiB 吞吐直连 `103.6 Mbps` vs 方案 A `105.8 Mbps` 及 `pppd` PPPoE（MTU 1492）下 PMTU/即时 ACL 断流/D56-D79。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`（已确认）。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W / PoC-01A / PoC-01B-W / PoC-00C-H / PoC-01V/H 完成并合入 `dev`（`2198df2`）。
- [x] **PoC-02 G2 上游核查、`W` 实测（`v1.14.9` & `v1.15.0-beta.1`）与 N3710 `PoC-02V/H` 6/6 全量 PASS（`POC-D17`～`POC-D19`）**。
- [ ] **`poc/g2-tproxy` 合入 `dev` 集成回归**（待用户确认放行）。
- [ ] **下一阶段（待授权进入 G3）**：**PoC-03（DNS 与组件独立）**——涵盖 `T01-12`、`T02-10`/`11`、`T03-02`～`12`（系统独立基础 DNS / `dnsmasq` / `Unbound`/`dnsdist`、PaoPaoDNS、Sub-Store、`cloudflared`、DDNS 与 Docker 运行/更新独立出站及 `sing-box` 引用无循环）。
- [ ] 尚未覆盖且保持追踪：真实宽带 `P`（单 `/64`/多终端/真实外网）、无外网冷重启自治、全部 G3/G4/G5 与 J4125（i226 / 16GB）双机验证；未开始正式业务代码。

## 精确下一步

1. 等待用户授权将 `poc/g2-tproxy` 合并至 `dev` 并做集成回归（`check_docs.py` + `unittest` + `poc/g1`/`g2` `W` 回归）；
2. 授权启动 **G3（PoC-03：DNS 与独立组件隔离，分支 `poc/g3-dns-components`）**。未获授权前不自动合并 `dev`、不改 N3710/J4125、不写业务代码。

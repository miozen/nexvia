# Nexvia — CURRENT_PLAN

版本：2026-12-13，`dev` 已合并 `poc/g1-network`（`2198df2`，CI `49050331379` 通过）；已在分支 `poc/g2-tproxy` 完成 PoC-02 G2 上游版本/许可核查及 10 项 `W` 隔离实测

## 当前任务

已在分支 `poc/g2-tproxy`（基于 `dev` `2198df2`）完成 **PoC-02 G2 上游基线核查与 `W` 隔离实验**：
1. **`poc/g1-network` 集成回归与推送 `dev`**：已合入 `dev`（`2198df2`）、通过文档检查、`unittest`（10/10）与 `poc/g1/run_g1_w.py --no-evidence`（12 项 42 用例），推送至 `origin/dev` 且 GitHub Actions Run `49050331379` 通过。
2. **G2 上游版本/许可与模板兼容核查**：
   - `miozen/Omnia` `dev` 仍锁定 `78ad0860bf6959a59dc4211dd4a5f732a0156388`（`main-profile.json` blob `a292ada8e961362958062864d0c9e883e19f5f66`），根目录暂无 `LICENSE`（须在正式集成前由作者补证）；剥离 `x_rule` 并补齐 `"🍭 手动选择"` 后经 `sing-box 1.14.9 check` 通过；
   - `SagerNet/sing-box` `v1.14.9`（静态 `go1.26.11` `CGO: disabled`、包 SHA256 `24cadd90f6907ea0c5786a7dd61a3bfc1aa6b6fd0c4455fcf8737b57f6018f33`、许可 `GPL-3.0-or-later`）；`gaoyifan/china-operator-ip` & `carrnot/china-ip-list` 为 `MIT`，`sing-geoip`/`sing-geosite` 为 `GPL-3.0-or-later`。
3. **G2 `W` 隔离实包验证（[run_g2_w.py](../poc/g2/run_g2_w.py) / [latest.md](../evidence/poc-02/latest.md)，`POC02-W-20261213T013114Z`）**：
   - 10 项 22 条断言全部命中（`9 W-PASS` + `1 PARTIAL`：`T02-01`～`07`、`T02-09`、`T02-12` 为 `W-PASS`；`T02-08` 因 WSL2 `br_netfilter=1` 标记 `PARTIAL`），宿主不变性 `True`，`SIGTERM` 清理无残留；
   - 实证方案 B 存在 mark 掩码清零高位、DNS 53 劫持与 `ip rule 32768` 冲突，方案 A（`ns_proxy` + `px_in`/`px_out`）隔离冲突且保留原始客户端源 IP，修复 `ff00::/8` IPv6 组播免入 TUN 并验证 D56/D79 故障区分与单 `/64` `/128` 零 NAT66 链路。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；保留未决与未测试边界。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W / PoC-01A / PoC-01B-W / PoC-00C-H / PoC-01V/H 完成并合入 `dev`（`2198df2`）。
- [x] PoC-02 G2 上游锁定核查与 `W` 子项隔离实测（`T02-01`～`09`、`T02-12`，见 `POC-D17`）。
- [ ] **PoC-02V/H（N3710 Debian 13 实机 G2 联合测试）**：在 N3710 部署锁定静态 `sing-box v1.14.9` + `bridge-nf-call-iptables=0` 联合 `systemd-networkd` / `nft_fib_inet` / `T02-08` 桥接 Hairpin 与双线吞吐基线测试。
- [ ] **仓库可见性最终确认**：当前远端 `miozen/nexvia` 仍为 Public（`private: false`），待用户确认。
- [ ] 尚未覆盖且保持追踪：G2 `V`/`H`/`P`、无外网冷重启、全部 G3（14 项含 PaoPaoDNS/Sub-Store/cloudflared/Docker 规则/DNS 隔离）、G4（Go/Vue/SQLite/120s 事务）、G5（ISO/升级/容量/J4125 `H(双机)`）；未开始正式业务代码。

## 精确下一步

1. 等待用户审查 `poc/g2-tproxy`（或按需授权先在 N3710 执行 **PoC-02V/H** 联合 `sing-box v1.14.9` 与 `systemd-networkd` 实机测试后再合入 `dev`）；
2. 未获明确授权前，不自动合并 `poc/g2-tproxy` 回 `dev`、不向 N3710 写入 G2 配置、不触碰 J4125 或编写正式业务代码。

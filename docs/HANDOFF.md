# Nexvia — HANDOFF

日期：2026-12-13
阶段：PoC-02 G2 `W` 隔离实测与上游版本/许可核查完成（分支 `poc/g2-tproxy`，基于已合入的 `dev` `2198df2`）。

## 事实及证据
- **`dev` 基线与 G1 合入**：`poc/g1-network`（`a67056a`）已合入 `dev`（`2198df2`），通过文档校验、`unittest`（10/10）与 `poc/g1/run_g1_w.py --no-evidence`（12 项 42 用例），已推送 `origin/dev` 且 CI Run `49050331379` 成功。
- **G2 上游锁定与许可实查（未冻结正式选型）**：
  - `miozen/Omnia` `dev` = `78ad0860bf6959a59dc4211dd4a5f732a0156388`（`profiles/main-profile.json` blob `a292ada8e961362958062864d0c9e883e19f5f66`），无根目录 `LICENSE`（正式打包前须由作者确认）；剥离 `x_rule` 与补齐 `"🍭 手动选择"` 后通过 `sing-box 1.14.9 check`。
  - `SagerNet/sing-box` `v1.14.9`（静态 `go1.26.11` `CGO: disabled`，tar SHA256 `24cadd90f6907ea0c5786a7dd61a3bfc1aa6b6fd0c4455fcf8737b57f6018f33`，二进制 SHA256 `82b7f19e7e5b381d317d4396c1e5b3ba2719ca4feb9cf1a627befc0f`，许可 `GPL-3.0-or-later`）。
  - `gaoyifan/china-operator-ip` 与 `carrnot/china-ip-list` 为 `MIT`；`SagerNet/sing-geoip` / `sing-geosite` 为 `GPL-3.0-or-later`。
- **PoC-02 `W` 实验实测（[poc/g2/run_g2_w.py](../poc/g2/run_g2_w.py) / [evidence/poc-02/latest.md](../evidence/poc-02/latest.md)，`POC02-W-20261213T013114Z`）**：
  - 全部 10 项（`T02-01`～`09`、`T02-12`）22 条用例命中：9 项 `W-PASS`、1 项 `PARTIAL`（`T02-08` 因 WSL2 `br_netfilter=1` 保留 `10.10.10.102`，零 TUN 泄漏；N3710 Debian 13 已证明 `bridge-nf-call-iptables=0` 可解）；宿主不变性 `True`，`SIGTERM` 中断无残留。
  - 核心发现：方案 B `auto_redirect` 覆写高位 `fwmark`、劫持 53 端口并插 `ip rule 32768`；方案 A（`ns_proxy` + `px_in`/`px_out`）完全隔离冲突且在 `tun0` 内保留原始客户端源 IP；WSL2 缺 `nft_fib_inet`；必须排除 `ff00::/8` IPv6 组播避免终端 NDP 误入 TUN；实证 D56/D79 区分、`/56` PD 与单 `/64` `/128` 零 NAT66、`ct mark` 入站回程零入 TUN、即时 ACL 与 5000 CIDR 加载（52.48ms）。
- **剩余边界**：G2 仍缺 N3710 Debian 13 `V`/`H` 联合实测（含 `bridge-nf-call-iptables=0` 下 `T02-08`、`nft_fib_inet`、双线及吞吐基线）、真实宽带 `P` 场景与 J4125（i226 / 16GB）验收；G3～G5 全部剩余项待测，未开始正式业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 仓库可见性提醒：`miozen/nexvia` 仍为 `public`（`private: false`），待用户确认。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `2198df2`；`poc/g1-network` = `a67056a`（保留未删）；当前任务分支 `poc/g2-tproxy`（最新 commit 与远程/CI 状态以本轮六部分汇报为准）。

## 当前阻塞及下一步
1. 用户审查 `poc/g2-tproxy` 上游基线清单与 G2 `W` 实证结果；
2. 授权在 N3710（`nexvia-lab`）开展 **PoC-02V/H**（部署静态 `sing-box v1.14.9` 联合 `systemd-networkd` / `bridge-nf-call-iptables=0` / `nft_fib_inet` 验证 G2 实机部分与性能基线），或按授权进一步收敛后再合入 `dev`。

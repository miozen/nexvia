# Nexvia PoC-02 证据索引 (`W` + N3710 `V/H` 阶段)

本目录记录分支 `poc/g2-tproxy` 在 WSL2 隔离网络命名空间（`W`）及 N3710 标准 Debian 13.8 实机（`V/H`）下结合官方 `sing-box` 二进制的 G2 实测证据。仅代表对应环境实测结论，**不替代真实运营商宽带与多终端（`P`）、无外网冷重启或 J4125（i226 / 16GB）双机验收**。

## 1. N3710 标准 Debian 13.8 实机联合测试（`PoC-02V/H`）

- 运行编号：`POC02-VH-20261213T020517Z`（物理铜缆 `enp1s0↔enp2s0`，内核 `6.12.117+deb13-amd64`，`sing-box v1.15.0-beta.1`，`enp4s0` 管理不变性 `True`）
- 可读报告：[poc-02vh.md](poc-02vh.md)
- 原始 JSON：[poc-02vh.json](poc-02vh.json)
- 实验脚本：[run_poc02_vh.py](../../poc/n3710/run_poc02_vh.py)
- 综合结论：**6 组（`VH-G2-01`～`06`，8/8 用例）全部 `PASS`**，关闭 WSL2 `T02-08` `PARTIAL`（在 Docker 开启并设 `bridge-nf-call-iptables=0` 下实测 `br_nex_lan1` 桥接 Hairpin `peer=10.20.10.1` 与 TUN/入站 `ct mark` 零泄漏共存）、验证 Debian 13 `nft_fib_inet` 原生可用、`systemd-networkd FirewallMark=` 重启保留、`/56` PD 方案 A 原生 GUA（`2001:db8:5600:ff::2`）、14,000 条 CIDR 原子加载（200.14ms / 9,756 KiB）、真实铜缆 16 MiB 直连 vs 方案 A（103.6 vs 105.8 Mbps）及 `pppd` PPPoE 下的 PMTU/ACL/D56/D79。

## 2. WSL2 隔离基线运行记录（`sing-box v1.15.0-beta.1`）

- 运行编号：`POC02-W-20261213T014138Z`
- 可读报告：[latest.md](latest.md) / [POC02-W-20261213T014138Z.md](POC02-W-20261213T014138Z.md)
- 原始 JSON：[latest.json](latest.json) / [POC02-W-20261213T014138Z.json](POC02-W-20261213T014138Z.json)
- 实验脚本：[run_g2_w.py](../../poc/g2/run_g2_w.py) / [lab.py](../../poc/g2/lab.py)
- 综合结论：10 项 22 条断言全部命中（9 `W-PASS` + 1 `PARTIAL` `T02-08` WSL2 `br_netfilter=1`，已在 N3710 `PoC-02V/H` 闭环），宿主不变性 `True`。

## 3. 历史对照记录（`sing-box v1.14.9`）

- `POC02-W-20261213T013114Z`：[POC02-W-20261213T013114Z.md](POC02-W-20261213T013114Z.md) / [POC02-W-20261213T013114Z.json](POC02-W-20261213T013114Z.json)

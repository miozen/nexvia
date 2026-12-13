# Nexvia PoC-02 证据索引 (`W` 阶段)

本目录记录分支 `poc/g2-tproxy` 在 WSL2 隔离网络命名空间（`unshare -Urn` + 官方 `sing-box` 二进制）下的实测证据。仅代表 **G2 `W` 子项** 本地可验证结果，**不替代标准 Debian 实机（`V`/`H`）、真实宽带与多终端（`P`）或 J4125（i226 / 16GB）验收**。

## 现行基线运行记录（`sing-box v1.15.0-beta.1`）

- 运行编号：`POC02-W-20261213T014138Z`（按用户确认切换至最新 1.15 测试版 `v1.15.0-beta.1`）
- 可读报告：[latest.md](latest.md) / [POC02-W-20261213T014138Z.md](POC02-W-20261213T014138Z.md)
- 原始 JSON：[latest.json](latest.json) / [POC02-W-20261213T014138Z.json](POC02-W-20261213T014138Z.json)
- 实验脚本：[run_g2_w.py](../../poc/g2/run_g2_w.py) / [lab.py](../../poc/g2/lab.py)
- 综合结论：10 项 22 条断言全部命中（9 项 `W-PASS`：`T02-01`～`07`、`T02-09`、`T02-12`；1 项 `PARTIAL`：`T02-08`，因 WSL2 宿主 `br_netfilter=1` 使桥接 Hairpin 回源保留 `10.10.10.102`，零 TUN 泄漏），宿主不变性 `True`。

## 历史对照记录（`sing-box v1.14.9`）

- `POC02-W-20261213T013114Z`：[POC02-W-20261213T013114Z.md](POC02-W-20261213T013114Z.md) / [POC02-W-20261213T013114Z.json](POC02-W-20261213T013114Z.json)（首轮 `v1.14.9` 静态基线同样取得 9 `W-PASS` + 1 `PARTIAL`）。

# Nexvia PoC-03 证据索引 (`W` + N3710 `V/H` 阶段)

本目录记录分支 `poc/g3-dns-components` 在 WSL2 隔离网络命名空间（`W`）及 N3710 标准 Debian 13.8 实机（`V/H`）下针对 **G3（DNS 与组件独立，`POC_VALIDATION_MATRIX.md` §4 全部 14 项：`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12`）** 的实测证据（所有真实公网 IPv6 前缀均已脱敏）。仅代表对应环境实测结论，**不替代真实运营商宽带与多终端（`P`）、无外网冷重启或 J4125（i226 / 16GB）双机验收**。

## 1. N3710 标准 Debian 13.8 实机联合测试（`PoC-03V/H`）

- 运行编号：`POC03-VH-20261213T113339Z`（物理铜缆 `enp1s0↔enp2s0`，内核 `6.12.117+deb13-amd64`，`enp4s0` 管理不变性 `True`）
- 实测真实软件与制品版本：
  - `dnsmasq-base 2.91-1+deb13u2`、`unbound 1.26.3-0+deb13u1`、`dnsdist 2.1.4-1~deb13u1`、`chrony 4.6.1-3+deb13u2`、`nodejs 20.19.2+dfsg-1+deb13u3`、`docker.io 26.1.5+dfsg1-9+deb13u1+b1`；
  - `public.ecr.aws/sliamb/paopaodns@sha256:df0f5689934b3ebb757b7bce0590cd27b97ba23173908eb7205587859012e5c4`（`GPL-3.0`，官方 ECR 镜像源，宿主仅映射 `127.0.0.1:5353`）；
  - `Sub-Store 2.44.51`（`AGPL-3.0`，`sub-store.bundle.js` SHA256 `4df04188...`，仅 `127.0.0.1:3001` 独立进程）；
  - `cloudflared 2026.12.0`（`Apache-2.0`，SHA256 `55a73f40...`）与 `sing-box v1.15.0-beta.1`（SHA256 `25e220f3...`）。
- 可读报告：[poc-03vh.md](poc-03vh.md)
- 原始 JSON：[poc-03vh.json](poc-03vh.json)
- 实验脚本：[prep_poc03_root.sh](../../poc/n3710/prep_poc03_root.sh) / [run_poc03_vh.py](../../poc/n3710/run_poc03_vh.py)
- 综合结论：**6 组（`VH-G3-01`～`06`）全部 `PASS`，`MGMT invariance: True`**，实证 Debian 13 `unbound` AppArmor 路径约束（配置与 DoT 证书须位于 `/etc/unbound/`）及 RFC 6761 `test.` 本地保留域特性、官方 `public.ecr.aws` 拉取 `PaoPaoDNS` 替代受阻 Docker Hub、真实容器停启故障切换/恢复、WAN 端口零暴露、`dnsmasq --nftset` 协同 `sing-box` TUN、独立 `Node.js` `Sub-Store`、运行/更新双出站无降级、`chrony`/TLS 偏斜拒绝与 `cloudflared`/`DDNS` 多 WAN 隔离。

## 2. WSL2 隔离全套实测记录 (`W` 阶段)

- 运行编号：`POC03-W-20261213T053642Z`
- 可读报告：[latest.md](latest.md) / [POC03-W-20261213T053642Z.md](POC03-W-20261213T053642Z.md)
- 原始 JSON：[latest.json](latest.json) / [POC03-W-20261213T053642Z.json](POC03-W-20261213T053642Z.json)
- 实验脚本：[run_g3_w.py](../../poc/g3/run_g3_w.py) / [lab.py](../../poc/g3/lab.py) / [g3_probes.py](../../poc/g3/g3_probes.py)
- 综合结论：**14/14 项（`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12`）全部 `W-PASS`，宿主不变性 `True`**。

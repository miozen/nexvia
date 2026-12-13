# Nexvia PoC-03 证据索引 (`W` 阶段)

本目录记录分支 `poc/g3-dns-components` 在 WSL2 隔离网络命名空间（`W`：`unshare -Urn` + `dnsmasq 2.90` + `sing-box v1.15.0-beta.1` + `Node.js v20`）下针对 **G3（DNS 与组件独立，`POC_VALIDATION_MATRIX.md` §4 全部 14 项：`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12`）** 的局部隔离实测证据。仅代表 `W` 子项验证结论，**不替代标准 Debian 13 + 真实 Docker Engine / `PaoPaoDNS` 容器 / `Unbound` / `dnsdist` / `chrony` / `cloudflared` / `Sub-Store` 实机验证（`PoC-03V/H`）或真实宽带（`P`）验收**。

## 1. WSL2 隔离全套实测记录 (`W` 阶段)

- 运行编号：`POC03-W-20261213T053642Z`
- 可读报告：[latest.md](latest.md) / [POC03-W-20261213T053642Z.md](POC03-W-20261213T053642Z.md)
- 原始 JSON：[latest.json](latest.json) / [POC03-W-20261213T053642Z.json](POC03-W-20261213T053642Z.json)
- 实验脚本：[run_g3_w.py](../../poc/g3/run_g3_w.py) / [lab.py](../../poc/g3/lab.py) / [g3_probes.py](../../poc/g3/g3_probes.py)
- 综合结论：**14/14 项（`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12`）全部 `W-PASS`，宿主网络前后一致 `True`**。

## 2. 留待 `PoC-03V/H`（N3710 Debian 13 实机）验证项

- 真实 `unbound 1.26.3-0+deb13u1` + `dnsdist 2.1.4-1~deb13u1` 联动与 DoT/DoH 上游解析（`T01-12`/`T03-02`/`T03-04`）；
- 真实 Docker Engine 下 `sliamb/paopaodns`（`GPL-3.0`，端口重映射 `127.0.0.1:5353` 与 `IPV6` 策略对齐）容器化运行及 `dockerd` + `sing-box` `TUN` 并存拉取镜像与健康检查隔离（`T02-11`/`T03-02`/`T03-05`/`T03-06`/`T03-08`/`T03-11`/`T03-12`）；
- 真实 `chrony` 偏斜时钟补偿与无网 NTP 启动时序（`T03-03`）；
- 真实 `cloudflared 2026.12.0` 与 `Sub-Store 2.44.51`（`AGPL-3.0` 外部进程/容器隔离）出站及 WAN 零暴露检查（`T03-06`～`T03-09`）。

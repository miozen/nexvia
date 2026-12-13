# Nexvia PoC-05 证据索引 (`W` + N3710 `V/H` 阶段)

本目录记录分支 `poc/g5-delivery-ops` 在 WSL2（`W`）及 N3710 标准 Debian 13.8 实机（`V/H`）下针对 **G5（交付运维，`POC_VALIDATION_MATRIX.md` §6 全部 15 项：`T05-01`～`15`）** 的前置实测证据。仅代表对应环境技术验证结论，**不替代完整离线 ISO 实机安装、双硬件（N3710/J4125）引导/硬断电、真实宽带（`P`）或正式发布准入验收**。

## 1. N3710 标准 Debian 13.8 实机联合测试（`PoC-05V/H`）

- 运行编号：`POC05-VH-20261213T120129Z`（物理铜缆 `enp1s0↔enp2s0`，内核 `6.12.117+deb13-amd64`，`enp4s0` 管理不变性 `True`）
- 可读报告：[poc-05vh.md](poc-05vh.md)
- 原始 JSON：[poc-05vh.json](poc-05vh.json)
- 实验脚本：[run_poc05_vh.py](../../poc/n3710/run_poc05_vh.py)
- 综合结论：**6 组（`VH-G5-01`～`06`）全部 `PASS`，`MGMT invariance: True`**——实证 Debian 13 `dpkg-deb 1.22.22` 可复现构建（`SOURCE_DATE_EPOCH` SHA256 一致、`bfade1ba...`）、`dpkg --dry-run` 拒绝 `arm64` 错架构、原子版本符号链回退、N3710 只读硬件盘点（`UEFI`、`sda 59G`、`vmlinuz-6.12.117+deb13-amd64`、4×`r8169`）、APT `trixie` 源与篡改离线包拒绝、ext4 暂存区拦截真实恶意 `tar.gz`（路径穿越/软链/FIFO）、`journalctl` 占用 `31.6 MiB < 256 MiB` 及物理链路有限抓包（`tcpdump -c 3`）零进程残留。

## 2. WSL2 隔离全套实测记录 (`W` 阶段)

- 运行编号：`POC05-W-20261213T120059Z`
- 可读报告：[latest.md](latest.md) / [POC05-W-20261213T120059Z.md](POC05-W-20261213T120059Z.md)
- 原始 JSON：[latest.json](latest.json) / [POC05-W-20261213T120059Z.json](POC05-W-20261213T120059Z.json)
- 实验脚本：[run_g5_w.py](../../poc/g5/run_g5_w.py)
- 综合结论：**13 `W-PASS` + 1 `DEFERRED_VH`（`T05-02`，无 `W` 子项）+ 1 `W-AUDIT`（`T05-15`，66 项全量追溯审计通过）**。

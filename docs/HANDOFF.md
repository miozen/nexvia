# Nexvia — HANDOFF

日期：2026-12-13
阶段：**G1～G5 全部 5 组 PoC（`W` + N3710 Debian 13.8 `V/H`）均已实测闭环**（当前分支 `poc/g5-delivery-ops`，等待合入 `dev` 及进入正式选型收敛/架构与 `Omnia` 迁移设计授权）。

## 事实及证据
- **G4 并入 `dev` 与回归基线**：`poc/g4-security-ops`（`adb4490`）已合并至 `dev`（`b4ff8d6`），`G1～G4` 全套回归 PASS，CI `49106732767` `success`。
- **G5 WSL2 `W` 实测（[latest.md](../evidence/poc-05/latest.md)）**：`POC05-W-20261213T120059Z`，13 `W-PASS` + `T05-02` `DEFERRED_VH` + `T05-15` `W-AUDIT`（66 项全量追溯通过）。
- **N3710 `PoC-05V/H` 实机联合证据（[poc-05vh.md](../evidence/poc-05/poc-05vh.md)）**：
  - `POC05-VH-20261213T120129Z`（`enp1s0↔enp2s0` 真铜缆、`6.12.117+deb13-amd64`）：`VH-G5-01`～`06` **全部 6 组 `PASS`，`MGMT invariance: True`**；
  - 实证可复现 `dpkg-deb 1.22.22`（SHA256 `bfade1ba...`）、`arm64` 错架构拒绝、原子符号链回退、N3710 `UEFI` / `sda 59G` / 4×`r8169` 只读核查、APT `trixie` 与篡改离线包拒绝、ext4 暂存区恶意 `tar.gz` 拦截、`journalctl 31.6 MiB < 256 MiB` 及有限抓包（`tcpdump -c 3`）零残留。
- **G1～G5 证据全景**：[poc-01](../evidence/poc-01/INDEX.md) / [poc-02](../evidence/poc-02/INDEX.md) / [poc-03](../evidence/poc-03/INDEX.md) / [poc-04](../evidence/poc-04/INDEX.md) / [poc-05](../evidence/poc-05/INDEX.md) 全部齐全。
- **剩余发布级边界**：真实宽带（`P`）、真实浏览器渲染、完整离线 ISO 实机安装与硬断电、J4125（i226 / 16GB）双机验证待正式研发与发布期复测；尚未开始正式业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `b4ff8d6`；`poc/g1-network` = `a67056a`；`poc/g2-tproxy` = `9c9f13f`；`poc/g3-dns-components` = `88cd54d`；`poc/g4-security-ops` = `adb4490`；当前任务分支 `poc/g5-delivery-ops`（最新提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `poc/g5-delivery-ops` 合并至 `dev` 并做 `G1～G5` 全量集成回归；
2. 授权进入正式技术选型收敛、核心骨架设计与 `Omnia` OpenWrt→Debian 独立迁移方案专题确认。

# Nexvia — HANDOFF

日期：2026-12-13
阶段：PoC-00C-H（N3710 能力核查、非 Docker 最小包安装、基线快照与 120s 恢复脚本落盘全部成功；仅待 `enp1s0`–`enp3s0` 隔离物理接线；分支 `poc/g1-network` 尚未合并 `dev`）。

## 事实及证据
- **前置继承状态**：`PoC-01A` / `PoC-01B-W` 在 `poc/g1-network`（`2260479`，CI Run `48983779372` success）已完成 WSL2 隔离 G1 全量 `W` 与 G2 前置共 12 项 42 用例验证；本轮延续 `poc/g1-network` 完成 **PoC-00C-H**，未修改 `dev`（`4bc5bc2`）或 `main`（`1c896eb`）。
- **N3710 实机特权准备与二次往返复核（`prep_host_root.sh --prepare` & `deploy_roundtrip.py`）**：
  - 用户已在实机执行 `sudo bash ~/nexvia-lab/staging/prep_host_root.sh --prepare` 成功：生成不可变基线包 `/var/backups/nexvia-baseline/baseline-deb13-20261212T161942Z.tar.gz`（+ `.sha256`、`latest.tar.gz`）；安装 `chrony 4.6.1-3+deb13u2`（自动替代 `systemd-timesyncd`）、`conntrack 1:1.4.8-2`、`curl 8.14.1-2+deb13u7`、`dnsmasq-base 2.91-1+deb13u2`、`ethtool 1:6.14.2-1`、`jq 1.7.1-6+deb13u4`、`ppp 2.5.2-1+1`、`tcpdump 4.99.5-2` 共 8 个工具；部署 `/usr/local/sbin/nexvia-lab-rollback` 与 `/usr/local/sbin/nexvia-lab-timed-apply`。
  - **纯净基线保持**：实测确认 `docker.io=NOT_INSTALLED`、`br_netfilter=NOT_LOADED`、`systemd-resolved=inactive/not-found`，`enp4s0`（`10.10.10.107/24`）SSH 通道保持正常。
  - **重要硬件发现（`T01-02` / `TV01`）**：对 `enp1s0`–`enp3s0` 执行 `sudo ethtool -p <iface> 10` 均返回 `Cannot identify NIC: Operation not supported`，证明板载 `r8169`（`10ec:8168` rev 07 / 内核 `6.12.117+deb13-amd64`）不支持 `ETHTOOL_PHYS_ID`（验证了 `TECH §3.1` 与 `T01-02` 不假定闪灯定位必然可用的要求）；已在 `prep_host_root.sh` 增加 `--identify-by-link` 单口插线链路识别与 sysfs LED 试探。
  - **G0-V/H 准入最新状态**（[nexvia-lab-baseline.md](../evidence/poc-00c-h/nexvia-lab-baseline.md)）：`G0-H-01～04` 已 `PASS`，`G0-H-05` 已实机确认落盘（非 root 探针因备份目录 `0750 root:root` 标示 `INSTALLED_DIR_0750_NON_ROOT`），仅剩 `G0-H-06` 为 `PENDING_WIRING`（三口待接线）。
- **边界保持**：未修改 J4125 生产网与 WSL/Windows 网络，未提前安装 Docker，未开始业务代码，未篡改 `SHA256SUMS` 与 `docs/history/*`。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 仓库可见性提醒：`miozen/nexvia` 仍为 `public`（`private: false`），待用户确认。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `4bc5bc2`；当前任务分支 `poc/g1-network`（最新 commit 与远程/CI 状态以本轮六部分汇报为准）。

## 当前阻塞及下一步
1. 用户完成 `enp1s0`/`enp2s0`/`enp3s0` 物理隔离接线并用 `--identify-by-link` 逐口插线确认机箱端口贴签（严禁把实验 LAN 接入生产 `10.10.10.0/24` 交换机）；
2. 重跑 `python3 poc/n3710/deploy_roundtrip.py` 验证 `G0-H-06` 闭合后，按授权启动 **PoC-01V/H**（Pre-Docker 基线实测 → Docker 安装前后对照），并同步确认 `poc/g1-network` 合并 `dev` 时机。

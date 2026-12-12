# Nexvia — CURRENT_PLAN

版本：2026-12-13，PoC-00C-H（N3710 硬件核查、非 Docker 工具安装、基线快照与 120s 回退落盘完成；仅待物理三口接线贴签以进入 PoC-01V/H）；分支 `poc/g1-network` 仍待合并 `dev` 授权

## 当前任务

已在分支 `poc/g1-network` 完成 **PoC-00C-H** 实验机准备与实机验证：
1. 完成 N3710（`nexvia-lab` / `10.10.10.107`）能力核查与往返部署：Debian 13.8、`6.12.117+deb13-amd64`、4×`r8169`、`unshare -Urn` 通过；
2. 用户已在实机运行 `sudo bash ~/nexvia-lab/staging/prep_host_root.sh --prepare`：**成功保存不可变基线快照**（`/var/backups/nexvia-baseline/baseline-deb13-20261212T161942Z.tar.gz`）、**安装 8 个最小非 Docker 工具包**（`dnsmasq-base`、`ppp`、`conntrack`、`tcpdump`、`ethtool`、`curl`、`jq`、`chrony` 替代 `systemd-timesyncd`）并部署 `/usr/local/sbin/nexvia-lab-rollback` 与 120s `nexvia-lab-timed-apply`；`docker.io=NOT_INSTALLED`、`br_netfilter=NOT_LOADED`、`enp4s0` SSH 通道完好；
3. **实机硬件发现（`T01-02`）**：`sudo ethtool -p enp1s0/2s0/3s0 10` 返回 `Cannot identify NIC: Operation not supported`，确认 `r8169`（`10ec:8168` rev 07）不支持 `ethtool -p` 闪灯，已为 `prep_host_root.sh` 增加 `--identify-by-link` 单口插线链路识别与 sysfs LED 试探；二次探针确认 `G0-H-01～04 PASS`、`G0-H-05` 实机落盘、仅剩 `G0-H-06`（三口隔离接线贴签）。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；保留未决与未测试边界。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W / PoC-01A / PoC-01B-W：已完成 WSL2 隔离 G1 全量 `W` 子项（5 `W-PASS` + 5 `PARTIAL`）及 G2 前置 2 项（`PARTIAL`），共 12 项 42 用例（41 `PASS` + 1 `BLOCKED`）。
- [x] PoC-00C-H 软件、工具与恢复准备：N3710 能力核查、防 `10.10.10.0/24` 生产重叠拓扑、8 个非 Docker 工具安装、基线快照及 120s 回退脚本均已验证完成（`POC-D15`）。
- [ ] PoC-00C-H 收尾人工接线（进入 `PoC-01V/H` 唯一前置）：完成 `enp1s0`（隔离上游）、`enp2s0`（隔离测试终端）、`enp3s0` 物理接线并利用 `--identify-by-link` / `ip -br link show` 确认面板物理网口对应贴签（关闭 `G0-H-06`），核对本地控制台与救援 U 盘就绪。
- [ ] `poc/g1-network` 独立审查及授权合并回 `dev`；`miozen/nexvia` Public/Private 可见性确认。
- [ ] **PoC-01V/H（下一步，接线后按授权启动）**：先执行 Pre-Docker 纯净 Debian G1 闭环，再安装 `docker.io` 执行 Docker 安装前后网络行为对照。
- [ ] J4125 生产设备保持不动；其余 54 项 `NOT RUN`，已测 12 项未完成 `V`/`H`/`P` 闭环。

## 精确下一步

1. 完成 `enp1s0`/`enp2s0`/`enp3s0` 隔离物理接线并用 `bash ~/nexvia-lab/staging/prep_host_root.sh --identify-by-link` 逐口插线确认机箱贴签（不把任何实验 LAN 口接入生产 `10.10.10.0/24` 交换机）；
2. 重跑 `python3 poc/n3710/deploy_roundtrip.py` 验证 `G0-H-06` 通过后，按用户授权启动 **PoC-01V/H**（并决策 `poc/g1-network` 合并 `dev` 时机）。

# Nexvia — CURRENT_PLAN

版本：2026-12-13，PoC-00C-H（N3710 实验机只读核查、防重叠拓扑、恢复脚本与 G0-V/H 检查）完成，等待交互提权落盘与物理接线以进入 PoC-01V/H；分支 `poc/g1-network` 仍待独立审查及合并 `dev` 授权

## 当前任务

已在分支 `poc/g1-network`（延续 `PoC-01B-W` 基线 `2260479`，`dev` `4bc5bc2` 未合入）完成 **PoC-00C-H 剩余实验机准备**：
1. 通过 SSH 专用密钥完成 N3710（`nexvia-lab` / `10.10.10.107`）只读实机能力核查，确认 Debian 13.8（`trixie`）、内核 `6.12.117+deb13-amd64`、4×`r8169`（`enp1s0`–`enp4s0`）、`unshare -Urn`、APT 官方源有效，且当前保持**未安装 Docker、未加载 `br_netfilter`、无 `systemd-resolved`** 的纯净基线；
2. 制定防 `10.10.10.0/24` 生产网段重叠的四网口隔离拓扑（`enp4s0` 专作 SSH/APT 管理口禁止桥接及发 DHCP/RA；`enp1s0`=`WAN1`、`enp2s0`=`LAN1`、`enp3s0`=`LAN2/VLAN/WAN2`）与 Docker 前后对照方案（`poc/n3710/README.md`）；
3. 制备 `poc/n3710/{probe_lab.py,prep_host_root.sh,deploy_roundtrip.py}` 并完成首次 WSL ↔ N3710 SSH/SCP SHA256 往返部署，收回脱敏基线报告（`evidence/poc-00c-h/nexvia-lab-baseline.md`）：`G0-H-01～03` 通过，`G0-H-04/05` 待用户交互 `sudo` 安装非 Docker 基础网络包并落盘 120 秒独立回退脚本，`G0-H-06` 待物理接线及 `ethtool -p` 定位。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；保留未决与未测试边界。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W / PoC-01A / PoC-01B-W：已完成 WSL2 隔离 G1 全量 `W` 子项（5 `W-PASS` + 5 `PARTIAL`）及 G2 前置 2 项（`PARTIAL`），共 12 项 42 用例（41 `PASS` + 1 `BLOCKED`）。
- [x] PoC-00C-H（第一部分，免提权及方案制备）：N3710 只读盘点、SSH/SCP 往返验证、网口隔离方案、Pre-Docker 基线核验与 120s 恢复脚本制备完成（`POC-D15`）。
- [ ] PoC-00C-H 收尾人工动作（进入 PoC-01V/H 前置）：
  - 在 `nexvia-lab` 由用户交互执行 `sudo bash ~/nexvia-lab/staging/prep_host_root.sh --prepare` 完成基线快照、非 Docker 最小包安装与 `nexvia-lab-rollback` 部署（关闭 `G0-H-04/05`）；
  - 完成 `enp1s0`（隔离上游）、`enp2s0`（隔离测试终端）、`enp3s0` 物理接线与 `ethtool -p` 端口贴签，确认本地控制台/救援 U 盘就绪（关闭 `G0-H-06`）。
- [ ] `poc/g1-network` 独立审查及授权合并回 `dev`；`miozen/nexvia` Public/Private 可见性确认。
- [ ] **PoC-01V/H（下一步，G0-H-04～06 关闭后启动）**：在 N3710 先执行无 Docker 纯净基线实测（`systemd-networkd`、`br_lan1` 桥接与 Hairpin、`pppd` PPPoE、`DHCPv6-PD`、120s 回退及断电），再安装 `docker.io` 执行 Docker 安装前后网络行为对照，闭环 G1。
- [ ] J4125 生产设备保持不动；其余 54 项 `NOT RUN`，已测 12 项未完成 `V`/`H`/`P` 闭环。

## 精确下一步

1. 用户在 `nexvia-lab` 交互执行 `sudo bash ~/nexvia-lab/staging/prep_host_root.sh --prepare`（安装基础网络包并部署基线备份与 120s 回退），按隔离接线清单连接 `enp1s0`/`enp2s0`/`enp3s0` 并用 `sudo bash ~/nexvia-lab/staging/prep_host_root.sh --blink enp1s0 10` 等确认物理网口贴签，随后重跑 `python3 poc/n3710/deploy_roundtrip.py` 验证 `G0-H-01～06` 全绿；
2. 用户决定是否授权启动 **PoC-01V/H**（Pre-Docker → Post-Docker G1 实机闭环）以及何时将 `poc/g1-network` 合并回 `dev`。

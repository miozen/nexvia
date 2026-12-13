# Nexvia — CURRENT_PLAN

版本：2026-12-13，PoC-01V/H（N3710 标准 Debian 13.8 Pre-Docker 与 Post-Docker 对照实机验证）全部完成，等待独立审查与合并 `dev` 授权后进入 G2

## 当前任务

已在分支 `poc/g1-network` 完成 **PoC-01V/H（N3710 Debian 13.8 实机验证）**：
1. 在保持 `enp4s0`（`10.10.10.107/24`）专用 SSH 管理口且不干扰 J4125 生产网的前提下，利用用户对插的 `enp1s0 ↔ enp2s0` 物理铜缆运行 [run_poc01_vh.py](../poc/n3710/run_poc01_vh.py) 完成 **Pre-Docker 纯净 Debian 实测（6 项 `VH-01～06`，12/12 用例 `PASS`）**：
   - 物理千兆协商/断连感知与 `r8169` `ethtool -p` 不支持实查（`VH-01`）；
   - `systemd-networkd` 257.13 `RouteTable=201` + `[RoutingPolicyRule]` 重启恢复、`dnsmasq` 53 解析与 `bridge vlan_filtering=1`（`VH-02`）；
   - 真实 `pppd` PPPoE 拨号 ×2（MTU `1492`、SYN MSS `1452`）、拨号并发光猫访问与断开零残留（`VH-03`）；
   - `systemd-networkd` `/56` `DHCPv6-PD`、`br_nex_lan1` RA/SLAAC 原生 IPv6 及前缀变更 `deprecated`（`VH-04`）；
   - 无 `br_netfilter` 下 `br_nex_lan1` 原生桥接 Hairpin NAT（`peer=10.20.10.1`）与 `conntrack -D` 精确清流（`VH-05`）；
   - 独立 `systemd-run`（`AccuracySec=1s`）超时自动回退（`VH-06`）；
2. 完成 **Post-Docker 安装前后网络行为对照（5/5 用例 `PASS`）**：证实安装 `docker.io` + `docker-cli` 并启用后自动加载 `br_netfilter`（`bridge-nf-call-iptables=1`）导致桥接 Hairpin `masquerade` 被绕过（`peer=10.20.10.101`），显式设为 `0` 后立即恢复（`peer=10.20.10.1`）并与 Docker `DOCKER`/`DOCKER-USER` 共存（`MGMT invariance: True`）。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；保留未决与未测试边界。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W / PoC-01A / PoC-01B-W：WSL2 隔离 G1 全量 `W` 与 G2 前置 12 项 42 用例完成。
- [x] PoC-00C-H & PoC-01V/H（N3710 Debian 13.8）：实机硬件核查、最小工具与恢复脚本落盘、`enp1s0↔enp2s0` Pre-Docker（12/12 PASS）与 Post-Docker（5/5 PASS）验证完成（`POC-D15`、`POC-D16`）。
- [ ] **`poc/g1-network` 独立审查及授权合并回 `dev` 并做集成回归**（当前等待审查授权）。
- [ ] 仓库可见性最终确认：当前远端 `miozen/nexvia` 仍为 Public（`private: false`），待用户确认。
- [ ] **下一阶段（待授权进入 G2）**：**PoC-02（双级分流与 `sing-box`/TUN 隔离）**——锁定 `Omnia dev` 提交与 `sing-box` 版本/许可，在 `poc/g2-tproxy`（或合并 `dev` 后的新任务分支）对照方案 A/B（`auto_route`/`auto_redirect`、防回环、`D56`/`D79` 整体/节点故障区分、10k+ CN 库联合分流）。
- [ ] 尚未覆盖且保持追踪：无外网冷重启自治、运行态容器入站 ACL 实测（`T03-07`）、真实运营商 `P` 场景、J4125（i226/16GB）`H(双机)` 验收；其余 53 项 `NOT RUN`，未开始正式业务代码。

## 精确下一步

1. 等待用户对分支 `poc/g1-network` 的 `PoC-01A`/`PoC-01B-W`/`PoC-00C-H`/`PoC-01V/H` 全部改动与脱敏证据进行审查，并授权将 `poc/g1-network` 合并回 `dev`；
2. 授权启动 **G2（PoC-02：`Omnia dev` 锁定与 `sing-box` TUN 隔离验证）**。在未获明确授权前，不自动合并 `dev`、不触碰 J4125、不编写正式业务代码。

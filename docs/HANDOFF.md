# Nexvia — HANDOFF

日期：2026-12-13
阶段：PoC-01V/H（N3710 标准 Debian 13.8 Pre-Docker 与 Post-Docker 对照实机验证全部完成，等待独立审查与合并 `dev` 授权）。

## 事实及证据
- **分支与累计验证**：`poc/g1-network`（基于 `dev` `4bc5bc2`，尚未合入 `dev`）累计完成 WSL2 `PoC-01A`/`01B-W`（12 项 42 用例）及 N3710 `PoC-00C-H`/`PoC-01V/H`（Pre-Docker 6 项 12/12 PASS + Post-Docker 5/5 PASS），覆盖 `POC_VALIDATION_MATRIX.md` 中全部 G1 10 项、`T01-08`/`11`（G2 前置 `W`）与 `T03-07`（Docker 规则共存，G3 前置）。
- **PoC-01V/H Pre-Docker 实测（`evidence/poc-00c-h/poc-01vh-pre-docker.md`）**：
  - 物理连接：N3710 `enp1s0 ↔ enp2s0` 铜缆对插（`1000Mb/s`），`enp4s0` 全程维持 `10.10.10.107/24` SSH/APT 不入桥、不发 DHCP/RA。
  - `VH-01～06` 全通过：`r8169` 断连感知与 `ethtool -p` 不支持（`Operation not supported`）；`systemd-networkd` `RouteTable=201` + `[RoutingPolicyRule] IncomingInterface=` 重启恢复与 `dnsmasq` 53/VLAN 隔离；`pppd` 真 PPPoE 两轮拨号（MTU `1492`、抓包 SYN MSS `1452`、拨号并发访问 `192.168.100.1` 光猫、断开零残留）；`systemd-networkd` `/56` `DHCPv6-PD`（`2001:db8:5600:1::/64`）SLAAC 原生出网及前缀轮换（`5700:1::/64`）+ 旧前缀 `deprecated`；未加载 `br_netfilter` 下 `br_nex_lan1` 原生桥接 Hairpin NAT（`peer=10.20.10.1`）+ `conntrack -D` 精确清流；`systemd-run --timer-property=AccuracySec=1s` 独立回退（Pre-Docker 结尾因旧 `nexvia-lab-rollback` 重启 `networking.service` 使 `enp4s0` 短暂重续超 10s 致退出 `mgmt_invariance=False`，随后即恢复 `10.10.10.107/24`）。
- **PoC-01V/H Post-Docker 对照实测（`evidence/poc-00c-h/poc-01vh-post-docker.md`）**：
  - Debian 13 `--no-install-recommends` 安装 `docker.io`（`26.1.5+dfsg1-9+deb13u1+b1`）须显式并装 `docker-cli`；
  - 启用 `dockerd` + `nexvia_test_net` 后自动加载 `br_netfilter` 且 `bridge-nf-call-iptables=1`，导致桥接 Hairpin `masquerade` 被绕过（`peer=10.20.10.101`）；设为 `net.bridge.bridge-nf-call-iptables=0`（及 `ip6tables=0`）后立即恢复 `peer=10.20.10.1`，且 `inet nexvia_poc` 与 Docker `DOCKER`/`DOCKER-USER` 规则独立共存（`MGMT invariance: True`）。
- **剩余边界**：仍未执行无外网冷重启自治、运行态容器入站端口测试、真实宽带 `P` 场景与 J4125（i226 / 16GB）`H(双机)` 验收；其余 53 项 `NOT RUN`；未改 J4125 或编写正式业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 仓库可见性提醒：`miozen/nexvia` 仍为 `public`（`private: false`），待用户确认。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `4bc5bc2`；当前任务分支 `poc/g1-network`（最新 commit 与远程/CI 状态以本轮六部分汇报为准）。

## 当前阻塞及下一步
1. 用户审查 `poc/g1-network` 全量 G1 `W` + N3710 `V/H` 实机证据，授权合并至 `dev` 并做集成回归；
2. 授权启动 **G2（PoC-02）**：锁定 `Omnia dev` 提交与 `sing-box` 版本，在标准 Debian 上开展 `veth`/TUN 防回环与方案 A/B 对照实测。

# Nexvia — HANDOFF

日期：2026-12-13
阶段：PoC-00C-H（N3710 实验机只读核查、网口映射、防重叠拓扑、恢复脚本与 G0-V/H 检查完成；等待交互提权落盘与物理接线；分支 `poc/g1-network` 尚未合并 `dev`）。

## 事实及证据
- **前置继承状态**：`PoC-01A` / `PoC-01B-W` 在 `poc/g1-network`（`2260479`，CI Run `48983779372` success）已完成 WSL2 隔离 G1 全量 `W` 与 G2 前置共 12 项 42 用例验证；本轮按授权延续 `poc/g1-network` 开展 **PoC-00C-H**，未修改 `dev`（`4bc5bc2`）或 `main`（`1c896eb`）。
- **N3710 实机只读核查与往返验证（`poc/n3710/deploy_roundtrip.py`）**：
  - 连接方式：WSL2 经专用密钥 `~/.ssh/id_ed25519_nexvia` 连接 `miozen@10.10.10.107`；已校验 `SHA256SUMS.staging` 上传至 `~/nexvia-lab/staging/` 并回传脱敏基线证据至 `evidence/poc-00c-h/nexvia-lab-baseline.{json,md}`（公网 IPv6 前缀已自动脱敏为 `<REDACTED_PUBLIC_V6>`）。
  - 实机基线：`nexvia-lab`，`Debian GNU/Linux 13 (trixie)` `13.8`，内核 `6.12.117+deb13-amd64`，4 核 / 7848 MiB RAM / 59G SATA（根分区可用 50.1 GiB），APT `debian.list` 正常，`systemd 257.13-1~deb13u1`、`iproute2 6.15.0-1`、`nftables 1.1.3-1`、`ifupdown`、`dhcpcd-base`、`openssh-server` 已装；**未安装 Docker、未加载 `br_netfilter`、未安装 `systemd-resolved`**、`systemd-networkd` 已预装处于 `disabled`/`inactive`；无特权 `unshare -Urn`（`veth`+`bridge vlan_filtering=1`+`nft`）实测通过。
  - 四网口实测：`enp1s0`（`0000:01:00.0`，`00:e1:90:10:10:0e`，DOWN）、`enp2s0`（`0000:02:00.0`，`00:e1:90:10:10:0f`，DOWN）、`enp3s0`（`0000:03:00.0`，`00:e1:90:10:10:10`，DOWN）、`enp4s0`（`0000:04:00.0`，`00:e1:90:10:10:11`，UP，`10.10.10.107/24`），均使用 `r8169` 且带 3 个 LED sysfs 节点。
- **防 `10.10.10.0/24` 生产重叠隔离与恢复机制（`poc/n3710/README.md`、`prep_host_root.sh`）**：
  - `enp4s0` 专作 SSH/APT 管理口，严禁入桥或发布 DHCP/RA；`enp1s0`=`WAN1`、`enp2s0`=`LAN1`、`enp3s0`=`LAN2/VLAN/WAN2`。
  - 制备 `/var/backups/nexvia-baseline/` 基线快照、非 Docker 最小包安装列表（`dnsmasq-base ppp conntrack tcpdump ethtool curl jq chrony`）及独立于 SSH 的 120s `systemd-run` 自动回退工具（`nexvia-lab-rollback` / `nexvia-lab-timed-apply`）。
- **G0-V/H 准入检查状态**：`G0-H-01～03` 已 `PASS`；`G0-H-04/05` 为 `PENDING_PRIVILEGED_PREP`（`miozen` 当前无免密 `sudo`，待用户交互执行 `prep_host_root.sh --prepare`）；`G0-H-06` 为 `PENDING_WIRING`（三口待接线与 `ethtool -p` 定位）。
- **边界保持**：未修改 J4125 生产网与 WSL/Windows 网络，未提前安装 Docker，未开始业务代码，未篡改 `SHA256SUMS` 与 `docs/history/*`。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 仓库可见性提醒：`miozen/nexvia` 仍为 `public`（`private: false`），待用户确认。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `4bc5bc2`；当前任务分支 `poc/g1-network`（最新 commit 与远程/CI 状态以本轮六部分汇报为准）。

## 当前阻塞及下一步
1. 用户在 `nexvia-lab` 交互提权运行 `sudo bash ~/nexvia-lab/staging/prep_host_root.sh --prepare`，完成三网口物理隔离接线并运行 `ethtool -p` 贴签；
2. 重跑 `python3 poc/n3710/deploy_roundtrip.py` 验证 `G0-H-01～06` 全绿后，按授权启动 **PoC-01V/H**（Pre-Docker 基线实测 → Docker 安装前后对照），并同步确认 `poc/g1-network` 合并 `dev` 时机。

# N3710 (`nexvia-lab`) PoC-00C-H 实机只读基线与 G0-V/H 准入报告

- **采集时间 (UTC)**：2026-12-13T01:12:01Z
- **主机名 / 架构 / 内核**：`nexvia-lab` / `x86_64` / `6.12.117+deb13-amd64`
- **发行版**：`Debian GNU/Linux 13 (trixie)`（`debian_version=13.8`）
- **硬件资源**：4 vCPU，7848 MiB RAM，根分区 `53.8 GiB`（可用 `49.8 GiB`），BIOS `American Megatrends Inc. 5.11`

## 1. 物理网口映射与当前链路

| 接口 | PCI 槽位 | MAC 地址 | 驱动 | 当前状态 | 当前地址 | LED 节点数 |
|---|---|---|---|---|---|---:|
| `enp1s0` | `0000:01:00.0` | `00:e1:90:10:10:0e` | `r8169` | `down` (`carrier=0`) | 无 | 3 |
| `enp2s0` | `0000:02:00.0` | `00:e1:90:10:10:0f` | `r8169` | `down` (`carrier=0`) | 无 | 3 |
| `enp3s0` | `0000:03:00.0` | `00:e1:90:10:10:10` | `r8169` | `down` (`carrier=0`) | 无 | 3 |
| `enp4s0` | `0000:04:00.0` | `00:e1:90:10:10:11` | `r8169` | `up` (`carrier=1`) | `10.10.10.107/24`, `<REDACTED_PUBLIC_V6>/128`, `<REDACTED_PUBLIC_V6>/64`, `fe80::6328:408d:2c36:5992/64` | 3 |

## 2. 内核能力与纯净基线状态
- `unshare -Urn`（`veth` + `bridge vlan_filtering=1` + `nft`）：`True`
- `/dev/net/tun` 存在：`True`
- `br_netfilter` 已加载：`True`（保留 Docker 前纯净基线）
- 宿主转发：`ipv4=0` / `ipv6=0`

## 3. 软件版本与 APT 候选核查

| 软件包 | 已安装版本 | APT 候选版本 | 阶段归属 |
|---|---|---|---|
| `systemd` | `257.13-1~deb13u1` | `257.13-1~deb13u1` | 基础系统 |
| `iproute2` | `6.15.0-1` | `6.15.0-1` | 基础系统 |
| `nftables` | `1.1.3-1` | `1.1.3-1` | 基础系统 |
| `ifupdown` | `0.8.44+deb13u1` | `0.8.44+deb13u1` | 基础系统 |
| `dhcpcd-base` | `1:10.1.0-11+deb13u5` | `1:10.1.0-11+deb13u5` | 基础系统 |
| `openssh-server` | `1:10.0p1-7+deb13u4` | `1:10.0p1-7+deb13u4` | 基础系统 |
| `dnsmasq-base` | `2.91-1+deb13u2` | `2.91-1+deb13u2` | PoC-00C-H 最小前置 |
| `ppp` | `2.5.2-1+1` | `2.5.2-1+1` | PoC-00C-H 最小前置 |
| `conntrack` | `1:1.4.8-2` | `1:1.4.8-2` | PoC-00C-H 最小前置 |
| `tcpdump` | `4.99.5-2` | `4.99.5-2` | PoC-00C-H 最小前置 |
| `ethtool` | `1:6.14.2-1` | `1:6.14.2-1` | PoC-00C-H 最小前置 |
| `curl` | `8.14.1-2+deb13u7` | `8.14.1-2+deb13u7` | PoC-00C-H 最小前置 |
| `jq` | `1.7.1-6+deb13u4` | `1.7.1-6+deb13u4` | PoC-00C-H 最小前置 |
| `chrony` | `4.6.1-3+deb13u2` | `4.6.1-3+deb13u2` | PoC-00C-H 最小前置 |
| `docker.io` | `26.1.5+dfsg1-9+deb13u1+b1` | `26.1.5+dfsg1-9+deb13u1+b1` | 延迟至 Docker 对照阶段 |
| `docker-compose` | `(none)` | `2.26.1-4` | 延迟至 Docker 对照阶段 |

## 4. G0-V/H 准入检查汇总

| 门禁项 | 检查内容 | 状态 | 实测详情 |
|---|---|---|---|
| `G0-H-01` | 标准 Debian 13 amd64 裸机基线、4×Realtek 千兆网口与 SSH 通道 | **PASS** | Debian GNU/Linux 13 (trixie) (13.8), 4×r8169, ssh=active |
| `G0-H-02` | 内核网络能力与无特权隔离命名空间能力 | **PASS** | unshare_veth_bridge_nft=True, dev_tun=True, br_netfilter_loaded=True |
| `G0-H-03` | Docker 安装前纯净 Debian 基线保留 | **WARN** | docker_installed=True, br_netfilter_loaded=True, systemd-resolved=inactive |
| `G0-H-04` | APT 软件源与最小 G1 必需软件包 | **PASS** | all minimal G1 packages installed |
| `G0-H-05` | 不可变基线快照与 120 秒独立恢复机制落盘 | **INSTALLED_DIR_0750_NON_ROOT** | rollback+timed_apply installed and /var/backups/nexvia-baseline exists (0750 root:root; unreadable to non-root probe without recovery-manifest.json) |
| `G0-H-06` | 物理多口隔离接线与机箱标签识别 (enp1s0/enp2s0/enp3s0) | **PENDING_WIRING** | wired=['enp4s0'], unwired=['enp1s0', 'enp2s0', 'enp3s0']; enp4s0 dedicated to MGMT (10.10.10.107/24) |

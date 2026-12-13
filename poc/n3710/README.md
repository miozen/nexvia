# N3710（`nexvia-lab`）PoC-00C-H 实验机准备与隔离拓扑规范

本目录保存 Nexvia N3710 隔离物理实验机（`nexvia-lab`，标准 Debian 13.8 amd64）的 **PoC-00C-H** 能力探针、物理网口映射、防生产网段重叠隔离拓扑、恢复机制与 SSH/SCP 往返验证脚本，供后续 **PoC-01V/H** 使用。

> **核心安全红线**：现用生产 J4125 LAN 与 Nexvia 产品默认 LAN1 同为 `10.10.10.0/24`。在任何情况下，**严禁**将当前接入生产网的 `enp4s0` 加入 `br_lan*` 网桥，**严禁**向 `enp4s0` 发送 DHCP Offer/ACK 或 IPv6 RA，**严禁**修改 J4125 路由器或破坏 `miozen@10.10.10.107` SSH 管理通道。

---

## 1. 实测硬件与纯净 Debian 基线摘要

通过 SSH（`id_ed25519_nexvia`）只读采集的真实基线（详细机器可读报告见 [../../evidence/poc-00c-h/nexvia-lab-baseline.md](../../evidence/poc-00c-h/nexvia-lab-baseline.md)）：

- **主机名 / OS / 内核**：`nexvia-lab` / `Debian GNU/Linux 13 (trixie)` `13.8` / `6.12.117+deb13-amd64`
- **CPU / 内存 / 存储**：4 核（N3710）/ 7848 MiB RAM / 59 GiB SATA（`/dev/sda1` 976M EFI，`/dev/sda2` 55G ext4 仅用 2%，`/dev/sda3` 3G swap）
- **APT 软件源**：`/etc/apt/sources.list.d/debian.list` 配置有效（`trixie` / `trixie-updates` / `trixie-security`，`main non-free-firmware`）
- **纯净基线关键状态**：
  - `docker.io` / `docker-compose`：**未安装**；`br_netfilter`：**未加载**（`/proc/sys/net/bridge` 不存在），保持纯净 Docker 前对比基线；
  - `systemd-resolved`：**未安装**（无 53 端口冲突）；
  - `systemd-networkd`：二进制已预装（`systemd 257.13-1~deb13u1`），当前 `disabled`/`inactive`；现网仅由 `ifupdown` + `dhcpcd` 托管 `enp4s0`；
  - 内核支持：`CONFIG_NET_NS=y`、`CONFIG_BRIDGE=m`、`CONFIG_BRIDGE_VLAN_FILTERING=y`、`CONFIG_VLAN_8021Q=m`、`CONFIG_NF_TABLES=m`、`CONFIG_NFT_CT=m`、`CONFIG_NFT_NAT=m`、`CONFIG_TUN=m`（`/dev/net/tun` 存在）、`CONFIG_PPP=m`、`CONFIG_PPPOE=m`、`CONFIG_IP_MULTIPLE_TABLES=y`、`CONFIG_IPV6_MULTIPLE_TABLES=y`、`CONFIG_IPV6_SUBTREES=y`，且无特权 `unshare -Urn`（`veth` + `bridge vlan_filtering=1` + `nft`）已实测通过。

---

## 2. 物理网口映射与防生产冲突隔离拓扑

### 2.1 四网口硬件清单与角色分配

| Linux 接口 | PCI 地址 | MAC 地址 | 驱动 / 芯片 | LED Sysfs | 当前链路 | 实验角色分配与安全约束 |
|---|---|---|---|---|---|---|
| `enp4s0` | `0000:04:00.0` | `00:e1:90:10:10:11` | `r8169` (`10ec:8168` rev 07) | `enp4s0-{0..2}::lan` | **UP** (`10.10.10.107/24`) | **专用 SSH 管理口 + APT 受控通道（MGMT）**：保留现有 `ifupdown`/`dhcpcd` 链路；**禁止桥接、禁止绑定 `dnsmasq` DHCP/RA、防火墙强制最优先放行 `tcp/22`** |
| `enp1s0` | `0000:01:00.0` | `00:e1:90:10:10:0e` | `r8169` (`10ec:8168` rev 07) | `enp1s0-{0..2}::lan` | DOWN（未接线） | **实验 WAN1**：接独立隔离上游对端（模拟 ISP DHCP/PPPoE/IPv6-PD/光猫），**严禁反向连通生产网 DHCP/RA** |
| `enp2s0` | `0000:02:00.0` | `00:e1:90:10:10:0f` | `r8169` (`10ec:8168` rev 07) | `enp2s0-{0..2}::lan` | DOWN（未接线） | **实验 LAN1（`br_lan1`）**：仅接物理隔离的测试终端或独立测试交换机；测试默认 `10.10.10.1/24` 时须确保 `br_lan1` 与 `enp4s0` 路由表/接口彻底隔离（见 §2.2） |
| `enp3s0` | `0000:03:00.0` | `00:e1:90:10:10:10` | `r8169` (`10ec:8168` rev 07) | `enp3s0-{0..2}::lan` | DOWN（未接线） | **实验 LAN2 / VLAN Trunk / WAN2**：用于多 LAN（`10.10.20.1/24`）、802.1Q Trunk（VID 10/20）或双 WAN 第二上游（`T01-08`） |

> 注：实测确认 N3710 板载 `r8169`（`10ec:8168` rev 07 / 内核 `6.12.117+deb13-amd64`）执行 `ethtool -p` 返回 `Cannot identify NIC: Operation not supported`。该现象符合 `TECH §3.1` 与 `T01-02`（`NET-01`）预期（不为特定网卡假定 `ethtool -p` 必然可用）。机箱面板与 `enp1s0`–`enp3s0` 的物理映射可通过单口逐一插线观察链路变化（`bash ~/nexvia-lab/staging/prep_host_root.sh --identify-by-link` 或 `ip -br link show`）及测试 `/sys/class/leds/enp*s0-0::lan` 贴签确认。

### 2.2 `10.10.10.0/24` 网段重叠安全隔离方案

因为生产网（`enp4s0`：`10.10.10.107/24`，网关 `10.10.10.1`）与 Nexvia 默认 LAN1（`10.10.10.1/24`）**完全重叠**，PoC-01V/H 严格采用以下两阶段隔离策略：

1. **阶段 A（默认无冲突并发调试模式，保持 `enp4s0` 全程在线）**：
   - 涉及需要 `enp4s0` 持续维持 SSH 管理且测试多口桥/VLAN/PPPoE/PD/路由策略时，N3710 的 `br_lan1` 暂使用独立不重叠实验网段（或将 `br_lan1` + `enp2s0` + `enp1s0` 放入独立 Linux `network namespace` / VRF / 策略路由表），彻底杜绝本机路由表与 `enp4s0` 的 `10.10.10.0/24` 发生直连掩码冲突或抢占 WSL SSH 回程路由；
2. **阶段 B（默认产品 LAN1 `10.10.10.1/24` 实机独占验证，G1/T01-01/T05-03）**：
   - 将 N3710 `enp4s0` 的生产网线临时改为独立管理地址网段（例如直连测试 PC 独立网口 `192.168.250.2/24` ↔ N3710 `enp4s0` `192.168.250.1/24`），或直接通过物理隔离的 `enp2s0` 测试终端与本地控制台验证 `br_lan1` `10.10.10.1/24` + `.100–199` DHCP 池；
   - 测试完成后立即通过恢复机制还原 `enp4s0` 为生产 LAN DHCP 客户端并验证 SSH 恢复。

---

## 3. 必要工具准备与纯净基线策略（Docker 前后对照）

1. **阶段一（Pre-Docker 纯净 Debian 基线，PoC-00C-H / PoC-01V/H 前置）**：
   - 仅安装 G1 与 G2 前置必需的基础网络及诊断包：`dnsmasq-base`、`ppp`、`conntrack`、`tcpdump`、`ethtool`、`curl`、`jq`、`chrony`（均已确认在 `trixie` 官方源可用）。
   - **明确不安装** `docker.io` / `docker-compose` / `iptables-persistent`，不提前安装 `sing-box`、`PaoPaoDNS` 等可选组件。
2. **阶段二（Docker 安装前后对照验证，PoC-01V/H 末尾 / TV01 / TV07 / TV08）**：
   - 先在纯净无 Docker 状态完成 `systemd-networkd`、`PPPoE`、`DHCPv6-PD`、默认 LAN 桥接、`br_lan1` Hairpin NAT 及基础防火墙实测并记录证据；
   - 再授权安装 `docker.io` 与 `docker-compose`，对比安装前后 `lsmod`（是否加载 `br_netfilter`）、`sysctl net.bridge.bridge-nf-call-*`、`nft list ruleset`、`br_lan1` 桥接 Hairpin NAT 及跨 LAN/ACL 行为。

---

## 4. 四层防失联与恢复机制

为确保实验过程中不把 `nexvia-lab` 锁死在不可恢复状态，[prep_host_root.sh](prep_host_root.sh) 提供如下受控恢复体系（等待用户以 `sudo` 审计执行）：

1. **不可变基线快照（`/var/backups/nexvia-baseline/`）**：打包备份原始 `/etc/network/interfaces*`、`/etc/systemd/network/`、`/etc/resolv.conf`、`/etc/nftables.conf` 与链路/路由快照；
2. **SSH 管理通道强保活规则**：所有实验 `nftables` 表均在最高优先级链明确保留 `iifname "enp4s0" tcp dport 22 accept` 及已建立回程，且实验脚本校验禁止将 `enp4s0` 写入任何 `bridge` 或 `dnsmasq --interface`；
3. **独立于 SSH 的 120 秒自动回退触发器（`nexvia-lab-timed-apply` + `nexvia-lab-rollback`）**：通过 `systemd-run --unit=nexvia-lab-rollback --on-active=120s` 在独立 systemd transient timer 启动倒计时；若实验网络变更导致管理失联、120 秒内未收到人工或脚本取消信号，定时器自动清理实验 `nftables` 表、停止实验 `dnsmasq`/`pppd`、还原 `/var/backups/nexvia-baseline/` 并拉起 `enp4s0` 网络；
4. **物理兜底**：保留本地显示器/键盘控制台与 Debian 13.8 NETINST 启动救援 U 盘。

---

## 5. 脚本清单与用法

| 文件 | 运行位置与权限 | 用途 |
|---|---|---|
| [probe_lab.py](probe_lab.py) | `nexvia-lab`（普通用户 `miozen`） | 只读采集硬件、网口、内核、服务、包候选、`unshare -Urn` 与 G0-V/H 准入矩阵（零宿主改动） |
| [prep_host_root.sh](prep_host_root.sh) | `nexvia-lab`（需用户显式 `sudo` 执行） | 创建基线快照、安装非 Docker 最小网络包、部署 120s 回退脚本，以及 `ethtool -p` 网口定位 |
| [deploy_roundtrip.py](deploy_roundtrip.py) | WSL2 开发机（经 SSH/SCP） | 计算 SHA256、上传至 `~/nexvia-lab/staging/`、远端校验 hash、执行只读基线采集并回传脱敏报告 |
| [dhcpv6_pd_sim.py](dhcpv6_pd_sim.py) | `nexvia-lab`（由实验脚本调用） | RFC 8415 DHCPv6 IA_PD/IA_NA + ICMPv6 RA 模拟上游 |
| [run_poc01_vh.py](run_poc01_vh.py) | `nexvia-lab`（`sudo` 执行） | **PoC-01V/H** G1 实机验证与 Pre/Post-Docker 对照套件 |
| [run_poc02_vh.py](run_poc02_vh.py) | `nexvia-lab`（`sudo` 执行） | **PoC-02V/H** G2 实机联合验证（`sing-box v1.15.0-beta.1`、`nft_fib_inet`、`bridge-nf-call-iptables=0` Hairpin、`/56` PD、双 WAN、10k+ CIDR、实线吞吐与 `pppd` D56/D79） |

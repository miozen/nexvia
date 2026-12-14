# Nexvia 双机正式产品实机验收操作手册（R5）

> **强制安全红线**：
> 1. **禁止未单独授权前擦盘 N3710**，更**禁止对当前生产运行的 J4125 执行任何破坏性测试**。
> 2. **严格按顺序验收**：必须先在隔离实验环境的 **N3710（64GB）** 上完成全部基础路由、安全、DNS、监控诊断、备份恢复与按需 Omnia 验收并签字确认后，方可安排 **J4125（16GB）** 的生产窗口切换与分别验收。
> 3. **同一产品、分别验收**：两台设备均基于同一套洁净 commit 与相同 SHA256 的 DEB/ISO 制品交付；任何容器/模拟验证均不替代物理机实测结论。

---

## 1. 离线定制 ISO 合成步骤（Debian 13 amd64 构建机）

在具备官方 `debian-13.x-amd64-netinst.iso`（或 DVD ISO）与 `xorriso` 的 Debian 13 构建环境执行：

```bash
# 1. 构建双 DEB 制品与离线本地组件仓（默认不含可选组件安装）
bash packaging/deb/build_debs.sh /tmp/nexvia-r5-debs
bash packaging/repo/build_local_repo.sh /tmp/nexvia-r5-debs /tmp/nexvia-r5-repo

# 2. 合成离线定制 ISO（自动校验 SYS-07 选盘保护与 D76 默认禁 SSH，并注入 GRUB/ISOLINUX preseed 引导）
bash packaging/iso/build_iso_recipe.sh \
  /path/to/debian-13-amd64.iso \
  /tmp/nexvia-r5-repo \
  /tmp/nexvia-debian13-amd64-offline.iso

# 3. 核对 ISO 与组件仓 SHA256SUMS
sha256sum -c /tmp/nexvia-debian13-amd64-offline.iso.sha256
(cd /tmp/nexvia-r5-repo && sha256sum -c SHA256SUMS)
```

---

## 2. N3710（64GB，隔离实验环境）正式产品实机验收清单

| 阶段 | 对应验收编号 | 必检项与实机判据 |
|---|---|---|
| **A. 离线安装与首启** | `SYS-07` / `SYS-09` / `AT01` | 从离线 ISO 启动选择 `Nexvia Debian 13 Offline Installer (Interactive Disk Selection)`；确认安装器**强制人工选盘并二次确认**；确认默认未安装 `ssh-server`；拔网线完成安装重启后，`nexvia-ctl`（root）与 `nexvia-api`（`User=nexvia`）自启，浏览器通过 LAN HTTPS（`https://10.10.10.1:8443`）完成首次初始化向导，WAN 侧拒绝管理访问。 |
| **B. 独立基础路由（零可选组件）** | `NET-01`～`08`、`SEC-01`～`07`、`DNS-01`/`03`/`04`/`05`/`06`、`POL-02`/`03`、`AT02`～`06` | 确认 `dpkg -l nexvia-omnia` 未安装；实测物理网口 `ethtool -p` 定位、单/双 WAN（DHCP/PPPoE/静态+光猫管理访问）、LAN 桥接、802.1Q VLAN、IPv6-PD/RA 零 NAT66、DHCP 租约与静态保留、ACL 拒绝规则立即断流、端口映射 DNAT 与可选 Hairpin、`dnsmasq`+`unbound`+`dnsdist` 独立解析、以及 **120 秒未确认自动真实回滚 Linux 配置**。 |
| **C. 对象/概览/监控/诊断/日志/备份** | `OVW-01`～`09`、`OBJ-01`～`08`、`MON-01`～`05`、`DIA-01`～`09`、`LOG-01`～`06`、`SYS-01`/`02`/`05`/`06`/`08`/`10`/`11`、`AT07`～`09` | 实测 `OBJ-08` 双栈国内 IP 库导入/坏包保旧/原子回退、`conntrack` 与有界 `tcpdump` 抓包（零残留进程与临时文件）、`journald` 256 MiB 预算、`age` 加密全量基础备份创建/解密校验与 `nexvia-rescue` 离线应急恢复。 |
| **D. 可选组件与 Omnia 全栈** | `POL-01`/`04`/`05`/`06`、`SYS-03`/`04`、`DNS-02`、`EXT-01`～`03`、`PRO-01`～`10`、`AT10`～`12` | 通过 `SYS-03` 从 `/var/lib/nexvia/local-repo/` 按需安装 `nexvia-omnia`；安装 `sing-box` 稳定版（推荐）或测试版，实测方案 A 双级转发（`cn_ip_v4`/`v6` 直连 + 非国内 `fwmark 0x10` 入 `px_in`/`tun0`）、D56/D79 接入故障回退与节点故障隔离语义、人工暂停保护、以及卸载 Omnia 后基础路由与网络零影响。 |

---

## 3. J4125（16GB，生产设备）分别验收与上线前门禁

1. **前置条件**：N3710 全部 `A`～`D` 项签字 PASS，且已导出 N3710 核验通过的 `age` 加密基础备份与物理控制台回退方案。
2. **16GB 磁盘空间峰值压测**：确认基础系统 + 本地组件仓 + 日志 256 MiB 上限 + 升级/备份留存后，根分区剩余空间持续满足 `>= 1024 MiB`（`components.MinFreeSpaceMiB` 与 `upgrade.MinFreeMarginBytes`）。
3. **分别验收**：在授权维护窗口完成 J4125 实机安装、异机网卡角色重绑恢复（`SYS-08`）、真实宽带 PPPoE/IPv6-PD 拨号与生产业务切换验证，记录完整证据至 `evidence/` 后方可切出 `release/*` 分支。

# Nexvia · `L4-Full：Nexvia 基础系统离线 ISO 构建与完整安装验收` 报告与 N3710 安装指南

- **验收日期**：2026-12-15（Asia/Shanghai）
- **候选基线与任务分支**：基于 `dev` `41100f1`（文档基线 `3e88ac8`）建任务分支 `feature/l4-full-offline-iso`
- **上位决策与契约**：
  - [DECISIONS.md](../DECISIONS.md)（`D81`、`D82`、`ENG-D02`、`ENG-D03`）
  - [IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](../IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)
  - [PRF_REV_CROSS_REGRESSION_REPORT.md](PRF_REV_CROSS_REGRESSION_REPORT.md)

---

## 1. 测试制品清单与完整 SHA256（持久化路径）

离线测试 ISO 及同基线 DEB 产物保存在本机持久化目录 `~/nexvia-iso-artifacts/`（不入 Git 仓库，WSL 重启不丢失）：

| 制品 | 大小 | SHA256 | 说明 |
|---|---:|---|---|
| `~/nexvia-iso-artifacts/nexvia-base-0.18.0-l4full-debian13-amd64.iso` | 844 MB | `dba5e2d16937893d19b7b1d42237f69d9d5cc67580bbe3ef0adabc3e64ea173a` | 基于官方 `debian-13.8.0-amd64-netinst.iso`（`3770c7a5...`），UEFI + Legacy BIOS 双引导，内嵌 `nexvia-base` + 178 个 Debian 13 离线传递依赖（含 `dbus`、`dns-root-data`、`firmware-realtek`、`firmware-misc-nonfree`、`sudo` 及按需 `openssh-server`） |
| `~/nexvia-iso-artifacts/nexvia-base_0.18.0-l4full_amd64.deb` | 12 MB | `ca7f2968303d5e2b12f2cb391b5ad6d6595f132a01e8280322abeb6041ee5431` | 正式基础系统 DEB（`l4_full_candidate`，零可选组件） |
| `~/nexvia-iso-artifacts/nexvia-omnia_0.5.0-r5_amd64.deb` | 3.8 MB | `04613bd441705517d20691aba3cf13252f7a97031c30b8ea5841edb6f4b17e18` | 随仓提供但**默认不安装**，在 `repo-manifest.json` 明确标注 `release_status: preview_unverified_prf04`、`verified_for_production: false` |

---

## 2. 本轮 `L4-Full` 真实 KVM 实测发现并根治的 5 项实机级缺陷

以下 5 项缺陷均无法被容器测试发现，但在真实断网 QEMU/KVM 装机与 PID 1 `systemd` 首次冷启中被精确拦截并彻底修复：

1. **引导参数 `auto=true` 延迟 `preseed` 加载**：原配置导致安装器在读取 `/cdrom/preseed.cfg` 前弹出语言/键盘/用户交互；改为 `locale=en_US.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg` 并以不可匹配密码哈希 + `late_command` 执行 `passwd -l root`，自动跳过 Debian 内部配置且无公开默认密码。
2. **`partman/confirm boolean false` 缺少 `seen false` 导致无限循环**：原 `preseed` 未设置 `seen false`，导致操作员选择 `1: Yes` 确认擦盘后仍被强制弹回分区菜单；补齐 `seen false` 后实测“先取消（`2: No`）安全返回不擦盘 → 再确认（`1: Yes`）正常写入”。
3. **`netinst` 断网环境下 `tasksel standard` 与 `in-target` 外部管道失败**：改为空 `tasksel` + `apt-setup/services-select` 置空，并在 `in-target` 内部执行 `dpkg-query` 管道校验，实现 100% 零网络装机。
4. **极简 Debian 13 缺少 `dbus` 与 `dns-root-data` / `/etc/unbound/nexvia`**：首次初始化时实测触发 `networkctl reload` 缺少系统总线与 `unbound.service` 缺少工作目录/信任锚；已将 `dbus` 与 `dns-root-data` 纳入 `nexvia-base` 依赖及离线仓、`postinst` 创建 `/etc/unbound/nexvia`，并将 `unbound`/`dnsdist` 配置生效改为 `restart`。
5. **`nexvia-api.service` 同步重启中断首次初始化响应**：修正 `internal/adapter/exec.go` 仅比较有效 `NEXVIA_API_LISTEN=` 行并在实际变更时延迟 500ms 异步重启，确保 HTTPS 443 首次初始化稳定返回 `200 OK`。

---

## 3. 隔离 QEMU/KVM 完整安装与运行态验收结果（同 ISO `dba5e2d1...`）

可复现脚本：[verify_l4full_install.py](../../packaging/iso/verify_l4full_install.py) 与 [verify_l4full_runtime.py](../../packaging/iso/verify_l4full_runtime.py)。

| 验收项 | 结果 | 真实观测证据 |
|---|---|---|
| **断网引导、交互选盘、取消与确认擦盘** | **PASS** | `PART_A_OFFLINE_INSTALL: PASS`（`-netdev user,restrict=on` 零网络；自动跳过语言/镜像/tasksel/普通用户；先 `2=No` 安全取消返回，再 `1=Yes` 写入；`late_command` 离线校验 `SHA256SUMS` 并安装 `nexvia-base` + 178 个离线依赖） |
| **UEFI + Legacy BIOS 双引导** | **PASS** | Legacy ISOLINUX 菜单与 UEFI OVMF（`OVMF_CODE_4M.fd`）实测均可引导 ISO；`build_iso_recipe.sh` 强制双注入回读通过 |
| **真实 PID 1 `systemd` 开机自启** | **PASS** | 卸载 ISO 从已安装 `qcow2` 冷启，经独立维护 SSH 实查 7 项核心服务全部 `active`（`nexvia-ctl`、`nexvia-api`、`nexvia-dnsmasq`、`unbound`、`dnsdist`、`nftables`、`systemd-networkd`） |
| **本地控制台可信绑定 WAN/LAN（无公开默认密码）** | **PASS** | `tty1` `nexvia-console.service` 交互绑定 `LAN=ens3`（`10.10.10.1/24`）+ `WAN=ens4`（DHCP）；`passwd -S root` 确认为 `L`（已锁定） |
| **LAN 客户端真实 DHCP 获取** | **PASS** | `tap_lan` 真实客户端从 `nexvia-dnsmasq` 获取动态租约 `10.10.10.182`（`10.10.10.100–199` 池内） |
| **HTTPS 443 管理界面与首次管理员初始化** | **PASS** | 访问 `https://10.10.10.1` 返回零 CDN SPA，完成 `/api/v1/init/apply` 创建超管并 Argon2id 登录 + CSRF 拦截生效 |
| **WAN DHCP 联网与 WAN 443 隔离** | **PASS** | `ens4` 从 `tap_wan` 获取 `192.0.2.10/24` 并 `ping 192.0.2.1` 通；WAN 侧访问 `https://192.0.2.10` 被 `nftables` `input_guard` 丢弃 |
| **高风险管理变更拦截与回退** | **PASS** | 直接修改管理 LAN IP 被后端 `409` 拦截，`POST /api/v1/system/maintenance/rollback` 真实恢复 `last_good` v2 |
| **独立 Debian 维护账号按需开启与撤销（`D82`）** | **PASS** | 默认 22 端口关闭；经 `POST /api/v1/system/maint-ssh` 启用 `nexvia-maint`（离线自装 `openssh-server` + `ed25519` 公钥 + `sudo`）并真实 SSH 登录执行 `sudo` 核查；撤销后 22 端口立即关闭 |
| **零 Omnia / 零 Docker 独立运行** | **PASS** | API `/api/v1/components` 与 `dpkg-query` 均证实 `nexvia-omnia` 与 `docker.io` 未安装 |
| **整机重启配置持久化** | **PASS** | QEMU `system_reset` 完整重启后 `systemd` 自动拉起全部服务，`initialized=true` 与超管登录及网络配置完整保留 |

### 诚实定界：留待隔离 N3710 物理机（`L5`）承担的剩余验收项
1. **真实 PPPoE 拨号、运营商 IPv6-PD 前缀委派与真实多网口客户端转发压测**：本轮 KVM 容器未接入真实 ISP PPPoE/IPv6-PD 链路，留待隔离 N3710（4×Realtek `r8169`）实测。
2. **桌面与 390px 窄屏真实浏览器交互**：本轮已验证 `vue-tsc`、`vite build` 零 CDN 与 HTTPS 443 真实提供 SPA；实际交互与窄屏视觉体验可在 N3710 接入后直接通过用户浏览器验收。
3. **实体多硬盘选盘、Realtek `r8169` 物理网口驱动与断电来电自启**：须在 N3710 物理机授权窗口实测。

---

## 4. U 盘制作与 N3710 隔离安装说明（待用户授权后执行）

### 4.1 校验 ISO 与写入 U 盘
1. **核对 SHA256**（须与本报告一致）：
   ```bash
   sha256sum ~/nexvia-iso-artifacts/nexvia-base-0.18.0-l4full-debian13-amd64.iso
   # 期望：dba5e2d16937893d19b7b1d42237f69d9d5cc67580bbe3ef0adabc3e64ea173a
   ```
2. **制作启动 U 盘（推荐 Rufus DD 模式 / Ventoy / `dd`）**：
   - Windows：使用 Rufus 选择 ISO，写入模式选择 **DD 镜像模式**（支持 UEFI + Legacy BIOS）。
   - Linux：`sudo dd if=nexvia-base-0.18.0-l4full-debian13-amd64.iso of=/dev/sdX bs=4M status=progress oflag=sync`（务必核对 `/dev/sdX` 为 U 盘）。

### 4.2 N3710 标准离线安装流程（`D82`）
1. **物理隔离**：确认 N3710 与 J4125 生产网段隔离，仅接显示器、键盘与测试网线（安装期间无需插网线）。
2. **U 盘引导**：开机按引导快捷键选择 U 盘（UEFI 或 Legacy 均可），默认高亮项为 `Nexvia Debian 13 Offline Installer (Interactive Disk Selection)`，回车进入。
3. **选盘并确认擦除**：安装器会自动跳过语言、键盘、网络、软件源与普通账号创建，直接停在磁盘分区确认界面；核对目标盘（N3710 64GB SSD），选择 `Finish partitioning` 并显式选择 `Yes` 确认写入。
4. **自动安装并重启**：全离线安装 Debian 13 底座与 `nexvia-base` 及全部依赖，完成后拔出 U 盘自动重启。
5. **本地控制台绑定 WAN/LAN**：开机后 `tty1` 自动显示 `Nexvia Local Trusted Console`（无公开默认密码），按 `1` 输入 LAN 物理口（如 `enp1s0`）与 WAN 物理口（如 `enp2s0`，默认 DHCP）。
6. **Web 初始化与联网**：测试电脑接 LAN 口自动获取 `10.10.10.100–199` 地址，浏览器访问 `https://10.10.10.1` 设置首个 Web 超级管理员，并按需在 `NET-02` 配置 DHCP 或 PPPoE 联网；如需底层排查，可在 `SYS-09 权限与访问管理` 按需开启独立 Debian 维护账号（`nexvia-maint` + SSH 公钥 + `sudo`），用完立即撤销。

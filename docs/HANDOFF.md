# Nexvia — HANDOFF

日期：2026-12-16
阶段：**已完成 `CON-BOOT-FIX：本地控制台中文渲染、全局接口产品化展示与启动网络等待稳定性专项整改`**（分支 `fix/console-fbterm-nic-boot`，基于已合入 `UI-D41` 的 `dev` `5dc74d9`；未擦除 N3710，未操作 J4125，未重建正式发布 ISO）。

## 本轮 `CON-BOOT-FIX` 完成摘要

1. **轻量化中文控制台（FbTerm + 文泉驿微米黑，零桌面环境）**：
   - [build_debs.sh](../packaging/deb/build_debs.sh) 新增 `/usr/local/sbin/nexvia-console-launch`，依赖仅增加 `fbterm`、`fonts-wqy-microhei`、`fontconfig`（12 个离线 `.deb` 共 5.2 MB），本地帧缓冲终端默认清晰渲染简体中文，串口/无 `/dev/fb0`/缺字库时自动无错回退纯 ASCII 英文（`NEXVIA_CONSOLE_LANG=en`），保留 `[L]` 实时切换；严格保持 `SHELL=/usr/sbin/nologin`、无默认密码、默认关闭 SSH。
   - [preseed-nexvia.cfg](../packaging/iso/preseed-nexvia.cfg) 自动写入 `GRUB_GFXPAYLOAD_LINUX="1024x768x16,800x600x16,keep"` 以兼顾 UEFI 与 Legacy BIOS 帧缓冲。
2. **全局接口名称与物理网卡产品化展示（`D84 / UI-D42`）**：
   - [exec.go](../internal/adapter/exec.go)、[main.go](../cmd/nexvia-rescue/main.go)、[main.go](../cmd/nexvia-api/main.go)、[nic.ts](../web/src/core/nic.ts)、[OverviewPanel.vue](../web/src/core/OverviewPanel.vue)、[BaseRoutingPanel.vue](../web/src/core/BaseRoutingPanel.vue)、[FullBaseNetworkPanel.vue](../web/src/core/FullBaseNetworkPanel.vue)：统一使用 `WAN1`/`LAN1` 逻辑名与 `enp1s0`/`ens3` 真实物理网卡名，普通界面与绑口菜单彻底隐藏 `br_lan1`/`br_lan2`/`lo`；控制台支持逗号分隔多口桥接（如 `ens3,ens5`）并按产品规范展示绑定/桥接口数、管理 IP 与速率。
3. **启动网络等待架构修复（消除 `Failed to start systemd-networkd-wait-online.service`）**：
   - 移除 `--any --timeout=5` 临时 override，在 [build_debs.sh](../packaging/deb/build_debs.sh)、[render.go](../internal/adapter/render.go)、[main.go](../cmd/nexvia-rescue/main.go) 中确立路由器正确网络语义：`20-nexvia-br_lan*.network` 使用 `ActivationPolicy=always-up` + `RequiredForOnline=no-carrier` + `ConfigureWithoutCarrier=yes`；LAN 成员口/VLAN/WAN 使用 `RequiredForOnline=no`；未绑定物理口由 `99-nexvia-unused.network`（`Unmanaged=yes` + `RequiredForOnline=no`）兜底。
4. **隔离 Debian 13 KVM 验证与真实 VGA 截图（[verify_conboot_kvm.py](../packaging/iso/verify_conboot_kvm.py) → `CON_BOOT_KVM_VERIFICATION: PASS`）**：
   - 零网线启动 `0` 失败单元、`systemd-networkd-wait-online.service` 为 `active`、`systemd-analyze` `6.410s`、`fbterm` 正常运行于 `tty1`；
   - 真实 VGA 帧缓冲截图留存于宿主机 `~/nexvia-iso-artifacts/conboot-vga-fbterm-{zh,en,bound-zh}.png`；
   - WAN 离线时 LAN DHCP（`10.10.10.109`）、HTTPS 443、本地 DNS 与 `ens3+ens5` 桥接均正常；WAN 热插拔 `0.55s` 自动联网；连续 3 次冷启动网关/HTTPS `14.1s`、DNS `14.1s–15.62s`。
   - **待实机验收**：N3710 实体显示器 UEFI/Legacy 中文渲染与真实宽带环境下 `N3710-D06` 仍标记待物理机验收。

## 下一步停止点

- 等待用户审阅本轮代码、真实 VGA 帧缓冲中文截图与 KVM 验收报告；确认后可合入 `dev`，并按需授权构建包含 `fbterm + fonts-wqy-microhei` 离线依赖闭包的新版测试 ISO 交付 N3710 物理机实测，或继续开展下一阶段业务页面精修。

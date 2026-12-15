# Nexvia — HANDOFF

日期：2026-12-15
阶段：**已完成 `UI-R1A：基础运行及首启稳定性整改`（含 `D83 / UI-D40` 简体中文离线安装器与中文本地可信控制台）及 `UI-R1B：全局界面产品化`，并完成 Debian 13 KVM 隔离实测（含连续 3 次冷启动计时）、Go `-race`（19/19）、前端零 CDN 构建及真实浏览器（桌面 `1440×900` + 窄屏 `390×844`）可视化验收；当前停止等待用户验收，不自动进入 `UI-R2`**。

## 本轮 `UI-R1A` + `UI-R1B` + `D83` 完成摘要

1. **`UI-R1A：基础运行及首启稳定性整改`（KVM 隔离 Debian 13 实测 PASS，待 N3710 实机最终复核）**：
   - **`N3710-D01`（控制台 → Web 配置继承）**：`nexvia-rescue` 持久化 `/var/lib/nexvia/bootstrap_ports.json`，`/api/v1/init/status` 返回 `console_bound`，`/api/v1/init/apply` 自动继承控制台绑定的 `LAN/WAN/CIDR`，KVM 实测仅提交账号密码即完整保留 `WAN=ens4 DHCP` 与 `LAN=ens3 10.10.20.1/24`（零重复选口、零 WAN 丢失）。
   - **`N3710-D02`（自定义管理 LAN 网段）**：控制台支持交互修改管理 CIDR（默认仍 `10.10.10.1/24`），自动联动 `/etc/dnsmasq.d/nexvia.conf` 地址池、HTTPS 443 监听、TLS SAN 证书与防火墙；KVM 实测 `10.10.20.1/24` 下 LAN 客户端成功获取 `10.10.20.142` 并通过 HTTPS 443 访问。
   - **`N3710-D03`（`dnsdist` 首启与 DNS 链路）**：`nexvia-base` `postinst` 预置首启 `dnsdist.conf`（`127.0.0.1:5354`、`setSecurityPollSuffix("")`）与 `unbound-nexvia.conf`（`127.0.0.1:5335`），补齐 `dnsdist.service` → `unbound.service` 与 `nexvia-dnsmasq.service` → `dnsdist.service` 启动顺序；KVM 实测 7 项核心服务全部 `active`，UDP `53/5354/5335` 正常监听，真实 UDP 查询 `nexvia.home.arpa -> 10.10.20.1`。
   - **`N3710-D06`（冷启动网络恢复耗时排查与 3× 隔离冷启动）**：`systemd-networkd-wait-online.service` 配置 `--any --timeout=5`（解决未插线网口阻塞 120s 问题），并修复 `dnsdist` 离线 `secpoll` 阻塞及 `maint-ssh` Debian 13 `ssh.socket`/0 字节 hostkey/`usermod` 解锁三项实机问题；KVM 连续 3 次隔离冷启动实测：`systemd-analyze time` `9.856s`，三次重启网关/HTTPS 443/WAN DHCP 均在 `12.19s–12.20s` 恢复、真实 DNS 解析 `13.71s` 恢复。注：真实物理机 N3710 宽带环境下外网 DoT 上游（默认 `1.1.1.1:853`）在时钟未同步前的冷启动表现仍需在物理机复核。
   - **`D83 / UI-D40`（简体中文安装器与中文本地可信控制台）**：规范写入 [UI_SPECIFICATION.md](UI_SPECIFICATION.md)（§109）与 [DECISIONS.md](DECISIONS.md)；`preseed-nexvia.cfg` 与 `build_iso_recipe.sh` 默认 `zh_CN.UTF-8`；`nexvia-rescue -mode console` 升级为 8 项中文菜单 + `[L]` 中英文切换（含 `ethtool -p` 网卡闪灯识别、WAN/LAN 绑定与自定义 CIDR、WAN1 DHCP/静态/PPPoE、核心服务体检、重置管理访问、恢复 `last_good`、二次确认恢复出厂、重启/关机，严守无默认密码/无默认 SSH/不开放底层 Shell）。
2. **`UI-R1B：全局界面产品化`（浏览器真实视觉验收 PASS）**：
   - 落实 `UI-P01` 浅色冷灰蓝视觉体系（`web/src/styles/theme.css`）、可折叠浅色左侧栏（`218px`/`64px`）与简洁顶部栏（`web/src/App.vue`、`web/src/core/nav.ts`）；
   - `系统概览` 恢复为 `D65`/`UI-D34` 单首页九区域（`web/src/core/OverviewPanel.vue`），含原创 RJ45 物理网口图、5 秒增量真实 SVG 流量曲线、真实系统资源与组件状态、授权快捷跳转；
   - `InitWizard.vue` 支持展示并继承本地控制台配置，免重复绑定；
   - 全站 12 个业务面板清除暴露的内部编号（`OVW-01`～`SYS-11`、`Contract 1.0.0`、`D56/D79`、`D75`、`D82`、`nexvia-ctl`、`fwmark`、`last_good`）与已废止的 `J4125 16GB` 文案；隐藏 `EXT-04`/`EXT-05` 预留空壳菜单；
   - `OmniaMount.vue` / `OmniaWorkspace.vue` 仅统一外部视觉与术语，详细业务保留于 `PRF-04` 独立轨道。

## Git 与同步状态

- 当前分支：`feature/ui-r1-foundation-shell`（基于 `feature/l4-full-offline-iso` `2e3e82a` 切出；推送及 CI 结果见本轮汇报第五部分）。
- 阶段验证用 DEB 包已构建于 `/tmp/nexvia-uir1a-debs/nexvia-base_0.19.0-uir1_amd64.deb`（未重新制作正式发布 ISO，保留既有 `L4-Full` 测试 ISO）。

## 下一步停止点

- 当前停止等待用户验收 `UI-R1A` + `UI-R1B` + `D83` 成果，并授权合并及启动下一阶段 **`UI-R2：基础网络、安全与 DNS 业务页面产品化`**（范围详见 [UI_IMPL_REV_AUDIT.md](reviews/UI_IMPL_REV_AUDIT.md) 末尾计划与 [UI_PAGE_ACCEPTANCE_MATRIX.md](reviews/UI_PAGE_ACCEPTANCE_MATRIX.md)）。

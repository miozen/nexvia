# Nexvia · `UI-IMPL-REV：产品界面实现一致性专项审查` 报告与分批整改计划

- **审查日期**：2026-12-15（Asia/Shanghai）
- **审查代码基线**：`feature/l4-full-offline-iso`（`bc5a3c5`，基于 `dev` `41100f1`）
- **权威设计依据**：
  - [PRODUCT_REQUIREMENTS.md](../PRODUCT_REQUIREMENTS.md)（V0.75）
  - [FEATURE_MAP.md](../FEATURE_MAP.md)（12 大类 91 项功能编号）
  - [UI_SPECIFICATION.md](../UI_SPECIFICATION.md)（v0.39）
  - [UI-P01_全局界面原型.html](../prototypes/UI-P01_全局界面原型.html)、[UI-P02_基础网络原型.html](../prototypes/UI-P02_基础网络原型.html)、[UI-P03_全量界面原型.html](../prototypes/UI-P03_全量界面原型.html)（77 导航页、141 页签状态）
  - [DECISIONS.md](../DECISIONS.md)（`D65`、`D81`、`D82`、`UI-D01`～`UI-D39`、`ENG-D02`）
- **审查范围与边界**：本轮仅开展只读源码/原型对照审查、N3710 实机缺陷根因定位与分批整改规划，**不修改业务代码、不操作 N3710/J4125、不重新构建 ISO**；Omnia 内部业务与详细页面迁移仍保留在独立 `PRF-04` 轨道（`D81`）。

---

## 1. 总体审查结论

经逐文件核查 `web/src/` 全部 15 个 Vue 组件（共 3,894 行）及对应后端初始化/控制台/DNS 适配器源码，**完全确认用户在 N3710 首次实机体验中的判断**：

1. **后端能力已贯通，但前端仍呈明显“工程调试后台/原型骨架”形态**：虽然实际前端已对接真实 REST API、Argon2id/CSRF 鉴权、SQLite 持久化与 Linux 子系统回读（非 mock），但其**视觉主题、导航结构、交互模板（页签/抽屉/图表）、信息层级与文案术语**与已确认的 `UI-P01`～`UI-P03` 原型存在系统性落差。
2. **四个最突出的系统性 UI 偏差**：
   - **视觉风格与外壳违背 `UI-D01` / `UI-D38`**：`App.vue:34,265` 使用深黑侧栏（`#141820` + 青色 `#38bdf8`）且不可折叠，而确认原型为**浅色冷灰蓝专业风格**（`--bg:#f3f6fa`、`--white:#fff`、`--ink:#172b43`、`--border:#dce4ed`、`--blue:#2563eb`、可折叠 218px 浅色侧栏）。
   - **系统概览被错误拆分为 9 个子菜单（违背 `D65` / `UI-D34`）**：`nav.ts:16-29` 将 `OVW` 拆成 `OVW-01`～`OVW-09` 共 9 个子菜单，且 `OverviewPanel.vue:18-126` 使用 `v-if / v-else-if` 每次只展示一张孤立卡片，完全缺失原型中**单首页九信息区域 + 原创物理网口可视化图 + 实时流量趋势 + 授权跳转**的路由首页体验。
   - **内部工程编号与架构契约术语大面积直接暴露（182+ 处）**：侧栏菜单（`OVW · 系统概览`、`NET-01 接口管理`）、顶栏（`Contract 1.0.0`、`nexvia-ctl 已连接`）、登录页（`零外部 CDN`）、卡片标题与表单说明中遍布 `OVW-01`～`SYS-11`、`D56/D79`、`D75`、`D82`、`POL-05`、`OBJ-08`、`fwmark 0x10`、`px_in`、`SQLite WAL`、`last_good`，甚至仍残留已由 `D81` 废止的 `J4125 16GB 磁盘余量校验` 文案（`OverviewPanel.vue:94`、`ComponentsExtPanel.vue:19`）。
   - **交互模板严重扁平化**：全站 12 个核心面板中仅有 **2 处 `el-tabs`、1 处弹窗/抽屉、0 处 SVG/图表**（对比 `UI-P03` 的 77 页、141 页签、滑出式编辑抽屉、顶部状态摘要条与物理网口图），大量表单以裸表格/平铺输入框堆叠在单张 `el-card` 内。
3. **叠加 3 项已定位源码根因的 N3710 实机故障**（WAN 初始化配置未继承且向导重复选口、控制台管理地址硬编码不可修改、`dnsdist` 首次开机缺受管配置导致启动异常），须在第一批整改（`UI-R1`）中与外壳/导航重构一并根治。

---

## 2. 问题四分类总览（严格区分偏差性质）

| 分类 | 典型问题 | 说明 |
|---|---|---|
| **① UI 实现偏差** | 浅色冷灰蓝主题未落地；`OVW` 误拆 9 子菜单；侧栏展示 `EXT-04`/`EXT-05` 预留禁用项；全站 182+ 处裸露工程编号/内部契约/过期 `16GB` 文案；缺可折叠侧栏、物理网口可视化、页签分组、滑出式编辑抽屉与图表 | 后端接口大多已存在，主要是前端视觉、导航、组件结构与文案未对齐 `UI-P01`～`UI-P03`。 |
| **② 业务功能缺失** | 初始化向导缺少 WAN 继承展示与平滑衔接（`InitWizard.vue`）；本地控制台缺少自定义管理地址/CIDR 交互（`nexvia-rescue`）；部分高级子页签（如多 WAN 健康探测历史、分流路径可视化、规则排序拖拽）前端未暴露完整控件 | 涉及前后端契约/控制台小幅补齐，不新增产品需求、不改变架构。 |
| **③ 真实运行故障** | `N3710-D01`：控制台绑定 WAN 后，Web 初始化提交空 `WANs` 导致 WAN 配置丢失；`N3710-D03`：首次开机未预置受管 `/etc/dnsdist/dnsdist.conf` 导致 `dnsdist.service` 端口 53 冲突或启动失败 | 真实系统运行期缺陷，已定位确切源码行号，须优先修复并做实机/KVM 回归。 |
| **④ 待人工体验事项** | 1440×900 / 1280×720 / 390px 窄屏真实浏览器视觉与抽屉交互；N3710 4×Realtek `r8169` 真实宽带 PPPoE/IPv6-PD/多口转发与断电来电恢复；Omnia 独立专题（`PRF-04`）后续体验 | 须在对应整改批次完成后由真实浏览器与 N3710 物理机验证。 |

---

## 3. 全量 12 模块 / 77 导航页 UI 实现差异矩阵

> 注：实际代码中的 `web/src/core/*.vue` 均通过真实 `/api/v1/*` 与 `nexvia-ctl` 交互，整改时**严禁**用原型静态数据替代真实接口，仅重构视觉、布局、导航、交互模板与文案。

| 模块 | `UI-P03` 权威原型规范（页数 / 布局与关键模板） | 当前 Vue 3 实际实现（文件 / 现状） | 核心差异与分类 | 整改批次 |
|---|---|---|---|---|
| **全局外壳与登录/初始化** | 浅色冷灰蓝（`#f3f6fa`/`#172b43`/`#2563eb`）、可折叠浅色侧栏（218px）、顶栏仅展示页面中文标题/角色/安全状态、无内部代号、预留项不展示；初始化流程承接控制台绑定结果，不重复配置 | `App.vue`（273 行）+ `nav.ts`（178 行）+ `InitWizard.vue`（107 行）：深黑侧栏不可折叠；顶栏暴露 `Contract 1.0.0`、`nexvia-ctl 已连接`；侧栏显示 `OVW ·` 等代号及 `EXT-04`/`EXT-05` 禁用项；初始化向导重复索要 `lan_prefix` 与空 `bound_ports` 且不展示/不继承 WAN | **UI 实现偏差 + 业务功能缺失 + 真实运行故障（`N3710-D01`）** | **UI-R1** |
| **OVW 系统概览** | **1 个统一首页**（无子菜单，`D65`/`UI-D34`），包含 9 大信息区域、原创物理 RJ45 网口状态图、双栈外网卡片、实时速率趋势、组件/告警摘要与授权快捷跳转 | `nav.ts:16-29` 错误拆分为 9 个子菜单；`OverviewPanel.vue`（202 行）用 `v-if/v-else-if` 每次仅显示 1 张纯表格/描述卡片；无物理网口图、无趋势图、无快捷跳转；暴露 `OVW-01`～`09`、`last_good`、`含 16GB 磁盘余量观测` | **UI 实现偏差（P0 体验落差）** | **UI-R1** |
| **NET 网络配置（8 页）** | 8 页（接口管理、外网设置、内网设置、IPv6、DHCP、VLAN、静态路由、路由表）；含物理/逻辑双页签、WAN 卡片/编辑抽屉、DHCP 四页签、VLAN 端口矩阵双页签、顶部状态条与 120s 防失联确认抽屉 | `BaseRoutingPanel.vue`（612 行）+ `FullBaseNetworkPanel.vue`（530 行，与 SEC/POL/DNS 混装）：几乎全部平铺为裸表格+行内输入框（0 抽屉、仅 2 个页签）；暴露 `NET-01`～`08`、`N04`/`N05` 等注释/标题 | **UI 实现偏差 + 局部交互缺失** | **UI-R2** |
| **SEC 安全设置（7 页）** | 7 页（基础防火墙五区单页、ACL 按方向筛选+排序+抽屉、NAT 三页签、端口映射双栈双页签、ARP/NDP 双页签、访问限制四入口、高级安全三页签） | 混装在 `BaseRoutingPanel.vue` 与 `FullBaseNetworkPanel.vue` 中：纯平铺表格与基础表单，缺五区状态概览、缺 ACL 方向筛选/抽屉/排序交互、缺双栈分页与风险提示样式 | **UI 实现偏差** | **UI-R2** |
| **DNS 服务（7 页）** | 7 页（基础设置、自建 DNS、系统上游、解析策略、本地 DNS、DNS 安全、DNS 诊断）；清晰区分系统基础 DNS 与可选自建/代理 DNS 边界，展示主备健康与 DoT 状态 | 分散在 `BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue`、`ComponentsExtPanel.vue`、`DiagnosticsPanel.vue`：裸表单平铺，缺链路拓扑/状态指示、缺主备健康可视化；标题暴露 `DNS-01`～`07`、`N07` | **UI 实现偏差 + 真实运行故障（`N3710-D03`）** | **UI-R1 / UI-R2** |
| **OBJ 对象管理（8 页）** | 8 页统一列表+抽屉编辑模板（终端/设备组双页签、IP/MAC/域名/端口/协议/时间组、IP 地址库四页签含双栈状态/3 版历史/回滚） | `ObjectsPanel.vue`（243 行）：全部对象共用简陋单卡平铺表单（0 页签、0 抽屉），缺终端档案/设备组双页签、缺引用计数标签、缺 IP 库四页签视图；暴露 `OBJ-01`～`08` | **UI 实现偏差** | **UI-R3** |
| **POL 分流策略（6 页）** | 6 页（一级 IP 分流、多 WAN 管理、线路分流、自定义分流、本机及组件出站三页签、分流诊断四页签）；清晰区分纯底座/节点失效/TUN 不可交付/无库状态 | `PolicyControlPanel.vue`（219 行）+ `FullBaseNetworkPanel.vue`：缺三页签出站视图与四页签诊断页，顶部提示暴露 `方案 A`、`fwmark 0x10`、`px_in`、`OBJ-08` 等内核/架构实现细节 | **UI 实现偏差** | **UI-R3** |
| **MON 监控中心（5 页）** | 5 页（线路、终端、连接、分流、资源及服务）；默认 5 秒刷新可暂停，支持 1h/24h/7d/30d 时间窗切换与趋势图、连接搜索分页 | `MonitoringPanel.vue`（110 行）：5 页高度精简，仅展示基础静态表与数字（0 图表、0 时间窗选择器、缺 5 秒自动刷新控件、未消费后端已实现的 `/api/v1/monitoring/history`） | **UI 实现偏差 + 前端未接齐已有历史接口** | **UI-R3** |
| **DIA 诊断工具（9 页）** | 9 页（Ping、Traceroute、DNS 查询、抓包含限时/停止/敏感提示、测速、路由体检、WOL、子网计算、IP 查询）；统一输入区+结构化结果区 | `DiagnosticsPanel.vue`（171 行）：9 个卡片极简文本框+`<pre>` 原始文本输出，缺抓包异步开始/停止按钮（后端已实现 `/capture/start|cancel`）、缺结构化体检卡片与结果高亮 | **UI 实现偏差 + 前端未接齐已有异步抓包接口** | **UI-R3** |
| **LOG 日志告警（6 页）** | 6 页（系统/网络/组件/操作日志、告警中心、通知渠道）；含级别/关键字/时间筛选、告警确认/静音/恢复状态标签、渠道测试反馈 | `LogsAlertsPanel.vue`（149 行）：原始日志列表无级别/关键词过滤条，缺通知测试按钮（后端已实现 `/api/v1/logs/notify/test`），暴露 `SQLite WAL`、`LOG-01`～`06` | **UI 实现偏差 + 前端未接齐通知测试按钮** | **UI-R3** |
| **EXT 扩展服务（3 页）** | 3 页（Sub-Store、cloudflared、DDNS）；**不展示** `EXT-04`/`EXT-05` 预留项；含安装状态卡片、独立双出站与运行健康展示 | `ComponentsExtPanel.vue`（269 行）+ `nav.ts:130-131`：侧栏错误展示 `EXT-04`/`EXT-05`；单卡表单平铺，顶部暴露 `J4125 16GB 磁盘余量校验` 与 `POL-05` 代号 | **UI 实现偏差** | **UI-R1 / UI-R3** |
| **SYS 系统管理（11 页）** | 11 页（基础设置、硬件环境、组件中心、Docker、Debian 更新、产品升级、安装初始化、备份恢复、管理账号及安全、计划任务、维护故障恢复）；卡片/表格分区清晰、危险操作二次确认、含独立 Debian 维护账号按需 SSH 控制 | `SystemCorePanel.vue`（403 行）+ `SystemOpsPanel.vue`（159 行）+ `ComponentsExtPanel.vue` + `App.vue:120-128`：功能多已打通，但缺分页分区、缺升级/恢复向导确认弹窗（前端未接齐 `/api/v1/system/backups/restore` 与 `/api/v1/system/apt/upgrade` 按钮），暴露 `SYS-01`～`11`、`D82`、`last_good`、`Argon2id` 等内部术语 | **UI 实现偏差 + 前端未接齐已有恢复/升级按钮** | **UI-R1 / UI-R3** |
| **PRO 代理服务（Omnia）** | 统一视觉与代理术语，未安装时展示清晰引导卡片；内部业务与页面迁移按 `D81` 保持在独立 `PRF-04` 轨道 | `OmniaMount.vue`（36 行）+ `OmniaWorkspace.vue`（411 行）：外壳将跟随全局浅色冷灰蓝主题与去代号规范统一；内部业务功能与详细页面迁移仍留待独立 **`PRF-04` 轨道** | **独立轨道（`D81`，仅随 `UI-R1` 清理外壳暴露代号）** | **UI-R1（外壳）/ PRF-04（业务）** |

---

## 4. N3710 实机缺陷追踪清单（含源码根因定位）

| 缺陷编号 | 严重度 | 分类 | 实机现象 | 源码级根因定位 | 关闭验证条件 |
|---|---|---|---|---|---|
| **N3710-D01** | **P0** | 真实运行故障 + 业务缺口 | 在本地控制台绑定 LAN 与 WAN 后，进入 Web 首次初始化向导，向导仍要求重新选网口且不显示 WAN；初始化完成后 WAN 配置丢失、需在 Web 中重新配置 | 1. `cmd/nexvia-rescue/main.go:349-350` 仅写 `25-nexvia-wan1.network`，未落盘结构化引导状态（如 `/var/lib/nexvia/bootstrap_ports.json`）；<br>2. `cmd/nexvia-api/main.go:224-231`（`handleInitStatus`）未回传控制台已绑定的 `lan_iface`/`wan_iface`/`lan_prefix`，`InitWizard.vue:58` 将 `bound_ports` 置空；<br>3. `cmd/nexvia-api/main.go:267-297`（`handleInitApply`）构造 `initialCfg` 时 **`WANs` 为空（`nil`）**，提交后覆写网络与防火墙配置导致控制台绑定的 WAN 丢失 | 控制台绑定 LAN/WAN 后落盘引导状态；Web 初始化向导默认承接已绑定的 LAN/WAN 与管理地址（仅需设置管理员账号密码并确认，不重复配置）；初始化完成后 `NET-02` 自动显示已继承的 `WAN1 (DHCP)` 且可直接联网 |
| **N3710-D02** | **P1** | 业务功能缺失 | 在 N3710 本地控制台绑定网口时，管理地址被固定为 `10.10.10.1/24` 无法修改（若上级局域网同为 `10.10.10.0/24` 会发生网段冲突） | `cmd/nexvia-rescue/main.go:392,417` `runLocalConsole()` 硬编码传入 `"10.10.10.1/24"` 与 `"10.10.10.1"`，未提供管理 CIDR 输入交互，且未同步更新首启 `/etc/dnsmasq.d/nexvia.conf` 的 DHCP 地址池与网关网段 | 本地控制台菜单 `1)` 支持输入自定义 LAN CIDR（回车默认 `10.10.10.1/24`），并联动更新 `br_lan1` 地址、`nexvia-dnsmasq` 对应 `.100–.199` 池、`/etc/default/nexvia-api` 监听地址及引导状态文件；在 KVM 与 N3710 实测非默认网段（如 `10.20.20.1/24`）可直达 HTTPS 443 |
| **N3710-D03** | **P1** | 真实运行故障 | N3710 首次安装启动后 `dnsdist.service` 启动异常 | `packaging/deb/build_debs.sh:220-231` `postinst` 仅拷贝了 `br_lan1` 与 `dnsmasq` 首启模板，**未提供首启 `/etc/dnsdist/dnsdist.conf`（与 `/etc/unbound/unbound.conf.d/nexvia.conf`）**；Debian 13 `dnsdist` 原生默认配置监听 `127.0.0.1:53` 与 `nexvia-dnsmasq` 发生 53 端口冲突，导致初始化前 `dnsdist.service` 启动报错 | 在 `nexvia-base` `/usr/share/nexvia/bootstrap/` 增加受管首启 `dnsdist.conf`（`setLocal("127.0.0.1:5354")`）与 `unbound` 首启配置（`port: 5335`），首次安装拷贝且升级零覆盖（`I04`）；安装后首次开机 `systemctl is-active dnsdist unbound nexvia-dnsmasq` 全部 `active` 零报错 |
| **N3710-D04** | **P1** | UI 实现偏差 | 界面呈深黑工程原型风格、OVW 被拆成 9 个子菜单、满屏暴露内部编号/契约/`16GB` 过期文案 | `App.vue`、`nav.ts`、`OverviewPanel.vue` 及 12 个面板共 182+ 处暴露内部代号与工程术语，未按 `UI-P01`～`UI-P03` 浅色冷灰蓝主题与单首页九区域实现 | 完成 `UI-R1` 后，全局切为浅色冷灰蓝可折叠外壳、`OVW` 合并为单首页九区域+物理网口图、侧栏隐藏预留项、全站零内部编号/契约/16GB 文本裸露 |
| **N3710-D05** | **P2** | UI 实现偏差 | 业务页面多为裸表格与平铺输入框，缺少页签分组、滑出式编辑抽屉、实时趋势图及部分已有后端接口的前端操作入口 | `BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue`、`MonitoringPanel.vue`、`DiagnosticsPanel.vue`、`LogsAlertsPanel.vue`、`SystemOpsPanel.vue` 结构扁平（全站仅 2 页签、1 抽屉、0 图表） | 按 `UI-R2`、`UI-R3` 分批对齐 `UI-P02`/`UI-P03` 交互模板并接齐已实现的监控历史、异步抓包、通知测试、备份恢复与 APT 更新前端入口 |
| **N3710-D06** | **P1** | 待复现与根因定位（已观察） | N3710 系统冷启动后网络访问缓慢（**不预先认定为 DNS 故障**，须全面排查 WAN DHCP、默认路由、IPv6、DNS 解析、时间同步、CPU/磁盘负载及 `systemd` 服务启动时序） | 待通过 3 次隔离冷启动实测采集 `systemd-analyze blame`、WAN 租约/路由/IPv6/DNS 解析/时间同步全链路耗时定位确切根因 | 区分首次安装启动与正常冷启动，完成至少 3 次隔离冷启动实测，记录网关连通、公网/上游 IP 连通、真实 DNS 解析及网络恢复耗时并根治确认瓶颈 |

---

## 5. 分批整改计划（严格遵循不改架构、不造 mock、双轨独立原则）

| 批次代号与完整中文任务名称 | 覆盖范围 | 核心交付目标 | 验收准出条件 |
|---|---|---|---|
| **UI-R1A：基础运行及首启稳定性整改** | `N3710-D01`、`N3710-D02`、`N3710-D03`、`N3710-D06` | 1. 修复 `nexvia-rescue` 支持控制台自定义 LAN CIDR（默认 `10.10.10.1/24`）、联动更新首启 DHCP 池并落盘 `bootstrap_ports.json`；<br>2. 修复 `handleInitStatus`/`handleInitApply`/`InitWizard.vue` 无缝继承控制台已绑定的 LAN/WAN 与管理地址；<br>3. 修复 `nexvia-base` 首启受管 `dnsdist.conf`（5354）与 `unbound`（5335）配置及启动依赖，并以真实 DNS 解析而非仅 `systemctl active` 验收；<br>4. 排查 `N3710-D06` 冷启动慢（排查 WAN DHCP/默认路由/IPv6/DNS/chrony/CPU-IO/`systemd` 时序），执行至少 3 次隔离冷启动实测并记录恢复时间。 | Go `-race` 全绿；通过 DEB 升级与隔离 KVM 实测 `10.10.20.1/24` 非默认网段、WAN 继承、真实 DNS 解析与 3 次冷启动计时验收。 |
| **UI-R1B：全局界面产品化** | `N3710-D04`（外壳 + 导航 + `OVW` + 登录/初始化 + 全站去代号/16GB/预留） | 1. 落地已确认**浅色冷灰蓝**视觉体系、可折叠左侧导航与统一顶部栏；<br>2. 将系统概览恢复为 **`D65`/`UI-D34` 单首页九区域**，提供原创物理网口状态图、真实流量趋势及系统状态；<br>3. 完善登录页与首次初始化向导；普通用户界面去除内部需求编号、契约编号、无关工程术语与过期 `16GB` 文案，隐藏预留空壳菜单；<br>4. Omnia 仅统一外部视觉与产品术语（详细业务留待 `PRF-04`）。 | `vue-tsc` + `vite build` 零 CDN；全站普通 UI 零内部代号检查通过；完成真实浏览器桌面（1440×900）与窄屏（390px）验收并留存截图证据。 |
| **UI-R2：基础网络、安全与 DNS 高频页面对齐 `UI-P02/P03`** | `NET-01`～`08`、`SEC-01`～`07`、`DNS-01`～`07` | 1. 拆分混装的大组件，按 `UI-P02`/`UI-P03` 落地**顶部状态摘要条 + 分功能页签（接口双页签、DHCP 四页签、VLAN 双页签、NAT 三页签、端口映射双栈双页签、ARP/NDP 双页签）+ 滑出式编辑抽屉**；<br>2. 优化 WAN/LAN/ACL/NAT/DNS 表单分组与中文提示，保留全部真实 `/api/v1/config/base` 校验、RBAC 权限与 120s 试生效防失联流程。 | `vue-tsc` + `vite build` + 后端回归全绿；全部 `NET`/`SEC`/`DNS` 真实配置读写与回读零回归。 |
| **UI-R3：对象、分流、扩展与监控/诊断/日志/系统运维页面对齐 `UI-P03`** | `OBJ-01`～`08`、`POL-01`～`06`、`EXT-01`～`03`、`MON-01`～`05`、`DIA-01`～`09`、`LOG-01`～`06`、`SYS-01`～`11` | 1. 对象管理落地统一列表+抽屉与 IP 库四页签；分流策略落地出站三页签与诊断四页签（去除内核实现黑话，使用产品术语）；<br>2. 监控中心接入 `/api/v1/monitoring/history`（1h/24h/7d/30d 切换 + 轻量零外链 SVG 趋势图 + 5s 刷新控制）；<br>3. 诊断/日志/系统运维接齐已有后端入口（异步抓包起停、通知测试、备份恢复、APT 更新与危险操作二次确认弹窗）。 | `vue-tsc` + `vite build` + OpenAPI 契约测试零差集 + 真实 API 联调全绿。 |
| **UI-R4：多分辨率浏览器验收与 N3710 更新 ISO 实机复验** | 1440×900 / 1280×720 / 390px 窄屏 + 重新合成基础测试 ISO | 1. 在桌面与 390px 窄屏完成真实浏览器布局、抽屉、表格与交互验收；<br>2. 获用户授权后基于整改基线重新合成基础测试 ISO 并通过隔离 KVM + N3710 实机复验。 | 桌面+窄屏视觉交互无截断重叠；KVM 与 N3710 实机验收全项通过。 |

> **独立轨道说明（`D81`）**：`PRO-01`～`PRO-10`（Omnia 内部业务及详细界面迁移）继续保留在独立 **`PRF-04：Omnia 完整业务迁移（独立轨道，D81）`** 推进；`UI-R1` 仅统一其外层容器视觉与去除外壳暴露的工程编号。

---

## 7. `UI-R1A` + `UI-R1B` 实施与验证记录（2026-12-15）

### 7.1 `UI-R1A：基础运行及首启稳定性整改` + `D83` 验证结果
- **KVM 隔离 Debian 13 实测脚本**：`packaging/iso/verify_uir1a_kvm.py`（基于 `nexvia-base_0.19.0-uir1_amd64.deb` 升级既有 KVM 磁盘并重置为洁净首启态）：
  - `N3710-D02`：控制台自定义 `10.10.20.1/24` → LAN 客户端获取 DHCP `10.10.20.142`、HTTPS 443 正常响应（**KVM PASS**，待 N3710 实机复核）。
  - `N3710-D01`：`/api/v1/init/status` 返回 `console_bound`，仅提交管理员账号密码后 `/api/v1/config/base` 完整保留 `WAN=ens4 DHCP` 与 `LAN=ens3 10.10.20.1/24`（**KVM PASS**，待 N3710 实机复核）。
  - `N3710-D03`：7 项核心服务全部 `active`，UDP `:53`（dnsmasq）、`:5354`（dnsdist）、`:5335`（unbound）正常监听，真实 UDP 查询 `nexvia.home.arpa -> 10.10.20.1`（**KVM PASS**，待 N3710 实机复核）。
  - `N3710-D06`：`systemd-networkd-wait-online` 加 `--any --timeout=5`、`dnsdist` 禁用离线 `secpoll`；`systemd-analyze time` `9.856s`；连续 3 次隔离冷重启均在 `12.19s–12.20s` 恢复网关/HTTPS/WAN DHCP、`13.71s` 恢复 DNS 解析（**KVM PASS**；真实物理机宽带环境冷启动慢现象仍待 N3710 实机复核）。
  - `D83 / UI-D40`：简体中文离线安装配置（`zh_CN.UTF-8`）与 8 项中文本地可信控制台（含 `[L]` 中英切换、`ethtool -p` 闪灯定位、WAN/LAN 绑定与基础外网设置、核心服务体检、管理访问恢复、`last_good` 恢复、二次确认恢复出厂、重启/关机）已落库并完成 Go 编译与静态检查（低分辨率显示与 UEFI/Legacy 完整中文引导体验待后续重制测试 ISO 时在 KVM/N3710 实测）。

### 7.2 `UI-R1B：全局界面产品化` 真实浏览器验收结果
- **软件与构建验证**：`go test -race ./...` 19/19 包通过；`cd web && npm run typecheck && npm run build` 通过且零外部 CDN 引用。
- **真实浏览器可视化验收（`http://127.0.0.1:18080`，桌面 `1440×900` + 窄屏 `390×844`）**：
  - InitWizard 浅色冷灰蓝主题与无 `SYS-07` 编号验证通过；
  - 单首页九区域 `系统概览`、可折叠左侧栏（`218px`↔`64px`）、零内部工程编号/零 `16GB` 文案/零 `EXT-04/05` 空壳菜单验证通过；
  - 登出登录页与 `390×844` 窄屏无横向溢出验证通过（注：WSL2 沙箱宿主机无物理以太网口，物理网口 RJ45 图标在实机/KVM 多网口环境进一步展示）。

---

## 8. 下一阶段实施计划：`UI-R2：基础网络、安全与 DNS 业务页面产品化`

待用户验收 `UI-R1A` + `UI-R1B` 并授权后，新建任务分支 `feature/ui-r2-base-net-sec-dns` 实施：
1. **网络配置（`NET-01`～`NET-08`，`BaseRoutingPanel.vue` / `FullBaseNetworkPanel.vue` 拆分产品化）**：按 `UI-P02` / `UI-P03` 落实物理/逻辑双页签 + 闪灯定位按钮、WAN 列表卡片 + 滑出编辑抽屉（DHCP/PPPoE/静态/光猫）、LAN 网桥抽屉 + 120s 防失联确认弹窗、DHCP 四页签（地址池/静态绑定/活跃租约/高级选项）、IPv6 双页签、VLAN 端口成员矩阵、双栈静态路由与只读路由表简洁/高级切换。
2. **安全设置（`SEC-01`～`SEC-07`）**：基础防火墙五区概览、ACL 按方向筛选 + 首条匹配排序 + 抽屉编辑、NAT 三页签、端口映射 IPv4/IPv6 双页签、ARP/NDP 双页签、访问限制快捷入口、高级安全三页签。
3. **DNS 服务（`DNS-01`～`DNS-07`）**：三段 DNS 链路状态图、自建 DNS 独立组件状态、上游 DNS 主备排序与 DoT 严格不降级开关、解析策略首条匹配抽屉、本地 DNS、DNS 安全与诊断。
4. **验收门槛**：保持全量后端真实执行与防失联事务，继续执行 Go `-race`、Web 零 CDN 构建、DEB 升级与真实浏览器桌面/窄屏操作验收。

---

## 9. `UI-R2` 实施验收记录与 `UI-R3` 下一阶段计划（2026-12-15）

### 9.1 `UI-R2：基础网络、安全与 DNS 业务页面产品化` 验证结果
- **前端构建**：`vue-tsc --noEmit` 零报错、`vite build` 通过、零外部 CDN 引用（`UI_R2_WEB_BUILD: PASS`）。
- **真实浏览器交互验收（`http://127.0.0.1:18080`，桌面 `1440×900` + 窄屏 `390×844`）**：
  - `NET-01`（双页签 + RJ45 + 闪灯）、`NET-02`（3 KPI + WAN 滑出抽屉动态 PPPoE/DHCP 表单）、`NET-03`（防失联提示 + LAN 抽屉 + 120s 试生效）、`NET-04`（外网/内网双页签）、`NET-05`（四页签 + 双抽屉）、`NET-06`/`NET-07`/`NET-08`（双页签/三页签/搜索/简洁高级切换）全部通过；
  - `SEC-01`（3 KPI 基线状态）、`SEC-02`（动作筛选 + 首条匹配上移/下移 + ACL 抽屉 + 真实 `POST /api/v1/config/base` HTTP 200 提交生效）、`SEC-03`～`SEC-07` 全部通过；
  - `DNS-01`（三段 DNS 链路可视化图，桌面 `1440×900` 与窄屏 `390×844` 零横向溢出）及 `DNS-03`～`DNS-06` 全部通过。

### 9.2 下一阶段计划：`UI-R3：监控中心、对象管理、分流策略与系统运维页面产品化`
待用户验收 `UI-R2` 并授权后，新建任务分支 `feature/ui-r3-mon-obj-pol-ops` 实施：
1. **监控中心（`MON-01`～`MON-05`）**：接入 `/api/v1/monitoring/history`（1h/24h/7d/30d）真实 SVG 趋势图、连接监控分页筛选、终端与资源卡片产品化。
2. **对象管理（`OBJ-01`～`OBJ-08`）**：终端/设备组、IP/MAC/域名/端口/协议/时间组统一滑出抽屉编辑，以及 `OBJ-08` 国内双栈地址库四页签（状态/导入/3 版回滚/查询）。
3. **分流策略（`POL-01`～`POL-06`）**：一级分流双栈状态卡片与流向图、多 WAN 与线路/自定义分流抽屉、本机及组件出站三页签、分流诊断与限期应急直连四页签。
4. **诊断、日志告警、扩展服务与系统运维（`DIA-01`～`09`、`LOG-01`～`06`、`EXT-01`～`03`、`SYS-01`～`11`）**：补齐前端异步抓包起停、通知渠道测试按钮、加密备份导出/恢复、Debian APT 源检查与组件中心双出站卡片产品化。

---

## 10. `UI-R3` 实施验收记录与 `UI-R4` 最终收口计划（2026-12-15）

### 10.1 `UI-R3：监控中心、对象管理、分流策略与系统运维页面产品化` 验证结果
- **前端构建**：`vue-tsc --noEmit` 零报错、`vite build` 通过、零外部 CDN 引用（`UI_R3_WEB_BUILD: PASS`）。
- **真实浏览器交互验收（`http://127.0.0.1:18080`，桌面 `1440×900` + 窄屏 `390×844`）**：
  - `MON-01`（1h/24h/7d/30d 历史趋势）、`MON-03`（连接监控搜索分页）、`OBJ-08`（国内地址库四页签 + 命中查询）、`OBJ-02`（IP 地址组滑出抽屉）、`POL-01`（三段流向图）、`POL-06`（真实 `8.8.8.8` 路径推演）、`SYS-03`（组件卡片网格，无 `16GB` 文案）、`DIA-04`（同步/异步抓包起停）、`LOG-06`（测试通知按钮）、`SYS-09`（管理账号四页签 + 新增抽屉 + 390px 窄屏无横向溢出）全部通过。

### 10.2 下一阶段计划：`UI-R4：全站一致性回归、DEB/ISO 打包整合与 N3710 物理机实测准入`
待用户验收 `UI-R3` 并授权后，开展 **`UI-R4`** 收口工作：
1. 将 `UI-R1A` + `D83` + `UI-R1B` + `UI-R2` + `UI-R3` 合并回 `dev`，执行同 SHA 全量交叉回归（Go `-race`、Web 零 CDN、文档/OpenAPI 一致性）。
2. 基于最新统一源码构建新版 Debian 13 简体中文离线测试 ISO（含 `D83` 简体中文安装器 + 中文本地控制台 + 全套 `UI-R1`～`UI-R3` 产品化界面），并在隔离 KVM 完成断网安装、中文控制台、Web 初始化继承、多网口 RJ45 实拍与 3× 冷启动复核。
3. 交付新版测试 ISO、SHA256 与安装指引，供用户在隔离 N3710 物理机开展 `L5` 实机验收（含 `N3710-D01`～`D06` 实机关闭复核）。

---

## 11. `UI-R4` 最终收口与新版简体中文测试 ISO 交付记录（2026-12-15）

1. **用户体验补充修复（提交 `63c28da`，已合入 `dev`）**：
   - 全站时间戳统一通过 `web/src/core/time.ts` 转换为浏览器本地时区（`YYYY-MM-DD HH:mm:ss` / `HH:mm:ss`），消除 `LogsAlertsPanel.vue`、`SystemOpsPanel.vue`、`SystemCorePanel.vue`、`BaseRoutingPanel.vue`、`MonitoringPanel.vue`、`OmniaWorkspace.vue` 的原始 UTC/Unix 时间戳显示；
   - `OverviewPanel.vue` 5 秒后台自动刷新改为静默刷新（不触发按钮 `:loading` 旋转），并固定刷新按钮与采样时间宽度，彻底消除自动刷新导致的右侧控件横向抖动。
2. **同 SHA 全量回归与新版测试 ISO 制品**：
   - `go test -race ./...`（19/19 包通过）、`cd web && npm run typecheck && npm run build`（零报错、零 CDN、零可见 `UTC` 文本）、`python3 scripts/check_docs.py --mode all && python3 -m unittest discover -s tests`（10/10 通过）。
   - 新版 Debian 13 简体中文离线测试 ISO 已持久化于宿主机 `~/nexvia-iso-artifacts/nexvia-base-0.19.0-uir4-debian13-amd64.iso`（844 MiB，UEFI + Legacy BIOS，内嵌 178 个离线 Debian 依赖 + `nexvia-base_0.19.0-uir4_amd64.deb` + `zh_CN.UTF-8` 中文安装器 + 中文本地可信控制台 + `UI-R1`～`UI-R4` 全套产品化界面）：
     - `nexvia-base-0.19.0-uir4-debian13-amd64.iso` SHA256：`72b7488fb02350b5554d6370a67f31e454737d8c74a7ace276f5c542e1b622fb`
     - `nexvia-base_0.19.0-uir4_amd64.deb` SHA256：`3b78a695af4662ede5ba139c22faea1138f6bf420af9382cffe805291aa2df65`
3. **隔离 KVM 复核（`0.19.0-uir4`，PASS）**：
   - UEFI GRUB / Legacy ISOLINUX / `preseed.cfg` `zh_CN.UTF-8` 校验 PASS；
   - `N3710-D02`（`10.10.20.1/24` → DHCP `10.10.20.155` + HTTPS 443）、`N3710-D01`（控制台 LAN/WAN 无重复继承）、`N3710-D03`（7 项核心服务 `active`，UDP `53/5354/5335` 正常，`nexvia.home.arpa -> 10.10.20.1`）、`N3710-D06`（`systemd-analyze` `10.760s`，连续 3 次冷启动网关/WAN `12.19s–12.20s`、HTTPS `12.19s–13.71s`、DNS `13.70s–13.71s`）全部 PASS。
   - **物理机实测界限**：上述 KVM 与浏览器验收结果不替代 N3710 物理机实测；现已具备交付用户在隔离 N3710 物理机开展 `L5` 实机验收的完整制品与指引。

---

## 12. `CON-BOOT-FIX：本地控制台中文渲染、全局接口产品化展示与启动网络等待稳定性专项整改` 记录（2026-12-16）

针对 N3710 首次物理机安装反馈的三项实机问题（原生 TTY 中文方块乱码、`br_lan1`/`lo` 出现在普通界面及绑口选项、`Failed to start systemd-networkd-wait-online.service` 与 `N3710-D06` 冷启动缓慢），在分支 `fix/console-fbterm-nic-boot`（基于 `dev` `5dc74d9`）完成专项整改并通过隔离 Debian 13 KVM 验证：

1. **中文控制台乱码修复（FbTerm + 文泉驿微米黑，零桌面环境）**：
   - `nexvia-base` 纳入轻量化 `fbterm` + `fonts-wqy-microhei` + `fontconfig`（12 个离线 `.deb` 共 5.2 MB，不引入 X11/Wayland/桌面环境）；
   - 新增 `/usr/local/sbin/nexvia-console-launch`：在本地帧缓冲终端（`/dev/fb0` + `tty1`）下通过 `fbterm --font-size=18` 清晰渲染简体中文，在串口终端或无帧缓冲/缺字库环境下自动回退至纯 ASCII 英文（`NEXVIA_CONSOLE_LANG=en`），保留 `[L]` 实时切换；严守 `SHELL=/usr/sbin/nologin`、无默认密码、默认关闭 SSH 边界；
   - `preseed-nexvia.cfg` 自动写入 `GRUB_GFXPAYLOAD_LINUX="1024x768x16,800x600x16,keep"` 以同时适配 UEFI GOP 与 Legacy BIOS VESA 帧缓冲。
2. **全局接口名称与物理网卡产品化展示（`D84 / UI-D42`）**：
   - `internal/adapter/exec.go` 基于 `/sys/class/net/<name>/{device,carrier,speed}` 新增 `IsPhysical`、`Carrier`、`SpeedMbps` 真实硬件识别；
   - `cmd/nexvia-rescue/main.go`、`cmd/nexvia-api/main.go`、`web/src/core/nic.ts`、`OverviewPanel.vue`、`BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue` 统一隐藏 `br_lan1`/`br_lan2`/`lo`，逻辑接口展示 `WAN1`/`LAN1`，物理网卡保留真实名称（如 `ens3`、`enp1s0`），LAN 展示绑定物理网卡、桥接物理网卡、物理网口总数、管理 IP 及速率状态；不改变 Linux Bridge 底层架构，不人为增加主从限制。
3. **`Failed to start systemd-networkd-wait-online.service` 与 `N3710-D06` 联合根因修复**：
   - **根因**：此前 `br_lan1` 缺少 `ActivationPolicy=always-up` 与 `RequiredForOnline=no-carrier`，且未绑定物理口缺少 `99-nexvia-unused.network`（`Unmanaged=yes`），导致零网线/WAN 离线启动时 `systemd-networkd-wait-online` 阻塞 `network-online.target`（进而阻塞 `dnsdist.service` 与 `nexvia-dnsmasq.service`）或超时退出失败。
   - **修复**：移除原有 `--any --timeout=5` 临时 override，改为标准路由器语义——`20-nexvia-br_lan*.network` 配置 `ActivationPolicy=always-up` + `RequiredForOnline=no-carrier` + `ConfigureWithoutCarrier=yes`，成员口/VLAN/WAN 均配置 `RequiredForOnline=no`，未绑定物理口由 `99-nexvia-unused.network` 兜底（`Unmanaged=yes` + `RequiredForOnline=no`）；同步修复 `applyBindPorts` 与 `SystemApplier` 切口时对原 `Unmanaged=yes` 物理口的即时激活（`systemctl restart systemd-networkd.service`，不阻塞离线 WAN）。
4. **隔离 Debian 13 KVM 实测证据（`packaging/iso/verify_conboot_kvm.py` → `CON_BOOT_KVM_VERIFICATION: PASS`）**：
   - **真实 VGA 帧缓冲截图**：宿主机 `~/nexvia-iso-artifacts/conboot-vga-fbterm-zh.png`（零网线首启清晰简体中文）、`conboot-vga-fbterm-en.png`（`[L]` 实时切英文）、`conboot-vga-bound-zh.png`（现场交互绑定 `ens3,ens5` 桥接 + `ens4` WAN1 后即时显示 `LAN1：绑定 ens3，桥接 ens5，共 2 个物理网口，管理 IP 10.10.10.1/24`）；
   - **零网线与 WAN 离线启动**：`systemctl --failed` 为空（0 失败单元），`systemd-networkd-wait-online.service` 为 `active`，`systemd-analyze time` 为 **`6.410s`**（kernel `2.961s` + userspace `3.449s`），`fbterm` 在 `tty1` 正常运行，串口英文回退（`NEXVIA_CONSOLE_LANG=en`）验证通过；
   - **WAN 离线本地管理与桥接一致性**：LAN DHCP 正常下发 `10.10.10.109`，HTTPS 443 与本地 DNS `nexvia.home.arpa -> 10.10.10.1` 正常，`bridge link show` 确认 `ens3` 与 `ens5` 均处于 `master br_lan1 state forwarding`，`/api/v1/init/status` 与 `/api/v1/runtime/status` 严格隔离 `br_lan1`/`lo`；
   - **WAN 热插拔与连续 3 次冷启动**：`set_link wan0 on` 后 WAN1 自动获取 DHCP 耗时 **`0.55s`**；3 次独立冷启动网关/HTTPS `14.1s`、DNS `14.1s–15.62s`、WAN DHCP `0.55s–12.59s`。
   - **待实机验收边界（`ENG-D02`）**：本轮 KVM 仅覆盖 Legacy BIOS VGA 帧缓冲与虚拟网卡环境；**N3710 物理机 UEFI/Legacy 实体显示器中文渲染、实体多网口速率/桥接与真实宽带环境下的 `N3710-D06` 仍标记为待物理机实测验收**，不提前关闭实机缺陷。

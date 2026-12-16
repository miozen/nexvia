# Nexvia — 逐页面视觉与交互差异矩阵（`UI_ALIGNMENT_MATRIX.md`）

版本：v1.0（2026-12-16，`UI-ALIGN-01` 源码实查基线：`dev` `6806e7c`）
权威对照：[UI_GLOBAL_STANDARDS.md](UI_GLOBAL_STANDARDS.md)（`UI-G01`～`UI-G12`）、[UI_TERMINOLOGY.md](UI_TERMINOLOGY.md)、[UI_SPECIFICATION.md](UI_SPECIFICATION.md) 与 `UI-P01`～`UI-P03` 全量原型。

---

## 一、全站逐页面视觉与交互对齐核查

| 模块 | 页面 / 功能编号 | 实际源码文件 | 当前对齐状态 | 主要视觉与交互偏差（对照 `UI-G01`～`UI-G12`） | 计划整改阶段 |
|---|---|---|---|---|---|
| **登录与首启** | 登录页 / 首次初始化向导 | `App.vue`、`InitWizard.vue` | 基本对齐 | 使用局部 `<el-alert>`；缺少统一中文错误翻译与 401 过期提示横幅；网口列表已接入物理口过滤。 | `UI-ALIGN-02` |
| **系统概览** | `OVW-01`～`09`（单首页九区域） | `OverviewPanel.vue` | **标杆已精修** | 已落地 `JumpLink`、`StatusBadge`、`G`/`GB`/`KB/s`/`MB/s`、静默自动刷新与物理口隐藏 `br_lan1`/`lo`；仅需接入全局悬浮消息并将 `omnia`/`paopaodns` 默认名同步为 `Omnia`/`PaoPaoDNS`。 | `UI-ALIGN-02` |
| **监控中心** | `MON-01` 线路监控 | `MonitoringPanel.vue` | 存在偏差 | 流量仍用 `KiB`/`MiB`/`GiB`（未统一 `GB` 与 `KB/s`/`MB/s`）；图表未复用公共单位函数；未接入 `StatusBadge` 与全局消息。 | `UI-ALIGN-03` |
| **监控中心** | `MON-02` 终端监控 | `MonitoringPanel.vue` | 存在偏差 | 缺少搜索/筛选工具栏、默认 20 条分页与长文本复制；未接入 `StatusBadge`。 | `UI-ALIGN-03` |
| **监控中心** | `MON-03` 连接监控 | `MonitoringPanel.vue` | 部分对齐 | 唯一已接入 `el-pagination` 的页面；需补齐 `StatusBadge`、连接中断/空列表分离与错误重试按钮。 | `UI-ALIGN-03` |
| **监控中心** | `MON-04` 分流监控 | `MonitoringPanel.vue` | 存在偏差 | 流量单位仍为 `MiB`/`GiB`；缺少跳转至 `POL-01`/`POL-06` 的 `<JumpLink>`。 | `UI-ALIGN-03` |
| **监控中心** | `MON-05` 资源及服务 | `MonitoringPanel.vue` | 存在偏差 | 仍展示「**根分区**」及 **`MiB`**（L169–171）；服务状态使用旧 `.nx-badge`，需改为「硬盘」+ `G` 单位 + `StatusBadge`。 | `UI-ALIGN-03` |
| **网络配置** | `NET-01` 接口管理 | `BaseRoutingPanel.vue` | 部分对齐 | 已隐藏 `br_lan1`/`lo` 并展示物理网口状态；需替换局部 `<el-alert>`、旧 `.nx-badge`，闪灯操作接入全局悬浮消息与加载锁。 | `UI-ALIGN-03` |
| **网络配置** | `NET-02` 外网设置 | `BaseRoutingPanel.vue` | 部分对齐 | 已有滑出抽屉与 120s 试生效；需接入全局悬浮消息、删除危险确认弹窗、抽屉窄屏适配与未保存离开确认。 | `UI-ALIGN-03` |
| **网络配置** | `NET-03` 内网设置 | `BaseRoutingPanel.vue` | 部分对齐 | 已按 `LAN1：绑定…桥接…` 展示；需抽取公共 `TrialConfirmDialog`、补齐删除确认与未保存离开确认。 | `UI-ALIGN-03` |
| **网络配置** | `NET-04` IPv6 设置 | `FullBaseNetworkPanel.vue` | 存在偏差 | 使用局部 `<el-alert>`；缺少 `StatusBadge`、未保存确认与公共试生效复用。 | `UI-ALIGN-03` |
| **网络配置** | `NET-05` DHCP 服务 | `BaseRoutingPanel.vue` | 存在偏差 | 租约/静态分配表缺默认 20 条分页与搜索筛选工具栏；静态分配删除无危险确认弹窗；需统一 `StatusBadge`。 | `UI-ALIGN-03` |
| **网络配置** | `NET-06` VLAN 管理 | `FullBaseNetworkPanel.vue` | 存在偏差 | 删除无确认弹窗；缺公共试生效复用；需接入全局悬浮消息与未保存离开确认。 | `UI-ALIGN-03` |
| **网络配置** | `NET-07` 静态路由 | `FullBaseNetworkPanel.vue` | 存在偏差 | 缺分页/搜索工具栏、删除确认弹窗与全局悬浮消息。 | `UI-ALIGN-03` |
| **网络配置** | `NET-08` 路由表 | `FullBaseNetworkPanel.vue` | 存在偏差 | 缺默认 20 条分页、刷新/筛选工具栏、长文本复制及清晰的高级内部接口说明。 | `UI-ALIGN-03` |
| **对象管理** | `OBJ-01`～`OBJ-07` 对象分组 | `ObjectsPanel.vue` | 存在偏差 | 行内「删除」直接 splice 内存无确认弹窗；按钮含 `＋ 新增` 字符与「保存并应用」不区分保存/应用；缺分页、搜索与未保存提示。 | `UI-ALIGN-03` |
| **对象管理** | `OBJ-08` IP 地址库 | `ObjectsPanel.vue` | **较大偏差 + 功能缺口** | 暴露原始英文 `direct_wan`（L30）；仅支持手动粘贴，缺完整可编辑 URL/备用 URL/测试/远程定时更新/整体与单库更新/文件上传 UI；回退无危险确认框。 | `UI-ALIGN-03` |
| **分流策略** | `POL-01`～`POL-06` | `PolicyControlPanel.vue` | 存在偏差 | 使用局部 `<el-alert>` 与旧 `.nx-badge`；规则增删缺对象下拉选择器（`C22`）与删除确认；未接入公共试生效弹窗；`POL-06` 应急直连需独立危险确认。 | `UI-ALIGN-03` |
| **安全设置** | `SEC-01`～`SEC-07` | `BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue` | 存在偏差 | ACL/端口映射/访问限制删除无确认弹窗；ACL 需显式锁定不破坏首条匹配优先级的排序边界；ARP/NDP 列表缺分页与搜索；未接入对象选择器与 `StatusBadge`。 | `UI-ALIGN-03` |
| **DNS 服务** | `DNS-01`、`DNS-03`～`07` | `BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue`、`DiagnosticsPanel.vue` | 部分对齐 | 已有三段链路图；需统一 `StatusBadge`、全局悬浮消息、解析策略/本地记录分页与删除确认；`DNS-02` 归组件页规范。 | `UI-ALIGN-03` |
| **代理服务** | `PRO-01`～`PRO-10`（Omnia 壳层） | `OmniaMount.vue`、`OmniaWorkspace.vue` | 边界待对齐 | 外部壳层需接入全局悬浮消息、`StatusBadge`、`JumpLink` 与统一组件显示名（默认 `Omnia`）；内部详细业务按 `D81` / `PRF-04` 独立轨道推进，本阶段不重写内部业务。 | `UI-ALIGN-03`（仅壳层） / `PRF-04` |
| **扩展与组件** | `SYS-03`、`SYS-04`、`DNS-02`、`EXT-01`～`03` | `ComponentsExtPanel.vue` | 存在偏差 | 默认名称仍含旧文案（`代理服务`/`自建 DNS`）；未严格分列安装/配置/运行三态；未区分用户可访问外链入口与内部隔离端点；卸载/停止无危险确认弹窗；缺少资源镜像/源配置统一交互。 | `UI-ALIGN-03` |
| **诊断工具** | `DIA-01`～`DIA-09` | `DiagnosticsPanel.vue` | 部分对齐 | 异步抓包/测速未接入全局后台任务中心（切页丢失状态）；网口选择未按 `nic.ts` 分组展示；结果区缺一键复制与全局消息。 | `UI-ALIGN-03` |
| **日志告警** | `LOG-01`～`LOG-06` | `LogsAlertsPanel.vue` | 存在偏差 | `LOG-01` 副标题仍显示 `MiB`（L10）；日志/审计/告警列表缺分页与一键复制；通知渠道删除无确认弹窗；使用局部 `<el-alert>`。 | `UI-ALIGN-03` |
| **系统管理** | `SYS-01`～`02`、`SYS-07`、`SYS-09`～`11` | `SystemCorePanel.vue` | 存在偏差 | `SYS-02` 仍显示「**根分区**」及 **`MiB`**（L42–43）；账号/SSH 密钥删除无确认弹窗；`SYS-11` 恢复/重启需统一 `confirm.ts` 与全局悬浮消息；使用旧 `.nx-badge`。 | `UI-ALIGN-03` |
| **系统管理** | `SYS-05`、`SYS-06`、`SYS-08` | `SystemOpsPanel.vue` | 存在偏差 | `SYS-06` 仍显示「**根分区**」及 **`MiB`**（L48–49）；`SYS-05` Debian 软件源与 `SYS-06` 产品更新尚未按 `UI-G11` 统一资源源与任务进度契约展示；恢复备份需危险确认弹窗。 | `UI-ALIGN-03` |

---

## 二、全局行为与稳定性机制核查结论（对照任务 §六）

| 机制项 | 现状结论 | 源码证据 | 整改归属 |
|---|---|---|---|
| 重复提交与并发配置保护 | **部分实现** | 局部面板有 `saving` 布尔锁；后端 `config.db` 串行写，但前端无统一提交防重封装。 | `UI-ALIGN-02` |
| 自动刷新不覆盖编辑态 | **尚未实现** | `OverviewPanel` 为纯只读；其余页面若引入轮询尚无统一 `isEditing` 暂停保护。 | `UI-ALIGN-02` |
| 异步请求防旧数据覆盖新数据 | **尚未实现** | `web/src/core/api.ts` 未接入 `AbortController` 或单调请求序号。 | `UI-ALIGN-02` |
| 离开未保存页面确认 | **尚未实现** | 全站抽屉/菜单切换均无脏表单拦截，存在误丢草稿风险。 | `UI-ALIGN-02` |
| 会话过期统一重新登录 | **尚未实现** | `api.ts` 对 `HTTP 401` 仅抛普通 `Error`，未触发全局清理与重登引导。 | `UI-ALIGN-02` |
| API 错误中文化与统一消息 | **尚未实现** | `api.ts` 直接透传后端英文错（如 `control_plane_unavailable`）至各页局部 `<el-alert>`。 | `UI-ALIGN-02` |
| 保存状态与实际运行状态区分 | **部分实现** | 后端 `boundaries` 已区分候选/已应用/已验证，但前端多个面板按钮混用「保存并应用」且反馈未拆分。 | `UI-ALIGN-02`/`03` |
| 后台任务切页持续执行与查看 | **尚未实现** | 仅 `DiagnosticsPanel` 局部组件内轮询抓包，切页即销毁状态。 | `UI-ALIGN-02`/`03` |
| 权限控制、敏感脱敏与后端授权 | **基本实现** | 后端 RBAC 与敏感字段脱敏完整；前端只读态禁用仍有个别按钮需复核统一。 | `UI-ALIGN-03` |
| 默认值恢复、试生效、防失联与回滚 | **部分统一** | 仅 `BaseRoutingPanel` 接入 120s 试生效弹窗；需抽离公共组件覆盖全部高风险网络页。 | `UI-ALIGN-02`/`03` |
| 返回页面保留筛选与分页 | **尚未实现** | 列表状态随组件卸载重置，需增加轻量会话态记忆。 | `UI-ALIGN-02` |
| 连接中断与空数据区分 / 未知不伪造为 0 | **部分实现** | 部分表格在请求失败后仅展示 `empty-text`；个别指标缺省时落回 `0`。 | `UI-ALIGN-02`/`03` |
| 重要操作日志可追溯 | **基本实现** | 后端审计日志已落盘；前端失败悬浮消息需补齐「查看审计/系统日志」跳转入口。 | `UI-ALIGN-02` |

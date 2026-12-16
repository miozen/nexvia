# Nexvia — 逐页面视觉与交互差异矩阵（`UI_ALIGNMENT_MATRIX.md`）

版本：v1.1（2026-12-16，`UI-ALIGN-02` 完成 5 类代表性页面与全局稳定性底座实测后更新）
权威对照：[UI_GLOBAL_STANDARDS.md](UI_GLOBAL_STANDARDS.md)（`UI-G01`～`UI-G12`）、[UI_TERMINOLOGY.md](UI_TERMINOLOGY.md)、[UI_SPECIFICATION.md](UI_SPECIFICATION.md) 与 `UI-P01`～`UI-P03` 全量原型。

---

## 一、全站逐页面视觉与交互对齐核查

| 模块 | 页面 / 功能编号 | 实际源码文件 | 当前对齐状态 | 主要视觉与交互偏差（对照 `UI-G01`～`UI-G12`） | 计划整改阶段 |
|---|---|---|---|---|---|
| **登录与首启** | 登录页 / 首次初始化向导 | `App.vue`、`InitWizard.vue` | **已对齐（02 实测通过）** | 已接入 `GlobalToast`、统一中文错误映射（含 `invalid_credentials`）、区分登录 401 与会话过期 401；已在 1440/1280/390px 实测通过。 | 已完成（`UI-ALIGN-02`） |
| **系统概览** | `OVW-01`～`09`（单首页九区域） | `OverviewPanel.vue` | **标杆已对齐（02 实测通过）** | 已接入公共 `units.ts`、`createLatestRequester`、`isAnyEditorActive()` 保护、全局消息与 `Omnia`/`PaoPaoDNS` 默认名；三视口实测零溢出。 | 已完成（`UI-ALIGN-02`） |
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
| **对象管理** | `OBJ-08` IP 地址库 | `ObjectsPanel.vue` / `IPListManager.vue` | **已对齐（03A 实测通过）** | 已在 `UI-ALIGN-03A` 落地多库注册表、完整可编辑主/备 URL、每来源独立出站、单源测试、整体/单库更新、每周定时、去重 3 版与本地文件导入，1440/390px 实测通过。 | 已完成（`UI-ALIGN-03A`） |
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
| 重复提交与并发配置保护 | **已落地（代表性页面实测）** | `api.ts` `createSubmitLock` 已接入 5 代表性页面写操作；后端 `config.db` 串行写。 | `03B/03C` 全站推广 |
| 自动刷新不覆盖编辑态 | **已落地（底座+概览）** | `composables.ts` `isAnyEditorActive()` 已接入 `OverviewPanel` 静默轮询。 | `03B/03C` 全站推广 |
| 异步请求防旧数据覆盖新数据 | **已落地（底座+概览）** | `api.ts` `createLatestRequester`（`AbortController` + 序号）已接入 `OverviewPanel`。 | `03B/03C` 全站推广 |
| 离开未保存页面确认 | **已落地（全局+代表页实测）** | `App.vue` 导航/登出/`beforeunload` + `ObjectsPanel`/`BaseRoutingPanel` 接入 `useFormDirty`，已浏览器实测 PASS。 | `03B/03C` 全站推广 |
| 会话过期统一重新登录 | **已落地（全局实测 PASS）** | `api.ts` 严格区分登录/试生效复核 401 与受保护接口会话过期 401，`App.vue` 统一处理。 | 已完成（`UI-ALIGN-02`） |
| API 错误中文化与统一消息 | **已落地（全局实测 PASS）** | `api.ts` `translateApiError` + `GlobalToast.vue` 顶部居中 6 级悬浮消息，已三视口实测 PASS。 | `03B/03C` 清理剩余 `<el-alert>` |
| 保存状态与实际运行状态区分 | **已落地（代表性页面）** | `ObjectsPanel`、`BaseRoutingPanel` 已区分本地草稿保存与应用生效提示。 | `03B/03C` 全站推广 |
| 后台任务切页持续执行与查看 | **已落地（真实抓包任务）** | `tasks.ts` + `App.vue` 后台任务中心 + `/api/v1/ops/diagnostics/capture/status` 真实查询（其他后端异步任务留待后续按需演进）。 | 已完成底座（`UI-ALIGN-02`） |
| 权限控制、敏感脱敏与后端授权 | **基本实现** | 后端 RBAC 与敏感字段脱敏完整；`copyText` 禁止复制脱敏掩码。 | `03B/03C` 复核 |
| 默认值恢复、试生效、防失联与回滚 | **已抽离公共组件并实测 PASS** | `TrialConfirmDialog.vue` 已接入 `BaseRoutingPanel` 并经真实 `nexvia-rescue` 看门狗浏览器实测 PASS。 | `03B` 推广至其他高风险页 |
| 返回页面保留筛选与分页 | **部分实现** | `usePagination`（20/50/100）已落地，跨路由记忆参数于 `03B/03C` 按需补齐。 | `03B/03C` |
| 连接中断与空数据区分 / 未知不伪造为 0 | **已落地（底座+代表页）** | `.nx-error-box`（含重试）与 `units.ts` 未知返回「未知」已接入代表性页面。 | `03B/03C` 全站推广 |
| 重要操作日志可追溯 | **基本实现** | 后端审计日志已落盘；`GlobalToast` 支持操作跳转入口。 | `03C` 补全日志跳转 |

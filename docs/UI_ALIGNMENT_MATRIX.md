# Nexvia — 逐页面视觉与交互差异矩阵（`UI_ALIGNMENT_MATRIX.md`）

版本：v1.1（2026-12-16，`UI-ALIGN-02` 完成 5 类代表性页面与全局稳定性底座实测后更新）
权威对照：[UI_GLOBAL_STANDARDS.md](UI_GLOBAL_STANDARDS.md)（`UI-G01`～`UI-G12`）、[UI_TERMINOLOGY.md](UI_TERMINOLOGY.md)、[UI_SPECIFICATION.md](UI_SPECIFICATION.md) 与 `UI-P01`～`UI-P03` 全量原型。

---

## 一、全站逐页面视觉与交互对齐核查

| 模块 | 页面 / 功能编号 | 实际源码文件 | 当前对齐状态 | 主要视觉与交互偏差（对照 `UI-G01`～`UI-G12`） | 计划整改阶段 |
|---|---|---|---|---|---|
| **登录与首启** | 登录页 / 首次初始化向导 | `App.vue`、`InitWizard.vue` | **已对齐（02 实测通过）** | 已接入 `GlobalToast`、统一中文错误映射（含 `invalid_credentials`）、区分登录 401 与会话过期 401；已在 1440/1280/390px 实测通过。 | 已完成（`UI-ALIGN-02`） |
| **系统概览** | `OVW-01`～`09`（单首页九区域） | `OverviewPanel.vue` | **标杆已对齐（02 实测通过）** | 已接入公共 `units.ts`、`createLatestRequester`、`isAnyEditorActive()` 保护、全局消息与 `Omnia`/`PaoPaoDNS` 默认名；三视口实测零溢出。 | 已完成（`UI-ALIGN-02`） |
| **监控中心** | `MON-01` 线路监控 | `MonitoringPanel.vue` | **已对齐（03C）** | 流量统一 `GB`（零 `KiB`/`MiB`/`GiB`），趋势图配色复用 `CHART_COLORS`，链路状态改用 `StatusBadge`。 | 已完成（待 `04` 回归） |
| **监控中心** | `MON-02` 终端监控 | `MonitoringPanel.vue` | **已对齐（03C）** | 已接入搜索工具栏、默认 20 条分页与 IP/MAC 一键复制。 | 已完成（待 `04` 回归） |
| **监控中心** | `MON-03` 连接监控 | `MonitoringPanel.vue` | **已对齐（03C）** | 已接入默认 20/50/100 分页、复制当前页、错误重试块（连接中断与空列表分离）。 | 已完成（待 `04` 回归） |
| **监控中心** | `MON-04` 分流监控 | `MonitoringPanel.vue` | **已对齐（03C）** | 已接入 `StatusBadge` 表达一级分流与 `Omnia` 状态。 | 已完成（待 `04` 回归） |
| **监控中心** | `MON-05` 资源及服务 | `MonitoringPanel.vue` | **已对齐（03C）** | 消除「根分区」与 `MiB`，统一按 `G` 显示并保留 `/` 与 `/var` 分区明细；服务状态中文化 `StatusBadge`。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-01` 接口管理 | `BaseRoutingPanel.vue` | **已对齐（03B）** | 已接入全局悬浮消息、防重复提交锁、隐藏 `br_lan1`/`lo` 与物理口状态展示。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-02` 外网设置 | `BaseRoutingPanel.vue` | **已对齐（03B）** | 已接入全局悬浮消息、删除危险确认弹窗、抽屉 `min(500px, 100vw)` 与 `StatusBadge`。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-03` 内网设置 | `BaseRoutingPanel.vue` | **已对齐（02 实测通过）** | 已接入公共 `TrialConfirmDialog`（实测错密不踢出与正密固化）、删除确认与未保存提醒。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-04` IPv6 设置 | `FullBaseNetworkPanel.vue` | **已对齐（03B）** | 已接入全局悬浮消息、未保存徽章与公共 120s 试生效弹窗。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-05` DHCP 服务 | `BaseRoutingPanel.vue` | **已对齐（03B）** | 活跃租约已接入默认 20 条分页；静态保留删除接入危险确认弹窗；抽屉窄屏适配。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-06` VLAN 管理 | `FullBaseNetworkPanel.vue` | **已对齐（03B）** | 已接入 `StatusBadge`、删除危险确认弹窗、公共 120s 试生效与抽屉窄屏适配。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-07` 静态路由 | `FullBaseNetworkPanel.vue` | **已对齐（03B）** | 已接入默认 20 条分页、删除危险确认弹窗、全局悬浮消息与抽屉窄屏适配。 | 已完成（待 `04` 回归） |
| **网络配置** | `NET-08` 路由表 | `FullBaseNetworkPanel.vue` | **已对齐（03B）** | IPv4/IPv6 路由表已接入默认 20 条分页、长文本一键复制与筛选。 | 已完成（待 `04` 回归） |
| **对象管理** | `OBJ-01`～`OBJ-07` 对象分组 | `ObjectsPanel.vue` | **已对齐（02 实测通过）** | 已接入默认 20 条分页、搜索工具栏、危险删除确认、未保存离开拦截与全局消息。 | 已完成（待 `04` 回归） |
| **对象管理** | `OBJ-08` IP 地址库 | `ObjectsPanel.vue` / `IPListManager.vue` | **已对齐（03A 实测通过）** | 已在 `UI-ALIGN-03A` 落地多库注册表、完整可编辑主/备 URL、每来源独立出站、单源测试、整体/单库更新、每周定时、去重 3 版与本地文件导入，1440/390px 实测通过。 | 已完成（`UI-ALIGN-03A`） |
| **分流策略** | `POL-01`～`POL-06` | `PolicyControlPanel.vue`、`FullBaseNetworkPanel.vue` | **已对齐（03B）** | 已接入全局悬浮消息、`StatusBadge`、对象组下拉选择器（`C22`）、上移/下移优先级保护、删除确认弹窗、公共 120s 试生效与 `POL-06` 应急直连独立危险确认（严守 `POL-02` 主备不负载均衡边界）。 | 已完成（待 `04` 回归） |
| **安全设置** | `SEC-01`～`SEC-07` | `BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue` | **已对齐（03B）** | ACL/NAT/端口映射/静态邻居/访问限制均已接入危险删除确认、对象组下拉选择器、`StatusBadge`、ARP/NDP 默认 20 条分页与 ACL 首条匹配优先级保护。 | 已完成（待 `04` 回归） |
| **DNS 服务** | `DNS-01`、`DNS-03`～`07` | `BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue`、`DiagnosticsPanel.vue` | **已对齐（03B）** | 已接入全局悬浮消息、上游/本地记录/解析策略删除确认、域名组下拉选择与抽屉窄屏适配；`DNS-02` 归组件页规范。 | 已完成（待 `04` 回归） |
| **代理服务** | `PRO-01`～`PRO-10`（Omnia 壳层） | `OmniaMount.vue`、`OmniaWorkspace.vue` | **外部壳层已对齐（03D）** | 外部壳层已接入默认/自定义显示名（`Omnia`）、全局悬浮消息、`StatusBadge`、`JumpLink` 与未安装独立引导，零暴露工程编号；内部业务维持 `PRF-04` 独立轨道边界未重写。 | 壳层已完成（待 `04` 回归） / 业务归 `PRF-04` |
| **扩展与组件** | `SYS-03`、`SYS-04`、`DNS-02`、`EXT-01`～`03` | `ComponentsExtPanel.vue` | **已对齐（02/03C）** | 默认名同步 `Omnia`/`PaoPaoDNS` 等，安装/运行双 `StatusBadge` 分列，停止/卸载接入危险确认与全局消息。 | 已完成（待 `04` 回归） |
| **诊断工具** | `DIA-01`～`DIA-09` | `DiagnosticsPanel.vue` | **已对齐（02/03C）** | 异步抓包已接入 `tasks.ts` 真实后端查询与取消，体检结果中文化 `StatusBadge`，结果支持一键复制与全局消息。 | 已完成（待 `04` 回归） |
| **日志告警** | `LOG-01`～`LOG-06` | `LogsAlertsPanel.vue` | **已对齐（03C）** | 消除 `MiB` 副标题；日志/审计/告警接入默认 20 条分页、一键复制、`StatusBadge`、设备时区与全局消息。 | 已完成（待 `04` 回归） |
| **系统管理** | `SYS-01`～`02`、`SYS-07`、`SYS-09`～`11` | `SystemCorePanel.vue` | **已对齐（03C）** | `SYS-01` 联动设备配置时区；`SYS-02` 消除 `MiB`/「根分区」统一 `G`；账号/SSH 撤销/回滚/应急模式全部接入 `confirmDanger` 与 `StatusBadge`。 | 已完成（待 `04` 回归） |
| **系统管理** | `SYS-05`、`SYS-06`、`SYS-08`、`SYS-10` | `SystemOpsPanel.vue` | **已对齐（03C）** | `SYS-05`/`SYS-06` 接入 `ResourceSourceCard` 与 `G` 单位；`SYS-08` 明确 `age` 认证加密与恢复危险确认；`SYS-10` 删除确认与抽屉窄屏适配。 | 已完成（待 `04` 回归） |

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

## 三、方案B后续目标映射
原对齐证据保留，未修改实现。现行树及旧链接详见[FEATURE_MAP](FEATURE_MAP.md)与[UI_SPECIFICATION](UI_SPECIFICATION.md) §114。NET-07/08→POL、POL-06/DNS-07→DIA、DNS-02→EXT、SYS-04→SYS-03、SEC-04两页签、DIA-06/OPS-07故障包，MON/LOG/SYS快捷使用原权威配置。延期隐藏、WOL及重启按实际能力开放；M02软件中心无需Docker，BASE-D08持续。后续验真实浏览器及旧链接权限。

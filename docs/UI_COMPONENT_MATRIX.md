# Nexvia — 28 类公共能力实现覆盖矩阵（`UI_COMPONENT_MATRIX.md`）

版本：v1.0（2026-12-16，`UI-ALIGN-01` 源码实查基线：`dev` `6806e7c`）
设计原则：优先复用 Vue 3 + Element Plus 现有能力与轻量组合式函数（Composables）/ CSS 规范，**不机械拆分为 28 个过度封装的独立组件**。

状态枚举：`1. 已有且已统一` | `2. 已有但未全局使用` | `3. 部分实现` | `4. 尚未实现` | `5. 重复实现，需要整合` | `6. 不适用`

---

| 编号 | 公共能力 | 状态 | 现有实现位置 | 当前引用页面 | 主要差异与问题 | 建议复用策略与整改范围（`UI-ALIGN-02`/`03`） | 验收条件 |
|---|---|---|---|---|---|---|---|
| `C01` | 全局页面框架 | `1. 已有且已统一` | `web/src/App.vue`、`web/src/core/nav.ts`、`web/src/styles/theme.css` | 全部业务页面 | 顶部栏缺后台任务快捷入口与未保存切页拦截钩子；其余布局、折叠导航、角色标识已统一。 | 保留 `App.vue` 主壳，挂载全局消息容器、`useUnsavedGuard` 与任务角标。 | 桌面/390px 窄屏无溢出；切页拦截生效。 |
| `C02` | 页面容器 | `3. 部分实现` | `theme.css`（`.nx-pagehead`、`.nx-kpi-grid`） | 全站 11 个业务面板 | 各面板内边距、卡片标题、副标题风格大致一致，但部分页头缺少统一操作区对齐与只读提示条。 | 固化 CSS 规范类（`.nx-pagehead` / `.nx-toolbar`），无需新建重型包装组件。 | 全站页头标题、操作区间距与层级一致。 |
| `C03` | 操作按钮 | `3. 部分实现` | Element Plus `el-button` + 各面板内联写法 | 全站 12 面板 | 存在 `＋ 新增` 符号混用、动词不统一（`刷新版本`/`校验并原子激活`/`保存并应用` 混杂）、按钮 `size` 与主次层级偶有偏差。 | 制定 `UI-G03` 按钮用法规范并统一全站动词、主/辅/危险色与禁用反馈。 | 全站无混杂动词；每区块主按钮唯一；禁用态清晰。 |
| `C04` | 图标 | `2. 已有但未全局使用` | `nav.ts`（导航 SVG）、`JumpLink.vue`、`StatusBadge.vue` | 侧边栏 + `OverviewPanel` | 其余 11 个面板的行内操作、工具栏按钮尚无统一线性 SVG 图标，局部仍用字符符号（如 `＋`）。 | 新增轻量 `web/src/core/NxIcon.vue`（按需收录 16–20 个线性 SVG 路径，零外部图标库）。 | 行内操作与工具栏图标线宽/尺寸/配色一致。 |
| `C05` | 页面跳转 | `2. 已有但未全局使用` | `web/src/core/JumpLink.vue`（方案 B 14px `chevron-right` + 外链） | 仅 `OverviewPanel.vue` | 其余页面内部跳转仍使用普通 `<el-button link>` 或缺失跳转入口；外部管理入口未统一区分外链图标。 | 全站站内跳转统一替换 `<JumpLink>`，外链统一 `<JumpLink external>`。 | 全站零 `↗` 残留，内外链视觉一眼可分。 |
| `C06` | 数据表格 | `3. 部分实现` | Element Plus `el-table` | 10 个业务面板 | 列宽、操作列位置大致规范，但缺少长文本一键复制、无统一加载失败态、无规则优先级与普通排序保护声明。 | 复用 `el-table` + 统一样式类与辅助复制指令/按钮；规则表显式禁用破坏优先级的列排序。 | 操作列居最右；长文本可省略/复制；规则排序安全。 |
| `C07` | 表格工具栏 | `5. 重复实现，需要整合` | 各面板自定义 `div` / `.nx-pagehead-actions` | `BaseRoutingPanel`、`FullBaseNetworkPanel`、`ObjectsPanel`、`MonitoringPanel`、`LogsAlertsPanel` | 主操作与搜索/筛选位置不统一（有的放页头、有的放卡片内、有的无搜索）；无统一批量操作栏。 | 抽离轻量 `.nx-table-toolbar` 布局规范（左上主操作/批量条 + 右上搜索/筛选/刷新）。 | 全站列表工具栏左右分区一致。 |
| `C08` | 分页 | `2. 已有但未全局使用` | `el-pagination` 仅见于 `MonitoringPanel.vue`（`MON-03`） | 仅 `MonitoringPanel.vue` | 其余长列表（ARP/NDP、DHCP 租约、路由表、对象组、ACL、审计日志、告警历史）均无前端/后端分页。 | 新增轻量 `usePagination` 组合式函数 + 复用 `el-pagination`（默认 20，选项 20/50/100）。 | 所有可增长列表默认 20 条分页，支持切页与每页条数。 |
| `C09` | 表单 | `3. 部分实现` | Element Plus `el-form` | 全站 11 个配置面板 | 缺统一必填 `*`、缺前端规则校验与中文提示、缺「高级设置」折叠规范、缺未保存脏状态追踪。 | 复用 `el-form` + 新增 `useFormDirty` 组合式函数，统一 `label-position="top"` 与高级折叠区。 | 必填标识明确；非法输入前端即时拦截并中文提示。 |
| `C10` | 弹窗 | `3. 部分实现` | Element Plus `el-dialog` | `BaseRoutingPanel`、`ComponentsExtPanel`、`SystemCorePanel` | 弹窗宽度、底部按钮顺序（取消/确认）与 `:close-on-click-modal="false"` 未全局统一。 | 固化 `el-dialog` 规范（底部右侧取消+主按钮，表单弹窗禁点遮罩误关）。 | 全站弹窗尺寸、按钮顺序与防误关一致。 |
| `C11` | 抽屉 | `3. 部分实现` | Element Plus `el-drawer` | `BaseRoutingPanel`、`FullBaseNetworkPanel`、`ObjectsPanel`、`PolicyControlPanel`、`SystemCorePanel` | 部分抽屉未做窄屏宽度适配（固定 `400px` 在 `390px` 屏幕溢出），未接入未保存关闭确认。 | 抽屉统一 `size="min(500px, 100vw)"` + 底部固定 footer + `before-close` 脏数据确认。 | 桌面与 390px 窄屏抽屉零溢出，未保存退出有确认。 |
| `C12` | 页签 | `1. 已有且已统一` | Element Plus `el-tabs` (`type="border-card"`) | `BaseRoutingPanel`、`FullBaseNetworkPanel`、`ObjectsPanel`、`PolicyControlPanel`、`SystemCorePanel` | 风格基本统一；仅需在切页签时同步校验未保存草稿。 | 保留 `el-tabs` 规范，按需挂接脏状态提示。 | 页签切换流畅，无布局跳动。 |
| `C13` | 状态标签 | `2. 已有但未全局使用` | `web/src/core/StatusBadge.vue` | 仅 `OverviewPanel.vue` | 其余 11 个面板仍大量使用旧 `.nx-badge` span 或后端原始英文枚举（如 `direct_wan`、`RUNNING`）。 | 全站替换 `<StatusBadge>`，统一映射安装/配置/运行三态中文。 | 全站零英文枚举直出，五级语义色与图标统一。 |
| `C14` | 开关 | `3. 部分实现` | Element Plus `el-switch` | `BaseRoutingPanel`、`FullBaseNetworkPanel`、`PolicyControlPanel`、`SystemCorePanel` | 部分开关直接修改内存草稿需点保存，部分即时提交，用户不易区分是否已生效。 | 明确规范：表单内开关随保存提交；列表行内即时开关必须带 `:loading` 与真实生效悬浮消息。 | 开关状态与真实配置/运行态严格一致。 |
| `C15` | 全局消息 | `5. 重复实现，需要整合` | **11 个面板各自内联 `<el-alert>`**（`statusMsg`/`msg`/`ok`/`err`） | 全站 11 面板 | 随滚动移出视口、挤压页面高度、无悬停暂停、无去重、无 6 级时长规范、无法跨抽屉/弹窗悬浮可见。 | 新增 `web/src/core/notify.ts` + `GlobalToast.vue` 挂载于 `App.vue`（固定顶部居中 `z-index: 4000`），全面替换各面板操作结果 `<el-alert>`。 | 悬浮居中、不占布局、悬停暂停、去重、6 级时长实测通过。 |
| `C16` | 危险操作确认 | `4. 尚未实现` | 仅 `SystemCorePanel` 对出厂/重启有内联二次确认；其余删除无确认 | 缺失 | `ObjectsPanel`、`BaseRoutingPanel`、`FullBaseNetworkPanel` 行内点击「删除」直接移除数据，无确认弹窗。 | 新增 `web/src/core/confirm.ts`（基于 `ElMessageBox.confirm` 统一样式与危险红主按钮，或轻量模态框）。 | 删除、卸载、回滚、重启、恢复出厂均弹出独立确认框。 |
| `C17` | 加载与进度 | `3. 部分实现` | 零散 `:loading` 按钮 | 全站 | 缺少首屏加载骨架屏/局部遮罩、缺少长耗时任务进度展示；仅 `OverviewPanel` 实现了后台静默刷新防抖。 | 统一推广 `OverviewPanel` 静默刷新模式 + 表格 `v-loading` + 耗时操作进度提示。 | 自动刷新零按钮抖动；耗时操作有明确进度反馈。 |
| `C18` | 空状态 | `3. 部分实现` | `el-table` `empty-text` 零散文案 | 10 个业务面板 | 卡片/图表/非表格空状态缺乏统一文案与引导操作，且未与请求失败态严格区分。 | 统一空状态样式与文案（「暂无 XX，点击上方新增」），独立于错误状态。 | 正常空数据与网络异常清晰可分。 |
| `C19` | 错误状态 | `3. 部分实现` | 各面板 `loadErr` 内联 `<el-alert>` + `api.ts` 原始英文报错 | 全站 | 后端英文错误（如 `HTTP 502`、`control_plane_unavailable`）直出；缺一键「重试」按钮；缺 401 自动登出。 | 在 `api.ts` 增加统一中文错误翻译与 401 会话过期钩子；列表加载失败展示中文错误块 +「重试」。 | 断网/服务异常显示中文原因与重试入口，不伪装为空数据。 |
| `C20` | 图表 | `3. 部分实现` | `OverviewPanel.vue`（纯 SVG 实时速率）、`MonitoringPanel.vue`（纯 SVG 历史趋势） | 2 个面板 | `OverviewPanel` 已按 `KB/s`/`MB/s` + `GB` 精修，`MonitoringPanel` 仍使用 `MiB`/`GiB` 且配色/悬浮提示未复用同一格式化函数。 | 抽离 `web/src/core/units.ts`（统一 `G`/`GB`/`KB/s`/`MB/s`/`Mbps`/`Gbps`）与统一 SVG 趋势图配色（上行蓝/下行绿）。 | 概览与监控中心单位、精度、图例与配色完全一致。 |
| `C21` | 网络接口选择 | `2. 已有但未全局使用` | `web/src/core/nic.ts`（`isPhysicalInterface` 等） | `OverviewPanel`、`BaseRoutingPanel`、`FullBaseNetworkPanel` | `PolicyControlPanel`、`DiagnosticsPanel`（抓包/Ping 选口）、`InitWizard` 尚未统一接入 `nic.ts` 分场景过滤。 | 推广 `nic.ts`：普通绑口仅物理口；诊断页按需分组展示物理口/逻辑口/虚拟口。 | 普通界面与绑口列表零 `br_lan1`/`lo` 泄露。 |
| `C22` | 地址及对象选择 | `4. 尚未实现` | 各表单手动输入文本 | `BaseRoutingPanel`（ACL）、`FullBaseNetworkPanel`、`PolicyControlPanel` | ACL、访问限制、分流规则中引用对象组（IP/MAC/域名/端口/时间组）多为手填字符串，缺少统一下拉/多选器。 | 新增轻量 `useObjectOptions` 组合式函数，从当前 `cfg.objects` 动态生成下拉选项（兼容手填 CIDR）。 | ACL/分流可直接下拉选择已建对象组，减少拼写错误。 |
| `C23` | 组件管理交互 | `3. 部分实现` | `ComponentsExtPanel.vue` | `SYS-03`、`SYS-04`、`DNS-02`、`EXT-01..03` | 默认名仍含旧文案（`代理服务`/`自建 DNS`），未区分安装/配置/运行三态，概览外组件卡片仍混杂内部隔离端点与用户入口。 | 后端 `manager.go` 同步默认名（`Omnia`/`PaoPaoDNS` 等）；前端区分三态、外链管理入口与高级详情折叠。 | 默认名与自定义名全局一致；三态清晰；内外入口分离。 |
| `C24` | 资源更新交互 | `4. 尚未实现` | `ObjectsPanel`（仅手动粘贴）、`SystemOpsPanel`（APT/升级零散按钮） | 缺失统一契约 | `OBJ-08` 缺可编辑完整 URL/备用 URL/测试/远程更新/周期调度；无统一资源源卡片与整体/单独更新交互。 | 在 `UI-ALIGN-02`/`03` 落地 `UI-G11` 资源更新公共模式，优先在 `OBJ-08` 与 `SYS-05`/`SYS-06` 贯通。 | 满足 §八与 §九全部源配置、测试、单独/整体更新与原子回滚要求。 |
| `C25` | 文件导入导出 | `3. 部分实现` | `SystemOpsPanel.vue`（备份导出/恢复）、`ObjectsPanel.vue`（文本框粘贴） | 2 个面板 | `OBJ-08` 仅支持文本框粘贴不支持本地 `.txt` 文件上传；缺少统一文件大小/格式前端预检与下载命名规范。 | 抽离轻量文件读写 helper（`readTextFile` / `downloadBlob`），支持拖拽/选择文件与导出。 | 备份、IP 库、配置导出导入均支持文件校验与明确反馈。 |
| `C26` | 任务状态 | `4. 尚未实现` | `DiagnosticsPanel` 局部抓包轮询 | 缺失全局任务中心 | 切页后长耗时任务（更新、组件安装、抓包、测速、恢复）进度丢失，用户无法查看仍在执行的后台任务。 | 新增 `web/src/core/tasks.ts` 轻量任务状态存储 + 顶部栏任务角标/抽屉，复用后端现有异步任务状态接口。 | 切页后后台任务不中断，可随时展开查看进度与结果。 |
| `C27` | 敏感字段 | `3. 部分实现` | `el-input type="password" show-password` 零散使用 | `InitWizard`、`BaseRoutingPanel`、`ComponentsExtPanel`、`SystemCorePanel` | 部分页面缺少「留空保留已存密钥」统一提示，只读角色下部分只读展示需确保后端已脱敏。 | 统一敏感字段输入规范与脱敏占位文案，保持后端不回传明文密钥契约。 | 密码/Token/私钥默认遮蔽，更新不覆盖未改动密钥。 |
| `C28` | 配置试生效与回滚 | `2. 已有但未全局使用` | `BaseRoutingPanel.vue`（L651–665，120s 弹窗 + 二次密码确认） | 仅 `BaseRoutingPanel.vue` | `FullBaseNetworkPanel`（VLAN/路由/ACL）、`PolicyControlPanel`（分流）、`SystemCorePanel` 尚未共享同一试生效弹窗组件。 | 抽离 `web/src/core/TrialConfirmDialog.vue` 与 `useTrialApply`，高风险变更统一复用。 | 所有高风险网络/安全变更均支持 120s 试生效、二次认证与自动回滚。 |

---

## 覆盖统计摘要

- **1. 已有且已统一**：`2` 项（`C01`、`C12`）
- **2. 已有但未全局使用**：`6` 项（`C04`、`C05`、`C08`、`C13`、`C21`、`C28`）
- **3. 部分实现**：`14` 项（`C02`、`C03`、`C06`、`C09`、`C10`、`C11`、`C14`、`C17`、`C18`、`C19`、`C20`、`C23`、`C25`、`C27`）
- **4. 尚未实现**：`4` 项（`C16`、`C22`、`C24`、`C26`）
- **5. 重复实现，需要整合**：`2` 项（`C07`、`C15`）
- **6. 不适用**：`0` 项

# Nexvia — 28 类公共能力实现覆盖矩阵（`UI_COMPONENT_MATRIX.md`）

版本：v1.1（2026-12-16，`UI-ALIGN-02` 落地后刷新，分支 `feature/ui-global-alignment`）
设计原则：优先复用 Vue 3 + Element Plus 现有能力与轻量组合式函数（Composables）/ CSS 规范，**不机械拆分为 28 个过度封装的独立组件**。

状态枚举：`1. 已有且已统一` | `2. 已有但未全局使用` | `3. 部分实现` | `4. 尚未实现` | `5. 重复实现，需要整合` | `6. 不适用`

---

| 编号 | 公共能力 | 状态 | 现有实现位置 | 当前引用页面 | 主要差异与问题 | 建议复用策略与整改范围（`UI-ALIGN-02`/`03`） | 验收条件 |
|---|---|---|---|---|---|---|---|
| `C01` | 全局页面框架 | `1. 已有且已统一` | `web/src/App.vue`、`web/src/core/nav.ts`、`web/src/styles/theme.css` | 全部业务页面 | `UI-ALIGN-02` 已在 `App.vue` 挂载 `GlobalToast`、统一 401 会话过期、未保存切页拦截、后台任务中心抽屉与设备时区同步。 | 维持统一框架，后续页面按需接入 `useFormDirty`。 | 桌面/1280/390px 窄屏无溢出；切页拦截已浏览器实测 PASS。 |
| `C02` | 页面容器 | `3. 部分实现` | `theme.css`（`.nx-pagehead`、`.nx-kpi-grid`） | 全站 11 个业务面板 | 各面板内边距、卡片标题、副标题风格大致一致，但部分页头缺少统一操作区对齐与只读提示条。 | 固化 CSS 规范类（`.nx-pagehead` / `.nx-toolbar`），无需新建重型包装组件。 | 全站页头标题、操作区间距与层级一致。 |
| `C03` | 操作按钮 | `3. 部分实现` | Element Plus `el-button` + 各面板内联写法 | 全站 12 面板 | 存在 `＋ 新增` 符号混用、动词不统一（`刷新版本`/`校验并原子激活`/`保存并应用` 混杂）、按钮 `size` 与主次层级偶有偏差。 | 制定 `UI-G03` 按钮用法规范并统一全站动词、主/辅/危险色与禁用反馈。 | 全站无混杂动词；每区块主按钮唯一；禁用态清晰。 |
| `C04` | 图标 | `2. 已有但未全局使用` | `web/src/core/NxIcon.vue`、`nav.ts`、`JumpLink.vue`、`StatusBadge.vue` | `App.vue` + 5 代表性页面 | `UI-ALIGN-02` 已建立轻量线性 SVG 组件 `NxIcon.vue` 并接入代表性页面；其余面板于 `03B/03C` 推广。 | 其余页面行内操作与工具栏统一替换 `<NxIcon>`。 | 行内操作与工具栏图标线宽/尺寸/配色一致。 |
| `C05` | 页面跳转 | `2. 已有但未全局使用` | `web/src/core/JumpLink.vue`（方案 B 14px `chevron-right` + 外链） | 仅 `OverviewPanel.vue` | 其余页面内部跳转仍使用普通 `<el-button link>` 或缺失跳转入口；外部管理入口未统一区分外链图标。 | 全站站内跳转统一替换 `<JumpLink>`，外链统一 `<JumpLink external>`。 | 全站零 `↗` 残留，内外链视觉一眼可分。 |
| `C06` | 数据表格 | `3. 部分实现` | Element Plus `el-table` | 10 个业务面板 | 列宽、操作列位置大致规范，但缺少长文本一键复制、无统一加载失败态、无规则优先级与普通排序保护声明。 | 复用 `el-table` + 统一样式类与辅助复制指令/按钮；规则表显式禁用破坏优先级的列排序。 | 操作列居最右；长文本可省略/复制；规则排序安全。 |
| `C07` | 表格工具栏 | `2. 已有但未全局使用` | `theme.css`（`.nx-table-toolbar` / `.nx-table-footer`） | `App.vue` 任务抽屉 + `ObjectsPanel` | `UI-ALIGN-02` 已固化统一左右分区工具栏样式并在 `ObjectsPanel` 实测；其余列表页于 `03B/03C` 统一替换。 | 全站列表逐步替换 `.nx-table-toolbar`。 | 全站列表工具栏左右分区一致。 |
| `C08` | 分页 | `2. 已有但未全局使用` | `composables.ts`（`usePagination`）+ `el-pagination` | `MonitoringPanel`、`ObjectsPanel`、`BaseRoutingPanel`（DHCP 租约） | `UI-ALIGN-02` 已抽出 `usePagination`（默认 20，选项 20/50/100）并接入代表性页面；其余长列表于 `03B/03C` 推广。 | 其余可增长列表统一接入 `usePagination`；大列表登记后端有界分页。 | 所有可增长列表默认 20 条分页，支持切页与每页条数。 |
| `C09` | 表单 | `3. 部分实现` | Element Plus `el-form` | 全站 11 个配置面板 | 缺统一必填 `*`、缺前端规则校验与中文提示、缺「高级设置」折叠规范、缺未保存脏状态追踪。 | 复用 `el-form` + 新增 `useFormDirty` 组合式函数，统一 `label-position="top"` 与高级折叠区。 | 必填标识明确；非法输入前端即时拦截并中文提示。 |
| `C10` | 弹窗 | `3. 部分实现` | Element Plus `el-dialog` | `BaseRoutingPanel`、`ComponentsExtPanel`、`SystemCorePanel` | 弹窗宽度、底部按钮顺序（取消/确认）与 `:close-on-click-modal="false"` 未全局统一。 | 固化 `el-dialog` 规范（底部右侧取消+主按钮，表单弹窗禁点遮罩误关）。 | 全站弹窗尺寸、按钮顺序与防误关一致。 |
| `C11` | 抽屉 | `3. 部分实现` | Element Plus `el-drawer` | `BaseRoutingPanel`、`FullBaseNetworkPanel`、`ObjectsPanel`、`PolicyControlPanel`、`SystemCorePanel` | 部分抽屉未做窄屏宽度适配（固定 `400px` 在 `390px` 屏幕溢出），未接入未保存关闭确认。 | 抽屉统一 `size="min(500px, 100vw)"` + 底部固定 footer + `before-close` 脏数据确认。 | 桌面与 390px 窄屏抽屉零溢出，未保存退出有确认。 |
| `C12` | 页签 | `1. 已有且已统一` | Element Plus `el-tabs` (`type="border-card"`) | `BaseRoutingPanel`、`FullBaseNetworkPanel`、`ObjectsPanel`、`PolicyControlPanel`、`SystemCorePanel` | 风格基本统一；仅需在切页签时同步校验未保存草稿。 | 保留 `el-tabs` 规范，按需挂接脏状态提示。 | 页签切换流畅，无布局跳动。 |
| `C13` | 状态标签 | `2. 已有但未全局使用` | `web/src/core/StatusBadge.vue` | 仅 `OverviewPanel.vue` | 其余 11 个面板仍大量使用旧 `.nx-badge` span 或后端原始英文枚举（如 `direct_wan`、`RUNNING`）。 | 全站替换 `<StatusBadge>`，统一映射安装/配置/运行三态中文。 | 全站零英文枚举直出，五级语义色与图标统一。 |
| `C14` | 开关 | `3. 部分实现` | Element Plus `el-switch` | `BaseRoutingPanel`、`FullBaseNetworkPanel`、`PolicyControlPanel`、`SystemCorePanel` | 部分开关直接修改内存草稿需点保存，部分即时提交，用户不易区分是否已生效。 | 明确规范：表单内开关随保存提交；列表行内即时开关必须带 `:loading` 与真实生效悬浮消息。 | 开关状态与真实配置/运行态严格一致。 |
| `C15` | 全局消息 | `2. 已有但未全局使用` | `web/src/core/notify.ts` + `GlobalToast.vue`（已挂载于 `App.vue`） | `App.vue` + 5 代表性页面 | `UI-ALIGN-02` 已完成全站唯一顶部居中悬浮消息体系（6 级时长、悬停暂停、去重、`critical` 不挤出、高于弹窗/抽屉）并实测 PASS；其余 6 个业务面板将于 `03B/03C` 替换旧 `<el-alert>`。 | `03B/03C` 清理剩余面板内联操作结果 `<el-alert>`。 | 悬浮居中、不占布局、不裁切已浏览器实测 PASS。 |
| `C16` | 危险操作确认 | `2. 已有但未全局使用` | `web/src/core/confirm.ts`（`confirmDanger` / `confirmUnsavedLeave`） | `App.vue`、`ObjectsPanel`、`BaseRoutingPanel`、`ComponentsExtPanel` | `UI-ALIGN-02` 已落地独立危险确认弹窗并在删除/回退/停服/卸载实测 PASS；其余面板于 `03B/03C` 全面接入。 | 全站危险动作统一接入 `confirmDanger`。 | 删除、卸载、回滚、重启、恢复出厂均弹出独立确认框。 |
| `C17` | 加载与进度 | `3. 部分实现` | 零散 `:loading` 按钮 | 全站 | 缺少首屏加载骨架屏/局部遮罩、缺少长耗时任务进度展示；仅 `OverviewPanel` 实现了后台静默刷新防抖。 | 统一推广 `OverviewPanel` 静默刷新模式 + 表格 `v-loading` + 耗时操作进度提示。 | 自动刷新零按钮抖动；耗时操作有明确进度反馈。 |
| `C18` | 空状态 | `3. 部分实现` | `el-table` `empty-text` 零散文案 | 10 个业务面板 | 卡片/图表/非表格空状态缺乏统一文案与引导操作，且未与请求失败态严格区分。 | 统一空状态样式与文案（「暂无 XX，点击上方新增」），独立于错误状态。 | 正常空数据与网络异常清晰可分。 |
| `C19` | 错误状态 | `3. 部分实现` | 各面板 `loadErr` 内联 `<el-alert>` + `api.ts` 原始英文报错 | 全站 | 后端英文错误（如 `HTTP 502`、`control_plane_unavailable`）直出；缺一键「重试」按钮；缺 401 自动登出。 | 在 `api.ts` 增加统一中文错误翻译与 401 会话过期钩子；列表加载失败展示中文错误块 +「重试」。 | 断网/服务异常显示中文原因与重试入口，不伪装为空数据。 |
| `C20` | 图表 | `3. 部分实现` | `OverviewPanel.vue`（纯 SVG 实时速率）、`MonitoringPanel.vue`（纯 SVG 历史趋势） | 2 个面板 | `OverviewPanel` 已按 `KB/s`/`MB/s` + `GB` 精修，`MonitoringPanel` 仍使用 `MiB`/`GiB` 且配色/悬浮提示未复用同一格式化函数。 | 抽离 `web/src/core/units.ts`（统一 `G`/`GB`/`KB/s`/`MB/s`/`Mbps`/`Gbps`）与统一 SVG 趋势图配色（上行蓝/下行绿）。 | 概览与监控中心单位、精度、图例与配色完全一致。 |
| `C21` | 网络接口选择 | `2. 已有但未全局使用` | `web/src/core/nic.ts`（`isPhysicalInterface` 等） | `OverviewPanel`、`BaseRoutingPanel`、`FullBaseNetworkPanel` | `PolicyControlPanel`、`DiagnosticsPanel`（抓包/Ping 选口）、`InitWizard` 尚未统一接入 `nic.ts` 分场景过滤。 | 推广 `nic.ts`：普通绑口仅物理口；诊断页按需分组展示物理口/逻辑口/虚拟口。 | 普通界面与绑口列表零 `br_lan1`/`lo` 泄露。 |
| `C22` | 地址及对象选择 | `2. 已有但未全局使用` | `web/src/core/composables.ts`（`useObjectOptions`） | 底座已就绪，待策略页接入 | `UI-ALIGN-02` 已建立 `useObjectOptions` 公共选择器组合式函数；待 `03B` 接入 ACL/分流/访问限制表单。 | `UI-ALIGN-03B` 在 `FullBaseNetworkPanel` 与 `PolicyControlPanel` 全面接入。 | ACL/分流可直接下拉选择已建对象组，减少拼写错误。 |
| `C23` | 组件管理交互 | `2. 已有但未全局使用` | `ComponentsExtPanel.vue` + `internal/components/manager.go` | `SYS-03`、`SYS-04`、`DNS-02`、`EXT-01..03` | `UI-ALIGN-02` 已同步默认显示名（`Omnia`/`PaoPaoDNS` 等）、双 `StatusBadge` 分列与危险确认弹窗；外部管理入口与镜像源细节于 `03C` 补齐。 | `UI-ALIGN-03C` 补齐外链入口与高级详情折叠。 | 默认名与自定义名全局一致；三态清晰。 |
| `C24` | 资源更新交互 | `3. 部分实现` | `web/src/core/ResourceSourceCard.vue` + `ObjectsPanel`（`OBJ-08`） | `ObjectsPanel.vue`（`OBJ-08`） | `UI-ALIGN-02` 已建立公共 `ResourceSourceCard` 交互卡片；`OBJ-08` 多库远程 URL 更新后端与完整 UI 按 `D86` 排入 `UI-ALIGN-03A` 首要专项。 | `UI-ALIGN-03A` 完成 `OBJ-08` 多库全闭环，`03C` 推广至 `SYS-05`/`SYS-06`。 | 满足 `UI-G11` 源配置、测试、单独/整体更新与原子回滚要求。 |
| `C25` | 文件导入导出 | `2. 已有但未全局使用` | `composables.ts`（`readTextFile`/`downloadBlob`） | `ObjectsPanel`（`OBJ-08` 本地文件导入）、`SystemOpsPanel` | `UI-ALIGN-02` 已抽离公共文件读写 helper 并接入 `OBJ-08` 文件导入；备份/配置导入于 `03C` 统一复用。 | `03C` 推广至备份与配置导入导出。 | 备份、IP 库、配置导出导入均支持文件校验与明确反馈。 |
| `C26` | 任务状态 | `2. 已有但未全局使用` | `web/src/core/tasks.ts` + `App.vue` 后台任务中心 + `/api/v1/ops/diagnostics/capture/status` | `App.vue`、`DiagnosticsPanel.vue`（`DIA-04`） | `UI-ALIGN-02` 已落地真实后端任务中心（支持切页与刷新后重查真实抓包状态）；其他耗时操作的后端异步任务化留待对应阶段演进（零前端假任务）。 | 后续后端新增异步任务端点时接入 `tasks.ts`。 | 切页与刷新后后台任务真实状态可查询。 |
| `C27` | 敏感字段 | `3. 部分实现` | `el-input type="password" show-password` + `copyText` 脱敏防复制 | `InitWizard`、`BaseRoutingPanel`、`ComponentsExtPanel`、`SystemCorePanel` | `copyText` 已禁止复制 `***CONFIGURED***` 脱敏字段；其余页面于 `03B/03C` 统一留空保留文案。 | 统一敏感字段输入规范与脱敏占位文案。 | 密码/Token/私钥默认遮蔽，更新不覆盖未改动密钥。 |
| `C28` | 配置试生效与回滚 | `2. 已有但未全局使用` | `web/src/core/TrialConfirmDialog.vue` | `BaseRoutingPanel.vue`（已三视口实测 PASS） | `UI-ALIGN-02` 已抽离公共 `TrialConfirmDialog.vue` 并在 `NET-03` 实测错密不踢出与正密固化通过；其余高风险页于 `03B` 复用。 | `UI-ALIGN-03B` 在 `FullBaseNetworkPanel`、`PolicyControlPanel` 复用。 | 所有高风险网络/安全变更均支持 120s 试生效、二次认证与自动回滚。 |

---

## 覆盖统计摘要（`UI-ALIGN-02` 完成后）

- **1. 已有且已统一**：`2` 项（`C01`、`C12`）
- **2. 已有但未全局使用**（公共底座已建并经 5 类代表性页面实测，待 `03B/03C` 全站推广）：`14` 项（`C04`、`C05`、`C07`、`C08`、`C13`、`C15`、`C16`、`C21`、`C22`、`C23`、`C25`、`C26`、`C28` 及 `C20` 单位底座）
- **3. 部分实现**：`12` 项（`C02`、`C03`、`C06`、`C09`、`C10`、`C11`、`C14`、`C17`、`C18`、`C19`、`C24`、`C27`）
- **4. 尚未实现**：`0` 项（`C16`/`C22`/`C24`/`C26` 均已建立真实底座）
- **5. 重复实现，需要整合**：`0` 项（`C07`/`C15` 已统一公共规范与唯一悬浮消息服务）
- **6. 不适用**：`0` 项

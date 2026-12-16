# Nexvia — `UI-ALIGN-02` 阶段验收与三视口浏览器实测报告

- **阶段代号与完整中文任务名称**：`UI-ALIGN-02：公共组件及全局交互机制统一实施`
- **日期**：2026-12-16
- **任务分支**：`feature/ui-global-alignment`（基于 `dev` `6806e7c`）
- **权威依据**：[UI_GLOBAL_STANDARDS.md](../UI_GLOBAL_STANDARDS.md)（v1.1）、[UI_TERMINOLOGY.md](../UI_TERMINOLOGY.md)（v1.2）、[UI_ALIGNMENT_PLAN.md](../UI_ALIGNMENT_PLAN.md)（v1.1）、[DECISIONS.md](../DECISIONS.md)（`D85 / UI-D43`、`D86 / UI-D44`）

---

## 一、实施范围与核心交付

1. **阶段性检查点与规范补充**：
   - 在 [AGENTS.md](../../AGENTS.md) 与 [DEVELOPMENT.md](../DEVELOPMENT.md) 中补充阶段性接力检查点机制及 `golang:1.26-bookworm` Docker 开发环境说明；
   - 分别提交 `UI-ALIGN-01-R` 规范修订（`95b9430`）与 `UI-ALIGN-02` 底座 WIP 检查点（`5c77c1a`）。
2. **后端真实能力补齐**：
   - `internal/components/manager.go` & `exec_test.go`：组件默认显示名同步为 `Omnia`、`PaoPaoDNS`（保持内部 `id` 不变）；
   - `cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`：暴露真实 `POST /api/v1/ops/diagnostics/capture/status`（对接 `CaptureManager.Get(id)`）并兼容 `diag_capture_cancel` 的 `id`/`job_id` 字段，使全局后台任务中心可跨页及刷新浏览器后真实重查抓包任务状态。
3. **`App.vue` 全局接入**：
   - 挂载 `<GlobalToast />`（固定顶部居中 `z-index: 4000`、6 级时长、悬停/聚焦暂停、同类去重、手动关闭、`critical` 不可挤出）；
   - 接入 `setSessionExpiredHandler` 统一处理受保护接口 401 会话过期（严格区分登录/初始化/试生效二次密码复核 401）；
   - 接入 `isAnyEditorDirty` + `confirmUnsavedLeave`（切换导航、退出登录及浏览器 `beforeunload` 拦截）；
   - 顶部栏接入「后台任务中心」入口与抽屉（仅追踪真实后端异步任务），接入设备配置时区同步（默认 `Asia/Shanghai`）。
4. **5 个代表性业务页面接入**：
   - `OverviewPanel.vue`：接入公共 `units.ts`、`createLatestRequester`（防乱序覆盖）、`isAnyEditorActive()`（自动刷新不覆盖编辑态）、`.nx-error-box` 与全局消息；
   - `ObjectsPanel.vue`：接入 `GlobalToast`、`useFormDirty`、`confirmDanger`、`usePagination`（20/50/100）、`copyText`、`readTextFile`、`ResourceSourceCard` 与 `OBJ-08` 中文化出站标签；
   - `BaseRoutingPanel.vue`：抽离并接入公共 `<TrialConfirmDialog>`（120 秒试生效 + 独立后端看门狗与密码复核）、`confirmDanger`、`useFormDirty`、`usePagination`（DHCP 租约）与 `StatusBadge`；
   - `DiagnosticsPanel.vue`：异步抓包接入 `tasks.ts` 真实后端任务追踪与取消，`DIA-06` 体检结果中文化 `StatusBadge`，诊断输出一键复制；
   - `ComponentsExtPanel.vue`：安装状态与运行状态双 `StatusBadge` 分列、停止/卸载接入 `confirmDanger`、防重复提交锁与全局悬浮消息。

---

## 二、软件回归验证结果

| 验证项 | 执行环境与命令 | 结果 | 关键说明 |
|---|---|---|---|
| 文档与基线完整性 | `python3 scripts/check_docs.py` | **PASS** | `required=30, history_preserved=2, baseline_blobs=24, matrix_ids=66` |
| Go 全量无缓存竞态测试 | `docker run --rm --user 1000:1000 ... golang:1.26-bookworm go test -count=1 -race ./...` | **PASS** | **19/19 包全部通过**（含 `TestV05OpenAPIRouteZeroDiff` 83 路由零差集与 `TestCustomDisplayNamePreservesInternalID`） |
| 前端 TypeScript 类型检查 | `cd web && npm run typecheck`（`vue-tsc --noEmit`） | **PASS** | 零类型错误 |
| 前端生产构建与零 CDN 检查 | `cd web && npm run build` + `grep` 检查 `dist/` | **PASS** | `ZERO_CDN_CONFIRMED`，1668 模块打包通过 |

---

## 三、真实浏览器三视口验收结果（真实 `nexvia-ctl` + `nexvia-api` + `nexvia-rescue` + `web/dist`）

测试环境：在隔离临时目录启动真实编译的 `nexvia-ctl`（`-apply-system=false` + 真实 `-rescue-bin`）、`nexvia-api`（`http://127.0.0.1:18080`，静态托管最新 `web/dist`），通过真实 Chromium 浏览器执行交互验证并留存截图证据。

| 视口 / 场景 | 验收要点 | 结果 | 实测现象与修复记录 |
|---|---|---|---|
| **首次初始化与登录 401**（`1440×900`） | 首次初始化向导；输入错误密码 401 不误报会话过期 | **PASS** | 首轮实测抓到 `api.ts` 未匹配下划线 `invalid_credentials` 导致误报「登录状态已失效」；当场修复后复测正确展示「用户名或密码错误，请核对后重试」。 |
| **系统概览 `OVW`**（`1440×900`） | 顶部 `StatusBadge` 与「任务」抽屉；`G`/`GB`/`KB/s` 单位；`Omnia`/`PaoPaoDNS` 默认名 | **PASS** | `hasG/hasGB/hasKBs=true, hasMiB/hasGiB=false`；可选组件展示 `Omnia` 与 `PaoPaoDNS`；后台任务抽屉开合正常。 |
| **对象管理 `OBJ-02` & `OBJ-08`**（`1440×900`） | 新增草稿、全局悬浮消息居中不裁切、未保存切页拦截、应用生效、危险删除确认弹窗、`OBJ-08` 中文「直连 WAN」与失败保留草稿 | **PASS** | 顶部 `.nx-toast-portal` 居中（`y=16, width=520, z-index=4000`）且带关闭按钮；未保存切页弹出拦截弹窗；点击应用返回 200；行内删除弹出独立危险确认框；`OBJ-08` 输入 `invalid-cidr` 报错后草稿完整保留。首轮同时修复了未初始化时 `ObjectsPanel`/`BaseRoutingPanel` 空白提示。 |
| **内网 `NET-03` 120s 试生效**（`1440×900`） | 公共 `TrialConfirmDialog` 倒计时；错密复核 401 不踢出登录页且悬浮消息高于弹窗零裁切；正密确认固化 | **PASS** | 倒计时由 `120s` 持续递减；输入错密返回 401，红色悬浮错误显示在试生效弹窗之上零裁切且 `loginVisible=false`；输入正确密码后返回 200、弹窗关闭并弹出绿色固化提示。同时修复了 `api.ts` 对后端含 `aborted` 文案的误译。 |
| **组件管理 `SYS-03` & 诊断 `DIA-04/06`**（`1440×900`） | 6 个组件默认名与安装/运行双徽章；体检中文化徽章；抓包异步入口 | **PASS** | 6 组件默认名一致，双 `StatusBadge` 分列；路由体检展示「通过/警告」中文徽章；异步抓包按钮完整。 |
| **`1280×720` 桌面视口** | 系统概览与对象管理无横向溢出 | **PASS** | `htmlBox.width = 1264.8`，所有卡片/主内容右边界均 `<= 1264.8`，零横向溢出。 |
| **`390×844` 窄屏视口** | 折叠菜单、系统概览、对象管理新增抽屉、后台任务抽屉与顶部悬浮消息无溢出不裁切 | **PASS** | 概览单列堆叠无溢出；`OBJ-02` 抽屉 `width=390.4` 全宽适配，取消/保存按钮完整可见；窄屏悬浮消息 `width=366.4` 居中不裁切。 |

---

## 四、已登记的边界与未覆盖缺口

1. **后台任务中心范围（诚实登记）**：当前后端具备真实异步任务 ID 与状态查询接口的仅 `DIA-04` 异步抓包（`/api/v1/ops/diagnostics/capture/{start,status,cancel}`）；其余耗时操作（如产品升级、组件安装、备份恢复、多库远程更新）的后端异步任务化留待各自对应阶段按需演进，前端绝不模拟假任务。
2. **剩余页面对齐**：除本阶段 5 个代表性页面外，其余业务页面（`FullBaseNetworkPanel.vue`、`PolicyControlPanel.vue`、`MonitoringPanel.vue`、`LogsAlertsPanel.vue`、`SystemCorePanel.vue`、`SystemOpsPanel.vue`、`OmniaMount.vue`）按计划分别在 `UI-ALIGN-03B`、`03C`、`03D` 推进。
3. **物理机与真实宽带边界**：本报告结论仅覆盖 **软件功能闭环（`L3`）与本机隔离实时前后端浏览器交互验证**，不代表 `L4-Full` 断网 KVM ISO 回归或 `L5` N3710 物理机验收通过。

---

## 五、下一阶段计划：`UI-ALIGN-03A：OBJ-08 IP 地址库远程更新及多库管理专项`

获用户审阅并授权后，在当前分支继续执行最高优先级专项 **`UI-ALIGN-03A：OBJ-08 IP 地址库远程更新及多库管理专项`**：
1. **后端多库注册表与下载更新器（`internal/iplist/` + `cmd/nexvia-ctl/` + `cmd/nexvia-api/` + `api/openapi.yaml`）**：
   - 支持国内双栈、运营商 IPv4/IPv6 与自定义库；每库独立配置主来源与备用来源完整下载 URL（严禁前后端拼接/改写 URL，不拆分仓库/分支/路径/CDN 字段）；
   - 每个下载来源独立配置直连或代理出站（默认国内库直连不依赖 Omnia；代理不可用 fail-closed 严禁降级直连）；
   - 实现来源可达性与格式测试（采用该来源自身出站）、默认每周自动更新调度、整体更新与单库独立更新、单库故障隔离、保留最近 3 版且内容未变化不生成重复版本、区分 CIDR/地址族/异常覆盖校验 + 本地 SHA256 内容指纹 + 上游可信摘要/签名校验。
2. **候选默认源实测核验**：实测核验 `gaoyifan/china-operator-ip` 两条候选默认地址的可达性、格式、许可与缓存时效。
3. **前端接入（`ObjectsPanel.vue` `OBJ-08`）**：基于 `ResourceSourceCard.vue` 落地多库配置、完整 URL 编辑/恢复默认、单源测试、整体/单库更新、定时调度与本地文件导入完整闭环。

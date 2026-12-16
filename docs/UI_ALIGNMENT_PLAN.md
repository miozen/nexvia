# Nexvia — 全局 UI 对齐与功能缺口整改计划（`UI_ALIGNMENT_PLAN.md`）

版本：v1.0（2026-12-16，`UI-ALIGN-01` 输出）
前置基线：`dev` `6806e7c`（已合入 `UI-R1`～`UI-R4`、`UI-D41` 与 `CON-BOOT-FIX`），任务分支 `feature/ui-global-alignment`。

---

## 一、分阶段实施路线与依赖关系

```
UI-ALIGN-01（本轮完成：规范收敛、28 类组件审查与功能缺口核查）
   │
   ▼
UI-ALIGN-02（公共组件、全局消息与前端稳定性底座统一实施）
   │
   ▼
UI-ALIGN-03（逐模块应用公共规范 + 补齐 OBJ-08 远程更新与既有功能遗漏）
   │
   ▼
UI-ALIGN-04（全站交叉审查、桌面/390px 真实浏览器验收与集成回归）
   │
   ▼
L5（统一构建新版离线 ISO，在隔离 N3710 开展物理机与真实宽带验收）

并行独立轨道（D81 / 不阻塞基础系统）：
PRF-04：Omnia 完整业务迁移（订阅/转换/策略组/Profile/规则集/内部 DNS/通知）
```

---

## 二、各阶段具体任务、边界与准出条件

### 1. `UI-ALIGN-02：公共组件及全局交互机制统一实施`
- **准入条件**：用户确认本轮 `UI-ALIGN-01` 产出文档与无异议的默认命名/交互规范。
- **核心任务**：
  1. **全局悬浮消息体系（`C15` / `UI-G09`）**：新建 `web/src/core/notify.ts` + `GlobalToast.vue` 挂载于 `App.vue`（顶部居中悬浮、`z-index: 4000`、窄屏适配、悬停/聚焦暂停计时、同类去重、6 级时长 `4s/5s/10s/15s/持续/任务中`、关闭不取消任务、复杂错误附日志跳转）。
  2. **API 稳定性层（`UI-G12`）**：增强 `web/src/core/api.ts`——统一 `HTTP 401` 会话过期处理、后端错误码中文化翻译表、`AbortController`/序号防乱序覆盖与防重复提交辅助。
  3. **轻量化公共组件与组合式函数**（复用 Vue 3 + Element Plus，避免过度封装）：
     - `web/src/core/units.ts`（统一 `G`/`GB`/`KB/s`/`MB/s`/`Mbps`/`Gbps` 与未知态展示，零伪造 `0`）；
     - `web/src/core/NxIcon.vue`（轻量线性 SVG 图标集）；
     - `web/src/core/confirm.ts`（统一危险操作确认弹窗 `C16`）；
     - `web/src/core/TrialConfirmDialog.vue`（从 `BaseRoutingPanel` 抽离 120s 试生效保护 `C28`）；
     - `web/src/core/tasks.ts`（后台任务中心轻量状态与顶部栏角标 `C26`）；
     - `web/src/core/composables.ts`（`usePagination`、`useFormDirty` 未保存离开拦截、`useObjectOptions` 对象组下拉选项 `C22`、`readTextFile`/`downloadBlob` 文件读写 `C25`）。
  4. **默认组件显示名同步（`D85`）**：将 `internal/components/manager.go` 默认显示名对齐为 `Omnia`、`PaoPaoDNS`、`Sub-Store`、`cloudflared`、`DDNS`、`Docker`（保留自定义显示名持久化与内部 `id` 不变，同步更新单测）。
- **边界**：不改动网络/DNS/分流/隔离架构；本阶段暂不逐页大改所有业务面板（仅在 `App.vue` 与 `OverviewPanel.vue` 验证接入）。
- **准出验收**：Go `-race` 全通过、`npm run typecheck && npm run build` 零报错零 CDN、浏览器实测悬浮消息 6 级行为/悬停暂停/去重与 401 过期处理通过。

### 2. `UI-ALIGN-03：逐模块应用公共规范、补齐原有功能遗漏`
按业务风险与使用频率分 4 批推进，不扩大产品需求：
- **批次 3A — 监控、日志与系统运维规范统一（`MON-*`、`LOG-*`、`DIA-*`、`SYS-*`）**：
  - 清除 `MonitoringPanel`、`SystemCorePanel`、`SystemOpsPanel`、`LogsAlertsPanel` 全部残留「根分区」与 `MiB`/`KiB`/`GiB`，统一 `units.ts`；
  - 全量替换局部 `<el-alert>` 为全局悬浮消息，替换旧 `.nx-badge` 为 `<StatusBadge>`，内部跳转统一 `<JumpLink>`；
  - 补齐终端/租约/邻居/审计/日志默认 `20` 条分页与搜索筛选；异步抓包/测速接入后台任务中心；
  - `SYS-03`/`04`/`05`/`06`、`DNS-02`、`EXT-01..03` 按 `UI-G10`/`UI-G11` 落地三态分离、外链入口与隔离端点分层、软件源/镜像源可编辑与恢复默认。
- **批次 3B — 基础网络与安全交互对齐（`NET-01..08`、`SEC-01..07`、`DNS-01/03..07`）**：
  - 全部高风险网络/安全变更统一复用 `TrialConfirmDialog`；所有删除操作接入 `confirm.ts`；抽屉窄屏 `min(500px, 100vw)` 与未保存退出拦截；
  - ACL/访问限制/端口映射接入 `useObjectOptions` 对象组下拉选择器，并显式保护首条匹配规则优先级不被普通列排序破坏。
- **批次 3C — `OBJ-08` IP 地址库专项补齐与分流策略对齐（`OBJ-01..08`、`POL-01..06`）**：
  - 后端升级 `internal/iplist/`：支持多地址库（国内双栈 + 运营商 IPv4/IPv6 + 自定义库）、每库独立完整 `primary_url` + 有序 `backup_urls`（绝不自动拼接改写 URL）、恢复默认、独立直连/代理出站（默认直连，不依赖 Omnia）、可达性与格式/异常覆盖率测试接口、每周默认可配置远程自动更新、整体更新与单库独立更新、每库独立 3 版原子回滚与单库故障隔离；
  - **实测核验默认候选源**（`gaoyifan/china-operator-ip` `china.txt` / `china6.txt`）的可达性、格式、许可与缓存时效并如实记录结果；
  - 前端 `ObjectsPanel`、`PolicyControlPanel` 补齐 `OBJ-08` 完整源配置/测试/更新/文件上传 UI 与 `POL-*` 对象选择/危险确认。
- **批次 3D — `PRO-*`（Omnia）外部壳层对齐**：
  - 仅统一 `OmniaMount.vue` / `OmniaWorkspace.vue` 的全局消息、`StatusBadge`、`JumpLink` 与默认名 `Omnia`，不触碰原 Omnia 仓库，不提前重写 `PRF-04` 内部详细业务。
- **准出验收**：Go `-race`（含 `OBJ-08` 多库并发/故障注入/单库隔离/URL 原样请求单测）、前端零 CDN 构建、逐模块真实浏览器交互检查通过。

### 3. `UI-ALIGN-04：全量交叉审查、浏览器验收与集成回归`
- 对照 `UI_GLOBAL_STANDARDS.md`、`UI_COMPONENT_MATRIX.md`、`UI_ALIGNMENT_MATRIX.md`、`FEATURE_GAP_MATRIX.md` 开展全量静态与动态复核；
- 在桌面（`1440×900`）与窄屏（`390×844`）真实浏览器逐模块抽检交互、悬浮消息、抽屉/弹窗、分页、未保存确认、401 跳转与零控制台报错，留存截图证据；
- 在隔离 Debian 13 KVM 通过 DEB 升级执行同 SHA 回归（含零网线/WAN 离线启动、FbTerm 中文控制台与 `OBJ-08` 实际 `nftables` 集合生效）。

### 4. `L5：统一构建新版离线 ISO 与 N3710 隔离物理机验收`
- 仅在 `UI-ALIGN-04` 通过并获用户单独授权后，基于洁净 `dev` 统一构建包含 **`UI-D41` + `CON-BOOT-FIX`（FbTerm/中文字体离线闭包）+ `UI-ALIGN-02..04`** 的新版 Debian 13 简体中文离线测试 ISO；
- 在隔离 N3710 物理机逐项完成 `L5` 实体验收（UEFI & Legacy 实体显示器中文渲染、多网口速率与桥接、真实宽带 DHCP/PPPoE/IPv6-PD、DNS、冷启动 `N3710-D06` 最终关闭）；**在实机验收完成前，任何软件/KVM 绿灯均不替代物理机验收结论**。

---

## 三、工程红线与约束
- 不扩大产品需求、不重新选型、不破坏 Debian 自治底座与组件隔离架构；
- 不修改原 `miozen/Omnia` 仓库；
- 未获单独授权不构建正式发布 ISO、不擦除 N3710、不操作 J4125 生产设备。

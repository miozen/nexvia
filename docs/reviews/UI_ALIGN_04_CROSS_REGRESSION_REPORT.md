# UI-ALIGN-04 全量交叉审查、桌面/1280/390px 浏览器验收与集成回归报告

- **任务阶段**：`UI-ALIGN-04：全量交叉审查、桌面/1280/390px 浏览器验收与集成回归`
- **日期**：2026-12-16
- **分支**：`feature/ui-global-alignment`（基于 `dev` `6806e7c`）
- **回归基线提交**：`e3f9967`（含本轮回归发现并闭环复验的 3 项前端缺陷修复）
- **验证环境**：WSL2 (`W`) + `golang:1.26-bookworm` 容器（Go 1.26.12，UID/GID `1000:1000`）+ 本地真实 `nexvia-ctl` / `nexvia-api` / `nexvia-rescue` 进程（`-apply-system=false`）+ 真实无头/可视浏览器引擎三视口实测
- **边界声明（`ENG-D02`）**：本报告证明 **`L3` 软件功能与全站界面规范闭环**；不替代后续 **`L4-Full` 断网 KVM 离线 ISO 验收** 或 **`L5` N3710 物理机实测**；本轮未重建 ISO、未擦除 N3710、未触碰生产设备 J4125、未修改原 `miozen/Omnia` 仓库。

---

## 1. 软件与契约自动化门禁结果

| 门禁项 | 执行命令 / 范围 | 结果 | 备注 |
| --- | --- | --- | --- |
| Go 全量无缓存竞态测试 | `docker run --rm --user 1000:1000 golang:1.26-bookworm go test -race -count=1 ./...` | **PASS（19/19 包）** | 含 `internal/iplist` 多库更新测试与出站隔离测试 |
| OpenAPI 路由契约零差集 | `TestV05OpenAPIRouteZeroDiff` | **PASS（92 路由零差集）** | 覆盖 `UI-ALIGN-02` 新增抓包状态查询与 `UI-ALIGN-03A` OBJ-08 多库 API |
| 前端 TypeScript 类型检查 | `cd web && npm run typecheck` (`vue-tsc --noEmit`) | **PASS（0 错误）** | 修复 3 项回归缺陷后复跑通过 |
| 前端生产构建与零 CDN 检查 | `cd web && npm run build` + `grep` `web/dist/` | **PASS（1672 模块）** | `ZERO_CDN_CONFIRMED`，已内置 `element-plus/es/locale/lang/zh-cn` |
| 静态单位与旧术语扫描 | `grep -rnE "MiB\|GiB\|KiB\|根分区" web/src/core/*.vue web/src/modules/omnia/*.vue` | **PASS（0 处残留）** | `ZERO_LEGACY_UNITS_CONFIRMED` |
| 文档规范与链接一致性 | `python3 scripts/check_docs.py` | **PASS** | 必填文档、历史基线、矩阵编号与站内链接零断链 |

---

## 2. 三视口真实浏览器全模块交叉回归结果

测试目标：`http://127.0.0.1:18082`（由最新 `web/dist` 与同提交编译的静态 `nexvia-api` / `nexvia-ctl` / `nexvia-rescue` 联合提供服务，从全新未初始化状态走完 `InitWizard` 创建真实 `BaseConfig v1`）。

### 2.1 `1440×900` 桌面端全模块核验

| 模块 / 页面 | 核验要点 | 结果 |
| --- | --- | --- |
| `InitWizard` 初始化向导 | 创建 `admin` 账号与默认 LAN `10.10.10.1/24`，持久化 `BaseConfig v1` 并进入主控制台 | **PASS** |
| `OVW` 系统概览 | 容量/流量统一 `G` / `GB` / `KB/s`、零 `MiB/GiB/KiB/根分区`；组件显示 `Omnia`/`PaoPaoDNS`；顶栏「任务」抽屉开合正常；零水平溢出 | **PASS** |
| `MON-01` 线路监控 | 流量统一 `GB`/`KB/s`，零旧单位，零水平溢出 | **PASS** |
| `MON-05` 资源及服务 | 容量统一 `G`，全部 7 项核心服务在非 systemd 环境下统一渲染中文 `<StatusBadge>`「非 systemd 环境」（悬停可看原始诊断信息），零英文 `systemctl` 报错泄露与右缘裁切 | **PASS（修复后复验通过）** |
| `SEC-02` 访问控制 | 首条匹配优先级提示可见；`120 秒试生效` 按钮可见；点击「新增」打开抽屉，C22 对象选择器下拉与草稿写入操作完好 | **PASS** |
| `POL-01` / `POL-06` 分流策略 | `120 秒试生效` 按钮可见；点击「应急直连 30 分钟」弹出高危确认对话框，取消后状态零变更 | **PASS** |
| `NET-08` 路由表 | 中文分页控件（`共 4 条` / `20条/页`）与逐行复制按钮完好 | **PASS（修复后复验通过）** |
| `OBJ-08` IP 地址库 | 5 个内置地址库（`cn_ipv4`/`cn_ipv6`/`ct_ipv4`/`cu_ipv4`/`cmcc_ipv4`）完整 URL 与「直连 WAN」标签准确展示 | **PASS** |
| `LOG-01` / `LOG-04` / `LOG-05` | 零 `MiB/GiB`，`LOG-04` 审计分页全中文化（`共 4 条` / `20条/页`），`LOG-05` 零告警空态正常 | **PASS（修复后复验通过）** |
| `SYS-02`/`03`/`05`/`06`/`08` | 硬盘/空间统一 `G`、`ResourceSourceCard` 下载出站说明可见、`age` 备份加密说明可见、`v1` 恢复点与 120s 保护状态可见 | **PASS** |
| `PRO-01` Omnia 外部壳层 | 页头为 `Omnia · 代理概览`（零 `PRO-01` 内部编号暴露）、`<StatusBadge>` 显示「未安装（可选组件）」、点击 `<JumpLink>`「前往组件管理中心安装」准确跳转至 `SYS-03` | **PASS** |

### 2.2 `1280×720` 中等桌面视口核验

| 页面 | 核验结果 | 实测宽度 |
| --- | --- | --- |
| `OVW` 系统概览 | **PASS**（零水平溢出、布局无裁切） | `htmlBox=1252.8px`, `maxTableRight=1211.8px`, `scrolledHorizontally=false` |
| `SEC-02` 访问控制 | **PASS**（零水平溢出、操作栏与表格无裁切） | `htmlBox=1264.8px`, `maxTableRight=1219.8px`, `scrolledHorizontally=false` |

### 2.3 `390×844` 移动端视口核验

| 场景 / 页面 | 核验结果 | 关键测量证据 |
| --- | --- | --- |
| `OVW` 系统概览 | **PASS**（零页面级水平溢出） | `htmlBox=375.2px`, `maxMainChildRight=363.2px`, `scrolledHorizontally=false` |
| `MON-05` 资源及服务 | **PASS**（修复后零徽章裁切、零页面级溢出） | `badgeRight=283.35px <= tableRight=342.80px` |
| `PRO-01` Omnia 代理概览 | **PASS**（移动端排版清晰无溢出） | `htmlBox=375.2px`, `maxMainChildRight=363.2px` |
| `SEC-02` 新增 ACL 抽屉 | **PASS**（表单字段与底部按钮完全可见） | `drawerBox=390.4×844px`，底部按钮 `y=792px` 无遮挡 |
| 桌面折叠后切换移动端抽屉 | **PASS**（修复后完整展开 230px 中文导航） | 桌面收起至 `64px` 后切 `390×844` 打开抽屉：`width=230px` 全部中文菜单可见 |

---

## 3. 本轮回归发现并闭环修复的 3 项缺陷

1. **`MON-05` 非 systemd 环境服务徽章溢出缺陷**（`web/src/core/MonitoringPanel.vue`）：原 `serviceLabel()` 将未知状态字符串原样透传，导致容器/WSL2 下 `systemctl` 长英文报错直接撑爆 `<StatusBadge>` 并裁切。已改为规范中文状态映射（`运行中` / `已停止` / `启动中` / `停止中` / `重载中` / `运行异常` / `未安装` / `非 systemd 环境` / `检测异常`），原始输出保留于 `title` 悬停提示，并经 `1440×900` 与 `390×844` 实测复验通过。
2. **移动端抽屉继承桌面折叠态缺陷**（`web/src/App.vue`）：桌面端点击折叠侧栏后（`.is-collapsed` `64px` 图标模式），切换至 `<= 900px` 移动端展开抽屉仍停留在 `64px` 隐藏文字状态。已在 `@media (max-width: 900px)` 中显式覆写 `.is-collapsed` 侧栏宽度为 `230px` 并恢复导航文字与分组标签，实测复验通过。
3. **Element Plus 分页控件英文文案**（`web/src/main.ts`）：`NET-08`、`LOG-04`、`LOG-05` 分页显示 `Total N` / `20/page`。已在 `app.use(ElementPlus, { locale: zhCn })` 接入内置中文语言包，全站分页与空态组件统一切换为中文（`共 N 条` / `20条/页`），零新增外部依赖，实测复验通过。

---

## 4. `dev` 合入准入评估与保留边界

- **软件与界面一致性准入结论**：**满足合入 `dev` 的全部软件、契约与三视口浏览器门禁条件**。`UI-ALIGN-01`～`UI-ALIGN-04` 全序列任务已按规范闭环，无未关闭 P0/P1 前端或接口回归缺陷。
- **保留未变更边界**：
  - `PRF-04：Omnia 完整业务迁移`（`O01`–`O04`）仍按独立轨道保留，未提前改动内部业务。
  - `L4-Full` 离线 KVM ISO 重建验证与 `L5` N3710 物理机实测（含中文控制台与启动稳定性验收）待合入 `dev` 并获用户单独授权后执行。

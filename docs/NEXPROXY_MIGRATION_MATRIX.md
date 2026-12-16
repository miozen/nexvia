# NexProxy 全量业务迁移对照矩阵（NP-00 / NP-01）

> **任务归属**：`NP-00：原 Omnia 基线核验` & `NP-01：全量功能迁移对照`（Track B）
> **更新日期**：2026-12-17
> **参考源仓（只读）**：`miozen/Omnia`（本地 `/home/miozen/projects/Omnia`）
> **依据决策**：[DECISIONS.md](DECISIONS.md) `D81`、`D95`、`D98`、`D99`；[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md) `ENG-D02`

---

## 1. NP-00：原 Omnia 基线核验结果

| 核验项 | 实际核验结果 | 结论 |
|---|---|---|
| 远程仓库身份 | `origin = git@github.com:miozen/Omnia.git` | 一致 |
| 本地工作树状态 | 洁净（0 修改、0 未跟踪文件） | 无未提交本地开发 |
| Fetch 前本地 `dev` | `599c2f3`（落后远端 `origin/dev` 3 个提交） | 允许安全快进 |
| Fetch 后 `origin/dev` | **`78ad0860bf6959a59dc4211dd4a5f732a0156388`** | 与历史锁定基线 SHA 完全一致 |
| 快进同步操作 | `git merge --ff-only origin/dev`（无分叉、无重写、未向原仓推送） | 本地参考仓已对齐 `78ad086` |
| `599c2f3..78ad086` 新增特性 | 1. `219ef99`：转换管线可靠性审计修复、协议参数扩展、供应链加固；<br>2. `15f969f`：YouTube 延迟测速目标修正与 `config_apply` 健康语义加固；<br>3. `78ad086`：订阅专用 DNS 支持同时选择“已有 Profile DNS”与“独立机场专用 DNS” | 全部纳入本次 NexProxy 迁移范围 |

> **约束确认**：`miozen/Omnia` 仅作为只读业务迁移参考基准，本轮及后续不修改原 Omnia 业务源码，不向原仓库推送任何迁移代码。

---

## 2. NP-01：原 Omnia 全量功能 vs NexProxy 现有实现逐项对照矩阵

### 2.1 菜单与业务视图总览（`PRO-01`～`PRO-10`）

| 编号 | NexProxy 业务页面 | 原 Omnia 对应视图与代码量 | 原 Omnia 核心功能与默认 Schema | NexProxy 现有实现位置 | 迁移前状态 (`bc6a7a0`) | 处理方式 | 目标成熟度与关闭条件 |
|---|---|---|---|---|---|---|---|
| `PRO-01` | 代理服务概览 | `overview.js` (1987 行)<br>`overview_status.uc` / `runtime.uc` | 运行状态总览、启停/重启/人工暂停、节点/订阅/策略组计数、连通性测速（Google/YouTube/GitHub/Cloudflare）、最近配置应用与回滚、自动任务摘要、独立备份 | `internal/omnia/daemon.go`<br>`web/src/modules/omnia/OmniaWorkspace.vue` | **部分迁移 (L2)**：有基础启停与计数，缺连通性测速、配置生成/应用/回滚快捷入口、自动任务摘要 | 适配增强 | `L3/L4-Stage`：真实运行态探活 + 连通性探针 + 配置应用/回滚闭环 |
| `PRO-02` | 核心、TUN 与控制面板 | `overview.js` + `panel.js` (169 行)<br>`control.uc` / `clash.uc` | `sing-box` 稳定版/测试版生命周期、Plan A 双栈 TUN 交接契约、Clash API 实时模式切换（`rule`/`global`/`direct`）、策略组实时切换与延迟测速 | `internal/omnia/singbox.go`<br>`internal/omnia/supervisor.go` | **部分迁移 (L2)**：有版本选型与 handoff，缺 Clash API 模式/节点实时控制面板 | 适配增强 | `L3/L4-Stage`：真实 `sing-box` 托管 + Clash API 实时控制 |
| `PRO-03` | 订阅管理与转换管线 | `subscriptions.js` (3339 行)<br>`subscriptions.json` / `convert/*` | 多源订阅 CRUD、独立出站（`direct_wan`/`strict_proxy`）、定时刷新策略、地区关键词/国旗自动分组、禁用词过滤、倍率过滤、URLTest 参数、机场专用 DNS / 已有 Profile DNS 选择（`78ad086`）、预检与预览、手动导入（URI/Base64/Clash/sing-box） | `internal/omnia/convert/*`<br>`internal/omnia/daemon.go` | **部分迁移 (L2)**：有 Go 转换引擎与基础列表，缺过滤/改名/去重/排序策略持久化、专用 DNS 绑定、删除/编辑/预览 | 完整补齐 | `L3`：完整 `subscriptions.json` 策略读写 + 真实转换/过滤/排序/预览 |
| `PRO-04` | 节点管理 | `subscriptions.js` 本地节点与快照 (`node-snapshot.json`) | 持久化节点快照展示、按来源/协议/地区筛选、手动新增/编辑/删除节点、单节点延迟测速、节点去重与重命名 | `internal/omnia/store.go`<br>`OmniaWorkspace.vue` | **部分迁移 (L2)**：仅只读表格，缺搜索筛选、手工节点 CRUD、删除与单节点延迟探针 | 完整补齐 | `L3`：完整节点检索 + 手工节点 CRUD + 延迟探针 |
| `PRO-05` | 策略组与动态选择器 | `selectors.js` (688 行)<br>`profile_selectors.uc` / `generator_selectors.uc` | `selector`/`urltest`/`direct`/`block` 策略组管理、用户可选主节点池（Main Pool）、自定义地区分组动态分配、运行态组内节点切换与组测速 | `internal/omnia/daemon.go`<br>`OmniaWorkspace.vue` | **部分迁移 (L2)**：有基础策略组 CRUD，缺 Main Pool、自定义地区分组与运行态切换 | 完整补齐 | `L3`：策略组 + Main Pool + 自定义地区分组 + 配置生成联动 |
| `PRO-06` | Profile 与配置生成 | `profile.js` (814 行)<br>`profile-source.json` / `main-profile.json` / `generator*.uc` | 远程 Profile 源同步、本地 JSON 编辑器（严格保留 `x_rule` 扩展字段）、`sing-box check` 预检、候选配置生成（整合节点/策略组/规则集/DNS/TUN）、原子应用、健康校验与一键回滚、恢复默认 | `internal/omnia/runtime/profile.go` | **部分迁移 (L2)**：有保存与基础激活，缺完整候选生成、远程源配置、一键回滚与恢复默认 | 完整补齐 | `L3/L4-Stage`：完整 Profile 生成→`sing-box check`→原子应用→回滚闭环 |
| `PRO-07` | 规则集管理 | `rulesets.js` (1033 行)<br>`ruleset-policy.json` / `ruleset*.uc` | 规则集策略（模式/拉取出站/自动更新/更新后自动应用/更新时间）、从激活 Profile 解析必需规则集清单、批量/单个远程同步、手动导入（source JSON / binary `.srs`）、产物状态检查 | `internal/omnia/runtime/ruleset.go` | **部分迁移 (L2)**：有手动同步，缺策略配置、远程 URL 拉取（严格出站）、必需清单解析与删除 | 完整补齐 | `L3`：规则集策略 + 远程/手动双路径同步 + 必需清单状态 |
| `PRO-08` | 代理内部 DNS | `generator_dns.uc` + `subscriptions.js` (`dns_urltest`, dedicated DNS) | 国内 DNS、代理上游 DNS、`default_domain_resolver`、FakeIP、Sniff、机场专用 DNS 或引用既有 Profile DNS（`78ad086`） | `internal/omnia/store.go`<br>`OmniaWorkspace.vue` | **部分迁移 (L2)**：有基础 5 字段，缺专用 DNS 列表、已有 Profile DNS 选择与 `generator` 联动 | 适配增强 | `L3`：完整 DNS 策略持久化并与 `config_generate` 联动 |
| `PRO-09` | 网络诊断、连接与日志 | `diagnostics.js` (595 行)<br>`diagnostics.uc` / `connections.uc` / `connectivity.uc` | 实时故障分类（`HEALTHY`/进程/TUN/ClashAPI）、基础网络零影响校验、多目标连通性探针、活跃连接列表、运行日志查看、最近错误、任务锁状态与解锁恢复、运行中配置只读查看 | `internal/omnia/runtime/diagnostics.go` | **部分迁移 (L2)**：有故障分类，缺连通性探针、活跃连接、日志查看、任务锁恢复与运行配置查看 | 完整补齐 | `L3/L4-Stage`：完整诊断、连接、日志与配置查看闭环 |
| `PRO-10` | 通知、面板设置与计划任务 | `notify.js` (214 行) + `panel_settings.js` (378 行)<br>`notify.json` / `dashboard.json` / `scheduler.uc` | Telegram Bot Token/Chat ID/事件开关/真实测试发送、独立出站（`direct_wan`/`strict_proxy`）、Clash API 面板监听/端口/密钥/CORS 设置、订阅与规则集自动更新调度状态与手动触发 | `internal/omnia/daemon.go`<br>`OmniaWorkspace.vue` | **部分迁移 (L2)**：缺 Telegram Token/ChatID 敏感字段掩码保存与测试、面板设置（`dashboard.json`）及调度状态 | 完整补齐 | `L3`：完整通知 + 面板设置 + 调度状态与手动触发闭环 |

### 2.2 底层 OpenWrt 专属组件淘汰对照

| 原 Omnia OpenWrt 专属实现 | 迁移处理方式 | NexVia Debian 13 替代方案 |
|---|---|---|
| `root/etc/init.d/omnia` (`procd`) | **淘汰** | `systemd` 服务 `nexproxy.service`（独立进程与健康探活） |
| `root/etc/uci-defaults/90-omnia` / UCI 配置 | **淘汰** | `/etc/nexvia/apps/nexproxy/` 与 `/var/lib/nexvia/apps/nexproxy/` 原子 JSON 状态库 |
| `root/usr/share/rpcd/ucode/omnia.uc` (ubus/rpcd) | **淘汰** | Go 原生 UDS IPC (`/run/nexvia/nexproxy.sock`) + 受控独立 Web 网关 |
| `luci-app-omnia` LuCI JS 视图 | **重写** | 独立交付的 Vue 3 + TypeScript 前端产物（`/usr/share/nexvia/apps/nexproxy/web/`），遵循 NexVia 统一视觉与交互规范 |
| `Makefile` (`.ipk` 打包) | **重写** | 独立 Debian `.deb` 打包（`nexproxy_<ver>_amd64.deb`）与 GitHub Actions 独立发布流 |

---

## 3. O01～O04 整改关闭标准

| 缺陷编号 | 对应范围 | 关闭条件（须全部实测） |
|---|---|---|
| `O01` | 订阅/节点/策略组/规则集/Profile/DNS 业务闭环 | 全量策略持久化、远程/本地转换、过滤/改名/去重/排序、Profile 候选生成与 `sing-box check` 预检、回滚均通过 Go `-race` 集成测试 |
| `O02` | `sing-box` 进程托管与 Plan A 双栈转发 | `debian:trixie` 实测 `sing-box` 启动/人工暂停/恢复/崩溃守护、TUN 双栈交接、防回环与严格代理故障零降级 |
| `O03` | `PRO-01`～`PRO-10` 完整业务界面与独立前端交付 | 全部 10 个业务视图真实前后端读写、独立构建产物随 `nexproxy.deb` 交付，浏览器实测 1440/390px 零报错 |
| `O04` | 独立 DEB、旧 `nexvia-omnia` 迁移、独立升级与回退 | 独立构建至少 2 个真实版本（如 `1.0.0-1` → `1.1.0-1`），通过 NexVia 软件中心完成在线/离线安装、新版检测、升级、数据保留、新前端即时生效、回退与旧包迁移，且**零 NexVia 核心代码修改、零核心重编、零 ISO 重制** |

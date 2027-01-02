# NexVia — HANDOFF

2027-01-02 [原生 DEB 依赖及运行状态复验](reviews/ANTIGRAVITY_NATIVE_DEB_DEPENDENCY_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-05：Debian 软件源及更新。AG-P1-06 真实 signed APT 依赖出站、失败新装清理及升级失败服务恢复子项通过，BASE-D08 门禁保留，整体 WIP。下一项 AG-P1-07 Cloudflared 配置与实际运行；AG-P1-08 DDNS 参数实效及其他交付待审查。

2027-01-02 [通用 Compose 初装及重新部署复验](reviews/ANTIGRAVITY_COMPOSE_INITIAL_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P1-05 剩余镜像清单确认、严格代理、双服务初装及真实失败补偿、离线归档子场景完成独立 Debian KVM 复验，整体 WIP；下一项 AG-P1-06 通用原生 DEB 依赖出站及实际状态。

2027-01-02 [Compose 生命周期解析与资源归属检查点](reviews/ANTIGRAVITY_COMPOSE_LIFECYCLE_PARSER_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P0-04 解析隔离延伸、AG-P0-05 新发现的顶层外部资源归属及 AG-P1-05 通用初装字段子项真实 Debian KVM 复验 PASS，真实双服务更新和事务回退复验通过。AG-P1-05 初装镜像信任、严格出站、失败补偿和 Web 联动仍 WIP。

2027-01-02 [组件配置事务及失败回退复验](reviews/ANTIGRAVITY_CONFIG_TRANSACTION_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P1-04 通用配置真实 Debian KVM Compose 启动失败、实际 systemd 重启失败、只读文件系统故障及持久日志恢复子场景 PASS，整体 WIP；下一项 AG-P1-05 通用 Compose 初装及 AG-P1-06～08 等。

2027-01-02 [Compose 校验隔离复验](reviews/ANTIGRAVITY_COMPOSE_VALIDATION_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P0-04 原始 YAML dry-run 独立 Debian KVM 真实 UDS / Compose 校验正负场景通过，文件越界读取和远程 include 拒绝。整体 WIP，保留超级管理员门禁，后续 AG-P1-04 配置事务及 AG-P1-05 通用 Compose 初装。


2027-01-02 [扩展服务权限与诊断安全检查点](reviews/ANTIGRAVITY_EXTENSION_SECURITY_RETEST_2027_01_02.md)：SYS-03：组件管理中心、DNS-02：自建 DNS（PaoPaoDNS）、EXT-01：Sub-Store、EXT-02：Cloudflared 隧道、EXT-03：DDNS 动态域名。AG-P0-02 凭据投影及 AG-P0-03 诊断归属/探测和特权文件边界定向复验通过；实际独立 Debian KVM 受管 HTTP 服务成功、非受管端点拒绝、运行态日志秘密脱敏 PASS。整体 WIP，下一项 AG-P0-04 Compose 原始 YAML 特权解析隔离，后续配置事务及各组件实效审查。

2027-01-02 [组件 APT 安全升级与失败恢复检查点](reviews/ANTIGRAVITY_APT_UPGRADE_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-05：Debian 软件源及更新，AG-P1-02 独立 Debian KVM 真实签名 APT、断代理/坏签名拒绝、升级 v1→v2、v3 启动失败补偿、手动回退 v1 通过，16 次严格代理请求、direct 0；整体验收仍 WIP。继续优先复查新增 AG-P0-02 扩展服务凭据投影，再 AG-P1-04 配置事务、AG-P1-05 通用 Compose 初装及 AG-P1-06～08。

2027-01-02 [组件 Compose 多镜像升级与回退检查点](reviews/ANTIGRAVITY_COMPOSE_UPGRADE_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理，AG-P1-01 真实独立 Debian KVM 双服务旧到新及实际启动失败补偿 PASS，真实 Docker image ID 回读，最终 Go race 34/34、Go build、两前端构建和类型检查均通过。整体 WIP；继续 AG-P1-02 APT 出站/状态/恢复及新增 AG-P1-04 配置事务、AG-P1-05 通用 Compose 初装。

## 2027-01-02 固定 test9 双轨验收状态更新

2027-01-02 用户确认固定 test9 的 **BASE-09：基础系统集成、安装制品及隔离长稳 72h PASS**，**BASE-10：N3710 实机测试及长稳 168h 仍运行**。只读核对本机终态 summary 与 exit=0，固定源码 e051e8feeb8c92e90f9d926c617e32daba94b80d、ISO SHA256 dbe28e2a477eb5e31584bf82446fd05cb42b0da2aa81cfa8828bd201851e5c0b、连续 guest uptime 259212.43 秒、wall 259211.13 秒、4391 样本、14 次 DHCP 租约更新、3/3 计划故障、0 错误。北京时间 2026-12-30 00:10:50.987 至 2027-01-02 00:11:01.374，Boot ID 连续 89f9fbea-e29f-4951-9ae6-5db69bb359f6，最大采样间隔 154.04 秒。原样归档 [终态 summary](reviews/BASE09_TEST9_LONGSTABLE_SUMMARY_2027_01_02.json)，SHA256 53a0eed1e4a00e554c59c9da1dce7e88651f093782010c88d6a7208f187c8f4b。固定候选证据独立有效；当前 NexProxy/Antigravity 整改分支仍 WIP，物理机和集成验收未收口，不合入 dev。未操作任何长稳容器及物理机。

## 2027-01-01 NexVia 独立交叉审查专项整改接力（WIP）

用户确认由 Codex 执行已归档的 [专项整改实施清单](reviews/NEXPROXY_ANTIGRAVITY_REMEDIATION_PLAN_2027_01_01.md)，先处理六项 P0，再完成 P1/P2 及 Antigravity 两次基础系统/扩展服务交付全面审查。策略组由模板独占，ZA 固定 v3.22.0。审查基线 93a088c，第一批 P0 六项代码整改及离线/独立 Debian DEB 子项验证通过，见 [第一批检查点](reviews/NEXPROXY_P0_RETEST_2027_01_01.md)。整体仍 WIP，真实高风险运行态和剩余 P1/P2 待验证。下一步第二批 P1。固定双轨继续独立运行，BASE-D08 保留，不操作物理机、不制作正式 ISO、不合入 dev。


第二批 P1 代码检查点及离线复验见 [P1 检查点](reviews/NEXPROXY_P1_RETEST_2027_01_01.md)。全仓 race 34/34 通过，原版脚本兼容、真实核心、通知网关与系统调度场景保留 WIP；下一步第三批 P2 及 Antigravity 全量交付审查，已定位组件更新信任及多镜像升级问题。

第三批 P2 优化代码及离线证据见 [P2 检查点](reviews/NEXPROXY_P2_RETEST_2027_01_01.md)，主界面及 NexProxy 最大 JS chunk 均小于 500 kB，构建无警告，OpenAPI 实际 226/226 零差集。浏览器与 Debian 统一实效验证保留，进入 Antigravity 全量交付审查及整改。

Antigravity 组件管理安全整改阶段接力点见 [组件安全检查点](reviews/ANTIGRAVITY_COMPONENT_SECURITY_2027_01_01.md)，DEB 精确摘要确认与实际隔离 Debian 安装→升级→回退→卸载子项通过，来源持久化及 APT 包身份已加固。AG-P1-01 多服务镜像及 AG-P1-02 出站/状态等剩余先行，全面审查与 P1/P2 真实运行态未关闭。额度中断后从当前任务分支和本清单继续。
## 2027-01-01 `SYS-10：计划任务` 完整后端调度引擎与爱快风格可视化三页签实现检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - **独立领域包 `internal/syssched/`**（`scheduler.go` / `scheduler_test.go`）：实现爱快风格可视化周期（`单次 / 每天 / 每周 / 每月` + `HH:MM`）、按设备时区计算下次执行时间与分钟级防重入槽位去重、安全动作白名单（系统配置自动备份 / IP 地址库更新 / 指定 WAN 口重拨 / 基础服务重启 / 整机重启 / 整机关机）、中断性任务强制禁止断电补跑、120s 试生效冲突预检与最近 100 条运行记录持久化。
  - **控制面与接口**（`cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：随 `nexvia-ctl` 启动后台调度协程，接入 `/api/v1/system/schedules{,/delete,/run}`（OpenAPI **227/227** 零差集），并与统一通知中心（NexBot）联动失败及中断性执行事件。
  - **前端三页签界面**（`web/src/core/SysSchedulesPanel.vue`、`SystemOpsPanel.vue`）：`系统任务`（含抽屉式可视化周期配置与立即执行）、`组件任务`（NexProxy 订阅/规则集自动调度只读总览）、`运行记录`。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。

## 2027-01-01 阶段 A～C 全链路收口检查点（基础系统告警源 + 扩展服务执行器核验 + 隔离 Debian `nexproxy.deb` L4 端到端实装 PASS，WIP 独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付（阶段 A → B → C）**：
  - **阶段 A（NexVia 基础系统真实告警源接入统一通知中心）**：新增 `internal/notify/wan_tracker.go`（`WANStateTracker` 检测真实 `UP↔DOWN` 状态切换、自动计算中断时长并通过 `upsert` + `nexvia:link:<wan>:v<4|6>` 原地更新），在 `cmd/nexvia-ctl/main.go` 接通 WAN 健康监测、启动未确认试生效回退、试生效失败自动回退、手动回退及应急模式切换 4 类真实事件至站内告警 + 统一通知中心（NexBot / Telegram 直连 / Webhook）。
  - **阶段 B（扩展服务后端执行器核验）**：实证 `internal/appplatform/`（PaoPaoDNS / Sub-Store / Cloudflared / DDNS-Go）已全量接入 `HostDriver`（真实 `docker compose` / `systemctl` / `dpkg` / `UpgradeFromSource`），零桩代码、零 TODO，全套 `-race` 测试（44.5s）PASS。
  - **阶段 C（隔离 Debian `nexproxy.deb` 打包与 5 链路 L4 端到端实装验证）**：修复 `packaging/deb/build_nexproxy_deb.sh` 中 `DEBIAN` 目录权限（`chmod 0755`）；构建 `nexproxy_1.0.0-1_amd64.deb`（14 MB，内置固定 `Zashboard v3.22.0` 138 项静态资源）；在无网络隔离 Debian 容器中真实执行 `dpkg -i` 并完成 5 项端到端校验（登录鉴权、`/usr/share/nexproxy/zashboard` 开箱托管、`/api/v1/nexproxy/clash-api/` 同源鉴权反代自动注密钥、模板编译与无 `x_rule` 地区组注入、NexBot `/api/gw/v1/messages/dispatch` 真实协议投递）全部 PASS；临时产物与测试容器已清理。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime`（Up 2 days）与 `nexvia-base09-test8-uefi-runtime`（Up 6 days）零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。

## 2027-01-01 NexVia + NexProxy 统一通知中心（NexBot 网关为主 + Telegram 直连 / Webhook）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - **独立统一通知领域包 `internal/notify/`**（`config.go` / `format.go` / `dispatcher.go` / `notify_test.go`）：对接 NexBot 网关 `POST /api/gw/v1/messages/dispatch`（`Authorization: Bearer`、`X-NexBot-Service`、`Idempotency-Key`、`create`/`upsert` 原地更新、401/403/409/422/503 中文错误翻译与令牌脱敏），保留 Telegram 直连与通用 Webhook 备用；采用用户确认的参考通知版式（`[设备名] 任务标题` + 状态行 + 分隔线 + `📝 更新清单` + `♻️ 自动应用` / `📍 执行阶段` / `🧾 详情` / `🛡️ 运行验证` / `🕒 时间`）。
  - **统一入口与跨进程事件转发**：`nexvia-ctl` 新增 `ops_notify_dispatch` 并升级 `ops_notify_save`/`ops_notify_test`/`ops_state_get`（掩码脱敏）；`nexproxy` 通过 `-ctl-socket` 将订阅刷新、规则集同步与 `sing-box` 内核更新/回滚事件转发至统一通知中心，零重复凭据；前端合并至「日志与告警 → 通知设置（`LOG-06`）」，并从 NexProxy「系统维护」移除重复通知页签（仅保留 `运行日志` + `内核更新`）。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。

## 2027-01-01 NexProxy ZA 面板 v3.22.0 开箱内置与 1:1 领域架构审计修复检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - **ZA 面板固定 `v3.22.0` 开箱内置**：将官方 `dist-sarasa-only.zip`（SHA256 `aed92f2a184cbc42194f6e9911c82973dc4b48c1bc2ac9ff8f627157ab21476a`）固定归档于 `packaging/nexproxy/`，并在 `packaging/deb/build_nexproxy_deb.sh` 构建 `nexproxy.deb` 时校验哈希并自动解压内置至 `/usr/share/nexproxy/zashboard/`，开箱即用无需联网下载。
  - **逐领域 1:1 功能核对与架构解耦审查**：确认 `internal/nexproxy/` 下 12 个领域包为单向无环 DAG、零反向耦合 `internal/omnia`、零 `Omnia` 残留；并修复 3 项实质逻辑缺陷：① `cmd/nexproxy` 启动 `Daemon.StartScheduler(ctx)` 后台定时调度协程及 `ExecuteScheduledTask` 补齐 `restartRuntimeHook` 与通知投递；② `generator/compiler.go` 拆分无 `x_rule` 空选择器（如 `Netflix`/`Hamivideo`）与 `x_rule: keep`，对齐原版全地区分组注入；③ `handleNPDiagOverview` 健康检查同时兼容 `sing-box API` 与 `Clash API`。
- **验证**：Go `-race` 16/16 包 PASS（OpenAPI 225/225 零差集）、Web `typecheck`/`vite build`（1736 modules）PASS，内置浏览器实测 `ZA 面板 v3.22.0` 开箱渲染成功。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。

## 2027-01-01 NexProxy ZA 面板同源内嵌反代、窄屏收口与全模块中文化检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - **ZA 面板（Zashboard `v3.22.0`）同源托管与鉴权反代**（`internal/nexproxy/coremgr/zashboard.go` + `cmd/nexvia-api/zashboard_proxy.go` + `ProxyPanelView.vue`）：保持侧栏 4 入口对称，在「代理面板」内提供 `原生面板` / `ZA 面板` 双页签；支持 `/api/v1/nexproxy/zashboard/` 静态托管（优先数据目录、回退 `/usr/share/nexproxy/zashboard` 随包内置目录）、`/api/v1/nexproxy/zashboard/install` 在线/离线 ZIP 解压安装，以及 `/api/v1/nexproxy/clash-api/` 同源鉴权 HTTP + WebSocket 反向代理（自动附带密钥、校验同源写入，内网与 Cloudflared 穿透免填密钥直接使用）；OpenAPI **225/225** 零差集。
  - **订阅管理窄屏与标签收口**（`SubscriptionsView.vue`）：列表名称下不再平铺长 URL、压缩列宽适配窄屏、保留「手动选择组（🍭 手动选择）」、英文配置项统一为「中文名称（英文）」并中文化节点处理规则。
  - **系统维护去重与全模块中文化**（`NotifyScheduleView.vue`、`LogsMaintenanceView.vue`、`TemplateView.vue`、`diagnostics/diag.go`、`subscription/manager.go`、`ruleset/manager.go`、`daemon.go`）：移除系统维护中重复的「资源定时调度」卡片，改为纯通知设置与独立清除令牌交互，统一前后端中文提示与零 `Omnia` 残留。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。

## 2026-12-31 NexProxy 逐页源码核对与前后端业务能力全量对齐检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付（逐页 100% 核对原版前后端业务逻辑并统一 NexVia UI 与产品化术语）**：
  - `PRO-01 运行概览`（`ProxyOverviewView.vue`）：已获用户确认。
  - `PRO-02 代理面板`（`ProxyPanelView.vue` + `internal/nexproxy/controlplane/singbox_api.go`）：已获用户确认，默认使用 `sing-box` 官方 gRPC-Web API 并支持与 Clash API 切换，已增加「打开 Zashboard」跳转按钮。
  - `PRO-03 配置管理 → 订阅管理`（`internal/nexproxy/generator/compiler.go` + `SubscriptionsView.vue`）：完整迁移上游三阶段节点过滤（停用源 / 禁用词 / 8 项倍率过滤 `drop` 与 `raw`）、ASCII 词边界区域匹配、按订阅源×允许地区动态生成 `urltest` 组、`📡 dns-out` 自动接管 `dns.servers[*].detour` 并兜底主选择器、`🍭 手动选择`、每订阅源独立自建 DNS 注入（含表单 ↔ 高级 JSON 切换与 4 套预设）、有序操作符（卡片 ↔ 高级 JSON 切换）、统一抽屉录入远程/本地订阅，以及 `全局策略`（每区域关键词矩阵）、`自动刷新`、`节点快照与摘要`（含表格/JSON 预览）。
  - `PRO-03 配置管理 → 配置模板`（`TemplateView.vue`）：编辑器默认隐藏 `$schema`（保存与校验自动透明保留）、移除冗余顶部提示条、统一 `直连 / 代理` 术语、视口自适应高度编辑器（支持 `Tab` 2 空格与 `Ctrl+S` 保存、提供「保存并应用」）。
  - `PRO-03 配置管理 → 规则集`（`RuleSetsView.vue`）：补齐规则集每日定时自动更新与变更自动应用（联动 `/api/v1/nexproxy/schedule`）、搜索过滤、更新时间与统一 `直连 / 代理` 术语。
  - `PRO-03 配置管理 → 面板设置`（`PanelSettingsView.vue`）：`sing-box API` 置为默认首选接口，其次 Clash API 兼容接口与外部控制台（Zashboard）。
  - `PRO-04 系统维护`（`CoreUpdateView.vue` + `internal/nexproxy/coremgr/coremgr.go` + `NotifyScheduleView.vue`）：新增 `POST /api/v1/nexproxy/core/upgrade-online`（OpenAPI **221/221** 零差集），实现「检查更新」与「在线更新内核」（严格出站隔离下载 `.tar.gz`、解压校验、`version`/`check` 失败自动回滚）；离线上传改为统一 Element Plus 拖拽上传组件；统一全页 `代理 / 直连` 术语；全模块零 `Omnia` 残留。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。

## 2026-12-31 NexProxy R1～R4 模板驱动架构全量重构与预览复验检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付（R4 收口）**：完成「系统维护」3 页签（`LogsMaintenanceView.vue` 双路脱敏日志 + 生效配置弹窗、`CoreUpdateView.vue` 内核升级与自动/手动回滚、`NotifyScheduleView.vue`），彻底清除 5 个废弃过渡视图；前后端 `nexproxy` 模块零 `Omnia` 命名残留。
- **验证**：Go `-race`（16/16 包 PASS，OpenAPI 212/212）、Web `typecheck`/`vite build`（1739 modules）PASS，内置浏览器实测 `http://127.0.0.1:18080/` 全部 4 入口（26/26 API 请求零报错，「一键生成并应用」实测生效）。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是。当前临时预览容器 `nexvia-nexproxy-preview` 仍在 `127.0.0.1:18080` 运行供用户交互体验，确认后可清理预览容器并视授权决定是否进入隔离 Debian 13 `nexproxy.deb` + 真实 `sing-box` 实测（L4）。

## 2026-12-31 NexProxy R3（配置管理 4 页签重构）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`）。
- **本轮交付**：完成 `ConfigCenterView.vue` 下 4 个模板驱动页签：`TemplateView.vue`（配置模板）、`SubscriptionsView.vue` + `MatrixAndSnapshotPanel.vue`（订阅与区域/倍率/节点快照）、`RuleSetsView.vue`（模板规则集清单与一键补齐）、`PanelSettingsView.vue`（面板接口设置）。
- **验证**：Web `npm run typecheck && npm run build`（1739 modules）PASS。
- **跨电脑接力就绪**：是。下一步推进 **R4（`系统维护与全量预览复验`）**。

## 2026-12-31 NexProxy R2（四入口菜单收敛、运行概览与代理面板重构）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：同步用户指定的 `main-profile.json` 默认权威模板及数组 `rule_set` 本地化；菜单收敛为四字对称 4 入口（`运行概览` / `代理面板` / `配置管理` / `系统维护`）；完成重构 `ProxyOverviewView.vue`（含原版 6 键单步工具 + 一键生成并应用、连接聚合与延迟测试）与 `ProxyPanelView.vue`（双列卡片切节点与测速）。
- **验证**：Go `-race`（`profile`、`generator`、`omnia`、`cmd/nexvia-api`）PASS；Web `typecheck`/`vite build`（1733 modules）PASS。
- **跨电脑接力就绪**：是。下一步推进 **R3（`配置管理 4 页签重构`）**。

## 2026-12-31 NexProxy R1（模板驱动后端引擎重构）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `internal/nexproxy/profile/`（`main-profile.json` 权威模板、远程同步、备份回滚与规则集提取）、`internal/nexproxy/generator/`（模板驱动 `x_rule` 注入、倍率/禁用词过滤、规则集本地化、四阶段运行控制与自动回滚）、`internal/nexproxy/coremgr/`（去除 TUN 表单，落地 `sing-box` 二进制升级校验失败自动回滚与手动回滚）、`internal/nexproxy/ruleset/`（模板所需规则集清单与一键补齐）、`internal/nexproxy/diagnostics/`（`sing-box` 内核日志 / `NexProxy` 服务日志双路脱敏）及 19 条新路由（OpenAPI **212/212** 零差集）。
- **验证**：5 个 Go 二进制编译通过，16/16 Go 测试包 `-race` 回归 PASS。
- **跨电脑接力就绪**：是。下一步按用户确认进入 **R2（`运行概览与代理面板重构`）**。

## 2026-12-31 NexProxy F1～F10 全功能模块化迁移软件闭环检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，独立迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 彻底隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付（F10 收口）**：补齐 `/api/v1/nexproxy/core/control`（OpenAPI **193/193** 零差集），实证 `internal/nexproxy/`（11 个解耦子包）与 `web/src/modules/nexproxy/`（9 个独立业务视图）零 `Omnia` 命名残留；全仓 5 个 Go 二进制编译通过、**31/31** Go 测试包 `-race` 回归 PASS、Web `typecheck`/`build`（1703 modules）PASS。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（经 `git ls-remote` 核实远端 HEAD 一致）。下一步待用户确认是否启动隔离 Debian 13 环境下 `nexproxy.deb` 实装与真实 `sing-box` TUN / `D56` 故障注入实测，或先用内置浏览器预览 NexProxy 全套界面。

## 2026-12-31 NexProxy F9（PRO-10：通知与定时调度）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `internal/nexproxy/scheduler/`（按小时调度、单任务锁防重入、变更自动生效、Telegram/Webhook 严格出站投递与凭据掩码脱敏）、`/api/v1/nexproxy/{schedule,schedule/run,notify,notify/test}`（OpenAPI 192/192 零差集）、`web/src/modules/nexproxy/views/NotifyScheduleView.vue` 及移除 `NexProxyShell.vue` 旧壳回退。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（15/15 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **跨电脑接力就绪**：是。下一步进入 **F10（`独立 DEB 交付与隔离 Debian 实测收口`）**。

## 2026-12-31 NexProxy F8（PRO-09：面板、实时连接与诊断）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `internal/nexproxy/diagnostics/`（TUN 就绪与 D56 分层定位、多目标严格出站连通性探测、ANSI 剥离与凭据脱敏日志）、`/api/v1/nexproxy/diagnostics/{overview,connections,connections/close,probe,logs}`（OpenAPI 188/188 零差集）及 `web/src/modules/nexproxy/views/DiagnosticsView.vue`。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（14/14 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **跨电脑接力就绪**：是。下一步按 F9 推进 `PRO-10：通知与定时调度`。

## 2026-12-31 NexProxy F7（代理内部 DNS 并入 PRO-06 原生 sing-box 配置）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：按用户确认（方案 B，对齐原版）移除冗余独立 `PRO-08` 侧栏与表单页，在 `ProfilesView.vue`（`PRO-06`）与 `generator.Compile()` 中支持原生 `sing-box` `dns` JSON 配置段直接覆盖（含 `PaoPaoDNS` 原生写法与语法校验）。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（13/13 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **跨电脑接力就绪**：是。下一步按 F8 推进 `PRO-09：面板、实时连接与诊断`。

## 2026-12-31 NexProxy F6（PRO-07：规则集管理与同步）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `internal/nexproxy/ruleset/`（可编辑 `.srs` 规则集、镜像前缀、严格出站同步与失败保旧缓存、`CompileRefs()` 联动 F5 编译器）、`/api/v1/nexproxy/rulesets{,/delete,/sync}`（OpenAPI 182/182 零差集）及 `web/src/modules/nexproxy/views/RuleSetsView.vue`。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（13/13 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **跨电脑接力就绪**：是。下一步按 F7 推进 `PRO-08：代理内部 DNS`。

## 2026-12-31 NexProxy F5（PRO-06：Profile 与 sing-box 配置生成器）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `internal/nexproxy/generator/`（纯函数 `sing-box` JSON 编译器、`sing-box check` 校验、`active.json`/`last_good.json` 原子生效与回退）、`/api/v1/nexproxy/profile/{status,compile,apply,rollback}`（OpenAPI 179/179 零差集）及 `web/src/modules/nexproxy/views/ProfilesView.vue`。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（12/12 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **跨电脑接力就绪**：是。下一步按 F6 推进 `PRO-07：规则集管理与同步`。

## 2026-12-31 NexProxy F4（PRO-05：策略组与动态选择器）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `internal/nexproxy/selector/`（自动地区 `urltest` 分组、动态正则/手工策略组、`selectors.json` 独立存储）、`/api/v1/nexproxy/selectors{,/delete,/switch}`（OpenAPI 175/175 零差集，支持 Clash API 无重启切节点）及 `web/src/modules/nexproxy/views/SelectorsView.vue`。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（11/11 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **跨电脑接力就绪**：是。下一步按 F5 推进 `PRO-06：Profile 与 sing-box 配置生成器`。

## 2026-12-31 NexProxy F3（PRO-04：节点管理与真实测速）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `internal/nexproxy/controlplane/`（Clash API 控制面客户端与 TCP 探测）、`internal/nexproxy/subscription/nodes.go`（`manual_nodes.json` 隔离存储、手工 CRUD 与 URI 快捷导入）、`/api/v1/nexproxy/nodes*`（OpenAPI 172/172 零差集）及独立前端视图 `web/src/modules/nexproxy/views/NodesView.vue`。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（10/10 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。下一步按 F4 推进 `PRO-05：策略组与动态选择器`。

## 2026-12-31 NexProxy F2（PRO-03：原生订阅转换引擎与订阅管理）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成纯 Go 零外部依赖的 `internal/nexproxy/convert/`（多格式嗅探、7 协议解析、7 算子流水线、`Subscription-Userinfo` 解析、`sing-box` 出站编译）、`internal/nexproxy/subscription/`（严格出站隔离、失败保旧快照）、`/api/v1/nexproxy/subscriptions{,/delete,/fetch,/preview}`（OpenAPI 167/167 零差集）及独立视图 `web/src/modules/nexproxy/views/SubscriptionsView.vue`。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（9/9 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。下一步按 F3 推进 `PRO-04：节点管理与真实测速`。

## 2026-12-31 NexProxy 模块化架构与 F1（PRO-01/02）检查点（WIP，独立分支）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，当前迁移分支 `feature/omnia-nexproxy-migration`（已推送至 `origin/feature/omnia-nexproxy-migration`，与 `feature/base-09-system-integration` 及 `dev` 隔离；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - 核对只读基准 `/home/miozen/projects/Omnia` 与远端 `origin/dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）一致，固化 [NexProxy 架构与迁移方案](NEXPROXY_MIGRATION_ARCHITECTURE.md)；
  - 落地全新解耦后端基础包 `internal/nexproxy/{storage,coremgr,supervisor}` 与 `/api/v1/nexproxy/core/{status,source,settings}`（OpenAPI 163/163 零差集），落地纯 `NexProxy` 模块化前端 `web/src/modules/nexproxy/`（`NexProxyMount.vue`、`standalone_main.ts`、`NexProxyShell.vue`、`ProxyOverviewView.vue`、`CoreTunView.vue`）并切换 `App.vue` 与 `nexproxy.html` 入口。
- **验证**：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（7/7 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime`（Up 45h）与 `nexvia-base09-test8-uefi-runtime`（Up 5d）零干扰持续运行；未操作 N3710/J4125，未构建正式 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。下一步按 F2 推进 `PRO-03：原生订阅转换引擎与订阅管理`。

## 2026-12-31 EXT-03：DDNS 统一切换官方 Docker Compose 检查点（WIP）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，任务分支 `feature/base-09-system-integration`，已同步推送至 `origin/feature/base-09-system-integration`（最新提交以 `git log -1` 为准，**未合入 `dev`**；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：将 `EXT-03：DDNS 动态域名`（`ddns-go`）统一切换为官方 Docker Compose（`jeessy/ddns-go:latest`，仅绑本机与路由器 LAN IP `:9876`，容器隔离模式推荐接口取 IP），纳入 `BuiltinComposeTemplates` 与组件管理中心统一 Compose 部署抽屉（含「立即检查并更新」），`DdnsPanel.vue` 精简为 3 页签（运行管理 / 运行日志 / 服务诊断）。
- **验证**：Go `-race`（`internal/appplatform`、`cmd/nexvia-api`）、Web `typecheck`/`vite build`（1703 modules）与预览环境内置浏览器联动全部 PASS。
- **固定双轨保护**：`BASE-D08` 服务端默认写门禁保持关闭，`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰运行；未操作 N3710/J4125，未构建正式新 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。

## 2026-12-31 `app_upgrade` 真实执行器与隔离 Debian 安装/升级/回退闭环验证检查点（WIP）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，任务分支 `feature/base-09-system-integration`，已同步推送至 `origin/feature/base-09-system-integration`（最新提交以 `git log -1` 为准，**未合入 `dev`**；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - 完整实现 `internal/appplatform/upgrade.go`（`HostDriver.UpgradeFromSource` + `ResolveGitHubReleaseAsset`）并接入 `cmd/nexvia-ctl/main.go` 的 `app_upgrade` 动作，替代原骨架实现；同步允许 `executeComposeInstall` 放行滚动标签（保持 `--pull=never` 运行边界）；
  - `SoftwareCenterPanel.vue` 的「部署配置」抽屉顶部新增「立即检查并更新」按钮，支持改完更新源直接更新。
- **验证**：
  - 在隔离 `--rm` Debian 容器（`NEXVIA_REAL_DEB_TEST=1`）中跑通 `TestRealIsolatedDebianDebInstallUpgradeRollback`（真实 `dpkg-deb` / `dpkg -i` v1.0.0 → 经外置 `app_sources.json` + 本地 Release API 升级 v2.0.0 → `RollbackApp` 回退 v1.0.0 → `UninstallApp` 彻底卸载），以及 `strict_proxy` 断连零泄漏与失败注入单测、`internal/appplatform` 与 `cmd/nexvia-api` 全量 `-race` PASS；
  - Web `typecheck` / `vite build`（1703 modules）PASS。
- **固定双轨保护**：`BASE-D08` 服务端默认写门禁保持关闭，`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰运行；未操作 N3710/J4125，未构建正式新 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。

## 2026-12-31 组件管理中心与扩展服务职责边界收口检查点（WIP）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，任务分支 `feature/base-09-system-integration`，已同步推送至 `origin/feature/base-09-system-integration`（最新提交以 `git log -1` 为准，**未合入 `dev`**；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - 彻底明确两处边界（菜单保持「组件管理中心」不变）：`SYS-03：组件管理中心` 统一承接安装、部署配置抽屉（运行/更新出站、Compose YAML 安全检查、非硬编码更新源、DDNS 端口参数）、更新、回退、加密备份恢复与卸载；「应用服务 → 扩展服务」统一采用 4 格实时运行指标卡（新增 `internal/appplatform/metrics.go`）+ 启停重启 + 开机自启 + 纯日常使用页签（运行管理 / 自定义 / 运行日志 / 服务诊断）+ 底部「部署配置 · 前往组件管理中心管理 ›」一键直达对应部署抽屉。
- **验证**：Go `-race`（`internal/appplatform`、`cmd/nexvia-api`）与 Web `typecheck`/`vite build`（1703 modules）全部 PASS。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式新 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。

## 2026-12-31 统一扩展应用公共底座与 EXT-02（cloudflared）/ EXT-03（DDNS）接入检查点（WIP）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，任务分支 `feature/base-09-system-integration`，已同步推送至 `origin/feature/base-09-system-integration`（最新提交以 `git log -1` 为准，**未合入 `dev`**；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：
  - 后端新增外置可编辑更新源配置 `/etc/nexvia/app_sources.json`（默认预置官方上游 URL、可随时自定义覆盖或重置，不写死在代码中）及统一升级接口（`/api/v1/apps/{sources,source,upgrade}`）；
  - 新增 `EXT-02：cloudflared 隧道`（`/api/v1/apps/cloudflared/{status,config,diag}`，区分进程态与隧道连接态、`0600` Token 与日志脱敏）与 `EXT-03：DDNS 动态域名`（`/api/v1/apps/ddns/{status,config,diag}`，保留 `ddns-go` 原生局域网 UI、附宿主机接口 IP/CGNAT 参考表与脱敏日志）；OpenAPI 双向零差集 **160/160**；BASE-D08 服务端写门禁继续完整保留；
  - 前端抽取统一公共底座 `ExtensionAppShell.vue`（常驻启停/重启/更新/刷新 + 更多菜单含回退/加密备份/卸载 + 信息卡内置运行/更新出站与开机自启）和 `AppUpdateSourcePanel.vue`，将 `DNS-02：自建 DNS（PaoPaoDNS）`、`EXT-01：Sub-Store`、`EXT-02：cloudflared 隧道`、`EXT-03：DDNS 动态域名` 及通用 `DynamicAppPanel.vue` 全部统一接入底座；`NexProxy` 暂未实施。
- **验证**：全量 `go test -race -count=1 ./cmd/... ./internal/...`（20/20 包 PASS）、Web `npm run typecheck` 与 `npm run build`（1703 modules）全部 PASS；已清理临时预览容器 `nexvia-paopao-preview`。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式新 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。

## 2026-12-30 EXT-01：Sub-Store 官方接入与扩展服务两页签界面检查点（WIP）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，任务分支 `feature/base-09-system-integration`，已同步推送至 `origin/feature/base-09-system-integration`（最新提交以 `git log -1` 为准，**未合入 `dev`**；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `EXT-01：Sub-Store` 官方 `xream/sub-store:http-meta` 预置模板（桥接隔离、`127.0.0.1:3001` + 动态路由器管理 LAN IP `:3001`、`http-meta` 容器内运行、自动生成 64 位随机 `SUB_STORE_FRONTEND_BACKEND_PATH`）、`/api/v1/apps/substore/{status,diag}` 后端与密钥脱敏日志（OpenAPI 151/151 零差集），以及「应用服务 → 扩展服务 → Sub-Store」两页签精简界面（`SubStorePanel.vue`，新标签独立来源打开）；BASE-D08 服务端写门禁继续完整保留。
- **验证与预览**：全量 Go `-race`（20/20 包 PASS）、Web `typecheck`/`vite build`（1691 modules）PASS；临时预览容器 `nexvia-paopao-preview` + 本地 `http://127.0.0.1:18080` 已在内置浏览器打开「应用服务 → 扩展服务 → Sub-Store」并实测 `Compose 安全检查通过`。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式新 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。下一步待用户确认是否继续接入 `EXT-02：cloudflared 隧道` / `EXT-03：DDNS 动态域名`、或评估开放 Compose 写门禁 / 推进 `NexProxy` 迁移。

## 2026-12-30 DNS-02：自建 DNS（PaoPaoDNS）官方接入与三页签管理界面检查点（WIP）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，任务分支 `feature/base-09-system-integration`，已同步推送至 `origin/feature/base-09-system-integration`（最新提交以 `git log -1` 为准，**未合入 `dev`**；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **本轮交付**：完成 `DNS-02：自建 DNS（PaoPaoDNS）` 官方 `sliamb/paopaodns:latest` Compose 模板、`AllowMutableTag` 滚动标签校验（保留 `--pull=never` 与摘要记录）、路由器 LAN IP（供 `sing-box` / `NexProxy` 引用）绑定白名单、`/data` 五份官方自定义规则文件 LF 编辑器、官方 `test.sh` / `whoami.03k.org` / `dig` / 容器日志诊断 API（OpenAPI 149/149 零差集），以及「应用服务 → 扩展服务 → PaoPaoDNS」与 `DNS-02` 共享的三页签精简管理界面（`PaoPaoDNSPanel.vue`）；BASE-D08 服务端写门禁继续完整保留。
- **验证与制品**：全量 `go test -race -count=1 ./cmd/... ./internal/...`（20/20 包 PASS）、Web `typecheck`/`vite build` PASS；开发预检 DEB `0.23.0-base09-test9-preflight-paopao1` SHA256 `3cd2e9c41ec586cfaaf3ab430311e700b7798c0e51db9da998bdc35048153bef`（仅开发预检，无正式 ISO），独立 Debian 13.8 KVM + 无头 Chromium 验证 `PAOPAO_VERIFY_API_PASS` / `PAOPAO_VERIFY_BROWSER_PASS`、零 SEVERE 控制台错误、9 服务 active；证据位于本机 `out/base09/test9-paopaodns/`。
- **固定双轨保护**：`nexvia-base09-test9-uefi-runtime` 与 `nexvia-base09-test8-uefi-runtime` 零干扰持续运行；未操作 N3710/J4125，未构建正式新 ISO，未合入 `dev`。
- **跨电脑接力就绪**：是（推送后经 `git ls-remote` 实证核验远端 HEAD）。下一步待用户确认是否继续接入 `EXT-01：Sub-Store`、是否授权在下一候选开放 Compose 应用部署的 BASE-D08 写门禁，或进入 `NexProxy` 迁移。

## 2026-12-30 Antigravity 现场记录 01～07 定向整改完成检查点（WIP）

- **任务与分支**：项目 `/home/miozen/projects/nexvia`，任务分支 `feature/base-09-system-integration`，已推送同步至 `origin/feature/base-09-system-integration`（最新提交以 `git log -1` 为准，**未合入 `dev`**；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`）。
- **已完成整改与独立验证**：全部关闭 [test9 现场记录 01～07](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#6-n3710-用户实测待核查事项)（详见 [现场整改与验证报告](reviews/TEST9_FIELD_REMEDIATION_2026_12_30.md)）：
  - `SYS-09` / `BASE-08`：`maint_ssh_save` IPC 90s 时限、离线 `apt-get` 非交互、`maint_ssh_get` 实时服务状态回读及前端失败状态回读；
  - `SYS-03` / `SYS-04`：`syncDockerAppStatus` 实时同步宿主机 Docker 状态至 `appPlatform`、`SYS-03→SYS-04` 切换自动刷新、安装状态列表统一移至应用目录下方；
  - `SYS-03` Compose 与模板：仅放行只读干跑 `app_compose_validate`（BASE-D08 全部可选写门禁继续严格保持）、前端区分 `optional_operation_disabled` 与 RBAC 403、完善 `PaoPaoDNS`/`Sub-Store` 纯 Compose YAML 模板并修正数组返回格式；
  - `SYS-03` 在线/离线 `.deb`：补全 `app_url_install` Manifest，以 Debian 13 官方 `tini_0.19.0-3+b8_amd64.deb` 完成在线/离线解析、`strict_proxy` 拒降级及独立 Debian 13 生命周期验证；
  - `NET-02` / `BASE-03`：新增 `ResolveModemMgmt` 支持单 IP（`192.168.1.1` → WAN 口自动配 `.254/24`）与 CIDR、LAN/WAN 冲突校验、TUN 豁免、实网光猫 HTTP 访问及试生效回退。
- **验证与制品**：全量 `go test -race -count=1 ./cmd/... ./internal/...`（20/20 包 PASS，含 OpenAPI 146/146 双向零差集与 BASE-D08）、Web `typecheck`/`vite build` PASS；终版开发预检 DEB `0.23.0-base09-test9-preflight-field2` SHA256 `af6d9055667c8f1d2a0297ac14206747970507f333ee90792b3094f6c679fe78`（仅开发预检，未构建正式 ISO）。独立 Debian 13.8 KVM + 无头 Chromium 回归 `FIELD_VERIFY_API_PASS` / `FIELD_VERIFY_BROWSER_PASS` / `FIELD04_ISOLATED_DEB_LIFECYCLE_PASS`，零 SEVERE 控制台错误，9 服务 active，独立来宾正常关机 `exit=0, oom=false`；证据位于本机 `out/base09/test9-field-remediation/`。
- **固定双轨保护**：只读复核 `nexvia-base09-test9-uefi-runtime`（Up 21 hours）与 `nexvia-base09-test8-uefi-runtime`（Up 4 days）零干扰运行；未操作 N3710/J4125，未构建正式新 ISO，未合入 `dev`，不将本轮修复结果计入 test9 时长。
- **跨电脑接力就绪**：是（待本轮推送后由 `git ls-remote` 实证核验远端 HEAD；本机大制品与测试日志保留在 `out/base09/test9-field-remediation/`）。下一步待用户确认是否锁定下一统一候选、是否解除部分 BASE-D08 门禁或推进下一阶段 `NexProxy` 迁移。

## 2026-12-30 Codex → Antigravity 接力（WIP，定向整改）

- 用户指定 Antigravity 接续开发及现场问题修复；Codex 本轮交接后暂停开发执行。项目 `/home/miozen/projects/nexvia`，仓库 `miozen/nexvia`，任务分支 `feature/base-09-system-integration`，交接前已实际核对本地与远程基线 `bf2075ee6ef1a1be99c0b003ab69d5614fcc28b1`，本轮接力检查点以包含本小节的最新远程 HEAD 为准。保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。
- 固定 test9 源码 `e051e8feeb8c92e90f9d926c617e32daba94b80d`，DEB 版本 `0.23.0-base09-test9`；ISO 及摘要、内外监测启动路径见下文及 [统一候选报告](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。2026-12-30 17:43 CST 交接只读复核：虚拟机容器 running、RestartCount=0、OOM=false，17:41 末条 elapsed=63627.52s，单一 Boot ID，双栈及 DNS 正常；N3710 315 条内部采样、原 Boot ID 和 PID 414680 持续、末条全部主动探测 OK；Windows 外部 PID 5344 和虚拟机保活 PID 12660 仍运行、末条 LAN_OK，外部 elapsed=18868.82s。新发现 17:24 docker0 链路出现，对应用户报告安装 Docker 的现场变化，原始事件保留。两轨均 RUNNING。
- 17:15 CST 全量只读审阅原始快照 `out/base09/test9-readonly-check-20261230-1713/`（含单独校验清单）：虚拟机 1027 常规样本全正常，首轮计划切换 24.23s/回切 66.80s；N3710 286 内侧样本，284 全探测 OK、2 次 WAN IPv6 单采样失败后恢复，所有 IPv4/DNS 实际探测成功；Windows 1715 LAN_OK、572 IPv4/DNS 均成功。实机无重启或卡死证据，23 个 DoT 健康检查超时、1 次备用上游 down 约 5.4s 后恢复。12:38 DNS 四服务进程变化系用户确认的手动新增 AliDNS，脚本原始错误计数/终态照实保留。LAN 无委派前缀且未通过 IPv6 公网转发，本轮用户批准现有拓扑下长稳观测，完整双栈验收缺口保留。
- 下一步按 [现场记录 01～07](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#6-n3710-用户实测待核查事项) 及 [CURRENT_PLAN](CURRENT_PLAN.md) 执行定向整改；在线/离线安装暂未测试、门禁预期行为和真实安全缺陷需区分。固定候选监测继续，由 Codex/用户后续只读审阅，Antigravity 使用独立开发预检 chroot/VM/容器和新证据目录开展工作，避免占用或覆盖正式测试对象。接力提示词见 [ANTIGRAVITY_HANDOFF_2026_12_30.md](ANTIGRAVITY_HANDOFF_2026_12_30.md)。
- 允许在既有设计及权限边界内完善已授权任务并完成回归；新候选构建正式 ISO、安装/升级 N3710、操作 J4125、正式解除 BASE-D08 门禁、合入 dev 或开展未经确认的新业务阶段，仍待用户单独授权。阶段验收检查点按工程规范更新文档、提交并同步任务分支。原 test8 全部证据保留。

## 2026-12-30 test9 统一候选正式启动（WIP 双轨验收）

- 2026-12-30 用户报告 `SYS-09：管理账号及安全` 维护访问策略保存提示失败，但维护账号已配置成功；登记为 [test9 现场记录 01](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#现场记录-012026-12-30-cst)，根因待核查，仅记录，暂不修改代码或干预双轨测试。

- 2026-12-30 用户更新 `SYS-03：组件管理中心`、`SYS-04：Docker 管理`、`NET-02：外网设置` 现场反馈：Docker 状态不一致、Compose 检查权限不足；在线/离线安装更正为暂未测试（尚未确定测试应用或制品）；预制模板缺 PaoPaoDNS/Sub-Store，应用状态提示建议放在目录下方；光猫地址 192.168.1.1 保存和试生效均因 CIDR 校验失败。详见 [test9 现场记录 02～07](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#现场记录-022026-12-30-cst)，等待后续统一调整。尚无独立复现，继续保留双轨长稳与既有门禁。

- 用户授权的试验候选 test9 已固定：源码 `e051e8feeb8c92e90f9d926c617e32daba94b80d`、版本 `0.23.0-base09-test9`。洁净源码全量 Go race 20 个测试包、Web typecheck/build，以及基础 DEB + 132 依赖摘要通过。DEB SHA256 `51f8d0786140a4f02dccf34e0369fcf5491b5a13fa5fe9706a729088b62a5431`；唯一测试 ISO `out/base09/test9/nexvia-base-0.23.0-base09-test9-amd64.iso` SHA256 `dbe28e2a477eb5e31584bf82446fd05cb42b0da2aa81cfa8828bd201851e5c0b`。
- Legacy 与 UEFI 实际全新离线安装、选盘/首次取消/再确认、未选盘摘要、启动控制台、Chrome 初始化及会话刷新、默认 SSH 禁用、维护 SSH、实际 LAN DHCP/IPv4 通过；最终 UEFI 原生双 WAN/PD IPv6/DNS A+AAAA、计划重启、双栈联合切换约20.5s/回切约72.6s、DNS 主备及全故障恢复、严格出站与 BASE-D08 拒绝、监测 formal/idle 实测通过。首次 UEFI Debian 安装器崩溃留证，使用同一 ISO 全新重试 PASS。完整证据及手动 N3710 安装说明见 [test9 统一候选报告](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。
- **`BASE-09：基础系统集成、安装制品及隔离长稳` test9 72h RUNNING**。正式起算北京时间 2026-12-30 00:10:50.683，最早 2027-01-02 00:10:50.683 满72h，Boot ID `89f9fbea-e29f-4951-9ae6-5db69bb359f6`；独立容器 `nexvia-base09-test9-uefi-runtime`、network none/restart no，当前前两条正常采样双栈/DNS/八服务通过。独立 Windows 保活 PID 12660 已核验 alive，证据 `C:\Users\Wx\AppData\Local\NexVia-base09-test9-20261230`。正式证据 `out/base09/test9-uefi/longstable.jsonl`，结束自动 summary/exit；三轮计划故障、时钟、租约、资源及实际连续时长均待正式终态裁决。
- 固定 test8 的 72h PASS 及原始证据/容器保留。用户已安装 test9 并授权 `BASE-10：N3710 实机测试及长稳` 在现有拓扑下启动 168h **RUNNING（LAN IPv6-PD 环境限制）**。内侧 2026-12-30 12:28:19 CST，Windows 外侧 12:28:36.711 CST 起算，分别最早 2027-01-06 同时刻满 168h；正式结束后核对共同连续时段。固定版本及八核心服务、首条 WAN IPv4/IPv6、LAN IPv4、DNS A/AAAA、HTTPS/SSH 采样通过；上游无委派前缀，实际 LAN IPv6 未验收。原始记录与退出码解释见 [test9 实机启动记录](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#7-n3710-168h-监测启动及环境限制)。J4125 不操作，双轨及双栈未关闭前不收口或合入 dev。旧 test8 实机实际停止状态仍待原始证据。

本轮构建锁定文档检查点 `6063475`、安装和正式启动检查点 `5069d4309ac58df2190e9d545cb877b1f7eecfda` 已按授权快进推送并实际核验远端 HEAD；当前接力状态文档随同本轮推送。跨电脑接力就绪：是（Git 可获取固定源码和验收报告；ISO、DEB、虚拟盘及原始日志保留本机，按摘要传递）。原未跟踪 Zone.Identifier 保留。原始制品及证据仍保留本机 `out/base09/test9/`、`out/base09/test9-{uefi,legacy}/`（包括 UEFI 初次失败记录）。

## 2026-12-29 test9 固定统一候选及安装验证（WIP）

- 用户授权继续 test9 统一候选。固定源码 `e051e8feeb8c92e90f9d926c617e32daba94b80d`，版本 `0.23.0-base09-test9`。洁净独立 clone，全量 Go race 20 包、Web typecheck/build 通过；三服务二进制 `vcs.modified=false`，Debian 官方 netinst 签名及摘要核验通过，认证 ACD 补丁/ABI/二进制核验通过，基础 DEB + 132 个离线依赖校验通过。DEB SHA256 `51f8d0786140a4f02dccf34e0369fcf5491b5a13fa5fe9706a729088b62a5431`，唯一测试 ISO SHA256 `dbe28e2a477eb5e31584bf82446fd05cb42b0da2aa81cfa8828bd201851e5c0b`。本机 `out/base09/test9/`，UEFI/Legacy 安装冒烟进行中，尚未正式起算。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 72h PASS 原样保留；原容器及原始证据不操作。用户决定将尚未完成的 test8 `BASE-10：N3710 实机测试及长稳` 切换至 test9，实机由用户保留原证据并全新安装，同固定 test9 ISO 的 168h 重新计时；test8 实机实际退出状态仍待用户证据。测试制品与操作说明见 [test9 候选记录](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。
- 下一步完成新候选实际安装冒烟和真实网络联动，正式启动隔离 72h 后同步更新本记录。两轨通过前不合入 dev，不操作 N3710/J4125。历史证据保留。

本轮任务分支 WIP 构建检查点，本机证据路径 `out/base09/test9/`、`out/base09/test9-{uefi,legacy}/`。最终验收/长稳启动与远程同步待核验，跨电脑接力就绪：否。原未跟踪 Zone.Identifier 保留。

## 2026-12-29 SYS-D01 三项准入问题整改与复验

- 用户授权并已完成 `SYS-03：组件管理中心`、`SYS-04：Docker 管理`、`SYS-05：Debian 软件源及更新` 三项定向整改。URL 预检明确只接受 direct_wan/strict_proxy，未知或空值、不可用代理及重定向故障零直连；BASE-D08 API/ctl 可选写操作门禁保留。原生 APT 先暂存、校验并原子发布源，失败原文件及有效状态保留；Docker 显式安装 engine/CLI/Compose，阻止包脚本提前启动，核实双栈网桥隔离、服务与实际 daemon，失败恢复服务、隔离文件及转发策略。限定相关 IPC 时限。
- 最终独立 Debian 13.8 KVM 实测真实 HTTPS/API 与 Unix IPC，签名 APT 仓成功、HTTP 503 源失败；Docker 缺索引、只读 sysctl 配置目录、包下载 HTTP 503、真实 systemd 启动失败四轮注入与恢复通过；撤销故障后 Docker 26.1.5+dfsg1 / Compose 2.26.1-4 安装及幂等重试、daemon restart、计划整机 reboot 恢复通过。85/85 次运行期真实双栈/DNS 采样成功，SQLite 配置/last-good/实际 nft 转发链摘要一致。全量 Go race（20 测试包）、Web typecheck/build、OpenAPI 146/146 零差集及 BASE-D08 通过。详见 [专项准入复验报告](reviews/SYS_D01_CANDIDATE_GATE_REMEDIATION_2026_12_29.md)。
- **下一统一候选专项准入 PASS（READY FOR CANDIDATE LOCK）**。前次审查三项阻断已经定向关闭；当前尚未锁定下一正式候选或构建新 ISO。固定 test8 `cbda1003` 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h PASS 保留，原容器 running/restart=0/OOM=false、原始证据摘要一致。`BASE-10：N3710 实机测试及长稳` 168h 未关闭。两轨须按 BASE-D11 同固定候选执行，通过前不合入 dev。下一步待用户授权锁定洁净候选、构建唯一 DEB/测试 ISO、真实安装冒烟并启动新双轨；不操作 N3710/J4125。

本轮任务分支 `feature/base-09-system-integration`，WIP 代码/验收检查点 `2fc4f4c15e791c614f7fa7876752dd46c80afeb2` 已按授权快进推送并由 `git ls-remote` 核实远端可获取；当前接力文档随同本轮推送。跨电脑接力就绪：是（原始日志及测试虚拟盘仅本机，Git 可获取代码及验收报告）。保留 `docs/ikuaiOS 4.0.zip:Zone.Identifier`；正式 test8 原始证据 `out/base09/test8-uefi/`，本轮本机证据 `out/base09/test8-sys-gates/` 与 `final/`；原始实验对象及日志均保留。

## 2026-12-29 Codex 正式验收归档及下一候选准入自审

- 用户正式确认 `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 虚拟机连续 72h **PASS**。固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`，ISO SHA256 `59f8e469d9d08c84287886220fb3ac3eacfdc58b09eaefa6fc2616527dc3b181`；正式报告退出 0，墙钟 259228.50s、来宾连续增量 259228.33s、宿主单调 267282.87s，4432 正常采样、零非预期失败、同一 Boot ID、15 次 DHCP 租约文件更新；三轮双栈/DNS 故障切换与回切 28.24/66.86s、28.70/69.98s、21.85/70.01s。保留 14 次计划故障窗口探测失败原始记录。只读容器确认 running、重启 0、OOM=false，保留全部原始证据。
- 当前分支 `feature/base-09-system-integration` 自审源码 `0d263a99cf6d2460292abb3c139f668da098c30a`。全量 Go race 20 个测试包 PASS、4 包无测试文件；Web typecheck/Vite PASS；OpenAPI 双向路径 146/146 零差集、关键 RBAC及 HTTP 门禁通过，扩展 16 条可选写入口全部拒绝（含 URL 安装）。
- **下一统一候选 NOT READY**。BASE-D08 共享写门禁通过，但新增 URL 元数据检查的未知出站模式实际直连（隔离回环 HTTP 1 次，扩展负向探针 FAIL）；`SYS-03：组件管理中心` / `SYS-04：Docker 管理` 的新 APT 安装尚缺真实双栈隔离、失败与恢复闭环，`SYS-05：Debian 软件源及更新` 回退错误处理待验证。保留固定 test8 PASS，开发候选软件结果另记。详细独立验收与门禁结果见 [正式验收报告](reviews/BASE09_TEST8_ACCEPTANCE_2026_12_29.md)。
- 下一步待用户授权：定向整改并真实隔离复验上述准入阻断，复核后再锁定新的统一洁净候选与唯一 DEB/ISO，完成安装冒烟后按 BASE-D11 推进 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h 和 `BASE-10：N3710 实机测试及长稳` 168h 同候选双轨。当前不构建新 ISO、不操作 N3710/J4125、不合入 dev 或发布。历史交接以下保留原记录。

本次文档/验收检查点仅本地提交，远程跟踪分支基线 `0d263a9`，未获本轮推送授权，跨电脑接力就绪：否。保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`；原始长稳和审查日志分别在 `out/base09/test8-uefi/` 与 `out/base09/test8-acceptance-review/`。

## 2026-12-29 Antigravity → Codex 正式接力检查点

- **接力状态**：用户指定本轮收尾后将下一步任务交由 **Codex** 接续，Antigravity 暂停。
- **工作区与 Git**：
  - 本地仓库：`/home/miozen/projects/nexvia`
  - 任务分支：`feature/base-09-system-integration`（已推送同步至 `origin/feature/base-09-system-integration`，**未合入 `dev`**；最新提交以 `git log -1` 为准，**跨电脑接力就绪：是**）。
  - 保留本地未跟踪文件 `docs/ikuaiOS 4.0.zip:Zone.Identifier`，不纳入提交。
- **本阶段已完成并验证的交付**：
  1. 基础软路由全量页面逐字段整改收口：`NET-07`、`NET-08`、`NET-01`～`04`、`OBJ-01`～`08`、`POL-01`～`06`（含全对象引用、`OBJ-08` 目的地址库打标选路与全站 `useFormDirty` 快照对比修复）、`SEC-01`～`07`（含 `SEC-04` IPv6 原生入站双页签）、`DNS-01`～`07`、`OVW`/`MON`/`DIA`/`LOG`/`SYS`（含监控/日志/诊断自适应视口满屏高度）；
  2. `SYS-D01` 落地：`SYS-03` 精简为 4 页签（应用目录与已安装 / 在线安装 / 离线安装 / Compose 部署）、Docker 走 Debian 软件源一键安装、在线 URL/GitHub `.deb` 与离线 `.deb` 自动解析元数据与 SHA256、纯 Compose YAML 部署（去掉 `.env` 框）、`SYS-05` 结构化 Debian 软件源列表（官方/国内常用源预设、增删改启停、`apt-get update` 失败回退、`cdrom:[...]` 含空格解析修复）；
  3. `UI-STD-01` 深度产品化统一：前后端代理组件默认名称统一为 **`NexProxy`**、出站策略短标签「直连 / 代理」+ 不降级安全旁注、全站清除所有括号及裸露内部页面/决策代号、IP 地址库纳秒版本号与全站采样时间按设备时区本地化、DHCP 原始 `systemctl` 状态条/网桥 `UP`/`DOWN`/多 WAN `UNKNOWN`/ARP-NDP 英文邻居状态全中文化。
  4. 最终开发预检 DEB：`out/base09/test8-sys-ui/debs/nexvia-base_0.23.0-base09-test8-preflight-ui2_amd64.deb`（SHA256 `cc8b100c1abf9bd63706ad7b72db3467d44973e220f8880b2b5b0fd63be67cfb`，仅开发预检，未构建正式 ISO）。临时预览容器与本地代理均已清理。
- **正式 `BASE-09` test8 长稳状态（只读）**：
  - 容器 `nexvia-base09-test8-uefi-runtime`（固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`）持续运行未受干扰；
  - 末条样本 UTC `2026-12-29T11:49:05Z`，`elapsed: 267101.92s`（74h11m42s，来宾单次开机 uptime `259321.82s` 已满 72h），Boot ID `05bc8a5f-a60e-41ea-a5dc-9177f5727ad4`，4459 条记录，IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 项核心服务 `active`、内存可用 `1.52 GiB`、磁盘 `6%`、journal `35.9M`。
- **交由 Codex 接续执行**：
  1. 核实 `git status`/`git log` 与远程同步状态；
  2. 正式验收并归档 `BASE-09` test8 72h 隔离长稳完整日志（`out/base09/test8-uefi/longstable.jsonl`）；
  3. 对本分支全量代码执行统一回归自审（全量 `go test -race ./...`、`npm run typecheck && npm run build`、OpenAPI 零差集及 `BASE-D08` 门禁检查），按用户后续授权锁定下一统一候选 DEB/ISO 或推进 `BASE-10` / `OM-1`～`OM-5`；未获双轨验收通过或用户明确覆写授权前不合入 `dev`，不操作 N3710/J4125。

## 2026-12-29 全站 UI 术语与视觉规范统一检查点（UI-STD-01，Antigravity）

- 已按 `UI-STD-01` 完成全站代理组件统一命名为 `NexProxy`、出站短标签「直连 / 代理」+ 不降级安全旁注、刷新按钮与原始英文状态枚举全中文化、`SYS-05`/`SYS-03` 表格长文本防溢出及全局 `.nx-terminal-box` 自适应高度收口。
- 分支 `feature/base-09-system-integration`，本地 WIP 检查点已提交（尚未推送，前序提交已同步至 `3aa20c1`，**跨电脑接力就绪：否**）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。
- 终版预检 DEB `0.23.0-base09-test8-preflight-ui2` SHA256 `376c06fc083224f09ae5bd59321ab89b058f0642b0dcb64813e8898e7c1ce933`（仅开发预检，未构建正式 ISO）。已完成全站裸露内部页面代号清零、后端默认 `NexProxy` 命名、IP 地址库版本号与采样时间本地化格式化、DHCP 服务状态条与网桥状态全中文化；独立 Debian 13.8 KVM + Chromium 回归 `SYS_VERIFY_PASS`、零严重控制台错误；按用户要求保留临时预览容器 `nexvia-base09-ui-preview` 与本地转发 `127.0.0.1:18443` 供内置浏览器查看。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器独立运行中，未操作 N3710/J4125，未合入 dev。

## 2026-12-29 SYS-03～SYS-07（SYS-D01）与全站产品化文案收尾检查点（Antigravity）

- 按用户确认的 `SYS-D01` 及预览反馈完成 `SYS-03：组件管理中心`（4 页签按「应用目录与已安装 / 在线安装 / 离线安装 / Compose 部署」排序、统一「在线安装」「离线安装」话术、任务列表自适应视口高度、Docker 走 Debian 源一键安装）、`SYS-04：Docker 管理`、`SYS-05：Debian 软件源及更新`（软件源列表置于内核卡片下方、修复 `cdrom:[...]` 含空格切分、官方与常用国内源预设及失败回退）、`SYS-06`/`SYS-07`、`DIA-01`～`DIA-03` 终端纯文本输出，以及全站 60 处面向用户文案清除内部文档/决策编号（`(D60/D69)`、`(D56)`、`(NET-XX)` 等）。
- 分支 `feature/base-09-system-integration`，已按授权提交并推送至 `origin/feature/base-09-system-integration`（**跨电脑接力就绪：是**）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。按 `BASE-D11` 双轨验收门禁，暂未合入 `dev`。
- 终版预检 DEB `0.23.0-base09-test8-preflight-sys1` SHA256 `e821b5d7d1c1bd3836b6a0d0fbe63c0d9083c35278383f2354232c184496a7b4`（仅开发预检，未构建正式 ISO）。证据位于 `out/base09/test8-sys-ui/`（`verify-sys-report.json` 及 6 张截图）。独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器独立运行中，未操作 N3710/J4125，未合入 dev。

## 2026-12-29 OVW / MON / DIA / LOG / SYS 运维类页面完成检查点（Antigravity）

- 已完成 `OVW：系统概览`、`MON：监控中心`、`DIA：诊断工具`、`LOG：日志告警`、`SYS：系统管理` 逐页交互完善，并按用户反馈将 `MON-01` 趋势图、`MON-03` 连接表、`LOG-01`～`LOG-03` 日志终端及 `DIA`/`DNS-07` 诊断输出框升级为视口自适应弹性撑满布局（消除固定 360～380px 小高度导致的底部大面积空白），同时为 `SYS-01`/`SYS-10` 统一接入基准快照 `useFormDirty`。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-ops1` SHA256 `a9b06311b96cc83d44a3a46bb6b0a2237835c15c8875f81713c7eab5144ec52b`（仅开发预检，未构建正式 ISO）。证据位于 `out/base09/test8-ops-ui/`（`verify-ops-report.json` 及 7 张截图，`MON-03`/`LOG-01` 实测 `.mono-box` 高度 `566.7px`、`DIA-01` `487px`、`SYS-10` 新增再删除脏状态归零、零严重控制台错误）。独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未合入 dev。至此基础软路由全量页面（`OVW`/`NET`/`OBJ`/`POL`/`SEC`/`DNS`/`MON`/`DIA`/`LOG`/`SYS`）本轮逐页整改均已完成并留存本地 WIP 检查点，等待用户确认是否内置浏览器预览复核、或授权推送/进入下一阶段。

## 2026-12-29 DNS-01～DNS-07 DNS 服务完成检查点（Antigravity）

- 已完成 `DNS-01：基础设置`～`DNS-07：DNS 诊断` 逐字段核查、后端域名/重复上游/CNAME 互斥校验加固、前端七页交互升级及独立 Debian 13.8 KVM 真实本地 DNS 解析与 Chromium 浏览器端到端全量验证。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-dns1` SHA256 `56c28b1728af3d6f67cca92390be559aed5b9dbb589d5406e2acc1257b18f2f1`（仅开发预检，未构建正式 ISO）。证据位于 `out/base09/test8-dns-ui/`（`verify-dns-report.json` 及 `dns01.png`～`dns07.png` 7 张截图）。独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未合入 dev。核心基础业务页面（`NET`/`OBJ`/`POL`/`SEC`/`DNS`）本轮逐页整改已全部完成，等待用户确认下一模块（如 `MON` 监控 / `DIA` 诊断 / `LOG` 日志 / `SYS` 系统运维，或整体内置浏览器复核）。

## 2026-12-29 SEC-01～SEC-07 安全设置完成检查点（Antigravity）

- 已完成 `SEC-01：基础防火墙`～`SEC-07：高级安全` 逐字段核查、后端校验/引用保护/nftables 渲染升级、前端七页交互完善（含 `SEC-04` IPv6 原生入站双页签、`SEC-02` 对象组与启停、`SEC-05` 一键转静态绑定）及独立 Debian 13.8 KVM + 真实 Chromium 浏览器全量验证。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-sec1` SHA256 `c66441502bfddeebccba63e21393dacbed102bfb54ca50e3e563509ac9e908d9`（仅开发预检，未构建正式 ISO）。证据位于 `out/base09/test8-sec-ui/`（`verify-sec-report.json` 及 `sec01.png`～`sec07.png` 7 张截图）。独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未合入 dev。当前停在 `SEC-01`～`SEC-07` 完成后，等待用户确认下一模块（建议 `DNS-01`～`DNS-07` DNS 服务）。

## 2026-12-28 POL-01～POL-06 分流策略完成检查点（Antigravity）

- 已完成 `POL-01：一级 IP 分流`～`POL-06：分流诊断与故障处理` 逐字段核查、后端自定义分流 IP 组与 `inherit_default` 补齐、`POL-03` IP 范围分解与 `OBJ-02` 绑定缺陷修复、前端六页交互升级及独立 Debian 13.8 KVM + 真实 Chromium 浏览器全量验证。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-pol2` SHA256 `0453e1c303735553b4707ead89fd3320e7bb92cefd07037b699f317c3b9dbe01`（前版 `pol1` `354cd9bf...`，均仅开发预检，未构建正式 ISO）。已补齐 `POL-01` 直连地址库选择（默认 `cn_ipv4`/`cn_ipv6`）、`POL-03` 目的 `OBJ-08` IP 地址库打标选路、`POL-04` 全对象引用（`OBJ-01/02/03/05/06/07/08`）、`OBJ-08` 策略引用展示与删除保护，以及全站 `useFormDirty` 基准快照对比修复。证据位于 `out/base09/test8-pol-ui/`（`verify-report.json`、`verify-pol2-report.json` 及 6 张截图）。独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未合入 dev。当前停在 `POL-01`～`POL-06` 完成后，等待用户确认下一模块（建议 `SEC-01`～`SEC-07` 安全设置）。

## 2026-12-28 OBJ-01～OBJ-08 对象管理完成检查点（Antigravity）

- 已完成 `OBJ-01：终端及设备组`～`OBJ-08：IP 地址库` 逐字段核查、域校验加固、前端交互升级及独立 Debian 13.8 KVM 后端与真实 Chromium 浏览器全量验证。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-obj1` SHA256 `25c4d68ed25ec2e196791cbc2dc26029577670dace656264b59398e98a3f1e8a`（仅开发预检，未构建正式 ISO）。证据位于 `out/base09/test8-obj-ui/`（`backend-verify.log`、`final-services.log`、`browser/verify.log` 及 4 张页面截图）。独立来宾最终 8 核心服务 active、正常关机 `ExitCode=0`、`OOMKilled=false`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未合入 dev。当前停在 `OBJ` 对象管理完成后，等待用户确认下一模块（建议 `POL` 策略中心或 `SEC` 安全设置）。

## 2026-12-28 NET-01～NET-04 基础网络收口检查点（Antigravity）

- 已完成 `NET-01：接口管理`、`NET-02：外网设置`、`NET-03：内网设置`、`NET-04：IPv6 设置` 逐字段核查、定向整改及独立 Debian 13.8 KVM 后端与真实 Chromium 浏览器验证；至此基础网络 `NET-01`～`NET-08` 八页逐字段完善已全部收口。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-net14` SHA256 `5c71ce5489246dea2ac5a0f2cf367c6b066dbe5c43280e0b0a2834c3cf2353ec`（仅开发预检，未构建正式 ISO）。证据目录 `out/base09/test8-net14-ui/`（`backend-verify.log`、`final-services.log`、`browser/verify.log` 及 5 张页面截图）。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器独立运行中，只读最新采样 UTC `2026-12-28T14:11:45Z`（elapsed 184932.84s）、IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 核心服务 active，72h 未结束。未操作 N3710/J4125，未合入 dev。

## 2026-12-28 NET-08：路由表完成检查点（Antigravity）

- 已完成 `NET-08：路由表` 逐字段核查、只读内核路径查询 API/OpenAPI、双栈简洁/高级路由与 RPDB 策略规则视图、来源归属分类、脱敏诊断快照导出及独立 Debian 13.8 KVM 与真实 Chromium 浏览器端到端验证。保留此前 `NET-05`、`NET-06`、`NET-07`（`5b00678`）全部成果。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留本地未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`，不纳入提交。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-routetable1` SHA256 `db53b91bf2c2d56166e2019b276a8e0256adce94786792c7a664a5f39f5233f6`（仅开发预检，未替换正式 test8 制品，未构建正式 ISO）。验证证据位于 `out/base09/test8-route-table-ui/`：`kernel-verify.log`、`final-services.log`、`browser/verify.log`、`browser/nexvia-routes-v6-advanced.json`、`browser/rt-v4-concise.png`、`browser/rt-v4-advanced.png`、`browser/rt-lookup.png`。Go `-race`（含 OpenAPI 零差集）与 Web `typecheck`/`vite build` 通过；独立来宾最终 8 核心服务 active、正常关机 `ExitCode=0`、`OOMKilled=false`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器独立运行中，只读最新采样 UTC `2026-12-28T13:59:18Z`（elapsed 184149.69s）、IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 项核心服务 active，72h 未结束。未操作 `BASE-10：N3710 实机测试及长稳` 或 J4125，未合入 dev。当前停在 `NET-08：路由表` 完成后，等待用户确认下一任务。

## 2026-12-28 NET-07：静态路由完成检查点（Antigravity）

- 已完成 `NET-07：静态路由` 逐字段核对、后端模型/校验/渲染/状态回读、Web 交互界面整改及独立 Debian 13.8 KVM 真实数据面与真实 Chromium 浏览器端到端验证。保留此前 `NET-05：DHCP 服务`（`a9162cf`）与 `NET-06：VLAN 管理`（`fe98378`）全部成果。
- 分支 `feature/base-09-system-integration`，本地领先远程跟踪分支（未推送，未获远程推送授权，跨电脑接力就绪：否）；保留本地未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`，不纳入提交。最新本地检查点以 `git log -1` 为准。
- 预检 DEB `0.23.0-base09-test8-preflight-staticroute1` SHA256 `085c169e0730a0084a2835f3342985c6b639eb195fd8ad6e40872813dbcf7b99`（仅开发预检，未替换正式 test8 制品，未构建正式 ISO）。验证证据位于 `out/base09/test8-static-route-ui/`：`install.log`、`dataplane-regression.log`、`final-services.log`、`browser/verify.log`、`browser/nexvia-static-routes.json`、`browser/sr-list-initial.png`、`browser/sr-after-import.png`、`browser/sr-jump-net08.png`。全量 Go `-race ./...`（19/19）与 Web `typecheck`/`vite build` 通过；独立来宾最终 8 核心服务 active、正常关机 `ExitCode=0`、`OOMKilled=false`。
- 延期项：黑洞/拒绝路由、OSPF/BGP、ECMP、自定义路由表编辑、CSV/TXT 爱快格式及 IPv6 动态前缀联动维持原权威边界不实施。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器独立运行中，只读最新采样 UTC `2026-12-28T11:38:09Z`（elapsed 175290.88s）、IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 项核心服务 active，72h 未结束。未操作 `BASE-10：N3710 实机测试及长稳` 或 J4125，未合入 dev。当前停在 `NET-07：静态路由` 完成后，等待用户确认下一页面（按网络配置顺序建议 `NET-08：路由表`）。

## 2026-12-28 Antigravity 接力：NET-07：静态路由

- 用户明确仅完善原文档确定的功能的设置、字段、显示、校验与运行状态；逐字段参考爱快帮助，按权威产品范围决定是否实施。保留现有代码和已验证成果。Codex 此轮只整理交接，不执行下一页面。
- 同机 WSL 工作区 `/home/miozen/projects/nexvia`，分支 `feature/base-09-system-integration`。最近业务检查点 `fe983789eecedda285a3dc311bc2e0ae4687209c`（NET-06：VLAN 管理），前一检查点 `a9162cf711d5deae4e231d09e1f0f929e5472e36`（NET-05：DHCP 服务）。编写交接时本地远程跟踪引用 `02fadc962066b8ea02c164c41c48b2228b8b7cf7`，业务检查点领先7个提交。本记录为后续本地文档检查点，实际最新 HEAD 以 `git log -1` 为准。保留未跟踪 `docs/ikuaiOS 4.0.zip:Zone.Identifier`，不纳入提交。远程推送未授权，跨电脑接力未就绪；同机直接打开现有工作区，不以较旧远程引用覆盖本地成果。接手者核实 Git 实际状态后再作业。
- `NET-06：VLAN 管理` 最终开发预检 DEB 为 `0.23.0-base09-test8-preflight-vlan4`，SHA256 `1f2a37e60c5a0752140cf3c092c27a53dcb0245e564f52248e3ee71abab047c8`，完整实际证据位于 `out/base09/test8-vlan-ui/`，详见下一节。`NET-05：DHCP 服务` 预检证据位于 `out/base09/test8-dhcp-ui/`。两者均为开发预检，未替换正式 test8 制品。
- 下一页面依据 UI_SPECIFICATION §16、PRODUCT_REQUIREMENTS §15/§72、FEATURE_MAP NET-07、D79/D80 和验收契约，定向查看 `docs/ikuaiOS 4.0/04 网络配置/03 静态路由.htm` 及其本地帮助正文。先核对已实现、配置/显示不完整、已确认但未实现、实际运行待验证、延期或未规划字段，再在本页授权内实施。重点按既定规格核实双栈目的前缀、下一跳/直连、逻辑接口、metric、启停、备注、实际安装/可达性、默认路由冲突、导入导出、引用和管理路径回退；沿用已有 POL 边界及系统路由所有权。OSPF、BGP、ECMP、自定义表等按现有规划处理，不因参考项目新增功能。真实 Debian 回归复用原生 iproute2、networkd、现有独立配置事务，采用独立容器、overlay、端口与网络，完成后汇报并停在本页。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 正式 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`；证据文件 `out/base09/test8-uefi/longstable.jsonl`，交接时只读最后记录 UTC 2026-12-28 11:02:11，elapsed 173053.39s，IPv4 ISP-1、IPv6 ISP6-1、DNS 有响应、八项核心服务 active。该条记录只证明采样时状态，最终结果待正式核验。`BASE-10：N3710 实机测试及长稳` 状态以用户实机证据为准；此前整机卡死/周期断流/DNS 诱因仍 UNKNOWN。保留原始证据，不操作正式测试、物理机、生产网络，不构建新 ISO，不提前合入 dev。

## 2026-12-28 NET-06：VLAN 管理逐字段定向整改

- 用户确认接续 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 中 `NET-06：VLAN 管理`。重新核对本地爱快 V4 VLAN配置帮助 2.3～2.11（VID、名称、MAC、主IP/掩码、线路、扩展IP、备注、启停、导入/导出、批量及搜索分页）及内外网设置的 VLAN 混合方式。NexVia 保留标准 VID 1–4094、独立可读别名及备注、真实物理口选择、Access/Trunk、每口唯一 PVID、内核实际父口/VID/桥成员/MAC/Filtering 回读、配置/实际状态、运行地址及 LAN/DHCP/RA/安全摘要、业务配置跳转。按已确认单一所有权，三层地址由 `NET-02：外网设置` 与 `NET-03：内网设置` 管理；WAN 选择已启用且未绑定 LAN 的 Tagged VLAN。新增启停、批量、JSON 追加导入导出及冲突校验，删除前阻止 WAN/静态路由/邻居外部引用，管理 VLAN 拓扑变更强制独立试生效。原生 Linux 子接口/桥和既有 nftables 残余标签保护继续使用。备份物理角色及生成子接口重绑定适配，实际加密清单验证通过。
- 两项实测缺陷定向修复：① 严格 WAN VLAN 故障后健康恢复但客户端仍阻断，iproute2 `ip -4 -N -j rule show` 返回 `src=10.10.30.0,srclen=24`（目的前缀亦独立），旧 line_health 删除错误使用 /32，协议198黑洞残留且实际 route get 失败。保留原错误记录，回读完整源/目的前缀并按原生实际选择器撤销，原严格拒绝/60秒稳定恢复策略保持；升级无需人工删规则即恢复实际流量。实际再注入健康故障9.72s、严格客户端不可达而普通 LAN WAN1 正常、故障解除后65.43s健康恢复且0.02s后实际 ISP-2 HTTP 通过。最初45s探针窗口低于既定60s防抖，后续仍按原120s门禁，未改变产品超时。② 仅承载 Tagged 的物理父口曾接受上游未标记 IPv6 RA/IA_NA（enp0s4 实际全局地址），明确 networkd 父口、未绑定子接口及 PPPoE Ethernet 承载的 DHCP/RA/LLA 关闭，WAN VLAN 子接口按接入模式独立管理。最终实测父口无三层地址，Tagged WAN IPv6-PD 正常、LAN 源前缀实际切到 440:2 并恢复 330:2，保持原生 PD 与零 NAT66。另真实外部同名 dummy 冲突拒绝，不接管非管理接口。
- 独立 Debian 13.8 KVM 真实回归：Access 无标签 DHCP、Trunk VLAN20 DHCP、PVID 显式 native、错误 VID10/30 无 DHCPOFFER、IPv4/IPv6 实际 HTTP、跨 LAN 隔离、真实 DNS；停用/删除无残留子接口及新客户无租约，启用/恢复重新获租与转发；同父口多个标签配置及未绑定子接口无 L3；WAN VLAN100 的 DHCP、静态 IPv4、CHAP PPPoE 实际客户端通信以及 DHCP→PPPoE→DHCP 回转，IPv6 PD/源前缀及严格故障恢复；重复 VID、非法 VID/PVID/生成接口名、缺失父口/错误网桥、未知 LAN、WAN 引用停用/删除/混绑拒绝。最终管理 VLAN 真实试生效原入口3.18s不可达、Tagged新入口可达，未确认126.33s原入口恢复、配置版本和原物理桥恢复且候选子接口消失。
- 最终预检 DEB `0.23.0-base09-test8-preflight-vlan4` SHA256 `1f2a37e60c5a0752140cf3c092c27a53dcb0245e564f52248e3ee71abab047c8`，基于 `a9162cf711d5deae4e231d09e1f0f929e5472e36` 的本轮工作树，无正式 ISO。全量 Go、定向 Go race、Web typecheck/Vite 通过。vlan3 与 vlan4 的 ctl/API/rescue 二进制实际 SHA256 各自一致，vlan4 最后仅表格显示收口。最终真实 Web 编辑、保存刷新、PVID 回填、取消、导出/冲突预览/追加导入、批量启停及内核 L2 回读、删除、端口矩阵和 WAN 跳转/绑定回显通过。真实加密备份 verify 记录四个物理 NIC、WAN2 对应 enp0s4。最终八核心服务 active，原生/Tagged LAN、WAN IPv4/IPv6/DNS 实际通过。证据目录 `out/base09/test8-vlan-ui/`，原始 `real-regression.log`、最终 `final-strict-regression.log`、`tagged-pd-regression.log`、`final-wan-modes.log`、`management-regression.log`、`final-pure-tagged-smoke.log`、`browser-final/verify.log` 及 `verify-nav.log`。独立来宾正常退出0，无OOM。
- 保留所有失败证据：包升级期间 ctl 启动短暂502及转发等待；首次严格恢复试验窗口不足且实际发现残留规则（`strict-first-invalid-window.log`、`strict-recheck-diagnose.log`）；首次浏览器行操作遮挡后收口列布局，最终批量及导航分开真实通过。管理回退后首次业务复核超时，实际旧 440:2 已弃用（preferred_lft=0），但此前临时 PPPoE AC 夹具曾接通两个测试桥，原测试客户端原生 eth0 残留未标记 RA 的 220 前缀与原生默认路由。保留 `final-ipv6-diagnose.log`，使用全新的纯 Tagged 客户端（仅其隔离命名空间的原生口禁用 IPv6）取得真实 DHCP ACK、正确 330:2 源及双栈 HTTP/DNS；未修改产品或宿主网络以放行该夹具错误。
- 延期：父网桥 VLAN-aware Filtering、独立 MAC 自定义、QinQ、厂商交换机专管、完整 IPTV/物理混合拨号功能；高级 MTU、实际外部交换机/AP、多个活动 WAN 共用同一物理口的联合业务场景及异机 VLAN 备份恢复尚未专项真实验收。原有实机与正式双轨门禁不提升，历史 N3710 整机卡死/周期断流/DNS 诱因仍 UNKNOWN。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器仍运行，2026-12-28 18:56:22 CST 只读正常样本2864次、47h58m11s、单一 Boot ID，两轮原计划注入已完成，72h未结束。未操作 `BASE-10：N3710 实机测试及长稳` 物理设备，未构建新 ISO、未合入 dev。当前本地 WIP 检查点，业务推送待明确授权，跨电脑接力未就绪。下一页面 `NET-07：静态路由` 在本页汇报后接续。

## 2026-12-28 NET-05：DHCP 服务逐字段定向整改

- 用户确认先按网络配置逐字段清单第3节执行 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 中 `NET-05：DHCP 服务`。优先复用 dnsmasq，保留现有基础 DNS 及严格出站架构。新增地址池名称、备注、启停、主/扩展网段、多池编辑复制删除、区间排除、租期单位、分别指定 DNS/网关、类型化 Option 15/119/43/66/67/121；静态预约启停、名称备注、客户端标识、独立 DNS/网关、终端档案预填、显式 ARP 快捷入口；原生租约关联 LAN/池/接口、动态/静态/过期、剩余时长、容量去重、名单模式、真实服务状态、客户端转静态、导入导出、筛选分页。管理 LAN 名单修改使用现有独立试生效。手动重启仅操作专用 nexvia-dnsmasq.service，先语法预检、事务互斥、认证权限及实际 active 回读。
- 独立 Debian 13.8 KVM 实测：主池 10.10.20.100–104 排除 .100–102、预约 .104 后动态取得 .103；额外池正常动态 .111、固定 .110，DNS 分别按池和终端独立下发。实包 Option 1/3/6/15/28/43/66/67/119/121 与租期正确，固定绑定独立于关闭的动态池；客户端实际默认下一跳 10.10.20.2/10.10.21.2、Option 121 路由 192.168.2.0/24 和 HTTP 通信通过。重复、重叠、保留地址、空允许名单、真实活跃租约占用拒绝。允许/拒绝名单真实 ACK/无 DHCPOFFER，管理名单候选被独立 120 秒看门狗回退，恢复原版本及 DHCP ACK。试生效期间重启拒绝，错误 dnsmasq 配置预检返回 400 且原 PID 不变，恢复后真实重启通过。
- 最终预检 DEB `0.23.0-base09-test8-preflight-dhcp4` SHA256 `41901dedb668a9805ea7a3ffacb6a890611e0ef60759311a28a23b8c63a432b1`，基于 `d085601d05c7ab22848f7b494bd856684f632bf2` 的本轮工作树，无正式 ISO。全量 Go 软件测试、定向 race、最终 ctl/API 测试、Web typecheck/Vite、实际浏览器保存刷新、取消、池复制删除草稿、重启、导出/冲突预览/导入、动态租约转静态、实际容量/状态显示通过（dhcp3 与 dhcp4 复用相同后端二进制，dhcp4 为最后 UI 补齐）。最终八核心服务 active、实际 WAN HTTP/DNS 恢复核验通过。初次多池测试误假设共享广播域必选主池，分阶段禁用额外池后证实原生选择及主池行为；独立 ISP 健康探测夹具初次缺失后恢复，最后包升级初次 HTTP 探针超时、后续无需配置修改实际回读恢复，精确升级恢复时长尚未测量；原始失败记录保留。证据 `out/base09/test8-dhcp-ui/`，真实 ACK `primary-regression.log`、`final-regression.log`，实际下一跳 `gateway-regression.log`，失败/回退 `restart-and-trial.log`，最终浏览器 `browser-final4/verify.log`，导入与转静态 `browser-final3/`。独立来宾正常退出0，无OOM。
- 延期及限制：43 采用明确十六进制编码；60、125 需实际厂商语义再开放；DHCP relay、过期地址额外保留、WINS、完整 PXE、80/128/138、共享桥按物理口分池及强制远程续租/服务端强删租约不实施。终端档案 MAC 引用及 ARP 快捷入口已建立，客户端 ID 专项匹配、ARP 快捷业务闭环未单独真实回归；在线观测、领取起始时间及 DHCPv6 独立归原任务；实机及全量长稳不提升成熟度。保留历史 N3710 卡死/周期断流/DNS 诱因 UNKNOWN。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 原实例仍运行；2026-12-28 14:26:53 CST 只读采样 2585 次正常、43h17m55s、Boot ID 单一，两轮预定故障注入完成，72h未结束。未操作 `BASE-10：N3710 实机测试及长稳` 物理设备。未构建新 ISO、未合入 dev。当前本地 WIP 检查点，业务推送待明确授权，跨电脑接力未就绪。下一页面按既有顺序 `NET-06：VLAN 管理`，待本页汇报后接续。

## 2026-12-27 下一正式候选前网络/DNS及原生冲突恢复收口

- `BASE-06：基础 DNS、上游切换及线路诊断` 旧版 LAN 附加网段新增/删除真实复现 DNS 失败样本跨度10.836/10.793s、HTTP失败3/4次。确认是无变化 networkd 文件被替换、任意网络变更即全局重启造成 WAN 路由中断；修复保持不变文件，仅物理网口绑定变化保留必要重启，真实 DNS/网络配置失败回退及管理试生效127.1s恢复通过。最终预检两轮182次HTTP全部成功、各3次DNS失败样本跨度0.499/0.478s，WAN PID及配置文件 inode、默认路由不变，原严格授权门短暂事务停启保留。最终实际 IPv4/IPv6 HTTP及双族DNS查询通过。
- `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 已验证原生 networkd ACD 回移正式纳入独立基础 DEB：不覆盖 Debian 原 daemon、unit 权限不变、按已安装 systemd/libsystemd-shared 精确版本与摘要选择，不 pin/hold/divert，离线仓库拒绝 ABI 缺失/不匹配。实际运行中冲突、重新获取、冷启动冲突三场景在冲突端持续在线时真实 DHCPDECLINE 并取得新地址（13.68/28.32/32.62s，后者含冷启动），双栈/HTTP/DNS恢复、持久事件及实际 executable 记录通过。管理员回退、模拟私有包版本失配实际官方 daemon 回退和回移恢复通过；未来实际 Debian 新版本更新及等效防冲突仍需再验，与 N3710 实际诱因 UNKNOWN 区分。最终包新 WAN2 角色激活、双 WAN 实际切换（IPv4/IPv6约24.4/24.45s）及回切（约63.54/66.62s）、严格出口拒绝回退、同接口静态/DHCP/真实 CHAP PPPoE 切换均通过。物理角色配置实际失败回退撤销候选口和路由、恢复原 WAN 通过。
- 最终独立开发预检 `0.23.0-base09-test8-preflight-closure3`，SHA256 `6823444128df5b1b815aa20f117319139e769bf4e9ac130d369a16fcf5a00026`，基于 `4a49ced2f29c41cee20b8004654391c4a58bc831` 的本轮工作树构建；1基础包+132 Debian 离线依赖校验、实际 apt 升级、全量 Go race（含现有菜单短标题断言修正）、最终八核心服务及双栈/DNS 实测通过。本轮未重新编译已验证 ACD 原生二进制（SHA256 `3934b3a9e1f140ae3370ccda6db046fb7894e360a145f58edde1864cb9e4e5e6`，对应此前签名官方源码和三份固定补丁）；新增源码构建及 release workflow 接入，未执行远端工作流。证据 `out/base09/test8-candidate-closure/` 与 [专项记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md) 最新小节。
- 下一正式候选准入复核：现有基础范围已确认准入阻断的 R05、R07、R09、R11 已具备独立定向回归证据；其余沿原 R01～R13 分类及既有证据，未发现新实际基础 P0/P1 阻断。建议申请锁定下一统一候选并从洁净提交重建 DEB/ISO、验证全新安装的匹配原生回移与版本及必要冒烟后重新执行双轨；当前开发预检与正式门禁分开。PaoPaoDNS 实际可选组件及延期功能仍依原阶段，未解决的历史实机故障根因保持 UNKNOWN。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定候选 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 不变，末次只读1566正常样本、26h13m00s，正常IPv4/IPv6/DNS，原计划注入已记录，72h尚未完成。`BASE-10：N3710 实机测试及长稳` 168h未通过；本轮独立来宾正常关机退出0、无OOM和容器重启；原正式容器仍运行。本轮无物理机操作，无新 ISO，不替换现有正式测试，无 dev 合入或生产发布。当前为本地 WIP 检查点，业务推送待授权，跨电脑接力未就绪。

## 2026-12-27 DNS 第二阶段独立开发预检

- `BASE-06：基础 DNS、上游切换及线路诊断` 用户已正式授权第二阶段。完成逐 LAN DHCP DNS 显示及自定义 IPv4 下发、IPv6 RDNSS、UDP/TCP/DoT/DoH 上游、活动上游组及主备、PaoPaoDNS 独立端点引用。公网查询入口直接进入 Unbound，dnsmasq 保留 DHCP、本地/显式分域与既有 ACL 语义；公网缓存集中于 Unbound，dnsdist 上游调度及独立入口权限边界保留。修复 dnsmasq 非53端口时默认 DHCP Option 6 未下发、TCP-only 后端健康检查实际使用 UDP、当前实例健康状态顺序错误。NexProxy 仍由自身 sing-box 配置文件独立引用 DNS。
- 独立预检版本 `0.23.0-base09-test8-dns-stage2-preflight5`，SHA256 `aeb678b341c81d6c5d2613d8992d31ce0b22707c040dec3cb1e1d7ddec78c46f`（基于 `95bccbad0386104c8c74f6fbc08a89fd333725b9` 的本轮工作树）。Go race、Web typecheck/Vite、实际浏览器保存与刷新、真实四协议流量、TLS主备、加密全失效拒绝明文、DNSSEC、R05实际TTL及 writer 失效撤权、分域/ACL、活动组缓存更新、多子网 DHCP 默认及自定义下发、IPv6 RDNSS/实际转发均有独立证据。分批预检及失败原样保留于 `out/base09/test8-dns-stage2/`，具体版本和证据见 [专项记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md)。
- 遗留：一次配置重应用后约11s DNS恢复窗口，需继续核查事务网络扰动；PaoPaoDNS 实际进程未安装，仅独立 DNS 端点契约实测；活动组为全局选择，并发按客户端组独立缓存及 DoQ 保留后续规划。N3710 现场 DNS 触发、test7 周期断流与整机卡死仍 UNKNOWN；原生 ACD 回移正式包集成、回退及安全更新契约未完成。下一正式候选准入尚未满足，不构建 ISO。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定制品继续运行，末次只读1263次正常采样、21h08m40s，原计划故障注入与回切完成，72h未完成。`BASE-10：N3710 实机测试及长稳` 168h未通过，未操作设备；所有开发预检均独立。当前工作本地 WIP 保存，业务推送待授权，跨机接力未就绪。

## 2026-12-27 实机 DNS 故障定向整改及独立预检

- `BASE-06：基础 DNS、上游切换及线路诊断` 用户原则认可后续 DNS 简化设计，明确 NexProxy 独立引用由其 sing-box 配置文件管理，本轮仅授权第一阶段现有故障定位与修复。实机日志证实凌晨 IPv4 正常而 DNS A 连续61次失败，单加密后端 DOWN/UP 各116次，具体现场触发 UNKNOWN。独立真实 DoT 夹具复现1.65s SOA健康查询延迟触发旧1s超时误判，而普通验证过的 TLS A查询仍正常。仅调整 DoT 检查超时2500ms、原生详细错误日志及新初始化同服务商加密备用1.0.0.1，旧配置保留；随包内部证据容量上限256MiB。新原架构预检 DEB `0.23.0-base09-test8-dns-health-preflight2` SHA256 `ae85cb6cac8cba4279823667d65d5381a7da109c8e3afcf9afcbb92e6659f1ed`，独立真实35次延迟查询、加密主备3.90s、全加密失效拒绝明文、同名5.06s恢复、回切、TLS身份拒绝、R05 TTL及撤权恢复全部通过。证据 `out/base09/test8-dns-health/` 与 [专项记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md) 最新小节。现场诱因未完全确定，保留 UNKNOWN；后续架构及 DHCP、DoH 等界面/业务改造需用户另行授权。
- `BASE-09：基础系统集成、安装制品及隔离长稳` test8 正式固定候选继续独立运行，末次只读状态1070正常样本、17h54m57s，原故障注入和回切均已记录，72h未完成。`BASE-10：N3710 实机测试及长稳` 现场监测附件已审阅，IPv4冲突解除后742次 IPv4 正常，DNS确有失败，约8h25m LAN 空载未复现整机卡死，168h总体门禁未满足。原有 ACD 回移制品正式集成仍待验证。
- 本轮预检及专项证据以本地 WIP 保存，未获业务源码推送授权，跨电脑接力未就绪。不构建新 ISO、不替换现有测试、不操作 N3710/J4125、不合入 dev。

## 2026-12-27 原生 DHCP 地址冲突自动恢复预检及实机 DNS 新异常

- `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 已核实 Debian Stable 官方签名仓库仍为 systemd 257.13-1~deb13u1。回移上游 ACD pending 修复、DECLINE 报文修复，并针对已证实的拒绝后仍请求旧地址问题做 RFC 2131 最小重试适配；独立编译及上游 DHCP 测试通过。首次冷启动获取、运行中冲突、WAN 重新获租三组真实预检均在原冲突端持续占用时自动取得其他地址，客户端 IPv4/IPv6 HTTP 与 DNS 回归、持久冲突/租约恢复事件记录通过（冷启动 IPv6 单独补验）。开发预检原生二进制 SHA256 `3934b3a9e1f140ae3370ccda6db046fb7894e360a145f58edde1864cb9e4e5e6`；回移及本地适配详见 `packaging/deb/systemd-acd/`。正式候选离线包集成、回退和安全更新契约待验证；优先采用将来含等效修复的 Debian 官方 Stable 包，不构建新 ISO。
- `BASE-10：N3710 实机测试及长稳` 用户新反馈：空载（无 LAN 下游设备）约9小时未复现整机卡死，昨夜 DNS 突然无法解析、早上自动恢复。具体故障时间和原因 UNKNOWN，待用户提供 `test8-dns-night.log` 与 `test8-observation.tar.gz`。继续分析 DNS 入口、上游、WAN 独立探测与服务事件；保留既定严格加密出站策略。test7 周期断流因果仍 UNKNOWN；正式168h未通过。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 现有 test8 固定 ISO 与运行对象保持不变，下一候选不提前锁定。详细记录见 [专项证据](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md) 最新小节。当前变更为本地 WIP，未推送；跨电脑接力未就绪。

## test8 实机 IPv4 地址冲突及原生防护定向整改（2026-12-26）

- `BASE-10：N3710 实机测试及长稳` 用户全新安装固定 test8，IPv4 持续断流；WAN DHCP IP 10.10.10.108 与华硕 RT-AX58U AP 共用，Windows WLAN 邻居表两不同 MAC、交叉抓包及用户更换 AP 地址后恢复验证冲突因果。爱快当前租约绑定 NexVia MAC 正确，两设备此前均自动获取 IP；具体地址重复分配、旧租约保留或 AP 固件因素仍 UNKNOWN。内外监测已启动用于故障取证，正式168h未启动/未通过。
- `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 本轮经用户授权在开发源码启用 systemd-networkd 原生 `[DHCPv4] SendDecline=yes`，内部观测增加 DHCP 动态地址变化、原生冲突/租约事件独立持久记录。未更改严格出站和 PD；独立 Debian KVM 真实运行、首次获取冲突测试暴露 networkd 257.13-1~deb13u1 原生恢复缺陷，不能宣告通过。冲突撤销后原地址和实际双栈/DNS 自动恢复，脚本证据完整。下一正式候选仍受此项阻断，待用户决定官方稳定版修复回移或受控组件更新方案，不构建 ISO。本轮仅建立本地 WIP 接力提交，未获本轮新业务源码推送授权，跨电脑接力未就绪。
- test7 完整历史日志中 10.10.10.108 DHCP 获取记录11条、DoT down/up 各633条，未有当时的冲突 MAC/ARP 或 DHCPDECLINE 直接证据。可能同源，原约9分钟触发及历史整机卡死根因仍 UNKNOWN。保留原 test7 和 test8 固定制品与所有记录。
- `BASE-09：基础系统集成、安装制品及隔离长稳` test8正式虚拟机保持独立运行，不中断。实际独立预检证据及阻断详见 [单 WAN 周期性断流整改记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md) 最新小节。


## test8 固定候选与独立长稳接力（2026-12-26）

2026-12-26 用户授权锁定 test8。固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`，版本 `0.23.0-base09-test8`，ISO SHA256 `59f8e469d9d08c84287886220fb3ac3eacfdc58b09eaefa6fc2616527dc3b181`，基础 DEB SHA256 `eb3e6241e6087d371cbae93e911e04fc4a75a55b1444efd51e0f0e08c231be22`。洁净源码、离线依赖、Go race 与 Web typecheck/Vite 通过。UEFI/Legacy 离线安装、磁盘取消/确认及未选盘摘要、UEFI 实际控制台/HTTPS/浏览器/SSH、实际 DHCP/双栈/PD/DNS 联合切换和故障恢复、严格代理拒绝、两种持久化监测模式均完成定向冒烟。默认内核参数，journald 持久化及禁止整机休眠验证通过。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 新 test8 正式72h 于 2026-12-26 19:51:28 CST 开始，独立 Docker 无外网 QEMU/KVM 容器 `nexvia-base09-test8-uefi-runtime`，Windows 独立保活 PID 4872，首采样正常，8 核心服务 active。结果待72h结束，禁止拼接时长或自动重启。
- `BASE-10：N3710 实机测试及长稳` 用户手动全新安装同一统一测试 ISO，按实际隔离拓扑启动随包内部监测及 Windows 外部监测后正式计时168h。实机尚未开始；历史整机卡死与约9分钟周期断流触发原因 UNKNOWN，test7 原始隔离 PASS/实机 FAIL 保留。实机外部真实拓扑监测、硬件空载复现仍待验证。不得提前合入 dev 或生产部署。
- 制品与证据详见 [双轨准备记录](reviews/BASE09_LONGSTABLE_RETEST_2026_12_22.md) 最新 test8 小节。本提交仅更新状态与证据索引，固定制品源码 SHA 不变。


## N3710 历史故障观测补齐接力（2026-12-26）

- `BASE-10：N3710 实机测试及长稳` test7 实机 FAIL，完整历史日志已审阅（原附件 test7-prev-boot.log、test7-prev-kernel.log、test7-timers.log）。末次 LAN 断开后仍有6h33m日志，末条 06:29:56；DoT down/up 各633条，故障间隔中位9m03s，故障时长中位1m46s。两类故障根因 UNKNOWN。
- 复用内外现有监测脚本，补齐主动/绑定 WAN 探测、实际双栈规则路由与 PD/RPF、DNS 授权门、租约元数据、资源压力与 FD、链路变化及持久化内核/服务事件；formal 60秒/168h，idle 300秒/48h无主动流量；Windows 10秒 LAN、约30秒网络。随基础 DEB 交付手动启动脚本而不自动启用。具体启动与结果路径见 [双轨准备记录](reviews/BASE09_LONGSTABLE_RETEST_2026_12_22.md)。记录保留、容量上限，不重启掩盖故障。未操作实机、未构建 ISO。下一步待用户确认，正式双轨门禁不变。 Bash/打包语法及 PowerShell 5.1 解析通过；无外网 Debian 容器双模式受控烟测退出143、各1次采样、主动 DNS 失败明确记录而 idle 未发主动流量，实际内核/网络状态读取及日志落盘验证通过（systemd/journal 为测试夹具）。N3710 真机、Windows 实际拓扑及最终制品待验，开发证据 out/base09/test8-observation-preflight/。


## R05 域名关联整改与下一候选准入接力（2026-12-26）

- `BASE-09：基础系统集成、安装制品及隔离长稳` / `BASE-10：N3710 实机测试及长稳`：用户已批准 dnsdist 客户端入口与上游独立调度，保留 dnsmasq、Unbound、DNSSEC、原生 PD、零 NAT66 及严格出站。实际独立 KVM 已验证按 LAN/客户端/TTL 关联、共享 IP 冲突、TTL=0、正常 TTL 到期/缓存更新、实际 nft 规则/流量、严格 WAN、真实 DoT/DNSSEC、RDNSS、ACL 优先、内部端口/WAN DNS 保护、关联故障基础 DNS 恢复。发现真实 DNS 启动失败回退会不必要重启 API，已修复；实际 HTTP400/旧版本及 DNS 恢复，管理失联独立看门狗 125.8s 回退，真实浏览器流程及授权门状态通过。详细 R01～R13 分类见 [AUD_REV_REMEDIATION_TRACKER](AUD_REV_REMEDIATION_TRACKER.md)。
- 最新独立开发预检 `0.23.0-base09-test8-r05-closure` DEB SHA256 `15e8633d354649ddb4122cc2a560dc4d634679107d53a35d40d25d4ebfd353f1`，日志 `out/base09/test8-r05-closure/`、`out/base09/test8-r05-repro/`。Go 定向 race、Web typecheck/Vite 已通过。待授权固定洁净候选、构建新正式测试 ISO/DEB、安装冒烟后双轨重新开始；旧 test7 72h PASS、N3710 168h UNKNOWN、原始记录均保留。建议下一正式候选准入审批，未宣告基础阶段通过。
- 本轮仅操作独立复制的 Debian 磁盘，不更改仍保留的正式测试对象。起始 HEAD/远端任务分支 `70886a92a6d42b7f32aa366f4b1953e6f1d84bba`、远端 dev `441e1e1b4c26baefed9350e6e294e19753bd2f6f`，已实际核对。接力源码以本轮本地提交及 Git 实际状态为准，未获新源码推送明确授权，跨设备同步尚未就绪。不构建正式 ISO、不操作物理设备、不合入 dev。



## 下一正式候选前必要整改接力（2026-12-25）

- 用户确认 `BASE-09：基础系统集成、安装制品及隔离长稳` test7隔离72h PASS，暂停新ISO及新双轨，同源同ISO双轨门禁不变。`BASE-10：N3710 实机测试及长稳` 已知9分钟周期断流诱因与当前168h有效时长 UNKNOWN。
- 本轮修复 ACL ICMP/IPv6协议匹配、管理443/22授权门禁、IPv6原生同端口入站校验、IPv6域限制/连接数、PD无前缀LAN默认RA撤销、重复子网ID、静态及DNS参数校验、外部DNS防绕过、域规则优先级、限时ACL原生超时与时间不可信保守处理；实际状态展示及对象组输入改正。独立KVM真实回归详见 [R01～R13整改裁决](AUD_REV_REMEDIATION_TRACKER.md)；最后开发预检 DEB `0.23.0-base09-test8-base-closure2` SHA256 `5d7338f687a47d6f2c0d61dc3e6f2ab032ec2406403d8affeab7ca963e172d11`。全部证据保留 `out/base09/test8-security-repro/`，真实浏览器复验确认 ACL 对象组持久化、IPv6 转发关闭状态及延期说明。未使用或中断现有 test7 或其他任务容量预检实例。
- 准入 NOT READY：R05 实际返回TTL=0而全局地址集合保留数分钟，仍不能正确表达客户端关联、共享IP及生命周期；已修正自定义路径优先级，继续保留该实际缺口，不以禁用必要功能宣告通过。待确认 DNS 组件/关联方案，原双轨及完整后续验收不降低。

## 当前测试接力（2026-12-25）

- DOC-MERGE-01 13份权威文档已提交并推送 `158c21b0e5fb06503b7abdcdc695e5be91a41d91`，本机/远端核对一致；保留本地未跟踪 Zone.Identifier。REF正式收口。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test7 的72小时隔离正式子项 **PASS**：72h00m20s、4301次正常采样、0异常、15次租约文件更新、3轮故障切换及回切、Boot ID一致，summary和JSONL end一致、exit=0。12:23只读核查容器仍运行，正式监测已结束。核对 ISO/DEB SHA256 与原固定记录一致。详见 [72小时裁决](reviews/BASE09_LONGSTABLE_RETEST_2026_12_22.md)。
- `BASE-10：N3710 实机测试及长稳` test7 原有现场断流证据保留，168小时有效连续时长和最终结果 UNKNOWN，缺内外部监测记录及候选身份复核。test8 定向预检保留，下一固定候选尚未构建 ISO。R06/R07/R11按原验收契约保留追踪；发现独立容量预检容器正在运行且无明确结果记录，本轮不接管。双轨未收口，dev 未合并。等待用户提供实机证据及确认下一固定候选制品和验收安排。

## 当前文档接力：DOC-MERGE-01（NexVia 正式项目文档合并与参考审查收口）

用户接受REF-04及限制，正式结束REF系列，本轮仅获项目文档合并授权。分支 feature/base-09-system-integration、HEAD 75af1d812c5d01bbe1c00e92f11c7b626a05610e（同历史审查WIP），初始无已跟踪或暂存修改，原未跟踪 docs/ikuaiOS 4.0.zip:Zone.Identifier 保留。原排除规则有效。test7固定589d7bb0d2939ebf49dfb6299f2df61a880b63c1；test8定向预检见下方历史证据，当前最终测试结果UNKNOWN，未操作测试环境。

13份权威文档修改：DECISIONS、PRODUCT_REQUIREMENTS、ARCHITECTURE、UI_SPECIFICATION、FEATURE_MAP、UI_ALIGNMENT_MATRIX、FEATURE_GAP_MATRIX、IMPLEMENTATION_ACCEPTANCE_CONTRACT、AUD_REV_REMEDIATION_TRACKER、PRF_REMEDIATION_PLAN、IMPL_REV_AUDIT、CURRENT_PLAN、HANDOFF。方案B四区段12模块、S01～05及M01～05、原UPG/OPS完整继承；91/40/18/66及L1～6原样保留，56条F索引不替换原91；13风险未核销，承接/验收关闭条件明确。A～H未来规划标签、独立新增功能/任务0。F35/F49/F08.2延期，F41三类重启及F47.1 WOL仍保留规划。

继续 BASE-09：基础系统集成、安装制品及隔离长稳 与 BASE-10：N3710 实机测试及长稳 原BASE-D11双轨，不改范围及门禁。独立参考资料 ~/projects/nexvia-reference/REF-01 至 REF-04（含REF-02A），本轮报告 ~/projects/nexvia-reference/DOC-MERGE-01/。未暂存、提交或推送，跨电脑接力就绪：否；待用户审阅、另行授权。设计与业务实施、测试/设备、ISO及发布授权独立。下方原制品及测试接力原样保留，文档合并不代表通过。


## 当前接力（2026-12-23）

- `BASE-10：N3710 实机测试及长稳` IPv6 专项：用户确认将必要定向修复纳入 test8，原生 PD、零 NAT66、严格出站及原 test7 双轨长稳安排保持。新增实机证据确认当前 WAN 有 SLAAC/IA_NA、RA 默认路由但无 PD Prefixes，LAN 现场配置未启用 RA，普通 IPv6 公网路由不可达、指定 WAN 接口查询正常；爱快是否实际拒绝 IA_PD 仍 UNKNOWN。已实现本机无 PD 的 local-only lookup、唯一 IPv6 提供端（含 IPv4-only 备用）探测误判保护、状态读取短暂失败保留已授权的有限寿命/持续失败关闭授权、真实 WAN/PD/LAN 状态展示。详见 [IPv6-PD 定向整改记录](reviews/BASE10_IPV6_PD_REMEDIATION_2026_12_23.md)。候选仍为 WIP；不开发无 PD 级联 Relay/NDP Proxy、不操作 N3710、不修改运行中的 test7 来宾。

- 独立 KVM 预检实测：无 PD/NoPrefixAvail 时本机 IPv6 和 LAN IPv4 成功、LAN IPv6 拒绝；仅 IA_PD + WAN 链路本地地址、单 `/64`、唯一 IPv6 WAN ICMP 故障期间实际双栈业务保留、真实断链与 IPv4-only 备用及恢复、原生 DHCPv6 Renew 和同 WAN 前缀切换（旧源授权撤销）、短暂和持续读错误及恢复、真实 Web IPv6 状态通过。最终双 WAN 双栈/DNS 切换25.17秒、回切68.82秒，错误 IPv6 源地址和严格指定/代理拒绝通过，10个定向运行子项退出0。最终预检 DEB `0.23.0-base09-test8-ipv6-final` SHA256 `5435981b1177e567d5061a681899f83ac11ce67bac3c6e6068a65ceb0d5a1b45`，最终 adapter/domain race 与新增定向单测通过。原始本机日志及夹具 `out/base09/test8-ipv6-repro/`、`out/base09/test8-ipv6-final/`，未构建固定 test8 ISO。

- `BASE-10：N3710 实机测试及长稳` 用户报告 test7 每约9分钟公网断流1～2分钟，LAN 网关正常、无此前整机卡死现象；现场普通 IPv4 公网路由 unreachable、绑定 WAN 路由存在、协议196 goto、反向路径过滤增长，抓包公网回复到达。已获授权仅定向整改、独立真实回归及新候选方案，继续原 test7 长稳、不操作 N3710。历史 RC1 未出现此类断流为用户现场观察，实际源码 SHA UNKNOWN。详见 [单 WAN 周期性断流整改记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md)。

- 本轮单 WAN 真实基线复现：仅丢网关 ICMP，test7 约30.91s 主动跳过默认路由，真实 HTTP 断流，绑定公网型 ICMP 3个请求/3个回复、来宾0接收、反向路径丢弃 +3。修复 test8-preflight 真实网关与显式公网探测失败均保持普通流量和 RPF 不增，严格指定阻断，物理模拟断链由 networkd 撤路由且恢复成功。双 WAN 双栈/DNS 联合切换20.15s/回切67.73s，全 IPv4 故障拒绝及备用恢复64.59s、IPv6 独立、严格代理拒绝通过。定向 race 通过；原 test7 长稳原样继续（最后只读 1951 正常采样、无异常、Boot ID 不变），N3710 未操作。候选建议 `0.23.0-base09-test8`，源码 WIP 提交待用户决定后续固定 ISO、自验和重新起算；本轮未构建新 ISO，9分钟初始触发 UNKNOWN。

## 此前接力（2026-12-22）

- `BASE-09：基础系统集成、安装制品及隔离长稳` test5 正式裁决 **FAIL**。2026-12-19 10:08:02 至 2026-12-21 12:45:10 CST，有效 50h37m08s，3012 正常采样、DHCP 租约文件 10 次更新、11 次 DNS 异常、两次故障切换未在 120 秒内通过，解除后首次正常采样分别 364.1s/667.3s，boot ID 不变，资源总体平稳。容器 12:45:43 退出 0、无 OOM；QEMU 收到 SIGTERM，宿主 systemd journal 证实 Docker daemon 同时进入停止流程且 WSL 实例随后关机。触发 WSL 关机的来源 UNKNOWN（Windows 本次启动时间为 12-19 09:43:12）。原始 `out/base09/test5-uefi/longstable.jsonl` 等证据保留，未生成最终退出文件。
- 用户确认 BASE-D11，允许定向修复及真实回归后，锁定同一源码和 ISO 并行 72h 隔离虚拟机、168h N3710 隔离实机。两轨均通过才收口，实机由用户操作，不提前合入 dev。当前为 WIP。历史 N3710 卡死根因及旧版安装 SHA UNKNOWN。

- 定向预检证据与实机操作见 [双轨准备记录](reviews/BASE09_LONGSTABLE_RETEST_2026_12_22.md)。复制来宾实际修复 DNS 备用源路由、双线路全断反向路径探测恢复，原始 120/180 秒门限联合切换、短抖动、严格线路/代理、双线全断恢复、持久 journal 均有真实回归证据。固定候选尚待构建、全新安装冒烟及正式 72h 启动。

- 固定候选 `0.23.0-base09-test7`，源码 `589d7bb0d2939ebf49dfb6299f2df61a880b63c1` 已推送，未合入 dev（`441e1e1b4c26baefed9350e6e294e19753bd2f6f`）；三 Go 二进制 `vcs.modified=false`。ISO `out/base09/test7/nexvia-base-0.23.0-base09-test7-amd64.iso` SHA256 `5b5b49514b3d1de7d7aab7673f2ba0f8f493c2916d4ed6bfc345d80db97e5b89`，基础 DEB SHA256 `e89e11721fb0b41cead0b304703a4a5e9db1401398c1ad4e7adc51f84410a503`。新制品 UEFI/Legacy 实际离线安装、未选盘保护、中文本地绑定、默认 SSH 关闭、真实浏览器初始化及刷新、DHCP/IPv4/DNS 冒烟通过。UEFI 联合双栈/DNS 定向切换 19.30s、回切 64.35s，独立 DNS 主故障备用 8.64s、全断拒绝、备用恢复 4.08s、主恢复 6.10s；原生 IPv6 源前缀匹配；严格代理拒绝；正常重启及 `journalctl -b -1` 通过，五组重启后真实双栈及 DNS 通过。Legacy 正常关机退出0；保留测试证据。
- 正式 72h `BASE-09：基础系统集成、安装制品及隔离长稳` 已从 2026-12-22 12:13:29 CST（UTC 04:13:29）重新完整起算，最早有效结束 2026-12-25 12:13:29 CST；来宾 boot ID `fa376813-0e0d-4d18-9471-424cacf4c748`，容器 `nexvia-base09-test7-uefi-runtime`，ISO 固定、正常 12h DHCP 租约、6h/30h/54h 实际联合故障切换/回切。独立 Docker exec 监测、Windows `wsl.exe` 持有客户端（已核验独立 PowerShell PID 8328，12:13:48 CST 启动；QEMU 与监测均在运行，首两次正常采样通过），Windows 证据 `C:\Users\Wx\AppData\Local\NexVia-base09-test7-20261222`，本机原始 `out/base09/test7-uefi/longstable.jsonl`、最终 `longstable-summary.json`、`longstable.exit`（仅监测结束时生成；宿主中断另查 Windows result.txt / keeper-events.log）。不执行 AI 轮询，用户重新开启会话后核验。
- `BASE-10：N3710 实机测试及长稳` 168h 手动安装及计时待用户执行，同 test7 ISO，详细步骤与内外脚本见 [双轨准备记录](reviews/BASE09_LONGSTABLE_RETEST_2026_12_22.md)。外部监测真实硬件路径仍待用，监测脚本两次隔离内部采样 86ms/56ms；WSL 保活烟测正常退出0及受控中断退出3。两轨尚未通过，跨机源码可接力，ISO、磁盘、运行证据只在本机。

## 此前接力（2026-12-19，历史记录）


- 长稳正式起算：`BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test5 ISO SHA256 `052de7fa30e4b774a7dd121232ee2d629b8675bad713f45fe09e1d48149b4085`、源码 `878805cb96a77641a94248bd9af5df2f59c69197`，2026-12-19 10:08:02 CST（UTC 02:08:02）从原 ISO 安装的隔离 UEFI 来宾开始正式 259200 秒连续运行。启动前恢复 provider netns 路由器标记，12 组 IPv4/IPv6/DNS 实际请求均通过且未见默认路由删除；首次正式采样六服务 active、双栈及 DNS 正常，来宾 boot ID `486ee560-39d9-4a48-b050-4fb079609dc4`。运行容器 `nexvia-base09-test5-uefi-runtime`，监测脚本与原始 JSONL `out/base09/test5-uefi/{longstable.py,longstable.jsonl,longstable-run.log}`，退出码文件 `longstable.exit` 仅在结束时生成。正常 DHCP 12h、PD 12h valid；每 60s 监测，6h/30h/54h 独立提供端实际故障验证和回切；保持固定源码、固定来宾及隔离网络，不重启替代运行。前期预热失败另存，不计入正式时长。最早有效结束 2026-12-22 10:08:02 CST，实际须同时满足单调时钟与墙钟 72h、boot ID 无变化、无非预期失败/采样长间隔、真实租约更新及故障恢复。容器和日志仅存在本机，前一会话容器曾异常退出 255，若再次退出，必须如实记录实际时长并重新起算，不得假称通过。


- 2026-12-19 WIP test5 最终安装和联动证据：`BASE-09：基础系统集成、安装制品及隔离长稳` 同一测试 ISO 的 Legacy/UEFI 离线双盘选盘、取消再确认、第二盘 SHA256 不变、安装退出 0，两个安装盘实际启动、浏览器初始化/登录/刷新、默认 SSH 关闭通过。四项安装菜单截图与 test4 SHA256 相同，文字完整显示。实际 test5 UEFI 浏览器基础页面导航、对象新增编辑保存取消删除、备份创建下载解密校验、暂不可用的严格代理选项显示及后端两项策略拒绝且版本不变均通过；Legacy 实际上传同一 age 文件、root 恢复 WAN 重绑、LAN 客户端真实新出口、浏览器试生效密码确认及管理失联自动恢复 131.5 秒退出 0；公钥与密码 SSH 登录、WAN 拒绝、TOTP 启用后仅密码拒绝、实际验证码及一次恢复码登录、重放拒绝、可信本地账号恢复、只读审计浏览器权限通过。test5 主来宾实际 DHCP、双 WAN/严格及非严格线路切换回切、PPPoE CHAP、静态 WAN、双 PD 原生源地址匹配主备切换回切、DNS 上游主备恢复、DNSSEC 好签名 AD/坏签名 SERVFAIL（初始探针扩展统计断言失败，独立真实查询证实，测试信任锚已清理）、ACL/NAT/端口映射/回流/光猫管理、VLAN trunk DHCP、隔离及 dnsmasq SIGKILL 重启和重新获租、一级分流 CN/非严格代理回退、静态路由到实际备用出口通过。证据位于 `out/base09/test5-{uefi,legacy}/`。上一会话两个运行容器异常退出 255，恢复隔离容器并继续用原安装盘，实际双栈、六项核心服务及持久配置恢复。正式 72 小时尚未完成；第一次长稳预热检测到 IPv6 间歇失联，最初 RA 生命周期（12 秒）更换为正常 180 秒、15–30 秒通告后仍有自发切换；隔离提供端转发关闭导致邻居通告缺失 router 标识，实际捕获有效 RA 后默认路由删除。仅在独立 provider1/provider2 netns 开启 IPv6 转发，容器主网络转发仍 0，抓包确认 NA router 标记恢复并观察持续流量。保留失败样本于 `out/base09/test5-uefi/longstable-preflight/`，确认正常再完整起算。仍须完成 72 小时并核查租约、资源增长、连续性和实际故障及恢复；若环境退出，保留记录且不得累计中断时长冒充连续运行。


- 2026-12-19 WIP 新候选制品：`BASE-09：基础系统集成、安装制品及隔离长稳` 源码 `878805cb96a77641a94248bd9af5df2f59c69197`，已推送独立任务分支。基础 DEB `out/base09/test5/release/nexvia-base_0.23.0-base09-test5_amd64.deb` SHA256 `09ee81e0ab242f95ebf1045e25107d66f307e3872385cf04a8652d95db9bb0b0`，测试 ISO `out/base09/test5/nexvia-base-0.23.0-base09-test5-amd64.iso` SHA256 `052de7fa30e4b774a7dd121232ee2d629b8675bad713f45fe09e1d48149b4085`，官方 Debian 13.8 netinst + 132 依赖，repo manifest 对应同 SHA。新 test5 双引导真实安装进行中（`nexvia-base09-test5-{uefi,legacy}`，磁盘及日志 `out/base09/test5-{uefi,legacy}`）。
- test4 原主来宾定向实测新增子项：ACL 空对象/顺序、真实 NAT 豁免源地址、端口映射及回流、WAN 绕过映射拒绝、光猫管理 HTTP、双 VLAN trunk 隔离 DHCP、dnsmasq SIGKILL 真实重启及客户端重绑、QEMU 硬件复位后原配置与 IPv4 数据面恢复，均退出 0，证据 `out/base09/final-uefi/{policy,vlan,post-reset-http}.log`。旧来宾已请求正常关机。不能把 test4 证据替代新候选受影响验收；DNSSEC 真实好/坏签名已准备独立 BIND 测试夹具，尚未执行；72 小时正式长稳尚未起算。


- WIP 缺陷修复：`BASE-09：基础系统集成、安装制品及隔离长稳` test4 主来宾实际双 DHCP WAN 主备、严格线路失败不回落、非严格回落、回切、DNS 主备故障恢复、真实 PPPoE CHAP 与 LAN HTTP、静态 WAN、恢复 DHCP、运营商 DHCPv6-PD/RA 原生 IPv6 HTTP 源地址与上游观测一致全部通过；日志 `out/base09/final-uefi/{network,ppp,static,pd}.log`（初次 PPP 探针受测试容器 tty 限制，使用独立 /dev/ppp 内核模式提供端后真实通过，`pppd-kernel-provider.log` 记录 CHAP）。Legacy 浏览器实际试生效确认新增 LAN2。管理失联自动恢复初次失败：120 秒后救援进程已恢复 LAN 与持久入口文件，但 HTTPS 进程仍监听试生效地址；修复恢复时同步向 systemd 提交异步重启，独立短命救援进程退出不再丢失任务；一次性来宾替换修复救援程序复验实际 122.8 秒恢复并退出 0（`rollback-fixed.log`）。原 test4 在无代理时实际错误接受 POL-05 本机/安装更新 strict_proxy，来宾本机可直接访问 WAN；暂禁尚无执行适配的两个严格代理选项并于域配置验证拒绝，保留明确直连与基础一级分流既有能力。旧版曾错误存储的严格策略需要明确迁移，不能宣称已具备严格代理运行能力；测试中已显式撤销错误配置。定向 Go race、TypeScript 与 Vite 通过，下一步构建新候选 ISO 并重验受影响的安装、严格策略和管理回退。未开始正式 72 小时长稳，其他网络/故障子项待验收。


- 同一 test4 ISO 的实际 Legacy、UEFI KVM 离线安装均退出 0，均实际拒绝后重新确认擦盘，未选第二盘 SHA256 完全一致；证据 `out/base09/final-{legacy,uefi}/install.log`。两个安装盘均启动至真实控制台并绑定 LAN1/WAN1，通过 Chromium 初始化、登录及 LAN DHCP、真实隔离 WAN HTTP，默认 SSH 端口关闭。最终 UEFI 主来宾浏览器实际完成 IP 对象新增、编辑、保存刷新持久化、取消和删除；加密备份创建、下载及解密校验；Legacy 独立来宾浏览器上传同一 age 文件并验证成功。Legacy 实际 Web 启用维护 SSH、公钥登录成功，Debian 13.8 内核 6.12.117、PID1 systemd、基础服务开机自启运行、仅 nexvia-base，无可选组件。通过该来宾可信 root 恢复入口异机恢复，WAN1 从 enp0s3 重新绑定 enp0s4，见 `out/base09/final-legacy/restore.log`；实际 LAN 客户端访问 10.92.0.1 成功。浏览器操作日志 `out/base09/final-uefi/browser/actions.log`、`out/base09/final-legacy/browser/{ssh,upload}.log`。两个最终来宾保留隔离运行（容器 `nexvia-base09-{legacy,uefi}-runtime`）。DNS 上游实际成功解析、完整网络与故障回退、72 小时长稳尚未完成，仍为 WIP。


- WIP 更新：`BASE-09：基础系统集成、安装制品及隔离长稳` 当前候选源码 `cb147f2dd73cdfc7e1a932f5c41c70b0d000edc0`。加密备份下载及上传校验已实现，定向 Go race、TypeScript 和 Vite 构建通过；DEB 以 `c8d6c0a` 构建，SHA256 `88cae46d083ee341fec49b11cff5bc93ea4593fc6f61e83a5a702f5827c9dc56`。最新测试 ISO `out/base09/candidate/nexvia-base-0.23.0-base09-test4-amd64.iso` SHA256 `2f2aedefbc541f7e512c82908d5527b5f80062a3e67963c955a33e3912cbe379`，对应 ISO 源码 `cb147f2`，仅相对 DEB 源码缩短安装菜单标签。Legacy（640×480）及 UEFI（800×600）真实 KVM 启动截图确认四项 NexVia 菜单均完整显示：`out/base09/final-legacy/menu.png`、`out/base09/final-uefi/menu.png`。两台独立双盘安装来宾均实际选择 /dev/vda，先拒绝擦盘再明确确认，安装仍在运行。独立先前测试 ISO 来宾已实际启动 NexVia 可信控制台，完成 LAN/WAN 绑定及 Chromium HTTPS 初次初始化、会话刷新；后续真实登录、逐页操作、最终 ISO 安装后网络联动、故障与异机恢复、连续 72 小时隔离长稳仍待实证。测试容器使用独立网络，日志与可写磁盘保存在 `out/base09/`，不可将前置结果当作最终候选验收。

- 用户已确认前八项成果，授权 `BASE-09：基础系统集成、安装制品及隔离长稳`。远端起点 `441e1e1b4c26baefed9350e6e294e19753bd2f6f` 已核实，独立分支 `feature/base-09-system-integration`。Debian 13.8.0 amd64 netinst 官方 CD 签名 `DF9B9C49EAA9298432589D76DA87E80D6294BE9B` 和 SHA256 `3770c7a54890f7574a68a8b402e553806a81d6bccfb379554caad3a9a857931e` 通过；基础 DEB 定向 race/构建通过，下载 132 个签名 APT 依赖包。首个测试 ISO 实际 Legacy 串口菜单进入安装器，但原菜单使用 curses 前端而非文本，UEFI 选择过早；两台一次性来宾已停止。WIP 修正串口菜单显式文本前端，后续新建隔离空盘继续实际双引导验收。未执行任何物理设备、正式 RC2 或连续长稳，未达到本任务验收门槛。

- 用户已确认基础制品与事务恢复成果，授权从 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 连续执行至 `BASE-08：SSH、本地维护、备份及恢复`，各任务验收后按顺序合入及同步。起始 dev 已核实为 `5f5d91281badcfeeb102a7a00c709c77ccc3c52c`，本轮最终任务分支为 `feature/base-08-maint-recovery`，验收后按授权合入 dev。
- `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 已完成本任务的隔离 Debian 定向验收，用户确认采用单活 PD 主备方案。干净源码候选 `eddd836255de48a60c13a34b049bf49b759a69c2`，正式基础 DEB `nexvia-base_0.23.0-base03_amd64.deb` SHA256 `9f5eb9828da7b07a012eb8c486e431ccdc8728500ed67d1cb0f3fb5a7eafd994`。定向 Go race 及基础制品构建退出 0。
- 两个独立 KVM Debian 13.8 来宾：只读基础镜像、独立 overlay、Docker `--network none`、受限容器内 SSH。真实标准内核 `6.12.117+deb13-amd64` 双 PPPoE CHAP、独立会话和路由表、IPv4 上游故障切换、严格来源拒绝备用、非严格来源实际回退、回切以及双会话 IPv6CP、DHCPv6-PD、LAN 原生 IPv6 通信全部通过。真实 cloud 内核 `6.12.121+deb13-cloud-amd64` 通过单 PD 真实转发与分族故障恢复、双 PD 独立 /56（`2001:db8:330::/56` 与 `2001:db8:440::/56`）、故障时 LAN /64 前缀重新通告及旧前缀首选寿命为零、原生源地址 HTTP 与错误源报文上游零计数、主线故障期间 nexvia-ctl 和 systemd-networkd 真实重启恢复备用、主线稳定后的自动回切、静态 IPv4 NAT 及停用 PD 后旧 IPv6 选路撤销。两份最终探针退出 0，均正常关机并清理。日志为本机忽略目录 `out/base03/ppp-clean-final.log` 与 `out/base03/pd-clean-final.log`，探针 [base_wan](../packaging/deb/probes/base_wan/)。前期 WIP 探针暴露的 iproute2 规则协议过滤与 RA nexthop JSON 差异已用实际内核行为修正。
- 当前开发范围通过的证据为上述定向 L4 子项。静态 IPv6 配置及高级独立地址族用户策略、所有终端操作系统、真实运营商/实机、全系统集成和长稳仍待所属完整验收，历史问题不得自动关闭。已快进合入及原子推送，远端 dev 与 feature/base-03-wan 均复核为 `10bb7ea56bf899f2827409d3666551aa739130ca`。当前任务 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性`，独立分支 `feature/base-04-lan` 从该提交建立。
- `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 干净源码候选 `0d91b5f30339966479a5c273126b4b3417fc977d`，基础 DEB SHA256 `30cafadc29cd48d8ec5be09f41ffeb1e50219d43597ee53a233ef679671f3ab7`。定向 Go race、构建及完整 Debian 13.8 KVM LAN 探针均退出 0，来宾正常关机清理。实测修正 Access 无标签端口未加入逻辑 LAN、Trunk 和混合端口隔离，未配置标签/Access 标签拒绝、同桥通信及跨 LAN 隔离。保留 networkd 原生 VLAN 设备与桥接，nftables 防止残余标签经原生桥接，networkctl 删除已移除的虚拟网口。dnsmasq 负责真实租约及每网段默认网关，实测静态租约、真实 T1 续租、链路抖动、networkd 重启、dnsmasq 强制终止后恢复、按 LAN DHCP 开关及 MAC 拒绝、排除池仅分配可用地址、扩展网段网关与删除 VLAN 后无残留。日志 `out/base04/clean-final.log`，探针 [base_lan](../packaging/deb/probes/base_lan/)。清除旧客户端租约避免缓存误判的补充复验 `out/base04/clean-final-freshlease.log` 已退出 0 并清理来宾；代码候选及制品未变化。AUD-FIELD-001 现场根因仍为 UNKNOWN，待独立实机及长稳。用户新增长期原生及开源组件优先原则已纳入 AGENTS 和 DEVELOPMENT。已合入并推送 dev 和任务分支，远端均核实为 `a96ab2543d703d2f79b0a2641dad8d03a9c5186b`。当前任务 `BASE-05：一级分流、对象、防火墙及 NAT`。

- `BASE-05：一级分流、对象、防火墙及 NAT` 干净源码候选 `07258a55dd54f03d8e18f9e34611191ecd812319`，基础 DEB SHA256 `90999a709c3c8bedca6a7cc2affccea30ae9147c1284da61ae5459d15eef243e`。真实 Debian 基线发现 WAN 绕过 DNAT 可直连内网服务。以实际 WAN 会话地址集合、nftables 连接跟踪和精确回流范围修正，保留内核原生 NAT。Go 定向 race 与制品构建通过，独立 Debian 13.8 KVM 实际 HTTP 流量验证 DHCP、自动 NAT、ACL 顺序、空对象、NAT 豁免、静态及 DHCP WAN 转发与回流、拒绝直接 WAN 绕过 DNAT 及误映射 LAN 管理地址，OBJ-08 实际内核双栈集合导入、非法默认路由拒绝及回退。补充同制品独立来宾复验一级分流启用、CN 库命中及非 CN 自定义代理路径在无可选组件时均实际直连。日志 `out/base05/candidate.log`、`out/base05/fallback.log`，探针 [base_policy](../packaging/deb/probes/base_policy/)。实际代理交接、全部 IPv6 防火墙变体与实机长稳待后续验收。远端 dev 和任务分支均核对为 `3903d42a382a7a4b6684748e568115b7ad628dd1`。当前任务 `BASE-06：基础 DNS、上游切换及线路诊断`。

- `BASE-06：基础 DNS、上游切换及线路诊断` 干净候选 `17b10a88af94c5aeed4054ebf36dc8b07f303cc9`，基础 DEB SHA256 `010b3532819d9a361da3d10f165fb89d22a33bab2f521415bf2866ff13342a0e`。原基线实际十次不同 DNS 查询中 4 次命中备用且主线正常；早期保留地址测试夹具被实际 dnsmasq 重绑定保护拒绝，已改用仅作隔离 DNS 答案的地址。保留 dnsmasq/Unbound/dnsdist，令 dnsdist 原生 firstAvailable、健康检查、DoT 证书验证负责上游，Unbound 保留缓存/可选 DNSSEC，dnsmasq 负责 LAN DHCP、本地及入口解析。新增 Debian bind9-dnsutils 作为诊断客户端；真实响应码区分 NXDOMAIN、NODATA 等，线路诊断读取内核实际策略出口与配置 DNS。定向 Go race、DEB 构建和最终隔离 Debian 13.8 KVM 探针退出 0。两个真实上游从正常到进程停止、备用、主用回切，A/AAAA/CNAME 本地解析、私有域零外泄、外部回环重绑定拒绝，实际网关设备/地址与 DNS 成功、外网离线明确警告；真实临时 CA 验证 DoT、停机不明文降级、本地记录持续正常、错误 SNI/证书名称拒绝及恢复全部通过。日志 `out/base06/line-final.log`、`out/base06-baseline/rebind-safe.log`，探针 [base_dns](../packaging/deb/probes/base_dns/)，来宾正常关机清理。DNSSEC 完整签名链、全分域/设备策略、外部运营商与长稳待相应验收。已合入并推送，远端 dev 与任务分支核对为 `c3b728678aeb4a9d77a08842136cc0f8dfc20b81`。当前任务 `BASE-07：Web 日常使用、基础权限及凭据安全`。

- `BASE-07：Web 日常使用、基础权限及凭据安全` 干净候选 `5fa3ef3d9a8cb9b8813a737dc0371f8253a6327c`，基础 DEB SHA256 `3ef8e9b00b61340c12997f207ec6316875d11bb80192ac7eb33e23a4d052ece6`。原隔离 Debian 基线实测会话列表泄漏 CSRF、已设置 TOTP 后仅密码登录及恢复码重复登录；候选使用既有认证模型修正确认启用、登录强制第二因素、恢复码随机 128bit 并只存哈希、会话引用及主动撤销、最后可用管理员保护、用户变更与吊销的 SQLite 事务及持久空闲时间，旧未确认 TOTP 需重新绑定，旧无空闲记录会话升级后重新登录。Go 定向 race、Vue TypeScript、Vite 构建（大 chunk 警告）、洁净 DEB 及实际 Debian HTTPS 探针均退出 0。真实 LAN 经证书验证，Cookie 标志、伪造转发头拒绝、CSRF、三角色操作权限、管理范围限制、配置秘密遮蔽与保留、重复账号及最后可用管理员保护、跨账号会话撤销拒绝、管理员撤销、密码修改/禁用/退出后拒绝原会话、TOTP 确认和登录、恢复码单次使用及 API 重启后持久、SQLite 0600 全部通过。日志 `out/base07/candidate.log`，探针 [base_web](../packaging/deb/probes/base_web/)，来宾正常关机清理。浏览器逐页交互及实机验收尚未实际执行。已合入并推送，远端 dev 和任务分支核实为 `4cb54de36db8c98ad22b82ebbd126401b4933325`。当前任务 `BASE-08：SSH、本地维护、备份及恢复`。

- `BASE-08：SSH、本地维护、备份及恢复` 干净候选 `32e70eaa9e417abc17b17bca45a1f70c099e179b`，基础 DEB SHA256 `5712a4ccf3bd732a26b8b1972b0d06e5cc6ece2b9c35abc9b8a475f356b12c3a`。隔离 Debian 基线实测无效 OpenSSH 公钥被接受，公钥可登录但密码认证配置后实际密码登录拒绝。候选复用 OpenSSH 和既有 Go SSH 公钥解析，优先级正确的 drop-in、实际有效配置预检、root 管理公钥文件、独立维护账户及管理 LAN 端口保护；保护已验证 last-good / SQLite 一致备份并复用 age 与配置事务，高风险备份恢复须可信 root 本地入口。定向 Go race、Vue 类型检查与 Vite 构建（大 chunk 警告）、正式基础 DEB 及最终 Debian 13.8 KVM 探针全部退出 0。实测公钥结构不合法及非维护账号拒绝、密码换行注入拒绝、公钥与密码独立登录、WAN 端口拒绝、sshd 真实配置预检故障仍能使用旧公钥、停用无服务且保留配置公钥、加密备份校验/错误口令/真实还原/损坏拒绝、非 root 高风险本地标志拒绝、root 高风险恢复、真实损坏 DNS 配置经独立 last-good 恢复、Web 本地密码重置与旧会话吊销。最终日志 `out/base08/final-qmp.log`（来宾退出 0、QMP ACPI 正常关机、overlay 与容器清理），探针 [base_maintenance](../packaging/deb/probes/base_maintenance/)。首次复验账号测试启动时序失败，补充复验产品探针全绿但管理连接收尾断开，最终通过独立 QMP 完整复验。
- 本地可信恢复入口：将基础 `.age` 备份置于 `/var/lib/nexvia/backups/`，在受信任 root 控制台用 `nexvia-rescue -mode restore-backup -execute -backup-file <文件名> -passphrase-file <0600口令文件>`，可附 `-nic-map-file <JSON映射文件>`；须运行 nexvia-ctl。Web 账号重置须先 `systemctl stop nexvia-api`，用 `nexvia-rescue -mode reset-web-account -execute -username <账号> -passphrase-file <0600新密码文件>`，再 `systemctl start nexvia-api`，旧会话、TOTP 和恢复码均撤销，重新登录及绑定。原有独立 `emergency-restore` 与 `boot-reconcile` 保留。
- 用户授权的基础六任务已完成阶段性隔离 Debian 定向验收。当前未进行干净整系统安装与隔离长稳、物理机、生产网络、完整 DNSSEC/高级源策略、真实可选代理、浏览器逐页交互、跨来宾异机备份往返及 Web 备份文件下载/上传等完整产品验收；历史未关闭问题仍保留。`BASE-09：基础系统集成、安装制品及隔离长稳` 和 `BASE-10：N3710 实机测试及长稳` 未获本轮授权，停止等待用户评价。

- 由 Codex 执行 `BASE-01：基础功能收口、可选组件隔离、独立基础制品`，分支 `feature/base-01-router-foundation`，起点为远端 dev `57878c38e520a263e6f592795124d9de0e1fb757`。正式基础制品及独立运行冒烟已通过，本检查点不预记远端合入结果。
- 基础制品验证：CI 同构的三个 Go 核心二进制与 Vite SPA，通过 `NEXVIA_BASE_VER=0.23.0-base01 NEXVIA_PREBUILT_BIN_DIR=<核心二进制目录> bash packaging/deb/build_debs.sh <输出目录> base` 生成唯一基础 DEB，退出 0，SHA256 `957448e481532318b885af80664f280f1887b5b5c7e9196d45af3f5ae640f74d`。`dpkg-deb -f/-c` 确认无可选运行依赖与二进制。前端 typecheck/build、API 与配置渲染/一级分流等定向 Go race 和文档门禁通过。
- 隔离 KVM Debian 13.8（`6.12.121+deb13-cloud-amd64`）：唯一实例、只读基础盘、独立 overlay、无宿主端口映射、SSH 校验主机身份。39 个依赖包经 Debian 签名索引与 SHA256 验证，离线 `apt-get install` 退出 0。七项基础服务 active。首次初始化及 HTTPS 通过；四项危险 HTTP 请求和两个可选同源路径返回 403，控制端 UDS 也拒绝对应请求。LAN 10.10.10.182/24 获得实际 DHCP 租约，解析 nexvia.home.arpa 为 10.10.10.1，WAN 通过 DHCP 获得 10.90.0.100/24，LAN 经 NAT 请求隔离 WAN 服务得到 200，WAN 服务观测源地址为 10.90.0.100。来宾正常关机。
- 首次安包曾暴露 nftables 未启动和 DNS 依赖沿用 Debian 初始监听。已调整首装顺序并从新 overlay 重测。未声称验收真实 PPPoE/PD、多 WAN、扩展服务、长稳或物理机。
- `BASE-01：基础功能收口、可选组件隔离、独立基础制品` 已快进合入并原子推送。任务分支及远端 dev 均核对为 `e17050f038224f99ef2ecce83de22abdd96d129f`。
- 在 `feature/base-02-config-recovery` 完成 `BASE-02：配置事务、试生效、持久化及失败回退` 的自验。分支从已同步 dev 创建。基线 T5 按历史候选中非空目录的确定性故障注入在真实 SQLite 重现，原 `go test -race -tags audit_repro -run '^TestT5IndependentConfirmationWriteFailure$' -v ./tests/audit_repro` 退出 1，错误为 `persist last_good failed`，SQLite 2、last-good 1、pending=true。
- 新路径用 SQLite 作为持久提交点；last-good 与 Linux 的变更受 `config-commit.json` 保护。普通提交、试生效确认、备份还原共用持久恢复逻辑。恢复在 Linux、SQLite、last-good 收敛后清理标记。若底层失败，修改请求明确返回 `config_recovery_required`，原地排除故障后用本机控制台运行 `sudo nexvia-rescue -mode boot-reconcile -apply-system`，或通过已有认证的维护回退处理；不要手动删日志和标记。手动应急模式仍由显式退出后再恢复。无历史配置的首次安装可在排除故障后从本地入口重试同一份初始化配置。
- 新版本证据绑定洁净源码提交 `01dac0edb4241900cd9ffc9f20873fb367dcdcd4`。Go `go test -race -count=1 -v ./internal/tx` 和 API、控制端、救援、适配器、存储、IP 库定向测试退出 0。正式基础构建目标退出 0，基础 DEB SHA256 为 `cce77d20d96c2f7c41e5b5b70319a47f1438517dca811ab19cb65fdafc234e3a`。真实来宾运行 Debian 13.8、内核 `6.12.121+deb13-cloud-amd64`。离线安装与基础路由回归退出 0。
- 事务测试通过正式控制端 UDS 和独立 LAN 客户端读回实际 IP、DNS 与 HTTPS。普通提交推进至第 2 代，试生效期间 SQLite/last-good 保持第 2 代，拒绝普通提交和错代确认。正常确认到第 3 代。真实 watchdog 超时和主动取消回到第 3 代。SQLite 写入触发器故障及真实 Linux 服务启动故障均返回失败并恢复原代。T5 的非空目录拒绝 last-good rename 时，SQLite 保持第 3 代，保留双标记与管理可用性。排障并重启服务后 last-good 重建为第 3 代，双标记清除。真实进程 SIGKILL 后重新启动，收敛到第 3 代，失败候选 DNS 不可解析，LAN 管理可用。
- 已登记 [来宾事务探针](../packaging/deb/verify_base_config_debian.py)，运行形态为在新建、隔离、已初始化为第 1 代的 Debian KVM 来宾内，通过 root UDS 执行探针（入口 `sudo python3 verify_base_config_debian.py --disposable-debian-kvm`）。验证包含普通应用、试生效、真 SQLite 故障、真 last-good 文件故障、真 Linux 服务故障、服务重启和进程终止。未测试物理断电、完整异机备份恢复、OBJ-08 实际库存基线或长期运行。
- 当前硬件、正式 ISO、生产仍受原独立授权边界。
- 历史 `FIX-00：整改治理及真实集成环境` 候选 `2be7c5f6e9240780c72ba4563f9400f2bf8ec2e9` 独立复核为 REVIEW_FAILED，保留原分支且未合入。其 Debian 隔离试验经验可按需复用。
- 第二轮报告以 `57878c38e520a263e6f592795124d9de0e1fb757` 为基线，原始问题完整关闭为 0/18。早期回归结果与后续独立裁决分别保留。基线与状态见 [整改追踪](AUD_REV_REMEDIATION_TRACKER.md)。

## 历史接力记录

## 1. 基线与连续整改成果汇总

- **原始独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`（归档原文未改：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)，SHA256 `bf732f3d...`）。
- **连续整改已合入并推送 `origin/dev` 的阶段提交**：
  - `AUD-R00：审查基线及验收治理` → `61220ef`
  - `AUD-R01：安全信任与权限整改` → `e2df0dc`
  - `AUD-R02：核心事务与恢复机制` → `564c436`
  - `AUD-R03：基础网络、DNS 与 LAN DHCP 稳定性` → `4e67d9c`
  - `AUD-R04：NexProxy 完整业务与转发状态机` → `c778756`
  - `AUD-R05：应用平台及独立交付` → `e3b7771`
  - `AUD-R06：NexVia 系统升级与工程收口` → `9ae4af4`
  - `AUD-R07：全系统集成及独立复审关口收口` → 见 `dev` 最新提交
- **统一追踪矩阵与复审材料包**：
  - [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md)
  - [AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md](reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md)

## 2. 本轮实测结果与诚实成熟度边界

- **全量回归通过**：`go test -race -count=1 ./...`（20/20 包）、`TestHostDriverRealDebianDEB`（真实 `dpkg -i`/`dpkg -r`）、`TestProductUpgraderRealDebianCrossVersionE2E`（真实 `dpkg` 跨版本升级与回退）、`vue-tsc` + `vite build` + `build:nexproxy`（零外部 CDN）、`scripts/check_docs.py` 与 `packaging/tests/test_gate_assertions.sh` 全绿。
- **诚实边界（不虚标）**：
  - 18 项原始审查问题全部完成源码整改与正负回归，**但均须经独立第三方复核后方可正式关闭**。
  - `AUD-FIELD-001`（N3710 长跑 LAN DHCP 异常）已完成防御性加固（`bind-dynamic`/`dhcp-authoritative`/租约路径），但**现场根因仍为 `UNKNOWN`**，待用户回传 N3710 只读日志并完成 `D103` 72h/168h 稳定性验收。
  - 4 项环境绑定证据缺口（`EVID-APP-01-DOCKERD`、`EVID-NP-SINGBOX-L4`、`EVID-INST-01/02-FULL`、`L5-N3710-01/02`）保持诚实未关闭。

## 3. 当时的下一步与人工验收关口（历史记录）

1. **独立第三方交叉复审**：请将最新 `origin/dev` 及 [AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md](reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md) 交由独立审查端（Codex）复核全部 18 项整改项与 `AUD-FIELD-002`。
2. **N3710 现场只读取证（非阻断）**：可在 N3710 本地控制台执行 [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md) §4.3 Part A 只读命令回传 `AUD-FIELD-001` 历史日志。
3. **新版 RC2 ISO 与物理机授权**：须待独立交叉复审 PASS 后，由用户明确授权再启动 RC2 ISO 构建、离线 KVM 验收及后续 N3710 L5 物理机验收。

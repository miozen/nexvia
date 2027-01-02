# Nexvia — CURRENT_PLAN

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
## 2026-12-31 NexProxy R4（系统维护 3 页签重构、冗余视图清理与内置浏览器全链路复验）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **R4（`系统维护与全量预览复验`）**，全套模板驱动架构 **R1～R4** 收口完成：
  - **系统维护 3 页签**（`MaintenanceView.vue`、`LogsMaintenanceView.vue`、`CoreUpdateView.vue`、`NotifyScheduleView.vue`）：
    - `运行日志`：内置「`sing-box` 内核日志」与「`NexProxy` 服务日志」双路脱敏自适应满屏日志框，顶部集成运行健康摘要条、「健康检查」及「查看生效配置（`active.json`）」只读弹窗；
    - `内核更新`：`sing-box` 版本与 `.prev` 回滚状态、可编辑官方/自定义更新源与离线二进制上传（升级前自动备份、自检失败自动回滚 + 手动一键回滚）；
    - `通知设置`：资源定时调度与 Telegram/Webhook 通知。
  - **零技术债清理**：删除 5 个已废弃过渡视图（`CoreTunView.vue`、`NodesView.vue`、`ProfilesView.vue`、`SelectorsView.vue`、`DiagnosticsView.vue`）；`grep -rni "omnia" web/src/modules/nexproxy/ internal/nexproxy/` 实证零残留。
- **验证**：
  - Go `-race`（16/16 包 PASS，OpenAPI 双向零差集 **212/212**）；
  - Web `npm run typecheck && npm run build`（1739 modules）PASS；
  - 隔离预览容器 `nexvia-nexproxy-preview`（`http://127.0.0.1:18080/`）内置浏览器全链路巡检：4 入口全部正常渲染、26/26 登录后 `/api/` 请求零报错、「一键生成并应用」实测返回 `200 applied:true` 并成功生成 `active.json`，25 项模板声明 `.srs` 规则集全部自动识别。

## 2026-12-31 NexProxy R3（配置管理 4 页签重构）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **R3（`配置管理 4 页签重构`）**：
  - **配置模板**（`TemplateView.vue`）：`main-profile.json` 远程模板源（URL/严格出站/同步）与模板编辑器（格式化、结构校验、备份回滚、恢复内置 1.15 默认模板、自动显示已识别规则集数量），统一承载 TUN、代理 DNS 与分流规则。
  - **订阅管理**（`SubscriptionsView.vue` + `MatrixAndSnapshotPanel.vue`）：整合订阅源 CRUD、区域分组与倍率过滤策略（`/api/v1/nexproxy/matrix`）及节点快照检索表。
  - **规则集**（`RuleSetsView.vue`）：彻底切换为模板驱动清单（`/api/v1/nexproxy/rulesets/inventory`），自动解析 `main-profile.json` 全部 25 项 `.srs` 规则集就绪/缺失状态，支持一键补齐全部缺失与本地化策略（`auto`/`local`/`remote`）。
  - **面板设置**（`PanelSettingsView.vue`）：纯净 Clash API / sing-box API / Dashboard 设置（彻底去除 TUN 表单）。
- 验证：Web `npm run typecheck && npm run build`（1739 modules）PASS。

## 2026-12-31 NexProxy R2（四入口菜单收敛、运行概览与代理面板重构）完成（独立分支 WIP，固定 test9 双轨继续）

- 按用户确认的默认 `sing-box 1.15` 权威模板与四字对称 4 入口菜单，完成 **R2（`运行概览与代理面板重构`）**：
  - **权威默认模板与数组规则集本地化**（`internal/nexproxy/profile/profile.go`、`internal/nexproxy/generator/compiler.go`）：写入用户指定的 `main-profile.json` 默认模板（含 `PaoPao-DNS`、`tun-in` `1.15` 堆栈、`🍭 手动选择`、完整 `x_rule` 分流组与 25 项数组 `rule_set` 声明），编译器完整支持数组形式 `rule_set` 自动本地化与空 `selector` 安全兜底。
  - **四字对称 4 入口菜单收敛**（`web/src/core/nav.ts`、`NexProxyMount.vue`、`NexProxyShell.vue`、`standalone_main.ts`）：收敛为 **`运行概览`** / **`代理面板`** / **`配置管理`** / **`系统维护`**，支持从概览资源卡直接跳转对应子页签。
  - **运行概览与代理面板**（`ProxyOverviewView.vue`、`ProxyPanelView.vue`）：恢复原版「运行控制」（统一纯文本风格无突兀符号：`单步工具` + `一键生成并应用`，展开 6 键：`生成配置` / `语法检查` / `应用配置` / `重启服务` / `停止服务` / `回滚配置`）、3 格配置资源速览、按客户端/出站/策略组聚合连接统计与多目标延迟测试；代理面板实现双列卡片切节点与单节点/整组/全部实时测速。
- 验证：Go `-race`（`profile`、`generator`、`omnia`、`cmd/nexvia-api`）全 PASS；Web `typecheck`/`vite build`（1733 modules）PASS。

## 2026-12-31 NexProxy R1（模板驱动后端引擎重构与内核升级回滚）完成（独立分支 WIP，固定 test9 双轨继续）

- 按用户确认回归原版「**以 `main-profile.json` 模板为驱动**」业务架构，完成 **R1（`模板驱动后端引擎重构`）**，零技术债清理表单拼装逻辑：
  - **权威模板管理**（`internal/nexproxy/profile/profile.go`、`profile_test.go`）：接管 `main-profile.json`（含 `sing-box 1.15` 官方 TUN、代理 DNS、分流槽位与 `rule_set` 声明），支持结构校验、远程模板同步（严格出站隔离）、模板备份回滚、恢复默认及自动提取模板声明的 `.srs` 规则集清单。
  - **模板注入编译器与四阶段原子生效**（`internal/nexproxy/generator/compiler.go`、`compiler_test.go`）：从 `main-profile.json` 出发，原样保留模板 TUN/DNS/路由框架，按区域关键词矩阵 + 倍率过滤（`rate_filter`）+ 禁用词生成地区 `urltest` 组与手选组、按 `x_rule` 注入选择器并剥离 `x_*` 字段、按策略本地化 `.srs` 规则集、注入控制面板配置；实现完整「生成配置 → 语法检查 → 应用配置（失败自动回滚 `last_good.json`）→ 回滚配置 / 一键生成并应用」四阶段控制。
  - **`sing-box` 内核升级与失败自动回滚**（`internal/nexproxy/coremgr/coremgr.go`、`coremgr_test.go`）：移除全部 TUN 表单字段，聚焦 `sing-box` 更新源、面板设置及二进制升级（升级前自动备份 `.prev`、执行 `version`/`check` 自检、校验失败自动回滚、支持手动一键回滚）。
  - **模板规则集清单与双路运行日志**（`internal/nexproxy/ruleset/manager.go`、`internal/nexproxy/diagnostics/diag.go`、`internal/omnia/daemon.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：支持自动识别模板所需规则集就绪/缺失状态与一键补齐同步；日志拆分为「`sing-box` 内核日志」与「`NexProxy` 服务日志」双路脱敏采集（OpenAPI 双向零差集 **212/212**）。
- 验证：`go build -buildvcs=false ./cmd/...` 全部 5 二进制编译通过；`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（16/16 包 PASS）。

## 2026-12-31 NexProxy F10（独立 DEB 交付准备、全仓回归与去历史命名收口）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F10（`独立 DEB 交付与隔离 Debian 实测收口`）** 软件交付验证与残留清理：
  - **去历史命名零残留审计**：将 `ProxyOverviewView.vue` 的核心控制接口切换为纯 `/api/v1/nexproxy/core/control`（OpenAPI 双向零差集 **193/193**），并将 `diagnostics/diag.go` 的日志单元名清理为 `nexproxy-sing-box` / `nexproxy`；经 `grep -rni omnia web/src/modules/nexproxy/ internal/nexproxy/` 实证零残留。
  - **全仓二进制构建与竞态回归**：离线 `golang:1.26-bookworm` 下 `go build -buildvcs=false ./cmd/...` 全部 5 个二进制（`nexproxy`、`nexvia-api`、`nexvia-ctl`、`nexvia-omnia`、`nexvia-rescue`）编译通过；全仓 **31/31** Go 包 `go test -race -count=1 ./cmd/... ./internal/...` 全部 PASS；前端 `npm run typecheck && npm run build`（1703 modules）PASS。
  - **诚实边界声明**：F1～F10 软件功能闭环（L3）已全部就绪并推送至独立分支；独立 `nexproxy.deb` 隔离 Debian 13 KVM 实装 + 真实 `sing-box` TUN / `D56` 故障注入实测（L4）及 N3710/J4125 实机验收（L5/L6）尚未执行，待用户明确授权后启动。

## 2026-12-31 NexProxy F9（PRO-10：通知与定时调度）完成并移除旧壳回退（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F9（`PRO-10：通知与定时调度`）** 前后端闭环，全量 9 个 NexProxy 业务页面全部切换为独立模块化视图并彻底移除 `NexProxyShell.vue` 中的历史回退壳：
  - **资源定时调度与严格出站通知子包**（`internal/nexproxy/scheduler/scheduler.go`、`scheduler_test.go`）：对齐上游 `scheduler.uc` / `notify.uc`，实现订阅刷新与规则集同步按小时调度、开机补执行、变更自动原子应用及单任务互斥防重入；实现 Telegram Bot（`***CONFIGURED***` 掩码、`__CLEAR__` 清除、错误日志自动脱敏 Token）与 Webhook 通知、60s 告警去重及严格出站隔离（`strict_proxy` 不可用零泄漏直连）。
  - **API 与独立视图**（`internal/omnia/daemon.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`、`web/src/modules/nexproxy/views/NotifyScheduleView.vue`、`NexProxyShell.vue`）：新增 `/api/v1/nexproxy/schedule{,/run}` 与 `/api/v1/nexproxy/notify{,/test}`（OpenAPI 双向零差集 **192/192**）。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（15/15 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。

## 2026-12-31 NexProxy F8（PRO-09：面板、实时连接与诊断）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F8（`PRO-09：面板、实时连接与诊断`）** 前后端闭环：
  - **诊断与连通性子包**（`internal/nexproxy/diagnostics/diag.go`、`diag_test.go`）：对齐上游 `connectivity.uc` / `diagnostics.uc`，实现 TUN 与控制面就绪检查（D56 分层故障定位：`proxy_stopped` / `clash_api_unreachable` / `tun_not_ready`）、多目标并发连通性探测（代理走严格出站零降级 + 直连走基础 WAN）及 ANSI 清理与敏感凭据自动脱敏日志采集（本地日志或 Debian `journalctl`）。
  - **API 与独立视图**（`internal/omnia/daemon.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`、`web/src/modules/nexproxy/views/DiagnosticsView.vue`、`NexProxyShell.vue`）：新增 `/api/v1/nexproxy/diagnostics/{overview,connections,connections/close,probe,logs}`（OpenAPI 双向零差集 **188/188**），前端提供「就绪诊断与连通性」「实时连接（支持单条/全量断开）」「运行日志（自适应满屏高度脱敏日志框）」3 页签。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（14/14 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。

## 2026-12-31 NexProxy F7（PRO-06/PRO-08：代理内部 DNS 并入 Profile 原生 sing-box 配置）完成（独立分支 WIP，固定 test9 双轨继续）

- 按用户确认（方案 B，对齐原版行为），移除冗余独立 `PRO-08：代理内部 DNS` 菜单与独立表单页，将代理内部 DNS 统一归口至 **PRO-06（`Profile 管理`）** 的 `sing-box` 原生配置中：
  - **编译器原生 `dns` 段覆盖**（`internal/nexproxy/generator/compiler.go`、`compiler_test.go`）：`DNSConfig` 支持 `raw_dns_json`，留空使用默认生成，填写标准 `sing-box` `dns` JSON（如直接引用本机 `PaoPaoDNS` `127.0.0.1:5353`）时校验语法并原样嵌入编译产物；
  - **前端精简整合**（`web/src/core/nav.ts`、`web/src/modules/nexproxy/views/ProfilesView.vue`、`NexProxyShell.vue`、`NexProxyMount.vue`、`standalone_main.ts`）：移除独立 `PRO-08` 侧栏项与 `ProxyDnsView.vue`，在 `ProfilesView.vue` 内提供「sing-box DNS 配置段（可选覆盖）」直编卡片。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（13/13 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。

## 2026-12-31 NexProxy F6（PRO-07：规则集管理与同步）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F6（`PRO-07：规则集管理与同步`）** 前后端闭环：
  - **规则集管理器与严格出站同步**（`internal/nexproxy/ruleset/manager.go`、`manager_test.go`）：预置可编辑 SagerNet 官方 `.srs` 规则集（`geosite-cn`、`geoip-cn`、`geosite-category-ads-all`），支持自定义 URL、镜像加速前缀、路由动作（`direct` / `proxy` / `reject`）与严格出站策略（`direct_wan` / `strict_proxy` 零泄漏直连）；同步采用临时文件原子落盘，失败时自动保留旧本地缓存；`CompileRefs()` 自动向 F5 配置编译器注入启用规则集（优先使用本地已同步 `.srs`）。
  - **API 与独立视图**（`internal/omnia/daemon.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`、`web/src/modules/nexproxy/views/RuleSetsView.vue`、`NexProxyShell.vue`）：新增 `/api/v1/nexproxy/rulesets{,/delete,/sync}`（OpenAPI 双向零差集 **182/182**），前端提供规则集清单、单条同步状态与 SHA256/大小展示以及新增/编辑抽屉。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（13/13 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。

## 2026-12-31 NexProxy F5（PRO-06：Profile 与 sing-box 配置生成器）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F5（`PRO-06：Profile 与 sing-box 配置生成器`）** 前后端闭环：
  - **纯函数编译器与原子生效引擎**（`internal/nexproxy/generator/compiler.go`、`compiler_test.go`）：无 IO 纯函数 `Compile` 汇总全部节点快照、自动地区组、用户策略组、规则集、代理内部 DNS（含一键 `PaoPaoDNS` 与 FakeIP）及 TUN/Clash API 控制面生成标准 `sing-box` JSON；`Manager` 实现 `candidate.json` → `sing-box check` → 原子备份 `last_good.json` → 替换 `active.json` 及一键回退。
  - **API 与独立视图**（`internal/omnia/daemon.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`、`web/src/modules/nexproxy/views/ProfilesView.vue`）：新增 `/api/v1/nexproxy/profile/{status,compile,apply,rollback}`（OpenAPI 双向零差集 **179/179**），前端提供编译校验预览、原子生效与回退操作。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（12/12 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。

## 2026-12-31 NexProxy F4（PRO-05：策略组与动态选择器）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F4（`PRO-05：策略组与动态选择器`）** 前后端闭环：
  - **动态选择器与地区分组引擎**（`internal/nexproxy/selector/manager.go`、`manager_test.go`）：对齐上游 `profile_selectors.uc` / `generator_groups.uc`，自动将节点按地区归类为 `urltest` 地区组并识别未归类节点；支持用户自定义 `selector`/`urltest` 策略组（地区组、包含/排除正则、手工成员、可选直连与测速容差），独立持久化于 `selectors.json`。
  - **API 与实时切节点**（`internal/omnia/daemon.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：新增 `/api/v1/nexproxy/selectors{,/delete,/switch}`（OpenAPI 双向零差集 **175/175**），控制面在线时实时拉取 `now` 当前节点并支持无重启实时切换。
  - **独立前端视图**（`web/src/modules/nexproxy/views/SelectorsView.vue`、`NexProxyShell.vue`）：展示策略组表（含在线实时节点切换下拉）、自动地区分组卡片及策略组编辑抽屉。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（11/11 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。

## 2026-12-31 NexProxy F3（PRO-04：节点管理与真实测速）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F3（`PRO-04：节点管理与真实测速`）** 前后端闭环：
  - **Clash API 控制面客户端**（`internal/nexproxy/controlplane/client.go`、`client_test.go`）：对齐原 `clash.uc` 行为，提供 `Version`、`ListProxies`、`SelectProxy`、`TestNodeDelay`（`GET /proxies/{name}/delay`）、`ListConnections`、`CloseConnection` 及离线态 `ProbeNodeTCP` 握手探测（明确区分 `clash_api` / `tcp_connect`，不伪造代理测速）。
  - **手工节点隔离存储与统一清单**（`internal/nexproxy/subscription/nodes.go`、`nodes_test.go`）：独立持久化 `manual_nodes.json`（与 `nodes_snapshot.json` 隔离，订阅刷新绝不覆盖手工节点），支持全协议手工 CRUD、快捷粘贴多条代理 URI 导入及合并排序；接入 `/api/v1/nexproxy/nodes{,/manual,/manual/import,/manual/delete,/probe}`（OpenAPI 双向零差集 **172/172**）。
  - **独立前端视图**（`web/src/modules/nexproxy/views/NodesView.vue`、`NexProxyShell.vue`）：提供名称/地址检索、协议与来源筛选、全协议手工节点编辑抽屉、链接导入弹窗及单节点/批量测速展示。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（10/10 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。下一步按单功能节奏进入 **F4（`PRO-05：策略组与动态选择器`）**。

## 2026-12-31 NexProxy F2（PRO-03：原生订阅转换引擎与订阅管理）完成（独立分支 WIP，固定 test9 双轨继续）

- 在独立分支 `feature/omnia-nexproxy-migration` 完成 **F2（`PRO-03：原生订阅转换引擎与订阅管理`）** 独立子包与前端视图闭环：
  - **纯函数原生转换引擎**（`internal/nexproxy/convert/`，零外部依赖）：自动嗅探 `sing-box JSON` / `Clash YAML` / `URI 列表` / `Base64 URI`，支持 Sub-Store 兼容 `VLESS`（Reality/WS/gRPC/HTTPUpgrade/flow）、`VMess`、`Trojan`、`Shadowsocks`、`Hysteria2`、`TUIC`、`AnyTLS` 解析归一化；实现 7 类有序算子流水线（正则过滤、协议筛选、正则重命名、地区国旗标注、快捷属性、去重重命名/删除、地区与名称排序）与 `Subscription-Userinfo` 流量/到期头解析及 `sing-box` 出站编译。
  - **订阅管理与严格出站**（`internal/nexproxy/subscription/`）：基于 `DomainStore` 独立存储 `subscriptions.json` 与 `nodes_snapshot.json`，经 `BuildIsolatedHTTPClient` 执行严格出站拉取（`strict_proxy` 不可用时零泄漏直连），任何拉取或转换异常均自动保留上一次有效节点快照；接入 `/api/v1/nexproxy/subscriptions{,/delete,/fetch,/preview}`（OpenAPI 双向零差集 **167/167**）。
  - **独立前端视图**（`web/src/modules/nexproxy/views/SubscriptionsView.vue`、`NexProxyShell.vue`）：提供订阅列表、流量/到期展示、新增/编辑抽屉（含严格出站与内置转换算子配置）及原文转换预览。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（9/9 包 PASS，含 `strict_proxy` 零泄漏与失败保旧快照实测）、Web `typecheck`/`vite build`（1703 modules）PASS。下一步按单功能节奏进入 **F3（`PRO-04：节点管理与真实测速`）**。

## 2026-12-31 NexProxy 内部模块化架构落地与 F1（PRO-01/02：概览、核心与 TUN 控制面）完成（独立分支 WIP，固定 test9 双轨继续）

- 已创建独立迁移分支 `feature/omnia-nexproxy-migration`（基于 `9373d16`，零干扰 `feature/base-09-system-integration` 与固定 `test9` 双轨），并实证核对本机只读上游 `/home/miozen/projects/Omnia` 与 `origin/dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）完全一致。
- **顶层架构与去历史命名**：编写 [NexProxy 内部模块化架构与逐步迁移方案](NEXPROXY_MIGRATION_ARCHITECTURE.md)，确立后端 `internal/nexproxy/` 4 层按域解耦架构与独立前端 `web/src/modules/nexproxy/` 模块化目录（去除历史命名痕迹），按 F1→F10 逐功能闭环迁移。
- **F1（`PRO-01/02：概览、核心与 TUN 控制面`）实施**：
  - 后端新建独立子包 `internal/nexproxy/storage`（按业务域独立文件与读写锁）、`internal/nexproxy/coremgr`（外置非硬编码 `sing-box` 更新源，默认 SagerNet 官方 Release API、支持稳定版推荐/测试版/离线与自定义覆盖/恢复默认，以及 TUN 与禁止 `0.0.0.0` 暴露的 Clash API 控制面设置）、`internal/nexproxy/supervisor`（实时进程运行时长/内存与 TUN 双栈探针）；新增 `/api/v1/nexproxy/core/{status,source,settings}`（OpenAPI 双向零差集 **163/163**）。
  - 前端新建 `web/src/modules/nexproxy/`（`NexProxyMount.vue`、`standalone_main.ts`、`NexProxyShell.vue`、`ProxyOverviewView.vue`、`CoreTunView.vue`），将 `web/src/App.vue` 与 `web/nexproxy.html` 切换至纯 `NexProxy` 入口；`PRO-01` 采用统一 4 格实时运行指标卡与启停/人工暂停控制，`PRO-02` 提供通道/外置更新源与 TUN/Clash API 控制面配置。
- 验证：`go test -race -count=1 ./internal/nexproxy/... ./internal/omnia/... ./cmd/nexvia-api`（7/7 包 PASS）、Web `typecheck`/`vite build`（1703 modules）PASS。下一步按单功能节奏进入 **F2（`PRO-03：原生订阅转换引擎与订阅管理`）**。

## 2026-12-31 EXT-03：DDNS（ddns-go）统一切换官方 Docker Compose 部署方式（WIP，固定 test9 双轨继续）

- 按用户确认将 `EXT-03：DDNS 动态域名` 从原生 DEB 统一切换为官方 Docker Compose（`jeessy/ddns-go:latest`），与 `PaoPaoDNS`、`Sub-Store` 共享同一套 Compose 安全校验、`PullImageWithOutbound` 严格出站拉取与回退模型（仅 `cloudflared` 保持原生 DEB）：
  - **后端与模板**（`internal/appplatform/ddns.go`、`compose.go`、`lifecycle.go`、`update_source.go`、`cmd/nexvia-ctl/main.go`）：新增 `RenderDDNSTemplate`（仅绑定 `127.0.0.1:9876` 与动态路由器管理 LAN IP `:9876`，严禁 `0.0.0.0`），接入 `BuiltinComposeTemplates`、`app_compose_templates` 动态渲染及 `docker inspect`/`docker logs` 脱敏采集。
  - **前端界面**（`web/src/core/DdnsPanel.vue`、`SoftwareCenterPanel.vue`）：`DDNS` 扩展页精简为 3 页签（`运行管理` / `运行日志` / `服务诊断`），底部「部署配置」直达组件管理中心并打开 `DDNS` 的统一 Compose 部署抽屉（含「立即检查并更新」与安全检查）。
- 验证：Go `-race`（`internal/appplatform`、`cmd/nexvia-api`）、Web `typecheck`/`vite build`（1703 modules）及内置浏览器实测联动全部 PASS。固定 test9 双轨与 test8 容器零干扰，未构建正式 ISO、未操作 N3710/J4125、未合入 `dev`。

## 2026-12-31 `app_upgrade` 真实后端执行器补齐与隔离 Debian 安装/升级/回退/卸载闭环验证（WIP，固定 test9 双轨继续）

- 补齐可选应用统一升级的真实后端执行器（不再是骨架）并优化组件管理中心部署抽屉体验：
  - **真实升级执行器**（`internal/appplatform/upgrade.go`、`host_driver.go`、`cmd/nexvia-ctl/main.go`）：
    - Compose 应用（`PaoPaoDNS`、`Sub-Store` 等）：解析 Compose 镜像引用 → 经 `PullImageWithOutbound` 按严格出站策略（`direct_wan` / `strict_proxy`，代理不可用时报错中止不降级）拉取镜像 tar → 留存回退快照并通过 `HostDriver.InstallOrUpgrade`（放行 `:latest` 等滚动标签同时维持运行期 `--pull=never`）校验重建；
    - 原生 DEB 应用（`cloudflared`、`DDNS` 等）：从外置 `/etc/nexvia/app_sources.json` 读取更新源，支持 `github_release`（调用 Release API 按通配符匹配资产并支持加速前缀）、`custom_url` 与系统 `apt` 源升级，严格按 `updater_outbound` 隔离下载、校验 SHA256 与架构、自动缓存旧包支持一键回退；
  - **前端优化**（`web/src/core/SoftwareCenterPanel.vue`）：在「部署配置」抽屉顶部卡片新增「立即检查并更新」按钮，修改更新源后可直接触发更新。
- **验证**（`internal/appplatform/upgrade_test.go`）：
  - Go `-race` 测试：`TestResolveGitHubReleaseAssetAndMirrorPrefix`、`TestUpgradeFromSourceStrictProxyFailClosed`（确认代理不可用时直连零泄漏）、`TestUpgradeFromSourceNativeDebSuccessAndRollbackOnFailure`、`internal/appplatform` 与 `cmd/nexvia-api`（OpenAPI 160/160）全部 PASS；
  - **隔离 Debian 真实 `dpkg` 闭环验证**（`NEXVIA_REAL_DEB_TEST=1`，独立 `--rm` Debian 容器内 `TestRealIsolatedDebianDebInstallUpgradeRollback`）：真实构建 `v1.0.0` / `v2.0.0` `.deb` → `dpkg -i` 安装 `v1.0.0` 并实测二进制输出 → 经外置 `app_sources.json` + 本地 HTTP Release API 调用 `UpgradeFromSource` 升级至 `v2.0.0` 并实测输出 → 调用 `RollbackApp` 回退至 `v1.0.0` 并实测输出 → `UninstallApp` 彻底卸载，全部 PASS；
  - Web `typecheck` / `vite build`（1703 modules）PASS。
- **边界保持**：`BASE-D08` 服务端默认写门禁继续保留，固定 `test9` 双轨与 `test8` 容器零干扰，未构建正式 ISO、未操作 N3710/J4125、未合入 `dev`。

## 2026-12-31 组件管理中心与扩展服务职责边界收口（WIP，固定 test9 双轨继续）

- 按用户确认的清晰边界完成 `SYS-03：组件管理中心` 与「应用服务 → 扩展服务」的前后端重构（菜单名保留「组件管理中心」，`NexProxy` 继续暂不实施）：
  - **组件管理中心（安装、部署配置与版本维护中心）**（`web/src/core/SoftwareCenterPanel.vue`）：已安装应用表新增「维护操作」列（`部署配置`、`更新`、`更多 ▾：版本回退 / 独立加密备份与恢复 / 卸载`），新增统一「部署配置」抽屉集中承载出站策略（运行/更新出站）、Compose YAML 安全检查与部署、原生应用非硬编码更新来源（官方默认 Release API + 可编辑覆盖/APT/离线 `.deb`）及 `DDNS` 监听参数，支持从任意扩展服务页底部一键直达对应应用的部署抽屉。
  - **扩展服务（纯运行管理与日常使用中心）**（`internal/appplatform/metrics.go`、`web/src/core/ExtensionAppShell.vue`、`PaoPaoDNSPanel.vue`、`SubStorePanel.vue`、`CloudflaredPanel.vue`、`DdnsPanel.vue`、`DynamicAppPanel.vue`）：统一运行概览区采用 4 格实时指标卡（运行状态/运行时间/CPU 占用/内存占用）+ 常驻「启动/停止/重启」+「开机自启」+ 精简业务页签（`运行管理` / `自定义`或`接口对照` / `运行日志` / `服务诊断`）+ 底部「部署配置 · 前往组件管理中心管理 ›」直达入口；彻底移除扩展页中重复的 Compose/更新源/更新/回退/备份/卸载入口。
- 验证：Go `-race`（`internal/appplatform`、`cmd/nexvia-api`）与 Web `typecheck`/`vite build`（1703 modules）全部 PASS；已同步部署至预览环境并核验双向联动。固定 test9 双轨与 test8 容器零干扰运行，未构建正式 ISO、未操作 N3710/J4125、未合入 `dev`。

## 2026-12-31 统一扩展应用公共底座与 EXT-02（cloudflared）/ EXT-03（DDNS）接入落地（WIP，固定 test9 双轨继续）

- 按用户确认方案完成「扩展服务统一公共底座」及四款扩展应用的统一 UI 规范与专业化改造（`NexProxy` 按指示暂不实施）：
  - **非硬编码更新源配置与统一升级接口**（`internal/appplatform/update_source.go`、`cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：新增外置可编辑更新源配置（`/etc/nexvia/app_sources.json`），默认预置官方上游发布地址（`cloudflare/cloudflared`、`jeessy2/ddns-go`），支持在界面或配置文件中切换 Release API、下载加速前缀、自定义直链、系统 APT 软件源或离线 `.deb` 升级，无需修改源码；新增 `/api/v1/apps/sources`、`/api/v1/apps/source`、`/api/v1/apps/upgrade`，BASE-D08 服务端写门禁继续完整保留。
  - **`EXT-02：cloudflared 隧道` 与 `EXT-03：DDNS 动态域名` 后端**（`internal/appplatform/cloudflared.go`、`ddns.go`、`extensions_test.go`）：
    - `cloudflared`（`/api/v1/apps/cloudflared/{status,config,diag}`）：原生 systemd 服务管理，区分进程状态与真实隧道连接状态，Token 以 `0600` 权限落盘并全程脱敏，支持 `auto/quic/http2` 传输协议与 `auto/4/6` IP 族配置；
    - `DDNS`（`/api/v1/apps/ddns/{status,config,diag}`）：原生 `ddns-go` systemd 服务管理，保留原生 Web UI（仅监听局域网管理地址，不向公网暴露），提供宿主机网络接口 IPv4/IPv6 与 CGNAT/私网地址实时参考表及脱敏日志。
  - **前端统一公共底座与全量扩展页改造**（`web/src/core/ExtensionAppShell.vue`、`AppUpdateSourcePanel.vue`、`PaoPaoDNSPanel.vue`、`SubStorePanel.vue`、`CloudflaredPanel.vue`、`DdnsPanel.vue`、`DynamicAppPanel.vue`）：
    - 统一顶栏常驻展示「启动」「停止」「重启」「更新」「刷新」与「更多 ▾（版本回退 / 独立加密备份与恢复 / 卸载应用）」；
    - 统一两列信息卡（固定标签宽度不换行），内置「运行出站」「更新出站」「开机自启」交互控件；
    - `DNS-02：自建 DNS（PaoPaoDNS）`、`EXT-01：Sub-Store`、`EXT-02：cloudflared 隧道`、`EXT-03：DDNS 动态域名` 及通用扩展页全面切换至同一公共底座。
- 验证：全量 Go `-race`（20/20 包 PASS，含 OpenAPI 160/160 双向零差集与 `extensions_test.go`）、Web `typecheck` 与 `vite build`（1703 modules）全部 PASS。固定 test9 双轨与 test8 容器零干扰运行，未构建正式 ISO、未操作 N3710/J4125、未合入 `dev`。

## 2026-12-30 EXT-01：Sub-Store 官方 http-meta 模板与扩展服务两页签管理界面落地（WIP，固定 test9 双轨继续）

- 按用户确认方案完成 `EXT-01：Sub-Store` 接入并同步收口 `DNS-02`（方案 A：移除「DNS 服务」菜单中的重复 `自建 DNS` 入口，所有已安装扩展应用统一归口「应用服务 → 扩展服务」）：
  - **Compose 模板与安全策略**（`internal/appplatform/substore.go`、`compose.go`、`cmd/nexvia-ctl/main.go`）：预置官方 `xream/sub-store:http-meta` 模板，采用隔离桥接 + 双绑 `127.0.0.1:3001`（供 `cloudflared` 穿透）与动态读取的路由器内网管理 IP `:3001`（供局域网浏览器与 `NexProxy` 订阅拉取），`http-meta`（`127.0.0.1:9876`）留在容器内部不占宿主机端口，每次生成模板自动随机生成 64 位 `SUB_STORE_FRONTEND_BACKEND_PATH` 密钥路径。
  - **后端状态与脱敏诊断**（`internal/appplatform/substore.go`、`substore_test.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：新增 `/api/v1/apps/substore/{status,diag}`（OpenAPI 双向零差集 **151/151**），提供容器状态、镜像摘要、独立局域网入口链接、HTTP 连通性检测与自动脱敏容器日志（`/***REDACTED_PATH***`），BASE-D08 服务端写门禁继续完整保留。
  - **扩展服务两页签精简界面**（`web/src/core/SubStorePanel.vue`、`DynamicAppPanel.vue`）：顶部提供「打开 Sub-Store」（独立来源新标签打开）、「复制带路径链接」与简洁引用说明；下方精简为「运行与日志」「Compose 配置」（含一键「生成随机密钥路径」与「配置安全检查」）。
- 验证：全量 Go `-race`（20/20 包 PASS，含 OpenAPI 151/151 零差集与 `substore_test.go`）、Web `typecheck`/`vite build` PASS；独立临时预览 KVM 与内置浏览器实测 `应用服务 → 扩展服务 → Sub-Store` 及 `xream/sub-store:http-meta` Compose 安全检查绿色通过。固定 test9 双轨与 test8 容器零干扰运行，未构建正式 ISO、未操作 N3710/J4125、未合入 `dev`。

## 2026-12-30 DNS-02：自建 DNS（PaoPaoDNS）官方接入方案与三页签管理界面落地（WIP，固定 test9 双轨继续）

- 按用户确认方案完成 `DNS-02：自建 DNS（PaoPaoDNS）` / `SYS-03：组件管理中心` 的官方接入与精简管理界面落地：
  - **Compose 模板与 `:latest` 策略**（`internal/appplatform/compose.go`、`cmd/nexvia-ctl/main.go`）：预置模板切换为官方 `sliamb/paopaodns:latest`（附带常用默认环境变量与注释好进阶参数及 LAN IP 绑定示例）；Compose 校验新增 `AllowMutableTag`（放行 `:latest` 并输出 `WARN_COMPOSE_MUTABLE_TAG`，运行时继续强制 `--pull=never` 与实际镜像摘要记录）并自动注入路由器真实 LAN IP 至 `AllowedLANBindIPs`（放行 `10.10.10.1:5353` 供 `NexProxy`/`sing-box` 引用，继续硬拒绝 `0.0.0.0` WAN 暴露与核心 53 端口冲突）。
  - **后端状态、官方检测与 `/data` 规则白名单**（`internal/appplatform/paopaodns.go`、`paopaodns_test.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：新增 `/api/v1/apps/paopaodns/{status,rules,diag}`（OpenAPI 双向零差集 149/149），提供容器状态/镜像摘要/端点与 `sing-box` 引用片段、官方 5 份 `/data` 自定义规则文件白名单 LF 归一化编辑与 `.bak` 恢复默认、以及官方 `test.sh` / `whoami.03k.org` / `dig` / 容器日志诊断；`paopaodns/rules` 写操作继续严格受 BASE-D08 门禁保护。
  - **三页签精简管理界面与菜单归位**（`web/src/core/PaoPaoDNSPanel.vue`、`DynamicAppPanel.vue`、`ComponentsExtPanel.vue`、`lifecycle.go`）：将 `paopaodns` 的 `menu_slot` 设为 `extensions`（安装后自动注册到「应用服务 → 扩展服务 → PaoPaoDNS」，`DNS-02` 共享同一视图），分为「运行与检测」「自定义规则文件」「Compose 配置与备份」三页签。
- 验证：全量 `go test -race -count=1 ./cmd/... ./internal/...`（20/20 包 PASS，含 OpenAPI 149/149 零差集）、Web `typecheck`/`vite build` PASS；开发预检 DEB `0.23.0-base09-test9-preflight-paopao1`（SHA256 `3cd2e9c41ec586cfaaf3ab430311e700b7798c0e51db9da998bdc35048153bef`）在独立 Debian 13.8 KVM + 无头 Chromium 通过 `PAOPAO_VERIFY_API_PASS` / `PAOPAO_VERIFY_BROWSER_PASS`（零 SEVERE 控制台错误、9 服务 active）。固定 test9 双轨与 test8 容器零干扰运行，未构建正式 ISO、未操作 N3710/J4125、未合入 `dev`。

## 2026-12-30 test9 现场记录 01～07 定向整改与独立验证收口（WIP，固定 test9 双轨继续）

- Antigravity 已在任务分支 `feature/base-09-system-integration` 完成 [test9 现场记录 01～07](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#6-n3710-用户实测待核查事项) 全部定向修复与独立 Debian 13.8 KVM + 无头 Chromium 真实验证，详细根因、改动、证据摘要与准入评估见 [现场整改与验证报告](reviews/TEST9_FIELD_REMEDIATION_2026_12_30.md)：
  1. `SYS-09：管理账号及安全` / `BASE-08：SSH、本地维护、备份及恢复`：`maint_ssh_save` IPC 时限提升至 90s、离线安装加非交互环境变量、`maint_ssh_get` 实时回读 `ssh.service`、前端失败回读真实状态；实测 API 200、无效公钥 400、真实 SSH 公钥登录与 sudo 通过、WAN 侧 22/443 阻断。
  2. `SYS-03：组件管理中心` / `SYS-04：Docker 管理`：`apps_list`/`sys_docker_status`/`sys_docker_install_apt` 实时同步宿主机 Docker 状态至 `appPlatform`，并修复 `SYS-03` 切换 `SYS-04` 时未重新拉取 `loadDockerHost()` 的前端缺陷；实测三端接口在运行→停止→恢复三态 100% 一致，普通转发与双栈网桥隔离正常。
  3. `SYS-03：组件管理中心` Compose 检查与门禁：`IsOptionalOperationDisabled` 仅放行只读干跑 `app_compose_validate`，全部可选写操作（`app_install`/`app_url_install`/`app_control` 等）严格维持 BASE-D08 门禁；前端 `api.ts` 区分 `optional_operation_disabled` 与 RBAC 403；补齐 `docker compose`→`docker-compose` 回退与前后端参数对齐。
  4. `SYS-03：组件管理中心` 在线/离线安装与预制模板：补全 `app_url_install` 规范 Manifest；选定 Debian 13 官方最小无特权包 `tini_0.19.0-3+b8_amd64.deb` 完成在线/离线解析、`strict_proxy` 拒降级及独立 Debian 13 错架构/安装/幂等/卸载生命周期验证；完善 `PaoPaoDNS` 与 `Sub-Store` 纯 Compose YAML 模板、来源/版本/隔离元信息及数组返回格式，双模板通过真实 `docker compose config` 安全校验。
  5. `SYS-03：组件管理中心` 页面布局：将「已安装应用与公共能力状态」列表统一布置于应用目录下方，真实 Chromium 1440×960 与 1024×768 布局断言及零严重控制台错误通过。
  6. `NET-02：外网设置` / `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换`：新增 `ResolveModemMgmt` 同时支持单个光猫 IPv4 地址（如 `192.168.1.1`，自动在 WAN 口分配不冲突本地源地址 `.254/24`）与显式 IPv4 CIDR（如 `192.168.1.2/24`），校验 LAN/WAN/多 WAN 冲突并在 `prerouting_divert` 显式免进 TUN；实测 LAN 客户端 HTTP 访问模拟光猫 `192.168.1.1` 返回 `MODEM_MGMT_OK`、试生效与回退通过、WAN 管理入口阻断。
- 全量 `go test -race -count=1 ./cmd/... ./internal/...`（20/20 测试包，含 OpenAPI 146/146 双向零差集与 BASE-D08 门禁）、Web `typecheck`/`vite build` 及独立预检 DEB `0.23.0-base09-test9-preflight-field2`（SHA256 `af6d9055667c8f1d2a0297ac14206747970507f333ee90792b3094f6c679fe78`）验证通过。固定 test9 双轨长稳与 test8 容器零干扰继续运行；未构建新正式 ISO、未操作 N3710/J4125、未合入 `dev`，等待用户确认下一统一候选或后续阶段授权。

## 2026-12-30 Antigravity 接续定向整改（WIP，固定 test9 双轨继续）

- 用户指定 Antigravity 接续开发期间的其他任务并修复已发现问题。沿 `feature/base-09-system-integration` 继续，在独立 Debian 环境及开发预检制品上执行。固定 test9 运行制品、监测脚本、原始证据和原始退出状态保留，当前不构建正式新 ISO，不操作 N3710/J4125，不合入 dev。
- 优先处理 [test9 现场记录 01～07](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#6-n3710-用户实测待核查事项)：`SYS-09：管理账号及安全` / `BASE-08：SSH、本地维护、备份及恢复` 的维护策略保存提示；`SYS-03：组件管理中心` / `SYS-04：Docker 管理` 的状态一致性、Compose 检查权限、在线/离线安装测试准备与真实闭环、PaoPaoDNS/Sub-Store 模板、已安装应用状态列表布局；`NET-02：外网设置` / `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 的光猫单 IP/CIDR 输入与受控访问、试生效回退。现场记录 04 为未测试，尚无安装失败证据；BASE-D08 预期拒绝必须明确解释，不能弱化既有门禁，历史未关闭安全缺陷及实际准入条件需一并核对。
- 按现有任务授权，结合现场 DNS 上游短暂探测失败、人工变更和 IPv6-PD 拓扑限制，针对实际复现的软件问题做隔离回归。对新发现的同范围缺陷记录根因、最小整改、真实失败注入及恢复；其他规划先核对既有准入依赖，新阶段或扩展业务设计的实质性决定交由用户确认。
- 每个独立子任务完成后检查 diff、真实验证、更新文档并提交推送任务分支，最终执行 Go 全量 race、Web typecheck/build、OpenAPI 双向零差集、BASE-D08 自审及独立 Debian 集成回归；提交 WIP 及下一统一候选准入建议。固定 test9 双轨终态仍按原始证据单独裁决，不能以修复后的测试替代正在运行的候选证据。
- 已保存 17:15 CST 三方完整只读快照，后续接力状态与具体证据见 [HANDOFF](HANDOFF.md) 及 [test9 报告](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。正式下一候选锁定、下一阶段迁移实施及合入 dev 需另行确认。

## 2026-12-30 test9 统一候选正式启动（WIP 双轨验收）

- 2026-12-30 用户更新 `SYS-03：组件管理中心`、`SYS-04：Docker 管理`、`NET-02：外网设置` 现场反馈：Docker 状态不一致、Compose 检查权限不足；在线/离线安装更正为暂未测试（尚未确定测试应用或制品）；预制模板缺 PaoPaoDNS/Sub-Store，应用状态提示建议放在目录下方；光猫地址 192.168.1.1 保存和试生效均因 CIDR 校验失败。详见 [test9 现场记录 02～07](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#现场记录-022026-12-30-cst)，等待后续统一调整。尚无独立复现，继续保留双轨长稳与既有门禁。

- 用户授权的试验候选 test9 已固定：源码 `e051e8feeb8c92e90f9d926c617e32daba94b80d`、版本 `0.23.0-base09-test9`。洁净源码全量 Go race 20 个测试包、Web typecheck/build，以及基础 DEB + 132 依赖摘要通过。DEB SHA256 `51f8d0786140a4f02dccf34e0369fcf5491b5a13fa5fe9706a729088b62a5431`；唯一测试 ISO `out/base09/test9/nexvia-base-0.23.0-base09-test9-amd64.iso` SHA256 `dbe28e2a477eb5e31584bf82446fd05cb42b0da2aa81cfa8828bd201851e5c0b`。
- Legacy 与 UEFI 实际全新离线安装、选盘/首次取消/再确认、未选盘摘要、启动控制台、Chrome 初始化及会话刷新、默认 SSH 禁用、维护 SSH、实际 LAN DHCP/IPv4 通过；最终 UEFI 原生双 WAN/PD IPv6/DNS A+AAAA、计划重启、双栈联合切换约20.5s/回切约72.6s、DNS 主备及全故障恢复、严格出站与 BASE-D08 拒绝、监测 formal/idle 实测通过。首次 UEFI Debian 安装器崩溃留证，使用同一 ISO 全新重试 PASS。完整证据及手动 N3710 安装说明见 [test9 统一候选报告](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。
- **`BASE-09：基础系统集成、安装制品及隔离长稳` test9 72h RUNNING**。正式起算北京时间 2026-12-30 00:10:50.683，最早 2027-01-02 00:10:50.683 满72h，Boot ID `89f9fbea-e29f-4951-9ae6-5db69bb359f6`；独立容器 `nexvia-base09-test9-uefi-runtime`、network none/restart no，当前前两条正常采样双栈/DNS/八服务通过。独立 Windows 保活 PID 12660 已核验 alive，证据 `C:\Users\Wx\AppData\Local\NexVia-base09-test9-20261230`。正式证据 `out/base09/test9-uefi/longstable.jsonl`，结束自动 summary/exit；三轮计划故障、时钟、租约、资源及实际连续时长均待正式终态裁决。
- 固定 test8 的 72h PASS 及原始证据/容器保留。用户已安装 test9 并授权 `BASE-10：N3710 实机测试及长稳` 在现有拓扑下启动 168h **RUNNING（LAN IPv6-PD 环境限制）**。内侧 2026-12-30 12:28:19 CST，Windows 外侧 12:28:36.711 CST 起算，分别最早 2027-01-06 同时刻满 168h；正式结束后核对共同连续时段。固定版本及八核心服务、首条 WAN IPv4/IPv6、LAN IPv4、DNS A/AAAA、HTTPS/SSH 采样通过；上游无委派前缀，实际 LAN IPv6 未验收。原始记录与退出码解释见 [test9 实机启动记录](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md#7-n3710-168h-监测启动及环境限制)。J4125 不操作，双轨及双栈未关闭前不收口或合入 dev。旧 test8 实机实际停止状态仍待原始证据。

## 2026-12-29 test9 固定统一候选及安装验证（WIP）

- 用户授权继续 test9 统一候选。固定源码 `e051e8feeb8c92e90f9d926c617e32daba94b80d`，版本 `0.23.0-base09-test9`。洁净独立 clone，全量 Go race 20 包、Web typecheck/build 通过；三服务二进制 `vcs.modified=false`，Debian 官方 netinst 签名及摘要核验通过，认证 ACD 补丁/ABI/二进制核验通过，基础 DEB + 132 个离线依赖校验通过。DEB SHA256 `51f8d0786140a4f02dccf34e0369fcf5491b5a13fa5fe9706a729088b62a5431`，唯一测试 ISO SHA256 `dbe28e2a477eb5e31584bf82446fd05cb42b0da2aa81cfa8828bd201851e5c0b`。本机 `out/base09/test9/`，UEFI/Legacy 安装冒烟进行中，尚未正式起算。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 72h PASS 原样保留；原容器及原始证据不操作。用户决定将尚未完成的 test8 `BASE-10：N3710 实机测试及长稳` 切换至 test9，实机由用户保留原证据并全新安装，同固定 test9 ISO 的 168h 重新计时；test8 实机实际退出状态仍待用户证据。测试制品与操作说明见 [test9 候选记录](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。
- 下一步完成新候选实际安装冒烟和真实网络联动，正式启动隔离 72h 后同步更新本记录。两轨通过前不合入 dev，不操作 N3710/J4125。历史证据保留。

## 2026-12-29 SYS-D01 三项准入问题整改与复验

- 用户授权并已完成 `SYS-03：组件管理中心`、`SYS-04：Docker 管理`、`SYS-05：Debian 软件源及更新` 三项定向整改。URL 预检明确只接受 direct_wan/strict_proxy，未知或空值、不可用代理及重定向故障零直连；BASE-D08 API/ctl 可选写操作门禁保留。原生 APT 先暂存、校验并原子发布源，失败原文件及有效状态保留；Docker 显式安装 engine/CLI/Compose，阻止包脚本提前启动，核实双栈网桥隔离、服务与实际 daemon，失败恢复服务、隔离文件及转发策略。限定相关 IPC 时限。
- 最终独立 Debian 13.8 KVM 实测真实 HTTPS/API 与 Unix IPC，签名 APT 仓成功、HTTP 503 源失败；Docker 缺索引、只读 sysctl 配置目录、包下载 HTTP 503、真实 systemd 启动失败四轮注入与恢复通过；撤销故障后 Docker 26.1.5+dfsg1 / Compose 2.26.1-4 安装及幂等重试、daemon restart、计划整机 reboot 恢复通过。85/85 次运行期真实双栈/DNS 采样成功，SQLite 配置/last-good/实际 nft 转发链摘要一致。全量 Go race（20 测试包）、Web typecheck/build、OpenAPI 146/146 零差集及 BASE-D08 通过。详见 [专项准入复验报告](reviews/SYS_D01_CANDIDATE_GATE_REMEDIATION_2026_12_29.md)。
- **下一统一候选专项准入 PASS（READY FOR CANDIDATE LOCK）**。前次审查三项阻断已经定向关闭；当前尚未锁定下一正式候选或构建新 ISO。固定 test8 `cbda1003` 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h PASS 保留，原容器 running/restart=0/OOM=false、原始证据摘要一致。`BASE-10：N3710 实机测试及长稳` 168h 未关闭。两轨须按 BASE-D11 同固定候选执行，通过前不合入 dev。下一步待用户授权锁定洁净候选、构建唯一 DEB/测试 ISO、真实安装冒烟并启动新双轨；不操作 N3710/J4125。

## 2026-12-29 Codex 正式验收归档及下一候选准入自审

- 用户正式确认 `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 虚拟机连续 72h **PASS**。固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`，ISO SHA256 `59f8e469d9d08c84287886220fb3ac3eacfdc58b09eaefa6fc2616527dc3b181`；正式报告退出 0，墙钟 259228.50s、来宾连续增量 259228.33s、宿主单调 267282.87s，4432 正常采样、零非预期失败、同一 Boot ID、15 次 DHCP 租约文件更新；三轮双栈/DNS 故障切换与回切 28.24/66.86s、28.70/69.98s、21.85/70.01s。保留 14 次计划故障窗口探测失败原始记录。只读容器确认 running、重启 0、OOM=false，保留全部原始证据。
- 当前分支 `feature/base-09-system-integration` 自审源码 `0d263a99cf6d2460292abb3c139f668da098c30a`。全量 Go race 20 个测试包 PASS、4 包无测试文件；Web typecheck/Vite PASS；OpenAPI 双向路径 146/146 零差集、关键 RBAC及 HTTP 门禁通过，扩展 16 条可选写入口全部拒绝（含 URL 安装）。
- **下一统一候选 NOT READY**。BASE-D08 共享写门禁通过，但新增 URL 元数据检查的未知出站模式实际直连（隔离回环 HTTP 1 次，扩展负向探针 FAIL）；`SYS-03：组件管理中心` / `SYS-04：Docker 管理` 的新 APT 安装尚缺真实双栈隔离、失败与恢复闭环，`SYS-05：Debian 软件源及更新` 回退错误处理待验证。保留固定 test8 PASS，开发候选软件结果另记。详细独立验收与门禁结果见 [正式验收报告](reviews/BASE09_TEST8_ACCEPTANCE_2026_12_29.md)。
- 下一步待用户授权：定向整改并真实隔离复验上述准入阻断，复核后再锁定新的统一洁净候选与唯一 DEB/ISO，完成安装冒烟后按 BASE-D11 推进 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h 和 `BASE-10：N3710 实机测试及长稳` 168h 同候选双轨。当前不构建新 ISO、不操作 N3710/J4125、不合入 dev 或发布。历史交接以下保留原记录。

## 2026-12-29 Antigravity → Codex 交接：基础软路由全量页面收口与后续接力

- **本阶段完成范围**：Antigravity 已在分支 `feature/base-09-system-integration` 完成基础软路由全量页面逐字段整改与全站产品化统一（`OVW`、`NET-01`～`08`、`OBJ-01`～`08`、`POL-01`～`06`、`SEC-01`～`07`、`DNS-01`～`07`、`MON-01`～`05`、`DIA-01`～`09`、`LOG-01`～`06`、`SYS-01`～`11`，含 `SYS-D01` 与 `UI-STD-01`），所有变更均经定向 Go `-race`、Web `typecheck`/`vite build` 及独立 Debian 13.8 KVM + Chromium 实测验证；已按用户授权推送至 `origin/feature/base-09-system-integration`（未合入 `dev`）。
- **正式 `BASE-09` test8 长稳最新只读观测**：容器 `nexvia-base09-test8-uefi-runtime`（固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`）持续运行，末条样本 UTC `2026-12-29T11:49:05Z`、`elapsed 267101.92s`（74h11m42s，来宾单次开机 uptime `259321.82s` 已超过 72h）、单一 Boot ID `05bc8a5f-a60e-41ea-a5dc-9177f5727ad4`、4459 条记录、IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 项核心服务 `active`、内存可用 `1.52 GiB`、磁盘占用 `6%`、journal `35.9M`。最终 PASS/FAIL 正式核验与归档交由 Codex 执行。
- **交由 Codex 接续的下一步任务**：
  1. 对正在运行的 `BASE-09：基础系统集成、安装制品及隔离长稳` test8 72h 完整日志（`out/base09/test8-uefi/longstable.jsonl`）执行正式终态核验与归档；
  2. 对 `feature/base-09-system-integration` 当前全部整改做全仓回归自审（全量 Go `-race ./...`、OpenAPI 零差集、Web 构建、安全边界检查）；
  3. 按用户后续授权：锁定下一统一洁净候选 commit、构建统一候选 DEB 与正式测试 ISO 并执行全新安装冒烟，推进新候选双轨验收（`BASE-09` 与 `BASE-10：N3710 实机测试及长稳` 168h），或按用户指令启动 **`OM-1`～`OM-5`（NexProxy 独立代理组件迁移）** 契约冻结与前置工作；两轨未通过前不得擅自合入 `dev`。

## 2026-12-29 全站 UI 术语专业化与视觉交互统一（UI-STD-01）

- 按用户确认的 `UI-STD-01` 完成全站 11 个前端文件术语与 UI 统一收口（`web/src/styles/theme.css`、`App.vue`、`SoftwareCenterPanel.vue`、`ComponentsExtPanel.vue`、`SystemOpsPanel.vue`、`SystemUpgradePanel.vue`、`LogsAlertsPanel.vue`、`MonitoringPanel.vue`、`PolicyControlPanel.vue`、`BaseRoutingPanel.vue`、`FullBaseNetworkPanel.vue`、`ObjectsPanel.vue`、`IPListManager.vue`）：
  - **代理组件统一称呼**：面向功能入口统一称「代理服务」，面向独立代理组件/安装包统一称 **「NexProxy」**，全站面向用户文案已清除历史称呼 `Omnia`（底层既有 API 路径保持兼容）。
  - **出站短标签 + 不降级安全旁注**：所有下拉框、表格列与状态标签统一简化为 **「直连」** 与 **「代理」**，并在表单下方以 `.nx-field-hint` 保留“选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连”的安全语义。
  - **按钮与状态全中文化**：全站刷新按钮统一为「刷新」；`not-installed`/`IDLE`/`IN_PROGRESS`/`SUCCEEDED`/`FAILED`/`ROLLED_BACK`/`active` 等原始英文状态枚举全部映射为中文状态徽章。
  - **防溢出与终端框统一**：`SYS-05` 软件源表与 `SYS-03` 任务表长文本列补齐 `show-overflow-tooltip` 与紧凑列宽（消除窄屏横向裁剪）；在 `theme.css` 统一 `.nx-terminal-box`，解除 `ComponentsExtPanel`/`IPListManager`/`FullBaseNetworkPanel`/`ObjectsPanel` 剩余 4 处固定小高度限制。
- 独立验证与制品：Web `typecheck`/`vite build` 与 Go `-race`（`internal/components` 含 `NexProxy` 默认显示名更新、`internal/ops`、`internal/contract`、`cmd/nexvia-api`、`cmd/nexvia-ctl`）全部通过；追加深度产品化收尾预检 DEB `0.23.0-base09-test8-preflight-ui2` SHA256 `376c06fc083224f09ae5bd59321ab89b058f0642b0dcb64813e8898e7c1ce933`（前版 `ui1` `5ade9b1c...`，均无正式 ISO）：
  - 后端 [internal/components/manager.go](../internal/components/manager.go) 默认组件显示名统一为 `NexProxy`（清除概览遗留 `Omnia` 与 `OmniaWorkspace` 中 `78ad086`）；
  - 全站清除 70+ 处不带括号的裸露内部页面代号（`POL-02`/`NET-04`/`NET-05`/`SEC-01`/`OBJ-08`/`SYS-05` 等）；
  - 新增 `formatSnapshotVersion` 将纳秒级 IP 地址库版本号格式化为本地易读时间（`2026-12-19 10:00`，悬停保留原 ID），全站采样时间统一走 `formatLocalDateTime`；
  - 替换 DHCP 原始 `systemctl show` 调试条（`Result=success ActiveState=active...`）为中文状态提示、网桥 `UP`/`DOWN` 改为 `已启用`/`已停用`、清除 `_link_local`/`RFC3339`/`inherit_default`/`bridge-nf-call-iptables=0` 等底层变量直出。
  - 独立 Debian 13.8 KVM + 无头 Chromium 回归全项通过（`SYS_VERIFY_PASS`，零严重控制台错误）；保留隔离预览容器 `nexvia-base09-ui-preview` 供内置浏览器实时复核。

## 2026-12-29 SYS-03～SYS-07 系统底座/组件中心重构与 DIA 终端纯文本收尾（SYS-D01）

- 按用户确认的 `SYS-D01` 方案完成 `SYS-03：组件管理中心`、`SYS-04：Docker 管理`、`SYS-05：Debian 软件源及更新`、`SYS-06：产品版本升级`、`SYS-07：安装与初始化` 与 `DIA-01`～`DIA-03` 终端输出收尾：
  - 后端新增与契约对齐（`internal/ops/apt_sources.go`、`internal/ops/apt_sources_test.go`、`internal/ops/exec.go`、`internal/contract/base_boundary.go`、`cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：
    - `SYS-05`：`GET /api/v1/system/apt/status` 返回结构化 `sources` 列表；新增 `POST /api/v1/system/apt/sources` 支持托管源增删改启停（写 `/etc/apt/sources.list.d/nexvia-managed.list`），严格校验防注入，开启 `verify_update` 时若 `apt-get update` 失败自动回退原文件。
    - `SYS-04` / `SYS-03`：新增 `GET /api/v1/system/docker/status`（实测 `docker`/`compose` 版本、systemd 状态与 `bridge-nf-call-iptables` 隔离）与 `POST /api/v1/system/docker/install-apt`（通过已配置 Debian 软件源一键安装 Docker 并保留网桥隔离）。
    - `SYS-03`：新增 `POST /api/v1/apps/deb/inspect`（`dpkg-deb -f` 自动解析上传 `.deb` 元数据与 SHA256，无需手写 JSON）、`POST /api/v1/apps/url/inspect`（按直连/严格代理在线拉取 URL / GitHub Release `.deb` 并解析元数据与 SHA256，严格代理无代理地址拒绝降级）、`POST /api/v1/apps/url/install`（风险确认后在线安装，继续遵守 `BASE-D08` 基础版写门禁）。
  - 前端重构（`web/src/core/SoftwareCenterPanel.vue`、`web/src/core/ComponentsExtPanel.vue`、`web/src/core/SystemOpsPanel.vue`、`web/src/core/SystemUpgradePanel.vue`、`web/src/App.vue`、`web/src/core/DiagnosticsPanel.vue`）：
    - `SYS-03` 精简为 4 页签（应用目录与已安装、在线拉取安装 URL/GitHub、纯 YAML Compose 部署、离线安装与任务），移除 `minisign 签名 URL`、独立 `可信发布者` Tab、`.env` 环境变量框及手填 `app-manifest.json`，顶部突出 Docker 走 Debian 软件源一键安装。
    - `SYS-04` 展示实测 Docker/Compose 状态与「通过 Debian 软件源一键安装 Docker」入口。
    - `SYS-05` 升级为结构化软件源表格 + 官方源/清华 TUNA/中科大 USTC/阿里云/腾讯云一键快捷预设 + 自定义源抽屉 + 启停/删除/保存校验回退。
    - `SYS-06` 补齐 `useFormDirty`、严格代理诚实提示与离线 `.deb` 浏览器自动计算回填 SHA256；`SYS-07` 补齐标准页头与初始化后常用入口直达。
    - `DIA-01`～`DIA-03` 将后端 `output` 字段格式化为多行终端纯文本与顶部摘要，消除原始 JSON 转义 `\n`。
- 独立验证与制品：Go `-race`（`internal/ops` 含 `cdrom:` 含空格源解析单测、`internal/contract`、`cmd/nexvia-api` 含 OpenAPI 零差集与 `BASE-D08` 门禁测试、`cmd/nexvia-ctl`）与 Web `typecheck`/`vite build` 通过；终版预检 DEB `0.23.0-base09-test8-preflight-sys1` SHA256 `e821b5d7d1c1bd3836b6a0d0fbe63c0d9083c35278383f2354232c184496a7b4`（无正式 ISO）。同日按用户预览反馈完成收尾：① 修复 `cdrom:[Debian GNU/Linux ...]` 方括号含空格切分；② 统一 `SYS-03` 话术为「在线安装」「离线安装」并将 4 页签重排为「应用目录与已安装 / 在线安装 / 离线安装 / Compose 部署」、任务记录卡片取消固定高度自适应视口、清除提示条字面量反引号；③ `SYS-05` 将「Debian 软件源列表」移至「内核与更新边界」下方；④ 全站（60 处面向用户文案）清除 `(D60/D69)`、`(D56)`、`(NET-XX)`、`(SYS-XX)` 等内部文档/决策编号。独立 Debian 13.8 KVM 实测 6 项 API 与 6 项 Chromium 页面断言全部通过且零严重控制台错误；来宾正常关机 `ExitCode=0`、`OOMKilled=false`。证据位于 `out/base09/test8-sys-ui/`（`verify-sys-report.json` 及 6 张截图）。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，已按用户授权推送最新检查点至 `origin/feature/base-09-system-integration`（跨电脑接力就绪：是）；遵循 `BASE-D11` 双轨验收门禁（72h 隔离 + 168h N3710 实机双通过前不合入 `dev`），暂未合并推送至 `dev`。

## 2026-12-29 OVW / MON / DIA / LOG / SYS 运维类页面与视口自适应高度整改

- Antigravity 接续完成剩余运维类页面（`OVW：系统概览`、`MON-01`～`MON-05：监控中心`、`DIA-01`～`DIA-09：诊断工具`、`LOG-01`～`LOG-06：日志告警`、`SYS-01`～`SYS-11：系统管理`）逐页交互完善，并按用户反馈根治监控/日志/诊断输出窗口固定小高度导致页面下半部大面积空白的问题：
  - `OVW：系统概览`（`web/src/core/OverviewPanel.vue`）：分流状态卡补充展示当前绑定的一级直连双栈 IP 地址库 ID（`cn_ipv4 / cn_ipv6`）及已启用自定义分流规则数。
  - `MON：监控中心`（`web/src/core/MonitoringPanel.vue`）：`MON-01` 历史流量趋势图改为视口自适应高度 `clamp(220px, calc(100vh - 460px), 420px)`；`MON-03` 连接监控新增协议快筛（全部/TCP/UDP/ICMP）并改为全视口弹性撑满布局（`height: calc(100vh - var(--nx-top-h, 57px) - 48px)` + `.mono-box { flex: 1; min-height: 320px; }`）；`MON-04` 分流监控补充直连 IPv4/IPv6 地址库 ID 与自定义/策略路由规则计数；`MON-05` 资源及服务新增 `运行中 / 总数` 状态徽章。
  - `DIA：诊断工具`（`web/src/core/DiagnosticsPanel.vue`）：`DIA-01` Ping 与 `DIA-02` Traceroute 补齐常用目标快捷预设与一键复制输出按钮；全模块（含 `DNS-07`）`.mono-box` 取消固定 `max-height: 360px`，改为 `clamp(280px, calc(100vh - 330px), 780px)` 自适应填充浏览器视口。
  - `LOG：日志告警`（`web/src/core/LogsAlertsPanel.vue`）：`LOG-01`～`LOG-03` 新增日志级别快筛（全部 / 错误 `ERROR/FAIL` / 警告 `WARN`）并改为全视口弹性撑满布局（`.mono-box` 动态占满浏览器剩余高度）；`LOG-05` 告警管理新增状态筛选（全部 / 未确认 / 已确认）。
  - `SYS：系统管理`（`web/src/core/SystemCorePanel.vue`、`web/src/core/SystemOpsPanel.vue`）：`SYS-01` 补齐常用时区下拉预设；`SYS-01` 与 `SYS-10`（计划任务）统一升级为基于基准快照对比的 `useFormDirty`，消除改回原值或新增后删除仍误报“有未保存更改”的问题。
- 独立验证与制品：Web `npm run typecheck` 与 `vite build` 通过；预检 DEB `0.23.0-base09-test8-preflight-ops1` SHA256 `a9b06311b96cc83d44a3a46bb6b0a2237835c15c8875f81713c7eab5144ec52b`（无正式 ISO）。独立 Debian 13.8 KVM 安装并重启 `nexvia-ctl`/`nexvia-api` 均 active，真实无头 Chromium（`1440x960` 视口）验证 `OVW`、`MON-03`（实测 `.mono-box` 高度 `566.7px`）、`MON-04`、`MON-05`、`DIA-01`（实测 `127.0.0.1` Ping 与 `.mono-box` 高度 `487px`）、`LOG-01`（实测 `.mono-box` 高度 `566.7px`）、`LOG-05`、`SYS-01`/`02`/`08`/`09`/`10`（新增→脏提示→删除→脏提示归零）/`11` 全部通过且零严重控制台错误；独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。证据位于 `out/base09/test8-ops-ui/`（`verify-ops-report.json` 及 `ovw.png`/`mon03.png`/`mon05.png`/`dia01.png`/`log01.png`/`log05.png`/`sys10.png`）。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未远程推送（跨电脑接力未就绪）。至此基础软路由全量页面（`OVW`、`NET`、`OBJ`、`POL`、`SEC`、`DNS`、`MON`、`DIA`、`LOG`、`SYS`）本轮逐页整改已全部完成。

## 2026-12-29 DNS-01～DNS-07 DNS 服务逐字段定向整改

- Antigravity 接续完成 `DNS-01：基础设置`～`DNS-07：DNS 诊断` 逐字段核查、后端校验加固与前端七页交互完善（依据 UI_SPECIFICATION §36～§43、PRODUCT_REQUIREMENTS §34～§40、FEATURE_MAP DNS-01～07 及既有 DNS 第二阶段已验证管道 `dnsdist :53 → dnsmasq :1053 / Unbound :5335 → dnsdist :5354`）。
- 后端校验加固（`internal/domain/dns.go`、`internal/domain/dns_refine_test.go`）：校验 `local_domain` 合法域名格式（防指令注入）；拒绝同方案内重复 `(address, port, protocol, doh_url)` 上游；拒绝本地记录精确重复及 `CNAME` 与同名 `A`/`AAAA` 记录冲突（保留同名合法多条 `A`/`AAAA`）。
- 前端七页交互升级（`web/src/core/BaseRoutingPanel.vue`、`web/src/core/FullBaseNetworkPanel.vue`、`web/src/core/ComponentsExtPanel.vue`、`web/src/core/DiagnosticsPanel.vue`）：
  - `DNS-01` 补齐脏状态提示、120 秒试生效按钮、顶部 4 项实时状态 KPI（监听地址数、活动上游方案与启用数、防明文降级、重绑定保护）及逐 LAN 服务入口与 DHCP/RA 下发只读摘要表（附跳转 `NET-05`/`NET-04`/`DNS-03`/`DNS-07`）。
  - `DNS-02` 在 PaoPaoDNS 页面补充独立可选组件边界提示（默认 `127.0.0.1:5353`，不抢占 LAN `:53`，安装不自动切换默认 DNS）。
  - `DNS-03` 补齐脏状态提示、公共 DoT 快捷预设（阿里/腾讯/Cloudflare）、行内启停开关与跳转 `DNS-07`。
  - `DNS-04` 补齐脏状态提示、搜索、复制策略、排序防误排保护及底部默认兜底行（跳 `DNS-03`）。
  - `DNS-05` 补齐脏状态提示、记录类型筛选（全部/A/AAAA/CNAME）、复制记录与本地域/Split DNS 边界提示。
  - `DNS-06` 补齐脏状态提示、4 项 DNS 安全 KPI 及与 `SEC-06` 共享的只读域名拦截列表（附跳 `SEC-06` 编辑，无重复存储）。
  - `DNS-07` 补齐快捷测试域名按钮、`NS`/`MX`/`PTR` 记录类型、一键复制输出与职责区分说明。
- 独立验证与制品：Go `-race`（`internal/domain`、`internal/adapter`、`internal/adapter/dnsassociation`、`cmd/nexvia-api`）与 Web `typecheck`/`vite build` 通过；预检 DEB `0.23.0-base09-test8-preflight-dns1` SHA256 `56c28b1728af3d6f67cca92390be559aed5b9dbb589d5406e2acc1257b18f2f1`（无正式 ISO）。独立 Debian 13.8 KVM 实测 3 类非法/冲突配置拒绝（重复上游、CNAME 与 A 冲突、非法 `local_domain`）、全套 `DNS-01`～`DNS-06` 下发、`nexvia-ctl`/`nexvia-api`/`dnsdist`/`unbound`/`nexvia-dnsmasq` 全部 active、`POST /api/v1/ops/diagnostics/dns` 实测解析 `nas.home.arpa -> 10.10.10.80`、无头 Chromium 浏览器 `DNS-01`～`DNS-07` 全 7 页通过且零严重控制台错误；独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。证据位于 `out/base09/test8-dns-ui/`（`verify-dns-report.json` 及 `dns01.png`～`dns07.png`）。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未远程推送（跨电脑接力未就绪）。至此基础软路由核心业务页（`NET-01`～`08`、`OBJ-01`～`08`、`POL-01`～`06`、`SEC-01`～`07`、`DNS-01`～`07`）全部完成本轮逐字段定向整改。

## 2026-12-29 SEC-01～SEC-07 安全设置逐字段定向整改

- Antigravity 接续完成 `SEC-01：基础防火墙`～`SEC-07：高级安全` 逐字段核查、后端校验/渲染加固与 Web 交互升级（依据 UI_SPECIFICATION §28～§35、PRODUCT_REQUIREMENTS §27～§33、FEATURE_MAP SEC-01～07 及安全基线契约）。
- 后端域校验、引用保护与 nftables 渲染（`internal/domain/policy_security.go`、`internal/domain/network.go`、`internal/adapter/render.go`、`internal/domain/security_test.go`）：
  - `SEC-02：ACL 访问控制` 扩展 `disabled`、`src_device_group`（`OBJ-01`）、`port_group`（`OBJ-05`）、`time_group`（`OBJ-07`，含跨午夜双子句）与 `remark`，停用规则跳过下发，空组严格匹配 0 流量，删除被引用对象组返回 HTTP 409 `object_in_use_conflict`。
  - `SEC-03：NAT 设置` 补齐 IPv4 `src_cidr` 与 `snat_ip` 校验，拒绝 IPv6 NAT 规则（强制零 NAT66）。
  - `SEC-04：端口映射` 补齐 IPv4 同 WAN/地址/协议/外网端口重复冲突校验，与 IPv6 同 WAN/协议/目标地址/端口重复冲突校验。
  - `SEC-05：ARP/NDP 管理` 补齐接口必填与同接口同 IP 重复静态邻居校验。
- 前端七页交互升级（`web/src/core/BaseRoutingPanel.vue`、`web/src/core/FullBaseNetworkPanel.vue`、`web/src/core/types.ts`、`web/src/core/objects.ts`）：
  - `SEC-01` 补齐脏状态提示、120 秒试生效、受信任管理 LAN 摘要、区域默认策略只读表（附跳转 `SEC-02`/`SEC-04`/`NET-03`）及内置必要协议保护说明。
  - `SEC-02` 补齐方向筛选（全部/转发/本机输入）、启停开关、复制未启用草稿、全对象标签展示与抽屉选择（设备组/IP 组/端口组/时间组/备注）、筛选激活防误排保护及底部区域默认兜底行。
  - `SEC-03` 补齐顶部 KPI、逐 WAN IPv4 自动源 NAT 表、自定义规则上移/下移与中文动作标签及底部自动 NAT 兜底说明。
  - `SEC-04` 升级为真正的「IPv4 端口映射 (DNAT)」+「IPv6 原生入站放行」双页签，支持独立新增/编辑/删除 IPv6 原生入站规则（零 NAT66、内外端口一致、无回流）、指定外网 IPv4、复制规则与终端预填。
  - `SEC-05` 补齐顶部统计、关联终端名（`OBJ-01`）、IPv6 NDP 搜索框、以及动态邻居一键「加入静态绑定」预填抽屉（需用户确认，不自动信任）。
  - `SEC-06` 补齐顶部汇总 KPI、搜索、复制草稿与 `SEC-02`/`DNS-06` 共享执行跳转。
  - `SEC-07` 补齐顶部安全状态概览、单 IP 并发连接数快捷预设（关闭/宽松 2048/常规 1024/严格 512）及人工处置边界与 `MON-03`/`LOG-05`/`SEC-02` 跳转。
- 独立验证与制品：Go `-race`（`internal/domain`、`internal/adapter`、`internal/adapter/dnsassociation`、`cmd/nexvia-api`）与 Web `typecheck`/`vite build` 通过；预检 DEB `0.23.0-base09-test8-preflight-sec1` SHA256 `c66441502bfddeebccba63e21393dacbed102bfb54ca50e3e563509ac9e908d9`（无正式 ISO）。独立 Debian 13.8 KVM 实测 3 类冲突/非法规则 HTTP 400 拒绝、全套 `SEC-01`～`SEC-07` 真实下发 `inet nexvia_base`（`input_guard`、`forward_guard`、`prerouting_dnat`、`postrouting_nat` 含停用 ACL 不下发、IPv6 原生入站、`connlimit_v4/v6` 与 `SEC-06` 禁网/域拦截）、删除被 ACL 引用端口组返回 HTTP 409、真实无头 Chromium 浏览器 `SEC-01`～`SEC-07` 全部通过且零严重控制台错误；独立来宾正常关机 `ExitCode=0`、`OOMKilled=false`。证据位于 `out/base09/test8-sec-ui/`（`verify-sec-report.json` 及 7 张截图）。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 容器保持独立运行，未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未远程推送（跨电脑接力未就绪）。

## 2026-12-28 POL-01～POL-06 分流策略逐字段定向整改

- Antigravity 接续完成 `POL-01：一级 IP 分流`～`POL-06：分流诊断与故障处理` 逐字段核查与定向整改（依据 UI_SPECIFICATION §22～§27、PRODUCT_REQUIREMENTS §19～§25、FEATURE_MAP POL-01～06、D25～D31/D56/D79/D80 及本地爱快 V4 分流参考）。
- 后端域模型、渲染与推演加固（`internal/domain/policy_security.go`、`internal/domain/network.go`、`internal/adapter/render.go`、`cmd/nexvia-ctl/main.go`、`internal/domain/policy_test.go`、`internal/adapter/policy_test.go`）：
  - `POL-04：自定义分流` 补齐 `SrcGroup`/`DstGroup`（引用 `OBJ-02` IP 地址组）与第三动作 `inherit_default`（显式终止后续自定义规则并经 nftables `goto level1_mark_v4/v6` 进入默认一级国内 IP 分流），拒绝空选择器与未知 IP 组，并校验 `emergency_direct_until` 为合法 RFC3339 时间。
  - `CanDeleteObject` 同步纳入 `Policy.CustomPaths` 的 `SrcGroup`/`DstGroup` 引用保护，删除被 `POL-04` 引用的 IP 地址组返回 HTTP 409 `object_in_use_conflict`。
  - `expandLineCIDRs` 补齐 IPv4/IPv6 起止范围到最小 CIDR 分解（`expandRangeToCIDRs`），使 `POL-03` 引用含 IP 范围的 `OBJ-02` IP 地址组可正确生成 `systemd-networkd` 与内核 `ip rule` 规则；空 IP 组在 `POL-03` 与 `POL-04` 均严格匹配 0 流量。
  - `policy_diagnose` 同步支持 `SrcGroup`/`DstGroup`、IP 范围匹配及 `inherit_default` 追踪链推演。
- 前端分流策略交互升级（`web/src/core/PolicyControlPanel.vue`、`web/src/core/FullBaseNetworkPanel.vue`、`web/src/core/types.ts`、`web/src/core/objects.ts`、`web/src/App.vue`）：
  - `POL-01` 新增实时运行状态卡片（国内双栈 IP 地址库版本与条目数、代理 TUN 交付与 D56 保护状态、双栈一级分流启停摘要、应急直连状态与快捷预设及跨页跳转）。
  - `POL-02` 接入 `/api/v1/runtime/status` 逐 WAN 双栈实时健康状态、角色标签、单 WAN 提示及严格主备切换说明（不做负载均衡）。
  - `POL-03` 修复原界面将 `OBJ-02` IP 地址组误写入 `src_cidr`/`dst_cidr` 导致后端校验失败的缺陷，升级为表格 + 抽屉编辑，独立绑定 `src_group`/`dst_group` 与 `src_cidr`/`dst_cidr`，补齐搜索、复制、目标 WAN 健康徽章及固定底部默认兜底行（跳 `POL-02`）。
  - `POL-04` 顶部增加 `POL-01` 实时状态条，抽屉独立支持 `src_group`/`dst_group`、`src_cidr`/`dst_cidr` 与三项动作（强制直连 / 交付代理 / 继承默认分流），补齐搜索、复制及固定底部默认兜底行（跳 `POL-01`）。
  - `POL-05` 保留基础版严格代理不可用诚实边界与后端拒绝，补齐本机运行、安装更新与代理外层出站职责矩阵及跨页跳转。
  - `POL-06` 补齐应急直连状态概览与一键撤销、源 IP + 目标 IP 联合路径推演及计划动作/最终生效路径对比展示，明确与 `NET-08`/`DIA-01` 分工。
- 独立验证与制品：全量 Go `-race ./...`（19/19 包）与 Web `typecheck`/`vite build` 通过；预检 DEB `0.23.0-base09-test8-preflight-pol1` SHA256 `354cd9bf7aee383f72ef91d1ea96d7cf7bd97cbfe04631bdf29a32964700f2d2`（无正式 ISO）。后续同日按用户反馈追加完成全对象引用与脏状态复位整改：
  - `POL-01` 开放直连 IPv4/IPv6 地址库选择（默认 `cn_ipv4` + `cn_ipv6`），修正 `/api/v1/objects/iplist/libraries` 数据读取；
  - `POL-03` 接入 `OBJ-08` 目的 IP 地址库（`dst_ip_list`，底层 `prerouting_line_mark` 集合打标 `0x2000+RouteTable` + `ip rule fwmark` 查表与健康故障切换）；
  - `POL-04` 接入 `OBJ-01` 设备组、`OBJ-02` IP 组、`OBJ-03` MAC 组、`OBJ-05` 端口组、`OBJ-06` 协议组、`OBJ-07` 时间组（含跨午夜双子句）与 `OBJ-08` IP 地址库（`nftables` `@iplist_<id>_v4/v6`，修正 `meta l4proto` 与 `tcp/udp dport` 冲突），并在 `OBJ-08` 列表页展示策略引用位置及删除拦截；
  - 全站 `useFormDirty` 升级为基准快照对比，根治“开关来回切 / 新增规则再删除后仍提示未保存更改”。
  - 追加预检 DEB `0.23.0-base09-test8-preflight-pol2` SHA256 `0453e1c303735553b4707ead89fd3320e7bb92cefd07037b699f317c3b9dbe01`，独立 Debian 13.8 KVM 实测 `iplist_cu_ipv4_v4` 集合、`prerouting_line_mark`、`ip -4 rule fwmark 0x20c9`、`prerouting_divert` 全对象规则、`policy/diagnose` 命中、HTTP 409 引用删除拦截及真实 Chromium 开关复位/复制删除复位/`OBJ-08` 引用展示全部通过，`ExitCode=0`、`OOMKilled=false`。证据位于 `out/base09/test8-pol-ui/`（`verify-report.json`、`verify-pol2-report.json`）。
- 延期与未规划：多 WAN 负载均衡/带宽叠加、DPI 应用协议分流、本机/更新严格代理（基础版无执行面维持拒绝）按既有权威边界维持不实施/延期。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器保持独立运行，未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未远程推送（跨电脑接力未就绪）。

## 2026-12-28 OBJ-01～OBJ-08 对象管理逐字段定向整改

- Antigravity 接续完成 `OBJ-01：终端及设备组`～`OBJ-08：IP 地址库` 逐字段核查与定向整改（依据 UI_SPECIFICATION §18～§21、PRODUCT_REQUIREMENTS §17～§18、FEATURE_MAP OBJ-01～08、D23/D24/UI-D11～14 及本地爱快 V4 对象管理帮助）。
- 后端域模型与校验（`internal/domain/objects.go`、`internal/domain/objects_test.go`）：`OBJ-01` 拒绝重复终端名、非 48 位 MAC、非法 IP 及控制字符备注；`OBJ-02` 补齐同族 IP 起止范围（如 `10.10.10.10-10.10.10.20`、`fd00:10::1-fd00:10::10`）校验并与 nftables 规则联动；`OBJ-03` 强制 48 位 MAC；`OBJ-04` 拒绝 URL/路径/端口/非首段通配符，支持精确、后缀与首段 `*.` 通配；`OBJ-05` 支持单端口、闭区间及 `tcp:/udp:/both:` 前缀（拒绝 `icmp:`）；`OBJ-07` 补齐星期枚举、`ValidFrom`/`ValidTo` 日期顺序校验、`StartTime==EndTime` 拒绝与备注字段。
- 前端对象管理（`web/src/core/objects.ts`、`web/src/core/ObjectsPanel.vue`、`web/src/core/types.ts`）：
  - `OBJ-01` 拆分为「终端档案」「设备组」双页签，关联实时只读 DHCP 租约与 ARP/NDP 邻居观测（未观测不等于离线），新增「从观测终端添加」预填选择器（不盲目合并）、设备组多选与空组警示、成员引用删除阻止及 JSON 导出/预检追加导入。
  - `OBJ-02`～`OBJ-06` 展示成员数、双栈族分类（`OBJ-02` IPv4/IPv6/双栈混合/空组）、实时规则引用数与行展开明细、被引用删除前端拦截、逐行/逗号批量粘贴自动去重规范化预览（`OBJ-06` 附标准协议快捷勾选）、语义边界提示及 JSON 导出/预检追加导入。
  - `OBJ-07` 展示跨午夜标签、中文周计划、日期范围、系统时区只读引用与基于本地时钟的当前时段匹配状态，编辑抽屉支持星期快捷选择与全天/日期范围输入，保留基础版尚未接入规则生效的诚实提示。
  - `OBJ-08` 复用既有 `IPListManager.vue` 多库/主备源/独立出站/3 版回滚/定时计划与命中查询闭环，完成实机接口与浏览器复核。
- 独立验证与制品：Go `-race`（`internal/domain`、`internal/adapter`、`internal/iplist`、`cmd/nexvia-api`）与 Web `typecheck`/`vite build` 通过；预检 DEB `0.23.0-base09-test8-preflight-obj1` SHA256 `25c4d68ed25ec2e196791cbc2dc26029577670dace656264b59398e98a3f1e8a`（无正式 ISO）。独立 Debian 13.8 KVM 实测 6 类非法对象 HTTP 400 拒绝、全套 `OBJ-01`～`OBJ-07` 与含 IP 范围的 ACL 规则真实下发 nftables、删除被 ACL 引用 IP 组返回 HTTP 409 `object_in_use_conflict`、`OBJ-08` 5 库接口正常、真实无头 Chromium 浏览器 `OBJ-01`～`OBJ-08` 全部通过；最终 8 核心服务 active，独立来宾正常关机退出 0、无 OOM。证据位于 `out/base09/test8-obj-ui/`。
- 延期与未规划：多级嵌套对象组、正则表达式域名匹配、DPI 应用协议分类及自动节假日时间同步按既有权威边界维持预留/延期；`OBJ-07` 规则执行接入留待 `POL`/`SEC` 后续阶段。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器保持独立运行，未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未远程推送（跨电脑接力未就绪）。

## 2026-12-28 NET-01～NET-04 基础网络页面逐字段定向整改

- Antigravity 接续完成 `NET-01：接口管理`、`NET-02：外网设置`、`NET-03：内网设置`、`NET-04：IPv6 设置` 逐字段核查与定向整改（依据 UI_SPECIFICATION §10～§13、PRODUCT_REQUIREMENTS §3/§9～§12、FEATURE_MAP NET-01～04、D12/D15/D16/D17/D19 及本地爱快 V4 内外网设置与 IPv6 设置帮助）。
- `NET-01：接口管理`（`internal/adapter/exec.go`、`web/src/core/types.ts`、`web/src/core/BaseRoutingPanel.vue`、`web/src/App.vue`）：`InterfaceSnapshot` 补充真实内核只读硬件与链路信息（MTU、双工 `duplex`、驱动 `driver`、硬件位置 `pci_slot` 及 `rx/tx_bytes`、`rx/tx_errors`，缺失保持未知不伪造）；前端新增物理网口摘要（总数/已连接/已绑定/空闲/逻辑接口/采样时间）、管理 UP/DOWN 与物理载波速率独立展示、行展开硬件与流量统计、诚实闪灯定位反馈条及「逻辑接口」全量只读视图（网桥/VLAN/PPPoE/TUN 真实类型、归属页跳转、不修改组件自有接口）。
- `NET-02：外网设置`（`web/src/core/BaseRoutingPanel.vue`）：新增已连接/未连接计数、采样时间、接入模式筛选、线路角色只读标签（默认主线/备用线路，跳 `POL-02`）、IPv6 PD 状态标签、行展开详情（路由表 ID、MTU/MSS、光猫直连不入 TUN 提示、只读健康探测及跨页跳转）、删除前跨模块引用阻止（`POL-02`/`POL-03`/`SEC-04`/`NET-07`）及 120 秒试生效入口；编辑抽屉补齐物理口占用状态、PPPoE 密码遮蔽提示、静态模式自动禁用 PD 及 IPv6 PD 开关入口。
- `NET-03：内网设置`（`web/src/core/BaseRoutingPanel.vue`）：补齐已实现的扩展 IP 网段（`extra_cidrs`）前端列表摘要、行展开详情与编辑抽屉动态输入（明确同二层不自动隔离或建 DHCP 池）；补齐搜索栏、跨 LAN 隔离摘要、DHCP/IPv6/VLAN 快捷跳转、成员物理口 MAC/速率/占用标注及删除前引用阻止（`NET-06`/`NET-07`/`SEC-05`）。
- `NET-04：IPv6 设置`（`web/src/core/FullBaseNetworkPanel.vue`）：顶部展示真实内核 `ipv6_forward` 状态、PD 协调摘要、采样时间及跳转 `NET-08`/`POL-02`/`SEC-04`；外网页签区分静态 IPv4 不支持 PD、线路角色、仅 PD 无 WAN GUA 正常提示、可复制长地址/前缀及 PD 提示快捷预设；内网页签新增单 `/64` 多 LAN 前缀不足警告（绝不静默扩大或开 NAT66）、内核全局前缀与弃用/首选寿命显示、以及自定义 RDNSS（`ipv6_dns_servers`，留空默认 `_link_local`）配置与脏状态联动。
- 独立验证与制品：Go `-race`（`internal/adapter`、`internal/domain`、`cmd/nexvia-api`）与 Web `typecheck`/`vite build` 通过；预检 DEB `0.23.0-base09-test8-preflight-net14` SHA256 `5c71ce5489246dea2ac5a0f2cf367c6b066dbe5c43280e0b0a2834c3cf2353ec`（无正式 ISO）。独立 Debian 13.8 KVM 实测 `NET-01` 真实驱动/PCI/MTU 回读与 virtio 诚实不支持闪灯反馈、`NET-03` 扩展网段 `10.10.11.1/24` 与 `fd00:10::1/64` 真实写入 `br_lan1` 内核接口、`NET-04` 自定义 RDNSS 持久化生效，以及真实无头 Chromium 浏览器 `NET-01`～`NET-04` 全页交互断言全部通过；最终 8 核心服务 active。证据位于 `out/base09/test8-net14-ui/`。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器保持独立运行，只读最新采样 UTC `2026-12-28T14:11:45Z`（elapsed 184932.84s，约 51h22m13s）、IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 核心服务 active，72h 尚未结束。未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未执行远程推送（跨电脑接力未就绪）。基础网络 `NET-01`～`NET-08` 八页逐字段整改已全部收口。

## 2026-12-28 NET-08：路由表逐字段定向整改

- Antigravity 接续完成 `NET-08：路由表` 逐字段核查与定向整改（依据 UI_SPECIFICATION §17、PRODUCT_REQUIREMENTS §16/§72、FEATURE_MAP NET-08、D22/UI-D10 及爱快 V4 IPv4/IPv6 路由表本地帮助）。
- 后端只读路由查询与规则采数（`internal/adapter/route_lookup.go`、`internal/adapter/exec.go`、`cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`）：`ReadRoutes` 统一使用 `ip -4/-6 -N -j rule show` 保留数字协议号（如 196/198）与全表路由；新增严格只读内核路径查询 `POST /api/v1/network/routes/lookup`（IPC `lookup_route`，全角色可用且强制 CSRF），通过 `ip -4/-6 -j route get` 执行纯 FIB 查询、不发探测包、不修改配置，校验同族源地址、`iif` 须配 `from` 及十六进制/十进制 `fwmark`，显式输出查询假设列表与动作分类（经网关/直连/本机/TUN 交接/黑洞拒绝/无路由不可达），同步补齐 OpenAPI 契约。
- 前端只读路由表、策略规则、路径查询与快照导出（`web/src/core/routeTable.ts`、`web/src/core/FullBaseNetworkPanel.vue`）：IPv4/IPv6 独立页签与清晰视图范围提示（简洁视图过滤 `local`/255 与广播/组播噪声，仅展示主要转发路由并注明非全量；高级视图展示全量路由表、类型/协议/作用域列及按内核优先级顺序排列的 IPv4/IPv6 策略选路规则区）；基于真实配置与内核表/协议证据识别来源（直连/WAN/PD/用户静态/TUN/其他组件/未知，未知来源不猜测且不生成配置跳转）；支持多条件筛选（关键字/接口/来源/路由表/类型）与重置、手动及可选 10s 自动刷新（默认手动）、行展开完整详情与归属页跳转（`NET-07`/`NET-02`/`NET-03`/`NET-04`/`POL-01`/`POL-02`）、同页只读路径查询抽屉（附跳转 `POL-06` 与 `DIA-01` 边界提示）以及带脱敏开关的只读诊断快照 JSON 导出（`nexvia-route-snapshot-v1`，明确不可写回或替代 `SYS-08` 备份）；全页无任何写入、删除或清空路由表操作。
- 独立验证与制品：定向 Go `-race`（含 `cmd/nexvia-api` OpenAPI 路由零差集校验与 `LookupRoute` 单元测试）与 Web `typecheck`/`vite build` 通过；独立预检 DEB `0.23.0-base09-test8-preflight-routetable1` SHA256 `db53b91bf2c2d56166e2019b276a8e0256adce94786792c7a664a5f39f5233f6`（无正式 ISO）。独立 Debian 13.8 KVM 实测 `GET /api/v1/network/routes` 返回真实多表（`201`/`local`/`main`）及双栈路由/规则（IPv4 37/规则 20、IPv6 19/规则 7）；`POST /api/v1/network/routes/lookup` 实测通过 IPv4 静态网关、带 `from+iif` 上下文、直连、本机、WAN 默认出口、IPv6 `fe80::250` link-local 网关、IPv6 不可达（返回内核错误而非 500）及 4 类非法参数 HTTP 400 拒绝，配置版本零变更。真实无头 Chromium 浏览器端到端完成登录、简洁视图与零写入检查、行展开来源核对、切换高级视图与 IPv4/IPv6 策略规则、搜索与重置、路径查询抽屉（可达与不可达）、脱敏诊断快照导出及跳转 `NET-07` 全部通过。最终 8 核心服务 active，来宾正常关机退出 0、无 OOM。证据位于 `out/base09/test8-route-table-ui/`（`kernel-verify.log`、`final-services.log`、`browser/verify.log`、快照 JSON 及 3 张截图）。
- 延期与未规划：OSPF/BGP 动态协议展示、列裁剪自定义持久化、多表动态 PD 与 TUN 启停联合交互按既有规划保留后续阶段验证，不纳入本轮新增写功能。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器保持独立运行，只读最新采样 UTC `2026-12-28T13:59:18Z`（elapsed 184149.69s，约 51h09m10s）、单一 Boot ID `05bc8a5f-a60e-41ea-a5dc-9177f5727ad4`、IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 项核心服务 active，72h 尚未结束。未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未执行远程推送（跨电脑接力未就绪）。基础网络 `NET-05`～`NET-08` 本轮逐页整改均已收口，等待用户确认下一任务。

## 2026-12-28 NET-07：静态路由逐字段定向整改

- Antigravity 接续完成 `NET-07：静态路由` 逐字段核查与定向整改（依据 UI_SPECIFICATION §16、PRODUCT_REQUIREMENTS §15/§72、FEATURE_MAP NET-07、D21/D79/D80/UI-D09 及爱快 V4 静态路由本地帮助 1.1～2.14 / Q1～Q10）。
- 模型与后端校验（`internal/domain/static_route.go`、`internal/domain/network.go`）：`StaticRoute` 扩展 `name`、`disabled`、`remark`（保持向后兼容）；严格校验目的 CIDR 归整（拒绝主机位未清零）、保留地址拒绝、显式逻辑出接口（禁止自动猜测并阻止删除被静态路由引用的 LAN/WAN）、PPPoE 承载口与会话接口 `nxppp<RouteTable>` 区分、Metric 范围（0–65535，0 为系统默认）、下一跳地址族/自环 IP/同网段可达性/IPv6 link-local 接口校验、本地直连子网重复拒绝、完全重复与同目的同等效 Metric（ECMP）冲突拒绝（允许合法最长前缀重叠与同目的不同 Metric 择优）、手动默认路由 `0.0.0.0/0` 与 `::/0` 对 `policy.default_wan`/WAN 默认选路的 D79/R08 冲突拒绝；新增管理网段重叠静态路由变更检测并接入现有 120 秒独立试生效看门狗。
- 执行与运行态回读（`internal/adapter/render.go`、`internal/adapter/exec.go`）：跳过停用静态路由；为 IPv4 直连无网关路由生成 `Scope=link`；为 PPPoE 会话接口 `nxppp<RouteTable>` 渲染静态路由；保留既有一级分流与策略路由边界（私网/ULA 静态路由走 `main` 表优先于 TUN，普通公网静态路由不绕过 `POL-01`）；`ReadRoutes` 增加 `sampled_at_utc` 与显式 `error` 语义以区分“未知”与“0”。
- Web 界面（`web/src/core/staticRoute.ts`、`web/src/core/FullBaseNetworkPanel.vue`、`web/src/core/types.ts`）：双栈统一列表与全部/IPv4/IPv6、接口、安装状态、关键字筛选；独立摘要计数（总数/已启用/实际已安装/未生效或异常，未知不显示为 0）与采样时间；行展开展示真实内核表/协议/目的/下一跳/接口/Metric/状态原因及跳转 `NET-08：路由表`/`POL-06：分流诊断`/`SEC-02：ACL`；宽抽屉支持名称、单族切换、IPv4 地址+掩码与实时归整 CIDR 预览、指定网关/直连接口切换、明确逻辑出接口下拉（含 UP/DOWN）、Metric、启停、备注及折叠高级手动默认路由开关；支持复制派生、批量启停/删除、JSON 导出与带新增/冲突/无效明细预检的追加导入。
- 独立验证与制品：全量 Go `-race ./...`（19/19 包）与 Web `typecheck`/`vite build` 通过；独立预检 DEB `0.23.0-base09-test8-preflight-staticroute1` SHA256 `085c169e0730a0084a2835f3342985c6b639eb195fd8ad6e40872813dbcf7b99`（无正式 ISO）。独立 Debian 13.8 KVM 实测通过 10 类非法/冲突拒绝（含 D79/R08 默认路由冲突、ECMP 冲突、自环网关、跨子网网关、主机位未清零等）、6 条双栈启用路由内核安装与 1 条停用路由缺席、真实 LAN 客户端经路由器转发的 IPv4 Metric 100 主路由 / `/25` 最长前缀重叠 / IPv4 直连 `Scope=link` / IPv6 `fe80::250` link-local 网关 HTTP 流量、停用主路由后内核清除并自动切至 Metric 200 备用、删除路由内核清除、以及管理网段重叠路由（`10.10.10.128/25`）直提被拒（HTTP 409）且 120 秒独立试生效看门狗在 128.27s 自动回退恢复原版本与内核表。真实无头 Chromium 浏览器端到端完成登录、摘要与真实状态、行展开、协议族筛选、新增归整预览与生效、刷新持久化、复制派生直连路由、JSON 导出、导入预检（1 有效/1 冲突/1 无效）追加生效、批量停用/删除与跳转 `NET-08` 全部通过。最终 8 项核心服务 active，独立来宾正常关机退出 0、无 OOM。证据位于 `out/base09/test8-static-route-ui/`（`install.log`、`dataplane-regression.log`、`final-services.log`、`browser/verify.log` 及截图）。
- 延期与未规划：黑洞/拒绝路由、OSPF/BGP 动态路由、ECMP 多路径等价路由、用户自定义路由表编辑、CSV/TXT 爱快专有格式导入导出及 IPv6 动态前缀引用联动按既有权威规划保留延期/预留，不纳入本轮实施。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 原 test8 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 容器保持独立运行，只读最新采样 UTC `2026-12-28T11:38:09Z`（elapsed 175290.88s，约 48h41m31s）、单一 Boot ID `05bc8a5f-a60e-41ea-a5dc-9177f5727ad4`、IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11`、8 项核心服务 active，72h 尚未结束。未操作 N3710/J4125，未构建正式 ISO，未提前合入 dev，未执行远程推送（跨电脑接力未就绪）。完成本页面后停止，等待用户确认下一任务。

## 2026-12-28 逐页面配置完善范围与 Antigravity 接力

- 用户明确下一轮目标为完善原权威文档已经确定的 NexVia 功能的设置、字段、显示与真实运行状态。爱快帮助文档作为逐字段交互参考，功能范围仍以现行权威文档为准；未确认功能、延期功能及未来规划维持原范围。详见 DEVELOPMENT §4。
- 本轮 Codex 停在交接节点。下一项为 `NET-07：静态路由`，由 Antigravity 接续；先对照 UI_SPECIFICATION §16、PRODUCT_REQUIREMENTS §15/§72、FEATURE_MAP NET-07、D79/D80 及本地静态路由帮助，核实实际模型、API、界面、执行及现存证据。按已确认能力整理字段缺口、说明不适用/延期项目，必要整改复用原生 Linux 路由与现有配置事务，再进行独立 Debian 数据面和交互验证。完成本页汇报后等待用户决定下一页。
- 维持 `BASE-09：基础系统集成、安装制品及隔离长稳` 与 `BASE-10：N3710 实机测试及长稳` 原有候选和双轨验收契约。独立预检与正式长稳证据分开。正式 ISO 构建、实机/生产操作、推送未授权的提交及合入 dev 均等待用户单独授权。当前代码检查点为 `fe983789eecedda285a3dc311bc2e0ae4687209c`，具体接力状态见 HANDOFF。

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
- `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 本轮经用户授权在开发源码启用 systemd-networkd 原生 `[DHCPv4] SendDecline=yes`，内部观测增加 DHCP 动态地址变化、原生冲突/租约事件独立持久记录。未更改严格出站和 PD；独立 Debian KVM 真实运行、首次获取冲突测试暴露 networkd 257.13-1~deb13u1 原生恢复缺陷，不能宣告通过。冲突撤销后原地址和实际双栈/DNS 自动恢复，脚本证据完整。下一正式候选仍受此项阻断，待用户决定官方稳定版修复回移或受控组件更新方案，不构建 ISO。
- test7 完整历史日志中 10.10.10.108 DHCP 获取记录11条、DoT down/up 各633条，未有当时的冲突 MAC/ARP 或 DHCPDECLINE 直接证据。可能同源，原约9分钟触发及历史整机卡死根因仍 UNKNOWN。保留原 test7 和 test8 固定制品与所有记录。
- `BASE-09：基础系统集成、安装制品及隔离长稳` test8正式虚拟机保持独立运行，不中断。实际独立预检证据及阻断详见 [单 WAN 周期性断流整改记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md) 最新小节。


## 最新 test8 固定候选和双轨验收

2026-12-26 用户授权锁定 test8。固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`，版本 `0.23.0-base09-test8`，ISO SHA256 `59f8e469d9d08c84287886220fb3ac3eacfdc58b09eaefa6fc2616527dc3b181`，基础 DEB SHA256 `eb3e6241e6087d371cbae93e911e04fc4a75a55b1444efd51e0f0e08c231be22`。洁净源码、离线依赖、Go race 与 Web typecheck/Vite 通过。UEFI/Legacy 离线安装、磁盘取消/确认及未选盘摘要、UEFI 实际控制台/HTTPS/浏览器/SSH、实际 DHCP/双栈/PD/DNS 联合切换和故障恢复、严格代理拒绝、两种持久化监测模式均完成定向冒烟。默认内核参数，journald 持久化及禁止整机休眠验证通过。
- `BASE-09：基础系统集成、安装制品及隔离长稳` 新 test8 正式72h 于 2026-12-26 19:51:28 CST 开始，独立 Docker 无外网 QEMU/KVM 容器 `nexvia-base09-test8-uefi-runtime`，Windows 独立保活 PID 4872，首采样正常，8 核心服务 active。结果待72h结束，禁止拼接时长或自动重启。
- `BASE-10：N3710 实机测试及长稳` 用户手动全新安装同一统一测试 ISO，按实际隔离拓扑启动随包内部监测及 Windows 外部监测后正式计时168h。实机尚未开始；历史整机卡死与约9分钟周期断流触发原因 UNKNOWN，test7 原始隔离 PASS/实机 FAIL 保留。实机外部真实拓扑监测、硬件空载复现仍待验证。不得提前合入 dev 或生产部署。
- 制品与证据详见 [双轨准备记录](reviews/BASE09_LONGSTABLE_RETEST_2026_12_22.md) 最新 test8 小节。本提交仅更新状态与证据索引，固定制品源码 SHA 不变。


已完成 `BASE-01：基础功能收口、可选组件隔离、独立基础制品` 的实际自验。已完成 `BASE-02：配置事务、试生效、持久化及失败回退` 的定向与离线 Debian 自验。用户已确认前两项成果，并授权连续推进 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 至 `BASE-08：SSH、本地维护、备份及恢复`。已通过 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 的隔离 Debian 定向验收，已通过 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 隔离 Debian 定向验收，已通过 `BASE-05：一级分流、对象、防火墙及 NAT` 的隔离 Debian 定向验收，已通过 `BASE-06：基础 DNS、上游切换及线路诊断` 的隔离 Debian 定向验收，已通过 `BASE-07：Web 日常使用、基础权限及凭据安全` 的隔离 Debian 定向验收，已通过 `BASE-08：SSH、本地维护、备份及恢复` 的隔离 Debian 定向验收。用户授权的六项连续开发任务已完成阶段自验，用户已确认前八项成果，正式授权 `BASE-09：基础系统集成、安装制品及隔离长稳`，分为安装、真实浏览器、整系统联动、故障恢复与连续 72 小时隔离长稳。治理依据见 [BASE-D01 至 BASE-D11](DECISIONS.md) 和 [验收契约](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)。

## 当前产品开发主线

1. 好用的软路由。基础网络、路由、一级分流、防火墙、NAT、基础 DNS、Web 管理。
2. 稳定的软路由。配置事务、故障恢复、备份恢复、维护入口、长期稳定运行。前两阶段可按实际依赖协同推进。
3. 增强网络能力。NexProxy、sing-box、二级分流、订阅、策略组及增强 DNS。
4. 丰富扩展能力。软件中心、Docker、Sub-Store、PaoPaoDNS、cloudflared、DDNS 及独立应用交付。
5. 完善系统运维。独立系统升级、可信发布、高级诊断及工程契约。

| 基础开发任务 | 当前状态 |
|---|---|
| BASE-01：基础功能收口、可选组件隔离、独立基础制品 | 正式基础 DEB 与隔离 Debian 基础冒烟通过 |
| BASE-02：配置事务、试生效、持久化及失败回退 | 原 T5 已复现并经离线 Debian 回归，配置故障和重启恢复自验通过 |
| BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换 | 隔离 Debian 定向验收通过：DHCP/静态 IPv4、双 PPPoE、单活双 PD 实包切换和回切、两类服务重启、停用 PD 恢复 |
| BASE-04：LAN、DHCP、网桥及 VLAN 稳定性 | 隔离 Debian 定向验收通过：多 LAN、Access/Trunk/Hybrid、隔离、续租、服务恢复、扩展网段、MAC/排除池和内核 VLAN 清理 |
| BASE-05：一级分流、对象、防火墙及 NAT | 隔离 Debian 定向验收通过：ACL、NAT、DNAT 绕过修复、回流、OBJ-08 内核集合及无代理直连回退 |
| BASE-06：基础 DNS、上游切换及线路诊断 | 隔离 Debian 定向验收通过：有序主备及回切、本地双栈解析、无泄漏、DoT 验证、严格拒绝明文、线路诊断 |
| BASE-07：Web 日常使用、基础权限及凭据安全 | 隔离 Debian HTTPS 定向验收通过：角色、CSRF、凭据、会话、TOTP、恢复码和 API 重启；浏览器逐页待验证 |
| BASE-08：SSH、本地维护、备份及恢复 | 隔离 Debian 定向验收通过：公钥/密码、预检回退、WAN 拒绝、密钥保留、age 加密备份、可信本地恢复、last-good、账号恢复 |
| BASE-09：基础系统集成、安装制品及隔离长稳 | WIP：最终测试 ISO 双启动离线安装、首次使用、基本 IPv4、对象实际浏览器 CRUD、加密备份下载上传及异机 WAN 重绑通过；双 WAN、DNS 主备、PPPoE、静态 IPv4、原生 PD 已实测；发现并修复管理回退及严格代理虚假接受，test5 新候选安装与定向实测通过，test5 长稳 FAIL（50h37m08s、两次 WAN/DNS 联合切换失败、WSL 关机中断）；定向整改真实回归通过，test7 固定源码 589d7bb0、双引导离线安装及真实浏览器/双栈 WAN/DNS 故障冒烟通过；按 BASE-D11 正式 72 小时隔离长稳于 2026-12-22 12:13:29 CST 重新开始，72小时隔离子项已于2026-12-25 12:13:50 CST PASS（72h00m20s、4301正常采样、3轮切换、15次租约更新、exit=0），N3710 168小时有效时长与最终结果 UNKNOWN，双轨尚未收口 |
| BASE-10：N3710 实机测试及长稳 | 用户已使用同 test7 ISO 实机运行，发现单 WAN 周期性断流；2026-12-23 获授权开展针对性整改及独立隔离回归，原候选不得据此判通过；test8-preflight 单 WAN IPv4 定向真实回归通过；用户确认 IPv6 专项审查并授权纳入 test8，完成 WAN 本机与 PD 出站解耦、唯一 IPv6 WAN 探测误判保护、运行态读取故障处理及真实 IPv6 回归，详见 [IPv6 定向整改记录](reviews/BASE10_IPV6_PD_REMEDIATION_2026_12_23.md)。test7 原长稳安排保留，建议 test8 固定候选待后续确认新 ISO 及验收安排，未操作 N3710，168 小时最终验收待完成 |

## 基础软路由实际使用验收清单

以下为 `BASE-09：基础系统集成、安装制品及隔离长稳` 和 `BASE-10：N3710 实机测试及长稳` 的目标，全部待按对应环境取证。

- 安装及管理。整盘 ISO 安装与 UEFI/Legacy 启动，默认管理地址 10.10.10.1，断网首次初始化，Web、SSH、本地控制台及重启配置恢复。
- 基础网络。WAN DHCP、静态 IP、PPPoE，LAN 多网口、网桥、DHCP 静态绑定与续租，IPv6-PD、RA、LAN 双栈，VLAN 隔离及光猫管理地址。
- 路由及分流。默认与静态路由，多 WAN 真实故障切换，IPv4/IPv6 出口策略、国内外 IP 一级分流、自定义分流与对象组、严格出口保持。
- 防火墙及 DNS。基础 ACL、WAN 入站保护、NAT、端口映射、基础 DNS 上游切换及本地域名解析，基础系统独立运行。
- 稳定性及维护。终端及线路状态、配置回退、备份恢复，WAN 断线、网桥变化及服务异常恢复，72 小时隔离长稳及 N3710 168 小时实机长稳。禁止用周期性重启掩盖故障。

以下审查阶段和技术交付记录供历史追溯。现行问题归属见 [审查整改追踪](AUD_REV_REMEDIATION_TRACKER.md)。

> **权威入口**：
> - 应用扩展架构、契约与四轨道规划：[APP_ARCHITECTURE.md](APP_ARCHITECTURE.md) | [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) | [APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)
> - 全局 UI 规范与对齐计划：[UI_GLOBAL_STANDARDS.md](UI_GLOBAL_STANDARDS.md) | [UI_TERMINOLOGY.md](UI_TERMINOLOGY.md) | [UI_COMPONENT_MATRIX.md](UI_COMPONENT_MATRIX.md) | [UI_ALIGNMENT_MATRIX.md](UI_ALIGNMENT_MATRIX.md) | [FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md) | [UI_ALIGNMENT_PLAN.md](UI_ALIGNMENT_PLAN.md)
> - UI 全局对齐最终回归报告：[UI_ALIGN_04_CROSS_REGRESSION_REPORT.md](reviews/UI_ALIGN_04_CROSS_REGRESSION_REPORT.md)
> - 产品界面一致性审查与 N3710 实机缺陷清单：[UI_IMPL_REV_AUDIT.md](reviews/UI_IMPL_REV_AUDIT.md)
> - `L4-Full` 离线 ISO 验收报告与 N3710 安装指南：[L4_FULL_OFFLINE_ISO_REPORT.md](reviews/L4_FULL_OFFLINE_ISO_REPORT.md)
> - 归档独立审查报告：[PRE_RELEASE_REVIEW.md](reviews/pre_release_a25edb0/PRE_RELEASE_REVIEW.md)（含 4 份子报告）
> - 同 SHA 交叉回归报告：[PRF_REV_CROSS_REGRESSION_REPORT.md](reviews/PRF_REV_CROSS_REGRESSION_REPORT.md)
> - 强制功能验收契约：[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02`）
> - 40 项缺陷整改计划与追踪矩阵：[PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md)

## 1. 历史基线与审查定界

- [x] **G1～G5 PoC 验证**（`27e164b`）：技术选型可行性前置验证（仅作选型依据，不冒充正式产品验收）。
- [x] **M0：工程蓝图最终收敛（`IMPLEMENTATION-REV` v2.0）**（`405b829`）：91 项追溯矩阵与公共集成契约冻结。
- [~] **R1-A～R5 及基础路由加固**（合入至 `dev` `a25edb0`）：建立了 Debian 控制面/非特权 API/Vue 3 离线页面/独立 Omnia 守护与双 DEB/本地仓基础，但经 `PRE-RELEASE-REV-01` 独立全面审查确认 **完整实现 0、部分实现 73、仅有骨架 16、预留 2**，存在 **40 项已确认缺陷（P0 5、P1 30、P2 5）**，**暂不具备**正式冻结、制盘或实机验收条件。
- [x] **PRF-00：发布前专项整改准备**（已合入 `dev` `5f72418`）：完成五份独立审查报告归档、40 项缺陷逐项源码复核、建立 [IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md) 与 [PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md)，并同步 `D81`/`ENG-D03`（取消 16GB 硬限制、Nexvia 与 Omnia 双轨并行）。

## 2. 发布前专项整改计划（PRF-01～PRF-REV）

- [x] **PRF-01：基础执行机制与安全修复**（已合入 `dev` `cc43925`）：完成 `I03` 门禁修复与 `A03/V01/A02/A06/A01/A08` 全部软件实现与 `L4-Stage` 验证。
- [x] **PRF-02：基础路由真实运行闭环**（已合入 `dev` `6b86bcf`）：关闭 `N01`–`N07`、`A04`、`A05`、`L01` 共 10 项基础路由缺陷并通过 `L3 + L4-Stage` 验证。
- [x] **PRF-03：双级分流与组件运行闭环**（已合入 `dev` `65f37d2`）：关闭 `V02`、`L02`、`L03`、`L04`、`L05` 共 5 项缺陷并通过 `L3 + L4-Stage` 验证。
- [ ] **PRF-04：Omnia 完整业务迁移（独立轨道，`D81`）**：`O01–O04` 继续保留追踪、不关闭不舍弃，但不阻塞 Nexvia 基础系统独立推进 `PRF-06`、ISO 交付与实机验收；完整产品发布仍须完成 Omnia 独立验收及集成验收。
- [x] **PRF-05：监控、运维及界面完善**（已合入 `dev` `576082b`）：关闭 `V03`–`V05`、`M01`–`M05`、`A07`、`A09` 共 10 项缺陷。
- [x] **PRF-06：DEB 与离线 ISO 交付闭环**（已合入 `dev` `41100f1`）：关闭 `I01`、`I02`、`I04`、`I05`（`traceroute` 依赖闭包、`Release` + `repo-manifest.json` SHA256 校验、UEFI+Legacy 强制引导注入与回读、`preseed` `sh -ec` 逐步校验、`/usr/share/nexvia/bootstrap/` 升级零覆盖、`/` + `/var` 双挂载峰值门禁），通过 `PRF06_DEBIAN13_DELIVERY_E2E: PASS`。
- [x] **PRF-REV：整改验收与交叉回归**（基于洁净 `dev` `41100f1` 完成，详见 [PRF_REV_CROSS_REGRESSION_REPORT.md](reviews/PRF_REV_CROSS_REGRESSION_REPORT.md)）：同一洁净提交与制品 SHA256 通过全量 Go `-race`（19/19）、OpenAPI 82 路由零差集、前端 0 漏洞零 CDN、I03 门禁与全部 4 套洁净 `debian:trixie` E2E 零回归，完成 A～I 九项准入重判；待用户授权 **`L4-Full` 断网 KVM 离线 ISO 验收** 或启动 **`PRF-04：Omnia 完整业务迁移（独立轨道，`D81`）`**。

## REF系列正式收口及后续规划映射（DOC-MERGE-01）
用户接受REF-04：NexVia 最终设计基线与增量实施规划 的 REFERENCE_DESIGN_FINALIZED_WITH_LIMITATIONS，确认方案B（四区段12模块）、S01～05、M01～05。A～H仅已有任务及未来依赖规划标签，非新任务、独立流程、实施授权。现行五阶段及BASE-D01～11保留。
| 工作包 / 目标 | 继承与复用 | 前置/实质补齐边界 | 风险、退出条件 / 授权 |
|---|---|---|---|
| A 基线衔接/整改收口 | BASE-09：基础系统集成、安装制品及隔离长稳；BASE-10：N3710 实机测试及长稳；BASE-D11；R01–R13及AUD/PRF | 第一优先核实现有固定候选、两轨结果及test8预检证据；不得混用或中断。只整理未关闭范围，不重新开发已证实机制 | 正式双轨同源同ISO连续72/168h及用户确认；任何失败留证并按现有授权整改；新ISO/设备/合入另授权 |
| B 基础网络配置与事务 | BASE-02：配置事务、试生效、持久化及失败回退；BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换；BASE-04：LAN、DHCP、网桥及 VLAN 稳定性；OPS-03：配置错误自动回退；networkd/pppd/bridge/tx | 已有闭环复用；仅相关角色互斥、MTU族校验与高风险影响反馈的未验证项；B作为后续变更门禁 | L3七维、适用L4-Stage，120秒及独立看门狗、三方失败注入；原功能不重做；需单独授权变更 |
| C IPv6/DHCP/DNS | BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换；BASE-04：LAN、DHCP、网桥及 VLAN 稳定性；BASE-06：基础 DNS、上游切换及线路诊断；AUD-R03：基础网络与 DNS 闭环；OPS-05：网口及多层次线路检测 | B已具资源/事务；单活PD现有机制、dnsmasq/Unbound/dnsdist继续，余项核查S04容量、寿命、状态及严格DNS出站。F08.2不实施 | L3/L4-Stage真实双栈、租约与DNS故障、严格拒绝；不改变BASE-09/10；后续个别改动另授权 |
| D 对象/路径/WAN/安全 | BASE-05：一级分流、对象、防火墙及 NAT；BASE-06：基础 DNS、上游切换及线路诊断；AUD-R04：NexProxy 完整业务与真实转发；OPS-06：规则引用与影响核查；N05/V01等原缺陷 | B、C契约可用；P0安全贯穿每批。仅现有需求缺口如五元组、域关联、双栈ACL及对象消费，经证据核对后定向完善；复用nft/RPDB/conntrack | L3/L4-Stage真实实包及失败注入，严格出站和管理保护，空组/时段，当前候选已完成项不重写；另授权 |
| E 监控、诊断、日常运维 | BASE-06：基础 DNS、上游切换及线路诊断；BASE-07：Web 日常使用、基础权限及凭据安全；BASE-08：SSH、本地维护、备份及恢复；OPS-04：终端快捷管理；OPS-05：网口及多层次线路检测；OPS-07：一键导出故障诊断包；OPS-08：定时、即时及延迟重启；OPS-09：网络唤醒 | B/C可靠运行状态，D规则观察；复用已有诊断包/ReadConntrack/SendWOL、日志；补真实实际出口关联、白名单脱敏与快捷操作；F35/F49不实施。调度不用于长稳自动重启 | L3权限/UI/真实来源、有界和设备差异；L4真实诊断、终端操作、计划重启/WOL独立验收；另授权 |
| F 代理扩展/升级/恢复 | BASE-01：基础功能收口、可选组件隔离、独立基础制品；BASE-08：SSH、本地维护、备份及恢复；APP-R01：应用平台真实安装执行与生命周期闭环；APP-R02：软件中心完整操作界面及前后端联动；NP-03：复用既有实现与模块边界完善；NP-04：分模块完整业务迁移；NP-05：独立发布、升级及应用平台集成验收；AUD-R04：NexProxy 完整业务与真实转发；AUD-R05：应用平台及独立交付；AUD-R06：NexVia 系统升级与工程收口；UPG-REV、OPS-01/02 | 基础不依赖组件，B/D出站安全；先核查原ProductUpgrader/appplatform/独立组件，保留BASE-D08服务端禁用直至验证。升级独立支线按原阶段要求，不等待E/G所有体验完善 | L3及独立L4-Stage旧到新升级/失败回退、组件装卸零破坏基础、签名与权限；正式完整产品仍需代理独立验收。仅用户授权实施 |
| G 导航与交互 | REF03-P01 B（本轮已确认）；BASE-07：Web 日常使用、基础权限及凭据安全；现有UI规范/FEATURE_MAP | 各业务规格/真实执行就绪可与相应批次协同，不机械等待其他模块。旧ID兼容、同一写入口、状态错误及隐藏延期；不重写业务 | L3真实浏览器正反权限、刷新/错误/旧链接、高风险回退；仅批准文档或方案并不授权改UI |
| H 全系统回归与长稳 | BASE-09：基础系统集成、安装制品及隔离长稳；BASE-10：N3710 实机测试及长稳；INST-R：交付证据补齐与磁盘口径修正；既有ENG-D02/03、D103、BASE-D11 | 每次最终候选影像源码洁净对应；UPG原门禁及真实完整产品独立组件证据在相应交付前完成。既有基础测试原样继续；新功能不扩大当前候选范围 | L4-Full/双轨同一制品，L5/L6独立授权与验收，失败不得晋级，保留原始原因及证据，重新按原门禁执行 |



原UPG-REV UPG-01～05、OPS-REV OPS-01～09完整要求见[产品需求](PRODUCT_REQUIREMENTS.md)及[原决策](reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md)。原完整产品最终新版ISO前升级关口保留，F40 P2不予降低，不中断当前基础测试。R01～13归并及关闭条件见[整改追踪](AUD_REV_REMEDIATION_TRACKER.md)，后续授权候选核查，现行范围不变。F35方案B、F49、F08.2延期；F41三类重启与F47.1 WOL保留，新增独立功能/任务0。

本地HEAD/参考75af1d812c5d01bbe1c00e92f11c7b626a05610e，test7固定589d7bb0d2939ebf49dfb6299f2df61a880b63c1，test8开发预检独立；最新测试最终结果UNKNOWN。原BASE-09：基础系统集成、安装制品及隔离长稳 与 BASE-10：N3710 实机测试及长稳 实际状态、顺序及同固定源码同ISO的72/168小时两轨不变；不新制ISO、操作设备、合入dev或发布。

2026-12-25 下一正式候选前必要整改：用户确认 `BASE-09：基础系统集成、安装制品及隔离长稳` test7隔离72h PASS，暂缓正式ISO及新双轨。`BASE-10：N3710 实机测试及长稳` 实际168h证据 UNKNOWN。已按现有R01～R13定向核查并完成基础防火墙、DNS、PD容量、限时ACL、运行状态及权威校验必要修复；真实隔离回归证据见 [整改追踪](AUD_REV_REMEDIATION_TRACKER.md)。R05 实际TTL/来源关联仍为下一候选准入阻断，正式候选 **NOT READY**，待确认适合的成熟组件/数据流方案；保留BASE-D11及后续规划。

2026-12-26 `BASE-09：基础系统集成、安装制品及隔离长稳` / `BASE-10：N3710 实机测试及长稳`：R05 域名关联整改与相关 DNS 兼容、严格出口和配置回退已完成独立 Debian 定向回归，参见 [当前准入分类及原始证据](AUD_REV_REMEDIATION_TRACKER.md)。建议进入下一固定候选审批。下一正式 ISO 尚未构建，同一固定制品隔离72h、物理168h BASE-D11 不变；待用户授权锁定构建及新双轨。test7 已确认历史隔离 PASS，N3710 168h 及周期触发原因仍 UNKNOWN。保留已有升级、运维、后续能力验收及延期范围。

2026-12-26 `BASE-10：N3710 实机测试及长稳`：test7 实机疑似整机失联，168h FAIL，89h02m09s 为日志覆盖时间而非连续有效验收。历史完整日志已审阅，DoT 约9分钟异常规律已确认，初始触发及整机失联根因 UNKNOWN。用户授权下一候选前补齐现有内外观测脚本，随基础 DEB 交付，持续记录网络/资源/内核与双栈策略证据，单独48h低干扰空载诊断。参见 [观测与双轨准备记录](reviews/BASE09_LONGSTABLE_RETEST_2026_12_22.md)。不构建正式 ISO、不操作设备、不改变硬件兼容参数。完成观测预检后停止等待下一任务授权。

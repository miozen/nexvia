# Nexvia IMPL-REV 正式产品代码与功能完整性审查报告

2027-01-02 [原生 DEB 依赖及运行状态复验](reviews/ANTIGRAVITY_NATIVE_DEB_DEPENDENCY_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-05：Debian 软件源及更新。AG-P1-06 真实 signed APT 依赖出站、失败新装清理及升级失败服务恢复子项通过，BASE-D08 门禁保留，整体 WIP。下一项 AG-P1-07 Cloudflared 配置与实际运行；AG-P1-08 DDNS 参数实效及其他交付待审查。

2027-01-02 [通用 Compose 初装及重新部署复验](reviews/ANTIGRAVITY_COMPOSE_INITIAL_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P1-05 剩余镜像清单确认、严格代理、双服务初装及真实失败补偿、离线归档子场景完成独立 Debian KVM 复验，整体 WIP；下一项 AG-P1-06 通用原生 DEB 依赖出站及实际状态。

2027-01-02 [Compose 生命周期解析与资源归属检查点](reviews/ANTIGRAVITY_COMPOSE_LIFECYCLE_PARSER_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P0-04 解析隔离延伸、AG-P0-05 新发现的顶层外部资源归属及 AG-P1-05 通用初装字段子项真实 Debian KVM 复验 PASS，真实双服务更新和事务回退复验通过。AG-P1-05 初装镜像信任、严格出站、失败补偿和 Web 联动仍 WIP。

2027-01-02 [组件配置事务及失败回退复验](reviews/ANTIGRAVITY_CONFIG_TRANSACTION_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P1-04 通用配置真实 Debian KVM Compose 启动失败、实际 systemd 重启失败、只读文件系统故障及持久日志恢复子场景 PASS，整体 WIP；下一项 AG-P1-05 通用 Compose 初装及 AG-P1-06～08 等。

2027-01-02 [Compose 校验隔离复验](reviews/ANTIGRAVITY_COMPOSE_VALIDATION_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理。AG-P0-04 原始 YAML dry-run 独立 Debian KVM 真实 UDS / Compose 校验正负场景通过，文件越界读取和远程 include 拒绝。整体 WIP，保留超级管理员门禁，后续 AG-P1-04 配置事务及 AG-P1-05 通用 Compose 初装。


2027-01-02 [扩展服务权限与诊断安全检查点](reviews/ANTIGRAVITY_EXTENSION_SECURITY_RETEST_2027_01_02.md)：SYS-03：组件管理中心、DNS-02：自建 DNS（PaoPaoDNS）、EXT-01：Sub-Store、EXT-02：Cloudflared 隧道、EXT-03：DDNS 动态域名。AG-P0-02 凭据投影及 AG-P0-03 诊断归属/探测和特权文件边界定向复验通过；实际独立 Debian KVM 受管 HTTP 服务成功、非受管端点拒绝、运行态日志秘密脱敏 PASS。整体 WIP，下一项 AG-P0-04 Compose 原始 YAML 特权解析隔离，后续配置事务及各组件实效审查。

2027-01-02 [组件 APT 安全升级与失败恢复检查点](reviews/ANTIGRAVITY_APT_UPGRADE_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-05：Debian 软件源及更新，AG-P1-02 独立 Debian KVM 真实签名 APT、断代理/坏签名拒绝、升级 v1→v2、v3 启动失败补偿、手动回退 v1 通过，16 次严格代理请求、direct 0；整体验收仍 WIP。继续优先复查新增 AG-P0-02 扩展服务凭据投影，再 AG-P1-04 配置事务、AG-P1-05 通用 Compose 初装及 AG-P1-06～08。

2027-01-02 [组件 Compose 多镜像升级与回退检查点](reviews/ANTIGRAVITY_COMPOSE_UPGRADE_RETEST_2027_01_02.md)：SYS-03：组件管理中心、SYS-04：Docker 管理，AG-P1-01 真实独立 Debian KVM 双服务旧到新及实际启动失败补偿 PASS，真实 Docker image ID 回读，最终 Go race 34/34、Go build、两前端构建和类型检查均通过。整体 WIP；继续 AG-P1-02 APT 出站/状态/恢复及新增 AG-P1-04 配置事务、AG-P1-05 通用 Compose 初装。
## 2027-01-01 独立专项整改追溯

当前 NexProxy 迁移及 SYS-10：计划任务、LOG-06：消息通知仍为 L2/WIP，第一批安全专项代码整改及实际子项测试证据见 [P0 检查点](reviews/NEXPROXY_P0_RETEST_2027_01_01.md)，O01～O04 和原 91/40 验收项保持追踪。后续 P1/P2 与 Antigravity 基础交付审查见 [用户确认清单](reviews/NEXPROXY_ANTIGRAVITY_REMEDIATION_PLAN_2027_01_01.md)。


第二批 P1 代码检查点及离线复验见 [P1 检查点](reviews/NEXPROXY_P1_RETEST_2027_01_01.md)。全仓 race 34/34 通过，原版脚本兼容、真实核心、通知网关与系统调度场景保留 WIP；下一步第三批 P2 及 Antigravity 全量交付审查，已定位组件更新信任及多镜像升级问题。

第三批 P2 优化代码及离线证据见 [P2 检查点](reviews/NEXPROXY_P2_RETEST_2027_01_01.md)，主界面及 NexProxy 最大 JS chunk 均小于 500 kB，构建无警告，OpenAPI 实际 226/226 零差集。浏览器与 Debian 统一实效验证保留，进入 Antigravity 全量交付审查及整改。

Antigravity 组件管理安全整改阶段接力点见 [组件安全检查点](reviews/ANTIGRAVITY_COMPONENT_SECURITY_2027_01_01.md)，DEB 精确摘要确认与实际隔离 Debian 安装→升级→回退→卸载子项通过，来源持久化及 APT 包身份已加固。AG-P1-01 多服务镜像及 AG-P1-02 出站/状态等剩余先行，全面审查与 P1/P2 真实运行态未关闭。额度中断后从当前任务分支和本清单继续。
- 2026-12-30 `BASE-09：基础系统集成、安装制品及隔离长稳` test9 固定 `e051e8f` 实际 Legacy/UEFI 安装冒烟及真实 DHCP、双栈 PD/DNS、主备切换/回切、严格出站和监测脚本预检通过，72h 已正式 RUNNING（尚未终态），适用证据见 [候选报告](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。旧 test8 72h PASS 保留；`BASE-10：N3710 实机测试及长稳` 同制品168h待用户安装起算，原功能/缺陷成熟度及正式双轨门禁保留。

- 2026-12-29 `SYS-03：组件管理中心`、`SYS-04：Docker 管理`、`SYS-05：Debian 软件源及更新` 定向复验（R09/L04、R10/SYS-D01）：最终隔离 Debian 13.8 实测 URL 预检非法模式、失效代理及重定向零直连，BASE-D08 API/ctl 写门禁实际拒绝；签名源校验、获取故障回退、Docker APT 索引/配置写入/包下载/systemd 启动四轮真实故障、实际实包重试和重启恢复通过，85/85 双栈/DNS 采样及 SQLite/last-good/nft 摘要一致；全量 Go/Web/OpenAPI 通过。本轮专项准入 PASS，可提请锁定下一统一候选。见 [专项准入复验报告](reviews/SYS_D01_CANDIDATE_GATE_REMEDIATION_2026_12_29.md)。保留固定 test8 72h 正式 PASS 及 91 项功能、40 项原缺陷成熟度和其他正式物理/生产验收条件。

- 2026-12-29 `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8（`cbda1003`）的 72h 隔离真实长稳经用户正式确认 PASS；与 N03/N04/N07/L01 等相关双 WAN、原生 IPv6、DHCP/DNS 及服务连续性证据见 [正式验收报告](reviews/BASE09_TEST8_ACCEPTANCE_2026_12_29.md)。当前源码 `0d263a9` 全量 Go race/Web/OpenAPI 通过；R09/L04 新在线预检未知出站模式直连失败已真实重现，R10/SYS-D01 公共 Docker 安装隔离及软件源回退闭环待验证。下一统一候选 NOT READY；原 91 项功能和 40 项缺陷成熟度及物理机/生产验收条件保留。

- 2026-12-28 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 中 `NET-06：VLAN 管理` 取得适用的 L4 定向实测：物理口及内核真实标签拓扑、原生/PVID、停启及残留、三种 WAN VLAN 接入、IPv6-PD 源前缀、严格故障恢复、实际管理失联回退及 Web 日常操作。两项运行态缺陷及真实证据见 [HANDOFF](HANDOFF.md)，固定正式 test8 及历史裁决不变，未提升实机或正式长稳等级。

- 2026-12-28 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 中 `NET-05：DHCP 服务` 定向开发预检 dhcp4：已取得适用 L4 独立 Debian 真实 DHCP ACK、地址池容量和静态租约、按池/终端 DNS 及网关、Option 121 客户端数据面、接入控制、实际回滚及 Web 交互证据。原实机、长稳、后续功能及未验证专项匹配条件保留，详见 [HANDOFF](HANDOFF.md)。

- 2026-12-19 `BASE-09：基础系统集成、安装制品及隔离长稳` 定向证据：test5 ISO 源码 `878805cb96a77641a94248bd9af5df2f59c69197`，实际双引导安全选盘离线安装、HTTPS 管理失联 120 秒独立回退（131.5 秒实际恢复）、严格出站未实现时拒绝提交、真实 DNSSEC 有效与坏签名、Web 加密备份下载上传异机 WAN 重绑、TOTP/SSH 与基础双栈联动已实测。原审查成熟度和未关闭问题保留，72 小时、实机及生产验收未完成，详细证据见 [HANDOFF](HANDOFF.md)。

- **审查日期**：2026-12-13
- **审查基线**：`dev` 分支最新提交 `2946560`（`origin/dev` 同步基线）
- **审查依据**：[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)（V0.75）、[IMPLEMENTATION_TRACEABILITY_MATRIX.md](IMPLEMENTATION_TRACEABILITY_MATRIX.md)（91 项实施追溯矩阵）、[UI_SPECIFICATION.md](UI_SPECIFICATION.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md)（v2.0）、[DECISIONS.md](DECISIONS.md)（D01–D80 / POC-D01–D25）
- **审查方法**：直接逐文件核查 `cmd/`、`internal/`、`api/openapi.yaml`、`web/src/`、`packaging/`、`*_test.go`、`.github/workflows/` 与 `evidence/` 真实源码与制品，不以 `CURRENT_PLAN.md`、`HANDOFF.md` 或 CI 绿灯作为功能完成依据。

- 2026-12-18 现行 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 定向复验（NET-02、NET-04、POL-02、POL-03）：干净候选 `eddd836` 在隔离 Debian KVM 实测 DHCP/静态 IPv4、双 PPPoE IPv6CP/PD、IPv4 主备及回切、严格与非严格出口、双 PD 重新通告与弃用、原生 IPv6 实包无 NAT66、两类服务重启及停用 PD。保留全功能及物理机验收的未验证项，详见 [HANDOFF](HANDOFF.md)。

- 2026-12-18 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 定向复验（NET-03、NET-05、NET-06）：干净源码 `0d91b5f` 隔离 Debian 实测同桥多口、Access/Trunk/Hybrid、非授权标签拒绝、跨 LAN 隔离、真实 T1 续租、按 LAN 开关和 MAC、排除池、扩展网段网关、服务恢复及内核 VLAN 清理。保留物理环境及长稳未验证项。

- 2026-12-18 `BASE-05：一级分流、对象、防火墙及 NAT` 定向证据（SEC-02、SEC-03、SEC-04、OBJ-08、POL-01、POL-04）：干净候选 `07258a5` 已在隔离 Debian 使用实际客户端及服务端 HTTP 流量验证 ACL 顺序和空对象、NAT 豁免、静态/DHCP WAN 转发回流、拒绝绕过 DNAT 和管理地址误映射、IP 库双栈内核集合导入与回退、无可选代理时一级分流直连。保留真实代理、全部双栈安全、实机与长稳验收条件。

- 2026-12-18 `BASE-06：基础 DNS、上游切换及线路诊断` 定向证据（DNS-01、DNS-03、DNS-05、DNS-06、DNS-07、DIA-01、DIA-03）：干净候选 `17b10a8` 隔离 Debian 实测有序主备、上游进程故障和自动回切、A/AAAA/CNAME 本地解析、外部回环重绑定拒绝、私有域不外泄、真实 DoT 证书验证失败及恢复、无明文降级、DNS 响应码及实际策略网关诊断。保留 DNSSEC 完整签名、所有策略场景、实机与长稳验收条件。

- 2026-12-18 `BASE-07：Web 日常使用、基础权限及凭据安全` 定向证据（SYS-07、SYS-09）：干净候选 `5fa3ef3` 隔离 Debian 实测 HTTPS、三角色、CSRF、会话凭据保护、最后可用管理员、配置秘密遮蔽、账号及会话撤销、TOTP 强制登录及一次性恢复码、API 重启持久化。Vue 类型检查、构建通过；保留逐页浏览器、实机和长稳验收条件。

- 2026-12-18 `BASE-08：SSH、本地维护、备份及恢复` 定向证据（SYS-08、SYS-09、SYS-11）：干净候选 `32e70ea` 在隔离 Debian 实测 OpenSSH 公钥/密码独立认证、WAN 拒绝、无效密钥与预检失败保留旧认证、停用保留钥匙、age 备份加密验证及真实恢复、损坏拒绝、root 本地恢复授权、真实 DNS 配置 last-good 恢复及 Web 账号重置旧会话撤销。最终来宾正常关机、探针退出 0。完整异机备份往返、全备份范围、实机及长稳仍待验。

---

## 1. 核心结论

### 1.1 关键问题回答：Nexvia 当前是否能在不安装 Omnia、Docker 及其他扩展组件的条件下独立承担爱快的基础路由职责？

**明确结论：否，当前尚不能独立承担爱快的基础路由职责。**

原因如下（均由源码直接证实）：
1. **无真实 Linux 网络/防火墙/DNS 执行闭环**：`cmd/nexvia-ctl/main.go` 仅把 `BaseConfig` 写入 SQLite 与 `last-good` JSON；仅在传入可选调试参数 `-render-dir` 时写出 4 类配置文件，**完全没有**写入 `/etc/systemd/network/`、`/etc/nftables.conf`、`/etc/dnsmasq.d/`、`/etc/unbound/`，也**完全没有**调用 `networkctl`、`ip`、`nft -f`、`pppd`、`systemctl reload/restart`、`sysctl` 等真实系统应用与状态回读逻辑。
2. **核心基础路由渲染严重不完整**：`internal/adapter/render.go` 未渲染任何 WAN 配置（DHCP/PPPoE/静态 IP 均无 `.network` 与 `pppd` 拨号配置）、未创建 LAN 网桥 `.netdev` 与物理口绑定、未渲染 VLAN（802.1Q）、未渲染 IPv6-PD/RA/SLAAC、未渲染 DHCP 地址池/静态租约、未渲染自定义 ACL、未渲染端口映射 DNAT/Hairpin、未渲染多 WAN 健康探测与线路分流、未渲染一级 CN IP 集合与标流规则。
3. **Web 管理台几乎无业务页面**：`web/src/App.vue` 除登录页与 `PRO-*`（挂载静态占位 `OmniaWorkspace`）外，其余全部 81 个菜单项（79 个有效菜单 + 2 个禁用预留项）全部渲染同一张 6 字段系统信息卡片，**无任何基础网络、对象、策略、安全、DNS、监控、诊断、日志、系统管理表单与操作**。
4. **DEB 安装与开机自启无法形成可访问管理闭环**：`packaging/deb/build_debs.sh` 中 `nexvia-api.service` 未传 `-web-dir /usr/share/nexvia/web`（静态 SPA 未挂载）、默认仅监听 `127.0.0.1:8443` 明文 HTTP 且 `CookieSecure=true`、未配置 TLS、`auth.Manager` 用户与会话全在内存中（无首次初始化接口且重启即丢失）、`nexvia-api`/`nexvia-ctl` 以 root 运行未做特权隔离，且 `nexvia-base` 缺少 `unbound`/`dnsdist` 等依赖。

---

## 2. 七项重点专项核查发现

### 2.1 `web/src/App.vue` 及前端业务页面、API 缺口
- **证据**：[web/src/App.vue](../web/src/App.vue)、[web/src/core/nav.ts](../web/src/core/nav.ts)、[cmd/nexvia-api/main.go](../cmd/nexvia-api/main.go)、[api/openapi.yaml](../api/openapi.yaml)。
- **事实**：
  - `web/src/` 全量仅 7 个文件：`main.ts`、`App.vue`、`core/api.ts`、`core/nav.ts`、`modules/omnia/{OmniaMount.vue,OmniaWorkspace.vue,types.ts}`。
  - `App.vue` 第 46–62 行：`activeId.startsWith('PRO-')` 渲染 `<OmniaMount>`，其余全部 81 项（`OVW`/`MON`/`NET`/`OBJ`/`POL`/`SEC`/`DNS`/`EXT`/`DIA`/`LOG`/`SYS`）共用同一个 `<el-card>`，仅展示 `/api/v1/overview` 的 6 个字段（`hostname`、`api_version`、`go_version`、`omnia_installed`、`backup_key_hint`、`session.role`）。
  - `nexvia-api` 共仅 13 条路由（其中 `openapi.yaml` 仅文档化 11 条，遗漏 `/api/v1/components` 与 `/api/v1/ops/diagnostics/subnet`）；**缺少** `GET /api/v1/config/base`（前端连当前配置都读不到）、无各领域细粒度只读/写 API、无实时运行态接口（物理网口、WAN 状态、DHCP 租约、路由表、ARP/NDP 邻居、连接跟踪、资源与日志流、诊断执行、组件安装卸载、备份下载恢复、首次初始化等）。

### 2.2 `cmd/nexvia-ctl/main.go` 配置保存、渲染与真实 Linux 网络应用的缺口
- **证据**：[cmd/nexvia-ctl/main.go](../cmd/nexvia-ctl/main.go)、[internal/tx/tx.go](../internal/tx/tx.go)。
- **事实**：
  - `nexvia-ctl` 仅注册 4 个 UDS 动作：`health`、`commit_base_config`、`begin_trial`、`confirm_trial`；甚至没有 `get_base_config`、`get_runtime_state`、`rollback` 等动作。
  - `commit_base_config`（第 71–94 行）仅写入 SQLite `config.db` 与 `last-good` JSON；`writeRendered()` 仅在启动参数 `-render-dir` 非空时才执行（且 `nexvia-ctl.service` 未传 `-render-dir`）。**零系统命令执行**（无 `nft -c -f` 预检、无 `nft -f` 加载、无 `networkctl reload`、无 `systemctl reload dnsmasq/unbound/dnsdist`、无 `pppd` 控制、无 `sysctl` 下发）。
  - `begin_trial`（第 95–116 行）仅写入 `trial_unconfirmed.json` 和 `active.json`，**未触发真实候选配置应用**，也**未启动独立 `systemd-run` 120s 回退看门狗**（`nexvia-rescue -mode watch-trial`）。
  - `AllowedUIDs: map[uint32]bool{uid: true}`（第 61 行）：仅放行与 `nexvia-ctl` 自身同 UID 的调用方。一旦按安全规范将 `nexvia-api` 降权为 `User=nexvia` 而 `nexvia-ctl` 运行在 `root`，所有 API 到控制面的 UDS 调用将直接报 `peer_uid_denied`。

### 2.3 `internal/adapter/render.go` 对核心路由能力的实际覆盖情况
- **证据**：[internal/adapter/render.go](../internal/adapter/render.go)（全文件仅 140 行）。
- **逐项覆盖核查**：
  - **WAN DHCP / PPPoE / 静态 IP**：**未覆盖**。`RenderNetworkd` 仅遍历 `cfg.LANs`，完全不生成任何 WAN `.network` 文件，也不生成 `pppd` 拨号配置（`/etc/ppp/peers/`、`chap-secrets`）或光猫管理访问路由；仅在 `RenderNftables` 中写了 WAN `input_guard`/`forward_guard`、`PPPoE MSSClamp` 与 `masquerade`。
  - **LAN 网桥与物理口绑定**：**极不完整**。仅输出 `20-nexvia-<bridge>.network`（含 `Address=`），未生成 `.netdev` 建桥文件，未生成物理成员口 `Members` 的 `Bridge=` 绑定 `.network` 文件。
  - **VLAN（802.1Q）**：**未覆盖**。`cfg.VLANs` 在 `render.go` 中完全未被读取。
  - **IPv6-PD / RA / SLAAC**：**未覆盖**。`WAN.EnableIPv6PD`、`LAN.IPv6PrefixHint` 均未被读取，无 `DHCPv6PrefixDelegation` / `IPv6SendRA` / `radvd` 渲染。
  - **DHCP 地址池与静态保留**：**未覆盖**。`LAN.DHCPStart` / `DHCPEnd` 在 `RenderDnsmasq` 中完全未被使用（`dnsmasq.conf` 无 `dhcp-range`、`dhcp-host`、interface 隔离等指令）。
  - **ACL 规则**：**未覆盖**。`cfg.Security.ACLRules` 在 `RenderNftables` 中完全未被渲染。
  - **NAT 与端口映射（DNAT/Hairpin）**：**部分/未覆盖**。仅渲染了基础 IPv4 `masquerade`（无自定义 SNAT/豁免）；`cfg.Security.PortForwards` 完全未被渲染（无 `prerouting` DNAT、无 `forward` 放行、无 Hairpin NAT 控制）。
  - **多 WAN 与线路分流**：**未覆盖**。`RenderNetworkd` 仅硬编码绑定 `cfg.WANs[0].RouteTable`；`Policy.BackupWANs`、`Policy.LineRules`、健康探测与静态路由 `cfg.StaticRoutes` 均未被渲染。
  - **双栈一级分流**：**仅有骨架**。`RenderNftables` 仅定义了 `dom_direct_v4` 与豁免规则（`ct mark 0x40`、`ff00::/8`、本地地址），**既没有** `cn_ip_v4`/`cn_ip_v6` 集合，**也没有** `meta mark set 0x10` 标流动作，无法将国外流量交接至 `px_in`；`dnsdist` 渲染器根本不存在。

### 2.4 组件管理、监控、诊断、日志、升级、备份、初始化及救援模块的真实执行与接入情况
- **组件管理（`internal/components/manager.go`）**：纯内存状态表 + 磁盘余量/SHA256 参数检查 + 目录清文件函数；**无** `apt`/`dpkg`/本地仓安装卸载逻辑、无 `systemd` 启停、无 Docker/PaoPaoDNS/Sub-Store/cloudflared/DDNS 真实部署与配置渲染；API 仅只读 `GET /api/v1/components`，无写入接口，无 UI。
- **监控/诊断/日志/计划任务（`internal/ops/ops.go`）**：仅 136 行纯算法辅助函数（`DeltaU64`、`ClampCaptureBounds`、`CalculateSubnet`、`PruneLogBudget`、`AlertDeduper`、`PlanMissedCatchup`、`BoundedPool`）；**无** `/proc/net/dev`、`conntrack`、`ip neigh`、`journalctl`、`ping`、`traceroute`、`tcpdump`、`dig`、WOL、`speedtest` 等任何真实系统采集或执行；仅 `CalculateSubnet` 接入了 `GET /api/v1/ops/diagnostics/subnet`，无 UI。
- **升级（`internal/upgrade/upgrade.go`）**：具备制品元数据校验、内核保留检查、UI 软链原子切换、控制面升级状态机与回滚回调框架；但**无** `apt` 调用、无真实升级包下载/解包/服务重启编排，未接入 API 与 UI。
- **备份（`internal/backup/backup.go`）**：具备真实的 `filippo.io/age` scrypt 加解密、防路径穿越/符号链接/超限恶意 `tar.gz` 拦截、异机网卡角色重绑与 7 份原子留存；但**未集成**真实 `config.db`/系统配置打包与恢复落地流程，未接入 API 与 UI。
- **初始化（`internal/initwizard/wizard.go`）**：纯内存校验状态机（106 行），未持久化初始化标志、未创建持久化超管账号、未写入初始 `10.10.10.1/24` 配置，未接入 API 与 UI。
- **离线救援（`cmd/nexvia-rescue/main.go`）**：独立二进制具备 `status`/`emergency-enter`/`emergency-exit`/`watch-trial`/`boot-reconcile`/`emergency-restore`/`decrypt-verify`；但 `watch-trial`/`boot-reconcile`/`emergency-restore` 仅覆盖 `active.json` 文件，**未重新渲染并重载 Linux 网络/nftables/DNS**，也未配套 systemd 开机单元。

### 2.5 Omnia 原有功能迁移完整性审查
- **已有真实 Go 业务实现（部分）**：
  - `internal/omnia/convert/`：纯 Go 实现 `ss`/`vless`/`trojan`/`vmess`/`hysteria2` URI、Base64 订阅、单行流式 Clash YAML、sing-box JSON 与表单节点解析，以及过滤/重命名/去重/区域标签/排序算子与 `sing-box` outbounds 渲染（注：块式多行 Clash YAML、脚本算子、Sniffer/Traffic 模块、完整原 Omnia 策略模板尚未覆盖）。
  - `internal/omnia/runtime/`：`ProfileManager`（多 Profile 持久化、`x_rule` 剥离、`default_domain_resolver` 注入、预检失败保留旧版）、`RuleSetManager`（本地校验与 last-good 保护）、`NotifyDispatcher`（内存去重与凭证脱敏）。
  - `internal/omnia/store.go` & `singbox.go`：独立 `/var/lib/nexvia-omnia/` 存储、D75 独立 JSON 备份导出、以及调用外部 `sing-box check -c` 预检。
- **占位界面、样例数据与模拟/缺失能力**：
  - **前端全为静态占位 + 样例数据**：[web/src/modules/omnia/OmniaWorkspace.vue](../web/src/modules/omnia/OmniaWorkspace.vue) 未调用任何后端 API，`sampleNodes` 为硬编码 `HK-SS-A` / `JP-VLESS-A`，`diag` 为硬编码 `HEALTHY`，所有单选框与输入框均无提交逻辑；且标签页编号与 91 项矩阵错位（如 `PRO-05` 标成 Profile/规则集、`PRO-10` 未映射）。
  - **API 代理层缺失**：`nexvia-api` 仅提供 `GET /api/v1/components/omnia/status`（仅 `os.Stat` 检查 socket 文件是否存在），未将 `nexvia-omnia` 的 12 个 UDS 动作暴露为受 RBAC/CSRF 保护的 REST API。
  - **无真实 `sing-box` 进程与数据面管理**：`internal/omnia` 仅做 `sing-box check`，**没有**启动/停止/重载/守护 `sing-box` 进程，没有拉取远程订阅或规则集 HTTP 客户端，没有 Clash/gRPC 面板实时连接探测，`handleApplyHandoff` 仅修改内存布尔值而不操作 `ns_proxy`/`tun0`，`handleDiagnostics` 仅根据请求传入布尔值返回分类字符串而非真实探活。

### 2.6 DEB 安装包、systemd 服务、权限隔离与首次访问闭环核查
- **证据**：[packaging/deb/build_debs.sh](../packaging/deb/build_debs.sh)、[packaging/iso/preseed-nexvia.cfg](../packaging/iso/preseed-nexvia.cfg)、[packaging/iso/build_iso_recipe.sh](../packaging/iso/build_iso_recipe.sh)。
- **关键缺口**：
  1. **依赖不闭环**：`nexvia-base` `Depends` 仅列 `nftables, dnsmasq-base, ppp, chrony, iproute2`，缺少 `unbound`、`dnsdist`、`conntrack`、`ethtool`、`tcpdump` 等核心基础路由与诊断依赖。
  2. **权限隔离未落地**：`nexvia-api.service` 未设置 `User=nexvia`、`NoNewPrivileges=yes`、`CapabilityBoundingSet=`；且 `nexvia-ctl`/`nexvia-omnia` 的 `AllowedUIDs` 仅允许同 UID，需改为基于 `nexvia` 组/专用 UID 白名单协作。
  3. **Web UI 无法访问**：`nexvia-api.service` 未传 `-web-dir /usr/share/nexvia/web`；默认监听 `127.0.0.1:8443` 明文 HTTP（既非 `10.10.10.1` 也非 HTTPS），且 `CookieSecure=true` 导致浏览器在明文 HTTP 下无法回传会话 Cookie。
  4. **无首次管理员初始化与持久认证**：`auth.Manager` 无 SQLite 持久化，重启即清空用户；安装后无初始化向导入口，管理员无法登录。
  5. **ISO preseed 违反选盘保护与 SSH 默认关闭约束**：`preseed-nexvia.cfg` 自动确认分区擦盘（`partman/confirm boolean true`），违背 `SYS-07`“禁止自动跳过选盘”；默认安装 `ssh-server`，违背 `D76`/`SYS-09`“SSH 默认关闭”；且 `build_iso_recipe.sh` 未在引导配置中注入 `preseed/file=/cdrom/preseed.cfg`。

### 2.7 已有自动化测试与实机证据的真实范围核对
- **Go 自动化测试（共 17 个包、21 个 `Test*` 函数）**：全部为**纯内存/临时目录单元测试、字符串断言或 UDS mock 契约测试**（详见下表证据列），**没有任何一项测试**执行真实 Linux 网络接口配置、真实 `nft -f` 转发验证、真实 `pppd`/`DHCPv6-PD`/`dnsmasq`/`unbound`/`sing-box` 运行进程或真实浏览器 E2E 渲染。
- **前端检查（`.github/workflows/go-ci.yml`）**：仅执行 `npm run typecheck`、`npm run build` 和检查 `dist/` 无 `https?://` 外链，无任何组件单测或浏览器 E2E 测试。
- **DEB E2E 脚本（`packaging/omnia/verify_omnia_deb_e2e.sh`）**：仅构建 DEB、生成本地仓索引、验 SHA256、解包运行 `nexvia-omnia -version`，**未**在 Debian 环境执行 `dpkg -i` 安装、服务启动、HTTP 访问或功能联调。
- **历史 PoC 证据与正式产品实机验收混淆**：`evidence/` 目录仅包含 `poc-00c-h` 与 `poc-01`～`poc-05`（G1～G5 历史技术可行性 PoC 证据），**不存在任何 M1～M5 或 OM-1～OM-5 的正式产品实机验收证据**。此前 `HANDOFF.md` 中“M1～M5 与 OM-1～OM-5 全部实机联调均已 PASS”的表述不实，必须纠正。

---

## 3. 全部 91 项产品功能实际实现状态矩阵

### 3.1 综合状态统计（总计 91 项）

| 综合状态 | 数量 | 说明 |
|---|---:|---|
| **完整实现** | **0** | 无任何功能同时具备完整业务模型、真实系统执行、API、Web UI、自动化测试与实机验收 |
| **部分实现** | **27** | 具备较完整模型/算法/局部渲染器/部分 API 或独立工具，但缺真实系统落地或 Web UI 闭环 |
| **仅有骨架** | **29** | 仅有结构体字段、简单辅助函数或零散占位，缺核心业务逻辑与系统执行 |
| **尚未实现** | **33** | 无独立领域模型、无后端业务、无系统执行、无 API、无前端页面 |
| **预留** | **2** | `EXT-04`、`EXT-05` 按需求与蓝图首版不实现 |
| **待实机验收（叠加维度）** | **89** | 除 2 项预留外，全部 89 项正式产品功能均**尚未完成正式产品实机验收**（不可用 G1～G5 PoC 冒充） |

### 3.2 91 项逐项实现状态明细表

> 缩写说明：`有`=具备实质实现，`部分`=仅局部覆盖，`骨架`=仅定义字段/空架子/简单 helper，`无`=未实现，`占位`=硬编码/共用概览卡/静态说明，`待实机`=无正式产品实机验收证据。

| 编号 | 功能名称 | 综合状态 | 模型与校验 | 后端业务 | 真实系统执行/反馈 | API 接入 | Web 页面及操作 | 自动化测试 | 实机验收 | 具体源码及测试证据 |
|---|---|---|---|---|---|---|---|---|---|---|
| **OVW-01** | 系统信息 | 部分实现 | 有 | 有（主机名/OS/内核/运行时间/转发） | 有（实读 `/proc`、`/etc/os-release`） | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-01`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `web/src/core/OverviewPanel.vue` |
| **OVW-02** | 网络接口概览 | 部分实现 | 有 | 有（实时 netlink 接口与地址） | 有（`net.Interfaces`） | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-02`） | 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/OverviewPanel.vue` |
| **OVW-03** | 外网状态概览 | 部分实现 | 有 | 有（配置 WAN 关联实时链路与地址） | 有 | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-03`） | 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/OverviewPanel.vue` |
| **OVW-04** | 实时流量概览 | 部分实现 | 有 | 有（`/proc/net/dev` 64 位计数） | 有（`ReadNetDevCounters`） | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `web/src/core/OverviewPanel.vue` |
| **OVW-05** | 终端概览 | 部分实现 | 有 | 有（实时 DHCP 租约汇总） | 有 | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-05`） | 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/OverviewPanel.vue` |
| **OVW-06** | 分流状态概览 | 部分实现 | 有 | 有（一级分流+`OBJ-08` 版本+Omnia 边界） | 有 | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-06`） | 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/OverviewPanel.vue` |
| **OVW-07** | 系统资源概览 | 部分实现 | 有 | 有（CPU/负载/内存/根与 `/var` 磁盘余量） | 有（`/proc/meminfo`+`unix.Statfs`） | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-07`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `web/src/core/OverviewPanel.vue` |
| **OVW-08** | 组件状态概览 | 部分实现 | 有 | 有（6 可选组件独立状态与本地端点） | 有 | 有（`/api/v1/overview/full`, `/api/v1/components`） | 有（`OverviewPanel.vue` `OVW-08`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/OverviewPanel.vue` |
| **OVW-09** | 告警维护摘要 | 部分实现 | 有 | 有（`last_good`/120s 试生效/审计汇总） | 有 | 有（`/api/v1/overview/full`） | 有（`OverviewPanel.vue` `OVW-09`） | 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/OverviewPanel.vue` |
| **MON-01** | 线路监控 | 部分实现 | 有 | 有（WAN 线路关联 `/proc/net/dev` 64 位实时计数） | 有（实读 netlink 与 `/proc/net/dev`） | 有（`/api/v1/overview/full`） | 有（`MonitoringPanel.vue` `MON-01`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/ops.go`, `web/src/core/MonitoringPanel.vue` |
| **MON-02** | 终端监控 | 部分实现 | 有 | 有（实时 DHCP 租约终端表） | 有（实读 dnsmasq 租约） | 有（`/api/v1/overview/full`） | 有（`MonitoringPanel.vue` `MON-02`） | 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/MonitoringPanel.vue` |
| **MON-03** | 连接监控 | 部分实现 | 有 | 有（有界 `conntrack -L` 连接跟踪采集） | 有（真实 `conntrack -L` 执行） | 有（`GET /api/v1/monitoring/conntrack`） | 有（`MonitoringPanel.vue` `MON-03`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/MonitoringPanel.vue`, `packaging/deb/verify_r3_debian_e2e.sh` |
| **MON-04** | 分流监控 | 部分实现 | 有 | 有（一级分流状态+`OBJ-08` 国内 IP 库版本+Omnia 独立状态） | 有 | 有（`/api/v1/overview/full`） | 有（`MonitoringPanel.vue` `MON-04`） | 洁净 Debian 13 DEB E2E | 待实机 | `web/src/core/MonitoringPanel.vue` |
| **MON-05** | 资源及服务监控 | 部分实现 | 有 | 有（CPU/负载/内存/根与 `/var` 磁盘/核心服务状态） | 有（实读 `/proc`+`unix.Statfs`） | 有（`/api/v1/overview/full`） | 有（`MonitoringPanel.vue` `MON-05`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `web/src/core/MonitoringPanel.vue` |
| **NET-01** | 接口管理（A01） | 部分实现 | 有（接口名正则/成员口/管理口防锁死） | 有（实读接口/角色映射/`ethtool -p` 定位与不支持提示） | 有（`ReadRuntimeState` + `LocateInterface`） | 有（`/api/v1/runtime/status`, `/api/v1/network/interfaces/locate`） | 有（`BaseRoutingPanel.vue` `NET-01` 真实接口表与定位操作） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `web/src/core/BaseRoutingPanel.vue`, `packaging/deb/verify_r1b_debian_e2e.sh` |
| **NET-02** | 外网配置 | 部分实现 | 有（DHCP/PPPoE/Static/MTU/网关/光猫 CIDR 校验） | 有（networkd WAN + `pppd` peer + `0600` `chap-secrets` + MSS Clamp） | 有（真实写 `/etc/systemd/network/25-*`、`/etc/ppp/*` 与 `nft` 实装） | 有（`GET/POST /api/v1/config/base`） | 有（`BaseRoutingPanel.vue` `NET-02` 真实表单） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/BaseRoutingPanel.vue`, `packaging/deb/verify_r1b_debian_e2e.sh` |
| **NET-03** | 内网配置 | 部分实现 | 有（CIDR/重叠/成员口/防锁死校验） | 有（`.netdev` 建桥 + 成员口绑定 + 桥接 L3 + 120s 试生效） | 有（真实写 `10-*.netdev`/`15-*`/`20-*` 与 120s 回退） | 有（`/api/v1/config/{base,trial-apply,confirm}`） | 有（`BaseRoutingPanel.vue` `NET-03` + 120s 倒计时确认弹窗） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/BaseRoutingPanel.vue` |
| **NET-04** | IPv6 配置 | 部分实现 | 有（WAN `DHCPv6-PD` 提示 + LAN `IPv6SendRA`/`SubnetId` + 零 NAT66） | 有（networkd `DHCPv6`/`DHCPPrefixDelegation`/`IPv6SendRA` 渲染） | 有（落盘 `/etc/systemd/network/`） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `NET-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue`, `packaging/deb/verify_r1c_debian_e2e.sh` |
| **NET-05** | DHCP 服务 | 部分实现 | 有（地址池归属 LAN 校验 + 静态保留 MAC/IP 校验） | 有（按 LAN `dhcp-range`/`dhcp-option`/`dhcp-host` + 实读租约文件） | 有（`dnsmasq --test` 预检通过并落盘 `/etc/dnsmasq.d/nexvia.conf`） | 有（`/api/v1/config/base`, `/api/v1/network/dhcp/leases`） | 有（`BaseRoutingPanel.vue` `NET-05` 地址池/静态保留/租约表） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `cmd/nexvia-ctl/main.go`, `web/src/core/BaseRoutingPanel.vue` |
| **NET-06** | VLAN 配置 | 部分实现 | 有（VID 1–4094/重复检查/Access/Trunk） | 有（802.1Q `.netdev` + 父口 `VLAN=` + 目标网桥绑定） | 有（落盘 `12-*`/`14-*`/`16-*`） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `NET-06`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **NET-07** | 静态路由 | 部分实现 | 有（双栈 CIDR/网关 + D79/R08 冲突拒绝） | 有（networkd `[Route]` 渲染） | 有（落盘 `/etc/systemd/network/`） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `NET-07`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/network.go`, `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **NET-08** | 路由表查看 | 部分实现 | 有（iproute2 JSON 透传） | 有（`ReadRoutes` 实读双栈路由与策略规则） | 有（真实 `ip -j route`/`ip -j rule`） | 有（`GET /api/v1/network/routes`） | 有（`FullBaseNetworkPanel.vue` `NET-08` 只读三页签） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `cmd/nexvia-api/main.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **OBJ-01** | 终端及设备组 | 部分实现 | 有（`DeviceEntry` MAC/IP/组校验） | 有 | 有（SQLite 持久化） | 有（`/api/v1/config/base`） | 有（`ObjectsPanel.vue` `OBJ-01`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/objects.go`, `web/src/core/ObjectsPanel.vue` |
| **OBJ-02** | IP 地址组 | 部分实现 | 有（双栈 IP/CIDR + 引用删除保护） | 有 | 有 | 有（`/api/v1/config/base`） | 有（`ObjectsPanel.vue` `OBJ-02`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/objects.go`, `web/src/core/ObjectsPanel.vue` |
| **OBJ-03** | MAC 组 | 部分实现 | 有（MAC 校验） | 有 | 有 | 有（`/api/v1/config/base`） | 有（`ObjectsPanel.vue` `OBJ-03`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/objects.go`, `web/src/core/ObjectsPanel.vue` |
| **OBJ-04** | 域名组 | 部分实现 | 有（域名安全校验） | 有 | 有 | 有（`/api/v1/config/base`） | 有（`ObjectsPanel.vue` `OBJ-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/objects.go`, `web/src/core/ObjectsPanel.vue` |
| **OBJ-05** | 端口组 | 部分实现 | 有（单端口/范围 1–65535 严格校验） | 有 | 有 | 有（`/api/v1/config/base`） | 有（`ObjectsPanel.vue` `OBJ-05`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/objects.go`, `web/src/core/ObjectsPanel.vue` |
| **OBJ-06** | 标准协议组 | 部分实现 | 有（标准 L4 协议与 0–255 协议号校验） | 有 | 有 | 有（`/api/v1/config/base`） | 有（`ObjectsPanel.vue` `OBJ-06`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/objects.go`, `web/src/core/ObjectsPanel.vue` |
| **OBJ-07** | 时间组 | 部分实现 | 有（跨午夜 HH:MM 校验） | 有 | 有 | 有（`/api/v1/config/base`） | 有（`ObjectsPanel.vue` `OBJ-07`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/objects.go`, `web/src/core/ObjectsPanel.vue` |
| **OBJ-08** | IP 地址库 | 部分实现 | 有（双栈 CIDR 严格校验去重） | 有（3 份有效版本留存/坏包保旧/原子回退） | 有（渲染 `/etc/nftables.d/nexvia_cn_ip.nft` + `nft -f` 实装内核） | 有（`/api/v1/objects/iplist*`） | 有（`ObjectsPanel.vue` `OBJ-08` 导入/版本/回退） | 单测（`iplist_test.go`）+ 洁净 Debian 13 DEB E2E | 待实机 | `internal/iplist/iplist.go`, `web/src/core/ObjectsPanel.vue`, `packaging/deb/verify_r2_debian_e2e.sh` |
| **POL-01** | 一级 IP 分流 | 部分实现 | 有（双栈 `EnableLevel1CNv4/v6` + `EmergencyDirect`） | 有（`cn_ip_v4`/`cn_ip_v6` + `level1_mark_v4/v6` 跳转链 `meta mark set 0x10`） | 有（`nft -f` 实装内核，含私有/组播/端口映射豁免） | 有（`GET/POST /api/v1/config/base`） | 有（`PolicyControlPanel.vue` `POL-01`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/PolicyControlPanel.vue`, `packaging/deb/verify_r4_debian_e2e.sh` |
| **POL-02** | 多 WAN 管理 | 部分实现 | 有（主备 WAN 顺序与探测参数） | 有（多表 `[RoutingPolicyRule]` 主备优先级渲染，不做负载均衡） | 有（落盘 `/etc/systemd/network/`） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `POL-02`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **POL-03** | 线路分流 | 部分实现 | 有（`LineRule` 源/目 CIDR、目标 WAN、严格标记） | 有（首条匹配策略规则 + 严格 `Type=blackhole` 防越权回退） | 有（落盘 `/etc/systemd/network/`） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `POL-03`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **POL-04** | 自定义路径 | 部分实现 | 有（`CustomPathRule` 双栈 CIDR 与动作校验） | 有（`prerouting_divert` 前置渲染 `direct_wan`/`proxy_tun`） | 有（`nft -f` 实装内核） | 有（`GET/POST /api/v1/config/base`） | 有（`PolicyControlPanel.vue` `POL-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/policy_security.go`, `internal/adapter/render.go`, `web/src/core/PolicyControlPanel.vue` |
| **POL-05** | 本机及组件出站 | 部分实现 | 有（`HostOutbound`/`UpdateOutbound` + `OutboundPolicy`） | 有（运行/更新双出站持久化 + `strict_proxy` 零静默降级） | 有（落盘配置与出站判定） | 有（`/api/v1/config/base`, `/api/v1/components/configure`） | 有（`PolicyControlPanel.vue` `POL-05`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/components/{manager.go,exec.go}`, `web/src/core/PolicyControlPanel.vue` |
| **POL-06** | 分流诊断与故障处理 | 部分实现 | 有（`ShouldFallbackLevel1ToDirect` + 应急直连限期） | 有（真实路径推演：`OBJ-08`+`CustomPaths`+`POL-01`+Omnia 实探） | 有（实时比对激活快照与 UDS 探活） | 有（`POST /api/v1/policy/diagnose`） | 有（`PolicyControlPanel.vue` `POL-06`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `cmd/nexvia-ctl/main.go`, `web/src/core/PolicyControlPanel.vue`, `packaging/deb/verify_r4_debian_e2e.sh` |
| **SEC-01** | 基础防火墙 | 部分实现 | 有（强制 `WANDefaultDrop` + 跨 LAN 隔离） | 有（WAN/`ppp*` 默认拒绝、ICMPv6、跨 LAN 隔离、MSS Clamp） | 有（`nft -c -f` 预检 + `nft -f` 实装内核） | 有（`GET/POST /api/v1/config/base`） | 有（`BaseRoutingPanel.vue` `SEC-01` 真实表单） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/BaseRoutingPanel.vue` |
| **SEC-02** | ACL 规则 | 部分实现 | 有（动作/协议/端口/CIDR/组校验） | 有（拒绝规则前置 `established` 立即断流，允许规则后置） | 有（`nft -f` 实装内核） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `SEC-02`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **SEC-03** | NAT 规则 | 部分实现 | 有（`AutoIPv4NAT`、`NATRule` 动作校验、零 NAT66） | 有（自定义 `exempt`/`snat`/`masquerade` + 自动 IPv4 NAT 含 `ppp*`） | 有（`nft -f` 实装内核） | 有（`GET/POST /api/v1/config/base`） | 有（`BaseRoutingPanel.vue` `SEC-03` 真实表单与规则表） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/policy_security.go`, `internal/adapter/render.go`, `web/src/core/BaseRoutingPanel.vue` |
| **SEC-04** | 端口映射 | 部分实现 | 有（端口范围与内网 IP 校验，Hairpin 默认关） | 有（`prerouting_dnat` + `ct mark 0x40` 零入 TUN + 可选 Hairpin SNAT） | 有（`nft -f` 实装内核） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `SEC-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **SEC-05** | ARP/NDP 邻居管理 | 部分实现 | 有（静态邻居 IP/MAC 校验） | 有（`ReadNeighbors` 实读 + networkd `[Neighbor]` 渲染） | 有（真实 `ip -j neigh` + 落盘） | 有（`GET /api/v1/security/neighbors`, `/config/base`） | 有（`FullBaseNetworkPanel.vue` `SEC-05`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/{exec.go,render.go}`, `web/src/core/FullBaseNetworkPanel.vue` |
| **SEC-06** | 访问限制 | 部分实现 | 有（`AccessRestriction`） | 有（前置 `nft` 公网禁网 + `dnsmasq` 域名本地拦截） | 有（`nft -f` + `dnsmasq --test` 实装） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `SEC-06`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **SEC-07** | 高级安全 | 部分实现 | 有（`ConnLimitPerIP >= 0`，默认 0 关闭） | 有（动态集合 `connlimit_v4` `ct count over N drop`） | 有（`nft -f` 实装内核） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `SEC-07`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **DNS-01** | DNS 基础设置 | 部分实现 | 有（禁 `0.0.0.0`/`::`、`/etc/unbound` AppArmor 校验） | 有（完整 `dnsmasq` + `dnsdist` + `unbound` 三段渲染） | 有（`dnsmasq --test` + `dnsdist --check-config` 预检落盘） | 有（`GET/POST /api/v1/config/base`） | 有（`BaseRoutingPanel.vue` `DNS-01` 真实表单） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `internal/adapter/exec.go`, `web/src/core/BaseRoutingPanel.vue` |
| **DNS-02** | 自建 DNS（PaoPaoDNS） | 部分实现 | 有（组件配置与双出站校验） | 有（配置落盘 `/etc/nexvia/components/paopaodns.json` + 实探状态） | 有（dpkg/systemd 实探与落盘） | 有（`/api/v1/components*`） | 有（`ComponentsExtPanel.vue` `DNS-02`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/components/exec.go`, `web/src/core/ComponentsExtPanel.vue` |
| **DNS-03** | 系统上游 DNS | 部分实现 | 有（端口/DoT 校验） | 有（`RenderUnbound` DoT 转发） | 有（落盘 `/etc/unbound/unbound.conf.d/nexvia.conf`） | 有（`GET/POST /api/v1/config/base`） | 有（`BaseRoutingPanel.vue` `DNS-03` 上游管理表） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/BaseRoutingPanel.vue` |
| **DNS-04** | 系统解析策略 | 部分实现 | 有（`DNSResolvePolicy`） | 有（按域名上游与 `--nftset` 协同渲染） | 有（`dnsmasq --test` 预检落盘） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `DNS-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **DNS-05** | 本地 DNS | 部分实现 | 有（`A`/`AAAA`/`CNAME`） | 有（`local=`/`domain=`/`address=`/`cname=` 零泄漏） | 有（`dnsmasq --test` 预检落盘） | 有（`GET/POST /api/v1/config/base`） | 有（`BaseRoutingPanel.vue` `DNS-05` 本地记录表） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/dns.go`, `internal/adapter/render.go`, `web/src/core/BaseRoutingPanel.vue` |
| **DNS-06** | DNS 安全 | 部分实现 | 有（`RebindProtection` 默认开、`EnableDNSSEC`、`BlockExternalDNS53`） | 有（`stop-dns-rebind` + Unbound `validator` DNSSEC + `nft` 阻断外部 53） | 有（`nft -f` + `dnsmasq --test` 实装） | 有（`GET/POST /api/v1/config/base`） | 有（`FullBaseNetworkPanel.vue` `DNS-06`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/render.go`, `web/src/core/FullBaseNetworkPanel.vue` |
| **DNS-07** | DNS 诊断 | 部分实现 | 有（域名/记录类型安全校验） | 有（`RunDNSLookup` 真实解析与耗时反馈） | 有（Go `net.Resolver` 真实解析） | 有（`POST /api/v1/ops/diagnostics/dns`） | 有（`DiagnosticsPanel.vue` `DNS-07`/`DIA-03`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue`, `packaging/deb/verify_r3_debian_e2e.sh` |
| **PRO-01** | 代理服务概览 | 部分实现 | 有（`HealthReport`） | 有（`health`/`runtime_status` + `SingBoxSupervisor` 实探） | 有（独立 `nexvia-omnia` UDS 实连与进程状态回读） | 有（`/api/v1/omnia/health`, `/runtime`） | 有（`OmniaWorkspace.vue` `PRO-01`，零样例） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/{daemon.go,supervisor.go}`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-02** | 核心与 TUN 管理 | 部分实现 | 有（`TrafficHandoffSpec`/`DualStackSpec`） | 有（`SingBoxSupervisor` 启停/暂停/重载 + `select_singbox` + `apply_handoff`） | 有（`sing-box` 二进制检测/预检/守护 + 缺失明确报错） | 有（`/api/v1/omnia/singbox/*`, `/handoff`） | 有（`OmniaWorkspace.vue` `PRO-02`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/{supervisor.go,daemon.go}`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-03** | 订阅管理 | 部分实现 | 有（`SubscriptionRecord`） | 有（远程 HTTP/HTTPS 拉取+双出站+失败保旧+离线转换） | 有（真实 HTTP 拉取与持久化） | 有（`/api/v1/omnia/subscriptions*`） | 有（`OmniaWorkspace.vue` `PRO-03`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/supervisor.go`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-04** | 节点管理 | 部分实现 | 有（`NodeIR`） | 有（多协议解析/算子/持久化 `nodes.json`） | 有（真实读写 `/var/lib/nexvia-omnia/nodes.json`） | 有（`GET /api/v1/omnia/nodes`） | 有（`OmniaWorkspace.vue` `PRO-04`，已移除样例节点） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/convert/*`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-05** | 策略组及分流 | 部分实现 | 有（`PolicyGroupSpec`） | 有（`selector`/`urltest`/`direct`/`block` 策略组持久化） | 有（独立存储 `omnia_extra.json`） | 有（`GET/POST /api/v1/omnia/policy-groups`） | 有（`OmniaWorkspace.vue` `PRO-05`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/{supervisor.go,daemon.go}`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-06** | Profile 管理 | 部分实现 | 有（`ProfileRecord`） | 有（保存/激活/`x_rule` 剥离/`sing-box check` 预检） | 有（落盘 `profiles/` 与 `active_profile.json`） | 有（`/api/v1/omnia/profiles*`） | 有（`OmniaWorkspace.vue` `PRO-06`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/runtime/profile.go`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-07** | 规则集管理（Omnia 原生） | 部分实现 | 有（`RuleSetMeta`） | 有（本地校验+原子写+last-good 保护） | 有（落盘 `rulesets/`） | 有（`/api/v1/omnia/rulesets*`） | 有（`OmniaWorkspace.vue` `PRO-07`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/runtime/ruleset.go`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-08** | 代理内部 DNS（Omnia 原生） | 部分实现 | 有（`ProxyDNSConfig`） | 有（国内/代理 DNS、`default_domain_resolver`、FakeIP/Sniff 独立持久化） | 有（独立存储，与基础 DNS 严格解耦） | 有（`GET/POST /api/v1/omnia/dns`） | 有（`OmniaWorkspace.vue` `PRO-08`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/supervisor.go`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-09** | 面板与代理诊断（Omnia 原生） | 部分实现 | 有（`DiagnosticsReport`） | 有（实探 `sing-box` 进程/`tun0`/Clash API `127.0.0.1:9090` 与 D56/D79 分类） | 有（真实进程与本地端口探活） | 有（`GET/POST /api/v1/omnia/diagnostics`） | 有（`OmniaWorkspace.vue` `PRO-09`，已移除硬编码 `HEALTHY`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/{daemon.go,supervisor.go}`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **PRO-10** | Omnia 通知与调度（原生） | 部分实现 | 有（`OmniaNotifyConfig`/`NotifyEvent`） | 有（通知/自动刷新周期持久化 + 脱敏测试 + D75 独立备份导出） | 有（落盘 `omnia_extra.json` 与 `backups/`） | 有（`/api/v1/omnia/notify*`, `/backup`） | 有（`OmniaWorkspace.vue` `PRO-10`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/omnia/{supervisor.go,daemon.go}`, `web/src/modules/omnia/OmniaWorkspace.vue` |
| **EXT-01** | Sub-Store 扩展 | 部分实现 | 有（组件配置与双出站校验） | 有（回环绑定与双出站配置持久化） | 有（落盘 `/etc/nexvia/components/substore.json` + 实探） | 有（`/api/v1/components*`） | 有（`ComponentsExtPanel.vue` `EXT-01`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/components/exec.go`, `web/src/core/ComponentsExtPanel.vue` |
| **EXT-02** | cloudflared 隧道 | 部分实现 | 有（Token 掩码保护 + 双出站） | 有（隧道名/Token 只写掩码落盘 + 实探） | 有（落盘 `/etc/nexvia/components/cloudflared.json` + 实探） | 有（`/api/v1/components*`） | 有（`ComponentsExtPanel.vue` `EXT-02`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/components/exec.go`, `web/src/core/ComponentsExtPanel.vue` |
| **EXT-03** | DDNS 服务 | 部分实现 | 有（服务商/域名/Token 掩码 + `IsCGNAT`） | 有（配置落盘 + RFC 6598 `100.64.0.0/10` CGNAT 实时告警） | 有（落盘 `/etc/nexvia/components/ddns.json` + 实探） | 有（`/api/v1/components*`） | 有（`ComponentsExtPanel.vue` `EXT-03`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/components/exec.go`, `web/src/core/ComponentsExtPanel.vue` |
| **EXT-04** | 远程组网（预留） | **预留** | — | — | — | — | 禁用预留项 | — | 不入首版 | `web/src/core/nav.ts:130` |
| **EXT-05** | 简单流控（预留） | **预留** | — | — | — | — | 禁用预留项 | — | 不入首版 | `web/src/core/nav.ts:131` |
| **DIA-01** | Ping 诊断 | 部分实现 | 有（目标主机/次数 1–10 校验） | 有（无 shell 注入 `ping` 执行） | 有（真实 `iputils-ping` 执行） | 有（`POST /api/v1/ops/diagnostics/ping`） | 有（`DiagnosticsPanel.vue` `DIA-01`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue`, `packaging/deb/verify_r3_debian_e2e.sh` |
| **DIA-02** | Traceroute 诊断 | 部分实现 | 有（目标主机/最大跳数校验） | 有（无 shell `traceroute`/`tracepath` 执行） | 有（真实路由追踪命令） | 有（`POST /api/v1/ops/diagnostics/traceroute`） | 有（`DiagnosticsPanel.vue` `DIA-02`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue` |
| **DIA-03** | DNS 查询诊断 | 部分实现 | 有（域名/A-AAAA-CNAME-TXT-MX 校验） | 有（`RunDNSLookup`） | 有（真实解析与耗时返回） | 有（`POST /api/v1/ops/diagnostics/dns`） | 有（`DiagnosticsPanel.vue` `DIA-03`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue` |
| **DIA-04** | 抓包工具 | 部分实现 | 有（`ClampCaptureBounds` <=30s/<=1000 包 + 接口白名单） | 有（`BoundedPool(2)` 并发保护 + 无 shell `tcpdump`） | 有（真实 `tcpdump -c -i` 有界执行与自动停止） | 有（`POST /api/v1/ops/diagnostics/capture`，仅 `superadmin`） | 有（`DiagnosticsPanel.vue` `DIA-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue`, `packaging/deb/verify_r3_debian_e2e.sh` |
| **DIA-05** | 线路测速 | 部分实现 | 有（`BoundedPool` 并发保护） | 有（测速入口与并发保护说明） | 部分（留待实机宽带环境测速基准） | 有（`DiagnosticsPanel.vue`） | 有（`DiagnosticsPanel.vue` `DIA-05`） | 单测 | 待实机 | `internal/ops/ops.go`, `web/src/core/DiagnosticsPanel.vue` |
| **DIA-06** | 路由体检 | 部分实现 | 有（`HealthCheckItem`） | 有（只读体检：IP 转发/`last_good`/根盘余量/`nftables` 表） | 有（实读 `/proc`、`unix.Statfs`、`nft list`） | 有（`GET /api/v1/ops/diagnostics/health`） | 有（`DiagnosticsPanel.vue` `DIA-06`） | 单测（`exec_test.go`）+ 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue` |
| **DIA-07** | 网络唤醒（WOL） | 部分实现 | 有（MAC 与广播地址校验） | 有（102 字节 UDP Magic Packet 发送） | 有（真实 UDP 9 端口发包） | 有（`POST /api/v1/ops/diagnostics/wol`） | 有（`DiagnosticsPanel.vue` `DIA-07`） | 单测（`exec_test.go`）+ 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue` |
| **DIA-08** | 子网计算 | 部分实现 | 有（`SubnetInfo`） | 有（双栈 CIDR 计算） | 本地纯计算 | 有（`GET /api/v1/ops/diagnostics/subnet`） | 有（`DiagnosticsPanel.vue` `DIA-08`） | 单测（`ops_test.go`）+ 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/ops.go`, `web/src/core/DiagnosticsPanel.vue` |
| **DIA-09** | IP 查询 | 部分实现 | 有（IP 地址校验） | 有（基于 `OBJ-08` 本地双栈国内地址库查询） | 有（实时比对激活快照） | 有（`GET /api/v1/ops/diagnostics/iplookup`） | 有（`DiagnosticsPanel.vue` `DIA-09`） | 单测（`exec_test.go`）+ 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/DiagnosticsPanel.vue` |
| **LOG-01** | 系统日志 | 部分实现 | 有（256 MiB 预算限制） | 有（`ReadJournalLogs` 脱敏有界查询） | 有（`journalctl` + `ipc.RedactSecrets`） | 有（`GET /api/v1/logs?scope=system`） | 有（`LogsAlertsPanel.vue` `LOG-01`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/LogsAlertsPanel.vue` |
| **LOG-02** | 网络日志 | 部分实现 | 有 | 有（按 `networkd`/`dnsmasq`/`nftables` 过滤） | 有（`journalctl -u`） | 有（`GET /api/v1/logs?scope=network`） | 有（`LogsAlertsPanel.vue` `LOG-02`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/LogsAlertsPanel.vue` |
| **LOG-03** | 组件日志 | 部分实现 | 有 | 有（按 `nexvia-omnia`/`docker` 过滤） | 有（`journalctl -u`） | 有（`GET /api/v1/logs?scope=components`） | 有（`LogsAlertsPanel.vue` `LOG-03`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/LogsAlertsPanel.vue` |
| **LOG-04** | 操作审计日志 | 部分实现 | 有（`AuditEntry`） | 有（SQLite 持久化 + 敏感脱敏） | 有（持久化至 `auth.db`） | 有（`GET /api/v1/audit`） | 有（`LogsAlertsPanel.vue` `LOG-04`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/auth/sqlite.go`, `web/src/core/LogsAlertsPanel.vue` |
| **LOG-05** | 告警中心 | 部分实现 | 有（`AlertRecord`/`AlertDeduper`） | 有（持久化告警列表与确认操作） | 有（落盘 `ops_state.json`） | 有（`GET /api/v1/logs/alerts`, `POST /api/v1/logs/alerts/ack`） | 有（`LogsAlertsPanel.vue` `LOG-05`） | 单测（`exec_test.go`）+ 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/LogsAlertsPanel.vue` |
| **LOG-06** | 通知渠道 | 部分实现 | 有（`NotifyChannelConfig` 出站模式校验） | 有（站内/Telegram/SMTP 配置持久化，不含明文回显） | 有（落盘 `ops_state.json`） | 有（`POST /api/v1/logs/notify`，仅 `superadmin`） | 有（`LogsAlertsPanel.vue` `LOG-06`） | 单测（`exec_test.go`）+ 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/LogsAlertsPanel.vue` |
| **SYS-01** | 基础设置 | 部分实现 | 有（`SystemSettings` 主机名/时区/NTP 校验） | 有（`chrony` 配置渲染落盘） | 有（写入 `/etc/chrony/conf.d/nexvia.conf`） | 有（`/api/v1/config/base`） | 有（`SystemCorePanel.vue` `SYS-01`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/domain/network.go`, `internal/adapter/exec.go`, `web/src/core/SystemCorePanel.vue` |
| **SYS-02** | 硬件环境 | 部分实现 | 有（`HardwareInfo`） | 有（实读 CPU/内存/磁盘/UEFI-BIOS/网卡驱动） | 有（`/proc`/`/sys/firmware/efi`/`/sys/class/net`） | 有（`GET /api/v1/system/hardware`） | 有（`SystemCorePanel.vue` `SYS-02`） | 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `web/src/core/SystemCorePanel.vue` |
| **SYS-03** | 组件管理中心 | 部分实现 | 有（`ComponentRecord`/`ComponentConfig`） | 有（dpkg/systemd/UDS 实探 + 1024 MiB 磁盘保护 + 本地仓 DEB 安装卸载 + 缓存清理） | 有（真实 `dpkg -i`/`dpkg -r` 执行与缓存清理） | 有（`/api/v1/components`, `/configure`, `/install`, `/uninstall`） | 有（`ComponentsExtPanel.vue` `SYS-03`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/components/exec.go`, `web/src/core/ComponentsExtPanel.vue`, `packaging/deb/verify_r4_debian_e2e.sh` |
| **SYS-04** | Docker 管理 | 部分实现 | 有（`data_root` + `bridge-nf` 治理） | 有（配置落盘 + 自动写 `/etc/sysctl.d/99-nexvia-docker.conf`） | 有（实写 `bridge-nf-call-iptables = 0` sysctl） | 有（`/api/v1/components/configure`） | 有（`ComponentsExtPanel.vue` `SYS-04`） | 单测 + 洁净 Debian 13 双包 E2E | 待实机 | `internal/components/exec.go`, `web/src/core/ComponentsExtPanel.vue` |
| **SYS-05** | Debian 软件源与更新 | 部分实现 | 有（`ArtifactSpec`） | 有（实读 APT 源、运行内核与 `dpkg-query` 已装内核，禁止自动重启） | 有（实读 `/etc/apt/`+`/proc`+`dpkg-query`） | 有（`GET /api/v1/system/apt/status`） | 有（`SystemOpsPanel.vue` `SYS-05`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/exec.go`, `web/src/core/SystemOpsPanel.vue` |
| **SYS-06** | 产品升级 | 部分实现 | 有（`ControlUpgradeResult`） | 有（升级中断状态机检测、根盘余量阈值校验、UI 软链原子切换与回滚回调） | 有（实读中断态与磁盘余量） | 有（`GET /api/v1/system/upgrade/status`） | 有（`SystemOpsPanel.vue` `SYS-06`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/upgrade/upgrade.go`, `web/src/core/SystemOpsPanel.vue` |
| **SYS-07** | 安装初始化向导 | 部分实现 | 有（`InitRequest`/`Machine`） | 有（SQLite 持久化+首启建超管+写初始配置+`preseed` 强制人工选盘与默认禁 SSH） | 有（洁净 Debian 13 离线仓安装+首次 HTTPS 初始化+`build_iso_recipe.sh` GRUB/ISOLINUX 注入通过） | 有（`/api/v1/init/status`, `/api/v1/init/apply`） | 有（`InitWizard.vue` 真实首次初始化向导） | 单测（`preseed_test.go`）+ 洁净 Debian 13 离线交付 E2E | 待实机 | `packaging/iso/{preseed-nexvia.cfg,build_iso_recipe.sh}`, `web/src/core/InitWizard.vue`, `packaging/iso/verify_r5_offline_delivery_e2e.sh` |
| **SYS-08** | 备份与恢复 | 部分实现 | 有（`Manifest`） | 有（真实 `age` 加密打包 `base_config`/`last_good`、D75 排除可选组件、7 份留存、解密与恶意 tar 校验） | 有（真实落盘 `.tar.gz.age` 与解密核验） | 有（`/api/v1/system/backups*`，创建/校验仅 `superadmin`） | 有（`SystemOpsPanel.vue` `SYS-08`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/backup/backup.go`, `cmd/nexvia-ctl/main.go`, `web/src/core/SystemOpsPanel.vue`, `packaging/deb/verify_r3_debian_e2e.sh` |
| **SYS-09** | 权限与访问管理 | 部分实现 | 有（`User`/`Session`/3 角色） | 有（SQLite 持久化 Argon2id/CSRF/限流/最后超管/禁 0.0.0.0） | 有（`User=nexvia` 非特权 + LAN HTTPS 自签证书 + UDS GID 白名单） | 有（`/api/v1/auth/*`, `/api/v1/users*`） | 有（登录/首启 + `SystemCorePanel.vue` `SYS-09` 用户管理页） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/auth/*`, `web/src/core/SystemCorePanel.vue` |
| **SYS-10** | 计划任务 | 部分实现 | 有（`ScheduledTask` 幂等与补跑标记） | 有（持久化任务配置与 `PlanMissedCatchup` 策略） | 有（落盘 `ops_state.json`） | 有（`GET/POST /api/v1/system/schedules`） | 有（`SystemOpsPanel.vue` `SYS-10`） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/ops/{ops.go,exec.go}`, `web/src/core/SystemOpsPanel.vue` |
| **SYS-11** | 维护与故障恢复 | 部分实现 | 有（`TrialMarker`/`ConfigBoundaryState`） | 有（四态边界+120s 状态机+`nexvia-rescue` 7 模式+在线恢复/应急开关） | 有（`systemd-run`/独立看门狗+真实 Linux 文件与 `nft` 回滚重应用） | 有（`/config/trial-apply`, `/config/confirm`, `/system/maintenance/*`） | 有（`SystemCorePanel.vue` `SYS-11` 恢复点与应急操作页） | 单测 + 洁净 Debian 13 DEB E2E | 待实机 | `internal/adapter/exec.go`, `cmd/nexvia-{ctl,rescue}/main.go`, `web/src/core/SystemCorePanel.vue` |

---

## 4. 修正后的分批补齐计划（R1-A / R1-B / R1-C 与 R2～R5）

按用户确认的实施修正要求，保留现有产品需求、技术选型、系统架构与可复用代码，不重做 PoC，不扩大范围，并将**真实代码实现、API/UI 闭环、自动化验证、洁净 Debian 制品验证与实机验收**作为长期准出门槛：

| 批次 | 任务代号与完整中文任务名称 | 核心范围与明确功能归属 | 准出验证标准（禁止占位/样例/mock 冒充） |
|---|---|---|---|
| **第 1A 批（本轮已完成）** | **R1-A：真实执行基础与首次访问** | 1. 提前落地 `nexvia-base` DEB 完整依赖闭环（`nftables`/`dnsmasq-base`/`unbound`/`dnsdist`/`ppp`/`chrony`/`iproute2`/`conntrack`/`ethtool`/`tcpdump`/`adduser`）、`postinst` 与 systemd 权限隔离（`nexvia-api` `User=nexvia` 非特权、`nexvia-ctl` UDS GID 白名单、`nexvia-rescue-boot.service`）。<br>2. 落地真实 Linux 执行框架（`adapter.SystemApplier` 预检/原子写/快照回滚/实读运行态）、四态配置边界（候选/已应用/已验证/最近有效，应用成功前绝不覆盖 `last_good`）与独立 120s 试生效真实回滚。<br>3. 落地 SQLite 持久化认证/审计/初始化状态、LAN HTTPS 自签证书与禁 `0.0.0.0` 绑定、静态 SPA 挂载及 `InitWizard.vue` 首次初始化闭环。 | 17 个 Go 包 `-race` 全绿 + Vue 3 零 CDN 构建 + **洁净 `debian:trixie` 容器真实 DEB 安装、非特权服务启动、HTTPS 首次初始化、重启持久化与 120s 独立回退 E2E 全绿**（`R1A_CLEAN_DEBIAN13_DEB_E2E: PASS`）。 |
| **第 1B 批（本轮已完成）** | **R1-B：最小基础路由运行闭环** | 同步实现后端真实渲染/执行、REST API 与真实 Web 配置表单（禁止只写后端或模拟接口）：物理网口识别与管理口保护（`NET-01`）、单 WAN DHCP/PPPoE（`pppd`）/静态与光猫访问（`NET-02`）、默认 LAN 桥接 `.netdev` 与成员口绑定（`NET-03`）、DHCP 地址池与静态租约（`NET-05`）、基础防火墙与自动 IPv4 NAT（`SEC-01`/`SEC-03`）、基础 DNS 独立解析 `dnsmasq`+`unbound`+`dnsdist`（`DNS-01`/`DNS-03`/`DNS-05`）及 120s 试生效前端倒计时确认闭环。 | 17 个 Go 包 `-race` 全绿 + Vue 3 零 CDN 构建 + **洁净 `debian:trixie` 容器真实 DEB 安装、`nft -c -f`/`dnsmasq --test`/`dnsdist --check-config` 预检与 `nft -f` 实装 E2E 全绿**（`R1B_CLEAN_DEBIAN13_DEB_E2E: PASS`）；N3710 物理机实测留待实机验收窗口。 |
| **第 1C 批（本轮已完成）** | **R1-C：完整基础网络能力** | 补齐双栈 IPv6-PD/RA/SLAAC 零 NAT66（`NET-04`）、802.1Q VLAN（`NET-06`）、双栈静态路由与真实路由表查看（`NET-07`/`NET-08`）、多 WAN 主备健康探测与线路分流（`POL-02`/`POL-03`）、自定义 ACL/端口映射 DNAT 与 Hairpin NAT/ARP-NDP 邻居/访问限制/高级安全（`SEC-02`/`04`/`05`/`06`/`07`）及 DNS 解析策略/DNS 安全（`DNS-04`/`06`），全部配齐真实 API 与 Web 页面。 | 17 个 Go 包 `-race` 全绿 + Vue 3 零 CDN 构建 + **洁净 `debian:trixie` 容器真实 `nexvia-base_0.8.0-r1c_amd64.deb` 安装、13 文件实装、`nft`/`dnsmasq`/`dnsdist` 预检实装与 `iproute2` 路由/邻居回读 E2E 全绿**（`R1C_CLEAN_DEBIAN13_DEB_E2E: PASS`）；N3710 物理机实测留待实机验收窗口。 |
| **第 2 批（本轮已完成）** | **R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环** | 1. 完成 `OBJ-01`～`OBJ-07`（终端/IP/MAC/域名/端口/协议/时间组）与 **`OBJ-08`（国内双栈 IP 地址库：3 份有效版本、原子替换、失败保旧与 `nftables` `cn_ip_v4`/`cn_ip_v6` 内核加载）** 的后端、API 与 Web 页面。<br>2. 完成 `OVW-01`～`09` 完整真实数据概览页、`SYS-01`（基础设置/`chrony`）、`SYS-02`（硬件环境）、`SYS-09`（完整用户/角色管理 UI）与 `SYS-11`（维护故障恢复 UI）。 | 18 个 Go 包 `-race` 全绿 + Vue 3 零 CDN 构建 + **洁净 `debian:trixie` 容器 `nexvia-base_0.9.0-r2_amd64.deb` 实装 E2E 全绿**（`R2_CLEAN_DEBIAN13_DEB_E2E: PASS`）。 |
| **第 3 批（本轮已完成）** | **R3：监控、诊断、日志告警与系统升级/备份真实执行闭环** | 1. 完成 `MON-01`～`05`（真实接口流量/`conntrack`/终端/分流/资源服务监控）、`DIA-01`～`09` 与 `DNS-07`（真实 `ping`/`traceroute`/DNS 查询/有界 `tcpdump` 抓包/测速入口/只读路由体检/WOL 魔术包/双栈子网/基于 `OBJ-08` 本地 IP 查询）、`LOG-01`～`06`（`journald` 256 MiB 脱敏查询/网络/组件/SQLite 持久化审计/告警/通知渠道）与 `SYS-10`（计划任务持久化）。<br>2. 完成 `SYS-05`（Debian APT 源与内核保留状态）、`SYS-06`（产品升级中断态与磁盘余量）与 `SYS-08`（真实 `age` 加密基础备份创建/列表/解密防恶意 tar 校验，7 份留存，D75 排除可选组件）的真实执行、API 与 Web 页面。 | 18 个 Go 包 `-race` 全绿 + Vue 3 零 CDN 构建 + **洁净 `debian:trixie` 容器 `nexvia-base_0.10.0-r3_amd64.deb` 实装 E2E 全绿**（`R3_CLEAN_DEBIAN13_DEB_E2E: PASS`）；N3710 实机抓包/升级/跨机恢复留待实机验收窗口。 |
| **第 4 批（本轮已完成）** | **R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环** | 1. 落地 **`POL-01`（双栈一级 IP 分流 + `cn_ip_v4`/`cn_ip_v6` + `level1_mark_v4/v6` 跳转链 `fwmark 0x10`）**、**`POL-04`（自定义路径）**、**`POL-05`（本机及组件运行/更新双出站、显式代理零降级）** 与 **`POL-06`（分流路径推演与应急直连、D56/D79 故障边界）**。<br>2. 落地 `SYS-03`（组件管理中心实探/本地仓 `dpkg` 装卸与缓存清理）、`SYS-04`（Docker `bridge-nf-call-iptables=0` sysctl 落盘）、`DNS-02`（PaoPaoDNS）与 `EXT-01`～`03`（Sub-Store/cloudflared/DDNS CGNAT 告警）。<br>3. 完成 **Omnia 完整功能迁移（`PRO-01`～`PRO-10`）**：`SingBoxSupervisor` 进程守护与状态回读、远程订阅 HTTP 拉取与双出站、`PolicyGroup`/`ProxyDNS`/`Notify` 独立持久化、`nexvia-api` 完整 `/api/v1/omnia/*` UDS 代理层、以及彻底重构 `OmniaWorkspace.vue` 清零样例与占位态（至此全部 89 项正式功能已清零共用概览卡占位）。 | 18 个 Go 包 `-race` 全绿 + Vue 3 零 CDN 构建 + **洁净 `debian:trixie` 容器双包实装 E2E 全绿**（`R4_CLEAN_DEBIAN13_DUAL_DEB_E2E: PASS`：先单装 base 验零可选组件、再经 SYS-03 安装 `nexvia-omnia` 验 `PRO-01`～`10` 全栈、最后卸载验基础路由零影响）；N3710 真实 `sing-box` 方案 A 转发与卸载零残留留待 R5 实机验收窗口。 |
| **第 5 批（交付准备已完成，实机验收待授权）** | **R5：最终 DEB/ISO 交付与双机产品验收** | 已完成 `packaging/iso/preseed-nexvia.cfg` 安全修复（恢复人工选盘确认、默认关闭 SSH、完整依赖与 `/var/lib/nexvia/local-repo` 落盘）、`build_iso_recipe.sh`（GRUB/ISOLINUX preseed 引导注入与前置安全校验）、`internal/packaging/preseed_test.go` 回归守护、洁净 Debian 13 离线仓交付与 J4125 16GB 空间核算（`57 MiB`，远低于 16GB 上限）及 [DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md](DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md)；**N3710 与 J4125 双机离线 ISO 实机安装及全量 `AT01–12`/`TV01–12` 正式产品交付验收待用户单独授权实机窗口**（当前未擦盘 N3710、未触碰 J4125、未切 release 分支）。 | `preseed_test.go` `-race` 全绿 + **洁净 `debian:trixie` 离线交付 E2E 全绿**（`R5_CLEAN_DEBIAN13_OFFLINE_DELIVERY_E2E: PASS`）；双机实机验收归档至 `evidence/` 后方可切 release。 |

## 参考审查收口索引
本历史91项实现状态及结论保留。F56条参考功能族映射见[FEATURE_GAP_MATRIX](FEATURE_GAP_MATRIX.md) §五，原功能ID不替换，R01～13参见[AUD_REV_REMEDIATION_TRACKER](AUD_REV_REMEDIATION_TRACKER.md) §8。原18/40历史不变，候选状态独立取证，本轮未授新成熟度。

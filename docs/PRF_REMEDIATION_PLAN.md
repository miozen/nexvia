# Nexvia 发布前专项整改计划与 40 项缺陷追踪矩阵（PRF-00）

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

- 2026-12-28 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 中 `NET-06：VLAN 管理` 定向复验（N02、L01）：独立 Debian 实测 Access/Trunk/PVID、VID未知拒绝、独立 LAN DHCP/IPv6/隔离、停用及删除无残留、WAN VLAN 三种接入与原生 IPv6-PD、管理 VLAN 自动回退。修复实际线路健康恢复时原生 iproute2 源/目的前缀长度误读导致严格阻断残留，以及仅带标签物理父口未标记 RA 接受；实际严格拒绝及恢复通过。保留原缺陷成熟度及实机/长稳门禁，见 [HANDOFF](HANDOFF.md)。

- 2026-12-28 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 中 `NET-05：DHCP 服务` 定向复验（N04、A04）：当前开发预检 dhcp4 独立 Debian 实际主/额外池、排除/静态保留、IPv4 DNS/网关/Option 及真实客户端下一跳、MAC 白黑名单、管理试生效回退、租约容量与服务重启预检及真实浏览器操作通过。依据 [HANDOFF](HANDOFF.md) 保留未验证项及原正式双轨长稳门禁，不覆盖历史缺陷裁决。

- 2026-12-19 `BASE-09：基础系统集成、安装制品及隔离长稳` 定向证据：test5 ISO 源码 `878805cb96a77641a94248bd9af5df2f59c69197`，实际双引导安全选盘离线安装、HTTPS 管理失联 120 秒独立回退（131.5 秒实际恢复）、严格出站未实现时拒绝提交、真实 DNSSEC 有效与坏签名、Web 加密备份下载上传异机 WAN 重绑、TOTP/SSH 与基础双栈联动已实测。原审查成熟度和未关闭问题保留，72 小时、实机及生产验收未完成，详细证据见 [HANDOFF](HANDOFF.md)。

- **审查基线**：`dev` 分支 `a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a`
- **归档审查报告**：
  - [PRE_RELEASE_REVIEW.md](reviews/pre_release_a25edb0/PRE_RELEASE_REVIEW.md)
  - [PRE_RELEASE_FINDINGS.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_FINDINGS.md)
  - [PRE_RELEASE_FEATURE_MATRIX.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_FEATURE_MATRIX.md)
  - [PRE_RELEASE_TEST_EVIDENCE.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_TEST_EVIDENCE.md)
  - [PRE_RELEASE_OMNIA_PARITY.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_OMNIA_PARITY.md)
- **上位契约**：[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02`）

- 2026-12-18 现行 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 定向复验（N01、N03、A05、L01）：干净候选 `eddd836` 隔离 Debian 实测 DHCP/静态 IPv4、双 PPPoE、严格/非严格实际故障切换及回切、PPPoE IPv6CP/PD、Ethernet 双独立 PD 的 LAN 前缀通告及弃用、源前缀/出口一致、两类服务真实重启和停用 PD。原缺陷全部验收条件及历史成熟度保留，见 [HANDOFF](HANDOFF.md)。

- 2026-12-18 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 定向证据（N02、N04、A04）：干净源码 `0d91b5f` 隔离 Debian 实测 Access/Trunk/Hybrid、跨 LAN 隔离、真实租约续租、链路及 networkd/dnsmasq 故障恢复、按 LAN 地址池、MAC 拒绝、扩展网段及删除 VLAN。保留实机、长稳完整验收条件。

- 2026-12-18 `BASE-05：一级分流、对象、防火墙及 NAT` 定向证据（N05、N06、L02、L03）：干净候选 `07258a5` 已在隔离 Debian 使用实际客户端及服务端 HTTP 流量验证 ACL 顺序和空对象、NAT 豁免、静态/DHCP WAN 转发回流、拒绝绕过 DNAT 和管理地址误映射、IP 库双栈内核集合导入与回退、无可选代理时一级分流直连。保留真实代理、全部双栈安全、实机与长稳验收条件。

- 2026-12-18 `BASE-06：基础 DNS、上游切换及线路诊断` 定向证据（N07、线路诊断）：干净候选 `17b10a8` 隔离 Debian 实测有序主备、上游进程故障和自动回切、A/AAAA/CNAME 本地解析、外部回环重绑定拒绝、私有域不外泄、真实 DoT 证书验证失败及恢复、无明文降级、DNS 响应码及实际策略网关诊断。保留 DNSSEC 完整签名、所有策略场景、实机与长稳验收条件。

- 2026-12-18 `BASE-07：Web 日常使用、基础权限及凭据安全` 定向证据（A02、A08、V05）：干净候选 `5fa3ef3` 隔离 Debian 实测 HTTPS、三角色、CSRF、会话凭据保护、最后可用管理员、配置秘密遮蔽、账号及会话撤销、TOTP 强制登录及一次性恢复码、API 重启持久化。Vue 类型检查、构建通过；保留逐页浏览器、实机和长稳验收条件。

- 2026-12-18 `BASE-08：SSH、本地维护、备份及恢复` 定向证据（A06、A08、M05）：干净候选 `32e70ea` 在隔离 Debian 实测 OpenSSH 公钥/密码独立认证、WAN 拒绝、无效密钥与预检失败保留旧认证、停用保留钥匙、age 备份加密验证及真实恢复、损坏拒绝、root 本地恢复授权、真实 DNS 配置 last-good 恢复及 Web 账号重置旧会话撤销。最终来宾正常关机、探针退出 0。完整异机备份往返、全备份范围、实机及长稳仍待验。

---

## 1. 独立审查结论源码复核汇总

对照 `a25edb0` 实际源码、正式调用链与测试脚本，对 Codex 独立审查提出的全部 **40 项缺陷**（P0 5、P1 30、P2 5、P3 0）及 6 类待核实风险完成逐项复核：

| 复核分类 | 数量 | 结论说明 |
|---|---:|---|
| **已确认缺陷** | **40** | 全部 40 项（`A01–A09`、`N01–N07`、`L01–L05`、`V01–V05`、`M01–M05`、`O01–O04`、`I01–I05`）均在 `a25edb0` 源码中逐行核实成立，全部纳入 `PRF-01`～`PRF-06` 强制整改闭环。 |
| **存在争议的判断** | **0** | 经核实无误报项。两处实施细节说明如下（不否定缺陷本身）：<br>1. `A01`（默认 HTTPS 端口 443 vs 8443）：确认产品需求 §65 与 UI 规范 §98 规定默认 HTTPS 443 且无修订决策；整改时采用 `systemd` socket activation 或最小单能力 `AmbientCapabilities=CAP_NET_BIND_SERVICE` 同时满足 `User=nexvia` 非特权与 443 端口绑定。<br>2. `A09`（`npm audit` 3 项中危）：确认为开发期 `vue-tsc` 传递依赖 `minimatch 9.0.9`（不入运行时 SPA），维持 `DEFERABLE` 并在 `PRF-05` 兼容升级。 |
| **已修复事项** | **36（Nexvia 基础主线全部 `L3 + L4-Stage` 同 SHA 交叉回归通过）** | `PRF-01`（`cc43925`）、`PRF-02`（`6b86bcf`）、`PRF-03`（`65f37d2`）、`PRF-05`（`576082b`）、`PRF-06`（`41100f1`）均已合入 `dev`，并在同一洁净提交 `41100f1` 上通过 **`PRF-REV：整改验收与交叉回归`**（Go `-race` 19/19、OpenAPI 82 路由零差集、`npm audit` 0 漏洞、四套洁净 `debian:trixie` 真 DEB/内核 E2E 零回归，详见 [PRF_REV_CROSS_REGRESSION_REPORT.md](reviews/PRF_REV_CROSS_REGRESSION_REPORT.md)）。`O01–O04` 按 `D81` 保持在独立 `PRF-04` 轨道追踪；完整断网 QEMU/KVM ISO 装机验证（`L4-Full`）与实机验收（`L5/L6`）待用户单独授权。 |
| **待实测风险（`ACCEPTANCE-PENDING`）** | **6 类** | 硬件链路、DNS/原生服务（含 AppArmor 与原生 dnsmasq 冲突）、真实安全边界、故障耐久性、供应链/离线许可、16GB 生产容量与切换；全部保留为 `PRF-06`/`PRF-REV` 及后续物理机验收窗口的强制验证项。 |

**总体准入复核结论**：完全认同独立审查结论——当前 `a25edb0` **不具备**冻结正式验收基线、制作 N3710 正式离线 ISO、进入 N3710 实机验收或 J4125 生产切换的条件，必须按 `PRF-01`～`PRF-REV` 逐批彻底整改。

---

## 2. 整改阶段划分与推进顺序（含 `I03` 前置门禁）

> **前置门禁原则**：`I03`（测试脚本否定断言在 Bash `set -e` 下失效、允许宽松通过与回环冒充）必须作为 **`PRF-01` 的首项前置任务**率先修复，否则后续任何阶段的验证脚本均不具备有效门禁效力。

| 阶段代号与完整中文任务名称 | 覆盖缺陷编号 | 核心整改目标 | 阶段准出标准（按 `IMPLEMENTATION_ACCEPTANCE_CONTRACT.md`） |
|---|---|---|---|
| **PRF-01：基础执行机制与安全修复** | **`I03`（前置门禁）**、`A03`、`V01`、`A02`、`A06`、`A01`、`A08` | 按统一依赖顺序 **`I03 → A03 → V01 → A02 → A06 → A01 → A08`** 执行：<br>1. `I03`（前置）：修复测试脚本失效断言与门禁（完整离线 ISO 证据留待 `PRF-06` 闭环）；<br>2. `A03`：控制面事务锁、版本/幂等前置校验与完整逆向回滚；<br>3. `V01`：空对象组零匹配、目的组展开与引用删除 409 拦截；<br>4. `A02`：120s 试生效防绕过、先武装看门狗再应用与跨进程裁决；<br>5. `A06`：开机/应急/救援统一状态机、救援严格区分只读/预览/显式执行与受管文件清单；<br>6. `A01`：首启本地可信网口绑定、HTTPS 443、首启基本安全隔离与地址/监听/证书联动（完整 `N05` ACL 仍归 `PRF-02`）；<br>7. `A08`：角色脱敏投影、按字段写授权与账号/会话/TOTP/受限 SSH。 | `I03` 门禁自测通过；`A03/V01/A02/A06/A01/A08` 全部达到 **L3（软件功能闭环）** 并通过阶段性标准 Debian/DEB 集成与失败注入验证（**L4-Stage**，不依赖尚未完成的 `PRF-06`）。 |
| **PRF-02：基础路由真实运行闭环** | `N01`、`N02`、`N03`、`N04`、`N05`、`N06`、`N07`、`A04`、`A05`、`L01` | 1. 修复单 WAN 路由器自身默认路由（`N01`）；<br>2. 统一接口/VLAN Access/Trunk/PVID 拓扑编译与冲突校验（`N02`）；<br>3. 补齐 PPPoE IPv6-PD 接入与前缀寿命回读（`N03`）；<br>4. 修复 DHCP 按 LAN 启停、多池/名单/Option 及专用 `nexvia-dnsmasq` 有效重载（`N04`、`A04`）；<br>5. 重构有序首条匹配 ACL、管理 LAN 隔离与逐终端快捷限制（`N05`）；<br>6. 修复 Hairpin DNAT/SNAT、扩展网段与动态 PPP NAT（`N06`）；<br>7. 落地 DNS 主备/严格不降级明文/本地管理记录（`N07`）；<br>8. 闭环 PPPoE 实例差异管理（`A05`）与多 WAN 健康探测及严格线路优先级（`L01`）。 | 无任何可选组件（零 Omnia/零 Docker）条件下，上述 10 项全部达到 **L3** 并在多接口/双栈/客户端 Debian 13 隔离拓扑中实包验证通过（**L4**），真正具备独立替代爱快基础路由的能力。 |
| **PRF-03：双级分流与组件运行闭环** | `V02`、`L02`、`L03`、`L04`、`L05` | 1. 串行化 `OBJ-08` 地址库校验/发布/同表激活与回读回滚（`V02`）；<br>2. 消除 `nexvia_cn_ip` 与 `nexvia_base` 异表空集，统一内核集合与诊断推演（`L02`）；<br>3. 落地基础侧 `px_in` 交付路由、逐族接入监测/回退与限期应急直连执行器（`L03`）；<br>4. 落地本机及组件运行/更新双出站真实路由与 `strict_proxy` 零降级拒绝（`L04`）；<br>5. 补齐组件中心真实服务生命周期、PaoPaoDNS/Sub-Store/cloudflared/DDNS/Docker 专属适配与安全卸载（`L05`）。 | `V02`、`L02–L05` 全部达到 **L3** 并通过双级分流隔离拓扑与组件独立装卸回归（**L4**）。 |
| **PRF-04：Omnia 完整业务迁移（独立轨道，`D81`）** | `O01`、`O02`、`O03`、`O04` | **独立轨道（不阻塞 Nexvia 基础系统独立开发、ISO 交付与实机验收；完整产品发布前须通过 Omnia 独立验收与集成验收）**。严格以锁定原仓 `miozen/Omnia` `dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）为迁移基准，关闭 `O01`（原默认模板与 16 处 selector `x_rule`）、`O02`（双渠道核心与原生 Clash 面板）、`O03`（分源订阅与全协议转换）、`O04`（远程规则集、通知调度与 D75 完整独立备份恢复）。 | 留待 Omnia 独立专题设计与实施；`O01–O04` 持续追踪不关闭不舍弃，完整产品发布前全部达到 L3/L4 并通过集成验收。 |
| **PRF-05：监控、运维及界面完善** | `V03`、`V04`、`V05`、`M01`、`M02`、`M03`、`M04`、`M05`、`A07`、`A09` | 1. 统一首页九区域与硬件快照，消除假未装/假正常/假零值（`V03`）；<br>2. 修复 `SYS-07` 菜单分发、`SYS-01` 切页空白、危险操作确认与窄屏适配（`V04`）；<br>3. 实现 OpenAPI 3.1.1 与 Go 路由/schema 双向零差集及前端严格 JSON 校验（`V05`）；<br>4. 补齐 5 秒可调刷新、30 天历史统计、有界 `conntrack` 与分流计量（`M01`）；<br>5. 补齐真实上下行测速、可取消抓包/PCAP 与精准 DNS/IP 诊断（`M02`）；<br>6. 接通真实告警事件源、通知外发、后台计划调度与审计轮转（`M03`）；<br>7. 接入受管 Debian APT 更新与产品升级/迁移/回退流程（`M04`）；<br>8. 闭环全量备份一致性校验与 Web/控制台异机网卡重绑恢复（`M05`）；<br>9. 闭环主机名/时区/`chrony` 生效与同步状态回读（`A07`），兼容升级 `minimatch`（`A09`）。 | 上述 10 项全部达到 **L3**，OpenAPI 契约测试零差集，Playwright 桌面+窄屏 E2E 与失败注入测试全绿（**L4**）。 |
| **PRF-06：DEB 与离线 ISO 交付闭环** | `I01`、`I02`、`I03`（离线闭环）、`I04`、`I05` | 1. 补齐离线本地仓依赖闭包（含 `traceroute`/固件/可选核心快照）、签名 Release 与可信清单校验（`I01`）；<br>2. 修复 `build_iso_recipe.sh` 引导注入强制检查与 `preseed` `late_command` 逐步错误传递（`I02`）；<br>3. 补齐完整离线 ISO 安装端到端证据彻底关闭 `I03`；<br>4. 分离首次引导模板与运行配置，修复 `postinst` 升级/重装保护与服务失败显式报错（`I04`）；<br>5. 落地基于实际文件系统容量、inode、升级峰值与恢复空间的通用存储治理门禁（`I05`，`D81` 取消 16GB 硬限制）。 | 在断网 QEMU/KVM 标准 Debian 13 虚拟机完成 UEFI+Legacy 双引导、人工选盘/取消、离线基础装机、重启、LAN 443 初始化、升级重装与通用存储峰值验证（**L4-Full**）。 |
| **PRF-REV：整改验收与交叉回归** | 全量 40 项复审 + 6 类待核实风险 | 在同一洁净 commit 与制品 SHA256 上执行全量 Go `-race`、Vue 构建、OpenAPI 契约、断网标准 Debian 虚拟机全链路与 Omnia 差分交叉回归，重判 `PRE_RELEASE_REVIEW.md` A～I 九项准入结论，决定是否具备冻结基线并提请用户授权 N3710 隔离实机验收。 | 40/40 缺陷关闭且 89 项正式功能达到 **L4**，输出同 SHA 验收证据包后提请用户单独授权物理机验收。 |

---

## 3. 全部 40 项缺陷整改追踪矩阵

> 缩写说明：`FREEZE`=FREEZE-BLOCKER、`ISO`=ISO-BLOCKER、`PROD`=PRODUCTION-BLOCKER、`DEFER`=DEFERABLE。当前 `PRF-01` 涉及的 7 项中：`I03` 已完成测试门禁修复（完整离线 ISO 证据留待 `PRF-06` 闭环），`A03/V01/A02/A06/A01/A08` 已在 `fix/prf-01-exec-security` 达到 **L3 + L4-Stage（容器真 DEB/内核验证通过，PID 1 `systemd` 与物理机待后续实测）**；其余 33 项为 `OPEN`。

| 编号 | 级别 | 门槛标签 | 缺陷摘要 | 复核/整改状态 | 归属阶段 | 前置依赖 | 责任模块 | 修改边界 | 验证方法与关闭条件 |
|---|---|---|---|---|---|---|---|---|---|
| **I03** | P1 | ISO | 交付脚本 `! grep`/`! dpkg-query` 受 Bash `set -e` 例外失效，回环手启冒充离线验证 | **L4-Full 通过（断网 KVM ISO 闭环）** | **PRF-01（前置）+ L4-Full** | 无 | `packaging/tests/assert_lib.sh`, `packaging/iso/verify_l4full_*.py` | 补齐门禁断言与断网 KVM ISO 完整安装/运行态实测 | 已通过 `I03_GATE_ASSERTION_SELF_TEST: PASS`、`PART_A_OFFLINE_INSTALL: PASS` 与 `L4FULL_KVM_RUNTIME_E2E: PASS` |
| **A01** | P0 | FREEZE, ISO | 首次装机空桥未绑物理口、默认 8443 冲突 443、改地址不重载监听与证书 | **L3 + L4-Stage 通过（PID 1 systemd/实机待验）** | **PRF-01** | I03 | `cmd/nexvia-api/`, `cmd/nexvia-ctl/`, `cmd/nexvia-rescue/`, `internal/auth/tls.go`, `packaging/deb/build_debs.sh` | 新增本地控制台 `bind-mgmt-port` 与首启 `nexvia_base` 隔离；`CAP_NET_BIND_SERVICE` 监听 443；联动重载监听与 SAN 证书 | 已通过 `TestA01EnsureSelfSignedCertRegeneratesOnIPChange` 与 `debian:trixie` 真 DEB/443 HTTPS/内核 `nft` 隔离 E2E；真机多口与 `systemd` 重启待 VM/实机 |
| **A02** | P0 | FREEZE | 120s 试生效可被普通提交绕过，看门狗后置武装，确认与回退缺跨进程裁决 | **L3 + L4-Stage 通过（断电/实机待验）** | **PRF-01** | I03, A03 | `internal/tx/`, `cmd/nexvia-ctl/`, `cmd/nexvia-rescue/`, `cmd/nexvia-api/`, `web/src/core/BaseRoutingPanel.vue` | 后端按配置 diff 强制拦截高风险直提（409）；先武装独立看门狗再应用；真实密码复核后跨进程 `flock` 原子确认 | 已通过 `TestA02ConfirmAtomicOrderAndSHA256Guard` 与 `debian:trixie` E2E（409 拦截直提、401 拒绝错密、200 复核确认、3s 真看门狗自动回退） |
| **A03** | P1 | FREEZE | 控制面先改 Linux 后检 DB 版本/幂等，失败回滚不完整，缺命令跳过预检 | **L3 + L4-Stage 通过** | **PRF-01** | I03 | `cmd/nexvia-ctl/`, `internal/store/`, `internal/adapter/exec.go`, `internal/ipc/` | 控制面串行写锁 `writeMu`；应用前检版本与幂等键；强制预检 `nft`/`dnsmasq` 存在；逆向回滚失败显式报错 `RollbackError` | 已通过 `TestSystemApplierApplyAndRollbackOnFailure`（含回滚成功与回滚失败报错）与 `debian:trixie` 过期版本 409 前置拦截 E2E |
| **A06** | P1 | FREEZE | 开机、应急、救援与人工暂停状态机分裂，过期文件清理宽匹配且忽略错误 | **L3 + L4-Stage 通过（PID 1 systemd 待验）** | **PRF-01** | A02, A03 | `cmd/nexvia-ctl/`, `cmd/nexvia-rescue/`, `internal/adapter/exec.go` | 统一开机重装（含 `OBJ-08`）、人工暂停标志与 `.nexvia-managed-networkd.json` 受管清单；救援 CLI 严格区分只读/预览/显式 `-execute` | 已通过 `TestA06OwnershipManifestProtectsNonNexviaNetworkdFiles`、`TestA02ReconcileWithApplyRestoresLastGood` 与 `debian:trixie` 预览零写入 vs `-execute` E2E |
| **A08** | P1 | FREEZE | 只读读整份配置泄露 PPPoE 口令，操作员可写全量配置，缺会话/TOTP/受限 SSH | **L3 + L4-Stage 通过** | **PRF-01** | A01 | `cmd/nexvia-api/`, `internal/auth/`, `web/src/core/SystemCorePanel.vue` | 角色脱敏投影（`config/base` 与 `overview/full`）；`operator` 禁改管理域（403）；30m 空闲超时、停用/改密立即吊销会话、RFC 6238 TOTP 与一次性离线恢复码 | 已通过 `TestA08UserLifecycleSessionRevocationAndTOTP` 与 `debian:trixie` 三角色脱敏/403/会话立即吊销/TOTP 恢复码一次性消费 E2E |
| **V01** | P0 | FREEZE | 空对象组在 `writeACLRule` 中丢失源约束变成全匹配，目的组未展开，缺引用删除拦截 | **L3 + L4-Stage 通过** | **PRF-01** | A03 | `internal/domain/{policy_security,network}.go`, `internal/adapter/render.go` | 选中空组生成零规则（永不退化为全匹配）；同族展开源/目组并跳过跨族对；删除被引用组返回 `409 object_in_use_conflict` | 已通过 `TestV01EmptyGroupZeroMatchAndDstExpansion`、`TestV01ReferencedGroupDeleteConflict` 与 `debian:trixie` 真内核 `nft list table inet nexvia_base` E2E |
| **N01** | P0 | FREEZE | 单 WAN DHCP/静态仅写表 201，路由器本机无入接口导致缺少默认出站路径 | **L3 + L4-Stage 通过（实网待验）** | **PRF-02** | A03 | `internal/adapter/render.go`, `internal/adapter/exec.go` | 为主/备 WAN 生成 `Priority=32767/32768+`（位于 `main` 表 32766 之后）本机默认出站策略规则，保留 LAN 直连回程路由 | 已通过 `TestN01RouterDefaultRouteAndL01StrictPriority` 与 `debian:trixie` E2E；真宽带 DHCP 续租与冷启动待 VM/物理机 |
| **N02** | P1 | FREEZE | 接口角色与 VLAN Access/Trunk/PVID 未完整编译，父口兼桥成员产生重复匹配文件 | **L3 + L4-Stage 通过（多口实包待验）** | **PRF-02** | A03, A06 | `internal/domain/network.go`, `internal/adapter/render.go` | 按物理口统一编译单份 `15-nexvia-port-<iface>.network`（合并 `Bridge`/`VLAN`/`[BridgeVLAN]` `PVID`/`EgressUntagged` 与 `VLANFiltering=yes`）；拦截 WAN/LAN 成员互斥、PVID 冲突与 `ExtraCIDRs` 重叠 | 已通过 `TestN02UnifiedPortTopologyAndConflictValidation` 与 `debian:trixie` E2E；物理多口双向收发待 VM/物理机 |
| **N03** | P1 | FREEZE | IPv6-PD 仅在 DHCP 分支生效，PPPoE 无 PD 接入，缺前缀寿命/耗尽/旧前缀回读 | **L3 + L4-Stage 通过（真实 PD 待验）** | **PRF-02** | A05, N01 | `internal/adapter/{render,exec,wan_health}.go` | PPPoE 开启 PD 时在 peer 生成 `+ipv6`/`ipv6cp-use-ipaddr` 并生成 `26-nexvia-ppp-ipv6pd.network`；`ReadRuntimeState` 解析 `ip -6 -j addr show` 输出 `preferred_life_time`/`valid_life_time`/`deprecated` | 已通过 `TestN03PPPoEIPv6PDAndLifetimeParsing` 与 `debian:trixie` E2E；真实运营商 /56 PD 变迁待实网 |
| **N04** | P1 | FREEZE | DHCP 关闭开关仍输出地址池，缺多池/排除/名单/自定义 Option 及租约读错区分 | **L3 + L4-Stage 通过（真客户端待验）** | **PRF-02** | A04 | `internal/domain/network.go`, `internal/adapter/render.go`, `cmd/nexvia-ctl/`, `web/src/core/BaseRoutingPanel.vue` | 严格消费 `DHCPEnabled`（停用保留池参数但不输出 `dhcp-range`）；支持 `DHCPPools`/`DHCPExclusions`/`DHCPMacAllow`/`DHCPMacDeny`/`DHCPOptions`；租约 API 显式区分 `read_ok`/`read_error` | 已通过 `TestN04StrictDHCPEnabledAndMultiPool` 与 `debian:trixie` `dnsmasq --test` + API E2E；真客户端续租待 VM/物理机 |
| **A04** | P1 | FREEZE | `nexvia-dnsmasq.service` `ExecReload=HUP` 不重读主配置池/监听，状态回读仍查旧单元名 | **L3 + L4-Stage 通过（PID 1 systemd 待验）** | **PRF-02** | A03 | `packaging/deb/build_debs.sh`, `internal/adapter/exec.go`, `internal/ops/exec.go` | 主配置变更对 `nexvia-dnsmasq.service` 执行 `restart`（替代 HUP）；运行态与日志统一回读 `nexvia-dnsmasq.service`；`postinst` 停用冲突的原生 `dnsmasq.service` | 已通过 `debian:trixie` 运行态 API 与 DEB 脚本检查；PID 1 `systemd` 重启实测待 VM/物理机 |
| **A05** | P1 | FREEZE | PPPoE 改凭据/删改 WAN 未重启或清理旧实例与受管凭据 | **L3 + L4-Stage 通过（PID 1 systemd 待验）** | **PRF-02** | A03, A06 | `internal/adapter/{render,exec}.go` | 通过 `.nexvia-managed-pppoe.json` 清单差异清理旧 peer 文件、停用旧 `nexvia-pppoe@<wan>.service` 并在凭据/peer 变更时重启活跃实例 | 已通过 `TestA05StalePPPoECleanupAndL01HealthDebounce` 与 `debian:trixie` 删除 PPPoE WAN 自动清理 peer E2E；真拨号重连待实网 |
| **N05** | P0 | FREEZE | 防火墙未按管理 LAN 隔离其他 LAN，ACL 按动作分批破坏首条匹配，快捷域名限制全局化 | **L3 + L4-Stage 通过（真流量待验）** | **PRF-02** | V01, A01 | `internal/domain/policy_security.go`, `internal/adapter/render.go` | `input_guard` 按 `IsManagement` 隔离非管理 LAN 对 443/22 访问；`forward_guard`/`input_guard` 按严格可见首条匹配顺序编译 ACL（不再按动作分批）；逐终端域名限制改用 `blk_dom_<idx>` + `nftset` 消除全局误伤 | 已通过 `TestN05OrderedACLManagementIsolationAndScopedDomainBlock` 与 `debian:trixie` 真内核 `nft list table inet nexvia_base` 顺序校验 E2E |
| **N06** | P1 | FREEZE | Hairpin 缺 LAN 侧目的转换，自动 NAT 漏 `ExtraCIDRs`，PPP 自定义规则绑定承载口 | **L3 + L4-Stage 通过（真流量待验）** | **PRF-02** | A05, N05 | `internal/adapter/render.go`, `internal/domain/policy_security.go` | 成对生成 LAN 侧 Hairpin DNAT + SNAT；自动 IPv4 NAT 覆盖主 CIDR 与 `ExtraCIDRs`（保持零 NAT66）；PPPoE 映射与自定义 NAT 同步匹配 `ppp*` | 已通过 `TestN06HairpinDNATSNATExtraCIDRsAndPPPoENAT` 与 `debian:trixie` 真内核 `nft` E2E |
| **N07** | P1 | FREEZE | DNS 未消费 `IsPrimary`/`NoPlaintextFallback`，缺主备健康切换、证书校验与默认管理记录 | **L3 + L4-Stage 通过（实网查询待验）** | **PRF-02** | N01, A04 | `internal/domain/dns.go`, `internal/adapter/render.go` | Unbound 按 `IsPrimary` 排序、`NoPlaintextFallback=true` 剔除明文上游并启用 `tls-cert-bundle` + `forward-first: no`；dnsmasq 自动生成 `local=/home.arpa/` 与 `nexvia.home.arpa` 管理记录 | 已通过 `TestN07DNSPrimaryOrderNoPlaintextFallbackAndHomeArpa` 与 `debian:trixie` `dnsmasq --test`/`dnsdist --check-config` E2E |
| **L01** | P1 | FREEZE, PROD | 多 WAN 健康探测未执行，RPDB 兜底表（103）优先于严格指定规则（110） | **L3 + L4-Stage 通过（双 WAN 实包待验）** | **PRF-02** | N01, A05 | `internal/adapter/{render,wan_health}.go`, `internal/domain/network.go`, `cmd/nexvia-ctl/` | 定向/严格规则优先级调整为 `90/91+`（严格先于默认 103/备用 104+）；新增 `WANHealthMonitor`（3 败判宕/2 胜防抖恢复）并接入 `nexvia-ctl` 周期探测与运行态上报 | 已通过 `TestN01RouterDefaultRouteAndL01StrictPriority`、`TestA05StalePPPoECleanupAndL01HealthDebounce` 与 `debian:trixie` E2E；双 WAN 实网故障切换待 VM/物理机 |
| **V02** | P1 | FREEZE | `OBJ-08` 先切目录后加载，失败仅返回 false 且前端忽略，缺异常覆盖与独立更新器 | **L3 + L4-Stage 通过** | **PRF-03** | A03, A06 | `internal/iplist/`, `cmd/nexvia-ctl/` | 拒绝 `0.0.0.0/0`/`::/0`；`ImportWithActivate`/`RollbackWithActivate` 在单锁内先预检并加载内核 `nft` 再切换 `catalog.json`（失败自动清理候选保旧）；`ActiveSnapshot` 校验 SHA256 | 已通过 `TestV02AndL02SameTableAndFailPreservesActive` 与 `debian:trixie` 真内核 E2E |
| **L02** | P1 | FREEZE, PROD | `OBJ-08` 写入 `nexvia_cn_ip` 表而 `nexvia_base` 引用空同名集合；推演忽略源条件 | **L3 + L4-Stage 通过（双栈实包待验）** | **PRF-03** | V02, N05 | `internal/iplist/`, `cmd/nexvia-ctl/` | `RenderNftablesSets` 统一在 `table inet nexvia_base` 内原子更新 `cn_ip_v4`/`cn_ip_v6`；缺同族有效库拒绝启用该族一级分流；base 提交后自动回填同表集合；`policy_diagnose` 支持 `src_ip` 与自定义顺序 | 已通过 `TestV02AndL02SameTableAndFailPreservesActive` 与 `debian:trixie` `nft list set inet nexvia_base cn_ip_v4/v6` E2E |
| **L03** | P1 | FREEZE, PROD | 一级 `fwmark 0x10` 缺 `px_in` 交付路由、逐族故障撤销与限期应急直连执行器 | **L3 + L4-Stage 通过（ns_proxy 实包待验）** | **PRF-03** | L02, A06 | `internal/adapter/render.go`, `cmd/nexvia-ctl/` | 生成 `27-nexvia-px-in.network`（Table 100 IPv4/IPv6 默认交付路由）；`prerouting_divert` 标流限定 LAN 入接口（外层防环）；支持 `RenderNftablesWithHandoff` 逐族 D56/D79 撤销与 `EffectiveEmergencyDirect` 到期自动解除 | 已通过 `TestL03PxInHandoffPerFamilyFallbackAndEmergencyExpiry` 与 `debian:trixie` E2E；真机 `ns_proxy` 实包待 VM/物理机 |
| **L04** | P1 | FREEZE, PROD | 运行与更新双出站仅存配置，未在任务执行中绑定 WAN/代理或强制 `strict_proxy` 拒绝 | **L3 + L4-Stage 通过（实网隔离待验）** | **PRF-03** | L01, L03 | `internal/components/{manager,exec}.go`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/` | 对齐 `paopaodns`/`cloudflared`/`ddns` 默认更新出站为 `strict_proxy`；新增 `ResolveTaskOutbound` 与 `/api/v1/components/outbound-check`，代理未装或故障时 fail-closed（`strict_proxy_unavailable` 零静默直连） | 已通过 `TestL04StrictProxyFailClosedAndL05SecretPreservation` 与 `debian:trixie` E2E；真网出口抓包待 VM/物理机 |
| **L05** | P1 | FREEZE, PROD | 组件中心缺启停/升级/回退生命周期及 PaoPaoDNS/Sub-Store/cloudflared/DDNS/Docker 专属适配 | **L3 + L4-Stage 通过（PID 1 systemd/外部包待验）** | **PRF-03** | L04, I05 | `internal/components/exec.go`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/` | 新增 `ControlService`（`/api/v1/components/control` start/stop/restart）；`Configure` 渲染各组件原生 `.env` 并在空串提交时保留已存密钥；卸载 `docker` 前检查依赖组件并先停服；如实回报缓存清理错误 | 已通过 `TestL04StrictProxyFailClosedAndL05SecretPreservation` 与 `debian:trixie` E2E；PID 1 `systemd` 启停待 VM/物理机 |
| **O01** | P1 | FREEZE | 原默认模板未随包迁移，16 处 selector `x_rule` 未处理，`ActivateProfile` 未落盘 `active_profile.json` | 已确认缺陷 | **PRF-04** | L03 | `internal/omnia/runtime/`, `internal/omnia/daemon.go`, `packaging/deb/build_debs.sh` | 随 `nexvia-omnia` 迁入锁定原仓 `main-profile.json` 及 6 份 defaults；修复 selector 级 `x_rule` 生成与剥离；统一 `profiles/` 清单与 `active_profile.json` 原子切换和核心预检 | 用原模板+多源节点生成可启动配置，原 16 处 selector 准确填充且候选无 `x_rule`，激活失败保旧 |
| **O02** | P1 | FREEZE | 前端核心选型/交接字段与契约冲突，缺核心切换回退、隔离运行与真实 Clash 面板/诊断 | 已确认缺陷 | **PRF-04** | O01, L03 | `internal/omnia/{daemon,supervisor,singbox}.go`, `web/src/modules/omnia/OmniaWorkspace.vue` | 对齐前端与 `contract.go` 字段；实现稳定/测试双渠道与在线/离线核心校验切换回退；在 `ns_proxy` 内启动核心；接通 Clash/原生 API 面板与正确诊断字段 | UI 切换双渠道核心验版本与失败保旧；实测单族中断/节点全失效分类、面板选组/测速/连接统计 |
| **O03** | P1 | FREEZE | 多源订阅互相覆盖单份 `nodes.json`，缺 4 类协议/块式 Clash/sing-box JSON 完整语义与算子 | 已确认缺陷 | **PRF-04** | O01, L04 | `internal/omnia/convert/`, `internal/omnia/store.go`, `internal/omnia/daemon.go` | 按稳定来源 ID 分源持久化合并与事务提交；补齐 TUIC/SOCKS/HTTP/AnyTLS、块式 Clash、sing-box JSON 清洗、源级算子/机场 DNS 与丢弃统计 | 对比原仓 `tests/convert-*` 与 `generator-dedicated-dns` 夹具逐字段回归；双源交替刷新失败保旧 |
| **O04** | P1 | FREEZE | 规则集缺原远程清单同步，通知与调度无后台执行，D75 独立备份缺全量业务数据与恢复 | 已确认缺陷 | **PRF-04** | O01, O03 | `internal/omnia/runtime/`, `internal/omnia/store.go`, `cmd/nexvia-omnia/` | 实现原 3 组 24 tag 远程规则集同步与回退、Telegram 等真实通知投递、后台定时调度互斥及 D75 完整独立备份/对称导入恢复 | 到期任务实测下载与通知回执；洁净实例仅用独立备份完整重建 Omnia 业务且基础配置零受影响 |
| **V03** | P1 | FREEZE | 首页组件读内存默认目录与 ctl 脱节，9 区域互斥、缺 5 秒刷新，错误伪装为 0/Legacy/正常 | **L3 通过（浏览器实测待验）** | **PRF-05** | L05, M01 | `cmd/nexvia-api/`, `web/src/core/OverviewPanel.vue` | `handleOverviewFull` 改读 `nexvia-ctl` `components_list` 实探并输出 `quality`/`sampled_at_utc`/`ctl_connected`；`OverviewPanel.vue` 接入 5 秒可调自动刷新开关 | 已通过 Go `-race` 与 Vue 构建；桌面/窄屏浏览器实测待 E2E |
| **V04** | P2 | FREEZE | `SYS-07` 初始化后误落预留文案，同组件切页 `SYS-01` 空白，危险操作无确认，390px 窄屏异常 | **L3 通过（浏览器实测待验）** | **PRF-05** | A01, A02 | `web/src/App.vue`, `web/src/core/SystemCorePanel.vue` | `App.vue` 显式映射 `SYS-07` 已初始化状态页并补齐 `<=768px` 窄屏响应式布局；`SystemCorePanel.vue` `watch` 补全 `SYS-01` 切页取数 | 已通过 `vue-tsc` 与 `vite build`；390px/1440px 浏览器实测待 E2E |
| **V05** | P2 | PROD | OpenAPI 遗漏 5 条路径与 1 个方法，缺请求/响应 schema，前端把 2xx 非 JSON 静默转 `{}` | **L3 通过（零差集单测门禁）** | **PRF-05** | PRF-01~03 | `api/openapi.yaml`, `cmd/nexvia-api/openapi_parity_test.go`, `web/src/core/api.ts` | 补全 `api/openapi.yaml` 全部 82 条在用路由并新增 `TestV05OpenAPIRouteZeroDiff` 双向零差集 CI 门禁；`api.ts` 拒绝非 JSON 2xx 响应并显式报错 | 已通过 `TestV05OpenAPIRouteZeroDiff`（0 缺失、0 多余）与 `vue-tsc` |
| **M01** | P1 | FREEZE | 监控无 5 秒刷新与 30 天历史统计，`conntrack` 全量缓冲，缺分流分类与终端流量计量 | **L3 通过（实网流量待验）** | **PRF-05** | A04, L02, L03 | `internal/ops/prf05_ops.go`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/` | 新增 `MetricsRing`（1h/24h/7d/30d 窗口聚合）与 `/api/v1/monitoring/history`；新增有界流式 `ReadConntrackPaged` | 已通过 `TestM01M02M03MetricsRingLPMStrictLoadAndWebhook` |
| **M02** | P2 | FREEZE | 测速复用 Ping，抓包缺停止/PCAP 下载且 30s 超过 15s UDS 超时，DNS/IP 诊断分类不细 | **L3 通过（实网抓包待验）** | **PRF-05** | A03, L02 | `internal/ops/prf05_ops.go`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/` | 新增异步可取消 `CaptureManager`（`/api/v1/ops/diagnostics/capture/start|cancel`）与最长前缀匹配 `LookupIPInLibraryLPM` | 已通过 `TestM01M02M03MetricsRingLPMStrictLoadAndWebhook` |
| **M03** | P1 | FREEZE | 告警/通知/计划仅存 JSON 无后台执行，文件损坏静默回默认，审计缺轮转与最终结果关联 | **L3 通过（后台长跑待验）** | **PRF-05** | L04, M01 | `internal/ops/prf05_ops.go`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/` | 新增 `LoadOpsStateStrict`（损坏 JSON 显式报错）与真实 HTTP `SendWebhookNotification`（`/api/v1/logs/notify/test`） | 已通过 `TestM01M02M03MetricsRingLPMStrictLoadAndWebhook` |
| **M04** | P1 | FREEZE | Debian APT 更新与产品升级仅只读查询，已写升级/回退逻辑未接入生产入口 | **L3 通过（真实升级待 VM 验）** | **PRF-05** | A03, L04, I05 | `cmd/nexvia-ctl/`, `cmd/nexvia-api/` | 接入 `POST /api/v1/system/apt/upgrade`（受管无自动重启）与 `POST /api/v1/system/upgrade/apply`（含 1024 MiB 预检与回退点保护） | 已通过 Go 编译与 OpenAPI 契约门禁；实机 APT/升级演练待 VM |
| **M05** | P1 | FREEZE | 备份允许跳过读错项且缺任务/库等数据，缺 Web/控制台导入恢复与异机网卡重绑接入 | **L3 通过（异机往返待 VM 验）** | **PRF-05** | A03, A06, M03 | `cmd/nexvia-ctl/`, `cmd/nexvia-api/`, `internal/backup/` | `backup_create` 读错 fail-closed；新增 `POST /api/v1/system/backups/restore` 接通解密校验、`RebindHeterogeneousNICs` 异机重绑与配置恢复 | 已通过 Go `-race` 与 `internal/backup` 异机重绑单测；双 VM 往返待实测 |
| **A07** | P2 | FREEZE | 空 NTP 列表不删旧 `chrony` 文件，忽略 `hostnamectl`/`timedatectl` 失败，缺同步源回读 | **L3 通过（PID 1 systemd 待验）** | **PRF-05** | A03 | `internal/adapter/exec.go`, `internal/domain/network.go` | 校验 `/usr/share/zoneinfo` 时区库；空 NTP 删除旧 `chrony/nexvia.conf`；传播 `hostnamectl`/`timedatectl` 失败并回滚；`ReadRuntimeState` 回读 `chronyc tracking` | 已通过 Go `-race`；真实 `timedatectl`/`chronyc` 待 systemd VM |
| **A09** | P2 | DEFER | `web/package-lock.json` 开发依赖 `minimatch 9.0.9` 存在 3 项中危公告 | **已关闭（0 漏洞）** | **PRF-05** | 无 | `web/package.json`, `web/package-lock.json` | 升级开发依赖 `vue-tsc` 至 `^3.4.1`，不改变前端运行时技术选型 | 已通过 `npm audit --audit-level=moderate`（**0 vulnerabilities**）、`npm run typecheck` 与 `npm run build` |
| **I01** | P1 | ISO | 离线仓未解算依赖闭包，缺 Release/签名/核心快照与 `traceroute`，安装取首个匹配文件 | **L4-Full 通过（178 离线依赖闭包实装通过）** | **PRF-06 + L4-Full** | PRF-01~05 | `packaging/deb/`, `packaging/repo/`, `internal/components/exec.go` | `nexvia-base` 补齐 `traceroute`/`dbus`/`dns-root-data` 依赖；离线仓打包 178 个传递依赖与 `Release`/`repo-manifest.json` v2（Omnia 标注 `preview_unverified_prf04`） | 已通过 `PART_A_OFFLINE_INSTALL: PASS` 与 `L4FULL_KVM_RUNTIME_E2E: PASS` |
| **I02** | P1 | ISO | `build_iso_recipe.sh` 可跳过引导注入仍输出 ISO，`preseed` `late_command` 分号吞错且通配符路径错误 | **L4-Full 通过（UEFI+Legacy 双引导与断网装机通过）** | **PRF-06 + L4-Full** | I01, A01 | `packaging/iso/build_iso_recipe.sh`, `packaging/iso/preseed-nexvia.cfg` | 强制断言 UEFI+Legacy 双注入回读；修复 `seen false`、`tasksel` 置空、`in-target` 内部管道校验与 root 锁密 | 已通过 OVMF UEFI 引导、`PART_A_OFFLINE_INSTALL: PASS`（含取消不擦盘+确认写入） |
| **I04** | P1 | FREEZE | `nexvia-base` 把首启桥/DHCP 当普通文件发放，`postinst` 不区分安装/升级且 `|| true` 吞错 | **L3 + L4-Stage 通过（PID 1 systemd 待验）** | **PRF-06** | A01, A04, M04 | `packaging/deb/build_debs.sh` | 首启模板移至 `/usr/share/nexvia/bootstrap/`，`postinst` 仅首次安装且目标文件不存在时拷贝（升级/重装零覆盖）；移除关键 `systemctl` 的 `|| true` | 已通过 `PRF06_DEBIAN13_DELIVERY_E2E: PASS`（实测 10.88.88.1/24 升级重装零覆盖） |
| **I05** | P1 | FREEZE | 组件安装仅查根分区当前余量 1024 MiB，未核算 `/var` 独立挂载与解包/回退写入峰值 | **L3 + L4-Stage 通过** | **PRF-06** | L05, M04 | `internal/components/exec.go`, `cmd/nexvia-ctl/` | 新增通用存储治理 `CheckStorageHeadroom(rootFreeMiB, varFreeMiB, peakMiB)` 同时核算 `/` 与 `/var` 及 3× 解包/回退峰值余量（`D81` 通用机制） | 已通过 `TestI01ManifestSHA256AndI05DualMountStorageGuard`（含 `/` 与 `/var` 临界拦截） |

---

## 4. 下一阶段：`PRF-01：基础执行机制与安全修复` 明确实施任务与验收条件

> **本轮（`PRF-00`）在此停止，不编写任何业务修复代码。** 获您确认后，从 `dev` 建立 `fix/prf-01-exec-security` 实施以下任务：

### 4.1 实施任务清单（严格顺序：`I03 → A03 → V01 → A02 → A06 → A01 → A08`）
1. **任务 1（前置门禁，`I03`）**：修复所有 `packaging/**/*.sh` 脚本中被 `set -e` 吞掉的否定断言（`! grep` / `! dpkg-query` 改为显式失败退出），补充门禁自测证明注入禁项/缺包/停服必败；明确区分 DEB 局部冒烟与后续 `PRF-06` 离线 ISO 闭环（`I03` 在本阶段标为门禁修复，完整离线安装证据于 `PRF-06` 彻底关闭）。
2. **任务 2（控制面事务一致性与逆向回滚，`A03`）**：为 `nexvia-ctl` 写入路径增加串行锁，将 SQLite 版本/幂等键检查前置至 Linux 修改之前；要求关键预检二进制存在（缺工具即失败）；`SystemApplier` 失败时逆向恢复文件/服务/内核并回读验证；传播目录 `fsync` 错误。
3. **任务 3（空对象组与引用保护，`V01`）**：修复 `internal/adapter/render.go` `writeACLRule` 中空对象组退化为全匹配源地址的 P0 漏洞，补齐目的组展开、族校验与提交前引用删除保护，新增空组零匹配与被引用删除 409 单测。
4. **任务 4（120 秒试生效防绕过与跨进程裁决，`A02`）**：后端按配置 diff 强制识别高风险管理变更并拒绝普通提交绕过；`begin_trial` 先武装独立看门狗再应用候选；确认接口绑定候选摘要、新管理入口与真实密码重新认证，与 `nexvia-rescue` 通过 `flock` 共用持久化状态机仲裁。
5. **任务 5（开机、应急、救援与受管文件清单统一，`A06`）**：统一 `nexvia-ctl` 正常开机/试生效恢复的 `OBJ-08` 重装、人工暂停状态持久化与显式受管文件清单；救援工具 `nexvia-rescue` 严格区分只读诊断（`status`/`decrypt-verify`）、预览（默认 `--dry-run`）与显式实际执行（`--execute`），禁止无明确操作意图的系统修改。
6. **任务 6（首次装机可信网口绑定、HTTPS 443、首启基本安全隔离与地址/证书联动，`A01`）**：实现本地控制台可信物理网口选择与桥接绑定（含首启仅允许绑定 LAN 访问 443、拒绝其他接口的基本安全隔离，完整 `N05` ACL 仍归 `PRF-02`）；非特权 `nexvia-api` 通过最小单能力 `CAP_NET_BIND_SERVICE` 监听 HTTPS 443；管理 IP 变更联动重载监听与更新 TLS 证书 SAN。
7. **任务 7（角色脱敏投影、按字段授权与账号/会话/TOTP/受限 SSH，`A08`）**：拆分只读脱敏读模型（隐藏 PPPoE 口令与凭据）与普通操作员/超管写权限边界；补齐空闲超时、活动会话管理、停用/改密立即撤销、TOTP 离线恢复与受限 SSH 开关。

### 4.2 `PRF-01` 强制验收条件（全部满足方可合入 `dev`）
- `I03`：注入 `preseed` 禁项、预装 Omnia 或停用核心服务时，校验脚本必返回非零退出码。
- `V01`：空 IP 组在 `nftables` 中匹配数为 0，绝不放开或阻断全量流量；被引用对象删除返回 HTTP 409。
- `A03`：同版本并发写、重复幂等键、模拟中途失败与只读目录写入后，Linux/SQLite/`last-good` 三方状态 100% 一致。
- `A02`：直接提交高风险管理变更被后端拒绝；看门狗启动失败中止应用；超时自动真实回退且可再次试生效；新入口重认证后确认成功。
- `A06`：正常重启与未确认重启均正确恢复 `last-good` 与 `OBJ-08`，人工暂停跨重启保留，非托管文件零误删。
- `A01`：从全网口未绑定洁净环境经本地可信绑定后，LAN 客户端通过 HTTPS 443 完成初始化与管理地址切换，WAN 与未选口零可达。
- `A08`：三角色正反测试全部通过（只读零秘密泄露、普通操作员越权返回 403、改密/停用立即吊销会话、离线 TOTP 验证通过）。

## 参考风险追溯补充
原40项、阶段、严重度及历史证据保留。R01～13相关映射和关闭条件见[AUD_REV_REMEDIATION_TRACKER](AUD_REV_REMEDIATION_TRACKER.md) §8。N05/V01关联R01/02/04/08，N06关联R03，N03/L01关联R06/07，N07/L02/L03/L04关联R05/09，V04关联R10，A02/A06关联R11，M01/V03关联R12，N01/N02/A05关联R13。相关非同一缺陷；不重开或关闭原问题。后续授权候选定向验收，原BASE顺序及测试范围保持。

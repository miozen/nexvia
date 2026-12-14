# Nexvia · PRE-RELEASE-REV-01 正式产品交付前独立全面审查

审查日期 2026-12-14（Asia/Shanghai）。软件基线为 `dev` 的 **`a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a`**。本轮结论为**暂缓冻结、正式 ISO 制作与双机验收**。独立基础系统已有 Debian 执行框架和一批实际业务路径，但洁净装机接入、普通 WAN 自治、配置事务回退、授权及交付链还有可通过源码确定的缺口。Omnia 的独立包、订阅转换和进程控制已有实现，已确认迁移范围仍缺模板、策略、运行配置及独立运维闭环。

|核查维度|本轮判定|
|---|---|
|91 项产品功能|**完整实现 0，部分实现 73，仅有骨架 16，尚未实现 0，预留 2**。部分意味着已有实质功能，仍有可定位的合同缺口。一项完整实现的判定不要求物理验收先通过。|
|已确认缺陷|**P0 5，P1 30，P2 5，P3 0**。按不同根因登记，同一缺陷可影响多项功能。待核实风险另列。|
|软件测试|文档、自测、Vue 类型检查及构建通过，Chromium 模拟接口操作发现页面缺口。核验官方 CI 两项成功，Go race 和四个静态程序的 CI 步骤成功。本轮未本地复跑 Go。|
|目标 Debian 产品验证|未独立运行真实 systemd/网络/离线介质链路。原报告的 PASS 仅可按脚本实际断言采信。|
|物理机和生产|89 项正式功能尚无同基线 N3710 正式实机验收与 J4125 生产验收。|

[91 项逐项矩阵](review/PRE_RELEASE_FEATURE_MATRIX.md) · [Omnia 迁移差异](review/PRE_RELEASE_OMNIA_PARITY.md) · [缺陷与待核实风险](review/PRE_RELEASE_FINDINGS.md) · [测试与证据](review/PRE_RELEASE_TEST_EVIDENCE.md)

## Git 基线与审查范围

- 云工作区初始 `/workspace/nexvia` 在本地 `work` 分支，HEAD 与 `origin/main` 均为 `1c896eb2b59af6e07ee6c1b5b9c54a6e80f275ab`，暂存和未暂存差异为空。最初提供的启动配置选择了 main。用只读 Git 网络访问核实远端，另克隆 dev 至 `/tmp/rev01`，审查全程锁定上述 SHA。审查副本 `dev...origin/dev` 计数 0/0。原 Omnia 只读检出锁定的参考版本。报告落在用户持久工作区，源码行号均对应审查 SHA。
- `a25edb0` 的第一父提交是 `58f691c4dd86775892d04819176732dd95d78c58`，第二父提交是 `0c69588d47a5e789fe8c6dd1435adec3e8f6935f`。第二父提交直接以第一父提交为 parent。合并结果与第二父提交的 tree 都为 `bb4953fafd8a06514adf1b4cac6115abbaabf04f`，没有额外合并差异。 [锁定提交](https://github.com/miozen/nexvia/commit/a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a)
- 远端未列出 `release/*` 或标签。审查副本的 `git branch -r --no-merged` 无输出，所有可见远端分支的 tip 均在该 dev 的祖先中。初始检出与审查副本均无待提交业务修改。可见范围未发现遗漏合并或未推送实现。其他电脑的未公布文件、其他 fork 或不可见引用无法从本机确认。
- GitHub Actions 两个同 SHA 的 push workflow 均 success。Go/Web 和文档 job 步骤及日志访问限制见测试附表。仓库运行状态、测试结果和产品准入分别使用各自的证据。

合并拓扑按第一父链列出，右列为功能分支父提交。

|阶段|合并提交|第一父提交|第二父提交|
|---|---|---|---|
|R1-A：真实执行基础与首次访问|3bdae7fddb322e39962b2e615d63c2dd7f0623c3|294656033f77e701b12183f2a0f5cadd9796340e|345fd2a92aedea61953b02d10bbc525594521f4f|
|R1-B：最小基础路由运行闭环|05995f10e4144e5edb5b96d75c307d54d0e10ecc|3bdae7fddb322e39962b2e615d63c2dd7f0623c3|d89962b91ed135a1c36b903d952b3dee7613b89b|
|R1-C：完整基础网络能力|1d89b311d931985213c9bd080eb99f6e9be51859|05995f10e4144e5edb5b96d75c307d54d0e10ecc|cc5a7d528dce2c1881431bc184811a1a962abdc2|
|R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环|ccfd12e944e67133d1039ae1c37ef3e86c9cd801|1d89b311d931985213c9bd080eb99f6e9be51859|b2de78b0e34dfbc08efa356e2ecce680e8a6b9ec|
|R3：监控、诊断、日志告警与系统升级/备份真实执行闭环|53a5bed7b5bc77ff3cff7487f2724999c3d59347|ccfd12e944e67133d1039ae1c37ef3e86c9cd801|48edcd1319b5be22aa8829ef04c9abdbe59f64c1|
|R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环|fc769d96c6bf26f0761b735615fc17de9a2c2abf|53a5bed7b5bc77ff3cff7487f2724999c3d59347|d6cbc7a96e8e26d8d5cc7eb0b58bf3b1e7b2acd7|
|R5：最终 DEB/ISO 交付与双机产品验收|58f691c4dd86775892d04819176732dd95d78c58|fc769d96c6bf26f0761b735615fc17de9a2c2abf|513c0172ffe9c8de76337697b9b5e7c7cb0dbdfb|
|基础路由运行期加固|a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a|58f691c4dd86775892d04819176732dd95d78c58|0c69588d47a5e789fe8c6dd1435adec3e8f6935f|

## 权威需求、冲突与追溯方法

|审查依据|采用方式|
|---|---|
|AGENTS.md、DEVELOPMENT.md|遵循只读、隔离、六段汇报、既定阶段权限及 ENG-D01。|
|PRODUCT_REQUIREMENTS.md V0.75、DECISIONS.md、FEATURE_MAP.md|沿现行 D01–D80 和后续正式决策。12 个一级菜单与 91 个功能编号保持。EXT-04、EXT-05 为预留，其他功能仍为正式范围。|
|UI_SPECIFICATION.md、ARCHITECTURE.md、TECHNICAL_SELECTION.md、IMPLEMENTATION_BLUEPRINT.md、IMPLEMENTATION_TRACEABILITY_MATRIX.md|对照页面、模型、RBAC、阶段与命令适配。以生产调用链及内核/组件观察点完成逆向核对。技术选型保留 Debian、Go、SQLite、Vue、systemd、nftables 与既定 DNS 三段架构。|
|ACCEPTANCE_CRITERIA.md、TECHNICAL_VALIDATION.md、POC_VALIDATION_MATRIX.md、POC_PLAN.md|保留 AT01–12、TV01–12 及 66 个 T 项口径。技术可行性测试可以给出对照拓扑及断言。正式产品验证必须证明它走同等可靠的正式入口。|
|IMPL_REV_AUDIT.md、CURRENT_PLAN.md、HANDOFF.md、DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md 及各阶段 Git、测试脚本、证据目录|历史审查和开发结论用作对比线索。逐项矩阵回到源码、实际执行端、已有效证据与可观察结果。|

**处理的冲突。** SYS-09 的默认 HTTPS 443 仍取产品 §65、UI §98、架构 §14 管理边界，HANDOFF 与手册所记 8443 是当前实现，未查到确认更改端口的 D 决策。OVW 按 D65/UI-D34 单首页九区域验收。原 Omnia 以 AGENTS、POC-D25 与蓝图锁定的 dev SHA 为准，旧版 Hysteria 保持排除。早期 SYS-07 仅要求可选组件不默认安装，后续冻结蓝图要求 ISO 本地仓提供独立包与核心快照，两者可以同时满足。待验证标记未改变功能范围。IMPL_REV_AUDIT §3.1 为旧的汇总状态，§3.2 有后续部分更新，CURRENT_PLAN/HANDOFF 与当前 Git 对合并状态描述滞后，按 Git 父链和逐行证据为准。16GB 手册持续保留 1024 MiB，升级 helper 的 512 MiB 不构成新的产品预算决策。

## 原实现审查缺陷复核

|阶段|已有实质进展|仍待关闭|
|---|---|---|
|R1-A：真实执行基础与首次访问|真实命令适配、独立恢复程序、持久认证、HTTPS 与包依赖声明|首启从物理口不可达，事务版本与实装顺序、看门狗及确认、角色与账号能力缺口。A01–A03、A08|
|R1-B：最小基础路由运行闭环|正式页面、接口读取、WAN/LAN 渲染、真实 nft 调用与 DNS 服务配置|默认出站、租约作用域、NAT 回流、防失联与冷启动。N01–N07、A04|
|R1-C：完整基础网络能力|双栈字段及生成规则、VLAN 子接口、路由回读和 ACL 页面|Access/Trunk、PPPoE-PD 生命周期、严格 WAN、ACL 管理边界与 DNS 故障语义。N02、N03、N05、N07、L01、V01|
|R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环|真实主机采集、对象保存、本地双栈地址库、用户及恢复页面|对象引用、本地库正式发布、快照真实状态、管理变更与主机时间。V01–V04、A06–A08|
|R3：监控、诊断、日志告警与系统升级/备份真实执行闭环|多种真实只读诊断、加密归档和受限解包|监控历史、采集质量、事件消费、更新/调度执行与跨机恢复。M01–M05|
|R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环|一级标记规则、独立包安装入口、部分 Omnia 业务执行与 Vue 页面|实际两级路由、原业务等价、故障语义、出站及组件独立生命周期。L01–L05、O01–O04|
|R5：最终 DEB/ISO 交付与双机产品验收|预选盘确认配置、默认不选 SSH 任务、本地仓索引和合成脚本|离线闭包、引导成功条件、真实首启、升级重装、预算。I01–I05|
|最新基础路由加固|空桥 freebind、专用 dnsmasq/PPP 单元、清理与开机重装路径已接入|管理、故障和恢复流程仍有错误成功或未回读状态，详下表。|

## 爱快替代、事务与救援

**A，软件替代能力 FAIL。** 基础包的依赖表不强制 Omnia、Docker、sing-box、PaoPaoDNS、Sub-Store、cloudflared 或 DDNS。基础主路径可独立调用 Linux，但在无可选组件场景仍触发首启、路由器自身出站、多 WAN 健康、DHCP/DNS、授权和回退问题。**B，进入 N3710 正式验收 FAIL。** 首装和离线介质仍有可复核的阻断项。**C，J4125 生产替换 FAIL。** 需先完成软件门槛，再为两台分别验收及验证长期容量。

### 无选装组件时的基础网络

依 PRODUCT_REQUIREMENTS §§3、9–16、27–39，UI_SPECIFICATION §§10–17、28–37、39–42，ARCHITECTURE §§11、12.7 和 D79/R04、R07、R08。结论按默认单线路、扩展拓扑、异常恢复三个场景核对。实现有可复用的 Debian 数据面，但独立替代爱快的功能尚有缺口。即使暂不启用分流或任何可选组件，N01、N02、N04、N05、N07 仍适用。

**页面与控制链。** 矩阵网络行中的“基础配置写”均指 `web/src/App.vue:100–109,153–154` 分派到 `web/src/core/BaseRoutingPanel.vue:382–407,484–506` 或 `FullBaseNetworkPanel.vue:419–445,493–512`，GET/POST `/api/v1/config/base` 以整份 BaseConfig 读写。读要求登录，写要求超管或 operator 及 CSRF，见 `cmd/nexvia-api/main.go:63–69,150,502–522`。UDS 处理见 `cmd/nexvia-ctl/main.go:123–194,629–664`，SQLite 见 `internal/store/store.go:275,340`。有候选校验、文件写入与真实命令调用，两个页面成功分支只提取 version，均未对照接口、租约或规则就宣告真实应用。矩阵简写 network.go、policy_security.go、dns.go 属 `internal/domain/`，render.go、exec.go 属 `internal/adapter/`，ctl/main.go 指 `cmd/nexvia-ctl/main.go`，脚本 1B/1C 分别指 `packaging/deb/verify_r1b_debian_e2e.sh`（最小基础路由运行闭环）与 `verify_r1c_debian_e2e.sh`（完整基础网络能力）。

**从首装到 WAN。** 初始化只创建 LAN、策略、安全与 DNS，使用用户提供的端口作为桥成员，WAN 需后续配置。接口表以实际内核名称匹配角色，读取当前 MAC 与 IP，支持有限时长闪灯，驱动不支持有反馈。缺稳定设备与逻辑 ID 映射，未区分热插拔、虚拟口归属和物理 carrier。多 LAN 桥、成员、附加地址可生成；Access 与 Trunk 在正式生成器无差异。静态路由只处理恰好命中桥名或 WAN 接口的记录，独立 VLAN 引用、下一跳可达与实际回程缺核验。NET-08 真实读取双栈规则，页面只取 IPv4 规则，采集失败可能显示空。

DHCP WAN 和静态 WAN 各有 networkd 指令，N01 所述默认表选择直接影响本机联网。PPPoE 有 peer、模板单元和 `persist/maxfail 0/holdoff 5`，默认 MTU/MRU 1492，MSS 按配置写入。新增 WAN 默认为 DHCP、MTU 1500，改拨号需手动调整。光猫字段只为底层接口加地址，未按授权 LAN、管理对象及冲突网段建立专用路径。PPP 使用替换默认路由，未见拨号事件与逐 WAN 表的统一联动。健康参数虽可保存，选路见分流专项。IPv6 的 DHCP 提示、RA、自动子网号及 EmitDNS 具备生成逻辑。历史 `poc/n3710/run_poc01_vh.py:839–890` 显式关联上游并分别观测桥与客户端地址。产品未提供等价的 PD 寿命、耗尽、失效观察与联动。networkd 自身可能处理部分前缀变化，需以真实委派和客户端通告验证。

**租约与解析。** 地址池、静态租约、默认网关/DNS Option 有实际输出，租约读自文件。停用、跨 LAN 名单和有效租约识别见 N04。解析链为 dnsmasq 53 → dnsdist 127.0.0.1:5354 → Unbound 127.0.0.1:5335。前端有独立编辑入口，生成器包含本地记录、私域、重绑定保护、DoT 与可选 DNSSEC，无默认强制劫持。历史 `poc/n3710/run_poc03_vh.py:884–917,938–945,1148–1150` 显式提供证书和有序双后端，产品未复用对应信任配置与主备模型。目录前缀校验仅是输入约束。首启设定的 Unbound 工作目录 `/etc/unbound/nexvia` 与 DEB 显式创建的 `/etc/unbound/unbound.conf.d` 不同（`packaging/deb/build_debs.sh:44,211`），需核验完整默认配置、目录、信任锚权限、AppArmor、系统解析器接入及断网本地解析。此处不推断实际启动必定失败或已发生泄漏。

**防火墙与地址转换。** `internal/adapter/exec.go:113–119,259–268,372–378` 有专表 nft 批次和检查，内核加载失败进入快照恢复逻辑。基础规则含 WAN 默认拒绝、部分必要 ICMPv6、连接状态、桥间隔离和 IPv4 源转换，未生成 NAT66。管理范围、有序 ACL、关联映射、旧连接限制及回流见 N05–N06。ARP/NDP 静态绑定与双栈读取有实现，缺冲突事件及 IPv4 源绑定控制。连接上限片段限 IPv4，异常事件到限时 ACL 处置尚缺。仅设置 bridge netfilter 参数不足以证明 Docker 加载前后结果一致，仍需对照安装、重启、移除、规则重载后的实际流量。

**证据边界。** IMPL_REV_AUDIT:122–129,144–156 的“部分实现”可保留，但 NET-06 端口模式、SEC-02 协议与条件校验、DNS-03 严格上游等细项不能按原描述判定关闭。1B 脚本 13–16、69–89 和 1C 脚本 13–16、75–90 手动起进程、访问回环，校验了部分文件、nft 内核表片段和接口返回。未建立 WAN 接入端与 LAN 客户端验证路由、租约、DNS、回流及授权变化。AT01–03、AT07、AT09、AT10 的业务证据仍需独立归档。

### 运行稳定性、事务及最后可用配置

正常路径由 Vue 构造整份 BaseConfig，API 通过会话、CSRF 与角色检查，经 UDS peer 凭证及动作白名单进入 ctl，再校验候选、写文件并调用 nft、sysctl、networkctl、systemctl、pppd。Web 进程不在转发路径，已安装的内核规则和独立网络进程原则上能继续运行。ctl 崩溃重启会重装恢复点并重新操作服务，实际连续性和可能抖动需故障注入量测。API 单元依赖 ctl，需验证 ctl 停机和复起后的管理服务恢复。真实运行状态有单独查询接口，提交、确认和部分恢复路径未以实际状态收敛作为成功条件（A02、A03、A06）。

文件快照、nft 原子批次、SQLite WAL、版本和 last-good SHA 均已有。跨资源版本校验发生在 Linux 变更之后，快照恢复闭包无法验证已重载的所有服务和路由。UDS 的 deadline 约束连接 I/O，处理函数仍拿服务级 context，部分外部调用无确定的每操作限时。Linux 状态、配置和版本三者可发生漂移。独立救援程序的正常回退可重新调用 Linux 适配器，运行不要求 SQLite、Web、可选服务或外网。该路径仍依赖可信 last-good 和底层服务，断点及应急模式并未和 ctl 共享状态机。

PPPoE 服务存在重拨意图，DHCP 续租、普通断线恢复与 IPv6 地址更新主要委托原生服务，缺每族拨号、租约、前缀和健康状态联动。光猫晚起、服务人为停用、正常和异常重启、磁盘写满均需实际观察。预期的安全结果为基础数据面持续运行，无法确认的应用保持旧有效状态，异常反馈可见。当前无足够证据确认长稳资源、内存压力、断电和 WAN 连续性，故不计实机 PASS。

### 七项最新加固复核

|加固|正式源码链与独立结论|现有断言|
|---|---|---|
|1. 10.10.10.1:8443、IP_FREEBIND|DEB 默认与预置空桥 → API main.go:877–910 setsockopt/ServeTLS。socket 成功可能仅代表 freebind。Apply 写新 EnvironmentFile，进程不随之改监听，证书文件存在时沿用旧证书（auth/tls.go:21–25）。输入授权只覆盖部分入口，默认端口与 443 有冲突。A01、N05|新增 hardening_test 验证文件文本。R5 查默认行后访问回环 8443。没有绑定目标网口后从外部访问、证书信任或 WAN 拒绝断言。|
|2. nexvia-dnsmasq.service|build_debs.sh:95–109 → Apply:391–399 → systemctl reload-or-restart。dnsmasq-base 配有实际运行单元。ExecReload HUP 与主配置更新不匹配，回读探测旧名。已安装原生 dnsmasq 的竞争须核。A04|R5 查单元文件。R1-B 查池文本和数组，无真实租约或应用前后对照。|
|3. nexvia-pppoe@.service|RenderPPPoE → peer 文件、0600 chap-secrets → Apply enable/disable → pppd 实例、persist 及重启。实例删除改名和改凭据不能闭环，链路、路由与 PD 未等候核实。A05、N03|渲染单测和 R1-B 检查 peer 字串，R5 查模板文件。无真实握手、密码变更及重拨断言。|
|4. 过期 networkd 配置清理|Apply:228–244、294–354 列目录、拍快照后删除并 reload。命名匹配宽于已知文件集合，读取/删除错误处理不足。清理后的内核接口需验证。A03、A06|TestSystemApplierPrunesStaleNetworkdAndSyncsMgmtIP 在临时目录运行，断言已命名旧文件移除和一个非匹配文件保留，未开启 live。|
|5. 正常重启 last-good 与 OBJ-08|postinst 注入 nft include，ctl startup:74–95 尝试重应配并重装库，真实执行分支已接入。启动对 DB、未确认标记及 manual flag 处理不一致，库返回值未核。异常开机回退与各族策略消费需联验。A06、V02、L02|TestTrialCoordinatorAuthAndBootReconcile 比对 marker 和文件恢复。R5 仅核 nft include，未重启。|
|6. hostnamectl、timedatectl、chrony|配置页 → BaseConfig.System → Apply:203–214、391–429 → chrony 文件及真实系统命令。忽略主机名、时区失败，缺活动同步源、删除旧配置和回读。A07|R2 只查 version/chrony 文件，未验证时间源和正常重启。|
|7. 服务停止或异常后的自动恢复|build_debs.sh:95–191 的 Restart 策略和 Apply 的 reload-or-restart。异常退出、本地停用和应急各有不同语义，配置应用对人工停用无保护，仍缺故障预算、告警与回读。A04、A06|没有杀进程、显式 stop、持续失败、停止标志持久化和恢复流量的脚本断言。|

七项加固保留了独立进程与基础包可选依赖边界。实际交叉影响集中于恢复后旧服务状态、地址库、管理监听和流量交付，不以相同 Git 树的 Go 测试成功判断未发生回归。

## 分流与扩展专项

依据需求 §20–24、26、35、48–52、59–60，UI §22–27、38、53–57、92–93，架构 §11.3、12、14，技术选型 §8–9 与实施蓝图第 68–74 行。D56 取代 D55 的全节点失效直连条款，D79/D80 保留严格 WAN、显式代理及逐族故障边界。D60 允许按上游选择部署方式，未要求双实现。cloudflared 本地模式与 DDNS 跟随主线路仍属候选。下文行号以该次审查 SHA 为准。

### 正向配置与反向数据路径

1. `web/src/App.vue:105–118,154–158` 连接三个面板。`FullBaseNetworkPanel.vue:493`、`PolicyControlPanel.vue:179`（均在 `web/src/core/`）经 `cmd/nexvia-api/main.go:502–521,573–602` 写入基础配置，限超管与操作员并要求 CSRF。`cmd/nexvia-ctl/main.go:629–665` 验证、存候选、调用 Apply、写 SQLite 和 last-good。两面板直接提交，成功文案没有依据 `apply_report` 核实具体流向。策略诊断同角色，组件列表允许登录用户，组件配置和装卸仅超管（API 第 77、98–101 行）。
2. 从实际路由反查，`internal/adapter/render.go:99–144,155–203,252` 分别下发 LAN 入接口策略、DHCPv4/静态表、pppd 默认路由选项。`internal/adapter/exec.go:380–389,538–562` 具备条件式 networkctl reload 和读取路由表能力，读取失败返回空数组。入口探测、转发出口选择、PPP 及 RA 动态路由未形成逐族统一仲裁。静态表回落仅在查表无路由等条件下才有意义，上游黑洞且路由仍存在时缺主动判定。规则只有 CIDR 被渲染，源/目的组仅存模型，未落实每条独立备用、域名/时间/端口、合法 IPv6 源前缀及人工停用保护。L01 在**完全无 Omnia、Docker 和其他组件**时也成立。
3. 从包处理反查，`internal/adapter/render.go:394–443` 先排除 0x40 关联标记、部分组播、本地与私有网段、dom_direct_v4，再判自定义 CIDR 及国内集合。未按真实 LAN、光猫显式路径及 px_out 身份建立完整保护。第 673–688 行只为 DNS 策略或静态域名列表生成 IPv4 直连 nftset，对应集合固定 300 秒，缺可信域名与设备关联、AAAA、共享 IP 歧义及按用户顺序送 TUN。CIDR 同时有源目时渲染 AND，空条件不生成，推演只看目的。R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环，新增了真实表单与标记代码，但其诊断和内核依据不同。
4. OBJ-08 具备手工输入、基础 CIDR 解析、规范化、摘要、三版目录与回退（`internal/iplist/iplist.go:95–228`）。周更标志、来源与出站字段未构成真实下载。文件与内核即使分别加载成功，分类仍会读到另一张表的集合（L02）。开机 `cmd/nexvia-ctl/main.go:76–94` 对正常启动的 last-good 和活动库分两次处理，不检查后者返回的布尔值，试用恢复分支也未显式执行该步。
5. 接入判定需同时满足有效库、授权、可交付性和实际外层路径。`internal/omnia/daemon.go:91–139` 将交接请求的启用值写入就绪标志，控制面只在推演时询问。即使有 `internal/contract/contract.go:182` 的故障函数，查询结果仍未驱动运行期重算。内层送 TUN、二级直连/代理、实际 WAN 三个结果均需独立证据。Omnia 的 `internal/omnia/supervisor.go:270–288` 对特定远程 HTTP 请求提供显式代理和缺少代理端点时报错，不能覆盖 L04 中系统和组件双出站。

### 组件操作与状态核验

在正式代码中，`internal/components/exec.go:60–80,217–283` 将所有组件配置读入、合并后原子替换单一 JSON，再写对应文件。读异常被解释为空，读改写序列没有版本比较或共同锁，第二次写失败时未撤销第一次写。状态查询失败时 `cmd/nexvia-api/main.go:662–674` 可返回初始目录和 HTTP 200，概览第 446–478 行直接取内存目录。安装接口实际尝试本地 dpkg，有失败分支，缓存清理结果没有复验。API 和 UDS 约 15 秒期限短于安装/卸载命令 60/30 秒，超时后的最终状态和重试需验证。OpenAPI 仅列配置/装卸 POST 和 Omnia 状态，缺页面依靠的 GET /api/v1/components（`api/openapi.yaml:287–316`）。

| 对象 | 已接入及缺口 | 后续在隔离环境须取得的证据 |
|---|---|---|
| Docker/Compose | 固定 docker.io、docker.service 探测。数据根目录只存 JSON，缺 Compose 项目、镜像、网络、卷、发布端口、磁盘清单和依赖保护。基础与组件两处写 bridge-nf 相关值（adapter/exec.go:98、components/exec.go:262） | 受管与只读非托管区分，宿主与容器互通，启动和重建前后转发、WAN 隔离、ACL、Hairpin、共享卷保持，镜像拉取身份独立 |
| PaoPaoDNS | 目录回环端点为预设，未部署摘要固定镜像、端口映射、持久卷或官方参数，不可从保存结果判断可解析 | 授权端点 TCP/UDP、A/AAAA、解析健康、引用及授权备用，更新数据与镜像分离，恢复原配置 |
| Sub-Store | 仅保存监听和路径，缺原生 UI、运行载体、受控授权输出及可恢复数据适配 | 原生管理与订阅输出分权、Omnia 引用、更新代理与运行直连同时成立、故障保旧 |
| cloudflared | 仅名称和令牌，缺协议选择、实际服务参数和隧道状态。提示留空保留，但 Configure 只跳过掩码，显式空串会覆盖配置 | 替换与保留一致，Omnia 持续运行时升级，QUIC/HTTP2 独立重连。分开验隧道在线和对授权本地 Sub-Store 源站的访问 |
| DDNS | `ComponentsExtPanel.vue:129–134` 手填检测地址，IsCGNAT 仅作网段判断，缺原生界面、指定线路检测和发布协同 | 固定 WAN、IPv6 PD 更换、提供商请求与真实地址检测分离、失败保留旧记录 |

上述各项均须分别核验自启、人工停止、备份恢复、升级失败与卸载后的独占资源释放。蓝图第 22 行将 chrony 列在“均默认未安装”的扩展中，与基础时间服务实现和加固记录不一致。按本轮明确的无可选业务组件口径把 chrony 计入基础依赖，不以该行扩张可选组件范围。

### 证据边界与待核实风险

- `packaging/deb/verify_r1c_debian_e2e.sh:77–89` 检查文件和非空路由结果，未断言严格流量的真实出口。`packaging/deb/verify_r4_debian_e2e.sh:37–80,109–116` 丢弃导入响应，检查集合名称、标记文本、推演 JSON、sysctl 文件和手填 CGNAT。脚本手工启动、终止 Omnia 并清 socket，卸载后核对 ctl 连通。上述断言无法排除 L01–L05，历史 G2：分流及隔离、G3：DNS 及组件独立的原型结果也无法替代该 SHA 数据面证据。
- **ACCEPTANCE-PENDING**　未测真实 WAN 故障切换时延、Docker 与 nftables 共存、端点实际暴露范围、组件升级断电、中途超时后的并发重试、长时间 DNS 与 TUN 联合故障和 cloudflared 重连。实际环路、记录误发布或非授权端口可达均未被认定为已发生。修复后依架构 AV03-01～11 及验收 AT03～09、AT11～12 验证。

## 运维、诊断及恢复的双向核对

复核 **R3：监控、诊断、日志告警与系统升级/备份真实执行闭环**（实现 48edcd1，合入 53a5bed，结论取本轮锁定 SHA）。依据需求 §40、53～55、61～62、64、66，UI §43、58～83、94～95、97、99，架构 §14.9、15.4～7，选型 §11.4～6。D63/64 已确认刷新和保留方向，256 MB 是总预算候选。D75 明确系统备份包含平台元数据，组件保持独立并支持按需协调。D77 已要求公共调度。原审查 `IMPL_REV_AUDIT.md:117–121,157,173–187,192–197` 逐项写“部分实现”，第 212 行阶段“已完成”不足以关闭 M01～M05。

**从页面到执行。** `web/src/App.vue:81–99,156` 分发 25 个入口，`web/src/core/api.ts:13–31` 写请求附 CSRF，非成功 HTTP 码抛错。`cmd/nexvia-api/main.go:59,76–97,789–798` 负责会话和角色。子网计算在 API 内完成，其他主要动作经 UDS 到 ctl。列表、通道保存或计划保存的若干调用只有 finally 清除加载标志，读取失败可能留下旧数据。OpenAPI 第 180～285 行主要声明路径和成功描述，未完整覆盖确认告警、保存通知和子网查询，未约束运行时错误与请求字段。

**从执行反查。** 真正读取了接口和系统资源、连接跟踪、journal 及审计。有工具时可执行 Ping、追踪、抓包，Go 解析器执行查询。默认解析 localhost 可以直接命中本机映射。RunDNSLookup 在 `internal/ops/exec.go:122–149` 处理 A/AAAA/CNAME/TXT，未实现原审查第 175 行所称 MX，非超时错误汇总为一类，缺少 UI §43 要求的否定响应与拒绝分辨。DIA-09 的快照按字符串排序（`internal/iplist/iplist.go:123–125`），如 10.0.0.0/16 与 10.0.0.0/24 同时存在，查询 10.0.0.1 在较宽前缀就停止。PCAP 应单独授权保护，按 UI §62 对原始文件说明敏感性，不承诺完整脱敏。

**证据边界。** `packaging/deb/verify_r3_debian_e2e.sh:7–23` 联网安装并手工启动进程，使用 apply-system，清理仅尝试终止进程，须隔离。第 31～50 行缺少 trace 和吞吐测试，连接只查 entries 键，抓包仅查 output 键，即使 ok 为 false 也可过，体检只计数量。第 52～74 行核对日志预算常量、审计非空、通知开关、升级状态、备份创建和校验、计划数组长度。保留真实加密往返价值，未验证恢复或执行计划。`internal/ops/ops_test.go:8` TestOpsCountersSubnetBudgetAlertsAndCatchup 直接测辅助算法，`internal/ops/exec_test.go:11` TestR3DiagnosticsLookupHealthCheckAndOpsStore 手填告警。`internal/upgrade/upgrade_test.go:12` TestUpgradeArtifactGuardsZeroDropUIAndRollback 通过临时软链与注入回调核对结果。`internal/backup/backup_test.go:31` TestAgeEncryptionMaliciousTarDefenseNICRebindAndRetention 验证错口令、篡改、归档类型、网卡映射算法及份数。上述均按断言能力定界。

**待核实，不计缺陷。** `packaging/deb/build_debs.sh:127–130` 确实写入 SystemMaxUse=256M。仍须测重启后的 journald 持久/易失存储、SQLite/WAL、组件日志和备份并发峰值。7 份轮换和 64 MiB 解包限制不能直接相乘作为磁盘保证，需计临时文件及恢复点。另测真实传感器、连接表大负载、诊断并发与回收、时钟回拨、断网等待及跨机恢复。依据 `POC_VALIDATION_MATRIX.md:125–134`，优先在隔离 Debian 复跑 T05-05～07/09～11/13～14 的产品场景，硬件差异、真实通知和生产长稳分别留给后续授权窗口。

## DEB、离线 ISO 与双机验收

**R5：最终 DEB/ISO 交付与双机产品验收** 的交付准备尚未达到正式制盘门槛。依据 D73、D76、POC-D05、POC-D25、产品需求 §63、架构 §15.2、UI §96 和蓝图 §4.2–4.3，基础联网须离线可用。原需求 §63 允许不预装组件，后续 POC-D25 进一步要求随仓提供独立 Omnia 包与 sing-box 离线快照。首版可无有效国内库，联网不能依赖该库。以下为 `a25edb0` 源码复核，运行结果以测试附表为准。

### 从构建到独立启动

|核查对象|可追溯事实与边界|
|---|---|
|包布局与依赖|以下 DEB 行号均指 `packaging/deb/build_debs.sh`。11–56 默认编译四个 CGO 关闭的 linux/amd64 程序，可传预编译目录，另要求事先存在 web/dist。232–246 基础包声明 nftables、dnsmasq-base、unbound、dnsdist、ppp、chrony、iproute2、iputils-ping、conntrack、ethtool、tcpdump、adduser。未强制 Docker 或 Omnia。248–287 单独发 Omnia 守护程序、单元及数据目录，仅声明 iproute2，依赖已有基座的 nexvia 组。可信根、系统服务和诊断工具需结合实际介质盘点，详见 I01。|
|systemd 与权限|95–191、200–228 创建组和用户并限制目录。救援 oneshot 在 local-fs 后、控制面前。控制面以 root、nexvia 组启动，API Requires/After 控制面，以 nexvia 用户、空能力集、只写专有状态目录运行。networkd 排序未验证地址就绪。postinst 在运行中 systemd 上执行启用与重启，安装器 late_command 只显式启用救援、控制面、API，须核对目标系统的 networkd、DHCP、DNS、NTP、nftables 启用状态。升级与重装见 I04。|
|安装体验与首启|核查 `packaging/iso/preseed-nexvia.cfg:11–41`，未指定系统盘，三个写盘确认设 false，标准任务未选 SSH。与旧审查 §2.6 记录相比，这两项文本问题已有修订。未验证单盘、双盘、取消后无写入、缺驱动、兼容性提示及安装失败日志。netcfg 自动选安装接口不能充当已授权的产品网口映射。DEB 69–93 的预置桥未绑定物理成员，向导只能在已经连通后写入 Members。未绑定口列表计算见 `internal/initwizard/wizard.go:88–105`，还须实测未知口无 DHCP、转发或管理。|
|本地仓与 ISO|手册 12–28 允许 netinst 或 DVD，既未预检包含的包和固件，也缺少洁净目录、前端构建与工具版本前提。preseed 15/30 禁用镜像并要求 pkgsel 装依赖，36–41 才复制本地仓。制盘脚本 `packaging/iso/build_iso_recipe.sh:13–28,35–70` 对若干禁项显式退出，验证 DEB 清单后按可提取的路径追加引导菜单，xorriso replay 后写 ISO 摘要。缺模板时路径可被跳过，缺选盘行为实测与成品回读。详见 I01、I02。|
|可选组件、升级和卸载|DEB 257–287 定义 Omnia 服务和安装目标。构建未添加其启停维护脚本，`internal/components/exec.go:287–336` 通过 dpkg 安装或移除。卸载前停服、清理、重装继承、独立升级回退及数据取舍需另验。`packaging/deb/verify_r4_debian_e2e.sh:75–87,109–116` 在测试里手工起停进程和删 socket，且断言核心缺失。最后检查 ctl 连接，未测客户端转发。|
|版本及可再现性|DEB 默认 0.13.0-r5、0.5.0-r5。二进制各自报告 API 0.9.0-r4、ctl 0.7.0-r4、rescue 0.5.0-r1a、Omnia 0.3.0-om3，见对应 main.go:38、39、26 和 `internal/omnia/store.go:21`。未见生成代码 SHA、包与二进制版本对应表的步骤，未固定构建时间戳及已有预制输入来源。HANDOFF 的历史哈希需结合原构建环境与原制品核验。|
|许可及离线分发|蓝图 17–25 列出独立核心 GPL-3.0-or-later 和组件许可线索，web/package-lock.json 有依赖许可字段。打包路径未生成随制品核对的第三方许可、归属及对应源码清单。需按实际嵌入的 Go/Vue 依赖、Debian 包与固件、核心、IP 库和镜像范围核对上游许可、版本、源码提供条件及再分发权。现有材料不足以判断对外分发合规，也无据认定发生违规分发。|

### R5 离线交付测试究竟验证了什么

逐行检查 `packaging/iso/verify_r5_offline_delivery_e2e.sh`。历史标记 `R5_CLEAN_DEBIAN13_OFFLINE_DELIVERY_E2E: PASS` 只反映脚本末行可达。本轮未在宿主执行该脚本，脚本会安装系统包、写入系统目录并启用真实网络应用。

|行|如成功走完可支持的事实|无法支持的结论|
|---|---|---|
|3–13|启用严格选项，检查三个正向字串|未检查操作系统版本、镜像 ID、洁净度或网络隔离。两项反向检查有 I03 所述问题。|
|15–19|对列入 SHA256SUMS 的文件做摘要核对，检查索引和清单存在|签名链、清单语义、文件全集和依赖闭包。`internal/packaging/manifest_test.go:8–64` 用手造样本，未将 Validate 接到构建。|
|21–32|由现有 APT 源 update/install，再拷贝仓库。确实执行基础包 dpkg -i，包含维护脚本|脚本未限制为离线源，未走 d-i、未证明依赖来自介质。32 行无法严格排除已有 Omnia，也未逐个核验其余可选组件。|
|33–37|两个单元文件、桥 netdev、默认监听字符串和 nft include 存在|真实服务状态、重拨、桥接、HTTPS LAN 可达、WAN 拒绝和防火墙重启恢复。|
|39–42|若干路径的 du 合计小于 512 MiB|实际剩余空间及升级峰值，见下节。|
|44–57|手动启动带 -apply-system 的 ctl 和 su 降权 API，回环 HTTPS 请求初始化。`cmd/nexvia-api/main.go:284–316` 走 UDS 提交并建管理员，`cmd/nexvia-ctl/main.go:635–663` 走实际 Apply 分支。|跳过 systemd 单元启动和证书信任校验。预填 eth0，未从 LAN 获取地址。无 systemd 时部分动作可跳过，见 `internal/adapter/exec.go:380–432`。没有客户端、DNS 或转发回读，没有重启。|
|59–64|沿用登录态和 CSRF，调用本地 Omnia 安装，核验 JSON 与 dpkg 最终已装状态。普通命令或管道失败可阻断末行。|没有读回缓存目录、启动核心或验证代理。七项加固中，管理地址、两个单元及 nft 含文件有静态线索，未断言 networkd 旧配置清理、last-good 与地址库重装、时间主机名实际变化或服务故障自愈。七项均无完整运行期证据。|

### 存储核算与双机执行条件

历史报告的 **57 MiB** 来自脚本 40 行按 MiB 分项取整求和，包含 `/usr/local/sbin/nexvia-*`、`/usr/share/nexvia`、`/opt/nexvia-repo`、`/var/lib/nexvia` 及 `/var/lib/nexvia-api`。此时 pool 已另拷贝到 /var 下，计入第二份。计量发生在脚本请求安装 Omnia 和首次初始化之前，未覆盖运行后数据库增长与日志负载。

|类别|当前证据与应取数据|
|---|---|
|自有包与展开文件|HANDOFF 报告两份压缩 DEB 约 9.2M、3.8M。压缩体积、展开后的程序及静态文件分别计量。|
|Debian 与新增依赖|缺基础系统、固件、双内核、包数据库和新增依赖实测。记录纯净装机、依赖安装和产品安装三个节点的文件系统已用及可用量差。|
|离线仓与 ISO|未给出完整含依赖和核心的仓库字节数。分别量最终介质和目标机上各份留存。安装介质在外部时不计入根分区。|
|实际运行与峰值|应采集 / 和 /var 的挂载关系、可用块和 inode。计入 journal 目标 256 MiB、其他日志、SQLite/WAL、30 天监控、三份地址库、七份基础备份、独立组件备份、升级下载和解包、旧版程序与匹配数据、失败恢复暂存。可选核心、Docker 新旧镜像层与卷按实际组合另计。|

按标称 16,000,000,000 字节算上限约 15,259 MiB。扣手册 1,024 MiB 余量及 256 MiB journal 目标后，约 13,979 MiB 供其余**全部**项目，尚须扣分区、文件系统开销和保留空间。每个文件系统应满足「安装后可用量 − 日常留存增量 − 同时发生的更新与恢复峰值 ≥ 该卷保留量」，同盘合并去重。未取得这些数据，无法判定长期有余量，也无证据认定物理容量必然不够。

`internal/packaging/manifest.go:15–16,102–104` 按 16 GiB 常量描述设备，实际只比较 DEB 合计与 2 GiB。`docs/DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md:46` 要求持续留 1024 MiB，但 `internal/upgrade/upgrade.go:18,46–61` 用两倍制品大小加 512 MiB，ValidateArtifact 只见单测调用。组件见 I05。手册 36–47 对隔离、同一 SHA 和先后顺序有约束，A–D 的 AT 分组不能代替逐场景执行，例如 AT06 要测试 TUN 与节点故障，AT11 要异机恢复，AT12 要长稳压力。需补齐 AT01–12、TV01–12 与 89 项的交叉索引，保留失败停止条件、恢复路线、网络拓扑、设备/盘身份、原始输出、签字和制品摘要。授权后先在隔离 N3710（64GB、Realtek）验证，J4125（16GB、i226）须独立复测容量、迁移、驱动、真实接入与断电恢复。

## Web UI、OpenAPI 与真实操作

导航编号与 91 项矩阵一致，SYS-07 初始化后分发缺失。组件内切页在不同生命周期触发读取，基础设置会从硬件页切入空白。部分成功提示只依赖版本或 HTTP 2xx，现有风险操作缺少一致的重认证和影响确认。查阅发行 SPA 的打包、认证请求、初启、主要面板分派、CRUD、存取端点和错误反馈，具体项目见逐项矩阵。Chromium 验证初启表单阻止、正式菜单分派、管理地址试生效请求、页面刷新和窄屏字段。接口使用本地模拟，真实 Linux 改动与角色权限未通过浏览器验证。

静态核对 69 条规范化 Go 路径及 OpenAPI 中 64 条路径、72 个方法。OpenAPI 遗漏 GET /components、GET /ops/diagnostics/subnet、POST /logs/alerts/ack、POST /logs/notify、POST /omnia/notify/test，另漏 POST /omnia/diagnostics，均相对 /api/v1。请求/响应 schema 与用户名路径参数不完整。GUI 首次初始化、项目级路由、后退及新会话恢复均需现有契约补齐。浏览器桌面构建离线资源有效，390 px 下 CIDR 控件无法常规操作。V04、V05、A02。

## 安全性与长期维护

- Web 非特权单元通过空 Capability 集、NoNewPrivileges 和专用状态目录缩小权限。ctl 仍是 root 单元，依赖 UDS 凭证检查、受管目录及动作白名单。所有动作仍须按最终用户和资源范围重新判定。只读配置的敏感字段、普通操作员完整配置写和首次可信初始化待闭合。默认 ISO tasksel 未选 SSH，授权维护、公钥和撤销、实际 WAN 保护需按 SYS-09 验收。见 A01/A02/A08、N05、V01。
- Argon2id、随机会话、CSRF 及默认 Cookie 标志已进入 API。认证撤销、空闲时限、TOTP、证书切换及严格运维恢复仍是交付缺口。审计日志部分持久化；格式脱敏函数不能代替所有读模型的字段投影。无真实凭据探测或攻防复现。
- 固定二进制加参数数组、基本名称/目标校验和受管路径是当前命令适配策略。仍应统一超时、输出长度和可取消操作，并核对每个已有允许动作的输入契约。已有备份归档校验类型、条目数、路径与展开尺寸，并用 age 加密。恶意归档的全面行为和任意现场暂存目录的安全性仍须隔离验证。远程订阅路径有 HTTP(S) 及超时限制，目标授权、重定向、解析路径与超限拒绝没有足够安全验收证据，见 Omnia 附表与待核实风险。
- SQLite 基本事务、单写者、WAL 和部分原子替换可复用。守护进程使用服务级请求 context、无统一有限任务队列，多处采集将异常降级为空值，脱离的看门狗进程未显示等待和回收。以高并发、长命令、本地压力、子进程及文件描述符计数验证长稳。现阶段不能断言已发生泄漏。
- 四进程、领域模型、CommandRunner 和 Omnia 独立数据边界适合继续维护。当前重复的状态来源和业务适配散落于 handler、渲染、包脚本及单元。控制面主函数聚合了多数具体业务，契约与应用层行为漂移。优先在现有架构收敛状态来源、执行责任、版本/失败处理与可验证契约。Debian 原生组件升级兼容、各包许可证和来源、供应链闭包及长期存储仍需制品证据。开发依赖 npm audit 有公告，Go 和系统依赖 CVE 核查未完成。

## 最终准入结论

|问题|结论|依据与关闭条件|
|---|---|---|
|A. 当前 dev 是否存在必须修复的软件实现缺陷|**FAIL（存在）**|首启管理、试生效保护、路由器本机默认路径、ACL 区域与空引用语义为 P0。按严重度及阶段属性逐项关闭。|
|B. 是否允许冻结正式产品实机验收的软件基线|**FAIL**|当前 SHA 可用于追溯审查。正式验收软件还需关闭 FREEZE-BLOCKER，并完成同基线的 Go、Vue、契约及目标 Debian 的独立回归。|
|C. 是否允许制作 N3710 正式验收离线 ISO|**FAIL**|I01–I03、A01 阻断。完成可信依赖闭包、介质引导与安全选盘、安装失败阻断、断网虚拟机从引导到 LAN 初始化后，才具备正式制作条件。|
|D. 是否具备进入 N3710 正式产品实机验收条件|**FAIL**|B、C 门槛未达，现有文档没有可直接签字的同源制品。|
|E. 是否具备 J4125 生产切换条件|**FAIL**|N3710 未通过，长期容量、异机恢复、真实线路与生产回切均无同制品证据。|
|F. 不安装任何可选组件，爱快既定能力是否完整|**FAIL**|基础包独立性有实施证据。N01/N02/N04/N05/N07、L01、A01/A02/A04/A06 适用于零组件配置，需验证 LAN/DHCP/DNS/双栈/ACL 和失败恢复。|
|G. Omnia 是否完整保留确认的迁移范围|**FAIL**|原默认模板、策略生效、核心交付、订阅叠加、DNS、通知、调度及恢复还未闭环，见 O01–O04 与迁移矩阵。|
|H. J4125 16GB 是否具备合理长期预算|**FAIL（预算证据与门禁）**|57 MiB 只对应测试路径子集。补齐有效容量、各挂载、安装基线、常态和峰值实测及应用门禁后重判，实际机器是否能容纳仍未知。|
|I. 当前代码与交付体系是否适合长期维护|**CONDITIONAL PASS**|技术选型和进程边界可保留，现行交付维护仍需事务与状态收敛、兼容升级回退、完整制品链和负向回归。该条件判断不改变 B–H 的阶段结果。|

## 最小必要修复与剩余正式验收

1. **先修零组件的可恢复路径。** 首启通过本地控制台安全绑口，443 与证书联动。先守住管理门禁和回退，再补齐纯净 IPv4、双栈、VLAN、DNS、NAT、ACL 和人工停用。修复验收使用同版本系统路径、独立客户端、真实接口及包级否定断言。A01–A08、N01–N07、L01、V01。
2. **完成原有功能范围的执行连接。** 已有组件和配置接口保留，补执行所有者与实际回读。用锁定原模板及真实核心验证 Omnia 行为。合并修复地址库的发布与消费、两级接入、双出站、对象引用、真实监控、调度、备份恢复、升级和 UI/API 契约。避免以默认值或仅状态回显替代业务。L02–L05、O01–O04、V02–V05、M01–M05。
3. **在同一个新 SHA 上重验证交付。** 核依赖锁、签名、证书、来源及许可证。断网虚拟机分别执行 UEFI 与 Legacy 引导、混合磁盘选盘、DEB 实装与失败报告、重启、LAN 管理、双栈流量和可选组件独立安装。验证磁盘使用与恢复空间门禁。I01–I05。
4. **待通过软件及制品门槛后，由用户单独授权物理阶段。** N3710 上按同一套 ISO/DEB SHA 完成 AT01～12、TV01～12 和 89 项正式功能。J4125 需在 N3710 通过后独立执行容量、异机恢复、运营商 PPPoE/PD、原业务回切和稳定性验证。以下为剩余场景索引。

|优先验收场景|剩余正式证据|
|---|---|
|AT01～03 / TV01～02|隔离 N3710 无组件、无外网安装、首启、延迟 WAN、DHCP/静态/PPPoE、物理口识别、VLAN、网桥、光猫、PD/RA、按族健康、严格 WAN、掉线与恢复。|
|AT04～07 / TV03～06、TV12|国产双栈库来源与坏包、回退、共享 IP 与 DNS、DNSSEC/DoT/时钟、PaoPaoDNS 故障、Omnia 双级数据面、节点和接入故障区分。|
|AT08～09 / TV07～08、TV12|组件生命周期、运行与更新不同出站、无静默降级、防火墙 WAN 管理控制、旧连接语义、跨 LAN、回流和账户权限。|
|AT10 / TV09|Web/ctl 异常退出、事务并发与重试、120 秒未确认、新入口验证、正常/异常重启、磁盘写失败、可信离线救援。|
|AT11～12 / TV10～11|离线隔离安装、信任链、监控与资源压力、升级/回退、真实跨机恢复、长稳、16GB 容量峰值、生产窗口回切。|

本地报告仅含本轮新增 Markdown。原工作区仍为 `work` 指向 `main` 的导入提交，审查副本为 dev 锁定 SHA。报告未提交、未推送，**跨电脑接力未就绪**。实机操作和正式制盘待独立授权。

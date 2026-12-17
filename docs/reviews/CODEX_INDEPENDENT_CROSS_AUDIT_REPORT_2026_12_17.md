# NexVia 独立全系统交叉审查报告

审查资料基准为 2026-12-17。源码锁定在 **`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`**。

**源码与跨模块集成裁决为 FAIL，可进入独立审查整改阶段。** 确认的软件阻断包括应用安装信任结果跨越后端边界、网络试生效与持久状态不能形成单一事务，以及 NexProxy 生成、激活、启停和回退之间缺少统一配置。核心系统升级已进入代码基线，正式入口的应用健康、空间和恢复门禁仍需补齐。正式新版 ISO、物理机验收准入及发布均为 FAIL。

## 1. 基线、环境与权威依据

|项目|核实结果|
|---|---|
|原开发工作区|/workspace/nexvia，origin 为 https://github.com/miozen/nexvia.git。本地 work 在 1c896eb2b59af6e07ee6c1b5b9c54a6e80f275ab，起始状态干净。|
|审查副本与远端|只读查询 origin 后独立克隆至 /tmp/nexvia-cross-7ca。HEAD、远端实际 refs/heads/dev 与本地 origin/dev 均为锁定 SHA，审查前干净。|
|提交身份|作者和提交时间均为 2026-12-17 11:29:22（UTC+8），父提交 57c1237091a11d97438e5ce7c22080835a09cc71。本提交仅更新 CURRENT_PLAN、HANDOFF 与资料包。实际代码取本提交树。|
|原 Omnia|只读复核远端 dev 和浅克隆，均为 78ad0860bf6959a59dc4211dd4a5f732a0156388。按原 Profile、生成器、DNS、订阅、面板、调度作对照。|
|审查运行环境|Cloud Debian 13.7 amd64，PID 1 为 tail。定向 Go 在 Debian 13.8 amd64 的 rootless Docker 容器、Go 1.26.12、禁网络条件下运行。不存在 /dev/kvm。|
|用户补充规划|指定 NexVia-OPS-UPG-DECISIONS-2026-12-17.md 在锁定树及可见共享目录中未找到。以现有 D100、任务指令及正式文档为依据。|

权威来源为 AGENTS、DEVELOPMENT §8、DECISIONS D81/ENG-D03、D97–D100、PRODUCT_REQUIREMENTS、ARCHITECTURE、UI_SPECIFICATION、IMPLEMENTATION_ACCEPTANCE_CONTRACT §1–4、APP_DEVELOPMENT_CONTRACT、FEATURE_GAP_MATRIX、NEXPROXY_MIGRATION_MATRIX 与 NEXPROXY_DETAILED_DESIGN。CURRENT_PLAN、HANDOFF、两份独立审查前资料和 INST_05 制品验收记载用于追溯阶段声称。对应的测试落点以实际二进制、API/UDS handler、持久状态和断言为准。 [基线文档树](https://github.com/miozen/nexvia/tree/7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27/docs)

|文档差异|影响与裁决依据|
|---|---|
|任务描述允许将 UPG-REV（NexVia 系统独立版本升级）视为后续，基线资料包 §2.1 与 HANDOFF 记录已完成|077503d 经 296b064 合入，UI、API 和引擎实际存在。采用 D100 已生效及当前代码部分实现口径。历史测试与正式关闭另判。|
|ARCHITECTURE 1309 仍描述原 nexvia-omnia 离线交付，D97、D98、D99 已改为 NexProxy 并有旧包退出条件|保留 D97 退出条件。当前独立包与基础打包器的内置 NexProxy 产物不同，见 AUD-P1-006。未来统一制品前由维护方确认旧包迁移验收。|
|设计 §2 同时描述独立来源与核心同源静态路由|同源静态读取解决独立更新，浏览器权限仍按 APP 契约 §F 和 D99 核对。仅采用同源方案时，需要对能信任的制品、会话权限和内容来源作明确裁决。|
|历史 INST-05 报告称可作为 L5 候选，当前资料包保留新版集成缺口|RC1 的摘要和部分启动结果属旧树。新版本应按当前依赖、锁定 SHA 和 L4-Full 断言重新证明。ENG-D03 以各卷容量、inode 和峰值余量为准。|

## 2. 全系统模块矩阵

矩阵是定向实现审查。通过项仅在描述的测试或局部范围内有效。成熟度按 ENG-D02 七维与失败证据判定，文档声称的 L3/L4 保留为历史线索。此次未获得当前正式制品的 L4-Stage、L4-Full、L5 或 L6 整体验收。

|模块|覆盖裁决|权威要求 → 正式入口和实效 → 验证范围|
|---|---|---|
|A 架构与基础工程|已核查且发现问题|D98、ENG-D02 → Web、API、UDS、ctl、adapter、SQLite、rescue。动作白名单、配置版本预检、systemd 单元和候选盘写已存在。应用和系统更新使用各自任务状态，网络、DB 与恢复点还有断点。见 AUD-P1-001/008/011。|
|B 网络基础能力|已核查且发现问题，实际流量无法验证|NET-01～08、POL-02/03 → networkd 统一端口与 VLAN、DHCP/静态 WAN、PPPoE 服务、PD/RA、策略路由和租约/路由查询。已查看 IPv4 宿主默认路由、严格 WAN 优先级、管理 443、安全对账。光猫路由、不同 VLAN 混合、实线 PPPoE、热插拔和硬件识别待独立实测。健康探测未带动失效表撤销，见 AUD-P1-002。|
|C 对象与一级分流|已核查且发现问题|OBJ-01～08、POL-01～06 → domain 引用与空组、IP 库 catalog/历史、RenderNetworkd 与同表 nft set。空组不扩展的路径和删除检查可定位，普通提交、试生效、启动和恢复中的同表集合激活不统一。部分自定义路径与严格指定组合待核实，见 AUD-P1-001/003。|
|D 防火墙、ACL、NAT|部分核查，实际报文无法验证|SEC-01～07 → adapter/render.go:450–807 基础门禁、已建立连接、ACL、邻居、DNAT/Hairpin 和 NAT。nft 预检及单批加载已有。多个子系统、同表集合和 Docker 变化之间仍有中间状态，IPv4/IPv6 WAN 进站需同拓扑端到端验证。|
|E DNS 系统|已核查且发现问题|DNS-01～07、D56/D79 → dnsmasq→dnsdist→Unbound、配置写入和服务重载。部分强制 DoT、防泄漏及本地域名已有，按用途、地址族和代理实际出口未闭合。PaoPaoDNS 独立生命周期及切换实效未验证。见 AUD-P1-004。|
|F NexProxy 二级分流|已核查且发现问题|D56、D79、D98、PRO-01～10 → core policy、handoff、UDS、NexProxy Store、sing-box supervisor。节点与规则保存、部分 HTTP 下载和启动函数存在。候选、激活、规则和 DNS 未连通，真实双栈 TUN 待证。见 AUD-P1-003/005。|
|G 软件中心与应用平台|已核查且发现问题|APP-01-R §§A–G、SYS-03/04 → SoftwareCenterPanel、app_install 等 UDS、HostDriver、dpkg/compose、registry 与动态入口。可支持动态 app_id，真实信任、防漂移、应用数据可靠回退、镜像出站待闭合。见 AUD-P0-001、AUD-P1-007/008。|
|H NexProxy 独立交付|已核查且发现问题|D97/D99 → cmd/nexproxy、独立 Vite、build_nexproxy_deb、workflow、磁盘静态路由、旧目录迁移。两个前端版本可编译，正式应用仓的 manifest 和签名无法闭合，升级后进程、迁移及核心管理连续性证据不足。见 AUD-P1-006/009、AUD-P2-003。|
|I Web、API、权限|已核查且发现问题，路径集合已核查且通过|SYS-09、APP-01-R §F → API 中会话、CSRF、角色及 ctl/Omnia 代理，前端权限与接口错误映射。135 个 API 路径零差集，方法/授权/数据契约并未由该断言覆盖。只读敏感投影及独立页面获取会话存在缺口。见 AUD-P1-009/010、AUD-P2-002。|
|J 诊断、监控、日志与磁盘|已核查且发现问题|OVW、MON、DIA、LOG、D81、INST-R → runtime/ops、line-check、diag_bundle、disk_storage。真实接口和 statfs、部分指标记录和有界输出已有。统计把未挂载分区混入未分配空间，线路探测聚合粒度有限。轮转长期负载、敏感日志各格式和 Docker 存储归属部分核查。|
|K 安装、启动及 ISO|部分核查，当前制品无法验证|SYS-07、D76、D97 → preseed、离线仓、build_iso_recipe、console、systemd 和 Web 向导。预制模板和 443 的实现可读，旧 RC1 仅历史证据。新版源包闭包、UEFI/Legacy、空线、选盘、冷热启动和空间峰值未验。|
|L 备份、恢复、系统升级|已核查且发现问题，后续规划另列|D75、D81、D100、SYS-05/06/08/11 → age、备份导入、独立救援与 ProductUpgrader。应用数据路径独立，核心升级任务与健康判定及配置快照不完整。OPS 尚待完善事项列于第 8 节。见 AUD-P1-001/011/012。|

已核查且通过的局部项目还包括文档完整性、两套前端构建，以及隔离容器内的 contracts、domain、IPC、初始化逻辑、订阅转换与打包不变量测试。用户独立提供的正式签名仓、当前版物理盘、真实 PPPoE、真实 Plan A 下游、真实 dockerd 业务数据面、长稳日志及资源行为均无法验证。远程访问目的地限制和异常归档在源码范围内检查，现场对抗验证未执行。

## 3. 跨模块交叉审查

|链路|正常路径|失败、恢复及权限评价|
|---|---|---|
|WAN/LAN→路由→防火墙→一级分流→NexProxy|networkd + nft + 冻结 handoff DTO 有入口，主备和严格专线渲染可追踪|按族健康未驱动正式规则重装，探测到失败仍可能沿当前 WAN 表。没有找到正式 veth/netns 创建与双栈路由协同。配置读回、推演与实际 Linux 路径须三方比对。|
|IPv6-PD→LAN IPv6→过滤→TUN|支持 DHCPv6、LAN RA、PPPoE 派生接口配置、IPv6 防火墙和候选双栈地址|PPPoE `ppp*` 使用共享 PD hint，按 WAN/族选择和前缀变化后的代理接入没有闭环。真实委派、链路寿命和单族失败隔离仍未验。|
|DNS→一级→二级→代理故障|基础三段 DNS、DoT、本地区域及 dnsmasq→nft 的 IPv4 动态集合可定位|动态域名 6 集合与候选的每订阅/专用 DNS 未接通。仅对整体真实接入失败的 D56 原生分流回退，不授予应用 strict_proxy 的回退。分别验证断 DNS、无核心、节点全失效及用户明确应急直连。|
|Docker→NAT/Hairpin→规则|基础规则含 Hairpin DNAT/SNAT、桥接 netfilter 参数、Compose 启动禁止拉取/构建|检查当前 Docker规则重建、网络双栈以及 ACL/PVID 组合行为。镜像下载 helper 未接 HostDriver。停机、重建、回退仍需验证基础转发连续性。|
|软件中心→特权执行→状态→菜单|API 对安装要求超管与 CSRF，ctl 动作、应用 registry、服务入口和动态菜单存在|应用准入允许客户端提供信任事实，包部署失败及探测失败可留下主机与状态不一致。UI 的风险确认和路由隐藏不能替代后端准入。|
|应用安装→数据→备份→升级→回退→卸载|动态 DEB 和 Compose 有执行分支，默认保留数据，age 应用归档与任务文件已有|回退依赖已存版本，备份失败未拦截升级。控制、恢复和安装互斥不统一。更新数据后旧二进制能否消费，需旧快照及实际服务检查。|
|NexProxy 独立前端→会话→API→敏感数据|路由先检查会话，CSP 同源，磁盘资源能随包更新，角色最终由服务端验证|独立入口固定前端角色且缺 CSRF 初始化。同源边界需要按 D99 验证，通知、订阅和节点读模型须限权与脱敏。|
|配置提交→试生效→看门狗→last-good→重启|版本预检、独立武装、确认重认证、跨进程 marker 锁和恢复入口已具备|普通提交、恢复和独立看门狗未共享端到端事务。必须测试交错提交、快照写失败、重启和实际管理可达。|
|安装→首启→管理入口→应用安装|console 提供本地选口、NexVia 443 管理和独立应用仓|镜像/CLI 实测仅有历史，当前 app 安装与可信发布链未闭合。需同一 ISO 验证首启断网及之后安装应用，确认 WAN 不暴露管理。|
|源码→CI→制品→证据|两个普通 workflow 同 SHA 报告成功，两个发布 workflow 已建|发布脚本契约错误及签名缺口明确，核心与应用的历史 dpkg 测试为不同类型。须将仓签名、源码 SHA、制品摘要、外部实际验收纳入同一新基线。|

## 4. 已确认问题清单

严重度同时考虑触发前置条件与实际影响。清单共 **18 项，P0 1、P1 13、P2 4、P3 0**。除标记为 EVIDENCE 的测试门禁问题外，以下问题由锁定源码的正式调用路径确认。现场后果、未测情形和未来任务另列。表中的“本关”表示当前实现和集成的通过条件，独立整改可据此开始。ISO 和发布继承相关前置关口。

|ID、性质及模块|契约与文件位置|实际行为、触发条件、影响及可信度|建议整改、验收及关口|
|---|---|---|---|
|AUD-P0-001 · DEFECT · 应用信任与宿主权限|APP-01-R §A/§C、SYS-03。cmd/nexvia-api/main.go:145–166，cmd/nexvia-ctl/main.go:1276–1300,1334–1339，internal/appplatform/host_driver.go:148–166,295–352,498–507，trust.go:157–165,188–255，deb_guard.go:9–19,65–92。|有权限安装的请求携带完整 Eval，服务端使用其完整性、签名、依赖判断作为事实。实际 DEB 路径未在安装时对同一制品做必需的发布者签名验证，源声明、摘要及所管理的服务关系在多个入口之间缺少绑定。元数据检查失败也可能被跳过。涉及以宿主权限执行维护脚本以及核心文件或服务的隔离。高可信，直接数据流。未运行安全绕过。|服务端以实包、已验清单和授权密钥生成信任结论，拒绝缺证据及检查异常。绑定 app_id、包名、systemd 单元、保护路径、摘要和来源；保留明确授权的普通未签名离线准入。用无害工件验收坏签名、错误摘要、受保护包/服务和各角色，确认拒绝发生在任何宿主动作之前。**本关、ISO、发布阻断。**|
|AUD-P1-001 · DEFECT · 配置与试生效事务|ENG-D02 §4，NET-01～08、SYS-11。cmd/nexvia-ctl/main.go:1482–1666，internal/tx/tx.go:167–213,239–269，internal/store/store.go:188–216。|候选和实现已具备版本前置检查、武装及确认锁。普通提交可在试生效待确认时使用同一候选文件。Linux 应用后，IP 集落地、DB 提交、保存 last-good 任一步失败均可能留下分叉。确认先提交 DB 后保存旧候选版本字段，故可能出现配置内容一致而版本标签分叉，写失败后看门狗恢复旧 Linux 状态而 DB 保持新值。试生效又未沿普通提交的活动库校验/重装。高可信，锁和写入顺序可定位。|按同一持久事务管理幂等参数、配置代际、外部资源和待确认排他。失败时恢复或记录可重启对账的状态。验收同版本并发、试生效中另一写入、OBJ-08 注入失败、断电与磁盘写失败，逐项核对内核、SQLite、摘要和版本。**本关、ISO、发布阻断。**|
|AUD-P1-002 · GAP · WAN 健康、路由和 PD|POL-02/03、NET-02/04、AT03。internal/adapter/wan_health.go:88–159，render.go:143–193,294–299，cmd/nexvia-ctl/main.go:200–212,246–253。|WAN 探测周期性写内存状态，Linux fallback 表以静态顺序渲染。上游异常仍存在的默认路由不会因该探测直接撤除。初始 Healthy=true 可在无目标时保留；PPPoE 使用底层接口探测且 PD 用共享的 ppp* 段。规则优先级从 90 递增，扩展多组后可跨过 100/103 保留区间。影响多 WAN 故障转换及双栈隔离，源码可信度高，路由器现场结果未验。|让探测按 WAN/族绑定实际拨号和路由意图，分配有效且无冲突的优先级，发布清晰 UNKNOWN。以断上游但保持载波、规则扩展、不同 PD 和严格绑定做实包验收。**本关、ISO、发布阻断。**|
|AUD-P1-003 · GAP · Plan A 实际接入和 D56|D56/D79、D98、POL-01/04/06、PRO-02。internal/adapter/render.go:184–194,302–312,407–414,578–653，internal/omnia/daemon.go:123–153,330–365，supervisor.go:68–110，cmd/nexvia-ctl/main.go:1022–1104。|渲染预期已存在 px_in 并创建该链接匹配路由，源码未找到生产 netns/veth 执行者。handoff 持久化及布尔状态可先于真实转发，核心直接由进程启动；正式渲染包装固定两族可交付，推演中的回退没有驱动正式表。自定义 proxy_tun 会标记，标记查表配置受一级开关约束。影响错路、接入失败和缺路由时可能经后续默认表。高可信地确认缺失调用，真实泄漏和转发结果保留为待证。|用单一每族交付状态驱动路由和规则，并保持显式严格出口 fail-closed。真实 sing-box + netns 以受控端点验证国内直连、外层防回环、按族故障、暂停、节点全失效和授权应急状态。**本关、ISO、发布阻断。**|
|AUD-P1-004 · GAP · 双栈 DNS 与真实后端策略|DNS-01/03～06、POL-01、D79。internal/adapter/render.go:867–919,1031–1051，internal/omnia/business_ext.go:202–236。|基础 DNS 仍由单 dnsdist 后端转 Unbound。DoT 配置按 forward-zone 统一传输，主备标志主要用于排列。域名策略只写 IPv4 正向 nft 集，代理候选仍用固定的基础 DNS 回环默认引用。配置上游混合传输、地址前缀变化、宿主与代理 namespace 隔离会考验这些隐含假设。影响按族解析、策略命中与故障路径。高可信为配置路径，证书与泄漏后果未验。|保证基础解析自治，按已确认语义将实际后端、探测、双栈集合及专用代理 DNS 接通。用受控域名、证书失败、单族异常、代理停机及 PaoPaoDNS 选装分组验证真实出口、无回环及禁止明文降级。**本关、ISO、发布阻断。**|
|AUD-P1-005 · GAP · NexProxy Profile/节点/规则实施|NP-01：原 Omnia 全量功能对照、NP-02：详细业务设计与模块解耦审查、PRO-03～08/10。internal/omnia/business_ext.go:55–65,160–285,327–348，daemon.go:248–282,330–365,403–442,512–539，runtime/profile.go:66–98,139–166。|候选由简化映射重建，节点只进入类型、地址、端口和 tag，忽略正式协议所需部分字段、原模板 x_rule、专用 DNS 及导入的规则。写 candidate.json，config rollback 写另一文件，start 读取 active_profile.json。启用和回退报状态而不证明核心读取对应配置。订阅策略保存后未统合实际转换，通知测试只产生事件。高可信，三条文件路径与原生成器可追溯。|由同一原模板和实际节点/规则/DNS 生成可运行对象，建立一个自检、试用、启动、健康、回退的状态机。原样本回归多订阅、协议字段、Main Pool、规则集、真实 Telegram 测试及手工暂停。**本关、ISO 的已确认代理交付、发布阻断。**|
|AUD-P1-006 · DEFECT · NexProxy 发布工件契约|D97/D99、APP-01-R §A，NP-05：独立发布与双版本升级验收。packaging/deb/build_nexproxy_deb.sh:41–71,78–147，internal/appplatform/manifest.go:18,177,207–208，.github/workflows/nexproxy-release.yml:60–72，packaging/deb/build_debs.sh:439–520。|独立发布生成数值 schema_version，应用解析要求字符串，产物已在数据模型入口不兼容。脚本声明 minisign 但无签名和 key ID。workflow 上传临时工件，未给出标准仓/Release 验签闭环。另一路打包生成不同的 NexProxy 包和路径，保留旧包。独立包仅安装 service 文件，直接 dpkg 升级不保证重新启动进程和迁移。高可信，模板、消费类型与执行路径对照。|共用正式打包器及 manifest 校验，锁源 SHA、签名链、兼容性、旧包替换和运行版本。用软件中心从可信仓安装两个独立版本，再回退/迁移，断言数据、UI 更新、进程实际切换和基础转发连续性。**本关、ISO、发布阻断。**|
|AUD-P1-007 · GAP · Compose 运行/镜像出站、防漂移|APP-01-R §§C.2/D、SYS-03/04。internal/appplatform/host_driver.go:384–472,509–527,700–726，compose.go:308–388，oci_pull.go:138–320。|HostDriver 两次解析后写 .resolved.yml 和当次摘要，正式 start/restart 未调用摘要及外部配置锁验证。镜像 OCI 分流 helper 未接 install。Compose 没有运行时授权出口的执行证据，更新 .env 后 restart 继续使用旧容器和旧解析文件。禁止 pull/build 可避免运行时隐式下载，未完成受控获取与重建。高可信，正式调用和未接 helper 确定。|用同一候选内容解析、审查、锁定和部署，读回及重启均查锁。按服务和流量类型执行显式出站，失败前保持原应用与配置。验收真实 dockerd、无镜像和有镜像、配置改动并重启，双栈 Hairpin/ACL 与严格代理断线。**本关、ISO、发布阻断。**|
|AUD-P1-008 · DEFECT · 应用任务、备份与回退|APP-01-R §§B/G、D75、D99。internal/appplatform/host_driver.go:166–245,476–552,557–695,700–726,803–830，lifecycle.go:184–263。|升级快照失败不阻断，先执行包/服务再更新记录，探测失败仍可成功返回。启停和配置修改未共享安装任务锁，重启仅将历史任务置 INTERRUPTED。回退主要恢复包/YAML 与 registry，未统一恢复和核验当时的配置及数据。影响中断升级、回退和菜单可信状态。高可信，生产代码可追溯。|按应用及共享软件包资源互斥，持久化断点和真实进程/包版本，强制回退所需快照、容量和健康。测试备份不可写、服务启动失败、重复任务及半安装断电，验证默认数据保留与台账一致。**本关、ISO、发布阻断。**|
|AUD-P1-009 · DEFECT · 独立前端会话与入口|D99、APP-01-R §F、PRO-01～10。web/src/modules/omnia/standalone_main.ts:20–43，web/src/core/api.ts:20–24,81–89，cmd/nexvia-api/main.go:190–233,262–303，web/src/App.vue:138,288，OmniaMount.vue:30–43。|独立壳直接用 superadmin 视图，未获取当前会话或 CSRF，合法管理员的写操作也缺必要 token。主入口仍编译内嵌同一代理组件，磁盘前端更新未自动反映到内嵌入口。受控静态 route 有会话和 CSP，运行于核心同一 Origin，路径清洗缺文件树实路径约束，符号链接及来源边界待隔离验证。高可信，源码与 Chromium 模拟写请求。|主入口使用已认证的独立来源或受控部署入口，初始化实际角色和受保护会话；明确单独发布的可信内容边界。验收三角色、多分辨率、刷新、升级后核心和独立入口同版本、有效/缺失 CSRF、静态路径及浏览器来源隔离。**本关、ISO、发布阻断。**|
|AUD-P1-010 · DEFECT · 后端凭据投影|SYS-09、ENG-D02 §2、PRO-03/04/10。cmd/nexvia-api/main.go:170–199,700–724,1168–1189，internal/omnia/daemon.go:232–234,367–370,512–526，internal/omnia/supervisor.go:175–253。|已登录角色可读取多个未作角色选择的代理数据模型；输出源于带业务凭据的快照、订阅或通知配置。基础配置还只对 readonly 进行投影，operator 沿整份配置响应。与契约禁止向低权限角色提供长期秘密冲突。高可信，输出对象与角色可追踪。报告未采集真实账号或密钥。|在 API/UDS 为每类调用者采用显式允许字段和掩码，占位写保留旧秘密。用合成数据验收各角色 API、审计、错误、导出和备份界面，保留授权校验。**本关、ISO、发布阻断。**|
|AUD-P1-011 · DEFECT · 核心升级健康、空间及回退装配|D100、D81、ENG-D02 §4。cmd/nexvia-ctl/main.go:72,683–712，internal/upgrade/product_upgrader.go:134–147,386–415,426–546，upgrade.go:148–206。|正式构造实例的 HealthCheckFn 默认返回 nil，未注入服务验证；前置“备份”只有元数据，旧包未缓存时仍返回回退成功路径。磁盘阈值依赖请求提供的可用空间，缺省时直接跳过，无 inode 和分卷检查。手工回退绕过同一 activeTaskID 协调且无健康复验。失败或间断会污染升级结果并可能保留坏版本。高可信，生产初始化和控制流明确。|使用受信任旧包及快照，按写入卷和 inode 预检，统一安装、恢复与并发锁。实际读取 dpkg 状态、管理和基础转发的最小健康，回退失败报告 UNKNOWN。用正式包和系统服务验证首次升级故障、断电、磁盘写满和手动回退。**本关、UPG-REV 接续、ISO、发布阻断。**|
|AUD-P1-012 · DEFECT · 基础备份和异机恢复|D75、SYS-08/11、ENG-D02 §4。cmd/nexvia-ctl/main.go:731–774,806–889，internal/backup/backup.go:155–246,266–299。|基础包可由单份 base_config.json 和可选 last_good 构成，读取 last_good 失败继续。LAN 角色只登记首成员，恢复校验与实际映射消费分开；可直接应用网络，SQLite 失败后缺补偿，last-good 保存失败被忽略。可能将不完整配置轮换或在异机丢失管理。高可信，软件路径，硬件结果未验。|按必需清单和真实完整快照生成包，统一映射实际 WAN、LAN、VLAN 及受管配置，通过独立试生效恢复。核对凭据和组件隔离，演练异机换口、失败与重复恢复。**本关、ISO、发布阻断。**|
|AUD-P1-013 · DEFECT · 核心正式升级发布输入链|D100、SYS-05/06。.github/workflows/nexvia-system-release.yml:54–105，packaging/deb/build_debs.sh:9–31,396–437，internal/upgrade/product_upgrader.go:253–363。|核心发布步骤把版本作为 build_debs 的第一参数，但脚本将其作为输出目录，版本用环境变量；预编译目录仅构建三程序，脚本仍尝试生成旧包。发布随后读取另一目录，流程无法按指定版本组出工件。索引和包签名未由 workflow 生成，运行时对经签发包的实际 Control 与请求元数据、目标通道及外部传入 Release 身份未完整绑定。高可信，脚本与消费对照。|核心发布只构建锁定的基础包，交付经可信官方密钥签发的索引与包并记录来源，实际查包名、架构和版本。APT 底层维护单独核实保留内核与中断语义。全链用签名工件和错误通道/版本/摘要负向验收。**本关、UPG-REV 接续、ISO、发布阻断。**|
|AUD-P2-001 · DEFECT · 磁盘统计口径|D81、D92、SYS-02、INST-R：整盘容量口径复核。internal/adapter/disk_storage.go:93–101,145–224,244–255,303–329。|以已挂载文件系统块和活跃系统盘 swap 计算磁盘未分配量。未挂载分区、非根盘的 swap、已分配但无文件系统、分区与文件系统之间的容量以及映射设备均会误入剩余项。保留块口径为 Bfree−Bavail，可用于可用差值，无法保证所有 FS 均是 ext4 保留块。物理用量百分比按文件数据/物理盘，需明确标注。高可信，公式确定。|从分区/块设备拓扑另算物理未分配容量，按设备原生接口区分 FS 统计和未知值。多盘、未挂载、LVM/映射、swapfile、bind/overlay 与 inode 样本回归。**该任务完全关闭及容量验收的阻断，单独不阻断镜像制作。**|
|AUD-P2-002 · CONTRACT · REST 契约与测试边界|ENG-D02 §2，api/openapi.yaml 的 apps/install、system/upgrade/online、omnia/config/generate 等路径，cmd/nexvia-api/openapi_parity_test.go:14–55。|新操作普遍只有摘要和 200 描述，缺严格请求、失败及角色结构。测试仅用正则比较路径，两向 135 条路径一致，148 个方法的行为及三角色边界没有逐项验收。高可信，静态解析与用例源码一致。|补齐已有操作的 schema、权限和错误响应，覆盖状态码、必填字段、方法拒绝以及 401/403。**L3 关闭与发布阻断，单独不阻断 ISO。**|
|AUD-P2-003 · EVIDENCE · NP-05 双版本脚本门禁|ENG-D02 §3、D97/D99。packaging/deb/verify_np05_independent_upgrade.sh:12–16,24–73，packaging/tests/test_gate_assertions.sh:25–36。|两包使用同一二进制，Vite 仅切版本数据；测试使用旧包替身、直接 dpkg 和文件字符串，没有启动真实 legacy 迁移和软件中心签名流程。第 49 行独立否定断言在 Bash errexit 中不能保障中止，门禁自测实际退出 1。高可信，独立执行对应验证。|显式失败分支和包状态检查，验收软件中心换版及真实守护进程读回、原包迁移校验和版本回退。**NP-05 关闭和相关发布阻断。**|
|AUD-P2-004 · DEFECT · 线路诊断采集质量|DIA-06、MON-01，OPS-05：六层结构化线路检测。internal/ops/diag_bundle.go:37–127,129–203，cmd/nexvia-ctl/main.go:550–570。|物理链路结论依据任意非 loopback 的管理 UP 状态，IPv6 全局计数混合所有接口，网关存在即称可达，真实 TCP/DNS 请求未绑定目标 WAN。启用虚拟网卡、LAN 保持或 WAN 网关失效时可能给出误导结果。高可信（判定分支明确）。|按所选 WAN 报告载波、获取源、真正网关连通、双栈及 DNS 行为并分未知与失效。用单 WAN 隔离故障和多网卡缺省路由测试，不影响基础转发。**诊断任务关闭条件，单独不阻断 ISO 或发布。**|

### 待核实风险与验证缺口

下列项目未计入 18 项。证据级别不足时结果为 NOT VERIFIED。真实触发及影响以独立环境复核，已有源码缺口在各自条目中列明。

|ID、性质、优先级|模块、位置及条件|影响、当前证据与后续验收|
|---|---|---|
|EVID-APP-01-DOCKERD · EVIDENCE · P1|APP-01-R §D、SYS-04、internal/appplatform/compose.go 与 internal/adapter/render.go。|真实 Debian dockerd 下并发直连/代理拉取、IPv4/IPv6 Hairpin、桥网和 ACL。已检查测试设计，当前 rootless Docker 仅用作审查容器，未进行生产同等拓扑。正式出站/防火墙联验及发布门禁。|
|EVID-NP-SINGBOX-L4 · EVIDENCE · P1|D56/D79、PRO-02/06、internal/omnia/supervisor.go、adapter/render.go。|没有真实核心及双栈流量。验证 pd、px_in、px_out、ARP/NDP、ACL、防回环、进程停止、节点故障及无静默直连。关闭依赖 AUD-P1-003/005，保留 L4-Stage 和后续 L5。|
|EVID-INST-01/02-FULL · EVIDENCE · P1|SYS-07、ENG-D02，packaging/iso 脚本及历史 INST-05 报告。|新版 ISO 未构建。需重建获授权后以同一摘要完成零网线、真离线安装、两种引导、WAN 热插拔、三次冷重启、应用装卸及存储峰值。历史 RC1 完整摘要在归档报告，未取得镜像原件供此次复核。|
|L5-N3710-01/02 · EVIDENCE · P1|ENG-D02 §1、AT/TV 索引、DUAL_MACHINE_ACCEPTANCE_RUNBOOK。|继续等待单独授权。先通过 L4-Full，再验真实选盘、多端口、LED、PPPoE、双栈、掉电及恢复。J4125 L6 使用同制品并取得独立生产窗口。|
|AUD-RISK-001 · RISK · P2|APP-01-R §F、SYS-09，静态挂载、日志和诊断包。|待确认含符号链接的合法包在不同安装路径的文件树边界，Origin/会话的运行行为，非标准格式凭据在日志及导出上的投影。现有 CSP、正则和单测可提供局部证据。以合法测试夹具及已授权角色验证，未做漏洞复现。|
|AUD-RISK-002 · RISK · P2|NET-01/02/04/06、SEC-04～07、DNS-02、MON/LOG。|PPPoE 重拨及 PD、混合 VLAN、光猫路径、广域端口与旧连接、Docker 重载、自建 DNS 故障、长期磁盘日志增长和服务自愈。已查路径及历史证据，实机触发与故障负载待复核。|

## 5. 已关闭任务独立复核

|任务|裁决|保留的实质实现与需重新打开的关闭条件|
|---|---|---|
|APP-R01：通用应用宿主机执行闭环|**FAIL**|HostDriver 支持任意合法动态 app_id，并使用 dpkg、systemctl 和 Compose。历史真实 Debian 用例用无服务脚本的 sample-netprobe 数据包，检查版本标记、一次手工回退以及卸载数据保留。安全准入、真实 Compose、防漂移、升级失败补偿和回退事务关闭依据不足，且有已证实实现缺口。|
|APP-R02：统一软件中心前端闭环|**FAIL**|目录、软件仓、Compose 表单、备份和任务界面走实际 API，且两套类型/生产构建通过。安装的后端信任和状态不闭环，离线 Bundle 检查仅以服务端 bundle_path 读取并返回检查结果，未接安装所需全套受信任制品。前端安装成功提示依赖 HTTP 请求结果，需随真实阶段和健康状态验收。|
|NP-00：原 Omnia 基线核验|**PASS**|远端 dev 与指定 78ad0860bf6959a59dc4211dd4a5f732a0156388 相同。原仓只读。此 PASS 是迁移基线身份。|
|NP-01：原 Omnia 全量功能对照|**CONDITIONAL PASS**|迁移矩阵可作为缺口与范围索引。关闭应用功能需逐项处理下表及 O01～O04 实测条件。|
|NP-02：详细业务设计与模块解耦审查|**CONDITIONAL PASS**|D98/D99 分界已成文且独立构建入口存在。实际同源应用静态路径与浏览器来源要求、核心内嵌入口及签名制品唯一性应裁决。设计记录不能替代实现。|
|NP-03：NexProxy 原业务后端迁移|**FAIL**|后端 handler 与数据模型有增量，缺真实候选/激活/回退、原模板与协议字段、多订阅及实际接入。|
|NP-04：NexProxy 独立业务界面闭环|**FAIL**|十个视图与独立产物存在。独立前端合法写操作缺 CSRF 初始化，登录角色和核心内嵌入口存在分歧。|
|NP-05：独立发布与双版本升级验收|**FAIL**|真实 dpkg 历史验证仅具有包/文件级价值，当前脚本门禁实际失败。正式 manifest 不兼容，签名、进程与迁移未闭合。|
|INST-R：整盘统计及隔离安装证据补齐|**FAIL**|文件系统预留/可用块区分及基本去重有价值，历史 UEFI 启动证据保留。未挂载分区等边界仍错误，下一版零联网验收 NOT VERIFIED。|

### 原 Omnia 到 NexProxy 的功能抽核

原仓生成器和业务文件从固定提交读取。两份 main-profile.json 的 SHA256 均为 `5d5eb660830a968189d9ca0d6d46215d77736952af89522fb8177f963137f283`。原 `generator_selectors.uc:27–125` 在 outbounds 处理 main、all_regions、direct_only、region 和 region+direct，当前 Go Profile 逻辑与候选生成均未恢复这些完整规则。此项直接关联 O01/O03。 [原仓模板](https://github.com/miozen/Omnia/blob/78ad0860bf6959a59dc4211dd4a5f732a0156388/profiles/main-profile.json)

|功能|真实迁移增量|仍不能关闭的行为|
|---|---|---|
|PRO-01 概览|daemon.go 健康与运行态，业务页显示节点/核心状态|真实 TUN 接入、独立备份恢复以及最近应用/调度结果需验证。|
|PRO-02 核心、TUN 和面板|进程 supervisor、选型、部分 Clash API 配置|实际版本工件启用、Plan A 命名空间、有鉴权的 Clash 实时模式及策略切换。|
|PRO-03 订阅|新增删除、策略读写、真实 HTTP fetch 和 Go 转换|实际转换固定去重，未消费完整策略。对照原多源快照、每源 DNS 与定时同步，仍缺合成、回读与选择。|
|PRO-04 节点|节点保存、删除、搜索和 TCP 探测|协议字段须参与生成。TCP 可达不能证明代理协议、时延或所选出站。|
|PRO-05 策略组|组模型、保存及候选输出|原模板 Main Pool、地区和 x_rule 的语义缺失，未证明组的运行态切换。|
|PRO-06 Profile|存储、结构检查、候选生成|候选、激活、启动及回退读写不同工件，缺实际 sing-box 配置履约及模板保真。|
|PRO-07 规则集|手动同步、导入和策略保存|sync 仍使用载荷字节，远程拉取、应有清单、更新策略及生成消费未闭合。|
|PRO-08 独立 DNS|国内/代理 DNS、resolver 字段及部分 TUN 参数|专用 DNS、已有 Profile DNS、按策略真实出站及 FakeIP 隔离未证。|
|PRO-09 诊断|真实性更强的接口/进程与 TCP 目标探测|固定探针走主机连接，未证明经二级策略选路，运行连接、日志和故障恢复证据有限。|
|PRO-10 通知、调度|通知配置、事件发出和面板设置|真实 Telegram 发送、计划运行及故障反馈无闭环。已有测试记录为事件生成。|

## 6. 本轮独立测试与证据

以下测试均针对锁定 SHA。容器运行的 Go 均为 golang@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9，基础为 Debian 13.8，amd64，Go 1.26.12。实际测试容器采用 `--network none`，关闭 NET_ADMIN 和 SYS_ADMIN，源目录只读，未挂入宿主 Docker socket。用于取得 Go 依赖的单独容器使用合并 CA、标准模块校验。当前证据只支持表中各局部验收，不形成产品级 L3/L4 关闭。

|实际命令或方法|退出与关键结果|证据类型与未覆盖条件|
|---|---|---|
|`git ls-remote origin refs/heads/dev`，`git show -s`，`git status --porcelain`|0，锁定 SHA 及干净检出。|源码溯源。|
|`python3 scripts/check_docs.py --mode all`，`python3 -B -m unittest discover -s tests -v`|均 0，24 个历史 blob、66 个编号、297 个链接、3 个原型、10/10 自测。|文档、基线与原型语法。|
|`npm ci --ignore-scripts --no-audit --no-fund --cache /tmp/nexvia-cross-npm --fetch-retries=1`，`npm run typecheck`，`npm run build`，`npm run build:nexproxy`|均 0，70 个依赖、Node v24.22.3，基础构建 1680 模块，独立构建 1609 模块，有大块警告。两个 VITE_NEXPROXY_VERSION 标记的独立 bundle 构建成功。|版本锁和前端构建，未产生新正式 DEB/ISO。|
|Python Playwright 运行 `/tmp/nexvia-cross-browser.py`|前两轮分别因脚本选择器与提示显示断言超时退出 1。修正定位后退出 0，Chromium 156 真实渲染 1440×900 的 1.0.0-1 和 390×844 的 1.1.0-1。两者 Profile 写请求均无 CSRF，未请求 auth/me，本地模拟服务器返回 403。|浏览器真实运行与模拟 API；未验证提示实际可见、服务端静态路径保护或真实角色会话。|
|`go test -race -count=1 -v ./internal/contract ./internal/domain ./internal/ipc ./internal/initwizard ./internal/omnia/convert ./internal/packaging`|0，6 个包、11 项通过、无跳过。|Debian 断网容器内的正式 Go 源局部单测，含真实本地 UDS peer 检查。打包单测的字符串检查只验证不变量，不能验证安装。|
|`go test -race -count=1 -v internal/adapter/disk_storage.go internal/adapter/disk_storage_test.go`|0，1 项通过。|采用注入的 mountinfo/statfs 样本，覆盖 bind/overlay 去重、按盘聚合。未证明未挂载分区及非 ext4 统计。|
|独立负向 Go 测试，源码复制经 cmp 确认，`go test -race -count=1 -v ./disk ./upgrade`|退出 **1**，两项断言均失败。回退回调报错后返回 state=ROLLED_BACK、rolled_back=true。仅挂载半盘时报告 5 GiB 未分配，缺分区清单。|模拟磁盘与回退回调，未写宿主磁盘、安装包或触发真实失败。验证 AUD-P1-011、AUD-P2-001 的确定性代码行为。|
|`bash -n` 对 packaging 下脚本，`bash packaging/tests/test_gate_assertions.sh`|19 个语法检查均 0，自测退出 **1**，明确指出 verify_np05_independent_upgrade.sh:49。|真实脚本负向断言检查。自测只用临时文本，未运行安装脚本。|
|Python YAML 解析 OpenAPI，与 Go mux 注册路径规范化比对|0，Go 135 路径、文档 135 路径、零差集。OpenAPI 声明 148 个方法。|静态路径追踪，方法、API schema、角色与响应错误完整性未验。|
|SHA 比对两份 Omnia 原 main-profile.json|0，文件摘要相同，原出站 x_rule 取源码定位。|原迁移基线和结构证据。|
|Go 全量依赖、race、真实 DEB 容器及产品构建|阻塞。宿主 /usr/bin/go 不是 Go SDK。容器首次下载不信任代理 CA，加入现有 CA 后 sqlite、libc 模块的上游制品 HTTP 403；直接模块路径亦返回 Forbidden。全量 go test、真实 AppHostDriver 和 ProductUpgrader fixture E2E 未启动。|局部 Go 依赖取到，当前正式包、系统服务和完整测试无法独立运行。坚持 TLS 与 module 校验。|
|真实 systemd、网络命名空间拓扑、ISO、物理机|未执行。此机缺 KVM，审查容器未启动真实系统网络拓扑。|L4-Stage 运行态、L4-Full、L5、L6 待验。|

### 远端 CI 与历史制品复核

- 同 SHA 远端 Actions 的普通 Go/Web workflow `49968022911` 和文档 workflow `49968022914` 均 success。Go workflow 配置 race、核心编译、前端类型检查及主 SPA 构建。两个真实 dpkg 用例分别由独立环境变量启用，普通 workflow 没有开启。独立发布与基础 ISO 未由这些 run 运行。逐次环境、完整测试日志及发布工件未按当前基线核验。 [Go/Web](https://github.com/miozen/nexvia/actions/runs/49968022911) · [文档](https://github.com/miozen/nexvia/actions/runs/49968022914)
- 核心升级历史 E2E 构造三份只有 DEB 元数据和 version.txt 的包，使用测试密钥和回环 HTTP，验证真实 dpkg 数据库与预置文件保留，其健康失败用例来自另一 mock 测试。未覆盖正式维护脚本、现有真实 SQLite、服务健康和签发工件。见 internal/upgrade/product_upgrader_test.go:34–195,200–327。
- 应用平台历史 E2E 构造无业务守护服务的 sample-netprobe 并用动态 manifest，验证真实文件版本及数据保留。NP-05 双版本脚本采用相同 Go 二进制与版本化前端、旧包替身和直接 dpkg，缺真实软件中心、实际启动和安全负向闭环。见 internal/appplatform/host_driver_test.go:251–350、AUD-P2-003。
- 历史 RC1 归档报告基线 `a0e8aab`，代码注明等同 `144f012`，摘要 `2a2eeafaa87f4fb7584b364e9bf735dd067f025a21242c25db4d187e2035b047`。报告记录断网 KVM、选盘取消、443、PID 1 systemd 与一次安装后运行回归，后续资料包另记 UEFI OVMF 启动。此次无 ISO 原件，证据归属报告所记旧树。当前源码含后续 App、NexProxy、升级和磁盘变化。当前版整链 NOT VERIFIED。 [RC1 归档](https://github.com/miozen/nexvia/blob/7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27/docs/reviews/INST_05_DELIVERY_VERIFICATION_REPORT.md)

## 7. 关口裁决

|关口|裁决|理由|
|---|---|---|
|1 当前源码实现独立审查|**FAIL**|存在 P0 签名信任边界失效及 P1 三方事务、代理、升级与交付缺口。|
|2 已关闭任务复核|**FAIL**|第 5 节逐项裁决。NP-00 参考基线通过，NP-01/02 有条件保留文档交付。APP-R01/R02、NP-03/04/05 及 INST-R 完全关闭不能成立。|
|3 全系统集成与跨模块契约|**FAIL**|网络→分流→真实代理，软件中心→特权→状态，恢复→重启三条路径存在重复状态和未接执行者。|
|4 当前制品证据与验收|**NOT VERIFIED**|本轮有源码、断网容器定向单测、模拟浏览器及独立失败注入。没有当前正式 DEB 的完整 L4-Stage 与对应 ISO 的 L4-Full/L5/L6。|
|5 进入独立审查整改阶段|**PASS**|基线可追溯，已确认问题、失败证据与依赖已定位，待用户安排整改。|
|6 接入 UPG-REV（NexVia 系统独立版本升级）|**FAIL**|本轮基线已纳入代码。启用正式升级前，须补签名供给及身份校验、健康和持久回退、卷用量与 inode；旧报告只能支持局部 dpkg 行为。|
|7 最终新版 ISO 构建|**FAIL**|应完成 UPG-REV 的强制条件、关键风险整改、标准 Debian 复验和 D97 旧包退出条件，再准备最终 ISO。|
|8 物理机验收准入与正式发布|**FAIL**|新版 ISO/L4-Full 前置未达。N3710 L5、J4125 L6 的测试事实各为 **NOT VERIFIED**，继续等待独立授权。|

## 8. 升级、运维边界与整改顺序

- **现行契约的缺陷与缺口**按第 4 节处理。最先封闭应用签名/摘要/宿主权限，稳定配置试生效、备份恢复与基础网络。先验证零组件自治，再接通代理的真实按族健康、DNS 和严格出站。
- **已做局部实现但缺证据**包括实际 dockerd Hairpin、Plan A 双栈、冷启与安装峰值、低权限独立入口及生产恢复。待隔离拓扑和可追溯工件齐备后分别重测，保持历史证据原级别。
- **UPG-REV（NexVia 系统独立版本升级）**已有实现，剩余为正式升级安全与可靠性整改。先完成独立官方签发、可恢复应用、磁盘/inode 门禁和反向验收，再进入最终新版 ISO。保持系统 DEB、Debian 底层更新、软件中心及资源更新四条链路。
- **OPS-REV（日常使用及运维能力核查与补齐）**已有六层检测与诊断包。依已确认要求修正真实线路读回、备份和救援，落实 D81 环境覆盖。后续统计和界面完善独立跟踪，未经确认的新功能未登记为阻断。
- **交付顺序**依次为隔离 Debian 正式 DEB、升级/回退与双栈集成、同一 SHA/签名的正式制品、获授权后离线 ISO 双引导和完整 L4-Full、N3710 独立授权 L5、J4125 维护窗口 L6。验证各镜像的安装数据、权限和恢复点，确保原宽带与设备有可回切路径。

## 9. 实际交付与停止点

本报告位于工作区 `docs/reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md`。审查副本和辅助实验位于临时目录，此报告记录命令、测试边界、输出及源码位置。Git 分支 work 保留原初导入 HEAD，当前审查基线为独立副本 dev。跨电脑接力未就绪，报告尚未提交或推送。

任务止于独立审查报告交付。业务源码与权威计划的已追踪文件差异为空，原 Omnia 副本状态干净。正式新版 ISO、发布、真实网络变更与物理设备操作均未执行。

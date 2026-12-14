# PRE-RELEASE-REV-01 正式产品交付前独立全面审查 · 缺陷及风险

基线为 `a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a`。P0 5、P1 30、P2 5、P3 0，共 40 项。严重度按受影响行为分级，阶段属性按必须关闭的门槛分配。一项可有多个阶段属性。

本表显式标签共 FREEZE-BLOCKER 35 项、ISO-BLOCKER 4 项、PRODUCTION-BLOCKER 6 项、DEFERABLE 1 项。正式生产还继承前置门槛。

- A03 的事务编排与 A02 的试生效裁决分别修复。A06 的系统重启及人工应急检查需依赖两者。
- N05 按入口及规则作用域复核，V01 按对象引用语义复核。两者共用流量测试，须分别验证。
- V02 跟踪地址库的发布、错误回滚和激活一致性，L02 跟踪活动库集合被一级数据面消费，涉及不同所有者。
- L03 跟踪基础侧交付和故障门控，O02 跟踪 Omnia 核心和信号的来源。M05 跟踪基础备份，O04 跟踪独立 Omnia 恢复。
- I01/I02 是生产制品输入与引导，I03 是测试门禁缺口，I04 是软件包升级/重装。A01 是首启可达与端口规范。

## 已确认缺陷

### A01 首次装机缺少从未绑定网口到可信管理入口的可执行路径

**P0 · FREEZE-BLOCKER · ISO-BLOCKER · SYS-07/09、NET-01/03、AT01 · 高可信（打包及应用调用链）**

`packaging/deb/build_debs.sh:63–93,168–179` 预置有地址的空桥，物理成员从 `cmd/nexvia-api/main.go:219–302` 的 handleInitApply 才进入配置。交付链中没有接通该空桥的本地授权网口初始化器。Freebind 成功只说明 socket 已绑定。默认端口 8443 与产品 §65、UI §98 规定的 443 冲突。改地址时 Apply 只替换 EnvironmentFile，现有 API listener 及证书不会随文件变动。影响首次离线管理和管理地址变更。V04 另记录已初始化后的页面行为。

按 SYS-07 实现本地可信网口识别和绑定，再启用该 LAN 上的管理与 DHCP。使用已确认端口，并让管理地址、监听、证书、访问规则及回退联动。验收须从所有网口均未绑定的洁净安装开始，覆盖零 WAN、单口、各物理连接和新旧地址切换。核对网桥成员、客户端 DHCP、证书名及 WAN/未选网口无管理可达性。R5 脚本的回环用例未走此路径。

### A02 试生效可被普通提交绕过，确认与独立回退缺少统一裁决

**P0 · FREEZE-BLOCKER · SYS-09/11、NET-03、AT10、TV09 · 高可信（正式调用链及真实浏览器请求观察）**

`BaseRoutingPanel.vue:105–149,508–570` 在同页提供直接提交，确认使用旧入口和前端自报认证。API `main.go:64–65,502–519,573–585` 转发原始参数，控制面 `main.go:667–729,783–849` 在应用后才尝试创建看门狗，即使启动失败也返回待确认。确认用请求里的配置写 last-good，随后 SQLite/制品失败仍可返回 COMMITTED。救援 `internal/tx/tx.go:154–180` 按旧标记读取文件并执行，与控制面确认缺少跨进程仲裁。超时后的内存 active 未同步释放。重启、看门狗与请求交叉时可造成无法确认、误回退或管理失联。

后端基于配置差异强制识别高风险操作，将候选摘要、实际新入口和重新认证绑定到事务。独立责任先武装再应用，确认与超时共用持久状态转移，底层或落盘失败返回明确失败或未知。验收覆盖新入口重认证、超时再次试生效、看门狗无法创建、Web/控制面被杀、试生效断电、确认竞争与磁盘写入失败。以真实管理可达、内核状态和已验证版本共同判定。

### A03 版本冲突和部分失败可让 Linux、SQLite 与恢复点分叉

**P1 · FREEZE-BLOCKER · NET-01～08、SYS-11、AT10/12 · 高可信（执行顺序确定）**

`ipc.go:120–161` 并发服务请求，`cmd/nexvia-ctl/main.go:630–665` 先写候选、应用 Linux，再由 `store.go:275–337` 检查版本及幂等键。旧版本或重试可在 DB 拒绝之前改写 Linux，DB 锁仅覆盖 SQL。保存恢复点逐个替换四份文件，目录同步错误被忽略（`store.go:29–61,180–207`）。`SystemApplier.Apply` 的恢复闭包只还原文件并尝试重载 nft，未逆转已执行的网络、服务、拨号和 sysctl 副作用，同时直接设 RolledBack（`exec.go:294–429`）。缺命令时预检可跳过，AppliedLive 也未要求回读。影响冲突、失败报告及掉电恢复。

在现有控制面锁定相关资源，应用前检查版本、幂等键和恢复点，逐步记录所有者及实际状态，失败逆向恢复并回读。验证两个同版本提交、重复键、命令超时、写满及中途宕机，每种结果均核对文件、DB、内核与 last-good。测试须包含先成功改一项、下一项失败的实际环境。

### A04 专用 dnsmasq 启动单元具备安装入口，运行期配置未保证重读

**P1 · FREEZE-BLOCKER · NET-05、DNS-01/05、SYS-11 · 高可信（单元和适配器），端口竞态待实测**

`packaging/deb/build_debs.sh:95–109` 让 dnsmasq-base 获得独立 unit，ExecReload 仅发 HUP。dnsmasq 的 HUP 重新加载缓存和特定 hosts 类文件，主配置的 DHCP 范围和服务监听变更需有效重启。Apply 调用 `reload-or-restart`，已运行单元可走 HUP。读回仍查旧 `dnsmasq.service`（`exec.go:391–399,518`，`ops/exec.go:319`）。影响 DHCP 和 DNS 配置是否实际生效及故障定位。

按变更类型执行有效重载或重启，回读专用单元和服务行为，安装检查已有监听与原生 dnsmasq 冲突。验收在专用 Debian 对服务启动前后分别修改池或记录，检查连通、续租与服务状态，并验证两个单元不会争用端口。

### A05 PPPoE 实例生命周期与 WAN 配置差异脱节

**P1 · FREEZE-BLOCKER · NET-02/04、POL-02/03、TV01/02 · 高可信（适配器与模板）**

`RenderPPPoE` 在 `internal/adapter/render.go:226–260` 生成 peer 和全局 chap-secrets，后者以 0600 写入（`exec.go:177–195,340–350`）。模板调用 pppd 并设置 persist/Restart。Apply 只遍历当前 WAN，运行中改凭据仍是 enable --now，删除或重命名的旧实例不在该循环，无 PPP 文件清理，切换模式只对 active 实例停用并忽略失败（`exec.go:402–416`）。无法保证旧连接撤销、最新凭据生效及相关接口路由回收。

对比实例的期望与实际状态，作用域限于 Nexvia 实例，按配置变化重启并等候握手状态，移除旧服务及受管凭据，保护独立 PPP 配置。验收覆盖换凭据、断线、删改 WAN、关闭重启、接口回读、MTU/MSS、IPv6-PD 和无重复默认路由。

### A06 开机、应急与自动恢复无法维持同一个有效状态

**P1 · FREEZE-BLOCKER · SYS-11、OBJ-08、NET-03/06、AT10/12、TV09 · 高可信（正常开机和未确认开机两分支）**

`cmd/nexvia-ctl/main.go:74–95` 启动先开 DB，查标记与 last-good，然后尝试 Linux 重装。已恢复未确认试生效的分支不走 OBJ-08 重装，失败继续启动。地址库实装返回值被忽略（:759–780，发布缺陷见 V02）。`maintenance_rollback` 应用后只写 Applied 并删除标记，DB/内存事务未协调（:236–267）。应急接口仅写标志。救援进程读一次标志并可跳过回退，ctl 启动与其他控制入口未统一检查。普通应急 CLI 需显式 -apply-system，默认为干运行且成功消息仍可能输出（`cmd/nexvia-rescue/main.go:55–72,95–151`）。过期 networkd 文件仅按包含 '-nexvia-' 的名字匹配，删除失败被忽略，磁盘删除也未核对实际 netdev 消失（`exec.go:228–244,314–319,352–354`）。自动拉起 DNS/NTP 在配置应用时会覆盖已停止单元，单位缺产品级停用状态和连续失败告警。

统一启动次序、恢复结果和人工停用状态，按文件所有权清单更新受管配置。让控制台可离线恢复账号、网口与管理入口，并保留失败状态。验收含普通重启、试生效掉电、人工暂停跨重启、外部文件保留、VLAN 实际清理、坏 last-good、磁盘只读、内核与 DB 一致性和两族地址库读回。

### A07 主机名、时区及 NTP 生效以命令尝试代替结果

**P2 · FREEZE-BLOCKER · SYS-01/11、TV06 · 高可信（Apply 分支）**

`internal/adapter/exec.go:203–214,391–429` 为空 NTP 清单不删除旧文件，hostnamectl 和 timedatectl 的错误被忽略。时区未经系统时区库校验，chrony 状态、源及偏差未验证。影响日志、调度时间及 DNS 证书有效期判定。记录应用结果和同步状态，支持清除已配置状态，失败回滚。验收覆盖错误时区、离线、本地持久化、服务重启、移除 NTP 列表及校时打断。

### A08 管理身份、凭据投影和访问策略覆盖不足

**P1 · FREEZE-BLOCKER · SYS-09、NET-02、AT09/10、TV08/09 · 高可信（处理器与鉴权链）**

`cmd/nexvia-api/main.go:150–181,502–570` 有会话、CSRF 和三角色校验。基础配置读取给所有已登录角色返回整份配置，包含 `internal/domain/network.go:33` 的 PPPoE 口令字段。普通操作员保存整份 BaseConfig，权限粒度无法保留 SYS-09 管理边界。账号管理只有列表、新增、删除以及当前会话退出，`auth.go:162–229` 用固定 8 小时寿命，未见空闲期、会话管理或 TOTP 离线恢复闭环。认证用 Argon2id，默认 Cookie 含 Secure、HttpOnly、Strict。影响账号撤销、只读范围与管理变更授权。N05 跟踪网络层入口，A02 跟踪风险变更确认。

为角色提供脱敏读模型和按字段授权的写路径，补齐已确认账号状态、会话、TOTP、证书及受限 SSH 管理。验收用三角色和本地可信身份正反断言，验证只读输出不含秘密、停用及改密触发撤销，离线 TOTP 和受限恢复可用。

### A09 TypeScript 构建链存在已知的开发依赖公告

**P2 · DEFERABLE · ENG-D01、工程规范 §4 · 高可信（锁文件及 npm audit 实跑）**

`web/package-lock.json` 中 vue-tsc 经 @vue/language-core 引入 minimatch 9.0.9。npm audit 返回三项 moderate，涉及两个 minimatch 公告和上游依赖传播。当前证据涉及开发工具链，生产 SPA 是否含受影响代码需按实际产物核实。采用兼容版本更新后重跑类型检查、构建、公告核验及必要回归，保持锁文件可复现。

### N01　单 WAN 的 IPv4 默认路由未覆盖路由器自身

**P0 · FREEZE-BLOCKER · NET-02、NET-07、DNS-01、POL-05、AT01。** 证据可信度高，限定为无其他默认路由的单线 IPv4 配置，未量测实际宽带。

- 用 `web/src/core/BaseRoutingPanel.vue:432–444` 的默认 WAN1 追踪 `internal/adapter/render.go:99–111,156–187` 的 RenderNetworkd。DHCP 租约路由指定表 201，静态网关也只写入所选表。普通默认查表规则需要 LAN 入接口。本机独立发起的上游 DNS、校时、下载没有该入接口，产品未补本机到 WAN 表的规则。初始上游又使用 IPv4 地址（`cmd/nexvia-api/main.go:275–281`）。这会使洁净单线环境即使获得线路地址，也缺少本机基础联网所需的默认路径。
- 应让基础服务按授权线路出站。由既有选路协调器同时维护本机、转发和本地回程路径，按每族实际路由核验。验收须在无额外默认路由、无组件的 Debian 分别启用 DHCP 和静态 WAN，验证本机路由查找、DNS、校时及 LAN 终端联网，续租、冷启动后重复，并确认管理回程正确。

### N02　接口角色和 VLAN 端口意图未完整转换为 networkd 拓扑

**P1 · FREEZE-BLOCKER · NET-01、NET-03、NET-06、D15、D20、AT02。** 证据可信度高，生产生成器可直接比对输出。

- `internal/domain/network.go:153–210` 的 BaseConfig.Validate 检查成员名和 VID，未校验同口互斥、PVID 与有效成员、管理路径和扩展网段重叠。`web/src/core/FullBaseNetworkPanel.vue:51–68` 切换 access/trunk，`internal/adapter/render.go:45–88` 的 RenderNetworkd 始终生成相同 VLAN 子设备和桥配置，无端口 PVID、出站去标及桥过滤。父口兼任普通桥成员时，14 与 15 两个文件匹配同一接口，networkd 按首个匹配文件处理，不能依赖两者合并。配置落库不能证明接线符合选择。
- 应统一按接口编译拓扑，校验实体、逻辑引用、互斥与管理可达性，补齐逐端口标记和过滤。验收比较单口多 VID、Access、Trunk 及混合配置的实际端口矩阵与双向收发，对重复 PVID、重叠地址、管理失联场景验证阻止或恢复。用 `packaging/deb/verify_r1c_debian_e2e.sh:44–50` 中同一父口兼成员的配置补做普通 LAN 与 VLAN 并行对照。

### N03　IPv6 设置与实际 WAN 接入模式、前缀生命周期脱节

**P1 · FREEZE-BLOCKER · NET-04、D17、AT03、TV02。** 源码证据可信度高，networkd 自身在特定接入上的动态行为待实测。

- `web/src/core/FullBaseNetworkPanel.vue:15–36` 给所有 WAN 提供 PD 开关。`internal/adapter/render.go:89–97,155–203,226–260` 的 RenderNetworkd 仅在 DHCP 分支读取 EnableIPv6PD，RenderPPPoE 也没有派生链路的 PD 接入。切换 PPPoE WAN 的 PD 开关不会改变生成结果。LAN 具备自动委派和 RA 指令，`internal/adapter/exec.go:474–535` 的 ReadRuntimeState 仅有接口地址等摘要，未输出 PD 来源、首选/有效寿命、容量与旧前缀状态，无法按设计诊断前缀变化。
- 应把授权上游关联至实际接口，补足逐族状态、前缀容量及失效联动。验收包含 PPPoE 与 DHCP、静态 IPv6、仅 PD、单 /64 对多 LAN、/56 变更、旧前缀弃用、DNS 下发和单族断线恢复，核对地址、RA、路由与页面，IPv4 保持可用。

### N04　DHCP 启停与地址池策略未按 LAN 执行

**P1 · FREEZE-BLOCKER · NET-05、D18、AT01、AT02。** 证据可信度高，配置与生成条件直接矛盾。

- `internal/domain/network.go:54–69,173–191` 有 DHCPEnabled，仅检查池端点所属网段及静态 MAC/IP。`internal/adapter/render.go:646–669` 的 RenderDnsmasq 只判断起止地址，保留地址池并关闭开关仍输出相同范围。每 LAN 一段池、固定网关及 DNS，下发缺名单、排除、多池分配条件与自定义 Option。`web/src/core/BaseRoutingPanel.vue:141–193,409–416` 无启停及名单入口，获取失败也会显示无租约。影响独立 LAN 的发放控制和排障。
- 应以显式可迁移的启停状态管理池，兼容既有省略字段的配置，补齐范围及名单校验和界面，分别反馈采集失败、空表、有效租约。验收须多 LAN 真客户端验证禁用保留配置、隔离、多池、池内外保留、冲突拒绝、名单、Option、续租及重启，核对发放报文和租约。

### N05　区域授权、快捷限制与有序 ACL 采用不同执行规则

**P0 · FREEZE-BLOCKER · SEC-01、SEC-02、SEC-04、SEC-06、D33–34、D38、D79/R07、AT09。** 证据可信度高，确认生成策略缺失，未据此声称实网已发生越权。

- `internal/adapter/render.go:280–338,340–378,525–564,633–644` 的 RenderNftables、writeACLRule 和 RenderDnsmasq 显示，本机链对 WAN 有保护，却未据授权管理 LAN 区分其他 LAN。转发链把快捷限制、拒绝、连接状态、允许分批处理，同向先允许后拒绝也会先生成拒绝。映射关联授权缺入口与来源约束，未见授权撤销时的匹配旧流处理。快捷域名限制生成全局 DNS 指令，未保留终端范围。`internal/domain/policy_security.go:71–109,140–153` 也缺方向、有效期和完整条件校验。影响管理边界、映射授权、既有连接及无关终端。
- 应保留基础门禁，统一按方向、对象、期限及可见顺序编译授权，正式应用前检查遮蔽与入口关联，撤销只影响匹配流。验收核对管理 LAN 与普通 LAN 的授权差异、相反顺序规则、新旧流和无关客户端、快捷规则到期、映射撤销及逐终端 DNS 拒绝。Docker 与 Omnia 有无两组均须满足。

### N06　NAT 未跟随完整 LAN 地址和实际端点

**P1 · FREEZE-BLOCKER · SEC-03、SEC-04、NET-02、NET-03、D35–36、TV08。** 证据可信度高，已与历史实测脚本的输入条件交叉核对。

- `internal/adapter/render.go:275–278,445–519` 的 RenderNftables 将逻辑 WAN 映射为承载接口，DNAT 仅匹配该入口。启用 HairpinNAT 只增加目标内网地址上的 SNAT，没有把来自 LAN、目标为自身有效 WAN 地址的流量转换到内部服务。自动 NAT 只遍历主 CIDR，遗漏 ExtraCIDRs。PPP 自定义豁免及映射未跟随实际 PPP 设备。影响回流、扩展地址上网和拨号线路自定义规则。对照 `poc/n3710/run_poc01_vh.py:959–980`，历史实测单独配置了对应路由及目的地址转换。
- 应按实际入口、地址、服务授权及回程生成成对规则，并覆盖合法扩展地址和动态 PPP 设备。验收以 LAN 内外客户端核对回流开关、目标及服务看到的源地址、主/扩展网段、豁免、重拨、双 WAN 回程与 Docker 前后结果，IPv6 保持原生。

### N07　DNS 后端、严格传输及本地策略缺少执行对应关系

**P1 · FREEZE-BLOCKER · DNS-01、DNS-03～06、D40、D43–46、D79/R04、AT07。** 证据可信度高，证书链实际校验结果及 AppArmor 行为另待核实。

- `internal/domain/dns.go:10–46,56–76` 有 IsPrimary、NoPlaintextFallback，验证侧只检查监听、目录前缀、上游数量及端口。`internal/adapter/render.go:568–606,622–644,671–688` 的 RenderUnbound、RenderDnsdist、RenderDnsmasq 未消费这两个开关。调换主备属性或单独切换“严格禁止明文降级”不会改变产物。dnsdist 始终一个本地后端，Unbound 全部上游一个根区，域名可单独指向原始 DNS 地址，缺传输约束、授权备用及按 LAN 的策略隔离。`cmd/nexvia-api/main.go:275–281` 初始化 lan，未生成 D45 的默认管理记录。影响故障切换、专用解析与断网管理。
- 应在当前三段架构落实按用途的后端组和健康选择、TLS 身份与可信链校验、独立启动解析、作用域和缓存边界，补齐本地四类记录与授权租约联动。验收运行真实查询，分别模拟主用中止、证书不匹配、错误时间、无授权备用、断网、私有域未命中、跨 LAN 同名、DNSSEC 异常，核对出口、返回码、无非授权转发及恢复状态。

### L01 多 WAN 健康配置未执行，兜底查表先于严格指定

**P1 · FREEZE-BLOCKER · PRODUCTION-BLOCKER**　POL-02/03，AT03，T01-08、T02-06/07。可信度高，源码可确定规则顺序和探测调用缺口，实际出口未抓包。

- `internal/domain/network.go:42` 的探测目标与周期只作配置，`internal/domain/policy_security.go:46` 的 Validate 不核对线路表或探测参数。`internal/adapter/render.go:99–143` RenderNetworkd 先为 LAN 指定默认 103、备用 104 起，再为定向规则指定 110 起、严格失败 111 起。Linux RPDB 按小数值优先，主表有匹配默认路由即可结束查找。
- 对照 `packaging/deb/verify_r1c_debian_e2e.sh:41–54,77–89` 的双 WAN 样例，主 WAN1 有默认路由时应由严格指定 WAN2 的来源优先选 WAN2，WAN2 不可用时应拒绝。当前顺序允许先选 WAN1。WAN 上游故障而路由仍存时也没有逐族绑定探测与主动切换，影响无组件基础路由。
- 修复应先校验规则引用、逐族源前缀及可用出口，再按首条及授权备用生成策略，最后才是普通兜底。接入独立健康判断、人工暂停与稳定回切。验收须观测双栈实际出口，覆盖主备均通、上游中断但链路在、严格断线、单族故障、无授权可用前缀及恢复防抖。

### L02 国内库未供分类链使用，例外顺序与推演分叉

**P1 · FREEZE-BLOCKER · PRODUCTION-BLOCKER**　OBJ-08、POL-01/04/06，AT04/05，D79 R08。可信度高，表作用域及分支由源码确定。

- `internal/iplist/iplist.go:234–251` RenderNftablesSets 在 `inet nexvia_cn_ip` 填充，`internal/adapter/render.go:265–270,381–443` RenderNftables 在 `inet nexvia_base` 定义空的同名集合并引用。nft 集合只在所属表有效。`cmd/nexvia-ctl/main.go:527–585` policy_diagnose 读磁盘快照，忽略源条件。按 `packaging/deb/verify_r4_debian_e2e.sh:37–63` 的样例，1.0.1.5 可得到国内直连推演，实际分类链拿不到导入的 1.0.1.0/24。标记的最终去向另见 L03。
- 无同族有效库仍可启用。自定义 CIDR 规则独立于族开关生成，IPv4 域名直连集在自定义规则前直接结束，缺少继承默认、域名组双栈条件及歧义处理。影响国内分类、暂停例外及诊断可信性。
- 统一同表集合、版本与判定输入，按实际本地/专网、启用条件、自定义首匹配、默认库顺序发布。验收需核对实际被引用集元素、规则命中和双栈流向，覆盖冷启缺库、库更新/回滚、相同目的不同来源、共享 IP、显式继承默认和单族暂停。

### L03 一级标记缺交付路由与按族故障控制，应急期限没有执行者

**P1 · FREEZE-BLOCKER · PRODUCTION-BLOCKER**　POL-01/04/06、PRO-02，D56/D79，AT06。可信度高，基础侧实现与正式入口相互印证。

- `internal/adapter/render.go:142–144,394–443` 生成 0x10 查表规则和标记，`internal/contract/contract.go:30–37` 约定表 100，但正式控制面未创建通向 px_in 的交付路由、独立网络空间及双向接口，也未限定标流仅适用于合法 LAN 原始流量。`cmd/nexvia-ctl/main.go:516–596` 仅在诊断时调用 ShouldFallbackLevel1ToDirect，将结果另列布尔字段，未据此调整运行规则。脚本 `verify_r4_debian_e2e.sh:58–60` 允许标流决策与回退同时为真。
- `web/src/core/PolicyControlPanel.vue:28–35` 的截止时间仅对应 `internal/domain/policy_security.go:39` 字符串，执行只读全局 EmergencyDirect。影响首次未就绪、逐族接入撤销与恢复、人工应急到期。这里讨论分流应急直连，控制台救援模式另审。
- 实现蓝图第 68–74 行的基础侧交付、逐族可交付性监测、撤销与外层防环，以范围和期限重新计算有效策略。验收观察真实 LAN 源、TUN 单次交付、外层合法 WAN、节点全失效继续交付、单族接入故障仅该族回退、严格 WAN 及 ACL 保持、到期与重启尊重人工暂停。

### L04 平台运行与更新双出站只有设置和独立判定函数

**P1 · FREEZE-BLOCKER · PRODUCTION-BLOCKER**　POL-05、SYS-03/04、DNS-02、EXT-01～03，AT08，D80 E02/E16。可信度高，确认执行缺口，未断言发生实际流量泄漏。

- `web/src/core/PolicyControlPanel.vue:75–99,179–190` 对严格代理提示明确拒绝、保存后称内核已实装。`internal/domain/policy_security.go:46–52` 仅验模式。`internal/components/exec.go:217–283` Configure 持久化设置，未为运行或更新任务设置 WAN、受限代理能力或出口核验。`internal/components/manager.go:174–191` ResolveUpdaterOutbound 的调用者在 `manager_test.go:39,46`，不在实际任务中。
- 因此配置有效不保证实际代理、指定线路或依赖失效后拒绝。PaoPaoDNS、cloudflared 和 DDNS 更新出站默认还取 direct_wan（manager.go:80–116），与 UI §26/38/53 不符。
- 统一任务授权与代理就绪检查，实际调用前按身份施加并核验路径，缺依赖时待配置，不可满足则失败。验收须并发运行服务和更新，分别核实授权出口、真实代理与故障时零未授权直连，同时验证一级暂停不改显式代理。

### L05 组件中心缺服务生命周期和专属适配，状态不能代表业务可用

**P1 · FREEZE-BLOCKER · PRODUCTION-BLOCKER**　SYS-03/04、DNS-02、EXT-01～03，AT07/08/11/12，D60/D75。可信度高，确认本仓交付和 API 范围，外部自备服务未实测。

- `cmd/nexvia-ctl/main.go:597–628` 只提供列表、配置、装卸。对照 `internal/components/exec.go:93–109,148–213,217–336` 的 componentSystemMeta、ListWithProbe、Configure 及装卸函数，版本来自 dpkg，运行来自 systemd 或 Omnia socket 路径，通用 JSON 后仅 Docker 有额外 sysctl 操作且忽略结果。其余专属配置缺消费端。安装取首个匹配文件，没有核对制品身份、摘要、依赖及业务健康。卸载缺服务停用、引用/共享资源预检和恢复步骤。清缓存忽略错误仍回报完成。
- `packaging/deb/build_debs.sh:246–287` 只构建基础和 Omnia 两包。未另备制品时其他安装请求返回缺包，亦无在线适配获取入口。`web/src/core/ComponentsExtPanel.vue:39–45,81–140,248–257` 卸载无影响确认，配置未连接实际后台。影响可选组件独立装卸、启停、更新、恢复和本地互通。
- 沿已有目录补专属适配和受控原生入口，安装前验证来源、依赖、空间与回退点，跟踪真实运行及服务健康，按所有权清理。验收覆盖各组件按需安装、配置实效、啓停及重启、升级失败回退、独立备份恢复、卸载与重装、Docker 依赖阻止及双栈基础网络不受影响，专属观测见分流与扩展专项。

### V01 · 对象引用语义在规则生成时丢失

**P0 · FREEZE-BLOCKER · OBJ-01～07、SEC-02、POL-03 · 可信度高（生成逻辑可直接判定，未做实包流量试验）**

按 D23、产品 §17、UI §18–20，空组须匹配零成员，引用须稳定且可追踪。对照 `internal/domain/policy_security.go:140–153` 的 `SecurityConfig.Validate` 与 `internal/adapter/render.go:312–317,333–338,525–563` 的 `writeACLRule`。前者仅核源组名称存在，后者对无源成员和无源条件使用同一分支，保留其他匹配项时丢失源组约束，目的组也未展开。因而已有规则的允许或拒绝范围可能意外扩大，影响区间隔离或正常联网。其他对象大多止于保存，`internal/domain/network.go:251` 的 `CanDeleteObject` 只见单测调用。

建议在提交前按引用者能力统一解析稳定 ID、检查引用与族、区分未选和选中空组，对暂不支持的条件明确拒绝。验收需验证编辑、改名、被引用删除、清空、恢复、双栈以及时钟异常，比较界面影响范围、生成规则及隔离流量命中，空组匹配数必须为零。

### V02 · 地址库把候选发布当成实际激活

**P1 · FREEZE-BLOCKER · OBJ-08、POL-01、DIA-09 · 可信度高（控制流与界面分支）**

D24、UI §21、架构第 499 行要求各族异常保旧、来源出站独立、切换可验证。`internal/iplist/iplist.go:95–125,130–229` 的 `Import/Rollback` 先切目录甚至裁剪快照，只查格式、空列表等，无异常覆盖判定和独立更新器。读回不复核摘要。`cmd/nexvia-ctl/main.go:213–234,759–780` 忽略活动快照读取错误，`applyIPListNft` 在预检前覆盖目标文件，失败仅返回 false。API 仍成功，`web/src/core/ObjectsPanel.vue:193–227` 不检查该布尔值，查询与用户所见版本可偏离内核。导入已成功但随后的刷新失败时还会错误宣称旧版已保留。

建议按族保留待审候选，串行化校验、发布、读回、历史裁剪和异常恢复，补齐来源与周期策略。验收覆盖重复数据、默认前缀、单族截断、写满、加载失败、并发、掉电及回退，验证 SHA、活动目录、下次启动文件与实际消费集合一致，失败时仍可用上一有效版本。

### V03 · 首页缺少可信的统一运行快照

**P1 · FREEZE-BLOCKER · OVW-01～09、SYS-02、SYS-03 · 可信度高（静态数据来源）**

D65、UI-D34 要求单一首页九区域、共用真实状态、缺测标未知。`cmd/nexvia-api/main.go:446–478,653–673,865` 的 `handleOverviewFull` 从 API 进程初始 `Manager.List` 返回六个默认未装项（`internal/components/manager.go:67–143`），组件管理则经 ctl 实探。子调用失败置 null 后仍返回 200。`web/src/core/OverviewPanel.vue:9–117,158–170` 分九个互斥页面，只挂载及手动更新，缺逐族健康、关键告警、速率和任务摘要，运行态缺失时试生效可显示“正常”。硬件快照 `internal/adapter/exec.go:696–732,775–803` 把部分采集错误映射为零或 Legacy，缺存储健康和来电自启证据。管理员可能依据默认值判断故障和恢复保障。

建议统一读取模块的带时间及质量标志的快照，分层表达安装、运行、接入和故障。验收在无组件、已装停机、故障、逐族切换、控制面离线及恢复场景逐项比对首页和归属页，确认默认 5 秒刷新、未知或过期明确且无重复探测。

### V04 · 正式菜单分发与跨页操作状态不完整

**P2 · FREEZE-BLOCKER · SYS-01、SYS-07、SYS-11、SYS-03、NET-03 · 可信度高（组件选择和生命周期）**

UI §5、9、89、96 要求安装后只读状态、页面刷新可返回及危险操作确认。`web/src/core/nav.ts:171` 列出 SYS-07，但 `web/src/App.vue:60–129,153–158,168–183` 的 `onSelect` 只改内存编号，初始化后选此项落入 EXT 预留文案。首次进入 SYS-02 后切 SYS-01 时，同组件的 `SystemCorePanel.vue:6,109,224–235` 未触发 `loadConfig`，表单受 cfg 条件限制。恢复和卸载按钮直接发请求（同文件 :91–95,196–215，`ComponentsExtPanel.vue:41–42,248–259`），误操作和未保存草稿丢失缺乏保护。

建议映射正式状态页，统一首载、切换及重连时取数，加入脏表单保护、按影响确认与任务反馈。验收逐一导航与强刷，交叉切换同组件菜单，核对三角色、操作取消零副作用、试生效重连时按后端状态恢复倒计时。

### V05 · 权威 REST 契约遗漏在用操作

**P2 · PRODUCTION-BLOCKER · SYS-03、DIA-08、LOG-05/06、PRO-09/10、SYS-09 · 可信度高（静态双向比对）**

蓝图第 49 行及技术选型第 298–302 行要求可核对的 OpenAPI 契约。`cmd/nexvia-api/main.go:50–121,734–745` 的 `Handler/handleOmniaDual` 比 `api/openapi.yaml:11–449` 多五条路径及已有路径的一种方法，详见 Web 专项。用户名路径缺必需参数声明，写操作未定义请求模型；前端 `web/src/core/api.ts:27–31` 还将 2xx 非 JSON 响应转为空对象，静态类型不能保证实际负载，影响集成、错误反馈及回归可信度。

建议补全参数、认证、请求与响应结构，拒绝意外响应格式，按路由自动校验。验收要求 OAS 校验通过、双向方法差集为空、正式处理器的成功及冲突/权限/组件不可用响应符合模式，前端能显示解析失败且不误报成功。

### M01 监控显示瞬时快照，缺少计量和可用性证据

**P1 · FREEZE-BLOCKER · MON-01～05、D63、T05-13 · 高可信（采集到页面数据流）**

`web/src/core/MonitoringPanel.vue:7–54,68–105` 的 reload 在挂载、切页和按钮触发，读取 `cmd/nexvia-api/main.go:446–478` handleOverviewFull。初次加载后停留在同页，缺少约定的默认 5 秒可调刷新、暂停及历史查询。线路只有接口管理标志和累计字节，终端只有租约，分流只有开关、库和组件状态。追到 `internal/adapter/exec.go:486–534,635–671,775–803`，ReadRuntimeState 仍查旧 dnsmasq 单元，部分读失败返回 0。ReadConntrack（`internal/ops/exec.go:281–305`）先缓冲全部输出再截行，100 行限制仅约束返回长度。无法判断链路实际失效、终端流量与分流归因。

应接入同源按族健康、终端和互斥分类计量，采集时限制资源，区分采集失败和零值。验收使用已知双栈流量、接口重建与组件停用，核对 1h/24h/7d/30d 统计、连接分页、重置与缺口，多个页面不重复采集。

### M02 诊断入口缺少真实线路测速、路径及长任务结果

**P2 · FREEZE-BLOCKER · DIA-01～09、DNS-07、D62、T05-14 · 高可信（参数、执行与时限）**

从新会话直接选 DIA-05，`web/src/core/DiagnosticsPanel.vue:55–60,124,145` 的 runPing 目标初始为 127.0.0.1，无上下行测速。RunTraceroute 的 tracepath 分支未传接口，SendWOL 未选 LAN，RunBoundedCapture 输出文本并在达到时限时返回 nil（`internal/ops/exec.go:57–79,154–198`）。即使页面请求合法的 30 秒抓包，若未先到包数上限且持续超过 15 秒，`cmd/nexvia-ctl/main.go:305–324` 同步等待将超过 proxyCtl 和 handleConn 的连接期限（`cmd/nexvia-api/main.go:585`、`internal/ipc/ipc.go:126,156,198`）。用户无法确认实测线路、拿到完整结果或按要求停止。其余诊断输出缺口见功能矩阵。

应按工具能力绑定并反馈实际路径，接通限时测速、可取消任务、有界 PCAP 与授权清理，补齐查询及体检结果。验收在隔离双 WAN 核对实际收发口、字节与速率，覆盖 30 秒低流量到期、主动停止、重连、错误端点与 DNS 分类、双栈子网边界和最长前缀。

### M03 事件和计划仅保存状态，缺少后台执行及结果记录

**P1 · FREEZE-BLOCKER · LOG-01～06、SYS-10、D64、D77、T05-05/13/14 · 高可信（持久化读写及消费者追溯）**

`cmd/nexvia-ctl/main.go:355–410` 的 ops_alert_ack、ops_notify_save、ops_schedules_save 只在 OpsStateStore.Load 与 Save 之间替换字段。文件损坏时静默回默认值，两次操作分别上锁（`internal/ops/exec.go:379–445`）。`internal/ops/ops.go:66–114` 的预算、去重、补跑算法仅测试调用。沿告警和计划的所有写入点回查，无真实事件生成恢复、SMTP/Telegram 发送和任务到期执行。保存后无法依约自动备份、刷新库或发送故障通知。另有 SQLite 审计只限内存条数、忽略写错，UDS 返回成功即写 OK（`internal/auth/auth.go:247–265` recordAuditLocked、`cmd/nexvia-api/main.go:585–601` proxyCtl），无法覆盖后台最终结果及容量。

应接通业务事件源及注册任务，原子更新对应状态，按可信时间和资源互斥执行，落实事件轮转、通知出站和最终审计。验收关闭 Web 后观察到期任务、断线与恢复、去重和通知回执，校时及重启后安全任务最多补一次，中断性任务不补，满盘错误可见。

### M04 Debian 和产品升级只提供状态读取

**P1 · FREEZE-BLOCKER · SYS-05/06、D70/71、T05-06/07/09 · 高可信（正式入口与测试调用对照）**

两页仅有刷新（`web/src/core/SystemOpsPanel.vue:6–35,98–99`），经 `cmd/nexvia-api/main.go:92–93` 进入 `cmd/nexvia-ctl/main.go:411–424` 的 sys_apt_status、sys_upgrade_status。ReadAPTAndKernelStatus（`internal/ops/exec.go:339–377`）列源和内核，auto_reboot 固定 false。DetectInterrupted 读文件失败即 IDLE。`internal/upgrade/upgrade.go:46–114,135–200` 的签名布尔输入检查、旧内核保护、UI 软链切换及控制升级回调未接入产品入口，回调失败时还忽略回退错误并标记 ROLLED_BACK。用户不能通过受管流程检查和应用更新、迁移配置或恢复匹配版本。

应复用既定 APT 与独立产品升级机制，接通真实信任验证、依赖预览、互斥、恢复点和健康复验。验收在临时系统分别执行签名拒绝、旧内核引导、UI 更新转发连续性、控制面更新失败、回退再失败与断电恢复，核对版本、配置和真实状态。

### M05 加密校验通过无法证明备份完整，缺失恢复入口

**P1 · FREEZE-BLOCKER · SYS-08/11、D75、T05-10/11 · 高可信（归档内容与恢复路径）**

`cmd/nexvia-ctl/main.go:442–515` 的 backup_create 分别读取最近有效配置和 SQLite 当前配置，读取失败跳过该项，未校验版本一致或收集计划、通知、独立 IP 库等数据。backup_verify 解密并在暂存区核验清单即可返回 verified。CreateEncryptedArchive、SafeExtractTarGz、SaveWithRetention（`internal/backup/backup.go:44–77,231–243,303–336`）接受只含清单的归档，轮换前未核验必需内容。`cmd/nexvia-rescue/main.go:155–187` 的 decrypt-verify 也止于解包，RebindHeterogeneousNICs 仅被测试调用。重装后无法按约定离线导入恢复，缺项备份还可能参与轮换。

应先验证来源一致性、范围和完整性，保护最后成功副本，接通 Web 和控制台导入、硬件重绑、基础优先恢复、验证及回退。验收用不同网卡命名的两台隔离虚机离线往返，逐项核对配置、管理与转发，并验证缺文件、源读取失败、空间不足、可选组件缺失和中断恢复。

### O01 · 模板、选择器和运行配置未连通

**P1 · FREEZE-BLOCKER · PRO-02、05、06、08 · 高（原模板逐层比对及调用链）**

原 `profiles/main-profile.json:120–272` 的 16 处 `x_rule` 都属于 selector。Nexvia `internal/omnia/runtime/profile.go:67–109,111–165` 的 RenderWithInternalDNS 遍历 route.rules，未合并节点、策略组、源 DNS 或默认模板。SaveProfile 写 profiles.json，ActivateProfile 仅改 ActiveID。与 `docs/IMPL_REV_AUDIT.md:163` 的落盘描述冲突。按保存、刷新列表、激活、启动顺序读 `internal/omnia/daemon.go:234–255,341–347,450–462`，列表扫描 profiles/，启动使用没有生产写入方的 active_profile.json。包内服务默认未传检查程序，激活还可跳过核心检查。即使另装核心，新环境也无法从页面把订阅和规则应用到账户所选配置。

应恢复原生成及校验顺序，统一清单、候选与活动文件，显式提交、检查健康并可回退。验收应以原模板和多源节点生成正确组成员、DNS 绑定与规则，保留源扩展而候选无扩展，刷新与重启一致。对校验失败、启动失败和健康异常分别验证旧配置可用。

### O02 · 核心选型、交接与运行观测缺乏实际依据

**P1 · FREEZE-BLOCKER · PRO-01、02、09，D56/D79 · 高（契约与实参直接冲突）**

`web/src/modules/omnia/OmniaWorkspace.vue:244,302–325` 的离线选项发 local_iso_repo 且无快照日期，交接缺 netns_name 等必填项。`internal/contract/contract.go:51–54,80–93,106–109,152–165`、`internal/omnia/singbox.go:27–48` 会拒绝。即便按契约调用，也只存版本与摘要元数据。`internal/omnia/daemon.go:91–139,271–292` 的 handleApplyHandoff 按请求开关报就绪，诊断固定 WAN 通、把运行当节点可达。`internal/omnia/supervisor.go:68–172` 直接在当前环境启动和查看接口、探测固定端口，进程退出只更新内存。UI 第 193–199 行读取不存在的 classification、base_network_affected、suggested_action。操作者无法完成版本切换、辨别单族中断或使用原生面板。

应将界面绑定真实契约，接入双渠道制品校验、兼容判定、回退和受控隔离运行，按实际接入及核心接口恢复面板和健康报告。验收要求用 UI 分别切换在线与离线稳定/测试核心，确认实际版本、失败保旧，验证暂停重启、无核心、单族断流、节点全失效及面板选组、测速、连接统计。一级路由执行另见策略专项。

### O03 · 多源订阅互相覆盖且转换丢失原协议语义

**P1 · FREEZE-BLOCKER · PRO-03、04 · 高（快照读写和原版转换分支可对照）**

`internal/omnia/daemon.go:179–215,389–428` 的手动导入及刷新都调用 `internal/omnia/store.go:39–77` SaveNodes 全量替换单个 nodes.json。按 A、B 两源顺序刷新，B 成功后只读到 B 的节点。与原 subscription.uc:622–746 保留未选择来源冲突。`internal/omnia/convert/parsers.go:43–58,113–127,282–388`、`pipeline.go:64–140` 跳过不支持的 URI，缺四类已支持协议与多种传输，部分成功即可替换。Web 严格代理拉取只发 ID，FetchRemoteURL 缺端点明确拒绝（supervisor.go:270–286）。结果可能是来源仍显示节点数、节点表却已丢失对应内容。

应按稳定来源合并并事务提交，恢复格式、算子、源 DNS 与出站语义，显式处理部分失败。验收包括双源交替刷新、失败保旧、重命名、手动导入并存、严格代理可用及中断，逐字段对照原版夹具、过滤与丢弃原因。

### O04 · 规则更新、通知调度与独立恢复缺少执行链

**P1 · FREEZE-BLOCKER · PRO-01、07、10，SYS-08，D75 · 高（持久化内容与处理器比对）**

`internal/omnia/daemon.go:61–87,258–269,498–539` 只接收规则正文，存周期并调用内存 Emit。`internal/omnia/runtime/ruleset.go:37–81` 未按模板下载或联动确认，`runtime/diagnostics.go:71–86` 只追加事件。`cmd/nexvia-omnia/main.go:32–40` 仅启动 UDS 服务。ExportIndependentBackup（`internal/omnia/store.go:23–31,117–135`）只导出 State 和版本，遗漏订阅、节点、策略、模板、规则及通知设置，未见对称恢复操作。用户无法依靠保存的计划执行原维护任务，也不能借导出文件重建业务。

应恢复原任务互斥、远程清单、确认或恢复、实际投递、独立备份及导入校验。验收应通过到期任务观测实际下载和接收结果，坏规则保留在用配置，清洁实例仅用独立备份即可重建所选业务，失败保留旧状态且基础配置不受影响。

### I01 离线制品缺少依赖闭包、快照及可信发布清单

**P1 · ISO-BLOCKER · SYS-03/06/07、PRO-02、DIA-02 · 高可信（构建源码）**

按照 `docs/IMPLEMENTATION_BLUEPRINT.md:87–102` 应具备有签名的本地 APT 仓、可验证依赖和可选核心快照。沿 `docs/DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md:12–27` 从空输出目录推演，`packaging/deb/build_debs.sh:232–287` 只建两个自有包，`packaging/repo/build_local_repo.sh:9–18,52–69` 复制现存 DEB，生成 Packages、gzip、DEB 摘要和 JSON，未解算依赖即置 `base_offline_ready=True`。缺 Release、签名、核心快照和基础盘包池校验。基础包及 preseed 均未显式保证 `internal/ops/exec.go:66–79` 所需 traceroute 或 tracepath。组件安装 `internal/components/exec.go:287–312` 取首个匹配文件交给 dpkg，未按可信清单选版本或复核摘要。

影响两个目标的可重放安装与离线组件选择。建议在构建前锁定签名来源、版本、架构、驱动和许可证，按实际输入介质补齐缺包，输出包含代码 SHA、快照、索引、包摘要及签名的清单，安装侧强制验证。验收以无公网、空缓存的目标系统成功完成基础安装和两渠道可选核心选择为准，缺包、错版本、坏签名都须在变更前失败。

### I02 引导注入和目标系统安装缺少逐步成功判定

**P1 · ISO-BLOCKER · SYS-07/09、T05-01/02/03 · 高可信（控制流），安装器具体表现待验证**

`packaging/iso/build_iso_recipe.sh:35–66` 两次提取均在可跳过的 if 中，未检查最终条目数。即使没有成功注入任何入口，仍可走到镜像写出。`packaging/iso/preseed-nexvia.cfg:36–41` 的 late_command 用分号连接拷贝、安装和 enable，未将每步错误显式传递。目标文件位于安装器的 `/target/opt`，通配符却写在传给 in-target 的 `/opt` 参数中，未显式在目标 shell 中展开或传入已解析的唯一文件名。末步只启用三项服务，未检查包的 configured 状态。会造成构建结果与可安装状态脱节。

预期入口或必要步骤失败就清楚中止。建议锁定引导模板并回读产物，在目标系统用确定文件名逐步校验拷贝、安装、包状态、启用及错误日志。验收在隔离虚拟机做双引导、断网、双盘、取消、缺文件和中断重试，未授权盘零变动，注入或安装失败不得报告成功。

### I03 交付测试的 PASS 覆盖范围不足且部分否定断言失效

**P1 · ISO-BLOCKER · SYS-07/09/03、AT01/11/12、ENG-D01 · 高可信（脚本及 Bash 语义）**

`packaging/iso/verify_r5_offline_delivery_e2e.sh:9–13,21–37,39–64` 的独立 `! grep`、`! dpkg-query` 受 Bash errexit 例外影响，命中禁项时反转出的失败未阻止后续步骤。脚本使用现有 APT 源、手启程序、测试回环地址，未验证安装介质、离线闭包、真实首启、LAN 或重启。即便无正常 LAN 通路，也可能完成测试。影响正式验收前证据可信度。

建议将禁项检查改为显式失败分支，保留此脚本作为 DEB 局部冒烟，在独立系统启动测试中断开公网、限定本地仓，在客户端验证 LAN、初始化、基础过网、重启与服务故障恢复。验收应证明预装 Omnia、缺包、禁用关键单元、无管理口或无路由分别触发失败，逐项保存断言及状态。

### I04 基础包维护脚本未区分安装与升级，服务操作失败仍可成功退出

**P1 · FREEZE-BLOCKER · SYS-06/07、NET-03、AT10/12 · 高可信（打包源码）**

对照 `docs/TECHNICAL_SELECTION.md:444` 和 `docs/PRODUCT_REQUIREMENTS.md:675`，`packaging/deb/build_debs.sh:69–93,194–228` 把管理桥和 DHCP 初始文件作为普通包文件发放，仅三个其他配置列入 conffiles。postinst 未检查既有网络管理权、端口或升级场景，在运行 systemd 时直接启用并重启底层服务，三条命令都有 `|| true`，最后返回 0。目标 chroot 无运行态 systemd 时整段跳过。可能覆盖现用配置、造成升级断流或缺少必需自启服务。

建议将首次引导模板与受管运行配置分开，安装前验证环境，按版本和变更范围处理升级、离线启用、异常恢复和卸载。验收以既有冲突安装被阻止、非默认 LAN/DHCP 配置重装不丢、纯 UI 升级连续转发、关键服务失败有明确失败状态、冷启动逐项回读通过为准。

### I05 组件安装只比较根分区当前余量，未核算写入峰值

**P1 · FREEZE-BLOCKER · SYS-03/06、T05-09、AT12 · 高可信（调用链）**

`internal/adapter/exec.go:636–647` 的 ReadHostResources 实读根和 /var，`cmd/nexvia-ctl/main.go:610–618` 的 component_install 只传 RootFreeMiB。`internal/components/exec.go:287–312` 的 InstallFromLocalRepo 对当前根余量低于 1024 MiB 才拒绝，未扣除解包、依赖和回退增量，清理错误也会返回已清理。即使 /var 单独已满，根空间充足仍可进入安装，根刚好 1024 MiB 时新增占用也会侵蚀手册余量。影响小盘安装和恢复空间。

应按蓝图 §4.2 对实际涉及的文件系统估算峰值并保留恢复空间，统一手册与代码门槛，清理有结果反馈。验收覆盖 /var 分盘和共盘、阈值前后、缓存清理失败和升级回退，峰值下仍满足已定余量，空间不足在写入前拒绝且不损失最后恢复点。

## 待核实风险

以下属于 ACCEPTANCE-PENDING，未计入 40 项。

|范围|本轮证据空白与可观察结果|
|---|---|
|硬件与链路|N3710/J4125 的驱动、LED、协商、MTU/MSS、PPPoE 自动重拨、光猫网段冲突、不同长度及变化的 PD。需按明确接线拓扑在设备、客户端、路由和报文观察。|
|DNS 和原生服务|卸下联网链路时的本地名字、Unbound 配置目录和 AppArmor、证书与系统时钟、已有 Debian dnsmasq 的端口冲突。待洁净 systemd 验证，当前未断言已发生泄漏或包冲突。|
|真实安全边界|受限管理、默认 SSH、防火墙和 Docker 生命周期、Omnia 子进程隔离。远程获取的目的地授权、跳转和长度边界、敏感日志及归档异常需防御性验证。现有摘要与局部源码约束未覆盖所有运行行为。|
|故障耐久性|控制面崩溃、版本竞态、断电、磁盘写满或只读、服务重启循环、内存压力和长时资源使用。验证基线仍有上述已确认代码缺口，现场影响程度待实测。|
|供应链和离线分发|缺完整锁定的 Debian 制品与可选包，不具备包级公告、固件及许可证逐项闭环。开发依赖公告已单列 A09，未推断线上可利用性。|
|生产容量与切换|57 MiB 测试口径无法验证 16GB 持续运行。在隔离虚拟介质及实机分别量取可用块和 inode、并发峰值及实际回退。|

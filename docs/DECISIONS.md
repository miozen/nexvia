# 决策记录

基线：原始《私人软路由_产品需求与决策记录.md》V0.74，D01–D80；整理版 V0.75（2026-12-11）。不新增需求、不冻结、不选型。

保留历史产品决策及修订关系。UI设计使用独立编号UI-Dxx，不改变D01–D80。

| ID | 决策 | 状态 |
|---|---|---|
| D01 | 由爱快+OpenWrt 改为 Debian 基础路由+独立 sing-box | 确认 |
| D02 | 仅 amd64，取消 ARM64 | 确认 |
| D03 | 国内双栈 IP 一级分流、TUN 二级分流 | 确认 |
| D04 | 多 WAN 策略/主备、指定运营商/网段，不做负载均衡 | 确认 |
| D05 | A01 有线网口、多 LAN/桥、基础 VLAN、高级设置默认自动、Bond/IPTV 预留 | 初步确认 |
| D06 | 改为产品菜单与页面优先，参考爱快4.0，后端后置 | 确认 |
| D07 | 12 类产品菜单地图 | 整体初步认可 |
| D08 | 组件化、在管理页按需安装、官方来源可设置 | 2026-12-11 确认 |
| D09 | Sub-Store/cloudflared/PaoPaoDNS 等可选直连或代理出站 | 2026-12-11 确认 |
| D10 | 每轮更新持久需求文档，区分确认与候选 | 2026-12-11 确认 |
| D11 | 服务运行与安装/版本检查/程序更新出站分别独立选择直连或代理；Sub-Store 运行直连、程序更新代理 | 2026-12-11 确认 |
| D12 | NET-02 外网设置按推荐方案，明确光猫管理访问 | 2026-12-11 确认 |
| D13 | 支持来电自启及无人值守网络/服务恢复 | 2026-12-11 确认 |
| D14 | 预留功能支持独立增量扩展，保护既有功能 | 2026-12-11 确认 |
| D15 | 支持独立多 LAN、LAN 扩展 IP、链路桥接及 WAN/LAN 手动绑定物理网卡；个人默认使用单 LAN 桥接 | 2026-12-11 确认 |
| D16 | 支持物理网卡指示灯定位（硬件/驱动支持时） | 2026-12-11 确认 |
| D17 | NET-04 按推荐方案确认；参考爱快，外网 IPv6 按 WAN 独立新增/编辑，内网 IPv6 按逻辑 LAN 独立配置 | 2026-12-11 确认 |
| D18 | NET-05 DHCP 按推荐方案确认 | 2026-12-11 确认 |
| D19 | 默认管理地址 10.10.10.1，可修改 | 2026-12-11 确认 |
| D20 | NET-06 VLAN 按推荐方案确认，基础 802.1Q 完整保留，默认不创建额外 VLAN | 2026-12-11 确认 |
| D21 | NET-07 静态路由按推荐方案确认，双栈、状态、冲突保护、批量导入导出及高级默认路由 | 2026-12-11 确认 |
| D22 | NET-08 路由表按推荐方案确认；只读、双栈、多表、规则、查询及诊断；基础网络阶段收敛完成 | 2026-12-11 确认 |
| D23 | OBJ-01~07 按用户确认方案收敛，OBJ-08 单独讨论 | 2026-12-11 确认 |
| D24 | OBJ-08 按用户确认方案：每周更新、三份有效版本、独立来源出站、交叉核验不自动混合、自定义库远程更新；对象管理阶段完成 | 2026-12-11 确认 |
| D25 | POL-01 按推荐方案确认：双栈独立启停、例外优先、不自动降级直连、初始化普通路由、分类统计按需诊断 | 2026-12-11 确认 ；仅整体接入故障条款由D56/D79修订 |
| D26 | 一级分流新增域名匹配能力，引用域名组；保留 IP 优先架构及识别限制，具体实现待验证 | 2026-12-11 确认 |
| D27 | POL-02 除双栈独立指定 WAN 的产品方式外，其余按推荐确认；保留独立检测、主备、自动回切及参数配置 | 2026-12-11 确认 |
| D28 | POL-02 双栈默认统一 WAN，高级独立指定，独立健康检测和故障切换；需求收敛完成 | 2026-12-11 确认 |
| D29 | POL-03 按用户确认方案收敛：首条匹配、默认回退可严格指定、独立备用、域名线路分流、sing-box 独立 WAN | 2026-12-11 确认 |
| D30 | POL-04 按用户确认方案收敛：独立页面共享规范、三种动作、首条匹配、关闭双级分流暂停路径例外 | 2026-12-11 确认 |
| D31 | POL-05 其余按推荐确认；Docker Compose、Debian 软件源管理、cloudflared 直连稳定性补充待细化 | 2026-12-11 确认 |
| D32 | POL-06 按用户确认方案：汇总统计、按需诊断、限范围及有效期应急直连、自动恢复不覆盖人工暂停；分流策略阶段完成 | 2026-12-11 确认 |
| D33 | SEC-01 按用户确认：跨 LAN 隔离、LAN1 管理其他授权、WAN 管理默认禁止、汇总日志按需详细；其余推荐 | 2026-12-11 确认 |
| D34 | SEC-02 按用户确认：统一管理按方向筛选、首条匹配、默认 DROP 高级 REJECT、立即限制新旧连接、二层隔离预留 | 2026-12-11 确认 |
| D35 | SEC-03 按用户确认：自动 IPv4 NAT、自定义 SNAT/豁免、首条匹配优先、高级 NAT 预留 | 2026-12-11 确认 |
| D36 | SEC-04 按用户确认：双栈独立分页、NAT回流默认关闭、来源不限但风险提示、UPnP/DMZ预留 | 2026-12-11 确认 |
| D37 | SEC-05 按用户确认：ARP/NDP 独立分页、双栈静态绑定、IPv4安全绑定默认关闭、IPv6强绑定及高级二层防护预留、异常仅告警 | 2026-12-11 确认 |
| D38 | SEC-06 按用户确认：默认仅限制公网、白名单默认关闭、DNS域名限制、时间及自动恢复、统一ACL快捷入口 | 2026-12-11 确认 |
| D39 | SEC-07 按用户确认：连接限制默认关闭、异常告警、ACL临时及永久封禁、IDS/IPS与威胁情报预留；安全阶段完成 | 2026-12-11 确认 |
| D40 | DNS-01 按推荐确认：统一逻辑入口、独立基础 DNS、Real-IP 默认、双栈及逐 LAN 下发、禁止公网递归、默认不劫持、组件故障不静默降级 | 2026-12-11 确认 |
| D41 | DNS-02 按推荐确认：官方 Compose 按需安装、不自动接管、独立运行/镜像/数据更新出站、每周数据更新、手动镜像升级、持久化及回退 | 2026-12-11 确认 ；部署形式由D60修订 |
| D42 | 用户纠正 DNS 职责边界：系统 DNS 服务与 sing-box 内部 DNS 分离，机场 DNS 归订阅管理并延续 Omnia；DNS-03 修订候选待确认 | 2026-12-11 边界确认，细项待议 |
| D43 | 修订 DNS-03 全部推荐确认：系统上游及自建服务端点、主备、双栈、独立启动解析；代理 DNS 与机场订阅 DNS 分开 | 2026-12-11 确认 |
| D44 | DNS-04 按推荐确认：全局/LAN/终端/域名解析策略、首条匹配、真实双栈、不重复国内外 DNS 分类、一级域名关联及缓存隔离待验证 | 2026-12-11 确认 |
| D45 | DNS-05 按推荐确认：home.arpa、A/AAAA/CNAME/PTR、DHCP及终端联动、Split DNS、作用域、本地域防泄漏；高级记录及跨LAN mDNS预留 | 2026-12-11 确认 |
| D46 | DNS-06 按推荐确认：基础防护、外部DNS限制/重定向默认关闭、复用SEC-06、重绑定默认启用、DNSSEC自动、过滤组件化预留 | 2026-12-11 确认 |
| D47 | DNS-07 按推荐确认：状态统计、路径诊断、独立缓存、临时详细日志默认30分钟、健康主备和有限恢复；DNS-01~07完成本轮收敛 | 2026-12-11 确认 |
| D48 | PRO-01 以 Omnia dev 分支为复刻迁移参考，具体页面和适配细项在实施阶段再次确认；不冻结细节 | 2026-12-11 方向确认 |
| D49 | PRO-02 确认：Debian统一网络控制、必须防回环且隔离待验证、单双栈TUN独立开关、WAN默认继承及高级覆盖、无隐式直连降级、DNS独立服务引用 | 2026-12-11 确认 ；整体接入故障条款由D56/D79修订 |
| D50 | PRO-03 按推荐确认，以实施时Omnia dev迁移，订阅/Sub-Store/DNS及出站边界保留，具体细节实施时再确认 | 2026-12-11 确认 |
| D51 | PRO-04 按推荐确认，以实施时Omnia dev迁移，保留节点转换/快照/安全清洗，独立WAN覆盖与身份关联待验证，实施细节再确认 | 2026-12-11 确认 |
| D52 | PRO-05 按推荐确认，以实施时Omnia dev迁移，保持两级分流独立、策略组继承及高级WAN覆盖待验证，实施细节再确认 | 2026-12-11 确认 |
| D53 | 用户明确Omnia整体作为独立代理业务服务迁移，Debian仅基础网络与接入/出站协作；PRO编号不是独立进程或服务拆分；Profile权属修订待确认 | 2026-12-11 方向确认 |
| D54 | 确认 Debian 原生基础路由底座、双级分流和独立业务组件原则；参考爱快+OpenWrt 责任分工及爱快4.0 UI；可选组件不得成为基础联网依赖；明确 Profile 业务权属，实施细项仍待确认 | 2026-12-11 架构原则确认 |
| D55 | 修订代理故障策略：无可用代理线路时自动原生直连；TUN 归 Omnia/sing-box，Debian 管理外部接入及回退；PRO-01~05 定向复核，不推翻既有业务需求 | 2026-12-11 确认故障原则 ；全部节点故障自动直连条款由D56撤销 |
| D56 | 撤销 Omnia 内部故障自动切换及直连降级新增要求；仅 Debian 一级服务整体/TUN 接入失效回退直连；代理业务整体沿实施时 Omnia dev 迁移，模板、规则、通知等内部能力保持原样 | 2026-12-11 确认 |
| D57 | PRO 需求方向完成收敛；扩展服务遵循成熟组件原样复用、独立生命周期、必要适配和统一UI原则，开始 EXT-01 Sub-Store 细化 | 2026-12-11 确认 |
| D58 | 确认 Sub-Store 与 PaoPaoDNS 使用 Docker 部署，Debian 提供 Docker 公共能力；cloudflared 轻量管理及旧架构重连异常纳入 EXT-02 待验证 | 2026-12-11 确认方向 ；强制容器部署由D60替代 |
| D59 | 按推荐确认 EXT-01 Sub-Store、EXT-02 cloudflared 及 Docker 公共能力方向；Docker 实施细节后续讨论，继续 EXT-03 DDNS | 2026-12-11 确认 |
| D60 | 修订容器部署约束：Docker/Compose 保留为可选公共能力；原生或容器按各组件稳定性、官方支持及维护成本选择，不强制容器化 | 2026-12-11 确认方向 |
| D61 | EXT-03 按推荐确认；Docker 与原生均可按组件便利性、稳定性及维护成本选择，具体实现后议；EXT-04/05 保持既有预留状态，EXT 完成方向收敛，进入诊断工具 | 2026-12-11 确认 |
| D62 | DIA-01~09 诊断工具按推荐确认，完成需求收敛；进入 MON 监控中心 | 2026-12-11 确认 |
| D63 | MON-01~05 按推荐方案确认（实时刷新5秒、历史统计30天可调），完成监控中心收敛，进入 LOG 日志告警 | 2026-12-11 确认 |
| D64 | LOG-01~06 整体按推荐确认，站内/Telegram/SMTP、日志30天及容量候选、组件通知独立；进入 OVW 系统概览 | 2026-12-11 确认 |
| D65 | OVW-01~09 按推荐方案确认，进入 SYS 系统管理，逐项收敛关键维护需求 | 2026-12-11 确认 |
| D66 | SYS-01 按推荐方案确认，继续 SYS-02 硬件及系统环境 | 2026-12-11 确认 |
| D67 | SYS-02 按推荐确认，进入 SYS-03 组件管理中心 | 2026-12-11 确认 |
| D68 | SYS-03 按推荐确认，继续 SYS-04 Docker 公共运行环境；继承D60灵活部署原则 | 2026-12-11 确认 |
| D69 | SYS-04 按推荐确认；Docker/Compose 定位为系统公共基础平台能力，按需安装启用，不作为基础路由运行依赖；进入 SYS-05 | 2026-12-11 确认 |
| D70 | SYS-05 按推荐方案确认；Debian 固定已验证 Stable 发行代号，独立软件源及出站，默认手动更新，不自动跨发行版升级或重启；进入 SYS-06 | 2026-12-11 确认 |
| D71 | SYS-06 按推荐方案确认；产品独立升级、默认手动执行、配置迁移及一致性恢复点、非网络功能升级保持转发；进入 SYS-07 | 2026-12-11 确认 |
| D72 | SYS-07 主体按推荐确认；初装即具备稳定普通路由及PPPoE能力，高级功能按需配置；WAN默认DHCP为本轮推荐，IMG优先评估、ISO作为补充候选，最终镜像形式及默认WAN细节待确认 | 2026-12-11 部分确认 ；镜像及WAN默认由D73确认 |
| D73 | SYS-07 修订方案确认；ISO优先交付、IMG备选，默认WAN为DHCP，支持PPPoE及静态IP，基础路由随系统安装；进入SYS-08 | 2026-12-11 确认 |
| D74 | SYS-08 除独立组件备份归属外按推荐确认；组件备份优先留在各业务模块，系统是否协调全量备份待确认 | 2026-12-11 部分确认 ；备份归属由D75确认 |
| D75 | SYS-08 全部确认；组件独立备份恢复、系统默认仅自身配置、完整迁移按需协调；业务独立/公共能力复用/系统按需协调作为整体架构原则；进入SYS-09 | 2026-12-11 确认 |
| D76 | SYS-09 按推荐确认；固定角色、默认LAN1 HTTPS、SSH及WAN管理默认关闭、独立组件认证、管理变更确认回退及本地恢复；进入SYS-10 | 2026-12-11 确认 |
| D77 | SYS-10 按推荐确认；公共调度与组件原生任务独立、唯一任务所有者、互斥及有限重试、按性质补跑、定时重启默认关闭；进入SYS-11 | 2026-12-11 确认 |
| D78 | SYS-11 按推荐确认；最小故障范围恢复、基础路由应急模式、本地离线救援、分范围重置、ISO灾难恢复；12个一级模块完成逐项需求收敛，整体仍未冻结，下一阶段全量交叉审查 | 2026-12-11 确认 |
| D79 | 六项REV核心边界确认，见§70 | 已确认 |
| D80 | 外部报告推荐方向及DNS双级协作确认，见§72 | 已确认 |

## 70. REV 第一批关键产品边界收敛（D79，六项已确认）

本轮提交明确的产品行为选择，不重开已确认D56及组件独立原则，不把审查建议自动标记为确认。2026-12-11 用户确认以下全部六项，记为 D79；技术验证另行安排。

| 编号 | 推荐产品决策 | 验收边界 |
|---|---|---|
| R03 | 保持D56：仅整体服务/TUN接入不能交付时，对受影响地址族及一级接入流量自动原生直连；Omnia内部拒绝仅在其处理范围内有效，不复制或自动同步到Debian，必须始终执行的限制由SEC明确配置；回退显示二级规则不生效。独立组件显式代理不降级，严格WAN及ACL继续有效。 | 全节点不通仍送TUN；IPv6接入失效不撤销IPv4；整体故障仅恢复授权原生联网，不保证目标可达；人工暂停不被恢复覆盖。 |
| R04 | 普通系统默认DNS采用可选后端前提供明确授权、独立可用的基础备用，支持自动恢复主用；严格专网/代理/加密请求仅使用符合约束的备用，无则明确失败。默认本地记录独立，启动解析不依赖自身代理。Omnia内部DNS不接管。 | 停止PaoPaoDNS仍可通过授权备用解析一般域名；专网不外泄、显式代理不降级、TLS不降级明文；系统和代理DNS无循环。 |
| R07 | 基础防护和管理授权为不可普通规则绕过的门禁；自定义ACL同方向首条匹配，端口映射仅在受限授权且无适用拒绝时放行。快捷禁止使用同一可见规则表，若被前置允许遮蔽，提示并明确调整到可生效位置，禁止隐藏规则；显式撤销限制适用新旧连接。 | 端口映射不能公开未授权管理服务；允许规则不遮蔽已确认快捷禁止；取消快捷规则不移除其他ACL；正常已建立回程仍按既定安全及WAN路径。 |
| R08 | 安全及实际本地/明确专网路径保护优先；自定义路径首条匹配；国内库默认分类；实际出站WAN策略独立首条匹配。普通公网静态路由不暗中绕过一级分流；高级手动默认路由与POL默认冲突时拒绝并提示，不允许两个默认控制者。首次无有效国内库不启用该族双级分流（普通路由），有可信快照可用；显式域名无法可靠判定则不命中域名规则，继续适用其他规则，不自动新增直连。 | 明确专网/光猫不被TUN抢占；共享IP歧义不意外强制直连；缺库与空库不同；二级实际连接遵循其合法WAN及防回环。 |
| R09 | SYS-09权限约束所有操作和实际服务入口，普通管理员不通过ACL/端口映射、容器配置、原生UI、备份导出等间接取得超管权；无法可靠隔离权限的组件原生管理入口默认仅超管，组件认证仍独立。抓包及敏感导出明确授权。 | 直接调用管理操作、直访组件端口及绕过导航均不得越权；只读用户不得获得凭证；不能通过普通规则变更暴露管理服务。 |
| R11 | 统一候选→校验→保存恢复点→试应用→验证→确认有效配置的语义；管理风险仍按SYS-09默认120秒确认回退。系统时间不可信时，安全限制不得因错误时钟自动解除，维持最后可靠安全状态；没有可信历史时对受影响的定时公网权限采用保守限制、保留必要管理/基础服务，提示时间异常，恢复后重新计算；不全局阻断。应急模式保留ACL/严格WAN，无可信基础配置仅本地隔离救援。 | 断电/配置中断/失联不静默清空安全规则；时钟错误不误解除限制，恢复后不无限延长；人工暂停不被覆盖；管理及基础联网在可用条件下优先恢复。 |

六项已经确认；用户要求先对比上传的独立审查报告，确认差异后才重新进入全量交叉审查。

更新流程：读取最新文件 → 按本轮讨论修改对应章节 → 追加决策日志及待验证项 → 更新版本 → 保存同一文件的新修订 → 回复本轮变化与未决项。未经用户确认的建议不得标为已确认。

## 72. D80 审查对比确认及现行架构澄清（2026-12-11）

用户确认 §71 其余推荐方向，要求重点完善文档、消除矛盾和缺漏，而非持续扩张设计。以下是现行规范补充，优先于早期候选；仍未冻结，不选择后端，不写代码。

### 72.1 DNS 与双级流量处理（E01）
- LAN 正常域名访问：终端向 Debian 系统 DNS 查询（可选择 PaoPaoDNS 或其他上游），返回真实 A/AAAA；终端据此发起实际连接。缓存、直接 IP 或客户端自用 DNS 等情形不一定经过该查询。
- Debian 对实际连接先执行安全、本地/专网保护、自定义路径，再按国内 IPv4/IPv6 库一级 IP 分流。国内默认原生直连；其他公网默认交 sing-box TUN。线路选择与处理路径独立。
- Omnia 对收到的流量依据自身 Profile 识别域名并做二级直连/代理/拒绝；仅在内部规则、域名恢复、出站解析等确有需要时使用其内部 DNS，不保证每条连接二次解析，也不保证再解析能修复一级误判。若已知国内 IP 被污染或共享地址误分类，流量可能未进入 TUN，故系统可信解析及例外规则十分重要。
- Debian DNS 与 Omnia 内部 DNS 独立；Omnia 可引用 PaoPaoDNS 等服务端点。优先核查现有 Omnia dev 的域名识别及解析行为；嗅探、解析关联、选择性 DNS 接入、Fake-IP 兼容均为验证候选，不默认全 LAN DNS 交 Omnia，不擅改模板。一级无法判断域名时按 D79 继续匹配 IP/其他条件。
- 验收：真实双栈解析及缓存/直接IP、国内直连不进 TUN、国外流量按原 Profile、可信解析及共享IP/ECH/旁路限制、内部 DNS 无循环、节点和二级直连外层连接不重复进 TUN。

### 72.2 对比确认及保留验证项
- E02：明确代理出站须实际使用代理而非仅交 TUN；Omnia 声明受限入口及可引用出站能力，不修改其业务策略。不可用不降级。
- E03：实施启动锁定 dev 提交，生成迁移覆盖清单，核验原生节点转换及脚本兼容；不预选语言。E04：保留全部已确认基础能力，不以分期取消多 LAN；首版范围与量化指标单列，目标硬件及实际数值未定。
- E10：不新增逐规则故障阻断；D56/D79 维持，UI 明示整体回退可能真实出口暴露及二级规则失效。E11：提示未接管地址族，不自动联动关闭 IPv6。E12/E13：源设备条件仅原生路径保证，IPv6 任意 WAN 与源前缀匹配待验证；不默认引入 NAT66。E14/E15：按 D79 优先级及 §72.3 状态表。
- E16：未安装或未配置代理时，依赖更新检查显示待配置，不重复告警、不静默直连；已配置后实际失败正常告警。E17：通知渠道独立出站及测试，站内默认，外部不保证可达；独立渠道可选，Omnia 原通知不改。E18：初始化可跳过备份密钥，首页显示自动备份未启用。E19：支持可信初始 IP 库快照，推荐 ISO 内置，来源/许可/校验/有效期待验证，无有效库普通路由。E20：独立时间获取与解析启动验收，不静默关闭 DNSSEC。E21：禁网覆盖可转发公网的本机/容器代理入口，不禁止所有 LAN 服务。E22：基础连接观测归 MON，高级流表导出预留。
- E30–43：以最新决策为准，旧章保留历史；正式产品名称未定；PRO-07～10 随 Omnia 迁移；爱快来源计数及字段仍待核对，未宣称核验全部。
- R10/R12/R18/R19 保留配置单一所有权与引用、外部修改检测、MTU/PMTU/MSS与重叠地址、统计去重与未知状态、桥环路和必要组播等验证任务，不新增企业级功能。
- 四项未决（DDNS 跟随主线路、cloudflared 本地模式、自动安全更新、外部IP地理查询）不擅自扩入首版；SEC-06 拒绝域名响应以 DNS-06 REFUSED 为准。

### 72.3 现行统一路径与状态
| 场景 | 一级路径 | 恢复及边界 |
|---|---|---|
| 双级关闭 | 普通路由，自定义路径规则暂停保存 | 人工启用，Omnia 可独立运行 |
| Omnia 未安装 | 普通路由 | 无强制依赖；显式代理待配置 |
| 整体服务/TUN不可交付（含停用） | 已启用分流时受影响地址族自动直连 | 就绪后恢复已启用接入，不覆盖人工暂停 |
| Omnia 节点全部不可用 | 仍交 TUN | 按原 Profile，不新增自动切换或直连 |
| 应急直连 | 授权范围及有效期内原生路径 | 到期恢复，保留 ACL/严格 WAN |
| 应急模式 | 最近有效基础配置，必要时本地隔离维护 | 不自动出厂，不取消安全规则 |
| 组件显式代理失效 | 不自动直连 | 等待或失败并报告，独立于终端回退 |

实际路由优先级：基础安全/管理授权与适用方向 ACL → 本地及明确专网路径 → 自定义路径首条 → 有效国内库默认分类（无库则该族普通路由）→ 实际出站 WAN 策略首条、严格指定及授权备用；入站回程和连接状态保护贯穿始终。普通公网静态路由不隐式绕过 POL；手动默认路由冲突拒绝。Omnia 内部规则保持独立。

### 72.4 现行菜单及规格索引
| 一级 | 有效需求来源 | 状态 |
|---|---|---|
| NET | A01/NET-01 §3；NET-02～08 §9–16 | 已确认，默认管理10.10.10.1，DHCP池.100–199 |
| OBJ | OBJ-01～08 §17–18 | 已确认，IP库每周更新保留3版 |
| POL | POL-01～06 §20–26、D56/D79/D80 | 已确认，双栈及线路验证 |
| SEC | SEC-01～07 §27–33、D79/D80 | 已确认 |
| DNS | DNS-01～07 §34–40、§72.1 | 已确认，系统和代理DNS独立 |
| PRO | PRO-01～10 §41–46、48、§72 | 迁移方向已确认，实施时锁定dev |
| EXT | EXT-01～03 §49–52；远程组网、简单流控预留 | 已确认 |
| DIA | §53 | 已确认 |
| MON | §54、§72.2 | 已确认 |
| LOG | §55 | 已确认 |
| OVW | §56 | 已确认 |
| SYS | SYS-01～11 §57–67 | 已确认，ISO优先、组件独立备份及更新 |
历史 §2、4、6、19、25、41、49、57 候选/地图不得覆盖后续确认。D25/D49/D55仅冲突的故障条款由D56替代；D58部署方式以D60为准；SYS-08默认仅系统自身及平台元数据，完整迁移按需收集组件独立制品。所有待验证项不等于新增功能承诺。

下一阶段只核对现行需求、来源及验收缺口，不重复确认已经收敛的功能。首版分期、数值指标、Omnia实际兼容、官方逐字段来源及真实环境验证仍未完成。

## UI 设计决策
| ID | 日期 | 决策 | 状态 |
|---|---|---|---|
| UI-D01 | 2026-12-11 | UI-01浅色冷灰蓝专业风格、适中紧凑、固定可折叠左侧导航、十二模块视觉分组、按复杂度使用弹窗/抽屉/独立页、文字+颜色+图标区分实际状态；其余按推荐；详见UI_SPECIFICATION.md v0.2 §1–8。 | 已确认，具体尺寸待原型验证 |
| UI-D02 | 2026-12-11 | UI-02整体管理框架按推荐确认：固定外壳、12模块视觉分组、导航与返回保留、六类页面模板、独立实际状态及管理风险回退；详见UI_SPECIFICATION.md v0.3 §9。 | 已确认，尺寸及交互细节待原型验证 |
| UI-D03 | 2026-12-11 | NET-01按推荐确认：物理/逻辑接口双页签、编辑抽屉、能力感知高级设置、独立定位、业务归属及重绑、管理保护；详见UI_SPECIFICATION.md §10。文档每轮归档，最终统一打包下载。 | 已确认 |
| UI-D04 | 2026-12-11 | NET-02按推荐确认：WAN列表、独立新增编辑页、默认DHCP、三种接入、物理/VLAN绑定、高级自动、逐WAN光猫访问、IPv6及策略归属独立；详见UI_SPECIFICATION.md §11。 | 已确认 |
| UI-D05 | 2026-12-11 | NET-03按推荐确认：默认单LAN桥接、多独立LAN及扩展IP、独立编辑、手动绑定及定位、网桥高级默认自动、默认管理10.10.10.1、跨LAN隔离及配置归属、管理回退；详见UI_SPECIFICATION.md §12。 | 已确认 |
| UI-D06 | 2026-12-11 | NET-04按推荐确认：外网/内网双页签及全局/逐接口开关、自动或静态、PD与前缀分配、RA/SLAAC/RDNSS默认、可选DHCPv6/ULA、动态前缀跟踪、多WAN/DNS/安全独立、原生IPv6及故障独立；详见UI_SPECIFICATION.md §13。 | 已确认 |
| UI-D07 | 2026-12-11 | NET-05按推荐确认：四页签、逐LAN地址池、池内外静态绑定及自动保留、动态转静态、租约/在线区分、名单默认不限、Option、引用及统一备份；详见UI_SPECIFICATION.md §14。 | 已确认 |
| UI-D08 | 2026-12-11 | NET-06按推荐确认：VLAN列表及端口成员双页签、默认无额外VLAN、物理/网桥父口、VID、矩阵、Tagged/Untagged/PVID、Access/Trunk预设与自定义、独立业务归属、管理回退；详见UI_SPECIFICATION.md §15。 | 已确认 |
| UI-D09 | 2026-12-11 | NET-07按推荐确认：双栈统一列表、下一跳/直连、metric及合法重叠、默认路由冲突保护、私网专网保护、公网例外归POL、配置/安装/可达分离、批量预检及管理回退；详见UI_SPECIFICATION.md §16。 | 已确认 |
| UI-D10 | 2026-12-11 | NET-08按推荐确认：双栈、简洁/高级、实际路由及规则只读、来源及归属跳转、路径查询与完整诊断区分、刷新及脱敏快照；详见UI_SPECIFICATION.md §17。UI-03A八页全部确认，进入UI-03B。 | 已确认 |
| UI-D11 | 2026-12-11 | UI-03B公共规范按推荐确认：八菜单、统一列表编辑模板、稳定引用、普通组无启停、批量校验、引用影响及删除保护、空组非任意、允许交叠、嵌套预留、IP库独立、统一备份；详见UI_SPECIFICATION.md §18。 | 已确认 |
| UI-D12 | 2026-12-11 | OBJ-01按推荐确认：终端档案/设备组双页签、手动/观测添加、双栈及历史、身份冲突不盲合、名称共享、监控/DHCP/安全归属、稳定引用及删除保护；详见UI_SPECIFICATION.md §19。 | 已确认 |
| UI-D13 | 2026-12-11 | OBJ-02～07按推荐确认：双栈IP组、MAC/设备引用、精确/后缀/子域通配（根域不含于通配）、TCP/UDP端口组、标准IP协议、时间组半开区间/跨午夜及日期边界；公共模板及校验，正则/DPI等沿既定范围；详见UI_SPECIFICATION.md §20。 | 已确认 |
| UI-D14 | 2026-12-11 | OBJ-08按推荐确认：四页签、双栈状态、独立来源出站、候选主来源待验证、交叉核验不混合、每周更新、三份有效版本、校验及回滚、缺库普通路由、自定义库及查询；详见UI_SPECIFICATION.md §21。UI-03B八页全部确认，进入UI-03C。 | 已确认 |
| UI-D15 | 2026-12-11 | POL-01按推荐确认：总开关及双栈独立接管、国内直连/其他公网交TUN、例外归POL-04、库及WAN引用、缺库普通路由、整体接入故障回退及节点故障不回退、统计与诊断分离；详见UI_SPECIFICATION.md §22。 | 已确认 |
| UI-D16 | 2026-12-11 | POL-02按推荐确认：线路概览与主备/健康检测/切换记录、默认单WAN、普通统一及高级双栈覆盖、有序备用、逐族健康检测、10秒/连续失败及恢复3次/60秒回切等待、自动回切默认开启、手动切换及暂停、IPv6前缀约束、严格规则及ACL保留；详见UI_SPECIFICATION.md §23。 | 已确认，实际探测判定及技术细节待验证 |
| UI-D17 | 2026-12-12 | POL-03按推荐确认：统一列表、宽抽屉及复杂独立页、双栈默认及单族规则、稳定对象引用、首条匹配及独立排序、固定默认兜底、三种故障策略、复用POL-02健康、实际WAN与TUN路径及Omnia独立、诊断日志复用；详见UI_SPECIFICATION.md §24。 | 已确认，域名/IPv6及实际出站待验证 |
| UI-D18 | 2026-12-12 | POL-04按推荐确认：独立规则列表与POL-03公共模板、三动作显式选择、继承默认终止匹配、双栈及首条匹配、固定兜底、域名识别待验证、总开关统一POL-01、暂停保留配置、D56/D79整体接入回退不扩展节点故障、WAN/ACL/组件及Omnia独立；详见UI_SPECIFICATION.md §25。 | 已确认 |
| UI-D19 | 2026-12-12 | POL-05按推荐确认：系统/组件/Omnia三页签、运行及安装更新独立、默认直连与明确代理不降级、基础控制保护、共享配置、原生及Docker统一体验、首次显式直连或离线、WAN及Omnia外层防回环、独立测试、cloudflared重连验收；详见UI_SPECIFICATION.md §26。 | 已确认，隔离及协议能力待验证 |
| UI-D20 | 2026-12-12 | POL-06按推荐确认：运行概览/路径诊断/连接追踪/故障处理四页签、推演与观测及主动测试区分、汇总默认及限时追踪、分层故障诊断、D56/D79回退边界、指定范围及有效期应急、恢复不覆盖人工暂停、ACL/严格WAN/组件独立、日志监控诊断复用；详见UI_SPECIFICATION.md §27。UI-03C六页全部确认，进入UI-03D。 | 已确认 |
| UI-D21 | 2026-12-12 | UI-03D公共规范按推荐确认：七菜单及三类模板、统一ACL与DNS关联、系统/自建/快捷/业务规则来源、对象与适用顺序、双栈默认保护、NAT非授权、高风险预检及120秒管理回退、临时限制/即时拒绝、默认汇总日志、预留不展示、基础安全独立；详见UI_SPECIFICATION.md §28。 | 已确认 |
| UI-D22 | 2026-12-12 | SEC-01按推荐确认：单页五区、双栈实际状态、受保护区域默认及必要协议、LAN1及10.10.10.1默认管理、LAN/设备授权与SYS-09共享、公网管理默认拒绝、例外归SEC-02/04、汇总及限速日志、120秒管理回退、底座独立；详见UI_SPECIFICATION.md §29。 | 已确认 |
| UI-D23 | 2026-12-12 | SEC-02按推荐确认：统一列表按方向筛选、宽抽屉及复杂独立页、双栈默认、首条匹配与独立排序、DROP/高级REJECT、匹配新旧连接即时拒绝、SEC-06/07共享ACL及SEC-04关联授权、DNS域名限制独立、默认汇总限速日志、管理回退；详见UI_SPECIFICATION.md §30。 | 已确认，执行顺序及连接撤销待验证 |
| UI-D24 | 2026-12-12 | SEC-03按推荐确认：基础/自定义源NAT/运行状态三页签、IPv4自动及按WAN/LAN范围高级调整、自定义三动作及首条匹配、实际WAN关联、IPv6原生、DNAT/回流归SEC-04、连接映射及CGNAT风险提示、Omnia/Docker独立及管理回退；详见UI_SPECIFICATION.md §31。 | 已确认，实际转换及回程待验证 |
| UI-D25 | 2026-12-12 | SEC-04确认：双栈独立分页、明确WAN及动态外部地址/稳定IPv6、来源不限风险提示、逐规则回流默认关闭、ACL授权生命周期及回程防TUN、DDNS/隧道独立、冲突及真实公网诊断、DMZ/UPnP预留；详见UI_SPECIFICATION.md §32。后续完整设计入文档，聊天仅摘要及实质待确认事项。 | 已确认 |
| UI-D26 | 2026-12-12 | SEC-05按推荐确认：ARP/NDP独立页签、动态邻居及静态绑定、DHCP租约与安全绑定分离、IPv4安全绑定默认关闭、IPv6强绑定及高级二层预留、异常仅告警、指定动态诊断/管理保护；详见UI_SPECIFICATION.md §33。 | 已确认 |
| UI-D27 | 2026-12-12 | SEC-06/07按推荐确认：四类访问限制入口、共享ACL及DNS、双栈公网禁网/名单默认关闭/有效期与恢复、轻量高级安全三页签、连接默认监控、人工封禁统一ACL、异常仅告警、IDS/IPS等预留、日志及诊断复用；详见UI_SPECIFICATION.md §34–35。UI-03D全部完成。 | 已确认 |
| UI-D28 | 2026-12-12 | UI-03E公共规范及DNS-01～07按推荐确认：独立系统基础DNS/可选自建后端/Omnia内部DNS分离，七页设计、服务端点引用及主备、LAN解析策略/本地记录/安全共享/诊断、独立出站和故障隔离；详见UI_SPECIFICATION.md §36–43。UI-03E完成。 | 已确认，实际服务能力待验证 |
| UI-D29 | 2026-12-12 | UI-03F整体按推荐确认：Omnia实施时锁定dev迁移覆盖，保留原业务/配置/任务/通知及TUN控制，Debian负责一级接入、WAN、安全及整体TUN失效直连回退，内部节点故障遵原策略不新增降级；统一入口、独立生命周期及备份、DNS引用、防回环验收；详见UI_SPECIFICATION.md §44–52。UI-03F完成。 | 已确认，实际dev字段、迁移与网络协作能力待验证 |
| UI-D30 | 2026-12-12 | UI-03G整体按推荐确认：EXT-01 Sub-Store/02 cloudflared/03 DDNS按需独立安装及生命周期，默认运行直连/安装更新代理且分别可改及指定WAN，原生业务复用、独立备份与权限；cloudflared在Omnia不停机条件下升级重连、DDNS真实WAN地址检测与API出站隔离；原生或Docker待验证，EXT-04/05预留；详见UI_SPECIFICATION.md §53–57。UI-03G完成。 | 已确认，部署和实际组件能力待验证 |
| UI-D31 | 2026-12-12 | UI-03H整体按推荐确认：DIA-01～09统一真实路径及本机/推演/转发证据口径，默认原生直连、指定WAN及代理按支持能力；DNS和IP查询复用既有能力、抓包限时限量及敏感保护、测速手动、体检只读、WOL限定LAN、子网离线计算，诊断不改变配置或阻塞转发；详见UI_SPECIFICATION.md §58–68。UI-03H完成。 | 已确认，实际工具/路径及限额待验证 |
| UI-D32 | 2026-12-12 | UI-03I整体按推荐确认：MON-01～05只读监控、默认5秒刷新可调暂停、历史30天可调，1小时/24小时/7日/30日窗口；物理WAN/终端逻辑/TUN及外层统计分层不重复计量，双栈及未知独立、计数重置与观测边界明确、OVW与各模块共享数据、无长期访问历史、告警归LOG、Omnia原面板保留；详见UI_SPECIFICATION.md §69–75。UI-03I完成。 | 已确认，实际采集及性能待验证 |
| UI-D33 | 2026-12-12 | UI-03J整体按推荐确认：LOG-01～06统一事件/日志权限及脱敏，30天可调留存和时间容量双限、256MB候选、详细诊断30分钟，告警确认/静音/恢复独立、防抖去重，默认站内、Telegram及SMTP按需并独立出站与有限重试，保留Omnia及其他组件原通知、告警不改网络配置；详见UI_SPECIFICATION.md §76–83。UI-03J完成。 | 已确认，日志容量、实现及外部渠道能力待验证 |
| UI-D34 | 2026-12-12 | UI-03K整体按推荐确认：OVW-01～09为统一登录首页，首屏基础联网/关键告警/网口及WAN优先，原创物理网口可视化、双栈状态、MON/LOG及各模块数据共享、默认5秒刷新、无组件正常、一级回退及实际服务/维护状态明确，仅汇总与授权跳转、无直接高风险操作；详见UI_SPECIFICATION.md §84–88。UI-03K完成。 | 已确认，具体原型布局及真实指标待验证 |
| UI-D35 | 2026-12-12 | UI-03L SYS-01～11整体按推荐方案确认：设备/时间、硬件/来电、可选组件和Docker、Debian与产品升级分离、离线ISO安装及默认WAN DHCP、独立组件备份与加密系统备份、固定角色与管理120秒回退、任务、应急及本地救援；详见UI_SPECIFICATION.md §89–101。UI-03全部十二模块完成。 | 已确认，实际能力待技术验证 |
| UI-D36 | 2026-12-12 | UI-REV文档级交叉审查，按V0.75、D01–D80及AT01–12完成十二模块、91编号对应核对（含OVW区域、PRO迁移编号、EXT预留）；直接修正已明确依据的事务恢复点、定位与DHCP操作、时间安全、无有效库族接管、SEC持久限制、代理依赖待配置、快捷ACL遮蔽、DNS授权备用、流表导出边界、安装备份/快照及原生入口权限。详见UI_SPECIFICATION.md v0.36 §102–105。未改变产品基线、无新实质性未决需求，保留实际dev迁移、原型及技术验证。 | 已记录审查修正（既有决策依据；非新增用户确认，未执行测试） |
| UI-D37 | 2026-12-12 | 用户确认Omnia纳入统一视觉、用户可见术语及全局交互，不沿用独立OpenWrt/LuCI皮肤；产品统一称代理服务，区分Omnia项目、sing-box核心、TUN接入、一级分流及业务健康。原业务与dev迁移契约保持，原型先行。详见UI_SPECIFICATION.md §106。 | 已确认统一原则；UI-P01视觉初稿待确认 |
| UI-D38 | 2026-12-12 | 用户确认UI-P01大体无调整，参考爱快4.0专业网络管理体验，保持原创冷灰蓝全局视觉及统一代理术语。进入基础网络原型深化，P02为新增示例页面非产品决策；详见UI_SPECIFICATION.md §107。 | 全局视觉已确认；原型实机及业务验收未执行 |
| UI-D39 | 2026-12-12 | 用户同意集中深化余下模块、不逐页重复确认。依据V0.75及UI v0.38完成P03累计77个现行导航页面示例（新增63），保持统一风格、代理术语、业务独立与预留边界；完成模拟生成交叉审查。详见UI_SPECIFICATION.md §108及UI-P03_REVIEW.md。 | 用户同意集中设计；原型静态审查已记录，真实浏览器及业务验收待执行 |

## 系统架构设计决策（ARCH）
架构编号独立于产品D01–D80及UI-D01–39；未确认的架构建议不得视作冻结或选型。
| ID | 日期 | 设计/决策 | 状态 |
|---|---|---|---|
| ARCH-D01 | 2026-12-12 | 用户确认ARCH-01总体架构；基于V0.75/UI v0.39采用总体架构推荐，包含模块化管理核心、独立关键网络控制/恢复、可选组件生命周期、单一配置所有权、受控协作契约；沿D54/D56/D60/D75/D79/D80，不改变需求。详见ARCHITECTURE.md v0.01 §1–10。 | 已确认总体架构；尚未选型、实现或实测 |
| ARCH-D02 | 2026-12-12 | 用户确认ARCH-02基础网络控制域设计：统一仲裁及责任划分、三层接口身份、接入与出口分权、地址分配及双栈/安全/规则协作、配置与动态事实分离、自治启动恢复与对外契约；详见ARCHITECTURE.md v0.02 §11，A02-1～6。保留D01–D80及ARCH-D01，不冻结具体工具/进程/实现。 | 已确认A02-1～6；未选型、实现或实测 |
| ARCH-D03 | 2026-12-12 | 用户确认ARCH-03架构设计：一级/二级/真实WAN独立决策、受控交付身份及防回环、逐族接入与退出状态、真实外层WAN及IPv6、运行/安装更新独立出站、系统与Omnia独立DNS/受限引用、观测及联合故障PoC；详见ARCHITECTURE.md v0.03 §12，A03-1～7及AV03-01～11。沿D54/D56/D79/D80，不新增Omnia业务、故障策略或产品功能。 | 已确认A03-1～7；未选型、实现或实测 |
| ARCH-D04（设计记录） | 2026-12-12 | 用户确认ARCH-03并继续ARCH-04，表示常规设计无需特别确认。依D54/D75/D79/D80、SYS-07～11、UI及ARCH-D01～03完成分域配置/引用、候选有效实际状态与恢复点、事务及默认120秒独立管理回退、并发/动态事件、固定角色与特权边界、安全数据及本地救援；详见ARCHITECTURE.md v0.04 §13，A04-1～7/AV04-01～11。无新增需求及单独待确认事项；常规设计纳入ARCH-REV统一复审。 | 设计已记录；非逐项新增用户确认，未选型、实现或实测 |
| ARCH-D05（设计记录） | 2026-12-12 | 用户继续ARCH-05；依据D54/D56/D57/D60/D75/D79/D80、SYS03～10及ARCH-01～04完成有限组件目录和专属适配、独立状态及生命周期、程序/数据版本及可信升级回退、原生或可选Docker、五组件协作、Omnia实施锁定dev及迁移覆盖矩阵、独立数据和备份/恢复、任务/健康/权限。详见ARCHITECTURE.md v0.05 §14，A05-1～7/AV05-01～12。未新增产品需求，保留未决及实际技术验证，纳入ARCH-REV统一核对。 | 设计已记录；非逐项新增用户确认，未选型、实现或实测 |
| ARCH-D06（设计记录） | 2026-12-12 | 用户要求继续ARCH-06及全量架构交叉审查；完成离线安装和安全初始化、独立启动/来电/时间恢复、资源预算、统一观测、诊断/日志/告警/任务及系统维护分级恢复。详见ARCHITECTURE.md §15 A06-1～6、AV06-01～11。沿V0.75及前述架构，不增需求或冻结数值。 | 设计已记录，纳入ARCH-REV；未选型、实现或实测 |
| ARCH-D07（审查记录） | 2026-12-12 | 按用户要求完成ARCH-REV文档级审查，核对V0.75、UI v0.39、D01～80/UI-D01～39、12模块91编号/77原型页面、AT01～12/TV01～12及ARCH-01～06；修正公网就绪与基础控制区别、人工停止/关闭自启、旧组件版本及数据恢复点，补充持久提交不确定性、运维/安装边界和跨阶段组合风险，建立后续G0～G5选型与验证依赖。详见ARCHITECTURE.md v0.07 §16。未改产品/UI基线，无新增实质性待确认需求，不冻结技术、发布范围或SLA。 | 文档交叉审查完成；未执行PoC/真实网络及UI验收 |

## 技术选型记录（TECH）
与产品/架构决策分开编号，候选、实测及正式采纳分别记录，不把技术建议当成用户新增需求。
| ID | 日期 | 设计/候选 | 状态 |
|---|---|---|---|
| TECH-D01（候选记录） | 2026-12-12 | 用户同意继续总体架构后的技术选型。按ARCH §16.6 G0预备/G1完成基础网络候选比较：Debian 13 amd64实验基线（实际包及生产版本待锁定），优先验证systemd-networkd+pppd、iproute2/nftables、dnsmasq基础DHCP/DNS候选，NetworkManager重要备选，参考ifupdown2/OpenWrt/VyOS；IPv6 PD/RA、唯一网络资源所有者、基础自治与独立管理恢复为硬门槛。DNS最终组合、实际Omnia dev、硬件指标及版本待验证，T01-01～12均未执行。详见TECHNICAL_SELECTION.md v0.01。 | 候选建议，非正式采纳；未安装、实测或编写业务代码 |
| TECH-D02（候选记录） | 2026-12-12 | 用户确认TECH-01候选推荐并继续。完成TECH-02/G2文档级官方能力核查与比较：优先验证原生独立network namespace/veth，保留同网络空间受控TUN+PBR备选，比较VRF/Docker/VM；nftables+iproute2为数据面候选，明确auto_redirect与mark冲突、逐族门控、真实外层WAN、IPv6单PD合法源/no默认NAT66、ACL及相关旧连接、TUN实际失效和节点失败区别。Omnia业务及Profile所有权不变，A/B按同一验收门槛；T02-01～13未执行，详见TECHNICAL_SELECTION.md v0.02 §8。 | TECH-01候选方向已确认；TECH-02为建议，未冻结拓扑、测试或编写代码 |
| TECH-D03（候选记录） | 2026-12-12 | 用户继续TECH-03；TECH-02候选方向确认。完成G3 DNS入口/授权备用、Omnia域名识别与独立DNS、原生/容器身份、显式代理与共享下载器、Docker规则隔离、cloudflared升级重连及DDNS真实地址候选设计。详见TECHNICAL_SELECTION.md v0.03 §9，T03-01～12未执行。 | 候选建议，未冻结部署、未实测或编写业务代码 |
| TECH-D04（候选记录） | 2026-12-12 | 用户继续TECH-04。核对上一轮V0.03副本与原文历史后将TECH-03合并回主文档。完成G4候选：Go/net/http、Vue3/TypeScript/Vite/Element Plus、SQLite/database/sql、REST/OpenAPI、UDS/systemd；模块化管理单体与独立基础控制/恢复边界、最小权限和固定动作、意图/实际/恢复独立、跨资源可验证事务及120秒保护、AI接力和测试治理。详见TECHNICAL_SELECTION.md v0.04 §10，T04-01～14未执行。 | 候选推荐，未冻结具体版本、进程划分或驱动；未实测及编写业务代码 |
| TECH-D05（候选记录） | 2026-12-12 | 用户确认TECH-04推荐并继续。完成G5技术候选：标准Debian开发/DEB与Debian Installer定制完整离线ISO、systemd监督及独立恢复、APT与产品/组件/Docker独立版本、可信制品及旧程序/数据匹配恢复、age加密候选及D75备份分权、chrony/定时任务、journald及有界观测诊断；明确人工授权、无组件自治、真实设备与长稳准入。详见TECHNICAL_SELECTION.md v0.05 §11，T05-01～15未执行。 | TECH-04推荐方向已确认；TECH-05候选待交叉审查及PoC，未锁定版本或编写业务代码 |
| TECH-D06（审查记录） | 2026-12-12 | 用户要求TECH-REV；依V0.75/UI v0.39/ARCH v0.07完成TECH-01～05全量文档级交叉审查，核对12模块91编号/77导航、66专项（12+13+12+14+15）、AT01～12/TV01～12；补足TR01～15风险与PoC证据（尤其完整DNS策略入口/缓存隔离、独立namespace IPv6合法源、Docker共享下载与ACL、跨资源独立恢复），明确G0～G5依赖/主验收分配及准入。详见TECHNICAL_SELECTION.md v0.06 §12。保持既有产品/UI/架构与历史，未扩大功能或冻结技术。 | 文档级选型审查完成；66项均未执行；待PoC-00环境和基线、实际版本/硬件及后续实测 |

## 技术验证及实验记录（PoC）
| ID | 日期 | 设计/记录 | 状态 |
|---|---|---|---|
| POC-D01（准备记录） | 2026-12-12 | 用户授权进入PoC-00/G0。明确开发环境与实际网络实验边界，并核对miozen/Omnia dev提交78ad0860bf6959a59dc4211dd4a5f732a0156388，初查原业务矩阵、默认双栈TUN模板及核心特性要求；制定隔离VM/真机复验、版本与来源许可登记、G1准入及证据规则。详见POC_PLAN.md v0.01。PoC-00所见SHA仅是观察基线，迁移实施时复核，未固定生产版本。 | 准备已部分完成，G0实验环境未就绪、核心/实际制品及许可待补；66项均未执行；未修改现用路由或编写业务代码 |
| POC-D02（设备与实验方案记录） | 2026-12-12 | 用户提供空闲 N3710/8GB/64GB/4×Realtek千兆及在用 J4125/8GB/16GB/4×Intel i226；推荐 N3710 裸机作 DUT、J4125 保持生产，VM 仅在模拟上游/测试端或自动化复测需要时可选。记录不同驱动/CPU/容量、实际 WAN/PD、真实安装/来电/性能等目标复验边界；16GB 容量按 G5 实测，暂不改变硬件要求。详见 POC_PLAN.md v0.02 §10。 | 用户提供设备信息；实验路线为推荐，未安装、未获擦盘授权、66项未执行 |
| POC-D03（生产目标确认） | 2026-12-12 | 用户明确小马V1 N3710（8GB/64GB/4×Realtek千兆）将来也用于生产；与J4125（8GB/16GB/4×Intel i226）共同列为生产目标，同一Debian amd64产品，分别完成硬件兼容、实际网络、容量/性能、安装升级与恢复验收。N3710先隔离实验，再用正式制品及干净生产配置投入使用，不直接沿用PoC环境。详见POC_PLAN.md v0.03 §11。 | 双生产目标已明确；验收和安装均待执行，不更改产品功能及架构 |
| POC-D04（开发环境顺序修正） | 2026-12-12 | 用户明确先不初始化N3710，应先落实本地WSL开发与GitHub托管。推荐Windows+既有WSL2 Linux工作树、独立GitHub仓库、main/dev分支及AI接力、Debian兼容构建隔离，本地开发/CI/实体路由验收分层；PoC-00A开发环境、00B工程基线、00C实机准备（暂缓），原66项不变。详见POC_PLAN.md v0.04 §12。 | 用户确认顺序与开发方向；具体工具版本/仓库待真实确认；未创建仓库、未写代码、未改动设备 |
| POC-D05（基础ISO交付澄清） | 2026-12-12 | 用户重申正式基础ISO安装后应可像成品路由器那样进行基本联网。依据D72/D73/SYS-07、D69及架构/选型，明确离线安装、Debian及驱动、原生路由/安全/DHCP/DNS、产品Web与首次初始化/恢复随基础镜像提供，WAN默认DHCP，PPPoE/静态按需设置；Omnia、Sub-Store、PaoPaoDNS、cloudflared、DDNS、Docker默认未安装，无库仍正常原生联网。开发标准Debian镜像与正式产品ISO分开，双设备正式实机验收。详见POC_PLAN.md v0.05 §13。 | 既有交付目标澄清；未变更需求/技术选型、未构建镜像或执行测试 |
| POC-D06（联动调试建议） | 2026-12-12 | 用户询问WSL/GitHub/物理机联动；推荐WSL唯一开发工作树，GitHub版本/CI/发布，SSH/SCP直接向隔离N3710部署候选与回收证据；独立受限实验管理网、开发机继续走J4125上网、独立测试终端走N3710、控制台及恢复点兜底；临时迭代无需推送/刷ISO，正式验收固定洁净提交与制品hash。详见POC_PLAN.md v0.06 §14。 | 推荐设计，实际接线/权限/工具待验证；不创建仓库、不安装或触碰设备、66项仍未执行 |
| POC-D07（工程规范设计记录） | 2026-12-12 | 用户认可WSL/GitHub/SSH联动方案并继续PoC-00A；按已确认原则准备DEVELOPMENT/AGENTS/CURRENT_PLAN/HANDOFF/LOCAL_ENV_AUDIT及完整接力包，确定开发/CI/实机证据分层、分支、依赖/制品/SHA、风险回退、AI接力、初始仓库规范。详见POC_PLAN.md v0.07 §15。 | 联动方向已确认；工程规范为本轮推荐落地设计；本地环境、项目名与仓库待实查/确认；未创建仓库、未初始化设备、66项未执行 |
| POC-D08（命名确认） | 2026-12-12 | 用户确认项目名 Nexvia；计划 GitHub miozen/nexvia（用户确认尚未创建，只读查询404），建议 WSL ~/projects/nexvia、小写技术标识 nexvia。保留独立 Omnia 组件及原仓；更新工程规范与接力包，产品/UI/架构/TECH基线不变。详见POC_PLAN.md v0.08 §16。 | Nexvia正式产品名已确认；仓库可见性/实际路径及创建授权待落实，未创建远程仓、未改设备 |
| POC-D09（本地准备及归档原则） | 2026-12-12 | 本地开发环境及GitHub SSH认证核查通过；用户确认工程文档不归档临时主机盘点输出，仅维护工程环境要求、技术栈、依赖约束及阶段状态；正式PoC与发布仍保留必要可复现证据。详见POC_PLAN v0.10 §17。 | PoC-00A通过；PoC-00B待初始化；66项未执行 |
| POC-D10（工程接力确认） | 2026-12-12 | 用户确认每轮六部分汇报与多电脑接力要求；DEVELOPMENT §8及AGENTS固定六项、Git远程共享事实源、接力就绪门槛、未同步/脏工作树/CI真实状态及保护规则。普通机器盘点不入库；正式测试保留复现信息。详见POC_PLAN v0.11 §18。 | 工程管理规则已确认；仓库导入方式可本地push或先远程提交再clone，尚未执行 |
| POC-D11（分支管理规范） | 2026-12-12 | 落实单仓库模块化架构与 Git 分支规范：main 稳定、dev 开发集成；按独立技术验证、完整业务模块或开发任务建临时分支（poc/*、feature/*、fix/*、release/*、hotfix/*）；不为每页或小功能强制建分支，不提前建全部分支；临时分支经独立测试、CI、审查与验收后合入 dev 并集成回归；多机多 AI 延续同一任务分支；分支隔离不替代业务模块架构隔离。详见 AGENTS.md、DEVELOPMENT.md v0.06 §3。 | 已确认纳入工程规范；仅规划 poc/g1-network 下一轮使用，未提前建分支 |
| POC-D12（环境分级与分步准入） | 2026-12-12 | 执行 PoC-00C-W：将 TECH §12.5 全部 66 项按 W（WSL2 隔离验证）/V（标准 Debian VM）/H（物理机 N3710/J4125）/P（真实宽带/生产等效）分层分级（不改编号与验收标准）；WSL 优先局部验证，Debian VM 按需引入，N3710 不再阻塞全部本地前置验证但仍保留为后续实验与生产目标，J4125 保持现网不变；模拟通过不等于物理机或生产验收通过。详见 POC_VALIDATION_MATRIX.md、POC_PLAN.md v0.12 §19。 | 66 项分级与 WSL 能力探测完成；未执行正式 PoC 或业务代码 |
| POC-D13（分级去重与 PoC-01A 结论） | 2026-12-12 | 执行 PoC-01A（分支 poc/g1-network）：修正 POC_VALIDATION_MATRIX.md 过度约束，明确标准 Debian 物理机可承担适用 V 级验证（不强制重复建 VM），非硬件依赖项不强制在 N3710/J4125 逐项重复（完整双设备兼容与生产验收保留）；完成首批 6 项 G1（T01-01/02/03/06/09、T03-01）W 子项真实报文验证（23/23 用例 W-PASS），并记录宿主 br_netfilter（bridge-nf-call-iptables=1）拦截桥接 Hairpin NAT 的内核边界留待 V/H 复测。详见 POC_PLAN.md v0.13 §20、evidence/poc-01/poc-01a-g1-w-report.md。 | poc/g1-network 首批 W-PASS（待独立审查合入 dev）；V/H/P 与业务代码未开始 |
| POC-D14（PoC-01B-W 与 Debian 验证收敛） | 2026-12-12 | 执行 PoC-01B-W（分支 poc/g1-network）：按审查意见补齐负向测试正向对照、VLAN 广播接收对照、宿主不变性硬失败及 Run ID 历史保留机制，并将 T01-09 桥接 Hairpin 诚实标为 BLOCKED（整项 PARTIAL）；完成 G1 剩余 W 子项（T01-04/05/07/10）与 G2 前置（T01-08/11），12 项共计 42 用例（41 PASS / 1 BLOCKED）连续两次可重复通过；收敛后续必须转入标准 Debian 的 7 项任务（networkd、PPPoE、DHCPv6-PD、默认 LAN 桥、br_netfilter+桥 Hairpin、Docker 前后对照、开机自治/故障恢复），后续优先由 N3710 裸机（待授权）承担适用 V/H 验证，不默认额外创建虚拟机。详见 POC_PLAN.md §21、evidence/poc-01/INDEX.md。 | poc/g1-network PoC-01B-W 完成（待独立审查及合并 dev 授权）；未操作 N3710/J4125 或编写业务代码 |
| POC-D15（PoC-00C-H N3710 准备与隔离规范） | 2026-12-13 | 执行 PoC-00C-H：经 SSH（id_ed25519_nexvia）完成 N3710（nexvia-lab / Debian 13.8 / kernel 6.12.117+deb13-amd64 / 4×r8169）核查与 SSH/SCP SHA256 往返部署，用户已运行 prep_host_root.sh --prepare 成功保存 /var/backups/nexvia-baseline/baseline-deb13-20261212T161942Z.tar.gz、安装 8 个非 Docker 最小包（含 chrony 替代 systemd-timesyncd）及 120s 回退脚本，保持无 Docker、未加载 br_netfilter、enp4s0 SSH 完好；实测确认 r8169（10ec:8168 rev 07）ethtool -p 返回 Operation not supported（符合 TECH §3.1 不假定 LED 定位必然可用，改用单口插线链路识别）；制定防 10.10.10.0/24 重叠的四网口隔离规范与 Pre/Post-Docker 对照流程。详见 POC_PLAN.md §22、poc/n3710/README.md、evidence/poc-00c-h/nexvia-lab-baseline.md。 | G0-H-01～04 PASS，G0-H-05 已实机落盘确认；G0-H-06 待三网口隔离接线贴签；未改 J4125 或开始 PoC-01V/H |
| POC-D16（PoC-01V/H N3710 实机与 Docker 对照） | 2026-12-13 | 执行 PoC-01V/H（分支 poc/g1-network，于 N3710 enp1s0↔enp2s0 物理对插并保持 enp4s0 10.10.10.107 管理口隔离）：完成 Pre-Docker（6 项 VH-01～06，12/12 用例 PASS）与 Post-Docker（5/5 用例 PASS）。关键实证结论：（1）systemd-networkd 重启会清外部 ip rule，须用 [RoutingPolicyRule] IncomingInterface= 托管；（2）真实 pppd PPPoE（MTU 1492 / SYN MSS 1452）、拨号并发光猫访问及重拨零残留成立；（3）systemd-networkd /56 DHCPv6-PD、RA/SLAAC 原生 IPv6 及前缀变更 deprecated 成立；（4）无 Docker（br_netfilter 未加载）下桥接 Hairpin NAT 直接成立（peer=10.20.10.1），安装 docker.io+docker-cli（Debian 13 须显式加 docker-cli）并启用后自动加载 br_netfilter 且 bridge-nf-call-iptables=1 导致绕过 Hairpin SNAT（peer=10.20.10.101），显式设为 0 后恢复标准 Hairpin（peer=10.20.10.1）并与 DOCKER/DOCKER-USER 共存；（5）systemd-run 定时器默认 AccuracySec=1min，120s 回退须加 AccuracySec=1s。详见 POC_PLAN.md §23、evidence/poc-00c-h/poc-01vh-{pre,post}-docker.md。 | N3710 适用 G1 V/H 与 Docker 前后对照 PASS；待合并 dev 审查授权后进入 G2 实测（冷启动/J4125/真实宽带 P 保留待测） |
| POC-D17（PoC-02 G2 上游核查与方案 A/B W 对照） | 2026-12-13 | 完成 poc/g1-network 合入 dev（2198df2）与集成回归并建 poc/g2-tproxy 分支后，核查 Omnia dev（78ad0860bf6959a59dc4211dd4a5f732a0156388；main-profile.json 剥离 x_rule 并补齐手动组后通过 sing-box 1.14.9 check）与 sing-box v1.14.9（go1.26.11 CGO=disabled，GPL-3.0-or-later，仅进程隔离调用）、gaoyifan/carrnot IP 集（MIT）与 sing-geoip/sing-geosite（GPL-3.0-or-later）。于 WSL2 unshare -Urn 实测 T02-01～09 与 T02-12（POC02-W-20261213T013114Z，9 W-PASS / 1 PARTIAL，22/22 用例，宿主不变性 True）：证实方案 B auto_redirect 会掩码覆写 fwmark、劫持 DNS 53 并插 32768 规则，方案 A（ns_proxy + px_in/px_out）隔离全部冲突同时保留原始客户端源 IP；修复 ff00::/8 组播防进 TUN 规则并验证 D56/D79 故障区分、双 WAN 严格路由、/56 PD 与单 /64 /128 零 NAT66、ct mark 入站回程、即时 ACL 断流及 PMTU。详见 POC_PLAN.md §24、evidence/poc-02/INDEX.md。 | G2 W 子项（v1.14.9）验证完成；继而依 POC-D18 切至 v1.15.0-beta.1 并筹备 N3710 G2 V/H |
| POC-D18（Omnia 归属/可见性确认、sing-box 1.15 测试版与 PoC-02V/H 准备） | 2026-12-13 | 用户明确：（1）无法人工审查代码，工程质量与独立测试验证交由 AI/CI/实机检验把关；（2）miozen/Omnia 为用户自有项目，授权后续按 Debian 独立架构完成整体迁移移植设计（具体实现方案届时另行详议，当前原仓仍保持只读不改）；（3）miozen/nexvia 保持公开仓库（public）状态；（4）sing-box 采用最新 1.15 测试版（实查最新预发布为 v1.15.0-beta.1，tar SHA256 de79d0b5...，二进制 SHA256 25e220f3...，go1.27.5 CGO=disabled，构建 Tags 已不含 with_gvisor）开展验证并授权进入下一阶段。已完成 v1.15.0-beta.1 对 Omnia main-profile.json（去 x_rule）的 schema check（rc=0）及 W 全套重测（POC02-W-20261213T014138Z，9 W-PASS / 1 PARTIAL，22/22 用例）；已编写 poc/n3710/run_poc02_vh.py 并将脚本与 sing-box v1.15.0-beta.1 下发 N3710 staging。 | 已按本条完成 N3710 实机执行，结论见 POC-D19 |
| POC-D19（PoC-02V/H N3710 G2 实机联合验证全通过） | 2026-12-13 | 用户于 N3710（nexvia-lab / Debian 13.8 / kernel 6.12.117+deb13-amd64 / 物理铜缆 enp1s0↔enp2s0，enp4s0 10.10.10.107 隔离不变）完成 sudo run_poc02_vh.py（POC02-VH-20261213T020517Z），VH-G2-01～06 全部 6 组 8/8 用例 PASS、MGMT invariance=True。关键实机结论：（1）Debian 13 原生支持 nft_fib_inet 且 sing-box v1.15.0-beta.1 无告警，systemd-networkd 257.13 FirewallMark=0x10/0x50 重启持久保留；（2）Docker 26.1.5 运行且设 bridge-nf-call-iptables=0 后，真实 br_nex_lan1 桥接 Hairpin NAT 恢复 peer=10.20.10.1、WAN2 DNAT/IPv6 入站回程 ct mark 零入 TUN，关闭原 WSL2 T02-08 PARTIAL；（3）/56 PD 向方案 A px_nex_out 委派子 /64 实现 2001:db8:5600:ff::2 零 NAT66，双 WAN 严格阻断成立；（4）14,000 条双栈 CIDR 原子加载耗时 200.14ms（9,756 KiB），16 MiB 实线吞吐直连 103.6 Mbps vs 方案 A 105.8 Mbps；（5）真实 pppd PPPoE（MTU 1492）下 PMTU、即时 ACL 断流与 D56/D79 故障语义成立。详见 POC_PLAN.md §24.3、evidence/poc-02/poc-02vh.md。 | N3710 G2 V/H 与 W 均已实测通过；等待授权将 poc/g2-tproxy 合入 dev 并进入 G3（P/J4125/冷启仍保留追踪） |
| POC-D20（G2 并入 dev 及 PoC-03 G3 上游核查与 W 实测） | 2026-12-13 | 完成 poc/g2-tproxy 合并至 dev（8df0e66，G1+G2 全回归 PASS、CI 49055154991 success）并建 poc/g3-dns-components 分支。核查 G3 上游：kkkgo/PaoPaoDNS（GPL-3.0，无 Release tag，sliamb/paopaodns:latest 默认占 53/5304/7889，Nexvia 须摘要锁版并重映射至 127.0.0.1:5353）、sub-store-org/Sub-Store（AGPL-3.0 严禁源码耦合，仅外部进程/容器隔离、2.44.51）、cloudflare/cloudflared（Apache-2.0，2026.12.0，Debian trixie 无官方包需上游签发产物）、jeessy2/ddns-go（MIT，v6.18.2）及 Debian trixie unbound（1.26.3-0+deb13u1）/dnsdist（2.1.4-1~deb13u1）。于 WSL2 unshare -Urn 完成全部 14 项 G3（T01-12、T02-10、T02-11、T03-02～12）W 子项实测（POC03-W-20261213T053642Z，14/14 W-PASS、可重复通过、Host invariance True）：实证 dnsmasq 2.90 --nftset 仅在经 --server 转发应答时写入 nftables 集合；sing-box v1.15.0-beta.1 非 local DNS 强制要求 route.default_domain_resolver；确认组件运行/更新双出站、D56/D79 DNS-TUN 解耦、端口 WAN 零暴露与 CGNAT 检测。详见 POC_PLAN.md §25、evidence/poc-03/INDEX.md。 | G3 W 子项全过；已按 POC-D21 完成 N3710 PoC-03V/H 实机联合验证 |
| POC-D21（PoC-03V/H N3710 G3 实机联合验证全通过） | 2026-12-13 | 于 N3710（nexvia-lab / Debian 13.8 / kernel 6.12.117+deb13-amd64 / 物理铜缆 enp1s0↔enp2s0，enp4s0 隔离不变）完成 prep_poc03_root.sh 与 run_poc03_vh.py（POC03-VH-20261213T113339Z），VH-G3-01～06 全部 6 组 PASS、MGMT invariance=True。关键实机发现与结论：（1）Debian 13 默认启用 unbound AppArmor 约束（/etc/apparmor.d/usr.sbin.unbound），产品生成的 unbound 配置与 DoT 证书须落盘于 /etc/unbound/ 下方可在不弱化 AppArmor 前提下运行；（2）Docker Hub（registry-1.docker.io）直连受限时，PaoPaoDNS 官方 README 提供的 public.ecr.aws/sliamb/paopaodns:latest（sha256:df0f5689...）可直连拉取，且映射至 127.0.0.1:5353 后零劫持 0.0.0.0:53、WAN 8 端口全零暴露；（3）真实 dnsmasq 2.91 + dnsdist 2.1.4 + unbound 1.26.3 完成物理链路 DoT 校验、失败不降级、CNAME 双栈与 PaoPaoDNS 容器停启自动切换/恢复；（4）真实 dnsmasq --nftset 填充内核集协同 sing-box v1.15.0-beta.1 TUN、独立 Node.js 20.19 Sub-Store 2.44.51（127.0.0.1:3001）在容器停机时不中断、运行/更新双出站死代理零降级、Docker 与 TUN 共存；（5）真实 chrony 4.6.1 同步状态、物理链路 SNTP、TLS 偏斜证书拒绝、cloudflared 2026.12.0 校验运行与 DDNS 严格 WAN2/CGNAT 均成立。详见 POC_PLAN.md §25.3、evidence/poc-03/poc-03vh.md。 | 已合入 dev（a08a366，G1+G2+G3 全回归 PASS，CI 49105032426 success）并推进至 G4（POC-D22） |
| POC-D22（PoC-04 G4 W 与 N3710 PoC-04V/H 实机联合验证全通过） | 2026-12-13 | 完成 poc/g3-dns-components 合入 dev（a08a366）与 G1+G2+G3 全回归并建 poc/g4-security-ops 分支，采用 Go 1.27.5（CGO_ENABLED=0 静态构建，12.0 MB，not a dynamic executable，SHA256 db93d656...）+ modernc.org/sqlite v1.64.0 + filippo.io/age v1.4.0 + golang.org/x/crypto/argon2 + golang.org/x/sys/unix（全套 BSD-3-Clause）完成 G4 全部 15 项（T02-13、T04-01～14）W 实测（POC04-W-20261213T114933Z，15/15 W-PASS，go test -race 零竞态）与 N3710 Debian 13.8 实机 PoC-04V/H（POC04-VH-20261213T115056Z，VH-G4-01～06 6/6 PASS，MGMT invariance=True）。实证：（1）无 cgo 静态 amd64 Go 二进制可在 Debian 13 离线原生运行并完成 SQLite WAL/synchronous=FULL/PRAGMA max_page_count SQLITE_FULL/监控库损坏隔离/VACUUM INTO/迁移回滚；（2）WSL2 加密的 age 备份在 N3710 跨机解密 SHA256 一致（3f8e2113...）；（3）UDS SO_PEERCRED + 白名单 + 日志零泄密、Debian systemd-run User=nobody 零能力沙箱拒连 0600 UDS、Argon2id/HttpOnly/SameSite/Secure/CSRF/3 角色 RBAC/最后超管保护成立；（4）真实 systemd-run AccuracySec=1s 独立定时器在 Web SIGKILL 后自动恢复 last_good 制品、fsync+rename 持久提交与幂等/单调时钟成立；（5）3 套 UI 原型零外链 CDN 且符合 77 导航/OpenAPI 3.1 契约，Omnia x_rule 适配过 sing-box 1.15 check，并发管理负载下 N3710 物理铜缆转发达 325.8 Mbps 零中断。详见 POC_PLAN.md §26、evidence/poc-04/INDEX.md。 | 已合入 dev（b4ff8d6，G1+G2+G3+G4 全回归 PASS，CI 49106732767 success）并推进至 G5（POC-D23） |
| POC-D23（PoC-05 G5 W 与 N3710 PoC-05V/H 实机验证及 G1～G5 全量 PoC 收口） | 2026-12-13 | 完成 poc/g4-security-ops 合入 dev（b4ff8d6）与 G1～G4 全回归并建 poc/g5-delivery-ops 分支，完成 G5 全部 15 项（T05-01～15）WSL2 W 实测（POC05-W-20261213T120059Z：13 W-PASS + T05-02 DEFERRED_VH + T05-15 W-AUDIT 66 项全量追溯通过）及 N3710 Debian 13.8 实机 PoC-05V/H（POC05-VH-20261213T120129Z，VH-G5-01～06 6/6 PASS，MGMT invariance=True）。实证：Debian 13 dpkg-deb 1.22.22 可复现构建（SOURCE_DATE_EPOCH SHA256 一致）、dpkg 拒装 arm64 错架构、原子版本符号链回退、N3710 硬件只读盘点（UEFI / sda 59G / 4×r8169）、APT trixie 校验与篡改离线包拒绝、ext4 暂存区拦截真实恶意 tar.gz（穿越/软链/FIFO）、journalctl 占用 31.6 MiB < 256 MiB 及物理链路有限抓包（tcpdump -c 3）零残留。至此 G1～G5 全部 5 组 PoC 的 W 与 N3710 V/H 均已形成完整可追溯证据链；真实宽带 P、真实浏览器渲染、完整离线 ISO 实机安装/硬断电及 J4125 双机验收仍保留至开发与发布阶段。详见 POC_PLAN.md §27、evidence/poc-05/INDEX.md。 | 已合入 dev（27e164b，G1～G5 全量集成回归 PASS）并进入 M0 蓝图定稿（POC-D24） |
| POC-D24（正式技术选型收敛、工程蓝图与 Omnia Debian 独立迁移设计） | 2026-12-13 | 完成 poc/g5-delivery-ops 合入 dev（27e164b）与 G1～G5 全量回归，并在分支 feature/m0-blueprint 编制 docs/IMPLEMENTATION_BLUEPRINT.md v1.0：（1）基于 G1～G5 实证收敛正式技术栈（Debian 13 amd64 + systemd-networkd/pppd/nftables + bridge-nf-call-iptables=0 + dnsmasq/dnsdist/unbound(/etc/unbound/) + 方案 A ns_proxy/sing-box + Go 1.27.5 静态无 cgo 二进制/modernc.org/sqlite/age/Argon2id/SO_PEERCRED + Vue 3/TS/Vite/Element Plus 零外链 CDN + systemd-run 120s 独立回退）；（2）确立 4 进程特权边界（nexvia-api / nexvia-ctl / nexvia-rescue / 可选 nexvia-omnia）与单仓库模块结构；（3）基于只读核查 miozen/Omnia dev（78ad0860，154 文件）制定完整 OpenWrt→Debian 独立迁移映射（convert/与 core/移植为纯 Go + systemd/ns_proxy 替代 procd + /var/lib/nexvia-omnia 替代 UCI + UDS 替代 rpcd + 10 个 Vue 页面 + 独立 nexvia-omnia.deb）；（4）规划 M1～M5 分阶段开发路线图。 | 已按 POC-D25 升级收敛为 IMPLEMENTATION-REV v2.0 最终稿 |
| POC-D25（IMPLEMENTATION-REV 工程蓝图最终收敛与 M1 准入） | 2026-12-13 | 按用户 8 项正式确认意见完成工程蓝图最终收敛（docs/IMPLEMENTATION_BLUEPRINT.md v2.0 + docs/IMPLEMENTATION_TRACEABILITY_MATRIX.md，并同步消除 AGENTS/ARCHITECTURE/DEVELOPMENT/CURRENT_PLAN/HANDOFF 矛盾）：（1）明确 Omnia Debian 版采用 Go 全量重写后端、Vue 重构前端，以 Omnia dev（78ad0860）为业务基准，彻底去除 OpenWrt 运行依赖且不重新定义原有业务功能；（2）Omnia 作为独立可选组件（独立进程/DEB/配置数据/备份/生命周期），不成为底座依赖；（3）定稿 9 维度 Nexvia↔Omnia 公共集成契约（internal/contract/）；（4）nexvia-omnia.deb 随 ISO 本地组件仓提供但默认不装，支持组件中心离线/在线装卸更新恢复、缓存自动清理与 J4125 16GB 空间保护；（5）安装 Omnia 时可选 sing-box 稳定版（推荐）或测试版，区分官方在线与 ISO 离线快照，三方（Nexvia/Omnia/sing-box）独立生命周期与兼容检查；（6）将 Omnia 迁移拆为独立并行专项 OM-1～OM-5（feature/omnia-*），支持 M1 冻结契约后多 AI 独立分支/git worktree 并行开发并最终合入 dev 集成回归；（7）建立全部 91 个产品功能编号的实施追溯矩阵；（8）遵循 Debian Stable 官方源优先，Node.js 沿用已验证官方 20.19.2，不重做已完成 PoC。 | 已合入 dev（405b829，CI 49110509772 success）并推进至 M1（M1-D01） |
| M1-D01（M1 基础网络控制面与公共集成契约 v1.0.0 冻结） | 2026-12-13 | 在任务分支 feature/m1-base-network 完成 M1 核心代码交付与实机验证：（1）初始化根目录 Go 模块（github.com/miozen/nexvia，BSD-3-Clause 依赖 modernc.org/sqlite v1.64.0 + golang.org/x/sys v0.51.0），冻结 internal/contract/ v1.0.0 公共集成契约（覆盖 9 维度、D56/D79 故障判定与三方生命周期兼容检查），正式解锁 OM-1～OM-5 独立分支/git worktree 并行开发；（2）实现 internal/{domain,store,ipc,tx,adapter} 与双静态 amd64 二进制 cmd/nexvia-ctl（7.7M，SHA256 040038e8...）及 cmd/nexvia-rescue（6.8M，SHA256 0f0fa19f...），全部 6 个核心包通过 go test -race 零竞态；（3）新增 .github/workflows/go-ci.yml 自动执行 race 测试与静态构建；（4）于 N3710 Debian 13.8 实机离线运行 nexvia-ctl 与 nexvia-rescue，实测 UDS SO_PEERCRED、SQLite WAL 提交、真实 nft -c -f / unbound-checkconf / dnsmasq --test 全部通过，以及 systemd-run AccuracySec=1s 抗 nexvia-ctl SIGKILL 独立回退（MGMT invariance=True）。 | 已合入 dev（1636fbd）并推进至 M2（M2-D01） |
| M2-D01（M2 平台 Web 网关、OpenAPI 3.1 与 Vue 3 离线 SPA 交付） | 2026-12-13 | 在任务分支 feature/m2-platform-web 完成 M2 核心平台与统一界面交付：（1）实现 internal/auth（Argon2id、3 固定角色 superadmin/operator/readonly、最后超管保护、登录限频、readonly 敏感遮蔽、脱敏审计日志）、api/openapi.yaml（OpenAPI 3.1.1 权威契约）与非特权网关 cmd/nexvia-api（6.9M 纯静态二进制，SHA256 c423e66f...，HttpOnly/SameSite=Strict/Secure + CSRF + 忽略伪造头 + 经 UDS 代理调用 nexvia-ctl），全套 go test -race 零竞态；（2）实现 web/ Vue 3 + TypeScript + Vite + Element Plus 离线前端（12 大类 91 项标准中文导航、动态挂载 web/src/modules/omnia/OmniaMount.vue、预留项标注、vue-tsc 与 vite build 零错误且 dist/ 零外链 CDN）；（3）扩展 .github/workflows/go-ci.yml 纳入 nexvia-api 构建与 web/ Node 20 零 CDN CI 检查；（4）于 N3710 Debian 13.8 非特权实机联调 nexvia-api + Vue 3 dist + nexvia-ctl UDS 全链路通过（M2_N3710_E2E: PASS，MGMT invariance=True）。 | 已合入 dev（69999ff，双 CI 49113934191/49113934181 success）并并行推进 M3 + OM-1（M3-D01） |
| M3-D01（并行交付 M3：可选组件管理中心、扩展服务与监控/诊断/日志运维 + OM-1：Omnia 独立代理组件 Go 核心守护进程与 sing-box 生命周期底座） | 2026-12-13 | 按用户授权采用独立分支与 git worktree 并行完成两项交付并落地“任务代号+完整中文任务名称”强制规范（写入 AGENTS.md 与 DEVELOPMENT.md §8）：（1）M3（分支 feature/m3-components-ops）：实现 internal/components（6 个可选组件默认未装、J4125 16GB 1024 MiB 空间守卫、安装缓存自动清理、运行/更新双出站死代理零降级、DDNS CGNAT 识别）、internal/ops（64 位计数防负值、有限抓包 30s/1000 包、双栈子网计算、256 MiB 日志预算、告警去重脱敏、NTP 不可信任务互斥）并挂载至 nexvia-api（0.3.0-m3，6.9M 静态，SHA256 62a45126...）；（2）OM-1（分支 feature/omnia-core-contract）：实现独立 Go 二进制 cmd/nexvia-omnia（0.1.0-om1，7.5M 纯静态，SHA256 2d55c85f...，零 OpenWrt 依赖）与 internal/omnia（/var/lib/nexvia-omnia 独立存储、D75 独立备份、/run/nexvia/omnia.sock UDS 契约服务端、sing-box 稳定版[推荐]/测试版与官方在线/ISO 离线快照双选、x_rule 保留与 route.default_domain_resolver 渲染及真实 sing-box check）；（3）双分支均通过 go test -race 零竞态，且于 N3710 Debian 13.8 实机完成 M3 + OM-1 + 真实 sing-box 1.15 联合端到端验证（M3_OM1_N3710_E2E: PASS，MGMT invariance=True）。 | 已合入 dev（ed943f7）并通过全量集成回归 |
| M4-D01（并行交付 M4：系统升级回退、age 加密备份/恶意归档防护/跨机恢复与离线控制台救援 + OM-2：Omnia Go 原生订阅转换引擎（convert/）与节点管理重写） | 2026-12-13 | 将 M3 与 OM-1 合入 dev（ed943f7）后，通过独立分支与 git worktree 并行完成两项交付：（1）M4（分支 feature/m4-upgrade-rescue）：引入 filippo.io/age v1.4.0，实现 internal/upgrade（SYS-05 Debian APT 源/签名与双内核保留守卫、SYS-06 纯 UI 零断流符号链接原子切换与控制面健康检查失败自动回滚、T05-09 错架构/摘要/J4125 512 MiB 空间守卫及中断 UNKNOWN 状态）、internal/backup（SYS-08 age scrypt 认证加密解密、7 份保留策略、恶意 tar.gz 路径遍历/绝对路径/符号链接/硬链接/FIFO 拦截、异构网卡重映射 eth0..3 -> enp1s0..4、D75 独立组件边界隔离）、internal/initwizard（SYS-07 离线首启默认 10.10.10.1/24、无默认密码、网段冲突拦截、未绑定端口静默、可选组件默认缺失）与 cmd/nexvia-rescue 0.4.0-m4（SYS-11 离线本地控制台 manual_emergency 不自动退出 + 离线 decrypt-verify，7.5M 静态）；（2）OM-2（分支 feature/omnia-convert-engine）：实现纯 Go 零外部依赖的 internal/omnia/convert（规范 NodeIR、Base64/明文 URI 五协议 ss/vless/trojan/vmess/hysteria2 + Clash YAML + sing-box JSON + 表单解析、正则过滤/改名/去重/区域自动打标/排序算子、sing-box 1.15 outbounds 渲染与 Golden Fixture 回归），并接入 internal/omnia/daemon.go（convert_subscription / list_nodes UDS 动作及独立 /var/lib/nexvia-omnia/nodes.json 持久化，nexvia-omnia 0.2.0-om2，7.6M 静态）；（3）双分支均通过 go test -race，且在 N3710 Debian 13.8 实机通过跨机 age 解密、离线应急模式不自动退出及 5 协议转换经真实 sing-box v1.15.0-beta.1 check 验证（M4_OM2_N3710_E2E: PASS，MGMT invariance=True）。 | 已合入 dev（32c5eba）并通过全量集成回归 |
| M5-D01（并行交付 M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收 + OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）） | 2026-12-13 | 将 M4 与 OM-2 合入 dev（32c5eba）后，通过独立分支与 git worktree 并行完成两项交付：（1）M5（分支 feature/m5-packaging-iso）：实现 internal/packaging（DEB/本地仓/J4125 16GB 磁盘预算/基础不含可选组件/N3710+J4125 双机验收校验）、packaging/deb/build_debs.sh（构建真实 nexvia-base_0.5.0_amd64.deb 5.6M 与独立可选 nexvia-omnia_0.3.0_amd64.deb 2.9M）、packaging/repo/build_local_repo.sh（生成离线 /opt/nexvia-repo 本地组件仓含 Packages/Packages.gz/SHA256SUMS/repo-manifest.json，总计 8.4M）及 packaging/iso/{preseed-nexvia.cfg,build_iso_recipe.sh}（Debian 13 trixie amd64 离线定制 ISO 配方，可选组件随仓提供但默认不装）；（2）OM-3（分支 feature/omnia-runtime-ops）：实现纯 Go 零外部依赖的 internal/omnia/runtime（多 Profile 管理含 x_rule 保留/内部 DNS 渲染/失败保旧回滚、RuleSet 快照管理器坏包保旧、D56/D79 故障诊断区分 TUN_HEALTHY_NODES_DEAD/TUN_UNAVAILABLE/真实基座访问故障、告警去重与敏感信息脱敏）并接入 nexvia-omnia 0.3.0-om3（7.6M 静态）；（3）于 N3710 Debian 13.8 实机验证两枚真实 DEB 校验与解包运行，及 nexvia-omnia 0.3.0-om3 经真实 sing-box v1.15.0-beta.1 check 预检通过（M5_OM3_N3710_E2E: PASS，MGMT invariance=True）。 | 已合入 dev（52566b6）并通过全量集成回归 |
| OM5-D01（并行交付收官阶段 OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成 + OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收） | 2026-12-13 | 将 M5 与 OM-3 合入 dev（52566b6）后，通过独立分支与 git worktree 并行完成最后两项研发阶段：（1）OM-4（分支 feature/omnia-vue-ui）：在 web/src/modules/omnia/ 新增 types.ts 与 OmniaWorkspace.vue 并升级 OmniaMount.vue，完整覆盖 PRO-01~PRO-09 业务视图（sing-box 稳定版[推荐]/测试版与 ISO 离线快照/官方在线源双选、原生订阅转换、Profile/RuleSet、内部 DNS、D56/D79 故障诊断、脱敏通知与 D75 独立备份），未安装时保持基础导航与页面完全独立，通过 vue-tsc + vite build 且零外部 CDN；（2）OM-5（分支 feature/omnia-deb-integration）：新增 internal/omnia/integration_test.go（全生命周期 Contract v1.0.0 -race 集成回归）与 packaging/omnia/verify_omnia_deb_e2e.sh（自动构建 nexvia-base/nexvia-omnia DEB、本地仓入仓校验及解包运行验证，OM5_DEB_LOCAL_REPO_E2E: PASS）；（3）于 N3710 Debian 13.8 实机验证 nexvia-api 托管含 OmniaWorkspace 的离线零 CDN SPA，及从 nexvia-omnia_0.3.0_amd64.deb 解包运行的 nexvia-omnia 0.3.0-om3 通过真实 sing-box v1.15.0-beta.1 check（OM4_OM5_N3710_E2E: PASS，MGMT invariance=True）。 | 已合入 dev（5a571fc）并通过全栈集成回归（经 ENG-D01 IMPL-REV 审查修正：仅属早期骨架/局部实现，未达正式产品闭环） |
| ENG-D01（IMPL-REV 正式产品代码审查、真实闭环准出规范与 R1-A/R1-B/R1-C 细分计划） | 2026-12-13 | 经 IMPL-REV 逐文件审查确认 dev（2946560）尚未具备零可选组件下独立承担爱快基础路由职责的真实闭环（详见 docs/IMPL_REV_AUDIT.md），用户确认：（1）保留既有产品需求、技术选型、系统架构与可复用代码，不重做 PoC、不扩大范围；（2）将补齐计划细分为 R1-A（真实执行基础与首次访问，提前纳入 DEB 依赖/权限隔离/持久化/HTTPS 首次访问）、R1-B（最小基础路由运行闭环，同步交付真实 API 与 Web 配置表单）、R1-C（完整基础网络能力）、R2（对象含 OBJ-08 国内 IP 库与概览/基础运维页）、R3（监控/诊断/日志/升级备份实装）、R4（POL-01/04/05/06、组件中心/扩展服务与 Omnia PRO-01～10 完整迁移）、R5（最终 DEB/ISO 与双机验收）；（3）将“禁止以占位页面、硬编码样例、mock 或纯配置文件字符串断言冒充正式功能，必须分别记录代码/API-UI/自动化/洁净 Debian 制品/实机验收状态”写入长期工程准出规范（AGENTS.md、DEVELOPMENT.md §5）。本轮同步在 feature/r1a-exec-foundation 完成 R1-A 并通过洁净 Debian 13 容器 DEB E2E（R1A_CLEAN_DEBIAN13_DEB_E2E: PASS）。 | 已合入 dev（`a25edb0` 已完成 R1-A～R5 及基础加固，经 `PRE-RELEASE-REV-01` 转入 `ENG-D02` 专项整改） |
| ENG-D02（PRF-00 发布前专项整改准备与强制功能验收契约） | 2026-12-14 | 基于 Codex 对 dev 基线 `a25edb0` 的五份独立审查报告（`PRE-RELEASE-REV-01`，原样归档于 `docs/reviews/pre_release_a25edb0/`），逐项源码复核确认全部 40 项缺陷（P0 5、P1 30、P2 5、P3 0）与 6 类待实测风险成立，正式暂停冻结、正式 ISO 制作与双机实机验收：（1）新增 `docs/IMPLEMENTATION_ACCEPTANCE_CONTRACT.md`，确立 L1（已建立功能骨架）至 L6（生产验收通过）六级成熟度定义、七维证据要求、禁止伪验收红线与高风险失败注入/三方一致性验证；（2）新增 `docs/PRF_REMEDIATION_PLAN.md`，按 `PRF-01`～`PRF-06` 与 `PRF-REV` 组织全部 40 项缺陷整改，并将 `I03` 测试门禁修复列为 `PRF-01` 首项前置任务；（3）保留全部既定产品需求、架构、技术选型、基础路由/可选组件独立边界及锁定 Omnia 参考提交 `78ad0860`，不扩大范围、不降低标准、不操作 N3710/J4125、不切 release 分支。 | 已确认纳入长期工程治理；按 `D81` / `ENG-D03` 同步双轨道与通用存储治理补正 |
| D81 / ENG-D03（取消 J4125 16GB 硬盘硬限制、确立基础系统与 Omnia 内部业务双独立轨道及 PRF 计划补正） | 2026-12-14 | 用户正式确认六项产品与工程决策并持续文档化：（1）取消 J4125 的 16GB 硬盘作为产品设计、开发、打包、功能取舍或发布限制，保留基于实际文件系统容量、inode、升级峰值、恢复空间及安全余量的通用存储治理机制；（2）Nexvia 基础系统与 Omnia 详细业务迁移采用独立研发及验收轨道；（3）Nexvia 主线负责基础路由、一级分流及与 Omnia 的公共接口契约（TUN 流量交付、双栈、WAN 出站、DNS 服务引用、防回环、健康检测、故障处理、生命周期及管理集成）；（4）Omnia 内部业务（订阅、节点转换、策略组、Profile、规则集、内部 DNS、通知及独立运维）留待独立专题设计与实施；（5）`O01–O04` 缺陷继续保留追踪、不擅自关闭或舍弃，但不再作为 Nexvia 基础系统独立开发、ISO 交付及实机验收的前置阻塞条件（完整产品仍须通过 Omnia 独立验收及集成验收）；（6）补正 `PRF-01` 依赖与执行顺序为 `I03 → A03 → V01 → A02 → A06 → A01 → A08`，区分阶段性标准 Debian/DEB 集成验证（L4-Stage）与最终完整离线 ISO 验收（L4-Full），并要求救援工具严格区分只读诊断、预览与显式执行。 | 已确认正式生效；同步更新现行需求/蓝图/契约/整改计划/接力文档 |
| D82（L4-Full 离线安装流、独立 Debian 维护账号与无默认密码控制台规范） | 2026-12-14 | 用户正式确认进入 `L4-Full：Nexvia 基础系统离线 ISO 构建与完整安装验收` 并同步八项交付与安全约定：（1）标准安装流程为“U 盘引导 → 用户选择硬盘并确认擦除 → 自动安装 → 重启 → 本地控制台绑定 WAN/LAN → Web 设置管理员 → DHCP 或 PPPoE 联网”；（2）默认管理地址 `10.10.10.1`，默认 WAN 模式 `DHCP`；（3）Debian 内部安装配置自动完成，不要求用户手动配置软件源、软件包或创建 Debian 普通账号；（4）Web 管理员与 Debian 维护账号严格独立；（5）SSH 默认关闭，通过系统管理 `SYS-09` 权限与访问管理按需启用独立 Debian 维护账号（`nexvia-maint`）、公钥认证及必要 `sudo` 权限，禁用时立即停服并锁定账号；（6）保留可信本地控制台（`nexvia-console.service` / `nexvia-rescue`）及离线救援能力，不提供公开默认密码；（7）所有可选组件默认不安装，且未完成迁移的 Omnia 包不得标识为已验收正式可用组件；（8）重申 `D81` 不将 J4125 16GB 硬盘作为产品限制。 | 已确认正式生效；已落地 `preseed-nexvia.cfg`、`nexvia-rescue`、`internal/ops/maint_ssh.go`、`SYS-09` UI 与 `build_local_repo.sh` |
| ENG-D04（UI-IMPL-REV 分批整改规范：UI-R1A/UI-R1B 拆分、N3710-D06 登记与每批浏览器/DEB 验收规则） | 2026-12-15 | 基于 `UI_IMPL_REV_AUDIT.md` 审查结论与 N3710 首次实机体验反馈，用户确认：（1）将 `UI-R1` 拆分为 `UI-R1A：基础运行及首启稳定性整改`（`N3710-D01/D02/D03/D06` 与 3 次隔离冷启动计时验收）和 `UI-R1B：全局界面产品化`（浅色冷灰蓝主题、可折叠侧栏、单首页九区域+原创物理网口图+真实流量趋势、去内部编号/16GB/预留空壳、登录与初始化向导产品化）；（2）新增 `N3710-D06`（系统冷启动后网络访问缓慢，标为已观察、待复现和根因定位，不预先认定为 DNS 故障）；（3）建立 77 导航页逐页面 UI 实现与验收矩阵（`docs/reviews/UI_PAGE_ACCEPTANCE_MATRIX.md`）；（4）每个 UI 整改阶段均须执行真实浏览器验收并留存截图与操作证据，优先采用现有 Debian/KVM 环境与 DEB 升级验证，不为每批 UI 修改重复构建 ISO；保留全部现有权限/事务/试生效/回滚机制与 `PRF-04` Omnia 独立轨道。 | 已确认正式生效；进入 `UI-R1A` 与 `UI-R1B` 实施 |
| D83 / UI-D40（中文离线安装器与中文本地可信控制台产品化规范） | 2026-12-15 | 在保留 Debian 13 离线 ISO 技术路线与现行安全契约（无默认密码、不默认开放底层 Shell 或 SSH）前提下，参考成熟软路由本地维护体验并保持 Nexvia 独立设计：（1）安装器默认简体中文（`zh_CN.UTF-8`），自动完成 Debian 内部配置，强制人工选盘与整盘擦除确认；（2）完善中文本地控制台（支持物理网口状态、网卡闪灯识别、WAN/LAN 绑定与管理地址修改、WAN1 DHCP/静态/PPPoE 基础外网设置、核心网络服务检查、管理访问恢复、`last_good` 恢复、出厂配置重置与重启/关机，并内置中英文切换防止纯 VGA 终端缺字库）；（3）Web 初始化向导无缝继承控制台配置，不重复绑定网口、不丢失 WAN；（4）完整规格与验收条件写入 `UI_SPECIFICATION.md` §109，并纳入 `UI-R1A`/`UI-R1B` 实施（不提前制作正式 ISO）。 | 已确认正式生效；纳入 `UI-R1A` 控制台与安装配置实施 |
| UI-D41（系统概览精修、组件自定义显示名与全局图标/状态/术语规范） | 2026-12-15 | 用户确认系统概览产品化精修与可复用的全局视觉/术语规范：（1）系统资源中“根分区”更名为“硬盘”，内存及硬盘容量统一以 `G` 显示，累计流量按 `GB` 显示，实时速率按 `KB/s` 或 `MB/s` 显示，均保持真实统计口径；（2）概览右上角仅保留「刷新」按钮，移除采样时间/暂停/5 秒开关，保留后台静默自动刷新；（3）简化组件默认显示名并允许在组件管理中心自定义显示名称、全局统一引用且不改变内部组件 `id`；（4）安装、运行与异常状态全部中文化并统一文字/颜色/图标规范（`StatusBadge.vue`）；（5）概览组件列表移除开源许可与本地隔离端点，归入组件详情；（6）全局站内跳转统一采用方案 B（`JumpLink.vue`：14px 线性 `chevron-right`、4px 间距、低饱和度蓝与悬停反馈），外部入口使用独立外链图标；（7）新增 `docs/UI_TERMINOLOGY.md` 并同步更新 `UI_SPECIFICATION.md` §110，保留既有九区域布局与真实数据边界。 | 已确认正式生效；本轮完成系统概览与公共规范落地 |
| D84 / UI-D42（FbTerm 轻量化中文控制台、全局接口产品化展示与路由器启动网络等待架构） | 2026-12-16 | 基于 N3710 首次实机安装反馈确立三项长期工程约定：（1）**中文控制台乱码修复**：`nexvia-base` 纳入轻量化 `fbterm` + `fonts-wqy-microhei` + `fontconfig`（共约 5.2 MB，零桌面/X11/Wayland 依赖），本地帧缓冲终端默认渲染简体中文，无 `/dev/fb0` 或串口终端自动无错回退至纯 ASCII 英文（`NEXVIA_CONSOLE_LANG=en`），保留 `[L]` 实时切换，严守 `SHELL=/usr/sbin/nologin`、无默认密码、默认关闭 SSH 的安全红线；（2）**全局接口产品化展示规范**：`WAN1`/`WAN2`/`LAN1`/`LAN2` 为逻辑产品名，`enp1s0`/`ens3` 等保留真实物理网卡名，`br_lan1`/`br_lan2`/`lo` 属于底层实现细节，禁止出现在普通用户界面及物理网卡绑定列表中；LAN 明确展示绑定物理网卡、桥接物理网卡、物理网口总数、管理 IP 及速率状态，不改变 Linux Bridge 底层架构也不人为限制主从；（3）**启动网络等待机制**：移除 `systemd-networkd-wait-online` 超时兜底 hack，改以正确路由器网络语义（`br_lan*` 启用 `ActivationPolicy=always-up` + `RequiredForOnline=no-carrier` + `ConfigureWithoutCarrier=yes`，使管理桥在零网线状态下即满足 `network-online.target` 而不阻塞 `dnsdist`/`nexvia-dnsmasq`；WAN/成员口/VLAN 设 `RequiredForOnline=no`，未绑定物理口由 `99-nexvia-unused.network` 设为 `Unmanaged=yes` + `RequiredForOnline=no`），确保零网线/首次未绑口/WAN 离线启动零失败单元，WAN 插线后自动联网恢复。 | 已确认正式生效；已在隔离 KVM 完成验证，物理 N3710 显示器及实机验收标记待实测 |
| D85 / UI-D43（全局 UI 十二类规范、统一悬浮消息、组件默认简称与系统资源更新公共契约） | 2026-12-16 | 经 `UI-ALIGN-01` 全站审查正式收敛以下全局约定并确立单一权威文档（`UI_GLOBAL_STANDARDS.md` + `UI_TERMINOLOGY.md`）：（1）建立 `UI-G01`～`UI-G12` 十二类全局产品规范，统一按钮层级与操作动词、表格工具栏与默认 20 条分页、弹窗/抽屉/表单未保存确认，以及规则表普通列排序不得破坏实际执行优先级；（2）确立全站唯一顶部居中悬浮消息体系（6 级留存：`4s/5s/10s/15s/持续/任务中`、悬停暂停、同类去重、不挤占布局），禁止各业务页重复维护局部操作结果 `<el-alert>`，危险操作统一采用独立确认弹窗；（3）组件默认简洁名称统一为 **`Omnia`、`PaoPaoDNS`、`Sub-Store`、`cloudflared`、`DDNS`、`Docker`**（保留组件中心自定义显示名能力且不改变内部 `id`），安装/配置/运行三态分离；（4）建立 `OBJ-08` 多库与系统资源更新公共契约：每库独立完整可编辑下载 URL + 备用 URL 顺序（严禁前后端自动拼接改写 URL，不拆分 GitHub 仓库/分支/路径/CDN 字段）、独立直连/代理出站（默认直连不依赖 Omnia）、可达性与格式测试、默认每周远程自动更新、整体/单库更新、3 版原子回滚与单库故障隔离；默认国内双栈候选源（`gaoyifan/china-operator-ip` `china.txt`/`china6.txt`）标记为待实测验证候选，未实测前不宣称生产可用。 | 已确认正式生效；待授权后在 `UI-ALIGN-02`～`04` 分批落地 |
| D86 / UI-D44（设备配置时区统一口径、IP 库按来源独立出站与 UI-ALIGN-03A 优先次序修订） | 2026-12-16 | 经 `UI-ALIGN-01-R` 人工审查正式补充并修正：（1）**全局时间规范**：全站统一采用**设备配置时区**（默认 `Asia/Shanghai` UTC+8，可在系统设置修改），而非浏览器本地时间；日志、监控、告警、计划任务、更新时间及时间组保持统一解释，时区变化不重写历史时间且不引发计划任务重复执行；（2）**OBJ-08 来源出站与校验分层**：每个下载来源（主来源与备用来源）独立选择直连或代理出站，来源测试采用该来源自身出站，代理不可用严禁降级直连；内容未变化不生成重复版本；明确区分 CIDR/地址族/异常覆盖校验、本地 SHA256 内容指纹与上游可信摘要/签名验证；（3）**交互与成熟度细化**：悬浮消息最多 3 条且严重错误不可挤出、保存失败保留编辑内容、区分登录 401 与会话过期 401、保留页内持续性业务警告、大数据列表采用有界查询；`FEATURE_GAP_MATRIX.md` 建立全部 91 项独立编号并严格区分 `L4-Stage`/`L4-Full`/`L5`/`L6`，确认 `POL-02` 仅主备不做负载均衡、`SYS-08` 采用 `age` 认证加密；（4）**实施顺序调整**：`UI-ALIGN-02` 完成后优先执行 `UI-ALIGN-03A`（`OBJ-08` 多库远程更新专项），再依次推进 `03B`/`03C`/`03D`/`04`/`L5`。 | 已确认正式生效；进入 `UI-ALIGN-02` 实施 |
| D87（产品命名与兼容边界：Nexvia 与 NexProxy） | 2026-12-16 | 正式明确产品品牌命名：**Nexvia** 为基础软路由操作系统，**NexProxy** 为原 Omnia 迁移后的独立代理应用。保留原 `miozen/Omnia` 仓库作为只读业务迁移参考，保留历史名称、提交及决策记录；产品更名不改变既有业务功能、`sing-box` 二级分流策略及 `PRF-04` 迁移范围；**本轮不全局替换**现有软件包名（`nexvia-omnia`）、进程名、服务名、数据目录、Socket 与稳定应用 ID（`omnia`），后续在 `NexProxy` 专项单独设计兼容迁移、数据继承及升级回退方案。 | 已确认正式生效 |
| D88（组件中心定位：Nexvia 统一软件中心） | 2026-12-16 | 组件中心保留在系统管理下，定位为 Nexvia 统一软件中心，借鉴 OpenWrt / iStoreOS 软件安装与服务使用分离理念及 1Panel 通用 Docker Compose 编排方式，统一提供在线仓、离线包安装、安装/更新/卸载、版本依赖管理、部署配置、运行状态/日志、生命周期与独立备份恢复；明确不复刻第三方界面、不建设通用服务器管理面板、商业应用市场、评分系统或云端平台。 | 已确认正式生效 |
| D89（统一应用扩展与零核心修改接入契约） | 2026-12-16 | 建立长期可维护的统一应用开发、部署及接入契约（[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)）：未来遵循契约的自研应用可在**不修改 Nexvia 核心代码、不重新编译基础系统、不重制基础 ISO** 的前提下完成安装、运行、使用、更新、备份恢复及卸载；底层新能力须经受控版本化接口扩展，禁止绕过权限或接管核心网络。统一管理规范但不强制单一部署技术（自研优先 DEB 也支持 Compose，第三方沿用成熟方式，PaoPaoDNS/Sub-Store 采用通用 Compose 管理，Docker 按需启用，NexProxy 为带受控二级分流协作契约的独立 DEB）。 | 已确认正式生效（设计草案待审阅冻结） |
| D90（应用服务菜单组织与前端隔离红线） | 2026-12-16 | 将现有「可选业务」导航分组规划为 **「应用服务」**：固定 `代理服务`（NexProxy，未安装提供安装引导）+ 动态 `扩展服务`（仅展示已安装且声明管理入口的应用，安装自动注册、卸载即撤销，未安装普通应用不长期占位）；组件中心保留在系统管理。PaoPaoDNS 部署管理与系统 DNS 服务引用保持边界、不维护双套重复配置。严禁不可信第三方脚本直接注入 Nexvia 核心管理后台，不提前引入复杂动态前端插件运行时。 | 已确认正式生效（`APP-05` 落地） |
| D91（在线/离线交付形态与 Docker 离线包红线） | 2026-12-16 | 支持基础系统 ISO、独立组件离线安装包、以及包含指定可选组件的离线 ISO；NexProxy 可作为可选独立 DEB 内置于 ISO 离线仓但默认不装、不成为基础系统依赖；Docker 应用的离线安装包**必须包含**所需镜像离线文件、Compose 配置及必要依赖（或可从已验证本地仓获取），严禁将单独 Compose 文件视为完整离线安装包。保留 NexProxy 内部 `sing-box` 稳定版/测试版与在线/离线快照选择能力，保留后续 `APP`、`NexProxy`、`INST`、`UI-REFINE` 四条独立研发轨道。 | 已确认正式生效 |
| D92（硬盘容量产品化统计口径、安装体验继承与逐页术语精修，`Nexvia-DISCUSSION-ADDENDUM-2026-12-16` 核对纳入） | 2026-12-16 | 逐项核对 `Nexvia-DISCUSSION-ADDENDUM-2026-12-16.md` 并纳入以下已确认要求：（1）**系统盘整体容量统计**：普通界面统一称「硬盘」（`G` 单位，无 16GB 硬限制），统计物理系统盘与其文件系统的真实对应关系，跨盘数据单独列出，正确处理 EFI/独立分区/保留空间/未分配/swap/元数据，**严禁重复计数 Docker Overlay、bind mount 与 tmpfs**，不做逐文件周期扫描，未知值如实显示；`INST-05` 须实测记录各阶段真实磁盘占用基线；（2）**独立安装体验**：Nexvia 主品牌/Debian 底座，复用离线 Debian 安装器并隐藏底层账号/镜像源/包选择，本地绑定 WAN/LAN 须继承至 Web，物理口绑定仅显物理网卡，严禁自动擦盘，物理显示器验收中文控制台（保留救援/英文回退/串口）；（3）**逐页面精修与安全边界**：去除标题长括号与内部实现文案（不放松完整 URL、独立出站与零降级底层约束）；明确普通 DEB/Compose 非安全沙箱、应用入口区分管理 URL 与服务端点、不凭退出码认定可用、不盲目自动更新全部应用、初期推荐 GitHub 托管索引且不要求专用 SDK。 | 已确认正式生效 |
| D93（产品品牌大小写统一：NexVia 与 NexProxy） | 2026-12-16 | 正式确认产品品牌统一大小写：**NexVia**（基础软路由操作系统）与 **NexProxy**（原 Omnia 迁移后的独立代理应用）。后续 Web 品牌标识、ISO 引导、安装向导、本地控制台及现行产品文档统一采用上述拼写；原 `miozen/nexvia`、`miozen/Omnia` 仓库、历史文档与历史提交保持原样，不做全仓机械替换；不改变原业务范围与网络架构。 | 已确认正式生效 |
| D94（离线软件安装自主权与六级信任分类） | 2026-12-16 | 正式确认自研或第三方离线应用即使没有官方或可信发布者签名，也必须保留授权管理员确认风险后自主安装的能力，不得将签名设为所有离线安装的绝对强制条件。确立六级信任分类：可信签名通过正常安装；未签名离线包风险确认后允许安装；公钥未受信支持导入公钥或风险确认安装；签名无效/摘要不匹配/包损坏硬拒绝；平台/契约/依赖不兼容硬拒绝或提示解决依赖；敏感系统能力由独立权限策略管控、绝不因来源风险确认自动授予。风险确认须完整展示信息并记审计日志，不标记为官方签名且默认不自动信任未来版本；正式在线仓库继续强制可信签名校验，不引入云端注册或联网审批。 | 已确认正式生效 |
| D95（APP-01-R 三项技术决策收敛：D1 签名 / D2 独立来源 / D3 NexProxy 统一标识） | 2026-12-16 | 正式收敛 `APP-01` 三项关键技术决策：（1）**D1 签名**：应用仓索引、描述与清单推荐 `minisign`（具体验签库与格式在 `APP-04` 实测锁定），Debian APT 沿用既有签名机制，补齐公钥导入/轮换/撤销与离线验签，SHA256 仅证完整性不证发布者身份；（2）**D2 独立 Web 访问**：采用**独立浏览器来源（Origin）优先**（独立端口、独立域名或来源隔离受控反代），默认不将不可信第三方页面挂载于核心后台同源路径，明示独立端口≠统一鉴权并强化跨站与 WAN 隔离；（3）**D3 NexProxy 统一标识**：正式规划 `app_id=nexproxy`、DEB `nexproxy`、`nexproxy.service`、`/var/lib/nexvia/apps/nexproxy`、`/etc/nexvia/apps/nexproxy`、`/run/nexvia/nexproxy.sock`，在 `NexProxy` 专项前置实施统一命名及从 `omnia`/`nexvia-omnia` 的无损兼容迁移与回退方案（禁止双重安装/启动，本轮不实际改运行环境）。 | 已确认正式生效 |
| D96（APP-01-R 七项审查整改闭环：R01～R07） | 2026-12-16 | 完成 `R01`～`R07` 契约复审整改并建立追踪矩阵（详见 [APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md) §6）：明确三类 UI 接入与纵深防御边界（不宣称禁脚本即可彻底消除全部 XSS/CSRF）；确立 DEB 非安全沙箱与包-ID 强绑定；要求 Compose 在变量替换/`include`/`extends`/合并后的**最终展开配置**上执行安全检查并锁定 `.resolved.yml` 防 TOCTOU；拆清五类出站路径并禁止频繁切 `dockerd` 全局代理，将 Docker 独立出站可行性实测列为 `APP-03` 前置门禁；补全机器可校验 Schema、Debian/SemVer 版本区分及 4 套示例；拆清安装/启用/运行/健康四态、断电恢复与三类回退边界，将固定 `1024 MiB` 门槛调整为可配置/待验证推荐策略，重申基础路由自治≠允许 `strict_proxy` 静默降级。 | 已确认正式生效（设计基线待审阅冻结） |
| D97（独立全系统审查前真实成熟度重定界与旧 nexvia-omnia 退出条件） | 2026-12-16 | 按 `ENG-D02`/`ENG-D03` 完成 `INST-05`、`APP-02`～`06` 与 `NexProxy`（`O01`～`O04`）诚实复审（详见 [PRE_INDEPENDENT_AUDIT_STATUS_2026_12_16.md](reviews/PRE_INDEPENDENT_AUDIT_STATUS_2026_12_16.md)）：（1）确认 `nexvia-0.20.0-rc1-debian13-amd64.iso` 已保存至 `D:\00_Inbox\` 并复核 SHA256 一致；（2）明确披露并追踪三项未关闭 P1 实现缺口：`GAP-APP-01`（动态应用宿主机真实 `dpkg`/`compose up` 执行驱动）、`GAP-APP-02`（`SYS-03` 软件中心新版前端交互）与 `GAP-NP-01`（`NexProxy` `O01`～`O03` 尤其 `PRO-01`～`10` 完整业务界面），严禁以 API/单测冒充 `L4-Stage` 运行态闭环；（3）明确旧 `nexvia-omnia` 退出正式发行 ISO 的条件：须在 `O01`～`O03` 闭环且 `debian:trixie` 实测 `nexvia-omnia` → `nexproxy` 无损升级与回退通过后正式移除。 | 已确认正式生效（停在独立全系统交叉审查关口） |
| D98（NexVia 与 NexProxy 单仓库模块化研发边界） | 2026-12-17 | 正式确认 NexVia 基础软路由与 NexProxy 独立代理应用继续在 `miozen/nexvia` 单仓库中开发维护，暂不创建独立 NexProxy GitHub 仓库；原 `miozen/Omnia` 仓库（经 `NP-00` 核验最新 `origin/dev` 为 `78ad0860bf6959a59dc4211dd4a5f732a0156388`）只读保留作为原始业务与迁移基准，不向其推送任何迁移代码。NexProxy 必须保持独立业务设计、独立源码模块、独立守护进程、独立数据目录、独立构建入口、独立 DEB 打包、独立发布与独立升级，仅通过版本化公共契约（`internal/contract/` 与 `APP-01` 契约）接入 NexVia，不直接修改或依赖 NexVia 核心数据库及内部网络实现，同时保持未来按需拆分为独立仓库的清晰架构边界。 | 已确认正式生效 |
| D99（NexProxy 及契约应用独立构建、发布、前端交付与升级契约） | 2026-12-17 | 正式确认 NexProxy 及未来符合 `APP-01` 契约的自研应用具备完整独立交付与升级能力：（1）GitHub Actions 支持独立构建和发布 `nexproxy.deb` 及对应 `app-manifest.json`、SHA256、minisign 签名、兼容范围与更新说明，通过 GitHub Releases 及标准应用仓契约分发；（2）**独立业务前端交付**：NexProxy 自身业务前端随 `nexproxy.deb` 独立打包交付（`/usr/share/nexvia/apps/nexproxy/web/`）并通过受控应用网关/独立来源提供访问，修改或升级 NexProxy 业务页面无需重新编译 NexVia 核心系统、无需重新构建核心前端、无需重制 ISO、无需重装系统，且不削弱浏览器来源隔离、核心会话保护与应用认证要求；（3）NexVia / NexProxy / `sing-box` 三方独立版本管理；默认自动检查更新、由管理员手动确认安装（不默认静默自动升级运行中代理），保留独立出站选择、签名/摘要校验、兼容检查、升级前自动备份、健康检查与失败回退；（4）升级/重启期间允许代理短暂中断，但基础路由与 NexVia 管理访问保持正常，且 `strict_proxy` 严格代理流量不得静默降级直连；（5）ISO 内置的 `nexproxy.deb` 仅为可选离线安装包，不限制后续在线或离线独立更新；不为 NexProxy 建设专用更新平台。 | 已确认正式生效 |
| D100（四类独立更新体系与 NexVia 基础系统在线/离线升级安全契约） | 2026-12-17 | 正式确立 NexVia 四类严格解耦的更新体系：（1）**NexVia 基础系统版本升级**（`SYS-06`，独立 `nexvia-base_<ver>_amd64.deb` + `nexvia-release-index.json` + `minisign` 签名，支持稳定/测试通道、可配置源地址、独立直连/严格代理出站与离线包上传，无需重制 ISO 或重装系统）；（2）**Debian 底层软件与内核更新**（`SYS-05`，APT 可信仓，保留运行内核与至少 2 个内核，禁止自动重启）；（3）**NexProxy 与其他独立应用升级**（`SYS-03` 软件中心）；（4）**IP 地址库、规则集等数据资源更新**（`OBJ-08`/`PRO-07`）。核心系统升级**强制要求受信任官方 `minisign` 签名与 SHA256 完整性校验**，严禁使用普通未签名离线应用的风险确认授权绕过核心系统签名校验；默认由管理员手动确认安装、升级前自动备份核心配置、升级或健康检查失败自动回退、需要重启时由管理员选择立即或稍后重启；明确区分配置回退、版本回退与数据回退，不引入 16GB 硬盘固定上限。 | 已确认正式生效 |
| D101（独立交叉审查整改治理、历史任务重开与现场故障单独编号） | 2026-12-17 | 正式采纳 Codex 独立全系统交叉审查报告（基线 `7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`，归档于 [CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)）及原始 18 项问题编号（P0 1、P1 13、P2 4、P3 0；另含 4 项独立证据缺口与 2 项待核实风险）：（1）按 `AUD-R00`～`AUD-R07` 分阶段实施整改，完成全部整改与独立复审前禁止构建新版 ISO 或开展物理机正式验收/发布；（2）依据审查结论重新打开 `APP-R01`/`R02`、`NP-03`～`05`、`INST-R`，将 `NP-01`/`02` 记为 `CONDITIONAL PASS`、`UPG-REV` 记为“已有部分实现，独立审查未通过，待整改”，保留既有代码与历史报告原样不篡改；（3）单独登记新增 N3710 真实物理机运行故障 `AUD-FIELD-001`（长时间运行后 LAN DHCP 地址分配异常，P1，根因 `UNKNOWN`，不计入原始 18 项），须通过现场取证与针对性稳定性验证后关闭；（4）统一整改追踪矩阵见 [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md)。 | 已确认正式生效（当前处于 `AUD-R00` 治理收口，待授权进入 `AUD-R01`） |
| D102（NexProxy 官方同源受控入口与第三方独立 Origin 边界裁决） | 2026-12-17 | 用户正式裁决采用方案 A：（1）官方可信签名的 `NexProxy` 采用受控同源 `/app-ui/nexproxy/` 入口，保留 NexVia 核心后台统一管理入口，并在 `AUD-R05` 移除承担重复正式业务的核心内嵌 NexProxy 前端；`NexProxy` 继续独立构建、打包、发布、安装、升级与回退；（2）第三方非官方 Web 应用一律采用独立 Origin；（3）官方同源应用明确属于核心管理后台的可信代码边界，仍须满足真实会话、CSRF、角色权限、静态资源实路径防穿越、CSP 与可信签名制品要求，不得将签名验证或 CSP 单独宣称为完整浏览器安全隔离。 | 已确认正式生效（前端架构迁移归属 `AUD-R05`） |
| D103（72h/168h 长期稳定性正式门禁与 AUD-FIELD-002 现场维护故障登记） | 2026-12-17 | （1）正式确认 **72 小时基础连续运行验收**（隔离真实服务与网络拓扑）与 **168 小时最终长期运行验收**（获授权 N3710 实机及正式候选制品）作为 `AUD-FIELD-001`、`AUD-R07` 及正式物理机验收的稳定性门禁；允许短租约及故障注入加速覆盖 DHCP 生命周期，但不得替代真实长稳验证，严禁以周期重启掩盖故障；（2）单独登记新增现场问题 `AUD-FIELD-002`（SSH 公钥无法保存及 Debian 底层维护入口异常，P1，根因 `UNKNOWN`，主归属 `AUD-R01`，发布阻断项，不计入原始 18 项），明确要求同时支持 SSH 公钥认证与密码认证。 | 已确认正式生效 |

## 历史 FIX 整改执行决策

以下保留历史方案与有效成果。当前执行顺序、开发主体和任务门禁以 BASE-D01 至 BASE-D11 为准。

| 编号 | 日期 | 决策 | 当时状态 |
|---|---|---|---|
| D104（FIX-REV 定向增量整改治理、隔离 Debian 13 集成测试环境与双执行端独立复核机制） | 2026-12-17 | 采纳 Codex 第二轮独立全系统交叉复审报告（基线 `57878c38e520a263e6f592795124d9de0e1fb757`，归档于 [CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) 与 [CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md](reviews/CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md)，裁决：0/18 项完整关闭、RC2 ISO 构建准入 FAIL、正式发布 FAIL）：（1）保留原始 18 项问题编号与 `AUD-R00`～`AUD-R07` 已有有效子项成果，采用 **`FIX-00`～`FIX-08`** 定向增量整改方案；（2）在 `tests/integration/debian-vm/` 建立可复用、与生产网络完全隔离的 Debian 13 (`trixie`) amd64 KVM 集成测试环境（真实 systemd/TUN/netns/dockerd/多虚拟网卡/快照回退），VM 磁盘与临时密钥严格位于仓库外；（3）在 `tests/audit_repro/` 固化第二轮复审 `T5`/`T6`/`T8` 等价复现实验，对未修复缺陷如实记录失败，严禁弱化断言或无理由 Skip；（4）实行双执行端 Git 协作：每批次在独立 `feature/fix-XX-*` 分支完成自验并推送后标记 `READY_FOR_REVIEW`，**未经 Codex 针对同一候选完整 SHA 独立复核 PASS 不得合入 `dev`**，执行端不得自行将问题标为 `CLOSED`；（5）修正交接记录中首轮报告 56 字符截断摘要偏差（`REAUD-P2-001`），完整 64 字符 SHA256 为 `bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1`；（6）继续维持 RC2 ISO、N3710 168h 实机长稳与 J4125 生产切换原授权门禁。 | 已确认正式生效（当前执行 `FIX-00`，完成后停在 `READY_FOR_REVIEW` 等待 Codex 复核） |
| D105（本地 Codex 独立审查运行模式与共享/隔离资源边界） | 2026-12-17 | 自本轮起，所有后续独立审查与定向复核统一由**本地 Codex**执行，不再依赖云端 Codex 运行环境；维持 `FIX-00`～`FIX-08` 计划、原始问题编号、关闭条件与独立复核门禁不变：（1）允许整改执行端与本地 Codex 共享同一开发机、WSL2/KVM 底座、只读固定版本 Debian 来宾镜像（`20261209-2687`）、固定配方 QEMU 镜像（`Dockerfile.qemu`）、Go/npm 只读依赖缓存及仓库内标准测试脚本；（2）强制按 `NEXVIA_VM_INSTANCE` 隔离 Git 工作区、VM 实例、可写 overlay 磁盘、运行状态、容器名、管理端口、测试网络（默认 `restrict=on` 出站阻断 + 独立 `mcast` 端口）、快照、临时凭据与证据目录；（3）独立审查端必须从固定候选完整 SHA 创建自身测试实例独立验收，严禁直接复用整改执行端测试结果；（4）所有脚本与交接文档禁止写死个人用户名、私人缓存目录或仅当前会话可访问的临时路径。 | 已确认正式生效（适用于 `FIX-00` 增量复核及 `FIX-01`～`FIX-08` 全部后续批次） |

## 基础软路由产品主线重置（2026-12-17，用户正式确认）

| 编号 | 当前决策 |
|---|---|
| BASE-D01 | 采用五阶段产品主线，优先交付好用、稳定的家庭 Debian amd64 软路由。增强网络、扩展应用及高级运维按阶段叠加，基础运行保持独立。 |
| BASE-D02 | 保留原始 18 项审查编号、严重程度、原件和裁决，按产品阶段重新分配。跨阶段问题逐子项记录。 |
| BASE-D03 | 历史 `FIX-00：整改治理及真实集成环境` 至 `FIX-08：全系统集成及最终独立复审` 不再作为执行顺序。原分支、有效成果和复核结论保留。 |
| BASE-D04 | 解除 `FIX-00：整改治理及真实集成环境` 的全局前置约束。按产品任务建设所需的安全隔离与测试基础设施。 |
| BASE-D05 | 采用 [当前计划](CURRENT_PLAN.md) 的十项基础软路由开发任务。 |
| BASE-D06 | 采用 [当前计划](CURRENT_PLAN.md) 的家庭软路由实际使用验收清单。 |
| BASE-D07 | 保留 D103 的 72 小时隔离长稳与 168 小时实机长稳，现场根因未取得证据时保持 UNKNOWN。 |
| BASE-D08 | 仍有安全缺陷的可选应用安装、更新及同源入口暂由服务端关闭。显式严格代理持续禁止自动降级直连。 |
| BASE-D09 | 由 Codex 作为当前唯一开发执行主体。任务采用代码自审、定向回归及真实运行证据，停止两个 AI 逐批交叉整改。 |
| BASE-D10 | 本轮执行 `BASE-01：基础功能收口、可选组件隔离、独立基础制品` 和 `BASE-02：配置事务、试生效、持久化及失败回退`。各任务自验达到门槛后可合入 dev，推送授权分支。完成后由用户评价并确认后续接管。 |
| BASE-D11 | 2026-12-22 用户确认 test5 的 72 小时隔离长稳 FAIL；完成必要 WAN/DNS 定向整改、真实回归与无人值守可靠性措施后，用同一固定候选源码及同一份基础测试 ISO 并行开展 `BASE-09：基础系统集成、安装制品及隔离长稳` 的连续 72 小时和 `BASE-10：N3710 实机测试及长稳` 的隔离连续 168 小时。两轨均通过后方可收口基础软路由，实机由用户手动全新安装，J4125 生产及后续开发阶段继续待授权。维持原始失败证据、严格出站、原生双栈与 Debian 默认硬件参数，系统持久日志及休眠禁用使用原生 systemd，禁止自动重启掩盖故障。 |

2026-12-23 用户补充 BASE-D11：确认 `BASE-10：N3710 实机测试及长稳` test7 现场 IPv6-PD 与级联路由专项审查结论，授权将必要的本机 IPv6/PD 独立出站、单 IPv6 WAN 健康误判、运行态读取故障和状态展示修复及真实隔离回归纳入 test8。保留原生 PD、零 NAT66、严格出站及 networkd 原生实现，暂不开发无 PD 的 Relay、NDP Proxy 等兼容模式。保留同一 test7 双轨验收原安排及证据，实机由用户操作，新候选 ISO 锁定及双轨重新计时仍待后续决定。

2026-12-18 用户确认 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 采用单活 PD 主备切换。各 WAN 保留独立 DHCPv6-PD 租约和地址族健康检测；切换时核验备用前缀及实际 LAN 配置，弃用旧前缀，保持原生 IPv6、零 NAT66 与源前缀/出口一致。运行态选路及 PD 更新在同一配置事务控制边界内完成。允许旧连接中断，失败时拒绝不兼容出站。完成实际切换、回切及恢复验收后按原授权连续推进至 `BASE-08：SSH、本地维护、备份及恢复`。

## DOC-MERGE-01：NexVia 正式项目文档合并与参考审查收口

用户确认 REF-01～REF-04（含REF-02A）及限制，接受 REFERENCE_DESIGN_FINALIZED_WITH_LIMITATIONS，正式结束参考审查。沿用已确认标识，保留原D、BASE-D、ARCH-D、UI-D及历史裁决。

| 标识 | 已确认决策 |
|---|---|
| REF03-P01 | 方案B，四区段12模块，原ID和链接兼容 |
| REF03-S01 | D100及UPG-REV四类更新、独立NexProxy及原UPG-01～05阶段验收 |
| REF03-S02 | OPS-01～09完整继承，快捷配置唯一、线路分层、诊断包、重启/WOL及恢复 |
| REF03-S03 | F41.1～3三类重启、F47.1 WOL/F47.2其他按需服务细化原规划；F35方案B、F49、F08.2延期；F08.1技术核查 |
| REF03-S04 | WAN自身IPv6、单活PD及LAN委派独立，原生双栈及零NAT66 |
| REF03-S05 | ENG-D02/03、L1～L6不变，逐批实际执行及验证闭环 |
| REF04-M01 | 纠正11为12模块，完整结构非基础候选全部可见 |
| REF04-M02 | 软件中心不依赖Docker、BASE-D08写门禁、故障包统一诊断及快捷入口 |
| REF04-M03 | 解析及流量路径独立，明确未知及严格约束，不静默放宽；普通未命中沿默认及D56限定回退 |
| REF04-M04 | R01～13逐项承接、证据及验收关闭条件；相关不等于覆盖 |
| REF04-M05 | 完整继承[原UPG/OPS决策](reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md)，不以摘要弱化 |

BASE-D01～11现行主线优先于历史D101/D104/D105执行顺序/双执行门禁，保留原18/40项、91功能、66验收编号及证据。A～H仅后续规划标签，新增独立功能/任务0。仅授权合并文档，不授权源码、测试或Git写操作。独立 REF-01～REF-04（含REF-02A）保留于本机 ~/projects/nexvia-reference/，本轮报告 DOC-MERGE-01 同目录，原始资料不上传。

2026-12-25 用户补充 BASE-D11：接受 test7 固定候选隔离72h PASS，BASE-10：N3710 实机测试及长稳仍待完整证据和验收。暂缓新正式 ISO 及新双轨计时；授权 BASE-09：基础系统集成、安装制品及隔离长稳、BASE-10：N3710 实机测试及长稳 范围内按 R01～R13 进行具体问题整改与独立真实回归，REF未来规划继续延期，固定下一正式候选须经后续授权。不操作 N3710/J4125 或正式测试实例，不合入 dev。

2026-12-25 用户补充 BASE-D11：授权 R05 域名关联整改及有关 DNS 正确性修复，采用两个独立 dnsdist 实例实现客户端入口和上游调度，继续使用 dnsmasq、Unbound；保持严格出站、原生 IPv6、零 NAT66，独立验证通过后复核下一正式候选准入。暂不构建正式 ISO，不操作 N3710/J4125，不改变正式双轨证据。

2026-12-26 用户授权：锁定 test8 统一正式测试候选，提交推送任务分支，构建统一测试 ISO；真实安装冒烟及监测脚本验证后启动 BASE-09：基础系统集成、安装制品及隔离长稳 72h，并准备 BASE-10：N3710 实机测试及长稳 168h。保留默认内核参数，由用户手动安装 N3710，不操作物理设备/生产网络、不提前合入 dev。原 test7 隔离 PASS 及实机 FAIL 保留。

2026-12-27 用户补充 BASE-D11：原则确认 DNS 后续设计方向，包括 DHCP 按 LAN 显示及自定义下发 DNS、系统多协议上游及授权主备、PaoPaoDNS 独立引用、NexProxy 通过自身 sing-box 配置文件引用 DNS、DNS 本地/公网分支化及成熟组件优先复用，保持 R05、严格出站和加密禁止降级。先完成 `BASE-06：基础 DNS、上游切换及线路诊断` 的 test8 已发现故障定位、必要修复及真实回归，再确认进入架构整改；本轮只授权第一阶段，不实施上述后续结构与界面改造，不更改实际运行制品、不构建新 ISO。

2026-12-27 用户补充 BASE-D11：正式确认并授权 `BASE-06：基础 DNS、上游切换及线路诊断` 第二阶段。DHCP 逐 LAN 显示与自定义下发 IPv4 DNS、独立 IPv6 RDNSS；系统 DNS 上游按 UDP/TCP/DoT/DoH 显式协议及授权主备配置，PaoPaoDNS 可独立选择端点，NexProxy 通过自身 sing-box 配置文件引用 DNS。保留 R05 逐客户端实际响应与 TTL、严格出站、禁止加密静默降级、基础系统独立；优先通过公网/本地分支及统一公网缓存简化，现有 dnsdist 独立入口与调度的权限边界在未证明单进程可等效隔离前保留。授权独立 Debian 回归、更新权威文档，不操作物理设备、不修改正式长稳对象、不构建新 ISO。

2026-12-27 用户补充 BASE-D11：接受 DNS 第二阶段整改成果，授权继续 `BASE-06：基础 DNS、上游切换及线路诊断` 网络配置重应用恢复延迟，以及 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` networkd IPv4 地址冲突回移的正式软件包集成和必要基础系统回归，完成后复核下一正式候选准入。不构建新 ISO、不操作 N3710、不改变现有正式长稳对象。实施采用保留未变更 networkd 文件、普通编辑原生 reload、明确物理角色变化保留激活机制；回移随基础软件包交付，保留 Debian 原包和私有 ABI 精确匹配检查，安全更新不锁版本，失配使用官方可执行文件并明确记录冲突恢复待重新验证。

2026-12-29 用户确认 `SYS-03：组件管理中心` / `SYS-04：Docker 管理` / `SYS-05：Debian 软件源及更新` 产品交互与能力边界修订（记为 `SYS-D01`）：
1. **Docker 归位为系统公共能力**：除离线兜底外，支持在 `SYS-03` / `SYS-04` 直接通过已配置的 Debian 官方/镜像软件源（APT）一键在线安装，保持 `bridge-nf-call-iptables=0` 隔离，不强迫使用离线包清单。
2. **可选应用在线拉取与风险确认**：支持在 Web 界面直接通过 URL / GitHub Release 链接在线拉取 `.deb` 并自动解析元数据与 SHA256（遵循所选直连或严格代理出站），无需先手动下载再离线上传；可选应用不强制要求用户手填 `minisign 签名 URL` 或 `app-manifest.json`，无签名时通过清晰风险确认流由超级管理员显式确认风险后安装（仅 `SYS-06：产品版本升级` 核心底座继续强制签名校验）。
3. **Compose 纯 YAML 部署**：`SYS-03` Compose 部署简化为「应用名称 + 纯 Compose YAML」主流程，移除独立 `.env` 环境变量输入框，所有环境变量与端口均在标准 Compose YAML 中直接配置，非必填高级选项默认折叠。
4. **Debian 软件源列表管理**：`SYS-05` 升级为结构化软件源列表，内置 Debian 官方源与常用国内镜像源（清华 TUNA、中科大 USTC、阿里云、腾讯云）快捷预设，支持超级管理员增删改启停并在保存时自动校验与失败回退。
5. 上述修订继续遵循 `BASE-D08` 基础版写门禁、`D60`/`D69` 可选组件不作为基础路由依赖，以及 `SYS-06` 核心升级强签名边界。

2026-12-29 用户确认全站 UI 术语专业化与交互规范统一（记为 `UI-STD-01`）：
1. **代理组件统一称呼**：面向功能入口统一称「代理服务」，面向具体独立代理组件/安装包统一称 **「NexProxy」**，全站 UI 面向用户文案清除历史称呼 `Omnia`（底层既定 API 路径与源码目录保持兼容不改名）。
2. **出站策略短标签 + 安全旁注**：所有下拉选项、表格列与标签统一简化为 **「直连」** 与 **「代理」**（自定义分流第三项为「遵循默认」），并在表单旁注/提示条保留“选择「代理」时，若代理不可用将报错中止，不会自动降级直连”的安全语义。
3. **按钮与状态全中文化统一**：刷新按钮统一为「刷新」；原始英文运行/任务状态枚举（`not-installed`/`IDLE`/`SUCCEEDED`/`FAILED`/`ROLLED_BACK`/`IN_PROGRESS` 等）全站映射为中文状态徽章；长文本表格列统一 `show-overflow-tooltip` 防窄屏裁剪；暗色终端框统一全局 `.nx-terminal-box` 样式并解除剩余固定小高度限制。

2026-12-29 用户补充 BASE-D11：正式接受 `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 虚拟机连续72h PASS，授权归档及更新项目文档、对当前任务分支执行 Go race、Web、OpenAPI 零差集与 BASE-D08 门禁自审。保留容器和原始证据，`BASE-10：N3710 实机测试及长稳` 168h 及同候选双轨收口条件仍适用；暂不构建新 ISO、合入 dev。验收及下一候选准入自审记录见 [正式验收报告](reviews/BASE09_TEST8_ACCEPTANCE_2026_12_29.md)。

2026-12-29 用户补充 SYS-D01 / BASE-D11：授权对 `SYS-03：组件管理中心`、`SYS-04：Docker 管理`、`SYS-05：Debian 软件源及更新` 三项准入问题定向整改、真实隔离 Debian 故障注入恢复、全量回归与下一候选准入复核，并提交推送当前任务分支；保留固定 test8 容器及原始证据，暂不构建新 ISO 或合入 dev。专项执行结果见 [整改及准入复验报告](reviews/SYS_D01_CANDIDATE_GATE_REMEDIATION_2026_12_29.md)，BASE-D08、双轨验收及设备授权边界继续适用。

2026-12-29 用户补充 BASE-D11：确认切换至 test9，授权锁定当前统一候选、构建 DEB/测试 ISO、真实安装冒烟及启动 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h，提供同份 ISO 供用户全新安装 N3710、重新起算 `BASE-10：N3710 实机测试及长稳` 168h。保留 test8 72h PASS、旧实机未完成记录及原始证据；不同候选时长不累计。授权更新文档提交推送当前任务分支，不操作 N3710/J4125、不合入 dev 或发布。固定候选见 [test9 记录](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。


2026-12-30 用户补充 BASE-D09 / BASE-D11：指定 Antigravity 接续 test9 长稳期间的其他开发任务及现场问题修复。固定 test9 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h 与 `BASE-10：N3710 实机测试及长稳` 168h 继续由已启动的独立脚本运行；LAN 缺少 IPv6-PD 暂按现有拓扑环境限制记录，仍待完整双栈验收。新开发沿当前任务分支开展，使用独立 Debian 环境验证并保留旧候选证据，适用 BASE-D08 服务端门禁及原有权限与严格出站边界。当前不授权替换运行中的固定制品、构建新正式 ISO、操作 N3710/J4125、合入 dev 或开启发布流程；后续候选锁定、双轨裁决和新阶段准入按用户确认。现场问题及优先任务见 CURRENT_PLAN/HANDOFF。

2027-01-01 用户确认 NexProxy 策略组由配置模板独占，独立策略组 UI 不迁移；ZA 固定内置 v3.22.0，禁止任意同源资源安装。授权 Codex 顺序实施专项整改、独立复验、全面审查此前 Antigravity 交付，并按批次更新文档、提交推送当前迁移分支。固定双轨、BASE-D08、设备/ISO/dev 合入边界保留。实施清单见 [专项整改实施清单](reviews/NEXPROXY_ANTIGRAVITY_REMEDIATION_PLAN_2027_01_01.md)。


2027-01-02 用户确认 BASE-D11 下的固定 test9 BASE-09：基础系统集成、安装制品及隔离长稳 72h PASS，BASE-10：N3710 实机测试及长稳 168h 仍运行。已只读核对并归档终态 summary，详见 CURRENT_PLAN/HANDOFF。固定候选与开发分支证据分别追踪，原合入和物理机授权门禁保持。

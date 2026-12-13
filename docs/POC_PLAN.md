# 私人软路由 PoC 验证计划与环境基线

版本：PoC v0.16｜2026-12-13｜PoC-01V/H N3710 Debian 13 实机 G1 验证与 Docker 前后对照完成（`poc/g1-network`）
依据：PRODUCT_REQUIREMENTS V0.75；UI v0.39；ARCH v0.07；TECH v0.06 §12；DECISIONS D01–80；原 AT01–12/TV01–12。
性质：独立实验计划和事实记录；不更改产品/UI/架构，不冻结生产栈，不是实测达标证明。未进行业务开发；13 项已完成 `W` 及/或 N3710 `V/H` 局部验证（均 `PARTIAL`，其余 53 项 `NOT RUN`，仍待 J4125 双设备兼容、冷启动及真实 `P` 宽带验收）。

## 1. PoC-00 目标与结论

用户授权进入 PoC-00。完成本工作区只读环境调查、原 Omnia dev 真实提交定位和初步业务/平台差异核对、隔离实验方案、版本锁定及证据模板。V0.02 已获取空闲 N3710 与在用 J4125 的基本硬件信息（§10）；实验机尚未部署及连通，不能完成 G0 实验准入。没有修改主机网络、安装依赖、创建 VM、读取真实订阅或改动 Omnia 仓库。用户不必先替换正在使用的爱快/OpenWrt 路由器。

| G0 项目 | 2026-12-12 实际状态 |
|---|---|
| 文档基线、候选路线、66 项阶段归属 | 已核对 |
| 开发与实验环境 | WSL/GitHub 本地工程准备通过；真实网络隔离实验机待准备 |
| 目标和实验硬件/网络拓扑 | 已获取两台设备基本硬件信息；N3710 裸机优先，详细硬件/实际拓扑与恢复环境待核对（§10） |
| Debian 实验版本 | 官方 13.8 amd64 安装入口已核对；尚无实际安装镜像及校验、包锁 |
| Omnia dev | 已通过 GitHub 只读查询真实分支提交，源文件基线已定位；完整源码归档和测试待实验机 |
| Omnia 业务迁移矩阵 | 初步源文件/文档级矩阵，逐字段 RPC/JSON 和测试 fixture 待补 |
| sing-box 核心 | 模板要求至少含 1.14 引入的 dns_mode 能力；实际二进制、构建标签、完整模板兼容未取得 |
| 第三方版本、许可 | 已建立锁定及许可清单规则；实际实验版本及许可核验未闭环 |
| 实验准备、控制台、快照、证据工具 | 已定义；尚未建立实际环境、未验证回滚 |
| 总门槛 | G0 尚未通过，G1 不开始真实网络变更；允许先准备隔离 N3710 实验机，不等待现用 J4125 切换 |

## 2. 开发、构建与实验环境边界

- 开发环境：Windows + WSL2（推荐 Ubuntu LTS amd64），原生 Linux 工作树；具备 Git、SSH、访问 GitHub 的能力。不同开发电脑的具体型号、系统补丁、临时工具版本和磁盘检查输出不作为产品约束。
- 构建环境：按对应阶段使用受支持且可复现的 Debian Stable amd64 基线；Go/Node 等工具及依赖待实际选型锁定，缺失或版本不合适按项目需要补充。具体工具链见 TECH、DEVELOPMENT。
- 网络实验环境：独立 Debian 实机或具备相应网络、权限及救援能力的隔离系统；一般开发容器/WSL 的纯逻辑测试不能代替网卡、PPPoE、PD、TUN、转发或断电恢复实测。
- 归档原则：不保存普通开发主机的环境盘点明细；正式 PoC 必须保存与测试因果及复现相关的实际目标内核、依赖、构建 SHA/hash、硬件/拓扑和测试证据。两者不混淆。

## 3. 实验环境设计（原 VM 方案，现为可选模拟/补充方案）

2026-12-12 用户提供空闲实体机，见 §10。优先采用 N3710 裸机作为 DUT，以下 VM 拓扑保留给对端模拟、自动化复测或缺少实体机时使用，不再将 VM 作为 DUT 的必要前置。

优先使用完整 Debian amd64 VM（Proxmox VE/KVM、VMware 或具备独立虚拟交换机与快照的 Hyper-V 均可），无需先购买第二台软路由。独立闲置真机也可，但仍须可从物理控制台恢复。WSL/Docker 可用于部分开发测试，不作为首要数据面验收环境。

建议初始资源：路由 DUT 2–4 vCPU、4 GiB RAM、32 GiB 虚拟盘、4 独立虚拟网口；实验对端按 1–2 vCPU、1–2 GiB RAM、8–16 GiB 盘起步，可依据宿主余量合并或减配。这些是实验规划值，不是生产最低要求或性能目标。

### 3.1 拓扑及启动顺序

```
      上游模拟 A                    上游模拟 B
 DHCP / 静态 / PPPoE / PD       DHCP / 静态 / PPPoE / PD
        | WAN-A 独立交换网络        | WAN-B 独立交换网络
        +---------- DUT ----------+
                 Debian amd64
                 |            |
             LAN1 / bridge  LAN2 / VLAN 测试
                 |            |
              Test Client 1   Test Client 2
                 |
         管理入口 10.10.10.1
       （独立的 VM 控制台用于救援）
```

- DUT 为实验路由器；WAN-A/WAN-B、LAN1/LAN2 是互不相连的虚拟二层网络，不桥接到真实家庭 LAN；虚拟 NIC 的 MAC/PCI 映射固定记录。VLAN trunk 需宿主交换机真实放行指定标签。
- G1 首步只需 DUT、WAN-A 和 Test Client 1；逐步加第二 LAN、WAN-B。完整实验由两上游与两个终端组成，可由独立 VM 或同一模拟机内严格隔离的网络空间实现，避免对端互通造成假阳性。
- WAN-A/B 分别提供可控接入、DNS、HTTP/UDP 服务和不同下一跳。用于 IPv4 的模拟公网测试采用 RFC 5737 文档地址网段；IPv6 ULA 用于本地控制，2001:db8::/32 仅作模拟前缀（不能证明公网可达或合法运营商源地址）；单 /64 PD 与 /56 多前缀、PD 变化、IPv4/IPv6 单族故障分别测试。不得将文档前缀宣告到真实互联网。
- LAN1 沿产品默认 10.10.10.1/24，DHCP .100–199；LAN2 实验例 10.10.20.1/24；若实验宿主/生产存在同网段，必须用隔离二层网络避免冲突。LAN2 不是新增默认配置。
- 真实外网测试必须由实验上游在严格隔离前提下提供临时 NAT/出站，禁止让 DUT 向真实网络出 DHCP、RA 或抢默认网关。准备阶段下载可在专用 VM 经宿主 NAT 单独完成，进入基线测试前拆除临时安装路径或明确划分所有权。
- 先创建干净 VM、从控制台安装并验证快照还原；记录初始磁盘和 NIC 绑定。测试期间至少保留 clean-install、G1-base 等快照或磁盘备份；不覆盖上一个已认可恢复点。虚拟机快照不是产品120秒回退功能的证明。
- G1 不安装 Omnia、不安装 Docker、不依赖 Web/SQLite，不使用真实订阅/密钥/IP库。只检验基础自治与最小配置恢复；后续按依赖加组件。G2 联合多WAN/分流，G3 DNS/组件，G4 管理控制，G5 真机与交付。
- 所有故障注入仅在隔离 DUT 及模拟对端；现有生产设备只允许经用户提供或授权的只读资料采集。真机断电、ISP重拨、固件/安装盘写入单独安排窗口和本地控制台。

## 4. 目标/实验机补充信息

G1 不要求目标路由实机已经到位，但必须有一个隔离可操作环境。以下不猜测真实配置。

| 优先级 | 信息 | 目前 |
|---|---|---|
| 立即 | 实验平台（PVE/KVM、VMware、Hyper-V、闲置主机等），是否有可建 VM 的电脑及可用 RAM/磁盘，后续通过何处运行 Codex/访问 VM 控制台 | 已提供 N3710 空闲实体机；实际安装权限、控制台和操作路径待确认（§10） |
| 尽早 | 现用软路由是裸机还是虚拟化、CPU 型号、RAM/SSD、物理网口数和速率、网卡芯片 | 两台设备核心规格已提供（§10）；现用部署形式及具体芯片待补齐 |
| G1 真机复测 | PCI ID、MAC 与端口位置（敏感标识可脱敏）、驱动/固件、UEFI、BIOS 来电自启、网卡 LED 支持 | 待真机；不由 VM 推断 |
| G1/G2 真机复测 | 当前接入方式（DHCP/PPPoE/静态）、宽带上下行、运营商、光猫管理网段、PD 是否存在及前缀长度、MTU | 待提供；不需要真实 PPPoE 密码 |
| G5 | 日常吞吐、并发、恢复时间和长稳目标、计划首版范围 | 待 G1～4 数据基础后确认，不提前定生产 SLA |

建议在实际实验机上通过只读命令收集：uname -a、cat /etc/os-release、dpkg --print-architecture、lscpu、free -h、lsblk、lspci -nnk、ip -br link、ip -br addr、ip -4 route、ip -6 route、ethtool -i <网口>、systemd-detect-virt、ls -l /dev/net/tun；按需收集 VM 配置/交换机连接图、版本清单和可达性。不要上传密码、token、订阅链接、完整公网 IP/MAC、真实访问日志或未脱敏配置。此处命令为采集提示，未在实际设备执行。

## 5. 软件及版本证据登记

截至 2026-12-12，Debian 官网 trixie 安装信息列出 13.8 amd64；选择其标准 netinst 作为实验候选，以实际取得并校验的镜像为准，并非最终定制 ISO 或永久点版本。可信入口：
- https://www.debian.org/releases/stable/debian-installer/
- https://www.debian.org/download
- https://www.debian.org/CD/verify

下载实际镜像、对应 SHA512SUMS 及签名，使用可信 Debian CD 签名公钥验证签名并校验镜像；只记录真实文件、哈希、签名校验和日期。固定 trixie/trixie-updates/trixie-security 的可信 APT 来源；不得把 stable 浮动别名长期当成可复现锁。执行实验时保留源、dpkg-query 完整版本、内核版本、必要固件/驱动、apt policy 及制品原始校验值；如需要精确重建，归档允许保留的包和依赖或使用有日期的可信快照源。安全更新另做新版本和回归，不为重现而关闭签名检查或让生产长期留在旧漏洞版本。

| 阶段 | 需要记录的版本/来源 | 当前锁定状态 |
|---|---|---|
| G1 | Debian installer/ISO SHA512；内核、systemd/networkd、ppp、iproute2、nftables、dnsmasq、ethtool、ca-certificates、tcpdump、conntrack、dnsutils、iperf3 及实验上游 PPPoE/DHCPv6 工具；如需对照 NetworkManager | 镜像选择建议，包未安装/未锁定 |
| G2 | GitHub Omnia dev 观测提交；sing-box 精确上游 tag/commit、二进制校验/架构、build tags、版本输出、Profile blob；china-operator-ip 及交叉核验库的原始数据日期/版本/来源/定义/校验 | Omnia SHA/模板 blob 已定位；其余待核验 |
| G3 | DNS候选 dnsmasq/Unbound/dnsdist，Sub-Store/PaoPaoDNS/cloudflared/DDNS上游版本、镜像 digest/发布资产、运行与更新渠道 | 按阶段锁定；不可推断已安装 |
| G4 | Go SDK、模块及 go.sum，Node/包管理器、Vue/TS/Vite/Element Plus lock，SQLite 库/驱动及版本、systemd 与 UDS/API 契约 | 候选未锁定 |
| G5 | Installer/simple-cdd/debian-cd、DEB、Docker/Compose、age、chrony、日志/任务依赖，固件及系统/产品/组件签名制品 | 候选未锁定 |

来源以 TECH v0.06 各阶段官方链接与实际发行资产为准。每个制品的记录字段必须包含：用途/候选或正式采纳、直接上游与来源 URL、精确版本/tag/commit、文件哈希或镜像 digest、架构及构建选项、签名与验证结果、许可证/SPDX 或实际许可文本、依赖及再分发条件、已知漏洞核验日期、适配风险/验证 ID。许可证需要按对应版本读取，不能凭项目名称猜测。G1 的包许可以该包实际 copyright/源码包记录为依据；G2/G3 逐个核实核心、原业务源码、第三方前端资产、规则数据和镜像；不在许可不清楚时引入或打包分发。允许后续阶段才安装相应组件，先于各阶段实际执行完成其版本、来源与许可门槛。

## 6. Omnia 源码初查与迁移基线

2026-12-12 通过已连接 GitHub 只读发现仓库 miozen/Omnia，默认 master，dev 存在，实际当前 dev 指向：
- [dev 观测提交](https://github.com/miozen/Omnia/commit/78ad0860bf6959a59dc4211dd4a5f732a0156388)
- SHA：78ad0860bf6959a59dc4211dd4a5f732a0156388
- [原模板](https://github.com/miozen/Omnia/blob/78ad0860bf6959a59dc4211dd4a5f732a0156388/profiles/main-profile.json) Git blob SHA：a292ada8e961362958062864d0c9e883e19f5f66。
- 原 README 定位 OpenWrt 25.12+ LuCI 插件；Makefile 包元数据 0.1.0-1，不等于运行 sing-box 版本；依赖 sing-box 未明确固定版本。
- 已读取相同 SHA 的 README、AGENTS、docs/ARCHITECTURE、docs/DECISIONS、docs/CURRENT_PLAN、docs/HANDOFF、docs/DEVELOPMENT、Makefile、main-profile、core/constants.uc、runtime.uc；未完整克隆或审查所有函数，也没有执行原仓测试。HANDOFF 自报历史测试通过、HEAD 写 Pending commit，当前 ref 以 GitHub 实查提交为准，历史报告不当成本次复测。
- LICENSE、LICENSE.md、COPYING 路径查询未成功；不能据此确认许可证或开源再分发授权。实施前对仓库、依赖、原作者权利及第三方资产补证。此处仅元数据和源文件级分析，不复制源码到新产品。
- 上述 SHA 为本轮可复验观察基线，不擅自冻结未来实施版本。实际迁移开始时再次定位 dev、确认差异，明确采用 SHA 并归档；不得滚动引用 dev 进行实验。

### 6.1 功能矩阵（初步，待逐项接口/字段/fixture 验证）

| 原业务或契约 | 源码/文档线索 | Debian 集成边界及回归 |
|---|---|---|
| 订阅、本地节点、转换、快照 | subscription.uc、convert/、subscriptions.js | 保留原解析/协议/算子、失败快照、配额与过期、地区规则、Sub-Store 输入；使用原有测试与合成 fixture，不读取实际订阅 |
| 机场 DNS | subscription_policy_schema.uc、generator_dns.uc；最新提交新增 profile 已有 DNS 与 dedicated 自建 DNS 两种模式 | 保留订阅源选择、引用/绑定和 bootstrap 校验；系统 DNS 仅作独立端点引用，不接管或重复生成原内部 DNS |
| Profile、选择器、配置生成 | profile.uc、generator*.uc、selectors.js、profile.js；默认 template 唯一、x_rule 扩展、规则来源 route.rule_set | 保留原配置和业务语义、原选择器4级优先及受保护 main、实际核心 check、运行/候选/回滚；是否直接复用 ucode 或适配由 G4/migration 验证决定 |
| 规则及资源 | ruleset.uc、rulesets.js、resources.js | 保留全 remote 声明同步、tag 数组展开、已有 local/inline、原 runtime_status；不混入 Debian 国内 IP 库 |
| Dashboard 与控制 | panel.js、panel_settings.js、control.uc、native_control.uc、omnia-native-api | 保留 Clash/sing-box API 选择、原生控制及 Zashboard；UI统一、服务端会话/权限替代 LuCI，密钥不下发浏览器 |
| 启停、应用、健康 | runtime.uc、apply.uc、core/runtime_ownership.uc、overview_status.uc | 替换 procd/init 与 OpenWrt 环境依赖；Omnia 独立掌握 TUN/业务配置，Debian 只掌握网络交付、全局 ACL/WAN、真实 TUN 不可用的一级回退。代理节点失败不自动切换/降级 |
| 自动任务、通知、诊断 | scheduler.uc、notify.uc、diagnostics.uc、runner/helper scripts | 保留原任务/Telegram/业务诊断语义，适配统一时间/日志/权限及独立出站；不重新定义原通知策略 |
| 持久化及回滚 | core/constants.uc、core/lock.uc、/etc/omnia JSON、/var/run/omnia、rule cache | 原组件数据独立管理及备份；SQLite 仅为平台候选，不强迫 Omnia 数据迁移到平台数据库。验证文件锁、敏感数据、原备份格式与数据版本 |
| 原平台接口层 | LuCI view.extend/rpc.declare、rpcd/ubus、ucode、procd、OpenWrt shell/cron、APK/IPK | 必须核查运行时模块/命令依赖，不能直接部署 APK/IPK；通过 Debian 受控生命周期/管理 API/统一 UI 适配，原仓分支/发布契约不改 |
| 测试及验收 | tests/ci-static.sh、原 Node UI/ucode 转换测试、profile schema、真实设备验收 | 以固定 SHA 原 fixture 建立语义对比结果，网络 VM 单独验证；新 UI 不复用原 LuCI 视觉，但保留交互和配置契约 |

源文件依据均可在上述提交 tree 中定位，特别是 docs/ARCHITECTURE.md、docs/DEVELOPMENT.md、docs/DECISIONS.md。原10个 LuCI view 和原4个菜单标签并不自动意味着新 PRO-07～10 的标题已确认；仍由实际迁移覆盖决定，不能漏功能或强行生成新菜单。

### 6.2 模板实查与网络高风险

该 SHA 的默认 main-profile.json 中：tun-in，tun0，MTU 1500，地址 172.18.0.1/30 和 fdfe:dcba:9876::1/126，auto_route=true、strict_route=true、auto_redirect=true、route_exclude_address_set=["geoip-cn"]、dns_mode="hijack"；route.auto_detect_interface 与 route.rule_set、route.final、default_domain_resolver 等键存在。DNS、http_clients 等键已出现。sing-box 官方 https://sing-box.sagernet.org/configuration/inbound/tun/ 将 dns_mode 标为自 1.14.0 引入。这是核心功能下限线索，不是确认 1.14.0 已足够，更不能据此宣布当前生产已用 1.14。必须获取实际核心完整版本/build tags 并通过对应版本生成配置及 sing-box check；不默认修改 Omnia 模板字段，必要的网络环境参数差异通过已确认协作边界单独记录并验证。TUN 内部 geoip-cn 与 Debian 一级 CN 库不可混为同一个配置对象；需验证排除集、路由及 DNS 劫持与实际交付互不冲突。172.18.0.0/30 可能与 Docker 或用户自定义网段重叠，需在 G2/G3 与实际拓扑核查，不在 G0 擅改地址。重点：双栈合法源、单 PD、auto_redirect 标记冲突、namespace/同空间两路线、TUN 出站和 DNS bootstrap 防回环。没有公网/双栈测试证据，不能承诺 A 或 B 通过。

## 7. G1 准入和首轮执行顺序

G1 启动前最小条件：实际 VM/闲置实验机可用，独立控制台和快照可还原，目标与实验差异记录，G1 制品签名/版本/来源留档，拓扑与对端隔离检查通过，明确命令操作范围，无真实生产网络变更。G2 前补齐核心版本和实际迁移基线，其余阶段依赖及完整许可在对应阶段进入前锁定；G0 的真实目标硬件和全阶段授权信息未闭环时不得标为最终验收。允许按 §12.5 先完成隔离环境 G1 准入子集而其余 G0 待项持续跟踪，不视作整体 G0 关闭。

| 顺序 | 主验收 ID | 工作 |
|---|---|---|
| 1 | T01-01 | 单WAN DHCP + LAN1，基础 IPv4 转发/NAT/管理/重启；控制台可回滚 |
| 2 | T03-01、T01-06 | 独立基础 DNS、双栈本地记录/解析及 DHCP 池、租约/保留/名单 |
| 3 | T01-02、03 | 多网口、桥、多LAN、扩展IP、VLAN 及隔离；LED/驱动保留实机验证 |
| 4 | T01-04、05 | 静态/DHCP/PPPoE 切换、重拨、光猫底层管理、MTU |
| 5 | T01-07 | 双栈、动态 DHCPv6 PD/RA 和失效；实机再验证真实运营商 |
| 6 | T01-09 | 基础 ACL、NAT、端口映射/回流、IPv6 入站与旧连接限制；G2 复测组合 |
| 7 | T01-10 | 错误配置、独立管理恢复及服务退出/重启；120 秒完整事务归 G4，真机断电归 G5 补证 |

上述是推进顺序而不是允许先长期运行不安全网络；基础默认防火墙、控制台及恢复点从第一项就建立。G1 主归属 10 项与 TECH 保持一致，G2 12、G3 14、G4 15、G5 15，总 66，全部未执行。每项可分别记 VM/真机结果（例如仅通过 VM 子项、真机部分待测），不能用模拟成功替代全项通过。失败时保留证据、修正候选后同条件复测，不删功能。

## 8. 验证证据及接力协议

建议在未来独立软路由开发工作区（不是 Omnia 原仓）维护 docs/ 下的既有设计文档及本计划，poc/ 下按 stage 放隔离测试配置、合成数据、非秘密报告及操作说明，evidence/ 下按 run ID 保存原始脱敏记录；不把真实配置与密钥提交 Git。实际是否建新仓及名字待用户决定。PoC 配置/验证脚本仅当实验环境就绪并经下一步授权时创建，不是生产业务代码。

每次记录：运行 ID、时间与执行者、阶段/T ID/关联 TR、git SHA/版本与制品 hash、拓扑/NIC、输入与前置状态、快照版本、可重复步骤、预期、真实观察（IPv4/IPv6 路由、策略、nft chain、conntrack、抓包、日志、时间线）、恢复验证、判定及后续。判定：未执行/阻塞/部分通过/通过/失败/确实不适用并注明理由。不得把真实目标未测而标不适用；仅有 ping 或 UI 绿灯不足。对真实故障、模拟和文档证据分列；重要变更须完整复测依赖项。

本期记录：POC00-ENV-001（只读工作区调查，已完成，网络实验阻塞）；POC00-SRC-001（GitHub dev/源码文档初查，已完成一部分，完整迁移矩阵、核心与许可待补）；POC00-PLAN-001（隔离拓扑、版本/证据登记和 G1 顺序已制定，实际实验尚未部署）。
无业务源码、测试脚本、真实网络变更或 GitHub 写入。

## 9. V0.01 历史环境待询（已由 §10 更新）

请用户说明可提供什么实验环境：例如当前是否在 Windows 电脑使用 VMware/Hyper-V，或当前软路由宿主是否是 PVE/其他虚拟化系统并可新建隔离 VM；提供大致配置（内存/可用磁盘）和目标软路由设备型号/网口数如已知。若已有独立测试 Debian VM，可直接提供平台及是否具备控制台/快照。无需现在提供真实密码、订阅、运营商账号，也无需为了 G1 先换掉现用路由。

收到信息后明确可实际执行的 PoC-00 VM 准入准备方式，优先完成隔离实验机安装/快照及 G1 版本/许可清单，再进入 PoC-01。实际工作若在用户电脑的 Codex/Antigravity 中开展，将给出与本计划一致的可复验任务及证据交接，而非声称当前容器已经运行远程 VM。


## 10. V0.02 实际设备与实验路线调整（2026-12-12；生产目标补充见 §11）

### 10.1 用户提供的设备事实

| 属性 | 小马 V1（空闲，未来生产） | 当前在用路由器（生产） |
|---|---|---|
| 处理器 | Intel Pentium N3710 | Intel Celeron J4125 |
| 内存 | 8 GB | 8 GB |
| 存储 | 64 GB 硬盘 | 16 GB 硬盘 |
| 网口 | 4 个 Realtek 千兆网口（具体芯片/PCI ID 待查） | 4 个 Intel i226 网口（子型号、实际协商速率及驱动待查） |
| 角色建议 | DUT：直接裸机安装 Debian 13 amd64，负责 G1～G5 大部分验证；正式验收后作为生产设备 | 保持现行生产网络，后续择窗另一生产平台兼容性/容量/性能复测 |
| 事实边界 | 未登录设备；未确认 BIOS、现有磁盘数据、驱动及功能；未安装 | 未登录或修改；是否裸机及实际宽带/PD 未获知 |

Intel 官方处理器规格：https://www.intel.com/content/www/us/en/products/sku/91830/intel-pentium-processor-n3710-2m-cache-up-to-2-56-ghz/specifications.html 及 https://www.intel.com/content/www/us/en/products/sku/197305/intel-celeron-processor-j4125-4m-cache-up-to-2-70-ghz/specifications.html 。两款 CPU 规格均四核四线程；不据此推算软路由具体吞吐。N3710 8 GB + 64 GB + 四个千兆口足以作为功能验证的起始配置，真实性更高，可较早测试驱动、链路、LED、实体网口、来电、安装及恢复。不同网卡、CPU 和磁盘使 N3710 通过不等于 J4125 通过。

### 10.2 推荐实际拓扑

```
现用 J4125 爱快网络（不改生产配置）
             |
        LAN → N3710 WAN1（安装及初步 DHCP 出网）
              N3710 WAN2（后续独立模拟上游）
              N3710 LAN1 → 测试电脑/独立交换机
              N3710 LAN2 → 第二测试终端或 VLAN 测试
              本地显示器/键盘 → N3710 控制台
```

- 首轮可利用现有爱快 LAN 作为 N3710 WAN1 上游，形成双 NAT；现有网络不接管、不修改 DNS/DHCP。必须先核实上游 LAN 网段，如果是 10.10.10.0/24 或存在重叠，初步实验使用独立模拟上游或临时不冲突的实验 LAN（产品默认仍 10.10.10.1），严禁 WAN/LAN 地址重叠、把下游 DHCP/RA 接到生产 LAN 或将 WAN/LAN 同桥。
- 初期仅需一台测试电脑、相应网线和本地屏幕/键盘。测试电脑如仅一个网口，注意保持本地控制台救援；如并行连接生产/实验网络，不开启桥接、共享网络或自动路由回流。必要时用 USB 网卡/独立小交换机。WAN2、LAN2 初期可空置。
- 接入现有爱快只验证 DHCP WAN、双 NAT 下基础 IPv4/服务访问等场景，不能证明公网、真实 PPPoE、IPv6 PD、光猫底层、端口入站和多 WAN 故障/严格路由。后续用处于隔离二层网络的可控 Linux 上游/终端模拟 PPPoE、PD、双 WAN、故障；若需使用电脑上的 VM，仅用于模拟运营商和测试端或自动化快照复测，非必须装 PVE，也非必须把 DUT 虚拟化。没有虚拟机时亦可使用独立物理 Linux 设备作对端，按实验需要补足。
- 首轮实验真机必须保留可启动安装/救援 U 盘、独立本地控制台、原系统/数据备份（若存在）、版本清单及已验证的实验配置恢复副本。没有 VM 快照时优先离线整盘镜像/备用盘与受控恢复点，并验证恢复成功；不得将用户口头称“空闲”理解为已授权清空硬盘。
- 不在 N3710 实验期切换 J4125 的生产角色。正式迁移前再安排独立兼容验证和停机/回退计划，包含 i226 驱动/网口稳定及速率、真实 PPPoE/PD、来电恢复和性能。

### 10.3 存储容量风险

J4125 的 16 GB 磁盘是实际目标环境约束之一，暂不定最低容量也不强制更换。基础系统、可选组件、容器镜像和数据、规则集、日志、升级临时文件、旧版本及备份会竞争空间；G5 需测量基础、典型组件及升级峰值的实际可用容量、预检和回退余量，低空间行为须不影响底座。N3710 的 64 GB 不能代表目标 16 GB 磁盘可容纳全部功能，需真实容量或受控等效容量复验。若需要换盘，优先基于结果建议 64 GB 或更大，而非现在购买或定为产品硬性要求。

### 10.4 V0.02 实机准备待办（当前暂停，执行顺序以 §12 为准）

已解决实验机候选与现用目标设备的基本硬件信息缺口；推荐 N3710 裸机，不要求另建路由 DUT VM。方案仍是建议，尚无实际安装/设备检测。待确认 N3710 实际磁盘可否清空、有无备份及本地显示器键盘、安装 U 盘，现有爱快 LAN 网段，测试电脑接入方式。随后按官网 Debian 13.8 amd64 netinst 及签名校验流程准备标准 Debian、进行只读硬件/网口清单采集，保留恢复介质，进入 G1。若实际用户选择裸机，后续 G1 准入条款中的 VM 快照要求以可靠离线恢复介质/镜像及配置备份等价满足，不能降低真实恢复验收。尚未执行任何 T 项、未授权擦盘、未改变网络/仓库。版本/许可和后续实机宽带、PD、性能均仍待验证。


## 11. V0.03 双生产硬件目标确认（2026-12-12）

用户明确：N3710 小马 V1 软路由亦将在以后用于生产环境，不是一次性实验设备。正式支持和实机验收的目标为两台设备：小马 V1（N3710、8 GB、64 GB、4×Realtek 千兆）及现用 J4125（8 GB、16 GB、4×Intel i226）。两者保持同一 Debian amd64 产品及统一安装/升级、组件、配置契约，不因硬件拆成两套产品，不为某网卡写死接口名或假定 LED 等高级能力必然可用；确切 PCI ID、驱动、固件、BIOS 和链路能力按实机记录。生产承诺仅以实际验证为准。

| 验收范围 | 小马 V1 / N3710 | J4125 |
|---|---|---|
| G1–G4 | 优先隔离实验，基础自治、双栈分流、组件、管理恢复及各阶段功能证据 | 后续重复硬件/网络相关案例及所有受环境差异影响的关键安全、恢复、代理与组件组合场景 |
| G5 实机 | 使用正式候选 ISO 干净安装，验证实际网口、拨号/PD、启动/重启/来电、长期运行、性能、空间与升级回退，按实际应用拓扑复测后方可投入生产 | 同一候选制品在 Intel i226 及现有16GB存储环境独立验证相同关键能力和容量/升级风险；择窗迁移并保留旧系统恢复 |
| 资源验证 | 以 N3710 实测为一条资源/性能基线，不人为降低功能 | 以 J4125 实测为另一条基线，不从 N3710 实验得出 i226 或容量兼容结论 |

两台设备都需满足已确认的基础路由和安全/恢复验收；功能完整性一致，实际性能受 CPU、物理网口速率、链路和所装可选组件影响，量化指标仍待实测及确认。允许独立组件按需装卸、按资源进行已有容量治理，不新增业务模块或排除首版既有功能。

小马 V1 在实验期间仍为隔离设备。最终转生产需经过正式安装或可证明与正式制品完全一致的恢复流程，清除实验配置、模拟网段和测试凭证、调试规则及临时组件，恢复生产安全默认状态；再导入经验证的正式配置、完成实机验收及备份。不得直接将带有 PoC 临时配置的系统作为正式路由器。现用 J4125 不提前动；其 16 GB 容量仍须经实测，非强制现在换盘。尚未获得安装/擦盘许可、实际检测及任何 T 项通过结果。实机待办见 §10.4；现行开发环境优先顺序见 §12。


## 12. V0.04 本地开发与 GitHub 工程环境优先（2026-12-12）

用户纠正 PoC-00 顺序：尚未确认本地开发环境，先不初始化 N3710；希望通过 WSL 开发、GitHub 托管代码。本轮只完成设计收敛和准备清单，不安装/擦盘/配置任何路由器，不创建远程仓库、不提交代码或修改 Omnia dev。下面是推荐工程方案，精确版本、仓库命名和实机安装均待后续确认/操作。

### 12.1 环境分层

| 层 | 推荐方案 | 边界 |
|---|---|---|
| 开发宿主 | 现用 Windows 11 + WSL2，复用已有 Linux 发行版（若实际为 Ubuntu 24.04 LTS，则无需重装；实际名称/版本待只读核验） | IDE、Codex/Antigravity 或其他 AI 工具在同一份 WSL 工作树中工作；Windows 不作为产品运行时 |
| 本地工作树 | WSL Linux 文件系统内的 ~/projects/<新项目仓库名>，实际路径可沿用户已有项目组织；避免同时另存 Windows 工作树或将主要 Git 工作树放在 /mnt/c、/mnt/d | 保留 ext4 权限、符号链接、可执行位、Linux 依赖和工具一致性；VHDX 可沿已有数据盘布局，不需要动已有 WSL |
| 工程/普通测试 | 在 WSL 使用 Git、SSH、编译器及语言工具；Go、Node/TypeScript 等遵 TECH 候选，到对应 PoC 再实测锁版本；Go module、前端 lockfile 固定依赖 | 可运行普通静态、纯函数、UI、配置生成、数据库及部分隔离集成测试；不把 WSL 默认 NAT/虚拟网络的结果当实机数据面证明 |
| Debian 构建/兼容环境 | 需要验证包、系统 ABI、Debian 工具链时使用独立 Debian 13 构建环境（可用专用 Debian WSL、容器或 CI Debian 构建任务，按实际需要选择，不强制额外安装 Docker） | 对应实验锁 Debian 源、包、版本和构建选项；不以开发宿主 Ubuntu 替代目标 Debian |
| 版本管理 | GitHub 上独立新仓库，推荐初期私有；Omnia 原仓只读、固定 dev SHA 作为迁移参考，保留上游来源、授权及回归证据 | 仓库名及已有仓库情况待确认；不把新产品直接写进 miozen/Omnia，不在未经许可情况下复制不可再分发代码 |
| CI | GitHub Actions，候选 workflow 从最小文档/静态与单测建立，随着各阶段逐步加入构建、Debian 兼容检查、制品 hash 等真实已实现项目 | 普通托管 CI 不代替实际网卡、PD、TUN、故障和来电验收；不让 CI 任意控制生产机 |
| 硬件实验 | 小马 V1 N3710 独立 Debian 实机，暂缓初始化，等本地开发环境及首个可部署验证任务准备好再安排 | 后续通过预先确认的隔离网络和 SSH 部署有版本的 PoC 制品/脚本，本地控制台/救援介质兜底；不从 WSL 直接修改 Windows 或 J4125 路由配置 |
| 生产 | N3710 和 J4125 均为正式目标，各自实机复验 | 安装正式产品、清除实验状态、验收和回退后上线 |

WSL 参考 Microsoft 官方 https://learn.microsoft.com/en-us/windows/wsl/wsl2-about 及 https://learn.microsoft.com/en-us/windows/dev-environment/wsl-interop ，Linux 工具优先使用 WSL 本身的 Linux 文件系统。分支保护参考 https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches ，具体保护规则取决于 GitHub 账号/仓库可用能力，不能预设私有仓库账号支持全部规则。

### 12.2 GitHub 推荐工程规则（待工作树创建）

- 独立产品仓库：先存放 V0.75/UI v0.39/ARCH v0.07/TECH v0.06/PoC 现行文档、原型及必要历史基线；任何文档与源码均以 Git 当前真实提交为准。已有 Library 文件保留历史和交付，不在多个文档副本上平行编辑。
- 主分支 main 为已验证的稳定/正式发布基线；dev 为开发集成；阶段分支按需从 dev 建立，PR 回 dev，经过所需验证后 dev → main；不直接将实验提交、未经实测制品当稳定发布。不改变 Omnia 原仓的 master/dev 规则。
- GitHub 私有仓库仅推荐，不擅自创建，先确认项目名/URL/已有状态和授权。能启用保护则限制 main 直接推送/force push 并要求相应 CI；不能启用时通过 AGENTS/人工 PR 纪律实现，明确不等同服务端强制。
- GitHub SSH 优先复用用户既有密钥配置；若端口22受限，沿此前 SSH over 443（ssh.github.com:443）方案验证。先核对 WSL 内 git user.name/email、remote 和 ssh -T git@github.com/已配置443等实际输出，不复制私钥到仓库。访问失败先诊断，不重置现有 SSH 设置。
- AI 接力统一读 AGENTS.md、docs/PRODUCT_REQUIREMENTS.md、docs/ARCHITECTURE.md、docs/TECHNICAL_SELECTION.md、docs/DECISIONS.md、docs/POC_PLAN.md、docs/CURRENT_PLAN.md、docs/HANDOFF.md（实际结构可在建立仓库时确认）。开始前读取 git branch/status/log/diff，不能覆盖上一次未提交工作；结尾记录测试范围/环境、实际结果、未决问题及下一步。只有已确认提交并同步才标记跨电脑接力就绪。用户未授权时不自行推送或合并。
- 目录建议：根 AGENTS.md/README.md；docs 权威文档；docs/prototypes UI原型；poc/<stage> 隔离验证；必要时 tests、scripts、packaging、backend、frontend 随阶段建立，不提前搭建全部空壳或写业务代码。真实订阅、配置备份、私钥、token、密码、原始敏感日志和本地环境变量文件不得入 Git；.gitignore 不代替机密审查。
- 所有构建及测试列明执行环境、真实 Git SHA、工具/依赖版本、制品哈希、是否实测、测试结果及日志位置。阶段性报告分为目标、实际修改、验证结果、风险/阻塞、文档/提交状态、下一步及人工验收。

### 12.3 PoC-00 顺序修订（非新增产品功能）

| 顺序 | 工作 | 准入/完成证据 |
|---|---|---|
| PoC-00A | 本地 WSL 开发环境与 GitHub 工程治理 | WSL2/发行版/架构/空间/用户/项目路径真实输出；Git/SSH可达；独立仓库名、分支工作流与正式权威文档、AI 接力规则；必要工具链按阶段安装并记录版本。不执行路由器初始化 |
| PoC-00B | 工程基线和实验准备 | 新独立仓库实际初始化及文档/原型归档（经用户授权）；固定校验基线和 GitHub CI 最小验证；确认首次 PoC-01 隔离部署任务、证据结构和恢复策略。无完整业务模块实现 |
| PoC-00C（暂缓） | N3710 实体实验环境 | 用户另外确认可重装及本地控制台、网络隔离后，按 §5/§10.4 准备标准 Debian 13 amd64、可信镜像及版本记录、网口清单和恢复介质；再执行 PoC-01。J4125 继续生产不动 |
| PoC-01～05 | 按原 G1～G5 主归属执行 | 原 66 项不改，均尚未执行；真实数据面和生产验收仍以隔离真机/验证环境证据为准 |

PoC-00A 的下一步是用户本地开发机只读核查（可由用户本地 Codex/Antigravity 执行）：Windows PowerShell 查看 wsl --status、wsl --list --verbose；WSL 内查看 cat /etc/os-release、uname -m、whoami、pwd、df -h、git --version、git config --get user.name、git config --get user.email、SSH 认证可达性及已有 Node/Go/Docker 状态（不安装/升级、不改配置、不泄露机密），核对已有项目目录。若用户已有 WSL Ubuntu 无需另建发行版作为开发宿主；只有明确 Debian 兼容或构建需求才按需增加独立环境。当前 ChatGPT 工作区并非用户 Windows/WSL 开发机，不宣称已完成这些真实核查。仓库名称及位置由用户确定；可由本地开发工具执行下一阶段准备。

总体状态：开发方式方向由用户提出；具体本地环境、仓库尚待真实核验与创建。已确认的双生产设备和产品/UI/架构/TECH 基线保持不变。实机操作冻结在准备之前；不得将未来计划写成已通过 PoC。


## 13. V0.05 基础版 ISO 的交付界限（2026-12-12）

用户强调：正式基础版 ISO 应像常用成品路由器一样，安装完成即可通过初始配置实现基础联网，不是仅装好纯 Debian 让用户再逐个安装、编辑网络服务。该要求沿既有 D72/D73、SYS-07（PRODUCT_REQUIREMENTS §63）、D69/SYS-04、ARCH §15.2/15.3、TECH §11.2，属于交付范围澄清，不修改已确认的产品功能，不锁定候选软件及具体包版本。

### 13.1 正式基础版 ISO 包含与默认安装

| 类别 | 必要内容/能力 |
|---|---|
| 安装及恢复 | Debian Stable amd64 基础系统、内核、引导安装及分区工具、已验证且可合法分发的常用有线网卡驱动/固件、离线依赖、来源/校验、受控首次初始化与本地救援；两台已确认生产设备均须验收 |
| 实体接口与 NET | 全部已确认的基本 WAN/LAN 接入、手动绑定网口、网桥/独立LAN/扩展IP、VLAN、DHCP、PPPoE、静态接入、IPv6 PD/RA、静态路由及路由表、光猫管理访问和可支持的网卡定位灯；依硬件/运营商实际能力，不默认开放未绑定口 |
| 原生网络安全与地址分流基础 | IPv4 自动NAT、基础防火墙、跨LAN隔离、WAN管理禁止；已确认 ACL、端口映射/IPv6授权入站、对象管理及原生线路/多WAN主备策略等底座功能属于产品，不依赖 Omnia。策略需按配置使用，默认未配置代理时普通原生转发；不存在有效国内IP库也不阻塞联网；经校验合法的初始库快照可随介质提供，非联网前置 |
| 基础 DNS | 独立可用 DNS 入口、缓存/转发、本地解析及已确认的系统 DNS 管理能力；默认适用经确认的 WAN DNS 或管理员设定的可信上游；PaoPaoDNS、Omnia DNS 非必要依赖 |
| 产品自身 Web 管理 | 统一 UI 静态资源、本地 Web/API、管理员认证与权限、网口/LAN/WAN/IPv6/DHCP/DNS/防火墙等配置界面、系统概览、基础诊断监控与日志、本机组件管理页及任务、备份恢复/更新/独立管理回退入口；关键资源与首次设置离线可用、不依赖外部 CDN/云账号 |
| 自治与持久配置 | 已确认配置所有权、基础自动启动/重拨/重启、一致性恢复和安全默认值、不依赖 UI 或可选组件持续运行；来电自动开机须 BIOS/UEFI 支持及正确设置，系统负责启动后的自主恢复 |

上表是正式基础 ISO 的架构/交付边界，而不是声称全部上述功能已开发或首轮 PoC 就交付完整产品。沿现行功能地图区分保留、改进、预留与未决；不借“基础版”缩减已确认需求，未决后续首版分期仍以实际 PoC 和产品计划决定。

### 13.2 默认未安装的按需组件

Omnia（sing-box/TUN/订阅/节点/策略/Profile 等原业务）、Sub-Store、PaoPaoDNS、cloudflared、DDNS、Docker Engine/Compose 默认未安装。对应管理入口/组件目录/安装与更新能力随产品提供，实际组件程序依可信原生包/容器/离线包按需安装，区分运行与安装更新出站。基础 DNS 不等于 PaoPaoDNS，基础网络也不依赖 Docker；不将未安装状态视为故障，不自动下载安装或启用代理。组件管理能力与基础配置独立，未安装/卸载/故障不破坏普通联网。国内 IP 库可选预置快照、由 OBJ-08 独立更新；启用双级分流仍需有效库/地址族及 Omnia 接入就绪、按既有 D56/D79/D80 运行，不增加降级行为。

### 13.3 安装到联网的用户路径与最小验收

1. 从可启动的正式产品 ISO 运行安装器，明确选择系统盘并确认数据影响；无互联网也能完成所有基础产品安装。
2. 首次启动，通过可信本地初始化设置管理员、识别网口并人工确认 WAN/LAN；未知端口保持隔离，无通用密码。即使 WAN 未连接，已确认 LAN 可从 Web 管理。
3. LAN1 默认 10.10.10.1/24，DHCP 池 .100–199，网关/DNS 10.10.10.1；有冲突时可修改并使用确认/回退。WAN1 默认 DHCP，普通上级路由联网在有效租约/网关/DNS 情况下可自动工作；桥接光猫需 Web 填写 PPPoE 账户/密码或静态参数，VLAN/IPv6 按运营商实际能力配置。
4. 基础防火墙、IPv4 NAT、原生路由、DNS、DHCP 及管理界面已随安装提供，无需手工 apt install、编辑 Linux 配置文件、安装 Omnia/Docker 或下载 IP 库即可普通上网。链路无效或上游无公网则显示真实失败，不承诺无 ISP/拨号配置也能联网；IPv6 按实际前缀，默认不做 NAT66。
5. 重启/光猫恢复后按有效配置自治；可用管理入口独立恢复。用户以后按需进入组件管理中心安装高级组件，主动配置一级/二级分流。
6. 正式 release gate：双设备分别用实际 ISO 离线安装，不安装任何可选组件且无有效 IP 库，从干净状态验证管理、DHCP WAN 及 LAN 上网、PPPoE/静态切换、双栈、安全默认、重启/恢复；按 AT01/AT09/AT10/AT11、T01-01/04/06/07/09/10、T01-12、T03-01、T05-01/02/03/04/15 的原归属及系统验收补证，不新增或重复统计 T 编号。记录完整包/驱动/制品版本及磁盘占用，N3710 与 J4125 实机尚未检测或验证。

### 13.4 开发用 ISO 不等于正式产品 ISO

PoC-00C/01 初期使用 Debian 官网标准安装镜像，只是实验底座；不代表产品已具备上述管理功能。完成必要技术验证及实现后，通过统一 Debian 构建流程形成自带产品和离线依赖的正式基础 ISO，以可信签名/校验、可复现清单交付。在已验证的纯净专用 Debian 上安装产品包作为辅助开发/交付路径，不能替代正式 ISO 场景验收。当前开发顺序仍为 §12 的 WSL/GitHub 优先，暂不创建 ISO、不初始化 N3710、不写业务代码。所有技术和发布验收尚未执行。


## 14. V0.06 WSL、GitHub 与实体路由器联动调试（推荐工程方案）

依据 §12 本地开发环境优先、§10/§11 双硬件、ARCH-04 管理独立回退及 TECH v0.06 分阶段验收。用户询问三者联动方式，本节提出推荐流程，具体工具/配置/网络接线须后续确认与实测。当前没有创建仓库、SSH 用户/密钥、部署脚本、CI 或安装实验机。

### 14.1 职责和数据流

- WSL2 为唯一日常开发工作树，AI 在其中编辑、构建、跑本地测试和检查差异。GitHub 为版本、评审、CI、分支、正式制品及已确认文档的同步权威；N3710 为实际 Debian 运行和测试主机，不作为第二套开发工作树，不依赖 GitHub 在线来运行产品。
- WSL ↔ GitHub 使用既有 SSH 配置（必要时验证 443）；WSL ↔ N3710 用专用实验管理网络的 SSH/SCP（或 rsync，待验证），直接传输当前候选制品及非秘密 fixture，执行受控动作并回收日志/测试结果。开发机免去每次刷 ISO 或发布 GitHub Release；互联网/GitHub 暂不可用时已经下载的依赖仍可本地测试。
- 产品打包依 Debian 13 目标 ABI、签名和版本锁；WSL Ubuntu 编译成功不代表 Debian 可运行，涉及 libc/cgo/系统包时采用锁定 Debian 构建环境。普通 UI 修改可以本地热更新及 mock API，实机 Web 由 Windows 浏览器访问管理网络（或经 SSH 本地端口转发），全部 API/权限/真实状态须再用正式候选验证。纯 Web 改动不应重启基础路由。
- GitHub Actions 检查代码、依赖及普通测试，构建带 SHA/hash 的候选制品；临时 artifacts 与正式 Release 区分，保留时限不视为永久发行。默认 CI 不连接私人 LAN，不开放公网 SSH、不部署到生产路由器；实机验证从 WSL 主动执行，脱敏证据随阶段提交。官方： https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts 。

### 14.2 物理连接及网络边界（建议示例，不改变默认产品配置）

Windows 开发电脑保持现有生产网络连接，例如 Wi-Fi → J4125 LAN（真实默认网关和上网/GitHub），另一个独立有线口（必要时 USB 网卡）连接 N3710 受限实验管理口。N3710 WAN1 可连现用爱快 LAN 用于初步 DHCP WAN 测试；WAN2 按需连接独立上游；LAN1 连接独立测试终端；余下网口在实验阶段作为受限管理/救援口（或阶段间用于 LAN2/VLAN 测试）。四口无法同时提供 WAN1/WAN2/LAN1/LAN2 加独立管理口时，应按阶段重新布置并保留物理控制台，不要求产品增加第五网口或永久专用管理口。

- 示例实验管理网段 192.168.250.0/24，N3710 管理口 .1，电脑专用网口 .2（仅示例，须先排除全部实际网段冲突）。电脑此口不配置默认网关/DNS、不桥接、不共享网络；真实默认路由仍经 J4125。管理口仅实验管理通道，不参与 WAN/LAN 业务转发、不向生产网发布 DHCP/RA；仅实际授权的管理来源可访问。产品最终默认 LAN1 10.10.10.1 不因此改变。
- WSL2 默认 NAT 模式下先验证经 Windows 路由到达实验管理 IP 与 SSH；如果失败，先排查 Windows/WSL 路由/VPN/代理/防火墙，按需评估 mirrored 模式（不可假定在任何环境均可用）；不为调试关闭防火墙或直接把 WSL/SSH 暴露到公网。Windows 浏览器可访问本地 WSL 调试页或实机管理地址；仅需要时用 SSH 本地转发。官方 https://learn.microsoft.com/windows/wsl/networking 。
- 测试终端应以 N3710 LAN1 的网关/DNS 获得地址并独立产生真实测试流量，不能使用开发电脑仍经 J4125 的默认路线来假称 N3710 转发通过；测 TUN、PPPoE、IPv6 PD、双 WAN、ACL 与 WAN 实际出口时，按 §10/原测试矩阵另建隔离对端。N3710 进入正式生产时清除临时调试管理口与账号/访问授权。
- 若将要修改实验管理网段/防火墙或测试全网失联、重启/断电，先准备本地键盘显示器和已验证恢复点；SSH 可能中断，不把 SSH 当唯一救援机制。测试配置事务须独立于 SSH/Web 运行，管理失联仍能在既有 120 秒未确认回退机制下恢复（该功能自身待 G1/G4 真实验证）。不做全局规则清空、不在 J4125 上运行实验部署。

### 14.3 日常调试循环及阶段验收

1. WSL 核对 Git 状态和目标 stage/T ID，编辑并执行适用静态/单测/构建。普通前端 mock 测试可在本地先完成。
2. 生成带源码身份、构建环境、依赖版本、制品哈希的候选，实验中可使用明确标记的 dirty build（含差异/源码指纹，不冒充 SHA 的洁净构建），阶段正式验收必须使用可重建的固定 clean commit；不要求每一轮临时修改先推送 GitHub。
3. 经 SSH 传到 N3710 独立 staging 目录，校验哈希、目标设备 ID/版本/磁盘、权限、有效配置恢复点及受影响服务；先 dry-run/生成检查，再按明确动作应用。远端保留上一可用版本及其匹配配置；由实验专用用户密钥认证，受控授权预定义特权操作，不向 AI/CI 开放任意 root 或 Docker socket、不记录私密数据。
4. 重启/重载目标服务（只动必要组件），执行真实网络、管理可达性、回滚测试或浏览器操作；回收脱敏日志、路由/规则、测试输出及 run ID。失败时保持错误证据，恢复旧制品/有效配置或本地救援。
5. AI 在 WSL 根据证据定位问题→修复→再次部署；正常 UI 优先本地 mock/热更新，真实端到端仍需实机。每轮无需重装系统或重刷 ISO。
6. 阶段确认后提交/推送 dev（用户授权后），CI 自动测试；固定 clean commit 和候选 hash 在 N3710 复验并汇总证据；按阶段关闭门槛。稳定发布按 dev → main 规则，正式版本包/ISO 与临时制品独立。J4125 在正式验收/授权窗口才迁移或更新。

后续可在仓库 scripts/poc 下建立受控的预检、构建、deploy/status/logs/rollback/test 工具，统一入口供 Codex/Antigravity 调用。具体脚本语言、服务名、参数和权限契约等后续按 G1/G4 验证确定，本轮不实现。不能用 GitHub Actions 绿灯、单一 ping、进程存活或 UI 显示代替真实转发与故障验收；N3710 与 J4125 分别保留生产证据。

### 14.4 进入实机前的条件

PoC-00A/00B 先建立 WSL/GitHub 工作树、工程文档、CI 与版本基线；PoC-00C 用户另行确认可安装后，接线、管理口、SSH 账户/密钥、已验证回退和控制台，做首次往返部署与日志抓取的环境验证。实际电脑是否有可用独立网口/USB 网卡、生产网络是否与实验地址冲突、WSL 到实机的真实可达性尚未核实。即使 SSH 可达也不代表 66 项技术验收通过。当前 N3710 初始化保持暂停，未运行任何远程命令或修改设备。


## 15. V0.07 PoC-00A 工程管理规范与接力准备

用户认可 §14 的 WSL/GitHub/SSH 实机联动方式并要求继续。完成工程规范设计和可导入工程的文档接力包，具体以 DEVELOPMENT.md、根 AGENTS.md、CURRENT_PLAN.md、HANDOFF.md、LOCAL_ENV_AUDIT.md 为执行口径。保留完整产品/UI/架构/TECH 基线；原 66 项未执行。项目正式名称、GitHub 仓库名/可见性、WSL 实际版本和工作目录需在本地真实核对。当前仅文档交付，不创建任何 GitHub 仓库、不导入或写入 Omnia 原仓，不安装/修改 WSL、两台软路由或真实网络，不编写业务代码。

- 推荐 WSL2 原生 Linux 工作树作为唯一开发机；本地 SSH 和 GitHub 443 复用既有配置但先核验。开发环境版本按 stage 锁定，不先安装整个候选技术栈；Debian 13 目标制品构建独立复现。
- 推荐独立私有 GitHub 仓库，main 稳定、dev 集成、短期任务分支按需；不把临时实机部署或 CI artifacts 当 Release，不自动部署生产；提交、推送、合并及外部写入依用户授权。
- 工程规则按风险门槛管理：先基础网络自治→流量隔离→DNS/组件→管理事务→交付运维；普通测试、真实网络、硬件、组合验收各有证据，不跳过 66 项。前端原型仅参考，Omnia 原业务及模板权属保持；双生产设备均需真实验收。
- 接力包采用拟定新仓结构，无 Git 元数据、密钥、真实设备配置、业务源代码或脚本；README/AGENTS 位于根目录，所有权威文档位于 docs/，静态原型及其说明位于 docs/prototypes/；保留原始历史文档及 UI-01 历史接力记录。解压前核对目标路径，不覆盖既有工作树。包内 SHA256 清单用于传输完整性，不等同正式产品签名。
- PoC-00A 仍为部分完成：规范设计和文档包准备完成，用户本地 WSL 只读环境审查尚未执行。先依据 LOCAL_ENV_AUDIT.md 在本地 Codex 等工具中执行只读盘点并返回真实结果；用户确认项目名、仓库名/可见性及路径后进入 PoC-00B（初始化仓库、归档、最小CI），00C 暂缓直到首次实机验证任务准备好且有授权。不得将漏缺信息填成已验证；不提前初始化 N3710。


## 16. V0.08 项目名称确认（2026-12-12）

用户明确选择 Nexvia 作为正式项目/产品名称。名称取自 Nexus（连接的意象）与 Via（路径的意象），呼应统一网络底座、独立代理流量处理与双级分流。本次仅命名，不新增业务、技术或发布要求；中文品牌另未确认，不强行赋名。

| 命名项 | 值 | 状态 |
|---|---|---|
| 正式产品/项目名 | Nexvia | 用户确认 |
| 独立 GitHub 仓库 | miozen/nexvia | 沿推荐命名；未创建，初期私有为推荐 |
| WSL 工作目录 | ~/projects/nexvia | 建议路径，实际存在性及归属待本地核验 |
| 技术标识前缀 | nexvia | 推荐统一小写；具体包名、配置/服务路径按实施确定 |
| 正式 ISO 文件名示例 | nexvia-<版本>-amd64.iso | 命名建议，未发布 |

用户进一步确认尚未创建仓库。本轮 GitHub 连接器只读查询 miozen/nexvia 返回 404 Not Found（未找到可访问仓库；不能证明不存在不可访问的同名仓库，也不保证注册成功）。Omnia 保持独立原仓及组件标识，不改名、不写入。现行工程文件更新名称与待办，保留历史产品/UI/架构/技术选型文档、原型及各版本历史，待正式实现统一 UI 产品标识。更新 Nexvia 接力包并校验全部内容。本地环境审查仍未执行；仓库可见性、实际路径、创建授权在 PoC-00B 前落实。无任何远程仓库创建、源码、CI、实际设备操作或测试结果。


## 17. 工程环境要求与记录边界（V0.10）

用户确认：普通开发环境的临时盘点输出无需进入项目归档。工程文档维护所需环境、技术栈、安装及检查步骤、项目依赖约束，而不绑定特定开发电脑的 CPU、内存、磁盘、Windows/WSL 补丁、用户目录、个人信息或现有工具版本。不同电脑如缺失相应工具或版本不符，在实际需要时补充/调整；不因为本地工具尚未安装就改变产品技术栈。本地核查命令和工程要求见 DEVELOPMENT.md、LOCAL_ENV_AUDIT.md（复用检查方法，不保存输出）。

当前 PoC-00A：本地开发环境及 GitHub SSH 认证已核查通过，具备工程初始化条件。具体本地盘点不进入仓库；仓库、分支及代码尚未初始化，N3710 实机仍暂缓，66 项专项验证均未执行。PoC-00B 随实际仓库创建/授权与导入开展。研发、测试、交付制品的项目级锁定版本、正式实验及发布的复现证据必须保留；两台正式目标设备规格及既有产品/架构/技术选择不变。普通开发机环境状态不等于正式技术验证结果。


## 18. 工程接力规则确认（V0.11）

用户要求每轮汇报固定六部分及多电脑接力规则写入工程文档。以 DEVELOPMENT.md v0.04 §8、AGENTS.md 为强制执行口径；CURRENT_PLAN/HANDOFF 维护真实阶段、完成/未完成、验证、远程分支同步、下一步。GitHub 同一仓库为跨机共享源；不同开发机各自按工程要求补足环境，不归档临时主机详情。接力就绪须实际可从正确远程分支获取已提交工作和最新接力文档、无未说明的仅本地工作；未同步或存在冲突如实报告，不把接力等同技术/发布通过。常规操作在既有授权内执行，不重复确认。

PoC-00B 导入路径可选择：（A）本地 WSL 解压并校验工程包、Git 初始化后 push；（B）先建立独立私有 GitHub 空仓库，经授权把解包后的完整目录树提交为 main 文档基线（不是只上传一个 ZIP），再创建 dev，本地 WSL clone 并切换 dev。两者等价，B 更便利于多电脑接手；保留初始传输校验清单并在导入前验证，不把旧清单用于后来变更的开发文件。只有一个首个 Git 历史，不同时维护两套独立初始化。当前仓库仍未创建，不执行任何远程写入或实体机初始化。


## 19. PoC-00C-W 本地实验能力探测、G0 分步准入与 PoC-01 首批规划（2026-12-12）

依据 PoC-00C-W 任务，在保持 N3710 实机暂缓、J4125 生产网络不变的前提下，完成 WSL2 本地实验能力实测、66 项 `W`/`V`/`H`/`P` 分级（详见 `docs/POC_VALIDATION_MATRIX.md`）与 `poc/g1-network` 首批验证设计。不创建虚拟机，不编写业务代码，不冻结候选技术栈。

### 19.1 WSL2 本地实验能力实测结论（仅技术能力边界，不归档个人主机明细）

1. **已安装并实测可用的核心工具**：
   - `iproute2` 6.1.0（`ip`、`bridge`）、`nftables` 1.0.9（`nft`）、`dnsmasq-base` 2.90（支持 IPv6、DHCP、DHCPv6、nftset、DNSSEC）、`ethtool` 6.7、`systemd` 255.4（宿主 `systemd` 运行中，`systemd-resolved` 活跃，`/lib/systemd/systemd-networkd` 已安装但处于 `inactive`）、`docker.io` 29.1.3 + `docker-compose-v2` 2.40.3（`overlayfs` 运行中）、`unshare`/`nsenter`、`ss`、`ping`、`curl`、`python3`、`node`。
2. **未安装工具（保持不预先安装全套依赖）**：
   - `ppp`（`pppd`）、`conntrack` CLI、`tcpdump`、`dnsutils`（`dig`）、`iperf3`、`traceroute`、`unbound`、`dnsdist`、`systemd-container`（`systemd-nspawn`）、`debootstrap`、`mmdebstrap`、`podman`、`go`。
3. **内核实际支持与无特权隔离探测结果**：
   - 内核（`6.6.87.2-microsoft-standard-WSL2`）启用了 `CONFIG_NET_NS=y`、`VETH=y`、`BRIDGE=m`、`BRIDGE_VLAN_FILTERING=y`、`VLAN_8021Q=m`、`NF_TABLES=y`、`NF_CONNTRACK=y`、`NFT_CT=m`、`NFT_NAT=y`、`TUN=m`（`/dev/net/tun` 存在）、`IP_MULTIPLE_TABLES=y`、`IPV6_MULTIPLE_TABLES=y`、`IPV6_SUBTREES=y`、`PPP=y`、`PPPOE=m`。
   - **安全隔离探测（`unshare -Ur` + `unshare -n` + `nsenter -n`，零宿主改动、退出自动销毁）实测通过**：
     - 跨多命名空间 `veth` 互通（ICMP 0.303 ms）；
     - Linux `bridge`（`vlan_filtering 1`）+ `bridge vlan` + `8021q` VLAN 子接口；
     - IPv4/IPv6 策略路由表与 `ip rule fwmark`；
     - `nftables` `filter`（`ct state established,related`）、`nat masquerade` 与 `interval set`（注：`fwd` 为 `nft` 保留关键字，链名需避开）；
     - `ip tuntap` 创建 TUN 设备；
     - 命名空间内 `sysctl`（`net.ipv4.ip_forward=1`、`net.ipv6.conf.all.forwarding=1`）独立生效，宿主 `net.ipv6.conf.all.forwarding` 保持 `0` 未被改动；
     - `dnsmasq` 2.90 在隔离命名空间内无 `sudo` 绑定 `10.10.10.1:53/67`（DNS 与 DHCPv4 `.100–199`）并成功响应 UDP DNS 查询。
4. **WSL2 特有限制、失败与未测项**：
   - **权限边界**：宿主无免密 `sudo`；普通权限下 `ip netns add` 因 `/run/netns` 拒绝访问失败，因此 WSL 本地多节点隔离实验统一采用无特权 `unshare -Ur` + 子 `unshare -n` 方案，无需 `sudo` 且不污染 `/run/netns`。
   - **OS/ABI 与服务限制**：宿主为 Ubuntu 24.04（`noble`）与微软 WSL2 共享内核，**不是** Debian 13（`trixie`）目标 ABI；`systemd-networkd` 不能安全接管 WSL 宿主网卡；`/proc/net/nf_conntrack` 为 `root` 只读。
   - **工具/硬件缺失项**：`pppd`、`conntrack` CLI、`tcpdump`、`dig`、`iperf3`、`unbound`、`dnsdist` 未安装，未执行对应工具测试；Docker 仅确认守护进程可用，未用于修改宿主防火墙规则；无物理网卡/Realtek/Intel i226 驱动、无 `ethtool -p` LED、无 UEFI/BIOS 来电自启、无真实 ISP PPPoE/IPv6 PD/光猫与硬断电恢复能力。

### 19.2 G0 分环境准入策略

- **G0-W（WSL2 本地隔离前置 — 本轮已就绪）**：`unshare -Ur`/`unshare -n` 多命名空间、`veth`/网桥/VLAN、双栈策略路由、`nftables`、`TUN`、`dnsmasq` 实测可用，允许在独立分支 `poc/g1-network` 优先开展 G1 的 `W` 可测子项预演；N3710 不再作为全部本地前置验证的唯一前置。
- **G0-V（标准 Debian 13 VM — 按需引入）**：当进入 `systemd-networkd` + `pppd` 服务协同、PPPoE/DHCPv6-PD 仿真、`sing-box` + Docker 规则共存、Debian 13 ABI/DEB/ISO 与断电事务验证时按需建立；本轮不创建 VM。
- **G0-H（N3710 隔离实机 — 暂缓待授权）**：保留原 PoC-00C 实机准入条件（用户明确擦盘授权、本地控制台、救援 U 盘、现网不冲突拓扑及只读硬件清单）；J4125 保持现网生产不变。任何 `W`/`V` 模拟结果均不得替代 `H` 与 `P` 验收。

### 19.3 第一批 PoC-01 本地 G1 验证任务（规划分支：`poc/g1-network`）

下一轮按授权从 `dev` 切出唯一任务分支 `poc/g1-network`（不提前创建其他 `poc/*` 分支），仅覆盖以下在 WSL2 隔离环境下安全可测的 **G1 `W` 子项**，完成后经审查测试合并回 `dev`：

1. **纳入首批候选及子项边界**：
   - `T01-01 (W 子项)`：三命名空间单 WAN（静态/模拟 DHCP）+ LAN1（`10.10.10.1/24`）基础 IPv4 转发、自动 `nftables` SNAT/Masquerade、未授权 WAN 禁管验证（不含 `systemd-networkd` 服务启停与重启恢复）。
   - `T01-02 (W 子项)` & `T01-03 (W 子项)`：多 `veth` 端口、Linux `bridge`（`vlan_filtering 1`）、多 LAN（`LAN1 10.10.10.1/24` + `LAN2 10.10.20.1/24`）、扩展 IP、默认跨 LAN 隔离与显式放行、802.1Q VLAN access/trunk/PVID 转发与跨域防泄漏（不含物理驱动/`ethtool -p`）。
   - `T01-06 (W 子项)`：`dnsmasq` 2.90 多 LAN 隔离 IPv4 DHCP 地址池（`.100–199`）、池内外静态绑定、MAC 黑白名单、Option 下发与配置重载（需在 `poc/g1-network` 阶段评估最小 Python/轻量 DHCP 测试客户端以核验完整 DORA 报文，不污染宿主）。
   - `T03-01 (W 子项)`：无可选组件条件下 `dnsmasq` 2.90 双栈基础 DNS 解析（`A`/`AAAA`）、本地域记录（`home.arpa`）不外发与受控上游转发。
   - `T01-09 (W 子项)`：`nftables` 基础门禁、ACL 拒绝立即作用于已建立与新连接（`conntrack` 状态与显式阻断规则先后验证）、SNAT 豁免、DNAT 与 Hairpin NAT、基础 IPv6 入站放行（必要 ICMPv6）与未授权入站丢弃。
   - *其余 G1 项（`T01-04` PPPoE、`T01-05` 光猫、`T01-07` 动态 PD、`T01-10` 断电与 120s 独立恢复）主要依赖 `pppd`/`V`/`H`，仅在需要时记录纯配置/脚本预演，不列入首批核心实测宣称*。
2. **实验拓扑（全隔离，零宿主改动）**：
   - 在单一 `unshare -Ur` 用户命名空间内并行拉起 4 个独立子网络命名空间：`ns_wan`（模拟上游 `198.51.100.1/24` 与模拟本地 DNS 上游）、`ns_dut`（虚拟软路由：`wan0`、`br_lan1`、`br_lan2`、VLAN 子口，命名空间内独立开启转发）、`ns_cli1`（LAN1 终端）、`ns_cli2`（LAN2/VLAN 终端），各端以成对 `veth` 互联。
3. **工具、版本来源与不冻结声明**：
   - `W` 本地验证工具沿用当前已核验 WSL2 套件（`iproute2 6.1.0`、`nftables 1.0.9`、`dnsmasq-base 2.90`、`python3`、`ss`、`ping`）；Debian 13 Trixie 目标候选仍为 `systemd-networkd`、`pppd`、`iproute2`、`nftables`、`dnsmasq`（均保持未冻结）。如 `poc/g1-network` 确需 `tcpdump`/`conntrack`/`dig` 等轻量诊断包，须在任务阶段明确评估并记录版本/用途，不得提前安装全套 G2–G5 技术栈或编写正式业务代码。
4. **验证步骤、预期结果与失败处置**：
   - 按 `T03-01` & `T01-06` → `T01-01` → `T01-02/03` → `T01-09` 顺序执行可重复脚本：生成隔离拓扑 → 下发临时规则/配置 → 发送真实跨命名空间 ICMP/TCP/UDP/DNS/DHCP 探针 → 校验正反用例（必通与必阻断）。
   - 失败时保留脱敏 `ip addr/route`、`bridge vlan`、`nft list ruleset`、`dnsmasq` 日志与断言输出并标记 `部分通过` 或 `失败`，不得删除安全规则来凑通过。
5. **证据保存与清理恢复机制**：
   - 隔离验证脚本与合成配置存放于 `poc/g1/`，脱敏结果记录按 run ID 存放于 `evidence/poc-01/`（仅记规则、路由、脱敏日志、子项判定 `W-PASS`/`BLOCKED`/`FAIL`，严禁提交私钥/凭据/含真实流量的原始抓包）。
   - 每个脚本使用 `trap` 终止子命名空间与后台 `dnsmasq`/测试服务，进程退出即自动销毁所有虚拟 `veth`/`bridge`/命名空间；验证前后核对宿主 `ip route`、`nft list ruleset`（如无变化）、`sysctl net.ipv6.conf.all.forwarding` 未被修改。


## 20. PoC-01A 首批 G1 W 子项实测记录与技术发现（2026-12-12｜分支 `poc/g1-network`）

在任务分支 `poc/g1-network` 完成 PoC-01A 实施：修正 `docs/POC_VALIDATION_MATRIX.md` 环境去重约束（标准 Debian 实机可承担适用 `V` 级验证、非硬件依赖项不强制双物理机逐项重复），构建可重复无特权 `unshare -Ur`/`unshare -n` 隔离套件（`poc/g1/`），并在先加载默认安全拒绝防火墙的前提下执行首批 6 项 `W` 子项真实报文验证：

1. **执行结果（6 项 `W-PASS`，23/23 正负向用例通过，详见 `evidence/poc-01/poc-01a-g1-w-report.md`）**：
   - `T01-01`（4 用例 `W-PASS`）：LAN1→WAN HTTP 转发、自动 Masquerade（WAN 观测源 `198.51.100.2`）、授权 LAN1 访问管理测试口 `8443`、未授权 WAN 访问（`198.51.100.2:8443` / `10.10.10.1:8443` / `:22`）全部阻断、无可选组件网口/监听运行。
   - `T03-01`（5 用例 `W-PASS`）：`dnsmasq` 2.90 IPv4/IPv6（`10.10.10.1:53` / `[fd10:10:10::1]:53`）本地域 A/AAAA 与 `NXDOMAIN`、模拟上游转发 A/AAAA、上游日志验证 `*.home.arpa` 零泄漏、上游故障时外部失败而本地域可用、上游恢复后解析自动恢复。
   - `T01-06`（5 用例 `W-PASS`）：真实 `AF_PACKET` DHCPv4 DORA 握手、Option 3/6/15/42 下发、池内静态保留（`.150`）自动排除动态地址（获 `.151`）、池外静态（`.50`）、黑名单拒绝（`:99`）、多 LAN 隔离（`10.10.10.x` vs `10.10.20.x`）、配置变更重启租约保留及白名单模式（`dhcp-ignore=tag:!known`）。
   - `T01-02`（3 用例 `W-PASS`）与 `T01-03`（2 用例 `W-PASS`）：多 `veth`/多桥、默认跨 LAN 隔离、显式 ACL 精细放行（仅放通 `:9001`、阻断 `:9002` 与反向）、LAN1 扩展网段 `10.10.11.0/24` 网关与 NAT、VLAN `br_vlan`（`vlan_filtering=1`）Access PVID 10/20 ↔ Trunk Tagged 10/20 转发，以及 L2 广播帧与 L3 跨段零泄漏。
   - `T01-09`（4 用例 `W-PASS`）：ACL 首条匹配与已建立/新连接即时阻断（`acl_pre_deny` 插于 `ct established,related` 之前，阻断端口 `9100` 已建立流与新连接同时保持无关 `9101` 流，撤规则后恢复）、自动 SNAT vs 自定义 NAT 豁免（`198.51.101.10` 保持原源 `10.10.10.101`）、DNAT + Hairpin NAT 默认关闭/开启开关（纯 L3 接口 `d_lan_hp`）、IPv6 未授权入站拒绝与必要 ICMPv6/出站回程/授权入站放行。
2. **重要实测发现（不隐瞒环境差异）**：
   - `dnsmasq` 默认发送 DHCPOFFER 前执行 1–3 秒 ICMP 冲突探测（`no-ping` 可跳过，生产建议保留冲突检测）；配置标签须使用 `set:<tag>` 赋值、`tag:<tag>` 匹配，且配置文件禁用 `no-ping` 写法为 `no-ping` 而非 `dhcp-no-ping`。
   - 宿主加载 `br_netfilter`（Docker 默认开启 `net.bridge.bridge-nf-call-iptables=1`）会拦截 Linux 网桥上的 L2 桥接帧并破坏桥接口的 L3 DNAT Hairpin；因此本套件 Hairpin 开关在独立非桥接 L3 口验证，并将 `bridge-nf-call-*=0` 与 Docker 共存作为 `V`/`H` 必测项留存追踪。
3. **重复运行、异常清理与宿主不变性**：
   - 已执行多次重复运行（均 35s 左右通过）；对 `run_g1_w.py` 注入 `SIGTERM` 异常中止验证，`unshare --kill-child=SIGTERM` 与进程组回收将全部临时命名空间与 `/tmp/nexvia_g1_lab_*` 清理干净（`leftover: []`）。
   - 实验前后核对宿主 IPv4/IPv6 路由、转发 sysctl 及 `/etc/resolv.conf` 均完全未变；宿主 `nft list ruleset` 因非 root 权限返回 `Operation not permitted`（如实标为不可核实，且实验中所有 `nft` 操作均在子命名空间内部执行）。

---

## 21. PoC-01B-W 实测收敛与后续 Debian 实机验证计划（2026-12-12｜分支 `poc/g1-network`）

基于 PoC-01A 审查基线 `2710590`，完成 **PoC-01B-W**（`Run ID: POC01B-W-20261212T140703Z` 与 `POC01B-W-20261212T140747Z` 两次独立全量连续通过，历史索引见 `evidence/poc-01/INDEX.md`）：

### 21.1 PoC-01A 独立审查意见修正
1. **负向测试补齐正向对照**：在 `T01-01`（`:22` 正常拒绝 vs `:8443` LAN1 授权 200）、`T03-01`（上游查询日志记录非本地域的同时本地域零泄漏 + 上游 `dnsmasq` 进程存活校验）、`T01-06`（黑名单拒绝同时校验 `dnsmasq` 进程存活）、`T01-02`/`T01-05`（LAN2 访自身网关 `rc=0` 对照跨 LAN/光猫阻断）、`T01-09`（IPv6 入站测试前先验证 WAN IPv6 路由可达）全面补齐正向对照，排除服务未启动或无路由造成的假阴性。
2. **VLAN 广播隔离正向对照**：`T01-03` 在发 L2 广播帧探测 `ns_v20` 零接收的同时，在同 VLAN 接口 `v_vtrk.10` 同步抓包确认收到 ≥3 帧广播包，消除接收端失效假阴性。
3. **宿主机不变性硬失败**：`run_g1_w.py` 将可核实的宿主变化（IPv4/IPv6 路由、转发 sysctl、`/etc/resolv.conf` 及可读写状态的 `nftables`）纳入返回码 `1` 硬失败条件；非 root 不可读项继续如实标记。
4. **Run ID 与历史证据保留**：每次运行生成独立 `evidence/poc-01/runs/<run_id>/` 与 `INDEX.md` 增量索引，保留 PoC-01A 基线与历次运行记录，不再覆盖旧证据。
5. **诚实区分 Hairpin 状态**：`T01-09` 区分独立三层接口 `d_lan_hp` Hairpin NAT（`PASS`）与桥接 `br_lan1` 在宿主 `br_netfilter=1` 下的未解决状态（`BLOCKED`），整项状态由原 `W-PASS` 修正为 `PARTIAL`。

### 21.2 剩余 G1 及 G2 前置 `W` 子项实测结论（共 12 项 42 条用例：41 PASS + 1 BLOCKED）
1. **回归通过（6 项）**：`T01-01`、`T03-01`、`T01-06`、`T01-02`、`T01-03` 保持 `W-PASS`；`T01-09`（5 用例：4 `PASS` + 1 `BLOCKED`）记为 `PARTIAL`。
2. **G1 剩余 `W` 子项（4 项均 `PARTIAL`）**：
   - `T01-04`（3 用例 `PASS`）：WAN 静态（`198.51.100.2`）↔ DHCP 租约（`.30`）双向切换无僵尸地址/路由、link down 路由回收恢复、MTU 1492 下 `nftables rt mtu` 将 WAN 侧实包 TCP SYN MSS 由 `1460` 钳制至 `1452`。
   - `T01-05`（3 用例 `PASS`）：LAN1 经 `d_modem` 独立接口直通光猫管理端（`192.168.100.1:8089`，观测源 `192.168.100.2`）、未授权 LAN2 阻断（含 LAN2 网关可达对照）、光猫网段与 LAN 重叠及双光猫同地址预检拦截。
   - `T01-07`（3 用例 `PASS`）：原生 IPv6 转发无 NAT66、`dnsmasq --enable-ra` 发出 `fe80::` 源 RA（`PIO fd10:10:10::/64` + `RDNSS`）并完成终端 SLAAC、上游非直连双栈端点下 IPv4/IPv6 单协议族失效双向不互相拖垮。
   - `T01-10`（2 用例 `PASS`）：`nft -c -f` 拒绝损坏候选且保持现有管理口 `8444` 200；误配锁定 LAN1 管理后触发规则快照原子回滚恢复 LAN1 `200`，同时保持 WAN `8444` 拒绝与跨 LAN 隔离规则不被误删。
3. **G2 前置 `W` 子项（2 项均 `PARTIAL`，不视为进入 G2）**：
   - `T01-08`（3 用例 `PASS`）：双 WAN（`wan0`/`wan1`）独立路由表 + `fwmark` 精确出站、`wan1` 失效下绑定出接口探测失败且严格表 `prohibit` 禁止越权回退 `wan0`、授权主备故障切换（`wan0`→`wan1`）与恢复回切。
   - `T01-11`（4 用例 `PASS`）：`10,000` IPv4 `/24` + `5,000` IPv6 `/48` 双栈 `interval set`（`auto-merge`）~65ms 加载并准确命中/放过非 CN IP；`v1 -> v2` 原子替换；损坏语法与 `0.0.0.0/0` 全网段候选拦截并保留内核旧版；清空 `cn4` 后 IPv4 退回普通转发同时 IPv6 `cn6` 不受影响。

### 21.3 收敛后的标准 Debian 实机验证清单（优先由 N3710 裸机承担适用 `V`/`H`）
以下 7 类能力受限于 WSL2 共享内核/Ubuntu 宿主演示边界，必须在标准 Debian 13 目标环境完成实测（后续获擦盘与控制台授权后，**优先由 N3710 隔离裸机承担适用的 `V`/`H` 验证，不默认额外创建虚拟机**）：
1. **`systemd-networkd` 网络配置及持久化**：`wan`/`lan`/VLAN/多口绑定由 `.network`/`.netdev` 声明式托管、热更新无残余与重启恢复一致性。
2. **PPPoE**：`pppd` + `systemd-networkd` 真实拨号、并发访问光猫、反复断线重拨清理、真实运营商 MTU/MSS/PMTU。
3. **IPv6 `DHCPv6-PD`**：单 `/64` 与大前缀（如 `/56`）获取、向下游 LAN 委派、重拨前缀变化与旧前缀 `preferred_lft=0` 弃用。
4. **默认 LAN 桥接环境**：默认多口网桥与 `dnsmasq` DHCP/RA/`systemd-resolved` 端口治理在 Debian 启动时序下的协同。
5. **`br_netfilter` 与桥接 Hairpin NAT 问题**：在标准 Debian 关闭 `net.bridge.bridge-nf-call-iptables=0`（及 `ip6tables`/`arptables`）后复测 `br_lan1` 桥接 Hairpin NAT 与桥转发兼容性。
6. **Docker 安装前后网络行为对照**：安装/启动 Docker 前后 `nftables` 基础门禁、跨 LAN 隔离、ACL 及桥接 Hairpin 的对照检查（确保 Docker 规则不越权绕过防火墙）。
7. **基础网络启动及故障恢复**：断电复电开机自启、无外网/无可选组件自治、120 秒独立管理恢复进程（跨配置/DB/服务崩溃）及本地控制台救援。

---

## 22. PoC-00C-H N3710 实验机准备、隔离拓扑与 G0-V/H 准入（2026-12-13）

在用户授权启动 **PoC-00C-H** 后，沿 `poc/g1-network` 核对 `PoC-01B-W` 基线（`2260479`，`dev` `4bc5bc2` 保持未合并），经独立 SSH 密钥（`id_ed25519_nexvia`）连接 N3710 裸机（`nexvia-lab` / `10.10.10.107`）完成只读能力核查、物理网口映射、防生产网段重叠拓扑设计、恢复机制制备及首轮 SSH/SCP hash 往返部署，详细设计与脱敏基线见 `poc/n3710/README.md` 与 `evidence/poc-00c-h/nexvia-lab-baseline.md`：

### 22.1 实测硬件、软件与纯净基线状态
- **系统与硬件**：`Debian GNU/Linux 13 (trixie)` `13.8`，内核 `6.12.117+deb13-amd64`；N3710 4 核 / `7848 MiB` RAM / 59 GiB SATA（根分区可用 `50.1 GiB`）；APT `/etc/apt/sources.list.d/debian.list` 有效；`openssh-server`、`systemd 257.13-1~deb13u1`、`iproute2 6.15.0-1`、`nftables 1.1.3-1`、`ifupdown`、`dhcpcd-base` 已装。
- **纯净基线对比 WSL2**：`docker.io` / `docker-compose` 未装、`br_netfilter` 未加载、`systemd-resolved` 未装、`systemd-networkd` 预装但处于 `disabled`/`inactive`；无特权 `unshare -Urn` 实测通过（`veth` + `bridge vlan_filtering=1` + `nft`），`/dev/net/tun` 存在，内核已启用 `NF_TABLES`/`NFT_NAT`/`NFT_CT`/`BRIDGE_VLAN_FILTERING`/`VLAN_8021Q`/`PPP`/`PPPOE`/`IP_MULTIPLE_TABLES`/`IPV6_MULTIPLE_TABLES`。
- **APT 最小前置工具（候选核验可用、未预装 Docker）**：`dnsmasq-base`、`ppp`、`conntrack`、`tcpdump`、`ethtool`、`curl`、`jq`、`chrony`。

### 22.2 物理网口映射与 `10.10.10.0/24` 重叠防泄漏隔离规则
- **物理网口清单**（全部 `r8169` `[10ec:8168] rev 07`，均带 3 个 LED sysfs 节点）：
  - `enp4s0`（`0000:04:00.0`，MAC `00:e1:90:10:10:11`）：当前唯一 `UP` 网口，接生产 J4125 LAN 获取 `10.10.10.107/24`；划定为**专用 SSH 管理口 + APT 受控通道**，严禁加入 `br_lan*` 网桥或绑定 `dnsmasq` DHCP/RA。
  - `enp1s0`（`0000:01:00.0`，MAC `00:e1:90:10:10:0e`）：`DOWN`，划定为**实验 WAN1**（隔离上游模拟 ISP/PPPoE/IPv6-PD/光猫）。
  - `enp2s0`（`0000:02:00.0`，MAC `00:e1:90:10:10:0f`）：`DOWN`，划定为**实验 LAN1（`br_lan1`）**，仅接物理隔离测试终端/交换机。
  - `enp3s0`（`0000:03:00.0`，MAC `00:e1:90:10:10:10`）：`DOWN`，划定为**实验 LAN2 / VLAN Trunk / WAN2**。
- **网段重叠保护**：并发保留 `enp4s0` 管理时，实验 LAN1 优先采用独立隔离路由域/命名空间或不重叠实验段；涉及默认 `10.10.10.1/24` 独占验证时切换独立管理点并经本地控制台兜底，严禁向生产网泄漏 DHCP/RA 或改动 J4125。

### 22.3 恢复机制、实机硬件发现与 G0-V/H 准入核查结论
- 已制备并完成 SHA256 往返校验的脚本位于 `poc/n3710/`：`probe_lab.py`（只读采集与脱敏）、`prep_host_root.sh`（基线快照 `/var/backups/nexvia-baseline/`、最小非 Docker 装包、`nexvia-lab-rollback` 与基于 `systemd-run --on-active=120s` 的独立 120 秒回退保护）、`deploy_roundtrip.py`（SSH/SCP 往返）。
- **特权准备执行结果（用户已实机运行 `sudo bash ~/nexvia-lab/staging/prep_host_root.sh --prepare`）**：
  - 成功生成 `/var/backups/nexvia-baseline/baseline-deb13-20261212T161942Z.tar.gz`（含 `.sha256` 与 `latest.tar.gz`）；
  - 成功安装 8 个最小包（`chrony 4.6.1-3+deb13u2` 替代 `systemd-timesyncd`、`conntrack 1:1.4.8-2`、`curl 8.14.1-2+deb13u7`、`dnsmasq-base 2.91-1+deb13u2`、`ethtool 1:6.14.2-1`、`jq 1.7.1-6+deb13u4`、`ppp 2.5.2-1+1`、`tcpdump 4.99.5-2`），`docker.io=NOT_INSTALLED`、`br_netfilter=NOT_LOADED`、`enp4s0` 管理通道完好；
  - 已部署 `/usr/local/sbin/nexvia-lab-rollback` 与 `/usr/local/sbin/nexvia-lab-timed-apply`。
- **实机硬件发现（`TV01` / `T01-02`）**：对 `enp1s0`/`enp2s0`/`enp3s0` 执行 `sudo ethtool -p <iface> 10` 均返回 `Cannot identify NIC: Operation not supported`，确认 N3710 `4×r8169`（`10ec:8168` rev 07 / `6.12.117+deb13-amd64`）驱动不支持 `ETHTOOL_PHYS_ID` 闪灯定位，符合 `TECH §3.1` 与 `T01-02`“不支持明确展示”规则；后续物理贴签改用逐口插线观察 `carrier=1`（`prep_host_root.sh --identify-by-link`）或 sysfs LED 试探。
- **G0-V/H 实时检查状态（二次探针复核）**：
  - `G0-H-01`（Debian 13.8、4×r8169、SSH 通道）：**PASS**；
  - `G0-H-02`（内核能力与 `unshare -Urn`）：**PASS**；
  - `G0-H-03`（Docker 安装前纯净 Debian 基线，未加载 `br_netfilter`）：**PASS**；
  - `G0-H-04`（8 个最小非 Docker 工具安装到位）：**PASS**；
  - `G0-H-05`（基线快照与 120s 回退落盘）：**已实机确认完成**（非 root 探针因 `/var/backups/nexvia-baseline` 为 `0750 root:root` 报 `INSTALLED_DIR_0750_NON_ROOT`，用户已实测确认备份包及回退脚本均已生成）；
  - `G0-H-06`（`enp1s0`/`enp2s0`/`enp3s0` 物理接线与链路贴签）：**PENDING_WIRING**（当前三口仍未接线）。

### 22.4 PoC-01V/H 后续验证任务与顺序
已按本节规划完成 N3710 `enp1s0 ↔ enp2s0` 物理对插并执行 Pre-Docker 与 Post-Docker 实机验证，详细结果见 §23。

---

## 23. PoC-01V/H N3710 标准 Debian 13 实机与 Docker 前后对照实测结论（2026-12-13）

在用户完成 N3710 `enp1s0 ↔ enp2s0` 物理对插（`enp4s0` 全程保留为 `10.10.10.107/24` 专用 SSH 管理与 APT 通道，彻底隔离 `10.10.10.0/24` 生产网）后，于 `poc/g1-network` 运行 [run_poc01_vh.py](../poc/n3710/run_poc01_vh.py) 完成 Pre-Docker 与 Post-Docker 两阶段实机验证：

### 23.1 Pre-Docker 纯净 Debian 13 实测（6 项 `VH-01～06`，12/12 用例全部 `PASS`，见 `evidence/poc-00c-h/poc-01vh-pre-docker.md`）
1. **`VH-01`（`T01-02`/`T01-04`）**：`enp1s0 ↔ enp2s0` 真铜缆千兆全双工协商（`1000Mb/s`），对端断连/恢复 `carrier` 精准跟随（`0 -> 1`），并实证 `r8169` 不支持 `ethtool -p`（`Operation not supported`）。
2. **`VH-02`（`T01-01`/`T01-02`/`T01-03`/`T01-06`）**：`systemd-networkd` 257.13 托管 `enp1s0` DHCPv4（`RouteTable=201` + `[RoutingPolicyRule]`）+ `dnsmasq` 2.91（无 `systemd-resolved` 冲突）经 `br_nex_lan1`→物理线 SNAT 出网与 `systemctl restart systemd-networkd` 重启恢复全部通过（`table_201` 恢复、`after_restart_ok: true`）；实证 `systemd-networkd` 重启会清除外部手工 `ip rule`，且 `From=10.20.10.0/24` 会误劫持本机 `dnsmasq` 回包，因此必须用 `[RoutingPolicyRule] IncomingInterface=`；同机完成 `bridge vlan_filtering=1`（VID 10/20 通，跨 VLAN `10->20` 丢包）。
3. **`VH-03`（`T01-04`/`T01-05`）**：模拟对端 `pppoe-server`（`4.0-1`）+ 真实 `pppd`（`rp-pppoe.so`）连续两轮拨号 `ppp0`（`MTU 1492`）、`tcpdump` 实包抓包确认 TCP SYN MSS 由 `nftables rt mtu` 钳制为 `1452`、拨号并发经底层 `enp1s0`（`192.168.100.2`）访问模拟光猫（`192.168.100.1:8089`），断开 `pppd` 后无残留接口与路由。
4. **`VH-04`（`T01-07`）**：结合 RFC 8415 模拟对端 [dhcpv6_pd_sim.py](../poc/n3710/dhcpv6_pd_sim.py)，`systemd-networkd` 经物理网线获取 `/56` `DHCPv6-PD`（`2001:db8:5600::/56`）并向下游 `br_nex_lan1` 委派 `2001:db8:5600:1::/64`、发出 RA 完成终端 SLAAC 原生出网（无 NAT66）；随后轮换前缀至 `2001:db8:5700::/56`，客户端自动获得 `2001:db8:5700:1:...` 并把旧前缀 `5600:1:...` 标为 `deprecated`（实证需等待 IPv6 DAD `tentative` 结束并区分 `table inet` `meta nfproto ipv4 masquerade`）。
5. **`VH-05` Pre-Docker（`T01-09`）**：未装 Docker 且未加载 `br_netfilter` 时，`br_nex_lan1` 双桥口 DNAT 与同口 Hairpin NAT 直接成功（`hairpin_peer=10.20.10.1`），解除原 WSL2 `BLOCKED` 阻塞；`conntrack -D` 精确清除目标连接 `9100` 同时保留 `9101`。
6. **`VH-06`（`T01-10`）**：使用 `--timer-property=AccuracySec=1s` 实证独立 `systemd-run` 回退机制清理 `nexvia_*` 表、重置 `ip_forward=0`；并记录 `systemd-run` 默认 `AccuracySec=1min` 会延迟定时的实测陷阱（另注：Pre-Docker 结尾因机上初代 `nexvia-lab-rollback` 调用 `systemctl restart networking.service` 触发 `enp4s0` `dhcpcd` 重续短暂超 10s，导致退出瞬时 `mgmt_invariance` 记 `False`，紧随核查确认 `enp4s0` 已立即恢复 `10.10.10.107/24` 且未影响后续操作）。

### 23.2 Post-Docker 安装前后对照实测（`VH-POST-DOCKER`，5/5 用例 `PASS`，见 `evidence/poc-00c-h/poc-01vh-post-docker.md`）
1. **Debian 13 打包依赖发现**：使用 `--no-install-recommends` 安装 `docker.io`（`26.1.5+dfsg1-9+deb13u1+b1`）时仅安装 `dockerd`/`containerd`，`docker` CLI 位于 `Recommends` 的 `docker-cli` 包中，实施与组件目录需显式并列指定 `docker.io` + `docker-cli`。
2. **`br_netfilter` 决胜对照（解决 `TV01`/`TV07`/`TV08`）**：
   - 安装并启动 `dockerd` + 创建 `nexvia_test_net` 后，内核立刻加载 `br_netfilter` 并自动设置 `net.bridge.bridge-nf-call-iptables=1`；
   - **默认 `=1` 时**：`br_nex_lan1` Hairpin 请求返回 `peer=10.20.10.101`（绕过了 `br_nex_lan1` 上的 Hairpin `masquerade`，依赖 `br_netfilter` 在 L2 帧上强行做 L3 conntrack 反转换）；
   - **显式设为 `net.bridge.bridge-nf-call-iptables=0`（及 `ip6tables=0`）后**：Hairpin SNAT 立即恢复与 Pre-Docker 完全一致的行为（`peer=10.20.10.1`），二层桥内流量不再被 `br_netfilter` 误截获；
   - **规则共存**：`table inet nexvia_poc` 与 Docker 通过 `iptables-nft` 建立的 `DOCKER`、`DOCKER-USER` 规则共存且互不清空（`MGMT invariance: True`）。

### 23.3 剩余待办（不误标闭环）
- 仍需后续阶段补证：**无外网/无组件冷重启开机自治**（需实机 reboot 验证，归入后续 G1 收尾 / G5）、**运行态容器发布端口防 WAN 绕过实测**（`T03-07`）、**真实运营商宽带 PPPoE/单 `/64` 与 `/56` PD/多终端兼容性**（`P`）、以及 **J4125（Intel i226 / 16GB）第二生产硬件全套兼容验证**（`H(双机)`）。
- 已于 `dev`（`2198df2`）完成 `poc/g1-network` 合并与回归，并经分支 `poc/g2-tproxy` 开展 G2 `W` 阶段验证（见 §24）。

---

## 24. PoC-02 G2 上游版本/许可核查、方案 A/B 实测对比与 `W` 阶段结论（2026-12-13）

在完成 `poc/g1-network` 合入 `dev`（`2198df2`）、集成回归及远程 CI 通过（Run `49050331379`）后，从 `dev` 建立 `poc/g2-tproxy` 分支开展 **PoC-02 G2 上游基线核查与 `W` 阶段隔离实测**（不改变需求/架构、不修改 `Omnia` 原仓、不提前冻结正式选型、不编写业务代码）。

### 24.1 G2 上游版本、构建与许可证台账（实查记录，仍不冻结正式选型）

| 制品 / 上游 | 实查来源 / Commit / Tag | 校验哈希 / 构建属性 | 许可状况与边界提醒 |
|---|---|---|---|
| `miozen/Omnia`（`dev`） | Commit `78ad0860bf6959a59dc4211dd4a5f732a0156388`（2026-12-02）；`profiles/main-profile.json` blob `a292ada8e961362958062864d0c9e883e19f5f66` | `luci-app-omnia/Makefile` 0.1.0-1；原生含扩展元数据 `x_rule` 与运行时占位组 `"🍭 手动选择"` | 用户确认 `Omnia` 为自有项目、授权后续面向 Debian 独立迁移改造（具体方案届时详议，当前原仓只读不改）；剥离 `x_rule` 并补齐 `"🍭 手动选择"` 后分别通过 `sing-box 1.14.9` 与 `1.15.0-beta.1 check`（`rc=0`，含 `dns_mode: hijack`） |
| `SagerNet/sing-box`（候选核心） | `v1.14.9`（2026-12-11）；**最新 1.15 测试版 `v1.15.0-beta.1`**（2026-12-12，`rev f2f39e6`，依用户确认切至 1.15 测试版开展实验） | `v1.15.0-beta.1` 包 SHA256 `de79d0b54d1e633072b97500d914ee22917cbe5cd328b01a1d2a74dc6cc1d686`，二进制 SHA256 `25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645`（`go1.27.5` / `CGO: disabled`，构建 `Tags` 不再包含 `with_gvisor`） | `GPL-3.0-or-later`；通过独立进程/命名空间运行并经 Unix Socket/REST 控制，避免静态链接耦合；PoC 使用 `v1.15.0-beta.1` 验证前向兼容，生产最终是否跟进 `1.15` 正式版待 G5 收口定版 |
| 国内 IP / 规则集候选 | `gaoyifan/china-operator-ip`、`carrnot/china-ip-list`；`SagerNet/sing-geoip`、`SagerNet/sing-geosite` | 上游源码结构与根目录文件实查 | 前两者 `MIT`；`sing-geoip` / `sing-geosite` `LICENSE` 为 `GPL-3.0-or-later`（G5 打包/分发须按组件边界单独归档来源与许可） |

### 24.2 `sing-box 1.14.9` 实操方案 A vs 方案 B 隔离实证与内核发现

在 [run_g2_w.py](../poc/g2/run_g2_w.py) + [lab.py](../poc/g2/lab.py) 的 `unshare -Urn` 七命名空间隔离环境实测（`POC02-W-20261213T013114Z`，`10` 项 `22` 条断言全命中，`Host invariance: True`）：
1. **方案 B（共享宿主 netns 运行 `sing-box` `auto_route=true` + `auto_redirect=true`）实测冲突（`T02-03`）**：
   - 实查 `sing-box 1.14.9` 生成的 `table inet sing-box` 含 `meta mark set meta mark & 0x00002023 | 0x00002023`（按位掩码会清零高位多 WAN `fwmark` 如 `0x100`/`0x200`）、劫持 `th dport 53` 重定向至 `172.18.0.2`（冲突 LAN `dnsmasq` 53），并在 `ip rule` 插入 `9000/9001/9002/32768`。若采用方案 B 必须关闭/深度改造 `auto_redirect` 或严格隔离 mark/DNS 钩子。
2. **方案 A（独立 `ns_proxy` netns + `px_in`/`px_out` 双 veth）实测优先性（`T02-01`～`09`、`T02-12`）**：
   - 宿主 `ns_dut` 零 `table inet sing-box`、零 `32768` 规则、LAN `dnsmasq` 与多 WAN 策略表完全独立；
   - 通过 `px_in` 不做前置 SNAT，`sing-box` `tun0` 内实日志仍准确观察到原始 LAN 终端源 IP（`10.10.10.101` 与 `[2001:db8:100:10::101]`），并正确代理 TCP 与 UDP（5.31ms）且外层 `px_out` 经 `WAN1`/`WAN2` 零回环出站；
   - **暴露并修复的关键路由边界**：
     1. 必须将 IPv6 组播 `ff00::/8` 与 IPv4 链路本地/组播/广播列入一级 `post_dnat_classify` 保护规则，否则 LAN 终端发出 ICMPv6 Neighbor Solicitation 等 `ff02::/16` 报文会落入 `divert_v6`（已修复并验证 `cnt_px_divert_v6_delta=0`）；
     2. WSL2 内核缺失 `nft_fib_inet` 模块（`fib daddr type local` 报 `No such file or directory`，`sing-box` 自身日志亦报相同 `WARN` 并退化为地址集排除），`W` 环境以显式接口 IP 集合替代并在 Debian 13 `V`/`H` 实测 `nft_fib_inet` 行为；
     3. **`T02-01`～`09`、`T02-12` 实测数据**：`D56`/`D79`（TUN 正常但节点全灭仍进 TUN 且零泄漏直连 vs `SIGKILL` 仅触发单族直连并保留人工暂停对象 `10.10.10.102`）、并发崩溃+WAN2 抖动+CN 集替换无残留、严格 WAN2 阻断不越权回退 WAN1、`/56` PD（子 `/64` `2001:db8:100:ff::2`）与单 `/64` `IA_PD` 代理网口 `/128`（`2001:db8:300::2`）零 NAT66、WAN2 DNAT 与 IPv6 入站回程 `ct mark` 零进 TUN、ACL 即时阻断已建立代理流且不中断无关客户端、客户端 `SO_MARK=0x10` 伪造防护、1380B 瓶颈 PMTU/ICMPv6 PTB 与 5000 条 CIDR 集加载（52.48ms；64KB×10 直连 3.31ms vs 方案 A TUN 5.76ms）。
   - ** honest `PARTIAL` 说明（`T02-08`）**：因 WSL2 宿主 `br_netfilter=1` 不可在无特权命名空间改为 `0`，`br_lan1` 桥接 Hairpin 可达且零入 TUN（`cnt_px_divert=0`），但目标侧见到原始源 `10.10.10.102`；该特性已于 `PoC-01V/H` 在 N3710 Debian 13 证实设为 `0` 即可恢复 `10.10.10.1`，将在 G2 N3710 `V`/`H` 实机联合测试中与 `sing-box` 一起复验。

### 24.3 N3710 `PoC-02V/H` 实机联合测试结论与剩余待办（2026-12-13）
用户已在 N3710（`nexvia-lab`、`6.12.117+deb13-amd64`、物理铜缆 `enp1s0↔enp2s0`、`enp4s0` `10.10.10.107` 保持隔离不变）实机完成 `sudo python3 ~/nexvia-lab/staging/run_poc02_vh.py`（Run ID `POC02-VH-20261213T020517Z`，见 [poc-02vh.md](../evidence/poc-02/poc-02vh.md)），**`VH-G2-01`～`06` 全部 6 组 8/8 用例 `PASS`，`MGMT invariance: True`**：
1. **`VH-G2-01`（`T02-01`/`02`/`03`）**：实证 Debian 13 内核原生支持 `nft_fib_inet`（`fib_supported=true`，`sing-box v1.15.0-beta.1` 无 `missing nft_fib_inet` 告警），`Omnia` 剥离 `x_rule` 后过 `1.15 check`，`systemd-networkd 257.13` `[RoutingPolicyRule] FirewallMark=0x10/0x50` 经重启后持久保留；实线双栈 CN 直连零入 TUN、非 CN/UDP 单次进 TUN 且保留客户端源 IP、二级直连零回环，并实证 Debian 13 方案 B `auto_redirect` mark/53/32768 碰撞 vs 方案 A 宿主零碰撞。
2. **`VH-G2-02`（`T02-08`，闭环 WSL2 `PARTIAL`）**：在 Docker `26.1.5` 运行且显式设置 `bridge-nf-call-iptables=0` 后，`DOCKER-USER` 保持完好、`br_nex_lan1` 真桥接 Hairpin NAT 恢复标准 SNAT（`hairpin_peer="10.20.10.1"`）、WAN2 入站 DNAT 与 IPv6 回程经 `ct mark` 零入 TUN（`divert_leak_v4=0`、`divert_leak_v6=0`）。
3. **`VH-G2-03`（`T02-06`/`07`）**：实线 `/56` `DHCPv6-PD` 向方案 A `px_nex_out` 委派子 `/64`，二级直连 IPv6 以原生 `2001:db8:5600:ff::2` 出站（零 NAT66）；双 WAN 严格外层绑定与断线阻断成立。
4. **`VH-G2-04`（`T01-11`/`T02-12`）**：原子加载 **10,000 IPv4 + 4,000 IPv6 CIDR** 耗时 **`200.14 ms`**、可用内存开销 **`9,756 KiB`**；N3710 真铜缆 16 MiB 传输对比直连 `103.6 Mbps`（33.5% CPU）vs 方案 A `105.8 Mbps`（33.3% CPU）（Python HTTP 单流基线，未现 TUN 性能劣势）。
5. **`VH-G2-05` & `VH-G2-06`（`T02-04`/`05`/`09`/`12`/`T01-10`）**：真实 `pppd` PPPoE（`ppp0` MTU 1492）+ `tun0` 64KB PMTU、`acl_pre_deny` 即时切断活跃代理 TCP 流、D56/D79 节点全灭不回退 vs `SIGKILL` 单族回退且保持暂停客户端，测试结束清理彻底（`enp4s0`、`ip_forward=0`、`bridge-nf-call-iptables=1` 全量复原）。
6. **G2 剩余未闭环范围**：真实运营商单 `/64` 与 QUIC/复杂外网（`P`）、无外网冷重启自治、`sing-box` 1.15 正式版发布锁定（G5），以及 J4125（Intel i226 / 16GB）双机验证；下一步待授权合并 `poc/g2-tproxy` 回 `dev` 后进入 **G3（`PoC-03`: DNS 与独立组件隔离）**。

---

## 25. PoC-03 G3 上游核查、W 阶段全项实测与 N3710 `PoC-03V/H` 规划（2026-12-13）

已按授权将 `poc/g2-tproxy`（`9c9f13f`）合入 `dev`（合并提交 `8df0e66`，集成回归 `check_docs.py` + `unittest` + `poc/g1` + `poc/g2` 全部通过，CI `49055154991` `success`），并在新建分支 `poc/g3-dns-components` 上完成 **G3（`POC_VALIDATION_MATRIX.md` §4 全部 14 项：`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12`）** 的上游基线核查与 `W` 阶段隔离实测。

### 25.1 上游与 Debian 13 组件核查结论
1. **`kkkgo/PaoPaoDNS`**：`GPL-3.0`，仓库无 Release tag（官方 `docker-compose.yaml` 使用 `sliamb/paopaodns:latest`、`IPV6=no`，默认端口 `53/5304/7889`）；Nexvia 可选集成时必须锁定容器镜像 digest 并显式重映射至宿主私有回环端口（如 `127.0.0.1:5353`），严禁裸占 `0.0.0.0:53`。
2. **`sub-store-org/Sub-Store`**：`AGPL-3.0`（强传染性），最新 Release `2.44.51`（`2026-12-12T13:30:19Z`，`sub-store.bundle.js` digest `sha256:4df04188177e01dc81ae1111bd489fd31931fccc23f24b35bb368418c5ab42e0`）；只能作为独立容器或隔离进程提供 HTTP API，严禁与 Nexvia 核心源码混编。
3. **`cloudflare/cloudflared`**：`Apache-2.0`，最新 Release `2026.12.0`（`2026-12-03T15:00:24Z`，`cloudflared-linux-amd64` `sha256:55a73f40dfac9bee4a3bde83d8e8ff9364ba35816c4921adca949dc4fb9ba3ef`、`.deb` `sha256:463f9762f77350d19cccfa2e8a518f7d69465af9532ef68427c6d1f740c5417d`）；Debian 13 `trixie` 官方源无该包。
4. **`jeessy2/ddns-go` & Debian `trixie` 原生 DNS 包**：`ddns-go`（`MIT`，`v6.18.2`、`2026-12-11T11:56:39Z`）；N3710 Debian 13 `trixie` 官方源可安装 `unbound`（`1.26.3-0+deb13u1`）与 `dnsdist`（`2.1.4-1~deb13u1`）。

### 25.2 WSL2 `W` 阶段 14 项实测成果（[INDEX.md](../evidence/poc-03/INDEX.md)）
在 6 命名空间 `unshare -Urn` 拓扑（`ns_wan1` / `ns_wan2` / `ns_dut` / `ns_proxy` / `ns_svc` / `ns_cli1`）结合系统 `dnsmasq 2.90`（`--nftset`）、官方 `sing-box v1.15.0-beta.1` 与本地 `Node.js v20` 完成全套测试（[run_g3_w.py](../poc/g3/run_g3_w.py)）：
1. **14/14 全部 `W-PASS`（`POC03-W-20261213T053642Z`，连续两次运行通过且 `Host invariance: True`）**：涵盖系统独立基础 DNS 故障转移与加密/私网不降级（`T01-12`）、`dnsmasq --nftset` 动态集协同分流与共享 CDN IP 边界告警（`T02-10`）、组件故障下 `TUN` 零中断与 `Node.js` `Sub-Store` 独立回退（`T02-11`）、`PaoPaoDNS` 切换及回切（`T03-02`）、偏斜时钟拒绝校时后 TLS 建连（`T03-03`）、`CNAME`/`A`/`AAAA`/未知记录 `ECH` 不降级直连（`T03-04`）、`PaoPaoDNS` 经 `ns_proxy` 独立解析无循环且 `Omnia` `fake-ip` 配置通过 `sing-box check`（`T03-05`）、组件运行与更新双出站且更新失败不降级直连（`T03-06`）、WAN 侧 `22/53/1081/3001/5353/8443` 零暴露（`T03-07`）、多组件按任务独立选路（`T03-08`）、`cloudflared` 直连保活与 `Omnia` PID 不变（`T03-09`）、`DDNS` 指定 `WAN2` 出站非代理 IP 与 `CGNAT` 检测（`T03-10`）、无可用节点拉取阻塞且零直连泄漏（`T03-11`）及组件雪崩恢复自治（`T03-12`）。
2. **发现并记录的关键工程约束**：
   - `dnsmasq --nftset` 仅在接收 `--server` 上游响应时填充 `nftables` `flags timeout` 集合，静态 `--address=/.../` 本地记录不会触发 `nftset`；
   - `sing-box v1.15.0-beta.1` 配置存在非 `local` DNS 服务器时，必须显式声明 `route.default_domain_resolver`（否则 `sing-box check` 直接报错拒绝加载）。

### 25.3 N3710 `PoC-03V/H` 实机联合测试结论与剩余待办（2026-12-13）
已于 N3710（`nexvia-lab`、`6.12.117+deb13-amd64`、物理铜缆 `enp1s0↔enp2s0`、`enp4s0` 隔离不变）完成 `prep_poc03_root.sh`（安装 `unbound 1.26.3-0+deb13u1`、`dnsdist 2.1.4-1~deb13u1`、`nodejs 20.19.2+dfsg-1+deb13u3` 并禁用默认 53 服务，经官方 `public.ecr.aws/sliamb/paopaodns:latest` 拉取并记录 `sha256:df0f5689...`）与 `run_poc03_vh.py`（Run ID `POC03-VH-20261213T113339Z`，见 [poc-03vh.md](../evidence/poc-03/poc-03vh.md)），**`VH-G3-01`～`06` 全部 6 组 `PASS`，`MGMT invariance: True`**：
1. **`VH-G3-01`（`T01-12`/`T03-02`/`T03-04`）**：实证 Debian 13 默认启用 `unbound` AppArmor 约束（`/etc/apparmor.d/usr.sbin.unbound`），配置文件与 DoT 证书须置于 `/etc/unbound/`；在真实物理链路完成 `.lan` 零泄漏、真实 DoT TLS 验证与失败零明文降级、`CNAME` 双栈追查及 `dnsdist` 主备切换。
2. **`VH-G3-02`（`T03-02`/`T03-05`/`T03-07`/`T03-12`）**：实证在 Docker Hub 受限时可通过官方 `public.ecr.aws/sliamb/paopaodns:latest` 拉取；容器仅映射 `127.0.0.1:5353`（零占用 `0.0.0.0:53`、WAN 侧 `22/53/1081/3001/5304/5353/5354/7889` 全零暴露），容器 `docker stop`/`start` 下 `dnsdist` 自动切备至 `unbound` 并恢复，`sing-box v1.15.0-beta.1` `fake-ip` 配置通过校验。
3. **`VH-G3-03`（`T02-10`/`T02-11`/`T03-06`/`T03-08`/`T03-11`）**：真实 `dnsmasq 2.91 --nftset` 填充内核 `dom_direct_v4` 协同 `sing-box` TUN 分流；真实 `Sub-Store 2.44.51`（`Node.js 20.19`，`127.0.0.1:3001`）与 `TUN` 在 Docker 容器停机期间零中断；运行直连 vs 更新代理双出站成立且死代理零降级，活跃 `dockerd` + `TUN` 共存。
4. **`VH-G3-04` & `VH-G3-05` & `VH-G3-06`（`T03-03`/`T03-09`/`T03-10`/`T03-12`/`T01-10`）**：真实 `chrony 4.6.1` 在线同步、物理链路 SNTP 探测与 `openssl` 偏斜证书严格拒绝；真实 `cloudflared 2026.12.0` 校验执行与直连不扰动 `sing-box` PID、`DDNS` 严格 `WAN2` 出站（`203.0.113.2`）与 `CGNAT` 检测；测试结束全量清理容器/网络/进程/规则/临时配置，`enp4s0` 管理口零变化。
5. **G3 剩余未闭环范围**：真实运营商宽带/外网 `cloudflared` QUIC 隧道并发与真实 `ddns-go` 外网更新（`P`）、无外网冷重启自治、J4125（Intel i226 / 16GB）双机验证以及 G4/G5 全项；下一步待授权将 `poc/g3-dns-components` 合入 `dev` 后推进 **G4（可观测、安全治理与更新/回滚前置验证）**。

---

## 26. PoC-04 G4 平台、存储、安全与 120s 保护验证（`W` + N3710 `V/H`，2026-12-13）

已按授权将 `poc/g3-dns-components`（`88cd54d`）合入 `dev`（合并提交 `a08a366`，`G1+G2+G3` 全套回归 PASS，CI `49105032426` `success`），并在任务分支 `poc/g4-security-ops` 完成 **G4（`POC_VALIDATION_MATRIX.md` §5 全部 15 项：`T02-13`、`T04-01`～`14`）** 的 `W` 与 N3710 `V/H` 实测（详见 [INDEX.md](../evidence/poc-04/INDEX.md)）。

### 26.1 WSL2 `W` 阶段 15 项实测成果（`POC04-W-20261213T114933Z`）
- 采用官方 **Go `1.27.5`（`CGO_ENABLED=0 GOARCH=amd64 GOOS=linux`）** 构建静态无依赖二进制 `nexvia-g4-probe`（`12,038,304` 字节，`not a dynamic executable`，SHA256 `db93d656236a40b4612c8450b4685419672044255d38a0bde5f5321ad31055cf`），依赖全部为 `BSD-3-Clause` 许可（`modernc.org/sqlite v1.64.0`、`filippo.io/age v1.4.0`、`golang.org/x/crypto/argon2`、`golang.org/x/sys/unix`）；
- **15/15 全部 `W-PASS`**，涵盖静态构建与驱动核查（`T04-01`）、3 套 UI 原型零外链 CDN/77 导航/OpenAPI 3.1 契约（`T04-02`）、SQLite WAL + `synchronous=FULL` + 16 并发读/单写者 + `PRAGMA max_page_count` 真实 `SQLITE_FULL` + 监控库损坏隔离（`T04-03`）、`VACUUM INTO` 在线备份 + 迁移失败回滚 + `age` 加密（`T04-04`）、UDS `SO_PEERCRED` + 白名单防穿越/注入 + 日志零泄密（`T04-05`）、`Argon2id`/`HttpOnly+SameSite+Secure`/CSRF/3 角色 RBAC/最后超管保护/伪造头拒绝（`T04-06`）、乐观锁与动态 WAN 合并（`T04-07`）、跨资源局部回退与 `UNKNOWN` 报告（`T04-08`）、独立进程 120s 试生效保护抗 Web `SIGKILL` 与断电未确认恢复（`T02-13`/`T04-09`/`T04-10`）、`fsync+rename` + 幂等 + 单调时钟（`T04-11`）、Omnia `x_rule` 适配过 `sing-box 1.15 check`（`T04-12`）、有界 worker 与断线重连查结果（`T04-13`）及 `go test -race` + `check_docs.py` + `unittest` 交接演练（`T04-14`）。

### 26.2 N3710 `PoC-04V/H` 实机联合测试结论（`POC04-VH-20261213T115056Z`）
- **`VH-G4-01`～`06` 全部 6 组 `PASS`，`MGMT invariance: True`**（见 [poc-04vh.md](../evidence/poc-04/poc-04vh.md)）：
  1. `VH-G4-01`：无 cgo 静态 Go 1.27.5 二进制在 N3710 Debian 13.8 离线原生通过全部 12 项核心探测（耗时 `9.25s`）；
  2. `VH-G4-02`：WSL2 生成的 `age` 加密备份在 N3710 跨机解密成功且明文 SHA256 严格一致（`3f8e2113...`）；
  3. `VH-G4-03`：实证 Debian 13 `systemd-run`（`User=nobody`、`NoNewPrivileges=yes`、`CapabilityBoundingSet=`）零能力沙箱并验证越权连接 `0600` 控制 UDS 被内核拒绝；
  4. `VH-G4-04`：实证真实 `systemd-run --on-active=2s --timer-property=AccuracySec=1s` 独立定时器在 Web 进程被 `SIGKILL` 后仍独立完成 `last_good` 回退并清除未确认标记；
  5. `VH-G4-05` & `VH-G4-06`：在 2 个并发管理 Go 探测（SQLite WAL + Argon2id + age）负载下，物理铜缆 `enp1s0 ↔ enp2s0` 4 MiB 转发保持稳定（`325.8 Mbps`），清理后 `enp4s0` 管理口不变且无残留 netns。
- **G4 剩余追踪范围**：真实浏览器多分辨率（1440×900/1280×720/窄屏）渲染验收（留待正式 Vue 前端实现期）、实体硬断电与 J4125（i226 / 16GB）双机复测；下一步待授权合并 `poc/g4-security-ops` 回 `dev` 后进入 **G5（`PoC-05`：交付、离线 ISO/DEB 构建清单、救援与运维前置验证）**。

---

## 27. PoC-05 G5 交付运维验证与 G1～G5 全量 PoC 收口（`W` + N3710 `V/H`，2026-12-13）

已按授权将 `poc/g4-security-ops`（`adb4490`）合入 `dev`（合并提交 `b4ff8d6`，`G1+G2+G3+G4` 全套回归 PASS，CI `49106732767` `success`），并在任务分支 `poc/g5-delivery-ops` 完成 **G5（`POC_VALIDATION_MATRIX.md` §6 全部 15 项：`T05-01`～`15`）** 的 `W` 与 N3710 `V/H` 实测（详见 [INDEX.md](../evidence/poc-05/INDEX.md)）。

### 27.1 WSL2 `W` 与 N3710 `PoC-05V/H` 实测成果
- **WSL2 `W`（`POC05-W-20261213T120059Z`）**：13 项 `W-PASS`（可复现 `dpkg-deb` 与 preseed 选盘确认守卫、首启向导与人工停服保留、NTP/任务互斥与 APT 签名守卫、纯 UI 零断流切换与控制/schema 回退、离线导入/错架构/16GB 空间阈值、7 份备份保留、真实恶意 `tar.gz` 拦截、离线应急救援、64 位计数/256MB 日志预算/有限抓包与脱敏）+ `T05-02`（`DEFERRED_VH`）+ `T05-15`（`W-AUDIT` 66 项全量追溯审计通过）。
- **N3710 `PoC-05V/H`（`POC05-VH-20261213T120129Z`，[poc-05vh.md](../evidence/poc-05/poc-05vh.md)）**：**`VH-G5-01`～`06` 全部 6 组 `PASS`，`MGMT invariance: True`**——实证 Debian 13 `dpkg-deb 1.22.22` 可复现构建（SHA256 `bfade1ba...`）、`dpkg --dry-run` 拒绝 `arm64`、原子版本符号链回退、N3710 硬件只读盘点（`UEFI`、`sda 59G`、`vmlinuz-6.12.117+deb13-amd64`、4×`r8169`）、APT `trixie` 源与篡改离线包拒绝、ext4 暂存区拦截真实恶意 `tar.gz`、`journalctl` 占用 `31.6 MiB < 256 MiB` 及物理链路有限抓包（`tcpdump -c 3`）零残留。

### 27.2 G1～G5 全量 PoC 收口结论与下阶段准入
- 至此，G1～G5 全部 5 组 PoC 均已完成 WSL2（`W`）与 N3710 Debian 13.8 实机（`V/H`）技术可行性实证（[poc-01](../evidence/poc-01/INDEX.md)～[poc-05](../evidence/poc-05/INDEX.md)）。
- 仍须在正式研发与发布阶段补齐的实测项保持诚实追踪：真实运营商宽带/单 `/64`/外网 QUIC（`P`）、正式 Vue 前端多分辨率真实浏览器验收、完整离线 ISO 实机安装与物理硬断电/冷重启、以及 J4125（Intel i226 / 16GB）双机兼容与生产验收。
- 下一步建议：按授权合并 `poc/g5-delivery-ops` 至 `dev`，随后进入 **正式技术选型冻结评审、核心模块目录骨架设计及 `Omnia` OpenWrt→Debian 独立迁移方案专题确认**，再启动正式业务开发。

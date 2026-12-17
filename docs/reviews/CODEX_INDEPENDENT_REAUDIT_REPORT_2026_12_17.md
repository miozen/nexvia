# NexVia — AUD-REAUD 第二轮独立全系统交叉复审

## 1. 裁决与基线

**独立复审 FAIL，RC2 构建技术准入 FAIL。** 八个整改阶段均已合入。已复现 Go、DEB 夹具和前端会话等子项的进步。按首轮完整关闭条件，18 项原问题均仍有实质缺口。沿用原严重度及编号，P0 1 项、P1 13 项、P2 4 项、P3 0 项。两个现场故障、四项证据缺口及两个待核实风险继续单独追踪。另记录一项 P2 文档证据偏差，它独立于产品缺陷统计。

| 基线项 | 核查结果 |
| --- | --- |
| NexVia 远端及工作副本 | `https://github.com/miozen/nexvia.git`。以隔离副本 `/tmp/nexvia-reaud-578` 的 `dev` 读取源码，复审前 HEAD、克隆的 `origin/dev` 及 `git ls-remote origin refs/heads/dev` 一致，工作树洁净。用户原工作树 `/workspace/nexvia` 的 `work` 在 `1c896eb`，已有未跟踪首轮报告，保留。 |
| 锁定提交 | `57878c38e520a263e6f592795124d9de0e1fb757`，`2026-12-17T13:42:26+08:00`。父提交 `9ae4af4531c618f86f28a2dddc0b468be56e829b` 与 `1de4775ebb9d88d253e2285888b2b32159c323d1`。 |
| 比较起点 | `7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`。累计变更 44 文件、增加 3067 行、删除 367 行。各阶段的 first-parent diff 和新增测试用于定向定位。最后一个合并只更新文档。 |
| 首轮审查报告 | 计算值 `bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1`，隔离副本的 Git 归档与本会话留存原件 `cmp` 退出 0。请求和提交包中的摘要为 56 字符，见 REAUD-P2-001。 |
| OPS-UPG 决策归档 | `2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389`，与指定值一致。 |
| Omnia 参考 | 锁定 `78ad0860bf6959a59dc4211dd4a5f732a0156388`，原仓只读。参考 `profiles/main-profile.json` SHA256 `5d5eb660830a968189d9ca0d6d46215d77736952af89522fb8177f963137f283`。 |
| 远端 CI | 同 SHA 的 [文档检查](https://github.com/miozen/nexvia/actions/runs/49985842659) 和 [Go/Web CI](https://github.com/miozen/nexvia/actions/runs/49985842662) 均成功。发布工作流、真实网络与现场验收另有证据要求。 |

| 阶段 | 合并 | 第一父 | 第二父 |
| --- | --- | --- | --- |
| AUD-R00 审查基线及验收治理 | `61220ef` | `7ca573d` | `060189f` |
| AUD-R01 安全信任与权限整改 | `e2df0dc` | `61220ef` | `378a4b1` |
| AUD-R02 核心事务与恢复机制 | `564c436` | `e2df0dc` | `c19d404` |
| AUD-R03 基础网络与 DNS 闭环 | `4e67d9c` | `564c436` | `c547e6c` |
| AUD-R04 NexProxy 完整业务与真实转发 | `c778756` | `4e67d9c` | `16e157f` |
| AUD-R05 应用平台及独立交付 | `e3b7771` | `c778756` | `8ddaa16` |
| AUD-R06 NexVia 系统升级与工程收口 | `9ae4af4` | `e3b7771` | `869c56f` |
| AUD-R07 全系统集成及独立复审关口收口 | `57878c3` | `9ae4af4` | `1de4775` |

权威依据为 `AGENTS.md`，`docs/DECISIONS.md:259–261,283–285`，`IMPLEMENTATION_ACCEPTANCE_CONTRACT.md` §1–4，`FEATURE_GAP_MATRIX.md`，产品、架构、UI 和验收契约；结合 [首轮报告](CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)、[整改跟踪](https://github.com/miozen/nexvia/blob/57878c38e520a263e6f592795124d9de0e1fb757/docs/AUD_REV_REMEDIATION_TRACKER.md)、[提交材料包](https://github.com/miozen/nexvia/blob/57878c38e520a263e6f592795124d9de0e1fb757/docs/reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md)、[补充规划](https://github.com/miozen/nexvia/blob/57878c38e520a263e6f592795124d9de0e1fb757/docs/reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md) 和 NexProxy 迁移、详细设计。CURRENT_PLAN、HANDOFF 及提交材料中的进度以 D101 的重新打开与独立关闭规则解释。D102 以带官方可信签名的同源为有效的方案 A，覆盖详细设计早期替代方案；第三方保持独立 Origin。D103 保留 72 小时隔离与 168 小时实机长稳及两项现场问题的 `UNKNOWN` 根因。ENG-D02/03 要求 L3 的正式调用闭环以及 L4 分段与完整集成的边界。本报告对原问题沿用首轮完整关闭条件。

## 2. 原始 18 项逐项复核

以下位置指向锁定提交。证据 T1–T9 见 §6。源码结论来自正式调用分支，运行机上尚未观测的后果在各行注明。覆盖应用安全的验证采用已有非攻击性夹具与源码审查。

| 原编号、提交、裁决 | 原关闭条件与本轮独立证据 | 剩余最小整改、关闭条件与阻断范围 |
| --- | --- | --- |
| **AUD-P0-001** · DEFECT · `e2df0dc` · **FAIL** | APP-01-R §A/C、SYS-03 要求来源、签名、包、身份、单元和受控权限在宿主执行前独立绑定。HostDriver 已以同一暂存 DEB 派生摘要、查元数据、复核后交给 dpkg，并检查受保护标识。请求提供的授权标志仍被用于受控开发能力裁决。实际 DEB 签名校验覆盖字节，发布者、能力、来源与安装参数缺少经验证完整清单的统一绑定。软件中心提交的字段与正式签名资料传递仍不闭环。DEB 维护脚本以宿主权限执行。高可信，T1 的九项拒绝及 T2 的实际 dpkg 范围有限。 `internal/appplatform/host_driver.go:177–294,400–468`，`trust.go:280–349`，`web/src/core/SoftwareCenterPanel.vue:603–615,650–684`。 | 在线/官方使用可验证索引或签名清单绑定实际制品和授权能力。独立开发授权由后端核实并审计。普通未签名离线准入继续隔离。确认错误身份、过期授权、变更制品和核心目标在宿主动作前拒绝。**复审、ISO、发布。** |
| **AUD-P1-001** · DEFECT · `564c436` · **FAIL** | ENG-D02 §4、NET-01～08、SYS-11 要求 SQLite、Linux、last-good 与配置代际可在失败和断电后对账。普通提交排他、OBJ-08 检查和版本盖章已有。确认路径先提交 SQLite，再写 last-good，失败保持旧的试生效标记，重启代理可以走另一侧恢复。正式提交存在同一提交顺序。T1 通过成功版本标记测试；T5 用实际 SQLite 独立注入产物落盘故障。 `cmd/nexvia-ctl/main.go:1553–1590,1633–1713`，`internal/tx/tx.go:193–239`，`internal/store/store.go:188–215`。 | 持久化代际事务和重启续作/补偿，将 Linux、数据库、产物及待确认标记纳入同一恢复证明。注入写盘错误和断电，核对三方及 OBJ-08 真实态。**复审、ISO、发布。** |
| **AUD-P1-002** · GAP · `4e67d9c` · **FAIL** | POL-02/03、NET-02/04、AT03 要求 WAN 健康实际影响双栈 fallback/严格指定。新增 UNKNOWN；多拨号探测仍固定 `ppp0`，后台监视器向状态查询供数，未联动 Linux 路由撤销或重装。networkd 静态选路，PD 使用 `ppp*`，递增规则可能碰撞保留优先级。高可信源码，真实线损未测。 `internal/adapter/wan_health.go:89–169`，`render.go:143–193,294–299`，`cmd/nexvia-ctl/main.go:200–212,246–253`。 | 绑定实际拨号实例和族，将健康变更接入受控路由执行器；明确规则分配与 PD 归属。拔上游但保持载波，验证两 PPPoE、独立 IPv6-PD、网段访问、严格指定和重启后路由。**复审、ISO、发布。** |
| **AUD-P1-003** · GAP · `c778756` · **FAIL** | D56/D79/D98、POL-01/04/06、PRO-02 要求真实 Plan A 所有态及严格代理零降级。应用时每族探测 `px_in` 文本和表 100，部分规则按族 DROP。生产缺少 netns/veth 创建与销毁，监督器直接启动宿主进程；一次性存在性结果未证明双栈投递和故障后重算。防火墙的域名直连集合提前放行，需验明确严格策略的优先权。 `internal/adapter/exec.go:129–142,175–185`，`render.go:184–194,302–312,606–674`，`internal/omnia/supervisor.go:68–110`。T1 测规则和 runner，真实流量无证据。 | 实装每族 handoff 的生命周期和进程网络位置，将故障与人工暂停接入路由、防火墙和 DNS。以真实 sing-box 验证正常双栈转发、外层防回环、节点全失效、每族故障、回退及严格规则优先级。**复审、ISO、发布。** |
| **AUD-P1-004** · GAP · `4e67d9c`、`c778756` · **FAIL** | DNS-01/03～06、POL-01、D79 要求独立基础 DNS、严格 DoT、可检测的上游切换、独立代理 DNS。双栈 nftset 已接规则。配置仍是 dnsdist 单 Unbound 后端，转发区的传输和顺序缺少逐上游的切换闭环。生成器加了专用 DNS 标签，未让订阅拉取及每节点解析实际选择对应端点，默认回环地址在独立网络空间需验证。 `internal/adapter/render.go:870–946,1059–1080`，`internal/omnia/business_ext.go:243–292`，`daemon.go:459–505`。T1 未测 DNS 服务、证书或流量。 | 将基础上游、校验、故障优先级和代理解析出口分别接到正式调用。以受控上游验证双栈集、证书失败、按 WAN 出站、代理停机基础解析与禁止非授权明文/直连。**复审、ISO、发布。** |
| **AUD-P1-005** · GAP · `c778756` · **FAIL** | NP-01/02、PRO-03～08/10 要求原模板和策略语义及运行原子切换。目前增加协议字段、区域组、Main Pool 和统一活动路径。生成器仍构造简化配置，未以原模板、`x_rule`、已安装规则集、完整 FakeIP/Clash 语义驱动活配置。激活写文件，可跳过二进制 check，回退写文件未切实际进程。通知测试只产生事件。T1 检查模型/文件。 `internal/omnia/business_ext.go:160–344`，`daemon.go:250–299,344–376,459–505,604–615`。 | 贯通受保留模板、现行转换和 DNS/规则集/通知实际执行，统一候选、自检、试运行、真实健康与回退。用 Omnia 锁定样本和真正核心逐项比对 §4。**复审、ISO、发布。** |
| **AUD-P1-006** · DEFECT · `e3b7771` · **FAIL** | D97/D99、APP-01-R §A、NP-05 要求独立签名发布、软件中心升级、旧包迁移与服务健康。已改字符串 schema 并加入 postinst。实际 manifest 宣告 minisign，缺 Key ID 和签名，工作流上传临时工件。postinst 忽略复制、停止和重启失败，仍可盖迁移标记；新装没有活动/已启用服务时不执行切换。 `packaging/deb/build_nexproxy_deb.sh:57–95,100–135`，`.github/workflows/nexproxy-release.yml:60–71`，T8。 | 用单一消费契约产出签名包/索引，迁移及服务失败返回明确状态。软件中心通过可信通道安装实际旧包及不同核心版本，确认迁移、用户数据、UI、进程 PID/版本和回退。**复审、ISO、发布。** |
| **AUD-P1-007** · GAP · `e3b7771` · **FAIL** | APP-01-R §C.2/D、SYS-03/04 要求受审 Compose 锁定、受控镜像和运行出口。新增防漂移及 .env 重解析、禁止隐式 pull/build。正式部署链没有调用 `PullImageWithOutbound`。运行流量缺按应用与双栈的出口实施证据。T1 mock 只证明命令次序与防漂移。 `internal/appplatform/host_driver.go:480–575,613–675,837–929,1038–1070`，`oci_pull.go:138–320`。 | 将经批准的镜像获取及运行出口接进部署，校验配置原子应用和失败后保留旧运行态。真实 dockerd 下验冷缓存、双栈 Hairpin/ACL、.env 变更后重建和严格代理故障。**复审、ISO、发布。** |
| **AUD-P1-008** · DEFECT · `e3b7771` · **FAIL** | APP-01-R §B/G、D75/D99 要求任务、健康、数据与版本一体化回退。预备份错误现能阻止升级，启停和改配进入应用锁；安装先提交记录，再探测并忽略更新记录错误，异常健康仍返回 nil。回退部分恢复 env/config；进程中断后的状态重对账和数据恢复缺闭环。 `internal/appplatform/host_driver.go:311–370,746–835,963–1035`，`lifecycle.go:184–263`。T2 覆盖小型包和文件。 | 以明确预备份、运行健康和保存结果为提交条件，安装中断时按包、配置、数据、运行态完成/逆转。测试失败服务、备份不可写、重复操作和断点后回退。**复审、ISO、发布。** |
| **AUD-P1-009** · DEFECT · `e3b7771` · **FAIL** | D102、D99、APP-01-R §F 要求官方可信签名的受控同源、真实会话/CSRF 和第三方独立 Origin。主入口已移除内嵌，独立壳接入真实会话字段，静态文件真实路径已限制。正式同源静态挂载仅验会话和路径，未按已安装、可信官方制品状态限制挂载。T1 HTTP 符号链接用例及 T4 Chromium 对四种会话通过。 `cmd/nexvia-api/main.go:201–247,276–313`，`web/src/modules/omnia/standalone_main.ts:23–72`，`internal/appplatform/entries.go:120–147`。 | 用可信安装记录/文件来源约束同源挂载和菜单，明确撤销后行为。以真实会话验证三角色、失效会话、CSRF 和升级即时生效，验证非官方独立 Origin 与 Cookie。**复审、ISO、发布。** |
| **AUD-P1-010** · DEFECT · `e2df0dc` · **FAIL** | SYS-09、ENG-D02 §2、PRO-03/04/10 要求三角色、API/UDS、日志和诊断都遵循投影与保留/清除。基础 PPPoE 掩码和 `__CLEAR__` 已测；若干代理 GET 加键名掩码。代理 POST 保留原始响应、错误及审计详情；部分 daemon 响应携带应投影的数据模型。面板保存没有通知保存的显式 CLEAR 分支。 `cmd/nexvia-api/main.go:1184–1271`，`internal/omnia/business_ext.go:69–101,365–382`，`daemon.go:582–601`，`internal/ops/diag_bundle.go:246–281`。T1 新用例调用 sanitizer 及 domain helper。 | 统一类型投影和变更语义，覆盖 API/UDS、错误、审计、导出；用合成数据验证各角色、嵌套凭据和清除后读取。**复审、ISO、发布。** |
| **AUD-P1-011** · DEFECT · `9ae4af4` · **FAIL** | D100/D81、ENG-D02 §4 要求核心服务与网络健康、真实空间、备份、旧制品、自动/手动回退。已增加回退失败 UNKNOWN、真实 `statfs` 分支及配置归档。生产默认健康只查 dpkg 状态。调用方空间字段可以替代实际检测，默认仅测状态分卷；旧包存在性在失败后才认定，配置归档未用于回退，核心库/服务未纳入回退核验。 `internal/upgrade/product_upgrader.go:137–159,245–264,435–594`、`upgrade.go:148–215`。T3 真 dpkg 只测试带文件变化的夹具。 | 前置服务器实际卷/inode、签名旧包和受保护快照，统一中断恢复，回退后核对版本、控制面、HTTPS、DNS 和转发。用正式包与 systemd 注入安装、服务、磁盘、中断失败。**复审、UPG-REV、ISO、发布。** |
| **AUD-P1-012** · DEFECT · `564c436` · **FAIL** | D75、SYS-08/11、ENG-D02 §4 要求完整备份、异机网卡映射实际消费与恢复试生效。新增全部 LAN 成员登记，原 last-good 读取失败明确拒绝，写库失败尝试 Linux 补偿。恢复仅拒绝已有试生效，之后直用恢复配置。校验所得 `rebound` 与实际手工改写 WAN/LAN 分离，VLAN 引用未统一重绑，最后写 last-good 仍可能与 DB 分叉。 `cmd/nexvia-ctl/main.go:731–774,815–908`，`internal/backup/backup.go:155–299`。T1 验归档与 helper。 | 验必需快照清单，使用单一真实接口映射产出完整候选，复用修复后的排他试生效及恢复事务。实测异机、网口改名、异常归档和失败后三态一致。**复审、ISO、发布。** |
| **AUD-P1-013** · DEFECT · `9ae4af4` · **FAIL** | D100、SYS-05/06 要求正式核心制品、官方签名、索引、通道和实际 Control 绑定。工作流已改正版本和输出参数，仍只构建三个核心程序，而 `build_debs.sh` 写出基础包后必装旧 Omnia 二进制，当前工作流无法正常走完。索引引用的签名未生成，也未发布正式索引。在线应用可使用调用方 Release 资料而不复核签名索引、通道；包签名必需，但摘要可选，Control 验证受输出分支约束。 `.github/workflows/nexvia-system-release.yml:55–103`，`packaging/deb/build_debs.sh:20–27,396–411`，`internal/upgrade/product_upgrader.go:321–377,435–498`。T1、T3、T8。 | 发布任务只打基础包并产生签名制品/索引，通过已授权发布入口交付。安装时从已验索引或离线签名清单取元数据，校验摘要、通道、兼容性和 Control。CI 用真实打包路径及通道错配夹具验收。**复审、UPG-REV、ISO、发布。** |
| **AUD-P2-001** · DEFECT · `9ae4af4` · **FAIL** | D81/D92、SYS-02、INST-R 要求区分物理未分配与已分配、文件系统及挂载。已读取 sysfs 分区总量并更正保留块注释，现有半盘夹具通过。真实 `ReadDiskStorageReport` 在发现系统盘活跃 swap 后按文件系统总量+swap 重算未分配，覆盖分区结果，漏算其它已用分区，且设备图未映射所有映射盘。 `internal/adapter/disk_storage.go:147–170,283–303,350–375`，T1。 | 物理空闲始终由可靠分区拓扑得到；依分区标识区分挂载、未挂载、EFI 与 swap，缺图时标未知。以多个盘、未挂载加活跃 swap、LVM/映射、Overlay/bind 测试正式 collector。**容量验收，单项不加为 ISO 构建门禁。** |
| **AUD-P2-002** · CONTRACT · `9ae4af4` · **FAIL** | ENG-D02 §2 要求路径、方法、schema、角色与错误契约。135 路径核对与部分真实 HTTP 401/403/405 已通过。OpenAPI 在本轮整改区间没有差异，安装、升级和代理生成等操作缺相应正式 schema、角色/错误映射；新增测试覆盖有限。 `api/openapi.yaml` 相关路径，`cmd/nexvia-api/openapi_parity_test.go:14–55` 和同目录 R06 行为用例。T1。 | 补齐相应请求、响应、错误及角色约束，按 OpenAPI 的方法级条目对正式 handler 做正负向验证。**L3 关闭、正式发布。** |
| **AUD-P2-003** · EVIDENCE · `61220ef`、`e3b7771` · **FAIL** | ENG-D02 §3、D97/D99 及 NP-05 双版本关闭标准。Bash 断言已修，自测 T7 通过。脚本仍从同一个 NexProxy 二进制打两个版本、用旧包替身直接 dpkg，检查 UI 字符串/文件，未通过软件中心或检查真实进程切换、迁移后的旧数据和回退健康。 `packaging/deb/verify_np05_independent_upgrade.sh:12–82`。 | 保留门禁修正，以真实不同版本制品贯通软件中心和服务，盘点旧数据迁移并读回进程版本。与 P1-006 共用证据。**NP-05 关闭、正式发布。** |
| **AUD-P2-004** · DEFECT · `4e67d9c` · **FAIL** | DIA-06、MON-01、OPS-05 要求按线路、类型和族给出可信结果。改用 sysfs 载波和真实 ICMP；汇总仍扫描任意 UP 接口，网关和 TCP 探测不绑定目标 WAN，DNS 走默认系统 resolver，IPv6 地址聚合不证明所选线路 PD。 `internal/ops/diag_bundle.go:40–226`，`cmd/nexvia-ctl/main.go:550–571`。T1 未验两条真实线路故障隔离。 | 按选择的 WAN 接口、源地址和路由表运行六层检查，分别报告不可用和未知。模拟 LAN 仍通、某 WAN 单族失效、网关禁 ICMP 及 DNS 按 WAN 不同。**诊断任务关闭，单项不加为 ISO 或发布门禁。** |

**REAUD-P2-001（CONTRACT，归档证据）**。提交材料包第 4 行及本轮给定的报告摘要只有 56 个十六进制字符，实际 SHA256 为 64 字符。原件与仓库归档逐字节相同，能校验报告内容及来源。后续在获授权的交接记录使用完整摘要，脚本对字段长度和重复归档做断言。独立判断为追溯差异，高可信，单项无 ISO 或发布阻断。

## 3. 现场、环境与原待核实风险

| 编号 | 裁决和已核查范围 | 关闭证据与环境 |
| --- | --- | --- |
| **AUD-FIELD-001** · 长时运行后 LAN DHCP 失效 | **NOT VERIFIED，根因 UNKNOWN。** 首次启动与正式渲染均加入 `bind-dynamic`、`dhcp-authoritative` 及明确租约路径，系统执行路径会重启专用 dnsmasq，单元失败可重启。 `internal/adapter/render.go:953–962`，`exec.go:533–541`，`packaging/deb/build_debs.sh:143–158,189–205`。同路径、网桥/成员生命周期、租约跨进程保留和真实 DHCP 续租仍需运行验证。 | D103。按跟踪文档 §4.3 在故障时先保留 LAN 载波、桥/成员、UDP 67/68、服务状态、租约元数据、日志和资源。隔离真实拓扑连续 72 小时，短租约及服务退出、链路上下线用于加速覆盖。获授权的 N3710 候选进行 168 小时。使用独立客户端持续测分配和续租，禁止周期性重启。 |
| **AUD-FIELD-002** · 现场公钥保存与维护入口 | **FAIL，现场根因 UNKNOWN。** T6 调用真实 `ApplyMaintSSH`，验证禁用时保存公钥、`authorized_keys` 0600、启用时 `sshd -t` 及真实公钥/密码登录。现有实现改用户/口令/钥匙后才做 `sshd -t`，失败只恢复 drop-in，reload 结果被忽略。`ListenLANOnly` 字段未进入 sshd 渲染，端口隔离依赖 nft 对受管 LAN/WAN 的判断。 `internal/ops/maint_ssh.go:194–216,237–274,293–345`，`internal/adapter/render.go:449–473`。 | 保留本地控制台作恢复入口。隔离真实 systemd+LAN/WAN 复验首次创建、SSH 禁用再启用、两种认证、sudo 默认关闭与授权开关、WAN 拒绝及失败后账号/凭据/规则/状态一致。再以获授权的正式制品做 N3710 复验。现场关闭和发布阻断。 |
| **EVID-APP-01-DOCKERD** · 双栈 Docker/Hairpin | **NOT VERIFIED。** 仅使用 rootless Docker 提供审查容器。正式 OCI 出口接线与应用运行出口存在 P1-007 源码缺口。没有完整独立 dockerd 的交换、路由、IPv6 和 ACL 互作用证据。 | 源码补齐后优先在隔离 Debian VM 验实际 dockerd、Compose、nft、双栈 Hairpin、两出站并发、故障与回退。不需要先等待物理机。 |
| **EVID-NP-SINGBOX-L4** · 真实 Plan A 双栈 | **NOT VERIFIED，生产接入实现 FAIL。** 缺 netns/veth 生命周期及完整运行路径，且审查执行环境无 TUN/KVM，现有探测/规则用例属 mock。 | 先关 P1-003/004/005，再用隔离标准 Debian 和真实 sing-box 验双栈转发、故障和严格策略，记录 NDP、路由与包计数。无需先等待物理机。 |
| **EVID-INST-01/02-FULL** · 新制品完整离线验收 | **NOT VERIFIED，必须依赖获授权构建的正式候选。** 本轮检查打包源码、历史报告与 CLI/服务入口；历史 RC1 的 ISO 启动和装机证据仅属于其原 SHA。 | RC2 获准构建后锁定源/脚本/依赖和 ISO SHA，隔离 UEFI/Legacy、零网线、首次建管、WAN 热插拔、三次冷启动、装应用和卸载、完整存储峰值。 |
| **L5-N3710-01/02** · N3710 实机 | **NOT VERIFIED，必须依赖物理设备。** 硬件、擦盘及宽带验收仍需单独授权。 | 先通过正式候选的 L4-Full，再验选盘、真实物理端口、PPPoE、IPv6-PD、异常/冷启动及 D103 长稳。J4125 L6 采用获授权的同一制品、独立生产窗口和恢复条件。 |
| **AUD-RISK-001** · 路径、Origin 及非标准凭据 | **NOT VERIFIED，风险保留。** T1 与 T4 支持路径和会话部分整改。真实安装目录切换、第三方 Origin/Cookie 和各类真实日志、诊断格式仍未端到端覆盖。已确认的源缺陷归到 P1-009/010。 | 用合法受管包、合成凭据和正常升级流程验证真实环境，不重复计数。 |
| **AUD-RISK-002** · 线路、边界与长期运行 | **NOT VERIFIED，风险保留。** 多 PPPoE/PD、混合 VLAN、光猫路径、端口与旧连接、Docker 重载、自建 DNS 故障、磁盘日志增长和服务自愈仍需真实验证。已确认的源码缺口见对应 P1。 | 隔离环境先验可执行项，D103 采集有时序的链路、租约、服务、磁盘及内存；有现场现象时保留故障现场。 |

## 4. 模块及跨系统审查

| 链路 | 结论 | 正常、失败、恢复及边界 |
| --- | --- | --- |
| A/B · WAN/LAN → networkd/pppd → 路由 → 防火墙 → 一级分流 | **发现问题** | 真实申请 LINUX apply 并读取运行态；故障监测未驱动选路；多 PPPoE、PD 和严格 WAN 未达到每族故障切换标准。修改受 API/UDS 和试生效控制，失败时仍可能产生多代际。P1-001/002。 |
| B/F · IPv6-PD → LAN → nft → NexProxy TUN | **发现问题** | 基础 networkd PD/RA 与候选双栈存在。共享 `ppp*` 语义和缺失 Plan A 执行器阻断完整路径；候选回退与实际 TUN 状态需统一。P1-002/003。 |
| B/J · LAN DHCP → 对应网桥 → dnsmasq 生命周期 | **部分核查** | 已核对首次引导、受管配置、接口和租约策略。现场偶发故障及服务退出、崩溃、租约续期、资源耗尽的联合证据待补。FIELD-001。 |
| C/D/E/F · 对象/域名 → DNS → 一、二级分流 → 代理故障 | **发现问题** | 已核双栈集合、优先级入口、出口声明和部分失败关闭。缺上游执行与 DNS 专用解析闭环，策略故障后无完整流量证据。P1-003/004/005。 |
| D/G · Docker → NAT → Hairpin → ACL | **无法验证真实组合** | 定向核查新 Compose 接线及现行 nft 设计。尚无能隔离运行真实 dockerd、两族 Hairpin/ACL 和内外端口保护的同级验证。P1-007 与 EVID-APP-01-DOCKERD。 |
| G/I · 软件中心 → 特权执行 → 安装/回退 → 动态菜单 | **发现问题** | 实际 dpkg 夹具可安装、升级、回退与卸载，受保护制品入口更严格。可信身份、运行出站、健康提交、备份数据及菜单状态仍存在断点。P0-001、P1-006～008。 |
| H/I · 独立 UI → 会话/CSRF → 静态服务 → API/UDS 凭据 | **发现问题** | 三角色浏览器行为、失效模拟会话和静态实路径改进已测；官方信任绑定、正式独立 Origin 及所有输出的投影未闭环。P1-009/010、P2-002。 |
| A/L · 配置事务 → 看门狗 → last-good → 重启/异机 | **发现问题** | 新试生效排他和版本化有效覆盖成功路径。落盘异常、Linux/SQLite 对账与跨机恢复必须共享可恢复事务。P1-001/012。 |
| J/L · SSH 与本地控制台 → 宿主维护及证据 | **部分核查** | 正式处理器和真实 SSH 两种认证已联验。系统服务开关、sudo、LAN/WAN、失败补偿和现场回读仍是开口。FIELD-002。 |
| K/L · 核心升级 → 首次建管/服务 → 备份/恢复 | **发现问题** | 真 dpkg 证明包行为，正式签名制品、运行健康和回退材料仍缺。新版 ISO 与首次安装组合无证据。P1-011～013。 |
| K · 源码 → CI → 发布制品 → 安装与实机证据 | **部分核查** | 固定提交和 CI 完成，DEB 定向制品检查见 T8。当前正式发布链、RC2 完整装机和 L5/L6 未闭环。 |

### NexProxy 原 Omnia 业务对照

逐模块以迁移矩阵 PRO-01～10、详细设计和原 `78ad086` 的模板、`generator_dns.uc`、`generator_selectors.uc`、调度及通知入口为依据。本次对原报告定位和变更路径复核，旧版已排除的迁移项沿用。

| 原范围 | 当前独立结论 |
| --- | --- |
| PRO-01 运行概览、暂停、回退 | 可读取监督器状态，候选活动文件已靠拢。人工暂停跨重启、恢复及真实流量健康未形成统一验收。 |
| PRO-02 核心、TUN 与面板 | 独立守护和 sing-box 版本入口存在。缺正式双栈交接生命周期、实时模式与选择器组合验收。生成 Clash 基本控制地址及密钥，未消费完整面板策略。 |
| PRO-03/04 订阅、节点、转换 | URI/Base64/Clash/sing-box 和 NodeIR/协议参数路径已存在，部分过滤、区域聚合与节点存储可测。订阅专用 DNS 有字段和生成标签，实际拉取与解析链未完整绑定，原多订阅与单节点运行测速未等价验证。 |
| PRO-05 策略组 | 动态组和 Main Pool 有生成路径。生成器为未提供成员的策略组追加 direct，需依据原组语义及严格流量授权验证。空组、实际选择器、实时切换和启动/故障出口皆无端到端证据。 |
| PRO-06 Profile | 活动文件与启动入口更一致。原模板、`x_rule` 和规则集未统一进入生成器；服务验证和还原未串接。 |
| PRO-07 规则集 | 策略读写与同步入口存在。原活动模板需求提取、受控远程更新并实际应用仍须贯通。 |
| PRO-08 DNS | 国内、代理、专用 DNS 配置局部进入候选。FakeIP、引用已有 Profile DNS、请求选路及回环仍未满足原契约。 |
| PRO-09 诊断与连接 | TCP 探针和监督器状态存在。真实 Clash/TUN 状态、当前连接、诊断脱敏与故障恢复仍未完成组合验收。 |
| PRO-10 通知与计划 | 通知和面板台账已保存，测试通知只触发内部事件。原 Telegram 真发送、独立更新出站及持久调度/回读仍未等价。 |
| 独立软件交付 | 独立 UI、DEB 可构建。签名发布、真实旧包到新版业务数据迁移、同一核心软件中心的进程切换及回退待关闭。 |

### D101 历史任务复核

| 任务 | 本轮裁决 |
| --- | --- |
| NP-00 原 Omnia 基线核验 | **PASS**，只读参考 SHA 和原模板匹配。 |
| NP-01 原 Omnia 全量功能对照、NP-02 详细业务设计与模块解耦审查 | **CONDITIONAL PASS**，对照和有效设计可用于持续追踪；以 D102 修正早期同源部署方案，实际能力由 P1-003～006 等条目裁决。 |
| NP-03 复用既有实现与模块边界完善、NP-04 分模块完整业务迁移、NP-05 独立发布、升级及应用平台集成验收 | **FAIL**，分别仍有转发/业务、同源信任、签名及版本切换缺口。 |
| APP-R01 应用平台真实安装执行与生命周期闭环、APP-R02 软件中心完整操作界面及前后端联动 | **FAIL**，认证制品、运行出口及数据/健康不闭环，相关闭环仍须用真实 DEB/Compose。 |
| INST-R 交付证据补齐与磁盘口径修正 | **FAIL**，真实 swap 重算覆盖分区统计，下一版 ISO 的实际安装峰值待验。 |

## 5. OPS-REV 日常使用及运维能力复审与 UPG-REV NexVia 系统独立版本升级成熟度

归档 §2 的核心独立、签名和实际升级是现行实现及最终交付契约。§3 记录建议优先级；下表的「待排」代表本轮范围下的规划性余额。缺少实现或证据的差异沿用现行门禁。

| 确认范围 | 实际成熟度 |
| --- | --- |
| UPG-01 既有升级契约核查 | 已实施契约审查，历史闭环主张仍有 P1-011/013 未关闭。 |
| UPG-02 独立构建、可信发布与来源 | **部分实现**。核心与应用可独立构建，制品签名、可信索引、通道和来源绑定的实际产出链未实现完整。原工作流产物路径与正式消费另见 T8。 |
| UPG-03 在线/离线产品升级和版本管理 | **部分实现**。有设置、选择通道、两种验证入口、操作及任务界面、延迟重启提示，缺经可信索引批准的元数据绑定，以及正式更新时影响、任务中断和健康状态的统一回读。实际系统包升级与独立应用升级分别验证。 |
| UPG-04 数据保护、健康、回退、救援 | **部分实现**。已有空间探测、快照、回退失败 UNKNOWN 和救援入口，真实分卷、持久事务、运行健康、旧包与真正恢复尚缺。不可逆数据库迁移及救援必须在正式版本对中复核。 |
| UPG-05 标准 Debian/KVM 完整跨版本升级 | **真 dpkg 夹具通过，正式包与标准 Debian 系统生命周期未验证**。T3 的核心包测试无真实控制服务和转发。 |
| 系统 Debian 底层及资源更新 | **部分实现**。APT 更新/维护及 no-auto-reboot 已有实际入口。受信任源、保留回退内核及中断恢复需要正式回归；IP 库、规则集等按模块已有基础路径，完整 URL、离线导入和实际双出站不能统一判通过。 `cmd/nexvia-ctl/main.go:645–712,926–991`，`internal/omnia/daemon.go:286–298`。 |
| OPS-01 在线与离线系统升级 | **部分实现**，同 UPG-02～05，按核心现行交付约束阻断。 |
| OPS-02 备份和异机恢复 | **部分实现**。已有加密归档、组件独立数据路径及恢复 API；P1-008/012 阻断相关正式关闭。 |
| OPS-03 配置错误自动回退 | **部分实现**。独立看门狗与 last-good 存在；事务及故障后的三方一致性未满足 P1-001。 |
| OPS-04 终端快捷管理 | **部分实现**。现有权威对象、固定租约、终端组、连接和快速限制可复用。跨页面一站操作、完整回读和异常处理未全部核实。未确认的新型限速继续待排。 |
| OPS-05 网口及六层线路检测 | **部分实现**。已用真实载波和网关 ICMP；WAN 专属双栈、重连/PD 归属和物理定位按硬件验，P1-002/P2-004。 |
| OPS-06 规则引用与删除保护 | **部分实现**。后端已检查被引用对象的删除；影响清单、受控处理和完整分流联动待验。 `internal/adapter/prf01_test.go:68–85`，`cmd/nexvia-ctl/main.go:1526–1538,1614–1628`。 |
| OPS-07 诊断包与脱敏 | **部分实现**。有授权导出和文本脱敏，通用字段、结构化输出和每角色正常/错误回读的实测待完成，P1-010。 |
| OPS-08 即时、延迟及定时重启 | **部分实现，余额待排**。已有手动重启与稍后关闭提示，未见等价的有持久任务及维护窗口的一体化定时/延迟闭环。 `web/src/core/SystemUpgradePanel.vue:140–145,335–339`。 |
| OPS-09 Wake-on-LAN | 已接 UDP 唤醒操作，**部分实现**。授权路由存在；未验指定 LAN 接口、目标权限与硬件不支持时的反馈。 `cmd/nexvia-api/main.go:108`，`cmd/nexvia-ctl/main.go:572–584`，`internal/ops/exec.go:173–203`。 |
| 补充维护边界 | 高风险恢复、配置与出厂设置保留范围、应用数据保护按已有契约复核；完整异常下的审计、诊断上限和长期资源预算仍需与恢复及 D103 联验。OPS 的已确认方向、后续候选和实测余额保持原优先级。 |

## 6. 本轮独立验证

全部对应 `57878c38e520a263e6f592795124d9de0e1fb757`。Go、DEB、故障注入及 SSH 使用 rootless Docker 29.9.2，Go 镜像 `golang@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9`，实测 Debian 13.8、Go 1.26.12 linux/amd64。源码只读挂载。除 SSH 容器 APT 和前端依赖安装之外，所列容器运行使用 `--network none`。测试环境无 KVM/TUN，无真实 DUT 或配置权限；浏览器使用 Chromium 本地进程和请求拦截。二进制、测试夹具和日志在临时目录，后续复验以命令和断言为准。

| 证据 | 实际命令、退出码、关键结果 | 等级和范围 |
| --- | --- | --- |
| T1 Go 全量与专项回归 | `go mod download; go mod verify; go test -race -count=1 -v ./...`。退出 0，20 个有测试包通过、5 个命令包无测试，两个依赖环境开关的 DEB 用例跳过。模块校验 `all modules verified`。原代理下载现代 SQLite/libc ZIP 受限，用相同 GitLab 标签和 Go 模块 ZIP 工具补齐本地代理，针对仓库 `go.sum` 进行校验。 | 单元与进程内 HTTP/UDS 回归。运行新增信任、事务、每族 fail-closed、生成器、Compose、独立 UI 路径、凭据、升级、分区和 HTTP 测试。runner/fake 只能证明各自断言。 |
| T2 真实应用 DEB | `NEXVIA_REAL_DEBIAN_E2E=1 go test -race -count=1 -v ./internal/appplatform -run '^TestHostDriverRealDebianDEB$'`，实际在 T3 所述两包同容器运行中通过（4.00 秒），命令包含 ./internal/appplatform、./internal/upgrade，两项开关均开启。真 dpkg 对两个有不同文件版本的测试 DEB 安装、升级、回退及卸载，保留数据。 | Debian 容器的 L4-Stage dpkg 子项。没有真实应用服务、正式签名软件仓及 dockerd。 |
| T3 真实核心升级 dpkg | 初次同时启用两个真实 DEB 开关并传两个包给 `go test`，总退出 1，核心夹具发生 dpkg 锁竞争。独立容器复跑 `NEXVIA_REAL_DEBIAN_UPG_E2E=1 go test -race -count=1 -v ./internal/upgrade -run '^TestProductUpgraderRealDebianCrossVersionE2E$'`，退出 0，用例 0.15 秒。0.20 → 0.21 → 0.22 的三个测试 DEB 包含不同文件标记，走本地在线/离线签名路径。 | Debian 容器的 L4-Stage dpkg 和制品筛选子项。有实际包与文件变化；真实升级用例采用默认 dpkg 状态健康检查。健康失败注入另见 T1 用例。未覆盖正式 NexVia 服务、真实迁移、网络转发。两条用例分容器避免共享系统包数据库。 |
| T4 前端与会话 | `npm ci --ignore-scripts --no-audit --no-fund --cache /tmp/nexvia-cross-npm` 后运行 `npm run typecheck`、`npm run build`、`npm run build:nexproxy`，均退出 0。Node 24.22.3 / Vite 6.4.6，70 个依赖，存在产物体积提示。两 dist 对常见 CDN 模式 `rg -l 'https?://(cdn\|unpkg\|jsdelivr\|cdnjs\|fonts\.googleapis)' web/dist web/dist-nexproxy` 为 1（无匹配）。`python3 /tmp/nexvia-reaud-browser.py` 退出 0，Chromium 156.0.8078.79。 | 真构建和浏览器，HTTP 使用夹具。三角色及 401 会话共 4/4，1440×900、1024×768、390×844。读取 /auth/me，superadmin/operator 写带 CSRF，readonly 禁用生成、失效会话显示登录入口，未观察到站外请求。无真实后端会话 cookie、UI 集成或第三方 Origin 实测。 |
| T5 SQLite 与 last-good 故障实验 | `go test -overlay /audit/overlay.json -race -count=1 -v ./internal/tx -run '^TestIndependentConfirmationWriteFailure$'`，有效运行退出 1。使用产品 SQLite store 建立第 1 代及正常候选，在确认前以临时目录阻断 last-good 原子写入。正式 `ConfirmAtomicVersioned` 的提交回调写真实库。关键输出为 `confirmation rejected; database generation=2 previous=1 pending=true`，断言失败。首次夹具缺必填 DNS 已修夹具后重跑。 | 真实 SQLite 和产物文件，确认 AUD-P1-001。未修改生产源码、未施加网络变更，实际断电及 Linux 对账待集成。 |
| T6 Debian OpenSSH 双认证 | 无端口发布的 Debian 容器，`sh /fixture/run.sh`，成功次退出 0。先由发行版 APT 安装 openssh-server，包版本 `1:10.0p1-7+deb13u4`，第一次 HTTPS 信任失败后只读挂入云环境 CA，包仍经 APT 校验。独立 Go 夹具 `go run ./.reaud-ssh` 调用正式 `ApplyMaintSSH(..., true)`，校验 `authorized_keys` 0600，起 `/usr/sbin/sshd -f /etc/ssh/sshd_config -o ListenAddress=127.0.0.1 -p 2222`，分别使用仅公钥和仅密码的 `ssh ... id -un`，两次输出维护账户。 | Debian 容器的 SSH 子项。包含真实用户数据库、真实 sshd 配置前置校验和两种认证。没有物理机、生产 systemd PID1、sudo、LAN/WAN 或失败路径集成。凭据均作为临时夹具生成。 |
| T7 文档及 Bash 门禁 | `python3 scripts/check_docs.py --mode all` 退出 0，30 个必需文档、2 个原历史项、24 个 blob、66 个矩阵 ID、311 个链接和 3 个原型。 `python3 -m unittest discover -s tests -p 'test_check_docs.py'` 10/10，退出 0。 `bash packaging/tests/test_gate_assertions.sh` 退出 0，输出 `I03_GATE_ASSERTION_SELF_TEST: PASS`。另逐个 `bash -n` 核查 `build_debs.sh`、`build_nexproxy_deb.sh`、`verify_np05_independent_upgrade.sh` 及门禁自测脚本，退出 0。 | 文档与 Bash 门禁。双版本门禁原脚本静态复核；其主机特定目录和同核心替身不满足独立验收目的，按 T8 做有效替代构建检查。 |
| T8 实际打包 | 容器内对 `nexvia-ctl`、`nexvia-api`、`nexvia-rescue`、`nexproxy` 逐个执行 `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`。 `NEXPROXY_PREBUILT_BIN=/tmp/bin/nexproxy NEXPROXY_WEB_DIR=/repo/web/dist-nexproxy bash packaging/deb/build_nexproxy_deb.sh 1.0.0-1 /tmp/nexproxy` 成功，`dpkg-deb -f` 确认包名、版本、amd64 和 legacy Replaces/Conflicts/Provides，`sha256sum -c` 通过，制品 SHA256 `c78aa0cd3b2309ef31cfcd82e709da1238a3874b969e24ad9f80b7f6c6524375`。之后按发布工作流仅保留三个核心二进制，运行 `NEXVIA_BASE_VER=0.23.0-1 NEXVIA_PREBUILT_BIN_DIR=/tmp/bin bash packaging/deb/build_debs.sh /tmp/base`，基础包写出后退出 1，`install: cannot stat .../bin/nexvia-omnia`。首轮构建有容器内 Git safe.directory 错误，以只信任挂载路径的进程配置复跑。 | 实际 DEB 构建和控制字段检查。两个制品均为临时审查输出；未调用正式发布、无签名链，未安装正式产品包，未构建 ISO。 |
| T9 记录及契约 | `git ls-remote origin refs/heads/dev` 两次一致；`git log -9 --first-parent --format='%h %p %s'` 出现八个合并；`cmp` 和 `sha256sum` 验归档。 `git diff --exit-code 7ca573d HEAD -- api/openapi.yaml` 退出 0，无契约文件变化。 | Git/契约源码证据。远端 CI 不提升单项证据等级。 |

日志位置为 `/tmp/nexvia-reaud-{race,deb,upg,browser,fault-retry,ssh-retry,package-retry}.log`，其中 `deb` 保留并发 dpkg 失败的原始结果。各台物理机、新 ISO 完整离线安装、真实 dockerd 网络、真实 sing-box 双栈、长稳及当前真实运营环境均无本轮通过证据。未重复执行历史全量报告；资源、对象管理、终端和备份加密等未涉及的正常路径沿首轮定位，当前只定向核查变更与集成边界。

## 7. 关口裁决

| # | 关口 | 裁决 | 条件及依据 |
| --- | --- | --- | --- |
| 1 | 原始问题源码整改 | **FAIL** | 十八项均有剩余关闭条件，含核心出站、发布、恢复、信任与代理缺口。 |
| 2 | 原始问题独立复核 | **FAIL** | 独立复核已执行，完整关闭计数 0/18。有实际 FAIL 与有效子项 PASS。 |
| 3 | 跨模块集成 | **FAIL** | 实施面缺口与 T5 三态分叉、T8 发布打包失败。 |
| 4 | 两项现场故障 | **FAIL** | FIELD-001 NOT VERIFIED，FIELD-002 双认证子项 PASS、完整关闭 FAIL，现场根因均 UNKNOWN。 |
| 5 | 真实 dockerd 数据面 | **NOT VERIFIED** | 升格需隔离 VM 实测；生产 Compose 出口链另有已证实缺口。 |
| 6 | 真实 sing-box 数据面 | **NOT VERIFIED** | 无真实流量。缺生产 Plan A 执行器自身已判 FAIL。 |
| 7 | OPS-REV 日常使用及运维能力复审与 UPG-REV NexVia 系统独立版本升级 | **FAIL** | UPG 的现行可信交付、健康及回退未闭环；OPS 优先能力见 §5，待排项继续原优先级。 |
| 8 | RC2 ISO 构建技术准入 | **FAIL** | D101 须先通过独立复审，并处理 D103 中适用于隔离运行的稳定性关口。RC2 完整安装和物理机 168 小时用于后续正式候选验收。 |
| 9 | RC2 正式制品验收 | **NOT VERIFIED** | 尚无该 SHA 对应的正式 ISO。 |
| 10 | N3710 L5 物理机 | **NOT VERIFIED** | 保留单独授权、同制品 L4-Full、真实硬件和 168 小时要求。 |
| 11 | J4125 L6 生产切换 | **NOT VERIFIED** | 保留同制品、L5 过关及独立生产窗口。 |
| 12 | 正式发布 | **FAIL** | 当前独立复审、正式制品、实机及生产前置均未关闭。 |

可进入定向增量整改，先处理信任、跨资源事务和网络执行器。逐项实施和验收顺序见 [剩余整改清单](CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md)。本轮只写复审交付物，两份原始归档和业务代码保持原样。独立审查副本的基线源码工作树洁净。用户原工作树保留既有未跟踪首轮报告，本轮新增两份 Markdown。尚未提交或推送，跨电脑接力未同步。未构建新版 ISO、未使用物理机，结论交用户裁决。

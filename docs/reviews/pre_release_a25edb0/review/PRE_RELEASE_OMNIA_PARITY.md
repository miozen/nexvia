# PRE-RELEASE-REV-01 正式产品交付前独立全面审查 · Omnia 迁移差异

**G · FAIL。** 代理服务保留了独立进程、数据目录、DEB 与部分转换和控制能力。用原默认配置、两个订阅源和任一所选核心，现有流程无法从页面生成含原策略的可启动配置。即使跳过页面，UDS 激活依然只改变目录中的活动 ID。结论来自固定版本的两端代码与数据，未声称实测任何真实代理流量。

## 比对边界

- Nexvia 为 `a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a`。按 `docs/DECISIONS.md:252`（POC-D25）、`docs/IMPLEMENTATION_BLUEPRINT.md:82–102,125–126` 锁定 Omnia `78ad0860bf6959a59dc4211dd4a5f732a0156388`。只读 `git ls-remote origin refs/heads/dev` 与参考检出 `git rev-parse HEAD` 一致，154 个跟踪文件。默认分支 HEAD 不参与比对。[原仓固定提交](https://github.com/miozen/Omnia/tree/78ad0860bf6959a59dc4211dd4a5f732a0156388)
- 依据 `PRODUCT_REQUIREMENTS.md` §42–48、`UI_SPECIFICATION.md` §46–52、实施追溯矩阵第 82–91 行及原项目 `docs/DEVELOPMENT.md` 的访问和配置契约。D56 修订早期 D55，节点全部失败时仍按原策略处理，只有接入故障才由基础侧按族撤销。UI §51 把部分诊断列于 PRO-10，实施矩阵把代理诊断归 PRO-09，此处按后者编号，两处业务均核对。
- 排除旧 Hysteria v1、WireGuard endpoint、ShadowTLS 及外部 detour 链。原 AnyTLS 注释称预留，但协议表、URI 分派与生产器均有分支，按原已实现的格式评估。不同核心支持的格式仍需实测。Debian 允许替换 procd、LuCI、rpcd、UCI、包格式和接入方式，不要求沿用 OpenWrt 的全局路由、监听地址或管理权限。
- 表内原版 `.uc` 相对 `luci-app-omnia/root/usr/share/ucode/omnia/`，`.js` 相对 `luci-app-omnia/htdocs/luci-static/resources/view/omnia/`。Go 相对 `internal/omnia/`，W 指 `web/src/modules/omnia/OmniaWorkspace.vue`。行号对应上述两个提交。按可观测行为和入口比对，未对每个内部分支做双运行时差分。

## 默认模板与业务规则

只读 `sha256sum` 确认原仓 `profiles/main-profile.json` 和 `luci-app-omnia/root/usr/share/omnia/profiles/main-profile.json` 均为 `5d5eb660830a968189d9ca0d6d46215d77736952af89522fb8177f963137f283`。用 Python 标准 JSON 读取原始结构，按数组元素及声明 tag 数量复核如下。[原始模板](https://github.com/miozen/Omnia/blob/78ad0860bf6959a59dc4211dd4a5f732a0156388/profiles/main-profile.json)

|对象|原版结构与语义|Nexvia 结果|
|---|---|---|
|DNS，6–92 行|5 个服务器、10 条规则，按模式、广告集、国内集、响应匹配及竞速选择，最终 Google-DNS|未随包提供。runtime/profile.go:91–102 在无 DNS 时补 local，存在用户原始 DNS 时原样带入，不能证明端点可达|
|接入，101–119 行|双栈 tun-in，接口 tun0，MTU 1500，含原环境路由和 DNS 选项|缺迁移默认模板和接入兼容性检查。需要在隔离范围验证原语义及 PaoPaoDNS 未装场景|
|出站，120–272 行|17 个出站含 1 个直连、16 个 selector。main 1、region 7、region+direct 1、all_regions 5、keep 2；例如 Netflix 引用手动组、OpenAI 指向美国地区、Apple/Tencent 保留既定成员|两个 Go 渲染器均只遍历 route.rules，按源码推演匹配到原扩展 0 处，16 处均会留在候选。没有生成手动组、地区组、主组成员|
|路由，273–416、465–469 行|23 条规则，DNS、私网、嗅探、模式、广告拒绝、服务组、国内直连与其他代理顺序明确，最终主选择器，默认解析 Ali-DNS|W:247 初始 JSON 仅 direct。可存手工 JSON，缺原业务生成及引用闭环|
|规则清单，417–463 行|3 个 remote 声明，21+1+2 共 24 个 tag，URL 按 {tag} 展开|规则入口只接收单一 tag 与手填内容，无法按原清单同步|

原 `luci-app-omnia/root/usr/share/omnia/defaults/` 六份配置也逐项核对。安装脚本 `packaging/deb/build_debs.sh:248–287` 仅布置守护程序、单元、数据目录和包描述。Go 的默认值见 `store.go:80–93` 及 `supervisor.go:224–258`。

|原默认文件|应保留业务|Go 对应|
|---|---|---|
|subscriptions.json|五个初始地区、关键词、倍率阈值 1.5、手动组、DNS 测速组，自动更新默认关、3 时、saved、不开机刷新|空订阅列表、固定地区标记、24 小时字段，缺原政策|
|node-snapshot.json|版本、更新时间、来源清单与 outbounds|单一 source 和 nodes，缺分源归属表|
|profile-source.json|模板远程来源与 direct 策略|没有模板来源资源|
|ruleset-policy.json|auto，直连，自动更新和自动应用默认关，4 时|只有 168 小时字段，无对应任务|
|dashboard.json|原生接口、Clash 模式、仪表板下载和配置|仅探测固定 TCP 端口|
|notify.json|Telegram 默认关闭、仅失败、代理、15 秒|通用 Enabled 默认真、direct_wan，无投递配置|

## 逐模块双向追溯

|功能|原行为及源码入口|Nexvia 正式路径及差异|
|---|---|---|
|PRO-01 概览|overview_status.uc:238–300 探版本、运行时长并聚合来源，overview.js:10–58 有运行、回退、流量和连接|daemon.go:295–314 有数量和 supervisor 状态。store.go:21,87 固定报告 0.3.0-om3 和 0.3.0，包版本另见 build_debs.sh:12。W:7–27 未呈现原聚合|
|PRO-02 选型与升级|原 runtime.uc:61–154 读设备核心。Debian 双渠道、双来源及回退来自蓝图 §4.3|W:244,302–308 默认 1.12.2、local_iso_repo，缺快照日期。contract/contract.go:152–165（相对 internal/）只比较契约、渠道、来源和摘要长度。singbox.go:27–48 存元数据，无目标制品获取、实际摘要核验、版本范围、替换或回退|
|PRO-02 进程|runtime.uc:184–314 检查归属、等待退出及健康|supervisor.go:53–125 实有查找、预检、启动、Wait、SIGTERM，停止后未等待退出再重启，失败未恢复原进程。daemon.go:328–347 解除暂停只改标志且忽略存储错误|
|PRO-02 TUN 与 netns|runtime.uc:65–142 从实际配置获取接口，Debian 按方案 A 隔离交接|W:311–324 和 internal/contract/contract.go:68–123 字段不合。daemon.go:109–139 即使接受也只存契约并照抄开关。supervisor.go:88,135–148 在当前环境运行与探测，DEB 单元未指定独立命名空间|
|PRO-03 获取与出站|subscription_fetch.uc:53–177、resource_fetch.uc:12–47 区分来源、策略、Sub-Store 与预览|supervisor.go:270–303 真 HTTP、15 秒、最多读取 4 MiB，未检测超出上限的截断。W:336–342 只传 ID，严格代理无端点明确失败，未绑定来源 WAN|
|PRO-03 来源与任务|subscription.uc:295–438,493–622 和 subscription_task.uc:144–237 本地编译、删除清理、预览、互斥异步刷新与进度|daemon.go:357–428 能按 ID 更新，W:58–87,327–353 可新增、单次同步和粘贴导入，缺完整编辑、删除、预览、批处理及任务状态|
|PRO-03/04 快照|subscription.uc:43–135,622–746 失败保该源、保留未选来源，subscription_snapshot.uc:94–161 校验归属|store.go:39–77 单源单文件。手动导入和刷新均覆盖全部节点，其他订阅数量可能滞留。LoadExtra/SaveExtra 为分离读改写，进程并发更新丢失需压测|
|PRO-03/08 机场 DNS|generator_dns.uc:76–154、subscriptions.js:161,2340 按来源无配置、复用既有 Profile DNS、独立新增并绑定 domain_resolver，检查缺失/冲突|supervisor.go:175–184 无来源 DNS 字段。daemon.go:482–496 保存全局设置，未处理源绑定或区分下载解析与节点解析|
|PRO-04 URI|convert/parsers/uri.uc:135–637、convert/producer.uc:98–258 支持 SS、VMess、VLESS、Trojan、Hysteria2、TUIC、SOCKS、HTTP、AnyTLS|convert/parsers.go:113–279 仅前五类，VMess 仅读 Base64 JSON。pipeline.go:64–140 丢失部分传输、插件、Reality、混淆配置|
|PRO-04 格式探测与用量|convert/sniffer.uc:44 起、pipeline.uc:125 起支持 Base64 URI、JSON、Clash，traffic.uc:17,77 处理订阅用量|convert/parsers.go:15–60 解码后只走 URI 列表，无用量读取。混合内容中失败行直接跳过|
|PRO-04 Clash|convert/parsers/clash.uc:92–310,331–452 行内、块式、嵌套字段|convert/parsers.go:334–388 只处理单行大括号并拆逗号，缺块式、嵌套和引号内分隔符语义|
|PRO-04 sing-box JSON|convert/parsers/singbox.uc:42–128 支持单对象、列表、包装对象，保留清洗后的结构，拒绝带外部链节点|convert/parsers.go:282–330 要求包装，提取少量标量，忽略嵌套 TLS 和 transport。未按原规则区分拒绝和字段清洗|
|PRO-04 NodeIR、表单|convert/ir.uc:15–92、pipeline.uc:84–124 有协议、传输、表单批量处理与统计|convert/ir.go:14–49 扁平参数，去重标识不含来源或传输。parsers.go:63 的 ParseFormNode 只有测试入口。W:90–98 只列节点|
|PRO-04 算子和管线|convert/operators/engine.uc:333–367 按顺序执行类型、条件、正则、标记、快速设置、脚本等，generator_nodes.uc:222–334 加倍率和来源筛选，subscriptions.js:1741 有编辑器|convert/operators.go:15–114 固定顺序、字面替换、七组地区词、去重排序。daemon.go:415 远程只开去重，无逐源算子与丢弃统计|
|PRO-05 组生成|generator_groups.uc:93、generator_manual_selector.uc:56、generator_dns.uc:25 产生来源/地区、手动、DNS 专用组|daemon.go:435–448 接收并保存整组，convert/pipeline.go:51–61 构造单个固定 proxy-select，未引用配置组|
|PRO-05 选择器|profile_selectors.uc:91–166 与 generator_selectors.uc:51–136 对主组、自定义成员、模板规则和原成员按优先级处理|W:101–130 逗号编辑成员，缺引用冲突、用户分配和实际选择。保存后只参与计数和读回|
|PRO-06 模板|profile.uc:106–266、profile.js:9–72 取回内容、校验、同步、恢复默认、回滚|runtime/profile.go:37,111–137 保存原 JSON，daemon.go:450–462 从另一目录列文件，W:132–149 无加载编辑与恢复|
|PRO-06 x_rule 与生成|generator.uc:23–64 和 generator_validate.uc:123–181 校验选择器扩展、组合快照、注入、剥离和引用检查|singbox.go:54–76 与 runtime/profile.go:67–109 重复处理错误层级，缺完整生成链|
|PRO-06 检查、提交及回退|apply.uc:61–178 执行预检、备份、切换、重启及回退，auto_apply.uc:196–331 复核稳定性|daemon.go:242–255 仅显式配置二进制才检查，默认见 cmd/nexvia-omnia/main.go:23；runtime/profile.go:151–165 未保存渲染文件。daemon.go:341 读取 active_profile.json 无对应生成|
|PRO-07 清单与同步|ruleset_inventory.uc:192–344,594–699 标签展开、引用与六种状态，ruleset.uc:147,358 单项及全量远程下载|daemon.go:258–268,464–475 接收文本、列文件。W:152–174 无远程任务或状态策略，binary 也用文本框|
|PRO-07 制品一致性|core/ruleset_artifact.uc:133–257 暂存、确认与恢复，generator_rulesets.uc:65 本地化|runtime/ruleset.go:37–81 单文件原子写、可选摘要及 JSON 语法检查，二进制未验证格式，元数据写错忽略，缺候选联动回退|
|PRO-08 内部 DNS|generator_dns.uc:25–154 按策略产生测速组、处理 detour、绑定源 DNS|W:176–186、daemon.go:478–496 只读写 ProxyDNS。runtime/profile.go:67–109 未使用传入地址和服务目录，开关未驱动 Fake-IP 或嗅探。原默认模板也未要求默认开启 Fake-IP|
|PRO-09 原生面板|panel.js:5–14、control.uc:299–381、native_control.uc:45 提供 Clash 和原生 API、选组、模式与测速|supervisor.go:144–148 仅 TCP 探活，无接口选择、控制调用和延迟回读|
|PRO-09 面板设置与流量|dashboard_config.uc:173–232、dashboard.uc:39–158、connections.uc:123 提供配置、仪表板、流量和连接|daemon.go:61–87 未注册对应动作，W:188–201 只有诊断信息，无原设置和连接统计|
|PRO-09 诊断|diagnostics.uc:76–182、diagnostics.js:10–53 读日志、错误、任务锁、配置与连通性|daemon.go:271–292 可直接用输入布尔分类，GET 也将 WAN 置真。runtime/diagnostics.go:11–18 返回 fault_state 和 summary，W:193–199 用错键|
|PRO-10 通知|notify.uc:173–244,688–738 通知条件、发送、结果记录、测试|daemon.go:502–525 和 runtime/diagnostics.go:71–86 只保存参数、内存追加与脱敏去重。没有对外投递，事件集合未见容量限制|
|PRO-10 计划与自动应用|scheduler.uc:82–218 到点和开机策略、状态、互斥，auto_apply.uc:348 起按授权更新|supervisor.go:204–217 仅两个时间间隔，W:203–219 可存，无任务执行或触发健康回退|
|PRO-01/SYS-08 独立备份|D75 要求可独立恢复配置和数据，原资源范围见原 docs/ARCHITECTURE.md 持久化章节|daemon.go:528–539 与 store.go:117–136 输出状态 JSON 和摘要，无节点、来源、规则与模板，缺导入恢复|
|SYS-03/PRO-02 交付|从 OpenWrt 包和进程托管迁至可选 Debian 单元|packaging/deb/build_debs.sh:248–287 分包成立，internal/components/exec.go:287–336 以 dpkg 安装/移除，无对应服务启停及版本恢复流程。守护进程自动重启与核心子进程恢复须分别验证|

## 接口与证据强度

`web/src/App.vue:60–66` 通过 OmniaMount 进入 10 个编号。安装判断来自 `cmd/nexvia-api/main.go:653–660` 的 socket 文件存在性，与组件中心 `internal/components/exec.go:182–198` 读取的包状态可能不同。API 第 103–121、683–740 行实际代理 UDS，查询需登录，修改限超管或操作员并校验 CSRF，选型、交接、备份限超管。OpenAPI 第 317–449 行缺具体请求/响应结构，diagnostics 仅列 GET，未列 notify/test。原 IMPL-REV §2.5 的静态页面与缺 REST 已有实质进展，真实订阅 HTTP 和进程控制函数也存在。O01–O04 汇总仍未关闭的业务缺口。

- `internal/omnia/convert/convert_test.go:9–86` 自造五协议和简单 Clash/JSON 样本，未逐字段对照原 tests/convert-* 夹具。原 `tests/generator-dedicated-dns.uc` 的两种源 DNS 在新模型中均无对应输入。
- `internal/omnia/omnia_test.go:15–85` 无核心也断言双栈 ready，扩展样本置于 route.rules。`integration_test.go:19–102` 通过 UDS 传合法 Go 结构，使用重复字符摘要、空核心路径和人工诊断输入。未验证网页请求、实际命名空间、启动、重启、恢复。
- `packaging/omnia/verify_omnia_deb_e2e.sh:25–28` 只解包打印版本。`packaging/deb/verify_r4_debian_e2e.sh:75–116` 经组件中心安装、手工启动守护进程，明确要求 BINARY_NOT_INSTALLED，保存 direct 模板，检查诊断键与摘要长度，卸载前手工结束进程和删除 socket。两脚本均不足以证明可用核心、自动服务生命周期及完整业务迁移。
- 本表是源码证据。待隔离环境复核核心版本兼容、并发保存、关闭旧进程后的端口释放、策略切换时实际出站、重启后手动暂停与流量恢复，未将上述未测后果计作独立缺陷。后续应先跑固定原模板、协议和任务样本差分，再以真实核心验证渲染、启动、手动控制、异常回退和独立恢复。

# Nexvia · 77 导航页逐页面 UI 实现与验收矩阵（`ENG-D04`）

- **权威设计依据**：[PRODUCT_REQUIREMENTS.md](../PRODUCT_REQUIREMENTS.md)（V0.75）、[FEATURE_MAP.md](../FEATURE_MAP.md)、[UI_SPECIFICATION.md](../UI_SPECIFICATION.md)（v0.39）、[UI-P01](../prototypes/UI-P01_全局界面原型.html) / [UI-P02](../prototypes/UI-P02_基础网络原型.html) / [UI-P03](../prototypes/UI-P03_全量界面原型.html) 全量原型、[DECISIONS.md](../DECISIONS.md)（`D65`/`D81`/`D82`/`UI-D01`～`UI-D39`/`ENG-D04`）。
- **状态口径**：`PENDING`（待对应批次对齐）｜`UI-R1B PASS`（已完成全局产品化与浏览器截图验收）｜`INDEPENDENT(PRF-04)`（Omnia 独立业务轨道，本轮仅统一外部视觉与产品术语）。

| 序号 | 所属模块 | 菜单中文名称（无内部代号） | 内部追溯编号 | 原型关键交互与布局要求（`UI-P03` / `UI_SPEC`） | 当前实现组件 | 归属批次 | 浏览器验收状态 |
|---:|---|---|---|---|---|---|---|
| 1 | 系统概览 | 系统概览（单首页，无子菜单） | `OVW-01`～`09` | 单首页九区域 + 原创物理 RJ45 网口图 + 真实速率趋势 + 双栈外网/组件/告警摘要 + 授权跳转 | `OverviewPanel.vue` | **UI-R1B** | **UI-R1B PASS**（桌面+窄屏；物理多网口 RJ45 待实机/KVM 截图补充） |
| 2 | 监控中心 | 线路监控 | `MON-01` | WAN 实时速率 + 1h/24h/7d/30d 历史趋势图 + 5s 自动刷新 | `MonitoringPanel.vue` | UI-R3 | **UI-R3 PASS**（1h/24h/7d/30d 历史趋势图 + 格式化流量） |
| 3 | 监控中心 | 终端监控 | `MON-02` | 在线终端与 DHCP 租约聚合表 + 搜索排序 | `MonitoringPanel.vue` | UI-R3 | **UI-R3 PASS**（搜索 + 租约表） |
| 4 | 监控中心 | 连接监控 | `MON-03` | 有界分页 `conntrack` 连接表 + 协议/地址筛选 | `MonitoringPanel.vue` | UI-R3 | **UI-R3 PASS**（搜索 + 分页） |
| 5 | 监控中心 | 分流监控 | `MON-04` | 直连/代理分层统计（不双计）与真实状态提示 | `MonitoringPanel.vue` | UI-R3 | **UI-R3 PASS**（3 KPI + 边界状态） |
| 6 | 监控中心 | 资源及服务 | `MON-05` | CPU/内存/磁盘（`/` + `/var`）与核心服务状态 | `MonitoringPanel.vue` | UI-R3 | **UI-R3 PASS**（资源概览 + 服务徽章表） |
| 7 | 网络配置 | 网络接口管理 | `NET-01` | 物理/逻辑双页签 + 角色绑定抽屉 + 闪灯定位 | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（双页签 + RJ45 + 闪灯） |
| 8 | 网络配置 | 外网设置 | `NET-02` | WAN 列表卡片 + 新增/编辑抽屉（DHCP/PPPoE/静态/光猫） | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（3 KPI + 抽屉动态表单） |
| 9 | 网络配置 | 内网设置 | `NET-03` | LAN 网桥列表 + 抽屉编辑 + 120s 管理防失联 | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（抽屉 + 120s 试生效） |
| 10 | 网络配置 | IPv6 设置 | `NET-04` | 外网/内网双页签（PD/RA/SLAAC/零 NAT66） | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（外网/内网双页签） |
| 11 | 网络配置 | DHCP 服务 | `NET-05` | 四页签（地址池/静态绑定/活跃租约/高级选项） | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（四页签 + 双抽屉） |
| 12 | 网络配置 | VLAN 管理 | `NET-06` | VLAN 列表与端口成员矩阵双页签（Access/Trunk/PVID） | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（双页签 + 抽屉） |
| 13 | 网络配置 | 静态路由 | `NET-07` | 双栈统一列表 + 抽屉新增/校验 | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（双栈徽章 + 抽屉） |
| 14 | 网络配置 | 路由表 | `NET-08` | 双栈只读实际路由与策略规则 + 简洁/高级切换 | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（三页签 + 搜索 + 简洁/高级） |
| 15 | 对象管理 | 终端管理 | `OBJ-01` | 终端档案与设备组双页签 + 抽屉编辑 | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（列表 + 抽屉） |
| 16 | 对象管理 | IP 地址组 | `OBJ-02` | 统一列表 + 抽屉编辑 + 引用删除保护 | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（列表 + 抽屉） |
| 17 | 对象管理 | MAC 地址组 | `OBJ-03` | 统一列表 + 抽屉编辑 + 引用删除保护 | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（列表 + 抽屉） |
| 18 | 对象管理 | 域名组 | `OBJ-04` | 精确/后缀/通配域名列表 + 抽屉编辑 | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（列表 + 抽屉） |
| 19 | 对象管理 | 端口组 | `OBJ-05` | TCP/UDP 端口范围列表 + 抽屉编辑 | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（列表 + 抽屉） |
| 20 | 对象管理 | 协议组 | `OBJ-06` | 标准 IP 协议选择 + 抽屉编辑 | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（列表 + 抽屉） |
| 21 | 对象管理 | 时间组 | `OBJ-07` | 半开区间/跨午夜/星期配置 + 抽屉编辑 | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（列表 + 抽屉） |
| 22 | 对象管理 | IP 地址库 | `OBJ-08` | 四页签（双栈状态/导入更新/3 版历史回滚/地址查询） | `ObjectsPanel.vue` | UI-R3 | **UI-R3 PASS**（四页签 + 真实命中查询） |
| 23 | 分流策略 | 一级 IP 分流 | `POL-01` | 双栈独立开关 + 库/接入状态卡片（无内核黑话） | `PolicyControlPanel.vue` | UI-R3 | **UI-R3 PASS**（三段流向图 + 双栈开关） |
| 24 | 分流策略 | 多 WAN 管理 | `POL-02` | 主备排序 + 健康检测与切换记录 | `FullBaseNetworkPanel.vue` | UI-R3 | **UI-R3 PASS**（统一页头与表单） |
| 25 | 分流策略 | 线路分流 | `POL-03` | 首条匹配规则表 + 抽屉编辑 + 故障策略 | `FullBaseNetworkPanel.vue` | UI-R3 | **UI-R3 PASS**（统一页头与严格线路） |
| 26 | 分流策略 | 自定义分流 | `POL-04` | 三动作首条匹配规则表 + 抽屉编辑 | `PolicyControlPanel.vue` | UI-R3 | **UI-R3 PASS**（徽章表 + 抽屉） |
| 27 | 分流策略 | 本机及组件出站 | `POL-05` | 系统/组件/代理三页签 + 运行与更新独立出站 | `PolicyControlPanel.vue` | UI-R3 | **UI-R3 PASS**（双出站 + 严格代理安全提示） |
| 28 | 分流策略 | 分流诊断与故障处理 | `POL-06` | 四页签（概览/路径诊断/连接追踪/限期应急直连） | `PolicyControlPanel.vue` | UI-R3 | **UI-R3 PASS**（真实路径推演验证通过） |
| 29 | 安全设置 | 基础防火墙 | `SEC-01` | 单页五区状态与管理边界 + 120s 防失联 | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（3 KPI + 基线表单） |
| 30 | 安全设置 | ACL 访问控制 | `SEC-02` | 按方向筛选 + 首条匹配排序 + 抽屉编辑 | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（筛选 + 排序 + 抽屉 + 真实保存） |
| 31 | 安全设置 | NAT 设置 | `SEC-03` | 基础/自定义源 NAT/状态三页签（零 NAT66） | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（三页签 + 抽屉） |
| 32 | 安全设置 | 端口映射 | `SEC-04` | IPv4/IPv6 双页签 + 逐规则回流开关 + 抽屉编辑 | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（双页签 + 抽屉） |
| 33 | 安全设置 | ARP / NDP 管理 | `SEC-05` | ARP 与 NDP 双页签 + 动态邻居/静态绑定 | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（三页签 + 搜索 + 抽屉） |
| 34 | 安全设置 | 访问限制 | `SEC-06` | 四类快捷限制入口（关联共享 ACL/DNS） | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（共享规则表 + 抽屉） |
| 35 | 安全设置 | 高级安全 | `SEC-07` | 三页签（连接上限/人工封禁/异常告警） | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（双页签 + 防护边界） |
| 36 | DNS 服务 | 基础设置 | `DNS-01` | 三段链路状态 + 监听与端口概览 | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（三段流程图 + 桌面/窄屏） |
| 37 | DNS 服务 | 自建 DNS | `DNS-02` | PaoPaoDNS 独立组件状态与授权引用 | `ComponentsExtPanel.vue` | UI-R2 | **UI-R2 PASS**（术语与外壳统一；深入组件中心交互见 UI-R3） |
| 38 | DNS 服务 | 系统上游 DNS | `DNS-03` | 主备排序 + DoT 严格不降级开关 + 抽屉编辑 | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（主备徽章 + 抽屉） |
| 39 | DNS 服务 | 系统 DNS 解析策略 | `DNS-04` | 域名分流/上游策略表 + 抽屉编辑 | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（首条匹配排序 + 抽屉） |
| 40 | DNS 服务 | 本地 DNS | `DNS-05` | 本地 A/AAAA/CNAME 记录 + 默认管理域名 | `BaseRoutingPanel.vue` | UI-R2 | **UI-R2 PASS**（搜索 + 抽屉） |
| 41 | DNS 服务 | DNS 安全 | `DNS-06` | 重绑定保护/DNSSEC/零泄漏开关 | `FullBaseNetworkPanel.vue` | UI-R2 | **UI-R2 PASS**（卡片化开关与说明） |
| 42 | DNS 服务 | DNS 诊断 | `DNS-07` | 真实解析查询与否定/超时/拒绝分类展示 | `DiagnosticsPanel.vue` | UI-R2 | **UI-R2 PASS**（术语统一；诊断工具组统一交互见 UI-R3） |
| 43–48 | 代理服务 | 概览 / 核心与 TUN / 订阅 / 节点 / 策略组 / Profile | `PRO-01`～`06` | 统一浅色冷灰蓝外壳与“代理服务”术语；未装时展示清晰引导卡片 | `OmniaMount.vue` / `OmniaWorkspace.vue` | **UI-R1B（外壳） / PRF-04（业务）** | **UI-R1B PASS（外壳）** / `INDEPENDENT(PRF-04)` |
| 49–51 | 扩展服务 | Sub-Store / cloudflared / DDNS（隐藏预留 `EXT-04`/`05`） | `EXT-01`～`03` | 独立生命周期卡片 + 双出站配置 + 密钥保留 | `ComponentsExtPanel.vue` | UI-R3 | **UI-R3 PASS**（双出站 + 出站检测 + 密钥保留） |
| 52–60 | 诊断工具 | Ping / Traceroute / DNS 查询 / 抓包 / 测速 / 体检 / 网络唤醒 / 子网计算 / IP 地址查询 | `DIA-01`～`09` | 统一输入区 + 结构化结果区 + 异步抓包起停 + 保留必要技术诊断输出 | `DiagnosticsPanel.vue` | UI-R3 | **UI-R3 PASS**（统一页头 + 同步/异步抓包起停） |
| 61–66 | 日志告警 | 系统日志 / 网络日志 / 组件日志 / 操作日志 / 告警管理 / 通知设置 | `LOG-01`～`06` | 级别/关键词筛选 + 告警确认/静音 + 通知测试按钮 + 保留必要日志技术字段 | `LogsAlertsPanel.vue` | UI-R3 | **UI-R3 PASS**（关键词筛选 + 通知测试按钮） |
| 67–77 | 系统管理 | 基础设置 / 硬件环境 / 组件中心 / Docker / Debian 更新 / 产品升级 / 安装初始化 / 备份恢复 / 权限与访问 / 计划任务 / 维护与故障恢复 | `SYS-01`～`11` | 分区卡片 + 危险操作确认弹窗 + 独立 Debian 维护 SSH 启停 + 通用存储余量（无 16GB 限制） | `SystemCorePanel.vue` / `SystemOpsPanel.vue` / `ComponentsExtPanel.vue` / `InitWizard.vue` | **UI-R1B / UI-R3** | **UI-R3 PASS**（组件卡片网格 + 账号四页签/抽屉 + 备份恢复 + APT 更新确认 + 窄屏无溢出） |

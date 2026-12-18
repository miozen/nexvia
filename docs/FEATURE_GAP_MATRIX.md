# Nexvia — 产品需求与真实功能实现缺口矩阵（`FEATURE_GAP_MATRIX.md`）

版本：v1.1（2026-12-16，`UI-ALIGN-01-R` 修订，源码基线：`dev` `6806e7c`）
权威依据：[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)、[FEATURE_MAP.md](FEATURE_MAP.md)、[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md) 与 `UI-P01`～`UI-P03` 全量原型。

**成熟度口径（强制严格区分，严禁笼统标 `L4`）**：
- `L1`：仅建立功能骨架；`L2`：部分实现；`L3`：软件功能闭环（单测/构建通过）；
- `L4-Stage`：标准 Debian 容器/局部集成验证通过；`L4-Full`：断网 KVM 完整安装与运行验证通过（**历史版本 KVM 证据不自动覆盖后续新改代码**）；
- `L5`：隔离 N3710 物理机实测验收通过（当前全部为**待验证**）；`L6`：生产验收通过（当前全部为**待验证**）。

分类枚举：`已完整实现` | `UI 实现偏差` | `前端操作遗漏` | `后端功能遗漏` | `真实运行缺陷` | `已确认预留` | `待物理机验收`

---

## 一、91 项产品功能独立追踪矩阵（按模块分组，全量 91 条独立编号）

### 1. 系统概览（`OVW-01`～`OVW-09`，单首页九区域，`OverviewPanel.vue`）
| 编号 | 功能名称 | 前端/字段与 API | 真实执行与状态回读 | 当前成熟度 | 缺口分类 | 缺口说明与证据关联 |
|---|---|---|---|---|---|---|
| `OVW-01` | 运行状态摘要 | `OverviewPanel.vue` + `/api/v1/overview/summary` | 真实运行态回读 | `L4-Stage` | `UI 实现偏差` | 接入全局悬浮消息与设备时区；最新代码待 `UI-ALIGN-04` 回归。 |
| `OVW-02` | 外网连接状态 | 同上 | 真实 `networkd`/链路状态 | `L4-Stage` | `待物理机验收` | N3710 真实宽带状态待 `L5`。 |
| `OVW-03` | 物理网口状态图 | 同上 + `nic.ts` | `/sys/class/net` 物理口过滤 | `L4-Stage` | `待物理机验收` | 已隐藏 `br_lan1`/`lo`；实体网口速率/插拔待 `L5`。 |
| `OVW-04` | 实时流量趋势 | 同上 + `KB/s`/`MB/s`、`GB` | 真实 `/proc/net/dev` 差分 | `L4-Stage` | `UI 实现偏差` | 抽取公共 `units.ts` 供监控页复用。 |
| `OVW-05` | 一级分流与代理状态 | 同上 | 真实分流/组件状态 | `L4-Stage` | `UI 实现偏差` | 组件默认名同步为 `Omnia`；接入全局消息。 |
| `OVW-06` | 活跃终端排行 | 同上 | 真实邻接/流量统计 | `L4-Stage` | `待验证` | 缺真实多客户端高并发负载验证。 |
| `OVW-07` | 系统资源摘要（CPU/内存/硬盘） | 同上（「硬盘」+ `G` 单位） | 真实 `/proc` + `statfs` | `L4-Stage` | `已完整实现`（软件） | 待 `L5` 实机核对硬件传感器/负载。 |
| `OVW-08` | 安全基线与恢复点状态 | 同上 | 真实 `boundaries` + 审计计数 | `L4-Stage` | `已完整实现`（软件） | 需保持与 `SYS-08`/`LOG-04` 跳转一致。 |
| `OVW-09` | 可选组件概览列表 | 同上（4 列精简表） | 真实 `components` 状态 | `L4-Stage` | `UI 实现偏差` | 后端默认名由「代理服务/自建 DNS」同步为 `Omnia`/`PaoPaoDNS`。 |

### 2. 监控中心（`MON-01`～`MON-05`，`MonitoringPanel.vue`）
| 编号 | 功能名称 | 前端/字段与 API | 真实执行与状态回读 | 当前成熟度 | 缺口分类 | 缺口说明与证据关联 |
|---|---|---|---|---|---|---|
| `MON-01` | 线路监控 | `/api/v1/monitoring/history`（1h/24h/7d/30d） | 真实历史采样 | `L4-Stage` | `UI 实现偏差` | 流量仍为 `KiB`/`MiB`/`GiB`，需统一 `GB` + `KB/s`/`MB/s` 与设备时区。 |
| `MON-02` | 终端监控 | `/api/v1/monitoring/full` | 真实邻接/租约 | `L4-Stage` | `前端操作遗漏` | 缺搜索/筛选、默认 20 条分页与复制；大规模列表需登记后端有界分页。 |
| `MON-03` | 连接监控 | `/api/v1/monitoring/conntrack` | 真实 `conntrack` 查询 | `L4-Stage` | `UI 实现偏差` | 已有分页；缺 `StatusBadge`、连接中断/空列表分离与重试按钮。 |
| `MON-04` | 分流监控 | `/api/v1/monitoring/full` | 真实 `nftables` 计数 | `L4-Stage` | `UI 实现偏差` | 单位仍为 `MiB`/`GiB`；缺 `<JumpLink>`。 |
| `MON-05` | 资源及服务 | `/api/v1/monitoring/full` | 真实 `/proc` + `systemd` | `L4-Stage` | `UI 实现偏差` | 仍展示「根分区」与 `MiB`，需按 `UI-G08` 规范化（高级挂载保留准确分区信息）。 |

### 3. 网络配置（`NET-01`～`NET-08`，`BaseRoutingPanel.vue` / `FullBaseNetworkPanel.vue`）
| 编号 | 功能名称 | 前端/字段与 API | 真实执行与状态回读 | 当前成熟度 | 缺口分类 | 缺口说明与证据关联 |
|---|---|---|---|---|---|---|
| `NET-01` | 接口管理 | `/api/v1/runtime/status` + 闪灯 | `IsPhysicalNIC` + `ethtool -p` | `L4-Stage` | `UI 实现偏差` / `待物理机验收` | 接入全局悬浮消息；N3710 实体闪灯与协商速率待 `L5`。 |
| `NET-02` | 外网设置（DHCP/静态/PPPoE） | `/api/v1/config/base` + 试生效 | `systemd-networkd` + `pppd` | `L4-Stage` | `UI 实现偏差` / `待物理机验收` | 删口缺确认弹窗；真实 PPPoE 拨号待 `L5`。 |
| `NET-03` | 内网设置（桥接与多段） | 同上 + `nic.ts` | `br_lan*` + 120s 试生效 | `L4-Stage` | `UI 实现偏差` / `待物理机验收` | 复用公共试生效弹窗与未保存确认；实体多口桥接待 `L5`。 |
| `NET-04` | IPv6 设置（PD/RA/SLAAC） | `FullBaseNetworkPanel.vue` | `networkd` DHCPv6-PD / RA | `L4-Stage` | `UI 实现偏差` / `待物理机验收` | 接入公共试生效与全局消息；真实运营商 IPv6-PD 待 `L5`。 |
| `NET-05` | DHCP 服务（池/租约/静态/选项） | 四页签 + `/api/v1/runtime/dhcp-leases` | `dnsmasq` 真实生效与租约回读 | `L4-Stage` | `前端操作遗漏` | 租约与静态分配表缺分页/搜索；删除缺确认弹窗。 |
| `NET-06` | VLAN 管理（802.1Q） | `FullBaseNetworkPanel.vue` | `networkd` VLAN netdev/bridge | `L4-Stage` | `UI 实现偏差` | 删除缺确认弹窗；未复用公共试生效弹窗。 |
| `NET-07` | 静态路由 | `FullBaseNetworkPanel.vue` | `networkd` `[Route]` | `L4-Stage` | `前端操作遗漏` | 缺分页/搜索、删除确认弹窗与全局消息。 |
| `NET-08` | 路由表 | `/api/v1/runtime/routes` | 真实 `ip route` 回读 | `L4-Stage` | `前端操作遗漏` | 缺默认 20 条分页、有界查询说明与长文本复制。 |

### 4. 对象管理（`OBJ-01`～`OBJ-08`，`ObjectsPanel.vue`）
| 编号 | 功能名称 | 前端/字段与 API | 真实执行与状态回读 | 当前成熟度 | 缺口分类 | 缺口说明与证据关联 |
|---|---|---|---|---|---|---|
| `OBJ-01` | 终端及设备组 | `/api/v1/config/base` | 持久化并供策略引用 | `L4-Stage` | `前端操作遗漏` | 缺删除危险确认、分页/搜索与未保存退出确认。 |
| `OBJ-02` | IP 地址组 | 同上 | 渲染至 `nftables`/策略 | `L4-Stage` | `前端操作遗漏` | 同上；策略页缺下拉对象选择器（`C22`）。 |
| `OBJ-03` | MAC 地址组 | 同上 | 同上 | `L4-Stage` | `前端操作遗漏` | 同上。 |
| `OBJ-04` | 域名组 | 同上 | 渲染至 `dnsmasq`/策略 | `L4-Stage` | `前端操作遗漏` | 同上。 |
| `OBJ-05` | 端口组 | 同上 | 渲染至 `nftables` | `L4-Stage` | `前端操作遗漏` | 同上。 |
| `OBJ-06` | 标准协议组 | 同上 | 同上 | `L4-Stage` | `前端操作遗漏` | 同上。 |
| `OBJ-07` | 时间组 | 同上（依赖设备时区） | 策略时间窗口校验 | `L4-Stage` | `前端操作遗漏` | 需与设备配置时区保持一致；缺删除确认与未保存确认。 |
| **`OBJ-08`** | **国内/运营商/自定义 IP 地址库** | `IPListManager.vue` + 9 条多库/测试/更新/定时 API | `internal/iplist/libraries.go` 多库远程更新、按源独立出站与 `nftables` 合并同步 | **`L3`** | **`已完整实现`（软件，待 `UI-ALIGN-04` / `L5`）** | 已在 `UI-ALIGN-03A` 完成多库注册表、可编辑主/备完整 URL、独立直连/代理出站（fail-closed）、单源测试、每周定时、去重 3 版与实网浏览器验收，详见 [UI_ALIGN_03A_VERIFICATION_REPORT.md](reviews/UI_ALIGN_03A_VERIFICATION_REPORT.md)。 |

### 5. 分流策略（`POL-01`～`POL-06`，`PolicyControlPanel.vue`）
| 编号 | 功能名称 | 前端/字段与 API | 真实执行与状态回读 | 当前成熟度 | 缺口分类 | 缺口说明与证据关联 |
|---|---|---|---|---|---|---|
| `POL-01` | 一级 IP 分流（双栈） | 三段流向图 + 开关 | `nftables` `cn_ip_v4/v6` + `fwmark` | `L4-Stage` | `UI 实现偏差` | 接入全局悬浮消息、`StatusBadge` 与公共试生效弹窗。 |
| `POL-02` | 多 WAN 管理（主备切换与健康探测） | 主/备 WAN 顺序与探测参数 | 策略路由 + 绑定被测 WAN 健康检查 | `L4-Stage` | `UI 实现偏差` / `待物理机验收` | **需求边界确认**：仅做默认 WAN + 备用顺序主备切换与健康探测，**不要求多 WAN 负载均衡、不做带宽叠加**；缺删除确认，真实双宽带切换待 `L5`。 |
| `POL-03` | 线路分流 | 规则表与抽屉 | 策略路由 + `nftables` | `L4-Stage` | `前端操作遗漏` | 缺对象组下拉选择器、删除确认与不破坏首条匹配优先级的排序保护。 |
| `POL-04` | 自定义分流 | 规则表与抽屉 | 原生/TUN/继承默认规则 | `L4-Stage` | `前端操作遗漏` | 同 `POL-03`。 |
| `POL-05` | 本机及组件出站 | 三页签配置 | 双出站策略隔离 | `L4-Stage` | `UI 实现偏差` | 英文枚举需中文化；接入全局悬浮消息。 |
| `POL-06` | 分流诊断与故障处理 | 路径推演 + 限期应急直连 | 真实路由推演与应急计时器 | `L4-Stage` | `UI 实现偏差` | 应急直连需独立危险确认弹窗。 |

### 6. 安全设置（`SEC-01`～`SEC-07`，`BaseRoutingPanel.vue` / `FullBaseNetworkPanel.vue`）
| 编号 | 功能名称 | 前端/字段与 API | 真实执行与状态回读 | 当前成熟度 | 缺口分类 | 缺口说明与证据关联 |
|---|---|---|---|---|---|---|
| `SEC-01` | 基础防火墙 | 3 KPI + 基线开关 | `nftables` `input_guard`/`forward_guard` | `L4-Stage` | `UI 实现偏差` | 接入 `StatusBadge` 与全局悬浮消息。 |
| `SEC-02` | ACL 访问控制 | 动作筛选 + 上移/下移 + 抽屉 | `nftables` 首条匹配规则 | `L4-Stage` | `前端操作遗漏` | 缺删除确认、对象组选择器及显式禁止普通列排序改变规则优先级。 |
| `SEC-03` | NAT 设置 | 三页签配置 | `nftables` SNAT/豁免（不默认 NAT66） | `L4-Stage` | `前端操作遗漏` | 缺删除确认与分页。 |
| `SEC-04` | 端口映射 | 列表与抽屉 | `nftables` DNAT + 可选 Hairpin | `L4-Stage` | `前端操作遗漏` | 缺删除确认与分页。 |
| `SEC-05` | ARP / NDP 邻居 | 邻居表与静态绑定 | 真实 `ip neigh` 回读与绑定 | `L4-Stage` | `前端操作遗漏` | 缺默认 20 条分页与搜索筛选。 |
| `SEC-06` | 访问限制 | 终端/域名/时段限制 | `dnsmasq` scoped `nftset` + ACL | `L4-Stage` | `前端操作遗漏` | 缺对象组选择器与删除确认。 |
| `SEC-07` | 高级安全 | 连接限值与异常监控 | 真实内核/连接数监控（自动封禁预留） | `L4-Stage` | `UI 实现偏差` | 接入全局悬浮消息与 `StatusBadge`。 |

### 7. DNS 服务（`DNS-01`～`DNS-07`，`BaseRoutingPanel` / `FullBaseNetworkPanel` / `ComponentsExtPanel` / `DiagnosticsPanel`）
| 编号 | 功能名称 | 前端/字段与 API | 真实执行与状态回读 | 当前成熟度 | 缺口分类 | 缺口说明与证据关联 |
|---|---|---|---|---|---|---|
| `DNS-01` | 基础 DNS 设置 | 三段链路图 + 开关 | `dnsmasq`→`dnsdist`→`unbound` | `L4-Stage` | `UI 实现偏差` / `待物理机验收` | `N3710-D03` 已在 KVM 复核，最新代码待 `L5` 实机复核。 |
| `DNS-02` | 自建 DNS（`PaoPaoDNS`） | `ComponentsExtPanel.vue` | 独立可选组件生命周期 | `L3` | `UI 实现偏差` | 默认名统一为 `PaoPaoDNS`；三态分离与源可配置。 |
| `DNS-03` | 系统上游 DNS | 列表与抽屉 | `unbound`/`dnsdist` 上游配置 | `L4-Stage` | `前端操作遗漏` | 缺删除确认与全局消息。 |
| `DNS-04` | 系统解析策略 | 域名组→后端映射 | `dnsmasq`/`dnsdist` 策略 | `L4-Stage` | `前端操作遗漏` | 缺对象组选择、分页与删除确认。 |
| `DNS-05` | 本地 DNS | A/AAAA/CNAME 记录 | `dnsmasq` 本地记录（`.home.arpa` 零外泄） | `L4-Stage` | `前端操作遗漏` | 缺分页与删除确认。 |
| `DNS-06` | DNS 安全 | 重绑定保护/DNSSEC/外部 53 | `dnsmasq` + `nftables` | `L4-Stage` | `UI 实现偏差` | 接入 `StatusBadge` 与全局消息。 |
| `DNS-07` | DNS 诊断 | `DiagnosticsPanel.vue` | 真实域名解析查询 | `L4-Stage` | `UI 实现偏差` | 缺结果一键复制与全局消息。 |

### 8. 代理服务（`PRO-01`～`PRO-10`，`OmniaMount.vue` / `OmniaWorkspace.vue`，`D81` / `PRF-04` 独立轨道）
| 编号 | 功能名称 | 当前成熟度 | 缺口分类 | 说明 |
|---|---|---|---|---|
| `PRO-01` | 代理概览 | `L2` | `后端功能遗漏` / `前端操作遗漏`（`PRF-04`） | `UI-ALIGN-03D` 仅统一外部壳层与默认名 `Omnia`。 |
| `PRO-02` | 核心与 TUN | `L2` | 同上（`PRF-04`） | 保留既有 `contract` 边界，不重写内部业务。 |
| `PRO-03` | 订阅管理 | `L2` | 同上（`PRF-04`） | 由 `PRF-04` 按原 Omnia 锁定 SHA 独立迁移。 |
| `PRO-04` | 节点管理 | `L2` | 同上（`PRF-04`） | 同上。 |
| `PRO-05` | 策略组及分流 | `L2` | 同上（`PRF-04`） | 同上。 |
| `PRO-06` | Profile 管理 | `L2` | 同上（`PRF-04`） | 同上。 |
| `PRO-07` | 规则集 | `L2` | 同上（`PRF-04`） | 保持与系统 `OBJ-08` IP 库完全独立。 |
| `PRO-08` | 代理内部 DNS | `L2` | 同上（`PRF-04`） | 保持与基础系统三段 DNS 独立。 |
| `PRO-09` | 面板与诊断 | `L2` | 同上（`PRF-04`） | 同上。 |
| `PRO-10` | 通知与调度 | `L2` | 同上（`PRF-04`） | 同上。 |

### 9. 扩展服务（`EXT-01`～`EXT-05`，`ComponentsExtPanel.vue`）
| 编号 | 功能名称 | 当前成熟度 | 缺口分类 | 缺口说明 |
|---|---|---|---|---|
| `EXT-01` | `Sub-Store` | `L3` | `UI 实现偏差` | 区分安装/配置/运行三态、用户管理外链与内部回环端点；卸载加危险确认。 |
| `EXT-02` | `cloudflared` | `L3` | `UI 实现偏差` | 同上；Token 字段保持脱敏与留空保留。 |
| `EXT-03` | `DDNS` | `L3` | `UI 实现偏差` | 同上；保留 CGNAT 提示与 API Token 脱敏。 |
| `EXT-04` | 预留扩展 1 | — | `已确认预留` | 已隐藏空壳菜单，不擅自实现。 |
| `EXT-05` | 预留扩展 2 | — | `已确认预留` | 同上。 |

### 10. 诊断工具（`DIA-01`～`DIA-09`，`DiagnosticsPanel.vue`）
| 编号 | 功能名称 | 当前成熟度 | 缺口分类 | 缺口说明 |
|---|---|---|---|---|
| `DIA-01` | Ping | `L4-Stage` | `UI 实现偏差` | 接入全局消息、设备时区与结果复制；源接口按 `nic.ts` 分组。 |
| `DIA-02` | Traceroute | `L4-Stage` | `UI 实现偏差` | 同上。 |
| `DIA-03` | DNS 查询 | `L4-Stage` | `UI 实现偏差` | 同 `DNS-07`。 |
| `DIA-04` | 抓包工具 | `L4-Stage` | `前端操作遗漏` | 已有后端异步抓包接口，需接入 `tasks.ts` 支持切页与刷新后重查实际状态。 |
| `DIA-05` | 线路测速 | `L4-Stage` | `前端操作遗漏` | 需接入全局消息与后台任务提示（后端同步接口登记异步任务缺口）。 |
| `DIA-06` | 路由体检 | `L4-Stage` | `UI 实现偏差` | 接入 `StatusBadge` 与复制。 |
| `DIA-07` | 网络唤醒（WOL） | `L4-Stage` | `UI 实现偏差` | 接入全局消息与设备选择辅助。 |
| `DIA-08` | 子网计算 | `L3` | `已完整实现`（软件） | 纯工具计算，补齐结果复制。 |
| `DIA-09` | IP 地址查询 | `L4-Stage` | `UI 实现偏差` | 接入全局消息与结果复制。 |

### 11. 日志告警（`LOG-01`～`LOG-06`，`LogsAlertsPanel.vue`）
| 编号 | 功能名称 | 当前成熟度 | 缺口分类 | 缺口说明 |
|---|---|---|---|---|
| `LOG-01` | 系统日志 | `L4-Stage` | `UI 实现偏差` | 副标题仍显示 `MiB`；大日志需有界分页/条数上限与设备时区展示。 |
| `LOG-02` | 网络日志 | `L4-Stage` | `前端操作遗漏` | 缺分页、复制与错误重试状态。 |
| `LOG-03` | 组件日志 | `L4-Stage` | `前端操作遗漏` | 同上；组件名同步新默认简称。 |
| `LOG-04` | 操作审计 | `L4-Stage` | `前端操作遗漏` | 缺分页、筛选、复制；需作为悬浮错误消息的详情跳转目标。 |
| `LOG-05` | 告警管理 | `L4-Stage` | `UI 实现偏差` | 接入 `StatusBadge` 与设备时区。 |
| `LOG-06` | 通知设置 | `L4-Stage` | `前端操作遗漏` | 渠道删除缺危险确认弹窗；测试结果接入全局悬浮消息。 |

### 12. 系统管理（`SYS-01`～`SYS-11`，`SystemCorePanel.vue` / `SystemOpsPanel.vue` / `ComponentsExtPanel.vue`）
| 编号 | 功能名称 | 当前成熟度 | 缺口分类 | 缺口说明 |
|---|---|---|---|---|
| `SYS-01` | 系统基础设置 | `L4-Stage` | `UI 实现偏差` | 确保设备配置时区（默认 `Asia/Shanghai`）联动前端全局时间格式化。 |
| `SYS-02` | 硬件及系统环境 | `L4-Stage` | `UI 实现偏差` | 统一单位 `G` 同时保留高级分区与挂载明细；待 `L5` 实机核对硬件信息。 |
| `SYS-03` | 组件管理中心 | `L3` | `UI 实现偏差` | 同步默认名（`Omnia`/`PaoPaoDNS` 等，保留用户自定义名不覆盖）；三态分离；卸载加危险确认。 |
| `SYS-04` | Docker 管理 | `L3` | `UI 实现偏差` / `前端操作遗漏` | 补齐 Docker 镜像源可编辑与恢复默认（`UI-G11`）；停止/卸载加危险确认。 |
| `SYS-05` | Debian 软件源及更新 | `L3` | `UI 实现偏差` / `后端功能遗漏` | 按 `UI-G11` 统一软件源编辑、恢复默认、任务进度与签名校验展示。 |
| `SYS-06` | 产品版本升级 | `L3` | `UI 实现偏差` | 仍显示「根分区」与 `MiB`；按 `UI-G11` 统一软件更新校验与失败无损反馈。 |
| `SYS-07` | 安装与初始化 | `L4-Full`（`0.19.0-uir4` 历史基线） / `L4-Stage`（`6806e7c`） | `待物理机验收` | 历史 KVM 证据不覆盖最新代码；FbTerm 中文控制台与冷启动待 N3710 `L5` 实机验收。 |
| `SYS-08` | 备份与恢复 | `L4-Stage` | `UI 实现偏差` | **加密契约核对确认**：[backup.go](../internal/backup/backup.go) 采用 **`filippo.io/age` 认证加密** + 7 份留存 + 恶意 tar 隔离 + 异构网卡重绑（修正此前误写为 AES-GCM 的描述）；恢复操作需接入危险确认弹窗。 |
| `SYS-09` | 管理账号及安全 | `L4-Stage` | `前端操作遗漏` | 账号与维护 SSH 公钥删除缺危险确认弹窗；接入全局悬浮消息。 |
| `SYS-10` | 计划任务 | `L4-Stage` | `UI 实现偏差` | 统一按设备配置时区解释，时区变更不引发重复执行；删除加危险确认。 |
| `SYS-11` | 维护与故障恢复 | `L4-Stage` | `UI 实现偏差` | 统一接入 `confirm.ts` 危险确认弹窗、`StatusBadge` 与全局悬浮消息。 |

---

## 二、`OBJ-08` IP 地址库专项缺口核查（已在 `UI-ALIGN-03A` 完成 `L3` 软件闭环）

对照现行源码（[libraries.go](../internal/iplist/libraries.go)、[IPListManager.vue](../web/src/core/IPListManager.vue)）及实测报告（[UI_ALIGN_03A_VERIFICATION_REPORT.md](reviews/UI_ALIGN_03A_VERIFICATION_REPORT.md)）：

| 核查项 | 当前状态 | 缺口分类 | 实施与验收结果（`UI-ALIGN-03A`） |
|---|---|---|---|
| **多库与独立边界**（国内双栈、运营商 IPv4/IPv6、自定义库） | **已实现（`L3`）** | `已完整实现`（软件） | `libraries.json` 独立管理 5 内置库 + 自定义库增删，每库独立 3 版快照；与 Omnia 内部规则集完全独立。 |
| **主/备完整下载 URL**（禁止拆分仓库/分支/路径/CDN，禁止前后端拼接改写） | **已实现（`L3`）** | `已完整实现`（软件） | 主来源与有序备用来源均持久化完整 URL，支持编辑、替换与一键恢复默认，严格原样请求。 |
| **每来源独立直连/代理出站** | **已实现（`L3`）** | `已完整实现`（软件） | 每条来源独立配置 `direct_wan` / `strict_proxy`；实测主源直连无需 Omnia、备源 `strict_proxy` 不可用时 fail-closed 报错零降级。 |
| **默认候选地址**（`gaoyifan/china-operator-ip`） | **已实测核验（`L3`）** | `已完整实现`（软件） | 实测 `china.txt`（HTTP 200，4144 条 IPv4）与 `china6.txt`（HTTP 200，1291 条 IPv6）直连可达且格式纯净，CDN 边缘 `s-maxage=43200`。 |
| **校验分层与防重复版本** | **已实现（`L3`）** | `已完整实现`（软件） | 已区分 CIDR 格式/地址族/异常覆盖校验、本地 SHA256 内容指纹与上游可信摘要校验；实测内容无变化返回 `UNCHANGED` 不生成重复版本。 |
| **更新调度、单库隔离与文件导入** | **已实现（`L3`）** | `已完整实现`（软件） | 默认每周一 04:00（`Asia/Shanghai`）自动更新（窗口去重），整体/单库更新单库故障隔离，支持本地 `.txt` 文件导入与 3 版回滚。 |

---

## 三、`APP` 扩展架构与 `UI-REFINE` 保留缺口追踪（2026-12-16 补充）

`UI-ALIGN-01`～`04` 已完成全站公共组件与三视口基础对齐并合入 `dev`（`391c01b`），但明确**不等同于**以下能力与精修已完成；相关缺口分别纳入 `APP` 与 `UI-REFINE` 独立轨道持续追踪：

| 轨道 | 缺口项 | 当前状态 | 计划关闭阶段 |
| --- | --- | --- | --- |
| `APP` | 动态应用描述文件（`app-manifest.json`、正式 Schema、Debian/SemVer 区分）、六级信任/未签名离线自主安装、DEB 准入检查与四态生命周期/断电恢复 | `L3 已实现（APP-02）` | `APP-02`（软件闭环）/ `APP-04`（在线仓验签） |
| `APP` | 通用 Docker Compose 编排驱动（最终展开配置安全检查 + `.resolved.yml` 防漂移锁定 + `--pull=never --no-build` + 旁路 OCI 并发混合出站拉取前置门禁 + `PaoPaoDNS`/`Sub-Store` 模板） | `L3 已实现（APP-03）` | `APP-03`（软件闭环）/ `L4-Stage`（容器运行态与双栈 Hairpin 实测） |
| `APP` | 在线组件仓库 `minisign`（Ed25519）验签、离线上传与含镜像 Compose 包校验、未签名离线自主安装、公钥轮换撤销与原子升级回滚 | `L3 已实现（APP-04）` | `APP-04`（软件闭环） |
| `APP` | 「应用服务」动态菜单注册/撤销、独立 Web 应用独立来源隔离提示、受控 DNS 端点目录与 `cap.proxy.level2_handoff` 身份校验 | `L3 已实现（APP-05）` | `APP-05`（软件闭环）/ `APP-06`（真实浏览器端到端） |
| `APP` | 独立应用级 `age` 备份恢复（泛化 D75）、移除硬编码 `1024 MiB` 门槛与零核心修改示例应用（`sample-netprobe`）10 项验收 | `L3 已完成（APP-06 10/10 PASS）` | `APP-06`（已闭环，见 `APP_06_ACCEPTANCE_REPORT.md`） |
| `NexProxy` | 前置统一正式标识（`nexproxy`）及从旧 `omnia`/`nexvia-omnia` 无损兼容迁移、`D56/D79` 故障分类、`sing-box` 稳定/测试选择与独立 `nexproxy` DEB 打包 | `L3 底座与 DEB 打包已闭环（待 L4-Stage 真实 sing-box 与 PRO 全量 UI 实测）` | `NexProxy` 专项 |
| `UI-REFINE` | 系统盘整体真实容量/已用空间统计（不重复计数 Overlay/bind mount/tmpfs）、`NexVia`/`NexProxy` 品牌落地与 OBJ-08 核心术语文案精修 | `L3 核心已实现（UI-REFINE 首批合入 dev）` | `UI-REFINE`（后续持续逐页微调） |
| `INST` | `NexVia` ISO 引导品牌（UEFI/Legacy 中文+英文回退+串口+救援）、中文安装向导（严禁自动擦盘）、WAN/LAN 配置继承、KVM `L4-Full` 断网安装与洁净磁盘基线实测 | `L4-Full KVM 实测通过（待 L5 N3710 物理机授权验收）` | `INST-05`（已达 N3710 候选） |

## 四、基础软路由主线定向覆盖

| 范围 | 现有证据与当前边界 |
|---|---|
| WAN/LAN、DHCP、网桥、一级分流、ACL、NAT、基础 DNS | 已有实现及历史软件/局部运行证据。当前正式制品无扩展冒烟已有隔离 Debian 安装、LAN/WAN DHCP、DNS 与 IPv4 NAT 实测证据。干净候选已实测双 PPPoE、IPv4 主备和回切、严格与非严格策略、双 PPPoE DHCPv6-PD、Ethernet 双 PD 的 LAN RA、不同前缀切换和回切、源地址一致、实际服务重启恢复、静态 IPv4 及停用 PD。多 LAN、Access/Trunk/Hybrid、真实 DHCP 续租、分 LAN 过滤、地址池及桥/服务故障恢复已完成隔离 Debian 定向验证。DNS 和诊断缺口按后续任务继续跟踪。定向证据不自动上调全功能成熟度。 |
| 基础 Web、本地维护、配置应用与恢复 | 已有实现和历史回归；配置事务已补齐持久日志并实测 T5、Linux/SQLite 失败、进程强制终止和服务重启恢复。权限凭据、维护入口、完整异机备份恢复和实机断电仍按各自任务追踪。 |
| 核心 DEB | 已排除正式基础工作流对旧 Omnia 二进制的依赖。独立基础目标构建、包清单及隔离 Debian 安装通过。 |
| 可选应用及代理 | 已有独立代码及历史成果。高风险应用入口暂关闭，完整可信交付、实际代理数据面和服务验收保留到所属阶段。 |
| 真离线安装、72/168 小时长稳及生产 | 新基线当前待取证。无任何成熟度自动上调。 |

# NexProxy 内部模块化架构与逐步迁移方案

> **适用分支**：`feature/omnia-nexproxy-migration`  
> **上游只读基准**：`miozen/Omnia` `origin/dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`，2026-12-31 实证核对一致；只读参考，永不写回）  
> **遵循决策**：`D56` / `D79` / `D80` / `D98` / `D99` / `D102` / `UI-STD-01`

---

## 1. 架构目标与边界

1. **彻底去 OpenWrt 化与去历史命名**：面向用户与新模块代码统一使用 `NexProxy` / 「代理服务」命名，采用 Go 后端 + Vue 3 独立前端，零 LuCI / UCI / ucode / OpenWrt 依赖。
2. **与 NexVia 基础软路由严格解耦**：
   - 独立守护进程 `cmd/nexproxy`，独占 `/var/lib/nexvia/apps/nexproxy` 与 `/etc/nexvia/apps/nexproxy`，仅通过 UDS（`/run/nexvia/nexproxy.sock`，`0660` + `SO_PEERCRED`）与 `nexvia-api` / `nexvia-ctl` 通信；
   - 不直接读写 NexVia 核心配置库、不直接操作 `nftables` 或 `systemd-networkd`；
   - 独立打包 `nexproxy_<ver>_amd64.deb`（含 `/usr/share/nexvia/apps/nexproxy/web/` 独立前端），经 `SYS-03：组件管理中心` 独立安装、升级、回退、加密备份与卸载。
3. **三方版本独立管理 & 非硬编码更新源**：
   - `NexVia` / `NexProxy` / `sing-box`（稳定版推荐、测试版、离线包）三方独立管理版本；
   - 所有下载与更新地址（`sing-box` 核心、规则集等）均预置官方默认地址于外部可编辑配置文件，支持界面覆盖、镜像前缀或离线包，无需修改代码。
4. **D56 / D79 / D80 故障分层**：
   - 仅 `sing-box` 进程或 TUN 整体不可交付时，由 NexVia 一级分流按地址族自动回退原生直连并提示二级规则失效；
   - 单/全部代理节点不可达时**绝不自动降级直连**；
   - 显式 `strict_proxy` 严格代理流量在代理停止时**严禁静默降级直连**。

---

## 2. 后端内部 4 层模块化架构（`internal/nexproxy/`）

```
cmd/nexproxy (独立进程入口：启动参数、迁移、依赖注入、UDS 装配)
  │
  ▼
第 1 层：传输与路由层 (internal/nexproxy/api)
  └─ UDS 请求解码、参数基础校验、错误码映射、敏感字段脱敏
  │
  ▼
第 2 层：高内聚业务领域层 (按业务域拆分子包，彼此通过接口协作)
  ├─ coremgr/       sing-box 核心版本管理（稳定/测试/离线 + 外置更新源）
  ├─ supervisor/    sing-box 进程监管、信号、实时指标（时长/CPU/内存）、TUN 探针
  ├─ subscription/  订阅管理、严格出站拉取、失败保旧快照、流量/到期头解析
  ├─ convert/       纯函数原生转换引擎（sniffer / parsers / operators / producer）
  ├─ selector/      动态地区/正则选择器 + 手动策略组编排
  ├─ generator/     纯函数 sing-box 配置编译器（nodes / groups / dns / rulesets / tun / check）
  ├─ ruleset/       .srs 规则集清单、外置源/镜像前缀、校验与同步
  ├─ controlplane/  Clash API 客户端（节点切换、延迟测速、实时连接、实时流量）
  ├─ diagnostics/   多目标连通性测试、脱敏日志、D56 分层故障诊断
  └─ scheduler/     统一后台定时调度 + 通知分发（按资源分片任务锁 + 去重限流）
  │
  ▼
第 3 层：按域隔离的持久化存储层 (internal/nexproxy/storage)
  └─ 每业务域独立 JSON 文件 + 原子写 + 领域级读写锁（core / subs / nodes / selectors / profiles / rulesets / dns / notify）
  │
  ▼
第 4 层：基础设施与公共契约层
  └─ 仅依赖 internal/contract/（HealthReport / D56 / Outbound），复用严格出站 HTTP 客户端与脱敏工具
```

---

## 3. 独立前端模块化架构（`web/src/modules/nexproxy/`）

```
web/src/modules/nexproxy/
├─ NexProxyMount.vue          NexVia 核心侧轻量挂载壳（仅判断已安装态并承载 /app-ui/nexproxy/）
├─ standalone_main.ts         独立前端 SPA 入口（打包至 /usr/share/nexvia/apps/nexproxy/web/）
├─ NexProxyShell.vue          模块化工作台分发壳（PRO-01..PRO-10）
├─ api.ts / types.ts          强类型 API 客户端与契约定义
├─ components/                内部复用组件（指标卡、延迟徽标、终端日志框、节点抽屉）
└─ views/
   ├─ ProxyOverviewView.vue   PRO-01：代理概览（F1）
   ├─ CoreTunView.vue         PRO-02：核心版本、TUN 与控制面（F1）
   ├─ SubscriptionsView.vue   PRO-03：订阅管理与转换策略（F2）
   ├─ NodesView.vue           PRO-04：节点管理与延迟测速（F3）
   ├─ SelectorsView.vue       PRO-05：策略组与动态选择器（F4）
   ├─ ProfilesView.vue        PRO-06：Profile 与配置生成（F5）
   ├─ RuleSetsView.vue        PRO-07：规则集管理与同步（F6）
   ├─ ProxyDnsView.vue        PRO-08：代理内部 DNS（F7）
   ├─ DiagnosticsView.vue     PRO-09：面板、实时连接与诊断（F8）
   └─ NotifyScheduleView.vue  PRO-10：通知与定时调度（F9）
```

---

## 4. 单功能逐步实施路线（F1 → F10）

| 批次 | 任务 | 后端目标子包 | 前端目标视图 | 验收标准 |
| :--- | :--- | :--- | :--- | :--- |
| **F1** | `PRO-01/02：概览、核心与 TUN 控制面` | `storage/`, `coremgr/`, `supervisor/` | `NexProxyMount.vue`, `NexProxyShell.vue`, `ProxyOverviewView.vue`, `CoreTunView.vue` | 4 格实时指标、外置可配置 `sing-box` 更新源（官方默认+覆盖+重置）、TUN/控制面配置、Go `-race` + Web 构建通过 |
| **F2** | `PRO-03：原生订阅转换引擎与订阅管理` | `convert/`, `subscription/` | `SubscriptionsView.vue` | 对齐原基准 12 模块转换引擎与 Sub-Store 兼容协议归一化、算子流水线、流量头、严格出站与保旧快照 |
| **F3** | `PRO-04：节点管理与真实测速` | `subscription/`, `controlplane/` | `NodesView.vue` | 检索筛选、全协议手工 CRUD、真实延迟测速 |
| **F4** | `PRO-05：策略组与动态选择器` | `selector/`, `controlplane/` | `SelectorsView.vue` | 地区/正则动态选择器、手动组编排、Clash API 实时节点切换 |
| **F5** | `PRO-06：Profile 与配置生成器` | `generator/` | `ProfilesView.vue` | 完整编译 `sing-box` JSON、`sing-box check` 校验、原子生效与失败回退 |
| **F6** | `PRO-07：规则集管理与同步` | `ruleset/` | `RuleSetsView.vue` | `.srs` 清单、外置可配置源与加速前缀、严格出站下载校验与定时同步 |
| **F7** | `PRO-08：代理内部 DNS` | `generator/` | `ProxyDnsView.vue` | 支持复用 Profile DNS 或独立专用 DNS，一键引用本机 `PaoPaoDNS` 端点 |
| **F8** | `PRO-09：面板、实时连接与诊断` | `controlplane/`, `diagnostics/` | `DiagnosticsView.vue` | 实时连接列表与断开、多目标连通性测试、脱敏日志、D56 分层诊断 |
| **F9** | `PRO-10：通知与定时调度` | `scheduler/` | `NotifyScheduleView.vue` | 订阅/规则集定时更新、自动应用与去重告警通知 |
| **F10** | `独立 DEB 交付与 Debian TUN 实测` | `packaging/` + 隔离 KVM | 独立前端打包 | 独立 `nexproxy.deb` 在隔离 Debian 13 KVM 实测双栈 TUN、防回环、D56 故障注入与四扩展共存 |

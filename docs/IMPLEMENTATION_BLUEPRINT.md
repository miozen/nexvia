# Nexvia 正式技术选型收敛、核心工程蓝图与 Omnia 独立迁移设计

- 版本：**v2.0（`IMPLEMENTATION-REV` 最终收敛版）**
- 日期：2026-12-13
- 基线：`dev` `27e164b`（G1～G5 全部 5 组 PoC 的 `W` + N3710 `V/H` 实证收口）
- 状态：**工程蓝图最终收敛稿（仅修订蓝图、集成契约与研发规划，尚未编写正式业务代码）**
- 关联权威文档：[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)、[FEATURE_MAP.md](FEATURE_MAP.md)、[UI_SPECIFICATION.md](UI_SPECIFICATION.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[TECHNICAL_SELECTION.md](TECHNICAL_SELECTION.md)、[IMPLEMENTATION_TRACEABILITY_MATRIX.md](IMPLEMENTATION_TRACEABILITY_MATRIX.md)、[DECISIONS.md](DECISIONS.md)（`POC-D01`～`POC-D25`）

---

## 1. 正式技术选型冻结清单（Debian Stable 官方源优先）

所有核心选型均已完成 WSL2（`W`）及 N3710 Debian 13.8 实机（`V/H`）实证；**继续遵循 Debian Stable 官方软件源优先原则**，Node.js 沿用已实测通过的 Debian 13 官方版本（`20.19.2+dfsg-1+deb13u3`），不增加专项升级验证，不重新开展已完成的 G1～G5 全量 PoC。

| 层次 | 正式锁定选型与版本基线 | 许可与边界 | PoC 实证与不可违背的实机约束 |
|---|---|---|---|
| **操作系统底座** | Debian 13 (`trixie`) amd64，Linux `6.12.x` | 官方稳定源优先 | `PoC-00C-H`～`05V/H` 全套实证；原生支持 `nft_fib_inet`、UEFI、4×`r8169` |
| **基础网络与拨号** | `systemd-networkd` + `iproute2` + `pppd 2.5.2` + `nftables` | 系统原生 | 策略路由须由 `[RoutingPolicyRule]` 托管；PPPoE MTU 1492 / MSS 1452；`/56` 与单 `/64` `DHCPv6-PD` 零 NAT66 |
| **桥接与 Docker 共存** | 显式托管 `net.bridge.bridge-nf-call-iptables=0` / `ip6tables=0` | 内核 `sysctl` | Docker 加载 `br_netfilter` 且默认置 `1` 会破坏桥接 Hairpin NAT，显式置 `0` 后与 `DOCKER-USER` 共存 |
| **系统基础 DNS** | `dnsmasq 2.91` + `dnsdist 2.1.4` + `unbound 1.26.3` | 系统原生 | **Debian 13 `unbound` AppArmor 强制要求配置与 DoT 证书位于 `/etc/unbound/`**；`--nftset` 仅经 `--server` 转发应答写入集合 |
| **可选独立代理组件** | **Omnia（Go 全量重写后端 + Vue 重构前端）** + **`sing-box`（安装时可选稳定版[推荐]/测试版，在线官方/ISO 离线快照）** | Omnia 自有 + `sing-box` `GPL-3.0-or-later`（独立进程/可选包） | 方案 A 独立 `ns_proxy` netns + `px_in`/`px_out` + `tun0`；保留原始源 IP、零宿主 `32768`/53 冲突、`sing-box 1.15` 须配 `route.default_domain_resolver` |
| **其他可选扩展组件** | `PaoPaoDNS`（`public.ecr.aws/sliamb/paopaodns` 摘要锁版，`127.0.0.1:5353`）、`Sub-Store 2.44.51`（Debian 官方 `Node.js 20.19.2` 独立进程/容器，`127.0.0.1:3001`）、`cloudflared 2026.12.0`、`ddns-go v6.18.2`、`chrony 4.6.1` | `GPL-3.0` / `AGPL-3.0` / `Apache-2.0` / `MIT`（全外部隔离） | 均默认未安装；WAN 侧零端口暴露；运行/更新双出站且死代理零降级；不与核心代码混编 |
| **管理后端与存储** | **Go `1.27.5`**（`CGO_ENABLED=0` 静态 amd64）+ `modernc.org/sqlite v1.64.0`（WAL/`synchronous=FULL`/监控分库）+ `filippo.io/age v1.4.0` + `Argon2id` + UDS `SO_PEERCRED` | 全套 `BSD-3-Clause` | 12MB 纯静态无依赖二进制离线运行、`go test -race` 零竞态、跨机 `age` 解密一致、管理负载下物理转发 325.8 Mbps |
| **管理前端** | **Vue 3 + TypeScript + Vite + Element Plus**（全离线打包，零外部 CDN） | `MIT` | 3 套 UI 原型零外链 CDN、77 导航规格；真实多分辨率浏览器渲染纳入 M2 验收 |
| **120s 保护与交付** | 独立 `systemd-run`（`AccuracySec=1s`）回退守护 + `dpkg-deb` 可复现 DEB + 离线定制 ISO（含本地组件仓、保留选盘确认） | Debian 原生 | 抗 Web `SIGKILL` 自动恢复、恶意 `tar.gz` 暂存区拦截、`journald < 256 MiB`、通用文件系统容量/inode/峰值/恢复空间治理（`D81`） |

---

## 2. 单仓库模块化架构与 4 进程特权边界

在 `miozen/nexvia` 单仓库内按领域与故障/特权域组织正式工程骨架（`poc/` 与 `evidence/` 保持历史与回归基准）：

```text
nexvia/
├── cmd/
│   ├── nexvia-api/          # 非特权 Web/REST/SSE 网关（systemd User=nexvia, NoNewPrivileges=yes, 空 Capability）
│   ├── nexvia-ctl/          # 受限特权控制面（/run/nexvia/ctl.sock 0660，SO_PEERCRED + 白名单动作，零 shell 拼接）
│   ├── nexvia-rescue/       # 独立 120s 回退监督与离线控制台救援（不依赖 Web/SQLite/外网/Omnia/Docker）
│   └── nexvia-omnia/        # 独立可选 Omnia Go 后端守护进程（仅随 nexvia-omnia.deb 按需安装）
├── internal/
│   ├── contract/            # Nexvia ↔ Omnia 及扩展组件公共集成契约（强类型 Go 接口 + JSON Schema + 契约测试）
│   ├── domain/              # 纯领域模型：net / obj / pol / sec / dns / sys / mon / log / dia
│   ├── store/               # SQLite WAL 核心库 + 独立 metrics.db + 原子制品/指针（fsync+rename）
│   ├── auth/                # Argon2id / HttpOnly+SameSite+Secure 会话 / CSRF / 3 固定角色 RBAC
│   ├── ipc/                 # UDS SO_PEERCRED 协议、幂等操作 ID 与日志敏感字段脱敏
│   ├── tx/                  # 乐观锁、跨资源分步事务编排、120s 单调计时协调与局部回退
│   ├── adapter/             # Linux 适配层：networkd / pppd / nftables / dnsmasq / unbound / dnsdist / docker / apt
│   └── omnia/               # Omnia 独立 Go 重写域（convert/、core/、profile/、singbox/、backup/，零 OpenWrt 依赖）
├── api/openapi.yaml         # OpenAPI 3.1 权威 API 契约（含 Omnia 与扩展组件挂载契约）
├── web/
│   ├── src/core/            # Nexvia 基础系统 Vue 3 + Element Plus 统一框架与核心业务页面
│   └── src/modules/omnia/   # Omnia Vue 3 重构前端模块（按组件安装状态动态挂载，未装时展示安装引导）
├── packaging/
│   ├── debian/              # nexvia-base.deb、nexvia-omnia.deb、本地组件仓索引与缓存清理钩子
│   └── iso/                 # Debian 13 离线定制 ISO（含基础池 + 本地可选组件仓，禁止自动跳过选盘）
├── poc/                     # 已验收 G1～G5 PoC 回归基线
└── evidence/                # G1～G5 脱敏实测证据库
```

---

## 3. Nexvia ↔ Omnia 公共集成契约（`internal/contract/`）

本节定义 Nexvia 基础系统与独立可选组件 Omnia 之间的稳定边界契约。**基础系统架构与本契约在 M1 冻结后，Omnia 专项（`OM-1`～`OM-5`）即可在独立分支/Worktree 中并行研发，无需侵入基础系统代码。**

| 契约维度 | Nexvia 基础系统责任（唯一所有者） | Omnia 独立组件责任 | 不可违背的约束与验证条件 |
|---|---|---|---|
| **1. 一级流量交接** | 维护 `nftables` `dom_direct` / `cn_ip` 集与一级标流规则（`fwmark 0x10`），经 `ip rule` 将待代理流量路由至 `px_in`；不对 `px_in` 做前置 SNAT | 在 `ns_proxy` 内通过 `px_in` 接收保留客户端原始源 IP 的流量并交给 `sing-box` | 宿主零 `table inet sing-box`；国内直连零进 TUN；`sing-box` 日志可见真实 LAN 客户端源 IP |
| **2. `sing-box` TUN** | 提供 `ns_proxy` netns、`px_in`/`px_out` veth 端点及外层出站路由表 | 管理 `sing-box` 进程生命周期、`tun0`（双栈）参数及 Profile 渲染与 `sing-box check` 预检 | 严禁启用宿主 `auto_redirect` 劫持宿主 `53` 或插入 `32768` 规则；`sing-box 1.15` 必配 `route.default_domain_resolver` |
| **3. 网络隔离与防回环** | 维护一级保护集（本地地址、`ff00::/8` 组播、RFC1918/链路本地、`ct mark` 入站回程、`px_out` 标记豁免）与 WAN 默认拒绝 | 仅在 `ns_proxy` 内绑定 `px_out` 外层出站，不修改宿主防火墙/路由表，不暴露公网监听端口 | WAN 侧零端口暴露；入站 DNAT/IPv6 回程零入 TUN；二级直连出站经 `px_out` 零回环 |
| **4. IPv4 / IPv6 双栈** | 管理 WAN `DHCPv6-PD`（`/56` 委派子 `/64` 至 `px_out`；单 `/64` 分配 `/128` 代理口地址）与源前缀策略路由 | 消费基础系统下发的 `px_out` 双栈地址与路由，处理 `tun0` 双栈转发 | 默认**零 NAT66**；单协议族故障不连累另一协议族 |
| **5. 多 WAN 出站** | 维护独立 WAN 路由表、健康探测与严格路线 `fwmark` 规则 | 按用户配置声明外层出站 WAN/更新出站偏好，由 `nexvia-ctl` 落地对应表绑定 | 严格绑定 WAN 断线即阻断，严禁越权回退其他 WAN；运行与更新出站分离 |
| **6. DNS 服务引用** | 维护系统基础 DNS（`dnsmasq`+`dnsdist`+`unbound`）并向组件暴露只读内网端点目录（如 `127.0.0.1:5353`/`5335`） | 管理 Omnia 内部 DNS、订阅专用 DNS 与 Fake-IP；引导解析直连基础 DNS 或显式出站 | 严禁循环依赖（引导解析不得依赖自身尚未就绪的代理）；基础 DNS 不被 Omnia 劫持 |
| **7. 故障处理（D56/D79）** | 监测 `nexvia-omnia` / `tun0` 可交付状态与健康心跳；整体不可交付时仅对受影响族恢复一级原生直连并保留人工暂停规则 | 区分 TUN 存活但节点全灭（保持交 TUN、不擅自直连）与进程崩溃/停用；上报真实故障原因 | 严禁节点失效时自动降级直连；故障恢复不覆盖人工暂停对象；基础直连与安全边界零受损 |
| **8. 状态与权威归属** | 记录组件注册元数据（安装状态/版本/契约版本/运行健康）于平台库；对外统一呈现草稿/试生效/有效/实际/未知 | 独占 `/var/lib/nexvia-omnia/` 与 `/etc/nexvia-omnia/` 业务配置、节点快照、规则集与独立备份（`D75`） | 绝不把 Omnia 内部表迁入 Nexvia `config.db`；双源不互为写入权威 |
| **9. 统一 UI / API 接入** | `nexvia-api` 提供统一会话、`Argon2id`、CSRF、3 角色 RBAC、审计与脱敏，经 `/run/nexvia/omnia.sock`（`0660` UDS `SO_PEERCRED`）代理调用 | `nexvia-omnia` 监听 `/run/nexvia/omnia.sock` 提供类型化 JSON API；`web/src/modules/omnia/` 提供 10 个统一主题 Vue 3 页面 | 未安装时基础系统正常运行且 UI 明确显示“未安装/前往组件中心”；原生端口不可被 WAN 或未授权 LAN 绕过 |

---

## 4. Omnia Go 全量重写、独立 DEB 与三方版本生命周期治理

### 4.1 Go 全量重写与 Vue 前端重构边界
- **行为基准**：严格锁定 `miozen/Omnia` `dev`（提交 `78ad0860bf6959a59dc4211dd4a5f732a0156388`，154 文件）为业务功能与行为基准。
- **彻底去 OpenWrt 化**：后端由 Go `1.27.5` 全量重写（替换全部 `ucode`、`procd`、UCI、`rpcd`），前端由 Vue 3 + Element Plus 重构（替换全部 10 个 LuCI JS 视图：`overview`/`panel`/`panel_settings`/`profile`/`resources`/`rulesets`/`selectors`/`subscriptions`/`diagnostics`/`notify`）。
- **语义守恒原则**：**重写技术实现，不重新定义原有业务功能**——保留 `convert/` 订阅解析/IR/算子流水线、`main-profile.json` 及 `x_rule` 元信息、6 份默认配置、规则集同步与通知语义，并以原 `Omnia` 样本建立 Golden Fixture 回归测试。

### 4.2 独立 DEB、ISO 本地组件仓与通用存储治理（`D81`）
1. **双轨独立研发与验收（`D81`）**：
   - Nexvia 基础系统主线负责基础路由、一级分流及与 Omnia 的公共接口契约；Omnia 内部业务（订阅/节点/策略组/Profile/规则集/内部 DNS/通知/独立运维）采用独立专题研发与验收轨道，不阻塞基础系统独立交付与实机验收（完整产品仍须通过 Omnia 独立验收及集成验收）。
   - `nexvia-omnia.deb` 独立打包，随 Nexvia 离线 ISO 放入**本地可选组件 APT 仓库**，**安装基础系统时默认不安装**；
   - 支持通过 `SYS-03` 组件管理中心执行按需安装、卸载（可选保留/清理独立数据）、升级与回退恢复；
   - 本地仓库包含完整离线依赖、标准 `Packages.gz`/`Release` 索引及 SHA256/签名校验清单，确保无外网环境亦可完成校验安装。
2. **安装缓存清理与通用文件系统存储治理（`D81`）**：
   - 取消 J4125 `16GB` 硬盘作为产品设计/开发/打包/发布硬限制；保留基于实际文件系统容量、inode、升级写入峰值、恢复空间及安全余量的通用存储治理机制；
   - 组件安装/升级前强制校验根分区与 `/var` 可用空间、inode 与写入峰值（低于安全阈值即拒绝执行，保留有效恢复点）；
   - 每次安装/升级/回退完成后自动清理临时暂存目录、已消费的 `.deb`/tarball 下载缓存及过期旧版本包（保留最近 1 个可回退版本）。

### 4.3 `sing-box` 双渠道选择与三方独立生命周期
1. **安装/升级可选双渠道与双来源**：
   - **版本渠道**：安装 Omnia 或切换核心时，允许用户选择 **`sing-box` 最新稳定版（推荐）** 或 **`sing-box` 最新测试版**；
   - **制品来源**：同时支持 **官方在线来源（GitHub Releases，按既定更新出站下载并校验 SHA256）** 与 **ISO 随附离线版本快照**；UI 与 API 清晰区分“在线最新版本”与“本地离线快照版本/构建日期”，绝不混同。
2. **Nexvia / Omnia / `sing-box` 三方独立生命周期与兼容检查**：
   - **独立版本号与独立升级/回退**：三者分别记录版本、来源、SHA256 与回退点，互不强制捆绑升级；
   - **兼容性矩阵预检**：Omnia 安装/升级或 `sing-box` 切换前，必须执行兼容检查——包括（a）Nexvia ↔ Omnia 集成契约版本兼容；（b）Omnia ↔ `sing-box` 最低/最高主次版本范围校验；（c）在暂存区执行目标 `sing-box check -c <rendered_profile>` 实测校验，任一失败即拒绝切换并保持原运行版本。

---

## 5. 调整后的 M1～M5 与并行 `OM-1`～`OM-5` 研发规划

将原 M4 `Omnia` 迁移剥离为**独立 `OM` 系列专项任务**。在 **M1** 完成基础系统骨架与 `internal/contract/` 公共集成契约冻结后，不同 AI 或开发者可在**独立任务分支（`feature/omnia-*`）及独立 `git worktree`** 中与基础系统（M2～M4）并行研发，最终统一合入 `dev` 执行全量集成回归。

### 5.1 基础系统与交付主线（M1～M5）

| 阶段 | 任务分支 | 核心范围 | 阶段准出验收 |
|---|---|---|---|
| **M1** | `feature/m1-base-network` | 单仓库 Go 工程初始化 + `internal/contract/` 公共契约冻结 + `nexvia-ctl` + `nexvia-rescue` + `internal/{domain,store,ipc,tx,adapter}`：基础网络（`NET-01`～`08`）、对象（`OBJ-01`～`08`）、一级/多 WAN 策略（`POL-01`～`05`）、安全（`SEC-01`～`07`）、基础 DNS（`DNS-01`/`03`～`06`）与 120s 独立试生效保护 | `go test -race` 全绿 + 契约单测 + N3710 物理铜缆实机运行 `nexvia-ctl`/`nexvia-rescue` 与 120s 断连自动回退通过（**解锁 OM 并行研发**） |
| **M2** | `feature/m2-platform-web` | `nexvia-api`（OpenAPI 3.1、`Argon2id`、会话、CSRF、3 角色 RBAC、审计）+ `web/` Vue 3 + Element Plus 统一框架与核心业务页（`OVW`/`NET`/`OBJ`/`POL`/`SEC`/`DNS`/`SYS-01`/`02`/`09`）及 Omnia 契约挂载位 | API 契约测试 + 真实浏览器多分辨率（1440×900/1280×720/窄屏）离线零 CDN 渲染与 RBAC 验收通过 |
| **M3** | `feature/m3-components-ops` | 组件管理中心（`SYS-03`）、Docker 治理（`SYS-04`）、独立扩展组件适配（`DNS-02` `PaoPaoDNS`、`EXT-01` `Sub-Store`、`EXT-02` `cloudflared`、`EXT-03` `DDNS`）、监控（`MON-01`～`05`）、诊断（`DIA-01`～`09`）、日志告警（`LOG-01`～`06`）与计划任务（`SYS-10`） | N3710 实机按需装卸组件、运行/更新双出站、WAN 零暴露、256 MiB 日志预算与有限抓包验收通过 |
| **M4** | `feature/m4-upgrade-rescue` | Debian 软件源/更新（`SYS-05`）、产品升级回退（`SYS-06`）、`age` 加密备份/恶意归档防护/跨硬件恢复（`SYS-08`）、初始化向导（`SYS-07`）与离线本地控制台救援（`SYS-11`） | 恶意归档拦截 + 升级失败退回旧版 + 跨机 `age` 恢复 + N3710 无网控制台救援实测通过 |
| **M5** | `feature/m5-packaging-iso` | `nexvia-base.deb` + 集成 `nexvia-omnia.deb` 的离线本地组件仓 + Debian 13 离线定制 ISO（保留选盘确认）+ 缓存清理与 16GB 空间压测 + 全量 `AT01–12` / `TV01–12` 联调 | N3710 + J4125 双机离线 ISO 安装、硬断电恢复、16GB 磁盘峰值与真实宽带（`P`）生产准入验收 |

### 5.2 Omnia 独立迁移并行专项（`OM-1`～`OM-5`）

| 子阶段 | 任务分支（支持独立 `git worktree`） | 核心交付内容 | 并行前置与独立验收 |
|---|---|---|---|
| **OM-1** | `feature/omnia-core-contract` | `cmd/nexvia-omnia` 骨架、`/var/lib/nexvia-omnia/` 独立存储、`/run/nexvia/omnia.sock` UDS 服务端、方案 A `ns_proxy`/`tun0` 契约对接、`sing-box` 稳定/测试与在线/离线版本管理器及兼容预检 | 依赖 M1 `internal/contract/` 冻结；通过契约 mock 集成测试与 `go test -race` |
| **OM-2** | `feature/omnia-convert-engine` | Go 全量重写 `internal/omnia/convert/`（`ir`、`parsers/{clash,form,singbox,uri}`、`operators/{engine,flags,script}`、`pipeline`、`producer`、`sniffer`、`traffic`）与订阅/节点管理（`PRO-03`/`04`） | 可与 M2 并行；以原 `Omnia dev` (`78ad0860`) 样本构建 Golden Fixture 100% 行为一致性回归 |
| **OM-3** | `feature/omnia-runtime-business` | Go 全量重写 `internal/omnia/core/`（Profile/`x_rule`、策略组、规则集同步、内部 DNS/Fake-IP、Clash/gRPC 观测诊断、通知调度与 `D75` 独立备份恢复：`PRO-05`～`10`） | 可与 M2/M3 并行；通过 `sing-box 1.15 check`、D56/D79 故障语义与独立备份单测 |
| **OM-4** | `feature/omnia-web-ui` | `web/src/modules/omnia/` Vue 3 + Element Plus 重构全部 10 个原生业务视图（统一主题、中文、RBAC 遮蔽、零外链 CDN），按组件状态动态挂载至 77 导航 | 依赖 M2 前端统一框架；通过真实浏览器多分辨率渲染与 API 契约测试 |
| **OM-5** | `feature/omnia-deb-integration` | `nexvia-omnia.deb` 独立打包、离线本地组件仓集成、`SYS-03` 组件中心装卸/双渠道 `sing-box` 切换/缓存清理，与基础系统合入 `dev` 执行全量集成回归 | 依赖 M3 组件中心；N3710 实机完整安装、方案 A 实线转发、停机/节点全灭/卸载无残留验收通过 |

---

## 6. 91 项产品功能全量追溯与 M1 准入结论

- **全量功能追溯**：全部 91 个产品功能编号（`OVW-01`～`09`、`MON-01`～`05`、`NET-01`～`08`、`OBJ-01`～`08`、`POL-01`～`06`、`SEC-01`～`07`、`DNS-01`～`07`、`PRO-01`～`10`、`EXT-01`～`05`、`DIA-01`～`09`、`LOG-01`～`06`、`SYS-01`～`11`）的逐项归属、实施阶段与验收标准详见 [IMPLEMENTATION_TRACEABILITY_MATRIX.md](IMPLEMENTATION_TRACEABILITY_MATRIX.md)。
- **M1 正式开发准入结论**：
  1. G1～G5 全部 5 组 PoC 的 WSL2（`W`）与 N3710 Debian 13.8 实机（`V/H`）均已通过并合入 `dev`（`27e164b`）；
  2. 正式技术选型、4 进程特权边界、Nexvia ↔ Omnia 公共集成契约、`sing-box` 三方生命周期、91 项功能追溯与 M1～M5 / OM-1～OM-5 并行路线图均已收敛且消除现行文档矛盾；
  3. **准入状态**：**M1 正式开发前置条件已全部满足（READY）**——待用户确认并授权将 `feature/m0-blueprint` 合入 `dev` 后，即可切出 `feature/m1-base-network` 正式启动 M1 研发。

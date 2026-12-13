# Nexvia 正式技术选型收敛、核心工程蓝图与 Omnia Debian 独立迁移设计

- 版本：v1.0（基于 `dev` `27e164b`，G1～G5 全部 5 组 PoC 的 `W` + N3710 `V/H` 实证收口）
- 日期：2026-12-13
- 状态：**待用户审阅确认后作为 M1～M5 正式研发基线**（本阶段不编写业务代码）
- 关联权威基线：[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)、[UI_SPECIFICATION.md](UI_SPECIFICATION.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[TECHNICAL_SELECTION.md](TECHNICAL_SELECTION.md)、[DECISIONS.md](DECISIONS.md)（`POC-D01`～`POC-D24`）

---

## 1. 正式技术选型冻结清单（G1～G5 实证收敛）

所有选型均已在 WSL2（`W`）及 N3710 Debian 13.8 实机（`V/H`）完成真实报文/内核/容器/构建验证，全部核心平台依赖采用宽松许可（无传染性耦合），传染性上游组件（`GPL-3.0`/`AGPL-3.0`）严格以独立进程或独立容器边界运行。

| 层次 | 正式选型与锁定基线 | 许可与边界 | PoC 实证依据与关键实机约束 |
|---|---|---|---|
| **操作系统底座** | Debian 13 (`trixie`) amd64，Linux `6.12.x` | 自由开源发行版 | `PoC-00C-H`～`05V/H` 全套 N3710 实证；支持 `nft_fib_inet`、4×`r8169` 与 UEFI |
| **基础网络与拨号** | `systemd-networkd` + `iproute2` + `pppd 2.5.2` + `nftables` | 系统原生 | `PoC-01V/H` 实证：策略路由须由 `[RoutingPolicyRule]` 托管防重启丢失；PPPoE MTU 1492 / MSS 1452；`/56` `DHCPv6-PD` 原生双栈 |
| **桥接与 Docker 共存** | 显式托管 `net.bridge.bridge-nf-call-iptables=0` / `ip6tables=0` | 内核 `sysctl` | `PoC-01V/H` & `PoC-02V/H` 实证：Docker 启用后自动加载 `br_netfilter` 且置 `1` 会破坏桥接 Hairpin NAT，显式置 `0` 后 Hairpin 与 `DOCKER-USER` 完美共存 |
| **透明代理与分流** | **方案 A**：独立 `ns_proxy` netns + `px_in`/`px_out` 双 veth + `sing-box`（当前测试基线 `v1.15.0-beta.1`，发布前锁 1.15 正式版） | `GPL-3.0-or-later`（独立进程/可选包） | `PoC-02W` & `PoC-02V/H` 实证：规避方案 B `auto_redirect` mark/53/32768 碰撞；保留客户端原始源 IP、零 NAT66、14k CIDR 原子加载 200ms、实线 105.8 Mbps；非 `local` DNS 须配 `route.default_domain_resolver` |
| **系统基础 DNS** | `dnsmasq 2.91`（LAN/DHCP/`--nftset`）+ `dnsdist 2.1.4`（健康检查/主备切换）+ `unbound 1.26.3`（本地递归/DoT） | 系统原生 | `PoC-03V/H` 实证：**Debian 13 默认启用 `unbound` AppArmor**，配置与 DoT 证书必须落盘于 `/etc/unbound/`；`--nftset` 仅经 `--server` 转发应答写入 `nftables` 集合 |
| **可选组件隔离** | `PaoPaoDNS`（`public.ecr.aws/sliamb/paopaodns`，摘要锁版，`127.0.0.1:5353`）、`Sub-Store 2.44.51`（独立 `Node.js`/容器，`127.0.0.1:3001`）、`cloudflared 2026.12.0`、`ddns-go v6.18.2`、`chrony 4.6.1` | `GPL-3.0` / `AGPL-3.0` / `Apache-2.0` / `MIT`（全外部隔离） | `PoC-03W` & `PoC-03V/H` 实证：默认均未安装；WAN 侧零端口暴露；运行/更新双出站且死代理零降级；Docker Hub 受限时由官方 `public.ecr.aws` 拉取 |
| **管理后端与存储** | **Go `1.27.5`**（`CGO_ENABLED=0` 静态 amd64）+ `modernc.org/sqlite v1.64.0`（WAL/`synchronous=FULL`/监控分库）+ `filippo.io/age v1.4.0` + `Argon2id` + UDS `SO_PEERCRED` | 全部 `BSD-3-Clause` | `PoC-04W` & `PoC-04V/H` 实证：12MB 纯静态无依赖二进制离线运行、`go test -race` 零竞态、跨机 `age` 解密一致、并发管理负载下物理转发 325.8 Mbps |
| **管理前端** | **Vue 3 + TypeScript + Vite + Element Plus**（全离线打包，零外部 CDN） | `MIT` | `PoC-04W` 核验 3 套 UI 原型零外链 CDN 与 77 导航规格；真实多分辨率浏览器渲染纳入 M2 验收 |
| **120s 保护与交付** | 独立 `systemd-run`（`AccuracySec=1s`）回退守护 + `dpkg-deb` 可复现 DEB + 离线定制 ISO（保留用户选盘确认） | Debian 原生 | `PoC-01V/H`/`04V/H`/`05V/H` 实证：抗 Web `SIGKILL` 自动恢复、恶意 `tar.gz` 暂存区拦截、`journald < 256 MiB` |

---

## 2. 单仓库模块化工程结构与特权边界

遵从 `ARCHITECTURE.md`、`AGENTS.md` 与 `POC-D11`，在 `miozen/nexvia` 单仓库内按领域与特权边界组织正式代码目录（`poc/` 与 `evidence/` 保持只读归档留痕）：

```text
nexvia/
├── cmd/
│   ├── nexvia-api/          # 非特权 Web/REST/SSE 服务（systemd User=nexvia, CapabilityBoundingSet=空）
│   ├── nexvia-ctl/          # 受限特权执行器（监听 /run/nexvia/ctl.sock 0660，校验 SO_PEERCRED + 白名单动作）
│   ├── nexvia-rescue/       # 独立 120s 回退监督与离线本地控制台救援程序（不依赖 Web/SQLite）
│   └── nexvia-omnia/        # 独立可选 Omnia 守护进程（仅在安装 nexvia-omnia.deb 时启用）
├── internal/
│   ├── domain/              # 纯领域模型与契约：net / obj / pol / sec / dns / sys（不依赖页面或 OS 命令）
│   ├── store/               # SQLite WAL 核心库 + 独立 metrics.db + 原子制品/指针（fsync+rename）
│   ├── auth/                # Argon2id / HttpOnly+SameSite+Secure 会话 / CSRF / 3 固定角色 RBAC
│   ├── ipc/                 # UDS SO_PEERCRED 协议编解码、幂等操作 ID 与日志敏感字段脱敏
│   ├── tx/                  # 乐观锁、跨资源分步事务编排、120s 单调计时协调与局部回退
│   ├── adapter/             # Linux 适配层：networkd / pppd / nftables / dnsmasq / unbound / dnsdist / docker
│   └── omnia/               # Omnia 独立业务域（节点转换 IR/parsers/operators、Profile、订阅、规则集）
├── api/openapi.yaml         # OpenAPI 3.1 权威 API 契约（前后端契约测试单一事实源）
├── web/                     # Vue 3 + TypeScript + Vite + Element Plus 前端工程（77 导航，零外链 CDN）
├── packaging/
│   ├── debian/              # nexvia-base.deb / nexvia-omnia.deb 打包脚本与 systemd/AppArmor 模板
│   └── iso/                 # Debian 13 离线 ISO 构建清单与安全 preseed（禁止自动跳过选盘）
├── poc/                     # 已验收 G1～G5 PoC 脚本（历史与回归基准）
└── evidence/                # G1～G5 实测脱敏证据库
```

**特权与故障域红线**：
1. `nexvia-api` 永远以非特权用户（`User=nexvia`、`NoNewPrivileges=yes`、`CapabilityBoundingSet=`）运行，无权直接调用 `nft`、`ip`、`docker.sock` 或写 `/etc/`；
2. `nexvia-ctl` 仅接收经 `SO_PEERCRED` 认证的合法白名单结构化动作，禁止任意 shell 拼接或透传原始 Docker API；
3. `nexvia-rescue` 独立于 Web 与 SQLite 运行，依赖 `/var/lib/nexvia/last-good/` 原子验证制品完成 120s 超时回退与本地控制台救援。

---

## 3. `miozen/Omnia` OpenWrt → Debian 独立迁移专题设计

经只读核查 `miozen/Omnia` `dev`（锁定提交 `78ad0860bf6959a59dc4211dd4a5f732a0156388`，共 154 个文件），原项目为 OpenWrt `luci-app-omnia`（`ucode` 后端 + 10 个 LuCI JS 视图 + `procd`/UCI/`rpcd` 胶水层）。用户已明确拥有原项目版权（`POC-D18`），授权按 Debian 独立架构完成整体迁移移植设计，同时严格遵守 **`Omnia` 保持可选、独立数据与独立备份（`D75`）、不成为基础联网前置** 的产品红线。

### 3.1 模块级逐项迁移映射表

| 原 `miozen/Omnia` 模块 (`dev` `78ad0860`) | 原 OpenWrt 形态 | Nexvia Debian 独立迁移形态 | 语义保持与隔离边界 |
|---|---|---|---|
| `convert/`（`ir.uc`、`parsers/{clash,form,singbox,uri}.uc`、`operators/{engine,flags,script}.uc`、`pipeline.uc`、`producer.uc`、`sniffer.uc`、`traffic.uc`） | OpenWrt `ucode` 引擎 | 移植为纯 Go 模块 `internal/omnia/convert/`（无 OpenWrt 依赖，附原样本 Golden Fixture 回归测试） | 100% 保留原有订阅解析、节点 IR、算子过滤与 `sing-box` 产出语义；不新增擅自策略 |
| `profiles/main-profile.json` + `defaults/*.json`（6 份默认 JSON） | `/usr/share/omnia/` | 原样纳入 `internal/omnia/defaults/` 与 `/var/lib/nexvia-omnia/` | 完整保留 `x_rule` 业务元信息于 Omnia 存储，生成运行配置时剥离 `x_rule` 并补齐 `sing-box 1.15` 必需的 `route.default_domain_resolver` |
| `core/`（`artifact`、`auto_apply_state`、`grpc_*`、`lock`、`ruleset_artifact`、`scheduler_state`、`task*`、`trace`） | `ucode` 工具集 | 移植为 `internal/omnia/core/`，运行于独立二进制 `cmd/nexvia-omnia` | 保留原任务锁、规则集制品校验与 Clash/gRPC 状态查询，不并入平台核心表 |
| `etc/init.d/omnia`（`procd`） | OpenWrt 服务脚本 | `nexvia-omnia.service`（`systemd`）+ **方案 A 独立 `ns_proxy` netns**（`px_in`/`px_out` + `tun0`） | 宿主零 `table inet sing-box` / 零 `32768` 规则；`Omnia` 故障仅触发 D56/D79 既定语义，绝不阻断基础直连与 DNS |
| `etc/uci-defaults/90-omnia` + UCI 配置 | OpenWrt UCI | `/var/lib/nexvia-omnia/config.json`（`fsync+rename` 原子写入） | 与 Nexvia 主库 `config.db` 彻底分库分目录；满足 `D75` 独立备份/恢复与卸载不伤底座 |
| `rpcd/ucode/omnia.uc` + `rpcd/acl.d/` | OpenWrt `rpcd` | `cmd/nexvia-omnia` 监听 `/run/nexvia/omnia.sock`（`0660` UDS），由 `nexvia-api` 统一鉴权代理 | 前端经统一会话/CSRF/RBAC 访问，杜绝原生无鉴权端口暴露 |
| 10 个 LuCI 视图（`overview`/`panel`/`panel_settings`/`profile`/`resources`/`rulesets`/`selectors`/`subscriptions`/`diagnostics`/`notify`） | LuCI JS 视图 | 重构为 `web/src/modules/omnia/` 下的 Vue 3 + Element Plus 统一主题页面，挂载于 77 导航既定入口 | 未安装 `nexvia-omnia.deb` 时入口清晰展示“未安装/可按需安装”；安装后无缝复用统一主题与交互规范 |

### 3.2 迁移交付边界与独立性保障
1. **独立打包**：`nexvia-omnia.deb` 为可选扩展包，基础 ISO 与 `nexvia-base.deb` **默认不包含** `nexvia-omnia` 与 `sing-box`；
2. **双出站与更新独立**：订阅/规则集/核心更新走显式配置的代理或直连更新出站（`T03-06`/`T03-11`），无可用节点时明确提示待配置/失败、零静默直连泄漏；
3. **原仓保护**：`miozen/Omnia` 仓库始终只读参考，所有 Debian 移植代码均在 `miozen/nexvia` 内按版本锁定与 Golden Fixture 回归验收。

---

## 4. 正式研发分阶段路线图（M1 → M5）

每个阶段从 `dev` 建立独立任务分支，经自动化测试（`go test -race` / 前端单测 / `check_docs.py`）、GitHub Actions CI 及 N3710 实机验收后，按授权合入 `dev`：

| 阶段 | 分支名 | 核心交付内容 | 阶段验收标准 |
|---|---|---|---|
| **M1** | `feature/m1-base-network` | `nexvia-ctl` + `nexvia-rescue` + `internal/{domain,store,ipc,tx,adapter}`：基础网络（网口/桥/VLAN/WAN DHCP/PPPoE/静态/双栈 `DHCPv6-PD`/多 WAN）、`nftables` 安全与 ACL/NAT/Hairpin、系统基础 DNS（`dnsmasq`+`dnsdist`+`unbound` `/etc/unbound/`）、120s 独立试生效保护 | Go `race` 全绿 + N3710 物理铜缆实机运行 `nexvia-ctl` 与 120s 断连自动回退实测通过 |
| **M2** | `feature/m2-platform-web` | `nexvia-api`（OpenAPI 3.1 / `Argon2id` / 会话 / CSRF / 3 角色 RBAC / 审计 / 备份 `age`）+ `web/` Vue 3 + Element Plus 统一框架与 77 导航核心业务页面（零外链 CDN） | 契约测试 + 真实浏览器多分辨率（1440×900/1280×720/窄屏）离线渲染与 RBAC 实测通过 |
| **M3** | `feature/m3-optional-components` | 可选组件生命周期管理（Docker/`PaoPaoDNS` `public.ecr.aws`、`Sub-Store`、`cloudflared`、`ddns-go`）、运行/更新双出站、监控/诊断/日志 `256 MiB` 预算与离线应急控制台 | N3710 实机按需装卸组件、WAN 零暴露与组件故障不伤基础网实测通过 |
| **M4** | `feature/m4-omnia-migration` | `cmd/nexvia-omnia` + `internal/omnia/`（完整移植 `convert/` + `core/` + `main-profile.json` + 方案 A `ns_proxy`）+ `web/src/modules/omnia/` 10 页面 + `nexvia-omnia.deb` | Golden Fixture 100% 回归 + N3710 实机方案 A 透明代理、D56/D79 与独立备份恢复通过 |
| **M5** | `feature/m5-packaging-iso` | `nexvia-base.deb` + Debian 13 离线定制 ISO 构建流水线（保留用户选盘确认）+ 异机恢复演练 + 发布前全量 `AT01–12` / `TV01–12` | N3710 + J4125 双机离线安装、硬断电恢复与真实宽带（`P`）生产准入验收 |

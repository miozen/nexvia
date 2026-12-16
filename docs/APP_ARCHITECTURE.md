# Nexvia — 应用扩展总体架构与现有能力审查（APP-00 / APP-01）

版本：v1.0（设计基线）｜日期：2026-12-16｜分支：`feature/app-platform-design`（基于 `dev` `391c01b`）
依据：[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[DECISIONS.md](DECISIONS.md)（含 `D81`、`D85`、`D86` 及 `D87`～`D91`）、[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)、[APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)。

> **文档核对说明**：已完整阅读并逐项核对 `Nexvia-DISCUSSION-ADDENDUM-2026-12-16.md`（日期 2026-12-16，涵盖安装品牌、系统盘容量、产品术语精修、通用 Compose 编排、面向自研软件扩展契约及 `NexProxy` 命名），已与仓库既有权威文档去重合并，并严格区分**已确认方向**与**推荐待确认细化方案**。

---

## 1. 产品定位与核心原则

### 1.1 产品命名与兼容边界（`D87`）
- **Nexvia**：基础 Debian Stable（amd64）自治软路由操作系统。
- **NexProxy**：原 `Omnia` 迁移后的独立代理应用品牌名称。
- **历史与兼容红线**：
  - 原 `miozen/Omnia` 仓库（只读基线 `78ad0860bf6959a59dc4211dd4a5f732a0156388`）继续作为业务迁移参考，不修改原仓库，保留历史名称、提交与决策记录。
  - 更名不改变既有业务功能、`sing-box` 二级分流策略及 `PRF-04` 迁移范围。
  - **本轮不全局替换**现有软件包名（`nexvia-omnia`）、进程名、systemd 单元名（`nexvia-omnia.service`）、数据目录（`/var/lib/nexvia-omnia`）、Socket（`/run/nexvia/omnia.sock`）及稳定应用 ID（`omnia`）；品牌迁移、别名兼容、数据继承与升级回退方案留待 `NexProxy` 专项设计。

### 1.2 组件中心定位（Nexvia 软件中心，`D88`）
组件中心保留在**系统管理**下，定位为 Nexvia 统一软件中心，借鉴 OpenWrt / iStoreOS 的“软件安装与服务使用分离”理念以及 1Panel 的通用 Docker Compose 编排能力，统一提供：
1. 在线组件仓库索引同步与版本发现；
2. 离线组件安装包（DEB / Compose 离线包）导入与本地仓安装；
3. 安装、配置、启用/停用、启动/停止/重启、升级、回滚与卸载；
4. 应用版本、依赖关系、部署配置、实时运行状态及日志查看；
5. 应用级独立数据备份与恢复。

**明确非目标**：不复刻第三方界面；不建设完整通用服务器运维面板、商业应用市场、评分评论系统或不必要的云端账号平台。

### 1.3 长期应用扩展原则（零核心修改接入，`D89`）
- 任何遵循 [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) 的未来自研应用，均可在**不修改 Nexvia 核心代码、不重新编译基础系统、不重新制作基础 ISO** 的前提下，完成安装、运行、菜单接入、配置使用、更新、备份恢复与卸载。
- 若新增应用确需尚未提供的底层能力，必须通过受控、可版本化的系统能力接口扩展解决，严禁绕过权限边界或直接篡改核心网络配置。
- **统一管理规范，不强求单一部署技术**：
  - 自研独立应用优先采用 **DEB**，也支持适用场景的 **Docker Compose**；
  - 第三方应用沿用其原有成熟部署方式；
  - `PaoPaoDNS`、`Sub-Store` 优先采用官方可验证 Docker Compose 编排管理，不重复开发完整业务界面（同时保留先前允许原生部署的决策，不强制所有组件 Docker 化）；`cloudflared`、`DDNS` 保留既定必要专属业务配置；
  - `Docker` 为按需启用的公共容器运行环境，默认不安装、不常驻；
  - `NexProxy`（原 `Omnia`）为独立 DEB 组件，不改为 Compose，拥有受控的二级分流协作契约，同时纳入统一软件中心生命周期管理；
  - 初期不建设商业应用商店、不要求专用 SDK 或动态第三方前端插件运行时，优先采用清晰的契约文档、示例与校验工具，在线仓库初期推荐基于 GitHub 托管目录与发行制品。

---

## 2. APP-00：现有组件能力与目标架构对照矩阵

以下对照结论基于对 `dev`（`391c01b`）相关模块（`internal/components/`、`internal/contract/`、`internal/backup/`、`packaging/repo/`、`api/openapi.yaml`、`web/src/core/nav.ts`、`web/src/core/ComponentsExtPanel.vue`）的定向源码审查：

| 能力域 | 现有实现位置与事实状态 | 与目标架构对照分类 | 后续处理方向 |
| --- | --- | --- | --- |
| 1. 组件目录与元数据注册 | `internal/components/manager.go` 硬编码 6 个组件（`omnia`/`paopaodns`/`substore`/`cloudflared`/`ddns`/`docker`），`exec.go` 硬编码 `componentSystemMeta()` 与 `renderComponentNativeEnv()` | **需要统一抽象** | `APP-02` 改为动态注册表 + 统一 `AppManifest` 描述文件加载，内置组件仅作为标准清单条目 |
| 2. 运行态探测与 systemd 生命周期 | `internal/components/exec.go` 已有 `probeDpkgVersion`、`probeSystemdActive`、`ControlService(start/stop/restart)` 与 UDS 探测 | **已具备但需要改进** | 复用 dpkg/systemd 能力，抽象 `RuntimeDriver`（DEB Driver + Compose Driver），补齐 `enable/disable`、统一健康检查与异常恢复 |
| 3. DEB 打包与本地离线仓 | `packaging/deb/build_debs.sh`、`packaging/repo/build_local_repo.sh` 已产出 `Packages`/`Release`/`repo-manifest.json`（v2）+ SHA256；`exec.go` 有 `ResolveVerifiedLocalDeb` | **已具备但需要改进** | 复用本地 APT/manifest 验签底座；`APP-04` 扩展支持在线仓库索引、上传离线包（DEB & Compose Bundle）与可选签名校验 |
| 4. Docker 公共环境与网络共存 | `exec.go` 已在配置 Docker 时写入 `99-nexvia-docker.conf`（`bridge-nf-call-iptables=0`/`ip6tables=0`）并在卸载 Docker 前阻止存在容器组件时卸载 | **已具备但需要改进** | 保留并强化 sysctl 治理与依赖保护；`APP-03` 增加 Docker daemon 镜像拉取出站与容器运行出站分离、Compose 网络/防火墙共存校验 |
| 5. 通用 Docker Compose 编排 | 仓库当前无 Compose 编排驱动，仅以占位 DEB 名称（`nexvia-paopaodns`/`nexvia-substore`）与静态 `.env` 渲染 | **缺失待实现** | `APP-03` 实现通用 Compose Driver：预置模板、完整自定义 YAML、参数/环境变量单一配置源、校验、离线镜像包导入与 `compose` 生命周期 |
| 6. 运行出站与安装更新出站隔离 | `manager.go`/`exec.go` 已有 `RuntimeOutbound`、`UpdaterOutbound` 与 `ResolveTaskOutbound`（`strict_proxy` 故障 fail-closed 严禁静默降级直连） | **已具备且可复用** | 直接复用作为所有 APP 的标准出站契约；`APP-05` 将策略扩展到在线仓拉取、Docker daemon 镜像拉取与容器/DEB 运行态执行 |
| 7. 双挂载存储空间保护与缓存清理 | `exec.go` 已有 `CheckStorageHeadroom(rootFreeMiB, varFreeMiB, requiredPeakMiB)` 与 `CleanInstallCache`（代码注释仍残留 J4125 16GB 字样） | **已具备但需要改进** | 保留通用双挂载峰值门禁并清理 16GB 硬限制语义；扩展至 Compose 镜像解包峰值预估 |
| 8. API/CTL 权限与接口 | `api/openapi.yaml` 已有 7 个 `/api/v1/components/*` 接口，经非特权 `nexvia-api` → UDS `SO_PEERCRED` → 特权 `nexvia-ctl` 分离执行 | **已具备但需要改进** | 复用 UDS 权限隔离模型；`APP-02`～`05` 按统一契约扩展仓库、上传安装、Compose 编排、能力注册、应用日志与备份接口 |
| 9. 应用菜单与服务入口注册 | `web/src/core/nav.ts` 静态定义 `可选业务`（`PRO` + `EXT-01..03`），未安装应用长期占位 | **需要统一抽象** | `APP-05` 调整为「应用服务」分组：固定 `代理服务`（NexProxy）+ 动态 `扩展服务`（仅已安装且声明管理入口的应用） |
| 10. DNS/TUN 等系统能力协作 | `internal/contract/contract.go` 已冻结 `ContractVersion=1.0.0`、`TrafficHandoffSpec`、`DualStackSpec`、`DNSServiceDirectory`、`HealthReport`（D56/D79） | **已具备且可复用** | 完整保留并作为 `NexProxy` 专属高阶能力契约；`APP-05` 在其旁建立通用受控能力目录（DNS 端点登记、监控/日志/告警/计划任务接入） |
| 11. 应用独立数据与备份恢复 | `internal/backup/backup.go` 已实现 `age` 认证加密、防恶意 tar 遍历、D75 基础备份排除 `omnia` 路径 | **已具备但需要改进** | 复用 `age` 加密与安全解压引擎；`APP-02`/`APP-05` 泛化 D75 规则以排除全部 `/var/lib/nexvia/apps/*`，并提供独立应用级备份恢复 |
| 12. 商业应用市场 / 评分 / 云端平台 | 无 | **不属于当前设计范围** | 永久排除，避免架构膨胀 |

---

## 3. 菜单组织与界面分层架构（`D90`）

1. **导航分组调整**：将现有「可选业务」视觉分组升级为 **「应用服务」**：
   - **代理服务**：`NexProxy` 固定业务入口；未安装时展示统一安装引导与状态徽章，不伪造运行数据。
   - **扩展服务**：动态渲染**已安装且声明管理入口**的应用列表；应用安装成功后自动注册入口，卸载后立即撤销；**未安装的普通应用不再长期占用扩展服务菜单**。
   - **组件管理中心**（保留在「系统管理」）：统一负责软件仓库浏览、离线包导入、部署配置、生命周期操作、版本升级与卸载。
2. **业务与系统边界**：
   - **PaoPaoDNS 边界**：组件中心（以及按需在扩展服务中提供的部署管理入口）负责 PaoPaoDNS 的部署、参数、运行态与独立出站；系统 DNS（`DNS-01`～`07`）仅通过受控的「DNS 服务端点登记表」引用其健康回环端点（如 `127.0.0.1:5353`），避免两套重复 DNS 配置相互覆盖；应用访问入口明确区分**管理 URL** 与**服务端点**。
   - **安全认知红线**：普通 DEB 安装脚本与 Docker Compose 均**不得默认视为安全沙箱**，必须按来源信任与权限策略审查；允许应用采用（a）Nexvia 标准表单/状态页模板，或（b）独立 Web 管理界面（经受控反代或独立受控链接访问）；**严禁任何不可信第三方脚本直接注入 Nexvia 核心管理后台 DOM/运行时**。

---

## 4. 在线与离线交付架构（`D91`）

系统支持三类标准化交付形态：
1. **基础系统 ISO**：仅包含 Nexvia 自治基础系统与离线 Debian 依赖，零可选组件预装，离线可完成完整安装与普通联网。
2. **独立组件离线安装包**：
   - **DEB 应用包**：`.deb` + 依赖闭环（如需要）+ `app-manifest.json` + SHA256/可选签名；
   - **Docker Compose 应用离线包**（`.nexvia-app.tar.gz`）：**必须同时包含** `app-manifest.json`、完整 `docker-compose.yml`（含默认环境变量模板）、所需容器镜像离线包（OCI/Docker `images/*.tar`）与清单摘要；**严禁将单独一个 `docker-compose.yml` 视为完整离线安装包**。
3. **包含指定可选组件的离线 ISO**：可在 ISO 内置本地组件仓库（`/opt/nexvia-repo`）中按需预置 `NexProxy` 独立 DEB 制品（及用户指定的其他离线组件包），**默认均不安装**，不成为基础系统依赖；`NexProxy` 内部 `sing-box` 稳定版（推荐）/测试版及在线/离线快照选择能力完全保留。

---

## 5. 架构不变量与安全红线

- **基础路由自治**：任何应用（含 `NexProxy`、`Docker`、`PaoPaoDNS`）未安装、停机、崩溃、升级失败或卸载时，Nexvia 基础网络、双栈路由、DHCP、防火墙与基础 DNS 必须持续独立可用。
- **权限分层**：所有应用安装、Compose 编排、sysctl、iptables/nftables 协同及文件写入均由特权 `nexvia-ctl` 执行并做白名单与安全策略校验；非特权 `nexvia-api` 仅负责鉴权、参数校验、只读投影与 UDS 转发。
- **零隐式降级**：配置为 `strict_proxy` 的应用运行流量、更新流量或 Docker 镜像拉取流量，在代理未安装或不可用时必须显式失败，严禁静默回退直连 WAN。

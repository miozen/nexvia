# NexVia — 应用扩展总体架构与现有能力审查（APP-00 / APP-01-R）

版本：v1.1（`APP-01-R` 复审收口基线）｜日期：2026-12-16｜分支：`feature/app-platform-design`（基于 `dev` `391c01b`）
依据：[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[DECISIONS.md](DECISIONS.md)（含 `D81`、`D85`～`D96`）、[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)、[APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)。

> **文档核对说明**：已完整阅读并逐项核对 `Nexvia-DISCUSSION-ADDENDUM-2026-12-16.md`，并于 `APP-01-R` 复审阶段完成 `NexVia` / `NexProxy` 品牌统一、离线未签名自主安装策略、`D1`～`D3` 技术决策收敛与 `R01`～`R07` 七项审查整改。本文档区分**已确认决策**与**待技术验证事项**，不将设计方案宣称为已实测通过。

---

## 1. 产品定位、品牌统一与兼容迁移（`D87` / `D93` / `D3`）

### 1.1 正式品牌名称
- **NexVia**：基础 Debian Stable（amd64）自治软路由操作系统（产品显示名称严格使用 `NexVia` 大小写）。
- **NexProxy**：原 `Omnia` 迁移后的独立代理应用（产品显示名称严格使用 `NexProxy` 大小写）。
- **历史与边界保护**：
  - 原 `miozen/nexvia`、`miozen/Omnia` 仓库（只读基线 `78ad0860bf6959a59dc4211dd4a5f732a0156388`）、历史文档及历史提交保持原样，不做全仓机械替换。
  - 产品更名不改变既有业务功能、`sing-box` 二级分流策略及已确认的网络架构；不因更名擅自修改 `sing-box` 自身名称或第三方软件标识。
  - 后续 Web 品牌标识、ISO 引导、安装向导、本地控制台及现行产品文档统一采用 `NexVia` 与 `NexProxy`（实际界面品牌调整在对应后续专项实施）。

### 1.2 `NexProxy` 内部标识统一与兼容迁移规划（`D3`）
鉴于项目尚未正式生产发布且软件中心与应用注册契约仍处于设计冻结前夕，正式规划在 `NexProxy` 专项中**前置统一内部标识**，避免长期维持产品名与内部标识分裂或在正式注册后再做身份重构（本轮仅完成目标契约与迁移设计，**不实际修改当前运行中的包名、服务、目录、Socket 与 API**）：

| 标识类型 | 现有名称（预览/过渡基线） | 目标正式名称（`D3` 推荐设计） | 工程冲突核查 |
| --- | --- | --- | --- |
| 产品名称 | `Omnia` | `NexProxy` | 无冲突 |
| 稳定应用 ID | `omnia` | `nexproxy` | 无冲突，符合 `^[a-z][a-z0-9-]{1,31}$` |
| DEB 软件包 | `nexvia-omnia` | `nexproxy` | 无冲突（与 Debian 官方主仓核查无重名冲突，实施前在 `debian:trixie` 复验） |
| systemd 服务 | `nexvia-omnia.service` | `nexproxy.service` | 无冲突 |
| 应用数据目录 | `/var/lib/nexvia-omnia` | `/var/lib/nexvia/apps/nexproxy` | 对齐统一应用数据目录规范 |
| 应用配置目录 | `/etc/nexvia-omnia` | `/etc/nexvia/apps/nexproxy` | 对齐统一应用配置目录规范 |
| 控制 Socket | `/run/nexvia/omnia.sock` | `/run/nexvia/nexproxy.sock` | 无冲突，保持 `0660` + `SO_PEERCRED` |

**兼容迁移与旧标识退出原则**：
1. **`APP-01` 契约以 `nexproxy` 作为未来正式应用 ID**，历史 `omnia` 作为已安装预览包迁移兼容情形处理。
2. **包替换与数据继承**：`nexproxy` DEB 通过 `Replaces: nexvia-omnia` / `Conflicts: nexvia-omnia` 声明唯一替换关系；迁移前强制创建原 `/var/lib/nexvia-omnia` 与 `/etc/nexvia-omnia` 原子备份快照，再执行迁移与服务切换，**迁移失败必须自动保留/回退原数据，严禁损坏既有配置**。
3. **单一身份防重复**：不允许 `omnia` 与 `nexproxy` 同时作为两套独立应用并存、重复安装或重复启动；仅在确有必要过渡的内部 RPC/配置读取路径保留受限只读兼容别名。
4. **旧标识退出条件**：在 `NexProxy` 专项实测通过（a）洁净安装 `nexproxy`、（b）从旧版 `nexvia-omnia` 预览包升级迁移数据无损、（c）迁移失败回退不损数据三类用例且 `L4-Full`/`L5` 验收后，正式移除兼容别名并归档退出记录。

---

## 2. 组件中心定位与应用扩展原则（`D88` / `D89`）

### 2.1 组件中心定位（NexVia 统一软件中心）
组件中心保留在**系统管理**下，借鉴 OpenWrt / iStoreOS “软件安装与服务使用分离”理念及 1Panel 通用 Compose 编排方式，统一提供在线仓库、离线包安装、安装/更新/卸载、版本与依赖管理、部署配置、运行状态与日志、生命周期及独立备份恢复。明确**不复刻第三方界面、不建设通用服务器面板、商业应用市场、评分系统或云端账号平台**。

### 2.2 零核心修改扩展原则与部署技术分工
- 遵循 [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) 的未来自研应用，须做到**不修改 NexVia 核心代码、不重新编译基础系统、不重制基础 ISO** 即可完成安装、运行、注册、使用、更新、备份恢复与卸载；若确需底层新能力，必须通过受控、可版本化的能力契约扩展，严禁绕过权限或直接接管核心网络。
- **两种应用接入方式（简化第三方接入，零强迫手写清单）**：
  1. **标准应用包**：适用于自研 DEB、`NexProxy` 及正式应用仓库制品，携带完整 `app-manifest.json`；
  2. **通用 Compose 接入**：适用于成熟第三方 Docker 应用及用户自定义部署，用户仅需填写应用名称、完整 Compose YAML 及必要参数，由 **NexVia 自动生成内部应用管理记录**；**严禁强制用户手工编写复杂的 `app-manifest.json`，也不得要求修改第三方应用原始项目才能接入**。
  - 两类方式统一遵循完全相同的身份、权限、出站、安全检查、生命周期及备份规范，**严禁通过通用 Compose 入口绕过任何安全门禁**。
- **统一管理规范，不强求单一部署技术**：
  - 自研独立应用优先采用 **DEB**，也支持适用场景的 **Docker Compose**；
  - 第三方应用沿用成熟既有部署方式；
  - `PaoPaoDNS`、`Sub-Store` 优先采用官方可验证 Docker Compose 编排（同时保留原生部署选项，不强制全部组件 Docker 化），不重复开发完整业务界面；`cloudflared`、`DDNS` 保留必要专属业务配置；
  - `Docker` 为按需启用的公共容器运行环境，默认不安装、不常驻；
  - `NexProxy` 为独立 DEB 组件（不改为 Compose），独占受控二级分流协作契约并纳入统一软件中心管理；
  - 初期不要求专用 SDK 或动态第三方前端插件运行时，在线仓初期推荐基于 GitHub 托管目录与发行制品。

---

## 3. APP-00：现有组件能力与目标架构对照矩阵

以下对照结论基于对 `dev`（`391c01b`）相关模块（`internal/components/`、`internal/contract/`、`internal/backup/`、`packaging/repo/`、`api/openapi.yaml`、`web/src/core/nav.ts`、`web/src/core/ComponentsExtPanel.vue`）的定向源码审查：

| 能力域 | 现有实现位置与事实状态 | 与目标架构对照分类 | 后续处理方向 |
| --- | --- | --- | --- |
| 1. 组件目录与元数据注册 | `internal/components/manager.go` 硬编码 6 个组件，`exec.go` 硬编码 `componentSystemMeta()` 与 `renderComponentNativeEnv()` | **需要统一抽象** | `APP-02` 改为动态注册表 + `app-manifest.json` 校验加载，内置组件改为标准清单条目 |
| 2. 运行态探测与 systemd 生命周期 | `internal/components/exec.go` 已有 `probeDpkgVersion`、`probeSystemdActive`、`ControlService(start/stop/restart)` 与 UDS 探测 | **已具备但需要改进** | 抽象 `AppRuntimeDriver`（DEB + Compose），补齐 `enable/disable`、人工停用持久化、断电恢复与真实健康探测 |
| 3. DEB 打包与本地离线仓 | `packaging/deb/build_debs.sh`、`packaging/repo/build_local_repo.sh` 已产出 `Packages`/`Release`/`repo-manifest.json`（v2）+ SHA256；`exec.go` 有 `ResolveVerifiedLocalDeb` | **已具备但需要改进** | 保留 Debian APT 既有验签底座；`APP-04` 补齐 `minisign` 清单签名、在线仓索引、离线包上传与未签名风险确认安装 |
| 4. Docker 公共环境与网络共存 | `exec.go` 已写入 `99-nexvia-docker.conf`（`bridge-nf-call-iptables=0`/`ip6tables=0`）并阻止卸载仍有容器依赖的 `docker` | **已具备但需要改进** | 保留并强化 sysctl 治理；`APP-03` 前置验证 Docker 镜像拉取与容器运行独立出站并发隔离 |
| 5. 通用 Docker Compose 编排 | 当前无 Compose 编排驱动，仅占位 DEB 名称与静态 `.env` 渲染 | **缺失待实现** | `APP-03` 实现 Compose Driver：预置模板/完整自定义 YAML 单一源、**最终展开配置安全校验**与离线含镜像包导入 |
| 6. 运行出站与安装更新出站隔离 | `manager.go`/`exec.go` 已有 `RuntimeOutbound`、`UpdaterOutbound` 与 `ResolveTaskOutbound`（`strict_proxy` fail-closed 零降级） | **已具备且可复用** | 复用于五类流量（应用运行、DEB 更新、仓/制品下载、Docker 镜像拉取、容器运行），严禁 `strict_proxy` 静默降级 |
| 7. 存储空间保护与缓存清理 | `exec.go` 已有双挂载 `CheckStorageHeadroom` 与 `CleanInstallCache`（硬编码 `1024 MiB` 且注释残留 16GB） | **已具备但需要改进** | `APP-02` 改为**可配置/待验证推荐余量策略**，移除 J4125 16GB 硬限制；整盘真实容量统计归 `UI-REFINE` |
| 8. API/CTL 权限与接口 | `api/openapi.yaml` 已有 7 个 `/api/v1/components/*` 接口，经非特权 `nexvia-api` → UDS `SO_PEERCRED` → 特权 `nexvia-ctl` 分离执行 | **已具备但需要改进** | 复用 UDS 权限隔离；`APP-02`～`05` 按契约扩展仓库、上传、Compose、能力授权与备份接口 |
| 9. 应用菜单与服务入口注册 | `web/src/core/nav.ts` 静态定义 `可选业务`（`PRO` + `EXT-01..03`），未安装应用长期占位 | **需要统一抽象** | `APP-05` 调整为「应用服务」（固定 `代理服务` + 动态 `扩展服务`），独立 Web 应用采用**独立来源优先**隔离 |
| 10. DNS/TUN 等系统能力协作 | `internal/contract/contract.go` 已冻结 `ContractVersion=1.0.0`、`TrafficHandoffSpec`、`DualStackSpec`、`DNSServiceDirectory`、`HealthReport` | **已具备且可复用** | 保留作为 `NexProxy` 专属能力 `cap.proxy.level2_handoff`；`APP-05` 旁建通用受控能力目录（DNS 端点、日志/告警/计划任务） |
| 11. 应用独立数据与备份恢复 | `internal/backup/backup.go` 已实现 `age` 加密、恶意 tar 防御、D75 排除 `omnia` | **已具备但需要改进** | `APP-02` 泛化 D75 规则排除全部 `/var/lib/nexvia/apps/*`，提供独立应用级备份恢复 |
| 12. 商业应用市场 / 评分 / SSO 平台 | 无 | **不属于当前设计范围** | 永久排除 |

---

## 4. 菜单组织、独立 Web 访问与安全边界（`D90` / `D2` / `R01`）

1. **导航分组**：将「可选业务」升级为 **「应用服务」**：
   - **代理服务**：`NexProxy` 固定入口（未安装时展示统一安装引导与状态徽章，不伪造运行数据）。
   - **扩展服务**：动态渲染已安装且声明管理入口的应用；安装后自动注册，卸载后立即撤销；未安装普通应用不长期占位。
   - **组件管理中心**（保留在「系统管理」）：统一负责软件获取、编排与生命周期管理。
2. **独立 Web 应用访问策略（`D2` 独立浏览器来源优先）**：
   - NexVia 标准配置页（`standard_schema`）在核心管理后台内渲染。
   - `Sub-Store` 等第三方/独立 Web 应用优先通过**独立端口、独立域名或具备来源隔离的受控反向代理**接入，**默认不将不可信第三方页面挂载在核心管理后台同源路径下**；同时**明确：独立端口不等于浏览器 Cookie 隔离**（同主机不同端口仍可能共享未限定路径/主机或域级 Cookie），因此 `APP-05` 必须联合验证核心会话保护、独立应用认证、CORS、CSRF、权限控制与 WAN 隔离，且不引入复杂 SSO 平台。
   - 应用入口明确区分**管理 URL**（`management_url`）与**业务服务端点**（`service_endpoints`）；`PaoPaoDNS` 部署管理与系统 DNS 端点引用严格解耦。
3. **安全认知红线**：
   - 普通 DEB 安装脚本与 Docker Compose 均**不得默认视为安全沙箱**；
   - 禁止第三方应用脚本直接进入 NexVia 核心管理后台执行环境，但同时明确：**禁止脚本注入仅是前端隔离底线，并不等同于彻底消除全部 XSS 或 CSRF 风险**，仍须配合来源隔离、CSRF 防护、认证与权限边界纵深防御。

---

## 5. 软件来源信任、在线/离线交付与自主安装（`D91` / `D94` / `D1` / `R02`）

1. **三类交付形态**：基础系统 ISO（零可选组件预装）、独立组件离线安装包（DEB 或**必须包含离线镜像 + Compose + 摘要**的 Compose 离线包）、以及包含指定可选组件（如 `NexProxy` 独立 DEB，默认不安装）的离线 ISO；`NexProxy` 内部 `sing-box` 稳定版/测试版与在线/离线快照选择保持不变。
2. **离线软件安装自主权与六级信任分类**：
   - 正式在线应用仓库继续采用可信签名机制（推荐 `minisign` 签发应用仓索引与清单，Debian APT 沿用其既有签名机制；SHA256 仅作完整性校验，不单独证明发布者身份）。
   - 自研或第三方**未签名离线包**及**发布者公钥尚未受信任的离线包**，必须保留授权管理员确认风险后自主安装的能力（同时支持导入可信公钥核验），不增加注册、云端认证或联网审批；但**签名无效、摘要不匹配、包损坏或架构/契约不兼容必须硬拒绝**，且来源风险确认**绝不自动授予**敏感系统能力或绕过核心安全边界（详见 [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) §A.2–A.3）。
3. **基础路由自治不变量**：任何应用未安装、停机、崩溃、升级失败或卸载时，NexVia 基础网络、双栈路由、DHCP、防火墙与基础 DNS 必须持续独立可用；但**基础路由自治绝不等同于允许 `strict_proxy` 流量静默降级为直连**。

---

## 9. 单仓库模块化与自研应用独立交付原则（D98 / D99）

1. **单仓库模块化**：NexVia 核心底座与 `NexProxy` 代理应用统一在 `miozen/nexvia` 单仓库中维护（不拆分独立仓库），但在源码、构建、DEB 打包、运行进程、数据目录与发布流上保持严格解耦，可按需独立演进。
2. **独立构建、发布与前端交付**：`NexProxy` 及未来符合 `APP-01` 契约的自研应用均通过 GitHub Releases + 标准应用仓契约（`app-manifest.json`、SHA256、`minisign` 签名、兼容范围与更新说明）独立发布；其独立业务前端资产随应用包部署至 `/usr/share/nexvia/apps/<app_id>/web/`，由受控独立来源或隔离路由动态提供，**应用及前端升级零核心代码修改、零核心重编、零 ISO 重制**。
3. **更新策略**：默认自动检查更新、管理员手动确认安装（不默认静默自动升级运行中代理），保留升级前自动备份、健康检查与失败回退；详细设计见 [NEXPROXY_DETAILED_DESIGN.md](NEXPROXY_DETAILED_DESIGN.md) 与 [NEXPROXY_MIGRATION_MATRIX.md](NEXPROXY_MIGRATION_MATRIX.md)。

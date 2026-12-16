# NexVia — 统一应用开发、部署及接入契约（APP-01-R）

版本：`app-contract v1.1`（`APP-01-R` 复审收口基线）｜日期：2026-12-16｜分支：`feature/app-platform-design`
配套架构：[APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)｜实施计划：[APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)｜既有底层契约：[internal/contract/contract.go](../internal/contract/contract.go)

本契约定义第三方及未来自研应用接入 **NexVia** 软件中心与「应用服务」运行时的唯一权威规范。凡遵循本契约的应用，均可实现**零修改 NexVia 核心代码、零重新编译基础系统、零重制基础 ISO** 的完整安装、运行、接入、更新、备份恢复与卸载。

---

## A. 应用描述规范、信任模型与签名校验（`R02` / `R06` / `D1`）

### A.1 机器可校验描述文件规范（`app-manifest.json`）

每个应用（来自官方在线仓、ISO 本地仓、自定义仓库或手动离线包）必须提供符合本规范的 `app-manifest.json`。未知高危字段或类型不合法时校验器直接返回结构化错误码并拒绝准入。

| 字段路径 | 类型 | 必填条件 | 枚举 / 约束 / 默认值 | 错误处理 |
| --- | --- | --- | --- | --- |
| `schema_version` | string | 必填 | 固定 `"1.0"` | 不匹配返回 `ERR_MANIFEST_SCHEMA` |
| `contract_version` | string | 必填 | SemVer（如 `"1.0.0"`），主版本须与底座支持范围兼容 | 不兼容返回 `ERR_CONTRACT_INCOMPATIBLE` |
| `app_id` | string | 必填 | `^[a-z][a-z0-9-]{1,31}$`，安装后不可变；与包名及发布者身份绑定 | 非法或冒用既有可信 ID 返回 `ERR_APP_ID_CONFLICT` |
| `display_name` | string | 必填 | 默认简洁显示名（1～48 字符，遵循 `UI_TERMINOLOGY.md`） | 超长/为空返回 `ERR_MANIFEST_INVALID` |
| `icon` | string | 可选 | 默认 `"cube"`；内置 `NxIcon` 名称或包内相对 SVG（禁止外部 URL、禁止 `<script>`） | 含脚本或外部引用返回 `ERR_ICON_UNSAFE` |
| `summary` | string | 必填 | 一句话中文简介（1～120 字符） | 超长/为空返回 `ERR_MANIFEST_INVALID` |
| `version` | string | 必填 | 应用版本号，按 `version_scheme` 解析 | 语法错误返回 `ERR_VERSION_INVALID` |
| `version_scheme` | enum | 必填 | `"deb"`（Debian 版本比较规则，如 `dpkg --compare-versions`，含 epoch/tilde/修订号）或 `"semver"`（严格 SemVer 2.0.0） | 严禁混用两种比较规则；缺省或非法返回 `ERR_VERSION_SCHEME` |
| `publisher` | object | 必填 | `{ "id": "nexvia-official", "name": "...", "homepage": "...", "license": "...", "public_key_id": "..." }` | `id`/`name`/`license` 必填；`public_key_id` 可选（无签名包可空） |
| `nexvia_compat` | object | 必填 | `{ "min_version": "0.12.0", "max_version": "<1.0.0", "arch": ["amd64"] }` | 版本或架构不满足返回 `ERR_PLATFORM_INCOMPATIBLE` |
| `deploy_type` | enum | 必填 | `"deb"` 或 `"docker_compose"` | 非法值返回 `ERR_DEPLOY_TYPE` |
| `deb` | object | `deploy_type=="deb"` 必填 | `{ "package_name": "...", "systemd_unit": "...", "run_as_user": "...", "replaces_packages": [], "legacy_app_ids": [] }` | 缺省或与实际 `.deb` Control `Package:` 不一致返回 `ERR_DEB_BINDING_MISMATCH` |
| `compose` | object | `deploy_type=="docker_compose"` 必填 | `{ "project_name": "...", "template_file": "docker-compose.yml", "env_template_file": ".env.example", "images": [{ "ref": "...", "digest": "sha256:..." }], "allow_custom_yaml": true }` | `project_name` 须绑定 `nexvia-app-<app_id>`；离线包缺镜像返回 `ERR_OFFLINE_IMAGE_MISSING` |
| `artifacts` | object | 必填 | `{ "source_type": "official_online\|iso_local\|custom_repo\|manual_offline", "files": [{ "path": "...", "size_bytes": 0, "sha256": "<64hex>" }], "signature": { "scheme": "minisign\|apt_release\|none", "file": "...", "key_id": "..." } }` | 摘要非 64 位 hex 或校验失败返回 `ERR_DIGEST_MISMATCH`（不可绕过） |
| `dependencies` | object | 可选 | `{ "apps": [{ "app_id": "docker", "min_version": "..." }], "system_packages": [], "recommended_free_mib": 256 }`（默认空） | 缺依赖返回 `ERR_DEPENDENCY_MISSING` |
| `config` | object | 可选 | `{ "schema": [...], "env_mapping": {...}, "secret_fields": [...] }`（声明敏感字段以遮蔽展示与脱敏日志） | 非法 Schema 返回 `ERR_CONFIG_SCHEMA` |
| `runtime` | object | 必填 | `{ "auto_start_default": false, "health_check": { "type": "systemd\|compose\|http\|tcp\|uds", "target": "...", "interval_sec": 30, "timeout_sec": 5 }, "outbound_defaults": { "runtime": "direct_wan", "updater": "direct_wan" } }` | 健康检查配置不完整返回 `ERR_RUNTIME_SPEC` |
| `network` | object | 必填 | `{ "listeners": [{ "bind": "127.0.0.1", "port": 5353, "protocol": "tcp\|udp\|both", "scope": "loopback\|lan" }], "default_wan_expose": false }` | `default_wan_expose` 固定必须为 `false`，否则返回 `ERR_WAN_EXPOSE_FORBIDDEN` |
| `ui_entry` | object | 必填 | `{ "mode": "standard_schema\|independent_webui\|background_service", "menu_slot": "proxy\|extensions\|none", "management_url": {...}, "service_endpoints": [...] }` | 缺省按 `background_service` + `none`；**`management_url` 与 `service_endpoints` 允许同时存在，但用途明确区分**（管理界面 vs 业务服务端点） |
| `capabilities` | array | 可选 | 声明所需系统能力及风险级别（默认空）；未声明的能力一律拒绝 | 越权申请返回 `ERR_CAPABILITY_DENIED` |
| `data` | object | 必填 | `{ "config_dir": "/etc/nexvia/apps/<app_id>", "data_dir": "/var/lib/nexvia/apps/<app_id>", "backup_include": [...], "backup_exclude": [...], "uninstall_keep_data_default": true }` | `uninstall_keep_data_default` 必须为 `true`；目录越界返回 `ERR_PATH_OUT_OF_SCOPE` |
| `upgrade` | object | 可选 | `{ "rollback_supported": true, "irreversible_data_migration": false, "min_upgrade_from": "..." }` | 不可逆迁移未声明备份前置策略返回 `ERR_MIGRATION_POLICY` |

### A.2 软件来源信任模型与六级安装分类（`D1` / `R02`）

**身份与权限四维解耦**：系统严格区分（1）`app_id`（稳定标识）、（2）`publisher`（发布者身份与公钥）、（3）`trust_state`（制品可信状态）与（4）`capabilities`（系统权限）。**SHA256 仅证明完整性，不单独作为发布者身份证明**。

| 分类 | 触发条件 | 准入处置 |
| --- | --- | --- |
| **1. 可信签名通过** | 签名有效（`minisign` 或 Debian APT `Release`/签名）且发布者公钥已受信任，且 SHA256 完整性通过 | **正常安装** |
| **2. 未签名离线包** | `source_type == "manual_offline"` 且无签名，但包内清单与 SHA256 自洽完整 | **展示风险确认后允许安装**（仅限授权管理员） |
| **3. 公钥尚未受信任** | 携带有效签名但发布者公钥不在本地信任库中 | **支持导入可信公钥核验，或由管理员按未受信来源风险确认后安装** |
| **4. 签名无效 / 摘要不匹配 / 包损坏** | 验签失败、任一文件 SHA256 不匹配、清单损坏或 tar/deb 畸形 | **硬拒绝安装**（严禁经风险确认绕过） |
| **5. 平台/契约/依赖不兼容** | 架构非 `amd64`、`contract_version` 或 `nexvia_compat` 不匹配、缺少必需依赖 | **硬拒绝安装**（缺依赖时给出明确依赖解决提示） |
| **6. 申请未授权敏感系统能力** | 申请高危权限或 `cap.proxy.level2_handoff` 等专属能力 | **由独立权限策略处理，绝不因来源风险确认自动授予** |

**离线未签名/未受信风险确认强制要求**：
- 界面准确区分「未签名」「发布者未受信」「签名无效/损坏」（未签名 ≠ 恶意，未知来源 ≠ 签名无效）。
- 确认弹窗必须完整展示：应用名称、版本、来源、部署类型、制品 SHA256 摘要、所申请权限及潜在影响；仅授权管理员可确认，全量写入不可篡改审计日志。
- 本地风险确认**绝不标记为官方可信签名**，**默认不自动信任该应用未来其他版本或其他发布者制品**，且**不得绕过核心系统安全边界与完整性校验**。
- **正式在线应用仓库**持续执行强制可信签名校验；离线自主安装能力不得削弱官方仓库的签名门禁。

### A.3 签名机制、公钥治理与防冒用/防降级（`D1` / `R02`）
- **签名选型（`D1`）**：NexVia 应用仓库索引、应用描述与制品清单推荐采用 **`minisign`**（Ed25519 轻量单文件，具体 Go 验签库与工具版本在 `APP-04` 实施验证后锁定）；Debian APT 仓库继续沿用 Debian 既有签名与可信仓库机制。
- **公钥管理**：支持可信发布者公钥查看、导入、多钥并存轮换（Key Rotation）、显式撤销（Revocation）及离线本地验签（无需云端审批或联网认证）。
- **防冒用与防降级**：
  - 已安装的受信任应用将 `app_id` 与发布者公钥指纹绑定；**禁止任何未签名或其他发布者的包冒用已有 `app_id`（尤其是 `nexproxy`）覆盖既有受信任应用或窃取专属能力**。
  - 默认启用版本防降级（按 `version_scheme` 对应规则比较，禁止用更低版本静默覆盖）；**保留经授权管理员显式确认的正常版本回滚能力**（如升级失败回退或故障回滚至已知有效版本）。

---

## B. 生命周期与异常恢复契约（`R07`）

### B.1 状态维度分离与统一枚举
严格区分四个独立状态维度，**严禁仅凭命令退出码或配置保存成功认定应用健康可用**：
1. **安装态**：`NOT_INSTALLED` / `INSTALLING` / `INSTALLED` / `UPGRADING` / `UNINSTALLING`
2. **启用态（自启策略）**：`ENABLED`（随开机启动）vs `DISABLED`（人工停用持久化标记，**重启后绝不自动拉起**）
3. **运行态**：`STOPPED` / `STARTING` / `RUNNING` / `STOPPING` / `FAILED`
4. **健康态**：`HEALTHY` / `DEGRADED` / `UNHEALTHY` / `UNKNOWN`（附最后探测时间与真实原因）

### B.2 任务持久化、并发互斥与断电/崩溃恢复
- **持久化异步任务**：安装、升级、回滚、卸载与批量拉取均生成持久化任务记录（`task_id`、目标 `app_id`、阶段、进度、错误码），支持跨页刷新续查。
- **并发与重复提交互斥**：同一 `app_id` 仅允许一个写生命周期任务执行，重复提交直接返回 `ERR_TASK_CONFLICT`；全局包管理（`dpkg`）与共享依赖（如 `docker` 启停/卸载）加互斥锁。
- **断电/守护进程崩溃/升级中断恢复（Reconciliation）**：`nexvia-ctl` 启动时自动扫描处于 `INSTALLING` / `UPGRADING` / `UNINSTALLING` 的孤儿任务，核对真实 `dpkg`/Docker/文件落盘态，将任务收敛为 `INTERRUPTED` 并进入可观测的恢复路径（允许重试、回滚至升级前快照或清理半成品），绝不静默丢弃或假称成功。

### B.3 回退边界、不可逆迁移与卸载清理
- **三类回退适用边界**：
  - **配置回退**：每次配置变更前保留上一份有效配置快照，新配置校验或健康探测失败时自动回退配置并重启验证。
  - **版本回退**：升级前保留上一有效制品元数据/本地缓存引用，新版本启动失败且未触发不可逆数据迁移时自动尝试回退上一版本。
  - **数据回退**：若新版本声明 `irreversible_data_migration: true`，升级前**必须先完成应用级 `age` 备份并经管理员显式确认回退边界**，禁止宣称自动无损回退数据。
- **卸载与能力撤销**：卸载前校验被依赖关系 → 停止并禁用服务 → 卸载 DEB / `docker compose down` → **立即撤销「应用服务」动态菜单入口、注销 DNS 端点及系统能力授权**（若为当前引用的 DNS 应用，基础 DNS 立即按既定故障策略回退至底座 DNS）→ 清理临时缓存；**默认保留数据目录**，仅在独立危险确认弹窗中显式勾选清除并二次确认后删除。
- **空间余量治理（`R07`）**：移除原先硬编码的 `1024 MiB` 固定门槛，改为**按应用声明的 `recommended_free_mib` + 制品解包/回滚峰值预估 + 可配置系统安全余量策略**（推荐默认值待 `INST-05` 实机基线验证后确定，不新增未经确认的硬性容量限制）。
- **基础路由自治不变量**：组件未安装、停机、卸载或故障时，基础路由与管理访问保持独立可用；**但基础路由自治绝不得被理解为允许 `strict_proxy` 流量静默降级为直连**。

---

## C. DEB 与 Compose 部署契约（`R03` / `R04`）

### C.1 DEB 驱动信任与权限边界（`R03`）
- **明确认知**：**DEB 包及其 `preinst`/`postinst`/`prerm`/`postrm` maintainer scripts 绝不应被默认视为安全沙箱**；安装前的包文件清单与脚本静态扫描属于**风险识别与准入拦截**，不能作为完整运行隔离的证明。
- **准入与运行治理**：
  1. 校验 `.deb` Control `Package:`、`Version:`、`Architecture:` 与 `app-manifest.json` 严格绑定；
  2. 静态扫描文件释放路径与 maintainer scripts，**硬性拒绝**覆盖 NexVia 核心目录（`/etc/nexvia/core*`、`/etc/systemd/network/`、`/etc/nftables.conf`、`/usr/sbin/nexvia-*`、`/boot`）；
  3. 区分受信任发布者 DEB 与未签名离线 DEB：未签名 DEB 须经 §A.2 风险确认并明确提示“DEB 安装脚本以高权限执行，安装源风险需管理员自担”；
  4. 应用运行态默认要求最小权限专用系统用户（`run_as_user`）与 systemd 加固指令（`NoNewPrivileges`、`ProtectSystem=strict`、显式 `ReadWritePaths`）；
  5. **来源风险确认与能力授权彻底隔离**：管理员确认未签名 DEB 来源风险后，仅允许执行基础安装，并诚实提示“高权限安装脚本存在宿主机级风险，非安全沙箱”；普通应用的通用系统能力可由授权管理员批准，但 **`NexProxy` 专属二级分流能力（`cap.proxy.level2_handoff`）必须核验真实应用身份（受信任官方发布者签名绑定），绝不能仅凭 `app_id` 或普通来源风险确认获得**；自研未签名 `NexProxy` 测试包仅允许通过**独立、受控的开发测试授权开关**接入（并明确标记开发测试态，绝不冒充官方可信发布）。

### C.2 Docker Compose 最终配置检查与唯一配置源（`R04`）
- **两种接入模式兼容（标准包 vs 通用 Compose 接入）**：
  - 成熟第三方 Docker 应用及用户自定义部署支持**通用 Compose 接入**——用户仅需填写应用名称、完整 Compose YAML 及必要参数，由 NexVia 自动生成内部应用管理记录，**不强制用户手写 `app-manifest.json`，不要求修改第三方原始项目**；但自动生成的记录与标准应用包适用**完全相同的最终配置安全检查、权限、出站、生命周期与备份门禁**，不得绕过。
- **配置单一来源**：
  - **模板参数模式（默认）**：`docker-compose.yml` 为受控模板，界面仅编辑 `params.json` 并原子渲染 `.env`；不开发通用“YAML 转任意业务表单”引擎，不复制第三方自带设置页。
  - **自定义完整 YAML 模式（高级）**：完整 `docker-compose.yml`（及 `.env`）为唯一配置源，表单转为只读，避免双套配置相互覆盖。
  - 组件管理中心可在 Docker 入口下提供“应用编排”视图（最终菜单落位待确认），列表仅展示名称、状态、版本/镜像摘要、访问入口与操作，不堆砌原始 YAML/许可/内部端点。
- **最终展开配置安全校验（严禁仅扫描原始 YAML）**：
  - 必须先执行完整变量替换、解析 `include`、`extends`、多文件覆写与合并，生成**最终规范化配置对象**（例如通过 `docker compose config --format json` 或等价解析器）后再执行全量安全策略检查：
    1. **外部引用与构建行为**：默认禁止在线 `build:` 指令与未声明的外部 `env_file`/外部 `secrets` 越权路径；检查最终 `image` 引用格式与离线包摘要闭环；
    2. **网络与端口**：校验最终生效的 `network_mode`、`networks`、绑定地址、端口与协议（禁止抢占核心端口、默认拒绝 WAN 暴露）；
    3. **宿主挂载与设备**：解析规范化绝对路径后**硬性禁止**挂载 `/`、`/etc/nexvia`、`/var/lib/nexvia`（自身应用目录除外）、`/run/nexvia`、`/boot`、磁盘块设备及其他应用数据目录；
    4. **特权、Linux Capabilities 与 `docker.sock`**：`privileged: true`、`cap_add` 高危能力（如 `SYS_ADMIN`/`NET_ADMIN`/`NET_RAW`）、`pid: host`、`ipc: host`、`devices:` 及 `/var/run/docker.sock` 均默认拒绝，须按明确高风险策略独立审批或硬拒绝，**不得以通用来源风险确认代替强制保护边界**；
  - **校验与执行一致性（防 TOCTOU 与运行时漂移）**：将校验通过的最终展开配置以只读哈希锁定快照写入 `/etc/nexvia/apps/<app_id>/compose/.resolved.yml`，并在 `APP-03` 强制保障：
    1. **实际运行镜像与已校验镜像一致**（锁定镜像 Digest/ID，**严禁因 `:latest` 等可变标签在启动时拉起未经校验的新镜像**）；
    2. **启动阶段禁止绕过独立出站策略自行拉取镜像或构建制品**（先经受控出站完成拉取并校验，启动时强制 `--pull=never --no-build` 或等价约束）；
    3. **外部配置、引用资源或宿主挂载发生变化时必须重新执行完整校验**；
    4. **诚实声明：配置文件哈希锁定属于防配置漂移与准入一致性手段，绝不视为完整安全隔离的证明**。

---

## D. 应用出站与 Docker 拉取流量契约（`R05`）

### D.1 五类流量明确解耦
系统必须明确区分并独立管控以下五类出站路径：
1. **应用服务运行出站**（DEB 进程业务流量）
2. **DEB 安装与更新出站**（`apt`/离线包同步或在线 DEB 获取）
3. **软件仓库与制品下载出站**（`nexvia-ctl` 拉取在线仓库索引、清单与离线包）
4. **Docker daemon 镜像拉取出站**（容器镜像下载流量）
5. **Compose 容器运行出站**（容器内应用业务流量）

**统一红线**：凡配置为 `strict_proxy` 的流量，在 `NexProxy` 未安装、停止或健康异常时必须**显式失败（fail-closed）**，严禁静默降级直连；同时确保与 `NexProxy` 自身外层出站防回环（复用 Plan A `netns` / `fwmark` 边界）。

### D.2 单 Docker daemon 下混合直连/代理镜像拉取并发隔离（`APP-03` 前置技术门禁）
由于宿主机仅运行单一 `dockerd`，**严禁通过频繁改写 `/etc/systemd/system/docker.service.d/proxy.conf` 并重启/重载 `dockerd` 来切换应用拉取出站**（否则会中断其他运行中容器或导致并发任务互相污染）。

**候选技术机制（本轮列为设计候选，严禁宣称已实现）**：
- **候选方案 A（推荐优先验证）：旁路 OCI 镜像拉取 + 本地导入（`skopeo` / Go `go-containerregistry` → `docker load`）**
  - `nexvia-ctl` 按每个任务的独立 `updater_outbound`（直连指定 WAN 或经 `NexProxy` 本地代理端口，fail-closed）直接从镜像源拉取 OCI 镜像至受控临时缓存，校验摘要后通过 `docker load` 导入本地 `dockerd`。
  - **优点**：完全不触碰 `dockerd` 全局代理配置，天然支持应用 A 直连拉取与应用 B 代理拉取安全并发、零互相干扰、与离线镜像包导入共享同一代码路径。
- **候选方案 B（备选）：`dockerd` 绑定本地受控策略代理网关**
  - `dockerd` 指向 `nexvia-ctl` 管理的回环 HTTP CONNECT 路由代理，配合串行拉取队列或按镜像引用路由直连/代理。
- **强制前置门禁**：**将 Docker 独立出站与并发混合策略可行性验证列为 `APP-03` 的前置准入门禁**；在 `debian:trixie` + 真实 `dockerd` 环境下完成直连/代理并发实测、`strict_proxy` 断网阻断零直连泄露与防回环验证后，方可冻结 `APP-03` 最终实现方案。

### D.3 Docker 网络与基础路由共存
沿用经 `PoC-01V/H` 实证的治理要求：启用 Docker 时强制维护 `net.bridge.bridge-nf-call-iptables = 0` 与 `net.bridge.bridge-nf-call-ip6tables = 0`；Compose 默认使用避开用户 LAN/WAN 的独立受控网桥段，与双栈路由、NAT 及 `nftables` 共存。

---

## E. 系统能力接入契约（`cap/v1`）

普通应用禁止直接读写 NexVia 核心配置数据库或篡改系统网络规则，只能通过 `app-manifest.json` 声明并经 `nexvia-ctl` 授权调度以下能力：

| 能力 ID | 作用、授权与撤销边界 |
| --- | --- |
| `cap.dns.provider` | 登记健康本地 DNS 服务端点（如 `127.0.0.1:5353`）至系统只读「DNS 服务目录」；系统 DNS 可引用该端点，应用停用/异常/卸载时自动解除引用并按既定策略回退基础 DNS，避免双份配置 |
| `cap.outbound.policy` | 接入 NexVia 运行/更新双出站策略与状态查询 |
| `cap.health.report` | 向监控中心与软件中心上报标准化健康态与原因 |
| `cap.metrics.resource` | 由系统侧按 cgroup/systemd/Docker 统一采集资源占用，应用无需特权读宿主 |
| `cap.logs.alerts` | 应用日志接入只读查询，关键故障按有界速率上报至 `LOG-05` |
| `cap.scheduler.cron` | 复用受控计划任务框架注册周期维护任务（统一遵循设备配置时区 `D86`） |
| `cap.proxy.level2_handoff` | **特权专属能力（仅限受信任 `NexProxy`）**：复用 `internal/contract/contract.go` 冻结的一级/二级分流契约（Plan A `netns_proxy`、`PreserveSrcIP`、`ZeroNAT66`、`D56/D79`）；授权前必须核验 `app_id == "nexproxy"` 及受信任发布者身份（或超管独立显式能力授权），禁止任何其他应用冒用申请 |

---

## F. 服务入口、三类 UI 接入与独立来源隔离契约（`D2` / `R01`）

### F.1 三类应用的菜单注册、入口与隔离规则

| 应用类别（`ui_entry.mode`） | 菜单归属 | 访问入口与来源隔离 | 认证与安全边界 |
| --- | --- | --- | --- |
| **1. NexVia 标准配置页**（`standard_schema`） | `应用服务 / 扩展服务`（动态注册/卸载撤销） | 在核心管理后台内部由 NexVia 统一组件渲染（遵循 `UI_GLOBAL_STANDARDS.md`） | 直接复用 NexVia 管理员会话、RBAC 与 CSRF 防护；仅消费声明式 JSON Schema，无第三方执行脚本 |
| **2. 独立 Web 应用**（`independent_webui`，如 `Sub-Store`、`DDNS` 或独立自研 Web 应用） | `应用服务 / 代理服务`（`NexProxy` 固定）或 `扩展服务`（动态） | **独立浏览器来源（Origin）优先**：保留独立局域网端口、独立域名及具备来源隔离的受控反向代理；**默认不将不可信第三方页面挂载在核心管理后台同源路径下** | **明确：独立端口不等于浏览器 Cookie 隔离**，且独立端口跳转不等于 NexVia 自动具备统一鉴权；`APP-05` 必须验证核心会话保护、独立应用认证、CORS、CSRF、权限控制及 WAN 默认零暴露，不引入不必要的 SSO 或复杂认证平台 |
| **3. 无独立界面后台服务**（`background_service`，如 `PaoPaoDNS`、纯守护服务） | 不占用 `扩展服务`（或按需在组件中心管理）；仅注册业务 `service_endpoints` | 无管理 URL，仅暴露受控回环/LAN 业务端点（如 DNS `127.0.0.1:5353`） | 仅由组件中心管理生命周期，关联业务页（如系统 DNS）按需引用其健康端点 |

### F.2 前端与跨站纵深安全声明（`R01`）
- **禁止**第三方应用脚本直接进入 NexVia 核心管理后台执行环境，且不引入复杂的动态第三方前端插件运行时或 SSO 平台。
- **诚实安全边界**：禁止第三方脚本注入与实行独立来源优先隔离是关键防线，但**不宣称仅靠禁止脚本注入即可彻底消除全部 XSS 或 CSRF 风险**；核心后台与受控网关仍须协同落实输出编码、CSP、SameSite/HttpOnly Cookie、CSRF Token、RBAC 与默认 WAN 隔离。

---

## G. 数据、备份与维护契约

1. **标准目录**：配置 `/etc/nexvia/apps/<app_id>/`（`0750`，敏感文件 `0600`）、持久化数据 `/var/lib/nexvia/apps/<app_id>/`（`0750`）、临时缓存 `/var/cache/nexvia/apps/<app_id>/`（任务后自动清理）。
2. **独立应用备份恢复（泛化 `D75`）**：基础系统备份强制排除全部 `/var/lib/nexvia/apps/*` 与 `/etc/nexvia/apps/*`（仅记录已安装清单与版本）；应用级独立备份复用 `internal/backup` 的 `age` 认证加密、SHA256 校验与恶意 tar 防御。
3. **容量治理**：不以 J4125 16GB 为硬限制；普通界面统一称「硬盘」（`G` 单位），整盘真实容量统计纳入 `UI-REFINE` 专项。

---

## H. 核心验收案例（零核心修改自研示例应用，`APP-06` 验证方案）

> **声明**：本节仅定义 `APP-06` 验证方案与关闭条件，**当前未编写代码、未执行验证，严禁宣称通过**。

- **示例应用**：`sample-netprobe`（严格不在内置名单中），提供 DEB（`1.0.0` + 升级包 `1.1.0`）与含离线镜像的 Compose 离线包双变体。
- **10 项关闭条件（`APP-AT-01`～`APP-AT-10`）**：
  1. `APP-AT-01`：核心 Go/Vue 源码零 `sample-netprobe` 硬编码；
  2. `APP-AT-02`：零重新编译 `nexvia-ctl`/`nexvia-api`/`web/dist`；
  3. `APP-AT-03`：零重新构建基础 ISO；
  4. `APP-AT-04`：在线仓签名安装 + 离线未签名包风险确认安装（DEB + 含镜像 Compose）双通道通过；
  5. `APP-AT-05`：安装后「扩展服务」自动注册入口，独立来源访问与标准页均正常；
  6. `APP-AT-06`：启停、真实健康态、人工停用重启不自启、升级 `1.1.0`、查看日志通过；
  7. `APP-AT-07`：运行出站与更新出站独立切换，`strict_proxy` 不可用时 fail-closed 零直连泄露；
  8. `APP-AT-08`：应用级 `age` 备份恢复、默认卸载保留数据并立即撤销菜单入口、显式二次确认清除数据；
  9. `APP-AT-09`：应用崩溃/错误配置/停止不损害基础路由与管理访问；
  10. `APP-AT-10`：负向拦截——不兼容版本、篡改 SHA256、冒用 `nexproxy` ID、未授权 `privileged`/`docker.sock`/越权挂载/抢占核心端口均硬拒绝并记审计日志。

---

## 附录：四类应用 `app-manifest.json` 规范示例（`R06`）

### 示例 1：DEB 应用（`ddns`）
```json
{
  "schema_version": "1.0",
  "contract_version": "1.0.0",
  "app_id": "ddns",
  "display_name": "DDNS",
  "icon": "globe",
  "summary": "动态域名解析客户端（支持 IPv4/IPv6 与 CGNAT 提示）",
  "version": "6.7.2-1",
  "version_scheme": "deb",
  "publisher": { "id": "nexvia-official", "name": "NexVia Official", "license": "MIT", "public_key_id": "nexvia-rel-2026" },
  "nexvia_compat": { "min_version": "0.12.0", "max_version": "<1.0.0", "arch": ["amd64"] },
  "deploy_type": "deb",
  "deb": { "package_name": "ddns-go", "systemd_unit": "ddns-go.service", "run_as_user": "ddns-go" },
  "artifacts": {
    "source_type": "official_online",
    "files": [{ "path": "pool/ddns-go_6.7.2-1_amd64.deb", "size_bytes": 5242880, "sha256": "1111111111111111111111111111111111111111111111111111111111111111" }],
    "signature": { "scheme": "minisign", "file": "app-manifest.json.minisig", "key_id": "nexvia-rel-2026" }
  },
  "runtime": {
    "auto_start_default": false,
    "health_check": { "type": "http", "target": "http://127.0.0.1:9876/", "interval_sec": 30, "timeout_sec": 3 },
    "outbound_defaults": { "runtime": "direct_wan", "updater": "direct_wan" }
  },
  "network": { "listeners": [{ "bind": "127.0.0.1", "port": 9876, "protocol": "tcp", "scope": "loopback" }], "default_wan_expose": false },
  "ui_entry": {
    "mode": "independent_webui",
    "menu_slot": "extensions",
    "management_url": { "origin_mode": "isolated_port_or_origin", "port": 9876, "auth_note": "由应用自身登录认证保护，仅限局域网访问" },
    "service_endpoints": []
  },
  "capabilities": ["cap.outbound.policy", "cap.health.report", "cap.logs.alerts"],
  "data": { "config_dir": "/etc/nexvia/apps/ddns", "data_dir": "/var/lib/nexvia/apps/ddns", "uninstall_keep_data_default": true }
}
```

### 示例 2：Docker Compose 应用（`paopaodns`）
```json
{
  "schema_version": "1.0",
  "contract_version": "1.0.0",
  "app_id": "paopaodns",
  "display_name": "PaoPaoDNS",
  "icon": "dns",
  "summary": "可选本地分流与缓存 DNS 容器服务（作为系统 DNS 可选上游）",
  "version": "1.4.2",
  "version_scheme": "semver",
  "publisher": { "id": "nexvia-official", "name": "NexVia Official", "license": "GPL-3.0", "public_key_id": "nexvia-rel-2026" },
  "nexvia_compat": { "min_version": "0.12.0", "max_version": "<1.0.0", "arch": ["amd64"] },
  "deploy_type": "docker_compose",
  "compose": {
    "project_name": "nexvia-app-paopaodns",
    "template_file": "docker-compose.yml",
    "env_template_file": ".env.example",
    "images": [{ "ref": "public.ecr.aws/sliamb/paopaodns:latest", "digest": "sha256:2222222222222222222222222222222222222222222222222222222222222222" }],
    "allow_custom_yaml": true
  },
  "dependencies": { "apps": [{ "app_id": "docker", "min_version": "24.0.0" }], "recommended_free_mib": 512 },
  "artifacts": {
    "source_type": "official_online",
    "files": [{ "path": "paopaodns-1.4.2.nexvia-app.tar.gz", "size_bytes": 62914560, "sha256": "1111111111111111111111111111111111111111111111111111111111111111" }],
    "signature": { "scheme": "minisign", "file": "paopaodns-1.4.2.minisig", "key_id": "nexvia-rel-2026" }
  },
  "runtime": {
    "auto_start_default": false,
    "health_check": { "type": "tcp", "target": "127.0.0.1:5353", "interval_sec": 30, "timeout_sec": 3 },
    "outbound_defaults": { "runtime": "direct_wan", "updater": "direct_wan" }
  },
  "network": { "listeners": [{ "bind": "127.0.0.1", "port": 5353, "protocol": "both", "scope": "loopback" }], "default_wan_expose": false },
  "ui_entry": {
    "mode": "background_service",
    "menu_slot": "none",
    "service_endpoints": [{ "type": "dns", "address": "127.0.0.1:5353", "protocol": "both" }]
  },
  "capabilities": ["cap.dns.provider", "cap.outbound.policy", "cap.health.report", "cap.logs.alerts"],
  "data": { "config_dir": "/etc/nexvia/apps/paopaodns", "data_dir": "/var/lib/nexvia/apps/paopaodns", "uninstall_keep_data_default": true }
}
```

### 示例 3：`NexProxy` 正式标识与旧 `omnia` 兼容迁移示例（`D3`）
```json
{
  "schema_version": "1.0",
  "contract_version": "1.0.0",
  "app_id": "nexproxy",
  "display_name": "NexProxy",
  "icon": "proxy",
  "summary": "独立代理应用（基于 sing-box 的二级分流与策略管理）",
  "version": "1.0.0-1",
  "version_scheme": "deb",
  "publisher": { "id": "nexvia-official", "name": "NexVia Official", "license": "NexVia-Own + GPL-3.0-or-later", "public_key_id": "nexvia-rel-2026" },
  "nexvia_compat": { "min_version": "0.12.0", "max_version": "<1.0.0", "arch": ["amd64"] },
  "deploy_type": "deb",
  "deb": {
    "package_name": "nexproxy",
    "systemd_unit": "nexproxy.service",
    "run_as_user": "nexproxy",
    "replaces_packages": ["nexvia-omnia"],
    "legacy_app_ids": ["omnia"]
  },
  "artifacts": {
    "source_type": "iso_local",
    "files": [{ "path": "pool/nexproxy_1.0.0-1_amd64.deb", "size_bytes": 18874368, "sha256": "1111111111111111111111111111111111111111111111111111111111111111" }],
    "signature": { "scheme": "apt_release", "file": "Release", "key_id": "nexvia-rel-2026" }
  },
  "runtime": {
    "auto_start_default": false,
    "health_check": { "type": "uds", "target": "/run/nexvia/nexproxy.sock", "interval_sec": 15, "timeout_sec": 2 },
    "outbound_defaults": { "runtime": "direct_wan", "updater": "strict_proxy" }
  },
  "network": { "listeners": [], "default_wan_expose": false },
  "ui_entry": {
    "mode": "independent_webui",
    "menu_slot": "proxy",
    "management_url": { "origin_mode": "trusted_official_module", "note": "仅官方签名 NexProxy 固定接入代理服务入口" },
    "service_endpoints": [{ "type": "uds", "address": "/run/nexvia/nexproxy.sock" }]
  },
  "capabilities": ["cap.proxy.level2_handoff", "cap.outbound.policy", "cap.health.report", "cap.logs.alerts"],
  "data": { "config_dir": "/etc/nexvia/apps/nexproxy", "data_dir": "/var/lib/nexvia/apps/nexproxy", "uninstall_keep_data_default": true },
  "upgrade": { "rollback_supported": true, "irreversible_data_migration": false }
}
```

### 示例 4：未来自研未签名离线应用（`sample-netprobe`，`APP-06`）
```json
{
  "schema_version": "1.0",
  "contract_version": "1.0.0",
  "app_id": "sample-netprobe",
  "display_name": "局域网连通探针",
  "icon": "activity",
  "summary": "不在内置名单中的自研示例应用，用于验证零核心修改接入契约",
  "version": "1.0.0",
  "version_scheme": "semver",
  "publisher": { "id": "self-dev-local", "name": "Local Developer", "license": "MIT" },
  "nexvia_compat": { "min_version": "0.12.0", "max_version": "<1.0.0", "arch": ["amd64"] },
  "deploy_type": "deb",
  "deb": { "package_name": "nexvia-sample-netprobe", "systemd_unit": "nexvia-sample-netprobe.service", "run_as_user": "netprobe" },
  "artifacts": {
    "source_type": "manual_offline",
    "files": [{ "path": "nexvia-sample-netprobe_1.0.0_amd64.deb", "size_bytes": 4194304, "sha256": "1111111111111111111111111111111111111111111111111111111111111111" }],
    "signature": { "scheme": "none" }
  },
  "config": {
    "schema": [
      { "key": "target_host", "label": "探测目标", "type": "string", "default": "1.1.1.1", "required": true },
      { "key": "interval_sec", "label": "探测周期（秒）", "type": "number", "default": 60, "min": 10, "max": 3600 }
    ]
  },
  "runtime": {
    "auto_start_default": false,
    "health_check": { "type": "http", "target": "http://127.0.0.1:19090/healthz", "interval_sec": 30, "timeout_sec": 3 },
    "outbound_defaults": { "runtime": "direct_wan", "updater": "direct_wan" }
  },
  "network": { "listeners": [{ "bind": "127.0.0.1", "port": 19090, "protocol": "tcp", "scope": "loopback" }], "default_wan_expose": false },
  "ui_entry": { "mode": "standard_schema", "menu_slot": "extensions", "service_endpoints": [] },
  "capabilities": ["cap.outbound.policy", "cap.health.report", "cap.logs.alerts"],
  "data": { "config_dir": "/etc/nexvia/apps/sample-netprobe", "data_dir": "/var/lib/nexvia/apps/sample-netprobe", "uninstall_keep_data_default": true },
  "upgrade": { "rollback_supported": true, "irreversible_data_migration": false }
}
```

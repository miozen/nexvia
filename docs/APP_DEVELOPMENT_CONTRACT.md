# Nexvia — 统一应用开发、部署及接入契约（APP-01）

版本：`app-contract v1.0-draft`｜日期：2026-12-16｜分支：`feature/app-platform-design`
配套架构：[APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)｜实施计划：[APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)｜既有底层契约：[internal/contract/contract.go](../internal/contract/contract.go)

本契约定义第三方及未来自研应用接入 Nexvia 软件中心与「应用服务」运行时的唯一权威规范。凡遵循本契约的应用，均可实现**零修改 Nexvia 核心代码、零重新编译基础系统、零重制基础 ISO** 的完整安装、运行、接入、更新、备份恢复与卸载。

---

## A. 应用描述规范（`app-manifest.json`）

每个应用（无论来自在线仓、ISO 本地仓还是用户上传的离线包）必须携带机器可校验的描述文件 `app-manifest.json`（在线索引中可内联或按 SHA256 引用）。

### A.1 核心字段定义

| 字段 | 类型 | 必填 | 约束与说明 |
| --- | --- | --- | --- |
| `schema_version` | string | 是 | 固定 `"1.0"`，描述文件格式版本 |
| `contract_version` | string | 是 | 遵循的 Nexvia 应用接入契约版本（语义化版本，当前 `"1.0.0"`）；主版本不兼容时直接拒绝安装 |
| `app_id` | string | 是 | 全局唯一稳定 ID，正则 `^[a-z][a-z0-9-]{1,31}$`，安装后不可变更（如 `omnia`、`paopaodns`、`sample-netprobe`） |
| `display_name` | string | 是 | 默认简洁产品显示名（≤ 48 字符，遵循 `UI_TERMINOLOGY.md`，用户可在组件中心覆盖自定义显示名而不改变 `app_id`） |
| `icon` | string | 否 | 内置 `NxIcon` 名称或应用包内相对路径 SVG（禁止外部 URL / 禁止含 `<script>` 的 SVG） |
| `summary` | string | 是 | 一句话中文简介（≤ 120 字符） |
| `version` | string | 是 | 应用版本号（Debian 兼容版本或 SemVer） |
| `developer` | object | 是 | `{ "name": "...", "homepage": "...", "license": "..." }` |
| `nexvia_compat` | object | 是 | `{ "min_version": "0.12.0", "max_version": "<1.0.0", "arch": ["amd64"] }`，不满足时预检拒绝 |
| `deploy_type` | enum | 是 | `"deb"` 或 `"docker_compose"` |
| `dependencies` | object | 否 | `{ "apps": ["docker"], "system_packages": [], "min_disk_mib": 128 }` |
| `artifacts` | object | 是 | 安装与更新制品清单：`source_type`（`online_repo` / `offline_bundle` / `iso_local_repo`）、文件列表、大小、`sha256`（64 位十六进制）、可选 `signature`（`minisign` / `GPG` 签名及公钥 ID） |
| `capabilities` | array | 否 | 声明申请的系统能力及风险级别（见 §D、§E），未声明的能力默认拒绝 |
| `ui_entry` | object | 否 | 声明「应用服务」菜单入口类型与访问方式（见 §F）；省略则仅在组件中心管理，不占用扩展服务菜单 |
| `backup` | object | 否 | 声明应用独立数据/配置备份路径白名单及备份前/后钩子（见 §G） |

### A.2 可信校验机制
1. **完整性校验（强制）**：所有 `.deb`、Compose 模板、离线容器镜像 `.tar` 均须校验 64 位 SHA256，与 `app-manifest.json` 或仓库索引不符时直接中止安装。
2. **来源与签名校验（分级）**：
   - 官方在线仓与 ISO 本地仓：要求 `Release` / 索引清单摘要闭环，逐步启用强制签名校验；
   - 手动导入的离线包：校验包内清单自洽与 SHA256，若无受信任发布者签名，界面必须以明确警告要求管理员二次确认后方可执行安装。

---

## B. 生命周期契约

所有 `deb` 与 `docker_compose` 应用共享同一状态机与生命周期操作集，任何操作不得以“配置保存成功”冒充“运行正常”。

### B.1 统一状态枚举
- `NOT_INSTALLED`：未安装
- `INSTALLING` / `UPGRADING` / `UNINSTALLING`：过渡态（异步后台任务，写入持久化任务记录，刷新可续查）
- `PENDING_CONFIG`：已安装但缺少必填配置或显式代理依赖未就绪
- `STOPPED`：已安装且已停止（人工停用须持久化标记，重启后**不得自动拉起**）
- `STARTING` / `STOPPING`：启停过渡态
- `RUNNING`：进程/容器已启动且最近一次健康检查通过
- `DEGRADED`：进程/容器存活但健康检查告警或部分能力受限
- `FAILED`：安装、启动、健康检查或严格出站失败（附最后错误码、中文原因与时间）

### B.2 生命周期操作与失败处置
1. **安装前预检（Preflight）**：依次校验 `contract_version`、`nexvia_compat`（版本与 `amd64` 架构）、依赖组件（如 `docker` 是否已安装并就绪）、端口与绑定地址冲突、风险权限声明、`/` 与 `/var` 双挂载空间峰值余量（`free - peak >= 1024 MiB`），以及出站策略可用性（在线安装时）。
2. **安装 / 启用 / 停用 / 启动 / 停止 / 重启**：由 `nexvia-ctl` 调用对应 Driver 执行，完成后强制执行一次真实健康探测并落盘状态；**严禁仅凭命令退出码认定应用可用**。
3. **健康检查与真实运行态**：
   - `deb` 应用：systemd unit `is-active` + 可选回环 HTTP/TCP/UDS 探针；
   - `docker_compose` 应用：`docker compose ps` 容器态 + 容器健康检查或回环端口探针。
4. **配置更新与版本升级**：
   - 变更前自动备份当前有效配置快照（与上一个有效制品/实际镜像摘要标识）；**不盲目自动更新全部应用**；
   - 校验新配置/新版本预检失败时保持原运行态不动；
   - 启动或健康检查超时失败时自动尝试回滚至上一有效配置/版本，回滚仍失败则标记 `FAILED` 并记录明确人工恢复指引，**绝不伪报成功**。
5. **卸载与数据保留（强制默认保护）**：
   - 卸载流程：检查被依赖关系（如仍有 Compose 应用时禁止卸载 `docker`）→ 停止并禁用服务 → 卸载 DEB 或执行 `docker compose down` → **立即撤销「应用服务」动态菜单入口与已登记的 DNS/能力端点** → 清理临时下载缓存。
   - **默认保留** `/var/lib/nexvia/apps/<app_id>` 数据目录与 `/etc/nexvia/apps/<app_id>` 配置目录；仅当管理员在独立危险确认弹窗中**显式勾选「同时永久清除应用数据」并二次确认**时，才执行数据目录清理。

---

## C. DEB 与 Compose 部署契约

### C.1 统一驱动抽象
`nexvia-ctl` 定义统一 `AppRuntimeDriver` 接口（`Preflight` / `Install` / `Configure` / `Start` / `Stop` / `Restart` / `Upgrade` / `Uninstall` / `Health` / `Logs`），由两类驱动分别实现：

### C.2 DEB 驱动（`deploy_type: "deb"`）
- 复用现有 Debian `dpkg` / 本地 APT 仓与 `systemd` 托管能力，独立 systemd unit 须受限运行（优先非 root 专用系统用户、`NoNewPrivileges`、`ProtectSystem=strict`、显式 `ReadWritePaths`）。
- 配置文件统一写入 `/etc/nexvia/apps/<app_id>/`（既有内置组件如 `omnia` 在专项迁移前保留兼容映射）。
- **高风险 DEB 安装约束**：安装前静默扫描 `.deb` 控制信息（`preinst`/`postinst`/`prerm`/`postrm`、文件释放路径清单），禁止覆盖 `/etc/nexvia/` 基础系统核心文件、`/etc/systemd/network/`、`/etc/nftables.conf` 等受保护系统路径；若非官方签名包包含 maintainer 脚本，须按风险分级阻断或要求超管显式确认。

### C.3 Docker Compose 驱动（`deploy_type: "docker_compose"`）
- **目录规范**：每个 Compose 应用独占 `/etc/nexvia/apps/<app_id>/compose/`（存放 `docker-compose.yml`、`.env` 与 `params.json`），持久化卷挂载限定在 `/var/lib/nexvia/apps/<app_id>/data/` 下；不开发通用“YAML 转任意业务表单”引擎，也不复制第三方应用自带设置页。
- **应用编排视图建议（推荐设计，待最终菜单确认）**：可在组件管理中心复用 Docker 管理入口增加“应用编排”视图，列表仅展示名称、状态、版本/镜像摘要（可获得时）、访问入口与操作，不在概览列表堆砌原始 YAML、许可证或内部端点。
- **配置单一来源（Single Source of Truth，严禁双套覆盖）**：
  - **模式一：模板参数模式（默认，适用于预置模板如 `PaoPaoDNS`、`Sub-Store`）**：`docker-compose.yml` 保持模板只读并通过 `${VAR}` 引用变量；界面表单仅编辑 `params.json` 并由 `nexvia-ctl` 原子渲染为 `.env`，两者一一映射，不直接改写 YAML 结构。
  - **模式二：自定义完整 YAML 模式（高级）**：用户显式切换为“自定义 YAML”后，完整 `docker-compose.yml`（及可选独立 `.env`）成为唯一配置源，界面表单转为只读提示，避免表单回写覆盖用户的手工编排；支持一键“重置回官方模板”并做变更预览。
- **部署前静态安全校验（必经门禁）**：解析 YAML AST 校验服务名、端口映射、卷挂载、网络模式、特权标志与 `docker.sock` 挂载（见 §D.4），并执行 `docker compose config --quiet` 校验语法。
- **离线交付红线**：Compose 离线安装包必须包含全部引用镜像的离线导出文件（`docker load -i` 可直接导入且匹配清单 `image@digest`）与完整 Compose 文件；仅含 YAML 不含镜像的包在离线模式下预检直接拒绝。

---

## D. 组件网络及权限契约

### D.1 双出站独立策略与严格防降级
1. **运行出站（`runtime_outbound`）** 与 **安装/更新出站（`updater_outbound`）** 独立配置，均支持 `direct_wan`（可选指定 WAN）或 `strict_proxy`（经 `NexProxy`）。
2. **Docker 流量分离**：明确区分 **Docker daemon 镜像拉取流量**（归属安装/更新出站，经受控代理环境变量/守护配置执行）与 **容器应用运行流量**（归属该应用自身的运行出站策略），互不混用。
3. **严格代理不降级**：任意配置为 `strict_proxy` 的流量，当 `NexProxy` 未安装、已停止或健康检查失败时，必须**显式失败并阻断（fail-closed）**，严禁静默降级为直连 WAN。
4. **防回环**：应用出站与 `NexProxy` 自身出站隔离（复用 Plan A `netns` / `fwmark` 边界），禁止应用将自身回环端口或上游 DNS 指向形成死循环。

### D.2 默认不向 WAN 暴露与端口保护
- 所有应用监听地址默认绑定 `127.0.0.1` 或 LAN 侧受控地址；**默认拒绝向 WAN 侧暴露端口**。
- 端口冲突预检：禁止任何应用抢占 Nexvia 核心保留端口（管理 HTTPS/HTTP、基础 DNS `53`/`5335`/`5354`、DHCP `67`/`68`/`547`、SSH 管理端口及已安装应用的已分配端口）。
- 若应用确需开放 LAN 访问，须在 `app-manifest.json` 声明 `listen_scope: "loopback" | "lan"` 与端口/协议；开放 WAN 访问必须由管理员在安全模块（`SEC-02`/`SEC-03`）显式配置防火墙规则，应用本身无权自动放行 WAN。

### D.3 Docker 网络与 Nexvia 基础路由共存
- 沿用经 `PoC-01V/H` 实证的治理要求：启用 Docker 时强制维护 `net.bridge.bridge-nf-call-iptables = 0` 与 `net.bridge.bridge-nf-call-ip6tables = 0`，避免破坏桥接 Hairpin NAT 与 Nexvia `nftables` 策略链。
- Compose 默认使用受控的 Nexvia 专用隔离网桥段（避开默认 LAN 网段 `10.10.10.0/24` 及用户已配置 LAN/WAN 网段），兼容双栈与 NAT 规则，不得篡改宿主默认路由表或覆盖 Nexvia `nftables` 表。

### D.4 高风险权限受控管理规则
普通 DEB 与 Docker Compose **不得默认视为安全沙箱**。以下行为归类为高风险能力，必须在 `app-manifest.json` 的 `capabilities` 中显式声明，并由 `nexvia-ctl` 按策略分级管控（严禁任意执行来历不明的 YAML，凭据不得写入日志或公开导出）：

| 风险项 | 默认策略 | 受控放行条件 |
| --- | --- | --- |
| `privileged: true` 特权容器 | **默认拒绝** | 仅允许在超管二次危险确认 + 审计记录后放行，且界面持续展示「高权限运行」风险徽章 |
| `network_mode: host` | **默认拒绝** | 须声明所需精确端口并经核心端口冲突预检 + 超管确认（如特殊局域网发现类应用） |
| 宿主机设备挂载（`devices:`） | **默认拒绝** | 仅允许显式设备白名单（如 `/dev/dri`、指定串口/USB）+ 超管确认，禁止挂载磁盘块设备 |
| 挂载 `/var/run/docker.sock` | **默认禁止** | 普通应用严禁挂载；确需管理类工具仅限超管显式解锁并提示等效 root 风险 |
| 宿主机敏感目录挂载 | **硬性禁止** | 禁止挂载 `/`、`/etc/nexvia`、`/var/lib/nexvia`（自身应用目录除外）、`/run/nexvia`、`/boot` |
| DEB 非托管系统路径写入 | **硬性禁止** | 预检拒绝覆盖基础网络、防火墙、核心二进制与控制台配置 |

---

## E. 系统能力接入契约（受控版本化接口）

普通应用禁止直接读写 Nexvia 核心配置数据库或篡改系统网络规则，只能通过 `app-manifest.json` 声明并由 `nexvia-ctl` 统一调度以下受控能力（接口版本 `cap/v1`）：

| 能力 ID | 作用与边界 |
| --- | --- |
| `cap.dns.provider` | 应用声明可提供本地 DNS 端点（如 `127.0.0.1:5353`），安装运行后登记至系统只读「DNS 服务目录」；系统 DNS 页面（`DNS-01`～`07`）可引用该端点，卸载或停用时自动解除引用并提示回退基础 DNS，杜绝双份配置 |
| `cap.outbound.policy` | 接入 Nexvia 统一运行/更新双出站策略（`direct_wan` / `strict_proxy`）与状态查询，复用基础路由出站能力 |
| `cap.health.report` | 向监控中心与软件中心上报标准化健康态（`RUNNING`/`DEGRADED`/`FAILED` + 摘要） |
| `cap.metrics.resource` | 由系统侧按 cgroup / systemd / Docker 统一采集 CPU、内存与磁盘占用，应用无需特权读取宿主机 |
| `cap.logs.alerts` | 应用标准输出/journald 日志统一接入日志中心只读查询，关键故障事件按有界速率上报至 `LOG-05` 告警中心 |
| `cap.scheduler.cron` | 复用 Nexvia 受控计划任务框架注册应用级周期维护任务（如规则更新、缓存清理），统一遵循设备配置时区（`D86`） |
| `cap.proxy.level2_handoff` | **特权专属能力（仅限 `NexProxy`）**：复用 `internal/contract/contract.go` 冻结的一级/二级分流协作契约（Plan A `netns_proxy`、`PreserveSrcIP`、`ZeroNAT66`、`D56/D79` 故障隔离）；普通第三方/自研应用不得申请该能力 |

---

## F. 服务入口及 UI 接入契约

1. **菜单分层规则**：
   - `代理服务`：`NexProxy` 固定入口（未安装时显示统一引导页与 `<JumpLink>` 跳转组件中心）。
   - `扩展服务`：由后端 `/api/v1/apps/entries` 动态返回**已安装且声明 `ui_entry`** 的应用列表；应用安装后自动出现，卸载后立即消失；运行异常或停用时保留入口并展示明确 `<StatusBadge>`（不伪造数据，提供跳转组件中心操作入口）。
2. **三种受控 UI 接入模式（`ui_entry.mode`，明确区分管理 URL 与服务端点）**：
   - 入口元数据须明确分离 `management_url`（面向管理员的 Web 管理入口）与 `service_endpoints`（如 DNS `127.0.0.1:5353`、API 端口等业务服务端点），避免混用。
   - `standard_schema`（推荐用于轻量自研/封装应用）：应用通过声明式配置表单 Schema（字段类型、校验规则、默认值、敏感字段遮蔽标记）由 Nexvia 前端统一渲染，天然符合 `UI_GLOBAL_STANDARDS.md` 全部规范（悬浮消息、未保存保护、状态徽章、按钮与单位规范）。
   - `proxy_webui`（适用于自带成熟 Web 管理界面的应用，如 `Sub-Store`、`DDNS` 或独立自研 Web 应用）：由 Nexvia 受控反向代理（`https://<router>/app/<app_id>/`）或受控局域网独立端口新标签打开，受 Nexvia 会话认证与管理员角色校验保护。
   - `none`（纯后台服务，如 `PaoPaoDNS`、纯 CLI/代理引擎）：不占用「扩展服务」菜单，仅在组件中心及关联系统能力页（如 DNS 服务引用）管理。
3. **前端隔离红线**：本契约**不引入**动态远程 JS/ESM 前端插件运行时；严禁第三方应用脚本直接注入 Nexvia 核心 Vue 运行时，以彻底消除 XSS、CSRF 与核心后台污染风险。

---

## G. 数据及维护契约

1. **标准目录与所有权**：
   - 应用配置：`/etc/nexvia/apps/<app_id>/`（权限 `0750`，敏感文件 `0600`）
   - 应用持久化数据：`/var/lib/nexvia/apps/<app_id>/`（权限 `0750`，仅允许属主服务与 `nexvia-ctl` 访问）
   - 临时缓存：`/var/cache/nexvia/apps/<app_id>/`（安装/升级完成后自动清理）
2. **应用级独立备份与恢复（泛化 `D75`）**：
   - Nexvia 基础系统备份（`SYS-06`）强制排除全部 `/var/lib/nexvia/apps/*` 与 `/etc/nexvia/apps/*` 业务数据，仅在 `manifest.json` 记录已安装应用清单与版本作为恢复指引。
   - 每个应用支持独立备份与恢复，复用 `internal/backup` 的 `age` 认证加密、64 位 SHA256 校验与防路径穿越/符号链接恶意 tar 防御。
3. **版本升级、数据迁移与回退边界**：
   - 升级前记录 `from_version`、`to_version` 与配置快照；若应用声明不可逆数据 schema 升级，必须先完成应用级自动备份并在升级前向管理员显式提示回退边界。
4. **通用存储空间治理（`D81`）**：
   - **不得将 J4125 16GB 硬盘视为产品容量硬限制**；统一基于真实 `/` 与 `/var` 可用空间与本次安装/升级峰值预估做动态准入拦截，并在界面以 `G` / `GB` 规范展示每个应用的实际磁盘占用。

---

## H. 核心验收案例（零核心修改自研示例应用，`APP-06` 验证方案）

> **声明**：本节仅定义 `APP-06` 阶段必须执行的验证方案与关闭条件，**当前未编写代码、未执行验证，严禁宣称通过**。

### H.1 示例应用定义
- **应用 ID**：`sample-netprobe`（**严格不在** Nexvia 内置组件名单中，Nexvia 核心仓库业务代码与前端菜单代码中不得出现 `sample-netprobe` 硬编码）。
- **形态**：提供两个变体以双轨验证——（1）独立 DEB 包 `nexvia-sample-netprobe_1.0.0_amd64.deb`（及升级包 `1.1.0`）；（2）独立 Docker Compose 离线包 `sample-netprobe-compose-1.0.0.nexvia-app.tar.gz`（含离线镜像 `.tar` + `docker-compose.yml` + `app-manifest.json`）。
- **功能**：监听回环端口的轻量化局域网连通性探测服务，声明 `standard_schema` 界面配置（探测目标与周期）、`cap.outbound.policy`、`cap.health.report`、`cap.logs.alerts` 与独立备份目录。

### H.2 10 项强制验收标准与关闭条件

| 编号 | 验收项 | 客观关闭条件（`APP-06` 实测证据要求） |
| --- | --- | --- |
| `APP-AT-01` | 零核心代码修改 | `git diff` 证明 Nexvia 核心 Go/Vue 源码中无任何 `sample-netprobe` 专属逻辑或硬编码 |
| `APP-AT-02` | 零基础系统重编译 | 直接使用既已编译的 `nexvia-ctl` / `nexvia-api` / `web/dist` 二进制与静态产物完成全部接入 |
| `APP-AT-03` | 零基础 ISO 重建 | 在已安装完成的 Nexvia 基础系统（无需重新制盘）中直接完成导入与安装 |
| `APP-AT-04` | 在线与离线双通道安装 | 分别通过本地模拟在线仓库与离线安装包（DEB + 含镜像 Compose 包）校验 SHA256 并安装成功 |
| `APP-AT-05` | 自动注册服务菜单与入口 | 安装前「扩展服务」无此项；安装后刷新菜单自动出现入口并可正常访问配置与状态页 |
| `APP-AT-06` | 完整生命周期与日志 | 执行启动、健康检查 `RUNNING`、停止（重启系统不自启）、更新至 `1.1.0`、查看真实服务日志均通过 |
| `APP-AT-07` | 独立运行与更新出站 | 运行出站与更新出站分别切为 `direct_wan` / `strict_proxy`；代理不可用时 `strict_proxy` 明确阻断、零直连泄露 |
| `APP-AT-08` | 独立备份、恢复、卸载与入口撤销 | 执行应用级 `age` 加密备份、篡改数据后恢复还原；默认卸载保留数据且「扩展服务」入口立即撤销；勾选清除数据二次确认后数据目录清空 |
| `APP-AT-09` | 故障隔离不伤基础路由 | 注入应用崩溃/错误配置/强制停止，`nexvia-api` 管理访问、LAN/WAN 基础转发与基础 DNS 持续正常 |
| `APP-AT-10` | 负向安全拦截 | 分别提交（a）不兼容 `contract_version`/`nexvia_compat`、（b）被篡改 SHA256、（c）未授权 `privileged: true` / 挂载 `/etc/nexvia` / 抢占 53 端口的恶意清单，均被预检硬拒绝并留存审计日志 |

---

## 实质性待决策事项与推荐方案

在进入 `APP-02` 编码前，以下 3 项具体实现策略存在实质性工程选择，列为待用户确认事项：

1. **离线包与在线仓签名工具选型**
   - **待决问题**：离线包/在线仓索引签名采用 `minisign`（Ed25519 轻量单文件，零 GPG 密钥环复杂度）还是传统 `GPG`（兼容 Debian APT `InRelease` 生态）？
   - **推荐方案**：**推荐 `minisign` 用于 `app-manifest.json` / 应用仓索引签名，DEB 本地仓保留现有 SHA256 `Release` 结构（按需兼容 GPG）**。原因：`minisign` 公钥仅 1 行、Go 原生可纯代码验签（无需在基础 ISO 引入 `gnupg` 重量级依赖），更契合 Nexvia 轻量化自治底座定位。
2. **自带独立 Web UI 应用的统一访问方式（`proxy_webui`）**
   - **待决问题**：如 `Sub-Store`、`DDNS` 等独立 Web 界面，是由 `nexvia-api` 提供受控同源反代（`/app/<app_id>/`）还是仅提供局域网独立端口跳转链接？
   - **推荐方案**：**推荐以“受控同源反代 `/app/<app_id>/`（携带 Nexvia 登录态鉴权与 RBAC）”为主，对无法适配子路径的第三方 Web UI 允许显式声明“仅管理员局域网独立端口跳转”作为受控降级模式**。原因：既能保护默认仅监听 `127.0.0.1` 的组件不额外暴露端口，又能兼容极少数硬编码根路径 `/` 的第三方 Web 应用。
3. **`NexProxy` 底层包名/服务名/数据目录切换时机**
   - **待决问题**：是在 `PRF-04` 业务迁移完成前继续保持内部稳定 ID `omnia` / `nexvia-omnia`（仅界面品牌展示 `NexProxy`），还是在 `PRF-04` 验收前同步更名 DEB 包与目录并提供兼容符号链接？
   - **推荐方案**：**推荐现阶段保持内部稳定标识（`app_id: "omnia"`、包名 `nexvia-omnia`、Socket `/run/nexvia/omnia.sock`）不变，产品展示名称统一为 `NexProxy`；待 `PRF-04` 业务闭环后再单列兼容迁移方案决定是否做底层标识符切换**。原因：避免在 `PRF-04` 与 `APP-02` 并行期引入双重破坏性重构，确保零回归。

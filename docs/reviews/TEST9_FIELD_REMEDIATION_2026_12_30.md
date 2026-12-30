# BASE-09 / BASE-10 test9 现场记录 01～07 定向整改与独立验证报告

2026-12-30 CST。针对[test9 统一候选报告](BASE09_TEST9_CANDIDATE_2026_12_29.md#6-n3710-用户实测待核查事项)登记的现场记录 01～07，在分支 `feature/base-09-system-integration` 上完成根因定位、定向代码修复、全量软件回归与独立 Debian 13.8 KVM + 无头 Chromium 真实验证。本轮全程在独立开发预检环境执行，未干扰正在运行的固定 test9 双轨长稳（虚拟机 72h / N3710 168h）及已归档 test8 容器与原始证据，未构建新正式 ISO、未操作 N3710/J4125、未合入 `dev`。

## 1. 现场记录 01～07 根因与实际修复

| 现场记录 | 关联模块与任务 | 实证根因 | 实际修复 | 成熟度与结论 |
|---|---|---|---|---|
| 01 | `SYS-09：管理账号及安全` / `BASE-08：SSH、本地维护、备份及恢复` | `internal/ipc/ipc.go` 中 `maint_ssh_save` 沿用默认 15s IPC 响应超时；N3710 首次启用维护 SSH 触发离线安装 `openssh-server`、`ssh-keygen -A` 与 systemd 启停超过 15s，`nexvia-api` 先行超时返回 HTTP 502 `control_plane_unavailable`，而 `nexvia-ctl` 后台仍完成了账号与服务配置，导致“账号已配好但界面报控制服务暂不可用”。同时 `maint_ssh_get` 未回读实时 `ssh.service` 状态。 | 1. `internal/ipc/ipc.go` 将 `maint_ssh_save` 响应时限提升至 90s；<br>2. `internal/ops/maint_ssh.go` 为离线 `apt-get` 增加 `DEBIAN_FRONTEND=noninteractive`，新增 `ProbeMaintSSHServiceStatus` 并在 `cmd/nexvia-ctl/main.go` `maint_ssh_get` 回读真实服务状态；<br>3. `web/src/core/SystemCorePanel.vue` 保存失败时自动回读真实后端状态避免界面失真。 | L4-Stage 定向复验 PASS（真实 API 200、无效公钥 400、真实 SSH 公钥登录与 sudo 通过、WAN 侧 22/443 阻断） |
| 02 | `SYS-03：组件管理中心` / `SYS-04：Docker 管理` | `sys_docker_install_apt` 通过 APT 安装 Docker 后，`/api/v1/system/docker/status` 实时探测宿主机返回已安装运行，但 `/api/v1/apps` 仅读取静态 `app_registry.json` 未与宿主机同步；另浏览器实测发现从 `SYS-03` 切换至 `SYS-04` 时 `ComponentsExtPanel.vue` 的 `watch(activeId)` 未重新触发 `loadDockerHost()`。 | 1. `cmd/nexvia-ctl/main.go` 新增 `syncDockerAppStatus`，在 `apps_list`、`sys_docker_status`、`sys_docker_install_apt` 实时同步宿主机 Docker/Compose 安装、运行、启停与网桥隔离健康状态至 `appPlatform`；<br>2. `web/src/core/SoftwareCenterPanel.vue` 将目录内 Docker 卡片操作与 Debian APT 安装对齐并在安装后刷新全量列表；<br>3. `web/src/core/ComponentsExtPanel.vue` 切换至 `SYS-04` 时自动重新拉取 `loadDockerHost()`。 | L4-Stage 定向复验 PASS（`docker/status`、`apps`、`components` 三端在运行→停止→恢复三态 100% 一致，普通 WAN 转发与双栈网桥隔离保持正常） |
| 03 | `SYS-03：组件管理中心` | 双重缺陷：① `internal/contract/base_boundary.go` 遗漏将纯只读干跑检查 `app_compose_validate` 列入放行白名单，导致返回 403 `optional_operation_disabled`；② `web/src/core/api.ts` 将所有 HTTP 403 统一译为「当前账号权限不足」，混淆 BASE-D08 基础版门禁与 RBAC 角色拒绝；③ 前端 `validateComposeYAML` 未传 `app_id` 且未解包 `report` 字段。 | 1. `internal/contract/base_boundary.go` 仅放行只读干跑 `app_compose_validate`（与既有 `app_deb_inspect`/`app_url_inspect` 一致），全部写操作门禁（`app_install`/`app_url_install`/`app_control` 等）严格保留；<br>2. `web/src/core/api.ts` 区分 `optional_operation_disabled` 与 RBAC 403 提示；<br>3. `internal/appplatform/compose.go` 增加 `docker compose`→`docker-compose` 兼容回退；`cmd/nexvia-ctl/main.go` 兼容空 `app_id` 并同步返回顶层 `admitted`/`resolved_sha256`/`violations`；前端补传 `app_id` 并解析 `report`。 | L4-Stage 定向复验 PASS（超管合法模板检查 200 通过、非法配置检出 4 项违规、只读账号仍返回 RBAC 403、BASE-D08 写门禁全项 403 拒绝） |
| 04 | `SYS-03：组件管理中心` | 此前为未测试状态（尚未选定最小测试 `.deb`）；核查发现 `cmd/nexvia-ctl/main.go` `app_url_install` 构造的 `AppManifest` 缺必填字段。 | 1. 补全 `app_url_install` 规范 `AppManifest` 字段；<br>2. 选定 Debian 13 官方最小无特权包 `tini_0.19.0-3+b8_amd64.deb`（SHA256 `a443b12107331f67836a64cb6efe1dd92d2765e15568eb4567dccb409a8cd2a0`），在正式门禁下实测在线/离线解析与 `strict_proxy` 死代理拒降级，并在独立 Debian 13 夹具实测错架构 `arm64` 拒绝、真实安装、幂等重装与干净卸载。 | L4-Stage 预检 + 独立 Debian 13 生命周期夹具 PASS（正式基础版写门禁保持关闭） |
| 05 | `SYS-03：组件管理中心` | 三重缺陷：① `app_compose_templates` 返回 JSON 对象映射而非数组，前端 `.find()` 失效；② 后端字段为 `template_yaml` 而前端读 `compose_yaml`；③ 模板含 `${VAR}` 占位符与伪造 `2222...`/`3333...` 摘要，在纯 YAML 模式下无法直接检查。 | 1. `internal/appplatform/compose.go` 完善 `PaoPaoDNS`（`sliamb/paopaodns:2025.03`，仅绑 `127.0.0.1:5353`）与 `Sub-Store`（`xream/sub-store:2.14.0`，仅绑 `127.0.0.1:3001`）纯 Compose YAML 模板及来源/版本/隔离元信息，新增有序切片函数 `BuiltinComposeTemplateList()`；<br>2. `cmd/nexvia-ctl/main.go` 返回模板数组；前端选择模板时回填 YAML、端口与双出站并展示来源与隔离说明。 | L4-Stage 定向复验 PASS（真实 `docker compose config --format json` 展开与安全策略检查双模板通过） |
| 06 | `SYS-03：组件管理中心` / `SYS-04：Docker 管理` | 原 Tab 1 将 Docker 状态卡片堆叠在应用目录上方。 | `web/src/core/SoftwareCenterPanel.vue` 将应用目录（工具栏+卡片网格）置于上方，在目录下方统一布置「已安装应用与公共能力状态」表格，集中展示 Docker 公共能力与已安装应用状态。 | L4-Stage 真实 Chromium 1440×960 及 1024×768 布局校验 PASS（`gridBottom=758 <= statusTop=774`，零严重控制台错误） |
| 07 | `NET-02：外网设置` / `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` | 后端仅接受 `netip.ParsePrefix`（强制含 `/`），未支持用户输入单个光猫管理 IP（如 `192.168.1.1`），也未检查与 LAN/WAN 网段冲突。 | 1. `internal/domain/network.go` 新增 `ResolveModemMgmt`：同时支持单个 IPv4 光猫地址（如 `192.168.1.1`，目标 `/24` 网段并在 WAN 承载口自动分配不冲突本地源地址 `.254/24`，若光猫为 `.254` 则用 `.253/24`）与显式 IPv4 CIDR（如 `192.168.1.2/24`），拒绝网络/广播地址、`/32`、IPv6、回环及与 LAN/WAN/多 WAN 冲突；<br>2. `internal/domain/static_route.go` 与 `internal/adapter/render.go` 接入 `ResolveModemMgmt`，在 `prerouting_divert` 显式放行光猫网段避免进 TUN；<br>3. `web/src/core/BaseRoutingPanel.vue` 补齐前后端一致校验与清晰字段提示。 | L4-Stage 实网数据面 PASS（`192.168.1.1` 提交成功、WAN 口分配 `192.168.1.254/24`、LAN 客户端实测 HTTP 访问模拟光猫 `192.168.1.1` 返回 `MODEM_MGMT_OK`、试生效与回退通过、WAN 侧管理端口 22/443 阻断） |

## 2. 开发预检制品与全量回归证据

本轮未构建正式测试 ISO，仅生成独立开发预检 DEB 用于隔离验证，原始证据保存在本机 `out/base09/test9-field-remediation/`：

| 制品 / 验证项 | 摘要 / 结果 |
|---|---|
| 全量 `go test -race -count=1 ./cmd/... ./internal/...` | **PASS**（20 个测试包全部通过、4 个入口包无测试文件，含 OpenAPI 146/146 双向零差集与 BASE-D08 正负向门禁；日志 `out/base09/test9-field-remediation/go-race-full.log`） |
| Web `npm run typecheck && npm run build` | **PASS**（`vue-tsc --noEmit` 零错误，Vite 1685 modules 构建成功，零外链 CDN） |
| 预检二进制 `nexvia-ctl` | SHA256 `a6014f18516e4bef7d2f6053c1c0a4b718afb3b9aaf4acb8be4de9b075f5b6b4` |
| 预检二进制 `nexvia-api` | SHA256 `9921abf4d32eef08fd951fa358bc6cc7725734b3a77c1f4c97ed42ec1120e4b0` |
| 预检二进制 `nexvia-rescue` | SHA256 `d392824d25eec0d0d398afe1176bf7c3cf3aa24ee339903a7cfe4d4a1f8b2bc4` |
| 终版开发预检 DEB `0.23.0-base09-test9-preflight-field2` | SHA256 `af6d9055667c8f1d2a0297ac14206747970507f333ee90792b3094f6c679fe78`（仅开发预检，无正式 ISO） |
| 独立 Debian 13.8 KVM 全链路 API/SSH/Docker/Compose/光猫实网回归 | `FIELD_VERIFY_API_PASS`（证据 `verify-api.log`、`verify-field-report.json`） |
| 独立 Debian 13 隔离 `.deb` 生命周期夹具（`tini_0.19.0-3+b8_amd64.deb`） | `FIELD04_ISOLATED_DEB_LIFECYCLE_PASS`（证据 `field04-deb-lifecycle.log`） |
| 真实无头 Chromium 浏览器回归（1440×960 & 1024×768） | `FIELD_VERIFY_BROWSER_PASS`，零 SEVERE 控制台错误（证据 `verify-browser.log` 及 5 张截图 `sys03_apps_1440.png`、`sys03_apps_1024.png`、`sys03_compose_paopaodns.png`、`sys04_docker.png`、`net02_modem.png`、`sys09_maint.png`） |
| 独立来宾终态与双轨保护复核 | 9 项服务（8 核心 + `docker`）`active`，独立来宾正常关机 `exit=0`、`oom=false`；固定 `nexvia-base09-test9-uefi-runtime`（Up 21h）与 `nexvia-base09-test8-uefi-runtime`（Up 4d）零干扰运行。 |

## 3. 下一统一候选准入评估与待用户确认边界

- **软件侧准入评估**：现场记录 01～07 全部取得真实隔离 Debian 13.8 闭环证据，全量 Go race、Web 构建、OpenAPI 双向零差集与 BASE-D08 门禁全部通过，具备纳入下一统一候选的软件准入条件。
- **未覆盖与保留边界**：
  1. 正在运行的固定 test9 双轨长稳（`BASE-09` 72h 最早 2027-01-02 满时长、`BASE-10` N3710 168h 最早 2027-01-06 满时长）继续独立运行并按原始证据单独裁决，本轮修复结果不计入 test9 时长；
  2. N3710 上游无 LAN IPv6-PD 前缀委派的环境限制与完整实机双栈转发验收缺口保留；
  3. BASE-D08 可选组件安装与写操作服务端门禁继续维持关闭（本轮仅放行只读干跑 `app_compose_validate`）；若用户希望在下一候选正式开放 Compose 部署或离线/在线 `.deb` 安装写操作，需由用户单独明示授权解除对应 BASE-D08 门禁；
  4. 下一统一候选锁定、构建新测试 ISO、N3710 升级/重装、合入 `dev` 及启动 `NexProxy` 下一阶段迁移实施，均待用户明确授权。

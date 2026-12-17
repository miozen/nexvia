# NexVia — 独立全系统交叉审查资料包（PRE-CODEX-03，2026-12-17）

> **审查目标**：供独立第三方 AI（Codex）基于最新洁净 `origin/dev` 开展全系统交叉审查
> **更新日期**：2026-12-17（覆盖 `APP-R01`/`R02`、`NP-00`～`05`、`INST-R`、`UPG-REV`、`OPS-REV`、`INT-REV` 与 `PRE-CODEX`）
> **依据契约**：[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](../IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02`/`ENG-D03`）、[DECISIONS.md](../DECISIONS.md)（`D97`～`D100`）
> **历史对照（原样保留）**：[PRE_INDEPENDENT_AUDIT_STATUS_2026_12_16.md](PRE_INDEPENDENT_AUDIT_STATUS_2026_12_16.md)
> **文档核查说明**：经核查本地 `D:\00_Inbox\` 与仓库 `docs/` 未包含独立文件 `NexVia-OPS-UPG-DECISIONS-2026-12-17.md`，本轮严格以用户指令中明确给出的决策与现行权威文档为依据并如实披露。

---

## 1. 本轮正式产品与工程决策（`DECISIONS.md` `D98`～`D100`）

1. **`D98`（单仓库模块化研发边界）**：NexVia 与 NexProxy 继续在 `miozen/nexvia` 单仓库维护（不新建独立仓，保留可拆仓边界）；原 `miozen/Omnia`（经 `NP-00` 快进对齐至 `origin/dev` `78ad0860bf6959a59dc4211dd4a5f732a0156388`）只读作为迁移参考。
2. **`D99`（NexProxy 及契约应用独立构建、发布与前端交付）**：独立 `nexproxy.deb` + `.github/workflows/nexproxy-release.yml` + 独立前端产物 `/usr/share/nexvia/apps/nexproxy/web/` + 受控路由 `/app-ui/nexproxy/`，升级应用与前端零核心修改/重编/重制 ISO。
3. **`D100`（四类独立更新体系与 NexVia 基础系统在线/离线升级安全契约）**：严格区分（1）NexVia 基础系统 DEB 升级（`SYS-06`）、（2）Debian 底层 APT/内核更新（`SYS-05`）、（3）NexProxy/独立应用升级（`SYS-03`）、（4）IP 地址库/规则集资源更新。核心系统升级**强制校验受信任官方 `minisign` 签名与 SHA256**，严禁使用普通未签名离线应用风险确认绕过核心签名校验。

---

## 2. 分阶段实施成果与真实成熟度重评（`ENG-D02`）

### 2.1 `UPG-REV`：NexVia 系统独立版本升级（`UPG-01`～`UPG-05`）

| 能力项 | 实际代码位置 | 真实成熟度 | 实测证据 |
|---|---|---|---|
| 核心产品升级引擎与 6 项安全拦截 | [product_upgrader.go](../../internal/upgrade/product_upgrader.go)、[product_upgrader_test.go](../../internal/upgrade/product_upgrader_test.go) | **`L4-Stage`** | Go `-race` + **`debian:trixie` 真实 `dpkg -i` 三版本跨版本 E2E**（`TestProductUpgraderRealDebianCrossVersionE2E`：`0.20.0-1` → 在线签名升级 `0.21.0-1` → 零联网离线签名升级 `0.22.0-1` → 真实回退 `0.21.0-1`，验证 `/etc/nexvia/router_config.json` 与 `/var/lib/nexvia/apps/nexproxy/` 100% 保留；负向拦截未签名核心包、损坏 SHA256、空间不足、`strict_proxy` 零降级、健康检查失败自动回退） |
| 独立系统发布 CI 流 | [.github/workflows/nexvia-system-release.yml](../../.github/workflows/nexvia-system-release.yml) | `L3` | `nexvia-v*` 独立构建 `nexvia-base_<ver>_amd64.deb` + `nexvia-release-index.json` + `.sha256` |
| `SYS-06` 在线/离线升级交互界面 | [SystemUpgradePanel.vue](../../web/src/core/SystemUpgradePanel.vue)、[SystemOpsPanel.vue](../../web/src/core/SystemOpsPanel.vue) | `L3`（已真实浏览器渲染验证） | `INT-01` 真实 Chromium 浏览器 1440×900 与 390×844 渲染通过，零控制台报错 |

### 2.2 `OPS-REV`：日常使用及运维能力核查矩阵（`OPS-02`～`OPS-09`）

| 编号 | 运维能力 | 优先级 | 核查与完善结论 | 当前成熟度 |
|---|---|---|---|---|
| `OPS-02` | 配置备份、校验及跨机网卡重绑恢复（D75 隔离） | P0 | 已具备 `internal/backup/backup.go`（`age` 加密、7 份轮换、排除 `/var/lib/nexvia/apps/`、`SYS-08` 前端交互） | `L3` |
| `OPS-03` | 120 秒试生效、独立看门狗、last-good 自动回退与本地救援 | P0 | 已具备 `internal/tx/tx.go` 与 `cmd/nexvia-rescue` | `L4-Stage` |
| `OPS-04` | 统一终端档案、固定 IP、终端组与限网/分流命中 | P1 | 已具备统一终端模型与权威模块联动 | `L3` |
| `OPS-05` | 网口管理与**六层结构化线路检测**（物理链路/地址/网关/IPv4/DNS/IPv6） | P1 | **本轮新增** `RunLayeredLineDiagnostics`（[diag_bundle.go](../../internal/ops/diag_bundle.go) + `/api/v1/ops/diagnostics/line-check` + `DIA-06` 界面），已真实浏览器实测返回全部 6 层 | `L3`（物理网卡 LED/驱动项待 `L5`） |
| `OPS-06` | 对象引用分析、后端删除保护与空组防全匹配 | P1 | 已具备对象引用检查与删除保护 | `L3` |
| `OPS-07` | **一键导出脱敏故障诊断包**（`.tar.gz`，强制正则脱敏凭据/密钥） | P1 | **本轮新增** `GenerateRedactedDiagBundle` + `RedactSensitiveText`（[diag_bundle.go](../../internal/ops/diag_bundle.go) + `/api/v1/ops/diagnostics/bundle`，`superadmin` 专属，不自动上传、不开启 SSH），单测验证 5 类密钥零泄漏 + 真实浏览器下载实测通过 | `L3` |
| `OPS-08` | 重启与关机维护（即时/计划任务、设备时区） | P2 | 复用既有 `SYS-10` 与电源控制接口，定时重启默认关闭 | `L3` |
| `OPS-09` | 局域网网络唤醒（WOL，不向 WAN 暴露） | P2 | 复用既有 `DIA-07` 与 `/api/v1/ops/diagnostics/wol` | `L3` |

### 2.3 `APP-R01`/`APP-R02` 与 `INT-01`：统一软件中心与应用平台

- **宿主机真实执行闭环（`GAP-APP-01` 已关闭，`L4-Stage` DEB）**：[host_driver.go](../../internal/appplatform/host_driver.go) 通过 `TestHostDriverRealDebianDEB`（真实 `debian:trixie` `dpkg -i` / `.env` / `age` 预备份 / 升级 / 回退 / `dpkg -r` 保留数据）。
- **软件中心前端与 `INT-01` 真实浏览器回归（`GAP-APP-02` 已关闭，`L3`）**：[SoftwareCenterPanel.vue](../../web/src/core/SoftwareCenterPanel.vue) 在真实 Chromium 浏览器（1440×900 / 390×844）实测发现并立即修复 3 项集成缺陷：`action: "import"` 字段名对齐、`ComposeTemplate` 对象转数组与 `template_yaml`/`default_env` 自动填充、`/app-ui/nexproxy/` `nexproxy.html` 回退，以及 `GET /api/v1/apps/publishers` 返回字段 `publishers` 映射修正。

### 2.4 `NP-00`～`NP-05`：NexProxy 完整业务迁移与独立交付

- 交付 [NEXPROXY_MIGRATION_MATRIX.md](../NEXPROXY_MIGRATION_MATRIX.md) 与 [NEXPROXY_DETAILED_DESIGN.md](../NEXPROXY_DETAILED_DESIGN.md)，补齐 [business_ext.go](../../internal/omnia/business_ext.go) 与 [OmniaWorkspace.vue](../../web/src/modules/omnia/OmniaWorkspace.vue) `PRO-01`～`PRO-10` 业务功能。
- 实测 [verify_np05_independent_upgrade.sh](../../packaging/deb/verify_np05_independent_upgrade.sh)（真实 `debian:trixie` 构建并升级 `1.0.0-1` ↔ `1.1.0-1`、替换旧 `nexvia-omnia`、前端即时切换、用户数据 100% 保留，**零核心修改/重编/重制 ISO**，`NP05_DEBIAN13_INDEPENDENT_UPGRADE_E2E_PASS`），并在真实浏览器验证 `/app-ui/nexproxy/` 零报错加载 `NexProxy 独立业务界面 (1.1.0-1)`。

### 2.5 `INST-R` / `INT-05`：整盘统计口径修正与 UEFI OVMF 实测

- [disk_storage.go](../../internal/adapter/disk_storage.go) 现已严格区分：`physical_bytes`、`filesystem_total_bytes`、`filesystem_used_bytes`、`filesystem_avail_bytes`、`filesystem_reserved_bytes`（ext4 root 保留块，解释此前 ~0.96 G 差额）、`efi_bytes`、`/proc/swaps` `swap_bytes`（不再误计入未分配空间）、`unallocated_bytes`、`filesystem_used_percent` 与 `physical_used_percent`，继续零重复计数 Docker Overlay / bind mount / tmpfs。
- 归档 RC1 ISO 已通过 UEFI OVMF（`-bios /usr/share/ovmf/OVMF.fd -nic none`）启动验证（`EVID_INST_01_UEFI_OVMF_VGA_BOOT_PASS`）。历史 RC1 制品（SHA256 `2a2eeafa...`）原样保留于 `D:\00_Inbox\`，未冒充包含本轮修复的新候选 ISO。

---

## 3. 诚实保留的剩余验证与待实机事项（严禁虚标）

| 编号 | 事项 | 当前真实状态 | 归属阶段 |
|---|---|---|---|
| `EVID-APP-01-DOCKERD` | 真实宿主机 `dockerd` 容器启动、并发拉取与双栈 Hairpin NAT 共存实测 | 尚缺嵌套 `dockerd` 运行态实测（Compose `.resolved.yml` 安全检查与 `--pull=never --no-build` 已通过 Go `-race`） | 带完整 `dockerd` 的 Debian 13 VM / `L5` |
| `EVID-NP-SINGBOX-L4` | 真实 `sing-box` 二进制 Plan A 双栈 TUN 转发与防回环实测 | 尚缺真实 `sing-box` 流量转发实测（不可用 DEB 升级测试替代） | Debian 13 双栈网络命名空间 / `L5` |
| `EVID-INST-RC2-FULL` | RC2 重建后零网线、WAN 热插拔、3 次冷重启、装应用峰值与旧 `nexvia-omnia` 从默认 ISO 仓退出 | 本轮遵授权未重建 RC2 ISO，历史 RC1 保持原样 | Codex 审查通过并获授权构建 RC2 后 |
| `L5-N3710-01/02` | N3710 物理机 U 盘安装、多网口/LED/PPPoE/双栈转发验收 | 未启动（禁止擅自擦盘 N3710 或操作 J4125） | 用户单独授权 `L5` 后 |
| `UI-MOBILE-DRAWER` | 390×844 移动端展开左侧导航时为内联展开而非浮层抽屉（折叠态零溢出） | 已知 P2 体验优化项，记录于 `INT-01` 浏览器实测 | 后续 UI 精修 |

---

## 4. 建议 Codex 重点审查区域

1. [product_upgrader.go](../../internal/upgrade/product_upgrader.go)：核心系统升级强制 `minisign` 校验（零未签名绕过）、`strict_proxy` 零降级、并发锁与自动回退逻辑；
2. [host_driver.go](../../internal/appplatform/host_driver.go)：任意动态 `app_id` 的 6 级信任边界、DEB 路径保护、Compose `.resolved.yml` 与 `--pull=never --no-build`；
3. [diag_bundle.go](../../internal/ops/diag_bundle.go)：诊断包命令边界、RBAC（`superadmin`）与敏感字段正则脱敏完备性；
4. [cmd/nexvia-api/main.go](../../cmd/nexvia-api/main.go)：`/app-ui/nexproxy/` 受控路由会话鉴权、路径穿越防护与 CSP/Origin 隔离；
5. [disk_storage.go](../../internal/adapter/disk_storage.go)：整盘物理容量、ext4 保留块、EFI、swap 与未分配空间统计口径；
6. [SoftwareCenterPanel.vue](../../web/src/core/SoftwareCenterPanel.vue)、[SystemUpgradePanel.vue](../../web/src/core/SystemUpgradePanel.vue) 与 [OmniaWorkspace.vue](../../web/src/modules/omnia/OmniaWorkspace.vue) 的权限边界与敏感字段掩码。

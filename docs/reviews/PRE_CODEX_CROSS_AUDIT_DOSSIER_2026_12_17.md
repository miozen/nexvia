# NexVia — 独立全系统交叉审查关口汇总资料（2026-12-17）

> **审查目标**：供独立第三方 AI（Codex）基于最新 `origin/dev` 开展全系统交叉审查
> **日期**：2026-12-17
> **依据契约**：[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](../IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02`/`ENG-D03`）、[DECISIONS.md](../DECISIONS.md)（`D97`、`D98`、`D99`）
> **历史对照（原样保留）**：[PRE_INDEPENDENT_AUDIT_STATUS_2026_12_16.md](PRE_INDEPENDENT_AUDIT_STATUS_2026_12_16.md)

---

## 1. 本轮已关闭的核心实现缺口与交付成果

| 编号 | 原缺陷/任务 | 本轮实际实现与代码位置 | 验证等级与真实证据 | 当前状态 |
|---|---|---|---|---|
| `GAP-APP-01` | `APP-R01`：任意动态 `app_id` 宿主机真实执行闭环 | 新增 [host_driver.go](../../internal/appplatform/host_driver.go)（真实 `dpkg -i`/`apt-get -f`/`dpkg -r`、`systemctl`、`docker compose config --format json` → `.resolved.yml` → `up -d --pull=never --no-build`、`.env` 持久化与重启生效、`age` 独立备份列出/恢复、版本回退、严格代理零降级、诚实 DEB 非沙箱声明），接入 `cmd/nexvia-ctl`、`cmd/nexvia-api`（6 个新路由）与 `api/openapi.yaml` | `L3` Go `-race`（`TestHostDriverDEBLifecycleUpgradeRollbackAndUninstall`、`TestHostDriverGenericComposeSecurityAndStrictProxy`）+ **`L4-Stage` 真实 `debian:trixie` 容器 `dpkg` 全周期 E2E**（`TestHostDriverRealDebianDEB`: 真实 `dpkg-deb` → `dpkg -i` v1.0.0-1 → `.env` 保存 → 升级 v1.1.0-1 + `age` 预备份 → 回退 v1.0.0-1 → `dpkg -r` 卸载保留数据，`PASS`） | **已关闭 (`L4-Stage`)** |
| `GAP-APP-02` | `APP-R02`：`SYS-03` 统一软件中心完整前后端交互 | 新增 [SoftwareCenterPanel.vue](../../web/src/core/SoftwareCenterPanel.vue)（应用目录与四维状态、在线应用仓签名同步与更新检测、离线 DEB/Bundle 上传与 6 级未签名风险确认弹窗、通用 Compose YAML 粘贴部署与预置模板、可信发布者公钥管理、持久化任务记录、独立备份与恢复、卸载默认保留数据选项），通过 `nexvia:apps-changed` 实时联动 `App.vue` 动态 `扩展服务` 菜单 | `vue-tsc --noEmit` PASS、`vite build`（1678 模块，零外部 CDN）PASS、OpenAPI 全量路由零差集 PASS | **已关闭 (`L3` 软件闭环，待实机/容器浏览器联合复核)** |
| `GAP-NP-01` | `NP-00`～`NP-05`：原 Omnia 基线核验、全量迁移矩阵、详细设计与 `NexProxy` 完整业务迁移 + 独立交付 | 1. `NP-00` 核验 `/home/miozen/projects/Omnia`（快进对齐 `origin/dev` `78ad0860bf6959a59dc4211dd4a5f732a0156388`，只读未改原仓）；<br>2. 交付 [NEXPROXY_MIGRATION_MATRIX.md](../NEXPROXY_MIGRATION_MATRIX.md) 与 [NEXPROXY_DETAILED_DESIGN.md](../NEXPROXY_DETAILED_DESIGN.md)；<br>3. 补齐 [business_ext.go](../../internal/omnia/business_ext.go) 与 [OmniaWorkspace.vue](../../web/src/modules/omnia/OmniaWorkspace.vue) `PRO-01`～`PRO-10` 全业务（订阅删除/策略/专用与 Profile DNS 选择、手工节点 CRUD 与 TCP 测速、候选配置生成与回退、规则集策略、Clash API 面板设置、多目标连通性探针、Telegram 通知与掩码）；<br>4. 建立独立前端构建入口（[vite.nexproxy.config.ts](../../web/vite.nexproxy.config.ts) → `/usr/share/nexvia/apps/nexproxy/web/` + 受控路由 `/app-ui/nexproxy/`）、独立打包脚本 [build_nexproxy_deb.sh](../../packaging/deb/build_nexproxy_deb.sh) 与 GitHub Actions 独立发布流 [nexproxy-release.yml](../../.github/workflows/nexproxy-release.yml) | Go `-race` PASS（`internal/omnia/...` + `cmd/nexvia-api`）+ 独立前端 `build:nexproxy`（1609 模块，零 CDN）PASS + **`L4-Stage` 真实 `debian:trixie` 双版本独立升级 E2E**（[verify_np05_independent_upgrade.sh](../../packaging/deb/verify_np05_independent_upgrade.sh)：独立构建 `1.0.0-1` 与 `1.1.0-1` → 替换旧 `nexvia-omnia` → 升级 `1.1.0-1` 前端即时生效且用户数据保留 → 回退 `1.0.0-1` → 卸载保留数据，**零 NexVia 核心修改/重编/重制 ISO**，`NP05_DEBIAN13_INDEPENDENT_UPGRADE_E2E_PASS`） | **已关闭 (`L4-Stage`，真实 `sing-box` Plan A 双栈转发与实机验收仍保留独立标注)** |
| `INST-R` 磁盘口径修正 | 整盘统计区分文件系统保留空间与未分配空间 | 修正 [disk_storage.go](../../internal/adapter/disk_storage.go) 与 [disk_storage_test.go](../../internal/adapter/disk_storage_test.go)：显式拆出 `filesystem_reserved_bytes`（`total - used - avail`，即 ext4 5% root 保留块，解释此前 `18.5G - 0.83G - 16.7G ≈ 0.96G` 差额）、`unallocated_bytes`（物理盘未分区/swap/EFI 空间）、`filesystem_used_percent` 与 `physical_used_percent`，继续零重复计数 Docker Overlay / bind mount / tmpfs | Go `-race` PASS（`internal/adapter`） | **已关闭 (`L3`)** |
| `EVID-INST-01`（UEFI OVMF） | UEFI OVMF 零联网启动验证 | 在 `nexvia-iso-qemu:trixie` KVM 中使用 `-bios /usr/share/ovmf/OVMF.fd -nic none` 启动归档候选 ISO `nexvia-0.20.0-rc1-debian13-amd64.iso`，实证 `BdsDxe: starting Boot0001 "UEFI QEMU DVD-ROM"` 与 `1440015` 字节（800×600 VGA）UEFI GRUB 帧缓冲输出 | `EVID_INST_01_UEFI_OVMF_VGA_BOOT_PASS` | **UEFI 引导已实证（零网线/3次冷重启与实机仍按原分级追踪）** |

---

## 2. 诚实保留的剩余验证与待实机事项（严禁虚标）

| 编号 | 事项 | 当前真实状态 | 说明 |
|---|---|---|---|
| `EVID-APP-01-DOCKERD` | 真实宿主机 `dockerd` + Compose 双栈 Hairpin 共存实测 | **待带完整 `dockerd` 的 Debian 13 虚拟机/物理机执行** | `HostDriver` Compose 安全检查与 `--pull=never --no-build` 已通过 Go `-race` 与真实 `debian:trixie` DEB E2E，但尚未在嵌套 `dockerd` 内启动真实容器验证 Hairpin 共存 |
| `EVID-NP-SINGBOX-L4` | 真实 `sing-box` 二进制 Plan A 双栈 TUN 转发实测 | **待带 `sing-box` 与双栈网络命名空间的 Debian 13 环境执行** | `O01`/`O03`/`O04` 已通过 `L4-Stage` 实测；真实 `sing-box` 流量转发需真实核心二进制与物理/VM 网络环境 |
| `EVID-INST-01/02-FULL` | RC2 重建后零网线、WAN 热插拔、3 次冷重启与装应用后磁盘峰值 | **未重建下一版 ISO（遵用户授权保留 RC1 历史制品）** | 历史 RC1 (`2a2eeafa...`) 保留于 `D:\00_Inbox\`，不冒充包含本轮修复的新候选 ISO |
| `L5-N3710-01/02` | N3710 物理机 U 盘擦盘安装、真实多网口/PPPoE/双栈转发验收 | **待用户单独授权（当前禁止擦盘 N3710、禁止操作 J4125）** | 必须物理机实测 |

---

## 3. 交叉审查建议重点

建议 Codex 独立交叉审查重点核查：
1. `internal/appplatform/host_driver.go` 的 6 级信任准入、DEB 路径保护、Compose `.resolved.yml` 防漂移与 `strict_proxy` 零降级边界；
2. `cmd/nexvia-api/main.go` `/app-ui/nexproxy/` 受控静态路由的会话鉴权、路径穿越防护与 CSP/Origin 隔离边界；
3. `packaging/deb/build_nexproxy_deb.sh` 与 `.github/workflows/nexproxy-release.yml` 的独立构建、旧包 `Replaces/Conflicts: nexvia-omnia` 与零核心修改升级契约；
4. `internal/adapter/disk_storage.go` 的整盘容量与 ext4 保留块统计口径；
5. `web/src/core/SoftwareCenterPanel.vue` 与 `web/src/modules/omnia/OmniaWorkspace.vue` 的权限控制（`superadmin`/`operator`/`readonly`）与敏感字段掩码保护。

# NexVia — HANDOFF

日期：2026-12-17
阶段：**已完成 `APP-R01`/`APP-R02`/`NP-00`～`NP-05`/`INST-R` 核心缺口整改与 `debian:trixie` 运行态验证，正式停在独立全系统交叉审查关口（供 Codex 审查）**；未启动 N3710 `L5`、未操作 J4125、未重建下一版候选 ISO、未合入 `main`、未修改原 `miozen/Omnia` 仓库。

## 本轮核心交付与关闭缺口

1. **正式决策固化（`DECISIONS.md` `D98` / `D99`）**：
   - `D98`：NexVia 与 NexProxy 继续在 `miozen/nexvia` 单仓库模块化研发（不新建独立仓，保留可拆仓边界）；原 `miozen/Omnia`（经 `NP-00` 快进对齐至 `origin/dev` `78ad0860bf6959a59dc4211dd4a5f732a0156388`）只读作为迁移基准。
   - `D99`：NexProxy 及符合 `APP-01` 契约的应用支持独立构建/发布 `nexproxy.deb`、独立 GitHub Actions 发布流（`.github/workflows/nexproxy-release.yml`）与独立业务前端产物（`/usr/share/nexvia/apps/nexproxy/web/` + 受控路由 `/app-ui/nexproxy/`），升级零核心修改/重编/重制 ISO。
2. **Track A — `APP-R01` & `APP-R02`（关闭 `GAP-APP-01` / `GAP-APP-02`）**：
   - 新增 `internal/appplatform/host_driver.go`（任意动态 `app_id` 真实 `dpkg`/`systemctl`/`docker compose --pull=never --no-build`、`.env` 持久化、独立 `age` 备份与恢复、版本回退、严格代理零降级、DEB 非沙箱声明），通过真实 `debian:trixie` 容器 `TestHostDriverRealDebianDEB` E2E。
   - 新增 `web/src/core/SoftwareCenterPanel.vue`，完成 `SYS-03` 统一软件中心（目录与四维状态、在线应用仓签名同步、离线上传与 6 级未签名风险确认、通用 Compose 粘贴部署与预置模板、可信发布者公钥、任务记录、备份恢复与动态 `扩展服务` 菜单联动）。
3. **Track B — `NP-00`～`NP-05`（关闭 `GAP-NP-01`）**：
   - 交付 [NEXPROXY_MIGRATION_MATRIX.md](NEXPROXY_MIGRATION_MATRIX.md) 与 [NEXPROXY_DETAILED_DESIGN.md](NEXPROXY_DETAILED_DESIGN.md)。
   - 补齐 `internal/omnia/business_ext.go` 与 `web/src/modules/omnia/OmniaWorkspace.vue` `PRO-01`～`PRO-10` 完整业务功能。
   - 建立独立前端构建（`npm --prefix web run build:nexproxy`）与独立打包脚本 `packaging/deb/build_nexproxy_deb.sh`，通过真实 `debian:trixie` 双版本（`1.0.0-1` ↔ `1.1.0-1`）升级、前端即时切换、数据保留、回退与旧 `nexvia-omnia` 替换 E2E（`NP05_DEBIAN13_INDEPENDENT_UPGRADE_E2E_PASS`）。
4. **Track C — `INST-R`**：
   - 修正 `internal/adapter/disk_storage.go`，显式拆出 `filesystem_reserved_bytes`（ext4 root 保留块，解释 ~0.96 G 差额）、`unallocated_bytes`、`filesystem_used_percent` 与 `physical_used_percent`。
   - 实证归档 RC1 ISO 的 UEFI OVMF（`-bios /usr/share/ovmf/OVMF.fd -nic none`）启动帧缓冲（`EVID_INST_01_UEFI_OVMF_VGA_BOOT_PASS`）。

## 停止点与审查入口

- 完整审查资料与剩余诚实待测项清单见 [PRE_CODEX_CROSS_AUDIT_DOSSIER_2026_12_17.md](reviews/PRE_CODEX_CROSS_AUDIT_DOSSIER_2026_12_17.md)。
- 历史 RC1 ISO 制品原样保留于 Windows `D:\00_Inbox\`，未覆盖。
- 当前停止，等待 Codex 执行独立全系统交叉审查。

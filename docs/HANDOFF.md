# Nexvia — HANDOFF

日期：2026-12-14
阶段：**已将 `PRF-05` 合入 `dev`（`576082b`），并在分支 `fix/prf-06-delivery` 完成 `PRF-06：DEB 与离线 ISO 交付闭环`（关闭 `I01`、`I02`、`I04`、`I05`），通过全量 Go `-race`（19/19 包）与洁净 `debian:trixie` 离线仓/升级零覆盖 E2E（`PRF06_DEBIAN13_DELIVERY_E2E: PASS`）。至此 Nexvia 基础系统全部 36/36 项独立审查缺陷均已完成 `L3 + L4-Stage` 整改；`O01–O04` 按 `D81` 保持在独立 `PRF-04` Omnia 轨道追踪；等待用户验收并授权合入 `dev` 后进入 `PRF-REV：整改验收与交叉回归`**。

## PRF-06 实际成果

1. **`I01`（离线本地仓、依赖闭包与 SHA256 清单校验）**：`packaging/deb/build_debs.sh`（`0.17.0-prf6`）在 `nexvia-base` `Depends:` 补齐 `traceroute`；`packaging/repo/build_local_repo.sh` 生成 `Release`（含 `SHA256` 索引）与 `repo-manifest.json` v2（含 `git_commit`、`sha256`、`dual_targets: ["N3710", "J4125"]`）；`internal/components/exec.go` 新增 `ResolveVerifiedLocalDeb` 强制校验 `.deb` SHA256（篡改即拒）。
2. **`I02`（强制 ISO 双引导注入回读与 `preseed` 逐步校验）**：`packaging/iso/build_iso_recipe.sh` 强制要求 UEFI `grub.cfg` 与 Legacy `txt.cfg` 双注入并在打包后回读验证；`packaging/iso/preseed-nexvia.cfg` 补齐 `traceroute` 并将 `late_command` 改为 `sh -ec` 逐步错误传递 + 单包断言 + `dpkg-query` 已配置核验。
3. **`I04`（首次引导模板分离与升级零覆盖）**：`nexvia-base` 将首启桥/DHCP 模板放至 `/usr/share/nexvia/bootstrap/`，`postinst` 仅首次安装（`$2` 为空且目标不存在）时拷贝，升级/重装绝不覆盖用户修改的 LAN/DHCP；移除关键 `systemctl` 命令的 `|| true` 吞错。
4. **`I05`（通用 `/` + `/var` 双挂载峰值存储门禁）**：`internal/components/exec.go` 新增 `CheckStorageHeadroom(rootFreeMiB, varFreeMiB, requiredPeakMiB)`，同时核算 `/` 与 `/var` 余量及 3× 解包/回退峰值，`cmd/nexvia-ctl/main.go` 传入真实 `RootFreeMiB` 与 `VarFreeMiB`。

## 诚实验证边界（ENG-D02）

- **已验证（`L3 + L4-Stage`）**：全量 Go `-race`（19/19 包，含 `TestI01ManifestSHA256AndI05DualMountStorageGuard`）、洁净 `debian:trixie` 实测 `nexvia-base_0.17.0-prf6_amd64.deb` 首次安装 `traceroute`+引导模板拷贝、修改 LAN 为 `10.88.88.1/24` 后 `dpkg -i` 升级零覆盖（`PRF06_DEBIAN13_DELIVERY_E2E: PASS`）。
- **未验证（明确待 `L4-Full` / 实机阶段）**：完整断网 QEMU/KVM UEFI+Legacy 双引导 ISO 装机、双盘人工选盘/取消、以及 PID 1 `systemd` 实机重启仍待标准 KVM 虚机与后续实体 ISO 授权窗口验证（本轮未制作正式发布 ISO、未切 `release/*` 分支）。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `576082b`（已含 `PRF-01`、`PRF-02`、`PRF-03`、`PRF-05`）；当前分支 `fix/prf-06-delivery`（已推送至远程，CI 状态见本轮汇报第五部分）。

## 下一步与准入结论

- **当前停止点**：等待用户验收 **`PRF-06：DEB 与离线 ISO 交付闭环`** 并授权合入 `dev`，随后可选择：
  1. 启动 **`PRF-REV：整改验收与交叉回归`**（在同一洁净 `dev` commit 上执行全量软件/OpenAPI/Debian 13 回归，形成基础系统验收基线评估报告）；或
  2. 同步规划独立专题 **`PRF-04：Omnia 完整业务迁移（独立轨道，`D81`）`**。

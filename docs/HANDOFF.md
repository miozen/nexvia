# Nexvia — HANDOFF

日期：2026-12-14
阶段：**`R1-A`～`R4` 均已合入 `dev`（`fc769d9`）；本轮在 `feature/r5-iso-delivery-prep` 完成 `R5：最终 DEB/ISO 交付与双机产品验收` 的离线交付准备阶段并通过洁净 Debian 13 离线交付 E2E，软件研发与离线打包交付链路已全部收口，进入 N3710 / J4125 物理机实机验收待授权阶段**。

## R5 离线交付准备实际成果与可核实证据

- **核心工程落地**：
  - `packaging/iso/preseed-nexvia.cfg`：修复 `SYS-07` 选盘保护（`partman/confirm boolean false`、`confirm_write_new_label boolean false`、强制人工选盘确认），修复 `D76`/`SYS-09`（移除 `ssh-server`，默认仅装 `standard`），补齐全部基础路由依赖并在 `late_command` 仅安装 `nexvia-base`、将离线本地仓同步落盘至 `/opt/nexvia-repo` 与 `/var/lib/nexvia/local-repo`。
  - `packaging/iso/build_iso_recipe.sh`：新增构建前安全门禁（阻断自动擦盘或默认 SSH 配置）与本地仓 `SHA256SUMS` 校验，自动向 UEFI GRUB（`/boot/grub/grub.cfg`）与 Legacy ISOLINUX（`/isolinux/txt.cfg`）注入 `Nexvia Debian 13 Offline Installer (Interactive Disk Selection)` 菜单项（`preseed/file=/cdrom/preseed.cfg`）。
  - `internal/packaging/preseed_test.go`：将 `SYS-07` 与 `D76`/`SYS-09` 及 preseed 引导注入纳入 Go `-race` 长期回归单测。
  - `packaging/iso/verify_r5_offline_delivery_e2e.sh`：洁净 Debian 13 离线本地仓交付与 J4125 16GB 空间核算 E2E 脚本。
  - `docs/DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md`：N3710（64GB 隔离实验）与 J4125（16GB 生产目标）双机离线 ISO 合成与分别实机验收操作手册。
- **实测验证证据**：
  - Go `-race` 测试（`internal/packaging`）：**PASS**（含 `TestPreseedAndISORecipeSecurityInvariants`）。
  - R5 双 DEB 与离线本地仓制品（`/tmp/nexvia-r5-repo`，未入库）：
    - `nexvia-base_0.12.0-r5_amd64.deb`（`9.2M`，SHA256 `8745f577398d326b225880076e357a8311ca328ee66622fcf83dca8ce0e96765`）
    - `nexvia-omnia_0.5.0-r5_amd64.deb`（`3.8M`，SHA256 `ec1b59892db6acc7e69d0bda72d8404fc8bfc92cef14b000f8885aa656a090dc`）
  - **洁净 Debian 13 离线交付 E2E**（`debian:trixie` + `--cap-add=NET_ADMIN`）：`packaging/iso/verify_r5_offline_delivery_e2e.sh` **PASS（`R5_CLEAN_DEBIAN13_OFFLINE_DELIVERY_E2E: PASS`）**——验证 `preseed` 安全红线、`SHA256SUMS`、`nexvia-base` 零可选组件安装、J4125 16GB 空间实测（`nexvia-base` + 离线本地仓共 **`57 MiB`**，留余量远超 1024 MiB 门槛）以及经 `SYS-03` 从 `/var/lib/nexvia/local-repo/` 离线安装 `nexvia-omnia`。
  - 文档校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。
- **尚未完成的范围（诚实声明）**：
  - 全部 89 项正式产品功能的物理机实机验收仍为 `待实机`；
  - 尚未在物理构建机注入官方 `debian-13-amd64.iso` 生成最终 `.iso` 文件，尚未擦盘 N3710，未触碰 J4125，未切出 `release/*` 分支。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `fc769d9`（已合入 `R1-A`～`R4`）；当前分支 `feature/r5-iso-delivery-prep`（提交与推送状态见本轮汇报第五部分）。

## 下一步与准入结论

- **物理机验收准入结论**：**READY FOR LAB WINDOW（N3710 隔离实机验收就绪）**。
- **唯一推荐下一步（待授权）**：将 `feature/r5-iso-delivery-prep` 合入 `dev` 并推送；随后在您指定并单独授权的维护窗口，按 `docs/DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md` 合成离线 ISO 并先在隔离 **N3710（64GB）** 开展正式产品实机验收，全部通过并归档证据后再安排 **J4125（16GB）** 分别验收与切出 `release/*` 分支。

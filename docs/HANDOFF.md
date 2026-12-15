# Nexvia — HANDOFF

日期：2026-12-15
阶段：**已完成 `UI-R4：全站一致性回归、中文离线测试 ISO 整合与 N3710 物理机验收准入`（`UI-R1A` + `D83` + `UI-R1B` + `UI-R2` + `UI-R3` + `UI-R4` 已全部快进合入 `dev` 并推送，GitHub Actions 双 CI 绿灯；新版简体中文离线测试 ISO `nexvia-base-0.19.0-uir4-debian13-amd64.iso` 已构建并通过隔离 KVM 复核）；当前停止等待用户在隔离 N3710 物理机开展 `L5` 实机验收**。

## 最新可获取测试制品（宿主机 `~/nexvia-iso-artifacts/`）

- **离线测试 ISO**：`~/nexvia-iso-artifacts/nexvia-base-0.19.0-uir4-debian13-amd64.iso`（844 MiB，UEFI + Legacy BIOS，简体中文安装器 + 中文本地可信控制台 + `UI-R1`～`UI-R4` 全套产品化界面，默认不装任何可选组件）
  - **SHA256**：`72b7488fb02350b5554d6370a67f31e454737d8c74a7ace276f5c542e1b622fb`
- **基础 DEB 包（可在已有 N3710 上直接离线升级）**：`~/nexvia-iso-artifacts/nexvia-base_0.19.0-uir4_amd64.deb`（12 MiB）
  - **SHA256**：`3b78a695af4662ede5ba139c22faea1138f6bf420af9382cffe805291aa2df65`
- **独立可选组件包（未验收 `PRF-04` 轨道，默认不安装）**：`~/nexvia-iso-artifacts/nexvia-omnia_0.5.0-r5_amd64.deb`
  - **SHA256**：`04613bd441705517d20691aba3cf13252f7a97031c30b8ea5841edb6f4b17e18`

## 本轮 `UI-R4` 完成摘要

1. **用户体验补充收口**：全站时间戳统一通过 [time.ts](../web/src/core/time.ts) 格式化为本地时间（零 `UTC` 标签与原始 Unix 时间戳）；`OverviewPanel.vue` 后台 5 秒自动刷新改为静默刷新并固定刷新按钮宽度，彻底消除按钮转动导致的横向位移抖动。
2. **分支整合与同 SHA 回归**：快进合并全部 `UI-R1`～`UI-R4` 提交至 `dev`，通过 Go `-race`（19/19）、前端零 CDN 零报错构建与文档/单测（10/10）。
3. **新版 ISO 构建与隔离 KVM 复核**：通过 UEFI/Legacy/preseed `zh_CN.UTF-8` 校验与 `verify_uir1a_kvm.py`（`N3710-D01`、`N3710-D02`、`N3710-D03`、连续 3 次 `N3710-D06` 冷启动 12.2s–13.7s 恢复全部 PASS）。

## 下一步停止点

- 由用户在隔离 **N3710 物理机** 刷入新版 ISO（或直接 `dpkg -i` 升级 `nexvia-base_0.19.0-uir4_amd64.deb`）开展 `L5` 实机验收并复核 `N3710-D01`～`D06`；或按独立轨道授权启动 **`PRF-04：Omnia 完整业务迁移（独立轨道，D81）`**。

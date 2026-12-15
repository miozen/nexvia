# Nexvia — HANDOFF

日期：2026-12-15
阶段：**已完成 `UI-IMPL-REV：产品界面实现一致性专项审查`（只读审查与整改规划，未改业务代码、未触碰 N3710/J4125、未重建 ISO）。完整差异矩阵、5 项 N3710 实机缺陷源码根因与 `UI-R1`～`UI-R4` 分批整改计划已归档于 [UI_IMPL_REV_AUDIT.md](reviews/UI_IMPL_REV_AUDIT.md)；当前停止，等待用户确认启动 `UI-R1：N3710 实机阻塞修复与全局外壳/概览/初始化产品化`**。

## 本轮 `UI-IMPL-REV` 核心发现

1. **四类系统性 UI 偏差（对比 `UI-P01`～`UI-P03` 全量原型）**：
   - 视觉外壳仍为深黑不可折叠侧栏（`#141820`），未落实已确认的浅色冷灰蓝专业风格（`#f3f6fa`/`#172b43`/`#2563eb`）与可折叠侧栏；
   - 系统概览 `OVW` 被错误拆分为 9 个子菜单且单卡互斥展示，违背 `D65`/`UI-D34` 单首页九区域 + 原创物理网口可视化规范；
   - 全站 15 个 Vue 文件共 182+ 处直接暴露内部工程代号（`OVW-01`～`SYS-11`、`D56/D79`、`D75`、`D82`、`Contract 1.0.0`、`nexvia-ctl`、`fwmark 0x10`、`last_good`）及已废止的 `J4125 16GB` 文案；侧栏违规展示 `EXT-04`/`EXT-05` 预留禁用项；
   - 业务页面极度扁平化（全站仅 2 个 `el-tabs`、1 个弹窗/抽屉、0 个图表/网口图，vs `UI-P03` 77 页/141 页签/滑出编辑抽屉），且部分已实现的后端接口（监控历史、异步抓包、通知测试、备份恢复、APT 更新）未在前端接齐操作入口。
2. **三项 N3710 实机运行缺陷源码根因**：
   - **`N3710-D01`（WAN 初始化未继承 & 重复选口）**：`nexvia-rescue` 未落盘引导端口状态，`handleInitStatus`/`InitWizard.vue` 未继承已绑定 LAN/WAN，`handleInitApply` 以空 `WANs` 提交 `BaseConfig` 覆写网络配置导致 WAN 丢失；
   - **`N3710-D02`（控制台管理地址不可修改）**：`cmd/nexvia-rescue/main.go:417` 硬编码 `"10.10.10.1/24"`，无法在控制台自定义管理网段及联动更新首启 DHCP 池；
   - **`N3710-D03`（`dnsdist` 首启异常）**：`packaging/deb/build_debs.sh:220-231` 未预置首启 `/etc/dnsdist/dnsdist.conf`（5354）与 `unbound`（5335），Debian 默认 `dnsdist` 与 `nexvia-dnsmasq` 发生 53 端口冲突。

## Git 与同步状态

- 当前分支：`feature/l4-full-offline-iso`（本次仅新增审查报告与更新计划/接力文档，未修改任何 Go/Vue/打包业务代码；提交推送及 CI 状态见汇报第五部分）。
- 持久化测试 ISO 保持原样于 `~/nexvia-iso-artifacts/nexvia-base-0.18.0-l4full-debian13-amd64.iso`（SHA256 `dba5e2d1...`）。

## 下一步停止点

- 等待用户确认 [UI_IMPL_REV_AUDIT.md](reviews/UI_IMPL_REV_AUDIT.md) 的审查结论与 `UI-R1`～`UI-R4` 整改计划，并授权启动 **`UI-R1：N3710 实机阻塞修复与全局外壳/概览/初始化产品化`**。

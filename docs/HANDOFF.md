# Nexvia — HANDOFF

日期：2026-12-15
阶段：**已完成 `UI-D41：系统概览页面产品化精修与全局视觉/图标/术语规范`**（分支 `feature/ui-ovw-polish-terminology`，仅精修系统概览、组件自定义显示名称与公共组件/术语规范，未提前重构其他业务页面、未重建 ISO、未擦除物理机）。

## 本轮 `UI-D41` 完成摘要

1. **全局术语与图标规范**：
   - 新增 [UI_TERMINOLOGY.md](UI_TERMINOLOGY.md)，同步更新 [UI_SPECIFICATION.md](UI_SPECIFICATION.md)（§110）与 [DECISIONS.md](DECISIONS.md)（`UI-D41`）。
   - 新增公共组件 [JumpLink.vue](../web/src/core/JumpLink.vue)（方案 B：14px 线性 `chevron-right`、4px 间距、低饱和度蓝 `#3b6fb6` 及悬停反馈；外部入口独立外链图标）与 [StatusBadge.vue](../web/src/core/StatusBadge.vue)（全中文状态文字 + 统一语义色 + 12px 线性 SVG 图标）。
2. **组件默认名简化与自定义显示名称**：
   - [manager.go](../internal/components/manager.go) 与 [exec.go](../internal/components/exec.go)：默认名称简化为 `代理服务`、`自建 DNS`、`Sub-Store`、`cloudflared`、`DDNS`、`Docker`；支持持久化 `display_name` 自定义显示名称并全局生效，绝不改变内部 `id`（含新增单测 `TestCustomDisplayNamePreservesInternalID`）；[ComponentsExtPanel.vue](../web/src/core/ComponentsExtPanel.vue) 增加「自定义名称」抽屉。
3. **系统概览九区域精修（[OverviewPanel.vue](../web/src/core/OverviewPanel.vue)）**：
   - 右上角仅保留「刷新」按钮，移除最近采样时间、暂停及 5 秒刷新开关，后台保持 5 秒静默自动刷新；
   - 系统资源中「根分区」改为「硬盘」，内存与硬盘容量统一按真实统计口径以 `G` 显示；
   - 可选组件列表移除「开源许可」与「本地隔离端点」，保留简洁四列（组件名称 / 安装状态 / 运行状态 / 管理），全部状态中文化并统一使用 `JumpLink` 与 `StatusBadge`。

## 下一步停止点

- 等待用户验收本轮系统概览精修与完整页面截图，确认后可合入 `dev` 并按需同步至已有 N3710（DEB 升级）或进入后续阶段。

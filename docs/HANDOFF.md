# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成 Track A（`APP-00`～`APP-06`，`d475f3f`）与 Track D `UI-REFINE` 核心产品化精修（分支 `feature/ui-refine` 已合入 `dev`）**（未重建 ISO、未擦除 N3710 或操作 J4125、未合入 `main`）。

## 本轮 Track D（`UI-REFINE`）完成摘要

1. **系统盘整体真实容量统计（`D92`）**：
   - 新增 [disk_storage.go](../internal/adapter/disk_storage.go) 与 [disk_storage_test.go](../internal/adapter/disk_storage_test.go)：解析 `/proc/self/mountinfo` + `statfs` + `/sys/block/<disk>/size`，按 `(major:minor)` 去重 bind mount、排除 `overlay`/`tmpfs` 等虚拟挂载、分离物理系统盘与其他物理盘（`other_disks`），并接入 `HostResources` 与 `HardwareInfo`。
   - 更新 [OverviewPanel.vue](../web/src/core/OverviewPanel.vue)、[MonitoringPanel.vue](../web/src/core/MonitoringPanel.vue) 与 [SystemCorePanel.vue](../web/src/core/SystemCorePanel.vue) 展示真实整盘「硬盘」已用/总计/剩余与物理容量/未分配空间。
2. **品牌统一与 OBJ-08 术语精修（`D93` / `D92`）**：
   - 更新 [index.html](../web/index.html) 与 [App.vue](../web/src/App.vue) 统一采用 **`NexVia`** 与 **`NexProxy`** 产品显示名。
   - 更新 [IPListManager.vue](../web/src/core/IPListManager.vue) 落地全部 9 组确认简明术语（`地址类型`、`主下载源`、`下载地址`、`下载方式`、`直连`、`代理`、`备用下载源`、`备用源 N`、`测试下载`），零放松完整 URL 与严格出站底层约束。

## 下一步推进计划（已获连续研发授权）

- 推进 **Track B（`NexProxy` 独立代理应用：`D3` 前置统一标识与 `PRF-04` 详细业务设计/迁移）** 与 **Track C（`INST-01`～`05` ISO 引导品牌、中文安装向导、本地控制台与隔离 KVM `L4-Full` 离线验收）**。

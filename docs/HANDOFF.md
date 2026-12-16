# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成 Track A `APP-02`（`3c2cdbd`）、`APP-03`（`420333d`）、`APP-04`（`e6d8456`）与 `APP-05：服务入口、权限、出站及系统能力联动` 软件闭环（`L3`，分支 `feature/app-05-entries` 已合入 `dev`）**（未重建 ISO、未擦除 N3710 或操作 J4125、未合入 `main`）。

## 本轮 `APP-05` 完成摘要

1. **动态服务入口、受控 DNS 能力目录与来源隔离检验**：
   - 新增 [entries.go](../internal/appplatform/entries.go) 与 [entries_test.go](../internal/appplatform/entries_test.go)：实现 `BuildServiceEntries`（固定 `proxy` 槽位给 `NexProxy` + 动态 `extensions` 槽位仅显示已安装且声明管理入口的应用 + 受控 `cap.dns.provider` 健康端点目录及底座 DNS 自动回退策略）、`ValidateIndependentWebEntry`（硬拒第三方 `independent_webui` 挂载至核心管理同源路径或暴露 WAN）、以及 `InstallAppRecord` / `UninstallAppRecord`（卸载即刻撤销动态入口且默认保留数据）。
   - 接入 `GET /api/v1/apps/entries`、`POST /api/v1/apps/register` 与 `POST /api/v1/apps/unregister`（总路由 106 条零差集）。
2. **前端「应用服务」导航升级与通用动态应用面板**：
   - 更新 [nav.ts](../web/src/core/nav.ts) 与 [App.vue](../web/src/App.vue)：将侧栏「可选业务」正式升级为「应用服务」，`扩展服务` 从 `/api/v1/apps/entries` 动态加载（未安装普通应用不再长期占位）。
   - 新增 [DynamicAppPanel.vue](../web/src/core/DynamicAppPanel.vue)：同时支持 `standard_schema`（NexVia 统一声明式表单）与 `independent_webui`（分离管理 URL 与业务服务端点，明确提示独立端口≠Cookie 隔离与独立认证/禁 WAN 暴露）。
3. **验证**：20/20 Go `-race` 全绿、106 路由 OpenAPI 零差集、`vue-tsc --noEmit` + `vite build`（1675 模块）零 CDN、`check_docs.py` 全绿。

## 下一步推进计划（已获连续研发授权）

- 立即基于最新 `dev` 推进 Track A 收官阶段 **`APP-06：示例自研应用零核心修改接入及集成验收`**（基于已编译的洁净 `nexvia-ctl` / `nexvia-api` / `web/dist` 二进制与静态产物，**零核心代码修改、零重编译、零重制 ISO**，用真实隔离守护进程 + 真实浏览器端到端实测不在内置名单中的自研应用 `sample-netprobe` 关闭 `APP-AT-01`～`APP-AT-10` 并归档验收报告）。

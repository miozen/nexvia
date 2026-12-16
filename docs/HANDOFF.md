# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成 Track A `APP-02`（`3c2cdbd`）、`APP-03`（`420333d`）与 `APP-04：在线、离线安装及更新` 软件闭环（`L3`，分支 `feature/app-04-delivery` 已合入 `dev`）**（未重建 ISO、未擦除 N3710 或操作 J4125、未合入 `main`）。

## 本轮 `APP-04` 完成摘要

1. **真实 Ed25519 `minisign` 加密验签与在线仓同步**：
   - 新增 [minisign.go](../internal/appplatform/minisign.go)：实现标准 4 行 `minisign`（`RW` 公钥 + `Ed` 载荷签名 + 全局可信注释签名）纯 Go 校验与密钥生成/签发工具。
   - 新增 [delivery.go](../internal/appplatform/delivery.go)：`FetchOnlineRepoIndex` 复用独立出站客户端拉取签名在线仓索引，校验非撤销可信公钥及 `minisign` 签名，支持 `strict_proxy` 异常 fail-closed 零直连泄露。
2. **离线包完整性、Compose 镜像闭环与未签名自主安装**：
   - `InspectOfflineBundle` 安全解压 `.nexvia-app.tar.gz`（拒绝路径穿越与符号链接）、逐文件校验 64 位 SHA256、强制校验 Compose 离线包必须包含 `images/*.tar`（单 YAML 硬拒 `ERR_OFFLINE_IMAGE_MISSING`），并完整落盘六级信任决策（支持未签名离线包经管理员风险确认后自主安装，同时硬拒篡改摘要）。
3. **原子升级、失败自动回滚与不可逆迁移前备份门禁**：
   - `ExecuteAtomicUpgrade` 执行防降级检查（支持显式授权回滚）、不可逆迁移前强制 `age` 备份与确认门禁（`ERR_MIGRATION_BACKUP_REQUIRED`），健康检查失败时自动回退上一版本。
4. **API/OpenAPI 与全量验证**：
   - 新增 `POST /api/v1/apps/repo/sync` 与 `POST /api/v1/apps/offline/inspect`（总路由 103 条零差集），`golang:1.26-bookworm` 20/20 Go 包 `-race -count=1` 全绿。

## 下一步推进计划（已获连续研发授权）

- 立即基于最新 `dev` 切出 `feature/app-05-entries` 推进 **`APP-05：服务入口、权限、出站及系统能力联动`**（将侧栏「可选业务」升级为「应用服务」：固定 `代理服务` + 动态 `扩展服务`、实现 `/api/v1/apps/entries` 动态入口注册/撤销与受控 DNS 端点目录 `cap.dns.provider`、独立来源访问提示与三视口浏览器验证），随后完成 `APP-06` 示例自研应用零核心修改端到端验收。

# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成 `APP-01-R` 5 项复审修订并合入 `dev`（`0e0aee2`），并完成 Track A `APP-02：软件中心与通用组件生命周期` 软件闭环（`L3`，分支 `feature/app-02-lifecycle` 即将合入 `dev`）**（未重建 ISO、未擦除 N3710 或操作 J4125、未合入 `main`）。

## 本轮完成摘要

1. **契约细节修订与设计分支合入 `dev`**：
   - 完成 5 项复审细节补齐（独立端口≠Cookie 隔离、`NexProxy` 真实身份与受控开发测试授权边界、Compose 镜像 Digest 一致性与禁止 `:latest`/启动期绕过出站、正式 Schema 与合法 64 位 SHA256 样本、标准包与通用 Compose 双接入模式），推送 `feature/app-platform-design`（`7028d52`）并 `--no-ff` 合入 `dev`（`0e0aee2`）。
2. **`APP-02：软件中心与通用组件生命周期` 实施与验收（`L3`）**：
   - 新增正式 JSON Schema [app-manifest.schema.json](../schemas/app-manifest.schema.json)。
   - 新增 `internal/appplatform` 包（`manifest.go`、`trust.go`、`deb_guard.go`、`lifecycle.go`、`backup.go`、`appplatform_test.go`）：
     - 完整机器校验器（支持 `deb` Debian Policy §5.6.12 与 `semver` 2.0.0 版本比较、`nexvia_compat` 兼容范围检查、通用 Compose 自动生成内部管理记录）；
     - 六级安装信任分类、`TrustStore` 公钥导入/撤销、`app_id` 防冒用绑定、防降级与授权回滚、`cap.proxy.level2_handoff` 真实身份与独立开发测试授权隔离；
     - DEB 准入检查（Control 字段强绑定、受保护核心路径硬拒绝、维护脚本高权限非沙箱诚实警告）；
     - 四维生命周期状态、按 `app_id` 并发互斥锁、启动期断电/崩溃孤儿任务自动收敛为 `INTERRUPTED`、人工停用持久化、可配置空间余量策略（移除固定 `1024 MiB` 硬限制）；
     - 独立应用级 `age` 认证加密备份恢复，并泛化 `internal/backup/backup.go` D75 规则排除全部 `var/lib/nexvia/apps/` 与 `etc/nexvia/apps/`。
   - 接入 `cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go` 与 `api/openapi.yaml` 新增 7 个 `/api/v1/apps/*` 端点（保留全部既有 `/api/v1/components/*` 零回归），`golang:1.26-bookworm` 全量 20/20 Go 包 `-race -count=1`（含 99 路由 OpenAPI 零差集）全绿。

## 下一步推进计划（已获连续研发授权）

1. **Track A 下一阶段**：基于最新 `dev` 切出 `feature/app-03-compose`，**先执行 `APP-03` 前置门禁——Docker 独立出站与并发混合直连/代理拉取可行性实测**，通过后再实施通用 Compose 最终展开配置安全校验、`.resolved.yml` 与镜像 Digest 锁定及 `PaoPaoDNS`/`Sub-Store` 模板。
2. **可并行轨道**：Track B（`NexProxy` 前置 `D3` 标识统一与 `PRF-04` 业务设计）、Track C（`INST-01`～`05`）、Track D（`UI-REFINE` 整盘真实容量统计与逐页精修）。

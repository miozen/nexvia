# Nexvia — CURRENT_PLAN

版本：2026-12-13，**全部研发阶段（G1～G5 PoC、M0 工程蓝图、M1～M5 基础系统、OM-1～OM-5 Omnia 独立代理组件）均已合入 `dev` 并通过全栈集成回归**。

## 已完成全量研发里程碑（均已合入 `dev`）

- [x] **G1～G5 PoC 验证**（`27e164b`）：WSL2（`W`）与 N3710 Debian 13.8（`V/H`）全量前置验证收口。
- [x] **M0：工程蓝图最终收敛（`IMPLEMENTATION-REV` v2.0）**（`405b829`）：91 功能实施追溯矩阵、公共集成契约与 OM 并行开发规划。
- [x] **M1：基础网络控制面与公共集成契约 v1.0.0 冻结**（`1636fbd`）：`internal/{contract,domain,store,ipc,tx,adapter}`、`cmd/{nexvia-ctl,nexvia-rescue}`。
- [x] **M2：平台 Web 网关、OpenAPI 3.1 与 Vue 3 离线零 CDN SPA**（`69999ff`）：`internal/auth`、`api/openapi.yaml`、`cmd/nexvia-api`、`web/`。
- [x] **M3：可选组件管理中心、扩展服务与监控/诊断/日志运维** + **OM-1：Omnia 独立代理组件 Go 核心守护进程与 `sing-box` 生命周期底座**（`ed943f7`）。
- [x] **M4：系统升级回退、`age` 加密备份/恶意归档防护/跨机恢复与离线控制台救援** + **OM-2：Omnia Go 原生订阅转换引擎（`convert/`）与节点管理重写**（`32c5eba`）。
- [x] **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收** + **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）**（`52566b6`）。
- [x] **OM-4：Omnia Vue 3 前端重构与 Nexvia 统一导航集成** + **OM-5：Omnia 独立 DEB 打包、本地仓入仓与全量集成回归验收**（`5a571fc`）：无缓存 17 个 Go 包 `-race` 全绿、Vue 3 离线零 CDN SPA 全绿、离线 DEB 本地仓 E2E 全绿（`nexvia-base_0.5.0_amd64.deb` 5.6M + `nexvia-omnia_0.3.0_amd64.deb` 2.9M）、文档三模式与 10 项单元测试全绿。

## 精确下一步（等待用户明确授权，不自动操作生产或实机装机）

1. **发布候选冻结（可选）**：切出 `release/v1.0.0-rc1` 分支并归档完整离线 DEB/本地仓/校验清单；
2. **N3710 隔离实机装机与双机交付验收（可选）**：在用户提供官方 Debian 13 基础 ISO 镜像并明确授权后，执行定制 ISO 合成、N3710 隔离实机装机及后续 J4125 生产切换前验收。

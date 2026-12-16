# NexVia — HANDOFF

日期：2026-12-16
阶段：**Track A（`APP-00`～`APP-06`）已全部完成 `L3` 软件与双视口真实浏览器端到端验收并合入 `dev`**（验收报告归档于 [APP_06_ACCEPTANCE_REPORT.md](reviews/APP_06_ACCEPTANCE_REPORT.md)；未重建 ISO、未擦除 N3710 或操作 J4125、未合入 `main`）。

## Track A（`APP-00`～`APP-06`）全序列收口摘要

- `APP-00` / `APP-01-R`（`0e0aee2`）：应用扩展架构、能力对照矩阵、`NexVia`/`NexProxy` 品牌统一、离线未签名自主安装、`D1`～`D3`、`R01`～`R07` 与 5 项复审细节全部落盘。
- `APP-02`（`3c2cdbd`）：正式 JSON Schema、`internal/appplatform` 校验/六级信任/DEB 准入/四态生命周期与断电恢复/独立 `age` 应用备份。
- `APP-03`（`420333d`）：通过 `R05` 旁路 OCI 并发混合直连/严格代理拉取前置门禁、实现 `R04` 最终展开配置安全校验与 `.resolved.yml` 防漂移锁定及 `PaoPaoDNS`/`Sub-Store` 模板。
- `APP-04`（`e6d8456`）：实现纯 Go Ed25519 `minisign` 验签、签名在线仓同步、离线含镜像 Compose 包校验与原子升级自动回滚。
- `APP-05`（`82c98f4`）：侧栏「应用服务」（固定 `代理服务` + 动态 `扩展服务`）、`/api/v1/apps/entries` 动态注册撤销、受控 `cap.dns.provider` 目录与 `DynamicAppPanel.vue`。
- `APP-06`（本轮合入 `dev`）：实测关闭 `APP-AT-01`～`APP-AT-10` 全部 10 项标准，同步修复实测发现的 `TrustEvalInput` 蛇形 JSON 标签遗漏并完成双视口（`1440×900` / `390×844`）真实浏览器验收。

## 下一步推进计划（已获连续研发授权）

Track A 已完整收口，后续按授权依次/并行推进剩余三条独立轨道：
1. **Track D（`UI-REFINE` 产品化精修）**：系统盘整体真实容量统计（不重复计数 Overlay/bind mount/tmpfs）、`NexVia`/`NexProxy` 品牌落地与逐页专业术语/文案精修；
2. **Track B（`NexProxy` 独立代理应用）**：前置 `D3` 统一内部标识与旧 `omnia` 无损兼容迁移设计，以及 `PRF-04`（`O01`–`O04`）完整业务迁移；
3. **Track C（`INST-01`～`05` 安装与交付专项）**：`NexVia` ISO 引导品牌、中文离线安装向导、本地控制台与配置继承、隔离虚拟机 `L4-Full` 离线安装验收，形成 N3710 正式物理机验收候选版本。

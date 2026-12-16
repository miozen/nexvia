# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成 `APP-01-R：应用接入契约复审与设计收口`**（独立设计分支 `feature/app-platform-design`，基于 `dev` `391c01b`；设计分支尚未合入 `dev`，未编写 `APP-02` 业务代码、未实际修改运行包名/服务/目录/Socket、未重建 ISO、未擦除 N3710 或操作 J4125）。

## 本轮 `APP-01-R` 完成摘要

1. **品牌与离线自主安装决策落盘（`D93` / `D94`）**：
   - 统一正式品牌大小写为 **`NexVia`**（基础软路由系统）与 **`NexProxy`**（原 Omnia 独立代理应用），保留原仓库与历史提交不做全仓机械替换。
   - 确立**离线未签名/未受信包自主安装策略**与**六级信任分类**，明示风险确认与审计要求，且严格区分“来源风险确认”与“完整性硬拒绝 / 敏感系统能力独立授权”。
2. **三项技术决策收敛（`D1` / `D2` / `D3` → `D95`）**：
   - **`D1`**：应用仓/清单推荐 `minisign`，Debian APT 保持既有签名，SHA256 仅证完整性，补齐公钥导入/轮换/撤销与离线验签；
   - **`D2`**：独立 Web 应用采用**独立浏览器来源（Origin）优先**，默认不挂载核心后台同源路径，明示独立端口≠统一鉴权；
   - **`D3`**：规划 `NexProxy` 统一正式内部标识（`app_id=nexproxy`、DEB `nexproxy`、`nexproxy.service`、`/var/lib/nexvia/apps/nexproxy`、`/etc/nexvia/apps/nexproxy`、`/run/nexvia/nexproxy.sock`）及从旧 `omnia`/`nexvia-omnia` 的无损兼容迁移与回退方案。
3. **七项审查整改与分阶段门禁闭环（`R01`～`R07` → `D96`）**：
   - 直接修订 [APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)、[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)（含 4 类完整 `app-manifest.json` 示例）与 [APP_IMPLEMENTATION_PLAN.md](APP_IMPLEMENTATION_PLAN.md)（含 `APP-02`～`APP-06` 分阶段安全门禁、`APP-03` Docker 独立出站前置门禁与 `R01`～`R07` 整改追踪表），并同步 [DECISIONS.md](DECISIONS.md)、[PRODUCT_REQUIREMENTS.md](PRODUCT_REQUIREMENTS.md)、[ARCHITECTURE.md](ARCHITECTURE.md)、[UI_SPECIFICATION.md](UI_SPECIFICATION.md)、[FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md) 与 [CURRENT_PLAN.md](CURRENT_PLAN.md)。

## 契约冻结评估与下一步停止点

- **契约冻结评估**：`APP-01-R` 设计基线已完整收敛，无未决 P0 架构冲突，**已具备契约冻结与启动 `APP-02：软件中心与通用组件生命周期` 的设计准入条件**。
- **停止等待用户审阅与授权**：
  1. 审阅本轮修订后的三份专项文档并确认冻结 `APP-01-R` 契约；
  2. 授权将 `feature/app-platform-design` 合入 `dev`；
  3. 明确下一阶段授权启动的轨道（如 **`APP-02：软件中心与通用组件生命周期`**，或并行启动 **`NexProxy`** / **`INST`** / **`UI-REFINE`** 轨道）。

# Nexvia — HANDOFF

日期：2026-12-14
阶段：**已完成 `PRF-REV：整改验收与交叉回归`（锁定洁净 `dev` 提交 `41100f12093176b62a446d9d49e9ccb2efeca201`）。Nexvia 基础系统全部 36/36 项独立审查缺陷在同一套编译产物（`nexvia-base_0.17.0-prf6_amd64.deb` `49b016b7...`）上一次性通过全部软件、契约与四套洁净 `debian:trixie` E2E 交叉回归，零回归；完整同 SHA 评估见 [PRF_REV_CROSS_REGRESSION_REPORT.md](reviews/PRF_REV_CROSS_REGRESSION_REPORT.md)。`O01–O04` 按 `D81` 保持在独立 `PRF-04` Omnia 轨道追踪；当前停止等待用户授权下一步**。

## `PRF-REV` 同 SHA 交叉回归摘要（`dev` `41100f1`）

1. **门禁与文档**：`I03_GATE_ASSERTION_SELF_TEST: PASS`；`check_docs.py --mode all` PASS（`required=30, links=158`）；Python unittest 10/10 OK。
2. **前端与安全**：`npm audit --audit-level=moderate` **0 vulnerabilities**（`A09` 关闭）；`vue-tsc` + `vite build` 通过（`1644 modules`），零外部 CDN。
3. **后端与契约**：`golang:1.26-bookworm` 下 `go test -race -count=1 -p 4 ./internal/... ./cmd/...` **19/19 包 PASS**，含 `TestV05OpenAPIRouteZeroDiff`（82 条路由双向零差集）。
4. **同包四套洁净 `debian:trixie` E2E 全绿**：基于同一 `nexvia-base_0.17.0-prf6_amd64.deb`（SHA256 `49b016b7a6e49df0b9f0b5666952c6f02ce6079573dfc9a7cd19955a5441a969`）：
   - `PRF01_DEBIAN13_REAL_DEB_E2E: PASS`
   - `PRF02_DEBIAN13_REAL_DEB_E2E: PASS`
   - `PRF03_DEBIAN13_REAL_DEB_E2E: PASS`
   - `PRF06_DEBIAN13_DELIVERY_E2E: PASS`

## 诚实验证边界（`ENG-D02` + `D81`）

- **已验证（`L3 + L4-Stage`）**：Nexvia 基础系统 36/36 缺陷在同 SHA `41100f1` 下实现代码、OpenAPI 契约、前端安全与四套洁净 Debian 13 真 DEB/内核 E2E 零回归。
- **未验证（不越级宣称）**：
  1. **`L4-Full`**：断网 QEMU/KVM 标准 Debian 13 虚拟机（PID 1 `systemd`、UEFI+Legacy 双引导 ISO 装机、双盘人工选盘/取消、真实多网口客户端转发与 Playwright 桌面+390px 浏览器 E2E）；
  2. **`PRF-04`（Omnia 独立轨道，`D81`）**：`O01–O04` 仍为 `OPEN`，不阻塞基础系统验证，完整产品发布前仍须完成独立验收及集成验收；
  3. **`L5 / L6`**：N3710 隔离实机验收与 J4125 独立生产验收（须单独授权）。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 当前分支：`dev`（本轮 `PRF-REV` 报告与接力文档提交并推送至 `origin/dev`，CI 验证状态见本轮汇报第五部分）。
- 未制作正式发布 ISO，未创建 `release/*` 分支，未触碰 N3710 / J4125 或原 Omnia 仓库。

## 下一步与待授权选项

- **当前停止点**：等待用户审阅 [PRF_REV_CROSS_REGRESSION_REPORT.md](reviews/PRF_REV_CROSS_REGRESSION_REPORT.md) 并决定下一步授权：
  1. 授权进入 **`L4-Full` 标准 Debian 13 QEMU/KVM 离线 ISO 全链路验收**；或
  2. 授权启动独立专题 **`PRF-04：Omnia 完整业务迁移（独立轨道，D81）`**。

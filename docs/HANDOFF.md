# NexVia — HANDOFF

日期：2026-12-17
当前阶段：**`AUD-R00：审查基线及验收治理` 已完成收口，停在 `AUD-R00` 关口等待用户审阅、裁决待决架构项并授权进入 `AUD-R01：安全信任与权限整改`**。

## 1. 基线与独立审查状态

- **原始独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`（`origin/dev` 干净一致，无其他执行端新增提交）。
- **原始审查报告（原样归档，未改动）**：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)（SHA256 `bf732f3d26c38f500fbf0c59aeb607c62e4961cb7fc323c3d2f619d1`）。
- **原始裁决**：P0 1、P1 13、P2 4、P3 0；独立证据缺口 4；待核实风险 2；源码与跨模块集成 **FAIL**；进入整改阶段 **PASS**；新版 ISO 与物理机发布准入 **FAIL**。
- **统一整改追踪与现场故障方案**：[AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md)（含 `AUD-R00`～`AUD-R07` 阶段计划、18 项问题追踪矩阵、重新打开的历史任务表、`AUD-FIELD-001` N3710 只读取证命令、四项架构契约收敛与证据固化清单）。
- **本轮唯一授权工程修改**：修复 `AUD-P2-003` 中 [verify_np05_independent_upgrade.sh](../packaging/deb/verify_np05_independent_upgrade.sh) 的 `set -e` 豁免否定断言并在 [test_gate_assertions.sh](../packaging/tests/test_gate_assertions.sh) 补齐正负自测（`I03_GATE_ASSERTION_SELF_TEST: PASS`，退出 0）；`AUD-P2-003` 整体闭环仍归属 `AUD-R05`。

## 2. 待用户确认 / 裁决事项（进入 `AUD-R01` / 后续阶段前）

1. **架构裁决（`AUD-P1-009` / §5.2）**：NexProxy 独立前端访问边界选择 **方案 A（推荐：官方签名 NexProxy 采用核心受控同源磁盘路由 `/app-ui/nexproxy/` + 移除主后台重复内嵌页，第三方非官方 Web 应用强制独立 Origin）** 或 **方案 B（NexProxy 独立端口/Origin + 独立会话）**。
2. **验收参数确认（`AUD-FIELD-001` / §4.4）**：是否确认将 **72 小时连续运行验证** 与 **168 小时最终长期运行验证** 作为正式稳定性门禁参数。
3. **现场取证执行（`AUD-FIELD-001` / §4.3）**：请在 N3710 本地控制台执行只读历史日志取证命令（Part A），若故障复现则在重启前执行即时运行态取证（Part B）并反馈输出，供 `AUD-R03` 根因定位。
4. **下一阶段授权**：请确认是否启动 **`AUD-R01：安全信任与权限整改`**（聚焦 `AUD-P0-001` 与 `AUD-P1-010`）。

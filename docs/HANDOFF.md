# NexVia — HANDOFF

日期：2026-12-17
当前阶段：**`FIX-00：整改治理及真实集成环境` 已完成实施与自验，候选分支 `feature/fix-00-integration-governance` 停在 `READY_FOR_REVIEW`，等待 Codex 针对候选完整 SHA 进行定向独立复核（未合入 `dev`，未提前实施 `FIX-01`）**。

## 1. 权威基线与第二轮独立复审状态

- **第一轮独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`（归档原件未改：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)，完整 64 位 SHA256 `bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1`）。
- **第二轮独立复审基线 SHA**：`57878c38e520a263e6f592795124d9de0e1fb757`（归档原件未改：[CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md)，SHA256 `0ccbaaba9e03170ba73a7e5902d1e62a915497bc88ed9ced826c7a173dcc7438`；[CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md](reviews/CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md)，SHA256 `bb5a58ed62e39af360cea2af04577ee1860aaa1b8cd8556eb63457be57257018`）。
- **第二轮复审裁决**：原始 18 项完整关闭 **0/18**（P0 1 / P1 13 / P2 4）；2 项现场故障未关闭（根因仍 `UNKNOWN`）；4 项环境证据缺口未关闭；2 项风险继续追踪；新增 `REAUD-P2-001`；**RC2 ISO 构建准入 FAIL**；**正式发布 FAIL**。
- **OPS-UPG 规划归档**：[NexVia-OPS-UPG-DECISIONS-2026-12-17.md](reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md)（SHA256 `2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389`）。

## 2. FIX-00 本轮交付成果（含 `674cce1` 复核后定向补充整改）

- **治理与契约**：新增 `D104`、`D105`（[DECISIONS.md](DECISIONS.md)，正式确立**本地 Codex 独立审查运行模式**）、原样归档 [CODEX_FIX_00_INDEPENDENT_REVIEW_2026_12_17.md](reviews/CODEX_FIX_00_INDEPENDENT_REVIEW_2026_12_17.md)（SHA256 `0ca3c0d39789a024f481cbd8126b839dc46e6767d2cb121f6b2562716b879a60`）、补充 [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md) §7.3（四项环境证据缺口与两项风险现行归属）。
- **可复用隔离 Debian 13 KVM 集成测试环境**：`tests/integration/debian-vm/`（[Dockerfile.qemu](../tests/integration/debian-vm/Dockerfile.qemu) 可复现配方、不可变版本 `20261209-2687` Debian 13 来宾镜像 + SHA512、按 `NEXVIA_VM_INSTANCE` 强隔离目录/容器/SSH 端口/mcast 端口/4 枚 MAC、默认 `restrict=on` 出站阻断与正反验证、异常退出 `trap` 清理）。
- **固化独立复审等价复现实验**：`tests/audit_repro/`（`T5` 改用 root 无关的非空目录 `os.Rename` 故障注入；`T6` 去除私人路径并覆盖禁用保钥→启用双认证及 Cloud/Clean 两种条件；`T8` 去除私人路径并自动在临时 staging 准备 SPA，精确验证 `nexvia-omnia` 阶段失败退出 1）。
- **标准化独立复核交接材料**：[FIX_00_REVIEW_HANDOFF_2026_12_17.md](reviews/FIX_00_REVIEW_HANDOFF_2026_12_17.md)（含本地 Codex 直接可执行的环境与独立实例命令）。

## 3. 下一步与复核关口（当前已停止）

1. **等待 Codex 针对 `feature/fix-00-integration-governance` 候选完整 SHA 进行定向独立复核**。
2. 复核 `REVIEW_PASSED` 并核对复核 SHA 与候选 SHA 一致后，按规范合入 `dev`，再按依赖顺序启动 **`FIX-01：安全信任及权限闭环`**（`feature/fix-01-security-trust`）及 **`FIX-02：核心事务及系统恢复`**（`feature/fix-02-transaction-recovery`）。
3. 未经独立复核通过与用户单独授权，继续禁止构建 RC2 ISO、操作 N3710/J4125 或合入 `main`。

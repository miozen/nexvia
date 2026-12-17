# NexVia — 独立复审实验固化目录（FIX-00）

本目录基于第二轮独立交叉复审报告 [CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md](../../docs/reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) §6 的命令、断言与结果，**重新构建**可在本机与 CI 独立复现的等价实验脚本与测试。

> **来源声明**：Codex 独立审查临时实验文件（`/audit/overlay.json`、`/fixture/run.sh` 等）未落盘至本仓库；本目录文件均为**重新构建的等价复现实验**，而非原始审查容器临时文件。
> **真实性规则**：对当前基线仍存在的已知缺陷（如 `T5` 对应 `AUD-P1-001`、`T8` 对应 `AUD-P1-013`），本目录保留严格断言并如实退出非 0，绝不弱化断言、伪装 PASS 或无理由 Skip。

## 实验清单

| 编号 | 对应原始问题 | 文件 | 当前基线（`57878c3`）预期结果 | 关闭归属批次 |
|---|---|---|---|---|
| `T5` | `AUD-P1-001` | `t5_sqlite_lastgood_test.go`（build tag `audit_repro`） | **FAIL**（SQLite 推进至 v2 而 `last_good.json` 停留 v1 且 `pending=true`） | `FIX-02` |
| `T6` | `AUD-FIELD-002`（子项） | `run_t6_ssh_dual_auth.sh` | **PASS（双认证子项）**；`ListenLANOnly`/失败全回滚待 `FIX-02` | `FIX-02` |
| `T8` | `AUD-P1-013` | `run_t8_core_deb_workflow_repro.sh` | **FAIL**（三核心二进制构建后 `build_debs.sh` 因缺少 `nexvia-omnia` 退出 1） | `FIX-06` |

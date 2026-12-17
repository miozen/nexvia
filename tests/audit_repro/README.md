# NexVia — 独立复审实验固化目录（FIX-00）

本目录基于第二轮独立交叉复审报告 [CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md](../../docs/reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) §6 的命令、断言与结果，**重新构建**可在本机与独立审查环境中复现的等价实验脚本与测试。

> **来源声明**：Codex 独立审查临时实验文件未落盘至本仓库；本目录文件均为**重新构建的等价复现实验**，而非原始审查容器临时文件。
> **可移植性声明**：所有脚本均通过环境变量（`NEXVIA_GO_MOD_CACHE`、`NEXVIA_GO_BUILD_CACHE`、`NEXVIA_GO_IMAGE`、`NEXVIA_VM_INSTANCE`、`NEXVIA_WEB_DIST_DIR`）配置路径与实例，不写死任何个人用户名或私人缓存路径。
> **真实性规则**：对当前基线仍存在的已知缺陷（`T5` 对应 `AUD-P1-001`、`T8` 对应 `AUD-P1-013`），本目录保留严格断言并如实退出非 0，绝不弱化断言、伪装 PASS 或无理由 Skip。

## 实验清单与实际结果口径

| 编号 | 对应原始问题 | 文件 | 身份/环境前提 | 当前基线（`57878c3`）实际结果 | 关闭归属 |
|---|---|---|---|---|---|
| `T5` | `AUD-P1-001` | `t5_sqlite_lastgood_test.go`（`-tags audit_repro`） | **root 与非 root 均有效**（以非空目录阻断 `os.Rename`，不依赖 `chmod` 权限） | **FAIL（退出 1）**：确认失败报错 `persist last_good failed`，但 SQLite 推进至 `generation=2`、`last_good=1`、`pending=true` | `FIX-02` |
| `T6` | `AUD-FIELD-002` | `run_t6_ssh_dual_auth.sh` + `t6helper/main.go` | 需已启动的隔离 Debian 13 KVM 实例（含 `openssh-server`、`sshpass`）；前置缺失明确返回 `exit 2` | **两种条件如实区分**：① **条件 B（洁净 Debian 仅含 `90-nexvia-maint.conf`）**：禁用保钥→启用双认证均 **PASS**；② **条件 A（Debian Cloud 默认含 `50-cloud-init.conf`）**：公钥 **PASS**、密码退出 **255**（`90-nexvia-maint.conf` 被 `50-cloud-init.conf` 先匹配覆盖，作为 `FIX-02` 整改输入） | `FIX-02` |
| `T8` | `AUD-P1-013` | `run_t8_core_deb_workflow_repro.sh` | 自动在临时 staging 准备或构建 `web/dist/index.html`（亦支持 `NEXVIA_WEB_DIST_DIR`），不污染源树 | **FAIL（退出 1）**：`nexvia-base` 打出后，精确在缺少 `nexvia-omnia` 阶段失败退出 1 | `FIX-06` |

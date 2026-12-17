# NexVia — HANDOFF

## 当前接力（2026-12-17）

- 由 Codex 执行 `BASE-01：基础功能收口、可选组件隔离、独立基础制品`，分支 `feature/base-01-router-foundation`，起点为远端 dev `57878c38e520a263e6f592795124d9de0e1fb757`。正式验收尚未完成，当前无合入或跨电脑同步声明。
- WIP 检查点已完成独立基础 DEB 构建、包清单校验、前端类型检查/构建和定向 Go race。隔离 Debian 正式安包与基础网络/管理运行取证仍在进行。不得把构建通过用于任务合入。
- `BASE-02：配置事务、试生效、持久化及失败回退` 已获授权，在前项自验后开始。后续任务仅登记。
- 历史 `FIX-00：整改治理及真实集成环境` 候选 `2be7c5f6e9240780c72ba4563f9400f2bf8ec2e9` 独立复核为 REVIEW_FAILED，保留原分支且未合入。其 Debian 隔离试验经验可按需复用。
- 第二轮报告以 `57878c38e520a263e6f592795124d9de0e1fb757` 为基线，原始问题完整关闭为 0/18。早期回归结果与后续独立裁决分别保留。基线与状态见 [整改追踪](AUD_REV_REMEDIATION_TRACKER.md)。

## 历史接力记录

## 1. 基线与连续整改成果汇总

- **原始独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`（归档原文未改：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)，SHA256 `bf732f3d...`）。
- **连续整改已合入并推送 `origin/dev` 的阶段提交**：
  - `AUD-R00：审查基线及验收治理` → `61220ef`
  - `AUD-R01：安全信任与权限整改` → `e2df0dc`
  - `AUD-R02：核心事务与恢复机制` → `564c436`
  - `AUD-R03：基础网络、DNS 与 LAN DHCP 稳定性` → `4e67d9c`
  - `AUD-R04：NexProxy 完整业务与转发状态机` → `c778756`
  - `AUD-R05：应用平台及独立交付` → `e3b7771`
  - `AUD-R06：NexVia 系统升级与工程收口` → `9ae4af4`
  - `AUD-R07：全系统集成及独立复审关口收口` → 见 `dev` 最新提交
- **统一追踪矩阵与复审材料包**：
  - [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md)
  - [AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md](reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md)

## 2. 本轮实测结果与诚实成熟度边界

- **全量回归通过**：`go test -race -count=1 ./...`（20/20 包）、`TestHostDriverRealDebianDEB`（真实 `dpkg -i`/`dpkg -r`）、`TestProductUpgraderRealDebianCrossVersionE2E`（真实 `dpkg` 跨版本升级与回退）、`vue-tsc` + `vite build` + `build:nexproxy`（零外部 CDN）、`scripts/check_docs.py` 与 `packaging/tests/test_gate_assertions.sh` 全绿。
- **诚实边界（不虚标）**：
  - 18 项原始审查问题全部完成源码整改与正负回归，**但均须经独立第三方复核后方可正式关闭**。
  - `AUD-FIELD-001`（N3710 长跑 LAN DHCP 异常）已完成防御性加固（`bind-dynamic`/`dhcp-authoritative`/租约路径），但**现场根因仍为 `UNKNOWN`**，待用户回传 N3710 只读日志并完成 `D103` 72h/168h 稳定性验收。
  - 4 项环境绑定证据缺口（`EVID-APP-01-DOCKERD`、`EVID-NP-SINGBOX-L4`、`EVID-INST-01/02-FULL`、`L5-N3710-01/02`）保持诚实未关闭。

## 3. 当时的下一步与人工验收关口（历史记录）

1. **独立第三方交叉复审**：请将最新 `origin/dev` 及 [AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md](reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md) 交由独立审查端（Codex）复核全部 18 项整改项与 `AUD-FIELD-002`。
2. **N3710 现场只读取证（非阻断）**：可在 N3710 本地控制台执行 [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md) §4.3 Part A 只读命令回传 `AUD-FIELD-001` 历史日志。
3. **新版 RC2 ISO 与物理机授权**：须待独立交叉复审 PASS 后，由用户明确授权再启动 RC2 ISO 构建、离线 KVM 验收及后续 N3710 L5 物理机验收。

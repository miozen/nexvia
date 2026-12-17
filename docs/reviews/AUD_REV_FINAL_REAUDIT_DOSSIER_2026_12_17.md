# NexVia — AUD-REV 独立交叉复审提交材料包（AUD-R07 最终收口）

- **生成日期**：2026-12-17
- **原始独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`（归档原文未改：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)，完整 64 位 SHA256 `bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1`；*注：`FIX-00` 已修正此处此前记录的 56 字符截断笔误，对应 `REAUD-P2-001`*）
- **用户补充规划归档（未改）**：[NexVia-OPS-UPG-DECISIONS-2026-12-17.md](NexVia-OPS-UPG-DECISIONS-2026-12-17.md)（SHA256 `2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389`）
- **执行主体说明**：本材料包由连续整改执行端整理。按独立性原则，**本执行端不自审裁决复审通过**，已停在 `AUD-R07` 关口等待独立第三方（Codex）交叉复审。

---

## 1. 各阶段 Git 合并基线（均已推送至 `origin/dev`）

| 阶段 | 中文任务名称 | 整改分支 | `dev` 合并提交 SHA | 核心关闭范围 |
|---|---|---|---|---|
| `AUD-R00` | 审查基线及验收治理 | `feature/aud-r00-governance` | `61220ef` | 归档原始报告与 OPS-UPG 决策、建立 `AUD_REV_REMEDIATION_TRACKER.md`、`D101`/`D102`/`D103`、登记 `AUD-FIELD-001/002`、修复 `AUD-P2-003` Bash 门禁断言 |
| `AUD-R01` | 安全信任与权限整改 | `feature/aud-r01-security-trust` | `e2df0dc` | `AUD-P0-001`（后端独立信任裁决 + 宿主核心保护 + 防 TOCTOU）、`AUD-P1-010`（三角色长期秘密掩码 + `__CLEAR__`）、`AUD-FIELD-002`（双认证维护 SSH + `sshd -t` 回退） |
| `AUD-R02` | 核心事务与恢复机制 | `feature/aud-r02-tx-recovery` | `564c436` | `AUD-P1-001`（试生效排他 + 版本化 `last_good` + OBJ-08 校验 + Linux 补偿）、`AUD-P1-012`（全 LAN 成员映射 + 恢复试生效排他与补偿） |
| `AUD-R03` | 基础网络与 DNS 闭环 | `feature/aud-r03-net-dns-dhcp` | `4e67d9c` | `AUD-P1-002`（显式 `UNKNOWN` 与 PPPoE `ppp0` 探测）、`AUD-P1-004` 基础双栈 `dom_direct_v6`、`AUD-FIELD-001` 防御性加固（`bind-dynamic`/`dhcp-authoritative`/租约路径）、`AUD-P2-004` 真实载波与网关 ICMP |
| `AUD-R04` | NexProxy 完整业务与真实转发 | `feature/aud-r04-nexproxy-core` | `c778756` | `AUD-P1-003`（每族 `px_in`/table 100 探测与 `strict_proxy` 不可交付时 `drop` fail-closed）、`AUD-P1-005`（统一 `candidate`/`active_profile`/`active_profile.prev` + 完整协议字段/区域组/专用 DNS） |
| `AUD-R05` | 应用平台及独立交付 | `feature/aud-r05-app-delivery` | `e3b7771` | `AUD-P1-006`（`schema_version: "1.0.0"` + `DEBIAN/postinst` 迁移与服务切换）、`AUD-P1-007`（`.resolved.lock.json` 防漂移 + `.env` 重解析）、`AUD-P1-008`（预备份阻断 + 共享任务锁 + 回退恢复配置）、`AUD-P1-009`（`D102` 方案 A：`/api/v1/auth/me` 会话/CSRF + 移除核心内嵌 + `EvalSymlinks` 防穿越） |
| `AUD-R06` | NexVia 系统升级与工程收口 | `feature/aud-r06-sys-upgrade` | `9ae4af4` | `AUD-P1-011`（回退失败报 `StateUnknown` + 默认 `dpkg-query` 健康检查 + `statfs` 空间与 inode 门禁 + `tar.gz` 预备份 + `Rollback` 并发锁）、`AUD-P1-013`（修正发布工作流传参 + `dpkg-deb -f` Control 强绑定）、`AUD-P2-001`（`/sys/block/<disk>/<part>/size` 区分未挂载分区）、`AUD-P2-002`（三角色 401/403/405 真实 HTTP 行为契约测试） |
| `AUD-R07` | 全系统集成及独立复审关口收口 | `feature/aud-r07-final-integration` | 见本次合入 `dev` SHA | 全量 20/20 Go `-race`、双前端零 CDN 构建、文档/门禁全绿、真实 Debian DEB & 跨版本升级 `dpkg` E2E 通过、提交本复审包并停止 |

---

## 2. AUD-R07 同基线全系统集成回归实证（全部退出 0）

1. **全量 Go 无缓存竞态测试（20/20 包全绿）**：
   - 环境：`golang:1.26-bookworm`（Go 1.26.12 amd64，离线 `/home/miozen/go/pkg/mod`）
   - 命令：`go test -race -count=1 ./...`
   - 结果：**PASS（20/20 包，含新增 8 组 `AUD-R01`～`AUD-R06` 专项正负回归用例，零数据竞争）**
2. **真实 Debian `dpkg` 运行态 E2E（L4-Stage）**：
   - `NEXVIA_REAL_DEBIAN_E2E=1 go test -v -count=1 -run TestHostDriverRealDebianDEB ./internal/appplatform` → **PASS (2.14s)**
   - `NEXVIA_REAL_DEBIAN_UPG_E2E=1 go test -v -count=1 -run TestProductUpgraderRealDebianCrossVersionE2E ./internal/upgrade` → **PASS (0.99s)**
3. **双前端生产构建与零外部 CDN 校验**：
   - `npm --prefix web run typecheck && npm --prefix web run build && npm --prefix web run build:nexproxy && ! grep -rnE 'https?://(cdn|unpkg|jsdelivr|cdnjs|fonts\.googleapis)' web/dist/ web/dist-nexproxy/` → **PASS (`AUD_R07_FRONTEND_PASS`)**
4. **文档一致性与 Bash 门禁自测**：
   - `python3 scripts/check_docs.py` → **PASS（required=30, history_preserved=2, baseline_blobs=24, matrix_ids=66, links=308）**
   - `bash packaging/tests/test_gate_assertions.sh` → **PASS (`I03_GATE_ASSERTION_SELF_TEST: PASS`)**
   - `bash -n packaging/deb/build_nexproxy_deb.sh packaging/deb/build_debs.sh packaging/deb/verify_np05_independent_upgrade.sh` → **PASS**

---

## 3. 诚实成熟度边界、现场问题与剩余环境相关证据缺口

- **18 项原始审查问题**：全部 18 项已完成源码整改与自动化正负回归（`AUD-P0-001`/`AUD-P1-011`/`AUD-P1-013` 达 `L4-Stage`，其余 15 项达 `L3` 软件闭环，**均标记“待独立复核”**）。
- **2 项现场物理机运行故障**：
  - `AUD-FIELD-001`（N3710 长跑后 LAN DHCP 分配异常）：**现场根因仍为 `UNKNOWN`**（当前环境无法直连 N3710，严禁虚构根因）；已在 `AUD-R03` 完成 `bind-dynamic` + `dhcp-authoritative` + 显式租约路径防御性加固，待用户按 `AUD_REV_REMEDIATION_TRACKER.md §4.3` 回传 N3710 只读日志，并在后续通过 `D103` **72 小时隔离长稳 + 168 小时 N3710 实机长稳**验收。
  - `AUD-FIELD-002`（SSH 公钥无法保存及维护入口异常）：已在 `AUD-R01` 修复 4 处源码缺陷并通过隔离单测（`L3`），待后续新版实机验证。
- **4 项环境绑定证据缺口（仍诚实保持未关闭，不以 L3/L4-Stage 冒充）**：
  - `EVID-APP-01-DOCKERD`：真实 Debian `dockerd` 并发直连/代理拉取、IPv4/IPv6 Hairpin 与 ACL。
  - `EVID-NP-SINGBOX-L4`：真实 `sing-box` 二进制双栈 TUN 转发、防回环与严格代理故障零降级。
  - `EVID-INST-01/02-FULL`：须在独立复审通过并获授权重建 RC2 ISO 后，使用同一 ISO 摘要完成零网线真离线双引导与 3 次冷重启验收。
  - `L5-N3710-01/02`：须在获单独物理机授权后，在 N3710 硬件完成正式安装、双栈及 168h 稳定性验收（J4125 L6 独立窗口）。

---

## 4. 准入裁决汇总（AUD-R07 停止点）

| 准入关口 | 当前裁决 | 说明 |
|---|---|---|
| **进入独立第三方（Codex）交叉复审** | **PASS** | 全部 18 项问题源码整改与同基线回归完成，提交边界与追踪矩阵完整可核查 |
| **RC2 新版 ISO 构建准入** | **HOLD（待独立复审 PASS + 用户授权）** | 本轮严格未构建新版 ISO，历史 RC1 ISO 保留原样 |
| **N3710 物理机 L5 / J4125 生产 L6 / `main` 发布** | **HOLD（未授权）** | 须依次完成独立复审、RC2 离线验收、现场故障根因闭环及用户单独物理机授权 |

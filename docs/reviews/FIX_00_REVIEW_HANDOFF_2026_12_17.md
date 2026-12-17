# NexVia — FIX-00 标准化独立复核交接材料（READY_FOR_REVIEW）

- **批次编号**：`FIX-00：整改治理及真实集成环境`
- **关联原始问题编号**：`REAUD-P2-001`（文档摘要治理），以及为全部 18 项原始问题、`AUD-FIELD-001/002`、4 项证据缺口、2 项待核实风险建立 `FIX-00`～`FIX-08` 追踪与真实集成测试环境
- **起始 `dev` SHA**：`57878c38e520a263e6f592795124d9de0e1fb757`
- **整改候选分支**：`feature/fix-00-integration-governance`（未合入 `dev`，等待 Codex 独立复核）
- **候选完整 SHA**：待本提交固定（详见提交与汇报）
- **第一轮与第二轮归档原件 SHA256（均逐字节验证一致）**：
  - `docs/reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md`：`bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1`
  - `docs/reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md`：`0ccbaaba9e03170ba73a7e5902d1e62a915497bc88ed9ced826c7a173dcc7438`
  - `docs/reviews/CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md`：`bb5a58ed62e39af360cea2af04577ee1860aaa1b8cd8556eb63457be57257018`
  - `docs/reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md`：`2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389`

---

## 1. 原始关闭条件（FIX-00）

1. 原样归档第二轮独立复审报告与剩余整改清单，校验 SHA256；修正 `REAUD-P2-001`（交接记录中首轮报告 56 字符截断笔误改为完整 64 字符 SHA256）。
2. 在现有 `AUD_REV_REMEDIATION_TRACKER.md` 扩展统一的 `FIX-00`～`FIX-08` 整改追踪矩阵与九级状态枚举（不建多套冲突文档），并同步 `DECISIONS.md`（`D104`）、`IMPLEMENTATION_ACCEPTANCE_CONTRACT.md` §5、`CURRENT_PLAN.md`、`HANDOFF.md`。
3. 实际建立并冒烟验证可复用的隔离 Debian 13 (`trixie`) amd64 KVM 集成测试环境（真实 `systemd` PID 1、4 口隔离 virtio NIC、IPv4/IPv6、TUN、`netns`/`veth`、真实 `dockerd`、SSH 管理、CoW 快照回退，零生产 LAN 影响，VM 镜像/密钥不进 Git）。
4. 在 `tests/audit_repro/` 固化第二轮复审 `T5`/`T6`/`T8` 等价复现实验，明确标注“重新构建的等价实验”，对未修复缺陷如实记录失败，不提前修改 `FIX-01`～`FIX-07` 业务源码。

## 2. 本轮变更文件与生产调用链变化

- **生产业务代码变更**：**0 行**（本轮严格仅限治理文档、集成测试基础设施与独立复现实验，未提前修改 `FIX-01`～`FIX-07` 业务实现）。
- **新增/更新文件**：
  - 归档原件：`docs/reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md`、`docs/reviews/CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md`
  - 治理文档：`docs/DECISIONS.md`（`D104`）、`docs/AUD_REV_REMEDIATION_TRACKER.md`（§7 + `REAUD-P2-001`）、`docs/IMPLEMENTATION_ACCEPTANCE_CONTRACT.md`（§5）、`docs/CURRENT_PLAN.md`、`docs/HANDOFF.md`、`docs/reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md`（`REAUD-P2-001`）、本交接材料
  - 隔离集成测试环境：`tests/integration/debian-vm/{README.md,check_env.sh,init_vm.sh,vm_ctl.sh,smoke_test.sh}`
  - 独立复审等价复现实验：`tests/audit_repro/{README.md,t5_sqlite_lastgood_test.go,t6helper/main.go,run_t6_ssh_dual_auth.sh,run_t8_core_deb_workflow_repro.sh}`

## 3. 缺陷复现结果与正负向冒烟实测

| 实验 / 冒烟项 | 实际命令 | 退出码 | 关键结果（诚实记录，不弱化断言） |
|---|---|---|---|
| **Debian 13 KVM 集成环境全量冒烟** | `bash tests/integration/debian-vm/smoke_test.sh` | **0** | `FIX00_ENV_PROBE: PASS` → Debian `13.8` / Linux `6.12.121+deb13-cloud-amd64` / PID1 `systemd` (`running`) → 4 口隔离 virtio NIC (`ens3`..`ens6`) → `TUN_CHECK: PASS` → `NETNS_VETH_DUALSTACK_CHECK: PASS` → `REAL_DOCKERD_CHECK: PASS`（真实 `dockerd` + `docker-cli`，`/etc/docker/daemon.json` 固定 `172.30.0.1/24` 防宿主 `172.17.0.0/16` 冲突）→ `SNAPSHOT_ROLLBACK_CHECK: PASS` → **`FIX00_DEBIAN13_VM_SMOKE: PASS`** |
| **T5（`AUD-P1-001` 等价复现）** | `go test -race -count=1 -v -tags audit_repro ./tests/audit_repro/...` | **1（预期失败）** | `T5 AUD-P1-001 REPRODUCED: confirmation rejected (persist last_good failed: ... permission denied); database generation=2 previous=1 pending=true` — 如实复现 SQLite 与 `last_good.json` 分叉，留待 `FIX-02` 修复 |
| **T6（`AUD-FIELD-002` 等价复现）** | `bash tests/audit_repro/run_t6_ssh_dual_auth.sh` | **255（新发现）** | `ApplyMaintSSH OK`、`authorized_keys` 模式 `600`、公钥登录成功（`nexvia-maint`）；密码登录在 Debian 13 Cloud 镜像中被 `50-cloud-init.conf`（`PasswordAuthentication no`）先匹配覆盖（OpenSSH first-match wins 覆盖了 `90-nexvia-maint.conf`），如实记录为 `FIX-02` 真实整改输入 |
| **T8（`AUD-P1-013` 等价复现）** | `bash tests/audit_repro/run_t8_core_deb_workflow_repro.sh` | **1（预期失败）** | 仅构建 3 核心二进制后调用 `build_debs.sh` 报 `install: cannot stat .../bin/nexvia-omnia` 退出 1，如实复现发布工作流断裂，留待 `FIX-06` 修复 |
| **文档与 Bash 门禁校验** | `python3 scripts/check_docs.py && bash packaging/tests/test_gate_assertions.sh && bash -n tests/integration/debian-vm/*.sh tests/audit_repro/*.sh` | **0** | 全部通过 |

## 4. 真实环境、证据等级与剩余限制

- **宿主与测试环境**：WSL2 Linux `6.6.87.2-microsoft-standard-WSL2`、`/dev/kvm`、`/dev/net/tun`、RAM 7.5 GiB、磁盘 938 GiB 可用、既有 Docker 镜像 `nexvia-iso-qemu:trixie`（Debian 13.8、QEMU 10.0.13、OVMF）、官方 `debian-13-genericcloud-amd64.qcow2`（SHA512 校验通过）。
- **剩余限制**：
  1. 本阶段仅提供隔离单 DUT（4 口隔离 NIC）冒烟验证；多机上游模拟（双 WAN DHCP/PPPoE/IPv6-PD/断链服务器与 LAN 客户端）将在 `FIX-03`/`FIX-04` 复用 `mcast` 虚拟链路按需挂接辅助容器/VM。
  2. 原始 18 项问题与 2 项现场故障均保持 `OPEN`（未通过本轮提前关闭）。

## 5. 明确请求 Codex 独立裁决的事项

1. 确认两份第二轮复审报告已逐字节原样归档且 `REAUD-P2-001`（64 位 SHA256 记录修正）可关闭。
2. 确认 `D104`、`AUD_REV_REMEDIATION_TRACKER.md` §7 与 `IMPLEMENTATION_ACCEPTANCE_CONTRACT.md` §5 完整承接第二轮复审结论与双执行端交接门禁。
3. 确认 `tests/integration/debian-vm/` 隔离 Debian 13 KVM 测试环境与 `tests/audit_repro/`（`T5`/`T6`/`T8`）满足 `FIX-00` 退出条件，裁决本分支候选 SHA 是否 **`REVIEW_PASSED`** 以准许合入 `dev` 并启动 `FIX-01` / `FIX-02`。

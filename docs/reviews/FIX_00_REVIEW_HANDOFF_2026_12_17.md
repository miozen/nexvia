# NexVia — FIX-00 增量独立复核交接材料（READY_FOR_REVIEW，本地 Codex 复核）

- **批次编号**：`FIX-00：整改治理及真实集成环境`（针对首轮独立复核报告 [CODEX_FIX_00_INDEPENDENT_REVIEW_2026_12_17.md](CODEX_FIX_00_INDEPENDENT_REVIEW_2026_12_17.md) §4 的 8 项定向增量整改）
- **关联原始问题编号**：`REAUD-P2-001`（首轮复核已 PASS，待本批次合入关闭），并为全部 18 项原始问题、`AUD-FIELD-001/002`、4 项证据缺口、2 项待核实风险提供隔离集成环境与追踪矩阵
- **起始 `dev` SHA**：`57878c38e520a263e6f592795124d9de0e1fb757`
- **上一候选 SHA（复核 FAIL）**：`674cce10e7b8976118b6652b7afc08f656fa3ebe`
- **整改候选分支**：`feature/fix-00-integration-governance`（未合入 `dev`，等待本地 Codex 独立复核）
- **归档原件 SHA256（全部逐字节核对一致）**：
  - `docs/reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md`：`bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1`
  - `docs/reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md`：`0ccbaaba9e03170ba73a7e5902d1e62a915497bc88ed9ced826c7a173dcc7438`
  - `docs/reviews/CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md`：`bb5a58ed62e39af360cea2af04577ee1860aaa1b8cd8556eb63457be57257018`
  - `docs/reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md`：`2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389`
  - `docs/reviews/CODEX_FIX_00_INDEPENDENT_REVIEW_2026_12_17.md`：`0ca3c0d39789a024f481cbd8126b839dc46e6767d2cb121f6b2562716b879a60`

---

## 1. 针对复核报告 §4 八项缺口的定向整改对照

| # | 复核报告 §4 缺口项 | 本轮增量变更文件与实现 | 自验结果 |
|---|---|---|---|
| 1 | 虚拟机管理网与测试网出站隔离 | `tests/integration/debian-vm/vm_ctl.sh`、`smoke_test.sh`：默认 `NEXVIA_VM_RESTRICT_EGRESS=1` 使用外层 Docker **`--network none`**（内核级零出站、零宿主端口暴露），管理 SSH 仅经隔离回环 `docker exec` 连接；`smoke_test.sh` 对 4 枚预期 MAC 与合成外部/RFC1918 目标（`1.1.1.1`、`192.168.1.1`）执行正反验证 | `FOUR_MAC_TOPOLOGY_CHECK: PASS` + `EGRESS_ISOLATION_CHECK: PASS` |
| 2 | QEMU 镜像与 Debian 来宾镜像可复现固定 | 新增 `tests/integration/debian-vm/Dockerfile.qemu` + `build_qemu_image.sh`；`common.sh`/`init_vm.sh` 固定不可变来宾版本 `20261209-2687`（SHA512 `5edd7292...7afb9b`）；`check_env.sh` 区分宿主/容器/来宾缓存层且不再吞退出码 | `FIX00_ENV_PROBE: PASS`（零吞错） |
| 3 | 实例、目录、端口、快照隔离与失败清理 | `common.sh`/`vm_ctl.sh`/`init_vm.sh`/`smoke_test.sh`：按 `NEXVIA_VM_INSTANCE` 唯一派生实例目录、容器名、SSH/mcast 端口与 MAC 字节；`smoke_test.sh` 增加 `trap cleanup ERR EXIT`；`stop` 校验容器彻底删除 | `TWO_INSTANCE_ISOLATION_PROOF: PASS` + `SNAPSHOT_ROLLBACK_CHECK: PASS` + trap 清理通过 |
| 4 | `T5` 非 root/root 确定性故障注入 | `tests/audit_repro/t5_sqlite_lastgood_test.go`：改用非空目录阻断 `os.Rename(tmp, last_good.json)`（POSIX `file exists`），root (`uid=0`) 与非 root 均确定性触发 `persist last_good failed` | `uid=0` 实测退出 1（`database generation=2 previous=1 pending=true`） |
| 5 | `T6` 脚本可移植性、前置检查与双条件记录 | `tests/audit_repro/t6helper/main.go`、`run_t6_ssh_dual_auth.sh`、`README.md`：去除私人路径，支持可配置缓存与 `NEXVIA_VM_INSTANCE`，补齐“禁用保钥→启用双认证”全序列，区分前置错误（`exit 2`）并分别实测条件 B（洁净 Debian 双认证 PASS）与条件 A（Cloud 默认 `50-cloud-init.conf` 覆盖 `90-nexvia-maint.conf` 密码退出 255） | 两种条件均如实复现并与 README 一致 |
| 6 | `T8` 前端 SPA 依赖与可配置缓存 | `tests/audit_repro/run_t8_core_deb_workflow_repro.sh`：去除私人缓存路径，临时 staging 自动准备或构建 `web/dist/index.html`（亦支持 `NEXVIA_WEB_DIST_DIR`），确认失败精确发生在 `nexvia-omnia` 阶段并保留退出码 1 | `CONFIRMED expected AUD-P1-013 failure stage; exit=1` |
| 7 | 追踪矩阵补齐 4 项证据缺口与 2 项风险现行归属 | `docs/AUD_REV_REMEDIATION_TRACKER.md` §7.3：明确 4 项证据缺口与 2 项风险的现行批次、前置依赖、状态与授权门禁，保留不升级风险与 ISO/物理机独立授权 | `scripts/check_docs.py` 通过 |
| 8 | 本地 Codex 独立审查决策与环境交接 | `docs/DECISIONS.md` 新增 **`D105`**；`tests/integration/debian-vm/README.md` 与本交接文档提供无私人路径的本地 Codex 标准执行命令 | 完整可复制执行 |

- **生产业务代码变更**：**0 行**（未提前实施 `FIX-01`～`FIX-07`）。

---

## 2. 本地 Codex 独立审查可直接执行的标准命令（`D105`）

> **隔离原则**：本地 Codex 须使用**独立 Git 工作区**与**独立实例名**（例如 `NEXVIA_VM_INSTANCE=codex-fix00`），仅共享只读基础镜像缓存（`${XDG_CACHE_HOME:-$HOME/.cache}/nexvia-testbed/debian-13-genericcloud-amd64-20261209-2687.qcow2`，SHA512 `5edd7292735159fc16780bd3a4316e35a3efd1cfd0bf4f8696ebb59142c764d793a4b274bbae704c7cf63b8de8dc8bff03ac8ec2c4f6e1d5e7bd0d13607afb9b`）与既有 QEMU 镜像（`nexvia-iso-qemu:trixie`）。

```bash
# 1. 环境能力检查（宿主 / 容器 / 只读来宾缓存）
NEXVIA_VM_INSTANCE=codex-fix00 bash tests/integration/debian-vm/check_env.sh

# 2. 若需从零重建 QEMU Runner 镜像（通常直接复用本机既有镜像）
# bash tests/integration/debian-vm/build_qemu_image.sh

# 3. 独立审查实例初始化（自动校验 SHA512，独立目录/密钥/MAC/mcast 端口）
NEXVIA_VM_INSTANCE=codex-fix00 bash tests/integration/debian-vm/init_vm.sh

# 4. 完整隔离冒烟验收（含临时 APT 准备 -> --network none 严格出站隔离正反验 -> 4-MAC -> TUN -> 双栈 -> 真 dockerd -> 快照回退 -> 自动清理）
NEXVIA_VM_INSTANCE=codex-fix00 NEXVIA_EVIDENCE_DIR=/tmp/codex-fix00-evidence \
  bash tests/integration/debian-vm/smoke_test.sh

# 5. 独立复现实验 T5（root/非 root 均预期退出 1）、T8（预期退出 1）
docker run --rm --user 0:0 -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e GOMODCACHE=/go/pkg/mod \
  -v "${XDG_CACHE_HOME:-$HOME/.cache}/nexvia-gocache:/tmp/gocache" \
  -v "${GOPATH:-$HOME/go}/pkg/mod:/go/pkg/mod:ro" \
  -v "$PWD:/work:ro" -w /work golang:1.26-bookworm \
  go test -race -count=1 -v -tags audit_repro ./tests/audit_repro/...

bash tests/audit_repro/run_t8_core_deb_workflow_repro.sh

# 6. 快照恢复与实例彻底清理（不影响共享只读基础镜像缓存）
NEXVIA_VM_INSTANCE=codex-fix00 bash tests/integration/debian-vm/vm_ctl.sh clean
```

## 3. 明确请求本地 Codex 独立裁决的事项

1. 对本轮新候选完整 SHA 复核 §4 列出的 8 项增量整改是否全部满足关闭条件。
2. 确认在本地独立实例下运行 `check_env.sh`、`smoke_test.sh`、`T5`、`T6`、`T8` 均符合预期。
3. 裁决 **`FIX-00`** 是否 **`REVIEW_PASSED`** 以准许合入 `dev` 并解锁 **`FIX-01：安全信任及权限闭环`** 与 **`FIX-02：核心事务及系统恢复`**。

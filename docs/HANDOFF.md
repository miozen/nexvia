# Nexvia — HANDOFF

日期：2026-12-13
阶段：**PoC-04 G4 阶段（`W` 15/15 + N3710 Debian 13.8 `V/H` 6/6）全部实测通过**（分支 `poc/g4-security-ops`，等待合入 `dev` 及进入 G5 授权）。

## 事实及证据
- **G3 并入 `dev` 与回归基线**：`poc/g3-dns-components`（`88cd54d`）已合并至 `dev`（`a08a366`），`G1+G2+G3` 全套回归 PASS，CI `49105032426` `success`。
- **G4 工具链与许可锁定（`POC-D22`）**：
  - Go `1.27.5`（`go1.27.5.linux-amd64.tar.gz`，SHA256 `174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91`）；
  - 静态无 cgo 二进制 `nexvia-g4-probe`（`12,038,304` 字节，`not a dynamic executable`，SHA256 `db93d656236a40b4612c8450b4685419672044255d38a0bde5f5321ad31055cf`）；
  - 全部候选核心库均为 `BSD-3-Clause`：`modernc.org/sqlite v1.64.0`、`filippo.io/age v1.4.0`、`golang.org/x/crypto v0.61.0`、`golang.org/x/sys v0.51.0`。
- **WSL2 `W` 阶段 15 项实测（[latest.md](../evidence/poc-04/latest.md)）**：`POC04-W-20261213T114933Z`，`T02-13`、`T04-01`～`14` 全部 **15/15 `W-PASS`**，`go test -race` 零竞态、`check_docs.py --mode all` 与 `unittest` 全通过。
- **N3710 `PoC-04V/H` 实机联合证据（[poc-04vh.md](../evidence/poc-04/poc-04vh.md)）**：
  - `POC04-VH-20261213T115056Z`（`enp1s0↔enp2s0` 真铜缆、`6.12.117+deb13-amd64`）：`VH-G4-01`～`06` **全部 6 组 `PASS`，`MGMT invariance: True`**；
  - 实证离线原生运行（9.25s）、WSL2→N3710 跨机 `age` 解密一致（`3f8e2113...`）、`systemd-run` `User=nobody` 零能力沙箱与 UDS `0600` 拒连、真实 `systemd-run AccuracySec=1s` 抗 Web `SIGKILL` 自动恢复、并发管理负载下物理铜缆转发 `325.8 Mbps`；实验后只读确认 `ip netns list` 空、`enp4s0` 完好。
- **剩余边界**：真实宽带（`P`）、真实浏览器渲染、硬断电/冷重启、G5 与 J4125（i226 / 16GB）双机验证待测；未写正式业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `a08a366`；`poc/g1-network` = `a67056a`；`poc/g2-tproxy` = `9c9f13f`；`poc/g3-dns-components` = `88cd54d`；当前任务分支 `poc/g4-security-ops`（最新提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `poc/g4-security-ops` 合并至 `dev` 并做集成回归；
2. 授权启动 **G5（PoC-05：交付、离线构建、救援与运维验证，分支 `poc/g5-delivery-ops`）**。

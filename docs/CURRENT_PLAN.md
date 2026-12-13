# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **`PoC-04` G4（`W` 15/15 + N3710 `PoC-04V/H` 6/6 全套实测通过）**，待授权将 `poc/g4-security-ops` 合并至 `dev` 并进入 **G5（`PoC-05`：交付、DEB/离线 ISO 清单、备份恢复与运维前置验证）**

## 当前任务

已在分支 `poc/g4-security-ops`（基于 `dev` `a08a366`）全面完成 **PoC-04 G4 阶段**（`POC-D22`）：
1. **`W` 隔离全套（`POC04-W-20261213T114933Z`，[latest.md](../evidence/poc-04/latest.md)）**：`T02-13`、`T04-01`～`14` 全部 **15/15 `W-PASS`**，静态 Go 1.27.5 二进制（`CGO_ENABLED=0`、`modernc.org/sqlite v1.64.0` + `filippo.io/age v1.4.0`、`BSD-3-Clause`）通过 `go test -race` 零竞态。
2. **N3710 实机 `PoC-04V/H`（`POC04-VH-20261213T115056Z`，[poc-04vh.md](../evidence/poc-04/poc-04vh.md)）**：`VH-G4-01`～`06` 全部 **6 组 `PASS`，`MGMT invariance: True`**——实测静态 Go 二进制离线原生运行（9.25s）、WSL2→N3710 跨机 `age` 解密 SHA256 一致（`3f8e2113...`）、`systemd-run` 零能力沙箱与 UDS `0600` 拒连、真实 `systemd-run AccuracySec=1s` 抗 Web `SIGKILL` 独立回退及并发管理负载下物理铜缆转发 `325.8 Mbps`。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`。
- [x] PoC-00A～00C / PoC-01（G1 `W+V/H`）/ PoC-02（G2 `W+V/H`）/ PoC-03（G3 `W+V/H`）均已合并 `dev`（`a08a366`）并通过全回归与 CI。
- [x] **PoC-04 G4（WSL2 `W` 15/15 `W-PASS` + N3710 `PoC-04V/H` 6/6 `PASS`）全量达成（`POC-D22`）**。
- [ ] **`poc/g4-security-ops` 合入 `dev` 集成回归**（待用户确认放行）。
- [ ] **下一阶段（待授权进入 G5）**：**PoC-05（交付、离线构建清单、备份/恶意归档防护、日志/观测预算与运维前置验证：`T05-01`～`15`）**。
- [ ] 尚未覆盖且保持追踪：真实宽带 `P`、真实浏览器前端渲染、无外网冷重启/硬断电、G5 与 J4125（i226 / 16GB）双机验证；未开始正式业务代码。

## 精确下一步

1. 等待用户授权将 `poc/g4-security-ops` 合并至 `dev` 并做 `G1+G2+G3+G4` 集成回归；
2. 授权启动 **G5（PoC-05，任务分支 `poc/g5-delivery-ops`）**。未获授权前不自动合并 `dev`、不改 N3710/J4125、不写业务代码。

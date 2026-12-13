# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **`PoC-03` G3（`W` 14/14 + N3710 `PoC-03V/H` 6/6 全套实测通过）**，待授权将 `poc/g3-dns-components` 合并至 `dev` 并进入 **G4（可观测、安全治理、Web 与更新/回滚前置验证）**

## 当前任务

已在分支 `poc/g3-dns-components`（基于 `dev` `8df0e66`）全面完成 **PoC-03 G3 阶段**（`POC-D20`～`POC-D21`）：
1. **`W` 隔离全套（`POC03-W-20261213T053642Z`，[latest.md](../evidence/poc-03/latest.md)）**：`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12` 全部 **14/14 `W-PASS`**，可重复运行且 `SIGTERM` 清理零残留（宿主不变性 `True`）。
2. **N3710 实机 `PoC-03V/H`（`POC03-VH-20261213T113339Z`，[poc-03vh.md](../evidence/poc-03/poc-03vh.md)）**：`VH-G3-01`～`06` 全部 **6 组 `PASS`，`MGMT invariance: True`**——实测真实 `dnsmasq 2.91` + `dnsdist 2.1.4` + `unbound 1.26.3`（揭示 Debian 13 `unbound` AppArmor `/etc/unbound/` 约束与 RFC 6761 `test.` 特性）、真实 Docker `public.ecr.aws/sliamb/paopaodns@sha256:df0f5689...`（`127.0.0.1:5353` 映射、零劫持 53、WAN 零暴露、停启切换恢复）、真实 `dnsmasq --nftset` + `sing-box v1.15.0-beta.1` TUN + `Sub-Store 2.44.51`（`Node.js 20.19`，`127.0.0.1:3001`）+ 双出站死代理零降级、真实 `chrony 4.6.1` + TLS 偏斜拒绝、真实 `cloudflared 2026.12.0` + `DDNS` 严格 `WAN2` / `CGNAT`。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`。
- [x] PoC-00A～00C / PoC-01（`W` + `V/H`）/ PoC-02（`W` + `V/H`）均已合并 `dev`（`8df0e66`）并通过集成回归与 CI。
- [x] **PoC-03 G3 上游核查、WSL2 `W`（14/14 `W-PASS`）与 N3710 `PoC-03V/H`（6/6 `PASS`）全量达成（`POC-D20`～`POC-D21`）**。
- [ ] **`poc/g3-dns-components` 合入 `dev` 集成回归**（待用户确认放行）。
- [ ] **下一阶段（待授权进入 G4）**：**PoC-04（可观测、安全治理、Web API/鉴权与更新/回滚前置验证）**。
- [ ] 尚未覆盖且保持追踪：真实宽带 `P`（单 `/64`/多终端/真实外网）、无外网冷重启自治、G4/G5 与 J4125（i226 / 16GB）双机验证；未开始正式业务代码。

## 精确下一步

1. 等待用户授权将 `poc/g3-dns-components` 合并至 `dev` 并做集成回归（`check_docs.py` + `unittest` + `poc/g1`/`g2`/`g3` `W` 回归）；
2. 授权启动 **G4（PoC-04，任务分支 `poc/g4-security-ops`）**。未获授权前不自动合并 `dev`、不改 N3710/J4125、不写业务代码。

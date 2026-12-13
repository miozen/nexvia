# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **`dev` 合并回归（`8df0e66`）及 `PoC-03` G3 上游核查与 `W` 全套实测（14/14 `W-PASS`）**，待授权启动 N3710 **`PoC-03V/H`** 实机验证

## 当前任务

已在分支 `poc/g3-dns-components`（基于 `dev` `8df0e66`）完成 **PoC-03 G3 上游核查与 `W` 阶段全部 14 项隔离实测**（`POC-D20`）：
1. **`dev` 集成与回归确认（`8df0e66`）**：已按授权合并 `poc/g2-tproxy`（`9c9f13f`）至 `dev`，`check_docs.py`（3 模式）、`unittest`（10/10）与 `poc/g1` + `poc/g2` `W` 集成回归全部通过，GitHub Actions CI（`49055154991`）`success`。
2. **G3 上游合规与版本锁查**：
   - `kkkgo/PaoPaoDNS`（`GPL-3.0`，无 tag，`sliamb/paopaodns:latest` 默认端口 `53/5304/7889`，须摘要锁版并重映射至 `127.0.0.1:5353`）；
   - `sub-store-org/Sub-Store`（`AGPL-3.0`，`2.44.51`，严禁与核心代码混编，仅限外部 API/容器）；
   - `cloudflare/cloudflared`（`Apache-2.0`，`2026.12.0`）、`jeessy2/ddns-go`（`MIT`，`v6.18.2`）、Debian `trixie` 原生 `unbound 1.26.3-0+deb13u1` 与 `dnsdist 2.1.4-1~deb13u1`。
3. **WSL2 `W` 阶段 14/14 全项通过（`POC03-W-20261213T053642Z`，[INDEX.md](../evidence/poc-03/INDEX.md)）**：
   - 使用 6 命名空间 `unshare -Urn` + `dnsmasq 2.90`（`--nftset`）+ `sing-box v1.15.0-beta.1` + `Node.js v20` 完成 `T01-12`、`T02-10`、`T02-11`、`T03-02`～`12` 全部 **14 项 `W-PASS`**，重复性复测（`--no-evidence`）及 `SIGTERM` 零残留清理均通过（宿主不变性 `True`）。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`。
- [x] PoC-00A～00C / PoC-01（`W` + `V/H`）/ PoC-02（`W` + `V/H`）均已合并 `dev`（`8df0e66`）并通过集成回归与 CI。
- [x] **PoC-03 G3 上游核查与 WSL2 `W` 阶段全套验证（`14/14 W-PASS`）**（分支 `poc/g3-dns-components`）。
- [ ] **下一阶段（待用户授权 N3710 执行）**：**PoC-03V/H（N3710 Debian 13 实机验证）**——使用真实 `dockerd` + `sliamb/paopaodns`（`127.0.0.1:5353`）、`unbound 1.26.3`/`dnsdist 2.1.4`、`chrony` 偏斜时钟、`cloudflared 2026.12.0`、`Sub-Store 2.44.51` 与 `sing-box` `TUN` 共存更新出站实测。
- [ ] 尚未覆盖且保持追踪：真实宽带 `P`（单 `/64`/多终端/真实外网）、无外网冷重启自治、G4/G5 与 J4125（i226 / 16GB）双机验证；未开始正式业务代码。

## 精确下一步

1. 等待用户审阅并授权在 N3710（`nexvia-lab`、`enp1s0↔enp2s0` 隔离拓扑、`enp4s0` 维持不变）开展 **`PoC-03V/H` 实机验证**（授权安装 `unbound`、`dnsdist` 并拉取 `PaoPaoDNS`/`Sub-Store`/`cloudflared` 测试制品）；
2. `PoC-03V/H` 闭环后，按授权将 `poc/g3-dns-components` 合入 `dev` 并推进 G4（可观测、安全治理、Web/更新/回滚前置验证）。未获授权前不自动合并 `dev`、不操作 N3710/J4125、不写业务代码。

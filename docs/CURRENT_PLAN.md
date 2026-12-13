# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **G1～G5 全部 5 组 PoC（`W` + N3710 `V/H`）技术可行性实测闭环**，待授权将 `poc/g5-delivery-ops` 合并至 `dev` 并进入 **技术选型收敛、核心骨架与 `Omnia` Debian 独立迁移专题设计**

## 当前任务

已在分支 `poc/g5-delivery-ops`（基于 `dev` `b4ff8d6`）完成 **PoC-05 G5 阶段**（`POC-D23`）：
1. **`W` 隔离全套（`POC05-W-20261213T120059Z`，[latest.md](../evidence/poc-05/latest.md)）**：13 `W-PASS` + `T05-02` `DEFERRED_VH` + `T05-15` `W-AUDIT`（66 项全量追溯通过）。
2. **N3710 实机 `PoC-05V/H`（`POC05-VH-20261213T120129Z`，[poc-05vh.md](../evidence/poc-05/poc-05vh.md)）**：`VH-G5-01`～`06` 全部 **6 组 `PASS`，`MGMT invariance: True`**——实测 `dpkg-deb 1.22.22` 可复现构建、`arm64` 错架构拒绝、原子符号链回退、N3710 `UEFI`/4×`r8169` 只读盘点、ext4 恶意 `tar.gz` 拦截、`journalctl 31.6 MiB < 256 MiB` 及物理链路有限抓包零残留。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`。
- [x] **G1（`PoC-01`）/ G2（`PoC-02`）/ G3（`PoC-03`）/ G4（`PoC-04`）均已通过 `W + N3710 V/H` 并合入 `dev`（`b4ff8d6`）**。
- [x] **G5（`PoC-05`）`W` 与 N3710 `PoC-05V/H`（6/6 `PASS`）全量达成（`POC-D23`）**。
- [ ] **`poc/g5-delivery-ops` 合入 `dev` 集成回归**（待用户确认放行）。
- [ ] **下一阶段（待授权）**：技术选型收敛确认、核心代码仓库结构与 `Omnia` OpenWrt→Debian 独立迁移方案专题讨论，随后启动正式业务研发。
- [ ] 留待正式研发与发布准入阶段复测：真实宽带 `P`、真实浏览器前端渲染、完整离线 ISO 安装与物理硬断电、J4125（i226 / 16GB）双机生产验收。

## 精确下一步

1. 等待用户授权将 `poc/g5-delivery-ops` 合并至 `dev` 并做 `G1～G5` 全量 `W` 集成回归；
2. 授权进入正式研发前置设计（技术栈定稿 + 模块骨架 + `Omnia` Debian 迁移专题设计）。未获授权前不自动合并 `dev`、不改 N3710/J4125、不写业务代码。

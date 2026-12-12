# Nexvia — CURRENT_PLAN

版本：2026-12-12，PoC-00B-R 工程基线复审与修正完成；待 PoC-00C（暂缓，等待用户授权与前置条件确认）

## 当前任务

已完成 `miozen/nexvia` 仓库 `dev` 分支的 PoC-00B-R 复审修正：将初始导入包（commit `1c896eb`）`SHA256SUMS` 历史基线溯源校验与现行文档日常检查在 `scripts/check_docs.py` 及 `.github/workflows/docs-check.yml` 中解耦；保留原始 `SHA256SUMS` 与 `docs/history/*` 历史归档不变，同时保障 `DECISIONS`、`TECHNICAL_SELECTION`、`TECHNICAL_VALIDATION`、`ARCHITECTURE`、`AGENTS`、`DEVELOPMENT`、`POC_PLAN` 等现行文档可持续维护；补充针对性自测 `tests/test_check_docs.py` 并消除工程规范表述矛盾。N3710 实机初始化保持暂缓；未编写业务代码，未冻结待验证技术选型，未改动 J4125 与 Omnia 原仓。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档阶段；保留未决与未测试边界。
- [x] PoC-00 设计准备；N3710 与 J4125 双生产目标；Omnia dev 观察 SHA `78ad0860bf6959a59dc4211dd4a5f732a0156388`，迁移前需复核。
- [x] 正式基础 ISO 范围与 WSL/GitHub/实机调试方式。
- [x] PoC-00A 推荐工程规则、接力文件及导入包准备；本地 WSL 环境与 GitHub SSH 认证核查通过（不归档临时明细）。
- [x] 产品名称 Nexvia；独立仓库 `miozen/nexvia` 已建立（`main`/`dev`），WSL 工作目录 `~/projects/nexvia`。
- [x] PoC-00B：校验 `SHA256SUMS`（24/24）、核查文档/原型一致性、建立 `.gitignore`、建立 `scripts/check_docs.py` 与 `.github/workflows/docs-check.yml` 最小文档 CI、更新接力文档并梳理 PoC-00C 准入。
- [x] PoC-00B-R：分离初始导入提交 `1c896eb` 的 `SHA256SUMS` 溯源校验与现行文档日常检查（`--mode baseline` / `--mode current`），保障现行工程/设计文档可持续维护并保留 `SHA256SUMS` 与 `docs/history/*` 原样；补齐 `tests/test_check_docs.py` 针对性验证并统一 `AGENTS.md` / `DEVELOPMENT.md`（DEV v0.05）/ `README.md` / `HANDOFF.md` 规则口径。
- [ ] 仓库可见性最终确认：当前远端 `miozen/nexvia` 检测为 Public（`private: false`），待用户确认保持或改回 Private（本轮未擅自修改）。
- [ ] PoC-00C（暂缓）：经用户明确授权后准备 N3710 隔离实验机（控制台、安装/救援介质、隔离网段、标准 Debian 13 amd64 安装及版本/许可/只读硬件清单采集），形成 PoC-01 可部署前置。
- [ ] PoC-01～05：66 项技术验证（G1 10 + G2 12 + G3 14 + G4 15 + G5 15）全部未执行。
- [ ] 实施分期、代码开发、正式 ISO、双设备生产验收。

## 下一阶段 PoC-00C 任务及准入条件（暂缓，等待明确授权）

### 准入前置（进入 PoC-00C 前必须由用户确认）
1. **明确操作授权**：用户明确授权启动 PoC-00C 并允许对小马 V1 N3710 执行擦盘与标准 Debian 安装（不将“空闲设备”视为擦盘授权；J4125 保持生产不动）。
2. **仓库可见性确认**：用户确认 `miozen/nexvia` 保持 Public 或自行调整为 Private。
3. **N3710 现场条件**：确认原盘无可保留数据或已完成离线备份；确认本地物理显示器/键盘控制台及可启动安装/救援 U 盘就绪。
4. **隔离网络与网段核查**：核实现用 J4125（爱快）LAN 网段，避免与实验默认 LAN1 `10.10.10.0/24` 或实验管理网段冲突；确认测试电脑专用有线口/USB 网卡及独立测试终端接线条件，严禁向生产网络发送 DHCP/RA 或将生产与实验网桥接。
5. **联动调试边界确认**：确认 WSL ↔ N3710 仅通过受限实验管理通道 SSH/SCP 访问，不修改 Windows/WSL 或 J4125 网络设置。

### PoC-00C 核心任务范围（对应 `POC_PLAN.md §4/§5/§10.4/§12.3/§14` 与 `TECH §12.5 G0`）
1. 获取官方 Debian 13 amd64（Trixie）安装镜像、`SHA512SUMS` 及官方签名并完成校验，登记精确镜像版本、来源 URL 与校验值。
2. 准备并验证离线救援/安装介质及可用恢复方案（替代 VM 快照的实机恢复基线）。
3. 在隔离条件下为 N3710 安装纯净标准 Debian 13 amd64，执行 `POC_PLAN §4` 只读硬件与网口清单采集（CPU、内存、存储、PCI ID、Realtek 网卡驱动/固件、脱敏 MAC 与物理口位置映射、UEFI/BIOS 来电自启支持、`/dev/net/tun`）。
4. 建立并验证 WSL ↔ N3710 受限实验 SSH/staging 通道及本地控制台基础回退路径，完成首次受控连通与脱敏信息回收；不提前写入业务代码或创建产品组件框架。
5. 完善 G0 剩余基线记录（Omnia dev 观测 SHA 归档核对与许可缺口标注、G1 候选系统包来源/版本/许可登记、`poc/g1` 与脱敏 `evidence/` 结构约定），确认无阻塞后才申请进入 PoC-01（G1 10 项）。

## 精确下一步

等待用户确认仓库可见性（Public/Private），并在准备就绪时按上述 PoC-00C 准入条件给出实机初始化授权。在未获 PoC-00C 授权前，不操作 N3710/J4125、不修改 Omnia 原仓、不冻结技术候选、不提前编写业务代码。

# Nexvia — CURRENT_PLAN

版本：2026-12-12，PoC-00C-W 本地实验环境能力探测、分支规范落地与 66 项验证分级完成；待按授权在 `poc/g1-network` 启动首批 PoC-01（G1 `W` 子项）

## 当前任务

已完成 `miozen/nexvia` `dev` 分支的 **PoC-00C-W**：落实单仓库模块化 Git 分支管理规范（`POC-D11`），完成 `TECH §12.5` 全部 66 项专项验证的 `W`/`V`/`H`/`P` 四级环境分级（新增 [POC_VALIDATION_MATRIX.md](POC_VALIDATION_MATRIX.md)，`POC-D12`），实测 WSL2 本地隔离实验能力（`unshare -Ur`/`unshare -n` 无特权多命名空间、veth/bridge/VLAN/双栈策略路由/`nftables`/TUN/`dnsmasq` 与 Docker 运行状态，明确 WSL 限制与缺失工具），并制定下一轮 `poc/g1-network` 首批 PoC-01 本地 G1 验证任务。N3710 擦盘、Debian VM 创建与业务代码开发均未开始。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档阶段；保留未决与未测试边界。
- [x] PoC-00 设计准备；N3710 与 J4125 双生产目标；Omnia dev 观察 SHA `78ad0860bf6959a59dc4211dd4a5f732a0156388`，迁移前需复核。
- [x] PoC-00A / PoC-00B / PoC-00B-R：本地 WSL/SSH 核查、仓库初始化、`.gitignore`、`SHA256SUMS` 初始导入基线（`1c896eb`）与现行文档分离校验、`tests/test_check_docs.py` 自测及最小 CI 完成。
- [x] PoC-00C-W：落实 Git 分支管理规范（`POC-D11`）、完成 66 项 `W`/`V`/`H`/`P` 环境分级（`POC-D12`、`POC_VALIDATION_MATRIX.md`）、完成 WSL2 本地实验能力探测并确定首批 PoC-01（`poc/g1-network`）验证方案。
- [ ] 仓库可见性最终确认：当前远端 `miozen/nexvia` 仍为 Public（`private: false`），待用户确认保持或改回 Private（本轮未擅自修改）。
- [ ] PoC-01 首批本地验证（`poc/g1-network`，待用户授权启动）：在 WSL2 `unshare -Ur`/`unshare -n` 隔离环境中执行 `T01-01`、`T01-02`、`T01-03`、`T01-06`、`T03-01`、`T01-09` 的 `W` 可测子项，输出脱敏证据并经测试/CI/审查后合入 `dev`。
- [ ] PoC-00C-V（按需，暂缓）：引入标准 Debian 13 amd64 隔离 VM，补齐 `systemd-networkd`、`pppd`、PPPoE/PD、Docker+TUN 共存及 `V` 级验证。
- [ ] PoC-00C-H（原 PoC-00C，暂缓）：经用户明确授权后准备 N3710 隔离实机（控制台、安装/救援介质、不冲突网段、标准 Debian 13 安装与只读硬件清单）；J4125 生产保持不动。
- [ ] PoC-01～05：66 项技术验证（G1 10 + G2 12 + G3 14 + G4 15 + G5 15）全部未正式执行，模拟通过不等于实机/生产通过。

## 下一阶段任务及准入条件（PoC-01 首批 `poc/g1-network` 与暂缓的 `PoC-00C-H`）

### 一、首批 PoC-01 本地 G1 验证（`poc/g1-network`，待明确授权开始）
- **准入前置（`G0-W` 已满足）**：
  1. 用户明确授权从 `dev` 创建临时分支 `poc/g1-network` 启动 PoC-01 首批 `W` 子项实验（本轮未提前创建该分支）。
  2. 保持严格隔离约束：仅使用 `unshare -Ur`/`unshare -n` 隔离命名空间（无 `sudo`、不改宿主网络/路由/防火墙/DNS/全局 `sysctl`），不编写正式业务代码、不冻结候选技术栈。
  3. 仅在实验确有需要时评估并记录轻量测试/抓包辅助工具（如 DHCP 探针或 `tcpdump`/`conntrack`/`dig`），不提前安装全套 G2–G5 开发栈。
- **执行目标**：详见 `docs/POC_PLAN.md` §19.3（涵盖 `T03-01`、`T01-06`、`T01-01`、`T01-02/03`、`T01-09` 的 `W` 隔离可测子项及 `poc/g1/`、`evidence/poc-01/` 脱敏留痕）。

### 二、N3710 物理机准备（`PoC-00C-H`，暂缓，等待明确授权）
1. **明确操作授权**：用户明确授权允许对小马 V1 N3710 执行擦盘与标准 Debian 13 安装（J4125 保持生产不动）。
2. **N3710 现场条件**：确认原盘无可保留数据或已完成离线备份；确认本地物理显示器/键盘控制台及可启动安装/救援 U 盘就绪。
3. **隔离网络与网段核查**：核实现用 J4125（爱快）LAN 网段，避免与实验默认 LAN1 `10.10.10.0/24` 或实验管理网段冲突；确认测试电脑专用有线口/USB 网卡及独立测试终端接线条件，严禁向生产网络发送 DHCP/RA。
4. **验证清单**：按 `POC_PLAN.md §4/§5/§10.4` 验证 Debian 13 镜像与签名、采集只读硬件/驱动/网卡清单、建立 WSL ↔ N3710 受限实验管理通道及恢复介质。

## 精确下一步

等待用户确认仓库可见性（Public/Private），并授权按 `docs/POC_PLAN.md` §19.3 从 `dev` 拉出 `poc/g1-network` 开展 PoC-01 首批本地 `W` 子项验证（或在具备现场条件时另行授权 `PoC-00C-H`）。在未获进一步授权前，不创建任务分支、不操作 N3710/J4125、不冻结技术候选、不编写业务代码。

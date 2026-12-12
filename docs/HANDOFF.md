# Nexvia — HANDOFF

日期：2026-12-12
阶段：PoC-00C-W（WSL2 本地实验能力探测、分支规范落地与 66 项 `W`/`V`/`H`/`P` 分级完成；待授权启动 `poc/g1-network`）。

## 事实及证据
- **设计基线**：PRODUCT_REQUIREMENTS V0.75 / UI_SPECIFICATION v0.39 / ARCHITECTURE v0.07 / TECHNICAL_SELECTION v0.06 / POC_PLAN v0.12 / DEVELOPMENT DEV v0.06；12 模块、91 编号（89 现行/迁移、2 预留 EXT-04/05）、77 导航原型页面。66 项专项测试（G1 10 + G2 12 + G3 14 + G4 15 + G5 15）、12 AT、12 TV 均未正式执行；HTML 原型未完成真实浏览器视觉/交互验收。
- **Git 分支规范落地（`POC-D11`）**：在 `AGENTS.md`、`docs/DEVELOPMENT.md`（DEV v0.06 §3）及 `docs/DECISIONS.md` 明确单仓库模块化架构、`main`/`dev` 角色、按任务建立 `poc/*`/`feature/*`/`fix/*`/`release/*`/`hotfix/*` 临时分支、不按页面拆分且不提前全量建分支、多机多 AI 延续同一任务分支、合入 `dev` 前后验证及分支隔离不替代架构隔离。
- **66 项验证分级完成（`POC-D12`）**：新增 `docs/POC_VALIDATION_MATRIX.md`，按 `W`（WSL2 隔离，含预演子项 64 项）/ `V`（标准 Debian VM，必测 66 项）/ `H`（物理机 N3710/J4125，必测 66 项）/ `P`（真实宽带/生产等效，必测 17 项）完成全部 66 项分类，未修改原有编号、Gate 主归属或验收标准。
- **WSL2 本地实验能力探测（`POC_PLAN.md §19.1`，不记录个人主机明细）**：
  - 内核 `6.6.87.2-microsoft-standard-WSL2` 支持 `NET_NS`、`VETH`、`BRIDGE`（含 `vlan_filtering`）、`VLAN_8021Q`、`NF_TABLES`、`NF_CONNTRACK`、`NFT_CT`、`NFT_NAT`、`TUN`（`/dev/net/tun`）、双栈策略路由与 `PPP`/`PPPOE`。
  - 在无特权 `unshare -Ur`/`unshare -n` 隔离环境下实测通过：多命名空间 `veth` 互通、`bridge vlan_filtering 1` + `8021q` VLAN、IPv4/IPv6 策略路由与 `fwmark`、`nftables`（`filter` + `ct state` + `masquerade` + `interval set`）、`ip tuntap`、命名空间内 `sysctl`（宿主 `net.ipv6.conf.all.forwarding=0` 保持未改）、`dnsmasq` 2.90 绑定 `10.10.10.1:53/67` 与 UDP DNS 查询；Docker 29.1.3 运行中。
  - **WSL 限制/失败/未测**：无免密 `sudo`，非 root 下 `ip netns add` 因 `/run/netns` 权限拒绝失败（由 `unshare -Ur`/`unshare -n` 替代）；Ubuntu 24.04 非 Debian 13 ABI；`systemd-networkd` 在宿主 `inactive`；`pppd`、`conntrack` CLI、`tcpdump`、`dig`、`iperf3`、`unbound`、`dnsdist`、`systemd-nspawn`、`debootstrap`/`mmdebstrap`、`go` 未安装且未执行实测；无物理口/LED/UEFI/真实 PD/断电能力。
- **基线与自测保障**：`scripts/check_docs.py`（`--mode baseline` 追溯 `1c896eb` 与 `SHA256SUMS`，`--mode current` 检查 30 项必需文件、`docs/history/*` 保留、UTF-8、凭据、链接、3 份 HTML 原型及 66 项矩阵完整性）与 `tests/test_check_docs.py`、`docs-check.yml` 保持生效。
- **物理与外围边界**：N3710、J4125、宿主网络及 `miozen/Omnia`（参考 `dev` SHA `78ad0860bf6959a59dc4211dd4a5f732a0156388`）均未改动；无业务代码，无技术选型冻结。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），WSL 本地工作树 `~/projects/nexvia`。
- 仓库可见性提醒：`miozen/nexvia` 仍为 `public`（`private: false`），本轮未擅自修改，待用户确认。
- 分支基线：`main` / `origin/main` 位于 `1c896eb`；`dev` 历史依次为 `1c896eb` → `5ec22e1`（PoC-00B）→ `4fa5a2e`（PoC-00B-R）→ 本轮 PoC-00C-W 提交（不自引用当前提交 SHA，实际 `origin/dev` HEAD 与 CI 结果以六部分汇报为准）。未提前创建 `poc/g1-network` 或其他任务分支。

## 当前阻塞及下一步
- 待用户确认：
  1. `miozen/nexvia` 仓库可见性（保持 Public 或改为 Private）；
  2. 是否授权从 `dev` 拉出 `poc/g1-network` 启动 PoC-01 首批本地 G1 验证（`T03-01`、`T01-06`、`T01-01`、`T01-02/03`、`T01-09` 的 `W` 隔离可测子项，见 `docs/POC_PLAN.md §19.3`）。
- `PoC-00C-V`（Debian 13 VM）按需引入；`PoC-00C-H`（N3710 实机）继续暂缓待明确授权；`W`/`V` 模拟结果不得替代 `H`/`P` 最终验收。

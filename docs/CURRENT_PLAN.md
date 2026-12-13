# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 PoC-02 G2 `sing-box v1.15.0-beta.1` `W` 重测并在 N3710 完成 `PoC-02V/H` 套件与二进制下发校验，等待用户于 N3710 以 `sudo` 执行实机联合测试

## 当前任务

在分支 `poc/g2-tproxy`（基于已合入的 `dev` `2198df2`）按用户最新确认执行 **PoC-02 `1.15` 升级复测与 `PoC-02V/H` N3710 实机准备**：
1. **已落盘工程确认（`POC-D18`）**：
   - 仓库可见性：`miozen/nexvia` 确认保持 `public`；
   - `Omnia` 归属与迁移授权：用户明确 `miozen/Omnia` 为自有项目，后续在合适阶段独立设计 OpenWrt→Debian 整体迁移方案（当前原仓保持只读不动）；
   - 核心候选测试版本：依用户确认采用 **`SagerNet/sing-box` `v1.15.0-beta.1`**（latest 1.15 pre-release，`go1.27.5` `CGO: disabled`，构建 `Tags` 不再包含 `with_gvisor`，包 SHA256 `de79d0b54d1e633072b97500d914ee22917cbe5cd328b01a1d2a74dc6cc1d686`，二进制 SHA256 `25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645`）开展 G2 验证（生产最终定版留待 G5）。
2. **`sing-box v1.15.0-beta.1` `W` 复测通过（`POC02-W-20261213T014138Z`）**：
   - `Omnia dev` `main-profile.json`（剥离 `x_rule` + 补齐 `"🍭 手动选择"`）通过 `sing-box 1.15.0-beta.1 check`（`rc=0`）；
   - [run_g2_w.py](../poc/g2/run_g2_w.py) 10 项 22 用例全部命中（9 `W-PASS` + 1 `PARTIAL` `T02-08`，宿主不变性 `True`）。
3. **N3710 `PoC-02V/H` 已就绪（`~/nexvia-lab/staging/`）**：
   - 已核实 N3710 Debian 13 内核具备 `nft_fib_inet.ko.xz` 且 `systemd-networkd 257.13` 支持 `[RoutingPolicyRule] FirewallMark=`；
   - 已编写 [run_poc02_vh.py](../poc/n3710/run_poc02_vh.py) 并经 [deploy_roundtrip.py](../poc/n3710/deploy_roundtrip.py) + `scp` 上传全部脚本与 `sing-box v1.15.0-beta.1` 至 N3710（远端 `sha256sum -c` 通过）。

## 状态

- [x] 产品需求 V0.75、UI v0.39、ARCH v0.07、TECH v0.06 文档基线；`miozen/nexvia` 保持 `public`（已确认）。
- [x] PoC-00A / PoC-00B / PoC-00B-R / PoC-00C-W / PoC-01A / PoC-01B-W / PoC-00C-H / PoC-01V/H 完成并合入 `dev`（`2198df2`）。
- [x] PoC-02 G2 上游版本/许可核查、`v1.14.9` & `v1.15.0-beta.1` `W` 隔离全套实测，以及 `PoC-02V/H` N3710 套件下发与校验。
- [ ] **正在执行：PoC-02V/H（N3710 Debian 13 实机 G2 联合测试）**——等待用户于 `nexvia-lab` 执行 `sudo python3 ~/nexvia-lab/staging/run_poc02_vh.py` 并回传结果。
- [ ] 尚未覆盖且保持追踪：G2 `V`/`H` 实机回传收尾、真实宽带 `P`、无外网冷重启自治、全部 G3（14 项含 PaoPaoDNS/Sub-Store/cloudflared/Docker 业务流隔离）、G4（Go/Vue/SQLite/Omnia 独立迁移详细设计）、G5（ISO/升级/容量/J4125 `H(双机)`）；未开始正式业务代码。

## 精确下一步

1. 用户在 N3710（`nexvia-lab`，保持当前 `enp1s0↔enp2s0` 铜缆对插及 `enp4s0` 管理口不变）执行 `sudo python3 ~/nexvia-lab/staging/run_poc02_vh.py` 并将终端输出交回；
2. 回收 N3710 `poc-02vh.{json,md}` 脱敏证据、核验 `VH-G2-01`～`06` 全量通过（关闭 `T02-08` `PARTIAL`）并审查/回归后按流程合入 `dev`，准备 G3 阶段。

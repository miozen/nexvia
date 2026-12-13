# Nexvia — HANDOFF

日期：2026-12-13
阶段：PoC-02 G2 `sing-box v1.15.0-beta.1` `W` 复测通过，`PoC-02V/H` N3710 实机套件下发校验就绪（分支 `poc/g2-tproxy`）。

## 事实及证据
- **用户最新授权与基线确认（`POC-D18`）**：
  - `miozen/nexvia` 确认保持公开（`public`）；
  - `miozen/Omnia` 确认归属用户本人，授权后续面向 Debian 独立迁移移植设计（具体实现另行讨论，当前原仓仍只读不动）；
  - `sing-box` 采用最新 `1.15` 测试版 `v1.15.0-beta.1`（tar SHA256 `de79d0b54d1e633072b97500d914ee22917cbe5cd328b01a1d2a74dc6cc1d686`，二进制 SHA256 `25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645`，`go1.27.5 linux/amd64`，`CGO: disabled`，构建 `Tags` 不含 `with_gvisor`）。
- **PoC-02 `W` 双版本对照通过**：
  - `v1.15.0-beta.1` 重测（`POC02-W-20261213T014138Z`，[latest.md](../evidence/poc-02/latest.md)）：`T02-01`～`09`、`T02-12` 共 10 项 22 用例命中（9 `W-PASS` + 1 `PARTIAL` `T02-08`，宿主不变性 `True`）；`Omnia dev` 去 `x_rule` 模板通过 `sing-box 1.15.0-beta.1 check`（`rc=0`）；此前 `v1.14.9` 结果保留为 `POC02-W-20261213T013114Z`。
- **N3710 `PoC-02V/H` 下发校验完成（`10.10.10.107`）**：
  - 只读实查确认 N3710 `6.12.117+deb13-amd64` 已含 `nft_fib_inet.ko.xz`，`systemd-networkd 257.13` 手册含 `FirewallMark=`；Docker 当前 `active` 且 `br_netfilter` 的 `bridge-nf-call-iptables=1`（[run_poc02_vh.py](../poc/n3710/run_poc02_vh.py) 将临时置 `0` 实测关闭后真桥接 Hairpin NAT 与 TUN/Docker 共存并在结尾恢复现场）。
  - 已通过 [deploy_roundtrip.py](../poc/n3710/deploy_roundtrip.py) 与 `scp` 将 `run_poc02_vh.py`、前置脚本及 `sing-box v1.15.0-beta.1` 上传至 N3710 `~/nexvia-lab/staging/` 并通过 `sha256sum -c` 校验。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public` 已确认），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `2198df2`（CI `49050331379` 通过）；`poc/g1-network` = `a67056a`；当前任务分支 `poc/g2-tproxy`（最新提交与 CI 状态见本轮汇报）。

## 当前阻塞及下一步
1. 等待用户在 N3710（保持 `enp1s0↔enp2s0` 铜缆对插、`enp4s0` 管理口不动）运行 `sudo python3 ~/nexvia-lab/staging/run_poc02_vh.py`；
2. 回收证据与全绿确认后完成 G2 收尾、集成审查与合入 `dev`，随后进入 G3 阶段。

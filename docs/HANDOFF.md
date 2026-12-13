# Nexvia — HANDOFF

日期：2026-12-13
阶段：**`dev` 合并回归完成（`8df0e66`）且 `PoC-03` G3 上游核查与 WSL2 `W` 阶段 14/14 实测通过**（当前分支 `poc/g3-dns-components`，等待授权启动 N3710 `PoC-03V/H`）。

## 事实及证据
- **G2 并入 `dev` 与回归基线**：`poc/g2-tproxy`（`9c9f13f`）已合并至 `dev`（`8df0e66`）；`check_docs.py`（3 模式）、`unittest`（10/10）与 `poc/g1` + `poc/g2` `W` 全回归均通过，CI `49055154991` `success`。
- **G3 上游核查（`POC-D20`）**：
  - `kkkgo/PaoPaoDNS`：`GPL-3.0`，无 Release tag，官方 `docker-compose.yaml` 为 `sliamb/paopaodns:latest`（默认占 `53/5304/7889`、`IPV6=no`），须摘要锁版并重映射至 `127.0.0.1:5353`；
  - `sub-store-org/Sub-Store`：`AGPL-3.0`，最新 `2.44.51`（`sub-store.bundle.js` `sha256:4df04188177e01dc81ae1111bd489fd31931fccc23f24b35bb368418c5ab42e0`），仅作外部进程/容器集成；
  - `cloudflare/cloudflared`：`Apache-2.0`，`2026.12.0`（二进制 `sha256:55a73f40dfac9bee4a3bde8ff9364ba35816c4921adca949dc4fb9ba3ef`、`.deb` `sha256:463f9762f77350d19cccfa2e8a518f7d69465af9532ef68427c6d1f740c5417d`）；
  - `jeessy2/ddns-go`：`MIT`，`v6.18.2`；Debian `trixie` 官方源可用 `unbound 1.26.3-0+deb13u1` 与 `dnsdist 2.1.4-1~deb13u1`。
- **WSL2 `W` 阶段 14 项实测（[INDEX.md](../evidence/poc-03/INDEX.md) / [latest.md](../evidence/poc-03/latest.md)）**：
  - 运行编号：`POC03-W-20261213T053642Z`（`unshare -Urn` + `dnsmasq 2.90` + `sing-box v1.15.0-beta.1` + `Node.js v20`）；
  - **`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12` 全部 14/14 `W-PASS`，重复性复测（`--no-evidence`）与 `SIGTERM` 清理校验均通过，`Host invariance: True`**；
  - 关键边界：`dnsmasq --nftset` 仅在 `--server` 转发应答写入 `nftables` 集合；`sing-box 1.15` 含非 `local` DNS 时强制要求 `route.default_domain_resolver`。
- **剩余边界**：`PoC-03V/H`（N3710 Debian 13 真实 Docker `PaoPaoDNS`/`Unbound`/`dnsdist`/`chrony`/`cloudflared`/`Sub-Store`）、真实宽带（`P`）、冷重启自治、G4/G5 与 J4125（i226 / 16GB）双机验证待测；未写正式业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `8df0e66`；`poc/g1-network` = `a67056a`；`poc/g2-tproxy` = `9c9f13f`；当前任务分支 `poc/g3-dns-components`（提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权在 N3710 执行 **`PoC-03V/H` 实机验证**（授权安装 `unbound`/`dnsdist` 并拉取 `sliamb/paopaodns`/`Sub-Store`/`cloudflared` 测试制品）；
2. `PoC-03V/H` 完成后按授权合并 `poc/g3-dns-components` 至 `dev` 并推进 G4。

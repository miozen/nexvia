# Nexvia — HANDOFF

日期：2026-12-13
阶段：**PoC-03 G3 阶段（`W` 14/14 + N3710 Debian 13.8 `V/H` 6/6）全部实测通过**（分支 `poc/g3-dns-components`，等待合入 `dev` 及进入 G4 授权）。

## 事实及证据
- **G3 上游核查与制品锁定（`POC-D20`～`POC-D21`）**：
  - `kkkgo/PaoPaoDNS`：`GPL-3.0`，Docker Hub 受限时由官方 `public.ecr.aws/sliamb/paopaodns:latest` 拉取并锁定 `sha256:df0f5689934b3ebb757b7bce0590cd27b97ba23173908eb7205587859012e5c4`，仅映射 `127.0.0.1:5353`；
  - `sub-store-org/Sub-Store`：`AGPL-3.0`，`2.44.51`（`sub-store.bundle.js` `sha256:4df04188177e01dc81ae1111bd489fd31931fccc23f24b35bb368418c5ab42e0`），仅独立进程/容器隔离于 `127.0.0.1:3001`；
  - `cloudflare/cloudflared`：`Apache-2.0`，`2026.12.0`（二进制 `sha256:55a73f40dfac9bee4a3bde83d8e8ff9364ba35816c4921adca949dc4fb9ba3ef`）；
  - `jeessy2/ddns-go`：`MIT`，`v6.18.2`；Debian 13 `trixie` 实装 `unbound 1.26.3-0+deb13u1`、`dnsdist 2.1.4-1~deb13u1`、`nodejs 20.19.2+dfsg-1+deb13u3`（默认 53 服务已禁用）。
- **WSL2 `W` 阶段 14 项实测（[latest.md](../evidence/poc-03/latest.md)）**：`POC03-W-20261213T053642Z`，`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12` 全部 **14/14 `W-PASS`**，可重复与 `SIGTERM` 清理均通过，`Host invariance: True`。
- **N3710 `PoC-03V/H` 实机联合证据（[poc-03vh.md](../evidence/poc-03/poc-03vh.md)）**：
  - `POC03-VH-20261213T113339Z`（`enp1s0↔enp2s0` 真铜缆、`6.12.117+deb13-amd64`）：`VH-G3-01`～`06` **全部 6 组 `PASS`，`MGMT invariance: True`**；
  - 关键实机结论：Debian 13 `unbound` AppArmor 强制要求配置与 DoT 证书位于 `/etc/unbound/`；真实 `dnsmasq` + `dnsdist` + `unbound` DoT/CNAME/故障切换、真实 Docker `PaoPaoDNS` 停启恢复与 WAN 零暴露、`dnsmasq --nftset` + `sing-box` TUN + `Sub-Store` + 双出站死代理零降级、`chrony 4.6.1`/TLS 偏斜拒绝与 `cloudflared`/`DDNS` 严格 `WAN2` 均成立；
  - 实验后只读核查确认：`ip netns list` 为空、`enp4s0` `UP`、`53` 端口无占用、`/etc/unbound/nexvia-poc03-test` 已彻底清除（脱敏证据中已隐藏真实公网 IPv6 前缀）。
- **剩余边界**：真实宽带/单 `/64`/多终端（`P`）、无外网冷重启、G4/G5 与 J4125（i226 / 16GB）双机验证待测；未写正式业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `8df0e66`；`poc/g1-network` = `a67056a`；`poc/g2-tproxy` = `9c9f13f`；当前任务分支 `poc/g3-dns-components`（最新提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `poc/g3-dns-components` 合并至 `dev` 并做集成回归；
2. 授权启动 **G4（PoC-04：可观测、安全治理、Web 与更新/回滚前置验证，分支 `poc/g4-security-ops`）**。

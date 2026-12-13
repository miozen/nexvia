# Nexvia — HANDOFF

日期：2026-12-13
阶段：**`R1-A`（`3bdae7f`）与 `R1-B`（`05995f1`）均已合入 `dev`；本轮在 `feature/r1c-full-base-network` 完成 `R1-C：完整基础网络能力`（R1 基础路由三批次全部收口）并通过洁净 Debian 13 DEB E2E，具备合入 `dev` 并进入 `R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环` 的准入条件**。

## R1-C 实际成果与可核实证据

- **核心工程落地（后端真实渲染/预检/执行 + REST API + 12 个真实 Vue 3 业务页面）**：
  - `internal/domain/{network.go,policy_security.go,dns.go}`：补齐 IPv6-PD/RA 字段、D79/R08 静态默认路由与 `DefaultWAN` 冲突拦截、多 WAN 健康探测、`LineRule`/`ACLRule` CIDR+端口、`StaticNeighbor`、`AccessRestriction`、`ConnLimitPerIP`、`DNSResolvePolicy` 及 `RebindProtection`/`EnableDNSSEC`/`BlockExternalDNS53`。
  - `internal/adapter/{render.go,exec.go,render_test.go}`：补齐 802.1Q VLAN `.netdev`/父口/网桥绑定、IPv6-PD/RA 渲染、静态路由与静态邻居 `[Neighbor]`、多 WAN 主备与严格线路 `Type=blackhole`、`nftables` 前置立即断流 ACL/访问限制/动态连接限流/`prerouting_dnat`+`ct mark 0x40`+Hairpin NAT/外部 53 防护、`dnsmasq` 重绑定保护/域名拦截/解析策略、`unbound` DNSSEC，以及真实 `iproute2` JSON 读取（`ReadRoutes`、`ReadNeighbors`）。
  - `cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`：新增 `GET /api/v1/network/routes`（`NET-08`）与 `GET /api/v1/security/neighbors`（`SEC-05`）。
  - `web/src/core/{types.ts,FullBaseNetworkPanel.vue}`、`web/src/App.vue`：落地全部 12 个真实业务页（`NET-04`/`06`/`07`/`08`、`POL-02`/`03`、`SEC-02`/`04`/`05`/`06`/`07`、`DNS-04`/`06`），零占位、零样例、零外部 CDN。
- **实测验证证据**：
  - Go `-race` 测试（`golang:1.26-bookworm`）：全部 17 个 Go 包 **PASS**（含 `TestR1CFullBaseNetworkRenderersAndValidation`）。
  - Vue 3 离线构建：`npm run typecheck && npm run build` + 零外部 CDN 检查 **PASS**。
  - DEB 制品：`nexvia-base_0.8.0-r1c_amd64.deb`（`7.8M`，SHA256 `06345c72681a4917e3bec6911af5f06d481d4fa3c073daa5f1f6ab173d354d29`）、`nexvia-omnia_0.3.0_amd64.deb`（`2.8M`，SHA256 `f1bf15503dd18026b5d188fa7b94525790b93cf5bd4d3da2aa4a5c108c616790`）。
  - **洁净 Debian 13 容器实装 E2E**（`debian:trixie` + `--cap-add=NET_ADMIN`）：`packaging/deb/verify_r1c_debian_e2e.sh` **PASS（`R1C_CLEAN_DEBIAN13_DEB_E2E: PASS`）**——验证 13 个 `/etc/` 配置文件落盘、`nft -c -f` / `dnsmasq --test` / `dnsdist --check-config` / `sysctl -p` / `nft -f` 实装、内核 `nft list table inet nexvia_base` 含 DNAT 与 ACL 规则、以及 `GET /api/v1/network/routes` 与 `GET /api/v1/security/neighbors` 真实 `iproute2` 回读。
  - 文档校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。
- **尚未完成的范围（不夸大）**：
  - 物理机（N3710/J4125）真实宽带/VLAN/IPv6-PD/物理网口验收仍为 `待实机`；
  - `OBJ-01`～`08`（含 `OBJ-08` 国内 IP 地址库）、`OVW-01`～`09` 完整概览聚合、`SYS-01`/`02`/`09`/`11` 完整运维页安排在 **`R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `05995f1`（已合入 `R1-A` + `R1-B`）；当前分支 `feature/r1c-full-base-network`（提交与推送状态见本轮汇报第五部分）。

## 下一步与准入结论

- **`R2` 准入结论**：**READY**（R1-A/R1-B/R1-C 全部基础网络、安全与基础 DNS 闭环均已通过洁净 Debian 13 DEB E2E）。
- **唯一推荐下一步（待授权）**：将 `feature/r1c-full-base-network` 合入 `dev` 后切出 `feature/r2-objects-overview-sys` 启动 **`R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环`**；不提前切 release 分支，不擦盘 N3710，不操作 J4125。

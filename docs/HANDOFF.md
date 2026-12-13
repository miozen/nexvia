# Nexvia — HANDOFF

日期：2026-12-13
阶段：**`R1-A` 已合入 `dev`（`3bdae7f`）；本轮在 `feature/r1b-min-base-routing` 完成 `R1-B：最小基础路由运行闭环` 并通过洁净 Debian 13 DEB E2E，具备合入 `dev` 并进入 `R1-C：完整基础网络能力` 的准入条件**。

## R1-B 实际成果与可核实证据

- **核心工程落地（后端真实渲染/执行 + REST API + 真实 Vue 3 配置表单同步闭环）**：
  - `internal/domain/{network.go,policy_security.go,dns.go}`：补齐 WAN PPPoE 凭据/静态网关/光猫 CIDR 校验、LAN 成员口/DHCP 地址池范围/静态保留 MAC+IP 校验、`NATRule`（`exempt`/`snat`/`masquerade`）与 `LocalDNSRecord`（`A`/`AAAA`/`CNAME`）。
  - `internal/adapter/{render.go,exec.go,render_test.go}`：补齐 LAN `.netdev` 建桥与成员口绑定、WAN DHCP/PPPoE/Static `.network`、`/etc/ppp/peers/nexvia-*` 与 `0600` `/etc/ppp/chap-secrets`、`dnsmasq` 按 LAN DHCP 池/静态保留/CNAME、`dnsdist` 2.1.4 配置、`nftables` 自定义 NAT + `ppp*` MSS/NAT，并在 `SystemApplier.Apply` 中真实执行 `nft -c -f`、`dnsmasq --test`、`dnsdist --check-config` 预检及 `ethtool -p` 网卡定位（不支持硬件如 `r8169` 明确提示）。
  - `cmd/nexvia-ctl/main.go`、`cmd/nexvia-api/main.go`、`api/openapi.yaml`：新增 `POST /api/v1/network/interfaces/locate`、`GET /api/v1/network/dhcp/leases`，首次初始化默认生成 `.100–.199` DHCP 地址池。
  - `web/src/core/{types.ts,BaseRoutingPanel.vue}`、`web/src/App.vue`：落地 9 个真实业务配置页面（`NET-01`/`02`/`03`/`05`、`SEC-01`/`03`、`DNS-01`/`03`/`05`）与 120s 试生效倒计时确认弹窗，零硬编码样例、零外部 CDN。
- **实测验证证据**：
  - Go `-race` 测试（`golang:1.26-bookworm`）：全部 17 个 Go 包 **PASS**（含 `TestR1BMinBaseRoutingRenderers`）。
  - Vue 3 离线构建：`npm run typecheck && npm run build` + 零外部 CDN 检查 **PASS**。
  - DEB 制品：`nexvia-base_0.7.0-r1b_amd64.deb`（`7.8M`，SHA256 `817925bd7be4864ac9db047c7c297b087ed9a1ba2ad1665d433ff1111803b7f8`）、`nexvia-omnia_0.3.0_amd64.deb`（`2.8M`，SHA256 `ece11a69da41bce0730740e238aa150a1b242fb82030cff375fcad2962c797ae`）。
  - **洁净 Debian 13 容器实装 E2E**（`debian:trixie` + `--cap-add=NET_ADMIN`）：`packaging/deb/verify_r1b_debian_e2e.sh` **PASS（`R1B_CLEAN_DEBIAN13_DEB_E2E: PASS`）**——验证真实 `nft -c -f`、`dnsmasq --test`、`dnsdist --check-config`、`sysctl -p`、`nft -f` 实装、11 个 `/etc/` 配置文件与 `0600` `chap-secrets` 落盘、`GET /config/base`、`/network/dhcp/leases` 与 `/network/interfaces/locate`。
  - 文档校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。
- **尚未完成的范围（不夸大）**：
  - 物理机（N3710/J4125）真实宽带拨号、物理网桥转发与冷启动自启仍待实机验收（`待实机`）；
  - 双栈 IPv6-PD、VLAN、静态路由、多 WAN 主备与线路分流、自定义 ACL、端口映射 DNAT/Hairpin、ARP/NDP 邻居、访问限制、高级安全及 DNS 策略/安全安排在 **`R1-C：完整基础网络能力`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `3bdae7f`（已合入 `R1-A`）；当前分支 `feature/r1b-min-base-routing`（提交与推送状态见本轮汇报第五部分）。

## 下一步与准入结论

- **`R1-C` 准入结论**：**READY**。
- **唯一推荐下一步（待授权）**：将 `feature/r1b-min-base-routing` 合入 `dev` 后切出 `feature/r1c-full-base-network` 启动 **`R1-C：完整基础网络能力`**（或按需先在隔离 N3710 对 `nexvia-base_0.7.0-r1b_amd64.deb` 开展最小基础路由实机预演）；不提前切 release 分支，不擦盘 N3710，不操作 J4125。

# Nexvia — HANDOFF

日期：2026-12-13
阶段：**已完成 `R1-A：真实执行基础与首次访问`（分支 `feature/r1a-exec-foundation`），具备进入 `R1-B：最小基础路由运行闭环` 的准入条件**。

## R1-A 实际成果与可核实证据

- **核心工程落地**：
  - `internal/ipc/ipc.go`：新增 `AllowedGIDs` 与 `SocketGroup`（`root:nexvia` `0660` UDS `SO_PEERCRED` 合法身份白名单）。
  - `internal/adapter/exec.go` + `exec_test.go`：实现真实 Linux `SystemApplier`（`nft -c -f` 预检、原子写 `/etc/{systemd/network,nftables.d,unbound/unbound.conf.d,dnsmasq.d,sysctl.d}`、失败自动快照回滚、实读 `/proc`/netlink/systemd 运行态）。
  - `internal/store/store.go`、`internal/tx/tx.go`、`cmd/nexvia-ctl/main.go`、`cmd/nexvia-rescue/main.go`：落地候选/已应用/已验证/最近有效四态边界（真实应用成功前绝不覆盖 `last_good`），`begin_trial` 触发独立 `systemd-run`/分离 `nexvia-rescue` 看门狗，超时或重启由 `nexvia-rescue` 真实重渲染并重载 Linux 配置。
  - `internal/auth/{auth.go,store.go,tls.go,persistent_test.go}`、`cmd/nexvia-api/main.go`、`web/src/core/InitWizard.vue`、`web/src/App.vue`：落地 SQLite WAL 持久用户/会话/审计/初始化状态、自签 ECDSA P-256 LAN HTTPS 证书、拒绝 `0.0.0.0`/`::` 绑定、静态 SPA 挂载及首次初始化向导与实时运行态展示。
  - `packaging/deb/build_debs.sh`、`packaging/deb/verify_r1a_debian_e2e.sh`：补齐 `nexvia-base` Debian 13 依赖闭环、`postinst` 创建非特权 `nexvia` 系统用户/组、`nexvia-api.service` 非特权硬化（`User=nexvia`/`NoNewPrivileges=yes`/`CapabilityBoundingSet=`/`-web-dir`/`-tls-auto`）与 `nexvia-rescue-boot.service`。
- **实测验证证据**：
  - Go `-race` 测试（`golang:1.26-bookworm`）：`go test -race -count=1 ./internal/... ./cmd/...` 全部 17 个 Go 包 **PASS**（含 3 项新增 R1-A 测试）。
  - Vue 3 离线构建：`npm run typecheck && npm run build` + 零外部 CDN 检查 **PASS**。
  - 制品构建：`nexvia-base_0.6.0-r1a_amd64.deb`（`7.8M`，SHA256 `b601f90caf56ef181b72b1b85826a6689bf9c10b2cfbf74b026ea429d3754beb`）、`nexvia-omnia_0.3.0_amd64.deb`（`2.8M`，SHA256 `c03aafeacbe3d4a7f9934b59ecd0249866a805f20e3d3c84d3529c054934261f`）。
  - **洁净 Debian 13 容器实装 E2E**（`debian:trixie` + `--cap-add=NET_ADMIN`）：`packaging/deb/verify_r1a_debian_e2e.sh` **PASS**（`R1A_CLEAN_DEBIAN13_DEB_E2E: PASS`）——验证了真实 `apt-get install` 依赖闭环、零 Omnia/Docker、`uid=nexvia` 跑 `nexvia-api` over HTTPS、`nft -c -f` + `nft -f` 真实加载、首次初始化写入 `/etc/`、重启持久化登录、以及 2s 独立 `nexvia-rescue` 真实恢复 `/etc/systemd/network/20-nexvia-br_lan1.network` 回 `10.10.10.1/24`。
  - 文档完整性校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。
- **尚未完成的真实范围（不夸大）**：
  - 实体物理机（N3710/J4125）正式产品验收仍为 `0/89`（仅完成洁净 Debian 13 容器级 DEB 实装 E2E，不等于物理机验收通过）。
  - 基础路由业务能力（WAN DHCP/PPPoE/静态、LAN 网桥 `.netdev` 与成员口、DHCP 池、NAT/ACL/DNS 真实配置表单与页面）尚未进入完成态，安排在 **`R1-B：最小基础路由运行闭环`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 分支：`feature/r1a-exec-foundation`（基于 `dev` `2946560`），提交与远程推送状态见本轮汇报第五部分。

## 下一步与准入结论

- **`R1-B` 准入结论**：**READY**（R1-A 真实执行框架、四态边界、120s 真实回退、持久化初始化、非特权权限隔离、LAN HTTPS 与洁净 Debian 13 DEB 闭环均已实测通过）。
- **唯一推荐下一步**：经审查将 `feature/r1a-exec-foundation` 合入 `dev` 后，切出 `feature/r1b-min-base-routing` 启动 **`R1-B：最小基础路由运行闭环`**；不提前切 release 分支，不擦盘 N3710，不操作 J4125。

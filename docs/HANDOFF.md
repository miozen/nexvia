# Nexvia — HANDOFF

日期：2026-12-14
阶段：**`R1-A`～`R3` 均已合入 `dev`（`53a5bed`）；本轮在 `feature/r4-policy-components-omnia` 完成 `R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环` 并通过洁净 Debian 13 双包实装 E2E，全部 89 项正式产品功能已清零共用概览卡占位与样例数据，具备合入 `dev` 并进入 `R5：最终 DEB/ISO 交付与双机产品验收` 的准入条件**。

## R4 实际成果与可核实证据

- **核心工程落地（后端真实执行/守护 + REST API 代理层 + 20 个真实 Vue 3 页面）**：
  - `internal/domain/{policy_security.go,network.go}` & `internal/adapter/render.go`：落地 `POL-01`（双栈 `cn_ip_v4`/`cn_ip_v6` + `level1_mark_v4/v6` 跳转链 `meta mark set 0x10`）、`POL-04`（`CustomPathRule` 双栈自定义路径前置渲染）、`POL-05`（本机与更新双出站校验）与 `POL-06`（应急直连开关与实时路径推演）。
  - `internal/components/{exec.go,exec_test.go}`：落地 `SYS-03`（dpkg/systemd/UDS 实探、1024 MiB 磁盘保护、本地仓 DEB 真实 `dpkg -i`/`dpkg -r` 安装卸载与缓存清理）、`SYS-04`（Docker 自动写 `/etc/sysctl.d/99-nexvia-docker.conf` `bridge-nf-call-iptables = 0`）、`DNS-02`（PaoPaoDNS）与 `EXT-01`～`03`（Sub-Store/cloudflared Token 掩码/DDNS RFC 6598 CGNAT 告警）。
  - `internal/omnia/{supervisor.go,supervisor_test.go,daemon.go}` & `cmd/nexvia-omnia/main.go`：落地 `SingBoxSupervisor` 进程守护与状态回读、远程 HTTP/HTTPS 订阅拉取（支持 `strict_proxy` 零静默降级）、`PolicyGroup`/`ProxyDNS`/`Notify` 独立持久化（D75）及 `-socket-group nexvia` 权限协作。
  - `cmd/nexvia-ctl/main.go`（`0.7.0-r4`）、`cmd/nexvia-api/main.go`（`0.9.0-r4`）、`api/openapi.yaml`：新增 `/api/v1/policy/diagnose`、`/api/v1/components/{configure,install,uninstall}` 及完整 `/api/v1/omnia/*` UDS 代理层（未装 Omnia 时返回 `503 omnia_not_installed`）。
  - `web/src/core/{PolicyControlPanel.vue,ComponentsExtPanel.vue}`、`web/src/modules/omnia/{OmniaWorkspace.vue,OmniaMount.vue}`、`web/src/App.vue`：落地 `POL-01`/`04`/`05`/`06`、`SYS-03`/`04`、`DNS-02`、`EXT-01`～`03` 与 `PRO-01`～`10` 共 20 个真实页面，彻底移除 `OmniaWorkspace.vue` 原有硬编码样例节点与 `HEALTHY` 占位，全量 89 项正式功能零占位。
- **实测验证证据**：
  - Go `-race` 测试（`golang:1.26-bookworm`，`go test -race -count=1 -p 4 ./internal/... ./cmd/...`）：全部 18 个 Go 包 **PASS**。
  - Vue 3 离线构建：`npm run typecheck && npm run build` + 零外部 CDN 检查 **PASS**。
  - DEB 制品：
    - `nexvia-base_0.11.0-r4_amd64.deb`（`9.2M`，SHA256 `15efe8cda66eb078e65f2b2500a54121ab1880d06f1fb2ad782a3840437cffd7`）
    - `nexvia-omnia_0.4.0-r4_amd64.deb`（`3.8M`，SHA256 `b322790d4e4b29e645ec033d6902b9be486e8a564ff337676c6549a8a55396f5`）
  - **洁净 Debian 13 容器双包实装 E2E**（`debian:trixie` + `--cap-add=NET_ADMIN`）：`packaging/deb/verify_r4_debian_e2e.sh` **PASS（`R4_CLEAN_DEBIAN13_DUAL_DEB_E2E: PASS`）**——先单装 `nexvia-base` 验零可选组件（`/api/v1/omnia/health` 返回 503）及内核 `nftables` `cn_ip_v4`/`mark 0x10`/路径推演/Docker sysctl/DDNS CGNAT；再经 `SYS-03` 本地仓安装 `nexvia-omnia` 验 `PRO-01`～`10` 全栈；最后卸载 `nexvia-omnia` 验基础路由零影响。
  - 文档校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。
- **尚未完成的范围（不夸大）**：
  - 物理机（N3710/J4125）实机验收仍为 `待实机`；
  - ISO `preseed` 修复（恢复人工选盘确认与默认关闭 SSH）、Debian 13 离线定制 ISO 合成、J4125 16GB 空间压测与 N3710/J4125 双机正式产品验收安排在 **`R5：最终 DEB/ISO 交付与双机产品验收`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `53a5bed`（已合入 `R1-A`～`R3`）；当前分支 `feature/r4-policy-components-omnia`（提交与推送状态见本轮汇报第五部分）。

## 下一步与准入结论

- **`R5` 准入结论**：**READY**（先修复 ISO 打包脚本与 `preseed` 并完成离线 ISO 构建验证；物理机擦盘与双机实机验收须另行单独授权）。
- **唯一推荐下一步（待授权）**：将 `feature/r4-policy-components-omnia` 合入 `dev` 后切出 `feature/r5-iso-delivery-prep` 启动 **`R5：最终 DEB/ISO 交付与双机产品验收`** 的第一阶段（ISO `preseed` 安全修复、离线本地组件仓与 Debian 13 定制 ISO 合成及校验，不擦盘 N3710、不操作 J4125、不提前切 release 分支）。

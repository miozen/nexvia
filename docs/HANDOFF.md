# Nexvia — HANDOFF

日期：2026-12-14
阶段：**`R1-A`～`R5` 交付准备均已合入 `dev`（`58f691c`）；本轮按用户要求对「基础替换爱快部分」开展逐行实机级源码复核，在 `fix/base-router-hardening` 分支补齐 7 项物理机运行期闭环缺口并通过全量 Go `-race` 与洁净 Debian 13 实装复验，已具备合入 `dev` 并进入 N3710 隔离实机验收的条件**。

## 本轮基础路由实机级加固（7 项真实运行期缺口补齐）

1. **首启 LAN HTTPS 可达性与管理 IP 同步**：`nexvia-api` 默认监听由 `127.0.0.1:8443` 改为显式管理 LAN IP `10.10.10.1:8443`（仍禁止 `0.0.0.0`），引入 Linux `IP_FREEBIND` 解决开机早期网桥尚未就绪的绑定竞态；DEB 预置 `10-nexvia-br_lan1.netdev` / `20-nexvia-br_lan1.network` / 初始 `nexvia.conf`；`SystemApplier.Apply()` 在修改管理 LAN IP 时自动原子同步 `/etc/default/nexvia-api`。
2. **`dnsmasq-base` 独立 systemd 守护单元**：Debian `dnsmasq-base` 不含 `dnsmasq.service`，已在 DEB 中补齐并启用专用 `nexvia-dnsmasq.service`，`SystemApplier` 改为重载 `nexvia-dnsmasq.service`。
3. **PPPoE 真实拨号生命周期**：DEB 新增模板单元 `nexvia-pppoe@.service`（`pppd call nexvia-%i nodetach`），`SystemApplier` 对 PPPoE WAN 自动 `enable --now` 并在切换模式时自动停用旧拨号单元。
4. **过期 `systemd-networkd` 配置清理与快照回滚**：删除 VLAN/WAN/辅助 LAN 时自动清理遗留 `*-nexvia-*.{netdev,network}` 且不触碰用户自定义文件，失败回滚时完整恢复。
5. **正常重启后防火墙与 `OBJ-08` 国内库自动重装**：`postinst` 启用全套底层单元并向 `/etc/nftables.conf` 注入 `include "/etc/nftables.d/*.nft"`；`nexvia-ctl` 洁净开机时自动重装已验证 `last-good` 及激活的 `OBJ-08` `nexvia_cn_ip.nft`。
6. **`SYS-01` 主机名/时区/`chrony` 真实生效**：`SystemApplier` 在 systemd 宿主机上调用 `hostnamectl`、`timedatectl` 与 `chrony.service` 重载。
7. **停机服务拉起**：检测到 `/run/systemd/system` 时，对 `unbound`/`dnsdist`/`nexvia-dnsmasq`/`chrony` 强制执行 `reload-or-restart` 确保生效。

## 实测验证证据

- Go `-race` 测试（`golang:1.26-bookworm`）：全部 18 个可测包 **PASS**（含新增 `internal/adapter/hardening_test.go` `TestSystemApplierPrunesStaleNetworkdAndSyncsMgmtIP`）。
- 加固后双 DEB 制品（`/tmp/nexvia-r5b-repo`，未入库）：
  - `nexvia-base_0.13.0-r5_amd64.deb`（`9.2M`，SHA256 `7ea5b63e36b570df6c05460cd7cd9c4a6fc8bc68cd7574443b7ef8c8615a97bf`）
  - `nexvia-omnia_0.5.0-r5_amd64.deb`（`3.8M`，SHA256 `f05232d92c5f7b71afc97863ff44b93b080f2870c8c927a563942f98b4c5eb93`）
- 洁净 Debian 13 离线交付 E2E：`packaging/iso/verify_r5_offline_delivery_e2e.sh` **PASS（`R5_CLEAN_DEBIAN13_OFFLINE_DELIVERY_E2E: PASS`，总占用 `57 MiB`）**。
- 文档校验：`scripts/check_docs.py --mode all` 与 `tests/test_check_docs.py`（10/10）**PASS**。

## Git 状态与下一步

- `dev`/`origin/dev` = `58f691c`；当前加固分支 `fix/base-router-hardening`（待授权合入 `dev`）。
- **物理机验收仍为 `待实机`**：合入 `dev` 后，按 `docs/DUAL_MACHINE_ACCEPTANCE_RUNBOOK.md` 在您单独授权的维护窗口先对隔离 **N3710（64GB）** 执行离线 ISO 安装与全量实机验收，不触碰 J4125，不提前切 `release/*` 分支。

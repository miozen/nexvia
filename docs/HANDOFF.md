# Nexvia — HANDOFF

日期：2026-12-14
阶段：**已将 `PRF-01` 合入 `dev`（`cc43925`），并在分支 `fix/prf-02-base-routing` 完成 `PRF-02：基础路由真实运行闭环`（关闭 `N01–N07`、`A04`、`A05`、`L01` 共 10 项缺陷），在零可选组件（零 Omnia/零 Docker）条件下通过全量 Go `-race`（19/19 包）、Vue 3 零 CDN 构建与洁净 `debian:trixie` 真 DEB/内核 E2E（`PRF02_DEBIAN13_REAL_DEB_E2E: PASS`，`L3 + L4-Stage`）；等待用户验收并授权合入 `dev` 后进入 `PRF-03：双级分流与组件运行闭环`**。

## PRF-02 实际成果（10 项基础路由缺陷）

1. **`N01`（单 WAN 本机默认出站路由）**：主/备 WAN 在 `25-nexvia-wan-<name>.network` 中生成 `Priority=32767/32768+`（位于 `main` 表 `32766` 之后）本机默认出站策略规则，路由器本机 DNS/NTP/更新具备默认出站路径且完全保留 `main` 表 LAN 直连回程路由。
2. **`N02`（统一物理口拓扑与 VLAN 编译）**：`RenderNetworkd` 为每个物理 LAN/VLAN 口仅生成单份 `15-nexvia-port-<iface>.network`（合并 `Bridge`/`VLAN`/`[BridgeVLAN]` `PVID`/`EgressUntagged` 与网桥 `VLANFiltering=yes`）；`BaseConfig.Validate` 拦截 WAN/LAN 成员互斥、PVID 冲突与 `ExtraCIDRs` 重叠。
3. **`N03`（PPPoE IPv6-PD 与前缀寿命回读）**：PPPoE 开启 PD 时在 peer 输出 `+ipv6`/`ipv6cp-use-ipaddr` 并生成 `26-nexvia-ppp-ipv6pd.network`；`ReadRuntimeState` 通过 `ip -6 -j addr show` 解析并上报 `preferred_life_time`/`valid_life_time`/`deprecated`。
4. **`N04`（DHCP 严格启停、多池/名单/Option 与租约读错区分）**：`RenderDnsmasq` 严格消费 `DHCPEnabled`（停用保留池参数但不输出 `dhcp-range`），支持 `DHCPPools`/`DHCPExclusions`/`DHCPMacAllow`/`DHCPMacDeny`/`DHCPOptions`；`read_dhcp_leases` 与 `BaseRoutingPanel.vue` 显式区分 `read_ok`/`read_error` 并新增逐 LAN 启停开关。
5. **`A04`（专用 `nexvia-dnsmasq.service` 有效重启与单元统一）**：主配置应用对 `nexvia-dnsmasq.service` 执行 `systemctl restart`（替代 HUP）；运行态与日志统一回读 `nexvia-dnsmasq.service`；`postinst` 检测并停用冲突的原生 `dnsmasq.service`。
6. **`A05`（PPPoE 差异生命周期与旧 peer 清理）**：通过 `.nexvia-managed-pppoe.json` 清理删改/切模式 WAN 的旧 peer 文件并停用旧 `nexvia-pppoe@<wan>.service`，凭据或 peer 变化时重启活跃实例。
7. **`N05`（管理 LAN 隔离、有序首条匹配 ACL 与逐终端域名限制）**：`input_guard` 仅允许 `IsManagement=true` LAN 与 `lo` 访问 443/22，非管理 LAN 明确拒绝；`forward_guard`/`input_guard` 严格按可见顺序编译 ACL（不再按动作分批）；带 `ClientIP` 的域名限制改用 `blk_dom_<idx>` + `nftset` 避免全局误伤其他终端。
8. **`N06`（Hairpin DNAT+SNAT、`ExtraCIDRs` 与动态 `ppp*` NAT）**：Hairpin 成对生成 LAN 侧 DNAT + SNAT；自动 IPv4 NAT 覆盖主 CIDR 与 `ExtraCIDRs`（保持零 NAT66）；PPPoE 端口映射与自定义 NAT 同步匹配 `ppp*`。
9. **`N07`（DNS 主备排序、严格不降级明文与 `home.arpa` 默认管理记录）**：`RenderUnbound` 按 `IsPrimary` 排序、`NoPlaintextFallback=true` 剔除明文上游并强制 `tls-cert-bundle` + `forward-first: no`；`RenderDnsmasq` 自动输出 `local=/home.arpa/` 与 `address=/nexvia.home.arpa/<mgmt-ip>`。
10. **`L01`（多 WAN 严格规则优先与防抖健康探测）**：定向/严格规则优先级调整为 `90/91+`（严格先于默认 `103`/备用 `104+`）并支持 `SrcGroup`/`DstGroup` 展开；新增 `WANHealthMonitor`（3 败判宕/2 胜防抖恢复）接入 `nexvia-ctl` 周期探测与运行态上报。

## 诚实验证边界（ENG-D02）

- **已验证（`L3 + L4-Stage`）**：全量 Go `-race`（19/19 包，含新增 `internal/adapter/prf02_test.go`）、Vue 3 零 CDN 构建、`I03` 门禁自测、洁净 `debian:trixie` 安装 `nexvia-base_0.15.0-prf2_amd64.deb` 实测真内核 `nftables`、`dnsmasq --test`、`dnsdist --check-config`、PPPoE peer 清理与运行时 API（`packaging/deb/verify_prf02_debian_e2e.sh` -> `PASS`）。
- **未验证（明确待后续环境补齐）**：Docker 容器无 PID 1 `systemd`、无真实运营商 PPPoE/IPv6-PD 链路与物理多口终端，因此真机双栈转发实包、PPPoE 断线重拨、/56 PD 变迁与 `systemd` 重启时序保持 **`待标准 systemd VM / 物理机验收`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `cc43925`（已含 `PRF-01`）；当前分支 `fix/prf-02-base-routing`（已推送至 `origin/fix/prf-02-base-routing`，CI 状态见本轮汇报第五部分）。

## 下一步与准入结论

- **当前停止点**：等待用户验收 **`PRF-02：基础路由真实运行闭环`** 并授权将 `fix/prf-02-base-routing` 合入 `dev`，随后开启 **`PRF-03：双级分流与组件运行闭环`**（`V02`、`L02`、`L03`、`L04`、`L05`）。

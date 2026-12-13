# PoC-01B-W 基础网络隔离验证报告（Run `POC01B-W-20261212T140747Z`）

- **Run ID**：`POC01B-W-20261212T140747Z`
- **执行时间**：2026-12-12T14:07:47Z（总耗时 47.35s）
- **Git 状态**：`poc/g1-network` @ `2710590`（dirty=`True`）
- **执行范围**：WSL2 无特权 `unshare -Ur`/`unshare -n` 隔离可测 `W` 子项（含 PoC-01A 回归、剩余 G1 `W` 子项及 G2 前置 `W` 子项），**不代表完整专项验收通过或 Debian/物理机/真实宽带通过**。

## 1. 实际测试环境与软件版本（已脱敏）
- 内核：`6.6.87.2-microsoft-standard-WSL2`
- 系统用户态：`Ubuntu 24.04.4 LTS`（WSL2 实验工具宿主，非 Debian 13 目标 ABI）
- 工具版本：`ip utility, iproute2-6.1.0, libbpf 1.3.0` / `nftables v1.0.9 (Old Doc Yak #3)` / `Dnsmasq version 2.90  Copyright (c) 2000-2024 Simon Kelley` / `Python 3.12.3`
- 拓扑：`ns_wan`（`wan0`: 198.51.100.1/24、198.51.101.10/24、2001:db8:100::1/64）+ `ns_wan2`（`wan1`: 198.51.102.1/24、2001:db8:102::1/64）↔ `ns_dut`（`wan0`、`wan1`、`br_lan1`、`br_lan2`、`br_vlan` `vlan_filtering=1` + `br_vlan.10`/`.20`、`d_lan_hp`）↔ `ns_cli1` / `ns_cli1b` / `ns_cli2` / `ns_v10` / `ns_v20` / `ns_vtrk` / `ns_hp1` / `ns_hp2`。
- 安全起点：在开启 `net.ipv4.ip_forward` 与 `net.ipv6.conf.all.forwarding` 之前先加载 `nftables` 默认安全拒绝策略。

## 2. 宿主机网络状态不变性核查
- 宿主机不变性总判定：`True`
- IPv4 路由未变化：`True`
- IPv6 路由未变化：`True`
- 宿主转发参数未变化：`True`
- `/etc/resolv.conf` 未变化：`True`
- 宿主 `nft list ruleset`：`UNVERIFIABLE_NON_ROOT: Operation not permitted (you must be root)
netlink: Error: cache initialization failed: Operation not permitted`

## 3. 分项验证结果

| 编号 | Gate | 状态 | 正负向用例数 | 后续复测要求 |
|---|---|---|---:|---|
| **T01-01** | G1 | **W-PASS** | 4 | V(Debian systemd-networkd DHCP/重启恢复) + H(双机 N3710/J4125 实机安装与链路) |
| **T03-01** | G1 | **W-PASS** | 5 | V(标准 Debian 无外网开机自启及 systemd-resolved 端口冲突治理) |
| **T01-06** | G1 | **W-PASS** | 5 | V(标准 Debian 重启协调) + H(单机真实客户端 PC/手机实网) |
| **T01-02** | G1 | **W-PASS** | 3 | V(networkd 多口/桥接配置变更) + H(双机 Realtek/i226 持久身份、ethtool -p LED 与热插拔) |
| **T01-03** | G1 | **W-PASS** | 2 | V(networkd VLAN 持久化与管理回退) + H(双机物理网卡 VLAN tag/MTU 实测与 WAN VLAN) |
| **T01-09** | G1 | **PARTIAL** | 5 | V(conntrack CLI 精确清理、br_netfilter bridge-nf-call-iptables=0 与桥接 Hairpin NAT 修复及 G2 联合 TUN/Docker) + H(双机物理网卡与真实入站) |
| **T01-04** | G1 | **PARTIAL** | 3 | V(pppd + systemd-networkd PPPoE 反复重拨回收) + H(双机真实拨号) + P(真实运营商 MTU/PMTU 黑洞) |
| **T01-05** | G1 | **PARTIAL** | 3 | V(pppd 拨号并发光猫访问及同地址双光猫隔离映射) + H(单机实机光猫重拨保持) + P(真实桥接光猫) |
| **T01-07** | G1 | **PARTIAL** | 3 | V(systemd-networkd + pppd 动态 DHCPv6-PD 单/64与/56及前缀变化弃用) + H(双机) + P(真实 ISP PD 与多端兼容) |
| **T01-10** | G1 | **PARTIAL** | 2 | V(独立 120 秒守护监督跨 Web/DB 崩溃回退与控制台救援) + H(双机真实异常断电复电) |
| **T01-08** | G2 | **PARTIAL** | 3 | V(pppd + 10s/3次失败与60s回切计时器、人工暂停) + H(双机物理拔线) + P(真实双宽带及 IPv6 源前缀) |
| **T01-11** | G2 | **PARTIAL** | 4 | V(真实来源交叉校验、3份磁盘快照保留与重启恢复) + H(双机内存与 J4125 16GB 存储复测) |

### T01-01（G1｜W-PASS）
- **候选技术影响**：iproute2 + nftables 内核转发/NAT/默认入站门禁在 W 隔离下成立，不冻结选型。
- **后续复测要求**：V(Debian systemd-networkd DHCP/重启恢复) + H(双机 N3710/J4125 实机安装与链路)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| LAN1->WAN HTTP 转发与自动 SNAT (Masquerade) | positive | HTTP 200 且 WAN 观测源地址为 DUT WAN IP 198.51.100.2 | `status=200, observed_peer_ip=198.51.100.2` | **PASS** |
| 授权 LAN1 访问 DUT 管理端口 (8443) | positive | HTTP 200 且 tag=dut-mgmt | `{"status": 200, "tag": "dut-mgmt"}` | **PASS** |
| 未授权 WAN 管理访问阻断 (WAN IP/LAN1 IP:8443/22) | negative | 全部超时或被防火墙拒绝，不得 CONNECTED | `{"198.51.100.2:8443": "TimeoutError", "10.10.10.1:8443": "TimeoutError", "198.51.100.2:22": "TimeoutError"}` | **PASS** |
| 无 Omnia/Docker/可选组件自治运行 | positive | ns_dut 仅基础网口与测试端口，无 TUN/Docker 网桥及可选组件监听 | `ns_dut links/sockets free of TUN/Docker/optional services` | **PASS** |

### T03-01（G1｜W-PASS）
- **候选技术影响**：dnsmasq 2.90 满足双栈基础入口、本地域隔离及上游故障恢复基础语义。
- **后续复测要求**：V(标准 Debian 无外网开机自启及 systemd-resolved 端口冲突治理)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| IPv4/IPv6 基础 DNS、本地域 A/AAAA 与本地 NXDOMAIN | positive | 双栈端口53返回对应 A/AAAA，未知本地域返回 NXDOMAIN(rcode=3) | `{"v4_a": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["10.10.10.1"]}, "v4_aaaa": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["fd10:10:10::1"]}, "v6_a": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["10.10.10.50"]}, "v6_aaaa": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["fd10:10:10::1"]}, "nx": {"ok": false, "rcode": 3, "txid_match": true, "answers": []}}` | **PASS** |
| 模拟上游 DNS 转发 (A/AAAA) | positive | service.example.test 返回 198.51.100.88 与 2001:db8:100::88 | `{"a": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["198.51.100.88"]}, "aaaa": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["2001:db8:100::88"]}}` | **PASS** |
| 本地域禁止向上游泄漏检查（含上游日志正向对照） | negative | 上游日志确已记录 service.example.test 且 *.home.arpa 查询数为 0 | `{"upstream_logged_ok": true, "leaked_queries": []}` | **PASS** |
| 上游 DNS 故障时外部失败但本地域持续可用 | negative | 外部未缓存域名失败(SERVFAIL/超时)，本地域 router.home.arpa 仍正常解析 | `{"upstream_during_outage": {"ok": false, "error": "timeout", "rcode": null, "answers": []}, "local_during_outage": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["10.10.10.1"]}}` | **PASS** |
| 上游 DNS 恢复后解析自动恢复 | positive | recovercheck.example.test 返回 198.51.100.90 (rcode=0) | `{"ok": true, "rcode": 0, "txid_match": true, "answers": ["198.51.100.90"]}` | **PASS** |

### T01-06（G1｜W-PASS）
- **候选技术影响**：dnsmasq 2.90 DHCPv4 覆盖地址池、静态保留、选项、黑白名单、多 LAN 隔离及租约保留（注：默认 ICMP 探测约需 1-3s）。
- **后续复测要求**：V(标准 Debian 重启协调) + H(单机真实客户端 PC/手机实网)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 完整 DORA、Option 下发与池内静态地址排除 | positive | 动态终端跳过保留的 .150 获 .151，并下发 router/dns/domain/ntp 选项 | `{"ok": true, "offer_ip": "10.10.10.151", "ack_ip": "10.10.10.151", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": "home.arpa", "ntp_server": "10.10.10.1", "lease_time": 43200, "server_id": "10.10.10.1"}}` | **PASS** |
| 池内与池外静态绑定 | positive | :50 获 10.10.10.150，:05 获 10.10.10.50 | `{"pool_internal": {"ok": true, "offer_ip": "10.10.10.150", "ack_ip": "10.10.10.150", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": "home.arpa", "ntp_server": "10.10.10.1", "lease_time": 43200, "server_id": "10.10.10.1"}}, "pool_external": {"ok": true, "offer_ip": "10.10.10.50", "ack_ip": "10.10.10.50", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": "home.arpa", "ntp_server": "10.10.10.1", "lease_time": 43200, "server_id": "10.10.10.1"}}}` | **PASS** |
| DHCP 黑名单拒绝 | negative | dnsmasq 保持存活且黑名单 MAC 02:aa:bb:cc:01:99 无 OFFER | `{"daemon_alive": true, "ok": false, "stage": "DISCOVER", "reason": "no DHCPOFFER received"}` | **PASS** |
| 多 LAN DHCP 隔离 (LAN1 vs LAN2) | positive | LAN2 客户端仅获取 10.10.20.100-199 网段与网关 10.10.20.1 | `{"ok": true, "offer_ip": "10.10.20.155", "ack_ip": "10.10.20.155", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.20.1", "dns_server": "10.10.20.1", "domain_name": null, "ntp_server": null, "lease_time": 43200, "server_id": "10.10.20.1"}}` | **PASS** |
| 配置更新重启租约保留 + 白名单模式放行已知/拒绝未知 | positive+negative | 旧租约 .151 保留；静态 :05 更新为 .55；未知 :88 被白名单忽略 | `{"known": {"ok": true, "offer_ip": "10.10.10.55", "ack_ip": "10.10.10.55", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": null, "ntp_server": null, "lease_time": 43200, "server_id": "10.10.10.1"}}, "unknown": {"ok": false, "stage": "DISCOVER", "reason": "no DHCPOFFER received"}}` | **PASS** |

### T01-02（G1｜W-PASS）
- **候选技术影响**：Linux bridge + nftables 跨 LAN 默认隔离与扩展 IP 可用，不冻结选型。
- **后续复测要求**：V(networkd 多口/桥接配置变更) + H(双机 Realtek/i226 持久身份、ethtool -p LED 与热插拔)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 默认跨 LAN 隔离 (LAN1 -> LAN2，含 LAN2 网关正向对照) | negative | LAN2 到自身网关可达(rc=0)，LAN1->LAN2 ICMP 与 TCP 均被默认策略丢弃 | `{"lan2_gw_rc": 0, "ping_rc": 1, "tcp_9001": "TimeoutError"}` | **PASS** |
| 显式跨 LAN ACL 精细放行 (9001 放行, 9002 与反向阻断) | positive+negative | 9001 回显成功，9002 与 LAN2->LAN1 仍被阻断 | `{"forward": {"p9001": "OK:cross-lan-ok", "p9002": "TimeoutError"}, "reverse_ping_rc": 1}` | **PASS** |
| LAN 扩展 IP (10.10.11.0/24) 网关互通与出网 NAT | positive | 扩展网段可达 10.10.11.1 并经 WAN NAT 为 198.51.100.2 | `{"gw_rc": 0, "wan_peer": "198.51.100.2"}` | **PASS** |

### T01-03（G1｜W-PASS）
- **候选技术影响**：bridge vlan_filtering=1 + 8021q 子口严格隔离有效。
- **后续复测要求**：V(networkd VLAN 持久化与管理回退) + H(双机物理网卡 VLAN tag/MTU 实测与 WAN VLAN)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| VLAN Access(PVID 10/20) 与 Trunk(Tagged 10/20) 转发 | positive | VID 10 Access<->Trunk<->DUT 全通；VID 20 Access<->Trunk<->DUT 全通 | `{"v10_to_trk10": 0, "v10_to_gw10": 0, "v20_to_trk20": 0, "v20_to_gw20": 0}` | **PASS** |
| VLAN 间 L2 广播与 L3 跨段零泄漏检查（含同 VLAN 广播接收正向对照） | positive+negative | 同 VLAN(v_vtrk.10)收到>=3帧；VID 10 无法 L3 访 VID 20，且 VID 20 接收二层广播帧=0 | `{"vtrk10_l2_probe_hits": 3, "v10_to_v20_l3_rc": 1, "v10_to_trk20_l3_rc": 1, "v20_l2_probe_hits": 0}` | **PASS** |

### T01-09（G1｜PARTIAL）
- **候选技术影响**：nftables 规则顺序、ACL 已建立流阻断、NAT 豁免、DNAT 及独立三层口 Hairpin NAT 均通过；但桥接 LAN Hairpin NAT 在宿主 br_netfilter=1 下尚未解决，已如实记为 PARTIAL。
- **后续复测要求**：V(conntrack CLI 精确清理、br_netfilter bridge-nf-call-iptables=0 与桥接 Hairpin NAT 修复及 G2 联合 TUN/Docker) + H(双机物理网卡与真实入站)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| ACL 首条匹配、已建立连接与新连接即时阻断（不影响无关连接）与撤销恢复 | positive+negative | 阻断后已建立9100流与新连接立即受阻，无关9101流保持，撤规则后9100恢复 | `{"before": {"a": "A1", "b": "B1"}, "after": {"existing_a": "BLOCKED:TimeoutError", "existing_b": "B2", "new_9100": "BLOCKED:TimeoutError"}, "recovered": {"recovered": "A3"}}` | **PASS** |
| 自动 SNAT 与自定义 NAT 豁免对比 | positive | 8085 观测源为 198.51.100.2；豁免目的 198.51.101.10 保留原始源 10.10.10.101 | `{"snat": {"server_tag": "wan-snat-check", "path": "/snat", "peer_ip": "198.51.100.2", "peer_port": 42476}, "exempt": {"server_tag": "wan-nat-exempt", "path": "/exempt", "peer_ip": "10.10.10.101", "peer_port": 54606}}` | **PASS** |
| 独立三层接口 (d_lan_hp) DNAT 与 Hairpin NAT 默认关闭/启用开关 | positive+negative | WAN->DNAT 成功；Hairpin 关闭时失败；启用 Hairpin 后成功且源为 10.10.50.1 | `{"wan_dnat": {"server_tag": "hp2-dnat-target", "path": "/dnat", "peer_ip": "198.51.100.1", "peer_port": 55158}, "hairpin_off": {"hairpin_off": "FAILED:TimeoutError"}, "hairpin_on": {"server_tag": "hp2-dnat-target", "path": "/hairpin", "peer_ip": "10.10.50.1", "peer_port": 34358}}` | **PASS** |
| 桥接 LAN (br_lan1) Hairpin NAT（受宿主 br_netfilter=1 影响，留待 Debian/实机） | blocked_boundary | 需在标准 Debian 关闭 bridge-nf-call-iptables=0 或验证替代隔离后复测 | `BLOCKED_HOST_BR_NETFILTER (bridge-nf-call-iptables=1); unresolved in WSL2 W` | **BLOCKED** |
| IPv6 入站默认限制、必要 ICMPv6/出站回程与授权入站放行 | positive+negative | WAN 路由有效且未授权入站拒绝；LAN1 IPv6 出站+NS/NA 通行；授权后 9200 入站成功 | `{"v6_route_rc": 0, "blocked": {"unsolicited_v6_tcp": "BLOCKED:TimeoutError", "unsolicited_v6_echo_rc": 1}, "v6_out_rc": 0, "authorized": {"v6_authorized": "v6-inbound-ok"}}` | **PASS** |

### T01-04（G1｜PARTIAL）
- **候选技术影响**：W 子项（静态/DHCP 切换、链路回收、nftables rt mtu MSS clamping）通过；实际 pppd/PPPoE 留待 Debian/实机。
- **后续复测要求**：V(pppd + systemd-networkd PPPoE 反复重拨回收) + H(双机真实拨号) + P(真实运营商 MTU/PMTU 黑洞)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| WAN 静态 <-> DHCP 切换及旧地址/旧路由清理（无僵尸配置） | positive | 切 DHCP 后 198.51.100.2 清除且出网源变为租约 IP；切回静态后租约清除且恢复 .2 | `{"static_before": "198.51.100.2", "leased_ip": "198.51.100.30", "via_dhcp": "198.51.100.30", "via_static_after": "198.51.100.2"}` | **PASS** |
| WAN 链路反复断开/恢复路由回收与重建 | positive+negative | down 时无残留 wan0 路由且业务失败；up 恢复后 HTTP 200 正常 | `{"routes_when_down": "", "traffic_when_down": "FAILED:URLError", "recovered_peer": "198.51.100.2"}` | **PASS** |
| MTU 1492 下 TCP SYN MSS Clamping 实包对比 (1460 -> 1452) | positive | 未开启 clamping 时 WAN 抓包 SYN MSS=1460；开启 rt mtu clamping 后降为 1452 且大报文 HTTP 200 | `{"unclamped_mss": [1460], "clamped_mss": [1452], "status_clamped": 200}` | **PASS** |

### T01-05（G1｜PARTIAL）
- **候选技术影响**：底层管理子网直通+ACL 范围限制与冲突预检可行；同地址多光猫隔离与 PPPoE 并发须 Debian/实机验证。
- **后续复测要求**：V(pppd 拨号并发光猫访问及同地址双光猫隔离映射) + H(单机实机光猫重拨保持) + P(真实桥接光猫)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 授权 LAN1 经底层接口访问光猫管理页（不经默认网关/代理） | positive | HTTP 200 tag=modem-admin 且光猫观测源为底层接口地址 192.168.100.2 | `{"server_tag": "modem-admin", "path": "/status", "peer_ip": "192.168.100.2", "peer_port": 52564}` | **PASS** |
| 未授权 LAN2 禁止访问光猫管理页（含同服务器与 LAN2 网关正向对照） | negative | LAN2 到自身网关正常(rc=0)，访问光猫 192.168.100.1:8089 被阻断 | `{"lan2_gw_rc": 0, "lan2_modem": "BLOCKED:TimeoutError"}` | **PASS** |
| 光猫管理网段与 LAN 重叠及双光猫同地址冲突检测 | positive+negative | 重叠 LAN 与同地址双光猫触发冲突拦截；无冲突 192.168.100.1/24 放行 | `{"lan_overlap": ["LAN overlap: modem 10.10.10.0/24 overlaps LAN 10.10.10.0/24"], "dup_modem": ["Multi-modem overlap: 192.168.1.0/24 overlaps 192.168.1.0/24"], "clean": []}` | **PASS** |

### T01-07（G1｜PARTIAL）
- **候选技术影响**：dnsmasq RA+RDNSS+SLAAC 与双栈单族故障隔离在 W 成立；实际 DHCPv6-PD 委派须 Debian/实机验证。
- **后续复测要求**：V(systemd-networkd + pppd 动态 DHCPv6-PD 单/64与/56及前缀变化弃用) + H(双机) + P(真实 ISP PD 与多端兼容)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 静态 IPv6 原生转发（无 NAT66，保持终端源地址） | positive | HTTP 200 且 WAN 观测源为 fd10:10:10::101 | `{"server_tag": "wan-v6-iso", "path": "/v6", "peer_ip": "fd10:10:10::101", "peer_port": 35550}` | **PASS** |
| LAN1 Router Advertisement (PIO fd10:10:10::/64 + RDNSS + SLAAC) | positive | 收到来自 link-local fe80:: 的 RA，含 A=1 前缀与 RDNSS，并完成 SLAAC | `{"ra": {"ok": true, "src": "fe80::e8fa:2bff:fe14:5c38", "managed": false, "other": false, "prefixes": [{"prefix": "fd10:10:10::/64", "on_link": true, "autonomous": true}], "rdnss": ["fd10:10:10::1"]}, "slaac_assigned": true}` | **PASS** |
| 单协议族故障双向隔离 (IPv6 断不拖垮 IPv4 / IPv4 断不拖垮 IPv6) | positive+negative | 上游非直连双栈端点预检均可达；单族默认路由失效时仅该族失败，另一协议族转发正常 | `{"pre": {"pre_v4": "198.51.100.2", "pre_v6": "fd10:10:10::101"}, "v6_down": {"v6_when_v6_down": "FAILED:URLError", "v4_when_v6_down": "198.51.100.2"}, "v4_down": {"v4_when_v4_down": "FAILED:URLError", "v6_when_v4_down": "fd10:10:10:0:aa:bbff:fecc:110"}}` | **PASS** |

### T01-10（G1｜PARTIAL）
- **候选技术影响**：nftables 预校验与表级快照替换回滚可在 W 验证；真实独立 120s 进程监督与断电持久须 Debian/实机验证。
- **后续复测要求**：V(独立 120 秒守护监督跨 Web/DB 崩溃回退与控制台救援) + H(双机真实异常断电复电)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 非法规则候选预校验拒绝且不破坏现网有效规则 | negative+positive | nft -c -f 返回非0，LAN1 管理访问 8444 仍保持 HTTP 200 | `{"check_rc": 1, "mgmt_after": {"status": 200}}` | **PASS** |
| 管理失联触发规则快照回滚恢复（且不清空无关安全规则） | positive+negative | 误配后 LAN1 8444 失联；未确认回滚后 LAN1 恢复 200，同时 WAN 8444 与跨 LAN 隔离保留 | `{"locked_out": {"during_bad_rule": "LOCKED:TimeoutError"}, "recovered_mgmt": {"status": 200}, "wan_still_blocked": {"wan_8444": "BLOCKED:TimeoutError"}, "cross_lan_rc": 1}` | **PASS** |

### T01-08（G2｜PARTIAL）
- **候选技术影响**：G2 前置 W 验证通过：iproute2 多表 + fwmark + prohibit 严格终止可防止越权回退；完整 G2 联动仍待后续阶段。
- **后续复测要求**：V(pppd + 10s/3次失败与60s回切计时器、人工暂停) + H(双机物理拔线) + P(真实双宽带及 IPv6 源前缀)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 双 WAN 独立路由表与 fwmark 精确指定出站路径 | positive | mark 0x102 走 wan1(tag=via-wan1, 198.51.102.2)；mark 0x101 走 wan0(tag=via-wan0, 198.51.100.2) | `{"mark_102": {"server_tag": "via-wan1", "path": "/strict-wan1", "peer_ip": "198.51.102.2", "peer_port": 51568}, "mark_101": {"server_tag": "via-wan0", "path": "/strict-wan0", "peer_ip": "198.51.100.2", "peer_port": 51584}}` | **PASS** |
| 绑定出接口健康探测 + 严格指定 WAN1 失效时不越权回退 WAN0 | negative+positive | wan1 down 时绑定探测失败而 wan0 正常；严格 0x102 流量失败不走 wan0 | `{"probe_w1_rc": 2, "probe_w0_rc": 0, "strict_state": "BLOCKED:URLError"}` | **PASS** |
| 授权主备 WAN0->WAN1 故障切换与恢复回切 | positive | wan0 失效后默认切至 wan1(via-wan1)；wan0 恢复后回切 wan0(via-wan0) | `{"w1_direct": {"server_tag": "wan1-direct", "path": "/dir", "peer_ip": "198.51.102.2", "peer_port": 52770}, "failover": {"server_tag": "via-wan1", "path": "/failover", "peer_ip": "198.51.102.2", "peer_port": 48174}, "failback": {"server_tag": "via-wan0", "path": "/failback", "peer_ip": "198.51.100.2", "peer_port": 48188}}` | **PASS** |

### T01-11（G2｜PARTIAL）
- **候选技术影响**：G2 前置 W 验证通过：nftables auto-merge interval set 可承载万级双栈 CIDR 并实现原子替换与故障保底。
- **后续复测要求**：V(真实来源交叉校验、3份磁盘快照保留与重启恢复) + H(双机内存与 J4125 16GB 存储复测)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 大规模双栈 interval set 加载 (10,000 v4 + 5,000 v6) 与命中/未命中验证 | positive+negative | 双栈大集合加载成功；仅匹配 CN 的 198.51.100.1 与 2001:db8:100::1 计数=1，非 CN 198.51.101.10 不命中 | `{"load_ms": 60.4, "counters_v1": {"cnt_cn4": 1, "cnt_cn6": 1}}` | **PASS** |
| IP 集合原子替换 (v1 -> v2) | positive | 替换后旧网段 198.51.100.1 不命中、新网段 198.51.101.10 命中(packets 1) | `{"counters_v2": {"cnt_cn4": 1, "cnt_cn6": 0}}` | **PASS** |
| 异常/含全网段候选库拒绝应用并保留旧有效版本 v2 | negative+positive | 坏格式 nft -c -f 与 0.0.0.0/0 预校验均拒绝，内核仍保留 v2 命中计数=1 | `{"bad_syntax_rc": 1, "catchall_guard": [false, "catch-all 0.0.0.0/0 rejected"], "counters_preserved": {"cnt_cn4": 1, "cnt_cn6": 0}}` | **PASS** |
| 单族缺库退回普通路由而不影响另一协议族分类 | positive+negative | cn4 清空后 IPv4 普通转发正常(rc=0, cn4 计数=0)，同时 IPv6 cn6 仍正常工作(计数=1) | `{"v4_normal_rc": 0, "counters_missing_v4": {"cnt_cn4": 0, "cnt_cn6": 1}}` | **PASS** |

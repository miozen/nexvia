# PoC-01A 首批 G1 隔离验证报告（WSL2 `W` 子项）

- **执行时间**：2026-12-12T13:44:42Z（总耗时 34.47s）
- **执行分支与范围**：`poc/g1-network`，仅覆盖 WSL2 无特权 `unshare -Ur`/`unshare -n` 隔离可测 `W` 子项，**不代表完整专项验收通过或 Debian/物理机/真实宽带通过**。

## 1. 实际测试环境与软件版本（已脱敏）
- 内核：`6.6.87.2-microsoft-standard-WSL2`
- 系统用户态：`Ubuntu 24.04.4 LTS`（WSL2 实验工具宿主，非 Debian 13 目标 ABI）
- 工具版本：`ip utility, iproute2-6.1.0, libbpf 1.3.0` / `nftables v1.0.9 (Old Doc Yak #3)` / `Dnsmasq version 2.90  Copyright (c) 2000-2024 Simon Kelley` / `Python 3.12.3`
- 拓扑：`ns_wan`（198.51.100.1/24、198.51.101.10/24、2001:db8:100::1/64）↔ `ns_dut`（`wan0`、`br_lan1`、`br_lan2`、`br_vlan` `vlan_filtering=1` + `br_vlan.10`/`.20`）↔ `ns_cli1` / `ns_cli1b` / `ns_cli2` / `ns_v10` / `ns_v20` / `ns_vtrk`。
- 安全起点：在开启 `net.ipv4.ip_forward` 与 `net.ipv6.conf.all.forwarding` 之前先加载 `nftables` 默认安全拒绝策略。

## 2. 宿主机网络状态不变性核查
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
| **T01-09** | G1 | **W-PASS** | 4 | V(conntrack CLI 精确清理、br_netfilter bridge-nf-call-iptables=0 与桥接 Hairpin NAT 共存及 G2 联合 TUN/Docker) + H(双机物理网卡与真实入站) |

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
| 本地域禁止向上游泄漏检查 | negative | 上游 DNS 日志中 *.home.arpa 查询数为 0 | `leaked_queries=[]` | **PASS** |
| 上游 DNS 故障时外部失败但本地域持续可用 | negative | 外部未缓存域名失败(SERVFAIL/超时)，本地域 router.home.arpa 仍正常解析 | `{"upstream_during_outage": {"ok": false, "error": "timeout", "rcode": null, "answers": []}, "local_during_outage": {"ok": true, "rcode": 0, "txid_match": true, "answers": ["10.10.10.1"]}}` | **PASS** |
| 上游 DNS 恢复后解析自动恢复 | positive | recovercheck.example.test 返回 198.51.100.90 (rcode=0) | `{"ok": true, "rcode": 0, "txid_match": true, "answers": ["198.51.100.90"]}` | **PASS** |

### T01-06（G1｜W-PASS）
- **候选技术影响**：dnsmasq 2.90 DHCPv4 覆盖地址池、静态保留、选项、黑白名单、多 LAN 隔离及租约保留（注：默认 ICMP 探测约需 1-3s）。
- **后续复测要求**：V(标准 Debian 重启协调) + H(单机真实客户端 PC/手机实网)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 完整 DORA、Option 下发与池内静态地址排除 | positive | 动态终端跳过保留的 .150 获 .151，并下发 router/dns/domain/ntp 选项 | `{"ok": true, "offer_ip": "10.10.10.151", "ack_ip": "10.10.10.151", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": "home.arpa", "ntp_server": "10.10.10.1", "lease_time": 43200, "server_id": "10.10.10.1"}}` | **PASS** |
| 池内与池外静态绑定 | positive | :50 获 10.10.10.150，:05 获 10.10.10.50 | `{"pool_internal": {"ok": true, "offer_ip": "10.10.10.150", "ack_ip": "10.10.10.150", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": "home.arpa", "ntp_server": "10.10.10.1", "lease_time": 43200, "server_id": "10.10.10.1"}}, "pool_external": {"ok": true, "offer_ip": "10.10.10.50", "ack_ip": "10.10.10.50", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": "home.arpa", "ntp_server": "10.10.10.1", "lease_time": 43200, "server_id": "10.10.10.1"}}}` | **PASS** |
| DHCP 黑名单拒绝 | negative | 黑名单 MAC 02:aa:bb:cc:01:99 无 OFFER | `{"ok": false, "stage": "DISCOVER", "reason": "no DHCPOFFER received"}` | **PASS** |
| 多 LAN DHCP 隔离 (LAN1 vs LAN2) | positive | LAN2 客户端仅获取 10.10.20.100-199 网段与网关 10.10.20.1 | `{"ok": true, "offer_ip": "10.10.20.155", "ack_ip": "10.10.20.155", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.20.1", "dns_server": "10.10.20.1", "domain_name": null, "ntp_server": null, "lease_time": 43200, "server_id": "10.10.20.1"}}` | **PASS** |
| 配置更新重启租约保留 + 白名单模式放行已知/拒绝未知 | positive+negative | 旧租约 .151 保留；静态 :05 更新为 .55；未知 :88 被白名单忽略 | `{"known": {"ok": true, "offer_ip": "10.10.10.55", "ack_ip": "10.10.10.55", "options": {"subnet_mask": "255.255.255.0", "router": "10.10.10.1", "dns_server": "10.10.10.1", "domain_name": null, "ntp_server": null, "lease_time": 43200, "server_id": "10.10.10.1"}}, "unknown": {"ok": false, "stage": "DISCOVER", "reason": "no DHCPOFFER received"}}` | **PASS** |

### T01-02（G1｜W-PASS）
- **候选技术影响**：Linux bridge + nftables 跨 LAN 默认隔离与扩展 IP 可用，不冻结选型。
- **后续复测要求**：V(networkd 多口/桥接配置变更) + H(双机 Realtek/i226 持久身份、ethtool -p LED 与热插拔)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| 默认跨 LAN 隔离 (LAN1 -> LAN2) | negative | ICMP 与 TCP 均被默认策略丢弃 | `{"ping_rc": 1, "tcp_9001": "TimeoutError"}` | **PASS** |
| 显式跨 LAN ACL 精细放行 (9001 放行, 9002 与反向阻断) | positive+negative | 9001 回显成功，9002 与 LAN2->LAN1 仍被阻断 | `{"forward": {"p9001": "OK:cross-lan-ok", "p9002": "TimeoutError"}, "reverse_ping_rc": 1}` | **PASS** |
| LAN 扩展 IP (10.10.11.0/24) 网关互通与出网 NAT | positive | 扩展网段可达 10.10.11.1 并经 WAN NAT 为 198.51.100.2 | `{"gw_rc": 0, "wan_peer": "198.51.100.2"}` | **PASS** |

### T01-03（G1｜W-PASS）
- **候选技术影响**：bridge vlan_filtering=1 + 8021q 子口严格隔离有效。
- **后续复测要求**：V(networkd VLAN 持久化与管理回退) + H(双机物理网卡 VLAN tag/MTU 实测与 WAN VLAN)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| VLAN Access(PVID 10/20) 与 Trunk(Tagged 10/20) 转发 | positive | VID 10 Access<->Trunk<->DUT 全通；VID 20 Access<->Trunk<->DUT 全通 | `{"v10_to_trk10": 0, "v10_to_gw10": 0, "v20_to_trk20": 0, "v20_to_gw20": 0}` | **PASS** |
| VLAN 间 L2 广播与 L3 跨段零泄漏检查 | negative | VID 10 无法 L3 访问 VID 20，且 VID 10 二层广播帧在 VID 20 接收数为 0 | `{"v10_to_v20_l3_rc": 1, "v10_to_trk20_l3_rc": 1, "v20_l2_probe_hits": 0}` | **PASS** |

### T01-09（G1｜W-PASS）
- **候选技术影响**：nftables 规则表顺序（acl_pre_deny 先于 ct established）及 NAT 钩子精确满足需求；实测发现宿主加载 br_netfilter（如 Docker 启用 bridge-nf-call-iptables=1）会拦截桥接 LAN 的 L3 DNAT Hairpin 流量，后续 V/H 必须显式验证网桥与 Docker 共存时的 bridge-nf 边界。
- **后续复测要求**：V(conntrack CLI 精确清理、br_netfilter bridge-nf-call-iptables=0 与桥接 Hairpin NAT 共存及 G2 联合 TUN/Docker) + H(双机物理网卡与真实入站)

| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |
|---|---|---|---|---|
| ACL 首条匹配、已建立连接与新连接即时阻断（不影响无关连接）与撤销恢复 | positive+negative | 阻断后已建立9100流与新连接立即受阻，无关9101流保持，撤规则后9100恢复 | `{"before": {"a": "A1", "b": "B1"}, "after": {"existing_a": "BLOCKED:TimeoutError", "existing_b": "B2", "new_9100": "BLOCKED:TimeoutError"}, "recovered": {"recovered": "A3"}}` | **PASS** |
| 自动 SNAT 与自定义 NAT 豁免对比 | positive | 8085 观测源为 198.51.100.2；豁免目的 198.51.101.10 保留原始源 10.10.10.101 | `{"snat": {"server_tag": "wan-snat-check", "path": "/snat", "peer_ip": "198.51.100.2", "peer_port": 48450}, "exempt": {"server_tag": "wan-nat-exempt", "path": "/exempt", "peer_ip": "10.10.10.101", "peer_port": 38306}}` | **PASS** |
| DNAT 端口映射与 Hairpin NAT 默认关闭/按需启用开关 | positive+negative | WAN->DNAT 成功；Hairpin 关闭时 LAN 访 WAN IP 失败；启用 Hairpin 后成功且源为 10.10.50.1 | `{"wan_dnat": {"server_tag": "hp2-dnat-target", "path": "/dnat", "peer_ip": "198.51.100.1", "peer_port": 51576}, "hairpin_off": {"hairpin_off": "FAILED:TimeoutError"}, "hairpin_on": {"server_tag": "hp2-dnat-target", "path": "/hairpin", "peer_ip": "10.10.50.1", "peer_port": 49954}}` | **PASS** |
| IPv6 入站默认限制、必要 ICMPv6/出站回程与授权入站放行 | positive+negative | 未授权 IPv6 入站 TCP/Echo 拒绝；LAN1 IPv6 出站+NS/NA 通行；授权后 9200 入站成功 | `{"blocked": {"unsolicited_v6_tcp": "BLOCKED:TimeoutError", "unsolicited_v6_echo_rc": 1}, "v6_out_rc": 0, "authorized": {"v6_authorized": "v6-inbound-ok"}}` | **PASS** |

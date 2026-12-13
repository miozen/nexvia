# N3710 PoC-01V/H 实机验证报告（pre-docker）

- **执行时间 (UTC)**：2026-12-13T00:57:43Z
- **内核**：`6.12.117+deb13-amd64`
- **管理口 `enp4s0` 不变性**：`False`

| 编号 | 对应 T 项 | 状态 | 用例数 |
|---|---|---|---:|
| `VH-01` | T01-02, T01-04 | **PASS** | 3 |
| `VH-02` | T01-01, T01-02, T01-03, T01-06 | **PASS** | 3 |
| `VH-03` | T01-04, T01-05 | **PASS** | 1 |
| `VH-04` | T01-07 | **PASS** | 2 |
| `VH-05` | T01-09 | **PASS** | 2 |
| `VH-06` | T01-10 | **PASS** | 1 |

### VH-01 (PASS)

| 用例 | 类型 | 预期 | 实际 | 判定 |
|---|---|---|---|---|
| 物理双网口对插链路协商 (enp1s0 <-> enp2s0) | positive | r8169 两端均 Link detected: yes 且协商 1000Mb/s Full | `{"wan_iface": "enp1s0", "isp_iface": "enp2s0", "wan_link": true, "speed": "1000Mb/s"}` | **PASS** |
| Realtek r8169 ethtool -p 物理定位能力实查 | hardware_probe | 如实记录不支持(Operation not supported)并作为产品降级提示依据 | `Cannot identify NIC: Operation not supported` | **PASS** |
| 对端物理断链与恢复 carrier 联动检测 | positive+negative | enp2s0 down 后 enp1s0 carrier=0，恢复 up 后 carrier=1 | `{"carrier_when_peer_down": "0", "carrier_after_up": "1"}` | **PASS** |

### VH-02 (PASS)

| 用例 | 类型 | 预期 | 实际 | 判定 |
|---|---|---|---|---|
| systemd-networkd 托管 enp1s0 DHCPv4 (RouteTable=201) + dnsmasq LAN1 经物理网线 NAT 与重启恢复 | positive | enp1s0 从物理对端获租约，LAN1 客户端经 br_nex_lan1->enp1s0->enp2s0 SNAT 成功且重启 networkd 后恢复 | `{"wan_ip": "198.51.100.39", "lan1_addr": "v_cli1a@if190    UP             10.20.10.185/24", "http_peer": "198.51.100.39", "after_restart_ok": true, "table_201": "default via 198.51.100.1 dev enp1s0 proto dhcp src 198.51.100.39 metric 1024 \n198.51.100.0/24 dev enp1s0 proto dhcp scope link src 198.51.100.39 metric 1024 \n198.51.100.1 dev enp1s0 proto dhcp scope link src 198.51.100.39 metric 1024", "diag": {}}` | **PASS** |
| Debian 无 systemd-resolved 端口冲突下 dnsmasq 53 端口本地域解析 | positive | router.nexvia.test 解析为 10.20.10.1 | `10.20.10.1` | **PASS** |
| Debian 13 宿主 bridge vlan_filtering=1 与跨 VLAN 默认隔离 | positive+negative | VID 10/20 各自网关可达(rc=0)，跨 VLAN 10->20 被默认防火墙丢弃(rc!=0) | `{"v10_gw": 0, "v20_gw": 0, "v10_to_v20": 1}` | **PASS** |

### VH-03 (PASS)

| 用例 | 类型 | 预期 | 实际 | 判定 |
|---|---|---|---|---|
| 真实 pppd PPPoE 拨号、MTU 1492 / SYN MSS 1452 实包、光猫并发与重拨零残留 | positive | 连续两次拨号 ppp0 MTU=1492、抓包 SYN MSS=1452、同时经底层口 192.168.100.2 访问光猫成功、断开后无残留接口/路由 | `{"round1": {"ppp_if": "ppp0", "ppp_ip": "198.51.105.10", "mtu": "1492", "mss_captured": 1452, "ppp_http": {"ok": true, "status": 200, "body": {"tag": "pppoe-upstream", "rx_len": 2048, "peer": "198.51.105.10"}}, "modem_http": {"tag": "bridge-modem", "path": "/modem-during-pppoe", "peer": "192.168.100.2"}, "leftover_ppp": false, "leftover_route": ""}, "round2": {"ppp_if": "ppp0", "ppp_ip": "198.51.105.11", "mtu": "1492", "mss_captured": 1452, "ppp_http": {"ok": true, "status": 200, "body": {"tag": "pppoe-upstream", "rx_len": 2048, "peer": "198.51.105.11"}}, "modem_http": {"tag": "bridge-modem", "path": "/modem-during-pppoe", "peer": "192.168.100.2"}, "leftover_ppp": false, "leftover_route": ""}}` | **PASS** |

### VH-04 (PASS)

| 用例 | 类型 | 预期 | 实际 | 判定 |
|---|---|---|---|---|
| systemd-networkd 经 enp1s0<->enp2s0 动态获取 /56 PD、下发 br_lan1 RA/SLAAC 与原生 IPv6 出网 | positive | br_nex_lan1 获 2001:db8:5600:1::/64，LAN1 终端完成 SLAAC 且原生 IPv6 HTTP 200 无 NAT66 | `{"br_lan1": "207: br_nex_lan1: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc noqueue state UP group default qlen 1000\n    inet6 2001:db8:5600:1:144c:eeff:fe38:bf94/64 metric 256 scope global dynamic mngtmpaddr \n       valid_lft 118sec preferred_lft 58sec", "cli1": "208: v_cli1a@if209: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc noqueue state UP group default qlen 1000 link-netnsid 0\n    inet6 2001:db8:5600:1:a80b:a4ff:fe99:c2f1/64 scope global dynamic mngtmpaddr proto kernel_ra \n       valid_lft 118sec preferred_lft 58sec", "http": {"tag": "isp-v6-pd", "path": "/pd-native", "peer": "2001:db8:5600:1:a80b:a4ff:fe99:c2f1"}, "diag": {}}` | **PASS** |
| IPv6 PD 前缀变更 (5600::/56 -> 5700::/56) 与旧前缀弃用 (deprecated) | positive | 客户端获取 2001:db8:5700:1::/64 并保持访问，同时旧 5600:1 标为 deprecated | `{"old_deprecated": true, "new_ok": true, "peer": "2001:db8:5700:1:a80b:a4ff:fe99:c2f1"}` | **PASS** |

### VH-05 (PASS)

| 用例 | 类型 | 预期 | 实际 | 判定 |
|---|---|---|---|---|
| [pre-docker] br_nex_lan1 桥接 DNAT + 双桥口同口 Hairpin NAT | positive | WAN DNAT 与同桥 LAN1a->198.51.100.2:8090->LAN1b Hairpin 均成功（在 br_netfilter 未加载或 =0 时成立） | `{"br_netfilter_val": "NOT_LOADED", "wan_dnat_ok": true, "bridged_hairpin_ok": true, "hairpin_peer": "10.20.10.1", "hairpin_err": null, "diag": {}}` | **PASS** |
| [pre-docker] conntrack CLI 精确清除指定流而不清空其他流 | positive | conntrack -D 仅删除 9100 条目，9101 条目保持 | `{"pre_ok": true, "r9100": {"ok": true, "status": 200, "body": {"tag": "isp-9100", "path": "/pre", "peer": "198.51.100.2"}}, "r9101": {"ok": true, "status": 200, "body": {"tag": "isp-9101", "path": "/pre", "peer": "198.51.100.2"}}, "del_rc": 0, "kept_9101": true}` | **PASS** |

### VH-06 (PASS)

| 用例 | 类型 | 预期 | 实际 | 判定 |
|---|---|---|---|---|
| 独立 systemd-run 超时回退 (nexvia-lab-timed-apply -> nexvia-lab-rollback) 实机验证 | positive | 未确认超时后自动清除 nexvia_* 试验表、重置 ip_forward=0 且保持 enp4s0 SSH 不失联 | `{"tbl_gone": true, "fwd_reset": true, "mgmt_intact": true}` | **PASS** |

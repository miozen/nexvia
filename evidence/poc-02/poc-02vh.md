# Nexvia PoC-02V/H N3710 实机 G2 验证报告 (POC02-VH-20261213T020517Z)

- 主机内核：`6.12.117+deb13-amd64`
- `sing-box` 二进制：`25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645`
```text
sing-box version 1.15.0-beta.1

Environment: go1.27.5 linux/amd64
Tags: with_quic,with_dhcp,with_wireguard,with_utls,with_acme,with_clash_api,with_tailscale,with_ccm,with_ocm,with_cloudflared,with_naive_outbound,with_usbip,with_openvpn,with_openconnect,with_ikev2,badlinkname,tfogo_checklinkname0,with_purego
Revision: f2f39e661e5cdc0afa08e5b5a35a2b8a0b736798
CGO: disabled
```
- 管理口 `enp4s0` 不变性：`True`

| 套件 | 对应项 | 状态 | 说明 |
|---|---|---|---|
| **VH-G2-01** | T02-01,T02-02,T02-03 | `PASS` | Debian 13 nft_fib_inet 原生可用 + Omnia 剥离模板过 1.15 check + networkd FirewallMark 重启保留 |
| **VH-G2-02** | T02-08 | `PASS` | 关闭 br_netfilter 后与 Docker 共存 + 真实 br_nex_lan1 桥接 Hairpin NAT (peer=10.20.10.1) + 入站回程 ct mark 零入 TUN |
| **VH-G2-03** | T02-06,T02-07 | `PASS` | 实机 /56 DHCPv6-PD 委派方案 A 出口子前缀原生 GUA (零 NAT66) + 双 WAN 严格指定与断线阻断 |
| **VH-G2-04** | T01-11,T02-12 | `PASS` | N3710 14,000 条双栈 CIDR 原子加载 + 真铜缆 enp1s0<->enp2s0 直连 vs 方案 A sing-box 1.15 吞吐/CPU 基线 |
| **VH-G2-05** | T02-04,T02-05,T02-09,T02-12 | `PASS` | 真实 pppd PPPoE (ppp0 MTU=1492) + Plan A tun0 PMTU + 即时 ACL 断流 + D56/D79 故障语义与暂停保持 |
| **VH-G2-06** | T02-05,T01-10 | `PASS` | 实验结束完整清理及 enp4s0 (10.10.10.107) 管理面零改动校验 |

## VH-G2-01 (`PASS`)
- [PASS] Debian 13 nft_fib_inet 原生可用 + Omnia 剥离模板过 1.15 check + networkd FirewallMark 重启保留: `{"fib_supported": true, "no_fib_warn": true, "omnia_chk_rc": 0, "fwmark_persisted": true}`
- [PASS] 实线 enp1s0<->enp2s0 双栈 CN 直连零进 TUN + 非 CN/UDP 单次进 TUN 且保留客户端源 IP + 二级直连零回环: `{"cn4_peer": "172.31.1.10", "cn6_peer": "2001:db8:5600:1:b06f:6bff:fe3d:1c8", "fg4_peer": "198.51.200.50", "fg6_peer": "2001:db8:200::50", "udp4_peer": "198.51.200.50", "sd4_peer": "172.31.1.10", "cn_divert_v4": 0, "cn_divert_v6": 0}`
- [PASS] Debian 13 方案 B auto_redirect 实测碰撞 (0x2023 mark/53劫持/32768规则) vs 方案 A 宿主零碰撞: `{"pb_mark_overwrite": true, "pb_dns_hijack": true, "pb_32768": true}`

## VH-G2-02 (`PASS`)
- [PASS] 关闭 br_netfilter 后与 Docker 共存 + 真实 br_nex_lan1 桥接 Hairpin NAT (peer=10.20.10.1) + 入站回程 ct mark 零入 TUN: `{"docker_active": true, "docker_user_intact": true, "bridge_nf_call_iptables": "0", "hairpin_peer": "10.20.10.1", "in4_ok": true, "in6_ok": true, "inbound_bypass_delta": 12, "divert_leak_v4": 0, "divert_leak_v6": 0, "diag": {}}`

## VH-G2-03 (`PASS`)
- [PASS] 实机 /56 DHCPv6-PD 委派方案 A 出口子前缀原生 GUA (零 NAT66) + 双 WAN 严格指定与断线阻断: `{"pd56_sec_direct_peer": "2001:db8:5600:ff::2", "pd56_res": null, "px_out_v6": null, "tbl201_v6": null, "pw2_peer": "203.0.113.50", "pw2_strict_blocked_on_down": true}`

## VH-G2-04 (`PASS`)
- [PASS] N3710 14,000 条双栈 CIDR 原子加载 + 真铜缆 enp1s0<->enp2s0 直连 vs 方案 A sing-box 1.15 吞吐/CPU 基线: `{"v4_cidrs": 10000, "v6_cidrs": 4000, "nft_atomic_load_ms": 200.14, "mem_delta_kib": 9756, "direct_wire_16mb": {"bytes": 16777216, "sec": 1.3, "mbps": 103.6, "host_cpu_pct": 33.5}, "plan_a_tun_16mb": {"bytes": 16777216, "sec": 1.27, "mbps": 105.8, "host_cpu_pct": 33.3}}`

## VH-G2-05 (`PASS`)
- [PASS] 真实 pppd PPPoE (ppp0 MTU=1492) + Plan A tun0 PMTU + 即时 ACL 断流 + D56/D79 故障语义与暂停保持: `{"ppp_iface": "ppp0", "ppp_ip": "198.51.105.10", "pmtu_64k_ok": true, "acl_cut_ok": true, "dead_node_no_fallback": true, "sigkill_fallback_peer": "198.51.105.10", "paused_preserved": true}`

## VH-G2-06 (`PASS`)
- [PASS] 实验结束完整清理及 enp4s0 (10.10.10.107) 管理面零改动校验: `{"ok": true, "before": {"addr": "enp4s0           UP             10.10.10.107/24", "route": "default via 10.10.10.1 proto dhcp src 10.10.10.107 metric 1005 \n10.10.10.0/24 proto dhcp scope link src 10.10.10.107 metric 1005", "bridged": false}, "after": {"addr": "enp4s0           UP             10.10.10.107/24", "route": "default via 10.10.10.1 proto dhcp src 10.10.10.107 metric 1005 \n10.10.10.0/24 proto dhcp scope link src 10.10.10.107 metric 1005", "bridged": false}}`


# Nexvia PoC-02 W 阶段验证报告 (POC02-W-20261213T014138Z)

- 时间 (UTC)：2026-12-13T01:41:52.505609+00:00
- 分支 / Commit：`poc/g2-tproxy` / `286b48d`
- 环境分级：**WSL2 隔离网络命名空间 (`W` 子项；`unshare -Urn` + 官方 `sing-box` 二进制)** — **不等于 Debian 实机 (`V`/`H`) 或真实宽带/生产 (`P`) 通过**
- 宿主网络前后一致：`True`

## 1. 上游基线与版本锁定详情

- `sing-box`：`sing-box version 1.15.0-beta.1`（binary sha256 `25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645`）
- `Omnia dev` commit：`78ad0860bf6959a59dc4211dd4a5f732a0156388` (`profiles/main-profile.json` blob `a292ada8e961362958062864d0c9e883e19f5f66`)
- 内核 / 工具：`6.6.87.2-microsoft-standard-WSL2` / `nftables v1.0.9 (Old Doc Yak #3)` / `ip utility, iproute2-6.1.0, libbpf 1.3.0`

## 2. 10 项 G2 实验结果汇总

| 编号 | 状态 | 用例数 | 核心结论 |
|---|---|---:|---|
| **T02-01** | `W-PASS` | 3/3 | Dual-stack CN direct skips TUN completely (no tun0 entry) |
| **T02-02** | `W-PASS` | 3/3 | Secondary direct through sing-box exits WAN via px_out with zero routing loop |
| **T02-03** | `W-PASS` | 3/3 | Plan A confines sing-box auto_route/auto_redirect/marks strictly inside ns_proxy |
| **T02-04** | `W-PASS` | 2/2 | D56/D79: TUN UP with all nodes dead continues routing non-CN to TUN (zero silent direct fallback) |
| **T02-05** | `W-PASS` | 1/1 | Concurrent core SIGKILL + CN set swap + WAN2 flap converges with 1 tun0 and valid traffic |
| **T02-06** | `W-PASS` | 2/2 | Proxy outer WAN2 & strict WAN2 pinned client exit exclusively over WAN2 |
| **T02-07** | `W-PASS` | 2/2 | IPv6 /56 PD Plan A secondary direct exits with native sub-/64 GUA (zero NAT66) |
| **T02-08** | `PARTIAL` | 2/2 | WAN2 IPv4 DNAT + IPv6 inbound replies bind to WAN2 via ct mark without entering TUN |
| **T02-09** | `W-PASS` | 2/2 | ACL deny immediately kills active proxied TCP + new UDP for target while keeping unrelated stream alive |
| **T02-12** | `W-PASS` | 2/2 | 32KB IPv4/IPv6 payloads & ICMPv6 PTB converge over 1380-byte bottleneck MTU through Plan A TUN |

## 3. 逐项用例明细

### T02-01 (`W-PASS`)
- `T02-01-1` [PASS] Dual-stack CN direct skips TUN completely (no tun0 entry): `{"cn4_seen_src": "198.51.100.2", "cn6_seen_src": "2001:db8:100:10::101", "cnt_cn_direct_delta": 12, "cnt_px_divert_v4_delta": 0, "cnt_px_divert_v6_delta": 0}`
- `T02-01-2` [PASS] Dual-stack non-CN enters Plan A TUN once and exits via SOCKS: `{"f4_seen_src": "198.51.200.50", "f6_seen_src": "2001:db8:200::50", "cnt_px_divert_v4_delta": 5, "cnt_px_divert_v6_delta": 6, "cnt_px_outer_delta": 16}`
- `T02-01-3` [PASS] Protected modem and cross-LAN traffic never enter TUN: `{"modem_ok": true, "cross_lan_blocked": true, "cnt_protected_delta": 8, "cnt_px_divert_v4_delta": 0}`

### T02-02 (`W-PASS`)
- `T02-02-1` [PASS] Secondary direct through sing-box exits WAN via px_out with zero routing loop: `{"sec_direct_seen_src": "198.51.100.2", "cnt_px_divert_v4_delta": 5, "cnt_px_outer_delta": 6}`
- `T02-02-2` [PASS] Real UDP datagram enters sing-box tun0 and proxies out SOCKS5 cleanly: `{"udp_seen_src": "198.51.200.50", "udp_ms": 4.95, "socks_saw_outer_from": "198.51.100.2", "socks_saw_udp_dst": true}`
- `T02-02-3` [PASS] Proxy preserves client identity inside sing-box and outer exits with WAN IP: `{"outer_wan1_client_seen_at_socks": true}`

### T02-03 (`W-PASS`)
- `T02-03-1` [PASS] Plan A confines sing-box auto_route/auto_redirect/marks strictly inside ns_proxy: `{"dut_tables": ["table inet nexvia_base", "table inet nexvia_nat", "table inet nexvia_divert"], "dut_no_singbox_iprule": true, "px_has_singbox_table": true}`
- `T02-03-2` [PASS] Plan B empirical probe detects mark-mask overwrite, DNS dnat hijack, and rule 32768 collision: `{"plan_b_clobbers_fwmark": true, "plan_b_hijacks_dport_53": true, "plan_b_adds_ip_rule_32768": true}`
- `T02-03-3` [PASS] Invalid config (x_rule) rejected by sing-box check while live tun0 stays intact: `{"check_rc": 1, "check_err": "\u001b[31mFATAL\u001b[0m[0000] decode config at /tmp/nexvia_g2_lab_j7kqz3pn/bad_omnia.json: outbounds[0].x_rule: json: unknown field \"x_rule\""}`

### T02-04 (`W-PASS`)
- `T02-04-1` [PASS] D56/D79: TUN UP with all nodes dead continues routing non-CN to TUN (zero silent direct fallback): `{"foreign_failed_as_expected": true, "cnt_px_divert_v4_delta": 3, "cn_direct_remained_up": true}`
- `T02-04-2` [PASS] Core SIGKILL triggers single-family direct fallback, preserves paused client & recovers cleanly: `{"v4_fallback_seen_src": "198.51.100.2", "v6_single_family_isolated": true, "paused_client_preserved": true, "recovered_proxy_src": "198.51.200.50"}`

### T02-05 (`W-PASS`)
- `T02-05-1` [PASS] Concurrent core SIGKILL + CN set swap + WAN2 flap converges with 1 tun0 and valid traffic: `{"tun0_count": 1, "cn_ok": true, "fg_proxy_src": "198.51.200.50"}`

### T02-06 (`W-PASS`)
- `T02-06-1` [PASS] Proxy outer WAN2 & strict WAN2 pinned client exit exclusively over WAN2: `{"proxy_outer_wan2_target_saw": "203.0.113.50", "socks2_saw_wan2_ip": true, "strict_wan2_client_saw": "203.0.113.2"}`
- `T02-06-2` [PASS] Strict WAN2 outage rejects both direct & proxy outer without leaking onto WAN1: `{"strict_direct_blocked": true, "strict_proxy_w2_blocked": true}`

### T02-07 (`W-PASS`)
- `T02-07-1` [PASS] IPv6 /56 PD Plan A secondary direct exits with native sub-/64 GUA (zero NAT66): `{"pd56_seen_src_ip6": "2001:db8:100:ff::2"}`
- `T02-07-2` [PASS] Single-/64 IA_PD Plan A /128 host-routed GUA + link-local gateway preserves valid GUA with zero NAT66: `{"single64_seen_src_ip6": "2001:db8:300::2", "design_note": "IA_PD /64 routed via DUT WAN skips NDP; proxy /128 inside PD reaches upstream with native GUA; requires SLAAC pool exclusion + proxy_ndp fallback for on-link /64 (H+P retest)."}`

### T02-08 (`PARTIAL`)
- `T02-08-1` [PASS] WAN2 IPv4 DNAT + IPv6 inbound replies bind to WAN2 via ct mark without entering TUN: `{"inbound_v4_ok": true, "inbound_v6_ok": true, "cnt_inbound_bypass_delta": 12, "cnt_px_divert_delta": 0}`
- `T02-08-2` [PASS] Hairpin NAT reaches LAN1 server via WAN1 IP and bypasses TUN (`br_netfilter` SNAT tracked): `{"hairpin_seen_src": "10.10.10.102", "hairpin_snat_clean": false, "wsl2_br_netfilter_note": "PASS on reachability + zero TUN leak; bridge-nf-call-iptables=1 preserves 10.10.10.102 in W (verified =0 on N3710 Debian 13 in PoC-01V/H, re-check with G2 on N3710)"}`

### T02-09 (`W-PASS`)
- `T02-09-1` [PASS] ACL deny immediately kills active proxied TCP + new UDP for target while keeping unrelated stream alive: `{"cli1_existing_cut": true, "cli1b_preserved": true, "cli1_udp_blocked": true}`
- `T02-09-2` [PASS] Client SO_MARK=0x10 spoofing attempt cannot bypass ns_dut ingress mark sanitization or TUN: `{"spoof_seen_src": "198.51.200.50", "divert_delta": 5}`

### T02-12 (`W-PASS`)
- `T02-12-1` [PASS] 32KB IPv4/IPv6 payloads & ICMPv6 PTB converge over 1380-byte bottleneck MTU through Plan A TUN: `{"pmtu_v4_rx": 32768, "pmtu_v6_rx": 32768, "icmpv6_ptb_ping_rc": 0}`
- `T02-12-2` [PASS] 5000-CIDR interval set atomic load + Direct vs Plan A baseline latency measurement (W only): `{"cn_v4_5000_cidr_load_ms": 55.42, "direct_64k_x10_avg_ms": 3.23, "plan_a_tun_64k_x10_avg_ms": 5.23, "scope_note": "W baseline only; N3710 & J4125 line-rate throughput/CPU pending H+P tests"}`


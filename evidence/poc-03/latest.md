# Nexvia PoC-03 G3 W 阶段验证报告 (POC03-W-20261213T053642Z)

- 时间 (UTC)：2026-12-13T05:37:09.507419+00:00
- 环境：**WSL2 隔离网络命名空间 (`W` 子项；`unshare -Urn` + `dnsmasq 2.90` + `sing-box v1.15.0-beta.1` + `Node.js v20`)** — **不替代 Debian Docker Engine / `PaoPaoDNS` 容器 / `Unbound`/`dnsdist` / `chrony` 实机 (`V`/`H`/`P`)**
- 宿主网络前后一致：`True`

| 编号 | 状态 | 实测证据摘要 |
|---|---|---|
| **T01-12** | `W-PASS` | `{"local_ok": true, "local_zero_leak": true, "ordinary_failover_ok": true, "private_no_downgrade": true, "enc_no_downgrade": true, "backup_zero_leak": true}` |
| **T02-10** | `W-PASS` | `{"nftset_populated": true, "dom_direct_peer": "198.51.100.10", "unknown_via_tun_peer": "198.51.200.50", "shared_ip_ambiguity_flagged": true}` |
| **T02-11** | `W-PASS` | `{"tun_ok_during_container_down": true, "nodejs_substore_restored": "substore-node"}` |
| **T03-02** | `W-PASS` | `{"paopao_primary_queries": 1, "failover_ok": true, "recovered_to_paopao": true}` |
| **T03-03** | `W-PASS` | `{"tls_post_sync_ok": true, "skew_rejected_not_disabled": true}` |
| **T03-04** | `W-PASS` | `{"cname_chain": ["edge.cdn.test"], "resolved_a": ["198.51.200.30"], "resolved_aaaa": ["2001:db8:200::10"], "ech_boundary": "unknown_no_direct"}` |
| **T03-05** | `W-PASS` | `{"paopao_saw_ns_proxy": true, "dut_no_singbox_hijack": true, "singbox_fakeip_check_rc": 0}` |
| **T03-06** | `W-PASS` | `{"runtime_direct_peer": "198.51.100.10", "updater_proxy_peer": "198.51.200.50", "no_downgrade_on_dead_proxy": true}` |
| **T03-07** | `W-PASS` | `{"wan_ports_exposed": {"22": false, "53": false, "1081": false, "3001": false, "5353": false, "8443": false}, "lan_authorized_node_ok": true}` |
| **T03-08** | `W-PASS` | `{"task1_proxy_peer": "198.51.200.50", "task2_direct_peer": "198.51.100.10"}` |
| **T03-09** | `W-PASS` | `{"cf_direct_peer": "198.51.100.10", "cf_reconnected": true, "omnia_pid_unchanged": true}` |
| **T03-10** | `W-PASS` | `{"ddns_wan2_seen_ip": "203.0.113.2", "not_proxy_ip": true, "cgnat_detected": true}` |
| **T03-11** | `W-PASS` | `{"pending_or_failed_when_absent": true, "failed_when_nodes_dead": true, "zero_direct_leak": true}` |
| **T03-12** | `W-PASS` | `{"cn_direct_uninterrupted": true, "dns_fallback_uninterrupted": true, "wan_acl_intact": true, "full_recovery_ok": true}` |

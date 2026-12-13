# N3710 PoC-01V/H 实机验证报告（post-docker）

- **执行时间 (UTC)**：2026-12-13T01:09:15Z
- **内核**：`6.12.117+deb13-amd64`
- **管理口 `enp4s0` 不变性**：`True`

| 编号 | 对应 T 项 | 状态 | 用例数 |
|---|---|---|---:|
| `VH-POST-DOCKER` | T01-09, T03-07 | **PASS** | 5 |

### VH-POST-DOCKER (PASS)

| 用例 | 类型 | 预期 | 实际 | 判定 |
|---|---|---|---|---|
| [post-docker] br_nex_lan1 桥接 DNAT + 双桥口同口 Hairpin NAT | positive | WAN DNAT 与同桥 LAN1a->198.51.100.2:8090->LAN1b Hairpin 均成功（在 br_netfilter 未加载或 =0 时成立） | `{"br_netfilter_val": "1", "wan_dnat_ok": true, "bridged_hairpin_ok": true, "hairpin_peer": "10.20.10.101", "hairpin_err": null, "diag": {}}` | **PASS** |
| [post-docker] 安装并启用 docker.io 后默认 br_netfilter 状态与桥接 Hairpin NAT 实测对照 | comparison | 如实记录 Docker 启动后 bridge-nf-call-iptables 值与 br_nex_lan1 默认 Hairpin 是否受阻 | `{"bridge_nf_call_iptables": "1", "hairpin_default_ok": true, "hairpin_default": {"ok": true, "status": 200, "body": {"tag": "lan1b-dnat", "path": "/post-docker-default", "peer": "10.20.10.101"}}}` | **PASS** |
| [post-docker] bridge-nf-call-iptables=0 后桥接 Hairpin NAT 恢复/保持验证 | positive | 关闭 bridge-nf-call-iptables=0 后 br_nex_lan1 Hairpin NAT 成功且 peer=10.20.10.1 | `{"ok": true, "status": 200, "body": {"tag": "lan1b-dnat", "path": "/hairpin-after-sysctl0", "peer": "10.20.10.1"}}` | **PASS** |
| [post-docker] Docker 安装后 nftables/iptables-nft 规则共存与隔离快照 | positive | inet nexvia_poc 表与 Docker ip filter/nat 链独立共存，未互相清空 | `{"has_inet_nexvia_poc": true, "has_docker_nat": true, "has_docker_user": true, "bridge_nf_call_iptables_initial": "1", "docker_networks": ["bridge:bridge", "host:host", "nexvia_test_net:bridge", "none:null"]}` | **PASS** |
| [post-docker] conntrack CLI 精确清除指定流而不清空其他流 | positive | conntrack -D 仅删除 9100 条目，9101 条目保持 | `{"pre_ok": true, "r9100": {"ok": true, "status": 200, "body": {"tag": "isp-9100", "path": "/pre", "peer": "198.51.100.2"}}, "r9101": {"ok": true, "status": 200, "body": {"tag": "isp-9101", "path": "/pre", "peer": "198.51.100.2"}}, "del_rc": 0, "kept_9101": true}` | **PASS** |

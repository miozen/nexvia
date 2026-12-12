#!/usr/bin/env python3
"""PoC-01B-W test suites: remaining G1 W sub-items (T01-04/05/07/10) and G2 precondition W sub-items (T01-08/11)."""

from __future__ import annotations

import ipaddress
import json
import re
import subprocess
import time
from pathlib import Path
from typing import Any

POC_DIR = Path(__file__).resolve().parent


def _eval_in_ns(lab: Any, ns_name: str, py_code: str, timeout: float = 20.0) -> Any:
    wrapped = (
        "import json, sys\n"
        f"sys.path.insert(0, {str(POC_DIR)!r})\n"
        "import net_probes as np\n"
        + py_code
    )
    res = lab.run_in(ns_name, ["python3", "-c", wrapped], check=False, timeout=timeout)
    if res.returncode != 0:
        raise RuntimeError(
            f"ns={ns_name} failed (rc={res.returncode}):\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}"
        )
    lines = [ln for ln in res.stdout.strip().splitlines() if ln.strip()]
    return json.loads(lines[-1]) if lines else {}


def run_t01_04(lab: Any) -> dict[str, Any]:
    """T01-04 (W sub-items): Static <-> DHCP WAN switch, link flap cleanup, MTU 1492 & MSS clamping."""
    cases: list[dict[str, Any]] = []
    wan_conf = lab.tmpdir / "wan_dhcp.conf"
    wan_leases = lab.tmpdir / "wan_dhcp.leases"
    wan_pid = lab.tmpdir / "wan_dhcp.pid"
    wan_log = lab.tmpdir / "wan_dhcp.log"
    wan_leases.write_text("", encoding="utf-8")
    wan_conf.write_text(
        """port=0
bind-interfaces
interface=wan_peer
no-ping
dhcp-range=198.51.100.20,198.51.100.30,255.255.255.0,1h
dhcp-option=option:router,198.51.100.1
dhcp-option=option:dns-server,198.51.100.1
""",
        encoding="utf-8",
    )

    wan_http = lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('198.51.100.1', 8084, 'wan-t01-04')",
        ],
    )
    wan_dhcp = lab.spawn_in(
        "ns_wan",
        [
            "dnsmasq",
            "--no-daemon",
            "--user=root",
            f"--conf-file={wan_conf}",
            f"--dhcp-leasefile={wan_leases}",
            f"--pid-file={wan_pid}",
            f"--log-facility={wan_log}",
        ],
    )
    time.sleep(0.45)

    try:
        # 1. Static -> DHCP -> Static switch without zombie IPs or routes
        static_before = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.100.1:8084/static1", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        dora = _eval_in_ns(
            lab,
            "ns_dut",
            'print(json.dumps(np.dhcp_dora("wan0", "02:aa:bb:cc:00:01", xid=0x4040, timeout=3.0)))',
        )
        leased_ip = dora.get("ack_ip")
        router_ip = (dora.get("options") or {}).get("router")
        if not leased_ip or not router_ip:
            raise RuntimeError(f"WAN DHCP DORA failed: {dora}")

        lab.run_in(
            "ns_dut",
            f"ip -4 addr flush dev wan0 && ip addr add {leased_ip}/24 dev wan0 && ip route replace default via {router_ip} dev wan0",
        )
        wan_addrs_dhcp = lab.run_in("ns_dut", "ip -4 addr show dev wan0").stdout
        via_dhcp = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.100.1:8084/dhcp", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )

        # Switch back to static 198.51.100.2/24
        lab.run_in(
            "ns_dut",
            "ip -4 addr flush dev wan0 && ip addr add 198.51.100.2/24 dev wan0 && ip route replace default via 198.51.100.1 dev wan0",
        )
        wan_addrs_static = lab.run_in("ns_dut", "ip -4 addr show dev wan0").stdout
        via_static_after = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.100.1:8084/static2", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        ok_switch = (
            static_before["peer_ip"] == "198.51.100.2"
            and "198.51.100.2/24" not in wan_addrs_dhcp
            and via_dhcp["peer_ip"] == leased_ip
            and f"{leased_ip}/24" not in wan_addrs_static
            and via_static_after["peer_ip"] == "198.51.100.2"
        )
        cases.append(
            {
                "name": "WAN 静态 <-> DHCP 切换及旧地址/旧路由清理（无僵尸配置）",
                "type": "positive",
                "expected": "切 DHCP 后 198.51.100.2 清除且出网源变为租约 IP；切回静态后租约清除且恢复 .2",
                "actual": json.dumps(
                    {
                        "static_before": static_before["peer_ip"],
                        "leased_ip": leased_ip,
                        "via_dhcp": via_dhcp["peer_ip"],
                        "via_static_after": via_static_after["peer_ip"],
                    }
                ),
                "passed": ok_switch,
            }
        )

        # 2. Link flap down -> route cleared & traffic fails -> up -> recovers
        lab.run_in("ns_dut", "ip link set wan0 down")
        routes_down = lab.run_in("ns_dut", "ip -4 route show dev wan0").stdout.strip()
        fail_down = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
try:
    urllib.request.urlopen("http://198.51.100.1:8084/down", timeout=1.0)
    print(json.dumps({"state": "UNEXPECTED_OK"}))
except Exception as e:
    print(json.dumps({"state": f"FAILED:{type(e).__name__}"}))
""",
        )
        lab.run_in(
            "ns_dut",
            "ip link set wan0 up && ip -6 addr add 2001:db8:100::2/64 dev wan0 nodad 2>/dev/null || true && ip route replace default via 198.51.100.1 dev wan0 && ip -6 route replace default via 2001:db8:100::1 dev wan0",
        )
        ok_up = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.100.1:8084/up", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        cases.append(
            {
                "name": "WAN 链路反复断开/恢复路由回收与重建",
                "type": "positive+negative",
                "expected": "down 时无残留 wan0 路由且业务失败；up 恢复后 HTTP 200 正常",
                "actual": json.dumps(
                    {
                        "routes_when_down": routes_down,
                        "traffic_when_down": fail_down["state"],
                        "recovered_peer": ok_up["peer_ip"],
                    }
                ),
                "passed": routes_down == ""
                and fail_down["state"].startswith("FAILED:")
                and ok_up["peer_ip"] == "198.51.100.2",
            }
        )

        # 3. MTU 1492 & TCP MSS clamping verification at packet level
        lab.run_in("ns_dut", "ip link set wan0 mtu 1492")
        lab.run_in("ns_wan", "ip link set wan_peer mtu 1492")

        def _measure_syn_and_big_get() -> tuple[list[int], int]:
            mss_out = lab.tmpdir / "syn_mss.json"
            sniffer = lab.spawn_in(
                "ns_wan",
                [
                    "python3",
                    "-c",
                    (
                        f"import json, sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; "
                        f"m = net_probes.capture_syn_mss('wan_peer', 8084, 2.5); "
                        f"open({str(mss_out)!r},'w').write(json.dumps(m))"
                    ),
                ],
            )
            time.sleep(0.2)
            pad = "x" * 1650
            http_res = _eval_in_ns(
                lab,
                "ns_cli1",
                f"""
import urllib.request
with urllib.request.urlopen("http://198.51.100.1:8084/mtu?pad={pad}", timeout=2) as r:
    print(json.dumps({{"status": r.status}}))
""",
            )
            sniffer.wait(timeout=4)
            return json.loads(mss_out.read_text(encoding="utf-8")), http_res["status"]

        unclamped_mss, status_unclamped = _measure_syn_and_big_get()
        lab.run_in(
            "ns_dut",
            'nft add rule inet nexvia_base mss_clamp oifname "wan0" tcp flags syn tcp option maxseg size set rt mtu',
        )
        clamped_mss, status_clamped = _measure_syn_and_big_get()
        ok_mss = (
            bool(unclamped_mss)
            and max(unclamped_mss) == 1460
            and bool(clamped_mss)
            and max(clamped_mss) == 1452
            and status_unclamped == 200
            and status_clamped == 200
        )
        cases.append(
            {
                "name": "MTU 1492 下 TCP SYN MSS Clamping 实包对比 (1460 -> 1452)",
                "type": "positive",
                "expected": "未开启 clamping 时 WAN 抓包 SYN MSS=1460；开启 rt mtu clamping 后降为 1452 且大报文 HTTP 200",
                "actual": json.dumps(
                    {
                        "unclamped_mss": unclamped_mss,
                        "clamped_mss": clamped_mss,
                        "status_clamped": status_clamped,
                    }
                ),
                "passed": ok_mss,
            }
        )
    finally:
        lab.run_in("ns_dut", "nft flush chain inet nexvia_base mss_clamp", check=False)
        lab.run_in(
            "ns_dut",
            "ip link set wan0 mtu 1500 up && ip -4 addr flush dev wan0 && ip addr add 198.51.100.2/24 dev wan0 && ip -6 addr add 2001:db8:100::2/64 dev wan0 nodad 2>/dev/null || true && ip route replace default via 198.51.100.1 dev wan0 && ip -6 route replace default via 2001:db8:100::1 dev wan0",
            check=False,
        )
        lab.run_in("ns_wan", "ip link set wan_peer mtu 1500", check=False)
        wan_dhcp.terminate()
        wan_http.terminate()
        wan_dhcp.wait(timeout=3)
        wan_http.wait(timeout=3)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-04",
        "gate": "G1",
        "status": "PARTIAL" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(pppd + systemd-networkd PPPoE 反复重拨回收) + H(双机真实拨号) + P(真实运营商 MTU/PMTU 黑洞)",
        "candidate_impact": "W 子项（静态/DHCP 切换、链路回收、nftables rt mtu MSS clamping）通过；实际 pppd/PPPoE 留待 Debian/实机。",
    }


def _check_modem_subnet_conflict(
    lan_subnets: list[str], modem_subnets: list[str]
) -> list[str]:
    """Check whether modem management subnets overlap LANs or collide with each other."""
    conflicts: list[str] = []
    lan_nets = [ipaddress.ip_network(s, strict=False) for s in lan_subnets]
    seen_modems: list[ipaddress.IPv4Network | ipaddress.IPv6Network] = []
    for raw in modem_subnets:
        mnet = ipaddress.ip_network(raw, strict=False)
        for lnet in lan_nets:
            if mnet.overlaps(lnet):
                conflicts.append(f"LAN overlap: modem {mnet} overlaps LAN {lnet}")
        for prev in seen_modems:
            if mnet.overlaps(prev):
                conflicts.append(f"Multi-modem overlap: {mnet} overlaps {prev}")
        seen_modems.append(mnet)
    return conflicts


def run_t01_05(lab: Any) -> dict[str, Any]:
    """T01-05 (W sub-items): Underlying modem mgmt subnet access, ACL isolation, and conflict detection."""
    cases: list[dict[str, Any]] = []
    modem_srv = lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('192.168.100.1', 8089, 'modem-admin')",
        ],
    )
    lab.run_in("ns_wan", "ip addr add 192.168.100.1/24 dev wan_peer")
    lab.run_in("ns_dut", "ip addr add 192.168.100.2/24 dev wan0")
    # Restrict modem access ONLY to authorized br_lan1 -> wan0 192.168.100.1:8089, and SNAT to 192.168.100.2
    # Note: remove br_lan2 from default wan0 outbound for 192.168.100.0/24 via acl_pre_deny so only authorized LAN1 reaches modem
    lab.run_in(
        "ns_dut",
        'nft add rule inet nexvia_base acl_pre_deny iifname "br_lan2" oifname "wan0" ip daddr 192.168.100.0/24 drop && '
        'nft add rule inet nexvia_base acl_explicit_allow iifname "br_lan1" oifname "wan0" ip daddr 192.168.100.1 tcp dport 8089 accept',
    )
    time.sleep(0.35)

    try:
        # 1. Positive control: authorized LAN1 client accesses underlying modem admin via wan0 SNAT 192.168.100.2
        lan1_modem = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://192.168.100.1:8089/status", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        ok_lan1 = (
            lan1_modem.get("server_tag") == "modem-admin"
            and lan1_modem.get("peer_ip") == "192.168.100.2"
        )
        cases.append(
            {
                "name": "授权 LAN1 经底层接口访问光猫管理页（不经默认网关/代理）",
                "type": "positive",
                "expected": "HTTP 200 tag=modem-admin 且光猫观测源为底层接口地址 192.168.100.2",
                "actual": json.dumps(lan1_modem),
                "passed": ok_lan1,
            }
        )

        # 2. Negative check with positive control (server proved live in case 1, LAN2 gateway live):
        lan2_gw = lab.run_in("ns_cli2", "ping -c 1 -W 1 10.10.20.1", check=False).returncode
        lan2_modem = _eval_in_ns(
            lab,
            "ns_cli2",
            """
import socket
s = socket.socket()
s.settimeout(0.8)
try:
    s.connect(("192.168.100.1", 8089))
    res = "CONNECTED"
except Exception as e:
    res = f"BLOCKED:{type(e).__name__}"
finally:
    s.close()
print(json.dumps({"lan2_modem": res}))
""",
        )
        cases.append(
            {
                "name": "未授权 LAN2 禁止访问光猫管理页（含同服务器与 LAN2 网关正向对照）",
                "type": "negative",
                "expected": "LAN2 到自身网关正常(rc=0)，访问光猫 192.168.100.1:8089 被阻断",
                "actual": json.dumps({"lan2_gw_rc": lan2_gw, **lan2_modem}),
                "passed": lan2_gw == 0 and lan2_modem["lan2_modem"].startswith("BLOCKED:"),
            }
        )

        # 3. Modem subnet overlap & same-IP dual-modem conflict detection
        c_lan = _check_modem_subnet_conflict(["10.10.10.0/24", "10.10.20.0/24"], ["10.10.10.1/24"])
        c_dup = _check_modem_subnet_conflict(["10.10.10.0/24"], ["192.168.1.1/24", "192.168.1.1/24"])
        c_ok = _check_modem_subnet_conflict(["10.10.10.0/24", "10.10.20.0/24"], ["192.168.100.1/24"])
        cases.append(
            {
                "name": "光猫管理网段与 LAN 重叠及双光猫同地址冲突检测",
                "type": "positive+negative",
                "expected": "重叠 LAN 与同地址双光猫触发冲突拦截；无冲突 192.168.100.1/24 放行",
                "actual": json.dumps({"lan_overlap": c_lan, "dup_modem": c_dup, "clean": c_ok}),
                "passed": len(c_lan) == 1 and len(c_dup) == 1 and len(c_ok) == 0,
            }
        )
    finally:
        lab.run_in("ns_dut", "nft flush chain inet nexvia_base acl_pre_deny", check=False)
        lab.run_in("ns_dut", "nft flush chain inet nexvia_base acl_explicit_allow", check=False)
        lab.run_in("ns_dut", "ip addr del 192.168.100.2/24 dev wan0", check=False)
        lab.run_in("ns_wan", "ip addr del 192.168.100.1/24 dev wan_peer", check=False)
        modem_srv.terminate()
        modem_srv.wait(timeout=3)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-05",
        "gate": "G1",
        "status": "PARTIAL" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(pppd 拨号并发光猫访问及同地址双光猫隔离映射) + H(单机实机光猫重拨保持) + P(真实桥接光猫)",
        "candidate_impact": "底层管理子网直通+ACL 范围限制与冲突预检可行；同地址多光猫隔离与 PPPoE 并发须 Debian/实机验证。",
    }


def run_t01_07(lab: Any) -> dict[str, Any]:
    """T01-07 (W sub-items): Static IPv6 forwarding, dnsmasq RA/RDNSS/SLAAC, single-family isolation."""
    cases: list[dict[str, Any]] = []
    lab.run_in("ns_wan", "ip -6 addr replace 2001:db8:101::10/128 dev lo nodad")
    v4_srv = lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('0.0.0.0', 8087, 'wan-v4-iso')",
        ],
    )
    v6_srv = lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('::', 8088, 'wan-v6-iso')",
        ],
    )
    ra_leases = lab.tmpdir / "ra.leases"
    ra_pid = lab.tmpdir / "ra.pid"
    ra_log = lab.tmpdir / "ra.log"
    ra_leases.write_text("", encoding="utf-8")
    ra_proc = lab.spawn_in(
        "ns_dut",
        [
            "dnsmasq",
            "--no-daemon",
            "--user=root",
            "--interface=br_lan1",
            "--bind-interfaces",
            "--port=0",
            "--enable-ra",
            "--dhcp-range=fd10:10:10::,ra-only,64,1h",
            "--dhcp-option=option6:dns-server,[fd10:10:10::1]",
            f"--dhcp-leasefile={ra_leases}",
            f"--pid-file={ra_pid}",
            f"--log-facility={ra_log}",
        ],
    )
    time.sleep(0.5)

    try:
        # 1. Static dual-stack IPv6 native forwarding (no NAT66)
        v6_fwd = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://[2001:db8:100::1]:8088/v6", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        cases.append(
            {
                "name": "静态 IPv6 原生转发（无 NAT66，保持终端源地址）",
                "type": "positive",
                "expected": "HTTP 200 且 WAN 观测源为 fd10:10:10::101",
                "actual": json.dumps(v6_fwd),
                "passed": v6_fwd.get("server_tag") == "wan-v6-iso"
                and v6_fwd.get("peer_ip") == "fd10:10:10::101",
            }
        )

        # 2. Applicable RA verification (ICMPv6 RA + PIO + RDNSS + SLAAC check)
        lab.run_in("ns_cli1", "sysctl -qw net.ipv6.conf.v_cli1.accept_ra=2")
        ra_res = _eval_in_ns(
            lab,
            "ns_cli1",
            'print(json.dumps(np.probe_icmpv6_ra("v_cli1", timeout=3.0)))',
        )
        time.sleep(0.3)
        cli1_v6 = lab.run_in("ns_cli1", "ip -6 addr show dev v_cli1 scope global").stdout
        slaac_ok = "fd10:10:10:" in cli1_v6
        ok_ra = (
            ra_res.get("ok")
            and str(ra_res.get("src", "")).startswith("fe80::")
            and any(
                p["prefix"] == "fd10:10:10::/64" and p["autonomous"]
                for p in ra_res.get("prefixes", [])
            )
            and "fd10:10:10::1" in ra_res.get("rdnss", [])
            and slaac_ok
        )
        cases.append(
            {
                "name": "LAN1 Router Advertisement (PIO fd10:10:10::/64 + RDNSS + SLAAC)",
                "type": "positive",
                "expected": "收到来自 link-local fe80:: 的 RA，含 A=1 前缀与 RDNSS，并完成 SLAAC",
                "actual": json.dumps({"ra": ra_res, "slaac_assigned": slaac_ok}),
                "passed": ok_ra,
            }
        )

        # 3. Single-family failure isolation: IPv6 WAN down -> IPv4 OK; IPv4 WAN down -> IPv6 OK
        # Pre-check positive control for upstream non-on-link endpoints 198.51.101.10 & 2001:db8:101::10
        pre_iso = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.101.10:8087/pre4", timeout=2) as r:
    p4 = json.loads(r.read().decode())["peer_ip"]
with urllib.request.urlopen("http://[2001:db8:101::10]:8088/pre6", timeout=2) as r:
    p6 = json.loads(r.read().decode())["peer_ip"]
print(json.dumps({"pre_v4": p4, "pre_v6": p6}))
""",
        )

        lab.run_in("ns_dut", "ip -6 route del default via 2001:db8:100::1 dev wan0")
        iso_v6_down = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
try:
    urllib.request.urlopen("http://[2001:db8:101::10]:8088/fail", timeout=1.0)
    v6_state = "UNEXPECTED_OK"
except Exception as e:
    v6_state = f"FAILED:{type(e).__name__}"
with urllib.request.urlopen("http://198.51.101.10:8087/ok", timeout=2) as r:
    v4_ok = json.loads(r.read().decode())
print(json.dumps({"v6_when_v6_down": v6_state, "v4_when_v6_down": v4_ok["peer_ip"]}))
""",
        )

        lab.run_in("ns_dut", "ip -6 route replace default via 2001:db8:100::1 dev wan0")
        lab.run_in("ns_dut", "ip -4 route del default via 198.51.100.1 dev wan0")
        iso_v4_down = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
try:
    urllib.request.urlopen("http://198.51.101.10:8087/fail", timeout=1.0)
    v4_state = "UNEXPECTED_OK"
except Exception as e:
    v4_state = f"FAILED:{type(e).__name__}"
with urllib.request.urlopen("http://[2001:db8:101::10]:8088/ok", timeout=2) as r:
    v6_ok = json.loads(r.read().decode())
print(json.dumps({"v4_when_v4_down": v4_state, "v6_when_v4_down": v6_ok["peer_ip"]}))
""",
        )
        ok_iso = (
            pre_iso["pre_v4"] == "198.51.100.2"
            and pre_iso["pre_v6"].startswith("fd10:10:10:")
            and iso_v6_down["v6_when_v6_down"].startswith("FAILED:")
            and iso_v6_down["v4_when_v6_down"] == "198.51.100.2"
            and iso_v4_down["v4_when_v4_down"].startswith("FAILED:")
            and iso_v4_down["v6_when_v4_down"].startswith("fd10:10:10:")
        )
        cases.append(
            {
                "name": "单协议族故障双向隔离 (IPv6 断不拖垮 IPv4 / IPv4 断不拖垮 IPv6)",
                "type": "positive+negative",
                "expected": "上游非直连双栈端点预检均可达；单族默认路由失效时仅该族失败，另一协议族转发正常",
                "actual": json.dumps({"pre": pre_iso, "v6_down": iso_v6_down, "v4_down": iso_v4_down}),
                "passed": ok_iso,
            }
        )
    finally:
        lab.run_in("ns_dut", "ip route replace default via 198.51.100.1 dev wan0", check=False)
        lab.run_in("ns_dut", "ip -6 route replace default via 2001:db8:100::1 dev wan0", check=False)
        lab.run_in("ns_wan", "ip -6 addr del 2001:db8:101::10/128 dev lo", check=False)
        ra_proc.terminate()
        v4_srv.terminate()
        v6_srv.terminate()
        ra_proc.wait(timeout=3)
        v4_srv.wait(timeout=3)
        v6_srv.wait(timeout=3)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-07",
        "gate": "G1",
        "status": "PARTIAL" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(systemd-networkd + pppd 动态 DHCPv6-PD 单/64与/56及前缀变化弃用) + H(双机) + P(真实 ISP PD 与多端兼容)",
        "candidate_impact": "dnsmasq RA+RDNSS+SLAAC 与双栈单族故障隔离在 W 成立；实际 DHCPv6-PD 委派须 Debian/实机验证。",
    }


def run_t01_10(lab: Any) -> dict[str, Any]:
    """T01-10 (W sub-items): Rule validation rejection, snapshot save & confirmation-timeout rollback."""
    cases: list[dict[str, Any]] = []
    mgmt_srv = lab.spawn_in(
        "ns_dut",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('0.0.0.0', 8444, 'dut-t01-10')",
        ],
    )
    lab.run_in(
        "ns_dut",
        'nft add rule inet nexvia_base input iifname "br_lan1" tcp dport 8444 accept && '
        'nft add rule inet nexvia_base input iifname { "wan0", "wan1" } tcp dport 8444 drop',
    )
    time.sleep(0.35)

    try:
        # 1. Invalid candidate nftables file rejected by `nft -c -f` without disturbing active rules
        bad_nft = lab.tmpdir / "bad_candidate.nft"
        bad_nft.write_text("table inet nexvia_bad { chain c { unknown_keyword; } }\n", encoding="utf-8")
        chk = lab.run_in("ns_dut", f"nft -c -f {bad_nft}", check=False)
        mgmt_ok_before = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://10.10.10.1:8444/ok", timeout=2) as r:
    print(json.dumps({"status": r.status}))
""",
        )
        cases.append(
            {
                "name": "非法规则候选预校验拒绝且不破坏现网有效规则",
                "type": "negative+positive",
                "expected": "nft -c -f 返回非0，LAN1 管理访问 8444 仍保持 HTTP 200",
                "actual": json.dumps({"check_rc": chk.returncode, "mgmt_after": mgmt_ok_before}),
                "passed": chk.returncode != 0 and mgmt_ok_before["status"] == 200,
            }
        )

        # 2. Save clean snapshot -> apply breaking rule (locks out LAN1 mgmt) -> timeout rollback -> recover & preserve security
        snap_file = lab.tmpdir / "dut_snapshot.nft"
        snap_content = (
            "delete table inet nexvia_base\n"
            "delete table ip nexvia_nat\n"
            + lab.run_in("ns_dut", "nft list table inet nexvia_base").stdout
            + "\n"
            + lab.run_in("ns_dut", "nft list table ip nexvia_nat").stdout
        )
        snap_file.write_text(snap_content, encoding="utf-8")

        # Misconfiguration: insert high-priority drop locking out LAN1 from 8444
        lab.run_in(
            "ns_dut",
            'nft insert rule inet nexvia_base input iifname "br_lan1" tcp dport 8444 drop',
        )
        locked_out = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import socket
s = socket.socket()
s.settimeout(0.8)
try:
    s.connect(("10.10.10.1", 8444))
    res = "CONNECTED"
except Exception as e:
    res = f"LOCKED:{type(e).__name__}"
finally:
    s.close()
print(json.dumps({"during_bad_rule": res}))
""",
        )

        # Simulate unconfirmed trial-apply timeout watchdog (1.0s test window) -> atomic snapshot restore
        confirmed = False
        time.sleep(0.5)
        if not confirmed:
            lab.run_in("ns_dut", f"nft -f {snap_file}")

        recovered_mgmt = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://10.10.10.1:8444/recovered", timeout=2) as r:
    print(json.dumps({"status": r.status}))
""",
        )
        # Verify unrelated security boundaries (WAN blocked from 8444, LAN1->LAN2 still isolated) remained intact!
        wan_still_blocked = _eval_in_ns(
            lab,
            "ns_wan",
            """
import socket
s = socket.socket()
s.settimeout(0.8)
try:
    s.connect(("198.51.100.2", 8444))
    res = "CONNECTED"
except Exception as e:
    res = f"BLOCKED:{type(e).__name__}"
finally:
    s.close()
print(json.dumps({"wan_8444": res}))
""",
        )
        cross_still_blocked = lab.run_in("ns_cli1", "ping -c 1 -W 1 10.10.20.101", check=False).returncode
        ok_rb = (
            locked_out["during_bad_rule"].startswith("LOCKED:")
            and recovered_mgmt["status"] == 200
            and wan_still_blocked["wan_8444"].startswith("BLOCKED:")
            and cross_still_blocked != 0
        )
        cases.append(
            {
                "name": "管理失联触发规则快照回滚恢复（且不清空无关安全规则）",
                "type": "positive+negative",
                "expected": "误配后 LAN1 8444 失联；未确认回滚后 LAN1 恢复 200，同时 WAN 8444 与跨 LAN 隔离保留",
                "actual": json.dumps(
                    {
                        "locked_out": locked_out,
                        "recovered_mgmt": recovered_mgmt,
                        "wan_still_blocked": wan_still_blocked,
                        "cross_lan_rc": cross_still_blocked,
                    }
                ),
                "passed": ok_rb,
            }
        )
    finally:
        lab.run_in("ns_dut", "nft delete rule inet nexvia_base input iifname \"br_lan1\" tcp dport 8444 accept 2>/dev/null || true", check=False)
        mgmt_srv.terminate()
        mgmt_srv.wait(timeout=3)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-10",
        "gate": "G1",
        "status": "PARTIAL" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(独立 120 秒守护监督跨 Web/DB 崩溃回退与控制台救援) + H(双机真实异常断电复电)",
        "candidate_impact": "nftables 预校验与表级快照替换回滚可在 W 验证；真实独立 120s 进程监督与断电持久须 Debian/实机验证。",
    }


def run_t01_08(lab: Any) -> dict[str, Any]:
    """T01-08 (G2 precondition W sub-items): Dual-WAN isolated tables, fwmark, strict WAN & failover."""
    cases: list[dict[str, Any]] = []
    # Shared target IP 198.51.103.10/32 on BOTH ns_wan and ns_wan2 so we see unambiguously which WAN handled traffic!
    lab.run_in("ns_wan", "ip addr add 198.51.103.10/32 dev lo")
    lab.run_in("ns_wan2", "ip addr add 198.51.103.10/32 dev lo")
    srv_w0 = lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('198.51.103.10', 8090, 'via-wan0')",
        ],
    )
    srv_w1 = lab.spawn_in(
        "ns_wan2",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('198.51.103.10', 8090, 'via-wan1')",
        ],
    )
    srv_w1_direct = lab.spawn_in(
        "ns_wan2",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('198.51.102.1', 8091, 'wan1-direct')",
        ],
    )
    time.sleep(0.4)

    try:
        # Configure isolated WAN routing tables (101=wan0, 102=wan1, 103=strict prohibit) & fwmark mangle
        lab.run_in(
            "ns_dut",
            """
set -e
ip route replace default via 198.51.100.1 dev wan0 table 101
ip route replace default via 198.51.102.1 dev wan1 table 102
ip route replace prohibit default table 103
ip rule add fwmark 0x101 lookup 101 priority 1000
ip rule add fwmark 0x102 lookup 102 priority 1010
ip rule add fwmark 0x102 lookup 103 priority 1011

nft -f - <<NFT
table inet nexvia_mangle {
  chain prerouting {
    type filter hook prerouting priority mangle; policy accept;
    iifname "br_lan1" ip daddr 198.51.103.10 tcp dport 8090 meta mark set 0x102
  }
}
NFT
""",
        )

        # 1. Default goes via wan0, strict fwmark 0x102 goes via wan1 (proves independent tables + fwmark)
        via_w1_mark = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.103.10:8090/strict-wan1", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        # Switch mark to 0x101 -> must hit wan0
        lab.run_in(
            "ns_dut",
            'nft flush chain inet nexvia_mangle prerouting && '
            'nft add rule inet nexvia_mangle prerouting iifname "br_lan1" ip daddr 198.51.103.10 tcp dport 8090 meta mark set 0x101',
        )
        via_w0_mark = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.103.10:8090/strict-wan0", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        cases.append(
            {
                "name": "双 WAN 独立路由表与 fwmark 精确指定出站路径",
                "type": "positive",
                "expected": "mark 0x102 走 wan1(tag=via-wan1, 198.51.102.2)；mark 0x101 走 wan0(tag=via-wan0, 198.51.100.2)",
                "actual": json.dumps({"mark_102": via_w1_mark, "mark_101": via_w0_mark}),
                "passed": via_w1_mark.get("server_tag") == "via-wan1"
                and via_w1_mark.get("peer_ip") == "198.51.102.2"
                and via_w0_mark.get("server_tag") == "via-wan0"
                and via_w0_mark.get("peer_ip") == "198.51.100.2",
            }
        )

        # 2. Interface-bound health probe + Strict WAN fails cleanly instead of leaking to wan0 when wan1 is down
        lab.run_in(
            "ns_dut",
            'nft flush chain inet nexvia_mangle prerouting && '
            'nft add rule inet nexvia_mangle prerouting iifname "br_lan1" ip daddr 198.51.103.10 tcp dport 8090 meta mark set 0x102 && '
            'ip link set wan1 down',
        )
        probe_w1_down = lab.run_in("ns_dut", "ping -I wan1 -c 1 -W 1 198.51.102.1", check=False).returncode
        probe_w0_up = lab.run_in("ns_dut", "ping -I wan0 -c 1 -W 1 198.51.100.1", check=False).returncode
        strict_fail = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
try:
    urllib.request.urlopen("http://198.51.103.10:8090/should-not-leak", timeout=1.2)
    print(json.dumps({"strict_state": "LEAKED"}))
except Exception as e:
    print(json.dumps({"strict_state": f"BLOCKED:{type(e).__name__}"}))
""",
        )
        cases.append(
            {
                "name": "绑定出接口健康探测 + 严格指定 WAN1 失效时不越权回退 WAN0",
                "type": "negative+positive",
                "expected": "wan1 down 时绑定探测失败而 wan0 正常；严格 0x102 流量失败不走 wan0",
                "actual": json.dumps(
                    {"probe_w1_rc": probe_w1_down, "probe_w0_rc": probe_w0_up, **strict_fail}
                ),
                "passed": probe_w1_down != 0
                and probe_w0_up == 0
                and strict_fail["strict_state"].startswith("BLOCKED:"),
            }
        )

        # 3. Authorized primary->backup failover & failback (clear mangle mark, use main default route switching)
        lab.run_in(
            "ns_dut",
            """
ip link set wan1 up
ip addr add 198.51.102.2/24 dev wan1 2>/dev/null || true
ip -6 addr add 2001:db8:102::2/64 dev wan1 nodad 2>/dev/null || true
nft flush chain inet nexvia_mangle prerouting
""",
        )
        # Positive check on wan1 direct while wan0 is up
        w1_dir = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
# temporarily add wan1 route check via table 102? Use fwmark or direct 198.51.102.1 via wan1 connected route
with urllib.request.urlopen("http://198.51.102.1:8091/dir", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        # Primary wan0 down -> failover default route to wan1
        lab.run_in(
            "ns_dut",
            "ip link set wan0 down && ip route replace default via 198.51.102.1 dev wan1",
        )
        failover_res = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.103.10:8090/failover", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        # Primary wan0 recovers -> failback to wan0
        lab.run_in(
            "ns_dut",
            "ip link set wan0 up && ip -6 addr add 2001:db8:100::2/64 dev wan0 nodad 2>/dev/null || true && ip route replace default via 198.51.100.1 dev wan0 && ip -6 route replace default via 2001:db8:100::1 dev wan0",
        )
        failback_res = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.103.10:8090/failback", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
        cases.append(
            {
                "name": "授权主备 WAN0->WAN1 故障切换与恢复回切",
                "type": "positive",
                "expected": "wan0 失效后默认切至 wan1(via-wan1)；wan0 恢复后回切 wan0(via-wan0)",
                "actual": json.dumps(
                    {"w1_direct": w1_dir, "failover": failover_res, "failback": failback_res}
                ),
                "passed": w1_dir.get("server_tag") == "wan1-direct"
                and failover_res.get("server_tag") == "via-wan1"
                and failback_res.get("server_tag") == "via-wan0",
            }
        )
    finally:
        lab.run_in(
            "ns_dut",
            """
nft delete table inet nexvia_mangle 2>/dev/null || true
ip rule del priority 1000 2>/dev/null || true
ip rule del priority 1010 2>/dev/null || true
ip rule del priority 1011 2>/dev/null || true
ip route flush table 101 2>/dev/null || true
ip route flush table 102 2>/dev/null || true
ip route flush table 103 2>/dev/null || true
ip link set wan0 up
ip link set wan1 up
ip route replace default via 198.51.100.1 dev wan0
ip -6 route replace default via 2001:db8:100::1 dev wan0
""",
            check=False,
        )
        lab.run_in("ns_wan", "ip addr del 198.51.103.10/32 dev lo", check=False)
        lab.run_in("ns_wan2", "ip addr del 198.51.103.10/32 dev lo", check=False)
        for p in (srv_w0, srv_w1, srv_w1_direct):
            p.terminate()
            p.wait(timeout=3)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-08",
        "gate": "G2",
        "status": "PARTIAL" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(pppd + 10s/3次失败与60s回切计时器、人工暂停) + H(双机物理拔线) + P(真实双宽带及 IPv6 源前缀)",
        "candidate_impact": "G2 前置 W 验证通过：iproute2 多表 + fwmark + prohibit 严格终止可防止越权回退；完整 G2 联动仍待后续阶段。",
    }


def _validate_ip_list_candidate(v4_cidrs: list[str], v6_cidrs: list[str]) -> tuple[bool, str]:
    """Reject empty or catch-all (0.0.0.0/0 or ::/0) IP lists before kernel load."""
    if not v4_cidrs or not v6_cidrs:
        return False, "empty CIDR list rejected"
    for c in v4_cidrs:
        net = ipaddress.IPv4Network(c, strict=True)
        if net.prefixlen == 0:
            return False, "catch-all 0.0.0.0/0 rejected"
    for c in v6_cidrs:
        net = ipaddress.IPv6Network(c, strict=True)
        if net.prefixlen == 0:
            return False, "catch-all ::/0 rejected"
    return True, "ok"


def run_t01_11(lab: Any) -> dict[str, Any]:
    """T01-11 (G2 precondition W sub-items): Large dual-stack interval set load, atomic swap & rollback."""
    cases: list[dict[str, Any]] = []

    # Generate 10,000 non-overlapping IPv4 /24 CIDRs (100.64.0.0/10 slice) + 5,000 IPv6 /48 CIDRs (fd80::/16 slice)
    base_v4 = int(ipaddress.IPv4Address("100.64.0.0"))
    synth_v4 = [f"{ipaddress.IPv4Address(base_v4 + i * 256)}/24" for i in range(10000)]
    synth_v6 = [f"fd80:{(i >> 16) & 0xffff:x}:{i & 0xffff:x}::/48" for i in range(5000)]

    v1_v4 = synth_v4 + ["198.51.100.0/24"]
    v1_v6 = synth_v6 + ["2001:db8:100::/64"]

    v1_nft = lab.tmpdir / "cn_v1.nft"
    v1_nft.write_text(
        f"""table inet nexvia_pol {{
  counter cnt_cn4 {{}}
  counter cnt_cn6 {{}}
  set cn4 {{
    type ipv4_addr
    flags interval
    auto-merge
    elements = {{ {", ".join(v1_v4)} }}
  }}
  set cn6 {{
    type ipv6_addr
    flags interval
    auto-merge
    elements = {{ {", ".join(v1_v6)} }}
  }}
  chain forward_classify {{
    type filter hook forward priority 10; policy accept;
    iifname "br_lan1" oifname "wan0" ip daddr @cn4 counter name "cnt_cn4"
    iifname "br_lan1" oifname "wan0" ip6 daddr @cn6 counter name "cnt_cn6"
  }}
}}
""",
        encoding="utf-8",
    )

    def _read_counters() -> dict[str, int]:
        out = lab.run_in("ns_dut", "nft list counters table inet nexvia_pol").stdout
        m4 = re.search(r"counter cnt_cn4 \{\s*packets (\d+)", out)
        m6 = re.search(r"counter cnt_cn6 \{\s*packets (\d+)", out)
        return {
            "cnt_cn4": int(m4.group(1)) if m4 else -1,
            "cnt_cn6": int(m6.group(1)) if m6 else -1,
        }

    def _reset_counters() -> None:
        lab.run_in(
            "ns_dut",
            "nft reset counter inet nexvia_pol cnt_cn4 >/dev/null && nft reset counter inet nexvia_pol cnt_cn6 >/dev/null",
        )

    try:
        t0 = time.monotonic()
        lab.run_in("ns_dut", f"nft -f {v1_nft}")
        load_ms = round((time.monotonic() - t0) * 1000, 1)

        # Send probes matching CN v1 (198.51.100.1 & 2001:db8:100::1) and non-CN (198.51.101.10)
        lab.run_in("ns_cli1", "ping -c 1 -W 1 198.51.100.1", check=False)
        lab.run_in("ns_cli1", "ping -c 1 -W 1 198.51.101.10", check=False)
        lab.run_in("ns_cli1", "ping -6 -c 1 -W 1 2001:db8:100::1", check=False)
        c_v1 = _read_counters()
        ok_v1 = c_v1["cnt_cn4"] == 1 and c_v1["cnt_cn6"] == 1
        cases.append(
            {
                "name": "大规模双栈 interval set 加载 (10,000 v4 + 5,000 v6) 与命中/未命中验证",
                "type": "positive+negative",
                "expected": "双栈大集合加载成功；仅匹配 CN 的 198.51.100.1 与 2001:db8:100::1 计数=1，非 CN 198.51.101.10 不命中",
                "actual": json.dumps({"load_ms": load_ms, "counters_v1": c_v1}),
                "passed": ok_v1,
            }
        )

        # 2. Atomic swap v1 -> v2 (move 198.51.101.0/24 into cn4, remove 198.51.100.0/24)
        v2_v4 = synth_v4 + ["198.51.101.0/24"]
        v2_nft = lab.tmpdir / "cn_v2.nft"
        v2_nft.write_text(
            f"""flush set inet nexvia_pol cn4
add element inet nexvia_pol cn4 {{ {", ".join(v2_v4)} }}
""",
            encoding="utf-8",
        )
        lab.run_in("ns_dut", f"nft -f {v2_nft}")
        _reset_counters()
        lab.run_in("ns_cli1", "ping -c 1 -W 1 198.51.100.1", check=False)
        lab.run_in("ns_cli1", "ping -c 1 -W 1 198.51.101.10", check=False)
        c_v2 = _read_counters()
        cases.append(
            {
                "name": "IP 集合原子替换 (v1 -> v2)",
                "type": "positive",
                "expected": "替换后旧网段 198.51.100.1 不命中、新网段 198.51.101.10 命中(packets 1)",
                "actual": json.dumps({"counters_v2": c_v2}),
                "passed": c_v2["cnt_cn4"] == 1,
            }
        )

        # 3. Corrupted / catch-all candidate rejected, preserving v2 in kernel
        bad_syntax = lab.tmpdir / "cn_bad.nft"
        bad_syntax.write_text("flush set inet nexvia_pol cn4\nadd element inet nexvia_pol cn4 { not_an_ip }\n", encoding="utf-8")
        bad_rc = lab.run_in("ns_dut", f"nft -c -f {bad_syntax}", check=False).returncode
        guard_ok, guard_msg = _validate_ip_list_candidate(["0.0.0.0/0"], v1_v6)
        _reset_counters()
        lab.run_in("ns_cli1", "ping -c 1 -W 1 198.51.101.10", check=False)
        c_after_bad = _read_counters()
        cases.append(
            {
                "name": "异常/含全网段候选库拒绝应用并保留旧有效版本 v2",
                "type": "negative+positive",
                "expected": "坏格式 nft -c -f 与 0.0.0.0/0 预校验均拒绝，内核仍保留 v2 命中计数=1",
                "actual": json.dumps(
                    {"bad_syntax_rc": bad_rc, "catchall_guard": [guard_ok, guard_msg], "counters_preserved": c_after_bad}
                ),
                "passed": bad_rc != 0 and (not guard_ok) and c_after_bad["cnt_cn4"] == 1,
            }
        )

        # 4. Single-family missing-list fallback (v4 list absent -> normal IPv4 routing; v6 list remains active)
        lab.run_in("ns_dut", "nft flush set inet nexvia_pol cn4")
        _reset_counters()
        v4_normal_rc = lab.run_in("ns_cli1", "ping -c 1 -W 1 198.51.100.1", check=False).returncode
        lab.run_in("ns_cli1", "ping -6 -c 1 -W 1 2001:db8:100::1", check=False)
        c_missing_v4 = _read_counters()
        cases.append(
            {
                "name": "单族缺库退回普通路由而不影响另一协议族分类",
                "type": "positive+negative",
                "expected": "cn4 清空后 IPv4 普通转发正常(rc=0, cn4 计数=0)，同时 IPv6 cn6 仍正常工作(计数=1)",
                "actual": json.dumps({"v4_normal_rc": v4_normal_rc, "counters_missing_v4": c_missing_v4}),
                "passed": v4_normal_rc == 0
                and c_missing_v4["cnt_cn4"] == 0
                and c_missing_v4["cnt_cn6"] == 1,
            }
        )
    finally:
        lab.run_in("ns_dut", "nft delete table inet nexvia_pol 2>/dev/null || true", check=False)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-11",
        "gate": "G2",
        "status": "PARTIAL" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(真实来源交叉校验、3份磁盘快照保留与重启恢复) + H(双机内存与 J4125 16GB 存储复测)",
        "candidate_impact": "G2 前置 W 验证通过：nftables auto-merge interval set 可承载万级双栈 CIDR 并实现原子替换与故障保底。",
    }

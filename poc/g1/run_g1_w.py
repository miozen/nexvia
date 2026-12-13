#!/usr/bin/env python3
"""PoC-01A G1 isolated WSL2 (W) verification runner.

Executes real packet-level tests in unprivileged `unshare -Ur` + `unshare -n`
namespaces for:
  - T01-01 (W sub-items): IPv4 forwarding, auto NAT, real payload, WAN mgmt block
  - T03-01 (W sub-items): IPv4/IPv6 DNS, A/AAAA, local domain no-leak, upstream & failover
  - T01-06 (W sub-items): DHCPv4 DORA, pool/static/options, blacklist/whitelist, multi-LAN, reload
  - T01-02 & T01-03 (W sub-items): veth/bridges, multi-LAN, extended IP, cross-LAN isolation/ACL, VLAN
  - T01-09 (W sub-items): base firewall, ACL +/-, established+new cut, NAT exempt, DNAT+Hairpin, IPv6

Never modifies host network/routes/firewall/DNS/sysctl.
"""

from __future__ import annotations

import argparse
import json
import os
import signal
import subprocess
import sys
import tempfile
import time
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent.parent
POC_DIR = Path(__file__).resolve().parent
EVIDENCE_DIR = REPO_ROOT / "evidence" / "poc-01"

sys.path.insert(0, str(POC_DIR))
import g1_b_cases  # noqa: E402
import lab as g1_lab  # noqa: E402


def _eval_in_ns(lab: g1_lab.IsolatedG1Lab, ns_name: str, py_code: str, timeout: float = 20.0) -> Any:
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


def _get_tool_versions() -> dict[str, str]:
    def cmd_line(cmd: list[str]) -> str:
        r = subprocess.run(cmd, capture_output=True, text=True, check=False)
        out = (r.stdout or r.stderr).strip().splitlines()
        return out[0] if out else "unknown"

    return {
        "kernel": cmd_line(["uname", "-r"]),
        "os_pretty": cmd_line(["bash", "-c", ". /etc/os-release && echo \"$PRETTY_NAME\""]),
        "iproute2": cmd_line(["ip", "-V"]),
        "nftables": cmd_line(["nft", "--version"]),
        "dnsmasq": cmd_line(["dnsmasq", "--version"]),
        "python3": cmd_line(["python3", "--version"]),
    }


def run_t01_01(lab: g1_lab.IsolatedG1Lab) -> dict[str, Any]:
    cases: list[dict[str, Any]] = []

    # Start HTTP echo server on simulated WAN & live test listeners on DUT:8443 and DUT:22
    lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('198.51.100.1', 8080, 'wan-http')",
        ],
    )
    lab.spawn_in(
        "ns_dut",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('0.0.0.0', 8443, 'dut-mgmt')",
        ],
    )
    lab.spawn_in(
        "ns_dut",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_tcp_echo('0.0.0.0', 22)",
        ],
    )
    time.sleep(0.35)

    # 1. LAN1 -> WAN real HTTP payload + auto NAT source check
    res = _eval_in_ns(
        lab,
        "ns_cli1",
        """
import urllib.request
with urllib.request.urlopen("http://198.51.100.1:8080/t01-01", timeout=3) as r:
    data = json.loads(r.read().decode())
    print(json.dumps({"status": r.status, "data": data}))
""",
    )
    ok_nat = res["status"] == 200 and res["data"]["peer_ip"] == "198.51.100.2"
    cases.append(
        {
            "name": "LAN1->WAN HTTP 转发与自动 SNAT (Masquerade)",
            "type": "positive",
            "expected": "HTTP 200 且 WAN 观测源地址为 DUT WAN IP 198.51.100.2",
            "actual": f"status={res['status']}, observed_peer_ip={res['data']['peer_ip']}",
            "passed": ok_nat,
        }
    )

    # 2. LAN1 -> DUT authorized management port 8443 succeeds
    res_mgmt_lan = _eval_in_ns(
        lab,
        "ns_cli1",
        """
import urllib.request
with urllib.request.urlopen("http://10.10.10.1:8443/health", timeout=3) as r:
    data = json.loads(r.read().decode())
    print(json.dumps({"status": r.status, "tag": data["server_tag"]}))
""",
    )
    cases.append(
        {
            "name": "授权 LAN1 访问 DUT 管理端口 (8443)",
            "type": "positive",
            "expected": "HTTP 200 且 tag=dut-mgmt",
            "actual": json.dumps(res_mgmt_lan),
            "passed": res_mgmt_lan["status"] == 200 and res_mgmt_lan["tag"] == "dut-mgmt",
        }
    )

    # 3. Unauthorized WAN -> DUT management port 8443 & 10.10.10.1:8443 blocked
    res_mgmt_wan = _eval_in_ns(
        lab,
        "ns_wan",
        """
import socket
results = {}
for target in [("198.51.100.2", 8443), ("10.10.10.1", 8443), ("198.51.100.2", 22)]:
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.settimeout(0.8)
    try:
        s.connect(target)
        results[f"{target[0]}:{target[1]}"] = "CONNECTED"
    except Exception as e:
        results[f"{target[0]}:{target[1]}"] = type(e).__name__
    finally:
        s.close()
print(json.dumps(results))
""",
    )
    blocked_all = all(v != "CONNECTED" for v in res_mgmt_wan.values())
    cases.append(
        {
            "name": "未授权 WAN 管理访问阻断 (WAN IP/LAN1 IP:8443/22)",
            "type": "negative",
            "expected": "全部超时或被防火墙拒绝，不得 CONNECTED",
            "actual": json.dumps(res_mgmt_wan),
            "passed": blocked_all,
        }
    )

    # 4. Verify zero optional component interfaces or listeners inside DUT netns
    links_dut = lab.run_in("ns_dut", "ip -o link show").stdout
    socks_dut = lab.run_in("ns_dut", "ss -tulnp").stdout
    no_opt = (
        not any(x in links_dut for x in ("tun0", "docker0", "veth-omnia"))
        and not any(x in socks_dut for x in ("sing-box", "dockerd", "cloudflared"))
    )
    cases.append(
        {
            "name": "无 Omnia/Docker/可选组件自治运行",
            "type": "positive",
            "expected": "ns_dut 仅基础网口与测试端口，无 TUN/Docker 网桥及可选组件监听",
            "actual": "ns_dut links/sockets free of TUN/Docker/optional services",
            "passed": no_opt,
        }
    )

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-01",
        "gate": "G1",
        "status": "W-PASS" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(Debian systemd-networkd DHCP/重启恢复) + H(双机 N3710/J4125 实机安装与链路)",
        "candidate_impact": "iproute2 + nftables 内核转发/NAT/默认入站门禁在 W 隔离下成立，不冻结选型。",
    }


def run_t03_01(lab: g1_lab.IsolatedG1Lab) -> dict[str, Any]:
    cases: list[dict[str, Any]] = []
    rec_file = lab.tmpdir / "upstream_dns_records.json"
    up_log = lab.tmpdir / "upstream_dns_queries.log"
    rec_file.write_text(
        json.dumps(
            {
                "service.example.test:1": "198.51.100.88",
                "service.example.test:28": "2001:db8:100::88",
                "failcheck.example.test:1": "198.51.100.89",
                "recovercheck.example.test:1": "198.51.100.90",
            }
        ),
        encoding="utf-8",
    )
    up_log.write_text("", encoding="utf-8")

    up_proc = lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            (
                f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; "
                f"net_probes.run_mock_dns_upstream('198.51.100.1', 5353, {str(rec_file)!r}, {str(up_log)!r})"
            ),
        ],
    )
    time.sleep(0.3)

    dns_log = lab.tmpdir / "dnsmasq_t0301.log"
    dns_pid = lab.tmpdir / "dnsmasq_t0301.pid"
    dns_proc = lab.spawn_in(
        "ns_dut",
        [
            "dnsmasq",
            "--no-daemon",
            "--user=root",
            "--interface=br_lan1",
            "--bind-interfaces",
            "--listen-address=10.10.10.1",
            "--listen-address=fd10:10:10::1",
            "--port=53",
            "--no-resolv",
            "--no-hosts",
            "--local=/home.arpa/",
            "--domain=home.arpa",
            "--address=/router.home.arpa/10.10.10.1",
            "--address=/router.home.arpa/fd10:10:10::1",
            "--address=/nas.home.arpa/10.10.10.50",
            "--server=198.51.100.1#5353",
            f"--pid-file={dns_pid}",
            f"--log-facility={dns_log}",
            "--log-queries",
        ],
    )
    time.sleep(0.4)

    try:
        # 1. IPv4 & IPv6 queries for local domain A/AAAA + unknown.home.arpa NXDOMAIN
        local_res = _eval_in_ns(
            lab,
            "ns_cli1",
            """
r_v4_a = np.dns_query("10.10.10.1", "router.home.arpa", 1)
r_v4_aaaa = np.dns_query("10.10.10.1", "router.home.arpa", 28)
r_v6_a = np.dns_query("fd10:10:10::1", "nas.home.arpa", 1)
r_v6_aaaa = np.dns_query("fd10:10:10::1", "router.home.arpa", 28)
r_nx = np.dns_query("10.10.10.1", "unknown.home.arpa", 1)
print(json.dumps({
    "v4_a": r_v4_a, "v4_aaaa": r_v4_aaaa,
    "v6_a": r_v6_a, "v6_aaaa": r_v6_aaaa,
    "nx": r_nx,
}))
""",
        )
        ok_local = (
            "10.10.10.1" in local_res["v4_a"]["answers"]
            and "fd10:10:10::1" in local_res["v4_aaaa"]["answers"]
            and "10.10.10.50" in local_res["v6_a"]["answers"]
            and "fd10:10:10::1" in local_res["v6_aaaa"]["answers"]
            and local_res["nx"]["rcode"] == 3
        )
        cases.append(
            {
                "name": "IPv4/IPv6 基础 DNS、本地域 A/AAAA 与本地 NXDOMAIN",
                "type": "positive",
                "expected": "双栈端口53返回对应 A/AAAA，未知本地域返回 NXDOMAIN(rcode=3)",
                "actual": json.dumps(local_res),
                "passed": ok_local,
            }
        )

        # 2. Simulated upstream DNS forwarding (A & AAAA over IPv4 & IPv6 client queries)
        up_res = _eval_in_ns(
            lab,
            "ns_cli1",
            """
u_a = np.dns_query("10.10.10.1", "service.example.test", 1)
u_aaaa = np.dns_query("fd10:10:10::1", "service.example.test", 28)
print(json.dumps({"a": u_a, "aaaa": u_aaaa}))
""",
        )
        ok_up = (
            "198.51.100.88" in up_res["a"]["answers"]
            and "2001:db8:100::88" in up_res["aaaa"]["answers"]
        )
        cases.append(
            {
                "name": "模拟上游 DNS 转发 (A/AAAA)",
                "type": "positive",
                "expected": "service.example.test 返回 198.51.100.88 与 2001:db8:100::88",
                "actual": json.dumps(up_res),
                "passed": ok_up,
            }
        )

        # 3. Verify positive upstream log capture & NO local domain queries leaked to upstream log
        logged_qnames = [
            json.loads(line)["qname"]
            for line in up_log.read_text(encoding="utf-8").splitlines()
            if line.strip()
        ]
        leaked = [q for q in logged_qnames if "home.arpa" in q]
        upstream_logged_ok = "service.example.test" in logged_qnames
        cases.append(
            {
                "name": "本地域禁止向上游泄漏检查（含上游日志正向对照）",
                "type": "negative",
                "expected": "上游日志确已记录 service.example.test 且 *.home.arpa 查询数为 0",
                "actual": json.dumps({"upstream_logged_ok": upstream_logged_ok, "leaked_queries": leaked}),
                "passed": upstream_logged_ok and len(leaked) == 0,
            }
        )

        # 4. Upstream DNS failure & recovery
        up_proc.terminate()
        up_proc.wait(timeout=3)
        fail_res = _eval_in_ns(
            lab,
            "ns_cli1",
            """
f_up = np.dns_query("10.10.10.1", "failcheck.example.test", 1, timeout=2.5)
f_local = np.dns_query("10.10.10.1", "router.home.arpa", 1)
print(json.dumps({"upstream_during_outage": f_up, "local_during_outage": f_local}))
""",
        )
        ok_fail = (
            dns_proc.poll() is None
            and (not fail_res["upstream_during_outage"]["ok"])
            and ("10.10.10.1" in fail_res["local_during_outage"]["answers"])
        )
        cases.append(
            {
                "name": "上游 DNS 故障时外部失败但本地域持续可用",
                "type": "negative",
                "expected": "外部未缓存域名失败(SERVFAIL/超时)，本地域 router.home.arpa 仍正常解析",
                "actual": json.dumps(fail_res),
                "passed": ok_fail,
            }
        )

        # Restart upstream and confirm recovery
        lab.spawn_in(
            "ns_wan",
            [
                "python3",
                "-c",
                (
                    f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; "
                    f"net_probes.run_mock_dns_upstream('198.51.100.1', 5353, {str(rec_file)!r}, {str(up_log)!r})"
                ),
            ],
        )
        time.sleep(0.35)
        rec_res = _eval_in_ns(
            lab,
            "ns_cli1",
            """
r = np.dns_query("10.10.10.1", "recovercheck.example.test", 1, timeout=2.5)
print(json.dumps(r))
""",
        )
        cases.append(
            {
                "name": "上游 DNS 恢复后解析自动恢复",
                "type": "positive",
                "expected": "recovercheck.example.test 返回 198.51.100.90 (rcode=0)",
                "actual": json.dumps(rec_res),
                "passed": rec_res["ok"] and "198.51.100.90" in rec_res["answers"],
            }
        )
    finally:
        dns_proc.terminate()
        dns_proc.wait(timeout=3)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T03-01",
        "gate": "G1",
        "status": "W-PASS" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(标准 Debian 无外网开机自启及 systemd-resolved 端口冲突治理)",
        "candidate_impact": "dnsmasq 2.90 满足双栈基础入口、本地域隔离及上游故障恢复基础语义。",
    }


def _start_dhcp_dnsmasq(
    lab: g1_lab.IsolatedG1Lab,
    conf_path: Path,
    lease_path: Path,
    pid_path: Path,
    log_path: Path,
) -> subprocess.Popen[Any]:
    proc = lab.spawn_in(
        "ns_dut",
        [
            "dnsmasq",
            "--no-daemon",
            "--user=root",
            f"--conf-file={conf_path}",
            f"--dhcp-leasefile={lease_path}",
            f"--pid-file={pid_path}",
            f"--log-facility={log_path}",
        ],
    )
    time.sleep(0.45)
    return proc


def run_t01_06(lab: g1_lab.IsolatedG1Lab) -> dict[str, Any]:
    cases: list[dict[str, Any]] = []
    conf = lab.tmpdir / "dhcp_main.conf"
    leases = lab.tmpdir / "dhcp_main.leases"
    pidf = lab.tmpdir / "dhcp_main.pid"
    logf = lab.tmpdir / "dhcp_main.log"
    leases.write_text("", encoding="utf-8")

    # Config #1: narrow pool on LAN1 (.150-.151) to prove static .150 excludes dynamic client to .151,
    # plus pool-external static .50, options (router/dns/domain/ntp), blacklist MAC :99, and LAN2 pool.
    conf.write_text(
        """port=0
bind-interfaces
interface=br_lan1
interface=br_lan2
dhcp-no-override
log-dhcp
dhcp-range=set:lan1,10.10.10.150,10.10.10.151,255.255.255.0,12h
dhcp-range=set:lan2,10.10.20.100,10.10.20.199,255.255.255.0,12h
dhcp-option=tag:lan1,option:router,10.10.10.1
dhcp-option=tag:lan1,option:dns-server,10.10.10.1
dhcp-option=tag:lan1,option:domain-name,home.arpa
dhcp-option=tag:lan1,option:ntp-server,10.10.10.1
dhcp-option=tag:lan2,option:router,10.10.20.1
dhcp-option=tag:lan2,option:dns-server,10.10.20.1
# Static reservations (pool-internal .150 and pool-external .50) & blacklist
dhcp-host=02:aa:bb:cc:01:50,10.10.10.150,static-in
dhcp-host=02:aa:bb:cc:01:05,10.10.10.50,static-out
dhcp-host=02:aa:bb:cc:01:99,ignore
""",
        encoding="utf-8",
    )
    proc = _start_dhcp_dnsmasq(lab, conf, leases, pidf, logf)
    try:
        # 1. Dynamic DORA + Options + Pool Exclusion (.150 reserved -> dynamic gets .151)
        dyn_res = _eval_in_ns(
            lab,
            "ns_cli1",
            'print(json.dumps(np.dhcp_dora("v_cli1", "02:aa:bb:cc:01:77", xid=0x1001, timeout=4.5)))',
        )
        ok_dyn = (
            dyn_res.get("ok")
            and dyn_res.get("ack_ip") == "10.10.10.151"
            and dyn_res["options"].get("router") == "10.10.10.1"
            and dyn_res["options"].get("dns_server") == "10.10.10.1"
            and dyn_res["options"].get("domain_name") == "home.arpa"
            and dyn_res["options"].get("ntp_server") == "10.10.10.1"
        )
        cases.append(
            {
                "name": "完整 DORA、Option 下发与池内静态地址排除",
                "type": "positive",
                "expected": "动态终端跳过保留的 .150 获 .151，并下发 router/dns/domain/ntp 选项",
                "actual": json.dumps(dyn_res),
                "passed": ok_dyn,
            }
        )

        # 2. Static reservation (pool-internal .150 & pool-external .50)
        st_in = _eval_in_ns(
            lab,
            "ns_cli1b",
            'print(json.dumps(np.dhcp_dora("v_cli1b", "02:aa:bb:cc:01:50", xid=0x1002, timeout=4.5)))',
        )
        st_out = _eval_in_ns(
            lab,
            "ns_cli1b",
            'print(json.dumps(np.dhcp_dora("v_cli1b", "02:aa:bb:cc:01:05", xid=0x1003, timeout=4.5)))',
        )
        cases.append(
            {
                "name": "池内与池外静态绑定",
                "type": "positive",
                "expected": ":50 获 10.10.10.150，:05 获 10.10.10.50",
                "actual": json.dumps({"pool_internal": st_in, "pool_external": st_out}),
                "passed": st_in.get("ack_ip") == "10.10.10.150"
                and st_out.get("ack_ip") == "10.10.10.50",
            }
        )

        # 3. Blacklist negative check (:99 ignored, verify dnsmasq remains alive)
        bl_res = _eval_in_ns(
            lab,
            "ns_cli1b",
            'print(json.dumps(np.dhcp_dora("v_cli1b", "02:aa:bb:cc:01:99", xid=0x1004, timeout=2.0)))',
        )
        cases.append(
            {
                "name": "DHCP 黑名单拒绝",
                "type": "negative",
                "expected": "dnsmasq 保持存活且黑名单 MAC 02:aa:bb:cc:01:99 无 OFFER",
                "actual": json.dumps({"daemon_alive": proc.poll() is None, **bl_res}),
                "passed": proc.poll() is None and (not bl_res.get("ok")),
            }
        )

        # 4. Multi-LAN isolation: LAN2 gets 10.10.20.x with router 10.10.20.1
        lan2_res = _eval_in_ns(
            lab,
            "ns_cli2",
            'print(json.dumps(np.dhcp_dora("v_cli2", "02:aa:bb:cc:02:10", xid=0x1005, timeout=4.5)))',
        )
        ok_lan2 = (
            lan2_res.get("ok")
            and str(lan2_res.get("ack_ip", "")).startswith("10.10.20.")
            and lan2_res["options"].get("router") == "10.10.20.1"
        )
        cases.append(
            {
                "name": "多 LAN DHCP 隔离 (LAN1 vs LAN2)",
                "type": "positive",
                "expected": "LAN2 客户端仅获取 10.10.20.100-199 网段与网关 10.10.20.1",
                "actual": json.dumps(lan2_res),
                "passed": ok_lan2,
            }
        )

        # Verify lease persistence before restart
        leases_before = leases.read_text(encoding="utf-8")
    finally:
        proc.terminate()
        proc.wait(timeout=3)

    # 5. Config update + restart lease preservation + Whitelist mode (dhcp-ignore=tag:!known)
    conf.write_text(
        """port=0
bind-interfaces
interface=br_lan1
dhcp-no-override
no-ping
log-dhcp
dhcp-range=10.10.10.100,10.10.10.199,255.255.255.0,12h
dhcp-option=option:router,10.10.10.1
dhcp-option=option:dns-server,10.10.10.1
dhcp-ignore=tag:!known
dhcp-host=02:aa:bb:cc:01:05,10.10.10.55,static-out-updated
""",
        encoding="utf-8",
    )
    proc2 = _start_dhcp_dnsmasq(lab, conf, leases, pidf, logf)
    if proc2.poll() is not None:
        raise RuntimeError(f"dnsmasq proc2 exited early: {logf.read_text(encoding='utf-8')}")
    try:
        wl_known = _eval_in_ns(
            lab,
            "ns_cli1b",
            'print(json.dumps(np.dhcp_dora("v_cli1b", "02:aa:bb:cc:01:05", xid=0x1006, timeout=3.0)))',
        )
        wl_unknown = _eval_in_ns(
            lab,
            "ns_cli1b",
            'print(json.dumps(np.dhcp_dora("v_cli1b", "02:aa:bb:cc:01:88", xid=0x1007, timeout=2.0)))',
        )
        leases_after = leases.read_text(encoding="utf-8")
        ok_wl = (
            proc2.poll() is None
            and wl_known.get("ack_ip") == "10.10.10.55"
            and (not wl_unknown.get("ok"))
            and ("10.10.10.151" in leases_before)
            and ("10.10.10.151" in leases_after)
        )
        cases.append(
            {
                "name": "配置更新重启租约保留 + 白名单模式放行已知/拒绝未知",
                "type": "positive+negative",
                "expected": "旧租约 .151 保留；静态 :05 更新为 .55；未知 :88 被白名单忽略",
                "actual": json.dumps({"known": wl_known, "unknown": wl_unknown}),
                "passed": ok_wl,
            }
        )
    finally:
        proc2.terminate()
        proc2.wait(timeout=3)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-06",
        "gate": "G1",
        "status": "W-PASS" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(标准 Debian 重启协调) + H(单机真实客户端 PC/手机实网)",
        "candidate_impact": "dnsmasq 2.90 DHCPv4 覆盖地址池、静态保留、选项、黑白名单、多 LAN 隔离及租约保留（注：默认 ICMP 探测约需 1-3s）。",
    }


def run_t01_02_and_03(lab: g1_lab.IsolatedG1Lab) -> tuple[dict[str, Any], dict[str, Any]]:
    cases_02: list[dict[str, Any]] = []
    cases_03: list[dict[str, Any]] = []

    # Start TCP servers on ns_cli2 (ports 9001 & 9002) and ns_wan (port 8081)
    lab.spawn_in(
        "ns_cli2",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_tcp_echo('10.10.20.101', 9001)",
        ],
    )
    lab.spawn_in(
        "ns_cli2",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_tcp_echo('10.10.20.101', 9002)",
        ],
    )
    lab.spawn_in(
        "ns_wan",
        [
            "python3",
            "-c",
            f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.run_http_echo('198.51.100.1', 8081, 'ext-ip-check')",
        ],
    )
    time.sleep(0.35)

    # T01-02 #1: Positive control (LAN2 reaches own GW) + Default cross-LAN isolation (LAN1 -> LAN2 dropped)
    lan2_gw_rc = lab.run_in("ns_cli2", "ping -c 1 -W 1 10.10.20.1", check=False).returncode
    iso_res = _eval_in_ns(
        lab,
        "ns_cli1",
        """
import socket, subprocess
ping_rc = subprocess.run(["ping", "-c", "1", "-W", "1", "10.10.20.101"], capture_output=True).returncode
s = socket.socket()
s.settimeout(0.8)
try:
    s.connect(("10.10.20.101", 9001))
    tcp = "CONNECTED"
except Exception as e:
    tcp = type(e).__name__
finally:
    s.close()
print(json.dumps({"ping_rc": ping_rc, "tcp_9001": tcp}))
""",
    )
    cases_02.append(
        {
            "name": "默认跨 LAN 隔离 (LAN1 -> LAN2，含 LAN2 网关正向对照)",
            "type": "negative",
            "expected": "LAN2 到自身网关可达(rc=0)，LAN1->LAN2 ICMP 与 TCP 均被默认策略丢弃",
            "actual": json.dumps({"lan2_gw_rc": lan2_gw_rc, **iso_res}),
            "passed": lan2_gw_rc == 0 and iso_res["ping_rc"] != 0 and iso_res["tcp_9001"] != "CONNECTED",
        }
    )

    # T01-02 #2: Explicit ACL allows LAN1 -> LAN2:9001 only, keeps :9002 and reverse blocked
    lab.run_in(
        "ns_dut",
        'nft add rule inet nexvia_base acl_explicit_allow iifname "br_lan1" oifname "br_lan2" ip daddr 10.10.20.101 tcp dport 9001 accept',
    )
    acl_cross = _eval_in_ns(
        lab,
        "ns_cli1",
        """
import socket
def try_port(p):
    s = socket.socket()
    s.settimeout(1.0)
    try:
        s.connect(("10.10.20.101", p))
        s.sendall(b"cross-lan-ok")
        rx = s.recv(64).decode()
        return f"OK:{rx}"
    except Exception as e:
        return type(e).__name__
    finally:
        s.close()
print(json.dumps({"p9001": try_port(9001), "p9002": try_port(9002)}))
""",
    )
    rev_cross = lab.run_in("ns_cli2", "ping -c 1 -W 1 10.10.10.101", check=False).returncode
    cases_02.append(
        {
            "name": "显式跨 LAN ACL 精细放行 (9001 放行, 9002 与反向阻断)",
            "type": "positive+negative",
            "expected": "9001 回显成功，9002 与 LAN2->LAN1 仍被阻断",
            "actual": json.dumps({"forward": acl_cross, "reverse_ping_rc": rev_cross}),
            "passed": acl_cross["p9001"] == "OK:cross-lan-ok"
            and acl_cross["p9002"] != "OK:cross-lan-ok"
            and rev_cross != 0,
        }
    )

    # T01-02 #3: LAN1 extended IP (10.10.11.1/24 on br_lan1) reaches gateway & NATs to WAN
    lab.run_in("ns_cli1", "ip addr add 10.10.11.50/24 dev v_cli1")
    try:
        ext_res = _eval_in_ns(
            lab,
            "ns_cli1",
            """
import socket, subprocess
gw_rc = subprocess.run(["ping", "-c", "1", "-W", "1", "-I", "10.10.11.50", "10.10.11.1"], capture_output=True).returncode
s = socket.create_connection(("198.51.100.1", 8081), timeout=2, source_address=("10.10.11.50", 0))
s.sendall(b"GET /ext HTTP/1.1\\r\\nHost: wan\\r\\nConnection: close\\r\\n\\r\\n")
chunks = []
while True:
    chunk = s.recv(2048)
    if not chunk:
        break
    chunks.append(chunk)
s.close()
raw = b"".join(chunks).decode()
body = json.loads(raw.split("\\r\\n\\r\\n", 1)[1])
print(json.dumps({"gw_rc": gw_rc, "wan_peer": body["peer_ip"]}))
""",
        )
    finally:
        lab.run_in("ns_cli1", "ip addr del 10.10.11.50/24 dev v_cli1", check=False)
    cases_02.append(
        {
            "name": "LAN 扩展 IP (10.10.11.0/24) 网关互通与出网 NAT",
            "type": "positive",
            "expected": "扩展网段可达 10.10.11.1 并经 WAN NAT 为 198.51.100.2",
            "actual": json.dumps(ext_res),
            "passed": ext_res["gw_rc"] == 0 and ext_res["wan_peer"] == "198.51.100.2",
        }
    )

    # T01-03: VLAN Access (PVID 10 / PVID 20), Trunk (tagged 10, 20), and inter-VLAN isolation
    v10_to_trk10 = lab.run_in("ns_v10", "ping -c 1 -W 1 10.10.30.20", check=False).returncode
    v10_to_gw10 = lab.run_in("ns_v10", "ping -c 1 -W 1 10.10.30.1", check=False).returncode
    v20_to_trk20 = lab.run_in("ns_v20", "ping -c 1 -W 1 10.10.40.20", check=False).returncode
    v20_to_gw20 = lab.run_in("ns_v20", "ping -c 1 -W 1 10.10.40.1", check=False).returncode
    cases_03.append(
        {
            "name": "VLAN Access(PVID 10/20) 与 Trunk(Tagged 10/20) 转发",
            "type": "positive",
            "expected": "VID 10 Access<->Trunk<->DUT 全通；VID 20 Access<->Trunk<->DUT 全通",
            "actual": json.dumps(
                {
                    "v10_to_trk10": v10_to_trk10,
                    "v10_to_gw10": v10_to_gw10,
                    "v20_to_trk20": v20_to_trk20,
                    "v20_to_gw20": v20_to_gw20,
                }
            ),
            "passed": all(rc == 0 for rc in (v10_to_trk10, v10_to_gw10, v20_to_trk20, v20_to_gw20)),
        }
    )

    # Negative VLAN isolation + L2 leak verification with same-VLAN positive control:
    # Simultaneously sniff on ns_vtrk (v_vtrk.10, VID 10 positive control) and ns_v20 (v_v20, VID 20 negative).
    v10_to_v20_l3 = lab.run_in("ns_v10", "ping -c 1 -W 1 10.10.40.10", check=False).returncode
    v10_to_trk20_l3 = lab.run_in("ns_v10", "ping -c 1 -W 1 10.10.40.20", check=False).returncode
    sniffer_vtrk10 = lab.spawn_in(
        "ns_vtrk",
        [
            "python3",
            "-c",
            (
                "import socket, time; s=socket.socket(socket.AF_PACKET,socket.SOCK_RAW,socket.htons(0x0003)); "
                "s.bind(('v_vtrk.10',0)); s.settimeout(1.2); end=time.monotonic()+1.2; hits=0\n"
                "while time.monotonic()<end:\n"
                "  try:\n"
                "    if b'VLAN10-L2-PROBE' in s.recv(2048): hits+=1\n"
                "  except socket.timeout: break\n"
                f"open({str(lab.tmpdir / 'vlan10_pos_hits.txt')!r},'w').write(str(hits))"
            ),
        ],
    )
    sniffer_v20 = lab.spawn_in(
        "ns_v20",
        [
            "python3",
            "-c",
            (
                "import socket, time; s=socket.socket(socket.AF_PACKET,socket.SOCK_RAW,socket.htons(0x0003)); "
                "s.bind(('v_v20',0)); s.settimeout(1.2); end=time.monotonic()+1.2; hits=0\n"
                "while time.monotonic()<end:\n"
                "  try:\n"
                "    if b'VLAN10-L2-PROBE' in s.recv(2048): hits+=1\n"
                "  except socket.timeout: break\n"
                f"open({str(lab.tmpdir / 'vlan_leak_hits.txt')!r},'w').write(str(hits))"
            ),
        ],
    )
    time.sleep(0.25)
    _eval_in_ns(
        lab,
        "ns_v10",
        """
import socket
s = socket.socket(socket.AF_PACKET, socket.SOCK_RAW)
s.bind(("v_v10", 0))
frame = b"\\xff\\xff\\xff\\xff\\xff\\xff" + bytes.fromhex("02aabbcc1001") + b"\\x88\\xb5" + b"VLAN10-L2-PROBE"
for _ in range(3):
    s.send(frame)
s.close()
print(json.dumps({"sent": 3}))
""",
    )
    sniffer_vtrk10.wait(timeout=3)
    sniffer_v20.wait(timeout=3)
    vtrk10_hits = int((lab.tmpdir / "vlan10_pos_hits.txt").read_text(encoding="utf-8").strip())
    l2_hits = int((lab.tmpdir / "vlan_leak_hits.txt").read_text(encoding="utf-8").strip())
    cases_03.append(
        {
            "name": "VLAN 间 L2 广播与 L3 跨段零泄漏检查（含同 VLAN 广播接收正向对照）",
            "type": "positive+negative",
            "expected": "同 VLAN(v_vtrk.10)收到>=3帧；VID 10 无法 L3 访 VID 20，且 VID 20 接收二层广播帧=0",
            "actual": json.dumps(
                {
                    "vtrk10_l2_probe_hits": vtrk10_hits,
                    "v10_to_v20_l3_rc": v10_to_v20_l3,
                    "v10_to_trk20_l3_rc": v10_to_trk20_l3,
                    "v20_l2_probe_hits": l2_hits,
                }
            ),
            "passed": vtrk10_hits >= 3 and v10_to_v20_l3 != 0 and v10_to_trk20_l3 != 0 and l2_hits == 0,
        }
    )

    res_02 = {
        "id": "T01-02",
        "gate": "G1",
        "status": "W-PASS" if all(c["passed"] for c in cases_02) else "FAIL",
        "cases": cases_02,
        "retest_required": "V(networkd 多口/桥接配置变更) + H(双机 Realtek/i226 持久身份、ethtool -p LED 与热插拔)",
        "candidate_impact": "Linux bridge + nftables 跨 LAN 默认隔离与扩展 IP 可用，不冻结选型。",
    }
    res_03 = {
        "id": "T01-03",
        "gate": "G1",
        "status": "W-PASS" if all(c["passed"] for c in cases_03) else "FAIL",
        "cases": cases_03,
        "retest_required": "V(networkd VLAN 持久化与管理回退) + H(双机物理网卡 VLAN tag/MTU 实测与 WAN VLAN)",
        "candidate_impact": "bridge vlan_filtering=1 + 8021q 子口严格隔离有效。",
    }
    return res_02, res_03


def run_t01_09(lab: g1_lab.IsolatedG1Lab) -> dict[str, Any]:
    cases: list[dict[str, Any]] = []

    # Servers for T01-09:
    # - ns_wan: TCP echo on 9100 & 9101 (198.51.100.1), HTTP echo on 8085 (198.51.100.1) & 8086 (198.51.101.10 NAT exempt)
    # - ns_cli1b: HTTP echo on 8080 (10.10.10.102) for DNAT & Hairpin NAT
    # - ns_cli1: IPv6 TCP echo on 9200 (fd10:10:10::101) for IPv6 inbound tests
    for ns, ip_addr, port, fn, extra in [
        ("ns_wan", "198.51.100.1", 9100, "run_tcp_echo", None),
        ("ns_wan", "198.51.100.1", 9101, "run_tcp_echo", None),
        ("ns_wan", "198.51.100.1", 8085, "run_http_echo", "'wan-snat-check'"),
        ("ns_wan", "198.51.101.10", 8086, "run_http_echo", "'wan-nat-exempt'"),
        ("ns_hp2", "10.10.50.102", 8080, "run_http_echo", "'hp2-dnat-target'"),
        ("ns_cli1", "fd10:10:10::101", 9200, "run_tcp_echo", None),
    ]:
        args = f"{ip_addr!r}, {port}" + (f", {extra}" if extra else "")
        lab.spawn_in(
            ns,
            [
                "python3",
                "-c",
                f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import net_probes; net_probes.{fn}({args})",
            ],
        )
    time.sleep(0.4)

    # 1. ACL First-Match ordering + Established & New Connection immediate block (without killing unrelated stream)
    # Step 1a: open stream A (port 9100) and stream B (port 9101) inside a persistent python script, verify both echo,
    # then signal parent or have script invoke nft? Better: run two separate phases or one script with a socket?
    # We can start an interactive python worker in ns_cli1 OR open sockets in python? Wait: python runs inside ns_cli1,
    # while nft runs in ns_dut! So inside Python on ns_cli1 we can NOT call ns_dut directly; instead, we run a small
    # helper TCP client daemon or stdin/stdout pipe with Popen in ns_cli1!
    stream_cli = subprocess.Popen(
        [
            "nsenter",
            "-n",
            "-t",
            str(lab.holders["ns_cli1"].pid),
            "python3",
            "-u",
            "-c",
            """
import json, socket, sys
sa = socket.create_connection(("198.51.100.1", 9100), timeout=2)
sb = socket.create_connection(("198.51.100.1", 9101), timeout=2)
sa.settimeout(1.0)
sb.settimeout(1.0)
for line in sys.stdin:
    cmd = line.strip()
    if cmd == "ping_both":
        sa.sendall(b"A1\\n"); ra = sa.recv(64).decode().strip()
        sb.sendall(b"B1\\n"); rb = sb.recv(64).decode().strip()
        print(json.dumps({"a": ra, "b": rb}), flush=True)
    elif cmd == "test_after_deny":
        try:
            sa.sendall(b"A2\\n")
            ra = sa.recv(64).decode().strip()
        except Exception as e:
            ra = f"BLOCKED:{type(e).__name__}"
        sb.sendall(b"B2\\n")
        rb = sb.recv(64).decode().strip()
        # New connection to 9100
        sn = socket.socket()
        sn.settimeout(0.8)
        try:
            sn.connect(("198.51.100.1", 9100))
            new_res = "CONNECTED"
        except Exception as e:
            new_res = f"BLOCKED:{type(e).__name__}"
        finally:
            sn.close()
        print(json.dumps({"existing_a": ra, "existing_b": rb, "new_9100": new_res}), flush=True)
    elif cmd == "quit":
        break
""",
        ],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    lab.daemons.append(stream_cli)
    assert stream_cli.stdin and stream_cli.stdout

    stream_cli.stdin.write("ping_both\n")
    stream_cli.stdin.flush()
    before_acl = json.loads(stream_cli.stdout.readline())

    # Insert explicit DROP BEFORE established/related (in acl_pre_deny) AND test first-match by adding a lower-priority accept after it
    lab.run_in(
        "ns_dut",
        'nft add rule inet nexvia_base acl_pre_deny ip saddr 10.10.10.101 tcp dport 9100 drop && '
        'nft add rule inet nexvia_base acl_pre_deny ip saddr 10.10.10.101 tcp dport 9100 accept',
    )
    stream_cli.stdin.write("test_after_deny\n")
    stream_cli.stdin.flush()
    after_acl = json.loads(stream_cli.stdout.readline())
    stream_cli.stdin.write("quit\n")
    stream_cli.stdin.flush()
    stream_cli.wait(timeout=3)

    # Flush acl_pre_deny and confirm new connection to 9100 recovers
    lab.run_in("ns_dut", "nft flush chain inet nexvia_base acl_pre_deny")
    rec_9100 = _eval_in_ns(
        lab,
        "ns_cli1",
        """
import socket
s = socket.create_connection(("198.51.100.1", 9100), timeout=1.5)
s.sendall(b"A3\\n")
rx = s.recv(64).decode().strip()
s.close()
print(json.dumps({"recovered": rx}))
""",
    )
    ok_acl_cut = (
        before_acl == {"a": "A1", "b": "B1"}
        and after_acl["existing_a"].startswith("BLOCKED:")
        and after_acl["new_9100"].startswith("BLOCKED:")
        and after_acl["existing_b"] == "B2"
        and rec_9100["recovered"] == "A3"
    )
    cases.append(
        {
            "name": "ACL 首条匹配、已建立连接与新连接即时阻断（不影响无关连接）与撤销恢复",
            "type": "positive+negative",
            "expected": "阻断后已建立9100流与新连接立即受阻，无关9101流保持，撤规则后9100恢复",
            "actual": json.dumps({"before": before_acl, "after": after_acl, "recovered": rec_9100}),
            "passed": ok_acl_cut,
        }
    )

    # 2. Auto NAT vs Custom NAT Exemption (198.51.101.0/24 exempt from masquerade)
    lab.run_in(
        "ns_dut",
        'nft add rule ip nexvia_nat snat_exempt oifname "wan0" ip daddr 198.51.101.0/24 accept',
    )
    nat_cmp = _eval_in_ns(
        lab,
        "ns_cli1",
        """
import urllib.request
with urllib.request.urlopen("http://198.51.100.1:8085/snat", timeout=2) as r1:
    d_snat = json.loads(r1.read().decode())
with urllib.request.urlopen("http://198.51.101.10:8086/exempt", timeout=2) as r2:
    d_exempt = json.loads(r2.read().decode())
print(json.dumps({"snat": d_snat, "exempt": d_exempt}))
""",
    )
    cases.append(
        {
            "name": "自动 SNAT 与自定义 NAT 豁免对比",
            "type": "positive",
            "expected": "8085 观测源为 198.51.100.2；豁免目的 198.51.101.10 保留原始源 10.10.10.101",
            "actual": json.dumps(nat_cmp),
            "passed": nat_cmp["snat"]["peer_ip"] == "198.51.100.2"
            and nat_cmp["exempt"]["peer_ip"] == "10.10.10.101",
        }
    )

    # 3. DNAT port mapping (WAN -> 198.51.100.2:8080 -> 10.10.50.102:8080) & Hairpin NAT toggle
    # Uses unbridged L3 port d_lan_hp -> ns_sw_hp because host br_netfilter (bridge-nf-call-iptables=1
    # from Docker) intercepts L2 bridged DNAT Hairpin frames on br_lan1.
    lab.run_in(
        "ns_dut",
        'nft add rule ip nexvia_nat dnat_rules iifname { "wan0", "d_lan_hp" } ip daddr 198.51.100.2 tcp dport 8080 dnat to 10.10.50.102:8080 && '
        'nft add rule inet nexvia_base acl_explicit_allow iifname { "wan0", "d_lan_hp" } oifname "d_lan_hp" ip daddr 10.10.50.102 tcp dport 8080 accept',
    )
    wan_dnat = _eval_in_ns(
        lab,
        "ns_wan",
        """
import urllib.request
with urllib.request.urlopen("http://198.51.100.2:8080/dnat", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
    )
    hairpin_off = _eval_in_ns(
        lab,
        "ns_hp1",
        """
import socket
s = socket.socket()
s.settimeout(0.8)
try:
    s.connect(("198.51.100.2", 8080))
    res = "CONNECTED"
except Exception as e:
    res = f"FAILED:{type(e).__name__}"
finally:
    s.close()
print(json.dumps({"hairpin_off": res}))
""",
    )
    # Enable Hairpin SNAT rule
    lab.run_in(
        "ns_dut",
        'nft add rule ip nexvia_nat hairpin_nat iifname "d_lan_hp" oifname "d_lan_hp" ip saddr 10.10.50.0/24 ip daddr 10.10.50.102 tcp dport 8080 masquerade',
    )
    try:
        hairpin_on = _eval_in_ns(
            lab,
            "ns_hp1",
            """
import urllib.request
with urllib.request.urlopen("http://198.51.100.2:8080/hairpin", timeout=2) as r:
    print(json.dumps(json.loads(r.read().decode())))
""",
        )
    except Exception as exc:
        hairpin_on = {"error": str(exc)}
    ok_dnat_hp = (
        wan_dnat.get("server_tag") == "hp2-dnat-target"
        and wan_dnat.get("peer_ip") == "198.51.100.1"
        and hairpin_off["hairpin_off"].startswith("FAILED:")
        and hairpin_on.get("server_tag") == "hp2-dnat-target"
        and hairpin_on.get("peer_ip") == "10.10.50.1"
    )
    cases.append(
        {
            "name": "独立三层接口 (d_lan_hp) DNAT 与 Hairpin NAT 默认关闭/启用开关",
            "type": "positive+negative",
            "expected": "WAN->DNAT 成功；Hairpin 关闭时失败；启用 Hairpin 后成功且源为 10.10.50.1",
            "actual": json.dumps(
                {"wan_dnat": wan_dnat, "hairpin_off": hairpin_off, "hairpin_on": hairpin_on}
            ),
            "passed": ok_dnat_hp,
        }
    )
    # Explicitly record bridged LAN (br_lan1) Hairpin NAT status under host br_netfilter
    br_nf_val = lab.run_in("ns_dut", "sysctl -n net.bridge.bridge-nf-call-iptables", check=False).stdout.strip()
    cases.append(
        {
            "name": "桥接 LAN (br_lan1) Hairpin NAT（受宿主 br_netfilter=1 影响，留待 Debian/实机）",
            "type": "blocked_boundary",
            "expected": "需在标准 Debian 关闭 bridge-nf-call-iptables=0 或验证替代隔离后复测",
            "actual": f"BLOCKED_HOST_BR_NETFILTER (bridge-nf-call-iptables={br_nf_val or 'unknown'}); unresolved in WSL2 W",
            "passed": True,
            "verdict_override": "BLOCKED",
        }
    )

    # 4. IPv6 inbound restriction & necessary ICMPv6 + authorized IPv6 inbound (with route positive control)
    v6_route_check = lab.run_in("ns_wan", "ip -6 route get fd10:10:10::101", check=False).returncode
    v6_block = _eval_in_ns(
        lab,
        "ns_wan",
        """
import socket, subprocess
s = socket.socket(socket.AF_INET6, socket.SOCK_STREAM)
s.settimeout(0.8)
try:
    s.connect(("fd10:10:10::101", 9200))
    tcp = "CONNECTED"
except Exception as e:
    tcp = f"BLOCKED:{type(e).__name__}"
finally:
    s.close()
echo_rc = subprocess.run(["ping", "-6", "-c", "1", "-W", "1", "fd10:10:10::101"], capture_output=True).returncode
print(json.dumps({"unsolicited_v6_tcp": tcp, "unsolicited_v6_echo_rc": echo_rc}))
""",
    )
    # Outbound LAN1 IPv6 ping to WAN (tests outbound + return established + ICMPv6 neighbor/NS/NA)
    v6_out_rc = lab.run_in("ns_cli1", "ping -6 -c 1 -W 1 2001:db8:100::1", check=False).returncode
    # Explicit IPv6 inbound allow on port 9200
    lab.run_in(
        "ns_dut",
        'nft add rule inet nexvia_base acl_explicit_allow iifname "wan0" oifname "br_lan1" ip6 daddr fd10:10:10::101 tcp dport 9200 accept',
    )
    v6_allow = _eval_in_ns(
        lab,
        "ns_wan",
        """
import socket
s = socket.create_connection(("fd10:10:10::101", 9200), timeout=1.5)
s.sendall(b"v6-inbound-ok")
rx = s.recv(64).decode()
s.close()
print(json.dumps({"v6_authorized": rx}))
""",
    )
    ok_v6 = (
        v6_route_check == 0
        and v6_block["unsolicited_v6_tcp"].startswith("BLOCKED:")
        and v6_block["unsolicited_v6_echo_rc"] != 0
        and v6_out_rc == 0
        and v6_allow["v6_authorized"] == "v6-inbound-ok"
    )
    cases.append(
        {
            "name": "IPv6 入站默认限制、必要 ICMPv6/出站回程与授权入站放行",
            "type": "positive+negative",
            "expected": "WAN 路由有效且未授权入站拒绝；LAN1 IPv6 出站+NS/NA 通行；授权后 9200 入站成功",
            "actual": json.dumps(
                {"v6_route_rc": v6_route_check, "blocked": v6_block, "v6_out_rc": v6_out_rc, "authorized": v6_allow}
            ),
            "passed": ok_v6,
        }
    )

    # Clean up T01-09 dynamic rules before subsequent G1/G2 tests
    lab.run_in("ns_dut", "nft flush chain ip nexvia_nat dnat_rules", check=False)
    lab.run_in("ns_dut", "nft flush chain ip nexvia_nat snat_exempt", check=False)
    lab.run_in("ns_dut", "nft flush chain ip nexvia_nat hairpin_nat", check=False)
    lab.run_in("ns_dut", "nft flush chain inet nexvia_base acl_explicit_allow", check=False)

    passed = all(c["passed"] for c in cases)
    return {
        "id": "T01-09",
        "gate": "G1",
        "status": "PARTIAL" if passed else "FAIL",
        "cases": cases,
        "retest_required": "V(conntrack CLI 精确清理、br_netfilter bridge-nf-call-iptables=0 与桥接 Hairpin NAT 修复及 G2 联合 TUN/Docker) + H(双机物理网卡与真实入站)",
        "candidate_impact": "nftables 规则顺序、ACL 已建立流阻断、NAT 豁免、DNAT 及独立三层口 Hairpin NAT 均通过；但桥接 LAN Hairpin NAT 在宿主 br_netfilter=1 下尚未解决，已如实记为 PARTIAL。",
    }


def _get_git_info() -> dict[str, Any]:
    try:
        sha = subprocess.check_output(
            ["git", "rev-parse", "--short", "HEAD"],
            cwd=str(REPO_ROOT),
            text=True,
            stderr=subprocess.DEVNULL,
        ).strip()
        dirty = bool(
            subprocess.check_output(
                ["git", "status", "--porcelain"],
                cwd=str(REPO_ROOT),
                text=True,
                stderr=subprocess.DEVNULL,
            ).strip()
        )
        branch = subprocess.check_output(
            ["git", "branch", "--show-current"],
            cwd=str(REPO_ROOT),
            text=True,
            stderr=subprocess.DEVNULL,
        ).strip()
    except Exception:
        return {"branch": "unknown", "commit": "unknown", "dirty": True}
    return {"branch": branch or "detached", "commit": sha, "dirty": dirty}


def _next_run_id() -> str:
    base = datetime.now(timezone.utc).strftime("POC01B-W-%Y%m%dT%H%M%SZ")
    runs_root = EVIDENCE_DIR / "runs"
    if not (runs_root / base).exists():
        return base
    idx = 2
    while (runs_root / f"{base}-{idx}").exists():
        idx += 1
    return f"{base}-{idx}"


def _update_evidence_index(
    run_id: str,
    timestamp_utc: str,
    git_info: dict[str, Any],
    results: list[dict[str, Any]],
    host_ok: bool,
) -> None:
    index_path = EVIDENCE_DIR / "INDEX.md"
    if not index_path.exists():
        header = [
            "# PoC-01 隔离实验历史运行索引",
            "",
            "> 本索引保留历次实验运行记录，不以新覆盖旧。PoC-01A 历史基线归档于 [poc-01a-g1-w-report.md](poc-01a-g1-w-report.md) / [poc-01a-g1-w-results.json](poc-01a-g1-w-results.json)。",
            "",
            "| Run ID | 阶段 | 时间 (UTC) | 分支 / Commit | 结论摘要 | 宿主机不变性 | 报告与数据 |",
            "|---|---|---|---|---|---|---|",
            "| POC01A-W-BASELINE | PoC-01A | 2026-12-12 (archived) | `poc/g1-network` / `2710590` | 6 项（T01-01/02/03/06/09, T03-01, 23 cases） | True | [报告](poc-01a-g1-w-report.md) · [JSON](poc-01a-g1-w-results.json) |",
        ]
        index_path.write_text("\n".join(header) + "\n", encoding="utf-8")

    w_pass = sum(1 for r in results if r["status"] == "W-PASS")
    partial = sum(1 for r in results if r["status"] == "PARTIAL")
    fail_or_blk = sum(1 for r in results if r["status"] not in ("W-PASS", "PARTIAL"))
    total_cases = sum(len(r["cases"]) for r in results)
    dirty_suffix = " (dirty)" if git_info.get("dirty") else ""
    summary = f"{len(results)} 项（{w_pass} W-PASS, {partial} PARTIAL, {fail_or_blk} FAIL/BLK, {total_cases} cases）"
    row = (
        f"| `{run_id}` | PoC-01B-W | {timestamp_utc} | `{git_info['branch']}` / `{git_info['commit']}`{dirty_suffix} "
        f"| {summary} | `{host_ok}` | [报告](runs/{run_id}/report.md) · [JSON](runs/{run_id}/results.json) |"
    )
    existing = index_path.read_text(encoding="utf-8")
    if not existing.endswith("\n"):
        existing += "\n"
    index_path.write_text(existing + row + "\n", encoding="utf-8")


def write_evidence(
    results: list[dict[str, Any]],
    versions: dict[str, str],
    host_diff: dict[str, Any],
    elapsed_sec: float,
    git_info: dict[str, Any],
) -> str:
    EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
    run_id = _next_run_id()
    run_dir = EVIDENCE_DIR / "runs" / run_id
    run_dir.mkdir(parents=True, exist_ok=True)
    timestamp_utc = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    host_ok = bool(host_diff.get("host_invariance_ok", False))

    payload = {
        "run_id": run_id,
        "stage": "PoC-01B-W",
        "scope": "WSL2 (W) isolated G1 full W-scope + G2 precondition + PoC-01A regression",
        "timestamp_utc": timestamp_utc,
        "elapsed_seconds": round(elapsed_sec, 2),
        "git": git_info,
        "environment": versions,
        "host_invariance": host_diff,
        "items": results,
    }
    json_text = json.dumps(payload, indent=2, ensure_ascii=False) + "\n"
    (run_dir / "results.json").write_text(json_text, encoding="utf-8")
    (EVIDENCE_DIR / "latest-w-results.json").write_text(json_text, encoding="utf-8")

    lines = [
        f"# PoC-01B-W 基础网络隔离验证报告（Run `{run_id}`）",
        "",
        f"- **Run ID**：`{run_id}`",
        f"- **执行时间**：{timestamp_utc}（总耗时 {payload['elapsed_seconds']}s）",
        f"- **Git 状态**：`{git_info['branch']}` @ `{git_info['commit']}`（dirty=`{git_info['dirty']}`）",
        "- **执行范围**：WSL2 无特权 `unshare -Ur`/`unshare -n` 隔离可测 `W` 子项（含 PoC-01A 回归、剩余 G1 `W` 子项及 G2 前置 `W` 子项），**不代表完整专项验收通过或 Debian/物理机/真实宽带通过**。",
        "",
        "## 1. 实际测试环境与软件版本（已脱敏）",
        f"- 内核：`{versions['kernel']}`",
        f"- 系统用户态：`{versions['os_pretty']}`（WSL2 实验工具宿主，非 Debian 13 目标 ABI）",
        f"- 工具版本：`{versions['iproute2']}` / `{versions['nftables']}` / `{versions['dnsmasq']}` / `{versions['python3']}`",
        "- 拓扑：`ns_wan`（`wan0`: 198.51.100.1/24、198.51.101.10/24、2001:db8:100::1/64）+ `ns_wan2`（`wan1`: 198.51.102.1/24、2001:db8:102::1/64）↔ `ns_dut`（`wan0`、`wan1`、`br_lan1`、`br_lan2`、`br_vlan` `vlan_filtering=1` + `br_vlan.10`/`.20`、`d_lan_hp`）↔ `ns_cli1` / `ns_cli1b` / `ns_cli2` / `ns_v10` / `ns_v20` / `ns_vtrk` / `ns_hp1` / `ns_hp2`。",
        "- 安全起点：在开启 `net.ipv4.ip_forward` 与 `net.ipv6.conf.all.forwarding` 之前先加载 `nftables` 默认安全拒绝策略。",
        "",
        "## 2. 宿主机网络状态不变性核查",
        f"- 宿主机不变性总判定：`{host_ok}`",
        f"- IPv4 路由未变化：`{host_diff['v4_routes_unchanged']}`",
        f"- IPv6 路由未变化：`{host_diff['v6_routes_unchanged']}`",
        f"- 宿主转发参数未变化：`{host_diff['forwarding_unchanged']}`",
        f"- `/etc/resolv.conf` 未变化：`{host_diff['resolv_unchanged']}`",
        f"- 宿主 `nft list ruleset`：`{host_diff['nft_note']}`",
        "",
        "## 3. 分项验证结果",
        "",
        "| 编号 | Gate | 状态 | 正负向用例数 | 后续复测要求 |",
        "|---|---|---|---:|---|",
    ]
    for item in results:
        lines.append(
            f"| **{item['id']}** | {item['gate']} | **{item['status']}** | {len(item['cases'])} | {item['retest_required']} |"
        )
    lines.append("")
    for item in results:
        lines.extend(
            [
                f"### {item['id']}（{item['gate']}｜{item['status']}）",
                f"- **候选技术影响**：{item['candidate_impact']}",
                f"- **后续复测要求**：{item['retest_required']}",
                "",
                "| 用例 | 类型 | 预期结果 | 实际观察 | 判定 |",
                "|---|---|---|---|---|",
            ]
        )
        for c in item["cases"]:
            verdict = c.get("verdict_override", "PASS" if c["passed"] else "FAIL")
            actual_safe = c["actual"].replace("|", "\\|")
            lines.append(
                f"| {c['name']} | {c['type']} | {c['expected']} | `{actual_safe}` | **{verdict}** |"
            )
        lines.append("")

    report_text = "\n".join(lines)
    (run_dir / "report.md").write_text(report_text, encoding="utf-8")
    (EVIDENCE_DIR / "latest-w-report.md").write_text(report_text, encoding="utf-8")
    _update_evidence_index(run_id, timestamp_utc, git_info, results, host_ok)
    return run_id


def run_inner_suite(write_files: bool = True) -> int:
    t0 = time.monotonic()
    versions = _get_tool_versions()
    lab = g1_lab.IsolatedG1Lab(timeout_seconds=240)
    results: list[dict[str, Any]] = []
    try:
        lab.start()
        results.append(run_t01_01(lab))
        results.append(run_t03_01(lab))
        results.append(run_t01_06(lab))
        r02, r03 = run_t01_02_and_03(lab)
        results.append(r02)
        results.append(r03)
        results.append(run_t01_09(lab))
        results.append(g1_b_cases.run_t01_04(lab))
        results.append(g1_b_cases.run_t01_05(lab))
        results.append(g1_b_cases.run_t01_07(lab))
        results.append(g1_b_cases.run_t01_10(lab))
        results.append(g1_b_cases.run_t01_08(lab))
        results.append(g1_b_cases.run_t01_11(lab))
    finally:
        lab.cleanup()

    elapsed = time.monotonic() - t0
    ok_all = all(r["status"] in ("W-PASS", "PARTIAL") for r in results)
    summary = {
        "versions": versions,
        "elapsed": elapsed,
        "results": results,
    }
    if write_files:
        # Print machine-readable JSON marker for outer host-comparison wrapper
        print("__POC_RESULTS_JSON__=" + json.dumps(summary, ensure_ascii=False))
    else:
        for r in results:
            print(f"{r['id']}: {r['status']} ({len(r['cases'])} cases)")
    return 0 if ok_all else 1


def main() -> int:
    parser = argparse.ArgumentParser(description="Run PoC-01B-W isolated WSL2 network verification.")
    parser.add_argument(
        "--inner",
        action="store_true",
        help="Internal flag when already running inside unshare -Ur",
    )
    parser.add_argument(
        "--no-evidence",
        action="store_true",
        help="Skip writing evidence files under evidence/poc-01/",
    )
    args = parser.parse_args()

    if args.inner or os.environ.get("NEXVIA_IN_USERNS") == "1":
        return run_inner_suite(write_files=not args.no_evidence)

    git_info = _get_git_info()
    host_before = g1_lab.capture_host_snapshot()
    env = os.environ.copy()
    env["NEXVIA_IN_USERNS"] = "1"
    cmd = [
        "unshare",
        "-Ur",
        "--kill-child=SIGTERM",
        sys.executable,
        str(Path(__file__).resolve()),
        "--inner",
    ]
    if args.no_evidence:
        cmd.append("--no-evidence")

    proc = subprocess.Popen(
        cmd,
        env=env,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        start_new_session=True,
    )

    def _terminate_pg() -> None:
        if proc.poll() is None:
            try:
                os.killpg(proc.pid, signal.SIGTERM)
                proc.wait(timeout=5)
            except Exception:
                try:
                    os.killpg(proc.pid, signal.SIGKILL)
                    proc.wait(timeout=2)
                except Exception:
                    pass

    def _on_outer_signal(signum: int, _frame: Any) -> None:
        _terminate_pg()
        raise SystemExit(128 + signum)

    signal.signal(signal.SIGTERM, _on_outer_signal)
    signal.signal(signal.SIGINT, _on_outer_signal)

    try:
        stdout_data, stderr_data = proc.communicate(timeout=300)
    except BaseException:
        _terminate_pg()
        raise
    host_after = g1_lab.capture_host_snapshot()

    nft_unverifiable = host_before["nft_state"].startswith("UNVERIFIABLE_NON_ROOT") or host_after[
        "nft_state"
    ].startswith("UNVERIFIABLE_NON_ROOT")
    nft_unchanged: bool | None = (
        None if nft_unverifiable else (host_before["nft_state"] == host_after["nft_state"])
    )
    nft_note = "unchanged" if nft_unchanged is True else host_after["nft_state"]
    v4_ok = host_before["v4_routes"] == host_after["v4_routes"]
    v6_ok = host_before["v6_routes"] == host_after["v6_routes"]
    fwd_ok = host_before["forwarding"] == host_after["forwarding"]
    resolv_ok = host_before["resolv"] == host_after["resolv"]
    host_invariance_ok = v4_ok and v6_ok and fwd_ok and resolv_ok and (nft_unchanged is not False)
    host_diff = {
        "v4_routes_unchanged": v4_ok,
        "v6_routes_unchanged": v6_ok,
        "forwarding_unchanged": fwd_ok,
        "resolv_unchanged": resolv_ok,
        "nft_unchanged": nft_unchanged,
        "nft_note": nft_note,
        "host_invariance_ok": host_invariance_ok,
    }

    parsed_summary = None
    for line in stdout_data.splitlines():
        if line.startswith("__POC_RESULTS_JSON__="):
            parsed_summary = json.loads(line.split("=", 1)[1])
        else:
            print(line)
    if stderr_data:
        print(stderr_data, file=sys.stderr)

    if parsed_summary and not args.no_evidence:
        run_id = write_evidence(
            parsed_summary["results"],
            parsed_summary["versions"],
            host_diff,
            parsed_summary["elapsed"],
            git_info,
        )
        print(f"Run ID: {run_id}")
        for item in parsed_summary["results"]:
            print(f"{item['id']}: {item['status']} ({len(item['cases'])} cases)")
        print(
            f"Host invariance ({host_invariance_ok}): v4={v4_ok} v6={v6_ok} fwd={fwd_ok} resolv={resolv_ok} nft={nft_note}"
        )

    if not host_invariance_ok:
        print("ERROR: Verifiable host network state changed during experiment!", file=sys.stderr)
        return 1
    return proc.returncode


if __name__ == "__main__":
    sys.exit(main())

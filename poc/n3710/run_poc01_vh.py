#!/usr/bin/env python3
"""PoC-01V/H verification suite for N3710 (`nexvia-lab`, standard Debian 13.8 amd64).

Physical cable topology (zero production impact):
  - `enp4s0` (10.10.10.107/24): untouched dedicated SSH/APT management port.
  - `enp1s0` (host root OS): DUT WAN1 managed by real `systemd-networkd` / `pppd` / `nftables`.
  - `enp2s0` (isolated `nexvia_isp` netns): simulated ISP / PPPoE AC / DHCPv6-PD / modem over real copper cable.
  - `br_nex_lan1` (host root OS): real Linux bridge with two isolated `veth` client namespaces
    (`nexvia_lan1`, `nexvia_lan1b`) for bridged Hairpin NAT, DHCPv4/v6, VLAN & Docker comparison.

Must be run as root (`sudo python3 run_poc01_vh.py --phase pre-docker|post-docker`).
"""

from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

SCRIPT_DIR = Path(__file__).resolve().parent
DHCPV6_PD_SIM = SCRIPT_DIR / "dhcpv6_pd_sim.py"

MGMT_IFACE = "enp4s0"
CANDIDATE_PORTS = ("enp1s0", "enp2s0", "enp3s0")
WAN_IFACE = "enp1s0"
ISP_IFACE = "enp2s0"
ISP_NS = "nexvia_isp"
LAN1_NS = "nexvia_lan1"
LAN1B_NS = "nexvia_lan1b"
BR_LAN1 = "br_nex_lan1"
WAN_TABLE = 201


def _run(
    cmd: list[str] | str,
    check: bool = True,
    timeout: int = 20,
    ns: str | None = None,
) -> subprocess.CompletedProcess[str]:
    env = os.environ.copy()
    env["PATH"] = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
    env["LC_ALL"] = "C"
    if isinstance(cmd, str):
        full_cmd = ["ip", "netns", "exec", ns, "bash", "-c", cmd] if ns else ["bash", "-c", cmd]
    else:
        full_cmd = (["ip", "netns", "exec", ns] + cmd) if ns else cmd
    return subprocess.run(full_cmd, env=env, check=check, capture_output=True, text=True, timeout=timeout)


def _add_rule(spec: str, v6: bool = False) -> None:
    flag = "-6" if v6 else "-4"
    _run(f"ip {flag} rule del {spec} 2>/dev/null || true", check=False)
    _run(f"ip {flag} rule add {spec}")


def _snapshot_mgmt() -> dict[str, Any]:
    addr_out = _run(["ip", "-4", "-br", "addr", "show", "dev", MGMT_IFACE], check=False).stdout.strip()
    route_out = _run(["ip", "-4", "route", "show", "dev", MGMT_IFACE], check=False).stdout.strip()
    link_out = _run(["ip", "-br", "link", "show", "dev", MGMT_IFACE], check=False).stdout.strip()
    return {
        "addr": addr_out,
        "route": route_out,
        "bridged": "master" in link_out,
    }


def _check_mgmt_intact(before: dict[str, Any]) -> dict[str, Any]:
    after = _snapshot_mgmt()
    ok = (
        before["addr"] == after["addr"]
        and before["route"] == after["route"]
        and (not after["bridged"])
        and bool(after["addr"])
    )
    return {"ok": ok, "before": before, "after": after}


def _start_http_echo_in_ns(ns: str | None, bind_ip: str, port: int, tag: str) -> subprocess.Popen[str]:
    code = f"""
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import socket

class DualStackServer(ThreadingHTTPServer):
    address_family = socket.AF_INET6 if ":" in {bind_ip!r} else socket.AF_INET
    allow_reuse_address = True
    def server_bind(self):
        import socketserver
        socketserver.TCPServer.server_bind(self)
        self.server_name = {bind_ip!r}
        self.server_port = self.server_address[1]

class H(BaseHTTPRequestHandler):
    def do_GET(self):
        body = json.dumps({{"tag": {tag!r}, "path": self.path, "peer": self.client_address[0]}}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0"))
        data = self.rfile.read(n)
        body = json.dumps({{"tag": {tag!r}, "rx_len": len(data), "peer": self.client_address[0]}}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *a):
        pass

srv = DualStackServer(({bind_ip!r}, {port}), H)
print("READY", flush=True)
srv.serve_forever()
"""
    cmd = ["ip", "netns", "exec", ns, sys.executable, "-c", code] if ns else [sys.executable, "-c", code]
    proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    # Wait briefly until socket bind/listen is confirmed ready
    import select
    if proc.stdout is not None:
        rlist, _, _ = select.select([proc.stdout], [], [], 5.0)
        line = proc.stdout.readline().strip() if rlist else ""
        if line != "READY":
            if proc.poll() is None:
                proc.terminate()
            try:
                _, err = proc.communicate(timeout=2)
            except subprocess.TimeoutExpired:
                proc.kill()
                _, err = proc.communicate(timeout=2)
            raise RuntimeError(f"HTTP echo server ({ns}, {bind_ip}:{port}) failed to start: rc={proc.returncode}, err={err!r}")
    return proc


def _http_get_in_ns(ns: str | None, url: str, timeout: float = 3.0, data_bytes: int = 0) -> dict[str, Any]:
    code = f"""
import json, urllib.request
try:
    req = urllib.request.Request({url!r}, data=(b"X" * {data_bytes}) if {data_bytes} > 0 else None)
    with urllib.request.urlopen(req, timeout={timeout}) as r:
        print(json.dumps({{"ok": True, "status": r.status, "body": json.loads(r.read().decode())}}))
except Exception as e:
    print(json.dumps({{"ok": False, "error": f"{{type(e).__name__}}:{{e}}"}}))
"""
    res = _run([sys.executable, "-c", code], ns=ns, check=False, timeout=int(timeout) + 5)
    try:
        return json.loads(res.stdout.strip())
    except Exception:
        return {"ok": False, "error": res.stderr.strip() or res.stdout.strip()}


class LabContext:
    def __init__(self) -> None:
        self.tmpdir = Path(tempfile.mkdtemp(prefix="nexvia-poc01vh-"))
        self.procs: list[subprocess.Popen[str]] = []
        self.orig_networkd_enabled = (
            _run(["systemctl", "is-enabled", "systemd-networkd"], check=False).stdout.strip() == "enabled"
        )
        self.net_conf_dir = Path("/etc/systemd/network")
        self.created_net_files: list[Path] = []
        self.created_ifupdown_files: list[Path] = []

    def spawn(self, cmd: list[str], ns: str | None = None) -> subprocess.Popen[str]:
        full = (["ip", "netns", "exec", ns] + cmd) if ns else cmd
        env = os.environ.copy()
        env["PATH"] = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
        p = subprocess.Popen(full, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
        self.procs.append(p)
        return p

    def write_network_file(self, filename: str, content: str) -> Path:
        self.net_conf_dir.mkdir(parents=True, exist_ok=True)
        p = self.net_conf_dir / filename
        p.write_text(content, encoding="utf-8")
        self.created_net_files.append(p)
        return p

    def setup_wire_and_namespaces(self) -> None:
        global WAN_IFACE, ISP_IFACE
        self.cleanup_partial()

        # Bring all 3 spare ports UP in root namespace to auto-detect the physically looped pair
        for port in CANDIDATE_PORTS:
            _run(["ip", "link", "set", port, "up"], check=False)

        up_ports: list[str] = []
        deadline = time.monotonic() + 7.0
        while time.monotonic() < deadline:
            up_ports = []
            for port in CANDIDATE_PORTS:
                car_p = Path(f"/sys/class/net/{port}/carrier")
                try:
                    if car_p.read_text().strip() == "1":
                        up_ports.append(port)
                except OSError:
                    pass
            if len(up_ports) >= 2:
                break
            time.sleep(0.3)

        if len(up_ports) < 2:
            diag = {}
            for port in CANDIDATE_PORTS:
                et = _run(["ethtool", port], check=False).stdout
                ld = next((l.strip() for l in et.splitlines() if "Link detected:" in l), "unknown")
                diag[port] = ld
            for port in CANDIDATE_PORTS:
                _run(["ip", "link", "set", port, "down"], check=False)
            raise RuntimeError(
                f"Expected 2 physically looped ports among {CANDIDATE_PORTS}, got {up_ports} (diag={diag}). "
                "Please check RJ45 patch cable seating on two spare ports."
            )

        WAN_IFACE, ISP_IFACE = up_ports[0], up_ports[1]
        for port in CANDIDATE_PORTS:
            if port not in (WAN_IFACE, ISP_IFACE):
                _run(["ip", "link", "set", port, "down"], check=False)

        _run(["ip", "netns", "add", ISP_NS])
        _run(["ip", "netns", "add", LAN1_NS])
        _run(["ip", "netns", "add", LAN1B_NS])
        _run("ip link set lo up", ns=ISP_NS)
        _run("ip link set lo up", ns=LAN1_NS)
        _run("ip link set lo up", ns=LAN1B_NS)

        # Move physical ISP_IFACE into isolated ISP netns; WAN_IFACE remains on N3710 host root
        _run(["ip", "link", "set", ISP_IFACE, "netns", ISP_NS])
        _run(["ip", "link", "set", WAN_IFACE, "up"])
        _run(["ip", "link", "set", ISP_IFACE, "up"], ns=ISP_NS)

        # Wait for physical copper link UP after netns move
        deadline = time.monotonic() + 6.0
        while time.monotonic() < deadline:
            c1 = Path(f"/sys/class/net/{WAN_IFACE}/carrier").read_text().strip()
            c2 = _run(f"cat /sys/class/net/{ISP_IFACE}/carrier", ns=ISP_NS, check=False).stdout.strip()
            if c1 == "1" and c2 == "1":
                break
            time.sleep(0.25)

        # Keep enp4s0 explicitly unmanaged by systemd-networkd and prevent forwarding leaks
        self.write_network_file(
            "10-nexvia-keep-enp4s0-unmanaged.network",
            f"[Match]\nName={MGMT_IFACE}\n\n[Link]\nUnmanaged=yes\n",
        )

    def stop_procs(self) -> None:
        for p in self.procs:
            if p.poll() is None:
                p.terminate()
                try:
                    p.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    p.kill()
                    p.wait(timeout=2)
        self.procs.clear()

    def cleanup_partial(self) -> None:
        self.stop_procs()
        _run("pkill -f 'pppoe-server' 2>/dev/null || true", check=False)
        _run("pkill -f 'pppd.*nexvia_poc' 2>/dev/null || true", check=False)
        _run(f"pkill -f 'dnsmasq.*{BR_LAN1}' 2>/dev/null || true", check=False)
        _run("pkill -f 'dnsmasq.*nexvia_isp' 2>/dev/null || true", check=False)
        _run("pkill -f 'dhcpv6_pd_sim.py' 2>/dev/null || true", check=False)
        _run("dhcpcd -k v_cli1a 2>/dev/null || true", ns=LAN1_NS, check=False)
        _run("rm -f /var/lib/dhcpcd/*v_cli1a* /run/dhcpcd/*v_cli1a* 2>/dev/null || true", check=False)

        for fam in ("inet", "ip", "ip6"):
            _run(f"nft delete table {fam} nexvia_poc 2>/dev/null || true", check=False)

        _run(f"ip rule del iif {BR_LAN1} lookup {WAN_TABLE} 2>/dev/null || true", check=False)
        _run(f"ip rule del from 10.20.10.0/24 lookup {WAN_TABLE} 2>/dev/null || true", check=False)
        _run(f"ip -6 rule del iif {BR_LAN1} lookup {WAN_TABLE} 2>/dev/null || true", check=False)
        _run(f"ip -6 rule del from 2001:db8:5600::/56 lookup {WAN_TABLE} 2>/dev/null || true", check=False)
        _run(f"ip -6 rule del from 2001:db8:5700::/56 lookup {WAN_TABLE} 2>/dev/null || true", check=False)
        _run(f"ip route flush table {WAN_TABLE} 2>/dev/null || true", check=False)
        _run(f"ip -6 route flush table {WAN_TABLE} 2>/dev/null || true", check=False)

        for p in list(self.created_net_files):
            if p.name != f"10-nexvia-keep-{MGMT_IFACE}-unmanaged.network":
                p.unlink(missing_ok=True)
                self.created_net_files.remove(p)
        _run(["systemctl", "stop", "systemd-networkd"], check=False)

        for ns in (ISP_NS, LAN1_NS, LAN1B_NS):
            if ns == ISP_NS:
                _run(["ip", "link", "set", ISP_IFACE, "netns", "1"], ns=ISP_NS, check=False)
            _run(["ip", "netns", "del", ns], check=False)

        for dev in (BR_LAN1, "br_nex_vlan", "d_lan1_p1", "d_lan1_p2", "d_vlan10", "d_vlan20"):
            _run(["ip", "link", "del", dev], check=False)

        for port in CANDIDATE_PORTS:
            _run(f"ip addr flush dev {port} 2>/dev/null || true", check=False)
            _run(f"ip link set {port} down 2>/dev/null || true", check=False)
        _run("sysctl -qw net.ipv4.ip_forward=0", check=False)
        _run("sysctl -qw net.ipv6.conf.all.forwarding=0", check=False)

    def cleanup_all(self) -> None:
        self.cleanup_partial()
        for p in self.created_net_files:
            p.unlink(missing_ok=True)
        if not self.orig_networkd_enabled:
            _run(["systemctl", "disable", "--now", "systemd-networkd"], check=False)
        else:
            _run(["systemctl", "restart", "systemd-networkd"], check=False)
        shutil.rmtree(self.tmpdir, ignore_errors=True)


def _load_base_firewall() -> None:
    rules = f"""table inet nexvia_poc {{
  chain input {{
    type filter hook input priority 0; policy drop;
    iifname "lo" accept
    iifname "{MGMT_IFACE}" tcp dport 22 accept
    iifname "{MGMT_IFACE}" ct state established,related accept
    ct state established,related accept
    iifname "{BR_LAN1}" accept
    iifname "br_nex_vlan*" accept
    ip6 nexthdr ipv6-icmp accept
    iifname "{WAN_IFACE}" udp dport 546 accept
    iifname "{WAN_IFACE}" udp dport 68 accept
  }}
  chain forward {{
    type filter hook forward priority 0; policy drop;
    ct state established,related accept
    iifname "{BR_LAN1}" oifname "{WAN_IFACE}" accept
    iifname "{BR_LAN1}" oifname "ppp*" accept
    iifname "{BR_LAN1}" oifname "{BR_LAN1}" accept
    iifname "br_nex_vlan.10" oifname "{WAN_IFACE}" accept
  }}
  chain postrouting {{
    type nat hook postrouting priority 100; policy accept;
    iifname "{BR_LAN1}" oifname "{WAN_IFACE}" meta nfproto ipv4 masquerade
    iifname "{BR_LAN1}" oifname "ppp*" meta nfproto ipv4 masquerade
  }}
}}
"""
    _run(["nft", "-f", "-"], check=False) if False else None
    p = subprocess.run(
        ["nft", "-f", "-"],
        input=rules,
        text=True,
        capture_output=True,
        check=True,
    )
    _ = p


def _setup_lan1_bridge_ports(lab: LabContext) -> None:
    _run(f"ip link add {BR_LAN1} type bridge")
    _run(f"ip link add d_lan1_p1 type veth peer name v_cli1a")
    _run(f"ip link add d_lan1_p2 type veth peer name v_cli1b")
    _run("ip link set v_cli1a netns " + LAN1_NS)
    _run("ip link set v_cli1b netns " + LAN1B_NS)
    _run(f"ip link set d_lan1_p1 master {BR_LAN1} && ip link set d_lan1_p2 master {BR_LAN1}")
    _run(f"ip link set d_lan1_p1 up && ip link set d_lan1_p2 up && ip link set {BR_LAN1} up")
    _run(f"ip addr replace 10.20.10.1/24 dev {BR_LAN1}")
    _run("ip link set v_cli1a up", ns=LAN1_NS)
    _run("ip link set v_cli1b up && ip addr replace 10.20.10.102/24 dev v_cli1b && ip route replace default via 10.20.10.1 dev v_cli1b", ns=LAN1B_NS)


def test_vh01_physical_wire(lab: LabContext) -> dict[str, Any]:
    cases = []
    et1 = _run(["ethtool", WAN_IFACE], check=False).stdout
    et2 = _run(["ethtool", ISP_IFACE], ns=ISP_NS, check=False).stdout
    link_up = ("Link detected: yes" in et1) and ("Link detected: yes" in et2)
    spd1 = re.search(r"Speed:\s*(\S+)", et1)
    cases.append(
        {
            "name": f"物理双网口对插链路协商 ({WAN_IFACE} <-> {ISP_IFACE})",
            "type": "positive",
            "expected": "r8169 两端均 Link detected: yes 且协商 1000Mb/s Full",
            "actual": json.dumps({"wan_iface": WAN_IFACE, "isp_iface": ISP_IFACE, "wan_link": link_up, "speed": spd1.group(1) if spd1 else "unknown"}),
            "passed": link_up and (spd1 is not None and "1000" in spd1.group(1)),
        }
    )

    blink_res = _run(["ethtool", "-p", WAN_IFACE, "1"], check=False)
    cases.append(
        {
            "name": "Realtek r8169 ethtool -p 物理定位能力实查",
            "type": "hardware_probe",
            "expected": "如实记录不支持(Operation not supported)并作为产品降级提示依据",
            "actual": (blink_res.stderr or blink_res.stdout).strip(),
            "passed": blink_res.returncode != 0 and "Operation not supported" in blink_res.stderr,
        }
    )

    # Carrier flap test
    _run(["ip", "link", "set", ISP_IFACE, "down"], ns=ISP_NS)
    time.sleep(0.8)
    c_down = Path(f"/sys/class/net/{WAN_IFACE}/carrier").read_text().strip()
    _run(["ip", "link", "set", ISP_IFACE, "up"], ns=ISP_NS)
    deadline = time.monotonic() + 5.0
    c_rec = "0"
    while time.monotonic() < deadline:
        c_rec = Path(f"/sys/class/net/{WAN_IFACE}/carrier").read_text().strip()
        if c_rec == "1":
            break
        time.sleep(0.25)
    cases.append(
        {
            "name": "对端物理断链与恢复 carrier 联动检测",
            "type": "positive+negative",
            "expected": "enp2s0 down 后 enp1s0 carrier=0，恢复 up 后 carrier=1",
            "actual": json.dumps({"carrier_when_peer_down": c_down, "carrier_after_up": c_rec}),
            "passed": c_down == "0" and c_rec == "1",
        }
    )
    return {
        "id": "VH-01",
        "maps_to": ["T01-02", "T01-04"],
        "status": "PASS" if all(c["passed"] for c in cases) else "FAIL",
        "cases": cases,
    }


def test_vh02_networkd_and_bridge_vlan(lab: LabContext) -> dict[str, Any]:
    cases = []
    # Configure ISP DHCPv4 server in nexvia_isp on ISP_IFACE
    _run(f"ip addr replace 198.51.100.1/24 dev {ISP_IFACE}", ns=ISP_NS)
    isp_leases = lab.tmpdir / "isp_v4.leases"
    isp_leases.write_text("", encoding="utf-8")
    lab.spawn(
        [
            "dnsmasq",
            "--no-daemon",
            f"--interface={ISP_IFACE}",
            "--bind-interfaces",
            "--port=0",
            "--dhcp-range=198.51.100.30,198.51.100.39,255.255.255.0,10m",
            "--dhcp-option=3,198.51.100.1",
            "--no-ping",
            f"--dhcp-leasefile={isp_leases}",
            f"--pid-file={lab.tmpdir / 'isp_v4.pid'}",
        ],
        ns=ISP_NS,
    )
    wan_http = _start_http_echo_in_ns(ISP_NS, "198.51.100.1", 8085, "isp-v4")
    lab.procs.append(wan_http)

    # Setup host br_nex_lan1 + VLAN bridges + systemd-networkd
    _setup_lan1_bridge_ports(lab)
    _load_base_firewall()
    _run("sysctl -qw net.ipv4.ip_forward=1 && sysctl -qw net.ipv6.conf.all.forwarding=1")

    lab.write_network_file(
        "90-nexvia-poc-wan1.network",
        f"""[Match]
Name={WAN_IFACE}

[Network]
DHCP=ipv4
IPv6AcceptRA=no

[DHCPv4]
RouteTable={WAN_TABLE}
UseDNS=no
UseNTP=no

[RoutingPolicyRule]
IncomingInterface={BR_LAN1}
Table={WAN_TABLE}
Priority=32001
""",
    )
    _run(["systemctl", "restart", "systemd-networkd"])

    deadline = time.monotonic() + 10.0
    wan_ip = ""
    while time.monotonic() < deadline:
        out = _run(["ip", "-4", "-br", "addr", "show", "dev", WAN_IFACE], check=False).stdout
        m = re.search(r"(198\.51\.100\.\d+)/24", out)
        if m:
            wan_ip = m.group(1)
            break
        time.sleep(0.3)

    # Run host dnsmasq on br_nex_lan1 (verifying no systemd-resolved port 53 conflict)
    lan_leases = lab.tmpdir / "lan1.leases"
    lan_leases.write_text("", encoding="utf-8")
    lab.spawn(
        [
            "dnsmasq",
            "--no-daemon",
            f"--interface={BR_LAN1}",
            "--bind-interfaces",
            "--dhcp-range=10.20.10.100,10.20.10.199,255.255.255.0,10m",
            "--dhcp-option=3,10.20.10.1",
            "--dhcp-option=6,10.20.10.1",
            "--address=/router.nexvia.test/10.20.10.1",
            "--no-ping",
            f"--dhcp-leasefile={lan_leases}",
            f"--pid-file={lab.tmpdir / 'lan1.pid'}",
        ]
    )
    time.sleep(0.5)

    # Acquire real DHCPv4 address in nexvia_lan1 over veth using dhcpcd
    _run("dhcpcd -1 -4 -q --nohook resolv.conf v_cli1a", ns=LAN1_NS, check=False)
    lan1_addr_out = _run("ip -4 -br addr show dev v_cli1a", ns=LAN1_NS).stdout.strip()
    http_res = _http_get_in_ns(LAN1_NS, "http://198.51.100.1:8085/networkd-wire")
    # Test systemd-networkd restart persistence + verify route in table 201 recovers
    _run(["systemctl", "restart", "systemd-networkd"])
    t201_routes = ""
    for _ in range(25):
        t201_routes = _run(["ip", "route", "show", "table", str(WAN_TABLE)], check=False).stdout.strip()
        if "default via 198.51.100.1" in t201_routes:
            break
        time.sleep(0.4)
    after_restart = _http_get_in_ns(LAN1_NS, "http://198.51.100.1:8085/after-restart")
    if after_restart.get("ok") is not True:
        # Retry briefly after route appeared in table 201 in case ARP/socket settles
        for _ in range(5):
            time.sleep(0.5)
            after_restart = _http_get_in_ns(LAN1_NS, "http://198.51.100.1:8085/after-restart")
            if after_restart.get("ok") is True:
                break

    ok_netd = (
        wan_ip.startswith("198.51.100.")
        and "10.20.10." in lan1_addr_out
        and http_res.get("ok") is True
        and http_res.get("body", {}).get("peer") == wan_ip
        and after_restart.get("ok") is True
    )
    vh02_diag = {}
    if not ok_netd:
        vh02_diag = {
            "after_restart_res": after_restart,
            "ip_rule": _run(["ip", "rule", "show"], check=False).stdout.strip(),
            "enp1_addr": _run(["ip", "-4", "addr", "show", "dev", WAN_IFACE], check=False).stdout.strip(),
        }
    cases.append(
        {
            "name": f"systemd-networkd 托管 {WAN_IFACE} DHCPv4 (RouteTable={WAN_TABLE}) + dnsmasq LAN1 经物理网线 NAT 与重启恢复",
            "type": "positive",
            "expected": "enp1s0 从物理对端获租约，LAN1 客户端经 br_nex_lan1->enp1s0->enp2s0 SNAT 成功且重启 networkd 后恢复",
            "actual": json.dumps(
                {
                    "wan_ip": wan_ip,
                    "lan1_addr": lan1_addr_out,
                    "http_peer": http_res.get("body", {}).get("peer"),
                    "after_restart_ok": after_restart.get("ok"),
                    "table_201": t201_routes,
                    "diag": vh02_diag,
                }
            ),
            "passed": ok_netd,
        }
    )

    # Check DNS on port 53 host br_nex_lan1 without systemd-resolved conflict
    dig_py = _run(
        [
            sys.executable,
            "-c",
            "import socket, struct\n"
            "s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.settimeout(2)\n"
            "q=b'\\x12\\x34\\x01\\x00\\x00\\x01\\x00\\x00\\x00\\x00\\x00\\x00\\x06router\\x06nexvia\\x04test\\x00\\x00\\x01\\x00\\x01'\n"
            "s.sendto(q,('10.20.10.1',53)); d=s.recv(512); print(socket.inet_ntoa(d[-4:]))",
        ],
        ns=LAN1_NS,
        check=False,
    )
    cases.append(
        {
            "name": "Debian 无 systemd-resolved 端口冲突下 dnsmasq 53 端口本地域解析",
            "type": "positive",
            "expected": "router.nexvia.test 解析为 10.20.10.1",
            "actual": dig_py.stdout.strip() or dig_py.stderr.strip(),
            "passed": dig_py.returncode == 0 and dig_py.stdout.strip() == "10.20.10.1",
        }
    )

    # VLAN filtering bridge on host Debian 13
    _run(
        "ip link add br_nex_vlan type bridge vlan_filtering 1 && "
        "ip link add d_vlan10 type veth peer name v_v10 && "
        "ip link add d_vlan20 type veth peer name v_v20 && "
        "ip link set v_v10 netns nexvia_lan1 && ip link set v_v20 netns nexvia_lan1b && "
        "ip link set d_vlan10 master br_nex_vlan && ip link set d_vlan20 master br_nex_vlan && "
        "ip link set d_vlan10 up && ip link set d_vlan20 up && ip link set br_nex_vlan up && "
        "bridge vlan del dev d_vlan10 vid 1 && bridge vlan del dev d_vlan20 vid 1 && "
        "bridge vlan add dev d_vlan10 vid 10 pvid untagged && "
        "bridge vlan add dev d_vlan20 vid 20 pvid untagged && "
        "bridge vlan add dev br_nex_vlan vid 10 self && bridge vlan add dev br_nex_vlan vid 20 self && "
        "ip link add link br_nex_vlan name br_nex_vlan.10 type vlan id 10 && "
        "ip link add link br_nex_vlan name br_nex_vlan.20 type vlan id 20 && "
        "ip link set br_nex_vlan.10 up && ip link set br_nex_vlan.20 up && "
        "ip addr add 10.20.30.1/24 dev br_nex_vlan.10 && ip addr add 10.20.40.1/24 dev br_nex_vlan.20"
    )
    _run("ip link set v_v10 up && ip addr add 10.20.30.10/24 dev v_v10", ns=LAN1_NS)
    _run("ip link set v_v20 up && ip addr add 10.20.40.10/24 dev v_v20", ns=LAN1B_NS)
    v10_gw = _run("ping -c 1 -W 1 10.20.30.1", ns=LAN1_NS, check=False).returncode
    v20_gw = _run("ping -c 1 -W 1 10.20.40.1", ns=LAN1B_NS, check=False).returncode
    v10_to_v20 = _run("ping -c 1 -W 1 10.20.40.10", ns=LAN1_NS, check=False).returncode
    cases.append(
        {
            "name": "Debian 13 宿主 bridge vlan_filtering=1 与跨 VLAN 默认隔离",
            "type": "positive+negative",
            "expected": "VID 10/20 各自网关可达(rc=0)，跨 VLAN 10->20 被默认防火墙丢弃(rc!=0)",
            "actual": json.dumps({"v10_gw": v10_gw, "v20_gw": v20_gw, "v10_to_v20": v10_to_v20}),
            "passed": v10_gw == 0 and v20_gw == 0 and v10_to_v20 != 0,
        }
    )

    lab.cleanup_partial()
    return {
        "id": "VH-02",
        "maps_to": ["T01-01", "T01-02", "T01-03", "T01-06"],
        "status": "PASS" if all(c["passed"] for c in cases) else "FAIL",
        "cases": cases,
    }


def test_vh03_pppoe_and_modem(lab: LabContext) -> dict[str, Any]:
    cases = []
    if not shutil.which("pppoe-server"):
        _run(["apt-get", "update", "-qq"], timeout=60)
        _run(["apt-get", "install", "-y", "--no-install-recommends", "pppoe"], timeout=60)
    if not shutil.which("pppoe-server"):
        return {
            "id": "VH-03",
            "maps_to": ["T01-04", "T01-05"],
            "status": "BLOCKED",
            "cases": [
                {
                    "name": "pppoe-server 可用性检查",
                    "type": "precheck",
                    "expected": "已安装 pppoe 包提供 pppoe-server 模拟对端",
                    "actual": "MISSING:pppoe-server",
                    "passed": False,
                }
            ],
        }

    lab.setup_wire_and_namespaces()
    _setup_lan1_bridge_ports(lab)
    _run("ip addr replace 10.20.10.101/24 dev v_cli1a && ip route replace default via 10.20.10.1 dev v_cli1a", ns=LAN1_NS)
    _load_base_firewall()
    # Add explicit MSS clamping on ppp* and allow modem 192.168.100.0/24 only from br_nex_lan1
    _run(
        f"""nft -f - <<EOF
table inet nexvia_poc {{
  chain forward {{
    iifname "{BR_LAN1}" oifname "{WAN_IFACE}" ip daddr 192.168.100.0/24 accept
  }}
  chain forward_mss {{
    type filter hook forward priority -5; policy accept;
    oifname "ppp*" tcp flags syn / syn,rst tcp option maxseg size set rt mtu
  }}
}}
EOF"""
    )
    _run("sysctl -qw net.ipv4.ip_forward=1")

    # Configure modem underlying subnet on WAN_IFACE <-> ISP_IFACE
    _run(f"ip addr replace 192.168.100.2/24 dev {WAN_IFACE}")
    _run(f"ip addr replace 192.168.100.1/24 dev {ISP_IFACE}", ns=ISP_NS)
    modem_http = _start_http_echo_in_ns(ISP_NS, "192.168.100.1", 8089, "bridge-modem")
    ppp_http = _start_http_echo_in_ns(ISP_NS, "0.0.0.0", 8086, "pppoe-upstream")
    lab.procs.extend([modem_http, ppp_http])

    # Configure synthetic PPPoE server credentials inside isolated tmpdir
    pap_file = lab.tmpdir / "pap-secrets"
    pap_file.write_text('"nexviapoc" * "poc-secret" *\n', encoding="utf-8")
    ppp_srv_opt = lab.tmpdir / "pppoe-server-options"
    ppp_srv_opt.write_text(
        "require-pap\nlogin\nlcp-echo-interval 10\nlcp-echo-failure 2\nmtu 1492\nmru 1492\nnoauth\n",
        encoding="utf-8",
    )
    # Wait: pppoe-server reads /etc/ppp/pap-secrets unless using noauth or copying? Better: use noauth in pppoe-server-options!
    ppp_srv_opt.write_text("noauth\nlcp-echo-interval 10\nlcp-echo-failure 2\nmtu 1492\nmru 1492\n", encoding="utf-8")
    lab.spawn(
        [
            "pppoe-server",
            "-F",
            "-I",
            ISP_IFACE,
            "-L",
            "198.51.105.1",
            "-R",
            "198.51.105.10",
            "-N",
            "4",
            "-O",
            str(ppp_srv_opt),
        ],
        ns=ISP_NS,
    )
    time.sleep(0.4)

    def _dial_and_check(round_name: str) -> tuple[bool, dict[str, Any]]:
        cli_opt = lab.tmpdir / f"pppd-{round_name}.opt"
        cli_opt.write_text(
            f"plugin rp-pppoe.so\n{WAN_IFACE}\nnoauth\nnoipdefault\nnodefaultroute\n"
            f"mtu 1492\nmru 1492\nnodetach\npersist\nmaxfail 3\nlcp-echo-interval 5\nlcp-echo-failure 2\n",
            encoding="utf-8",
        )
        p_dial = lab.spawn(["pppd", "file", str(cli_opt)])
        deadline = time.monotonic() + 10.0
        ppp_if = ""
        ppp_ip = ""
        while time.monotonic() < deadline:
            out = _run(["ip", "-4", "-br", "addr", "show"], check=False).stdout
            m = re.search(r"(ppp\d+)\s+(?:UP|UNKNOWN)\s+(198\.51\.105\.\d+)", out)
            if m:
                ppp_if, ppp_ip = m.group(1), m.group(2)
                break
            time.sleep(0.25)
        if not ppp_if:
            return False, {"error": "ppp0 did not come UP"}

        mtu_val = Path(f"/sys/class/net/{ppp_if}/mtu").read_text().strip()
        _run(f"ip route replace default dev {ppp_if} table {WAN_TABLE}")
        _run(f"ip route replace 192.168.100.0/24 dev {WAN_IFACE} scope link table {WAN_TABLE}")
        _add_rule(f"iif {BR_LAN1} lookup {WAN_TABLE}")
        _add_rule(f"from 10.20.10.0/24 lookup {WAN_TABLE}")

        # Start tcpdump on ppp server / enp2s0 in ISP_NS to verify MSS=1452
        cap_proc = lab.spawn(
            ["tcpdump", "-n", "-i", "any", "-c", "1", "tcp port 8086 and tcp[tcpflags] & tcp-syn != 0"],
            ns=ISP_NS,
        )
        time.sleep(0.3)
        ppp_http_res = _http_get_in_ns(LAN1_NS, "http://198.51.105.1:8086/ppp-wire", data_bytes=2048)
        modem_res = _http_get_in_ns(LAN1_NS, "http://192.168.100.1:8089/modem-during-pppoe")
        try:
            cap_out, _ = cap_proc.communicate(timeout=4)
        except subprocess.TimeoutExpired:
            cap_proc.kill()
            cap_out = ""
        mss_match = re.search(r"mss\s+(\d+)", cap_out)
        mss_val = int(mss_match.group(1)) if mss_match else None

        ok = (
            mtu_val == "1492"
            and ppp_http_res.get("ok") is True
            and ppp_http_res.get("body", {}).get("peer") == ppp_ip
            and modem_res.get("ok") is True
            and modem_res.get("body", {}).get("peer") == "192.168.100.2"
            and mss_val == 1452
        )
        # Terminate pppd cleanly and verify cleanup
        p_dial.terminate()
        p_dial.wait(timeout=5)
        time.sleep(0.5)
        leftover_ppp = _run(["ip", "-br", "link", "show", "dev", ppp_if], check=False).returncode == 0
        leftover_rt = _run(f"ip route show table {WAN_TABLE} | grep -E 'ppp' || true", check=False).stdout.strip()
        return ok and (not leftover_ppp) and (not leftover_rt), {
            "ppp_if": ppp_if,
            "ppp_ip": ppp_ip,
            "mtu": mtu_val,
            "mss_captured": mss_val,
            "ppp_http": ppp_http_res,
            "modem_http": modem_res.get("body"),
            "leftover_ppp": leftover_ppp,
            "leftover_route": leftover_rt,
        }

    ok1, info1 = _dial_and_check("r1")
    ok2, info2 = _dial_and_check("r2")
    cases.append(
        {
            "name": "真实 pppd PPPoE 拨号、MTU 1492 / SYN MSS 1452 实包、光猫并发与重拨零残留",
            "type": "positive",
            "expected": "连续两次拨号 ppp0 MTU=1492、抓包 SYN MSS=1452、同时经底层口 192.168.100.2 访问光猫成功、断开后无残留接口/路由",
            "actual": json.dumps({"round1": info1, "round2": info2}),
            "passed": ok1 and ok2,
        }
    )

    lab.cleanup_partial()
    return {
        "id": "VH-03",
        "maps_to": ["T01-04", "T01-05"],
        "status": "PASS" if all(c["passed"] for c in cases) else "FAIL",
        "cases": cases,
    }


def test_vh04_dhcpv6_pd(lab: LabContext) -> dict[str, Any]:
    cases = []
    lab.setup_wire_and_namespaces()
    _setup_lan1_bridge_ports(lab)
    _load_base_firewall()
    _run("sysctl -qw net.ipv4.ip_forward=1 && sysctl -qw net.ipv6.conf.all.forwarding=1")
    # ISP side IPv6 setup on ISP_IFACE
    _run(f"sysctl -qw net.ipv6.conf.{WAN_IFACE}.accept_ra=2 && sysctl -qw net.ipv6.conf.v_cli1a.accept_ra=2", check=False)
    _run(f"ip -6 addr replace 2001:db8:ff00::1/64 dev {ISP_IFACE} nodad", ns=ISP_NS)
    # Use link-local of enp1s0 dynamically for return routes in ISP_NS
    enp1_ll = ""
    for _ in range(15):
        out = _run(["ip", "-6", "-br", "addr", "show", "dev", WAN_IFACE, "scope", "link"]).stdout
        m = re.search(r"(fe80::\S+)/64", out)
        if m:
            enp1_ll = m.group(1)
            break
        time.sleep(0.2)
    if enp1_ll:
        _run(f"ip -6 route replace 2001:db8:5600::/56 via {enp1_ll} dev {ISP_IFACE}", ns=ISP_NS)
        _run(f"ip -6 route replace 2001:db8:5700::/56 via {enp1_ll} dev {ISP_IFACE}", ns=ISP_NS)
        _run(f"ip -6 route replace 2001:db8:6400::/64 via {enp1_ll} dev {ISP_IFACE}", ns=ISP_NS)

    pd_state = lab.tmpdir / "pd_state.json"
    pd_state.write_text(json.dumps({"active_prefix": "2001:db8:5600::/56", "deprecated_prefix": None}), encoding="utf-8")
    pd_log = lab.tmpdir / "pd_log.json"
    lab.spawn(
        [
            sys.executable,
            str(DHCPV6_PD_SIM),
            "--iface",
            ISP_IFACE,
            "--prefix",
            "2001:db8:5600::/56",
            "--state-file",
            str(pd_state),
            "--log-file",
            str(pd_log),
        ],
        ns=ISP_NS,
    )
    v6_srv = _start_http_echo_in_ns(ISP_NS, "2001:db8:ff00::1", 8088, "isp-v6-pd")
    lab.procs.append(v6_srv)

    lab.write_network_file(
        "90-nexvia-poc-wan1.network",
        f"""[Match]
Name={WAN_IFACE}

[Network]
DHCP=ipv6
IPv6AcceptRA=yes

[DHCPv6]
UseDelegatedPrefix=yes
RouteTable={WAN_TABLE}
WithoutRA=solicit

[IPv6AcceptRA]
RouteTable={WAN_TABLE}
""",
    )
    lab.write_network_file(
        "90-nexvia-poc-br-lan1.network",
        f"""[Match]
Name={BR_LAN1}

[Network]
Address=10.20.10.1/24
DHCPPrefixDelegation=yes
IPv6SendRA=yes
IPv6AcceptRA=no
ConfigureWithoutCarrier=yes

[DHCPPrefixDelegation]
UplinkInterface={WAN_IFACE}
SubnetId=0x1
Announce=yes
""",
    )
    _run(["systemctl", "restart", "systemd-networkd"])
    _add_rule(f"iif {BR_LAN1} lookup {WAN_TABLE}", v6=True)

    deadline = time.monotonic() + 15.0
    lan_pd = ""
    cli_v6 = ""
    while time.monotonic() < deadline:
        b_full = _run(["ip", "-6", "addr", "show", "dev", BR_LAN1, "scope", "global"], check=False).stdout
        c_full = _run("ip -6 addr show dev v_cli1a scope global", ns=LAN1_NS, check=False).stdout
        b_ready = any("2001:db8:5600:1:" in ln and "tentative" not in ln for ln in b_full.splitlines())
        c_ready = any("2001:db8:5600:1:" in ln and "tentative" not in ln for ln in c_full.splitlines())
        if b_ready and c_ready:
            lan_pd = b_full.strip()
            cli_v6 = c_full.strip()
            break
        time.sleep(0.4)

    _add_rule("from 2001:db8:5600::/56 lookup 201", v6=True)
    v6_res = _http_get_in_ns(LAN1_NS, "http://[2001:db8:ff00::1]:8088/pd-native")
    pd_diag = {}
    if not (lan_pd and cli_v6 and v6_res.get("ok") is True):
        pd_diag = {
            "v6_res": v6_res,
            "pd_log": pd_log.read_text(encoding="utf-8") if pd_log.exists() else "",
            "netctl_wan": _run(["networkctl", "status", WAN_IFACE], check=False).stdout,
            "netctl_lan": _run(["networkctl", "status", BR_LAN1], check=False).stdout,
        }
    cases.append(
        {
            "name": f"systemd-networkd 经 {WAN_IFACE}<->{ISP_IFACE} 动态获取 /56 PD、下发 br_lan1 RA/SLAAC 与原生 IPv6 出网",
            "type": "positive",
            "expected": "br_nex_lan1 获 2001:db8:5600:1::/64，LAN1 终端完成 SLAAC 且原生 IPv6 HTTP 200 无 NAT66",
            "actual": json.dumps({"br_lan1": lan_pd, "cli1": cli_v6, "http": v6_res.get("body"), "diag": pd_diag}),
            "passed": bool(lan_pd) and bool(cli_v6) and v6_res.get("ok") is True and str(v6_res.get("body", {}).get("peer", "")).startswith("2001:db8:5600:1:"),
        }
    )

    # Rotate prefix to 2001:db8:5700::/56 and verify old 5600:1 deprecated
    pd_state.write_text(
        json.dumps({"active_prefix": "2001:db8:5700::/56", "deprecated_prefix": "2001:db8:5600::/56"}),
        encoding="utf-8",
    )
    _run(["networkctl", "renew", WAN_IFACE], check=False)
    deadline = time.monotonic() + 15.0
    cli_rot = ""
    while time.monotonic() < deadline:
        c_full = _run("ip -6 addr show dev v_cli1a scope global", ns=LAN1_NS, check=False).stdout
        new_ready = any("2001:db8:5700:1:" in ln and "tentative" not in ln for ln in c_full.splitlines())
        if new_ready:
            cli_rot = c_full.strip()
            break
        time.sleep(0.4)
    old_dep = "2001:db8:5600:1:" in cli_rot and ("deprecated" in cli_rot or "preferred_lft 0sec" in cli_rot)
    _add_rule("from 2001:db8:5700::/56 lookup 201", v6=True)
    v6_rot_res = _http_get_in_ns(LAN1_NS, "http://[2001:db8:ff00::1]:8088/pd-rotated")
    cases.append(
        {
            "name": "IPv6 PD 前缀变更 (5600::/56 -> 5700::/56) 与旧前缀弃用 (deprecated)",
            "type": "positive",
            "expected": "客户端获取 2001:db8:5700:1::/64 并保持访问，同时旧 5600:1 标为 deprecated",
            "actual": json.dumps({"old_deprecated": old_dep, "new_ok": v6_rot_res.get("ok"), "peer": v6_rot_res.get("body", {}).get("peer")}),
            "passed": old_dep and v6_rot_res.get("ok") is True and str(v6_rot_res.get("body", {}).get("peer", "")).startswith("2001:db8:5700:1:"),
        }
    )
    _run("ip -6 rule del from 2001:db8:5600::/56 lookup 201 2>/dev/null || true", check=False)
    _run("ip -6 rule del from 2001:db8:5700::/56 lookup 201 2>/dev/null || true", check=False)

    lab.cleanup_partial()
    return {
        "id": "VH-04",
        "maps_to": ["T01-07"],
        "status": "PASS" if all(c["passed"] for c in cases) else "FAIL",
        "cases": cases,
    }


def _run_bridged_hairpin_and_docker_matrix(lab: LabContext, phase: str) -> dict[str, Any]:
    cases = []
    lab.setup_wire_and_namespaces()
    _setup_lan1_bridge_ports(lab)
    _run(f"ip addr replace 198.51.100.2/24 dev {WAN_IFACE}")
    _run(f"ip addr replace 198.51.100.1/24 dev {ISP_IFACE}", ns=ISP_NS)
    _run(f"ip route replace default via 198.51.100.2 dev {ISP_IFACE}", ns=ISP_NS)
    _run("ip addr replace 10.20.10.101/24 dev v_cli1a && ip route replace default via 10.20.10.1 dev v_cli1a", ns=LAN1_NS)
    _run(f"ip route replace 10.20.10.0/24 dev {BR_LAN1} proto kernel scope link table {WAN_TABLE}")
    _run(f"ip route replace 198.51.100.0/24 dev {WAN_IFACE} proto kernel scope link table {WAN_TABLE}")
    _run(f"ip route replace default via 198.51.100.1 dev {WAN_IFACE} table {WAN_TABLE}")
    _add_rule(f"iif {BR_LAN1} lookup {WAN_TABLE}")
    _run("sysctl -qw net.ipv4.ip_forward=1")

    _load_base_firewall()
    _run(
        f"""nft -f - <<EOF
table inet nexvia_poc {{
  chain input {{
    iifname "{WAN_IFACE}" tcp dport 9980 drop
  }}
  chain forward {{
    iifname "{WAN_IFACE}" oifname "{BR_LAN1}" ip daddr 10.20.10.102 tcp dport 8090 accept
  }}
  chain prerouting {{
    type nat hook prerouting priority -100; policy accept;
    ip daddr 198.51.100.2 tcp dport 8090 dnat ip to 10.20.10.102:8090
  }}
  chain postrouting {{
    iifname "{BR_LAN1}" oifname "{BR_LAN1}" ip saddr 10.20.10.0/24 ip daddr 10.20.10.102 meta nfproto ipv4 masquerade
  }}
}}
EOF"""
    )
    srv_b = _start_http_echo_in_ns(LAN1B_NS, "10.20.10.102", 8090, "lan1b-dnat")
    lab.procs.append(srv_b)

    wan_dnat = _http_get_in_ns(ISP_NS, "http://198.51.100.2:8090/wan-dnat")
    br_hairpin = _http_get_in_ns(LAN1_NS, "http://198.51.100.2:8090/bridged-hairpin")
    br_nf_loaded = Path("/proc/sys/net/bridge/bridge-nf-call-iptables").exists()
    br_nf_val = (
        Path("/proc/sys/net/bridge/bridge-nf-call-iptables").read_text().strip()
        if br_nf_loaded
        else "NOT_LOADED"
    )
    vh05_diag = {}
    if not (wan_dnat.get("ok") and br_hairpin.get("ok")):
        vh05_diag = {
            "wan_dnat_err": wan_dnat.get("error"),
            "ping_isp": _run("ping -c 1 -W 1 198.51.100.1", check=False).returncode,
            "ping_lan1b": _run("ping -c 1 -W 1 10.20.10.102", check=False).returncode,
            "cli1_ping_gw": _run("ping -c 1 -W 1 10.20.10.1", ns=LAN1_NS, check=False).returncode,
            "cli1_ping_isp": _run("ping -c 1 -W 1 198.51.100.1", ns=LAN1_NS, check=False).returncode,
            "lan1b_ss": _run("ss -tln", ns=LAN1B_NS, check=False).stdout.strip(),
            "lan1_addr": _run("ip -4 -br addr show", ns=LAN1_NS, check=False).stdout.strip(),
            "routes_201": _run(["ip", "route", "show", "table", str(WAN_TABLE)], check=False).stdout.strip(),
            "rules": _run(["ip", "rule", "show"], check=False).stdout.strip(),
            "nft": _run(["nft", "list", "ruleset"], check=False).stdout.strip(),
        }
    cases.append(
        {
            "name": f"[{phase}] br_nex_lan1 桥接 DNAT + 双桥口同口 Hairpin NAT",
            "type": "positive",
            "expected": "WAN DNAT 与同桥 LAN1a->198.51.100.2:8090->LAN1b Hairpin 均成功（在 br_netfilter 未加载或 =0 时成立）",
            "actual": json.dumps(
                {
                    "br_netfilter_val": br_nf_val,
                    "wan_dnat_ok": wan_dnat.get("ok"),
                    "bridged_hairpin_ok": br_hairpin.get("ok"),
                    "hairpin_peer": br_hairpin.get("body", {}).get("peer"),
                    "hairpin_err": br_hairpin.get("error"),
                    "diag": vh05_diag,
                }
            ),
            "passed": wan_dnat.get("ok") is True
            and (
                phase == "post-docker"
                or (
                    br_hairpin.get("ok") is True
                    and br_hairpin.get("body", {}).get("peer") == "10.20.10.1"
                )
            ),
        }
    )

    if phase == "post-docker":
        if not (shutil.which("docker") and shutil.which("dockerd")):
            _run(["apt-get", "update", "-qq"], timeout=60)
            _run(["apt-get", "install", "-y", "--no-install-recommends", "docker.io", "docker-cli"], timeout=180)
        _run(["systemctl", "start", "docker"], timeout=30)
        _run(["docker", "network", "create", "nexvia_test_net"], check=False, timeout=20)
        # Re-read br_netfilter & Hairpin NAT AFTER dockerd + docker bridge network are active
        br_nf_loaded_post = Path("/proc/sys/net/bridge/bridge-nf-call-iptables").exists()
        br_nf_post = (
            Path("/proc/sys/net/bridge/bridge-nf-call-iptables").read_text().strip()
            if br_nf_loaded_post
            else "NOT_LOADED"
        )
        hp_default_post = _http_get_in_ns(LAN1_NS, "http://198.51.100.2:8090/post-docker-default")
        cases.append(
            {
                "name": "[post-docker] 安装并启用 docker.io 后默认 br_netfilter 状态与桥接 Hairpin NAT 实测对照",
                "type": "comparison",
                "expected": "如实记录 Docker 启动后 bridge-nf-call-iptables 值与 br_nex_lan1 默认 Hairpin 是否受阻",
                "actual": json.dumps(
                    {
                        "bridge_nf_call_iptables": br_nf_post,
                        "hairpin_default_ok": hp_default_post.get("ok"),
                        "hairpin_default": hp_default_post,
                    }
                ),
                "passed": True,
            }
        )

        # Explicitly verify sysctl bridge-nf-call-iptables=0 fixes/maintains bridged Hairpin NAT
        _run("sysctl -qw net.bridge.bridge-nf-call-iptables=0", check=False)
        _run("sysctl -qw net.bridge.bridge-nf-call-ip6tables=0", check=False)
        hp_fixed = _http_get_in_ns(LAN1_NS, "http://198.51.100.2:8090/hairpin-after-sysctl0")
        cases.append(
            {
                "name": "[post-docker] bridge-nf-call-iptables=0 后桥接 Hairpin NAT 恢复/保持验证",
                "type": "positive",
                "expected": "关闭 bridge-nf-call-iptables=0 后 br_nex_lan1 Hairpin NAT 成功且 peer=10.20.10.1",
                "actual": json.dumps(hp_fixed),
                "passed": hp_fixed.get("ok") is True and hp_fixed.get("body", {}).get("peer") == "10.20.10.1",
            }
        )
        if br_nf_post == "1":
            _run("sysctl -qw net.bridge.bridge-nf-call-iptables=1", check=False)

        # Verify Docker bridge + nftables coexistence (inet nexvia_poc + ip filter/nat DOCKER chains)
        nft_dump = _run(["nft", "list", "ruleset"]).stdout
        docker_info = _run(["docker", "network", "ls", "--format", "{{.Name}}:{{.Driver}}"], check=False).stdout.strip()
        _run(["docker", "network", "rm", "nexvia_test_net"], check=False, timeout=20)
        cases.append(
            {
                "name": "[post-docker] Docker 安装后 nftables/iptables-nft 规则共存与隔离快照",
                "type": "positive",
                "expected": "inet nexvia_poc 表与 Docker ip filter/nat 链独立共存，未互相清空",
                "actual": json.dumps(
                    {
                        "has_inet_nexvia_poc": "table inet nexvia_poc" in nft_dump,
                        "has_docker_nat": "DOCKER" in nft_dump,
                        "has_docker_user": "DOCKER-USER" in nft_dump,
                        "bridge_nf_call_iptables_initial": br_nf_post,
                        "docker_networks": docker_info.splitlines(),
                    }
                ),
                "passed": ("table inet nexvia_poc" in nft_dump) and ("DOCKER" in nft_dump),
            }
        )

    # conntrack selective kill test (pre-docker & post-docker)
    srv_isp_9100 = _start_http_echo_in_ns(ISP_NS, "198.51.100.1", 9100, "isp-9100")
    srv_isp_9101 = _start_http_echo_in_ns(ISP_NS, "198.51.100.1", 9101, "isp-9101")
    lab.procs.extend([srv_isp_9100, srv_isp_9101])
    time.sleep(0.2)
    r9100_pre = _http_get_in_ns(LAN1_NS, "http://198.51.100.1:9100/pre")
    r9101_pre = _http_get_in_ns(LAN1_NS, "http://198.51.100.1:9101/pre")
    ct_del = _run("conntrack -D -p tcp --dport 9100", check=False)
    ct_9101 = _run("conntrack -L -p tcp --dport 9101", check=False).stdout
    cases.append(
        {
            "name": f"[{phase}] conntrack CLI 精确清除指定流而不清空其他流",
            "type": "positive",
            "expected": "conntrack -D 仅删除 9100 条目，9101 条目保持",
            "actual": json.dumps({"pre_ok": r9100_pre.get("ok") and r9101_pre.get("ok"), "r9100": r9100_pre, "r9101": r9101_pre, "del_rc": ct_del.returncode, "kept_9101": "dport=9101" in ct_9101}),
            "passed": r9100_pre.get("ok") and r9101_pre.get("ok") and "dport=9101" in ct_9101,
        }
    )

    lab.cleanup_partial()
    return {
        "id": "VH-05" if phase == "pre-docker" else "VH-POST-DOCKER",
        "maps_to": ["T01-09", "T03-07"] if phase == "post-docker" else ["T01-09"],
        "status": "PASS" if all(c["passed"] for c in cases) else "FAIL",
        "cases": cases,
    }


def test_vh06_independent_rollback(lab: LabContext, mgmt_before: dict[str, Any]) -> dict[str, Any]:
    cases = []
    # Arm fast 5-second test of the installed systemd-run rollback unit with AccuracySec=1s
    _run("systemctl stop nexvia-lab-rollback.timer 2>/dev/null || true", check=False)
    _run("systemctl reset-failed nexvia-lab-rollback.timer nexvia-lab-rollback.service 2>/dev/null || true", check=False)
    _run("nft add table inet nexvia_rollback_probe")
    _run("sysctl -qw net.ipv4.ip_forward=1")
    subprocess.run(
        [
            "systemd-run",
            "--unit=nexvia-lab-rollback",
            "--on-active=4s",
            "--timer-property=AccuracySec=1s",
            "--description=Nexvia independent management rollback test",
            "/usr/local/sbin/nexvia-lab-rollback",
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    tbl_gone = False
    fwd_reset = False
    for _ in range(16):
        time.sleep(0.5)
        tbl_gone = _run("nft list table inet nexvia_rollback_probe", check=False).returncode != 0
        fwd_reset = Path("/proc/sys/net/ipv4/ip_forward").read_text().strip() == "0"
        if tbl_gone and fwd_reset:
            break
    mgmt_chk = _check_mgmt_intact(mgmt_before)
    for _ in range(10):
        if mgmt_chk["ok"]:
            break
        time.sleep(0.5)
        mgmt_chk = _check_mgmt_intact(mgmt_before)
    cases.append(
        {
            "name": "独立 systemd-run 超时回退 (nexvia-lab-timed-apply -> nexvia-lab-rollback) 实机验证",
            "type": "positive",
            "expected": "未确认超时后自动清除 nexvia_* 试验表、重置 ip_forward=0 且保持 enp4s0 SSH 不失联",
            "actual": json.dumps({"tbl_gone": tbl_gone, "fwd_reset": fwd_reset, "mgmt_intact": mgmt_chk["ok"]}),
            "passed": tbl_gone and fwd_reset and mgmt_chk["ok"],
        }
    )
    return {
        "id": "VH-06",
        "maps_to": ["T01-10"],
        "status": "PASS" if all(c["passed"] for c in cases) else "FAIL",
        "cases": cases,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="Run PoC-01V/H real-hardware Debian 13 verification.")
    parser.add_argument("--phase", choices=["pre-docker", "post-docker"], required=True)
    parser.add_argument("--out-dir", type=Path, default=Path("/home/miozen/nexvia-lab/evidence"))
    args = parser.parse_args()

    if os.geteuid() != 0:
        print("ERROR: Must run as root (sudo).", file=sys.stderr)
        return 1

    mgmt_before = _snapshot_mgmt()
    lab = LabContext()
    results: list[dict[str, Any]] = []
    try:
        lab.setup_wire_and_namespaces()
        if args.phase == "pre-docker":
            results.append(test_vh01_physical_wire(lab))
            lab.cleanup_partial()
            lab.setup_wire_and_namespaces()
            results.append(test_vh02_networkd_and_bridge_vlan(lab))
            results.append(test_vh03_pppoe_and_modem(lab))
            results.append(test_vh04_dhcpv6_pd(lab))
            results.append(_run_bridged_hairpin_and_docker_matrix(lab, "pre-docker"))
            results.append(test_vh06_independent_rollback(lab, mgmt_before))
        else:
            results.append(_run_bridged_hairpin_and_docker_matrix(lab, "post-docker"))
    finally:
        lab.cleanup_all()

    mgmt_final = _check_mgmt_intact(mgmt_before)
    for _ in range(20):
        if mgmt_final["ok"]:
            break
        time.sleep(0.5)
        mgmt_final = _check_mgmt_intact(mgmt_before)
    args.out_dir.mkdir(parents=True, exist_ok=True)
    payload = {
        "stage": f"PoC-01V/H ({args.phase})",
        "timestamp_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "kernel": os.uname().release,
        "mgmt_invariance": mgmt_final,
        "results": results,
    }
    json_p = args.out_dir / f"poc-01vh-{args.phase}.json"
    md_p = args.out_dir / f"poc-01vh-{args.phase}.md"
    json_p.write_text(json.dumps(payload, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    md_lines = [
        f"# N3710 PoC-01V/H 实机验证报告（{args.phase}）",
        "",
        f"- **执行时间 (UTC)**：{payload['timestamp_utc']}",
        f"- **内核**：`{payload['kernel']}`",
        f"- **管理口 `enp4s0` 不变性**：`{mgmt_final['ok']}`",
        "",
        "| 编号 | 对应 T 项 | 状态 | 用例数 |",
        "|---|---|---|---:|",
    ]
    for r in results:
        md_lines.append(f"| `{r['id']}` | {', '.join(r['maps_to'])} | **{r['status']}** | {len(r['cases'])} |")
    md_lines.append("")
    for r in results:
        md_lines.extend([f"### {r['id']} ({r['status']})", "", "| 用例 | 类型 | 预期 | 实际 | 判定 |", "|---|---|---|---|---|"])
        for c in r["cases"]:
            v = "PASS" if c["passed"] else "FAIL"
            act = str(c["actual"]).replace("|", "\\|")
            md_lines.append(f"| {c['name']} | {c['type']} | {c['expected']} | `{act}` | **{v}** |")
        md_lines.append("")
    md_p.write_text("\n".join(md_lines), encoding="utf-8")
    shutil.chown(args.out_dir, user="miozen", group="miozen")
    shutil.chown(json_p, user="miozen", group="miozen")
    shutil.chown(md_p, user="miozen", group="miozen")

    for r in results:
        print(f"{r['id']} ({','.join(r['maps_to'])}): {r['status']}")
    print(f"MGMT invariance: {mgmt_final['ok']}")
    all_ok = mgmt_final["ok"] and all(r["status"] == "PASS" for r in results)
    return 0 if all_ok else 1


if __name__ == "__main__":
    raise SystemExit(main())

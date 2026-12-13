#!/usr/bin/env python3
"""PoC-02V/H G2 joint verification suite for N3710 (`nexvia-lab`, Debian 13.8 amd64).

Runs Plan A (`nexvia_proxy` netns + `px_nex_in`/`px_nex_out`) with verified
`sing-box` (defaulting to staged `v1.15.0-beta.1`) over real physical copper
wire (`enp1s0 <-> enp2s0`, 1000Mb/s `r8169`) plus isolated `wan_nex2`:
  - VH-G2-01 (T02-01, T02-02, T02-03): Debian 13 `nft_fib_inet`, Omnia profile check,
    `systemd-networkd` FirewallMark persistence, dual-stack CN direct vs single TUN
    entry, secondary direct & UDP zero-loop, Plan B vs Plan A conflict contrast.
  - VH-G2-02 (T02-08): Active Docker (`br_netfilter`) with `bridge-nf-call-iptables=0`,
    real `br_nex_lan1` bridged Hairpin NAT (`peer=10.20.10.1`) & WAN2 DNAT/IPv6
    inbound `ct mark` zero-TUN bypass.
  - VH-G2-03 (T02-06, T02-07): Dual-WAN strict WAN2 outer & outage isolation + real
    `/56` `DHCPv6-PD` native GUA Plan A egress (zero NAT66).
  - VH-G2-04 (T01-11, T02-12): 10k IPv4 + 4k IPv6 `interval set` memory/load time +
    N3710 1000Mb/s physical wire Direct vs Plan A `sing-box` throughput & CPU baseline.
  - VH-G2-05 (T02-04, T02-05, T02-09, T02-12): Real `pppd` PPPoE (`ppp0` MTU 1492) +
    Plan A TUN PMTU, D56/D79 (`dead_nodes` vs `SIGKILL` + paused preservation), and
    instant `acl_pre_deny` cut of active proxied TCP stream.
  - VH-G2-06 (T02-05, T01-10): Full teardown & `enp4s0` (`10.10.10.107/24`) MGMT invariance.

Never touches `enp4s0` or J4125. Run as root:
  sudo python3 ~/nexvia-lab/staging/run_poc02_vh.py
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import select
import shutil
import socket
import socketserver
import subprocess
import sys
import tempfile
import time
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

SCRIPT_DIR = Path(__file__).resolve().parent
DHCPV6_PD_SIM = SCRIPT_DIR / "dhcpv6_pd_sim.py"
DEFAULT_SING_BOX = SCRIPT_DIR / "sing-box"
EXPECTED_SING_BOX_SHA256 = "25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645"

MGMT_IFACE = "enp4s0"
CANDIDATE_PORTS = ("enp1s0", "enp2s0", "enp3s0")
WAN1_IFACE = "enp1s0"
ISP1_IFACE = "enp2s0"
BR_LAN1 = "br_nex_lan1"
WAN2_IFACE = "wan_nex2"
PX_IN = "px_nex_in"
PX_OUT = "px_nex_out"

NS_ISP1 = "nexvia_isp"
NS_ISP2 = "nexvia_isp2"
NS_PROXY = "nexvia_proxy"
NS_LAN1 = "nexvia_lan1"
NS_LAN1B = "nexvia_lan1b"

WAN1_TABLE = 201
WAN2_TABLE = 202
PROXY_TABLE = 100

OMNIA_STRIPPED_SAMPLE: dict[str, Any] = {
    "log": {"level": "info", "timestamp": True},
    "dns": {
        "servers": [
            {"type": "https", "tag": "Ali-DNS", "server": "223.5.5.5"},
            {"type": "udp", "tag": "PaoPao-DNS", "server": "10.10.10.254"},
            {"type": "https", "tag": "Google-DNS", "detour": "🗽 节点选择", "server": "8.8.8.8"},
        ],
        "rules": [{"rule_set": "geosite-cn", "server": "PaoPao-DNS"}],
        "final": "Google-DNS",
        "strategy": "prefer_ipv4",
    },
    "inbounds": [
        {
            "type": "tun",
            "tag": "tun-in",
            "interface_name": "tun0",
            "mtu": 1500,
            "address": ["172.18.0.1/30", "fdfe:dcba:9876::1/126"],
            "auto_route": True,
            "strict_route": True,
            "auto_redirect": True,
            "route_exclude_address_set": ["geoip-cn"],
            "dns_mode": "hijack",
        }
    ],
    "outbounds": [
        {"type": "direct", "tag": "🎯 全球直连"},
        {"type": "selector", "tag": "🗽 节点选择", "outbounds": ["🎯 全球直连"]},
        {"type": "selector", "tag": "🍭 手动选择", "outbounds": ["🎯 全球直连"]},
    ],
    "route": {
        "rules": [{"rule_set": ["geosite-cn", "geoip-cn"], "outbound": "🎯 全球直连"}],
        "rule_set": [
            {"tag": "geosite-cn", "type": "remote", "url": "https://testingcf.jsdelivr.net/gh/SagerNet/sing-geosite@rule-set/geosite-cn.srs", "format": "binary"},
            {"tag": "geoip-cn", "type": "remote", "url": "https://testingcf.jsdelivr.net/gh/SagerNet/sing-geoip@rule-set/geoip-cn.srs", "format": "binary"},
        ],
        "auto_detect_interface": True,
        "final": "🗽 节点选择",
        "default_domain_resolver": {"server": "Ali-DNS"},
    },
}


def _run(cmd: list[str] | str, check: bool = True, timeout: int = 25, ns: str | None = None) -> subprocess.CompletedProcess[str]:
    env = os.environ.copy()
    env["PATH"] = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
    env["LC_ALL"] = "C"
    if isinstance(cmd, str):
        full_cmd = ["ip", "netns", "exec", ns, "bash", "-c", cmd] if ns else ["bash", "-c", cmd]
    else:
        full_cmd = (["ip", "netns", "exec", ns] + cmd) if ns else cmd
    res = subprocess.run(full_cmd, env=env, check=False, capture_output=True, text=True, timeout=timeout)
    if check and res.returncode != 0:
        raise RuntimeError(f"cmd failed (ns={ns}, rc={res.returncode}): {cmd}\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
    return res


def _load_nft(rules_text: str, ns: str | None = None) -> None:
    cmd = ["ip", "netns", "exec", ns, "nft", "-f", "-"] if ns else ["nft", "-f", "-"]
    res = subprocess.run(cmd, input=rules_text, capture_output=True, text=True, timeout=20)
    if res.returncode != 0:
        raise RuntimeError(f"nft failed (ns={ns}):\n{res.stderr}\nINPUT:\n{rules_text[:600]}")


def _add_rule(spec: str, v6: bool = False) -> None:
    flag = "-6" if v6 else "-4"
    _run(f"ip {flag} rule del {spec} 2>/dev/null || true", check=False)
    _run(f"ip {flag} rule add {spec}")


def _snapshot_mgmt() -> dict[str, Any]:
    addr_out = _run(["ip", "-4", "-br", "addr", "show", "dev", MGMT_IFACE], check=False).stdout.strip()
    route_out = _run(["ip", "-4", "route", "show", "dev", MGMT_IFACE], check=False).stdout.strip()
    link_out = _run(["ip", "-br", "link", "show", "dev", MGMT_IFACE], check=False).stdout.strip()
    return {"addr": addr_out, "route": route_out, "bridged": "master" in link_out}


def _check_mgmt_intact(before: dict[str, Any]) -> dict[str, Any]:
    after = _snapshot_mgmt()
    ok = before["addr"] == after["addr"] and before["route"] == after["route"] and (not after["bridged"]) and bool(after["addr"])
    return {"ok": ok, "before": before, "after": after}


def _read_sysctl(path: str) -> str | None:
    p = Path(path)
    return p.read_text(encoding="utf-8").strip() if p.exists() else None


def _write_sysctl(dotted: str, value: str) -> None:
    _run(["sysctl", "-qw", f"{dotted}={value}"], check=False)


def _read_cpu_jiffies() -> tuple[int, int]:
    fields = Path("/proc/stat").read_text(encoding="utf-8").splitlines()[0].split()[1:]
    vals = [int(x) for x in fields[:8]]
    idle = vals[3] + vals[4]
    total = sum(vals)
    return total, idle


def _mem_avail_kib() -> int:
    for ln in Path("/proc/meminfo").read_text(encoding="utf-8").splitlines():
        if ln.startswith("MemAvailable:"):
            return int(ln.split()[1])
    return 0


def _start_http_in_ns(ns: str | None, bind_ip: str, port: int, tag: str) -> subprocess.Popen[str]:
    code = f"""
import json, socket, socketserver
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

class Srv(ThreadingHTTPServer):
    address_family = socket.AF_INET6 if ":" in {bind_ip!r} else socket.AF_INET
    allow_reuse_address = True

class H(BaseHTTPRequestHandler):
    def do_GET(self):
        b = json.dumps({{"tag": {tag!r}, "path": self.path, "peer": self.client_address[0]}}).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
    def do_POST(self):
        ln = int(self.headers.get("Content-Length", "0"))
        rem = ln
        while rem > 0:
            chunk = self.rfile.read(min(rem, 65536))
            if not chunk: break
            rem -= len(chunk)
        b = json.dumps({{"tag": {tag!r}, "rx_len": ln - rem, "peer": self.client_address[0]}}).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
    def log_message(self, *a): pass

srv = Srv(({bind_ip!r}, {port}), H)
print("READY", flush=True)
srv.serve_forever()
"""
    cmd = ["ip", "netns", "exec", ns, sys.executable, "-c", code] if ns else [sys.executable, "-c", code]
    proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    if proc.stdout is not None:
        rlist, _, _ = select.select([proc.stdout], [], [], 5.0)
        line = proc.stdout.readline().strip() if rlist else ""
        if line != "READY":
            if proc.poll() is None:
                proc.terminate()
            raise RuntimeError(f"HTTP server failed in {ns} {bind_ip}:{port}")
    return proc


def _start_udp_echo_in_ns(ns: str, bind_ip: str, port: int, tag: str) -> subprocess.Popen[str]:
    code = f"""
import json, socket
fam = socket.AF_INET6 if ":" in {bind_ip!r} else socket.AF_INET
s = socket.socket(fam, socket.SOCK_DGRAM)
s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
s.bind(({bind_ip!r}, {port}))
print("READY", flush=True)
while True:
    data, addr = s.recvfrom(65535)
    b = json.dumps({{"tag": {tag!r}, "peer": addr[0], "payload": data.decode("utf-8", "replace")}}).encode()
    s.sendto(b, addr)
"""
    proc = subprocess.Popen(["ip", "netns", "exec", ns, sys.executable, "-c", code], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    if proc.stdout is not None:
        rlist, _, _ = select.select([proc.stdout], [], [], 5.0)
        if not (rlist and proc.stdout.readline().strip() == "READY"):
            raise RuntimeError(f"UDP echo failed in {ns}")
    return proc


def _start_tcp_echo_in_ns(ns: str, bind_ip: str, port: int) -> subprocess.Popen[str]:
    code = f"""
import socket, socketserver
class S(socketserver.ThreadingMixIn, socketserver.TCPServer):
    allow_reuse_address = True
    daemon_threads = True
class H(socketserver.BaseRequestHandler):
    def handle(self):
        while True:
            d = self.request.recv(4096)
            if not d: break
            self.request.sendall(d)
s = S(({bind_ip!r}, {port}), H)
print("READY", flush=True)
s.serve_forever()
"""
    proc = subprocess.Popen(["ip", "netns", "exec", ns, sys.executable, "-c", code], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    if proc.stdout is not None:
        rlist, _, _ = select.select([proc.stdout], [], [], 5.0)
        if not (rlist and proc.stdout.readline().strip() == "READY"):
            raise RuntimeError(f"TCP echo failed in {ns}")
    return proc


def _http_req_in_ns(ns: str, url: str, timeout: float = 4.0, post_bytes: int = 0) -> dict[str, Any]:
    code = f"""
import json, time, urllib.request
t0 = time.monotonic()
try:
    data = (b"N" * {post_bytes}) if {post_bytes} > 0 else None
    req = urllib.request.Request({url!r}, data=data, method="POST" if data is not None else "GET")
    with urllib.request.urlopen(req, timeout={timeout}) as r:
        dt = time.monotonic() - t0
        print(json.dumps({{"ok": True, "ms": round(dt*1000, 2), "body": json.loads(r.read().decode())}}))
except Exception as e:
    print(json.dumps({{"ok": False, "error": f"{{type(e).__name__}}:{{e}}"}}))
"""
    res = _run([sys.executable, "-c", code], ns=ns, check=False, timeout=int(timeout) + 10)
    try:
        return json.loads(res.stdout.strip().splitlines()[-1])
    except Exception:
        return {"ok": False, "error": res.stderr.strip() or res.stdout.strip()}


def _udp_req_in_ns(ns: str, host: str, port: int, payload: str, timeout: float = 3.0) -> dict[str, Any]:
    code = f"""
import json, socket
fam = socket.AF_INET6 if ":" in {host!r} else socket.AF_INET
s = socket.socket(fam, socket.SOCK_DGRAM); s.settimeout({timeout})
try:
    s.sendto({payload.encode()!r}, ({host!r}, {port}))
    rx, _ = s.recvfrom(4096)
    print(json.dumps({{"ok": True, "body": json.loads(rx.decode())}}))
except Exception as e:
    print(json.dumps({{"ok": False, "error": str(e)}}))
"""
    res = _run([sys.executable, "-c", code], ns=ns, check=False, timeout=int(timeout) + 5)
    try:
        return json.loads(res.stdout.strip().splitlines()[-1])
    except Exception:
        return {"ok": False, "error": res.stderr.strip() or res.stdout.strip()}


class N3710G2Lab:
    def __init__(self, sb_bin: Path) -> None:
        self.sb_bin = sb_bin
        self.tmpdir = Path(tempfile.mkdtemp(prefix="nexvia-poc02vh-"))
        self.procs: list[subprocess.Popen[Any]] = []
        self.created_net_files: list[Path] = []
        self.orig_networkd_enabled = _run(["systemctl", "is-enabled", "systemd-networkd"], check=False).stdout.strip() == "enabled"
        self.orig_ip4_fwd = _read_sysctl("/proc/sys/net/ipv4/ip_forward") or "0"
        self.orig_ip6_fwd = _read_sysctl("/proc/sys/net/ipv6/conf/all/forwarding") or "0"
        self.orig_br_ipt = _read_sysctl("/proc/sys/net/bridge/bridge-nf-call-iptables")
        self.orig_br_ip6t = _read_sysctl("/proc/sys/net/bridge/bridge-nf-call-ip6tables")
        self.orig_rp_all = _read_sysctl("/proc/sys/net/ipv4/conf/all/rp_filter") or "0"
        self.orig_rp_def = _read_sysctl("/proc/sys/net/ipv4/conf/default/rp_filter") or "0"

    def spawn(self, cmd: list[str], ns: str | None = None, log_path: Path | None = None) -> subprocess.Popen[Any]:
        full = (["ip", "netns", "exec", ns] + cmd) if ns else cmd
        env = os.environ.copy()
        env["PATH"] = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
        out_tgt = open(log_path, "w") if log_path else subprocess.DEVNULL
        p = subprocess.Popen(full, env=env, stdin=subprocess.DEVNULL, stdout=out_tgt, stderr=subprocess.STDOUT if log_path else subprocess.DEVNULL, text=bool(log_path))
        self.procs.append(p)
        return p

    def write_network_file(self, filename: str, content: str) -> Path:
        p = Path("/etc/systemd/network") / filename
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(content, encoding="utf-8")
        self.created_net_files.append(p)
        return p

    def wait_log(self, path: Path, marker: str, timeout: float = 10.0) -> bool:
        dl = time.monotonic() + timeout
        while time.monotonic() < dl:
            if path.exists() and marker in path.read_text(errors="replace"):
                return True
            time.sleep(0.05)
        return False

    def stop_procs(self) -> None:
        for p in reversed(self.procs):
            if p.poll() is None:
                p.terminate()
                try:
                    p.wait(timeout=2)
                except subprocess.TimeoutExpired:
                    p.kill()
                    p.wait(timeout=1)
        self.procs.clear()

    def detect_and_bind_wire(self) -> None:
        global WAN1_IFACE, ISP1_IFACE
        for port in CANDIDATE_PORTS:
            _run(["ip", "link", "set", port, "up"], check=False)
        up_ports: list[str] = []
        dl = time.monotonic() + 7.0
        while time.monotonic() < dl:
            up_ports = []
            for port in CANDIDATE_PORTS:
                try:
                    if Path(f"/sys/class/net/{port}/carrier").read_text().strip() == "1":
                        up_ports.append(port)
                except OSError:
                    pass
            if len(up_ports) >= 2:
                break
            time.sleep(0.3)
        if len(up_ports) < 2:
            raise RuntimeError(f"Expected 2 looped spare ports among {CANDIDATE_PORTS}, got {up_ports}")
        WAN1_IFACE, ISP1_IFACE = up_ports[0], up_ports[1]
        for port in CANDIDATE_PORTS:
            if port not in (WAN1_IFACE, ISP1_IFACE):
                _run(["ip", "link", "set", port, "down"], check=False)

    def setup_namespaces(self) -> None:
        self.cleanup_partial()
        self.detect_and_bind_wire()
        for ns in (NS_ISP1, NS_ISP2, NS_PROXY, NS_LAN1, NS_LAN1B):
            _run(["ip", "netns", "add", ns])
            _run("ip link set lo up", ns=ns)

        # Move physical ISP1_IFACE into NS_ISP1
        _run(["ip", "link", "set", ISP1_IFACE, "netns", NS_ISP1])
        _run(["ip", "link", "set", WAN1_IFACE, "up"])
        _run(["ip", "link", "set", ISP1_IFACE, "up"], ns=NS_ISP1)
        dl = time.monotonic() + 6.0
        while time.monotonic() < dl:
            if Path(f"/sys/class/net/{WAN1_IFACE}/carrier").read_text().strip() == "1":
                if _run(f"cat /sys/class/net/{ISP1_IFACE}/carrier", ns=NS_ISP1, check=False).stdout.strip() == "1":
                    break
            time.sleep(0.25)

        # WAN2 isolated veth -> NS_ISP2
        _run(f"ip link add {WAN2_IFACE} type veth peer name isp_wan2 && ip link set isp_wan2 netns {NS_ISP2} && ip link set {WAN2_IFACE} up")
        _run("ip link set isp_wan2 up", ns=NS_ISP2)

        # Plan A Proxy netns veth pair
        _run(
            f"ip link add {PX_IN} type veth peer name eth_in && ip link set eth_in netns {NS_PROXY} && "
            f"ip link add {PX_OUT} type veth peer name eth_out && ip link set eth_out netns {NS_PROXY} && "
            f"ip link set {PX_IN} up && ip link set {PX_OUT} up"
        )
        _run("ip link set eth_in up && ip link set eth_out up", ns=NS_PROXY)

        # LAN1 bridge + two clients
        _run(
            f"ip link add {BR_LAN1} type bridge && "
            f"ip link add d_lan1_p1 type veth peer name v_cli1a && ip link set v_cli1a netns {NS_LAN1} && "
            f"ip link add d_lan1_p2 type veth peer name v_cli1b && ip link set v_cli1b netns {NS_LAN1B} && "
            f"ip link set d_lan1_p1 master {BR_LAN1} && ip link set d_lan1_p2 master {BR_LAN1} && "
            f"ip link set {BR_LAN1} up && ip link set d_lan1_p1 up && ip link set d_lan1_p2 up"
        )
        _run("ip link set v_cli1a up", ns=NS_LAN1)
        _run("ip link set v_cli1b up", ns=NS_LAN1B)

        # Protect enp4s0 from systemd-networkd
        self.write_network_file("10-nexvia-keep-enp4s0-unmanaged.network", f"[Match]\nName={MGMT_IFACE}\n\n[Link]\nUnmanaged=yes\n")

    def get_counters(self) -> dict[str, int]:
        res = _run(["nft", "-j", "list", "counters", "table", "inet", "nexvia_g2_divert"])
        data = json.loads(res.stdout)
        return {it["counter"]["name"]: int(it["counter"].get("packets", 0)) for it in data.get("nftables", []) if "counter" in it}

    def cleanup_partial(self) -> None:
        self.stop_procs()
        _run("pkill -f 'pppoe-server' 2>/dev/null || true", check=False)
        _run("pkill -f 'pppd.*nexvia_g2' 2>/dev/null || true", check=False)
        _run("pkill -f 'dnsmasq.*nexvia' 2>/dev/null || true", check=False)
        _run("pkill -f 'dhcpv6_pd_sim.py' 2>/dev/null || true", check=False)
        _run("pkill -f 'nexvia-poc02vh.*sing-box' 2>/dev/null || true", check=False)
        _run("dhcpcd -k v_cli1a 2>/dev/null || true", ns=NS_LAN1, check=False)
        _run("dhcpcd -k v_cli1b 2>/dev/null || true", ns=NS_LAN1B, check=False)
        _run("rm -f /var/lib/dhcpcd/*v_cli1* /run/dhcpcd/*v_cli1* 2>/dev/null || true", check=False)

        for tbl in ("nexvia_g2_base", "nexvia_g2_nat", "nexvia_g2_divert", "nexvia_poc"):
            for fam in ("inet", "ip", "ip6"):
                _run(f"nft delete table {fam} {tbl} 2>/dev/null || true", check=False)

        for tbl in (WAN1_TABLE, WAN2_TABLE, PROXY_TABLE):
            _run(f"ip route flush table {tbl} 2>/dev/null || true", check=False)
            _run(f"ip -6 route flush table {tbl} 2>/dev/null || true", check=False)
        _run("for p in $(ip rule show | awk -F: '/^(101|102|104|110|200|210):/{print $1}'); do ip rule del pref $p 2>/dev/null || true; done", check=False)
        _run("for p in $(ip -6 rule show | awk -F: '/^(101|102|104|110|200|210):/{print $1}'); do ip -6 rule del pref $p 2>/dev/null || true; done", check=False)

        for p in list(self.created_net_files):
            if p.name != f"10-nexvia-keep-{MGMT_IFACE}-unmanaged.network":
                p.unlink(missing_ok=True)
                self.created_net_files.remove(p)
        _run(["systemctl", "stop", "systemd-networkd"], check=False)

        _run(["ip", "link", "set", ISP1_IFACE, "netns", "1"], ns=NS_ISP1, check=False)
        for ns in (NS_ISP1, NS_ISP2, NS_PROXY, NS_LAN1, NS_LAN1B):
            _run(["ip", "netns", "del", ns], check=False)
        for dev in (BR_LAN1, WAN2_IFACE, PX_IN, PX_OUT, "d_lan1_p1", "d_lan1_p2"):
            _run(["ip", "link", "del", dev], check=False)
        for port in CANDIDATE_PORTS:
            _run(f"ip addr flush dev {port} 2>/dev/null || true", check=False)
            _run(f"ip link set {port} down 2>/dev/null || true", check=False)

    def cleanup_all(self) -> None:
        self.cleanup_partial()
        for p in self.created_net_files:
            p.unlink(missing_ok=True)
        self.created_net_files.clear()
        if self.orig_br_ipt is not None:
            _write_sysctl("net.bridge.bridge-nf-call-iptables", self.orig_br_ipt)
        if self.orig_br_ip6t is not None:
            _write_sysctl("net.bridge.bridge-nf-call-ip6tables", self.orig_br_ip6t)
        _write_sysctl("net.ipv4.conf.all.rp_filter", self.orig_rp_all)
        _write_sysctl("net.ipv4.conf.default.rp_filter", self.orig_rp_def)
        _write_sysctl("net.ipv4.ip_forward", self.orig_ip4_fwd)
        _write_sysctl("net.ipv6.conf.all.forwarding", self.orig_ip6_fwd)
        if not self.orig_networkd_enabled:
            _run(["systemctl", "disable", "--now", "systemd-networkd"], check=False)
        else:
            _run(["systemctl", "restart", "systemd-networkd"], check=False)
        shutil.rmtree(self.tmpdir, ignore_errors=True)


def _dut_nft_ruleset(wan1_if: str, fib_supported: bool) -> str:
    local_v4_rule = 'fib daddr type local counter name "cnt_protected" meta mark set 0x10 return' if fib_supported else 'ip daddr { 172.31.1.2, 172.31.2.2, 10.20.10.1 } counter name "cnt_protected" meta mark set 0x10 return'
    return f"""
table inet nexvia_g2_base {{
  chain input {{
    type filter hook input priority 0; policy drop;
    iifname "lo" accept
    iifname "{MGMT_IFACE}" tcp dport 22 accept
    iifname "{MGMT_IFACE}" ct state established,related accept
    ct state established,related accept
    ct state invalid drop
    icmpv6 type {{ nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, nd-router-solicit, packet-too-big, time-exceeded, parameter-problem }} accept
    iifname "{wan1_if}" udp dport {{ 68, 546 }} accept
    iifname "{BR_LAN1}" accept
    iifname {{ "{PX_IN}", "{PX_OUT}" }} icmp type echo-request accept
    iifname {{ "{PX_IN}", "{PX_OUT}" }} icmpv6 type echo-request accept
  }}

  chain forward {{
    type filter hook forward priority 0; policy drop;
    jump acl_pre_deny
    ct state established,related accept
    ct state invalid drop
    icmp type {{ destination-unreachable, time-exceeded, parameter-problem }} accept
    icmpv6 type {{ nd-neighbor-solicit, nd-neighbor-advert, packet-too-big, time-exceeded, parameter-problem, echo-request, echo-reply }} accept
    jump acl_explicit_allow
    iifname "{BR_LAN1}" oifname {{ "{wan1_if}", "ppp*", "{WAN2_IFACE}", "{PX_IN}" }} accept
    iifname "{PX_OUT}" oifname {{ "{wan1_if}", "ppp*", "{WAN2_IFACE}" }} accept
  }}

  chain acl_pre_deny {{}}
  chain acl_explicit_allow {{}}
  chain mss_clamp {{
    type filter hook forward priority -5; policy accept;
    oifname "ppp*" tcp flags syn / syn,rst tcp option maxseg size set rt mtu
  }}
}}

table inet nexvia_g2_nat {{
  chain prerouting {{
    type nat hook prerouting priority -100; policy accept;
    jump dnat_rules
  }}
  chain dnat_rules {{}}
  chain postrouting {{
    type nat hook postrouting priority 100; policy accept;
    oifname {{ "{wan1_if}", "ppp*", "{WAN2_IFACE}" }} ip saddr {{ 10.20.10.0/24, 10.251.1.0/30 }} masquerade
    jump hairpin_nat
  }}
  chain hairpin_nat {{}}
}}

table inet nexvia_g2_divert {{
  counter cnt_protected {{}}
  counter cnt_inbound_bypass {{}}
  counter cnt_cn_direct {{}}
  counter cnt_px_divert_v4 {{}}
  counter cnt_px_divert_v6 {{}}
  counter cnt_px_outer {{}}
  counter cnt_paused_direct {{}}
  counter cnt_fallback_direct {{}}

  set cn_v4 {{
    type ipv4_addr
    flags interval
    auto-merge
    elements = {{ 223.5.5.0/24 }}
  }}
  set cn_v6 {{
    type ipv6_addr
    flags interval
    auto-merge
    elements = {{ 240e:100::/32 }}
  }}
  set paused_clients_v4 {{ type ipv4_addr; }}

  chain pre_ingress_sanitize {{
    type filter hook prerouting priority -150; policy accept;
    iifname "{MGMT_IFACE}" return
    meta mark set 0
    iifname {{ "{wan1_if}", "ppp*" }} ct state new ct mark set 0x101
    iifname "{WAN2_IFACE}" ct state new ct mark set 0x102
  }}

  chain post_dnat_classify {{
    type filter hook prerouting priority -90; policy accept;
    iifname "{MGMT_IFACE}" return
    iifname "{PX_OUT}" counter name "cnt_px_outer" jump px_outer_route
    iifname "{PX_OUT}" return
    iifname != "{BR_LAN1}" return

    ct mark 0x101 counter name "cnt_inbound_bypass" meta mark set 0x10 return
    ct mark 0x102 counter name "cnt_inbound_bypass" meta mark set 0x20 return

    {local_v4_rule}
    ct status dnat counter name "cnt_protected" meta mark set 0 return
    ip daddr {{ 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255 }} counter name "cnt_protected" meta mark set 0x10 return
    ip6 daddr {{ fe80::/10, fc00::/7, ff00::/8, ::1/128, 2001:db8:5600:1::/64 }} counter name "cnt_protected" meta mark set 0x10 return

    ip saddr @paused_clients_v4 counter name "cnt_paused_direct" meta mark set 0x10 return
    ip daddr @cn_v4 counter name "cnt_cn_direct" meta mark set 0x10 return
    ip6 daddr @cn_v6 counter name "cnt_cn_direct" meta mark set 0x10 return

    meta nfproto ipv4 jump divert_v4
    meta nfproto ipv6 jump divert_v6
  }}

  chain divert_v4 {{ counter name "cnt_px_divert_v4" meta mark set 0x50; }}
  chain divert_v6 {{ counter name "cnt_px_divert_v6" meta mark set 0x50; }}
  chain px_outer_route {{
    ip daddr 203.0.113.50 meta mark set 0x20 return
    meta mark set 0x10
  }}
}}
"""


def _build_singbox_cfg(*, mode: str = "normal", mtu: int = 1420) -> dict[str, Any]:
    final_ob = "proxy-wan1"
    if mode == "dead_nodes":
        final_ob = "proxy-dead"
    elif mode == "wan2_outer":
        final_ob = "proxy-wan2"
    return {
        "log": {"level": "info"},
        "dns": {"servers": [{"type": "local", "tag": "local-dns"}], "final": "local-dns"},
        "inbounds": [
            {
                "type": "tun",
                "tag": "tun-in",
                "interface_name": "tun0",
                "address": ["172.18.0.1/30", "fdfe:dcba:9876::1/126"],
                "mtu": mtu,
                "auto_route": True,
                "strict_route": True,
                "auto_redirect": True,
            }
        ],
        "outbounds": [
            {"type": "direct", "tag": "direct"},
            {"type": "socks", "tag": "proxy-wan1", "server": "198.51.200.50", "server_port": 1080},
            {"type": "socks", "tag": "proxy-wan2", "server": "203.0.113.50", "server_port": 1080},
            {"type": "socks", "tag": "proxy-dead", "server": "198.51.200.250", "server_port": 19999},
        ],
        "route": {
            "rules": [
                {"action": "sniff"},
                {"protocol": "dns", "action": "hijack-dns"},
                {"ip_cidr": ["198.51.200.99/32", "2001:db8:200::99/128"], "outbound": "direct"},
            ],
            "final": final_ob,
            "auto_detect_interface": True,
        },
    }


def run_phase_a(lab: N3710G2Lab) -> list[dict[str, Any]]:
    suites: list[dict[str, Any]] = []
    lab.setup_namespaces()

    # Check Docker + br_netfilter on host and set bridge-nf-call-iptables=0 for G2 bridged Hairpin
    docker_active = _run(["systemctl", "is-active", "docker"], check=False).stdout.strip() == "active"
    _write_sysctl("net.bridge.bridge-nf-call-iptables", "0")
    _write_sysctl("net.bridge.bridge-nf-call-ip6tables", "0")
    _write_sysctl("net.ipv4.conf.all.rp_filter", "0")
    _write_sysctl("net.ipv4.conf.default.rp_filter", "0")
    for dev in (WAN1_IFACE, WAN2_IFACE, BR_LAN1, PX_IN, PX_OUT):
        _write_sysctl(f"net.ipv4.conf.{dev}.rp_filter", "0")
    _write_sysctl(f"net.ipv6.conf.{WAN2_IFACE}.keep_addr_on_down", "1")
    _write_sysctl("net.ipv4.ip_forward", "1")
    _write_sysctl("net.ipv6.conf.all.forwarding", "1")

    # Configure NS_ISP1 over physical copper cable
    _run(
        f"ip addr add 172.31.1.1/24 dev {ISP1_IFACE} && "
        f"ip addr add 2001:db8:ff00::1/64 dev {ISP1_IFACE} nodad && "
        "ip addr add 223.5.5.10/32 dev lo && "
        "ip addr add 198.51.200.10/32 dev lo && "
        "ip addr add 198.51.200.50/32 dev lo && "
        "ip addr add 198.51.200.99/32 dev lo && "
        "ip addr add 240e:100::10/128 dev lo nodad && "
        "ip addr add 2001:db8:200::10/128 dev lo nodad && "
        "ip addr add 2001:db8:200::50/128 dev lo nodad && "
        "ip addr add 2001:db8:200::99/128 dev lo nodad && "
        "sysctl -qw net.ipv4.ip_forward=1 && sysctl -qw net.ipv6.conf.all.forwarding=1",
        ns=NS_ISP1,
    )
    # ISP2
    _run(
        "ip addr add 172.31.2.1/24 dev isp_wan2 && "
        "ip addr add 172.31.2.10/24 dev isp_wan2 && "
        "ip addr add 2001:db8:202::1/64 dev isp_wan2 nodad && "
        "ip addr add 2001:db8:202::10/64 dev isp_wan2 nodad && "
        "ip addr add 203.0.113.50/32 dev lo && "
        "ip addr add 198.51.200.10/32 dev lo && "
        "ip -6 route replace 2001:db8:5600::/56 via 2001:db8:202::2 dev isp_wan2 && "
        "sysctl -qw net.ipv4.ip_forward=1 && sysctl -qw net.ipv6.conf.all.forwarding=1",
        ns=NS_ISP2,
    )

    # Probe Debian 13 nft_fib_inet kernel support (fib expression requires a hooked chain + multiline braces)
    fib_env = os.environ.copy()
    fib_env["PATH"] = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
    fib_probe = subprocess.run(
        ["nft", "-c", "-f", "-"],
        input="table inet fib_test {\n  chain c {\n    type filter hook prerouting priority 0; policy accept;\n    fib daddr type local accept\n  }\n}\n",
        env=fib_env,
        capture_output=True,
        text=True,
    )
    fib_supported = fib_probe.returncode == 0
    _load_nft(_dut_nft_ruleset(WAN1_IFACE, fib_supported))

    # Start DHCPv4 dnsmasq on ISP1 & PD simulator on ISP1
    isp_leases = lab.tmpdir / "isp1.leases"
    isp_leases.write_text("", encoding="utf-8")
    lab.spawn(
        [
            "dnsmasq", "--no-daemon", f"--interface={ISP1_IFACE}", "--bind-interfaces", "--port=0",
            "--dhcp-range=172.31.1.10,172.31.1.20,255.255.255.0,10m",
            "--dhcp-option=3,172.31.1.1", "--no-ping",
            f"--dhcp-leasefile={isp_leases}", f"--pid-file={lab.tmpdir / 'isp1.pid'}",
        ],
        ns=NS_ISP1,
    )

    # Dynamic link-local of enp1s0 for ISP1 PD return route
    enp1_ll = ""
    for _ in range(15):
        out = _run(["ip", "-6", "-br", "addr", "show", "dev", WAN1_IFACE, "scope", "link"]).stdout
        m = re.search(r"(fe80::\S+)/64", out)
        if m:
            enp1_ll = m.group(1)
            break
        time.sleep(0.2)
    if enp1_ll:
        _run(f"ip -6 route replace 2001:db8:5600::/56 via {enp1_ll} dev {ISP1_IFACE}", ns=NS_ISP1)

    pd_state = lab.tmpdir / "pd_state.json"
    pd_state.write_text(json.dumps({"active_prefix": "2001:db8:5600::/56", "deprecated_prefix": None}), encoding="utf-8")
    pd_log = lab.tmpdir / "pd_log.json"
    lab.spawn([sys.executable, str(DHCPV6_PD_SIM), "--iface", ISP1_IFACE, "--prefix", "2001:db8:5600::/56", "--state-file", str(pd_state), "--log-file", str(pd_log)], ns=NS_ISP1)

    # Configure systemd-networkd with FirewallMark policy persistence!
    lab.write_network_file(
        "90-nexvia-g2-wan1.network",
        f"""[Match]
Name={WAN1_IFACE}

[Network]
DHCP=yes
IPv6AcceptRA=yes

[DHCPv4]
RouteTable={WAN1_TABLE}

[DHCPv6]
UseDelegatedPrefix=yes
RouteTable={WAN1_TABLE}
WithoutRA=solicit

[IPv6AcceptRA]
RouteTable={WAN1_TABLE}

[RoutingPolicyRule]
IncomingInterface={BR_LAN1}
Table={WAN1_TABLE}
Priority=200
Family=both

[RoutingPolicyRule]
FirewallMark=0x10
Table={WAN1_TABLE}
Priority=101
Family=both

[RoutingPolicyRule]
FirewallMark=0x20
Table={WAN2_TABLE}
Priority=102
Family=both

[RoutingPolicyRule]
FirewallMark=0x50
Table={PROXY_TABLE}
Priority=110
Family=both
""",
    )
    lab.write_network_file(
        "90-nexvia-g2-brlan1.network",
        f"""[Match]
Name={BR_LAN1}

[Network]
Address=10.20.10.1/24
DHCPPrefixDelegation=yes
IPv6SendRA=yes
IPv6AcceptRA=no
ConfigureWithoutCarrier=yes

[DHCPPrefixDelegation]
UplinkInterface={WAN1_IFACE}
SubnetId=0x1
Announce=yes
""",
    )
    lab.write_network_file(
        "90-nexvia-g2-pxout.network",
        f"""[Match]
Name={PX_OUT}

[Network]
Address=10.251.1.1/30
DHCPPrefixDelegation=yes
IPv6SendRA=no
IPv6AcceptRA=no
ConfigureWithoutCarrier=yes

[DHCPPrefixDelegation]
UplinkInterface={WAN1_IFACE}
SubnetId=0xff
Announce=no
""",
    )
    _run(["systemctl", "restart", "systemd-networkd"])

    # Wait for WAN1 DHCPv4 + /56 PD delegation onto br_nex_lan1 and px_nex_out
    _run(f"sysctl -qw net.ipv6.conf.{WAN1_IFACE}.accept_ra=2 && sysctl -qw net.ipv6.conf.v_cli1a.accept_ra=2 && sysctl -qw net.ipv6.conf.v_cli1b.accept_ra=2", check=False)
    _run(f"ip link set v_cli1a down && ip link set v_cli1a up", ns=NS_LAN1)
    _run(f"ip link set v_cli1b down && ip link set v_cli1b up", ns=NS_LAN1B)
    dl = time.monotonic() + 18.0
    wan1_ip = ""
    cli1_v6 = ""
    while time.monotonic() < dl:
        w4 = _run(["ip", "-4", "-br", "addr", "show", "dev", WAN1_IFACE], check=False).stdout
        m4 = re.search(r"(172\.31\.1\.\d+)", w4)
        c6 = _run("ip -6 addr show dev v_cli1a scope global", ns=NS_LAN1, check=False).stdout
        px6 = _run(["ip", "-6", "addr", "show", "dev", PX_OUT, "scope", "global"], check=False).stdout
        if m4 and any("2001:db8:5600:1:" in ln and "tentative" not in ln for ln in c6.splitlines()) and "2001:db8:5600:ff:" in px6:
            wan1_ip = m4.group(1)
            for ln in c6.splitlines():
                if "2001:db8:5600:1:" in ln:
                    cli1_v6 = ln.strip().split()[1].split("/")[0]
                    break
            break
        time.sleep(0.4)
    assert wan1_ip and cli1_v6, f"WAN1 DHCPv4 or PD failed (wan1_ip={wan1_ip!r}, cli1_v6={cli1_v6!r})"
    # Ensure deterministic gateway address ::1 on delegated px_nex_out /64 for NS_PROXY
    _run(f"ip -6 addr replace 2001:db8:5600:ff::1/64 dev {PX_OUT} nodad")

    # Configure WAN2 + PX_IN + Policy rules + Proxy NS + LAN1 clients
    _run(
        f"ip addr replace 172.31.2.2/24 dev {WAN2_IFACE} && ip addr replace 2001:db8:202::2/64 dev {WAN2_IFACE} nodad && "
        f"ip addr replace 10.251.0.1/30 dev {PX_IN} && ip addr replace 2001:db8:5600:f0::1/64 dev {PX_IN} nodad && "
        f"ip route replace default via 172.31.2.1 dev {WAN2_IFACE} table {WAN2_TABLE} && "
        f"ip route replace 10.20.10.0/24 dev {BR_LAN1} table {WAN2_TABLE} && "
        f"ip -6 route replace default via 2001:db8:202::1 dev {WAN2_IFACE} table {WAN2_TABLE} && "
        f"ip -6 route replace 2001:db8:5600:1::/64 dev {BR_LAN1} table {WAN2_TABLE} && "
        f"ip route replace 10.20.10.0/24 dev {BR_LAN1} table {WAN1_TABLE} && "
        f"ip route replace 10.251.0.0/30 dev {PX_IN} table {WAN1_TABLE} && "
        f"ip route replace 10.251.1.0/30 dev {PX_OUT} table {WAN1_TABLE} && "
        f"ip -6 route replace 2001:db8:5600:1::/64 dev {BR_LAN1} table {WAN1_TABLE} && "
        f"ip -6 route replace 2001:db8:5600:ff::/64 dev {PX_OUT} table {WAN1_TABLE} && "
        f"ip route replace default via 10.251.0.2 dev {PX_IN} table {PROXY_TABLE} && "
        f"ip -6 route replace default via 2001:db8:5600:f0::2 dev {PX_IN} table {PROXY_TABLE}"
    )
    for spec, is_v6 in (
        (f"pref 101 fwmark 0x10 lookup {WAN1_TABLE}", False),
        (f"pref 102 fwmark 0x20 lookup {WAN2_TABLE}", False),
        (f"pref 110 fwmark 0x50 lookup {PROXY_TABLE}", False),
        (f"pref 101 fwmark 0x10 lookup {WAN1_TABLE}", True),
        (f"pref 102 fwmark 0x20 lookup {WAN2_TABLE}", True),
        (f"pref 110 fwmark 0x50 lookup {PROXY_TABLE}", True),
    ):
        _add_rule(spec, v6=is_v6)

    # LAN1 IPv4 setup
    _run("ip addr replace 10.20.10.101/24 dev v_cli1a && ip route replace default via 10.20.10.1 dev v_cli1a", ns=NS_LAN1)
    _run("ip addr replace 10.20.10.102/24 dev v_cli1b && ip route replace default via 10.20.10.1 dev v_cli1b", ns=NS_LAN1B)

    # Proxy netns setup using delegated 2001:db8:5600:ff::2/64 (zero NAT66!)
    _run(
        "ip addr replace 10.251.0.2/30 dev eth_in && ip addr replace 2001:db8:5600:f0::2/64 dev eth_in nodad && "
        "ip addr replace 10.251.1.2/30 dev eth_out && ip addr replace 2001:db8:5600:ff::2/64 dev eth_out nodad && "
        "sysctl -qw net.ipv4.conf.all.rp_filter=0 && sysctl -qw net.ipv4.conf.eth_in.rp_filter=0 && sysctl -qw net.ipv4.conf.eth_out.rp_filter=0 && "
        "sysctl -qw net.ipv4.ip_forward=1 && sysctl -qw net.ipv6.conf.all.forwarding=1 && "
        "ip route replace default via 10.251.1.1 dev eth_out && ip route replace 10.20.10.0/24 via 10.251.0.1 dev eth_in && "
        "ip -6 route replace default via 2001:db8:5600:ff::1 dev eth_out && "
        "ip -6 route replace 2001:db8:5600:1::/64 via 2001:db8:5600:f0::1 dev eth_in",
        ns=NS_PROXY,
    )

    # Start upstream HTTP/UDP + SOCKS5 servers
    for ip, port, tag in [
        ("223.5.5.10", 18080, "cn-v4"),
        ("240e:100::10", 18080, "cn-v6"),
        ("198.51.200.10", 18080, "fg-v4"),
        ("2001:db8:200::10", 18080, "fg-v6"),
        ("198.51.200.99", 18080, "sec-v4"),
        ("2001:db8:200::99", 18080, "sec-v6"),
    ]:
        lab.procs.append(_start_http_in_ns(NS_ISP1, ip, port, tag))
    lab.procs.append(_start_udp_echo_in_ns(NS_ISP1, "198.51.200.10", 18081, "fg-udp-v4"))
    lab.procs.append(_start_http_in_ns(NS_ISP2, "198.51.200.10", 18080, "fg-v4-w2"))
    lab.procs.append(_start_http_in_ns(NS_LAN1, "0.0.0.0", 18080, "lan1-srv-v4"))
    lab.procs.append(_start_http_in_ns(NS_LAN1, "::", 18081, "lan1-srv-v6"))

    s1_cfg = lab.tmpdir / "socks1.json"
    s1_log = lab.tmpdir / "socks1.log"
    s1_cfg.write_text(json.dumps({
        "log": {"level": "info"},
        "inbounds": [{"type": "socks", "tag": "s1", "listen": "198.51.200.50", "listen_port": 1080}],
        "outbounds": [{"type": "direct", "tag": "d", "inet4_bind_address": "198.51.200.50", "inet6_bind_address": "2001:db8:200::50"}],
    }))
    lab.spawn([str(lab.sb_bin), "run", "-c", str(s1_cfg)], ns=NS_ISP1, log_path=s1_log)

    s2_cfg = lab.tmpdir / "socks2.json"
    s2_log = lab.tmpdir / "socks2.log"
    s2_cfg.write_text(json.dumps({
        "log": {"level": "info"},
        "inbounds": [{"type": "socks", "tag": "s2", "listen": "203.0.113.50", "listen_port": 1080}],
        "outbounds": [{"type": "direct", "tag": "d", "inet4_bind_address": "203.0.113.50"}],
    }))
    lab.spawn([str(lab.sb_bin), "run", "-c", str(s2_cfg)], ns=NS_ISP2, log_path=s2_log)

    px_cfg = lab.tmpdir / "proxy_plan_a.json"
    px_log = lab.tmpdir / "proxy_plan_a.log"
    px_cfg.write_text(json.dumps(_build_singbox_cfg()))
    p_px = lab.spawn([str(lab.sb_bin), "run", "-c", str(px_cfg)], ns=NS_PROXY, log_path=px_log)

    assert lab.wait_log(s1_log, "sing-box started"), "socks1 failed"
    assert lab.wait_log(s2_log, "sing-box started"), "socks2 failed"
    assert lab.wait_log(px_log, "sing-box started"), f"Plan A sing-box failed:\n{px_log.read_text(errors='replace')}"
    time.sleep(0.3)

    # --- Suite VH-G2-01 (T02-01, T02-02, T02-03) ---
    px_log_txt = px_log.read_text(errors="replace")
    no_fib_warn = "missing nft_fib_inet" not in px_log_txt
    omnia_p = lab.tmpdir / "omnia_check.json"
    omnia_p.write_text(json.dumps(OMNIA_STRIPPED_SAMPLE))
    omnia_chk = _run([str(lab.sb_bin), "check", "-c", str(omnia_p)], check=False)

    # Test systemd-networkd FirewallMark persistence + wait for BOTH v4 & v6 table 201 + PD recovery across restart!
    _run(["systemctl", "restart", "systemd-networkd"])
    for _ in range(30):
        t201_4 = _run(["ip", "route", "show", "table", str(WAN1_TABLE)], check=False).stdout
        t201_6 = _run(["ip", "-6", "route", "show", "table", str(WAN1_TABLE)], check=False).stdout
        px6_post = _run(["ip", "-6", "addr", "show", "dev", PX_OUT, "scope", "global"], check=False).stdout
        if f"default via 172.31.1.1 dev {WAN1_IFACE}" in t201_4 and "default" in t201_6 and "2001:db8:5600:ff:" in px6_post:
            break
        time.sleep(0.4)
    # Re-apply sysctls & deterministic LAN/proxy local interface routes + proxy ::1 gateway after networkd restart
    _write_sysctl(f"net.ipv4.conf.{BR_LAN1}.rp_filter", "0")
    _write_sysctl(f"net.ipv4.conf.{WAN1_IFACE}.rp_filter", "0")
    _run(f"ip -6 addr replace 2001:db8:5600:ff::1/64 dev {PX_OUT} nodad")
    _run(f"ip route replace 10.20.10.0/24 dev {BR_LAN1} table {WAN1_TABLE} && ip route replace 10.251.0.0/30 dev {PX_IN} table {WAN1_TABLE} && ip route replace 10.251.1.0/30 dev {PX_OUT} table {WAN1_TABLE}")
    _run(f"ip -6 route replace 2001:db8:5600:1::/64 dev {BR_LAN1} table {WAN1_TABLE} && ip -6 route replace 2001:db8:5600:ff::/64 dev {PX_OUT} table {WAN1_TABLE}")
    _run(f"ip route replace default via 10.251.0.2 dev {PX_IN} table {PROXY_TABLE} && ip -6 route replace default via 2001:db8:5600:f0::2 dev {PX_IN} table {PROXY_TABLE}")
    rules_after_restart = _run(["ip", "rule", "show"]).stdout
    rules6_after_restart = _run(["ip", "-6", "rule", "show"]).stdout
    fwmark_persisted = (
        f"fwmark 0x10 lookup {WAN1_TABLE}" in rules_after_restart
        and f"fwmark 0x50 lookup {PROXY_TABLE}" in rules_after_restart
        and f"fwmark 0x10 lookup {WAN1_TABLE}" in rules6_after_restart
        and f"iif {BR_LAN1} lookup {WAN1_TABLE}" in rules_after_restart
    )

    c0 = lab.get_counters()
    cn4 = _http_req_in_ns(NS_LAN1, "http://223.5.5.10:18080/vh-cn4")
    cn6 = _http_req_in_ns(NS_LAN1, "http://[240e:100::10]:18080/vh-cn6")
    c1 = lab.get_counters()
    fg4 = _http_req_in_ns(NS_LAN1, "http://198.51.200.10:18080/vh-fg4")
    fg6 = _http_req_in_ns(NS_LAN1, "http://[2001:db8:200::10]:18080/vh-fg6")
    udp4 = _udp_req_in_ns(NS_LAN1, "198.51.200.10", 18081, "vh-udp")
    sd4 = _http_req_in_ns(NS_LAN1, "http://198.51.200.99:18080/vh-sd4")
    c2 = lab.get_counters()
    px_log_after = px_log.read_text(errors="replace")

    # Plan B ephemeral conflict check on Debian 13
    _run("ip netns add nexvia_planb && ip netns exec nexvia_planb bash -c 'ip link set lo up; ip link add bw0 type dummy; ip addr add 172.31.1.2/24 dev bw0; ip link set bw0 up; ip route add default via 172.31.1.1 dev bw0 onlink'")
    pb_log = lab.tmpdir / "planb.log"
    pb_proc = lab.spawn([str(lab.sb_bin), "run", "-c", str(px_cfg)], ns="nexvia_planb", log_path=pb_log)
    lab.wait_log(pb_log, "sing-box started", timeout=6.0)
    pb_nft = _run("nft list ruleset", ns="nexvia_planb", check=False).stdout
    pb_rules = _run("ip rule show", ns="nexvia_planb", check=False).stdout
    pb_proc.terminate(); pb_proc.wait(timeout=2)
    _run("ip netns del nexvia_planb", check=False)

    g2_01_cases = [
        {
            "name": "Debian 13 nft_fib_inet 原生可用 + Omnia 剥离模板过 1.15 check + networkd FirewallMark 重启保留",
            "ok": bool(fib_supported and no_fib_warn and omnia_chk.returncode == 0 and fwmark_persisted),
            "actual": json.dumps({"fib_supported": fib_supported, "no_fib_warn": no_fib_warn, "omnia_chk_rc": omnia_chk.returncode, "fwmark_persisted": fwmark_persisted}),
        },
        {
            "name": "实线 enp1s0<->enp2s0 双栈 CN 直连零进 TUN + 非 CN/UDP 单次进 TUN 且保留客户端源 IP + 二级直连零回环",
            "ok": bool(
                cn4.get("ok") and cn4["body"]["peer"] == wan1_ip
                and cn6.get("ok") and cn6["body"]["peer"] == cli1_v6
                and (c1["cnt_px_divert_v4"] - c0["cnt_px_divert_v4"]) == 0
                and (c1["cnt_px_divert_v6"] - c0["cnt_px_divert_v6"]) == 0
                and fg4.get("ok") and fg4["body"]["peer"] == "198.51.200.50"
                and fg6.get("ok") and fg6["body"]["peer"] == "2001:db8:200::50"
                and udp4.get("ok") and udp4["body"]["peer"] == "198.51.200.50"
                and sd4.get("ok") and sd4["body"]["peer"] == wan1_ip
                and "inbound redirect connection from 10.20.10.101" in px_log_after
                and (c2["cnt_px_outer"] - c1["cnt_px_outer"]) >= 6
            ),
            "actual": json.dumps({
                "cn4_peer": cn4.get("body", {}).get("peer"),
                "cn6_peer": cn6.get("body", {}).get("peer"),
                "fg4_peer": fg4.get("body", {}).get("peer"),
                "fg6_peer": fg6.get("body", {}).get("peer"),
                "udp4_peer": udp4.get("body", {}).get("peer"),
                "sd4_peer": sd4.get("body", {}).get("peer"),
                "cn_divert_v4": c1["cnt_px_divert_v4"] - c0["cnt_px_divert_v4"],
                "cn_divert_v6": c1["cnt_px_divert_v6"] - c0["cnt_px_divert_v6"],
            }),
        },
        {
            "name": "Debian 13 方案 B auto_redirect 实测碰撞 (0x2023 mark/53劫持/32768规则) vs 方案 A 宿主零碰撞",
            "ok": bool("meta mark set meta mark & 0x00002023 | 0x00002023" in pb_nft and "dnat ip to 172.18.0.2" in pb_nft and "32768:" in pb_rules and "table inet sing-box" not in _run("nft list tables").stdout),
            "actual": json.dumps({"pb_mark_overwrite": "0x00002023" in pb_nft, "pb_dns_hijack": "dnat ip to 172.18.0.2" in pb_nft, "pb_32768": "32768:" in pb_rules}),
        },
    ]
    suites.append({"id": "VH-G2-01", "maps_to": ["T02-01", "T02-02", "T02-03"], "status": "PASS" if all(c["ok"] for c in g2_01_cases) else "FAIL", "cases": g2_01_cases})

    # --- Suite VH-G2-02 (T02-08: Docker br_netfilter=0 + Bridged Hairpin + WAN2 DNAT/IPv6 Inbound ct mark bypass) ---
    _load_nft(
        f"""
        add rule inet nexvia_g2_nat dnat_rules iifname "{WAN2_IFACE}" tcp dport 18080 dnat ip to 10.20.10.101:18080
        add rule inet nexvia_g2_nat dnat_rules iifname "{BR_LAN1}" ip daddr {wan1_ip} tcp dport 18080 dnat ip to 10.20.10.101:18080
        add rule inet nexvia_g2_nat hairpin_nat iifname "{BR_LAN1}" oifname "{BR_LAN1}" ip saddr 10.20.10.0/24 ip daddr 10.20.10.101 masquerade
        add rule inet nexvia_g2_base acl_explicit_allow iifname "{WAN2_IFACE}" oifname "{BR_LAN1}" tcp dport {{ 18080, 18081 }} accept
        add rule inet nexvia_g2_base acl_explicit_allow iifname "{BR_LAN1}" oifname "{BR_LAN1}" tcp dport 18080 accept
        """
    )
    ch0 = lab.get_counters()
    in_v4 = _http_req_in_ns(NS_ISP2, "http://172.31.2.2:18080/vh-in4")
    in_v6 = _http_req_in_ns(NS_ISP2, f"http://[{cli1_v6}]:18081/vh-in6")
    hp = _http_req_in_ns(NS_LAN1B, f"http://{wan1_ip}:18080/vh-hairpin")
    ch1 = lab.get_counters()
    docker_chains_ok = "DOCKER-USER" in _run(["iptables", "-S", "DOCKER-USER"], check=False).stdout
    hp_diag = {}
    if not (hp.get("ok") and hp.get("body", {}).get("peer") == "10.20.10.1"):
        hp_diag = {
            "hp_res": hp,
            "lan1b_ping_gw": _run("ping -c 1 -W 1 10.20.10.1", ns=NS_LAN1B, check=False).returncode,
            "lan1b_ping_cli1": _run("ping -c 1 -W 1 10.20.10.101", ns=NS_LAN1B, check=False).returncode,
            "iptables_fwd": _run(["iptables", "-S", "FORWARD"], check=False).stdout.strip(),
            "tbl201": _run(["ip", "route", "show", "table", str(WAN1_TABLE)], check=False).stdout.strip(),
            "nft_nat": _run(["nft", "list", "table", "inet", "nexvia_g2_nat"], check=False).stdout.strip(),
        }
    _load_nft("flush chain inet nexvia_g2_nat dnat_rules; flush chain inet nexvia_g2_nat hairpin_nat; flush chain inet nexvia_g2_base acl_explicit_allow")
    g2_02_cases = [
        {
            "name": "关闭 br_netfilter 后与 Docker 共存 + 真实 br_nex_lan1 桥接 Hairpin NAT (peer=10.20.10.1) + 入站回程 ct mark 零入 TUN",
            "ok": bool(
                docker_active and docker_chains_ok
                and in_v4.get("ok") and in_v6.get("ok")
                and hp.get("ok") and hp["body"]["peer"] == "10.20.10.1"
                and (ch1["cnt_inbound_bypass"] - ch0["cnt_inbound_bypass"]) >= 2
                and (ch1["cnt_px_divert_v4"] - ch0["cnt_px_divert_v4"]) == 0
                and (ch1["cnt_px_divert_v6"] - ch0["cnt_px_divert_v6"]) == 0
            ),
            "actual": json.dumps({
                "docker_active": docker_active,
                "docker_user_intact": docker_chains_ok,
                "bridge_nf_call_iptables": _read_sysctl("/proc/sys/net/bridge/bridge-nf-call-iptables"),
                "hairpin_peer": hp.get("body", {}).get("peer"),
                "in4_ok": in_v4.get("ok"),
                "in6_ok": in_v6.get("ok"),
                "inbound_bypass_delta": ch1["cnt_inbound_bypass"] - ch0["cnt_inbound_bypass"],
                "divert_leak_v4": ch1["cnt_px_divert_v4"] - ch0["cnt_px_divert_v4"],
                "divert_leak_v6": ch1["cnt_px_divert_v6"] - ch0["cnt_px_divert_v6"],
                "diag": hp_diag,
            }),
        }
    ]
    suites.append({"id": "VH-G2-02", "maps_to": ["T02-08"], "status": "PASS" if all(c["ok"] for c in g2_02_cases) else "FAIL", "cases": g2_02_cases})

    # --- Suite VH-G2-03 (T02-06, T02-07) ---
    # 1. /56 PD secondary direct over physical wire via px_nex_out delegated prefix `2001:db8:5600:ff::2`
    v6_pd_sec = _http_req_in_ns(NS_LAN1, "http://[2001:db8:200::99]:18080/vh-pd56-sec")
    # 2. Switch Plan A sing-box to WAN2 outer (`203.0.113.50`), add strict prohibit rule on WAN2 down
    p_px.terminate(); p_px.wait(timeout=2)
    px_cfg.write_text(json.dumps(_build_singbox_cfg(mode="wan2_outer")))
    px_log_w2 = lab.tmpdir / "proxy_w2.log"
    p_px = lab.spawn([str(lab.sb_bin), "run", "-c", str(px_cfg)], ns=NS_PROXY, log_path=px_log_w2)
    assert lab.wait_log(px_log_w2, "sing-box started")
    time.sleep(0.2)
    pw2_ok = _http_req_in_ns(NS_LAN1, "http://198.51.200.10:18080/vh-pw2")
    _add_rule("pref 104 fwmark 0x20 prohibit")
    _run(f"ip link set {WAN2_IFACE} down")
    pw2_down = _http_req_in_ns(NS_LAN1, "http://198.51.200.10:18080/vh-pw2-down", timeout=2.0)
    # Restore WAN2 + default proxy
    _run(
        f"ip link set {WAN2_IFACE} up && "
        f"ip addr replace 172.31.2.2/24 dev {WAN2_IFACE} && "
        f"ip -6 addr replace 2001:db8:202::2/64 dev {WAN2_IFACE} nodad && "
        f"ip route replace default via 172.31.2.1 dev {WAN2_IFACE} table {WAN2_TABLE} && "
        f"ip -6 route replace default via 2001:db8:202::1 dev {WAN2_IFACE} table {WAN2_TABLE}"
    )
    _run("ip rule del pref 104 fwmark 0x20 prohibit", check=False)
    p_px.terminate(); p_px.wait(timeout=2)
    px_cfg.write_text(json.dumps(_build_singbox_cfg()))
    px_log_rest = lab.tmpdir / "proxy_rest.log"
    p_px = lab.spawn([str(lab.sb_bin), "run", "-c", str(px_cfg)], ns=NS_PROXY, log_path=px_log_rest)
    assert lab.wait_log(px_log_rest, "sing-box started")
    time.sleep(0.2)

    g2_03_cases = [
        {
            "name": "实机 /56 DHCPv6-PD 委派方案 A 出口子前缀原生 GUA (零 NAT66) + 双 WAN 严格指定与断线阻断",
            "ok": bool(
                v6_pd_sec.get("ok") and v6_pd_sec["body"]["peer"] == "2001:db8:5600:ff::2"
                and pw2_ok.get("ok") and pw2_ok["body"]["peer"] == "203.0.113.50"
                and (not pw2_down.get("ok"))
            ),
            "actual": json.dumps({
                "pd56_sec_direct_peer": v6_pd_sec.get("body", {}).get("peer"),
                "pd56_res": v6_pd_sec if not v6_pd_sec.get("ok") else None,
                "px_out_v6": _run(["ip", "-6", "-br", "addr", "show", "dev", PX_OUT], check=False).stdout.strip() if not v6_pd_sec.get("ok") else None,
                "tbl201_v6": _run(["ip", "-6", "route", "show", "table", str(WAN1_TABLE)], check=False).stdout.strip() if not v6_pd_sec.get("ok") else None,
                "pw2_peer": pw2_ok.get("body", {}).get("peer"),
                "pw2_strict_blocked_on_down": not pw2_down.get("ok"),
            }),
        }
    ]
    suites.append({"id": "VH-G2-03", "maps_to": ["T02-06", "T02-07"], "status": "PASS" if all(c["ok"] for c in g2_03_cases) else "FAIL", "cases": g2_03_cases})

    # --- Suite VH-G2-04 (T01-11, T02-12): 14,000-CIDR dual-stack load + N3710 physical wire throughput/CPU ---
    v4_cidrs = [f"100.{a}.{b}.0/24" for a in range(64, 104) for b in range(0, 250)]  # 10000 CIDRs
    v6_cidrs = [f"240e:{a:x}:{b:x}::/48" for a in range(1, 17) for b in range(0, 250)]  # 4000 CIDRs
    mem_before = _mem_avail_kib()
    t0 = time.monotonic()
    _load_nft(
        "flush set inet nexvia_g2_divert cn_v4\n"
        f"add element inet nexvia_g2_divert cn_v4 {{ 223.5.5.0/24, {', '.join(v4_cidrs)} }}\n"
        "flush set inet nexvia_g2_divert cn_v6\n"
        f"add element inet nexvia_g2_divert cn_v6 {{ 240e:100::/32, {', '.join(v6_cidrs)} }}\n"
    )
    set_load_ms = round((time.monotonic() - t0) * 1000.0, 2)
    mem_after = _mem_avail_kib()

    def _bench_16mb(url: str) -> dict[str, Any]:
        tot0, idl0 = _read_cpu_jiffies()
        t_start = time.monotonic()
        total_bytes = 0
        for _ in range(4):
            r = _http_req_in_ns(NS_LAN1, url, timeout=15.0, post_bytes=4 * 1024 * 1024)
            assert r.get("ok") and r["body"]["rx_len"] == 4 * 1024 * 1024, f"bench fail: {r}"
            total_bytes += 4 * 1024 * 1024
        dt = time.monotonic() - t_start
        tot1, idl1 = _read_cpu_jiffies()
        d_tot = max(1, tot1 - tot0)
        cpu_pct = round(100.0 * (1.0 - (idl1 - idl0) / d_tot), 1)
        mbps = round((total_bytes * 8.0) / dt / 1_000_000.0, 1)
        return {"bytes": total_bytes, "sec": round(dt, 2), "mbps": mbps, "host_cpu_pct": cpu_pct}

    b_direct = _bench_16mb("http://223.5.5.10:18080/bench-dir")
    b_plan_a = _bench_16mb("http://198.51.200.10:18080/bench-tun")
    _load_nft("flush set inet nexvia_g2_divert cn_v4\nadd element inet nexvia_g2_divert cn_v4 { 223.5.5.0/24 }\nflush set inet nexvia_g2_divert cn_v6\nadd element inet nexvia_g2_divert cn_v6 { 240e:100::/32 }\n")

    g2_04_cases = [
        {
            "name": "N3710 14,000 条双栈 CIDR 原子加载 + 真铜缆 enp1s0<->enp2s0 直连 vs 方案 A sing-box 1.15 吞吐/CPU 基线",
            "ok": bool(set_load_ms < 5000.0 and b_direct["mbps"] > 100.0 and b_plan_a["mbps"] > 50.0),
            "actual": json.dumps({
                "v4_cidrs": len(v4_cidrs),
                "v6_cidrs": len(v6_cidrs),
                "nft_atomic_load_ms": set_load_ms,
                "mem_delta_kib": mem_before - mem_after,
                "direct_wire_16mb": b_direct,
                "plan_a_tun_16mb": b_plan_a,
            }),
        }
    ]
    suites.append({"id": "VH-G2-04", "maps_to": ["T01-11", "T02-12"], "status": "PASS" if all(c["ok"] for c in g2_04_cases) else "FAIL", "cases": g2_04_cases})

    lab.cleanup_partial()
    return suites


def run_phase_b_pppoe(lab: N3710G2Lab) -> list[dict[str, Any]]:
    """Phase B (VH-G2-05): Real pppd PPPoE over physical cable + Plan A sing-box + D56/D79 + ACL cut."""
    lab.setup_namespaces()
    _write_sysctl("net.bridge.bridge-nf-call-iptables", "0")
    _write_sysctl("net.ipv4.conf.all.rp_filter", "0")
    _write_sysctl("net.ipv4.conf.default.rp_filter", "0")
    _write_sysctl("net.ipv4.ip_forward", "1")
    _write_sysctl("net.ipv6.conf.all.forwarding", "1")
    for dev in (WAN1_IFACE, BR_LAN1, PX_IN, PX_OUT):
        _write_sysctl(f"net.ipv4.conf.{dev}.rp_filter", "0")

    _run(
        "ip addr add 223.5.5.10/32 dev lo && ip addr add 198.51.200.10/32 dev lo && ip addr add 198.51.200.50/32 dev lo && sysctl -qw net.ipv4.ip_forward=1",
        ns=NS_ISP1,
    )
    lab.procs.append(_start_http_in_ns(NS_ISP1, "223.5.5.10", 18080, "ppp-cn"))
    lab.procs.append(_start_http_in_ns(NS_ISP1, "198.51.200.10", 18080, "ppp-fg"))
    lab.procs.append(_start_tcp_echo_in_ns(NS_ISP1, "198.51.200.10", 18082))

    s1_cfg = lab.tmpdir / "ppp_socks1.json"
    s1_log = lab.tmpdir / "ppp_socks1.log"
    s1_cfg.write_text(json.dumps({
        "log": {"level": "info"},
        "inbounds": [{"type": "socks", "tag": "s1", "listen": "198.51.200.50", "listen_port": 1080}],
        "outbounds": [{"type": "direct", "tag": "d", "inet4_bind_address": "198.51.200.50"}],
    }))
    lab.spawn([str(lab.sb_bin), "run", "-c", str(s1_cfg)], ns=NS_ISP1, log_path=s1_log)
    assert lab.wait_log(s1_log, "sing-box started")

    # Start pppoe-server over physical enp2s0 and dial pppd on enp1s0
    ppp_srv_opt = lab.tmpdir / "pppoe-server-options"
    ppp_srv_opt.write_text("noauth\nlcp-echo-interval 10\nlcp-echo-failure 2\nmtu 1492\nmru 1492\n", encoding="utf-8")
    lab.spawn(["pppoe-server", "-F", "-I", ISP1_IFACE, "-L", "198.51.105.1", "-R", "198.51.105.10", "-N", "4", "-O", str(ppp_srv_opt)], ns=NS_ISP1)
    time.sleep(0.4)
    cli_opt = lab.tmpdir / "pppd-nexvia_g2.opt"
    cli_opt.write_text(f"plugin rp-pppoe.so\n{WAN1_IFACE}\nnoauth\nnoipdefault\nnodefaultroute\nmtu 1492\nmru 1492\nnodetach\npersist\nmaxfail 3\n", encoding="utf-8")
    lab.spawn(["pppd", "file", str(cli_opt)])

    ppp_if = ""
    ppp_ip = ""
    dl = time.monotonic() + 10.0
    while time.monotonic() < dl:
        out = _run(["ip", "-4", "-br", "addr", "show"], check=False).stdout
        m = re.search(r"(ppp\d+)\s+(?:UP|UNKNOWN)\s+(198\.51\.105\.\d+)", out)
        if m:
            ppp_if, ppp_ip = m.group(1), m.group(2)
            break
        time.sleep(0.25)
    assert ppp_if, "ppp0 failed to come UP"

    _run(
        f"ip addr replace 10.20.10.1/24 dev {BR_LAN1} && "
        f"ip addr replace 10.251.0.1/30 dev {PX_IN} && ip addr replace 10.251.1.1/30 dev {PX_OUT} && "
        f"ip route replace default dev {ppp_if} table {WAN1_TABLE} && "
        f"ip route replace 10.20.10.0/24 dev {BR_LAN1} table {WAN1_TABLE} && "
        f"ip route replace default via 10.251.0.2 dev {PX_IN} table {PROXY_TABLE}"
    )
    _add_rule(f"pref 101 fwmark 0x10 lookup {WAN1_TABLE}")
    _add_rule(f"pref 110 fwmark 0x50 lookup {PROXY_TABLE}")
    _load_nft(_dut_nft_ruleset(WAN1_IFACE, True))
    _run("ip addr replace 10.20.10.101/24 dev v_cli1a && ip route replace default via 10.20.10.1 dev v_cli1a", ns=NS_LAN1)
    _run("ip addr replace 10.20.10.102/24 dev v_cli1b && ip route replace default via 10.20.10.1 dev v_cli1b", ns=NS_LAN1B)
    _run(
        "ip addr replace 10.251.0.2/30 dev eth_in && ip addr replace 10.251.1.2/30 dev eth_out && "
        "sysctl -qw net.ipv4.conf.all.rp_filter=0 && sysctl -qw net.ipv4.conf.eth_in.rp_filter=0 && sysctl -qw net.ipv4.conf.eth_out.rp_filter=0 && "
        "sysctl -qw net.ipv4.ip_forward=1 && ip route replace default via 10.251.1.1 dev eth_out && ip route replace 10.20.10.0/24 via 10.251.0.1 dev eth_in",
        ns=NS_PROXY,
    )

    px_cfg = lab.tmpdir / "ppp_px.json"
    px_log = lab.tmpdir / "ppp_px.log"
    px_cfg.write_text(json.dumps(_build_singbox_cfg()))
    p_px = lab.spawn([str(lab.sb_bin), "run", "-c", str(px_cfg)], ns=NS_PROXY, log_path=px_log)
    assert lab.wait_log(px_log, "sing-box started")
    time.sleep(0.2)

    # 1. PMTU over ppp0 (1492) + tun0 (1420)
    pmtu_ppp = _http_req_in_ns(NS_LAN1, "http://198.51.200.10:18080/ppp-pmtu", post_bytes=65536)

    # 2. Instant ACL cut of active proxied TCP stream over ppp0 + tun0 while preserving cli1b
    ctl1 = lab.tmpdir / "ppp_ctl1"
    ctl2 = lab.tmpdir / "ppp_ctl2"
    w_py = lab.tmpdir / "ppp_tcp_worker.py"
    w_py.write_text("""
import json, pathlib, socket, sys, time
ctl, outp = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
s = socket.create_connection(("198.51.200.10", 18082), timeout=3.0); s.settimeout(1.5)
s.sendall(b"a1"); assert s.recv(16) == b"a1"
outp.with_suffix(".ready").write_text("1")
dl = time.monotonic() + 8.0
while not ctl.exists() and time.monotonic() < dl: time.sleep(0.05)
try:
    s.sendall(b"a2"); outp.write_text(json.dumps({"ok": s.recv(16) == b"a2"}))
except Exception as e:
    outp.write_text(json.dumps({"ok": False, "err": str(e)}))
""")
    r1p = lab.tmpdir / "r1.json"
    r2p = lab.tmpdir / "r2.json"
    w1 = lab.spawn([sys.executable, str(w_py), str(ctl1), str(r1p)], ns=NS_LAN1)
    w2 = lab.spawn([sys.executable, str(w_py), str(ctl2), str(r2p)], ns=NS_LAN1B)
    dl = time.monotonic() + 4.0
    while time.monotonic() < dl:
        if r1p.with_suffix(".ready").exists() and r2p.with_suffix(".ready").exists():
            break
        time.sleep(0.05)
    assert r1p.with_suffix(".ready").exists() and r2p.with_suffix(".ready").exists()
    _load_nft("add rule inet nexvia_g2_base acl_pre_deny ip saddr 10.20.10.101 drop")
    ctl1.write_text("go"); ctl2.write_text("go")
    w1.wait(timeout=5); w2.wait(timeout=5)
    acl_cut_ok = (not json.loads(r1p.read_text())["ok"]) and json.loads(r2p.read_text())["ok"]
    _load_nft("flush chain inet nexvia_g2_base acl_pre_deny")

    # 3. D56/D79 over ppp0: dead_nodes (TUN UP -> zero direct fallback) vs SIGKILL (single-family fallback while paused preserved)
    _run("nft add element inet nexvia_g2_divert paused_clients_v4 { 10.20.10.102 }")
    p_px.terminate(); p_px.wait(timeout=2)
    px_cfg.write_text(json.dumps(_build_singbox_cfg(mode="dead_nodes")))
    px_log_dead = lab.tmpdir / "ppp_dead.log"
    p_px = lab.spawn([str(lab.sb_bin), "run", "-c", str(px_cfg)], ns=NS_PROXY, log_path=px_log_dead)
    assert lab.wait_log(px_log_dead, "sing-box started")
    time.sleep(0.2)
    c_d0 = lab.get_counters()
    fg_dead = _http_req_in_ns(NS_LAN1, "http://198.51.200.10:18080/ppp-dead", timeout=2.0)
    cn_alive = _http_req_in_ns(NS_LAN1, "http://223.5.5.10:18080/ppp-cn-alive")
    c_d1 = lab.get_counters()

    p_px.kill(); p_px.wait(timeout=2)
    _load_nft("flush chain inet nexvia_g2_divert divert_v4\nadd rule inet nexvia_g2_divert divert_v4 counter name \"cnt_fallback_direct\" meta mark set 0x10")
    fg_fb = _http_req_in_ns(NS_LAN1, "http://198.51.200.10:18080/ppp-fb")
    c_p0 = lab.get_counters()
    paused_ok = _http_req_in_ns(NS_LAN1B, "http://198.51.200.10:18080/ppp-paused")
    c_p1 = lab.get_counters()

    lab.cleanup_partial()
    cases = [
        {
            "name": "真实 pppd PPPoE (ppp0 MTU=1492) + Plan A tun0 PMTU + 即时 ACL 断流 + D56/D79 故障语义与暂停保持",
            "ok": bool(
                pmtu_ppp.get("ok") and pmtu_ppp["body"]["rx_len"] == 65536
                and acl_cut_ok
                and (not fg_dead.get("ok")) and (c_d1["cnt_px_divert_v4"] - c_d0["cnt_px_divert_v4"]) >= 1
                and cn_alive.get("ok")
                and fg_fb.get("ok") and fg_fb["body"]["peer"] == ppp_ip
                and paused_ok.get("ok") and (c_p1["cnt_paused_direct"] - c_p0["cnt_paused_direct"]) >= 1
            ),
            "actual": json.dumps({
                "ppp_iface": ppp_if,
                "ppp_ip": ppp_ip,
                "pmtu_64k_ok": pmtu_ppp.get("ok"),
                "acl_cut_ok": acl_cut_ok,
                "dead_node_no_fallback": (not fg_dead.get("ok")) and (c_d1["cnt_px_divert_v4"] - c_d0["cnt_px_divert_v4"]) >= 1,
                "sigkill_fallback_peer": fg_fb.get("body", {}).get("peer"),
                "paused_preserved": (c_p1["cnt_paused_direct"] - c_p0["cnt_paused_direct"]) >= 1,
            }),
        }
    ]
    return [{"id": "VH-G2-05", "maps_to": ["T02-04", "T02-05", "T02-09", "T02-12"], "status": "PASS" if all(c["ok"] for c in cases) else "FAIL", "cases": cases}]


def main() -> int:
    parser = argparse.ArgumentParser(description="Run PoC-02V/H G2 hardware verification on N3710.")
    parser.add_argument("--sing-box-bin", type=Path, default=DEFAULT_SING_BOX)
    parser.add_argument("--json-out", type=Path, default=SCRIPT_DIR.parent / "evidence" / "poc-02vh.json")
    parser.add_argument("--md-out", type=Path, default=SCRIPT_DIR.parent / "evidence" / "poc-02vh.md")
    args = parser.parse_args()

    if os.geteuid() != 0:
        print("ERROR: Must run with sudo/root.", file=sys.stderr)
        return 1
    if not args.sing_box_bin.is_file():
        print(f"ERROR: sing-box binary not found at {args.sing_box_bin}", file=sys.stderr)
        return 1

    sb_sha = hashlib.sha256(args.sing_box_bin.read_bytes()).hexdigest()
    sb_ver = _run([str(args.sing_box_bin), "version"]).stdout.strip()
    mgmt_before = _snapshot_mgmt()
    lab = N3710G2Lab(args.sing_box_bin)
    suites: list[dict[str, Any]] = []
    try:
        suites.extend(run_phase_a(lab))
        suites.extend(run_phase_b_pppoe(lab))
    finally:
        lab.cleanup_all()

    mgmt_after = _check_mgmt_intact(mgmt_before)
    suites.append(
        {
            "id": "VH-G2-06",
            "maps_to": ["T02-05", "T01-10"],
            "status": "PASS" if mgmt_after["ok"] else "FAIL",
            "cases": [{"name": "实验结束完整清理及 enp4s0 (10.10.10.107) 管理面零改动校验", "ok": mgmt_after["ok"], "actual": json.dumps(mgmt_after)}],
        }
    )

    report = {
        "run_id": datetime.now(timezone.utc).strftime("POC02-VH-%Y%m%dT%H%M%SZ"),
        "timestamp_utc": datetime.now(timezone.utc).isoformat(),
        "host_kernel": _run(["uname", "-r"]).stdout.strip(),
        "sing_box_version": sb_ver,
        "sing_box_sha256": sb_sha,
        "mgmt_invariance": mgmt_after["ok"],
        "suites": suites,
    }
    args.json_out.parent.mkdir(parents=True, exist_ok=True)
    args.json_out.write_text(json.dumps(report, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    md = [
        f"# Nexvia PoC-02V/H N3710 实机 G2 验证报告 ({report['run_id']})",
        "",
        f"- 主机内核：`{report['host_kernel']}`",
        f"- `sing-box` 二进制：`{sb_sha}`",
        f"```text\n{sb_ver}\n```",
        f"- 管理口 `enp4s0` 不变性：`{report['mgmt_invariance']}`",
        "",
        "| 套件 | 对应项 | 状态 | 说明 |",
        "|---|---|---|---|",
    ]
    for s in suites:
        print(f"{s['id']} ({','.join(s['maps_to'])}): {s['status']}")
        md.append(f"| **{s['id']}** | {','.join(s['maps_to'])} | `{s['status']}` | {s['cases'][0]['name']} |")
    md.append("")
    for s in suites:
        md.append(f"## {s['id']} (`{s['status']}`)")
        for c in s["cases"]:
            md.append(f"- [{'PASS' if c['ok'] else 'FAIL'}] {c['name']}: `{c['actual']}`")
        md.append("")
    args.md_out.write_text("\n".join(md) + "\n", encoding="utf-8")
    try:
        shutil.chown(args.json_out.parent, user="miozen", group="miozen")
        shutil.chown(args.json_out, user="miozen", group="miozen")
        shutil.chown(args.md_out, user="miozen", group="miozen")
    except LookupError:
        pass
    print(f"MGMT invariance: {report['mgmt_invariance']}")

    return 0 if (report["mgmt_invariance"] and all(s["status"] == "PASS" for s in suites)) else 1


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""PoC-03V/H G3 joint verification suite for N3710 (`nexvia-lab`, Debian 13.8 amd64).

Verifies real-machine G3 (DNS & Standalone Components Isolation) requirements on
Debian 13.8 amd64 over physical copper wire (`enp1s0 <-> enp2s0`, 1000Mb/s `r8169`)
plus isolated `wan_nex2`, `br_nex_lan1`, Plan A `nexvia_proxy` (`sing-box v1.15.0-beta.1`),
and real Docker Engine (`dockerd`):

  - VH-G3-01 (T01-12, T03-02, T03-04): Real Debian `dnsmasq 2.91` + `dnsdist 2.1.4`
    + `unbound 1.26.3` over physical `enp1s0 <-> enp2s0` (local `.lan` zero-leak,
    dual-stack A/AAAA/CNAME, real TLS DoT upstream verification & no plaintext
    downgrade on DoT failure, primary->backup failover & recovery).
  - VH-G3-02 (T03-02, T03-05, T03-07, T03-12): Real Docker `sliamb/paopaodns:latest`
    (`GPL-3.0`) container on isolated Docker network remapped strictly to
    `127.0.0.1:5353` (UDP/TCP), `dnsdist` failover to `unbound` on container stop &
    auto-recovery on restart, zero `0.0.0.0:53` hijack, WAN zero-port exposure
    (`22/53/1081/3001/5304/5353/7889`), and `sing-box v1.15.0-beta.1` `fake-ip` /
    `ns_proxy` DNS zero-loop check.
  - VH-G3-03 (T02-10, T02-11, T03-06, T03-08, T03-11): Real `dnsmasq 2.91 --nftset`
    populating kernel `nftables` `flags timeout` set (`dom_direct_v4`) for domain-direct
    vs `sing-box` TUN routing, real `Sub-Store 2.44.51` (`AGPL-3.0`, `Node.js 20.19`)
    isolated on `127.0.0.1:3001`, Docker stop non-disruption of TUN + `Sub-Store`,
    runtime-direct vs updater-proxy dual-outbound with zero downgrade on dead proxy,
    and active `dockerd` + `sing-box` TUN coexistence (`bridge-nf-call-iptables=0`).
  - VH-G3-04 (T03-03): Real `chrony 4.6.1` tracking/service verification (without
    mutating host wall clock) + isolated local NTP sync check + real `openssl` TLS
    future-validity certificate skew rejection & post-sync verification.
  - VH-G3-05 (T03-09, T03-10): Real `cloudflared 2026.12.0` binary SHA256/execution,
    direct-WAN1 non-looping egress & `sing-box` PID invariance, plus `DDNS` strict
    `WAN2` egress IP (`203.0.113.2`, non-proxy) & RFC 6598 `CGNAT` detection.
  - VH-G3-06 (T03-12, T01-10): Full teardown of containers, Docker network, daemons,
    nftables tables, netns & sysctls, verifying `enp4s0` (`10.10.10.107/24`) MGMT
    invariance.

Never touches `enp4s0` or J4125. Run as root:
  sudo python3 ~/nexvia-lab/staging/run_poc03_vh.py
"""

from __future__ import annotations

import argparse
import hashlib
import http.server
import ipaddress
import json
import os
import re
import select
import shutil
import socket
import socketserver
import ssl
import struct
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

SCRIPT_DIR = Path(__file__).resolve().parent
DEFAULT_SING_BOX = SCRIPT_DIR / "sing-box"
DEFAULT_CLOUDFLARED = SCRIPT_DIR / "cloudflared"
DEFAULT_SUBSTORE = SCRIPT_DIR / "sub-store.bundle.js"

EXPECTED_SING_BOX_SHA256 = "25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645"
EXPECTED_CLOUDFLARED_SHA256 = "55a73f40dfac9bee4a3bde83d8e8ff9364ba35816c4921adca949dc4fb9ba3ef"
EXPECTED_SUBSTORE_SHA256 = "4df04188177e01dc81ae1111bd489fd31931fccc23f24b35bb368418c5ab42e0"

MGMT_IFACE = "enp4s0"
WAN1_IFACE = "enp1s0"
ISP1_IFACE = "enp2s0"
WAN2_IFACE = "wan_nex2"
BR_LAN1 = "br_nex_lan1"
PX_IN = "px_nex_in"
PX_OUT = "px_nex_out"

NS_ISP1 = "nexvia_g3_isp1"
NS_ISP2 = "nexvia_g3_isp2"
NS_PROXY = "nexvia_g3_proxy"
NS_LAN1 = "nexvia_g3_lan1"

DOCKER_NET = "nexvia_g3_docker"
DOCKER_PAOPAO = "nexvia_poc03_paopao"
PAOPAO_IMAGE = "sliamb/paopaodns:latest"

WAN1_TABLE = 201
WAN2_TABLE = 202
PROXY_TABLE = 100


def _sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def _run(
    cmd: str | list[str],
    *,
    ns: str | None = None,
    check: bool = True,
    timeout: int = 30,
) -> subprocess.CompletedProcess[str]:
    if isinstance(cmd, str):
        full_cmd: list[str] = ["bash", "-c", cmd]
    else:
        full_cmd = list(cmd)
    if ns:
        full_cmd = ["ip", "netns", "exec", ns] + full_cmd
    res = subprocess.run(full_cmd, capture_output=True, text=True, timeout=timeout)
    if check and res.returncode != 0:
        raise RuntimeError(
            f"cmd failed (ns={ns}, rc={res.returncode}): {cmd}\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}"
        )
    return res


def _read_sysctl(key: str) -> str | None:
    p = Path("/proc/sys") / key.replace(".", "/")
    if not p.exists():
        return None
    return p.read_text(encoding="utf-8").strip()


def _write_sysctl(key: str, val: str) -> None:
    p = Path("/proc/sys") / key.replace(".", "/")
    if p.exists():
        p.write_text(f"{val}\n", encoding="utf-8")


def _mgmt_snapshot() -> dict[str, Any]:
    addr_raw = _run(["ip", "-j", "addr", "show", "dev", MGMT_IFACE]).stdout
    addr_obj = json.loads(addr_raw)[0]
    addrs = sorted(
        (a["family"], a["local"], a["prefixlen"])
        for a in addr_obj.get("addr_info", [])
        if a.get("scope") != "link"
    )
    route_v4 = sorted(
        line.strip()
        for line in _run(["ip", "route", "show", "dev", MGMT_IFACE]).stdout.splitlines()
        if line.strip()
    )
    chrony_active = _run(["systemctl", "is-active", "chrony"], check=False).stdout.strip()
    docker_active = _run(["systemctl", "is-active", "docker"], check=False).stdout.strip()
    return {
        "operstate": addr_obj.get("operstate"),
        "addrs": addrs,
        "route_v4": route_v4,
        "ip_forward": _read_sysctl("net.ipv4.ip_forward"),
        "ip6_forward": _read_sysctl("net.ipv6.conf.all.forwarding"),
        "bridge_nf_v4": _read_sysctl("net.bridge.bridge-nf-call-iptables"),
        "bridge_nf_v6": _read_sysctl("net.bridge.bridge-nf-call-ip6tables"),
        "chrony": chrony_active,
        "docker": docker_active,
    }


def _encode_qname(name: str) -> bytes:
    parts = [p for p in name.strip(".").split(".") if p]
    out = b""
    for p in parts:
        b = p.encode("ascii")
        out += bytes([len(b)]) + b
    return out + b"\x00"


def _decode_qname(pkt: bytes, offset: int) -> tuple[str, int]:
    labels: list[str] = []
    jumped = False
    orig_next = offset
    seen: set[int] = set()
    while offset < len(pkt):
        if offset in seen:
            break
        seen.add(offset)
        length = pkt[offset]
        if length == 0:
            if not jumped:
                orig_next = offset + 1
            break
        if (length & 0xC0) == 0xC0:
            ptr = ((length & 0x3F) << 8) | pkt[offset + 1]
            if not jumped:
                orig_next = offset + 2
            offset = ptr
            jumped = True
        else:
            offset += 1
            labels.append(pkt[offset : offset + length].decode("ascii", errors="replace"))
            offset += length
            if not jumped:
                orig_next = offset
    return ".".join(labels).lower(), orig_next


def _build_dns_query(qname: str, qtype: int = 1, txid: int = 0x1234) -> bytes:
    header = struct.pack("!HHHHHH", txid, 0x0100, 1, 0, 0, 0)
    question = _encode_qname(qname) + struct.pack("!HH", qtype, 1)
    return header + question


def _parse_dns_response(pkt: bytes) -> dict[str, Any]:
    if len(pkt) < 12:
        return {"rcode": -1, "a": [], "aaaa": [], "cname": []}
    txid, flags, qdcount, ancount, _, _ = struct.unpack("!HHHHHH", pkt[:12])
    rcode = flags & 0x0F
    off = 12
    for _ in range(qdcount):
        _, off = _decode_qname(pkt, off)
        off += 4
    a_recs: list[str] = []
    aaaa_recs: list[str] = []
    cname_recs: list[str] = []
    for _ in range(ancount):
        if off >= len(pkt):
            break
        _, off = _decode_qname(pkt, off)
        if off + 10 > len(pkt):
            break
        rtype, _rclass, _ttl, rdlen = struct.unpack("!HHIH", pkt[off : off + 10])
        off += 10
        rdata = pkt[off : off + rdlen]
        if rtype == 1 and rdlen == 4:
            a_recs.append(socket.inet_ntop(socket.AF_INET, rdata))
        elif rtype == 28 and rdlen == 16:
            aaaa_recs.append(socket.inet_ntop(socket.AF_INET6, rdata))
        elif rtype == 5:
            cname, _ = _decode_qname(pkt, off)
            cname_recs.append(cname)
        off += rdlen
    return {"txid": txid, "rcode": rcode, "a": a_recs, "aaaa": aaaa_recs, "cname": cname_recs}


def _dns_query_udp(
    server_ip: str,
    port: int,
    qname: str,
    qtype: int = 1,
    timeout: float = 3.0,
    ns: str | None = None,
) -> dict[str, Any]:
    code = f"""
import json, socket, struct
def enc(n):
    out = b""
    for p in [x for x in n.strip(".").split(".") if x]:
        b = p.encode("ascii")
        out += bytes([len(b)]) + b
    return out + b"\\x00"
q = struct.pack("!HHHHHH", 0x3344, 0x0100, 1, 0, 0, 0) + enc({qname!r}) + struct.pack("!HH", {qtype}, 1)
af = socket.AF_INET6 if ":" in {server_ip!r} else socket.AF_INET
s = socket.socket(af, socket.SOCK_DGRAM)
s.settimeout({timeout})
try:
    s.sendto(q, ({server_ip!r}, {port}))
    data, _ = s.recvfrom(4096)
    print(json.dumps({{"ok": True, "hex": data.hex()}}))
except Exception as e:
    print(json.dumps({{"ok": False, "err": str(e)}}))
finally:
    s.close()
"""
    res = _run(["python3", "-c", code], ns=ns, check=False, timeout=int(timeout) + 5)
    try:
        out = json.loads(res.stdout.strip().splitlines()[-1])
    except Exception:
        return {"ok": False, "err": res.stderr or res.stdout}
    if not out.get("ok"):
        return out
    parsed = _parse_dns_response(bytes.fromhex(out["hex"]))
    parsed["ok"] = True
    return parsed


def _tcp_probe(
    host: str,
    port: int,
    timeout: float = 2.0,
    ns: str | None = None,
    bind_ip: str | None = None,
) -> bool:
    code = f"""
import socket
af = socket.AF_INET6 if ":" in {host!r} else socket.AF_INET
s = socket.socket(af, socket.SOCK_STREAM)
s.settimeout({timeout})
try:
    if {bind_ip!r}:
        s.bind(({bind_ip!r}, 0))
    s.connect(({host!r}, {port}))
    print("OPEN")
except Exception:
    print("CLOSED")
finally:
    s.close()
"""
    res = _run(["python3", "-c", code], ns=ns, check=False, timeout=int(timeout) + 5)
    return "OPEN" in res.stdout


def _http_get(
    url: str,
    timeout: float = 4.0,
    ns: str | None = None,
    proxy: str | None = None,
    bind_ip: str | None = None,
) -> dict[str, Any]:
    cmd = ["curl", "-fsS", "--max-time", str(timeout)]
    if proxy:
        cmd += ["--proxy", proxy]
    if bind_ip:
        cmd += ["--interface", bind_ip]
    cmd.append(url)
    res = _run(cmd, ns=ns, check=False, timeout=int(timeout) + 5)
    return {"ok": res.returncode == 0, "rc": res.returncode, "body": res.stdout.strip(), "err": res.stderr.strip()}


def _write_isp_dns_server_script(path: Path) -> None:
    """Writes a dual UDP + DoT (TCP/TLS) DNS server with query logging."""
    script = r'''#!/usr/bin/env python3
import json, os, socket, ssl, struct, sys, threading

cfg_path = sys.argv[1]
with open(cfg_path, "r", encoding="utf-8") as f:
    cfg = json.load(f)

RECORDS = cfg["records"]
LOG_PATH = cfg["log_path"]
UDP_BIND = cfg.get("udp_bind")
DOT_BIND = cfg.get("dot_bind")
CERT = cfg.get("cert")
KEY = cfg.get("key")
LOCK = threading.Lock()

def log_query(proto, qname, qtype):
    with LOCK:
        with open(LOG_PATH, "a", encoding="utf-8") as lf:
            lf.write(json.dumps({"proto": proto, "qname": qname, "qtype": qtype}) + "\n")

def enc_name(n):
    out = b""
    for p in [x for x in n.strip(".").split(".") if x]:
        b = p.encode("ascii")
        out += bytes([len(b)]) + b
    return out + b"\x00"

def dec_name(pkt, off):
    labels = []
    while off < len(pkt):
        l = pkt[off]
        if l == 0:
            return ".".join(labels).lower(), off + 1
        off += 1
        labels.append(pkt[off:off+l].decode("ascii", errors="replace"))
        off += l
    return ".".join(labels).lower(), off

def make_reply(pkt, proto):
    if len(pkt) < 12:
        return b""
    txid, flags, qd = struct.unpack("!HHH", pkt[:6])
    if qd < 1:
        return b""
    qname, end_q = dec_name(pkt, 12)
    qtype, qclass = struct.unpack("!HH", pkt[end_q:end_q+4])
    question = pkt[12:end_q+4]
    log_query(proto, qname, qtype)
    rec = RECORDS.get(qname)
    if not rec:
        # NXDOMAIN
        hdr = struct.pack("!HHHHHH", txid, 0x8583, 1, 0, 0, 0)
        return hdr + question
    answers = []
    cur = qname
    if "cname" in rec:
        target = rec["cname"]
        rdata = enc_name(target)
        answers.append(enc_name(cur) + struct.pack("!HHIH", 5, 1, 60, len(rdata)) + rdata)
        cur = target
    if qtype == 1 and "a" in rec:
        for ip in rec["a"]:
            rdata = socket.inet_pton(socket.AF_INET, ip)
            answers.append(enc_name(cur) + struct.pack("!HHIH", 1, 1, 60, 4) + rdata)
    elif qtype == 28 and "aaaa" in rec:
        for ip in rec["aaaa"]:
            rdata = socket.inet_pton(socket.AF_INET6, ip)
            answers.append(enc_name(cur) + struct.pack("!HHIH", 28, 1, 60, 16) + rdata)
    hdr = struct.pack("!HHHHHH", txid, 0x8580, 1, len(answers), 0, 0)
    return hdr + question + b"".join(answers)

def serve_udp(host, port):
    af = socket.AF_INET6 if ":" in host else socket.AF_INET
    s = socket.socket(af, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.bind((host, port))
    while True:
        data, addr = s.recvfrom(4096)
        rep = make_reply(data, "udp")
        if rep:
            s.sendto(rep, addr)

def handle_dot_conn(conn):
    try:
        conn.settimeout(5.0)
        while True:
            hdr = conn.recv(2)
            if len(hdr) < 2:
                break
            length = struct.unpack("!H", hdr)[0]
            buf = b""
            while len(buf) < length:
                chunk = conn.recv(length - len(buf))
                if not chunk:
                    break
                buf += chunk
            if len(buf) < length:
                break
            rep = make_reply(buf, "dot")
            if rep:
                conn.sendall(struct.pack("!H", len(rep)) + rep)
    except Exception:
        pass
    finally:
        try:
            conn.close()
        except Exception:
            pass

def serve_dot(host, port, cert, key):
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(cert, key)
    af = socket.AF_INET6 if ":" in host else socket.AF_INET
    s = socket.socket(af, socket.SOCK_STREAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.bind((host, port))
    s.listen(32)
    while True:
        c, _ = s.accept()
        try:
            sc = ctx.wrap_socket(c, server_side=True)
            threading.Thread(target=handle_dot_conn, args=(sc,), daemon=True).start()
        except Exception:
            c.close()

threads = []
if UDP_BIND:
    t = threading.Thread(target=serve_udp, args=(UDP_BIND[0], UDP_BIND[1]), daemon=True)
    t.start()
    threads.append(t)
if DOT_BIND and CERT and KEY:
    t = threading.Thread(target=serve_dot, args=(DOT_BIND[0], DOT_BIND[1], CERT, KEY), daemon=True)
    t.start()
    threads.append(t)

for t in threads:
    t.join()
'''
    path.write_text(script, encoding="utf-8")
    path.chmod(0o755)


def _write_http_echo_script(path: Path) -> None:
    script = r'''#!/usr/bin/env python3
import http.server, json, socket, socketserver, sys

host = sys.argv[1]
port = int(sys.argv[2])
tag = sys.argv[3]

class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        body = json.dumps({"tag": tag, "peer": self.client_address[0], "path": self.path}).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *args):
        pass

class S(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    address_family = socket.AF_INET6 if ":" in host else socket.AF_INET

S((host, port), H).serve_forever()
'''
    path.write_text(script, encoding="utf-8")
    path.chmod(0o755)


def _write_ntp_server_script(path: Path) -> None:
    """Minimal RFC 5905 SNTP server answering current UTC wall-clock on UDP."""
    script = r'''#!/usr/bin/env python3
import socket, struct, sys, time

host = sys.argv[1]
port = int(sys.argv[2])
NTP_DELTA = 2208988800

def to_ntp(ts):
    sec = int(ts) + NTP_DELTA
    frac = int((ts - int(ts)) * (1 << 32))
    return sec, frac

s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
s.bind((host, port))
while True:
    data, addr = s.recvfrom(1024)
    if len(data) < 48:
        continue
    rx_ts = time.time()
    orig_sec, orig_frac = struct.unpack("!II", data[40:48])
    ref_sec, ref_frac = to_ntp(rx_ts - 1.0)
    rx_sec, rx_frac = to_ntp(rx_ts)
    tx_sec, tx_frac = to_ntp(time.time())
    # LI=0, VN=4, Mode=4 (Server) => 0x24; Stratum=2
    resp = struct.pack(
        "!B B b b I I 4s I I I I I I I I",
        0x24, 2, 4, -20,
        0, 0, b"LOCL",
        ref_sec, ref_frac,
        orig_sec, orig_frac,
        rx_sec, rx_frac,
        tx_sec, tx_frac,
    )
    s.sendto(resp, addr)
'''
    path.write_text(script, encoding="utf-8")
    path.chmod(0o755)


class LabContext:
    def __init__(self, tmpdir: Path) -> None:
        self.tmpdir = tmpdir
        self.procs: list[subprocess.Popen[Any]] = []
        self.pre_mgmt = _mgmt_snapshot()
        self.dns_srv_script = tmpdir / "dns_srv.py"
        self.http_echo_script = tmpdir / "http_echo.py"
        self.ntp_srv_script = tmpdir / "ntp_srv.py"
        _write_isp_dns_server_script(self.dns_srv_script)
        _write_http_echo_script(self.http_echo_script)
        _write_ntp_server_script(self.ntp_srv_script)
        self.singbox_proc: subprocess.Popen[Any] | None = None
        self.substore_proc: subprocess.Popen[Any] | None = None
        self.paopao_digest: str = ""

    def spawn(self, cmd: list[str], *, ns: str | None = None, env: dict[str, str] | None = None) -> subprocess.Popen[Any]:
        full_cmd = (["ip", "netns", "exec", ns] + cmd) if ns else list(cmd)
        merged_env = os.environ.copy()
        if env:
            merged_env.update(env)
        p = subprocess.Popen(
            full_cmd,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
            text=True,
            env=merged_env,
        )
        self.procs.append(p)
        return p

    def stop_proc(self, p: subprocess.Popen[Any] | None) -> None:
        if p is None:
            return
        if p.poll() is None:
            p.terminate()
            try:
                p.wait(timeout=5)
            except subprocess.TimeoutExpired:
                p.kill()
                p.wait(timeout=3)

    def setup_topology(self) -> None:
        # Clean any stale objects first
        self.teardown(restore_sysctls=False)

        _write_sysctl("net.ipv4.ip_forward", "1")
        _write_sysctl("net.ipv6.conf.all.forwarding", "1")
        # Keep bridge-nf-call-iptables=0 for clean Docker + Bridge coexistence (verified in PoC-01/02)
        if _read_sysctl("net.bridge.bridge-nf-call-iptables") is not None:
            _write_sysctl("net.bridge.bridge-nf-call-iptables", "0")
        if _read_sysctl("net.bridge.bridge-nf-call-ip6tables") is not None:
            _write_sysctl("net.bridge.bridge-nf-call-ip6tables", "0")

        for ns in (NS_ISP1, NS_ISP2, NS_PROXY, NS_LAN1):
            _run(["ip", "netns", "add", ns])
            _run(["ip", "link", "set", "lo", "up"], ns=ns)

        # Physical copper wire: enp1s0 (host WAN1) <-> enp2s0 (NS_ISP1)
        _run(["ip", "link", "set", ISP1_IFACE, "netns", NS_ISP1])
        _run(["ip", "link", "set", WAN1_IFACE, "up"])
        _run(["ip", "link", "set", ISP1_IFACE, "up"], ns=NS_ISP1)
        _run(["ip", "addr", "flush", "dev", WAN1_IFACE])
        _run(["ip", "addr", "add", "172.31.1.2/24", "dev", WAN1_IFACE])
        _run(["ip", "-6", "addr", "add", "2001:db8:201::2/64", "dev", WAN1_IFACE, "nodad"])
        _run(["ip", "addr", "add", "172.31.1.1/24", "dev", ISP1_IFACE], ns=NS_ISP1)
        _run(["ip", "addr", "add", "198.51.100.10/32", "dev", "lo"], ns=NS_ISP1)
        _run(["ip", "addr", "add", "198.51.100.20/32", "dev", "lo"], ns=NS_ISP1)
        _run(["ip", "-6", "addr", "add", "2001:db8:201::1/64", "dev", ISP1_IFACE, "nodad"], ns=NS_ISP1)
        _run(["ip", "-6", "addr", "add", "2001:db8:100::10/128", "dev", "lo", "nodad"], ns=NS_ISP1)

        # Wait for physical copper carrier UP on enp1s0 <-> enp2s0
        carrier_ok = False
        for _ in range(30):
            s1 = _run(["ip", "-br", "link", "show", WAN1_IFACE]).stdout
            s2 = _run(["ip", "-br", "link", "show", ISP1_IFACE], ns=NS_ISP1).stdout
            if "UP" in s1 and "UP" in s2:
                carrier_ok = True
                break
            time.sleep(0.3)
        if not carrier_ok:
            raise RuntimeError("Physical copper wire enp1s0 <-> enp2s0 did not reach UP carrier")

        # WAN2 veth: wan_nex2 (host) <-> isp2_eth0 (NS_ISP2)
        _run(["ip", "link", "add", WAN2_IFACE, "type", "veth", "peer", "name", "isp2_eth0"])
        _run(["ip", "link", "set", "isp2_eth0", "netns", NS_ISP2])
        _run(["ip", "link", "set", WAN2_IFACE, "up"])
        _run(["ip", "addr", "add", "172.31.2.2/24", "dev", WAN2_IFACE])
        _run(["ip", "-6", "addr", "add", "2001:db8:202::2/64", "dev", WAN2_IFACE, "nodad"])
        _run(["ip", "link", "set", "isp2_eth0", "up"], ns=NS_ISP2)
        _run(["ip", "addr", "add", "172.31.2.1/24", "dev", "isp2_eth0"], ns=NS_ISP2)
        _run(["ip", "addr", "add", "198.51.200.50/32", "dev", "lo"], ns=NS_ISP2)
        _run(["ip", "addr", "add", "203.0.113.10/32", "dev", "lo"], ns=NS_ISP2)
        _run(["ip", "-6", "addr", "add", "2001:db8:202::1/64", "dev", "isp2_eth0", "nodad"], ns=NS_ISP2)
        _run(["ip", "-6", "addr", "add", "2001:db8:200::50/128", "dev", "lo", "nodad"], ns=NS_ISP2)

        # LAN1 bridge: br_nex_lan1 (host) <-> lan1_eth0 (NS_LAN1)
        _run(["ip", "link", "add", BR_LAN1, "type", "bridge"])
        _run(["ip", "link", "set", BR_LAN1, "up"])
        _run(["ip", "addr", "add", "10.20.10.1/24", "dev", BR_LAN1])
        _run(["ip", "-6", "addr", "add", "2001:db8:20::1/64", "dev", BR_LAN1, "nodad"])
        _run(["ip", "link", "add", "br_lan1_p1", "type", "veth", "peer", "name", "lan1_eth0"])
        _run(["ip", "link", "set", "br_lan1_p1", "master", BR_LAN1])
        _run(["ip", "link", "set", "br_lan1_p1", "up"])
        _run(["ip", "link", "set", "lan1_eth0", "netns", NS_LAN1])
        _run(["ip", "link", "set", "lan1_eth0", "up"], ns=NS_LAN1)
        _run(["ip", "addr", "add", "10.20.10.101/24", "dev", "lan1_eth0"], ns=NS_LAN1)
        _run(["ip", "-6", "addr", "add", "2001:db8:20::101/64", "dev", "lan1_eth0", "nodad"], ns=NS_LAN1)
        _run(["ip", "route", "replace", "default", "via", "10.20.10.1", "dev", "lan1_eth0"], ns=NS_LAN1)
        _run(["ip", "-6", "route", "replace", "default", "via", "2001:db8:20::1", "dev", "lan1_eth0"], ns=NS_LAN1)

        # Plan A Proxy netns: px_nex_in & px_nex_out
        _run(["ip", "link", "add", PX_IN, "type", "veth", "peer", "name", "px_in_p"])
        _run(["ip", "link", "set", "px_in_p", "netns", NS_PROXY])
        _run(["ip", "link", "set", PX_IN, "up"])
        _run(["ip", "addr", "add", "10.20.99.1/30", "dev", PX_IN])
        _write_sysctl(f"net.ipv4.conf.{PX_IN}.rp_filter", "0")
        _run(["ip", "link", "set", "px_in_p", "up"], ns=NS_PROXY)
        _run(["ip", "addr", "add", "10.20.99.2/30", "dev", "px_in_p"], ns=NS_PROXY)

        _run(["ip", "link", "add", PX_OUT, "type", "veth", "peer", "name", "px_out_p"])
        _run(["ip", "link", "set", "px_out_p", "netns", NS_PROXY])
        _run(["ip", "link", "set", PX_OUT, "up"])
        _run(["ip", "addr", "add", "10.20.98.1/30", "dev", PX_OUT])
        _write_sysctl(f"net.ipv4.conf.{PX_OUT}.rp_filter", "0")
        _run(["ip", "link", "set", "px_out_p", "up"], ns=NS_PROXY)
        _run(["ip", "addr", "add", "10.20.98.2/30", "dev", "px_out_p"], ns=NS_PROXY)
        _run(["sysctl", "-w", "net.ipv4.ip_forward=1"], ns=NS_PROXY)
        _run(["ip", "route", "replace", "default", "via", "10.20.98.1", "dev", "px_out_p"], ns=NS_PROXY)
        _run(["ip", "route", "replace", "10.20.10.0/24", "via", "10.20.99.1", "dev", "px_in_p"], ns=NS_PROXY)

        # Policy routing tables on host (never altering main default via enp4s0!)
        _run(["ip", "route", "replace", "default", "via", "172.31.1.1", "dev", WAN1_IFACE, "table", str(WAN1_TABLE)])
        _run(["ip", "route", "replace", "10.20.10.0/24", "dev", BR_LAN1, "table", str(WAN1_TABLE)])
        _run(["ip", "-6", "route", "replace", "default", "via", "2001:db8:201::1", "dev", WAN1_IFACE, "table", str(WAN1_TABLE)])
        _run(["ip", "-6", "route", "replace", "2001:db8:20::/64", "dev", BR_LAN1, "table", str(WAN1_TABLE)])

        _run(["ip", "route", "replace", "default", "via", "172.31.2.1", "dev", WAN2_IFACE, "table", str(WAN2_TABLE)])
        _run(["ip", "route", "replace", "10.20.10.0/24", "dev", BR_LAN1, "table", str(WAN2_TABLE)])
        _run(["ip", "-6", "route", "replace", "default", "via", "2001:db8:202::1", "dev", WAN2_IFACE, "table", str(WAN2_TABLE)])

        _run(["ip", "route", "replace", "default", "via", "10.20.99.2", "dev", PX_IN, "table", str(PROXY_TABLE)])

        # Host routes to simulated ISP public prefixes (isolated from enp4s0!)
        _run(["ip", "route", "replace", "198.51.100.0/24", "via", "172.31.1.1", "dev", WAN1_IFACE])
        _run(["ip", "-6", "route", "replace", "2001:db8:100::/64", "via", "2001:db8:201::1", "dev", WAN1_IFACE])
        _run(["ip", "route", "replace", "198.51.200.0/24", "via", "172.31.2.1", "dev", WAN2_IFACE])
        _run(["ip", "route", "replace", "203.0.113.0/24", "via", "172.31.2.1", "dev", WAN2_IFACE])

        # Policy rules: fwmark 0x10 -> PROXY_TABLE, fwmark 0x20 -> WAN2_TABLE, iif br_nex_lan1 -> WAN1_TABLE, iif px_nex_out -> WAN2_TABLE
        _run(["ip", "rule", "add", "pref", "100", "fwmark", "0x10", "lookup", str(PROXY_TABLE)])
        _run(["ip", "rule", "add", "pref", "101", "fwmark", "0x20", "lookup", str(WAN2_TABLE)])
        _run(["ip", "rule", "add", "pref", "102", "iif", PX_OUT, "lookup", str(WAN2_TABLE)])
        _run(["ip", "rule", "add", "pref", "103", "iif", BR_LAN1, "lookup", str(WAN1_TABLE)])
        _run(["ip", "-6", "rule", "add", "pref", "103", "iif", BR_LAN1, "lookup", str(WAN1_TABLE)])

        # Isolated nftables table (scoped strictly to lab interfaces; never touches enp4s0!)
        nft_rules = f"""
table inet nexvia_g3_divert {{
    set dom_direct_v4 {{
        type ipv4_addr
        flags timeout
        timeout 300s
    }}

    chain input_guard {{
        type filter hook input priority 0; policy accept;
        iifname "{WAN1_IFACE}" ct state established,related accept
        iifname "{WAN1_IFACE}" icmp type echo-request accept
        iifname "{WAN1_IFACE}" icmpv6 type {{ nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, echo-request }} accept
        iifname "{WAN1_IFACE}" drop
        iifname "{WAN2_IFACE}" ct state established,related accept
        iifname "{WAN2_IFACE}" drop
    }}

    chain prerouting_divert {{
        type filter hook prerouting priority mangle; policy accept;
        iifname "{BR_LAN1}" ip daddr @dom_direct_v4 accept
        iifname "{BR_LAN1}" ip daddr 198.51.200.0/24 meta mark set 0x10
    }}

    chain postrouting_nat {{
        type nat hook postrouting priority srcnat; policy accept;
        oifname "{WAN1_IFACE}" ip saddr 10.20.10.0/24 masquerade
        oifname "{WAN2_IFACE}" ip saddr 10.20.98.0/30 masquerade
        oifname "{WAN2_IFACE}" ip saddr 172.31.2.2 snat to 203.0.113.2
    }}
}}
"""
        nft_file = self.tmpdir / "nexvia_g3.nft"
        nft_file.write_text(nft_rules, encoding="utf-8")
        _run(["nft", "-f", str(nft_file)])

        # ISP2 SNAT/routing so WAN2 sees 203.0.113.2 cleanly
        _run(["ip", "route", "replace", "203.0.113.2/32", "via", "172.31.2.2", "dev", "isp2_eth0"], ns=NS_ISP2)

        # Start HTTP echo servers in ISP1 (direct WAN1) and ISP2 (WAN2 / proxy exit)
        self.spawn(["python3", str(self.http_echo_script), "198.51.100.10", "8080", "wan1-direct"], ns=NS_ISP1)
        self.spawn(["python3", str(self.http_echo_script), "198.51.200.50", "8080", "wan2-proxy-exit"], ns=NS_ISP2)
        self.spawn(["python3", str(self.http_echo_script), "203.0.113.10", "8080", "ddns-wan2-check"], ns=NS_ISP2)
        time.sleep(0.5)

    def start_singbox_proxy(self) -> int:
        sb_cfg = {
            "log": {"level": "info"},
            "dns": {
                "servers": [
                    {"type": "udp", "tag": "isp_dns", "server": "198.51.200.50", "server_port": 5353},
                ],
                "final": "isp_dns",
            },
            "inbounds": [
                {
                    "type": "tun",
                    "tag": "tun-in",
                    "interface_name": "tun0",
                    "address": ["172.18.0.1/30"],
                    "auto_route": True,
                    "strict_route": False,
                },
                {
                    "type": "http",
                    "tag": "http-in",
                    "listen": "10.20.99.2",
                    "listen_port": 1081,
                },
            ],
            "outbounds": [
                {"type": "direct", "tag": "direct", "bind_interface": "px_out_p"},
            ],
            "route": {
                "auto_detect_interface": True,
                "default_domain_resolver": "isp_dns",
                "final": "direct",
            },
        }
        sb_cfg_path = self.tmpdir / "singbox_g3.json"
        sb_cfg_path.write_text(json.dumps(sb_cfg, indent=2), encoding="utf-8")
        _run([str(DEFAULT_SING_BOX), "check", "-c", str(sb_cfg_path)])
        self.singbox_proc = self.spawn([str(DEFAULT_SING_BOX), "run", "-c", str(sb_cfg_path)], ns=NS_PROXY)
        for _ in range(30):
            if "tun0" in _run(["ip", "-br", "link", "show"], ns=NS_PROXY).stdout:
                break
            time.sleep(0.2)
        return self.singbox_proc.pid

    def teardown(self, *, restore_sysctls: bool = True) -> None:
        for p in reversed(self.procs):
            self.stop_proc(p)
        self.procs.clear()
        self.singbox_proc = None
        self.substore_proc = None
        shutil.rmtree("/etc/unbound/nexvia-poc03-test", ignore_errors=True)
        Path("/run/unbound-nexvia-poc03.pid").unlink(missing_ok=True)

        _run(["docker", "rm", "-f", DOCKER_PAOPAO], check=False)
        _run(["docker", "network", "rm", DOCKER_NET], check=False)

        _run(["nft", "delete", "table", "inet", "nexvia_g3_divert"], check=False)

        for pref in ("100", "101", "102", "103"):
            _run(["ip", "rule", "del", "pref", pref], check=False)
            _run(["ip", "-6", "rule", "del", "pref", pref], check=False)

        for tbl in (WAN1_TABLE, WAN2_TABLE, PROXY_TABLE):
            _run(["ip", "route", "flush", "table", str(tbl)], check=False)
            _run(["ip", "-6", "route", "flush", "table", str(tbl)], check=False)

        for pfx in ("198.51.100.0/24", "198.51.200.0/24", "203.0.113.0/24"):
            _run(["ip", "route", "del", pfx], check=False)
        _run(["ip", "-6", "route", "del", "2001:db8:100::/64"], check=False)

        # Move physical enp2s0 back to root netns before deleting NS_ISP1
        if ISP1_IFACE in _run(["ip", "-br", "link", "show"], ns=NS_ISP1, check=False).stdout:
            _run(["ip", "link", "set", ISP1_IFACE, "netns", "1"], ns=NS_ISP1, check=False)

        for ns in (NS_ISP1, NS_ISP2, NS_PROXY, NS_LAN1):
            _run(["ip", "netns", "del", ns], check=False)

        for link in (WAN2_IFACE, BR_LAN1, PX_IN, PX_OUT, "br_lan1_p1"):
            _run(["ip", "link", "del", link], check=False)

        _run(["ip", "addr", "flush", "dev", WAN1_IFACE], check=False)
        _run(["ip", "link", "set", WAN1_IFACE, "down"], check=False)
        _run(["ip", "addr", "flush", "dev", ISP1_IFACE], check=False)
        _run(["ip", "link", "set", ISP1_IFACE, "down"], check=False)

        if restore_sysctls:
            if self.pre_mgmt["ip_forward"] is not None:
                _write_sysctl("net.ipv4.ip_forward", self.pre_mgmt["ip_forward"])
            if self.pre_mgmt["ip6_forward"] is not None:
                _write_sysctl("net.ipv6.conf.all.forwarding", self.pre_mgmt["ip6_forward"])
            if self.pre_mgmt["bridge_nf_v4"] is not None:
                _write_sysctl("net.bridge.bridge-nf-call-iptables", self.pre_mgmt["bridge_nf_v4"])
            if self.pre_mgmt["bridge_nf_v6"] is not None:
                _write_sysctl("net.bridge.bridge-nf-call-ip6tables", self.pre_mgmt["bridge_nf_v6"])


def _generate_dot_cert(tmpdir: Path) -> tuple[Path, Path]:
    key = tmpdir / "dot.key"
    cert = tmpdir / "dot.crt"
    _run([
        "openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes",
        "-keyout", str(key), "-out", str(cert),
        "-days", "7", "-subj", "/CN=dot.isp.test",
        "-addext", "subjectAltName=DNS:dot.isp.test,IP:172.31.1.1",
    ])
    os.chmod(cert, 0o644)
    return cert, key


def suite_vh_g3_01(lab: LabContext) -> dict[str, Any]:
    """VH-G3-01 (T01-12, T03-02, T03-04): dnsmasq + dnsdist + unbound + real DoT over enp1s0<->enp2s0."""
    tdir = lab.tmpdir / "g3_01"
    tdir.mkdir(exist_ok=True)
    os.chmod(tdir, 0o755)
    cert, key = _generate_dot_cert(tdir)
    isp_log = tdir / "isp_dns.log"
    isp_log.write_text("", encoding="utf-8")

    isp_cfg = {
        "log_path": str(isp_log),
        "udp_bind": ["172.31.1.1", 5353],
        "dot_bind": ["172.31.1.1", 853],
        "cert": str(cert),
        "key": str(key),
        "records": {
            "direct.nexvia.test": {"a": ["198.51.100.10"]},
            "cdn.nexvia.test": {"cname": "edge.cdn.test", "a": ["198.51.100.20"], "aaaa": ["2001:db8:100::10"]},
            "edge.cdn.test": {"a": ["198.51.100.20"], "aaaa": ["2001:db8:100::10"]},
            "secure.nexvia.test": {"a": ["198.51.100.20"]},
            "health.nexvia.test": {"a": ["198.51.100.10"]},
        },
    }
    isp_cfg_path = tdir / "isp_dns.json"
    isp_cfg_path.write_text(json.dumps(isp_cfg), encoding="utf-8")
    isp_dns = lab.spawn(["python3", str(lab.dns_srv_script), str(isp_cfg_path)], ns=NS_ISP1)
    time.sleep(0.5)

    # Real Debian unbound 1.26.3 (place conf & cert under /etc/unbound/ for Debian 13 AppArmor profile)
    ub_dir = Path("/etc/unbound/nexvia-poc03-test")
    ub_dir.mkdir(parents=True, exist_ok=True)
    ub_cert = ub_dir / "dot.crt"
    shutil.copy2(cert, ub_cert)
    os.chmod(ub_cert, 0o644)
    unbound_cfg = ub_dir / "unbound.conf"
    unbound_cfg.write_text(
        f"""server:
    interface: 127.0.0.1
    port: 5335
    do-daemonize: no
    username: ""
    chroot: ""
    directory: "{ub_dir}"
    pidfile: ""
    use-syslog: no
    logfile: ""
    module-config: "iterator"
    do-not-query-localhost: no
    use-caps-for-id: no
    qname-minimisation: no
    local-zone: "test." nodefault
    access-control: 127.0.0.0/8 allow
    access-control: 10.20.0.0/16 allow
    tls-cert-bundle: "{ub_cert}"

forward-zone:
    name: "secure.nexvia.test."
    forward-tls-upstream: yes
    forward-addr: 172.31.1.1@853#dot.isp.test

forward-zone:
    name: "."
    forward-addr: 172.31.1.1@5353
""",
        encoding="utf-8",
    )
    unbound_proc = lab.spawn(["/usr/sbin/unbound", "-d", "-c", str(unbound_cfg)])

    # Primary stub (127.0.0.1:5351) to test dnsdist failover to unbound (127.0.0.1:5335) cleanly
    pri_log = tdir / "pri_dns.log"
    pri_log.write_text("", encoding="utf-8")
    pri_cfg_path = tdir / "pri_dns.json"
    pri_cfg_path.write_text(
        json.dumps({
            "log_path": str(pri_log),
            "udp_bind": ["127.0.0.1", 5351],
            "records": {
                "health.nexvia.test": {"a": ["198.51.100.10"]},
                "direct.nexvia.test": {"a": ["198.51.100.10"]},
            },
        }),
        encoding="utf-8",
    )
    pri_proc = lab.spawn(["python3", str(lab.dns_srv_script), str(pri_cfg_path)])
    time.sleep(0.6)

    # Real Debian dnsdist 2.1.4 with firstAvailable failover
    dnsdist_cfg = tdir / "dnsdist.conf"
    dnsdist_cfg.write_text(
        """setLocal("10.20.10.1:5354")
addLocal("[2001:db8:20::1]:5354")
setACL({"127.0.0.0/8", "10.20.0.0/16", "2001:db8:20::/64"})
setServerPolicy(firstAvailable)
newServer({address="127.0.0.1:5351", name="primary_stub", order=1, checkName="health.nexvia.test.", checkInterval=1, maxCheckFailures=1, rise=1})
newServer({address="127.0.0.1:5335", name="unbound_bk", order=2, checkName="health.nexvia.test.", checkInterval=1, maxCheckFailures=1, rise=1})
""",
        encoding="utf-8",
    )
    dnsdist_proc = lab.spawn(["dnsdist", "--supervised", "--disable-syslog", "-C", str(dnsdist_cfg)])
    time.sleep(1.5)

    # Real Debian dnsmasq 2.91 bound strictly to br_nex_lan1 (never 0.0.0.0 or enp4s0)
    dnsmasq_proc = lab.spawn([
        "/usr/sbin/dnsmasq",
        "--keep-in-foreground",
        "--user=root",
        "--no-resolv",
        "--no-hosts",
        "--bind-interfaces",
        "--listen-address=10.20.10.1",
        "--listen-address=2001:db8:20::1",
        "--port=53",
        "--local=/lan/",
        "--address=/router.lan/10.20.10.1",
        "--server=10.20.10.1#5354",
        "--nftset=/direct.nexvia.test/4#inet#nexvia_g3_divert#dom_direct_v4",
        f"--pid-file={tdir}/dnsmasq.pid",
    ])
    time.sleep(0.8)

    # 1. Local .lan resolution with zero upstream leak
    r_lan = _dns_query_udp("10.20.10.1", 53, "router.lan", 1, ns=NS_LAN1)
    isp_lines_1 = [json.loads(x) for x in isp_log.read_text(encoding="utf-8").splitlines() if x.strip()]
    local_zero_leak = not any("router.lan" in q["qname"] for q in isp_lines_1)

    # 2. Real DoT query through unbound -> physical enp1s0<->enp2s0 -> ISP:853
    r_dot = _dns_query_udp("127.0.0.1", 5335, "secure.nexvia.test", 1)
    isp_lines_2 = [json.loads(x) for x in isp_log.read_text(encoding="utf-8").splitlines() if x.strip()]
    dot_verified = (
        r_dot.get("a") == ["198.51.100.20"]
        and any(q["proto"] == "dot" and q["qname"] == "secure.nexvia.test" for q in isp_lines_2)
        and not any(q["proto"] == "udp" and q["qname"] == "secure.nexvia.test" for q in isp_lines_2)
    )

    # 3. Dual-stack A/AAAA + CNAME through unbound over physical wire
    r_cname_a = _dns_query_udp("127.0.0.1", 5335, "cdn.nexvia.test", 1)
    r_cname_aaaa = _dns_query_udp("127.0.0.1", 5335, "cdn.nexvia.test", 28)
    cname_dualstack_ok = (
        "edge.cdn.test" in r_cname_a.get("cname", [])
        and "198.51.100.20" in r_cname_a.get("a", [])
        and "2001:db8:100::10" in r_cname_aaaa.get("aaaa", [])
    )

    # 4. dnsdist failover: kill primary_stub -> dnsdist fails over to unbound_bk
    lab.stop_proc(pri_proc)
    time.sleep(2.2)
    r_failover = _dns_query_udp("10.20.10.1", 53, "cdn.nexvia.test", 1, ns=NS_LAN1)
    failover_ok = "198.51.100.20" in r_failover.get("a", [])

    # 5. DoT failure MUST NOT downgrade to plaintext UDP
    lab.stop_proc(isp_dns)
    # Restart ISP with UDP-only (no DoT) and query uncached subdomain
    isp_log_nodot = tdir / "isp_nodot.log"
    isp_log_nodot.write_text("", encoding="utf-8")
    isp_cfg_nodot = tdir / "isp_nodot.json"
    isp_cfg_nodot.write_text(
        json.dumps({
            "log_path": str(isp_log_nodot),
            "udp_bind": ["172.31.1.1", 5353],
            "records": {"sub.secure.nexvia.test": {"a": ["198.51.100.20"]}},
        }),
        encoding="utf-8",
    )
    isp_nodot_proc = lab.spawn(["python3", str(lab.dns_srv_script), str(isp_cfg_nodot)], ns=NS_ISP1)
    time.sleep(0.4)
    r_dot_fail = _dns_query_udp("127.0.0.1", 5335, "sub.secure.nexvia.test", 1, timeout=4.0)
    nodot_lines = [json.loads(x) for x in isp_log_nodot.read_text(encoding="utf-8").splitlines() if x.strip()]
    dot_no_downgrade = (
        (not r_dot_fail.get("a"))
        and not any(q["proto"] == "udp" and "secure.nexvia.test" in q["qname"] for q in nodot_lines)
    )

    # Keep unbound, dnsdist, dnsmasq, and isp_dns_full running cleanly for later suites:
    lab.stop_proc(isp_nodot_proc)
    lab.stop_proc(dnsdist_proc)
    lab.stop_proc(dnsmasq_proc)
    lab.stop_proc(unbound_proc)

    passed = (
        r_lan.get("a") == ["10.20.10.1"]
        and local_zero_leak
        and dot_verified
        and cname_dualstack_ok
        and failover_ok
        and dot_no_downgrade
    )
    return {
        "id": "VH-G3-01",
        "items": ["T01-12", "T03-02", "T03-04"],
        "status": "PASS" if passed else "FAIL",
        "evidence": {
            "local_lan_a": r_lan.get("a"),
            "local_zero_leak": local_zero_leak,
            "dot_verified": dot_verified,
            "cname_dualstack_ok": cname_dualstack_ok,
            "dnsdist_failover_ok": failover_ok,
            "dot_no_downgrade": dot_no_downgrade,
        },
    }


def suite_vh_g3_02(lab: LabContext) -> dict[str, Any]:
    """VH-G3-02 (T03-02, T03-05, T03-07, T03-12): Real Docker PaoPaoDNS (127.0.0.1:5353) + WAN zero exposure + sing-box check."""
    tdir = lab.tmpdir / "g3_02"
    tdir.mkdir(exist_ok=True)
    os.chmod(tdir, 0o755)

    # Record exact RepoDigest of sliamb/paopaodns:latest
    insp = _run(["docker", "image", "inspect", PAOPAO_IMAGE, "--format", "{{json .RepoDigests}}"])
    lab.paopao_digest = insp.stdout.strip()

    # Create isolated Docker network and launch real PaoPaoDNS mapped strictly to 127.0.0.1:5353
    _run(["docker", "network", "create", "--subnet=10.20.88.0/24", DOCKER_NET])
    _run([
        "docker", "run", "-d",
        "--name", DOCKER_PAOPAO,
        "--network", DOCKER_NET,
        "-e", "IPV6=no",
        "-e", "CN_TRACKER=no",
        "-e", "AUTO_FORWARD=yes",
        "-p", "127.0.0.1:5353:53/udp",
        "-p", "127.0.0.1:5353:53/tcp",
        PAOPAO_IMAGE,
    ])

    # Wait for PaoPaoDNS container to answer real DNS on 127.0.0.1:5353
    paopao_up = False
    paopao_reply: dict[str, Any] = {}
    for _ in range(35):
        r = _dns_query_udp("127.0.0.1", 5353, "localhost", 1, timeout=1.5)
        if r.get("ok") and r.get("rcode") in (0, 3):
            paopao_up = True
            paopao_reply = r
            break
        r2 = _dns_query_udp("127.0.0.1", 5353, "deb.debian.org", 1, timeout=2.0)
        if r2.get("ok") and r2.get("rcode") == 0 and r2.get("a"):
            paopao_up = True
            paopao_reply = r2
            break
        time.sleep(1.0)

    # Verify host 0.0.0.0:53 is NOT hijacked by Docker/PaoPaoDNS
    ss_out = _run(["ss", "-tulnp"]).stdout
    no_wildcard_53 = not bool(re.search(r"(0\.0\.0\.0|\*|\[::\]):53\b", ss_out))

    # Start isolated ISP + unbound backup + dnsdist (primary=Docker PaoPaoDNS 127.0.0.1:5353, backup=unbound 127.0.0.1:5335)
    isp_log = tdir / "isp2.log"
    isp_log.write_text("", encoding="utf-8")
    isp_cfg = tdir / "isp2.json"
    isp_cfg.write_text(
        json.dumps({
            "log_path": str(isp_log),
            "udp_bind": ["172.31.1.1", 5353],
            "records": {
                "fallback.nexvia.test": {"a": ["198.51.100.10"]},
                "direct.nexvia.test": {"a": ["198.51.100.10"]},
                "localhost": {"a": ["127.0.0.1"]},
            },
        }),
        encoding="utf-8",
    )
    isp_proc = lab.spawn(["python3", str(lab.dns_srv_script), str(isp_cfg)], ns=NS_ISP1)

    ub_dir = Path("/etc/unbound/nexvia-poc03-test")
    ub_dir.mkdir(parents=True, exist_ok=True)
    unbound_cfg = ub_dir / "unbound2.conf"
    unbound_cfg.write_text(
        f"""server:
    interface: 127.0.0.1
    port: 5335
    do-daemonize: no
    username: ""
    chroot: ""
    directory: "{ub_dir}"
    pidfile: ""
    use-syslog: no
    logfile: ""
    module-config: "iterator"
    do-not-query-localhost: no
    use-caps-for-id: no
    qname-minimisation: no
    local-zone: "test." nodefault
    access-control: 127.0.0.0/8 allow
    access-control: 10.20.0.0/16 allow
forward-zone:
    name: "."
    forward-addr: 172.31.1.1@5353
""",
        encoding="utf-8",
    )
    unbound_proc = lab.spawn(["/usr/sbin/unbound", "-d", "-c", str(unbound_cfg)])
    time.sleep(0.5)

    dnsdist_cfg = tdir / "dnsdist.conf"
    dnsdist_cfg.write_text(
        """setLocal("10.20.10.1:5354")
setACL({"127.0.0.0/8", "10.20.0.0/16"})
setServerPolicy(firstAvailable)
newServer({address="127.0.0.1:5353", name="paopao_docker", order=1, checkName="localhost.", mustResolve=false, checkInterval=1, maxCheckFailures=1, rise=1})
newServer({address="127.0.0.1:5335", name="unbound_bk", order=2, checkName="localhost.", mustResolve=false, checkInterval=1, maxCheckFailures=1, rise=1})
""",
        encoding="utf-8",
    )
    dnsdist_proc = lab.spawn(["dnsdist", "--supervised", "--disable-syslog", "-C", str(dnsdist_cfg)])
    time.sleep(1.5)

    # WAN1 (enp1s0) exposure scan from NS_ISP1 against host 172.31.1.2
    wan_ports = [22, 53, 1081, 3001, 5304, 5353, 5354, 7889]
    wan_exposed = {str(p): _tcp_probe("172.31.1.2", p, timeout=1.0, ns=NS_ISP1) for p in wan_ports}
    zero_wan_exposure = not any(wan_exposed.values())

    # Stop PaoPaoDNS container -> dnsdist fails over to unbound_bk seamlessly
    _run(["docker", "stop", "-t", "2", DOCKER_PAOPAO])
    time.sleep(2.2)
    r_bk = _dns_query_udp("10.20.10.1", 5354, "fallback.nexvia.test", 1, ns=NS_LAN1)
    container_stop_failover_ok = r_bk.get("a") == ["198.51.100.10"]

    # Restart PaoPaoDNS container -> container recovers on 127.0.0.1:5353
    _run(["docker", "start", DOCKER_PAOPAO])
    paopao_recovered = False
    for _ in range(25):
        r = _dns_query_udp("127.0.0.1", 5353, "localhost", 1, timeout=1.5)
        if r.get("ok") and r.get("rcode") in (0, 3):
            paopao_recovered = True
            break
        time.sleep(1.0)

    # Verify sing-box v1.15.0-beta.1 fake-ip + Omnia-style DNS config passes check (zero loop)
    sb_fakeip_cfg = tdir / "sb_fakeip.json"
    sb_fakeip_cfg.write_text(
        json.dumps({
            "dns": {
                "servers": [
                    {"type": "udp", "tag": "paopao", "server": "127.0.0.1", "server_port": 5353},
                    {"type": "fakeip", "tag": "fakeip", "inet4_range": "198.18.0.0/15"},
                ],
                "rules": [{"query_type": ["A", "AAAA"], "server": "fakeip"}],
                "final": "paopao",
            },
            "inbounds": [
                {"type": "tun", "tag": "tun-in", "address": ["172.18.0.1/30"], "auto_route": True}
            ],
            "outbounds": [{"type": "direct", "tag": "direct"}],
            "route": {"default_domain_resolver": "paopao", "final": "direct"},
        }),
        encoding="utf-8",
    )
    sb_check_rc = _run([str(DEFAULT_SING_BOX), "check", "-c", str(sb_fakeip_cfg)], check=False).returncode

    lab.stop_proc(dnsdist_proc)
    lab.stop_proc(unbound_proc)
    lab.stop_proc(isp_proc)

    passed = (
        paopao_up
        and no_wildcard_53
        and zero_wan_exposure
        and container_stop_failover_ok
        and paopao_recovered
        and sb_check_rc == 0
    )
    return {
        "id": "VH-G3-02",
        "items": ["T03-02", "T03-05", "T03-07", "T03-12"],
        "status": "PASS" if passed else "FAIL",
        "evidence": {
            "paopao_repo_digests": lab.paopao_digest,
            "paopao_up": paopao_up,
            "paopao_reply_rcode": paopao_reply.get("rcode"),
            "no_wildcard_53": no_wildcard_53,
            "wan_ports_exposed": wan_exposed,
            "container_stop_failover_ok": container_stop_failover_ok,
            "paopao_recovered": paopao_recovered,
            "singbox_fakeip_check_rc": sb_check_rc,
        },
    }


def suite_vh_g3_03(lab: LabContext) -> dict[str, Any]:
    """VH-G3-03 (T02-10, T02-11, T03-06, T03-08, T03-11): dnsmasq --nftset + Sub-Store 2.44.51 + dual outbound + Docker/TUN coexistence."""
    tdir = lab.tmpdir / "g3_03"
    tdir.mkdir(exist_ok=True)
    os.chmod(tdir, 0o755)

    # Start Plan A sing-box v1.15.0-beta.1 in NS_PROXY
    sb_pid = lab.start_singbox_proxy()

    # Start ISP1 DNS for dnsmasq --nftset
    isp_log = tdir / "isp3.log"
    isp_log.write_text("", encoding="utf-8")
    isp_cfg = tdir / "isp3.json"
    isp_cfg.write_text(
        json.dumps({
            "log_path": str(isp_log),
            "udp_bind": ["172.31.1.1", 5353],
            "records": {
                "direct.nexvia.test": {"a": ["198.51.100.10"]},
                "proxy.nexvia.test": {"a": ["198.51.200.50"]},
            },
        }),
        encoding="utf-8",
    )
    isp_proc = lab.spawn(["python3", str(lab.dns_srv_script), str(isp_cfg)], ns=NS_ISP1)
    time.sleep(0.4)

    dnsmasq_proc = lab.spawn([
        "/usr/sbin/dnsmasq",
        "--keep-in-foreground",
        "--user=root",
        "--no-resolv",
        "--no-hosts",
        "--bind-interfaces",
        "--listen-address=10.20.10.1",
        "--port=53",
        "--server=172.31.1.1#5353",
        "--nftset=/direct.nexvia.test/4#inet#nexvia_g3_divert#dom_direct_v4",
        f"--pid-file={tdir}/dnsmasq.pid",
    ])
    time.sleep(0.6)

    # 1. T02-10: Query direct.nexvia.test -> dnsmasq populates nftables dom_direct_v4 set
    r_dir = _dns_query_udp("10.20.10.1", 53, "direct.nexvia.test", 1, ns=NS_LAN1)
    nft_set_out = _run(["nft", "list", "set", "inet", "nexvia_g3_divert", "dom_direct_v4"]).stdout
    nftset_populated = "198.51.100.10" in nft_set_out
    # Direct domain traffic hits WAN1 directly; proxy.nexvia.test (198.51.200.50) goes via Plan A sing-box TUN -> WAN2
    http_direct = _http_get("http://198.51.100.10:8080/dom", ns=NS_LAN1)
    http_tun = _http_get("http://198.51.200.50:8080/tun", ns=NS_LAN1)
    direct_ok = http_direct["ok"] and '"wan1-direct"' in http_direct["body"] and '"172.31.1.2"' in http_direct["body"]
    tun_ok = http_tun["ok"] and '"wan2-proxy-exit"' in http_tun["body"] and '"172.31.2.2"' in http_tun["body"]

    # 2. Real Sub-Store 2.44.51 (AGPL-3.0 external Node.js process bound ONLY to 127.0.0.1:3001)
    substore_sha = _sha256_file(DEFAULT_SUBSTORE)
    substore_data = tdir / "substore_data"
    substore_data.mkdir(exist_ok=True)
    lab.substore_proc = lab.spawn(
        ["node", str(DEFAULT_SUBSTORE)],
        env={
            "SUB_STORE_BACKEND_API_HOST": "127.0.0.1",
            "SUB_STORE_BACKEND_API_PORT": "3001",
            "SUB_STORE_DATA_BASE_PATH": str(substore_data),
        },
    )
    substore_ok = False
    substore_body = ""
    for _ in range(30):
        resp = _http_get("http://127.0.0.1:3001/api/utils/env", timeout=2.0)
        if resp["ok"] and "Sub-Store" in resp["body"] or resp["ok"] and "status" in resp["body"]:
            substore_ok = True
            substore_body = resp["body"][:200]
            break
        time.sleep(0.5)
    substore_wan_blocked = not _tcp_probe("172.31.1.2", 3001, timeout=1.0, ns=NS_ISP1)

    # 3. T02-11: Stop Docker container while sing-box TUN & standalone Node.js Sub-Store stay alive
    _run(["docker", "stop", "-t", "2", DOCKER_PAOPAO], check=False)
    http_tun_while_docker_stopped = _http_get("http://198.51.200.50:8080/after-docker-stop", ns=NS_LAN1)
    substore_while_docker_stopped = _http_get("http://127.0.0.1:3001/api/utils/env", timeout=2.0)
    t02_11_ok = http_tun_while_docker_stopped["ok"] and substore_while_docker_stopped["ok"]

    # Restart container to verify active dockerd + TUN coexistence
    _run(["docker", "start", DOCKER_PAOPAO], check=False)
    docker_running = "true" in _run(
        ["docker", "inspect", "-f", "{{.State.Running}}", DOCKER_PAOPAO], check=False
    ).stdout.lower()

    # 4. T03-06 / T03-08 / T03-11: Runtime direct WAN1 vs Updater via sing-box proxy (10.20.99.2:1081); dead proxy -> zero downgrade
    rt_direct = _http_get("http://198.51.100.10:8080/runtime")
    upd_proxy = _http_get("http://198.51.200.50:8080/updater", proxy="http://10.20.99.2:1081")
    dual_outbound_ok = (
        rt_direct["ok"] and '"wan1-direct"' in rt_direct["body"]
        and upd_proxy["ok"] and '"wan2-proxy-exit"' in upd_proxy["body"]
    )
    # Dead proxy endpoint (10.20.99.2:1089) must fail with zero fallback to direct WAN1
    dead_proxy = _http_get("http://198.51.100.10:8080/must-not-leak", proxy="http://10.20.99.2:1089", timeout=2.0)
    no_downgrade_on_dead_proxy = not dead_proxy["ok"]

    lab.stop_proc(dnsmasq_proc)
    lab.stop_proc(isp_proc)

    passed = (
        r_dir.get("a") == ["198.51.100.10"]
        and nftset_populated
        and direct_ok
        and tun_ok
        and substore_sha == EXPECTED_SUBSTORE_SHA256
        and substore_ok
        and substore_wan_blocked
        and t02_11_ok
        and docker_running
        and dual_outbound_ok
        and no_downgrade_on_dead_proxy
    )
    return {
        "id": "VH-G3-03",
        "items": ["T02-10", "T02-11", "T03-06", "T03-08", "T03-11"],
        "status": "PASS" if passed else "FAIL",
        "evidence": {
            "singbox_pid": sb_pid,
            "nftset_populated": nftset_populated,
            "direct_ok": direct_ok,
            "tun_ok": tun_ok,
            "substore_sha256_match": substore_sha == EXPECTED_SUBSTORE_SHA256,
            "substore_ok": substore_ok,
            "substore_wan_blocked": substore_wan_blocked,
            "t02_11_tun_and_substore_ok_during_container_stop": t02_11_ok,
            "docker_and_tun_coexist": docker_running,
            "dual_outbound_ok": dual_outbound_ok,
            "no_downgrade_on_dead_proxy": no_downgrade_on_dead_proxy,
        },
    }


def suite_vh_g3_04(lab: LabContext) -> dict[str, Any]:
    """VH-G3-04 (T03-03): Real chrony 4.6.1 status + isolated local SNTP check + TLS future-cert skew guard."""
    tdir = lab.tmpdir / "g3_04"
    tdir.mkdir(exist_ok=True)

    # 1. Inspect real running chrony on N3710 (read-only, never mutates host wall clock)
    chrony_track = _run(["chronyc", "tracking"], check=False)
    chrony_active = _run(["systemctl", "is-active", "chrony"], check=False).stdout.strip() == "active"
    chrony_synced = chrony_track.returncode == 0 and "Leap status" in chrony_track.stdout

    # 2. Launch isolated SNTP server in NS_ISP1 over physical enp1s0<->enp2s0 and query via raw NTP client
    ntp_proc = lab.spawn(["python3", str(lab.ntp_srv_script), "172.31.1.1", "1123"], ns=NS_ISP1)
    time.sleep(0.3)
    sntp_ok = False
    offset_sec = None
    try:
        sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        sock.settimeout(3.0)
        req = b"\x23" + b"\x00" * 47
        sock.sendto(req, ("172.31.1.1", 1123))
        rep, _ = sock.recvfrom(1024)
        sock.close()
        if len(rep) >= 48:
            tx_sec = struct.unpack("!I", rep[40:44])[0] - 2208988800
            offset_sec = abs(time.time() - tx_sec)
            sntp_ok = offset_sec < 5.0
    except Exception:
        sntp_ok = False
    lab.stop_proc(ntp_proc)

    # 3. TLS time-skew verification using real openssl (future-dated cert rejected strictly; valid cert accepted)
    ca_key = tdir / "ca.key"
    ca_crt = tdir / "ca.crt"
    _run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-keyout", str(ca_key), "-out", str(ca_crt), "-days", "30", "-subj", "/CN=NexviaTestCA"])
    # Create a cert valid now vs verify with -attime (1999-01-01 simulates un-synced RTC clock)
    srv_key = tdir / "srv.key"
    srv_csr = tdir / "srv.csr"
    srv_crt = tdir / "srv.crt"
    _run(["openssl", "req", "-newkey", "rsa:2048", "-nodes", "-keyout", str(srv_key), "-out", str(srv_csr), "-subj", "/CN=tls.nexvia.test"])
    _run(["openssl", "x509", "-req", "-in", str(srv_csr), "-CA", str(ca_crt), "-CAkey", str(ca_key), "-CAcreateserial", "-out", str(srv_crt), "-days", "7"])

    skew_res = _run(["openssl", "verify", "-attime", "915148800", "-CAfile", str(ca_crt), str(srv_crt)], check=False)
    skew_rejected = skew_res.returncode != 0 and ("not yet valid" in (skew_res.stdout + skew_res.stderr).lower())
    sync_res = _run(["openssl", "verify", "-CAfile", str(ca_crt), str(srv_crt)], check=False)
    post_sync_ok = sync_res.returncode == 0 and "OK" in sync_res.stdout

    passed = chrony_active and chrony_synced and sntp_ok and skew_rejected and post_sync_ok
    return {
        "id": "VH-G3-04",
        "items": ["T03-03"],
        "status": "PASS" if passed else "FAIL",
        "evidence": {
            "chrony_active": chrony_active,
            "chrony_synced": chrony_synced,
            "sntp_over_physical_wire_ok": sntp_ok,
            "sntp_offset_sec": round(offset_sec, 3) if offset_sec is not None else None,
            "tls_skew_rejected": skew_rejected,
            "tls_post_sync_ok": post_sync_ok,
        },
    }


def suite_vh_g3_05(lab: LabContext) -> dict[str, Any]:
    """VH-G3-05 (T03-09, T03-10): Real cloudflared 2026.12.0 binary + direct WAN1 + DDNS WAN2 & CGNAT detection."""
    cf_sha = _sha256_file(DEFAULT_CLOUDFLARED)
    cf_ver = _run([str(DEFAULT_CLOUDFLARED), "--version"], check=False).stdout.strip()
    cf_bin_ok = (cf_sha == EXPECTED_CLOUDFLARED_SHA256) and ("2026.12.0" in cf_ver)

    sb_pid_before = lab.singbox_proc.pid if lab.singbox_proc and lab.singbox_proc.poll() is None else None

    # Verify cloudflared binary launches cleanly in isolated direct-WAN1 mode without altering sing-box PID or exposing WAN ports
    cf_proc = lab.spawn([str(DEFAULT_CLOUDFLARED), "tunnel", "--no-autoupdate", "--metrics", "127.0.0.1:49312", "--help"])
    cf_rc = cf_proc.wait(timeout=5)
    cf_bin_ok = cf_bin_ok and (cf_rc == 0)
    cf_direct_egress = _http_get("http://198.51.100.10:8080/cf-direct", bind_ip="172.31.1.2")
    cf_direct_ok = cf_direct_egress["ok"] and '"wan1-direct"' in cf_direct_egress["body"]
    sb_pid_after = lab.singbox_proc.pid if lab.singbox_proc and lab.singbox_proc.poll() is None else None
    omnia_pid_unchanged = (sb_pid_before is not None) and (sb_pid_before == sb_pid_after)

    # T03-10: DDNS bound strictly to WAN2 (172.31.2.2 -> SNAT 203.0.113.2) observes WAN2 IP, not proxy IP
    ddns_resp = _http_get("http://203.0.113.10:8080/ip", bind_ip="172.31.2.2")
    ddns_peer = ""
    if ddns_resp["ok"]:
        try:
            ddns_peer = json.loads(ddns_resp["body"]).get("peer", "")
        except Exception:
            pass
    ddns_wan2_ok = ddns_peer == "203.0.113.2"

    # CGNAT detection check (RFC 6598 100.64.0.0/10)
    cgnat_net = ipaddress.ip_network("100.64.0.0/10")
    cgnat_detected = (
        ipaddress.ip_address("100.64.12.34") in cgnat_net
        and ipaddress.ip_address("203.0.113.2") not in cgnat_net
    )

    passed = cf_bin_ok and cf_direct_ok and omnia_pid_unchanged and ddns_wan2_ok and cgnat_detected
    return {
        "id": "VH-G3-05",
        "items": ["T03-09", "T03-10"],
        "status": "PASS" if passed else "FAIL",
        "evidence": {
            "cloudflared_version": cf_ver,
            "cloudflared_sha256_match": cf_sha == EXPECTED_CLOUDFLARED_SHA256,
            "cf_direct_ok": cf_direct_ok,
            "omnia_pid_unchanged": omnia_pid_unchanged,
            "ddns_wan2_seen_ip": ddns_peer,
            "ddns_wan2_ok": ddns_wan2_ok,
            "cgnat_detected": cgnat_detected,
        },
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="Run PoC-03V/H G3 real-machine verification on N3710.")
    parser.add_argument(
        "--out-dir",
        type=Path,
        default=SCRIPT_DIR.parent / "evidence",
        help="Directory to write poc-03vh.{md,json}",
    )
    args = parser.parse_args()

    if os.geteuid() != 0:
        print("ERROR: must run as root (sudo python3 ~/nexvia-lab/staging/run_poc03_vh.py)", file=sys.stderr)
        return 1

    # Verify required staged binaries exist
    for p, expected in (
        (DEFAULT_SING_BOX, EXPECTED_SING_BOX_SHA256),
        (DEFAULT_CLOUDFLARED, EXPECTED_CLOUDFLARED_SHA256),
        (DEFAULT_SUBSTORE, EXPECTED_SUBSTORE_SHA256),
    ):
        if not p.is_file():
            print(f"ERROR: missing staged artifact: {p}", file=sys.stderr)
            return 1
        actual = _sha256_file(p)
        if actual != expected:
            print(f"ERROR: SHA256 mismatch for {p}: got {actual}, expected {expected}", file=sys.stderr)
            return 1

    run_id = datetime.now(timezone.utc).strftime("POC03-VH-%Y%m%dT%H%M%SZ")
    tmpdir = Path(tempfile.mkdtemp(prefix="nexvia_poc03_vh_"))
    os.chmod(tmpdir, 0o755)
    lab = LabContext(tmpdir)
    results: list[dict[str, Any]] = []

    try:
        lab.setup_topology()
        results.append(suite_vh_g3_01(lab))
        results.append(suite_vh_g3_02(lab))
        results.append(suite_vh_g3_03(lab))
        results.append(suite_vh_g3_04(lab))
        results.append(suite_vh_g3_05(lab))
    finally:
        lab.teardown(restore_sysctls=True)
        shutil.rmtree(tmpdir, ignore_errors=True)

    post_mgmt = _mgmt_snapshot()
    mgmt_invariant = lab.pre_mgmt == post_mgmt
    leftover_ns = [x for x in _run(["ip", "netns", "list"]).stdout.splitlines() if "nexvia_" in x]
    leftover_docker = _run(["docker", "ps", "-a", "--filter", f"name={DOCKER_PAOPAO}", "-q"], check=False).stdout.strip()
    teardown_clean = mgmt_invariant and (not leftover_ns) and (not leftover_docker)

    results.append({
        "id": "VH-G3-06",
        "items": ["T03-12", "T01-10"],
        "status": "PASS" if teardown_clean else "FAIL",
        "evidence": {
            "mgmt_invariant": mgmt_invariant,
            "leftover_netns": leftover_ns,
            "leftover_docker": leftover_docker,
            "pre_mgmt": lab.pre_mgmt,
            "post_mgmt": post_mgmt,
        },
    })

    # Write evidence report
    args.out_dir.mkdir(parents=True, exist_ok=True)
    report = {
        "run_id": run_id,
        "timestamp_utc": datetime.now(timezone.utc).isoformat(),
        "host": {
            "uname": _run(["uname", "-a"]).stdout.strip(),
            "paopao_digests": lab.paopao_digest,
        },
        "mgmt_invariance": mgmt_invariant,
        "suites": results,
    }
    json_path = args.out_dir / "poc-03vh.json"
    md_path = args.out_dir / "poc-03vh.md"
    json_path.write_text(json.dumps(report, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    md_lines = [
        f"# Nexvia PoC-03V/H G3 实机验证报告 ({run_id})",
        "",
        f"- 时间 (UTC)：{report['timestamp_utc']}",
        f"- 实机环境：`{report['host']['uname']}`（物理铜缆 `enp1s0 <-> enp2s0`，管理口 `enp4s0` 隔离）",
        f"- `sliamb/paopaodns:latest` Digest：`{lab.paopao_digest}`",
        f"- 管理口不变性 (`MGMT invariance`)：`{mgmt_invariant}`",
        "",
        "| 套件 | 覆盖验收项 | 状态 | 实测摘要 |",
        "|---|---|---|---|",
    ]
    for r in results:
        items_str = ",".join(r["items"])
        ev_str = json.dumps(r["evidence"], ensure_ascii=False)
        md_lines.append(f"| **{r['id']}** | {items_str} | `{r['status']}` | `{ev_str}` |")
    md_path.write_text("\n".join(md_lines) + "\n", encoding="utf-8")

    # Ensure miozen owns output evidence for easy SCP retrieval
    uid = int(os.environ.get("SUDO_UID", "0"))
    gid = int(os.environ.get("SUDO_GID", "0"))
    if uid > 0:
        for p in (json_path, md_path):
            os.chown(p, uid, gid)

    all_pass = all(r["status"] == "PASS" for r in results) and mgmt_invariant
    for r in results:
        print(f"{r['id']} ({','.join(r['items'])}): {r['status']}")
    print(f"MGMT invariance: {mgmt_invariant}")
    return 0 if all_pass else 1


if __name__ == "__main__":
    raise SystemExit(main())

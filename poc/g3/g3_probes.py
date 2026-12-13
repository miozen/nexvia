#!/usr/bin/env python3
"""Programmable DNS, HTTP, TLS, and proxy test probes for PoC-03 G3 (W)."""

from __future__ import annotations

import http.server
import json
import socket
import socketserver
import ssl
import struct
import threading
import time
import urllib.request
from pathlib import Path
from typing import Any


def _decode_qname(pkt: bytes, offset: int) -> tuple[str, int]:
    labels: list[str] = []
    pos = offset
    while pos < len(pkt):
        ln = pkt[pos]
        if ln == 0:
            return ".".join(labels).lower(), pos + 1
        if (ln & 0xC0) == 0xC0:
            ptr = struct.unpack("!H", pkt[pos : pos + 2])[0] & 0x3FFF
            rest, _ = _decode_qname(pkt, ptr)
            if rest:
                labels.append(rest)
            return ".".join(labels).lower(), pos + 2
        pos += 1
        labels.append(pkt[pos : pos + ln].decode("utf-8", errors="replace"))
        pos += ln
    return ".".join(labels).lower(), pos


def _encode_qname(name: str) -> bytes:
    return b"".join(bytes([len(p)]) + p.encode() for p in name.rstrip(".").split(".") if p) + b"\x00"


def run_mock_dns_server(cfg_path: str, log_path: str) -> None:
    """UDP DNS responder reading dynamic JSON policy from cfg_path on every query.

    Supports:
      - mode='down': drops packets (simulates timeout)
      - mode='refused': replies RCODE=5 REFUSED
      - records: { qname: { 'A': ['1.2.3.4'], 'AAAA': ['::1'], 'CNAME': 'target.test', 'TTL': 60 } }
    """
    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    cfg = json.loads(Path(cfg_path).read_text(encoding="utf-8"))
    sock.bind((cfg["bind_ip"], int(cfg["port"])))
    log_p = Path(log_path)

    while True:
        data, addr = sock.recvfrom(4096)
        if len(data) < 12:
            continue
        cfg = json.loads(Path(cfg_path).read_text(encoding="utf-8"))
        tid, flags, qd, _an, _ns, _ar = struct.unpack("!HHHHHH", data[:12])
        qname, after_qname = _decode_qname(data, 12)
        if after_qname + 4 > len(data):
            continue
        qtype, qclass = struct.unpack("!HH", data[after_qname : after_qname + 4])
        q_sec = data[12 : after_qname + 4]

        with log_p.open("a", encoding="utf-8") as lf:
            lf.write(json.dumps({"ts": round(time.time(), 3), "src": addr[0], "qname": qname, "qtype": qtype, "mode": cfg.get("mode", "ok")}) + "\n")

        if cfg.get("mode") == "down":
            continue
        if cfg.get("mode") == "refused":
            resp_hdr = struct.pack("!HHHHHH", tid, 0x8185, 1, 0, 0, 0)
            sock.sendto(resp_hdr + q_sec, addr)
            continue

        rec = cfg.get("records", {}).get(qname)
        if not rec:
            resp_hdr = struct.pack("!HHHHHH", tid, 0x8183, 1, 0, 0, 0)  # NXDOMAIN
            sock.sendto(resp_hdr + q_sec, addr)
            continue

        ttl = int(rec.get("ttl", 60))
        answers = bytearray()
        ancount = 0
        owner = qname
        if "CNAME" in rec:
            cname = rec["CNAME"]
            rdata = _encode_qname(cname)
            answers.extend(_encode_qname(owner) + struct.pack("!HHIH", 5, 1, ttl, len(rdata)) + rdata)
            ancount += 1
            owner = cname
            rec_target = cfg.get("records", {}).get(cname, rec)
        else:
            rec_target = rec

        if qtype == 1:
            for ip4 in rec_target.get("A", []):
                rdata = socket.inet_aton(ip4)
                answers.extend(_encode_qname(owner) + struct.pack("!HHIH", 1, 1, ttl, 4) + rdata)
                ancount += 1
        elif qtype == 28:
            for ip6 in rec_target.get("AAAA", []):
                rdata = socket.inet_pton(socket.AF_INET6, ip6)
                answers.extend(_encode_qname(owner) + struct.pack("!HHIH", 28, 1, ttl, 16) + rdata)
                ancount += 1

        resp_hdr = struct.pack("!HHHHHH", tid, 0x8180, 1, ancount, 0, 0)
        sock.sendto(resp_hdr + q_sec + bytes(answers), addr)


def dns_query(server_ip: str, qname: str, qtype: int = 1, port: int = 53, timeout: float = 2.0) -> dict[str, Any]:
    """Query DNS server over UDP and parse RCODE, CNAME/A/AAAA answers."""
    import random

    tid = random.randint(1, 65535)
    hdr = struct.pack("!HHHHHH", tid, 0x0100, 1, 0, 0, 0)
    pkt = hdr + _encode_qname(qname) + struct.pack("!HH", qtype, 1)
    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    sock.settimeout(timeout)
    try:
        sock.sendto(pkt, (server_ip, port))
        rx, _ = sock.recvfrom(4096)
        r_tid, flags, _qd, an, _ns, _ar = struct.unpack("!HHHHHH", rx[:12])
        rcode = flags & 0x0F
        _q, pos = _decode_qname(rx, 12)
        pos += 4
        ips: list[str] = []
        cnames: list[str] = []
        for _ in range(an):
            _aname, pos = _decode_qname(rx, pos)
            atype, _aclass, _ttl, rdlen = struct.unpack("!HHIH", rx[pos : pos + 10])
            pos += 10
            rdata = rx[pos : pos + rdlen]
            if atype == 1 and rdlen == 4:
                ips.append(socket.inet_ntoa(rdata))
            elif atype == 28 and rdlen == 16:
                ips.append(socket.inet_ntop(socket.AF_INET6, rdata))
            elif atype == 5:
                cn, _ = _decode_qname(rx, pos)
                cnames.append(cn)
            pos += rdlen
        return {"ok": r_tid == tid and rcode == 0 and an >= 1, "rcode": rcode, "ips": ips, "cnames": cnames}
    except Exception as exc:
        return {"ok": False, "error": str(exc)}
    finally:
        sock.close()


class _ReuseTCPServer(socketserver.ThreadingMixIn, socketserver.TCPServer):
    allow_reuse_address = True
    daemon_threads = True


def run_http_echo(bind_ip: str, port: int, tag: str) -> None:
    """Minimal HTTP server returning tag and observed client peer IP."""

    class H(http.server.BaseHTTPRequestHandler):
        def do_GET(self) -> None:  # noqa: N802
            body = json.dumps({"tag": tag, "peer": self.client_address[0], "path": self.path}).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, _fmt: str, *_a: Any) -> None:
            return

    srv = _ReuseTCPServer((bind_ip, port), H)
    srv.serve_forever()


def run_tls_echo(bind_ip: str, port: int, cert_file: str, key_file: str, tag: str) -> None:
    """HTTPS echo server for T03-03 time/TLS validity boundary tests."""

    class H(http.server.BaseHTTPRequestHandler):
        def do_GET(self) -> None:  # noqa: N802
            body = json.dumps({"tag": tag, "peer": self.client_address[0]}).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, _fmt: str, *_a: Any) -> None:
            return

    srv = _ReuseTCPServer((bind_ip, port), H)
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(certfile=cert_file, keyfile=key_file)
    srv.socket = ctx.wrap_socket(srv.socket, server_side=True)
    srv.serve_forever()


def http_get(url: str, timeout: float = 3.0, proxy_url: str | None = None) -> dict[str, Any]:
    """HTTP GET with optional explicit HTTP proxy."""
    try:
        if proxy_url:
            opener = urllib.request.build_opener(urllib.request.ProxyHandler({"http": proxy_url, "https": proxy_url}))
            resp = opener.open(url, timeout=timeout)
        else:
            opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
            resp = opener.open(url, timeout=timeout)
        with resp:
            return {"ok": True, "status": resp.status, "data": json.loads(resp.read().decode())}
    except Exception as exc:
        return {"ok": False, "error": str(exc)}

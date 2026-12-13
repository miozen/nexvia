#!/usr/bin/env python3
"""Minimal packet-level TCP/UDP/HTTP/DNS/MTU probes for PoC-02 G2 tests."""

from __future__ import annotations

import http.server
import json
import socket
import socketserver
import threading
import time
import urllib.error
import urllib.request
from typing import Any


class _ReuseTCPServer(socketserver.ThreadingMixIn, socketserver.TCPServer):
    allow_reuse_address = True
    daemon_threads = True


class _ReuseTCPServer6(_ReuseTCPServer):
    address_family = socket.AF_INET6


def run_http_echo(bind_ip: str, port: int, tag: str) -> None:
    """HTTP server returning client source IP, peer port, host, and tag as JSON."""
    is_v6 = ":" in bind_ip

    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self) -> None:  # noqa: N802
            body = json.dumps(
                {
                    "tag": tag,
                    "client_ip": self.client_address[0],
                    "client_port": self.client_address[1],
                    "path": self.path,
                }
            ).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def do_POST(self) -> None:  # noqa: N802
            ln = int(self.headers.get("Content-Length", "0"))
            data = self.rfile.read(ln) if ln > 0 else b""
            body = json.dumps(
                {
                    "tag": tag,
                    "client_ip": self.client_address[0],
                    "rx_bytes": len(data),
                }
            ).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, _fmt: str, *_args: Any) -> None:
            return

    cls = _ReuseTCPServer6 if is_v6 else _ReuseTCPServer
    srv = cls((bind_ip, port), Handler)
    srv.serve_forever()


def run_udp_echo(bind_ip: str, port: int, tag: str) -> None:
    """UDP echo server echoing client IP + tag + payload."""
    fam = socket.AF_INET6 if ":" in bind_ip else socket.AF_INET
    sock = socket.socket(fam, socket.SOCK_DGRAM)
    sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    sock.bind((bind_ip, port))
    while True:
        data, addr = sock.recvfrom(65535)
        reply = json.dumps(
            {
                "tag": tag,
                "client_ip": addr[0],
                "payload_len": len(data),
                "payload": data[:64].decode("utf-8", errors="replace"),
            }
        ).encode()
        sock.sendto(reply, addr)


def run_tcp_echo(bind_ip: str, port: int) -> None:
    """Stateful long-lived TCP line echo server for established-flow ACL tests."""
    is_v6 = ":" in bind_ip

    class EchoHandler(socketserver.BaseRequestHandler):
        def handle(self) -> None:
            while True:
                data = self.request.recv(4096)
                if not data:
                    break
                self.request.sendall(data)

    cls = _ReuseTCPServer6 if is_v6 else _ReuseTCPServer
    srv = cls((bind_ip, port), EchoHandler)
    srv.serve_forever()


def http_get(url: str, timeout: float = 3.0) -> dict[str, Any]:
    """Perform HTTP GET and parse JSON payload."""
    t0 = time.monotonic()
    try:
        with urllib.request.urlopen(url, timeout=timeout) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            dt_ms = round((time.monotonic() - t0) * 1000.0, 2)
            try:
                data = json.loads(raw)
            except Exception:
                data = {"raw": raw}
            return {"ok": True, "status": resp.status, "ms": dt_ms, "data": data}
    except Exception as exc:
        dt_ms = round((time.monotonic() - t0) * 1000.0, 2)
        return {"ok": False, "ms": dt_ms, "error": str(exc)}


def http_post_bytes(url: str, size: int, timeout: float = 8.0) -> dict[str, Any]:
    """Perform HTTP POST with deterministic byte payload for PMTU/throughput tests."""
    payload = b"N" * size
    req = urllib.request.Request(url, data=payload, method="POST")
    t0 = time.monotonic()
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            dt_ms = round((time.monotonic() - t0) * 1000.0, 2)
            return {"ok": True, "status": resp.status, "ms": dt_ms, "data": json.loads(raw)}
    except Exception as exc:
        dt_ms = round((time.monotonic() - t0) * 1000.0, 2)
        return {"ok": False, "ms": dt_ms, "error": str(exc)}


def udp_probe(host: str, port: int, payload: str, timeout: float = 3.0) -> dict[str, Any]:
    """Send UDP datagram and verify echoed JSON response."""
    fam = socket.AF_INET6 if ":" in host else socket.AF_INET
    sock = socket.socket(fam, socket.SOCK_DGRAM)
    sock.settimeout(timeout)
    t0 = time.monotonic()
    try:
        sock.sendto(payload.encode(), (host, port))
        rx, _addr = sock.recvfrom(65535)
        dt_ms = round((time.monotonic() - t0) * 1000.0, 2)
        return {"ok": True, "ms": dt_ms, "data": json.loads(rx.decode())}
    except Exception as exc:
        dt_ms = round((time.monotonic() - t0) * 1000.0, 2)
        return {"ok": False, "ms": dt_ms, "error": str(exc)}
    finally:
        sock.close()


def dns_a_query(server_ip: str, qname: str, qtype: int = 1, port: int = 53, timeout: float = 3.0) -> dict[str, Any]:
    """Send minimal UDP DNS query (A=1, AAAA=28) and return answer IPs/rcode."""
    import random
    import struct

    tid = random.randint(1, 65535)
    hdr = struct.pack("!HHHHHH", tid, 0x0100, 1, 0, 0, 0)
    labels = b"".join(bytes([len(p)]) + p.encode() for p in qname.rstrip(".").split(".") if p) + b"\x00"
    pkt = hdr + labels + struct.pack("!HH", qtype, 1)

    fam = socket.AF_INET6 if ":" in server_ip else socket.AF_INET
    sock = socket.socket(fam, socket.SOCK_DGRAM)
    sock.settimeout(timeout)
    try:
        sock.sendto(pkt, (server_ip, port))
        rx, _ = sock.recvfrom(4096)
        r_tid, flags, qd, an, _ns, _ar = struct.unpack("!HHHHHH", rx[:12])
        rcode = flags & 0x0F
        return {"ok": r_tid == tid and rcode == 0 and an >= 1, "rcode": rcode, "ancount": an, "len": len(rx)}
    except Exception as exc:
        return {"ok": False, "error": str(exc)}
    finally:
        sock.close()

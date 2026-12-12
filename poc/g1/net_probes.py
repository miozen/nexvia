#!/usr/bin/env python3
"""Reusable packet-level network probes for PoC-01A WSL2 isolated testing."""

from __future__ import annotations

import http.server
import json
import socket
import socketserver
import struct
import threading
import time
from typing import Any


def ip4_checksum(data: bytes) -> int:
    if len(data) % 2:
        data += b"\x00"
    total = sum(struct.unpack(f"!{len(data) // 2}H", data))
    while total >> 16:
        total = (total & 0xFFFF) + (total >> 16)
    return (~total) & 0xFFFF


def parse_mac(mac_str: str) -> bytes:
    parts = mac_str.split(":")
    if len(parts) != 6:
        raise ValueError(f"Invalid MAC address: {mac_str}")
    return bytes(int(p, 16) for p in parts)


def build_dhcp_frame(
    mac: bytes,
    xid: int,
    msg_type: int,
    req_ip: str | None = None,
    srv_ip: str | None = None,
    param_req: tuple[int, ...] = (1, 3, 6, 15, 42),
) -> bytes:
    bootp = struct.pack(
        "!BBBBIHHIIII16s64s128s",
        1,
        1,
        6,
        0,
        xid,
        0,
        0x0000,
        0,
        0,
        0,
        0,
        mac + b"\x00" * 10,
        b"",
        b"",
    )
    opts = bytearray([53, 1, msg_type])
    if req_ip:
        opts.extend([50, 4])
        opts.extend(socket.inet_aton(req_ip))
    if srv_ip:
        opts.extend([54, 4])
        opts.extend(socket.inet_aton(srv_ip))
    if param_req:
        opts.extend([55, len(param_req), *param_req])
    opts.append(255)
    payload = bootp + b"\x63\x82\x53\x63" + bytes(opts)
    if len(payload) < 300:
        payload += b"\x00" * (300 - len(payload))
    udp = struct.pack("!HHHH", 68, 67, 8 + len(payload), 0) + payload
    ip_hdr = struct.pack(
        "!BBHHHBBH4s4s",
        0x45,
        0,
        20 + len(udp),
        1,
        0,
        64,
        17,
        0,
        b"\x00\x00\x00\x00",
        b"\xff\xff\xff\xff",
    )
    ip_hdr = ip_hdr[:10] + struct.pack("!H", ip4_checksum(ip_hdr)) + ip_hdr[12:]
    eth = b"\xff\xff\xff\xff\xff\xff" + mac + struct.pack("!H", 0x0800)
    return eth + ip_hdr + udp


def parse_dhcp_frame(frame: bytes, expected_xid: int) -> tuple[str, dict[int, bytes]] | None:
    if len(frame) < 14 + 20 + 8 + 240:
        return None
    eth_type = struct.unpack("!H", frame[12:14])[0]
    if eth_type != 0x0800:
        return None
    ihl = (frame[14] & 0x0F) * 4
    if ihl < 20 or len(frame) < 14 + ihl + 8 + 240:
        return None
    if frame[14 + 9] != 17:
        return None
    sport, dport = struct.unpack("!HH", frame[14 + ihl : 14 + ihl + 4])
    if sport != 67 or dport != 68:
        return None
    bootp = frame[14 + ihl + 8 :]
    if len(bootp) < 240:
        return None
    rx_xid = struct.unpack("!I", bootp[4:8])[0]
    if rx_xid != expected_xid or bootp[236:240] != b"\x63\x82\x53\x63":
        return None
    yiaddr = socket.inet_ntoa(bootp[16:20])
    opts: dict[int, bytes] = {}
    i = 240
    while i < len(bootp):
        code = bootp[i]
        if code == 255:
            break
        if code == 0:
            i += 1
            continue
        if i + 1 >= len(bootp):
            break
        ln = bootp[i + 1]
        opts[code] = bootp[i + 2 : i + 2 + ln]
        i += 2 + ln
    return yiaddr, opts


def dhcp_dora(
    iface: str,
    mac_str: str,
    xid: int = 0x2468ACE0,
    timeout: float = 4.5,
) -> dict[str, Any]:
    """Perform real AF_PACKET DHCPv4 DORA exchange and return parsed options."""
    mac = parse_mac(mac_str)
    sock = socket.socket(socket.AF_PACKET, socket.SOCK_RAW, socket.htons(0x0003))
    try:
        sock.bind((iface, 0))
        # Enable promiscuous mode on this client AF_PACKET socket so simulated MACs receive unicast OFFER/ACK
        ifindex = socket.if_nametoindex(iface)
        sock.setsockopt(263, 1, struct.pack("IHH8s", ifindex, 1, 0, b""))
        sock.settimeout(timeout)
        sock.send(build_dhcp_frame(mac, xid, 1))

        offer_ip = None
        srv_ip = None
        offer_opts: dict[int, bytes] = {}
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            remaining = max(0.05, deadline - time.monotonic())
            sock.settimeout(remaining)
            try:
                pkt = sock.recv(2048)
            except socket.timeout:
                break
            parsed = parse_dhcp_frame(pkt, xid)
            if parsed and parsed[1].get(53) == b"\x02":
                offer_ip, offer_opts = parsed
                if 54 in offer_opts:
                    srv_ip = socket.inet_ntoa(offer_opts[54])
                break

        if not offer_ip or not srv_ip:
            return {"ok": False, "stage": "DISCOVER", "reason": "no DHCPOFFER received"}

        sock.send(build_dhcp_frame(mac, xid, 3, req_ip=offer_ip, srv_ip=srv_ip))
        ack_ip = None
        ack_opts: dict[int, bytes] = {}
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            remaining = max(0.05, deadline - time.monotonic())
            sock.settimeout(remaining)
            try:
                pkt = sock.recv(2048)
            except socket.timeout:
                break
            parsed = parse_dhcp_frame(pkt, xid)
            if parsed and parsed[1].get(53) == b"\x05":
                ack_ip, ack_opts = parsed
                break
            if parsed and parsed[1].get(53) == b"\x06":
                return {"ok": False, "stage": "REQUEST", "reason": "DHCPNAK received"}

        if ack_ip != offer_ip:
            return {"ok": False, "stage": "REQUEST", "reason": "no matching DHCPACK"}

        decoded_opts = {
            "subnet_mask": socket.inet_ntoa(ack_opts[1]) if 1 in ack_opts else None,
            "router": socket.inet_ntoa(ack_opts[3]) if 3 in ack_opts else None,
            "dns_server": socket.inet_ntoa(ack_opts[6]) if 6 in ack_opts else None,
            "domain_name": ack_opts[15].decode("utf-8", "replace") if 15 in ack_opts else None,
            "ntp_server": socket.inet_ntoa(ack_opts[42]) if 42 in ack_opts else None,
            "lease_time": struct.unpack("!I", ack_opts[51])[0] if 51 in ack_opts else None,
            "server_id": srv_ip,
        }
        return {
            "ok": True,
            "offer_ip": offer_ip,
            "ack_ip": ack_ip,
            "options": decoded_opts,
        }
    finally:
        sock.close()


def _encode_qname(name: str) -> bytes:
    out = bytearray()
    for label in name.strip(".").split("."):
        b = label.encode("ascii")
        out.append(len(b))
        out.extend(b)
    out.append(0)
    return bytes(out)


def _decode_name(msg: bytes, offset: int) -> tuple[str, int]:
    labels: list[str] = []
    jumped = False
    orig_next = offset
    seen: set[int] = set()
    while offset < len(msg):
        if offset in seen:
            break
        seen.add(offset)
        length = msg[offset]
        if length == 0:
            if not jumped:
                orig_next = offset + 1
            break
        if (length & 0xC0) == 0xC0:
            ptr = ((length & 0x3F) << 8) | msg[offset + 1]
            if not jumped:
                orig_next = offset + 2
            jumped = True
            offset = ptr
            continue
        offset += 1
        labels.append(msg[offset : offset + length].decode("ascii", "replace"))
        offset += length
    return ".".join(labels), orig_next


def dns_query(
    server_ip: str,
    qname: str,
    qtype: int = 1,
    port: int = 53,
    timeout: float = 2.0,
) -> dict[str, Any]:
    """Send a UDP DNS query (IPv4 or IPv6) and parse response answers."""
    txid = 0x4242
    header = struct.pack("!HHHHHH", txid, 0x0100, 1, 0, 0, 0)
    question = _encode_qname(qname) + struct.pack("!HH", qtype, 1)
    packet = header + question
    family = socket.AF_INET6 if ":" in server_ip else socket.AF_INET
    sock = socket.socket(family, socket.SOCK_DGRAM)
    try:
        sock.settimeout(timeout)
        sock.sendto(packet, (server_ip, port))
        resp, _ = sock.recvfrom(4096)
    except socket.timeout:
        return {"ok": False, "error": "timeout", "rcode": None, "answers": []}
    finally:
        sock.close()

    if len(resp) < 12:
        return {"ok": False, "error": "short_response", "rcode": None, "answers": []}
    rx_id, flags, qdcount, ancount, _, _ = struct.unpack("!HHHHHH", resp[:12])
    rcode = flags & 0x0F
    off = 12
    for _ in range(qdcount):
        _, off = _decode_name(resp, off)
        off += 4
    answers: list[str] = []
    for _ in range(ancount):
        _, off = _decode_name(resp, off)
        rtype, _rclass, _ttl, rdlen = struct.unpack("!HHIH", resp[off : off + 10])
        off += 10
        rdata = resp[off : off + rdlen]
        off += rdlen
        if rtype == 1 and rdlen == 4:
            answers.append(socket.inet_ntop(socket.AF_INET, rdata))
        elif rtype == 28 and rdlen == 16:
            answers.append(socket.inet_ntop(socket.AF_INET6, rdata))
    return {"ok": rcode == 0, "rcode": rcode, "txid_match": rx_id == txid, "answers": answers}


def run_mock_dns_upstream(
    bind_ip: str,
    port: int,
    records_file: str,
    log_file: str,
) -> None:
    """Run an authoritative/upstream UDP DNS responder that logs every query."""
    records = json.loads(open(records_file, encoding="utf-8").read())
    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    sock.bind((bind_ip, port))
    while True:
        data, addr = sock.recvfrom(2048)
        if len(data) < 12:
            continue
        txid, flags, _qd, _, _, _ = struct.unpack("!HHHHHH", data[:12])
        qname, off = _decode_name(data, 12)
        qtype, qclass = struct.unpack("!HH", data[off : off + 4])
        qend = off + 4
        with open(log_file, "a", encoding="utf-8") as lf:
            lf.write(json.dumps({"qname": qname.lower(), "qtype": qtype}) + "\n")

        key = f"{qname.lower()}:{qtype}"
        ans_bytes = b""
        ancount = 0
        rcode = 0
        if key in records:
            ip_val = records[key]
            rdata = socket.inet_pton(
                socket.AF_INET6 if qtype == 28 else socket.AF_INET, ip_val
            )
            ans_bytes = struct.pack("!HHHIH", 0xC00C, qtype, qclass, 60, len(rdata)) + rdata
            ancount = 1
        else:
            rcode = 3  # NXDOMAIN
        resp_flags = 0x8180 | (flags & 0x0100) | rcode
        hdr = struct.pack("!HHHHHH", txid, resp_flags, 1, ancount, 0, 0)
        sock.sendto(hdr + data[12:qend] + ans_bytes, addr)


def run_http_echo(bind_ip: str, port: int, tag: str) -> None:
    """Run a dual-stack or IPv4 HTTP echo server reporting observed peer IP."""

    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self) -> None:  # noqa: N802
            body = json.dumps(
                {
                    "server_tag": tag,
                    "path": self.path,
                    "peer_ip": self.client_address[0],
                    "peer_port": self.client_address[1],
                }
            ).encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, format: str, *args: Any) -> None:  # noqa: A002
            return

    class DualHTTPServer(socketserver.ThreadingMixIn, http.server.HTTPServer):
        address_family = socket.AF_INET6 if ":" in bind_ip else socket.AF_INET
        allow_reuse_address = True

    srv = DualHTTPServer((bind_ip, port), Handler)
    srv.serve_forever()


def run_tcp_echo(bind_ip: str, port: int) -> None:
    """Run a multi-client TCP echo server for established-connection ACL tests."""
    family = socket.AF_INET6 if ":" in bind_ip else socket.AF_INET
    srv = socket.socket(family, socket.SOCK_STREAM)
    srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind((bind_ip, port))
    srv.listen(16)

    def handle(conn: socket.socket) -> None:
        try:
            while True:
                chunk = conn.recv(1024)
                if not chunk:
                    break
                conn.sendall(chunk)
        except OSError:
            pass
        finally:
            conn.close()

    while True:
        conn, _ = srv.accept()
        threading.Thread(target=handle, args=(conn,), daemon=True).start()


def capture_syn_mss(iface: str, dport: int, duration: float = 2.0) -> list[int]:
    """Capture incoming TCP SYN MSS options on an interface."""
    sock = socket.socket(socket.AF_PACKET, socket.SOCK_RAW, socket.htons(0x0003))
    sock.bind((iface, 0))
    sock.settimeout(duration)
    mss_values: list[int] = []
    deadline = time.monotonic() + duration
    try:
        while time.monotonic() < deadline:
            sock.settimeout(max(0.05, deadline - time.monotonic()))
            try:
                frame = sock.recv(2048)
            except socket.timeout:
                break
            if len(frame) < 14 + 20 + 20:
                continue
            if struct.unpack("!H", frame[12:14])[0] != 0x0800:
                continue
            ihl = (frame[14] & 0x0F) * 4
            if frame[14 + 9] != 6 or len(frame) < 14 + ihl + 20:
                continue
            tcp_off = 14 + ihl
            _, rx_dport, _, _, doff_flags = struct.unpack("!HHIIH", frame[tcp_off : tcp_off + 14])
            data_off = ((doff_flags >> 12) & 0x0F) * 4
            flags = doff_flags & 0x3F
            is_syn = (flags & 0x02) != 0 and (flags & 0x10) == 0
            if rx_dport != dport or not is_syn or data_off <= 20:
                continue
            opts = frame[tcp_off + 20 : tcp_off + data_off]
            i = 0
            while i < len(opts):
                kind = opts[i]
                if kind == 0:
                    break
                if kind == 1:
                    i += 1
                    continue
                if i + 1 >= len(opts):
                    break
                olen = opts[i + 1]
                if olen < 2 or i + olen > len(opts):
                    break
                if kind == 2 and olen == 4:
                    mss_values.append(struct.unpack("!H", opts[i + 2 : i + 4])[0])
                i += olen
            if mss_values:
                break
    finally:
        sock.close()
    return mss_values


def probe_icmpv6_ra(iface: str, timeout: float = 3.0) -> dict[str, Any]:
    """Send an ICMPv6 Router Solicitation and parse the received Router Advertisement."""
    ifidx = socket.if_nametoindex(iface)
    sock = socket.socket(socket.AF_INET6, socket.SOCK_RAW, socket.IPPROTO_ICMPV6)
    try:
        sock.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_MULTICAST_HOPS, 255)
        sock.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_UNICAST_HOPS, 255)
        sock.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_MULTICAST_IF, struct.pack("I", ifidx))
        sock.settimeout(timeout)
        rs = struct.pack("!BBHI", 133, 0, 0, 0)
        sock.sendto(rs, ("ff02::2", 0, 0, ifidx))

        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            sock.settimeout(max(0.05, deadline - time.monotonic()))
            try:
                pkt, addr = sock.recvfrom(1500)
            except socket.timeout:
                break
            if not pkt or pkt[0] != 134 or len(pkt) < 16:
                continue
            ra_flags = pkt[5]
            prefixes: list[dict[str, Any]] = []
            rdnss: list[str] = []
            off = 16
            while off + 2 <= len(pkt):
                otype, olen = pkt[off], pkt[off + 1]
                if olen == 0 or off + olen * 8 > len(pkt):
                    break
                if otype == 3 and olen == 4:
                    plen = pkt[off + 2]
                    pflags = pkt[off + 3]
                    pfx = socket.inet_ntop(socket.AF_INET6, pkt[off + 16 : off + 32])
                    prefixes.append(
                        {
                            "prefix": f"{pfx}/{plen}",
                            "on_link": bool(pflags & 0x80),
                            "autonomous": bool(pflags & 0x40),
                        }
                    )
                elif otype == 25 and olen >= 3:
                    for k in range((olen - 1) // 2):
                        srv = socket.inet_ntop(
                            socket.AF_INET6, pkt[off + 8 + k * 16 : off + 24 + k * 16]
                        )
                        rdnss.append(srv)
                off += olen * 8
            return {
                "ok": True,
                "src": addr[0],
                "managed": bool(ra_flags & 0x80),
                "other": bool(ra_flags & 0x40),
                "prefixes": prefixes,
                "rdnss": rdnss,
            }
        return {"ok": False, "reason": "no RA received"}
    finally:
        sock.close()

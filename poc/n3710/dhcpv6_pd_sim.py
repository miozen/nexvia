#!/usr/bin/env python3
"""Minimal RFC 8415 DHCPv6 IA_PD/IA_NA + ICMPv6 RA responder for PoC-01V/H on nexvia_isp.

Runs on an isolated interface (e.g. `enp2s0` inside `nexvia_isp` netns).
Supports /56 and /64 prefix delegation plus dynamic prefix rotation (deprecating old prefix
with preferred_lft=0 upon rotation).
"""

from __future__ import annotations

import argparse
import ipaddress
import json
import os
import select
import signal
import socket
import struct
import sys
import time
from pathlib import Path
from typing import Any

SOLICIT = 1
ADVERTISE = 2
REQUEST = 3
CONFIRM = 4
RENEW = 5
REBIND = 6
REPLY = 7
RELEASE = 8

OPT_CLIENTID = 1
OPT_SERVERID = 2
OPT_IA_NA = 3
OPT_IAADDR = 5
OPT_ORO = 6
OPT_PREFERENCE = 7
OPT_DNS_SERVERS = 23
OPT_IA_PD = 25
OPT_IAPREFIX = 26


def _mac_bytes(ifname: str) -> bytes:
    mac_str = Path(f"/sys/class/net/{ifname}/address").read_text(encoding="utf-8").strip()
    return bytes(int(x, 16) for x in mac_str.split(":"))


def _get_link_local(ifname: str) -> bytes:
    # Compute EUI-64 link-local fe80::... or read from /proc/net/if_inet6
    raw = Path("/proc/net/if_inet6").read_text(encoding="utf-8")
    for line in raw.splitlines():
        parts = line.split()
        if len(parts) >= 6 and parts[5] == ifname and parts[0].startswith("fe80"):
            return bytes.fromhex(parts[0])
    raise RuntimeError(f"No fe80:: address found on {ifname}")


def _build_ra_packet(mac: bytes, rdnss_addr: bytes | None = None) -> bytes:
    # ICMPv6 Router Advertisement (type=134, code=0, chksum=0 filled by kernel)
    # Flags=0xC0 (M=1 Managed, O=1 OtherConfig), RouterLifetime=1800s
    # Option 1: Source Link-Layer Address (type=1, len=1, 6B MAC)
    opt_slla = struct.pack("!BB6s", 1, 1, mac)
    opts = opt_slla
    if rdnss_addr is not None:
        # Option 25: RDNSS (type=25, len=3 (24 bytes), reserved=0, lifetime=600, 16B IPv6)
        opts += struct.pack("!BBHI16s", 25, 3, 0, 600, rdnss_addr)
    # 16 bytes RA header + opts
    ra_hdr = struct.pack("!BBHBBHII", 134, 0, 0, 64, 0xC0, 1800, 0, 0)
    return ra_hdr + opts


def _parse_options(buf: bytes) -> dict[int, list[bytes]]:
    opts: dict[int, list[bytes]] = {}
    pos = 0
    while pos + 4 <= len(buf):
        code, length = struct.unpack("!HH", buf[pos : pos + 4])
        pos += 4
        val = buf[pos : pos + length]
        pos += length
        opts.setdefault(code, []).append(val)
    return opts


def _pack_opt(code: int, payload: bytes) -> bytes:
    return struct.pack("!HH", code, len(payload)) + payload


def _build_ia_pd_opt(iaid: int, active_prefix: str, deprecated_prefix: str | None) -> bytes:
    net_act = ipaddress.IPv6Network(active_prefix, strict=True)
    sub = _pack_opt(
        OPT_IAPREFIX,
        struct.pack("!IIB16s", 60, 120, net_act.prefixlen, net_act.network_address.packed),
    )
    if deprecated_prefix and deprecated_prefix != active_prefix:
        net_dep = ipaddress.IPv6Network(deprecated_prefix, strict=True)
        sub += _pack_opt(
            OPT_IAPREFIX,
            struct.pack("!IIB16s", 0, 30, net_dep.prefixlen, net_dep.network_address.packed),
        )
    return _pack_opt(OPT_IA_PD, struct.pack("!III", iaid, 15, 40) + sub)


def _build_ia_na_opt(iaid: int, wan_addr: str) -> bytes:
    addr_bytes = ipaddress.IPv6Address(wan_addr).packed
    sub = _pack_opt(OPT_IAADDR, struct.pack("!16sII", addr_bytes, 120, 240))
    return _pack_opt(OPT_IA_NA, struct.pack("!III", iaid, 60, 100) + sub)


def main() -> int:
    parser = argparse.ArgumentParser(description="DHCPv6 IA_PD + RA simulator")
    parser.add_argument("--iface", required=True)
    parser.add_argument("--prefix", required=True, help="Active delegated IPv6 prefix, e.g. 2001:db8:5600::/56")
    parser.add_argument("--wan-addr", default="2001:db8:ff00::20")
    parser.add_argument("--dns", default="2001:db8:ff00::1")
    parser.add_argument("--state-file", type=Path, help="Optional JSON file specifying active/deprecated prefix")
    parser.add_argument("--log-file", type=Path)
    args = parser.parse_args()

    ifidx = socket.if_nametoindex(args.iface)
    mac = _mac_bytes(args.iface)
    server_duid = struct.pack("!HH6s", 3, 1, mac)
    ll_addr = _get_link_local(args.iface)

    # ICMPv6 socket for RA/RS
    icmp_sock = socket.socket(socket.AF_INET6, socket.SOCK_RAW, socket.IPPROTO_ICMPV6)
    icmp_sock.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_MULTICAST_IF, struct.pack("I", ifidx))
    icmp_sock.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_MULTICAST_HOPS, 255)
    icmp_sock.setsockopt(socket.SOL_SOCKET, socket.SO_BINDTODEVICE, args.iface.encode() + b"\0")
    # Filter only Router Solicitation (133)
    filt = bytearray(32)
    for idx_t in range(32):
        filt[idx_t] = 0xFF
    # Clear bit for type 133 (ICMP6_FILTER_SETPASS)
    filt[133 >> 3] &= ~(1 << (133 & 7))
    icmp_sock.setsockopt(socket.IPPROTO_ICMPV6, 1, bytes(filt))

    # DHCPv6 UDP/547 socket
    udp_sock = socket.socket(socket.AF_INET6, socket.SOCK_DGRAM)
    udp_sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    udp_sock.setsockopt(socket.SOL_SOCKET, socket.SO_BINDTODEVICE, args.iface.encode() + b"\0")
    udp_sock.bind(("::", 547))
    mreq = socket.inet_pton(socket.AF_INET6, "ff02::1:2") + struct.pack("I", ifidx)
    udp_sock.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_JOIN_GROUP, mreq)

    running = True

    def _stop(_sig: int, _frm: Any) -> None:
        nonlocal running
        running = False

    signal.signal(signal.SIGTERM, _stop)
    signal.signal(signal.SIGINT, _stop)

    events: list[dict[str, Any]] = []
    dns_bytes = ipaddress.IPv6Address(args.dns).packed
    ra_pkt = _build_ra_packet(mac, dns_bytes)
    last_ra = 0.0

    def _cur_prefixes() -> tuple[str, str | None]:
        if args.state_file and args.state_file.is_file():
            try:
                st = json.loads(args.state_file.read_text(encoding="utf-8"))
                return st.get("active_prefix", args.prefix), st.get("deprecated_prefix")
            except Exception:
                pass
        return args.prefix, None

    def _flush_log() -> None:
        if args.log_file:
            args.log_file.write_text(
                json.dumps({"events": events, "ll_addr": str(ipaddress.IPv6Address(ll_addr))}, indent=2),
                encoding="utf-8",
            )

    while running:
        now = time.monotonic()
        if now - last_ra >= 2.0:
            icmp_sock.sendto(ra_pkt, ("ff02::1", 0, 0, ifidx))
            last_ra = now

        rlist, _, _ = select.select([icmp_sock, udp_sock], [], [], 0.5)
        for sock in rlist:
            if sock is icmp_sock:
                data, peer = icmp_sock.recvfrom(1500)
                if data and data[0] == 133:
                    icmp_sock.sendto(ra_pkt, ("ff02::1", 0, 0, ifidx))
                    events.append({"t": round(time.time(), 2), "kind": "RS->RA", "peer": peer[0]})
                    _flush_log()
            elif sock is udp_sock:
                data, peer = udp_sock.recvfrom(4096)
                if len(data) < 4:
                    continue
                msg_type = data[0]
                txid = data[1:4]
                opts = _parse_options(data[4:])
                client_ids = opts.get(OPT_CLIENTID, [])
                if not client_ids:
                    continue
                if msg_type == SOLICIT:
                    reply_type = ADVERTISE
                elif msg_type in (REQUEST, RENEW, REBIND, CONFIRM, RELEASE):
                    reply_type = REPLY
                else:
                    continue

                active_prefix, deprecated_prefix = _cur_prefixes()
                resp_opts = (
                    _pack_opt(OPT_CLIENTID, client_ids[0])
                    + _pack_opt(OPT_SERVERID, server_duid)
                    + _pack_opt(OPT_PREFERENCE, b"\xff")
                    + _pack_opt(OPT_DNS_SERVERS, dns_bytes)
                )
                for raw_iana in opts.get(OPT_IA_NA, []):
                    if len(raw_iana) >= 12:
                        iaid = struct.unpack("!I", raw_iana[:4])[0]
                        resp_opts += _build_ia_na_opt(iaid, args.wan_addr)
                for raw_iapd in opts.get(OPT_IA_PD, []):
                    if len(raw_iapd) >= 12:
                        iaid = struct.unpack("!I", raw_iapd[:4])[0]
                        resp_opts += _build_ia_pd_opt(iaid, active_prefix, deprecated_prefix)

                pkt = bytes([reply_type]) + txid + resp_opts
                udp_sock.sendto(pkt, (peer[0], peer[1], 0, ifidx))
                events.append(
                    {
                        "t": round(time.time(), 2),
                        "kind": f"DHCPv6_{msg_type}->{reply_type}",
                        "peer": peer[0],
                        "active_prefix": active_prefix,
                        "deprecated_prefix": deprecated_prefix,
                    }
                )
                _flush_log()

    icmp_sock.close()
    udp_sock.close()
    _flush_log()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

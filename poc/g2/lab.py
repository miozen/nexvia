#!/usr/bin/env python3
"""Isolated unprivileged network-namespace topology manager for PoC-02 (WSL2 W).

Namespaces (all ephemeral inside `unshare -Urn`):
  - ns_wan1:  ISP1 upstream (198.51.100.0/24, 192.168.100.0/24 modem, 2001:db8:100::/64)
              + CN targets (223.5.5.10, 240e:100::10)
              + Foreign targets (198.51.200.10, 2001:db8:200::10)
              + Secondary-direct targets (198.51.200.99, 2001:db8:200::99)
              + Proxy upstream #1 (198.51.200.50:1080 / 2001:db8:200::50:1080)
  - ns_wan2:  ISP2 upstream (203.0.113.0/24, 2001:db8:201::/64)
              + Proxy upstream #2 (203.0.113.50:1080)
              + Foreign reachability & external inbound test client (203.0.113.10, 2001:db8:201::10)
  - ns_dut:   Simulated Nexvia Debian router DUT (nftables base+nat+divert + RPDB tables 201/202/100)
  - ns_proxy: Isolated Plan A proxy netns (`eth_in` <-> `px_in`, `eth_out` <-> `px_out`)
              running official sing-box TUN core
  - ns_cli1:  LAN1 client #1 (10.10.10.101/24, 2001:db8:100:10::101/64)
  - ns_cli1b: LAN1 client #2 (10.10.10.102/24, 2001:db8:100:10::102/64)
  - ns_cli2:  LAN2 client    (10.10.20.101/24, 2001:db8:100:20::101/64)
"""

from __future__ import annotations

import atexit
import json
import os
import shutil
import signal
import subprocess
import tempfile
import time
from pathlib import Path
from typing import Any


def build_dut_base_nft() -> str:
    return """
table inet nexvia_base {
  chain input {
    type filter hook input priority 0; policy drop;
    iifname "lo" accept
    ct state established,related accept
    ct state invalid drop
    icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, nd-router-solicit, packet-too-big, time-exceeded, parameter-problem } accept
    ip6 saddr fe80::/10 icmpv6 type echo-request accept

    iifname { "wan0", "wan1" } tcp dport { 22, 80, 443, 8443 } drop
    iifname { "wan0", "wan1" } udp dport { 53, 67 } drop
    iifname { "wan0", "wan1" } icmp type echo-request drop
    iifname { "wan0", "wan1" } icmpv6 type echo-request drop

    iifname "br_lan1" tcp dport { 53, 8443 } accept
    iifname "br_lan1" udp dport { 53, 67 } accept
    iifname "br_lan1" icmp type echo-request accept
    iifname "br_lan1" icmpv6 type echo-request accept

    iifname "br_lan2" tcp dport 53 accept
    iifname "br_lan2" udp dport { 53, 67 } accept
    iifname "br_lan2" icmp type echo-request accept
    iifname "br_lan2" icmpv6 type echo-request accept

    iifname { "px_in", "px_out" } icmp type echo-request accept
    iifname { "px_in", "px_out" } icmpv6 type echo-request accept
  }

  chain forward {
    type filter hook forward priority 0; policy drop;
    # ACL deny hooks go BEFORE established,related so denials terminate existing flows immediately
    jump acl_pre_deny
    ct state established,related accept
    ct state invalid drop
    icmp type { destination-unreachable, time-exceeded, parameter-problem } accept
    icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, packet-too-big, time-exceeded, parameter-problem, echo-request, echo-reply } accept
    jump acl_explicit_allow

    # LAN -> WAN or LAN -> Plan A proxy ingress (`px_in`)
    iifname { "br_lan1", "br_lan2" } oifname { "wan0", "wan1", "px_in" } accept
    # Plan A proxy outer egress (`px_out`) ONLY to WAN, never back into `px_in` or LAN
    iifname "px_out" oifname { "wan0", "wan1" } accept
  }

  chain acl_pre_deny {
  }

  chain acl_explicit_allow {
  }
}

table inet nexvia_nat {
  chain prerouting {
    type nat hook prerouting priority -100; policy accept;
    jump dnat_rules
  }

  chain dnat_rules {
  }

  chain postrouting {
    type nat hook postrouting priority 100; policy accept;
    jump snat_exempt
    # Modem management explicit source NAT so modem subnet sees 192.168.100.2
    oifname "wan0" ip daddr 192.168.100.0/24 snat ip to 192.168.100.2
    # Native IPv4 masquerade for direct LAN and Plan A IPv4 outer traffic (`px_out`).
    # IPv6 intentionally uses native GUA PD prefixes without NAT66.
    oifname { "wan0", "wan1" } ip saddr { 10.10.10.0/24, 10.10.20.0/24, 10.250.1.0/30 } masquerade
    jump hairpin_nat
  }

  chain snat_exempt {
  }

  chain hairpin_nat {
  }
}

table inet nexvia_divert {
  counter cnt_protected {}
  counter cnt_inbound_bypass {}
  counter cnt_cn_direct {}
  counter cnt_px_divert_v4 {}
  counter cnt_px_divert_v6 {}
  counter cnt_px_outer {}
  counter cnt_paused_direct {}
  counter cnt_fallback_direct {}

  set cn_v4 {
    type ipv4_addr
    flags interval
    auto-merge
    elements = { 223.5.5.0/24 }
  }

  set cn_v6 {
    type ipv6_addr
    flags interval
    auto-merge
    elements = { 240e:100::/32 }
  }

  set paused_clients_v4 {
    type ipv4_addr
  }

  set direct_clients_v4 {
    type ipv4_addr
  }

  set wan2_pin_v4 {
    type ipv4_addr
  }

  chain pre_ingress_sanitize {
    type filter hook prerouting priority -150; policy accept;
    # Mark spoofing protection: wipe any mark before classification/conntrack restore
    meta mark set 0
    # Tag new inbound connections from WAN1 (0x101) / WAN2 (0x102) so LAN replies bind back to ingress WAN
    iifname "wan0" ct state new ct mark set 0x101
    iifname "wan1" ct state new ct mark set 0x102
  }

  chain post_dnat_classify {
    # Runs at priority -90 (after DNAT -100, before Linux route lookup)
    type filter hook prerouting priority -90; policy accept;

    # 1. Proxy outer traffic from `px_out` NEVER re-enters `px_in`
    iifname "px_out" counter name "cnt_px_outer" jump px_outer_route
    iifname "px_out" return

    # 2. Only classify LAN ingress below
    iifname != { "br_lan1", "br_lan2" } return

    # 3. Inbound WAN return path bound by ct mark -> bypass TUN, restore ingress WAN mark
    ct mark 0x101 counter name "cnt_inbound_bypass" meta mark set 0x10 return
    ct mark 0x102 counter name "cnt_inbound_bypass" meta mark set 0x20 return

    # 4. Protected paths: local DUT, DNAT hairpin, RFC1918/modem/link-local/multicast/ULA -> native direct
    ip daddr { 198.51.100.2, 203.0.113.2, 192.168.100.2 } counter name "cnt_protected" meta mark set 0x10 return
    ip6 daddr { 2001:db8:100::2, 2001:db8:201::2 } counter name "cnt_protected" meta mark set 0x10 return
    ct status dnat counter name "cnt_protected" meta mark set 0 return
    ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255 } counter name "cnt_protected" meta mark set 0x10 return
    ip6 daddr { fe80::/10, fc00::/7, ff00::/8, ::1/128, 2001:db8:100:10::/64, 2001:db8:100:20::/64 } counter name "cnt_protected" meta mark set 0x10 return

    # 5. Per-client strict WAN2 / manual pause or bypass -> direct without TUN
    ip saddr @wan2_pin_v4 counter name "cnt_cn_direct" meta mark set 0x20 return
    ip saddr @paused_clients_v4 counter name "cnt_paused_direct" meta mark set 0x10 return
    ip saddr @direct_clients_v4 counter name "cnt_cn_direct" meta mark set 0x10 return

    # 6. First-stage CN direct match -> native WAN without entering TUN
    ip daddr @cn_v4 counter name "cnt_cn_direct" meta mark set 0x10 return
    ip6 daddr @cn_v6 counter name "cnt_cn_direct" meta mark set 0x10 return

    # 7. Non-CN traffic -> hand off to family diversion chains (TUN vs single-family fallback)
    meta nfproto ipv4 jump divert_v4
    meta nfproto ipv6 jump divert_v6
  }

  chain divert_v4 {
    counter name "cnt_px_divert_v4" meta mark set 0x50
  }

  chain divert_v6 {
    counter name "cnt_px_divert_v6" meta mark set 0x50
  }

  chain px_outer_route {
    # Proxy outer defaults to WAN1 (0x10); strict WAN2 outer server routed to WAN2 (0x20)
    ip daddr 203.0.113.50 meta mark set 0x20 return
    meta mark set 0x10
  }
}
"""


class IsolatedG2Lab:
    def __init__(self, timeout_seconds: int = 180) -> None:
        self.tmpdir = Path(tempfile.mkdtemp(prefix="nexvia_g2_lab_"))
        self.holders: dict[str, subprocess.Popen[bytes]] = {}
        self.daemons: list[subprocess.Popen[Any]] = []
        self._cleaned = False
        self._timeout_seconds = timeout_seconds

        atexit.register(self.cleanup)
        signal.signal(signal.SIGTERM, self._on_signal)
        signal.signal(signal.SIGINT, self._on_signal)

    def _on_signal(self, signum: int, _frame: Any) -> None:
        self.cleanup()
        raise SystemExit(128 + signum)

    def cleanup(self) -> None:
        if self._cleaned:
            return
        self._cleaned = True
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
        signal.signal(signal.SIGINT, signal.SIG_IGN)
        for proc in reversed(self.daemons):
            try:
                if proc.poll() is None:
                    proc.terminate()
            except Exception:
                pass
        deadline = time.monotonic() + 1.5
        for proc in reversed(self.daemons):
            try:
                rem = max(0.05, deadline - time.monotonic())
                proc.wait(timeout=rem)
            except Exception:
                try:
                    proc.kill()
                except Exception:
                    pass
        for proc in self.holders.values():
            try:
                if proc.poll() is None:
                    proc.kill()
                    proc.wait(timeout=1.0)
            except Exception:
                pass
        shutil.rmtree(self.tmpdir, ignore_errors=True)

    def _ns_pid(self, name: str) -> int:
        return self.holders[name].pid

    def run_host(self, cmd: list[str] | str, check: bool = True, timeout: float = 20.0) -> subprocess.CompletedProcess[str]:
        if isinstance(cmd, str):
            return subprocess.run(["bash", "-c", cmd], capture_output=True, text=True, check=check, timeout=timeout)
        return subprocess.run(cmd, capture_output=True, text=True, check=check, timeout=timeout)

    def run_in(self, ns_name: str, cmd: list[str] | str, check: bool = True, timeout: float = 20.0) -> subprocess.CompletedProcess[str]:
        pid = self._ns_pid(ns_name)
        prefix = ["nsenter", "-t", str(pid), "-n"]
        if isinstance(cmd, str):
            full = prefix + ["bash", "-c", cmd]
        else:
            full = prefix + cmd
        res = subprocess.run(full, capture_output=True, text=True, check=False, timeout=timeout)
        if check and res.returncode != 0:
            raise RuntimeError(f"run_in({ns_name}) rc={res.returncode}:\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
        return res

    def spawn_in(self, ns_name: str, cmd: list[str], log_path: Path | None = None) -> subprocess.Popen[Any]:
        pid = self._ns_pid(ns_name)
        stdout_tgt = open(log_path, "w") if log_path else subprocess.DEVNULL
        proc = subprocess.Popen(
            ["nsenter", "-t", str(pid), "-n", *cmd],
            stdin=subprocess.DEVNULL,
            stdout=stdout_tgt,
            stderr=subprocess.STDOUT if log_path else subprocess.DEVNULL,
            text=bool(log_path),
        )
        self.daemons.append(proc)
        return proc

    def load_nft(self, ns_name: str, rules_text: str) -> None:
        pid = self._ns_pid(ns_name)
        res = subprocess.run(
            ["nsenter", "-t", str(pid), "-n", "nft", "-f", "-"],
            input=rules_text,
            capture_output=True,
            text=True,
            check=False,
            timeout=15,
        )
        if res.returncode != 0:
            raise RuntimeError(f"nft failed in {ns_name} (rc={res.returncode}):\n{res.stderr}\nINPUT:\n{rules_text}")

    def get_divert_counters(self) -> dict[str, int]:
        res = self.run_in("ns_dut", ["nft", "-j", "list", "counters", "table", "inet", "nexvia_divert"])
        data = json.loads(res.stdout)
        out: dict[str, int] = {}
        for item in data.get("nftables", []):
            cnt = item.get("counter")
            if cnt and "name" in cnt:
                out[cnt["name"]] = int(cnt.get("packets", 0))
        return out

    def setup(self) -> None:
        ns_names = ["ns_wan1", "ns_wan2", "ns_dut", "ns_proxy", "ns_cli1", "ns_cli1b", "ns_cli2"]
        for name in ns_names:
            self.holders[name] = subprocess.Popen(
                ["unshare", "-n", "sleep", str(self._timeout_seconds)],
                stdin=subprocess.DEVNULL,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
            )
        time.sleep(0.15)
        for name in ns_names:
            deadline = time.monotonic() + 3.0
            while time.monotonic() < deadline:
                if Path(f"/proc/{self._ns_pid(name)}/ns/net").exists():
                    break
                time.sleep(0.05)

        p = {n: self._ns_pid(n) for n in ns_names}
        self.run_host(
            f"""
            set -e
            ip link add wan0 type veth peer name eth_wan1
            ip link set wan0 netns {p['ns_dut']}; ip link set eth_wan1 netns {p['ns_wan1']}

            ip link add wan1 type veth peer name eth_wan2
            ip link set wan1 netns {p['ns_dut']}; ip link set eth_wan2 netns {p['ns_wan2']}

            ip link add lan1_a type veth peer name eth_cli1
            ip link set lan1_a netns {p['ns_dut']}; ip link set eth_cli1 netns {p['ns_cli1']}

            ip link add lan1_b type veth peer name eth_cli1b
            ip link set lan1_b netns {p['ns_dut']}; ip link set eth_cli1b netns {p['ns_cli1b']}

            ip link add lan2_a type veth peer name eth_cli2
            ip link set lan2_a netns {p['ns_dut']}; ip link set eth_cli2 netns {p['ns_cli2']}

            ip link add px_in type veth peer name eth_in
            ip link set px_in netns {p['ns_dut']}; ip link set eth_in netns {p['ns_proxy']}

            ip link add px_out type veth peer name eth_out
            ip link set px_out netns {p['ns_dut']}; ip link set eth_out netns {p['ns_proxy']}
            """
        )

        # ns_wan1 (ISP1)
        self.run_in(
            "ns_wan1",
            """
            set -e
            ip link set lo up
            ip addr add 198.51.100.1/24 dev eth_wan1
            ip addr add 192.168.100.1/24 dev eth_wan1
            ip addr add 198.51.100.50/24 dev eth_wan1
            ip addr add 2001:db8:100::1/64 dev eth_wan1 nodad
            ip addr add 223.5.5.10/32 dev lo
            ip addr add 198.51.200.10/32 dev lo
            ip addr add 198.51.200.50/32 dev lo
            ip addr add 198.51.200.99/32 dev lo
            ip addr add 240e:100::10/128 dev lo nodad
            ip addr add 2001:db8:200::10/128 dev lo nodad
            ip addr add 2001:db8:200::50/128 dev lo nodad
            ip addr add 2001:db8:200::99/128 dev lo nodad
            ip link set eth_wan1 up
            sysctl -qw net.ipv4.ip_forward=1
            sysctl -qw net.ipv6.conf.all.forwarding=1
            ip -6 route replace 2001:db8:100::/56 via 2001:db8:100::2 dev eth_wan1
            """,
        )

        # ns_wan2 (ISP2)
        self.run_in(
            "ns_wan2",
            """
            set -e
            ip link set lo up
            ip addr add 203.0.113.1/24 dev eth_wan2
            ip addr add 203.0.113.10/24 dev eth_wan2
            ip addr add 2001:db8:201::1/64 dev eth_wan2 nodad
            ip addr add 2001:db8:201::10/64 dev eth_wan2 nodad
            ip addr add 203.0.113.50/32 dev lo
            ip addr add 198.51.200.10/32 dev lo
            ip addr add 2001:db8:200::10/128 dev lo nodad
            ip link set eth_wan2 up
            sysctl -qw net.ipv4.ip_forward=1
            sysctl -qw net.ipv6.conf.all.forwarding=1
            ip -6 route replace 2001:db8:100::/56 via 2001:db8:201::2 dev eth_wan2
            """,
        )

        # ns_dut: configure bridges, WANs, Plan A veths, base nftables, and RPDB BEFORE enabling forwarding
        self.run_in(
            "ns_dut",
            """
            set -e
            ip link set lo up
            ip link add br_lan1 type bridge
            ip link set lan1_a master br_lan1
            ip link set lan1_b master br_lan1
            ip link add br_lan2 type bridge
            ip link set lan2_a master br_lan2

            ip addr add 10.10.10.1/24 dev br_lan1
            ip addr add 2001:db8:100:10::1/64 dev br_lan1 nodad
            ip addr add 10.10.20.1/24 dev br_lan2
            ip addr add 2001:db8:100:20::1/64 dev br_lan2 nodad

            ip addr add 198.51.100.2/24 dev wan0
            ip addr add 192.168.100.2/24 dev wan0
            ip addr add 2001:db8:100::2/64 dev wan0 nodad

            ip addr add 203.0.113.2/24 dev wan1
            ip addr add 2001:db8:201::2/64 dev wan1 nodad

            ip addr add 10.250.0.1/30 dev px_in
            ip addr add 2001:db8:100:f0::1/64 dev px_in nodad
            ip addr add 10.250.1.1/30 dev px_out
            ip addr add 2001:db8:100:ff::1/64 dev px_out nodad

            for dev in br_lan1 lan1_a lan1_b br_lan2 lan2_a wan0 wan1 px_in px_out; do
              ip link set "$dev" up
            done
            """,
        )
        self.load_nft("ns_dut", build_dut_base_nft())
        self.run_in(
            "ns_dut",
            """
            set -e
            sysctl -qw net.ipv4.conf.all.rp_filter=0
            sysctl -qw net.ipv4.conf.default.rp_filter=0
            for d in all wan0 wan1 px_in px_out br_lan1 br_lan2; do
              sysctl -qw net.ipv4.conf.$d.rp_filter=0 || true
            done
            sysctl -qw net.ipv4.ip_forward=1
            sysctl -qw net.ipv6.conf.all.forwarding=1
            sysctl -qw net.ipv6.conf.wan0.keep_addr_on_down=1
            sysctl -qw net.ipv6.conf.wan1.keep_addr_on_down=1

            # Main routing defaults to WAN1
            ip route replace default via 198.51.100.1 dev wan0 metric 100
            ip route replace default via 203.0.113.1 dev wan1 metric 200
            ip -6 route replace default via 2001:db8:100::1 dev wan0 metric 100
            ip -6 route replace default via 2001:db8:201::1 dev wan1 metric 200

            # Multi-WAN strict routing tables (201 = WAN1, 202 = WAN2)
            ip route replace default via 198.51.100.1 dev wan0 table 201
            ip route replace 10.10.10.0/24 dev br_lan1 table 201
            ip route replace 10.10.20.0/24 dev br_lan2 table 201
            ip route replace 10.250.0.0/30 dev px_in table 201
            ip route replace 10.250.1.0/30 dev px_out table 201

            ip route replace default via 203.0.113.1 dev wan1 table 202
            ip route replace 10.10.10.0/24 dev br_lan1 table 202
            ip route replace 10.10.20.0/24 dev br_lan2 table 202
            ip route replace 10.250.0.0/30 dev px_in table 202
            ip route replace 10.250.1.0/30 dev px_out table 202

            ip -6 route replace default via 2001:db8:100::1 dev wan0 table 201
            ip -6 route replace 2001:db8:100:10::/64 dev br_lan1 table 201
            ip -6 route replace 2001:db8:100:ff::/64 dev px_out table 201

            ip -6 route replace default via 2001:db8:201::1 dev wan1 table 202
            ip -6 route replace 2001:db8:100:10::/64 dev br_lan1 table 202
            ip -6 route replace 2001:db8:100:ff::/64 dev px_out table 202

            # Plan A proxy diversion table (100 -> px_in)
            ip route replace default via 10.250.0.2 dev px_in table 100
            ip -6 route replace default via 2001:db8:100:f0::2 dev px_in table 100

            # Policy rules ordered: WAN1/WAN2 explicit -> Proxy divert -> Main fallback
            ip rule add pref 101 fwmark 0x10 lookup 201
            ip rule add pref 102 fwmark 0x20 lookup 202
            ip rule add pref 110 fwmark 0x50 lookup 100

            ip -6 rule add pref 101 fwmark 0x10 lookup 201
            ip -6 rule add pref 102 fwmark 0x20 lookup 202
            ip -6 rule add pref 110 fwmark 0x50 lookup 100
            """,
        )

        # ns_proxy
        self.run_in(
            "ns_proxy",
            """
            set -e
            ip link set lo up
            ip addr add 10.250.0.2/30 dev eth_in
            ip addr add 2001:db8:100:f0::2/64 dev eth_in nodad
            ip addr add 10.250.1.2/30 dev eth_out
            ip addr add 2001:db8:100:ff::2/64 dev eth_out nodad
            ip link set eth_in up
            ip link set eth_out up
            sysctl -qw net.ipv4.conf.all.rp_filter=0
            sysctl -qw net.ipv4.conf.default.rp_filter=0
            sysctl -qw net.ipv4.conf.eth_in.rp_filter=0
            sysctl -qw net.ipv4.conf.eth_out.rp_filter=0
            sysctl -qw net.ipv4.ip_forward=1
            sysctl -qw net.ipv6.conf.all.forwarding=1
            ip route replace default via 10.250.1.1 dev eth_out
            ip route replace 10.10.0.0/16 via 10.250.0.1 dev eth_in
            ip -6 route replace default via 2001:db8:100:ff::1 dev eth_out
            ip -6 route replace 2001:db8:100:10::/64 via 2001:db8:100:f0::1 dev eth_in
            ip -6 route replace 2001:db8:100:20::/64 via 2001:db8:100:f0::1 dev eth_in
            """,
        )

        # Clients
        clients = [
            ("ns_cli1", "eth_cli1", "10.10.10.101/24", "10.10.10.1", "2001:db8:100:10::101/64", "2001:db8:100:10::1"),
            ("ns_cli1b", "eth_cli1b", "10.10.10.102/24", "10.10.10.1", "2001:db8:100:10::102/64", "2001:db8:100:10::1"),
            ("ns_cli2", "eth_cli2", "10.10.20.101/24", "10.10.20.1", "2001:db8:100:20::101/64", "2001:db8:100:20::1"),
        ]
        for ns, ifname, ip4, gw4, ip6, gw6 in clients:
            self.run_in(
                ns,
                f"""
                set -e
                ip link set lo up
                ip addr add {ip4} dev {ifname}
                ip addr add {ip6} dev {ifname} nodad
                ip link set {ifname} up
                ip route replace default via {gw4} dev {ifname}
                ip -6 route replace default via {gw6} dev {ifname}
                """,
            )

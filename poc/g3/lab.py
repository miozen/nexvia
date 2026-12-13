#!/usr/bin/env python3
"""Isolated 6-namespace unshare lab manager for PoC-03 G3 (WSL2 W).

Namespaces:
  - ns_wan1:  ISP1 (198.51.100.0/24) + normal/backup/private DNS + CN/CDN/foreign/mirror/tunnel/DDNS targets + SOCKS5
  - ns_wan2:  ISP2 (203.0.113.0/24) + WAN2 DDNS checkip/target
  - ns_dut:   Router DUT with br_lan1 (10.10.10.1/24), app_br (10.252.0.1/24 simulated container bridge),
              px_in/px_out (Plan A sing-box), dnsmasq (br_lan1:53), simulated PaoPaoDNS (127.0.0.1 & 10.251.0.1:5353),
              and svc_run/svc_upd dual-outbound links
  - ns_proxy: Plan A isolated sing-box v1.15.0-beta.1 (`tun0` + explicit `:1081` mixed proxy inbound)
  - ns_svc:   Native service namespace (`cloudflared`/`Sub-Store`/DDNS runtime vs updater outbound separation)
  - ns_cli1:  LAN1 client (10.10.10.101/24)
"""

from __future__ import annotations

import atexit
import json
import shutil
import signal
import subprocess
import tempfile
import time
from pathlib import Path
from typing import Any


def build_dut_nft() -> str:
    return """
table inet nexvia_base {
  chain input {
    type filter hook input priority 0; policy drop;
    iifname "lo" accept
    ct state established,related accept
    ct state invalid drop
    icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, nd-router-solicit, packet-too-big, time-exceeded, parameter-problem } accept

    # Block WAN access to management, DNS, PaoPaoDNS 5353, Sub-Store 3001, explicit proxy 1081
    iifname { "wan0", "wan1" } tcp dport { 22, 53, 80, 443, 1081, 3001, 5353, 8443 } drop
    iifname { "wan0", "wan1" } udp dport { 53, 67, 5353 } drop

    # Authorized LAN DNS / DHCP / ICMP
    iifname "br_lan1" tcp dport { 53, 3001, 8443 } accept
    iifname "br_lan1" udp dport { 53, 67 } accept
    iifname "br_lan1" icmp type echo-request accept

    # Controlled proxy netns access ONLY to internal PaoPaoDNS endpoint 10.250.0.1:5353
    iifname "px_in" ip daddr 10.250.0.1 udp dport 5353 accept
    iifname "px_in" ip daddr 10.250.0.1 tcp dport 5353 accept
    iifname "svc_run" tcp dport 3001 accept
    iifname { "px_in", "px_out", "svc_run", "svc_upd", "app_br" } icmp type echo-request accept
  }

  chain forward {
    type filter hook forward priority 0; policy drop;
    jump acl_pre_deny
    ct state established,related accept
    ct state invalid drop
    jump acl_explicit_allow

    # LAN1 -> WAN / Plan A proxy / authorized container port 3001
    iifname "br_lan1" oifname { "wan0", "wan1", "px_in" } accept
    iifname "br_lan1" oifname "app_br" ip daddr 10.252.0.10 tcp dport 3001 accept
    # Plan A outer -> WAN only (never re-enters px_in)
    iifname "px_out" oifname { "wan0", "wan1" } accept
    # Native service runtime (direct WAN) vs updater (explicit proxy or blocked WAN)
    iifname "svc_run" oifname { "wan0", "wan1" } accept
    iifname "svc_upd" oifname { "px_in", "wan0", "wan1" } accept
    # Container bridge -> WAN or explicit proxy (`px_in`), never directly into LAN
    iifname "app_br" oifname { "wan0", "wan1", "px_in" } accept
  }

  chain acl_pre_deny {}
  chain acl_explicit_allow {}
}

table inet nexvia_nat {
  chain postrouting {
    type nat hook postrouting priority 100; policy accept;
    oifname "wan0" ip saddr { 10.10.10.0/24, 10.250.1.0/30, 10.252.0.0/24, 10.253.0.0/30, 10.253.1.0/30 } masquerade
    oifname "wan1" ip saddr { 10.10.10.0/24, 10.250.1.0/30, 10.252.0.0/24, 10.253.0.0/30, 10.253.1.0/30 } masquerade
  }
}

table inet nexvia_divert {
  counter cnt_cn_direct {}
  counter cnt_dom_direct {}
  counter cnt_px_divert {}
  counter cnt_svc_runtime_direct {}
  counter cnt_svc_updater_proxy {}
  counter cnt_svc_updater_blocked {}

  set cn_v4 {
    type ipv4_addr
    flags interval
    auto-merge
    elements = { 223.5.5.0/24 }
  }

  set dom_direct_v4 {
    type ipv4_addr
    flags timeout
  }

  chain post_dnat_classify {
    type filter hook prerouting priority -90; policy accept;
    meta mark set 0

    # Proxy outer never loops
    iifname "px_out" meta mark set 0x10 return

    # Native service runtime link (`svc_run`) stays native direct (WAN1 or strict WAN2)
    iifname "svc_run" ip daddr 203.0.113.80 counter name "cnt_svc_runtime_direct" meta mark set 0x20 return
    iifname "svc_run" counter name "cnt_svc_runtime_direct" meta mark set 0x10 return

    # Native service updater link (`svc_upd`): proxy-bound or direct-bound handled by policy rules below
    iifname "svc_upd" jump svc_updater_policy

    iifname != "br_lan1" return

    # Protected LAN/local/container ranges
    ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 127.0.0.0/8 } meta mark set 0x10 return
    # CN direct
    ip daddr @cn_v4 counter name "cnt_cn_direct" meta mark set 0x10 return
    # Domain-associated direct set (populated by dnsmasq --nftset)
    ip daddr @dom_direct_v4 counter name "cnt_dom_direct" meta mark set 0x10 return

    # Non-CN -> Plan A TUN
    meta nfproto ipv4 counter name "cnt_px_divert" meta mark set 0x50
  }

  chain svc_updater_policy {
    # Default: explicit proxy IP 10.250.0.2 passes through without TUN hijack; configured per test
    ip daddr 10.250.0.2 counter name "cnt_svc_updater_proxy" return
    meta mark set 0x10
  }
}
"""


class IsolatedG3Lab:
    def __init__(self, timeout_seconds: int = 180) -> None:
        self.tmpdir = Path(tempfile.mkdtemp(prefix="nexvia_g3_lab_"))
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
                proc.wait(timeout=max(0.05, deadline - time.monotonic()))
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

    def run_host(self, cmd: str, check: bool = True) -> subprocess.CompletedProcess[str]:
        res = subprocess.run(["bash", "-c", cmd], capture_output=True, text=True, check=False, timeout=20)
        if check and res.returncode != 0:
            raise RuntimeError(f"host cmd failed: {res.stderr}\n{res.stdout}")
        return res

    def run_in(self, ns_name: str, cmd: list[str] | str, check: bool = True, timeout: float = 20.0) -> subprocess.CompletedProcess[str]:
        pid = self.holders[ns_name].pid
        full = (["nsenter", "-t", str(pid), "-n", "bash", "-c", cmd] if isinstance(cmd, str) else ["nsenter", "-t", str(pid), "-n", *cmd])
        res = subprocess.run(full, capture_output=True, text=True, check=False, timeout=timeout)
        if check and res.returncode != 0:
            raise RuntimeError(f"ns={ns_name} failed (rc={res.returncode}):\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
        return res

    def spawn_in(self, ns_name: str, cmd: list[str], log_path: Path | None = None) -> subprocess.Popen[Any]:
        pid = self.holders[ns_name].pid
        out_tgt = open(log_path, "w") if log_path else subprocess.DEVNULL
        proc = subprocess.Popen(
            ["nsenter", "-t", str(pid), "-n", *cmd],
            stdin=subprocess.DEVNULL,
            stdout=out_tgt,
            stderr=subprocess.STDOUT if log_path else subprocess.DEVNULL,
            text=bool(log_path),
        )
        self.daemons.append(proc)
        return proc

    def load_nft(self, ns_name: str, rules_text: str) -> None:
        pid = self.holders[ns_name].pid
        res = subprocess.run(
            ["nsenter", "-t", str(pid), "-n", "nft", "-f", "-"],
            input=rules_text,
            capture_output=True,
            text=True,
            check=False,
            timeout=15,
        )
        if res.returncode != 0:
            raise RuntimeError(f"nft failed in {ns_name}:\n{res.stderr}\nINPUT:\n{rules_text[:500]}")

    def get_counters(self) -> dict[str, int]:
        out = self.run_in("ns_dut", ["nft", "-j", "list", "counters", "table", "inet", "nexvia_divert"]).stdout
        data = json.loads(out)
        return {it["counter"]["name"]: int(it["counter"].get("packets", 0)) for it in data.get("nftables", []) if "counter" in it}

    def setup(self) -> None:
        ns_names = ["ns_wan1", "ns_wan2", "ns_dut", "ns_proxy", "ns_svc", "ns_cli1"]
        for name in ns_names:
            self.holders[name] = subprocess.Popen(
                ["unshare", "-n", "sleep", str(self._timeout_seconds)],
                stdin=subprocess.DEVNULL,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
            )
        time.sleep(0.15)
        p = {n: self.holders[n].pid for n in ns_names}
        self.run_host(
            f"""set -e
            ip link add wan0 type veth peer name eth_wan1
            ip link set wan0 netns {p['ns_dut']}; ip link set eth_wan1 netns {p['ns_wan1']}
            ip link add wan1 type veth peer name eth_wan2
            ip link set wan1 netns {p['ns_dut']}; ip link set eth_wan2 netns {p['ns_wan2']}
            ip link add lan1_a type veth peer name eth_cli1
            ip link set lan1_a netns {p['ns_dut']}; ip link set eth_cli1 netns {p['ns_cli1']}
            ip link add px_in type veth peer name eth_in
            ip link set px_in netns {p['ns_dut']}; ip link set eth_in netns {p['ns_proxy']}
            ip link add px_out type veth peer name eth_out
            ip link set px_out netns {p['ns_dut']}; ip link set eth_out netns {p['ns_proxy']}
            ip link add svc_run type veth peer name eth_run
            ip link set svc_run netns {p['ns_dut']}; ip link set eth_run netns {p['ns_svc']}
            ip link add svc_upd type veth peer name eth_upd
            ip link set svc_upd netns {p['ns_dut']}; ip link set eth_upd netns {p['ns_svc']}
            ip link add app_veth type veth peer name eth_app
            ip link set app_veth netns {p['ns_dut']}; ip link set eth_app netns {p['ns_svc']}
            """
        )

        self.run_in(
            "ns_wan1",
            """set -e
            ip link set lo up
            ip addr add 198.51.100.1/24 dev eth_wan1
            ip addr add 198.51.100.2/24 dev eth_wan1
            ip addr add 198.51.100.3/24 dev eth_wan1
            ip addr add 198.51.100.53/24 dev eth_wan1
            ip addr add 223.5.5.10/32 dev lo
            ip addr add 198.51.200.10/32 dev lo
            ip addr add 198.51.200.20/32 dev lo
            ip addr add 198.51.200.30/32 dev lo
            ip addr add 198.51.200.50/32 dev lo
            ip addr add 198.51.200.60/32 dev lo
            ip addr add 198.51.200.70/32 dev lo
            ip addr add 198.51.200.80/32 dev lo
            ip link set eth_wan1 up
            sysctl -qw net.ipv4.ip_forward=1
            """,
        )
        self.run_in(
            "ns_wan2",
            """set -e
            ip link set lo up
            ip addr add 203.0.113.1/24 dev eth_wan2
            ip addr add 203.0.113.80/32 dev lo
            ip addr add 198.51.200.60/32 dev lo
            ip link set eth_wan2 up
            sysctl -qw net.ipv4.ip_forward=1
            """,
        )
        self.run_in(
            "ns_dut",
            """set -e
            ip link set lo up
            ip link add br_lan1 type bridge && ip link set lan1_a master br_lan1
            ip link add app_br type bridge && ip link set app_veth master app_br
            ip addr add 10.10.10.1/24 dev br_lan1
            ip addr add 10.252.0.1/24 dev app_br
            ip addr add 198.51.100.10/24 dev wan0
            ip addr add 203.0.113.2/24 dev wan1
            ip addr add 10.250.0.1/30 dev px_in
            ip addr add 10.250.1.1/30 dev px_out
            ip addr add 10.253.0.1/30 dev svc_run
            ip addr add 10.253.1.1/30 dev svc_upd
            for d in br_lan1 lan1_a app_br app_veth wan0 wan1 px_in px_out svc_run svc_upd; do
              ip link set "$d" up
            done
            """,
        )
        self.load_nft("ns_dut", build_dut_nft())
        self.run_in(
            "ns_dut",
            """set -e
            sysctl -qw net.ipv4.conf.all.rp_filter=0
            sysctl -qw net.ipv4.conf.default.rp_filter=0
            for d in all br_lan1 app_br wan0 wan1 px_in px_out svc_run svc_upd; do
              sysctl -qw net.ipv4.conf.$d.rp_filter=0 || true
            done
            sysctl -qw net.ipv4.ip_forward=1
            ip route replace default via 198.51.100.1 dev wan0 metric 100
            ip route replace default via 203.0.113.1 dev wan1 metric 200
            ip route replace default via 198.51.100.1 dev wan0 table 201
            ip route replace 10.10.10.0/24 dev br_lan1 table 201
            ip route replace 10.252.0.0/24 dev app_br table 201
            ip route replace 10.250.0.0/30 dev px_in table 201
            ip route replace 10.250.1.0/30 dev px_out table 201
            ip route replace 10.253.0.0/30 dev svc_run table 201
            ip route replace 10.253.1.0/30 dev svc_upd table 201
            ip route replace default via 203.0.113.1 dev wan1 table 202
            ip route replace 10.10.10.0/24 dev br_lan1 table 202
            ip route replace default via 10.250.0.2 dev px_in table 100
            ip rule add pref 101 fwmark 0x10 lookup 201
            ip rule add pref 102 fwmark 0x20 lookup 202
            ip rule add pref 110 fwmark 0x50 lookup 100
            """,
        )
        self.run_in(
            "ns_proxy",
            """set -e
            ip link set lo up
            ip addr add 10.250.0.2/30 dev eth_in
            ip addr add 10.250.1.2/30 dev eth_out
            ip link set eth_in up
            ip link set eth_out up
            sysctl -qw net.ipv4.conf.all.rp_filter=0
            sysctl -qw net.ipv4.conf.eth_in.rp_filter=0
            sysctl -qw net.ipv4.conf.eth_out.rp_filter=0
            sysctl -qw net.ipv4.ip_forward=1
            ip route replace default via 10.250.1.1 dev eth_out
            ip route replace 10.10.0.0/16 via 10.250.0.1 dev eth_in
            ip route replace 10.252.0.0/24 via 10.250.0.1 dev eth_in
            ip route replace 10.253.0.0/16 via 10.250.0.1 dev eth_in
            """,
        )
        self.run_in(
            "ns_svc",
            """set -e
            ip link set lo up
            ip addr add 10.253.0.2/30 dev eth_run
            ip addr add 10.253.1.2/30 dev eth_upd
            ip addr add 10.252.0.10/24 dev eth_app
            ip link set eth_run up
            ip link set eth_upd up
            ip link set eth_app up
            sysctl -qw net.ipv4.conf.all.rp_filter=0
            sysctl -qw net.ipv4.conf.eth_run.rp_filter=0
            sysctl -qw net.ipv4.conf.eth_upd.rp_filter=0
            sysctl -qw net.ipv4.conf.eth_app.rp_filter=0
            ip route replace default via 10.253.0.1 dev eth_run metric 100
            ip route replace 10.250.0.0/30 via 10.253.1.1 dev eth_upd
            ip route replace 198.51.200.60/32 via 10.253.1.1 dev eth_upd
            ip route replace 203.0.113.80/32 via 10.253.0.1 dev eth_run
            """,
        )
        self.run_in(
            "ns_cli1",
            """set -e
            ip link set lo up
            ip addr add 10.10.10.101/24 dev eth_cli1
            ip link set eth_cli1 up
            ip route replace default via 10.10.10.1 dev eth_cli1
            """,
        )

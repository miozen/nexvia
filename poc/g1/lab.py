#!/usr/bin/env python3
"""Isolated unprivileged network-namespace lab manager for PoC-01A (WSL2).

Creates an ephemeral user+mount+network namespace environment via `unshare -Ur`
and spawns isolated child network namespaces:
  - ns_wan:   simulated upstream WAN (198.51.100.1/24, 198.51.101.10/24, 2001:db8:100::1/64)
  - ns_dut:   simulated Nexvia router DUT (base nftables security loaded BEFORE forwarding)
  - ns_cli1:  LAN1 client #1 (br_lan1, 10.10.10.0/24, 10.10.11.0/24, fd10:10:10::/64)
  - ns_cli1b: LAN1 client #2 (br_lan1, for Hairpin NAT & multi-client tests)
  - ns_cli2:  LAN2 client (br_lan2, 10.10.20.0/24, fd10:10:20::/64)
  - ns_v10:   VLAN access port PVID 10 client (br_vlan, 10.10.30.10/24)
  - ns_v20:   VLAN access port PVID 20 client (br_vlan, 10.10.40.10/24)
  - ns_vtrk:  VLAN trunk client carrying tagged VID 10 & VID 20 (10.10.30.20, 10.10.40.20)

Host network interfaces, routes, DNS, firewall rules, and sysctl are never touched.
"""

from __future__ import annotations

import atexit
import os
import shutil
import signal
import subprocess
import tempfile
import time
from pathlib import Path
from typing import Any


BASE_NFT_RULES = """
table inet nexvia_base {
  chain input {
    type filter hook input priority 0; policy drop;
    iifname "lo" accept
    ct state established,related accept
    ct state invalid drop

    # Necessary ICMPv6 (NS/NA/RA/PTB/Time-Exceeded/Param-Problem)
    icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-advert, nd-router-solicit, packet-too-big, time-exceeded, parameter-problem } accept
    ip6 saddr fe80::/10 icmpv6 type echo-request accept

    # Unauthorized WAN management/service access explicitly blocked
    iifname { "wan0", "wan1" } tcp dport { 22, 80, 443, 8443 } drop
    iifname { "wan0", "wan1" } udp dport { 53, 67 } drop
    iifname { "wan0", "wan1" } icmp type echo-request drop
    iifname { "wan0", "wan1" } icmpv6 type echo-request drop

    # Authorized LAN management, DNS, DHCP, ICMP
    iifname "br_lan1" tcp dport { 8443, 53 } accept
    iifname "br_lan1" udp dport { 53, 67 } accept
    iifname "br_lan1" icmp type echo-request accept
    iifname "br_lan1" icmpv6 type echo-request accept

    iifname "br_lan2" tcp dport 53 accept
    iifname "br_lan2" udp dport { 53, 67 } accept
    iifname "br_lan2" icmp type echo-request accept
    iifname "br_lan2" icmpv6 type echo-request accept

    iifname { "br_vlan.10", "br_vlan.20" } icmp type echo-request accept
  }

  chain forward {
    type filter hook forward priority 0; policy drop;
    # ACL deny hooks go BEFORE established/related accept so denials cut existing flows immediately
    jump acl_pre_deny
    ct state established,related accept
    ct state invalid drop

    # Necessary ICMPv6 forwarding
    icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, packet-too-big, time-exceeded, parameter-problem } accept

    # Authorized explicit ACL allow & DNAT inbound allow hooks
    jump acl_explicit_allow

    # Optional MTU/MSS clamping hook (populated in T01-04)
    jump mss_clamp

    # Default LAN -> WAN outbound
    iifname { "br_lan1", "br_lan2", "d_lan_hp" } oifname { "wan0", "wan1" } accept
    # Default cross-LAN isolation: no implicit br_lan1 <-> br_lan2 or br_vlan.10 <-> br_vlan.20
  }

  chain acl_pre_deny {
    # Dynamic high-priority deny rules inserted/removed during ACL tests
  }

  chain acl_explicit_allow {
    # Dynamic explicit allow / DNAT port-forward allow rules inserted during tests
  }

  chain mss_clamp {
  }
}

table ip nexvia_nat {
  chain prerouting {
    type nat hook prerouting priority -100; policy accept;
    jump dnat_rules
  }

  chain dnat_rules {
  }

  chain postrouting {
    type nat hook postrouting priority 100; policy accept;
    jump snat_exempt
    oifname { "wan0", "wan1" } ip saddr { 10.10.10.0/24, 10.10.11.0/24, 10.10.20.0/24, 10.10.50.0/24 } masquerade
    jump hairpin_nat
  }

  chain snat_exempt {
  }

  chain hairpin_nat {
  }
}
"""


class IsolatedG1Lab:
    def __init__(self, timeout_seconds: int = 120) -> None:
        self.tmpdir = Path(tempfile.mkdtemp(prefix="nexvia_g1_lab_"))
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
        for proc in reversed(self.daemons):
            try:
                proc.terminate()
            except OSError:
                pass
        for proc in reversed(self.daemons):
            try:
                proc.wait(timeout=2)
            except Exception:
                try:
                    proc.kill()
                except OSError:
                    pass
        for proc in self.holders.values():
            try:
                proc.kill()
                proc.wait(timeout=2)
            except Exception:
                pass
        shutil.rmtree(self.tmpdir, ignore_errors=True)

    def _ns_cmd(self, ns_name: str, cmd: str | list[str]) -> list[str]:
        pid = self.holders[ns_name].pid
        if isinstance(cmd, str):
            return ["nsenter", "-n", "-t", str(pid), "bash", "-c", cmd]
        return ["nsenter", "-n", "-t", str(pid), *cmd]

    def run_in(
        self, ns_name: str, cmd: str | list[str], check: bool = True, timeout: float = 15.0
    ) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            self._ns_cmd(ns_name, cmd),
            capture_output=True,
            text=True,
            check=check,
            timeout=timeout,
        )

    def spawn_in(
        self, ns_name: str, cmd: list[str], stdout_path: Path | None = None
    ) -> subprocess.Popen[Any]:
        out = open(stdout_path, "wb") if stdout_path else subprocess.DEVNULL
        proc = subprocess.Popen(
            self._ns_cmd(ns_name, cmd),
            stdout=out,
            stderr=subprocess.STDOUT,
        )
        self.daemons.append(proc)
        return proc

    def start(self) -> None:
        for name in (
            "ns_wan",
            "ns_wan2",
            "ns_dut",
            "ns_sw1",
            "ns_cli1",
            "ns_cli1b",
            "ns_cli2",
            "ns_sw_hp",
            "ns_hp1",
            "ns_hp2",
            "ns_v10",
            "ns_v20",
            "ns_vtrk",
        ):
            proc = subprocess.Popen(
                ["unshare", "-n", "sleep", str(self._timeout_seconds)],
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
            )
            self.holders[name] = proc
        time.sleep(0.25)

        pids = {k: v.pid for k, v in self.holders.items()}
        # Wire all veth pairs inside a transient staging netns then move ends into target namespaces.
        # ns_cli1 and ns_cli1b attach to isolated L2 switch ns_sw1 -> uplink to ns_dut br_lan1,
        # preventing host br_netfilter on ns_dut from intercepting L2-switched Hairpin return packets.
        wire_script = f"""
set -e
ip link add wan0 type veth peer name wan_peer
ip link set wan0 netns {pids['ns_dut']}
ip link set wan_peer netns {pids['ns_wan']}

ip link add wan1 type veth peer name wan2_peer
ip link set wan1 netns {pids['ns_dut']}
ip link set wan2_peer netns {pids['ns_wan2']}

ip link add d_lan1 type veth peer name sw1_up
ip link set d_lan1 netns {pids['ns_dut']}
ip link set sw1_up netns {pids['ns_sw1']}

ip link add sw1_p1 type veth peer name v_cli1
ip link set sw1_p1 netns {pids['ns_sw1']}
ip link set v_cli1 netns {pids['ns_cli1']}

ip link add sw1_p2 type veth peer name v_cli1b
ip link set sw1_p2 netns {pids['ns_sw1']}
ip link set v_cli1b netns {pids['ns_cli1b']}

ip link add d_lan2 type veth peer name v_cli2
ip link set d_lan2 netns {pids['ns_dut']}
ip link set v_cli2 netns {pids['ns_cli2']}

ip link add d_lan_hp type veth peer name swhp_up
ip link set d_lan_hp netns {pids['ns_dut']}
ip link set swhp_up netns {pids['ns_sw_hp']}

ip link add swhp_p1 type veth peer name v_hp1
ip link set swhp_p1 netns {pids['ns_sw_hp']}
ip link set v_hp1 netns {pids['ns_hp1']}

ip link add swhp_p2 type veth peer name v_hp2
ip link set swhp_p2 netns {pids['ns_sw_hp']}
ip link set v_hp2 netns {pids['ns_hp2']}

ip link add d_v10 type veth peer name v_v10
ip link set d_v10 netns {pids['ns_dut']}
ip link set v_v10 netns {pids['ns_v10']}

ip link add d_v20 type veth peer name v_v20
ip link set d_v20 netns {pids['ns_dut']}
ip link set v_v20 netns {pids['ns_v20']}

ip link add d_vtrk type veth peer name v_vtrk
ip link set d_vtrk netns {pids['ns_dut']}
ip link set v_vtrk netns {pids['ns_vtrk']}
"""
        subprocess.run(["unshare", "-n", "bash", "-c", wire_script], check=True)

        # Configure DUT: load base firewall BEFORE enabling forwarding!
        nft_file = self.tmpdir / "base.nft"
        nft_file.write_text(BASE_NFT_RULES, encoding="utf-8")
        dut_setup = f"""
set -e
ip link set lo up
nft -f {nft_file}

sysctl -qw net.ipv6.conf.default.dad_transmits=0
ip link set wan0 up
ip addr add 198.51.100.2/24 dev wan0
ip -6 addr add 2001:db8:100::2/64 dev wan0 nodad
ip route add default via 198.51.100.1 dev wan0
ip -6 route add default via 2001:db8:100::1 dev wan0

ip link set wan1 up
ip addr add 198.51.102.2/24 dev wan1
ip -6 addr add 2001:db8:102::2/64 dev wan1 nodad

ip link add br_lan1 type bridge
ip link set d_lan1 master br_lan1
ip link set d_lan1 up
ip link set br_lan1 up
ip addr add 10.10.10.1/24 dev br_lan1
ip addr add 10.10.11.1/24 dev br_lan1
ip -6 addr add fd10:10:10::1/64 dev br_lan1 nodad

ip link add br_lan2 type bridge
ip link set d_lan2 master br_lan2
ip link set d_lan2 up
ip link set br_lan2 up
ip addr add 10.10.20.1/24 dev br_lan2
ip -6 addr add fd10:10:20::1/64 dev br_lan2 nodad

ip link set d_lan_hp up
ip addr add 10.10.50.1/24 dev d_lan_hp

ip link add br_vlan type bridge vlan_filtering 1
ip link set d_v10 master br_vlan
ip link set d_v20 master br_vlan
ip link set d_vtrk master br_vlan
ip link set d_v10 up
ip link set d_v20 up
ip link set d_vtrk up
ip link set br_vlan up

bridge vlan del dev d_v10 vid 1 2>/dev/null || true
bridge vlan del dev d_v20 vid 1 2>/dev/null || true
bridge vlan del dev d_vtrk vid 1 2>/dev/null || true
bridge vlan add dev d_v10 vid 10 pvid untagged
bridge vlan add dev d_v20 vid 20 pvid untagged
bridge vlan add dev d_vtrk vid 10
bridge vlan add dev d_vtrk vid 20
bridge vlan add dev br_vlan vid 10 self
bridge vlan add dev br_vlan vid 20 self

ip link add link br_vlan name br_vlan.10 type vlan id 10
ip link add link br_vlan name br_vlan.20 type vlan id 20
ip link set br_vlan.10 up
ip link set br_vlan.20 up
ip addr add 10.10.30.1/24 dev br_vlan.10
ip addr add 10.10.40.1/24 dev br_vlan.20

# Enable forwarding ONLY AFTER base nftables firewall is active
sysctl -qw net.ipv4.ip_forward=1
sysctl -qw net.ipv6.conf.all.forwarding=1
"""
        self.run_in("ns_dut", dut_setup)

        # Configure pure L2 switch ns_sw1 for LAN1 multi-client Hairpin isolation
        self.run_in(
            "ns_sw1",
            """
set -e
ip link set lo up
ip link add br_sw1 type bridge
ip link set sw1_up master br_sw1
ip link set sw1_p1 master br_sw1
ip link set sw1_p2 master br_sw1
ip link set sw1_up up
ip link set sw1_p1 up
ip link set sw1_p2 up
ip link set br_sw1 up
""",
        )
        self.run_in(
            "ns_sw_hp",
            """
set -e
ip link set lo up
ip link add br_swhp type bridge
ip link set swhp_up master br_swhp
ip link set swhp_p1 master br_swhp
ip link set swhp_p2 master br_swhp
ip link set swhp_up up
ip link set swhp_p1 up
ip link set swhp_p2 up
ip link set br_swhp up
""",
        )
        self.run_in(
            "ns_hp1",
            """
set -e
ip link set lo up
ip link set v_hp1 up
ip addr add 10.10.50.101/24 dev v_hp1
ip route add default via 10.10.50.1 dev v_hp1
""",
        )
        self.run_in(
            "ns_hp2",
            """
set -e
ip link set lo up
ip link set v_hp2 up
ip addr add 10.10.50.102/24 dev v_hp2
ip route add default via 10.10.50.1 dev v_hp2
""",
        )

        # Configure WAN upstream
        wan_setup = """
set -e
ip link set lo up
ip link set wan_peer up
ip addr add 198.51.100.1/24 dev wan_peer
ip addr add 198.51.101.10/24 dev lo
ip -6 addr add 2001:db8:100::1/64 dev wan_peer nodad
# Route back to NAT-exempt LAN1 & LAN1 client IPv6 ULA via DUT for inbound/exempt checks
ip route add 10.10.10.0/24 via 198.51.100.2 dev wan_peer
ip -6 route add fd10:10:10::/64 via 2001:db8:100::2 dev wan_peer
"""
        self.run_in("ns_wan", wan_setup)

        # Configure secondary WAN2 upstream (for T01-08 dual-WAN tests)
        self.run_in(
            "ns_wan2",
            """
set -e
ip link set lo up
ip link set wan2_peer up
ip addr add 198.51.102.1/24 dev wan2_peer
ip -6 addr add 2001:db8:102::1/64 dev wan2_peer nodad
""",
        )

        # Configure LAN1 & LAN2 & VLAN test clients
        self.run_in(
            "ns_cli1",
            """
set -e
ip link set lo up
sysctl -qw net.ipv6.conf.v_cli1.dad_transmits=0
ip link set v_cli1 address 02:aa:bb:cc:01:10 up
ip addr add 10.10.10.101/24 dev v_cli1
ip route add default via 10.10.10.1 dev v_cli1
ip -6 addr add fd10:10:10::101/64 dev v_cli1 nodad
ip -6 route add default via fd10:10:10::1 dev v_cli1
""",
        )
        self.run_in(
            "ns_cli1b",
            """
set -e
ip link set lo up
ip link set v_cli1b address 02:aa:bb:cc:01:20 up
ip addr add 10.10.10.102/24 dev v_cli1b
ip route add default via 10.10.10.1 dev v_cli1b
""",
        )
        self.run_in(
            "ns_cli2",
            """
set -e
ip link set lo up
ip link set v_cli2 address 02:aa:bb:cc:02:10 up
ip addr add 10.10.20.101/24 dev v_cli2
ip route add default via 10.10.20.1 dev v_cli2
ip -6 addr add fd10:10:20::101/64 dev v_cli2 nodad
ip -6 route add default via fd10:10:20::1 dev v_cli2
""",
        )
        self.run_in(
            "ns_v10",
            """
set -e
ip link set lo up
ip link set v_v10 address 02:aa:bb:cc:10:01 up
ip addr add 10.10.30.10/24 dev v_v10
ip route add default via 10.10.30.1 dev v_v10
""",
        )
        self.run_in(
            "ns_v20",
            """
set -e
ip link set lo up
ip link set v_v20 address 02:aa:bb:cc:20:01 up
ip addr add 10.10.40.10/24 dev v_v20
ip route add default via 10.10.40.1 dev v_v20
""",
        )
        self.run_in(
            "ns_vtrk",
            """
set -e
ip link set lo up
ip link set v_vtrk up
ip link add link v_vtrk name v_vtrk.10 type vlan id 10
ip link add link v_vtrk name v_vtrk.20 type vlan id 20
ip link set v_vtrk.10 up
ip link set v_vtrk.20 up
ip addr add 10.10.30.20/24 dev v_vtrk.10
ip addr add 10.10.40.20/24 dev v_vtrk.20
""",
        )


def capture_host_snapshot() -> dict[str, Any]:
    """Capture non-privileged read-only host network snapshot for zero-mutation checks."""
    v4_routes = subprocess.run(
        ["ip", "-4", "route", "show"], capture_output=True, text=True, check=True
    ).stdout.strip()
    v6_routes = subprocess.run(
        ["ip", "-6", "route", "show"], capture_output=True, text=True, check=True
    ).stdout.strip()
    fwd = subprocess.run(
        ["sysctl", "-n", "net.ipv4.ip_forward", "net.ipv6.conf.all.forwarding"],
        capture_output=True,
        text=True,
        check=True,
    ).stdout.strip()
    resolv = Path("/etc/resolv.conf").read_text(encoding="utf-8", errors="replace")
    nft_res = subprocess.run(
        ["nft", "list", "ruleset"], capture_output=True, text=True, check=False
    )
    nft_state = (
        nft_res.stdout.strip()
        if nft_res.returncode == 0
        else f"UNVERIFIABLE_NON_ROOT: {nft_res.stderr.strip()}"
    )
    return {
        "v4_routes": v4_routes,
        "v6_routes": v6_routes,
        "forwarding": fwd,
        "resolv": resolv,
        "nft_state": nft_state,
    }

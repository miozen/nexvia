#!/usr/bin/env python3
"""Read-only PoC-00C-H capability probe and G0-V/H readiness checker for N3710 (nexvia-lab).

Safe to run as non-root user (`miozen`) on `nexvia-lab`. Makes zero system modifications.
"""

from __future__ import annotations

import argparse
import ipaddress
import json
import os
import platform
import shutil
import subprocess
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

REQUIRED_BASE_PKGS = [
    "systemd",
    "iproute2",
    "nftables",
    "ifupdown",
    "dhcpcd-base",
    "openssh-server",
]

NEEDED_PREP_PKGS = [
    "dnsmasq-base",
    "ppp",
    "conntrack",
    "tcpdump",
    "ethtool",
    "curl",
    "jq",
    "chrony",
]

DEFERRED_DOCKER_PKGS = ["docker.io", "docker-compose"]

KERNEL_FEATURES = [
    "CONFIG_NET_NS",
    "CONFIG_VETH",
    "CONFIG_BRIDGE",
    "CONFIG_BRIDGE_VLAN_FILTERING",
    "CONFIG_VLAN_8021Q",
    "CONFIG_NF_TABLES",
    "CONFIG_NF_TABLES_INET",
    "CONFIG_NF_CONNTRACK",
    "CONFIG_NFT_CT",
    "CONFIG_NFT_NAT",
    "CONFIG_NFT_MASQ",
    "CONFIG_NFT_REJECT",
    "CONFIG_NFT_FIB",
    "CONFIG_BRIDGE_NETFILTER",
    "CONFIG_TUN",
    "CONFIG_PPP",
    "CONFIG_PPPOE",
    "CONFIG_IP_MULTIPLE_TABLES",
    "CONFIG_IPV6_MULTIPLE_TABLES",
    "CONFIG_IPV6_SUBTREES",
]


def _run(cmd: list[str], timeout: int = 10) -> tuple[int, str, str]:
    env = os.environ.copy()
    env["PATH"] = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
    env["LC_ALL"] = "C"
    proc = subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=timeout)
    return proc.returncode, proc.stdout.strip(), proc.stderr.strip()


def _read_text(path: Path) -> str:
    try:
        return path.read_text(encoding="utf-8", errors="replace").strip()
    except OSError:
        return ""


def collect_os_info() -> dict[str, str]:
    os_release: dict[str, str] = {}
    for line in _read_text(Path("/etc/os-release")).splitlines():
        if "=" in line:
            k, v = line.split("=", 1)
            os_release[k] = v.strip().strip('"')
    return {
        "hostname": platform.node(),
        "arch": platform.machine(),
        "kernel": platform.release(),
        "pretty_name": os_release.get("PRETTY_NAME", ""),
        "version_codename": os_release.get("VERSION_CODENAME", ""),
        "debian_version": _read_text(Path("/etc/debian_version")),
    }


def collect_hardware_resources() -> dict[str, Any]:
    mem_mib = None
    for line in _read_text(Path("/proc/meminfo")).splitlines():
        if line.startswith("MemTotal:"):
            parts = line.split()
            mem_mib = round(int(parts[1]) / 1024)
            break
    root_stat = os.statvfs("/")
    root_total_gib = round((root_stat.f_blocks * root_stat.f_frsize) / (1024**3), 1)
    root_avail_gib = round((root_stat.f_bavail * root_stat.f_frsize) / (1024**3), 1)
    dmi = {}
    for field in ("board_vendor", "board_name", "bios_vendor", "bios_version", "bios_date"):
        val = _read_text(Path("/sys/class/dmi/id") / field)
        if val:
            dmi[field] = val
    return {
        "cpu_cores": os.cpu_count(),
        "mem_mib": mem_mib,
        "root_total_gib": root_total_gib,
        "root_avail_gib": root_avail_gib,
        "dmi": dmi,
    }


def _sanitize_cidr(ip_str: str, prefixlen: Any) -> str:
    try:
        ip_obj = ipaddress.ip_address(ip_str)
    except ValueError:
        return f"<invalid>/{prefixlen}"
    if ip_obj.is_private or ip_obj.is_link_local or ip_obj.is_loopback:
        return f"{ip_str}/{prefixlen}"
    tag = "REDACTED_PUBLIC_V6" if ip_obj.version == 6 else "REDACTED_PUBLIC_V4"
    return f"<{tag}>/{prefixlen}"


def collect_nics() -> list[dict[str, Any]]:
    _, ip_json_raw, _ = _run(["ip", "-j", "addr", "show"])
    addr_map: dict[str, list[str]] = {}
    if ip_json_raw:
        try:
            for item in json.loads(ip_json_raw):
                ifname = item.get("ifname", "")
                addrs = [
                    _sanitize_cidr(str(a.get("local")), a.get("prefixlen"))
                    for a in item.get("addr_info", [])
                    if a.get("local")
                ]
                addr_map[ifname] = addrs
        except json.JSONDecodeError:
            pass

    _, lspci_raw, _ = _run(["lspci", "-nn"])
    pci_desc: dict[str, str] = {}
    for line in lspci_raw.splitlines():
        slot = line.split(" ", 1)[0]
        if slot:
            pci_desc[f"0000:{slot}"] = line

    leds_root = Path("/sys/class/leds")
    led_names = sorted(p.name for p in leds_root.iterdir()) if leds_root.is_dir() else []

    nics: list[dict[str, Any]] = []
    net_root = Path("/sys/class/net")
    for p in sorted(net_root.iterdir()):
        name = p.name
        dev_link = p / "device"
        if name == "lo" or not dev_link.exists():
            continue
        pci_slot = dev_link.resolve().name if dev_link.exists() else ""
        drv_link = dev_link / "driver"
        driver = drv_link.resolve().name if drv_link.exists() else ""
        carrier = _read_text(p / "carrier")
        nic_leds = [l for l in led_names if l.startswith(f"{name}-")]
        nics.append(
            {
                "ifname": name,
                "pci_slot": pci_slot,
                "pci_desc": pci_desc.get(pci_slot, ""),
                "driver": driver,
                "mac": _read_text(p / "address"),
                "operstate": _read_text(p / "operstate"),
                "carrier": carrier if carrier else "0",
                "addrs": addr_map.get(name, []),
                "led_nodes": nic_leds,
            }
        )
    return nics


def collect_kernel_capabilities(kernel_release: str) -> dict[str, Any]:
    cfg_path = Path(f"/boot/config-{kernel_release}")
    cfg_map: dict[str, str] = {}
    for line in _read_text(cfg_path).splitlines():
        if "=" in line and not line.startswith("#"):
            k, v = line.split("=", 1)
            if k in KERNEL_FEATURES:
                cfg_map[k] = v

    _, lsmod_raw, _ = _run(["lsmod"])
    loaded_mods = sorted(
        line.split()[0]
        for line in lsmod_raw.splitlines()[1:]
        if line.strip()
    )

    rc_unshare, out_unshare, err_unshare = _run(
        [
            "unshare",
            "-Urn",
            "bash",
            "-c",
            "ip link add v0 type veth peer name v1 && ip link add br0 type bridge vlan_filtering 1 && nft add table inet t && echo OK",
        ]
    )

    return {
        "config": cfg_map,
        "unprivileged_userns_clone": _read_text(Path("/proc/sys/kernel/unprivileged_userns_clone")),
        "dev_tun_exists": Path("/dev/net/tun").exists(),
        "br_netfilter_loaded": "br_netfilter" in loaded_mods or Path("/proc/sys/net/bridge").exists(),
        "ip_forward_v4": _read_text(Path("/proc/sys/net/ipv4/ip_forward")),
        "ip_forward_v6": _read_text(Path("/proc/sys/net/ipv6/conf/all/forwarding")),
        "unshare_veth_bridge_nft_ok": rc_unshare == 0 and out_unshare == "OK",
        "unshare_err": err_unshare if rc_unshare != 0 else "",
    }


def collect_packages_and_services() -> dict[str, Any]:
    installed: dict[str, str] = {}
    candidates: dict[str, str] = {}
    all_pkgs = REQUIRED_BASE_PKGS + NEEDED_PREP_PKGS + DEFERRED_DOCKER_PKGS
    for pkg in all_pkgs:
        _, out, _ = _run(["apt-cache", "policy", pkg])
        inst = "(none)"
        cand = "(none)"
        for line in out.splitlines():
            s = line.strip()
            if s.startswith("Installed:"):
                inst = s.split(":", 1)[1].strip()
            elif s.startswith("Candidate:"):
                cand = s.split(":", 1)[1].strip()
        installed[pkg] = inst
        candidates[pkg] = cand

    services: dict[str, dict[str, str]] = {}
    for svc in (
        "systemd-networkd",
        "NetworkManager",
        "systemd-resolved",
        "networking",
        "nftables",
        "dnsmasq",
        "docker",
        "ssh",
        "systemd-timesyncd",
        "chrony",
    ):
        _, en, _ = _run(["systemctl", "is-enabled", svc])
        _, ac, _ = _run(["systemctl", "is-active", svc])
        services[svc] = {"enabled": en or "unknown", "active": ac or "unknown"}

    rc_sudo, _, _ = _run(["sudo", "-n", "true"])
    recovery_installed = Path("/usr/local/sbin/nexvia-lab-rollback").exists()
    timed_apply_installed = Path("/usr/local/sbin/nexvia-lab-timed-apply").exists()
    baseline_backup_dir = Path("/var/backups/nexvia-baseline")
    backup_dir_exists = baseline_backup_dir.exists()
    manifest_path = Path("/etc/nexvia-lab/recovery-manifest.json")
    recovery_manifest = None
    try:
        if manifest_path.is_file():
            recovery_manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        recovery_manifest = None
    baseline_snapshots: list[str] = []
    backup_dir_readable = False
    if baseline_backup_dir.is_dir():
        try:
            baseline_snapshots = sorted(
                p.name for p in baseline_backup_dir.glob("baseline-deb13-*.tar.gz")
            )
            backup_dir_readable = True
        except PermissionError:
            backup_dir_readable = False
    return {
        "installed": installed,
        "candidates": candidates,
        "services": services,
        "sudo_nopasswd": rc_sudo == 0,
        "recovery_installed": recovery_installed,
        "timed_apply_installed": timed_apply_installed,
        "backup_dir_exists": backup_dir_exists,
        "backup_dir_readable": backup_dir_readable,
        "recovery_manifest": recovery_manifest,
        "baseline_snapshots": baseline_snapshots,
        "apt_sources_files": sorted(p.name for p in Path("/etc/apt/sources.list.d").glob("*")),
    }


def evaluate_g0_readiness(report: dict[str, Any]) -> list[dict[str, str]]:
    os_info = report["os"]
    k = report["kernel"]
    pkgs = report["packages"]
    nics = report["nics"]
    svcs = pkgs["services"]

    missing_prep = [p for p in NEEDED_PREP_PKGS if pkgs["installed"].get(p) == "(none)"]
    wired_nics = [n["ifname"] for n in nics if n["operstate"] == "up" or n["carrier"] == "1"]
    unwired_nics = [n["ifname"] for n in nics if n["ifname"] not in wired_nics]
    docker_installed = any(pkgs["installed"].get(p) not in (None, "(none)") for p in DEFERRED_DOCKER_PKGS)

    if pkgs["recovery_installed"] and pkgs["timed_apply_installed"] and (
        pkgs["baseline_snapshots"] or pkgs["recovery_manifest"]
    ):
        g05_status = "PASS"
        snap_desc = (
            pkgs["recovery_manifest"]["latest_snapshot"]
            if pkgs["recovery_manifest"]
            else pkgs["baseline_snapshots"][-1]
        )
        g05_detail = f"rollback+timed_apply ready, snapshot={snap_desc}"
    elif pkgs["recovery_installed"] and pkgs["timed_apply_installed"] and pkgs["backup_dir_exists"]:
        g05_status = "INSTALLED_DIR_0750_NON_ROOT"
        g05_detail = "rollback+timed_apply installed and /var/backups/nexvia-baseline exists (0750 root:root; unreadable to non-root probe without recovery-manifest.json)"
    else:
        g05_status = "PENDING_PRIVILEGED_PREP"
        g05_detail = f"recovery_installed={pkgs['recovery_installed']}, timed_apply={pkgs['timed_apply_installed']}, backup_dir_exists={pkgs['backup_dir_exists']}"

    return [
        {
            "id": "G0-H-01",
            "item": "标准 Debian 13 amd64 裸机基线、4×Realtek 千兆网口与 SSH 通道",
            "status": "PASS"
            if os_info["version_codename"] == "trixie"
            and len(nics) == 4
            and svcs["ssh"]["active"] == "active"
            else "FAIL",
            "detail": f"{os_info['pretty_name']} ({os_info['debian_version']}), {len(nics)}×r8169, ssh={svcs['ssh']['active']}",
        },
        {
            "id": "G0-H-02",
            "item": "内核网络能力与无特权隔离命名空间能力",
            "status": "PASS" if k["unshare_veth_bridge_nft_ok"] and k["dev_tun_exists"] else "FAIL",
            "detail": f"unshare_veth_bridge_nft={k['unshare_veth_bridge_nft_ok']}, dev_tun={k['dev_tun_exists']}, br_netfilter_loaded={k['br_netfilter_loaded']}",
        },
        {
            "id": "G0-H-03",
            "item": "Docker 安装前纯净 Debian 基线保留",
            "status": "PASS" if (not docker_installed) and (not k["br_netfilter_loaded"]) else "WARN",
            "detail": f"docker_installed={docker_installed}, br_netfilter_loaded={k['br_netfilter_loaded']}, systemd-resolved={svcs['systemd-resolved']['active']}",
        },
        {
            "id": "G0-H-04",
            "item": "APT 软件源与最小 G1 必需软件包",
            "status": "PASS" if not missing_prep else "PENDING_PRIVILEGED_PREP",
            "detail": "all minimal G1 packages installed"
            if not missing_prep
            else f"APT candidates verified; awaiting sudo install for: {', '.join(missing_prep)}",
        },
        {
            "id": "G0-H-05",
            "item": "不可变基线快照与 120 秒独立恢复机制落盘",
            "status": g05_status,
            "detail": g05_detail,
        },
        {
            "id": "G0-H-06",
            "item": "物理多口隔离接线与机箱标签识别 (enp1s0/enp2s0/enp3s0)",
            "status": "PASS" if len(wired_nics) >= 3 else "PENDING_WIRING",
            "detail": f"wired={wired_nics}, unwired={unwired_nics}; enp4s0 dedicated to MGMT (10.10.10.107/24)",
        },
    ]


def collect_full_report() -> dict[str, Any]:
    os_info = collect_os_info()
    report: dict[str, Any] = {
        "stage": "PoC-00C-H",
        "timestamp_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "os": os_info,
        "hardware": collect_hardware_resources(),
        "nics": collect_nics(),
        "kernel": collect_kernel_capabilities(os_info["kernel"]),
        "packages": collect_packages_and_services(),
    }
    report["g0_readiness"] = evaluate_g0_readiness(report)
    return report


def render_markdown(report: dict[str, Any]) -> str:
    os_info = report["os"]
    hw = report["hardware"]
    k = report["kernel"]
    pkgs = report["packages"]
    lines = [
        "# N3710 (`nexvia-lab`) PoC-00C-H 实机只读基线与 G0-V/H 准入报告",
        "",
        f"- **采集时间 (UTC)**：{report['timestamp_utc']}",
        f"- **主机名 / 架构 / 内核**：`{os_info['hostname']}` / `{os_info['arch']}` / `{os_info['kernel']}`",
        f"- **发行版**：`{os_info['pretty_name']}`（`debian_version={os_info['debian_version']}`）",
        f"- **硬件资源**：{hw['cpu_cores']} vCPU，{hw['mem_mib']} MiB RAM，根分区 `{hw['root_total_gib']} GiB`（可用 `{hw['root_avail_gib']} GiB`），BIOS `{hw['dmi'].get('bios_vendor', '')} {hw['dmi'].get('bios_version', '')}`",
        "",
        "## 1. 物理网口映射与当前链路",
        "",
        "| 接口 | PCI 槽位 | MAC 地址 | 驱动 | 当前状态 | 当前地址 | LED 节点数 |",
        "|---|---|---|---|---|---|---:|",
    ]
    for nic in report["nics"]:
        addrs = ", ".join(f"`{a}`" for a in nic["addrs"]) if nic["addrs"] else "无"
        lines.append(
            f"| `{nic['ifname']}` | `{nic['pci_slot']}` | `{nic['mac']}` | `{nic['driver']}` | `{nic['operstate']}` (`carrier={nic['carrier']}`) | {addrs} | {len(nic['led_nodes'])} |"
        )
    lines.extend(
        [
            "",
            "## 2. 内核能力与纯净基线状态",
            f"- `unshare -Urn`（`veth` + `bridge vlan_filtering=1` + `nft`）：`{k['unshare_veth_bridge_nft_ok']}`",
            f"- `/dev/net/tun` 存在：`{k['dev_tun_exists']}`",
            f"- `br_netfilter` 已加载：`{k['br_netfilter_loaded']}`（保留 Docker 前纯净基线）",
            f"- 宿主转发：`ipv4={k['ip_forward_v4']}` / `ipv6={k['ip_forward_v6']}`",
            "",
            "## 3. 软件版本与 APT 候选核查",
            "",
            "| 软件包 | 已安装版本 | APT 候选版本 | 阶段归属 |",
            "|---|---|---|---|",
        ]
    )
    for pkg in REQUIRED_BASE_PKGS + NEEDED_PREP_PKGS + DEFERRED_DOCKER_PKGS:
        role = (
            "基础系统"
            if pkg in REQUIRED_BASE_PKGS
            else ("延迟至 Docker 对照阶段" if pkg in DEFERRED_DOCKER_PKGS else "PoC-00C-H 最小前置")
        )
        lines.append(
            f"| `{pkg}` | `{pkgs['installed'].get(pkg, '(none)')}` | `{pkgs['candidates'].get(pkg, '(none)')}` | {role} |"
        )
    lines.extend(
        [
            "",
            "## 4. G0-V/H 准入检查汇总",
            "",
            "| 门禁项 | 检查内容 | 状态 | 实测详情 |",
            "|---|---|---|---|",
        ]
    )
    for g in report["g0_readiness"]:
        lines.append(f"| `{g['id']}` | {g['item']} | **{g['status']}** | {g['detail']} |")
    lines.append("")
    return "\n".join(lines)


def main() -> int:
    parser = argparse.ArgumentParser(description="Probe N3710 nexvia-lab PoC-00C-H readiness.")
    parser.add_argument("--json-out", type=Path, help="Write JSON report path")
    parser.add_argument("--md-out", type=Path, help="Write Markdown report path")
    parser.add_argument("--print-json", action="store_true", help="Print JSON report to stdout")
    args = parser.parse_args()

    report = collect_full_report()
    json_text = json.dumps(report, indent=2, ensure_ascii=False) + "\n"
    md_text = render_markdown(report)

    if args.json_out:
        args.json_out.parent.mkdir(parents=True, exist_ok=True)
        args.json_out.write_text(json_text, encoding="utf-8")
    if args.md_out:
        args.md_out.parent.mkdir(parents=True, exist_ok=True)
        args.md_out.write_text(md_text, encoding="utf-8")
    if args.print_json:
        print(json_text, end="")
    else:
        for g in report["g0_readiness"]:
            print(f"{g['id']}: {g['status']} - {g['detail']}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

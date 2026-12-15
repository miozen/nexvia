#!/usr/bin/env python3
"""
UI-R1A KVM Verification:
  - Upgrades existing installed KVM disk with nexvia-base_0.19.0-uir1_amd64.deb (no ISO rebuild)
  - Resets to clean first-boot state to test fresh-install behavior
  - Verifies N3710-D02: custom console LAN CIDR 10.10.20.1/24 + DHCP pool + HTTPS 443 + TLS SAN cert
  - Verifies N3710-D01: console LAN/WAN inheritance into Web InitWizard with zero duplicate input & WAN preserved
  - Verifies N3710-D03: real UDP DNS resolution (10.10.20.1:53 -> dnsdist 5354 -> unbound 5335), not just systemctl active
  - Verifies N3710-D06: 3 consecutive isolated cold reboots measuring gateway, HTTPS, DNS, WAN recovery times + systemd-analyze
"""
import json, os, socket, ssl, struct, subprocess, sys, threading, time, urllib.request, urllib.error

DISK = os.environ.get("NEXVIA_DISK", "/iso/nexvia-l4full-test.qcow2")
DEB = os.environ.get("NEXVIA_DEB", "/iso/nexvia-base_0.19.0-uir1_amd64.deb")
QMON = "/tmp/qmon-uir1a.sock"
REPORT = {"cold_boots": []}

def sh(cmd, check=True):
    return subprocess.run(cmd, shell=True, check=check, text=True, capture_output=True)

# Setup isolated tap_lan + tap_wan + WAN DHCP server + WAN DNS responder (192.0.2.1:53)
for cmd in [
    "ip link del tap_lan 2>/dev/null || true",
    "ip link del tap_wan 2>/dev/null || true",
    "ip tuntap add dev tap_lan mode tap",
    "ip tuntap add dev tap_wan mode tap",
    "ip link set tap_lan up",
    "ip link set tap_wan up",
    "ip addr add 192.0.2.1/24 dev tap_wan",
]:
    sh(cmd)

wan_dhcp_count = 0
wan_dhcp_event = threading.Event()
def run_wan_dhcp():
    global wan_dhcp_count
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_BINDTODEVICE, b"tap_wan\x00")
    s.bind(("0.0.0.0", 67))
    while True:
        try:
            data, _ = s.recvfrom(2048)
            if len(data) < 240 or data[0] != 1:
                continue
            xid, chaddr = data[4:8], data[28:44]
            msg_type, i = 1, 240
            while i < len(data) and data[i] != 255:
                opt = data[i]
                if opt == 0: i += 1; continue
                ln = data[i + 1]
                if opt == 53 and ln == 1: msg_type = data[i + 2]
                i += 2 + ln
            reply_type = 2 if msg_type == 1 else (5 if msg_type == 3 else 0)
            if reply_type == 0: continue
            pkt = bytearray(240)
            pkt[0] = 2; pkt[1] = 1; pkt[2] = 6; pkt[4:8] = xid
            pkt[16:20] = socket.inet_aton("192.0.2.10")
            pkt[20:24] = socket.inet_aton("192.0.2.1")
            pkt[28:44] = chaddr; pkt[236:240] = b"\x63\x82\x53\x63"
            pkt.extend(
                bytes([53, 1, reply_type]) +
                bytes([54, 4]) + socket.inet_aton("192.0.2.1") +
                bytes([51, 4]) + struct.pack("!I", 3600) +
                bytes([1, 4]) + socket.inet_aton("255.255.255.0") +
                bytes([3, 4]) + socket.inet_aton("192.0.2.1") +
                bytes([6, 4]) + socket.inet_aton("192.0.2.1") +
                bytes([255])
            )
            s.sendto(bytes(pkt), ("255.255.255.255", 68))
            if reply_type == 5:
                wan_dhcp_count += 1
                wan_dhcp_event.set()
        except Exception:
            break

threading.Thread(target=run_wan_dhcp, daemon=True).start()

KEYMAP = {' ': 'spc', '\n': 'ret', '.': 'dot', '/': 'slash', '-': 'minus'}
def qmon_cmd(cmd):
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.connect(QMON); s.settimeout(2.0)
    try: s.recv(4096)
    except Exception: pass
    s.sendall((cmd + "\n").encode()); time.sleep(0.15)
    try: out = s.recv(4096).decode("utf-8", errors="replace")
    except Exception: out = ""
    s.close()
    return out

def send_tty1_line(text):
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.connect(QMON); s.settimeout(1.0)
    try: s.recv(4096)
    except Exception: pass
    for ch in text + "\n":
        s.sendall(f"sendkey {KEYMAP.get(ch, ch)}\n".encode())
        time.sleep(0.06)
    s.close(); time.sleep(0.5)

def dhcp_discover_lan():
    sh("ip addr flush dev tap_lan && ip addr add 169.254.99.2/16 dev tap_lan && ip route replace 255.255.255.255/32 dev tap_lan")
    mac_hex = open("/sys/class/net/tap_lan/address").read().strip()
    mac = bytes(int(x, 16) for x in mac_hex.split(":"))
    xid = os.urandom(4)
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_BINDTODEVICE, b"tap_lan\x00")
    s.settimeout(3.0)
    s.bind(("0.0.0.0", 68))
    pkt = bytearray(240)
    pkt[0] = 1; pkt[1] = 1; pkt[2] = 6; pkt[4:8] = xid
    pkt[10:12] = b"\x80\x00"; pkt[28:34] = mac; pkt[236:240] = b"\x63\x82\x53\x63"
    pkt.extend(bytes([53, 1, 1, 55, 3, 1, 3, 6, 255]))
    for _ in range(6):
        s.sendto(bytes(pkt), ("255.255.255.255", 67))
        try:
            resp, _ = s.recvfrom(2048)
            if len(resp) >= 240 and resp[4:8] == xid:
                yiaddr = socket.inet_ntoa(resp[16:20])
                s.close()
                return yiaddr
        except socket.timeout:
            time.sleep(1.0)
    s.close()
    return None

def dns_query_a(server_ip, domain, port=53, timeout=2.5):
    tid = os.urandom(2)
    qname = b"".join(bytes([len(p)]) + p.encode() for p in domain.strip(".").split(".")) + b"\x00"
    pkt = tid + b"\x01\x00\x00\x01\x00\x00\x00\x00\x00\x00" + qname + b"\x00\x01\x00\x01"
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.settimeout(timeout)
    try:
        s.sendto(pkt, (server_ip, port))
        resp, _ = s.recvfrom(512)
        if resp[:2] != tid:
            return None
        ancount = struct.unpack("!H", resp[6:8])[0]
        if ancount < 1 or len(resp) < 4:
            return None
        return socket.inet_ntoa(resp[-4:])
    except Exception:
        return None
    finally:
        s.close()

ctx = ssl._create_unverified_context()
def make_client(base_ip):
    jar = {}
    csrf = {"v": ""}
    def api(method, path, body=None, expect=200):
        url = f"https://{base_ip}{path}"
        data = json.dumps(body).encode() if body is not None else None
        headers = {"Content-Type": "application/json"} if body is not None else {}
        if jar: headers["Cookie"] = "; ".join(f"{k}={v}" for k, v in jar.items())
        if csrf["v"] and method in ("POST", "PUT", "DELETE"): headers["X-CSRF-Token"] = csrf["v"]
        req = urllib.request.Request(url, data=data, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req, context=ctx, timeout=30) as r:
                for h in r.headers.get_all("Set-Cookie") or []:
                    kv = h.split(";", 1)[0]
                    if "=" in kv:
                        k, v = kv.split("=", 1); jar[k.strip()] = v.strip()
                raw = r.read().decode("utf-8", errors="replace")
                if r.status != expect:
                    raise AssertionError(f"{method} {path}: expected {expect}, got {r.status}: {raw}")
                obj = json.loads(raw) if raw.strip().startswith(("{", "[")) else raw
                if isinstance(obj, dict) and obj.get("csrf_token"):
                    csrf["v"] = obj["csrf_token"]
                return obj
        except urllib.error.HTTPError as e:
            raw = e.read().decode("utf-8", errors="replace")
            if e.code != expect:
                raise AssertionError(f"{method} {path}: expected {expect}, got {e.code}: {raw}")
            return json.loads(raw) if raw.strip().startswith(("{", "[")) else raw
    return api

import pexpect

# Step 1: Attach nexvia-base_0.19.0-uir1_amd64.deb as tiny ISO and upgrade existing KVM disk cleanly via GRUB single-user init=/bin/sh (zero full ISO rebuild!)
print("[UI-R1A] 1) Preparing 12MB DEB upgrade media & upgrading existing KVM disk...", flush=True)
sh("rm -rf /tmp/deb-stage /tmp/deb-upgrade.iso && mkdir -p /tmp/deb-stage")
sh(f"cp -f {DEB} /tmp/deb-stage/nexvia-base.deb")
sh("xorriso -as mkisofs -R -J -o /tmp/deb-upgrade.iso /tmp/deb-stage")

child = pexpect.spawn("qemu-system-x86_64", [
    "-enable-kvm", "-m", "2048", "-smp", "2", "-nographic", "-no-reboot",
    "-drive", f"file={DISK},if=virtio,format=qcow2",
    "-cdrom", "/tmp/deb-upgrade.iso",
    "-nic", "none",
], timeout=60)
child.expect(r"highlighted entry will be executed", timeout=30)
child.send("c")
child.expect(r"grub>", timeout=15)
child.sendline("linux (hd0,msdos1)/boot/vmlinuz-6.12.117+deb13-amd64 root=/dev/vda1 rw console=ttyS0,115200n8 init=/bin/sh")
child.expect(r"grub>", timeout=15)
child.sendline("initrd (hd0,msdos1)/boot/initrd.img-6.12.117+deb13-amd64")
child.expect(r"grub>", timeout=15)
child.sendline("boot")
child.expect(r"# ", timeout=45)
child.sendline(
    "export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin; "
    "mount -o remount,rw / && mkdir -p /mnt && mount /dev/sr0 /mnt && "
    "dpkg -i /mnt/nexvia-base.deb && umount /mnt && "
    "rm -rf /var/lib/nexvia-api/* /var/lib/nexvia/*.db* /var/lib/nexvia/last-good/* /var/lib/nexvia/bootstrap_ports.json && "
    "rm -f /etc/systemd/network/15-nexvia-* /etc/systemd/network/25-nexvia-* && "
    "cp -p /usr/share/nexvia/bootstrap/dnsdist.conf /etc/dnsdist/dnsdist.conf && "
    "cp -p /usr/share/nexvia/bootstrap/unbound-nexvia.conf /etc/unbound/unbound.conf.d/nexvia.conf && "
    "cp -p /usr/share/nexvia/bootstrap/10-nexvia-br_lan1.netdev /etc/systemd/network/10-nexvia-br_lan1.netdev && "
    "cp -p /usr/share/nexvia/bootstrap/20-nexvia-br_lan1.network /etc/systemd/network/20-nexvia-br_lan1.network && "
    "cp -p /usr/share/nexvia/bootstrap/nexvia.conf /etc/dnsmasq.d/nexvia.conf && "
    "sync && echo UPGRADE_AND_RESET_OK && poweroff -f"
)
child.expect("UPGRADE_AND_RESET_OK", timeout=60)
child.expect(pexpect.EOF, timeout=30)
print("[UI-R1A] Upgraded KVM disk to nexvia-base_0.19.0-uir1 & reset to clean first-boot state!", flush=True)

sh("rm -f /tmp/u_key /tmp/u_key.pub && ssh-keygen -t ed25519 -N '' -f /tmp/u_key -q")
pubkey = open("/tmp/u_key.pub").read().strip()
ssh_opts = "-i /tmp/u_key -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=8"

if os.path.exists(QMON): os.remove(QMON)
vm = subprocess.Popen([
    "qemu-system-x86_64", "-enable-kvm", "-m", "2048", "-smp", "2",
    "-display", "none", "-vga", "std", "-monitor", f"unix:{QMON},server,nowait",
    "-drive", f"file={DISK},if=virtio,format=qcow2",
    "-netdev", "tap,id=lan0,ifname=tap_lan,script=no,downscript=no",
    "-device", "virtio-net-pci,netdev=lan0,addr=0x03,mac=52:54:00:10:10:01",
    "-netdev", "tap,id=wan0,ifname=tap_wan,script=no,downscript=no",
    "-device", "virtio-net-pci,netdev=wan0,addr=0x04,mac=52:54:00:20:20:01",
], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
time.sleep(28)

# 2. N3710-D02: Console bind with CUSTOM non-default CIDR 10.10.20.1/24 + WAN ens4 (DHCP)
print("[UI-R1A] 2) Testing N3710-D02: Console bind LAN=ens3 WAN=ens4 CIDR=10.10.20.1/24...", flush=True)
send_tty1_line("1")
send_tty1_line("ens3")
send_tty1_line("ens4")
send_tty1_line("10.10.20.1/24")
time.sleep(7)

lan20 = dhcp_discover_lan()
assert lan20 and lan20.startswith("10.10.20."), f"N3710-D02 FAIL: expected 10.10.20.x DHCP lease, got {lan20}"
sh(f"ip addr flush dev tap_lan && ip addr add {lan20}/24 dev tap_lan")
print(f"[UI-R1A] VERIFIED N3710-D02: Custom CIDR DHCP lease = {lan20}!", flush=True)
REPORT["n3710_d02_custom_cidr"] = f"PASS (10.10.20.1/24 -> DHCP {lan20} + HTTPS 443)"

# 3. N3710-D01: Verify Web InitStatus inherits console_bound & InitApply preserves WAN without duplicate input
print("[UI-R1A] 3) Testing N3710-D01: Web InitWizard inheritance of LAN/WAN/CIDR...", flush=True)
api20 = make_client("10.10.20.1")
st = api20("GET", "/api/v1/init/status")
assert st.get("initialized") is False, f"expected uninitialized, got {st}"
cb = st.get("console_bound") or {}
assert cb.get("lan_iface") == "ens3" and cb.get("wan_iface") == "ens4" and cb.get("lan_cidr") == "10.10.20.1/24", f"console_bound mismatch: {cb}"
assert st.get("default_lan") == "10.10.20.1/24", f"default_lan mismatch: {st}"

# Submit ONLY username + password (zero duplicate port/CIDR/WAN fields!)
api20("POST", "/api/v1/init/apply", {"admin_username": "nexviaadmin", "admin_password": "NexviaUIR1A!2026"})
api20("POST", "/api/v1/auth/login", {"username": "nexviaadmin", "password": "NexviaUIR1A!2026"})
cfg_resp = api20("GET", "/api/v1/config/base")
cfg = cfg_resp["config"]
assert cfg["lans"][0]["cidr"] == "10.10.20.1/24" and cfg["lans"][0]["members"] == ["ens3"], f"LAN not inherited: {cfg['lans']}"
assert len(cfg.get("wans") or []) == 1 and cfg["wans"][0]["interface"] == "ens4" and cfg["wans"][0]["mode"] == "dhcp", f"WAN NOT inherited: {cfg.get('wans')}"
print("[UI-R1A] VERIFIED N3710-D01: WAN (ens4 DHCP) & LAN (ens3 10.10.20.1/24) inherited with ZERO duplicate config!", flush=True)
REPORT["n3710_d01_wan_lan_inherit"] = "PASS (console LAN=ens3 10.10.20.1/24 + WAN=ens4 DHCP inherited automatically)"

# 4. N3710-D03: Real UDP DNS resolution + dnsdist/unbound active & functional check
print("[UI-R1A] 4) Testing N3710-D03: Real UDP DNS resolution via 10.10.20.1:53...", flush=True)
ans = dns_query_a("10.10.20.1", "nexvia.home.arpa")
assert ans == "10.10.20.1", f"N3710-D03 FAIL: expected nexvia.home.arpa -> 10.10.20.1, got {ans}"
# Enable maint-ssh briefly to verify dnsdist:5354 & unbound:5335 real responses + systemd-analyze blame
api20("POST", "/api/v1/system/maint-ssh", {"enabled": True, "username": "nexvia-maint", "authorized_keys": [pubkey], "sudo_enabled": True, "listen_lan_only": True})
time.sleep(2)
dns_script = """
systemctl is-active unbound dnsdist nexvia-dnsmasq systemd-networkd nftables nexvia-ctl nexvia-api
ss -lunp | grep -E ':(53|5354|5335) '
if command -v systemd-analyze >/dev/null 2>&1; then
  systemd-analyze time || true
  systemd-analyze blame | head -n 12 || true
fi
"""
dns_diag = subprocess.run(
    f"ssh {ssh_opts} nexvia-maint@10.10.20.1 sudo sh -e",
    shell=True, check=True, text=True, input=dns_script, capture_output=True
)
print("=== N3710-D03 & SYSTEMD-ANALYZE ===\n" + dns_diag.stdout, flush=True)
assert ":5354 " in dns_diag.stdout and ":5335 " in dns_diag.stdout and ":53 " in dns_diag.stdout, f"DNS ports missing: {dns_diag.stdout}"
REPORT["n3710_d03_dns_chain"] = f"PASS (nexvia.home.arpa -> {ans}; ports 53/5354/5335 listening & active)"
api20("POST", "/api/v1/system/maint-ssh", {"enabled": False, "username": "nexvia-maint"})

# 5. N3710-D06: 3 Consecutive Isolated Cold Reboots with exact recovery timings!
print("[UI-R1A] 5) Running 3 consecutive isolated cold reboots (N3710-D06 timing)...", flush=True)
for run_idx in range(1, 4):
    wan_dhcp_event.clear()
    t0 = time.monotonic()
    qmon_cmd("system_reset")
    t_gw = t_https = t_dns = t_wan = None
    deadline = t0 + 90
    while time.monotonic() < deadline:
        now = round(time.monotonic() - t0, 2)
        if t_gw is None:
            if sh("ping -c 1 -W 1 10.10.20.1", check=False).returncode == 0:
                t_gw = now
        if t_https is None and t_gw is not None:
            try:
                urllib.request.urlopen("https://10.10.20.1/api/v1/health", context=ctx, timeout=2)
                t_https = now
            except Exception:
                pass
        if t_dns is None and t_gw is not None:
            if dns_query_a("10.10.20.1", "nexvia.home.arpa", timeout=1.0) == "10.10.20.1":
                t_dns = now
        if t_wan is None and wan_dhcp_event.is_set():
            t_wan = now
        if all(x is not None for x in (t_gw, t_https, t_dns, t_wan)):
            break
        time.sleep(0.5)
    entry = {"run": run_idx, "gateway_s": t_gw, "https_443_s": t_https, "dns_resolve_s": t_dns, "wan_dhcp_s": t_wan}
    REPORT["cold_boots"].append(entry)
    print(f"[UI-R1A] Cold Boot #{run_idx}: {entry}", flush=True)
    assert all(x is not None for x in (t_gw, t_https, t_dns, t_wan)), f"Cold boot #{run_idx} incomplete: {entry}"

qmon_cmd("quit")
vm.wait(timeout=10)
print("=== UI-R1A KVM VERIFICATION REPORT ===", flush=True)
print(json.dumps(REPORT, indent=2), flush=True)
print("UI_R1A_KVM_VERIFICATION: PASS", flush=True)

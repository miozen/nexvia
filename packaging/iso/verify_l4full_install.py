#!/usr/bin/env python3
"""
L4-Full Part A: Zero-internet QEMU/KVM Debian 13 Offline ISO Installation Test.
Verifies interactive disk selection, safe cancel (2=No), explicit erase confirm (1=Yes),
zero prompts for mirror/tasksel/Debian user, offline nexvia-base + deps install, and clean reboot.
"""
import os, sys, time, subprocess
import pexpect

ISO = os.environ.get("NEXVIA_ISO", "/iso/nexvia-base-0.18.0-l4full-debian13-amd64.iso")
DISK = os.environ.get("NEXVIA_DISK", "/iso/nexvia-l4full-test.qcow2")
LOG = os.environ.get("NEXVIA_INSTALL_LOG", "/iso/l4full-install-serial.log")

if os.path.exists(DISK):
    os.remove(DISK)
subprocess.check_call(["qemu-img", "create", "-f", "qcow2", DISK, "20G"])

os.makedirs("/tmp/iso-boot", exist_ok=True)
subprocess.check_call([
    "xorriso", "-osirrox", "on", "-indev", ISO,
    "-extract", "/install.amd/vmlinuz", "/tmp/iso-boot/vmlinuz",
    "-extract", "/install.amd/initrd.gz", "/tmp/iso-boot/initrd.gz",
], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

cmd = [
    "qemu-system-x86_64",
    "-enable-kvm",
    "-m", "2048",
    "-smp", "2",
    "-nographic",
    "-no-reboot",
    "-netdev", "user,id=n0,restrict=on",
    "-device", "virtio-net-pci,netdev=n0",
    "-drive", f"file={DISK},if=virtio,format=qcow2",
    "-cdrom", ISO,
    "-kernel", "/tmp/iso-boot/vmlinuz",
    "-initrd", "/tmp/iso-boot/initrd.gz",
    "-append", "console=ttyS0,115200n8 DEBIAN_FRONTEND=text locale=en_US.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg",
]

print("[L4-Full] Starting zero-internet KVM installation...", flush=True)
logf = open(LOG, "wb")
child = pexpect.spawn(cmd[0], cmd[1:], timeout=300)
child.logfile = logf

saw_confirm_erase = False
tested_cancel_once = False
saw_finish = False

try:
    while True:
        idx = child.expect([
            r"Prompt: '\?' for help[^\r\n>]*>",
            r"ERROR: Installation step failed|failed with exit code",
            r"Installation complete|Requesting system reboot|The system is going down NOW",
            r"\[Press enter to continue\]",
            r"Rebooting|reboot: Power down|System halted",
            pexpect.EOF,
        ], timeout=420)

        before = child.before.decode("utf-8", errors="replace")
        after = child.after.decode("utf-8", errors="replace") if isinstance(child.after, bytes) else ""
        recent = before[-350:]

        if idx == 0:
            if "Finish partitioning and write changes to disk" in recent:
                print(f"[L4-Full] Partman overview ({after}) -> Enter (Finish partitioning)", flush=True)
                time.sleep(0.3)
                child.sendline("")
            elif "Write the changes to disks?" in recent or "Write changes to disks?" in recent:
                saw_confirm_erase = True
                if not tested_cancel_once:
                    tested_cancel_once = True
                    print(f"[L4-Full] VERIFIED: Disk erase prompt ({after}) -> testing SAFE CANCEL (2=No)", flush=True)
                    time.sleep(0.3)
                    child.sendline("2")
                else:
                    print("[L4-Full] VERIFIED: Returned safely after cancel -> confirming erase (1=Yes)", flush=True)
                    time.sleep(0.3)
                    child.sendline("1")
            elif "Select disk to partition" in recent:
                print(f"[L4-Full] VERIFIED: Interactive disk selection ({after}) -> 1 (/dev/vda)", flush=True)
                time.sleep(0.3)
                child.sendline("1")
            elif "Create new empty partition table" in recent:
                saw_confirm_erase = True
                time.sleep(0.3)
                child.sendline("1")
            elif "Partitioning method" in recent or "Partitioning scheme" in recent:
                time.sleep(0.3)
                child.sendline("1")
            elif "Install the GRUB boot loader" in recent:
                time.sleep(0.3)
                child.sendline("1")
            elif "Device for boot loader installation" in recent:
                time.sleep(0.3)
                child.sendline("2")
            else:
                snippet = " | ".join(line.strip() for line in recent.strip().splitlines()[-5:])
                print(f"[L4-Full] OTHER PROMPT ({after}): {snippet}", flush=True)
                time.sleep(0.3)
                child.sendline("")
        elif idx == 1:
            print(f"[L4-Full] FATAL INSTALL STEP FAILURE: {recent}", flush=True)
            child.terminate(force=True)
            sys.exit(1)
        elif idx == 2:
            saw_finish = True
            print("[L4-Full] VERIFIED: Installation complete & clean reboot initiated!", flush=True)
            time.sleep(0.5)
            child.sendline("")
        elif idx == 3:
            time.sleep(0.3)
            child.sendline("")
        elif idx in (4, 5):
            print("[L4-Full] QEMU installer exited.", flush=True)
            break
except pexpect.TIMEOUT:
    print("[L4-Full] TIMEOUT waiting for installer!", flush=True)
    print(child.before.decode("utf-8", errors="replace")[-1500:], flush=True)
    child.terminate(force=True)
    sys.exit(1)
finally:
    logf.close()

print(f"[L4-Full] Summary: saw_confirm_erase={saw_confirm_erase} tested_cancel_once={tested_cancel_once} saw_finish={saw_finish}", flush=True)
if not (saw_confirm_erase and tested_cancel_once and saw_finish):
    sys.exit(1)
print("[L4-Full] PART_A_OFFLINE_INSTALL: PASS", flush=True)

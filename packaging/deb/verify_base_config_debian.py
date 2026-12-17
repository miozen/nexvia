#!/usr/bin/env python3
"""Verify base configuration transactions inside an isolated test guest."""
import concurrent.futures
import copy
import json
import os
from pathlib import Path
import signal
import socket
import sqlite3
import subprocess
import sys
import time

# Run as root only after the disposable KVM fixture has been initialized to v1,
# with a LAN client named baseclient and a test WAN in the same guest.
if (
    not __debug__
    or sys.argv[1:] != ["--disposable-debian-kvm"]
    or os.geteuid() != 0
    or not socket.gethostname().startswith("nexvia-base02-")
    or subprocess.check_output(["systemd-detect-virt", "--vm"], text=True).strip() not in ("kvm", "qemu")
    or not Path("/run/netns/baseclient").exists()
):
    sys.exit("Use a disposable BASE-02 Debian KVM fixture with its own baseclient namespace")

state = Path("/var/lib/nexvia")
art = state / "last-good"
journal = art / "config-commit.json"
marker = art / "trial_unconfirmed.json"
lastgood = art / "last_good.json"
database = state / "config.db"
unit = "nexvia-ctl.service"
dropdir = Path("/etc/systemd/system/nexvia-dnsmasq.service.d")
dropin = dropdir / "90-base02-fixture.conf"
trigger = Path("/run/base02-crash-window")

def cmd(*args):
    return subprocess.check_output(args, text=True)

def ipc(action, payload=None, op=""):
    with socket.socket(socket.AF_UNIX) as sock:
        sock.settimeout(40)
        sock.connect("/run/nexvia/ctl.sock")
        sock.sendall((json.dumps({"action":action, "op_id":op, "payload":payload or {}})+"\n").encode())
        return json.load(sock.makefile())

def ok(action, payload=None, op=""):
    reply = ipc(action, payload, op)
    assert reply.get("ok"), (action, reply)
    return reply["data"]

def failure(action, payload, error, op=""):
    reply = ipc(action, payload, op)
    assert not reply.get("ok") and error in reply.get("error",""), (action, error, reply)
    print("REJECTED", action, error, flush=True)
    return reply["error"]

def check_dns(name, expected):
    actual = cmd("ip","netns","exec","baseclient","dig","+short","+time=2","+tries=1","@10.10.10.1",name).strip()
    assert actual == expected, (name, actual, expected)

def add_record(cfg, name, address):
    candidate = copy.deepcopy(cfg)
    candidate["dns"].setdefault("local_records", []).append({"name":name, "type":"A", "value":address})
    return candidate

def current():
    return ok("get_base_config")["config"]

def expect(version, pending=False, recover=False):
    with sqlite3.connect(database, timeout=5) as conn:
        generation, body = conn.execute("select version,payload_json from config_state where id=1").fetchone()
    assert generation == version, (generation,version)
    assert marker.exists() == pending and journal.exists() == recover, (marker.exists(), journal.exists(),pending,recover)
    if not recover:
        lg = json.loads(lastgood.read_text())
        assert lg["version"] == version and lg["config"] == json.loads(body), (lg["version"],version)
    assert "10.10.10.1/24" in cmd("ip", "-4", "-brief", "addr", "show", "dev", "br_lan1")
    assert cmd("ip","netns","exec","baseclient","curl","-kfsS","--max-time","5","https://10.10.10.1/api/v1/health")
    print(f"STATE sqlite={version} last_good={'blocked' if recover else version} trial={pending} journal={recover}", flush=True)

def wait_for(pred, timeout=35):
    deadline=time.monotonic()+timeout
    while time.monotonic()<deadline:
        try:
            if pred():
                return
        except (OSError, ValueError):
            pass
        time.sleep(.3)
    raise RuntimeError("condition timed out")

def start_trial(id, cfg, timeout=60):
    data=ok("begin_trial", {"trial_id":id,"expected_entry":"10.10.10.1","timeout_seconds":timeout,
                          "expected_version":cfg["version"],"config":cfg}, id)
    assert data["status"] == "TRIAL_PENDING", data
    return {"trial_id":id,"auth_entry":"10.10.10.1","authenticated":True,
            "candidate_sha256":data["candidate_sha256"],"expected_version":cfg["version"]}

base = current()
if base.get("version") != 1 or dropin.exists() or trigger.exists():
    sys.exit("Use a fresh fixture with the first configuration already committed")
expect(1)
normal = add_record(base,"ordinary.lan","192.0.2.77")
assert ok("commit_base_config",{"expected_version":1,"config":normal},"ordinary")["version"] == 2
expect(2)
check_dns("ordinary.lan","192.0.2.77")

trial = add_record(current(),"trial.lan","192.0.2.78")
trial["lans"][0]["extra_cidrs"]=["10.55.78.1/24"]
args = start_trial("base02-confirm",trial)
expect(2,True)
check_dns("trial.lan","192.0.2.78")
assert "10.55.78.1/24" in cmd("ip","-4","-brief","addr","show","dev","br_lan1")
failure("commit_base_config",{"expected_version":2,"config":trial},"conflict","blocked-write")
failure("confirm_trial",dict(args,expected_version=1),"version conflict","wrong-generation")
assert ok("confirm_trial",args,"confirmation")["version"] == 3
expect(3)
check_dns("trial.lan","192.0.2.78")

timeout_cfg=add_record(current(),"timeout.lan","192.0.2.79")
start_trial("base02-timeout",timeout_cfg,12)
check_dns("timeout.lan","192.0.2.79")
wait_for(lambda: not marker.exists())
expect(3)
check_dns("timeout.lan","")
print("INDEPENDENT_WATCHDOG_TIMEOUT=PASS")

cancel=add_record(current(),"cancel.lan","192.0.2.80")
start_trial("base02-cancel",cancel)
check_dns("cancel.lan","192.0.2.80")
assert ok("maintenance_rollback")["restored_version"] == 3
expect(3)
check_dns("cancel.lan","")
print("ACTIVE_CANCEL=PASS")
time.sleep(4)

fault=add_record(current(),"sqlitefault.lan","192.0.2.81")
with sqlite3.connect(database,timeout=10) as conn:
    conn.execute("create trigger cap_fault before update on config_state begin select raise(fail,'base02 SQLite write fault'); end")
try:
    failure("commit_base_config",{"expected_version":3,"config":fault},"base02 SQLite write fault","sqlite-failure")
finally:
    with sqlite3.connect(database,timeout=10) as conn:
        conn.execute("drop trigger cap_fault")
expect(3)
check_dns("sqlitefault.lan","")
time.sleep(4)

t5=add_record(current(),"t5.lan","192.0.2.82")
args=start_trial("base02-t5",t5)
check_dns("t5.lan","192.0.2.82")
lastgood.unlink()
lastgood.mkdir()
blocker = lastgood/"fixture"
blocker.write_text("directory blocking atomic rename")
error=failure("confirm_trial",args,"persist last_good failed","t5-failure")
assert "config_recovery_required" in error, error
expect(3,True,True)
check_dns("t5.lan","")
blocker.unlink()
lastgood.rmdir()
cmd("systemctl","restart",unit)
wait_for(lambda: not journal.exists())
expect(3)
check_dns("t5.lan","")
print("T5_PREVIOUS_GENERATION_RESTORED_AFTER_SERVICE_RESTART=PASS")
time.sleep(4)

dropdir.mkdir(exist_ok=True)
dropin.write_text("""[Service]
ExecStartPre=/bin/sh -c 'if grep -Fq linuxfault.lan /etc/dnsmasq.d/nexvia.conf; then exit 71; fi'
""")
cmd("systemctl","daemon-reload")
try:
    fault=add_record(current(),"linuxfault.lan","192.0.2.83")
    failure("commit_base_config",{"expected_version":3,"config":fault},"apply candidate","linux-failure")
finally:
    dropin.unlink()
    cmd("systemctl","daemon-reload")
expect(3)
check_dns("linuxfault.lan","")
print("REAL_LINUX_SERVICE_APPLY_FAILURE_AND_COMPENSATION=PASS")
time.sleep(4)

dropin.write_text("""[Service]
ExecStartPre=/bin/sh -c 'if grep -Fq processfault.lan /etc/dnsmasq.d/nexvia.conf; then touch /run/base02-crash-window; sleep 15; fi'
""")
cmd("systemctl","daemon-reload")
pid=int(cmd("systemctl","show","--value","-p","MainPID",unit))
future=concurrent.futures.ThreadPoolExecutor(1)
fault=add_record(current(),"processfault.lan","192.0.2.84")
request=future.submit(ipc,"commit_base_config",{"expected_version":3,"config":fault},"process-failure")
try:
    wait_for(trigger.exists)
    assert journal.exists()
    os.kill(pid,signal.SIGKILL)
    try:
        response=request.result(timeout=8)
        assert not response.get("ok"),response
    except (OSError,ValueError):
        pass
finally:
    dropin.unlink()
    cmd("systemctl","daemon-reload")
    cmd("systemctl","restart",unit)
    future.shutdown()
wait_for(lambda: not journal.exists())
expect(3)
check_dns("processfault.lan","")
assert int(cmd("systemctl","show","--value","-p","MainPID",unit)) != pid
print("REAL_PROCESS_SIGKILL_AND_RECOVERY=PASS")
print("BASE02_TRANSACTION_SMOKE=PASS")

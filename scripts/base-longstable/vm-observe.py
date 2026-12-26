#!/usr/bin/env python3
"""Formal 72-hour BASE-09 observation in the dedicated, offline QEMU fixture."""
import argparse
import hashlib
import json
import re
import signal
import subprocess
import time
from datetime import datetime, timezone
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument('--evidence', type=Path, required=True)
parser.add_argument('--iso', type=Path, required=True)
parser.add_argument('--iso-sha256', required=True)
parser.add_argument('--source-sha', required=True)
parser.add_argument('--version', required=True)
parser.add_argument('--ssh-key', type=Path, required=True)
parser.add_argument('--hostname', required=True)
args = parser.parse_args()
ROOT = args.evidence
RUN_SECONDS = 72 * 3600
INTERVAL = 60
SERVICES = ['nexvia-ctl', 'nexvia-api', 'nexvia-dnsmasq', 'unbound', 'dnsdist', 'systemd-networkd']
if args.version != '0.23.0-base09-test7':
    SERVICES += ['dnsdist@ingress', 'nexvia-dns-association']
SERVICE_END = 2 + len(SERVICES)
SSH = ['ssh', '-i', str(args.ssh_key), '-o', 'UserKnownHostsFile=/tmp/base09-known-hosts', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=5', 'nexvia-maint@10.10.10.1']


def command(*argv, timeout=15):
    return subprocess.check_output(argv, text=True, stderr=subprocess.STDOUT, timeout=timeout).strip()


def client(*argv):
    return command('ip', 'netns', 'exec', 'client1', *argv)


def http4():
    return client('curl', '-fsS', '--max-time', '4', 'http://198.18.100.10:18081/')


def http6():
    return client('curl', '-g', '-6', '-fsS', '--max-time', '4', 'http://[2001:db8:990::1]:18082/')


def dns(provider):
    query = f'q{time.time_ns()}.labtest.nexvia-probe.net'
    answer = client('dig', '+time=3', '+tries=1', '+short', '@10.10.10.1', query)
    # The two providers intentionally return the same answer. Independently
    # verify the unique query was really received by the expected provider.
    with (ROOT / f'provider{provider}.log').open('rb') as log_file:
        log_file.seek(max(0, log_file.seek(0, 2) - 65536))
        assert query.encode() in log_file.read(), f'DNS query missing from ISP-{provider}: {query}'
    return answer


def log(payload):
    payload.update(utc=datetime.now(timezone.utc).isoformat(), elapsed=round(time.monotonic()-start, 2))
    with (ROOT / 'longstable.jsonl').open('a') as output:
        output.write(json.dumps(payload, ensure_ascii=False)+'\n')
        output.flush()


def guest():
    return command(*SSH, 'cat /proc/sys/kernel/random/boot_id /proc/uptime; systemctl is-active '+ ' '.join(SERVICES) +'; grep "^cpu " /proc/stat; grep -E "^(MemTotal|MemAvailable):" /proc/meminfo; df -Pk /var; sudo -n journalctl --disk-usage')


def converge(expected4, expected6, provider, limit):
    begun = time.monotonic()
    while time.monotonic()-begun < limit:
        try:
            a, b = http4(), http6()
            if (a, b) == (expected4, expected6) and dns(provider) == '8.8.4.11':
                log({'type': 'fault_converged', 'ipv4': a, 'ipv6': b, 'dns_provider': provider, 'seconds': round(time.monotonic()-begun, 2)})
                return
        except (AssertionError, subprocess.SubprocessError, OSError) as exc:
            if isinstance(exc, InterruptedError):
                raise
            log({'type': 'fault_attempt', 'provider': provider, 'error': str(exc)})
        time.sleep(3)
    raise AssertionError(f'fault did not converge: {expected4}/{expected6}/DNS-{provider}')


def fault():
    log({'type': 'fault_start'})
    nft = ('ip', 'netns', 'exec', 'provider1', 'nft')
    command(*nft, 'add', 'table', 'inet', 'longstable_fault')
    try:
        command(*nft, 'add', 'chain', 'inet', 'longstable_fault', 'input', '{ type filter hook input priority 0; policy accept; }')
        for selector in [('ip', 'daddr', '198.18.100.10'), ('ip6', 'daddr', '2001:db8:990::1'), ('icmpv6', 'type', 'echo-request'), ('udp', 'dport', '53'), ('tcp', 'dport', '53')]:
            command(*nft, 'add', 'rule', 'inet', 'longstable_fault', 'input', *selector, 'counter', 'drop')
        converge('ISP-2', 'ISP6-2', 2, 120)
    finally:
        try:
            log({'type': 'fault_counters', 'rules': command(*nft, 'list', 'table', 'inet', 'longstable_fault')})
        finally:
            command(*nft, 'delete', 'table', 'inet', 'longstable_fault')
    converge('ISP-1', 'ISP6-1', 1, 180)
    log({'type': 'fault_complete'})


def interrupted(signum, _frame):
    raise InterruptedError(f'signal {signum}')


def resource_summary():
    samples = []
    with (ROOT / 'longstable.jsonl').open() as evidence:
        for line in evidence:
            row = json.loads(line)
            if row['type'] == 'sample':
                samples.append(row)
    if not samples:
        return {}
    memory = [int(re.search(r'MemAvailable:\s+(\d+)', row['guest']).group(1)) for row in samples]
    disks = [int(row['guest'].splitlines()[SERVICE_END+4].split()[2]) for row in samples]
    first, last = samples[0], samples[-1]
    cpu_first = [int(x) for x in first['guest'].splitlines()[SERVICE_END].split()[1:9]]
    cpu_last = [int(x) for x in last['guest'].splitlines()[SERVICE_END].split()[1:9]]
    cpu_delta = [b-a for a,b in zip(cpu_first,cpu_last)]
    return {'first_sample_utc': first['utc'], 'last_sample_utc': last['utc'],
            'boot_id': boot, 'iso_sha256': args.iso_sha256, 'source_sha': args.source_sha,
            'guest_uptime_seconds': float(last['guest'].splitlines()[1].split()[0])-float(first['guest'].splitlines()[1].split()[0]),
            'memory_available_kib': {'first': memory[0], 'last': memory[-1], 'min': min(memory), 'max': max(memory)},
            'disk_used_kib': {'first': disks[0], 'last': disks[-1], 'max': max(disks)},
            'cpu_busy_percent': round(100*(sum(cpu_delta)-cpu_delta[3]-cpu_delta[4])/sum(cpu_delta),2) if sum(cpu_delta)>0 else None,
            'journal_first': first['guest'].splitlines()[-1], 'journal_last': last['guest'].splitlines()[-1],
            'max_sample_gap_seconds': round(max((b['elapsed']-a['elapsed'] for a,b in zip(samples,samples[1:])),default=0),2)}


assert args.hostname.startswith('nexvia-base09-') and command('hostname') == args.hostname
assert not (ROOT / 'longstable.jsonl').exists(), 'existing evidence must be preserved'
with args.iso.open('rb') as iso_file:
    assert hashlib.file_digest(iso_file, 'sha256').hexdigest() == args.iso_sha256
assert command(*SSH, 'dpkg-query -W nexvia-base').split() == ['nexvia-base', args.version]
start = time.monotonic()
initial_wall = last_wall = time.time()
initial_guest = guest().splitlines()
boot = initial_guest[0]
initial_uptime = float(initial_guest[1].split()[0])
loan = Path('/tmp/base09-client1.leases')
lease_times = set()
fault_at = [6*3600, 30*3600, 54*3600]
fault_count = errors = sample_count = 0
verdict = 'INTERRUPTED'
guest_seconds = None
log({'type': 'start', 'candidate_iso_sha256': args.iso_sha256, 'source_sha': args.source_sha, 'guest_boot_id': boot, 'planned_seconds': RUN_SECONDS})
for sig in (signal.SIGTERM, signal.SIGINT):
    signal.signal(sig, interrupted)
try:
    while True:
        now = time.monotonic()
        if time.time()-last_wall > 360 or time.time() < last_wall:
            log({'type': 'clock_gap', 'seconds': time.time()-last_wall})
            errors += 1
        last_wall = time.time()
        try:
            g = guest()
            assert g.splitlines()[0] == boot, 'guest unexpectedly rebooted'
            assert all(line == 'active' for line in g.splitlines()[2:SERVICE_END]), g
            a, b, c = http4(), http6(), dns(1)
            assert (a, b, c) == ('ISP-1', 'ISP6-1', '8.8.4.11'), (a, b, c)
            assert loan.exists()
            lease_times.add(loan.stat().st_mtime_ns)
            log({'type': 'sample', 'ipv4': a, 'ipv6': b, 'dns': c, 'lease_mtime_ns': loan.stat().st_mtime_ns, 'guest': g})
            sample_count += 1
        except (AssertionError, subprocess.SubprocessError, OSError) as exc:
            if isinstance(exc, InterruptedError):
                raise
            errors += 1
            log({'type': 'sample_failure', 'error': str(exc)})
        if fault_at and now-start >= fault_at[0]:
            fault_at.pop(0)
            try:
                fault()
                fault_count += 1
            except (AssertionError, subprocess.SubprocessError, OSError) as exc:
                if isinstance(exc, InterruptedError):
                    raise
                errors += 1
                log({'type': 'fault_failure', 'error': str(exc)})
            last_wall = time.time()
        if now-start >= RUN_SECONDS and time.time()-initial_wall >= RUN_SECONDS:
            final_guest = guest().splitlines()
            guest_seconds = float(final_guest[1].split()[0]) - initial_uptime
            verdict = 'PASS' if errors == 0 and len(lease_times)>3 and fault_count == 3 and final_guest[0] == boot and guest_seconds >= RUN_SECONDS else 'FAIL'
            break
        time.sleep(INTERVAL)
except BaseException as exc:
    log({'type': 'interrupted', 'error': repr(exc)})
finally:
    result = {'type': 'end', 'verdict': verdict, 'errors': errors, 'samples': sample_count, 'dhcp_lease_updates': max(0, len(lease_times)-1), 'completed_faults': fault_count, 'guest_uptime_seconds': guest_seconds, 'wall_seconds': round(time.time()-initial_wall, 2), 'monotonic_seconds': round(time.monotonic()-start, 2), 'passed': verdict == 'PASS'}
    try:
        result['resources'] = resource_summary()
    except (ValueError, IndexError, AttributeError, OSError) as exc:
        result['resource_summary_error'] = str(exc)
        if verdict == 'PASS':
            verdict = 'FAIL'
            result.update(verdict=verdict, passed=False)
    log(result)
    path = ROOT / 'longstable-summary.json.tmp'
    path.write_text(json.dumps(result, indent=2)+'\n')
    path.replace(ROOT / 'longstable-summary.json')
    path = ROOT / 'longstable.exit.tmp'
    path.write_text(('0' if verdict == 'PASS' else '1' if verdict == 'FAIL' else '3')+'\n')
    path.replace(ROOT / 'longstable.exit')
raise SystemExit(0 if verdict == 'PASS' else 1 if verdict == 'FAIL' else 3)

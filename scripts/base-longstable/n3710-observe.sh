#!/bin/bash
# Run as root on the isolated, freshly installed N3710. Read-only probes.
set -euo pipefail
umask 077
if [[ $# != 2 || $EUID != 0 ]]; then
    echo 'Usage: sudo n3710-observe.sh NEW-OUTPUT-DIRECTORY EXPECTED-DEB-VERSION' >&2
    exit 2
fi
root=$1
expected=$2
[[ $(dpkg-query -W -f='${Version}' nexvia-base) == "$expected" ]] || exit 2
mkdir -m 700 "$root" # never append to an earlier test
boot=$(cat /proc/sys/kernel/random/boot_id)
services=(nexvia-ctl nexvia-api nexvia-dnsmasq unbound dnsdist systemd-networkd)
start=$(date +%s)
start_up=$(cut -d. -f1 /proc/uptime)
last=$start
errors=0
samples=0
previous_services=""
previous_cpu=""
printf 'started_utc=%s\nboot_id=%s\nversion=%s\nexpected_seconds=604800\n' "$(date -u -Is)" "$boot" "$expected" > "$root/start.txt"
finish() {
    local code=$?
    trap - EXIT
    printf 'exit=%s\nerrors=%s\nsamples=%s\nwall_seconds=%s\nuptime_seconds=%s\nended_utc=%s\n' "$code" "$errors" "$samples" "$(($(date +%s)-start))" "$(($(cut -d. -f1 /proc/uptime)-start_up))" "$(date -u -Is)" > "$root/result.txt.tmp"
    mv "$root/result.txt.tmp" "$root/result.txt"
    exit "$code"
}
trap finish EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
{
    uname -a; cat /proc/cmdline; cat /etc/os-release
    dpkg-query -W nexvia-base systemd dnsdist unbound dnsmasq-base
    for file in bios_vendor bios_version bios_date; do cat "/sys/class/dmi/id/$file"; done
    grep -m1 microcode /proc/cpuinfo || true
    for f in /sys/devices/system/cpu/cpuidle/current_*; do printf '%s ' "$f"; cat "$f"; done
    for f in /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor /sys/module/pcie_aspm/parameters/policy; do [[ ! -r $f ]] || cat "$f"; done
    for state in /sys/devices/system/cpu/cpu0/cpuidle/state*; do [[ ! -d $state ]] || paste "$state/name" "$state/desc"; done
    command -v lspci >/dev/null && timeout 5 lspci -nnk || true
    for iface in /sys/class/net/*; do
        name=${iface##*/}
        printf '\ninterface=%s\n' "$name"
        for f in vendor device subsystem_vendor subsystem_device; do [[ ! -r $iface/device/$f ]] || cat "$iface/device/$f"; done
        if command -v ethtool >/dev/null; then
            timeout 3 ethtool -i "$name" || true
            timeout 3 ethtool "$name" || true
            timeout 3 ethtool --show-eee "$name" || true
        fi
    done
    systemd-analyze cat-config systemd/journald.conf
    systemd-analyze cat-config systemd/sleep.conf
    timeout 8 journalctl --list-boots --no-pager
    timeout 8 journalctl --disk-usage
    df -Pk /var; free -k; ip -br link; ip -br address
} > "$root/baseline.txt" 2>&1
while :; do
    now=$(date +%s); up=$(cut -d. -f1 /proc/uptime)
    if [[ $(cat /proc/sys/kernel/random/boot_id) != "$boot" ]] || (( now-last>120 || now<last )); then
        printf '%s continuity_failure wall_gap=%s\n' "$(date -u -Is)" "$((now-last))" >> "$root/events.log"
        exit 1
    fi
    last=$now
    begin=$SECONDS
    begin_ns=$(date +%s%N)
    {
        printf '\nSAMPLE utc=%s uptime=%s boot=%s\n' "$(date -u -Is)" "$up" "$boot"
        cpu=$(head -n1 /proc/stat)
        printf '%s\n' "$cpu"
        if [[ -n $previous_cpu ]]; then
            awk -v prev="$previous_cpu" -v cur="$cpu" 'BEGIN {split(prev,a);split(cur,b); for(i=2;i<=9;i++) total+=b[i]-a[i]; idle=(b[5]-a[5])+(b[6]-a[6]); if(total>0) printf "cpu_busy_pct=%.2f\n",100*(total-idle)/total}'
        fi
        previous_cpu=$cpu
        grep -E '^(MemTotal|MemAvailable|SwapTotal|SwapFree):' /proc/meminfo
        for f in /sys/class/thermal/thermal_zone*/temp /sys/class/hwmon/hwmon*/temp*_input /sys/devices/system/cpu/cpu[0-9]*/cpuidle/state*/time; do
            [[ ! -r $f ]] || { printf '%s ' "$f"; cat "$f"; }
        done
        cat /proc/net/dev
        ip -br link
        for f in /proc/sys/net/netfilter/nf_conntrack_{count,max}; do [[ ! -r $f ]] || { printf '%s ' "$f"; cat "$f"; }; done
        if service_state=$(timeout 8 systemctl show -p Id,ActiveState,SubState,NRestarts,MainPID,MemoryCurrent,TasksCurrent,CPUUsageNSec "${services[@]}"); then
            printf '%s\n' "$service_state"
            active_count=$(grep -c '^ActiveState=active$' <<< "$service_state" || true)
            fingerprint=$(grep -E '^(Id|NRestarts|MainPID)=' <<< "$service_state")
            if [[ $active_count != ${#services[@]} ]]; then
                errors=$((errors+1)); printf '%s core_service_inactive active_count=%s\n' "$(date -u -Is)" "$active_count" >> "$root/events.log"
            fi
            if [[ -n $previous_services && $fingerprint != "$previous_services" ]]; then
                errors=$((errors+1)); printf '%s core_service_process_changed\n' "$(date -u -Is)" >> "$root/events.log"
            fi
            previous_services=$fingerprint
        else
            errors=$((errors+1)); printf '%s core_service_probe_failed\n' "$(date -u -Is)" >> "$root/events.log"
        fi
        if (( samples%5==0 )); then
            df -Pk /var; timeout 8 journalctl --disk-usage
            find /var/lib/nexvia /var/lib/nexvia-api -maxdepth 2 -type f \( -name '*.db' -o -name '*.sqlite*' -o -name '*.db-wal' \) -printf '%s %p\n' 2>/dev/null || true
            timeout 8 journalctl -k --since '5 minutes ago' -p warning --no-pager -n 80 || true
        fi
        printf 'sample_seconds=%s sample_ms=%s\n' "$((SECONDS-begin))" "$((($(date +%s%N)-begin_ns)/1000000))"
    } >> "$root/samples.log" 2>&1
    samples=$((samples+1))
    # Fixed duration and explicit maximum evidence size. Stop with a failure
    # rather than rotating away the original evidence.
    if (( $(stat -c %s "$root/samples.log") > 134217728 )); then
        printf '%s evidence_limit\n' "$(date -u -Is)" >> "$root/events.log"; exit 1
    fi
    if (( now-start>=604800 && up-start_up>=604800 )); then
        [[ $errors == 0 ]]; exit $?
    fi
    delay=$((60-SECONDS+begin)); if (( delay>0 )); then sleep "$delay"; fi
done

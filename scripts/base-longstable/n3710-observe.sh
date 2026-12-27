#!/bin/bash
# Run as root on the isolated, freshly installed N3710. Read-only probes.
set -euo pipefail
umask 077
if [[ $# -lt 2 || $# -gt 3 || $EUID != 0 ]]; then
    echo 'Usage: sudo n3710-observe.sh NEW-OUTPUT-DIRECTORY EXPECTED-DEB-VERSION [formal|idle]' >&2
    exit 2
fi
root=$1
expected=$2
mode=${3:-formal}
case "$mode" in
    formal) interval=60; duration=604800 ;;
    idle) interval=300; duration=172800 ;;
    *) exit 2 ;;
esac
# Optional active probes are deliberately explicit; idle mode never sends traffic.
wan_iface=${NEXVIA_OBSERVE_WAN:-}
gateway=${NEXVIA_OBSERVE_GATEWAY:-}
ipv4_probe=${NEXVIA_OBSERVE_IPV4:-}
ipv6_probe=${NEXVIA_OBSERVE_IPV6:-}
dns_name=${NEXVIA_OBSERVE_DNS:-}
if [[ $mode == idle && -n "$gateway$ipv4_probe$ipv6_probe$dns_name" ]]; then
    echo 'Idle comparison must not generate active probes' >&2; exit 2
fi
if [[ -n $gateway && -z $wan_iface ]]; then exit 2; fi
if [[ -n $wan_iface && ! -d /sys/class/net/$wan_iface ]]; then exit 2; fi
[[ $(dpkg-query -W -f='${Version}' nexvia-base) == "$expected" ]] || exit 2
mkdir -m 700 "$root" # never append to an earlier test
boot=$(cat /proc/sys/kernel/random/boot_id)
services=(nexvia-ctl nexvia-api nexvia-dnsmasq unbound dnsdist systemd-networkd)
# Older candidates lack these units; the new package installs the writer.
if [[ -f /usr/lib/systemd/system/nexvia-dns-association.service || -f /lib/systemd/system/nexvia-dns-association.service ]]; then
    services+=(dnsdist@ingress nexvia-dns-association)
fi
start=$(date +%s)
start_up=$(cut -d. -f1 /proc/uptime)
last=$start
errors=0
samples=0
previous_services=""
previous_cpu=""
previous_link=""
previous_rpf=""
previous_wan_dhcp_ipv4=""
journal_since=$start
last_up=$start_up
probe_failures=0
previous_probe=""
touch "$root/events.log" "$root/network-events.log" "$root/kernel-events.log"
printf 'started_utc=%s\nboot_id=%s\nversion=%s\nexpected_seconds=%s\nmode=%s\ninterval_seconds=%s\nwan=%s\ngateway=%s\nipv4_probe=%s\nipv6_probe=%s\ndns_probe=%s\n' "$(date -u -Is)" "$boot" "$expected" "$duration" "$mode" "$interval" "$wan_iface" "$gateway" "$ipv4_probe" "$ipv6_probe" "$dns_name" > "$root/start.txt"
finish() {
    local code=$?
    trap - EXIT
    printf 'mode=%s\nexit=%s\nerrors=%s\nprobe_failures=%s\nsamples=%s\nwall_seconds=%s\nuptime_seconds=%s\nended_utc=%s\n' "$mode" "$code" "$errors" "$probe_failures" "$samples" "$(($(date +%s)-start))" "$(($(cut -d. -f1 /proc/uptime)-start_up))" "$(date -u -Is)" > "$root/result.txt.tmp"
    mv "$root/result.txt.tmp" "$root/result.txt"
    timeout 5 sync -d "$root/result.txt" || true
    exit "$code"
}
trap finish EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
{
    uname -a; cat /proc/cmdline; cat /etc/os-release
    dpkg-query -W nexvia-base systemd dnsdist unbound dnsmasq-base
    for file in bios_vendor bios_version bios_date; do [[ ! -r /sys/class/dmi/id/$file ]] || cat "/sys/class/dmi/id/$file"; done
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
    timeout 8 systemctl list-timers --all --no-pager
    ls -la /sys/fs/pstore /var/lib/systemd/pstore 2>/dev/null || true
} > "$root/baseline.txt" 2>&1
while :; do
    now=$(date +%s); up=$(cut -d. -f1 /proc/uptime)
    if [[ $(cat /proc/sys/kernel/random/boot_id) != "$boot" ]] || (( now-last>interval*2 || now<last || up-last_up>interval*2 || up<last_up )); then
        printf '%s continuity_failure wall_gap=%s\n' "$(date -u -Is)" "$((now-last))" >> "$root/events.log"
        exit 1
    fi
    wall_delta=$((now-last)); uptime_delta=$((up-last_up))
    if (( wall_delta-uptime_delta > 5 || uptime_delta-wall_delta > 5 )); then
        printf '%s clock_offset_changed wall_delta=%s uptime_delta=%s\n' "$(date -u -Is)" "$wall_delta" "$uptime_delta" >> "$root/events.log"
    fi
    last=$now; last_up=$up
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
        link=$(timeout 5 ip -br link) || { link=UNKNOWN; errors=$((errors+1)); }
        printf '%s\n' "$link"
        if [[ -n $previous_link && $link != "$previous_link" ]]; then
            printf '%s link_state_changed\n%s\n' "$(date -u -Is)" "$link" >> "$root/events.log"
        fi
        previous_link=$link
        for f in /sys/class/net/*/carrier /sys/class/net/*/carrier_changes /sys/class/net/*/statistics/{rx_errors,tx_errors,rx_dropped,tx_dropped}; do
            [[ ! -r $f ]] || { printf '%s ' "$f"; cat "$f" || true; }
        done
        for f in /proc/pressure/{cpu,memory,io} /proc/sys/fs/file-nr /proc/net/softnet_stat; do
            [[ ! -r $f ]] || { printf '%s\n' "$f"; cat "$f"; }
        done
        # Collect independent IPv4/IPv6 policy state, including PD lifetimes.
        timeout 5 ip -br address || true
        timeout 5 ip -6 addr show scope global || true
        for af in -4 -6; do
            timeout 5 ip "$af" rule show || true
            timeout 5 ip "$af" route show table all || true
        done
        for f in /proc/sys/net/ipv4/conf/*/rp_filter; do
            [[ ! -r $f ]] || { printf '%s ' "$f"; cat "$f"; }
        done
        # Read kernel counters directly, without nstat history updates.
        rpf=$(awk '/^TcpExt:/ { if (!column) { for(i=2;i<=NF;i++) if($i=="IPReversePathFilter") column=i } else { print $column; exit } }' /proc/net/netstat)
        printf 'IPReversePathFilter=%s\n' "${rpf:-UNKNOWN}"
        if [[ -n $rpf && -n $previous_rpf && $rpf != "$previous_rpf" ]]; then
            printf '%s rpf_counter_changed before=%s after=%s\n' "$(date -u -Is)" "$previous_rpf" "$rpf" >> "$root/events.log"
        fi
        previous_rpf=$rpf
        if command -v nft >/dev/null; then
            printf 'dns_association_gate:\n'
            timeout 3 nft list set inet nexvia_base dns_assoc_ready || true
            printf 'pd_authorization_sets:\n'
            timeout 3 nft list set inet nexvia_base pd_forward_sources || true
            timeout 3 nft list set inet nexvia_base pd_output_sources || true
        fi
        # Lease metadata avoids copying lease identifiers or config secrets.
        find /var/lib/misc -maxdepth 1 -type f -name '*leases*' -printf '%T@ %s %p\n' 2>/dev/null || true
        find /run/systemd/netif/leases -maxdepth 1 -type f -printf '%T@ %s %p\n' 2>/dev/null || true
        if [[ -n $wan_iface ]]; then
            if addresses=$(timeout 5 ip -o -4 addr show dev "$wan_iface" scope global dynamic); then
                wan_dhcp_ipv4=$(awk '{print $4}' <<< "$addresses" | sort | paste -sd, -)
                wan_dhcp_ipv4=${wan_dhcp_ipv4:-NONE}
                printf 'wan_dhcp_ipv4=%s\n' "$wan_dhcp_ipv4"
                if [[ -n $previous_wan_dhcp_ipv4 && $wan_dhcp_ipv4 != "$previous_wan_dhcp_ipv4" ]]; then
                    printf '%s wan_dhcp_ipv4_changed interface=%s previous=%s current=%s\n' "$(date -u -Is)" "$wan_iface" "$previous_wan_dhcp_ipv4" "$wan_dhcp_ipv4" >> "$root/events.log"
                fi
                previous_wan_dhcp_ipv4=$wan_dhcp_ipv4
            else
                errors=$((errors+1))
                printf '%s wan_dhcp_ipv4_read_failed interface=%s\n' "$(date -u -Is)" "$wan_iface" >> "$root/events.log"
            fi
        fi
        if [[ $mode == formal ]]; then
            probe_result=""
            if [[ -n $gateway ]]; then
                if timeout 4 ping -4 -c 1 -W 2 -I "$wan_iface" "$gateway"; then probe_result+="gateway=OK "; else probe_result+="gateway=FAIL "; fi
            fi
            if [[ -n $ipv4_probe ]]; then
                timeout 3 ip -4 route get "$ipv4_probe" || true
                if timeout 4 ping -4 -c 1 -W 2 "$ipv4_probe"; then probe_result+="ipv4=OK "; else probe_result+="ipv4=FAIL "; fi
                if [[ -n $wan_iface ]]; then
                    timeout 3 ip -4 route get "$ipv4_probe" oif "$wan_iface" || true
                    if timeout 4 ping -4 -c 1 -W 2 -I "$wan_iface" "$ipv4_probe"; then probe_result+="ipv4_bound=OK "; else probe_result+="ipv4_bound=FAIL "; fi
                fi
            fi
            if [[ -n $ipv6_probe ]]; then
                timeout 3 ip -6 route get "$ipv6_probe" || true
                if timeout 4 ping -6 -c 1 -W 2 "$ipv6_probe"; then probe_result+="ipv6=OK "; else probe_result+="ipv6=FAIL "; fi
            fi
            if [[ -n $dns_name ]]; then
                if answer=$(timeout 5 dig +time=2 +tries=1 +dnssec +adflag +noall +comments +answer @127.0.0.1 "$dns_name" A) && [[ $answer == *"status: NOERROR"* && $answer =~ ANSWER:[[:space:]]*[1-9] ]]; then
                    printf '%s\n' "$answer"; probe_result+="dns=OK "
                else
                    printf '%s\n' "${answer:-}"; probe_result+="dns=FAIL "
                fi
                if answer6=$(timeout 5 dig +time=2 +tries=1 +dnssec +adflag +noall +comments +answer @127.0.0.1 "$dns_name" AAAA) && [[ $answer6 == *"status: NOERROR"* ]]; then
                    printf '%s\n' "$answer6"
                    if [[ $answer6 =~ ANSWER:[[:space:]]*[1-9] ]]; then probe_result+="dns_aaaa=OK "; else probe_result+="dns_aaaa=NODATA "; fi
                else
                    printf '%s\n' "${answer6:-}"; probe_result+="dns_aaaa=FAIL "
                fi
            fi
            printf 'active_probes=%s\n' "${probe_result:-NOT_CONFIGURED}"
            if [[ $probe_result == *FAIL* ]]; then probe_failures=$((probe_failures+1)); fi
            if [[ $probe_result != "$previous_probe" ]]; then
                printf '%s active_probe_transition %s\n' "$(date -u -Is)" "${probe_result:-NOT_CONFIGURED}" >> "$root/events.log"
                previous_probe=$probe_result
            fi
        fi
        # Persist relevant transitions separately from the bounded system journal.
        if timeout 8 journalctl -b --no-pager -o short-iso-precise --since "@$journal_since" --until "@$now" \
            -u nexvia-ctl -u systemd-networkd -u dnsdist -u dnsdist@ingress -u nexvia-dns-association -u unbound -u nexvia-dnsmasq > "$root/.network-events.tmp" && \
            cat "$root/.network-events.tmp" >> "$root/network-events.log" && \
            sed -nE '/systemd-networkd\[.*\].*(DAD conflict|IPv4ACD|address conflict|DHCPDECLINE|DHCPv4 address.*(acquired|lost)|DHCP lease lost)/I{s/^/dhcpv4_event: /;p;}' "$root/.network-events.tmp" >> "$root/events.log" && \
            sed -nE '/NexVia networkd ACD: /{s/^/networkd_acd_mode: /;p;}' "$root/.network-events.tmp" >> "$root/events.log" && \
            timeout 8 journalctl -b -k --no-pager -o short-iso-precise --since "@$journal_since" --until "@$now" >> "$root/kernel-events.log"; then
            journal_since=$now
        else
            errors=$((errors+1))
            printf '%s journal_read_failed\n' "$(date -u -Is)" >> "$root/events.log"
        fi
        rm -f "$root/.network-events.tmp"
        for f in /proc/sys/net/netfilter/nf_conntrack_{count,max}; do [[ ! -r $f ]] || { printf '%s ' "$f"; cat "$f"; }; done
        if service_state=$(timeout 8 systemctl show -p Id,ActiveState,SubState,NRestarts,MainPID,MemoryCurrent,TasksCurrent,CPUUsageNSec "${services[@]}"); then
            printf '%s\n' "$service_state"
            while read -r pid; do
                if [[ $pid =~ ^[1-9][0-9]*$ && -d /proc/$pid/fd ]]; then
                    printf 'process_pid=%s fd_count=%s\n' "$pid" "$({ ls -U /proc/"$pid"/fd 2>/dev/null || true; } | wc -l)"
                    printf 'process_pid=%s executable=%s\n' "$pid" "$(readlink /proc/"$pid"/exe 2>/dev/null || true)"
                fi
            done < <(awk -F= '/^MainPID=/ {print $2}' <<< "$service_state")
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
        if (( samples%5==0 )) || [[ $mode == idle ]]; then
            timeout 5 df -Pk /var || true; timeout 8 journalctl --disk-usage || true
            if command -v chronyc >/dev/null; then timeout 3 chronyc tracking || true; fi
            find /var/lib/nexvia /var/lib/nexvia-api -maxdepth 2 -type f \( -name '*.db' -o -name '*.sqlite*' -o -name '*.db-wal' \) -printf '%s %p\n' 2>/dev/null || true
            timeout 8 journalctl -k --since '5 minutes ago' -p warning --no-pager -n 80 || true
        fi
        printf 'sample_seconds=%s sample_ms=%s\n' "$((SECONDS-begin))" "$((($(date +%s%N)-begin_ns)/1000000))"
    } >> "$root/samples.log" 2>&1
    samples=$((samples+1))
    # Fixed duration and explicit maximum evidence size. Stop with a failure
    # rather than rotating away the original evidence.
    if ! timeout 5 sync -d "$root/samples.log" "$root/events.log" "$root/network-events.log" "$root/kernel-events.log"; then
        printf '%s evidence_sync_failed\n' "$(date -u -Is)" >> "$root/events.log"; exit 1
    fi
    # The N3710 test8 samples alone projected beyond 128 MiB over 168h.
    # Allow room for detailed DNS health-check errors while remaining bounded.
    if (( $(stat -c %s "$root/samples.log") + $(stat -c %s "$root/network-events.log") + $(stat -c %s "$root/kernel-events.log") + $(stat -c %s "$root/events.log") > 268435456 )); then
        printf '%s evidence_limit\n' "$(date -u -Is)" >> "$root/events.log"; exit 1
    fi
    if (( now-start>=duration && up-start_up>=duration )); then
        if [[ $mode == formal && ( -z $gateway || -z $ipv4_probe || -z $ipv6_probe || -z $dns_name ) ]]; then exit 2; fi
        [[ $errors == 0 && $probe_failures == 0 ]]; exit $?
    fi
    delay=$((interval-SECONDS+begin)); if (( delay>0 )); then sleep "$delay"; fi
done

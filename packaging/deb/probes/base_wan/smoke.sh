#!/bin/bash
set -Eeuo pipefail
umask 077
mode=${1:?pd or ppp}
case "$mode" in pd|ppp) ;; *) exit 2 ;; esac
[[ "$(hostname)" = nexvia-base03-* && "$EUID" = 0 ]]
case "$(systemd-detect-virt --vm)" in kvm|qemu) ;; *) exit 2 ;; esac
[[ "${2:-}" = --disposable-debian-kvm ]]
[[ ! -e /run/netns/baseclient && ! -e /run/netns/basewan ]]
diagnose() {
  local rc=$?
  if ((rc)); then
    systemctl --no-pager --failed || true
    ip -br addr || true
    ip -4 rule show || true
    ip -6 rule show || true
    ip -4 route show table 201 || true
    ip -4 route show table 202 || true
    ip -6 route show table 201 || true
    ip -6 route show table main || true
    ip -n baseclient -6 route show || true
    ip -n baseclient -6 addr show || true
    ip -n basewan -6 route show || true
    ip -6 route get 2001:db8:990::1 || true
    sysctl net.ipv6.conf.all.forwarding net.ipv6.conf.br_lan1.forwarding || true
    nft list table inet nexvia_base || true
    tail -n 40 /var/tmp/base03-{pd,radvd,ac1,ac2,wan}.log 2>/dev/null || true
    journalctl --no-pager -n 70 -u nexvia-pppoe@wan1 -u nexvia-pppoe@wan2 -u systemd-networkd || true
  fi
}
trap diagnose EXIT
for svc in systemd-networkd nftables unbound dnsdist nexvia-dnsmasq nexvia-ctl nexvia-api; do systemctl is-active "$svc"; done
ip netns add baseclient
ip link add lablanfix type veth peer name client0 netns baseclient
ip link set lablanfix up
ip -n baseclient link set lo up
ip -n baseclient link set client0 up
ip netns add basewan
ip link add labwanfix type veth peer name wansrv netns basewan
ip link set labwanfix up
ip -n basewan link set lo up
ip -n basewan link set wansrv up
ip -n basewan addr add 10.90.0.1/24 dev wansrv
ip netns exec basewan dnsmasq --conf-file=/dev/null --no-daemon --interface=wansrv --bind-interfaces --port=0 --dhcp-range=10.90.0.100,10.90.0.120,1h --dhcp-option=3,10.90.0.1 --leasefile-ro >/var/tmp/base03-wan.log 2>&1 &
ip netns exec basewan python3 -u -m http.server 18080 --bind 10.90.0.1 --directory /usr/share/nexvia/web >/var/tmp/base03-wan-http.log 2>&1 &
curl=(curl --silent --show-error --fail --max-time 25 --insecure)
url=https://10.10.10.1
"${curl[@]}" --retry 5 "$url/api/v1/health" >/dev/null
password=$(openssl rand -hex 16)
jq -n --arg password "$password" '{admin_username:"labadmin",admin_password:$password,lan_prefix:"10.10.10.1/24",wan_interface:"labwanfix",wan_mode:"dhcp",bound_ports:["lablanfix"],all_physical_ports:["lablanfix","labwanfix"]}' > /run/base03-init.json
"${curl[@]}" -H 'Content-Type: application/json' --data-binary @/run/base03-init.json "$url/api/v1/init/apply" | jq -e '.initialized and .ctl_committed'
rm /run/base03-init.json
mkdir -p /etc/netns/baseclient
cp -L /etc/resolv.conf /etc/netns/baseclient/resolv.conf
timeout 35 ip netns exec baseclient dhclient -4 -1 -v -pf /run/dhclient.baseclient.pid -lf /var/lib/dhcp/dhclient.baseclient.leases client0
ip -n baseclient -4 -br addr show dev client0 | grep '10\.10\.10\.1[0-9][0-9]/24'
ip netns exec baseclient ping -q -c 2 -W 2 10.10.10.1
ip netns exec baseclient dig +short +tries=1 +time=2 @10.10.10.1 nexvia.home.arpa | grep -Fx 10.10.10.1
ip netns exec baseclient curl -kfsS --max-time 5 "$url/api/v1/health" >/dev/null
for i in $(seq 1 15); do if ip -4 -br addr show dev labwanfix | grep -q '10\.90\.0\.'; then break; fi; sleep 2; done
ip -4 -br addr show dev labwanfix | grep '10\.90\.0\.'
ip netns exec baseclient curl -fsS --max-time 5 http://10.90.0.1:18080/ | grep -o '<title>[^<]*'
grep -E '^10\.90\.0\.1[0-2][0-9] .+"GET / HTTP/1.1" 200' /var/tmp/base03-wan-http.log
echo BASE03_CORE_DHCP_NAT=PASS
if [[ "$mode" = pd ]]; then
  systemctl stop radvd.service || true
  ip netns exec basewan sysctl -qw net.ipv6.conf.all.forwarding=1
  ip -n basewan -6 address add 2001:db8:110::1/64 dev wansrv nodad
  cat >/etc/radvd-nexvia-fixture.conf <<'RA'
interface wansrv {
 AdvSendAdvert on;
 MinRtrAdvInterval 3;
 MaxRtrAdvInterval 4;
 AdvManagedFlag on;
 prefix 2001:db8:110::/64 { AdvOnLink on; AdvAutonomous on; };
};
RA
  ip netns exec basewan python3 -u /var/tmp/nexvia-wan-probe/pd-reply.py >/var/tmp/base03-pd.log 2>&1 &
  pd_pid=$!
  ip netns exec basewan radvd -n -m stderr -C /etc/radvd-nexvia-fixture.conf -p /run/radvd-nexvia-fixture.pid >/var/tmp/base03-radvd.log 2>&1 &
  radvd_pid=$!
  sleep 1
  kill -0 "$pd_pid"
  kill -0 "$radvd_pid"
  ip netns exec baseclient sysctl -qw net.ipv6.conf.client0.accept_ra=2
fi
python3 -u /var/tmp/nexvia-wan-probe/verify_wan.py "$mode"

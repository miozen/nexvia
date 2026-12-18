#!/usr/bin/env bash
# PRF-02 Clean Debian 13 (trixie) Real DEB & Kernel Base Routing E2E Verification.
# Verifies N01-N07, A04, A05, L01 with zero optional components (zero Omnia / zero Docker).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../tests/assert_lib.sh
source "$SCRIPT_DIR/../tests/assert_lib.sh"

DEB_PATH="${1:-/debs/nexvia-base_0.15.0-prf2_amd64.deb}"
[ -f "$DEB_PATH" ] || { echo "ERROR: DEB not found: $DEB_PATH" >&2; exit 1; }

echo "=== [1/5] Install nexvia-base 0.15.0-prf2 DEB (zero optional components) ==="
export DEBIAN_FRONTEND=noninteractive
apt-get -qq update
apt-get -qq install -y "$DEB_PATH" curl jq ca-certificates
assert_pkg_not_installed "nexvia-omnia" "zero optional components in base"

ip link add eth_mgmt0 type dummy && ip link set eth_mgmt0 up
/usr/local/sbin/nexvia-rescue -mode bind-mgmt-port -iface eth_mgmt0 -execute -apply-system >/dev/null
ip link add br_lan1 type bridge
ip link set eth_mgmt0 master br_lan1
ip addr add 10.10.10.1/24 dev br_lan1
ip link set br_lan1 up

mkdir -p /run/nexvia /var/lib/nexvia/last-good /var/lib/nexvia-api
chown root:nexvia /run/nexvia /var/lib/nexvia && chmod 0750 /run/nexvia /var/lib/nexvia
chown -R nexvia:nexvia /var/lib/nexvia-api

/usr/local/sbin/nexvia-ctl -socket /run/nexvia/ctl.sock -socket-group nexvia -state-dir /var/lib/nexvia -apply-system >/tmp/ctl.log 2>&1 &
CTL_PID=$!
sleep 1
/usr/local/sbin/nexvia-api -listen 10.10.10.1:443 -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto >/tmp/api.log 2>&1 &
API_PID=$!
trap 'kill $API_PID $CTL_PID 2>/dev/null || true' EXIT
sleep 1

BASE_URL="https://10.10.10.1:443"
ADMIN_COOKIE="/tmp/admin.cookie"
INIT_RES="$(curl -skf -c "$ADMIN_COOKIE" -X POST "$BASE_URL/api/v1/init/apply" \
  -H 'Content-Type: application/json' \
  -d '{"lan_prefix":"10.10.10.1/24","bound_ports":["eth_mgmt0"],"all_physical_ports":["eth_mgmt0"],"admin_username":"admin","admin_password":"AdminPassword123!"}')"
ADMIN_CSRF="$(echo "$INIT_RES" | jq -r '.csrf_token')"

echo "=== [2/5] Apply full PRF-02 dual-WAN + multi-LAN + VLAN + ordered ACL + Hairpin + strict DoT config ==="
CUR_JSON="$(curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/config/base")"
CUR_VER="$(echo "$CUR_JSON" | jq -r '.config.version')"

CFG_PRF02="$(echo "$CUR_JSON" | jq '.config
  | .wans = [
      {"name":"wan1","interface":"eth_wan1","mode":"pppoe","pppoe_user":"isp1","pppoe_pass":"secret1","mtu":1492,"route_table":201,"enable_ipv6_pd":true,"ipv6_pd_hint":"::/56","health_probe_target":"1.1.1.1","health_interval_sec":10},
      {"name":"wan2","interface":"eth_wan2","mode":"static","static_cidr":"203.0.113.2/24","gateway":"203.0.113.1","route_table":202,"health_probe_target":"8.8.8.8","health_interval_sec":10}
    ]
  | .lans = [
      {"name":"lan1","bridge_name":"br_lan1","members":["eth_mgmt0"],"cidr":"10.10.10.1/24","extra_cidrs":["10.10.11.1/24"],"dhcp_enabled":true,"dhcp_start":"10.10.10.100","dhcp_end":"10.10.10.199","dhcp_lease_time":"12h","dhcp_exclusions":["10.10.10.150"],"is_management":true},
      {"name":"lan2","bridge_name":"br_lan2","members":["eth_lan2"],"cidr":"10.20.20.1/24","dhcp_enabled":false,"dhcp_start":"10.20.20.100","dhcp_end":"10.20.20.199","is_management":false}
    ]
  | .vlans = [{"parent_iface":"eth_mgmt0","vid":20,"mode":"trunk","lan_name":"lan2"}]
  | .policy.default_wan = "wan2"
  | .policy.backup_wans = ["wan1"]
  | .policy.line_rules = [{"name":"strict-wan1","src_cidr":"10.10.10.50/32","target_wan":"wan1","strict":true}]
  | .security.acl_rules = [
      {"name":"allow-vip","src_cidr":"10.10.10.10/32","dst_cidr":"198.51.100.0/24","action":"accept"},
      {"name":"deny-sub","src_cidr":"10.10.10.0/24","dst_cidr":"198.51.100.0/24","action":"drop"}
    ]
  | .security.access_restrictions = [{"name":"kid","client_ip":"10.10.10.88","block_domains":["games.example"],"enabled":true}]
  | .security.port_forwards = [{"name":"web","wan_name":"wan2","proto":"tcp","ext_port":8443,"int_ip":"10.10.10.20","int_port":443,"hairpin_nat":true}]
  | .dns.no_plaintext_fallback = true
  | .dns.upstreams = [
      {"name":"bak","address":"9.9.9.9","port":853,"dot":true,"tls_name":"dns.quad9.net","is_primary":false},
      {"name":"plain","address":"223.5.5.5","port":53,"dot":false,"is_primary":false},
      {"name":"pri","address":"1.1.1.1","port":853,"dot":true,"tls_name":"cloudflare-dns.com","is_primary":true}
    ]')"

curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$CUR_VER,\"config\":$CFG_PRF02}" "$BASE_URL/api/v1/config/base" >/dev/null

echo "=== [3/5] Verify real kernel nftables (N05/N06) & real dnsmasq/unbound/dnsdist validation (N04/N07) ==="
nft list table inet nexvia_base >/tmp/nft_prf02.txt
assert_grep 'iifname "br_lan1" tcp dport { 22, 443 } accept' /tmp/nft_prf02.txt "N05 mgmt LAN 443/22 accept"
assert_grep 'iifname "br_lan2" tcp dport { 22, 443 } drop' /tmp/nft_prf02.txt "N05 non-mgmt LAN 443/22 drop"
assert_grep 'ip saddr 10.10.10.88 ip daddr @blk_dom_0 drop' /tmp/nft_prf02.txt "N05 per-client domain block"
assert_grep 'iifname "br_lan1" ip daddr @wan4_202 fib daddr type local tcp dport 8443 dnat ip to 10.10.10.20:443' /tmp/nft_prf02.txt "N06 Hairpin DNAT"
assert_grep 'oifname "eth_wan2" ip saddr 10.10.11.0/24 masquerade' /tmp/nft_prf02.txt "N06 ExtraCIDR auto NAT"

# Verify exact ordered first-match ACL in live kernel nftables (accept line < drop line)
ACC_LINE="$(grep -n 'ip saddr 10.10.10.10 ip daddr 198.51.100.0/24 accept' /tmp/nft_prf02.txt | cut -d: -f1)"
DRP_LINE="$(grep -n 'ip saddr 10.10.10.0/24 ip daddr 198.51.100.0/24 drop' /tmp/nft_prf02.txt | cut -d: -f1)"
[ -n "$ACC_LINE" ] && [ -n "$DRP_LINE" ] && [ "$ACC_LINE" -lt "$DRP_LINE" ] || { echo "FAIL: N05 kernel ACL order broken (acc=$ACC_LINE drp=$DRP_LINE)" >&2; exit 1; }

dnsmasq --test --conf-file=/etc/dnsmasq.d/nexvia.conf
assert_grep 'dhcp-range=set:lan1,10.10.10.100,10.10.10.149,12h' /etc/dnsmasq.d/nexvia.conf "N04 lan1 DHCP enabled"
assert_not_grep '10.20.20.100' /etc/dnsmasq.d/nexvia.conf "N04 lan2 DHCP disabled"
assert_not_grep 'server=/games.example/' /etc/dnsmasq.d/nexvia.conf "N05 no global domain block leak"
assert_grep 'address=/nexvia.home.arpa/10.10.10.1' /etc/dnsmasq.d/nexvia.conf "N07 default home.arpa record"

assert_grep 'tls-cert-bundle: "/etc/ssl/certs/ca-certificates.crt"' /etc/unbound/unbound.conf.d/nexvia.conf "N07 TLS cert bundle"
assert_not_grep '223.5.5.5' /etc/unbound/unbound.conf.d/nexvia.conf "N07 no plaintext upstream"
dnsdist --check-config /etc/dnsdist/dnsdist.conf >/dev/null

echo "=== [4/5] Verify N01/N02/N03/L01 networkd & PPPoE artifacts ==="
assert_grep 'Priority=12001' /etc/systemd/network/20-nexvia-br_lan1.network "N01 router default fallback"
assert_grep 'Priority=12003' /etc/systemd/network/20-nexvia-br_lan1.network "N01 router backup fallback"
assert_grep 'Priority=1001' /etc/systemd/network/20-nexvia-br_lan1.network "L01 strict rule priority 1001"
assert_grep 'Bridge=br_lan1' /etc/systemd/network/15-nexvia-port-eth_mgmt0.network "N02 unified port bridge"
assert_grep 'VLAN=eth_mgmt0.20' /etc/systemd/network/15-nexvia-port-eth_mgmt0.network "N02 unified port VLAN"
assert_grep '^Name=nxppp201$' /etc/systemd/network/26-nexvia-ppp-wan1.network "N03 PPPoE IPv6-PD unit"
assert_grep '^\+ipv6$' /etc/ppp/peers/nexvia-wan1 "N03 PPPoE peer +ipv6"

echo "=== [5/5] Verify A05 stale PPPoE cleanup & A04/N04 runtime/lease APIs ==="
VER2="$(curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/config/base" | jq -r '.config.version')"
CFG_NO_PPP="$(echo "$CFG_PRF02" | jq '.wans = [.wans[1]] | .policy.backup_wans = [] | .policy.line_rules = []')"
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$VER2,\"config\":$CFG_NO_PPP}" "$BASE_URL/api/v1/config/base" >/dev/null
if [ -f /etc/ppp/peers/nexvia-wan1 ]; then
  echo "FAIL: A05 stale /etc/ppp/peers/nexvia-wan1 not deleted after WAN removal" >&2
  exit 1
fi

curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/runtime/status" >/tmp/rt_prf02.json
assert_grep 'nexvia-dnsmasq.service' /tmp/rt_prf02.json "A04 runtime reads nexvia-dnsmasq.service"
assert_not_grep '"dnsmasq.service"' /tmp/rt_prf02.json "A04 runtime does not read legacy dnsmasq.service"

curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/network/dhcp/leases" >/tmp/leases_prf02.json
assert_grep '"read_ok":true' /tmp/leases_prf02.json "N04 lease API explicit read_ok"

echo "PRF02_DEBIAN13_REAL_DEB_E2E: PASS"

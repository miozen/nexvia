#!/usr/bin/env bash
# PRF-03 Clean Debian 13 (trixie) Real DEB & Kernel E2E Verification (V02, L02, L03, L04, L05).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../tests/assert_lib.sh
source "$SCRIPT_DIR/../tests/assert_lib.sh"

DEB_PATH="${1:-/debs/nexvia-base_0.16.0-prf3_amd64.deb}"
[ -f "$DEB_PATH" ] || { echo "ERROR: DEB not found: $DEB_PATH" >&2; exit 1; }

echo "=== [1/5] Install nexvia-base 0.16.0-prf3 DEB & bootstrap HTTPS 443 ==="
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

echo "=== [2/5] Verify L02 blocks Level-1 without OBJ-08 & V02 rejects 0.0.0.0/0 ==="
CUR_JSON="$(curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/config/base")"
CUR_VER="$(echo "$CUR_JSON" | jq -r '.config.version')"
CFG_L1="$(echo "$CUR_JSON" | jq '.config | .policy.enable_level1_cn_v4 = true | .policy.enable_level1_cn_v6 = true | .policy.custom_paths = [{"name":"vip-proxy","src_cidr":"10.10.10.50/32","dst_cidr":"1.0.1.0/24","action":"proxy_tun","enabled":true}]')"

NO_LIB_CODE="$(curl -sk -o /tmp/nolib.out -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$CUR_VER,\"config\":$CFG_L1}" "$BASE_URL/api/v1/config/base")"
[ "$NO_LIB_CODE" = "400" ] || { echo "FAIL: L02 expected 400 without OBJ-08, got $NO_LIB_CODE: $(cat /tmp/nolib.out)" >&2; exit 1; }
assert_grep 'level1_iplist_required' /tmp/nolib.out "L02 level1_iplist_required"

BAD_DEF_CODE="$(curl -sk -o /dev/null -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"raw":"0.0.0.0/0\n","source":"bad","outbound":"direct_wan"}' "$BASE_URL/api/v1/objects/iplist/import")"
[ "$BAD_DEF_CODE" = "400" ] || { echo "FAIL: V02 expected 400 for 0.0.0.0/0, got $BAD_DEF_CODE" >&2; exit 1; }

echo "=== [3/5] Verify V02/L02 same-table cn_ip_v4/v6 activation & persistence across base commit ==="
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"raw":"1.0.1.0/24\n2400:3200::/32\n","source":"manual","outbound":"direct_wan"}' "$BASE_URL/api/v1/objects/iplist/import" >/dev/null

# Now enabling Level-1 MUST succeed and re-populate cn_ip_v4/v6 inside table inet nexvia_base
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$CUR_VER,\"config\":$CFG_L1}" "$BASE_URL/api/v1/config/base" >/dev/null

nft list set inet nexvia_base cn_ip_v4 >/tmp/cn_v4.txt
nft list set inet nexvia_base cn_ip_v6 >/tmp/cn_v6.txt
assert_grep '1.0.1.0/24' /tmp/cn_v4.txt "L02 same-table cn_ip_v4 populated in kernel"
assert_grep '2400:3200::/32' /tmp/cn_v6.txt "L02 same-table cn_ip_v6 populated in kernel"

echo "=== [4/5] Verify L03 LAN-scoped fwmark, px_in table 100 & unified policy_diagnose ==="
nft list table inet nexvia_base >/tmp/nft_prf03.txt
assert_grep 'iifname "br_lan1" meta nfproto ipv4 jump level1_mark_v4' /tmp/nft_prf03.txt "L03 LAN-scoped level1_mark_v4"
assert_grep 'Table=100' /etc/systemd/network/27-nexvia-px-in.network "L03 px_in Table=100 handoff"

# Same dst 1.0.1.5: from 10.10.10.50 hits custom proxy_tun -> D56 fallback (since Omnia not installed)
DIAG_VIP="$(curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"src_ip":"10.10.10.50","dst_ip":"1.0.1.5"}' "$BASE_URL/api/v1/policy/diagnose")"
echo "$DIAG_VIP" | grep -q '"decision":"DIRECT_WAN_D56_FALLBACK"' || { echo "FAIL: L03 expected DIRECT_WAN_D56_FALLBACK for VIP without Omnia: $DIAG_VIP" >&2; exit 1; }
echo "$DIAG_VIP" | grep -q '"matched_rule":"custom_path:vip-proxy"' || { echo "FAIL: L02 expected custom_path:vip-proxy match with src_ip: $DIAG_VIP" >&2; exit 1; }

# Same dst 1.0.1.5: from 10.10.10.99 hits CN IP set -> DIRECT_WAN
DIAG_REG="$(curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"src_ip":"10.10.10.99","dst_ip":"1.0.1.5"}' "$BASE_URL/api/v1/policy/diagnose")"
echo "$DIAG_REG" | grep -q '"matched_rule":"level1_cn_ip_hit"' || { echo "FAIL: L02 expected level1_cn_ip_hit for non-VIP: $DIAG_REG" >&2; exit 1; }

echo "=== [5/5] Verify L04 strict_proxy fail-closed & L05 component native env + secret preservation ==="
OUT_FAIL="$(curl -sk -o /tmp/l04_fail.out -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"id":"paopaodns","is_updater":true}' "$BASE_URL/api/v1/components/outbound-check")"
[ "$OUT_FAIL" = "400" ] || { echo "FAIL: L04 expected 400 strict_proxy_unavailable, got $OUT_FAIL: $(cat /tmp/l04_fail.out)" >&2; exit 1; }
assert_grep 'strict_proxy_unavailable' /tmp/l04_fail.out "L04 strict_proxy_unavailable fail-closed"

curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"id":"cloudflared","config":{"enabled":true,"settings":{"tunnel_token":"cf-e2e-secret-999"}}}' "$BASE_URL/api/v1/components/configure" >/dev/null
assert_grep 'TUNNEL_TOKEN=cf-e2e-secret-999' /etc/nexvia/components/cloudflared.env "L05 native cloudflared.env created"

# Blank token re-save MUST preserve secret
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"id":"cloudflared","config":{"enabled":true,"settings":{"tunnel_token":""}}}' "$BASE_URL/api/v1/components/configure" >/dev/null
assert_grep 'TUNNEL_TOKEN=cf-e2e-secret-999' /etc/nexvia/components/cloudflared.env "L05 secret preserved on empty re-save"

echo "PRF03_DEBIAN13_REAL_DEB_E2E: PASS"

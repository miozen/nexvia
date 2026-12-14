#!/usr/bin/env bash
# PRF-01 Clean Debian 13 (trixie) Real DEB & Kernel Failure-Injection E2E Verification.
# Tests real nexvia-base DEB installation, A01 bind-mgmt-port + port 443 + bootstrap nftables,
# A06 preview vs -execute, V01 empty-group zero-match & 409 delete, A03 version conflict,
# A02 high-risk bypass rejection + real watchdog rollback + reauth confirm, and A08 RBAC/masking/TOTP.
# NOTE: Docker container lacks PID 1 systemd; systemd boot ordering & physical NICs remain L5/VM-pending.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../tests/assert_lib.sh
source "$SCRIPT_DIR/../tests/assert_lib.sh"

DEB_PATH="${1:-/debs/nexvia-base_0.14.0-prf1_amd64.deb}"
if [ ! -f "$DEB_PATH" ]; then
  echo "ERROR: DEB not found: $DEB_PATH" >&2
  exit 1
fi

echo "=== [1/7] Install real nexvia-base DEB & verify packaging (A01/A06) ==="
export DEBIAN_FRONTEND=noninteractive
apt-get -qq update
apt-get -qq install -y "$DEB_PATH" curl jq ca-certificates

assert_grep 'NEXVIA_API_LISTEN="10.10.10.1:443"' /etc/default/nexvia-api "A01 default port 443"
assert_grep 'CapabilityBoundingSet=CAP_NET_BIND_SERVICE' /lib/systemd/system/nexvia-api.service "A01 CAP_NET_BIND_SERVICE bounding"
assert_grep 'AmbientCapabilities=CAP_NET_BIND_SERVICE' /lib/systemd/system/nexvia-api.service "A01 CAP_NET_BIND_SERVICE ambient"
assert_grep '\-execute' /lib/systemd/system/nexvia-rescue-boot.service "A06 rescue-boot explicit -execute"
assert_pkg_not_installed "nexvia-omnia" "zero optional components in base"

echo "=== [2/7] Verify A06 preview-only vs -execute & A01 bind-mgmt-port + bootstrap nftables ==="
ip link add eth_mgmt0 type dummy
ip link set eth_mgmt0 up

# Preview mode (no -execute) MUST NOT write bootstrap nftables or member network unit
PREVIEW_OUT="$(/usr/local/sbin/nexvia-rescue -mode bind-mgmt-port -iface eth_mgmt0)"
echo "$PREVIEW_OUT" | grep -q '"execute": false' || { echo "FAIL: preview mode executed unexpectedly: $PREVIEW_OUT" >&2; exit 1; }
if [ -f /etc/systemd/network/15-nexvia-br_lan1-eth_mgmt0.network ]; then
  echo "FAIL: A06 violation: preview mode wrote 15-nexvia-br_lan1-eth_mgmt0.network" >&2
  exit 1
fi

# Explicit execution MUST write networkd units + bootstrap nftables and load kernel nftables guard
EXEC_OUT="$(/usr/local/sbin/nexvia-rescue -mode bind-mgmt-port -iface eth_mgmt0 -execute -apply-system)"
echo "$EXEC_OUT" | grep -q '"execute": true' || { echo "FAIL: bind-mgmt-port -execute failed: $EXEC_OUT" >&2; exit 1; }
assert_grep 'Bridge=br_lan1' /etc/systemd/network/15-nexvia-br_lan1-eth_mgmt0.network "A01 bind-mgmt-port member unit"
nft list table inet nexvia_base | grep -q 'iifname "br_lan1" tcp dport 443 accept' || { echo "FAIL: bootstrap nftables missing br_lan1 443 accept" >&2; exit 1; }
nft list table inet nexvia_base | grep -q 'policy drop' || { echo "FAIL: bootstrap nftables missing default drop" >&2; exit 1; }

# Bring up br_lan1 in container (systemd-networkd does this automatically on systemd host)
ip link add br_lan1 type bridge
ip link set eth_mgmt0 master br_lan1
ip addr add 10.10.10.1/24 dev br_lan1
ip link set br_lan1 up

echo "=== [3/7] Start real nexvia-ctl (root) & nexvia-api (https://10.10.10.1:443) ==="
mkdir -p /run/nexvia /var/lib/nexvia/last-good /var/lib/nexvia-api
chown root:nexvia /run/nexvia /var/lib/nexvia
chmod 0750 /run/nexvia /var/lib/nexvia
chown -R nexvia:nexvia /var/lib/nexvia-api

/usr/local/sbin/nexvia-ctl -socket /run/nexvia/ctl.sock -socket-group nexvia -state-dir /var/lib/nexvia -apply-system >/tmp/ctl.log 2>&1 &
CTL_PID=$!
sleep 1

# Run nexvia-api listening on 10.10.10.1:443
/usr/local/sbin/nexvia-api -listen 10.10.10.1:443 -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto >/tmp/api.log 2>&1 &
API_PID=$!
trap 'kill $API_PID $CTL_PID 2>/dev/null || true' EXIT
sleep 1

BASE_URL="https://10.10.10.1:443"
curl -skf "$BASE_URL/api/v1/health" | grep -q '"ctl_connected":true' || { echo "FAIL: health check failed" >&2; cat /tmp/ctl.log /tmp/api.log; exit 1; }

echo "=== [4/7] First-boot init, V01 empty-group zero-match & 409 referenced delete ==="
ADMIN_COOKIE="/tmp/admin.cookie"
INIT_RES="$(curl -sk -c "$ADMIN_COOKIE" -X POST "$BASE_URL/api/v1/init/apply" \
  -H 'Content-Type: application/json' \
  -d '{"lan_prefix":"10.10.10.1/24","bound_ports":["eth_mgmt0"],"all_physical_ports":["eth_mgmt0"],"admin_username":"admin","admin_password":"AdminPassword123!"}')"
ADMIN_CSRF="$(echo "$INIT_RES" | jq -r '.csrf_token')"
[ -n "$ADMIN_CSRF" ] && [ "$ADMIN_CSRF" != "null" ] || { echo "FAIL: init failed: $INIT_RES" >&2; exit 1; }

# Create operator & readonly users
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"username":"op1","password":"OperatorPass123!","role":"operator"}' "$BASE_URL/api/v1/users" >/dev/null
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"username":"ro1","password":"ReadOnlyPass123!","role":"readonly"}' "$BASE_URL/api/v1/users" >/dev/null

# Prepare base config v1 -> v2 with PPPoE secret + V01 empty_grp & dst_servers ACL rules (uses trial-apply since WAN/ACL is high-risk!)
CUR_JSON="$(curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/config/base")"
CUR_VER="$(echo "$CUR_JSON" | jq -r '.config.version')"

CFG_V2="$(echo "$CUR_JSON" | jq '.config | .wans = [{"name":"wan1","interface":"eth_wan0","mode":"pppoe","pppoe_user":"isp_u","pppoe_pass":"SuperSecretISP999","mtu":1492,"route_table":101}] | .objects.ip_groups = {"empty_grp":[],"lan_clients":["10.10.10.50/32"],"dst_servers":["198.51.100.10/32"]} | .security.acl_rules = [{"name":"empty-src-rule","src_group":"empty_grp","action":"accept"},{"name":"valid-pair-rule","src_group":"lan_clients","dst_group":"dst_servers","proto":"tcp","dst_port":443,"action":"accept"}]')"

# Commit CFG_V2 (normal WAN + ACL + V01 objects) -> 200 and live kernel nftables apply
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$CUR_VER,\"config\":$CFG_V2}" "$BASE_URL/api/v1/config/base" >/dev/null

# V01: Check real kernel nftables table inet nexvia_base
nft list table inet nexvia_base >/tmp/kernel_nft.txt
assert_not_grep 'empty-src-rule' /tmp/kernel_nft.txt "V01 empty_grp zero-match in kernel nft"
assert_grep 'ip saddr 10.10.10.50 ip daddr 198.51.100.10 tcp dport 443 accept' /tmp/kernel_nft.txt "V01 src+dst expansion in kernel nft"

# V01: Attempt to delete referenced dst_servers group -> HTTP 409
NEW_VER="$(curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/config/base" | jq -r '.config.version')"
CFG_DEL_REF="$(echo "$CFG_V2" | jq 'del(.objects.ip_groups.dst_servers)')"
DEL_CODE="$(curl -sk -o /tmp/del_ref.out -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$NEW_VER,\"config\":$CFG_DEL_REF}" "$BASE_URL/api/v1/config/base")"
[ "$DEL_CODE" = "409" ] || { echo "FAIL: V01 delete referenced group expected 409, got $DEL_CODE: $(cat /tmp/del_ref.out)" >&2; exit 1; }
assert_grep 'object_in_use_conflict' /tmp/del_ref.out "V01 object_in_use_conflict error"

echo "=== [5/7] Verify A03 stale version conflict & A02 high-risk direct-commit rejection ==="
STALE_CODE="$(curl -sk -o /tmp/stale.out -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":0,\"config\":$CFG_V2}" "$BASE_URL/api/v1/config/base")"
[ "$STALE_CODE" = "409" ] || { echo "FAIL: A03 stale version expected 409, got $STALE_CODE: $(cat /tmp/stale.out)" >&2; exit 1; }

# A02: High-risk change (management LAN CIDR / CrossLANIsolated) MUST be rejected on direct commit with 409
CFG_HIGH_RISK="$(echo "$CFG_V2" | jq '.security.cross_lan_isolated = false')"
HR_CODE="$(curl -sk -o /tmp/hr_direct.out -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$NEW_VER,\"config\":$CFG_HIGH_RISK}" "$BASE_URL/api/v1/config/base")"
[ "$HR_CODE" = "409" ] || { echo "FAIL: A02 high-risk direct commit expected 409, got $HR_CODE: $(cat /tmp/hr_direct.out)" >&2; exit 1; }
assert_grep 'high_risk_requires_trial' /tmp/hr_direct.out "A02 high_risk_requires_trial error"

echo "=== [6/7] Verify A02 real trial-apply + reauth confirm + nexvia-rescue timeout auto-rollback ==="
# 6a. Timeout rollback test (3s timeout -> real nexvia-rescue watchdog rolls back)
TRIAL_TMO_RES="$(curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"trial_id\":\"t-timeout\",\"expected_entry\":\"10.10.10.1:443\",\"expected_version\":$NEW_VER,\"timeout_seconds\":3,\"config\":$CFG_HIGH_RISK}" \
  "$BASE_URL/api/v1/config/trial-apply")"
[ -f /var/lib/nexvia/last-good/trial_unconfirmed.json ] || { echo "FAIL: trial marker not written" >&2; exit 1; }
sleep 6
if [ -f /var/lib/nexvia/last-good/trial_unconfirmed.json ]; then
  echo "FAIL: A02 watchdog did not roll back unconfirmed trial after timeout" >&2
  exit 1
fi

# 6b. Real trial-apply + wrong password (401) + real reauth password confirm (200)
TRIAL_RES="$(curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"trial_id\":\"t-confirm\",\"expected_entry\":\"10.10.10.1:443\",\"expected_version\":$NEW_VER,\"timeout_seconds\":60,\"config\":$CFG_HIGH_RISK}" \
  "$BASE_URL/api/v1/config/trial-apply")"
CAND_SHA="$(echo "$TRIAL_RES" | jq -r '.candidate_sha256')"

BAD_CONFIRM_CODE="$(curl -sk -o /dev/null -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"trial_id\":\"t-confirm\",\"auth_entry\":\"10.10.10.1:443\",\"expected_version\":$NEW_VER,\"reauth_password\":\"WrongPass123!\",\"candidate_sha256\":\"$CAND_SHA\"}" "$BASE_URL/api/v1/config/confirm")"
[ "$BAD_CONFIRM_CODE" = "401" ] || { echo "FAIL: A02 wrong reauth password expected 401, got $BAD_CONFIRM_CODE" >&2; exit 1; }

curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"trial_id\":\"t-confirm\",\"auth_entry\":\"10.10.10.1:443\",\"expected_version\":$NEW_VER,\"reauth_password\":\"AdminPassword123!\",\"candidate_sha256\":\"$CAND_SHA\"}" "$BASE_URL/api/v1/config/confirm" >/dev/null
NEW_VER="$(curl -skf -b "$ADMIN_COOKIE" "$BASE_URL/api/v1/config/base" | jq -r '.config.version')"

echo "=== [7/7] Verify A08 readonly masking, operator 403, password/disable revocation & TOTP ==="
RO_COOKIE="/tmp/ro.cookie"
curl -skf -c "$RO_COOKIE" -H 'Content-Type: application/json' \
  -d '{"username":"ro1","password":"ReadOnlyPass123!"}' "$BASE_URL/api/v1/auth/login" >/dev/null
curl -skf -b "$RO_COOKIE" "$BASE_URL/api/v1/config/base" >/tmp/ro_cfg.json
curl -skf -b "$RO_COOKIE" "$BASE_URL/api/v1/overview/full" >/tmp/ro_ov.json
assert_not_grep 'SuperSecretISP999' /tmp/ro_cfg.json "A08 readonly config/base secret masking"
assert_not_grep 'SuperSecretISP999' /tmp/ro_ov.json "A08 readonly overview/full secret masking"
assert_grep '\*\*\*REDACTED\*\*\*' /tmp/ro_cfg.json "A08 redacted placeholder present"

OP_COOKIE="/tmp/op.cookie"
OP_LOGIN="$(curl -skf -c "$OP_COOKIE" -H 'Content-Type: application/json' \
  -d '{"username":"op1","password":"OperatorPass123!"}' "$BASE_URL/api/v1/auth/login")"
OP_CSRF="$(echo "$OP_LOGIN" | jq -r '.csrf_token')"
CFG_MGMT_CHANGE="$(echo "$CFG_V2" | jq '.lans[0].cidr = "10.99.99.1/24"')"
OP_CODE="$(curl -sk -o /tmp/op_403.out -w '%{http_code}' -b "$OP_COOKIE" -H "X-CSRF-Token: $OP_CSRF" -H 'Content-Type: application/json' \
  -d "{\"expected_version\":$NEW_VER,\"config\":$CFG_MGMT_CHANGE}" "$BASE_URL/api/v1/config/base")"
[ "$OP_CODE" = "403" ] || { echo "FAIL: A08 operator mgmt change expected 403, got $OP_CODE: $(cat /tmp/op_403.out)" >&2; exit 1; }

# Password change immediately revokes operator session
curl -skf -b "$OP_COOKIE" -H "X-CSRF-Token: $OP_CSRF" -H 'Content-Type: application/json' \
  -d '{"current_password":"OperatorPass123!","new_password":"OperatorNewPass999!"}' "$BASE_URL/api/v1/users/password" >/dev/null
OP_AFTER_PW="$(curl -sk -o /dev/null -w '%{http_code}' -b "$OP_COOKIE" "$BASE_URL/api/v1/auth/me")"
[ "$OP_AFTER_PW" = "401" ] || { echo "FAIL: A08 operator session survived password change ($OP_AFTER_PW)" >&2; exit 1; }

# Disable readonly immediately revokes readonly session
curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{"username":"ro1","disabled":true}' "$BASE_URL/api/v1/users/disable" >/dev/null
RO_AFTER_DIS="$(curl -sk -o /dev/null -w '%{http_code}' -b "$RO_COOKIE" "$BASE_URL/api/v1/auth/me")"
[ "$RO_AFTER_DIS" = "401" ] || { echo "FAIL: A08 readonly session survived disable ($RO_AFTER_DIS)" >&2; exit 1; }

# TOTP setup + single-use offline recovery code
TOTP_RES="$(curl -skf -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d '{}' "$BASE_URL/api/v1/auth/totp/setup")"
REC_CODE="$(echo "$TOTP_RES" | jq -r '.recovery_codes[0]')"
TOTP_OK="$(curl -sk -o /dev/null -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"code\":\"$REC_CODE\"}" "$BASE_URL/api/v1/auth/totp/verify")"
[ "$TOTP_OK" = "200" ] || { echo "FAIL: A08 valid recovery code expected 200, got $TOTP_OK" >&2; exit 1; }
TOTP_REUSE="$(curl -sk -o /dev/null -w '%{http_code}' -b "$ADMIN_COOKIE" -H "X-CSRF-Token: $ADMIN_CSRF" -H 'Content-Type: application/json' \
  -d "{\"code\":\"$REC_CODE\"}" "$BASE_URL/api/v1/auth/totp/verify")"
[ "$TOTP_REUSE" = "401" ] || { echo "FAIL: A08 reused recovery code expected 401, got $TOTP_REUSE" >&2; exit 1; }

echo "PRF01_DEBIAN13_REAL_DEB_E2E: PASS"

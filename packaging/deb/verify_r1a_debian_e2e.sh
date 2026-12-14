#!/usr/bin/env bash
# Clean Debian 13 (trixie) isolated DEB installation & R1-A E2E verification script.
# Intended to run INSIDE a clean debian:trixie container with nexvia-base_*.deb mounted.
set -euo pipefail

DEB_PATH="${1:?Usage: verify_r1a_debian_e2e.sh /path/to/nexvia-base_*.deb}"

echo "[R1-A E2E] 1. Installing nexvia-base DEB with full Debian 13 dependency closure..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl jq "$DEB_PATH"

echo "[R1-A E2E] 2. Verifying privilege isolation, systemd units, and zero optional components..."
id nexvia
getent group nexvia
test -f /usr/share/nexvia/web/index.html
grep -q "User=nexvia" /lib/systemd/system/nexvia-api.service
grep -q "NoNewPrivileges=yes" /lib/systemd/system/nexvia-api.service
grep -q -- "-web-dir /usr/share/nexvia/web" /lib/systemd/system/nexvia-api.service
grep -q -- "-socket-group nexvia" /etc/default/nexvia-ctl
if dpkg-query -W -f='${Status}\n' nexvia-omnia 2>/dev/null | grep -q "install ok installed"; then
  echo "FAIL: nexvia-omnia must not be installed by default" >&2
  exit 1
fi
if dpkg-query -W -f='${Status}\n' docker.io 2>/dev/null | grep -q "install ok installed"; then
  echo "FAIL: docker.io must not be installed by default" >&2
  exit 1
fi

echo "[R1-A E2E] 3. Starting nexvia-ctl (root) and nexvia-api (unprivileged nexvia user)..."
/usr/local/sbin/nexvia-ctl -socket /run/nexvia/ctl.sock -socket-group nexvia -state-dir /var/lib/nexvia -apply-system >/tmp/ctl.log 2>&1 &
CTL_PID=$!
sleep 1
ls -la /run/nexvia/ctl.sock

su -s /bin/sh nexvia -c "/usr/local/sbin/nexvia-api -listen 127.0.0.1:8443 -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto" >/tmp/api.log 2>&1 &
API_PID=$!
sleep 1

cleanup() {
  kill "$API_PID" "$CTL_PID" 2>/dev/null || true
}
trap cleanup EXIT

echo "[R1-A E2E] 4. Verifying HTTPS SPA serving, unprivileged UDS health, and first-boot init..."
curl -skf https://127.0.0.1:8443/ | grep -qi "nexvia"
HEALTH=$(curl -skf https://127.0.0.1:8443/api/v1/health)
echo "HEALTH=$HEALTH"
echo "$HEALTH" | jq -e '.ctl_connected == true and .initialized == false' >/dev/null

INIT_RES=$(curl -skf -c /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"admin","admin_password":"NexviaR1AStrong#2026!","lan_prefix":"10.10.10.1/24","bound_ports":[],"all_physical_ports":[]}')
echo "INIT_RES=$INIT_RES"
echo "$INIT_RES" | jq -e '.initialized == true and .ctl_committed == true' >/dev/null

# Verify real Linux config files written by nexvia-ctl
grep -q "10.10.10.1/24" /etc/systemd/network/20-nexvia-br_lan1.network
test -f /etc/nftables.d/nexvia_base.nft
test -f /etc/unbound/unbound.conf.d/nexvia.conf
test -f /etc/dnsmasq.d/nexvia.conf
test -f /etc/sysctl.d/90-nexvia.conf

# Re-init must return 409
REINIT_CODE=$(curl -sk -o /dev/null -w '%{http_code}' -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"x","admin_password":"NexviaR1AStrong#2026!"}')
test "$REINIT_CODE" = "409"

echo "[R1-A E2E] 5. Verifying persistence across nexvia-api restart..."
kill "$API_PID"
wait "$API_PID" 2>/dev/null || true
su -s /bin/sh nexvia -c "/usr/local/sbin/nexvia-api -listen 127.0.0.1:8443 -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto" >/tmp/api2.log 2>&1 &
API_PID=$!
sleep 1

curl -skf https://127.0.0.1:8443/api/v1/init/status | jq -e '.initialized == true' >/dev/null
LOGIN_RES=$(curl -skf -c /tmp/cookies2.txt -X POST https://127.0.0.1:8443/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"NexviaR1AStrong#2026!"}')
CSRF=$(echo "$LOGIN_RES" | jq -r '.csrf_token')
test -n "$CSRF"

RT_RES=$(curl -skf -b /tmp/cookies2.txt https://127.0.0.1:8443/api/v1/runtime/status)
echo "$RT_RES" | jq -e '.boundaries.has_last_good == true and .boundaries.last_good_version == 1 and (.runtime.interfaces | length) > 0' >/dev/null

echo "[R1-A E2E] 6. Verifying real 120s (2s test window) unconfirmed trial rollback restores Linux files..."
TRIAL_RES=$(curl -skf -b /tmp/cookies2.txt -X POST https://127.0.0.1:8443/api/v1/config/trial-apply \
  -H "Content-Type: application/json" \
  -H "X-CSRF-Token: $CSRF" \
  -d '{
    "trial_id": "e2e-r1a-rollback",
    "expected_entry": "10.10.88.1:8443",
    "timeout_seconds": 2,
    "config": {
      "version": 1,
      "lans": [{"name":"lan1","bridge_name":"br_lan1","cidr":"10.10.88.1/24","is_management":true}],
      "policy": {"preserve_nat66_zero":true,"disable_bridge_nf":true},
      "security": {"wan_default_drop":true,"cross_lan_isolated":true},
      "dns": {"local_domain":"lan","listen_addrs":["10.10.88.1"],"unbound_config_dir":"/etc/unbound/nexvia","upstreams":[{"name":"dot","address":"1.1.1.1","port":853,"dot":true,"tls_name":"cloudflare-dns.com"}]}
    }
  }')
echo "TRIAL_RES=$TRIAL_RES"
grep -q "10.10.88.1/24" /etc/systemd/network/20-nexvia-br_lan1.network
# Wait for independent nexvia-rescue watchdog to roll back without confirmation
sleep 4
grep -q "10.10.10.1/24" /etc/systemd/network/20-nexvia-br_lan1.network
curl -skf -b /tmp/cookies2.txt https://127.0.0.1:8443/api/v1/runtime/status | jq -e '.boundaries.trial_pending == false and .boundaries.last_good_version == 1' >/dev/null

echo "R1A_CLEAN_DEBIAN13_DEB_E2E: PASS"

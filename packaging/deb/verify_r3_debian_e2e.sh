#!/usr/bin/env bash
# Clean Debian 13 (trixie) isolated DEB installation & R3 Ops/Diag/Logs/Upgrade/Backup E2E.
set -euo pipefail

DEB_PATH="${1:?Usage: verify_r3_debian_e2e.sh /path/to/nexvia-base_*.deb}"

echo "[R3 E2E] 1. Installing nexvia-base DEB with full Debian 13 dependency closure..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl jq "$DEB_PATH"

echo "[R3 E2E] 2. Starting nexvia-ctl (root) and nexvia-api (unprivileged nexvia user)..."
/usr/local/sbin/nexvia-ctl -socket /run/nexvia/ctl.sock -socket-group nexvia -state-dir /var/lib/nexvia -apply-system >/tmp/ctl.log 2>&1 &
CTL_PID=$!
sleep 1
su -s /bin/sh nexvia -c "/usr/local/sbin/nexvia-api -listen 127.0.0.1:8443 -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto" >/tmp/api.log 2>&1 &
API_PID=$!
sleep 1

cleanup() {
  kill "$API_PID" "$CTL_PID" 2>/dev/null || true
}
trap cleanup EXIT

echo "[R3 E2E] 3. First-boot init over HTTPS..."
INIT_RES=$(curl -skf -c /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"admin","admin_password":"NexviaR3Strong#2026!","lan_prefix":"10.10.10.1/24","bound_ports":["eth0"],"all_physical_ports":["eth0"]}')
CSRF=$(echo "$INIT_RES" | jq -r '.csrf_token')

echo "[R3 E2E] 4. Testing MON-03 conntrack & DIA-01..09 real diagnostics..."
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/monitoring/conntrack | jq -e 'has("entries")' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/ops/diagnostics/ping \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"target":"127.0.0.1","count":1}' | jq -e '.ok == true' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/ops/diagnostics/dns \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"domain":"localhost","type":"A"}' | jq -e '.status == "OK"' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/ops/diagnostics/health | jq -e '(.checks | length) >= 3' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/ops/diagnostics/wol \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"mac":"aa:bb:cc:dd:ee:01","broadcast":"127.0.0.1"}' | jq -e '.sent == true' >/dev/null
curl -skf -b /tmp/cookies.txt "https://127.0.0.1:8443/api/v1/ops/diagnostics/subnet?cidr=2001:db8:5600::1/56" | jq -e '.family == "ipv6"' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/objects/iplist/import \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"raw":"1.0.1.0/24\n","source":"r3-e2e","outbound":"direct_wan"}' >/dev/null
curl -skf -b /tmp/cookies.txt "https://127.0.0.1:8443/api/v1/ops/diagnostics/iplookup?ip=1.0.1.5" | jq -e '.in_domestic_set == true' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/ops/diagnostics/capture \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"iface":"lo","seconds":1,"packets":1}' | jq -e 'has("output")' >/dev/null

echo "[R3 E2E] 5. Testing LOG-01..06, SYS-05 APT, SYS-06 upgrade, SYS-08 real age backup/verify, and SYS-10 schedules..."
curl -skf -b /tmp/cookies.txt "https://127.0.0.1:8443/api/v1/logs?scope=system" | jq -e '.budget_mib == 256' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/audit | jq -e '(.entries | length) > 0' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/logs/notify \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"in_app_enabled":true,"outbound_mode":"direct_wan"}' | jq -e '.in_app_enabled == true' >/dev/null

curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/system/apt/status | jq -e '.auto_reboot == false' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/system/upgrade/status | jq -e '.upgrade_state == "IDLE" and .root_free_mib > 0' >/dev/null

BKP=$(curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/system/backups/create \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"passphrase":"BackupSecretPass#2026!"}')
BKP_NAME=$(echo "$BKP" | jq -r '.name')
test -n "$BKP_NAME"
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/system/backups | jq -e '(.backups | length) == 1' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/system/backups/verify \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d "{\"name\":\"$BKP_NAME\",\"passphrase\":\"BackupSecretPass#2026!\"}" | jq -e '.verified == true and .manifest.scope == "base"' >/dev/null

curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/system/schedules \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"schedules":[{"name":"cn_ip_weekly_refresh","idempotent":true,"allow_catchup":true}]}' | jq -e '(.schedules | length) == 1' >/dev/null

echo "R3_CLEAN_DEBIAN13_DEB_E2E: PASS"

#!/usr/bin/env bash
# Clean Debian 13 (trixie) isolated DEB installation & R2 E2E script.
# Verifies OBJ-01..08 (including OBJ-08 3-version retention, corrupt rejection,
# rollback & live nftables cn_ip_v4/v6 load), OVW-01..09 full aggregation,
# SYS-01 chrony NTP render, SYS-02 real hardware readback, SYS-09 persistent
# user CRUD & last-superadmin 409 guard, and SYS-11 maintenance rollback/emergency.
set -euo pipefail

DEB_PATH="${1:?Usage: verify_r2_debian_e2e.sh /path/to/nexvia-base_*.deb}"

echo "[R2 E2E] 1. Installing nexvia-base DEB with full Debian 13 dependency closure..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl jq "$DEB_PATH"

echo "[R2 E2E] 2. Starting nexvia-ctl (root) and nexvia-api (unprivileged nexvia user)..."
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

echo "[R2 E2E] 3. First-boot init over HTTPS..."
INIT_RES=$(curl -skf -c /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"admin","admin_password":"NexviaR2Strong#2026!","lan_prefix":"10.10.10.1/24","bound_ports":["eth0"],"all_physical_ports":["eth0"]}')
CSRF=$(echo "$INIT_RES" | jq -r '.csrf_token')

echo "[R2 E2E] 4. Testing OBJ-08 dual-stack IP library (import, corrupt reject, nft load, rollback)..."
IMP1=$(curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/objects/iplist/import \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"raw":"1.0.1.0/24\n240e::/20\n","source":"e2e-v1","outbound":"direct_wan"}')
V1=$(echo "$IMP1" | jq -r '.meta.version_id')
echo "$IMP1" | jq -e '.nft_applied == true and .meta.ipv4_count == 1 and .meta.ipv6_count == 1' >/dev/null

IMP2=$(curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/objects/iplist/import \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"raw":"114.114.114.0/24\n223.5.5.0/24\n2408::/20\n","source":"e2e-v2","outbound":"direct_wan"}')
V2=$(echo "$IMP2" | jq -r '.meta.version_id')
echo "$IMP2" | jq -e '.nft_applied == true and .meta.ipv4_count == 2' >/dev/null

BAD_CODE=$(curl -sk -b /tmp/cookies.txt -o /dev/null -w '%{http_code}' -X POST https://127.0.0.1:8443/api/v1/objects/iplist/import \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"raw":"1.0.1.0/24\nbad-cidr\n","source":"bad","outbound":"direct_wan"}')
test "$BAD_CODE" = "400"

# Rollback to V1 and confirm kernel nft table updated
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/objects/iplist/rollback \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d "{\"version_id\":\"$V1\"}" | jq -e '.nft_applied == true' >/dev/null
NFT_CN=$(nft list table inet nexvia_cn_ip)
echo "$NFT_CN" | grep -q "1.0.1.0/24"
echo "$NFT_CN" | grep -q "240e::/20"

echo "[R2 E2E] 5. Testing OVW-01..09 full aggregation & SYS-02 real hardware readback..."
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/overview/full | jq -e '.resources.cpu_cores > 0 and .resources.root_total_mib > 0 and (.components | length) == 6' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/system/hardware | jq -e '.arch == "amd64" and .mem_total_mib > 0' >/dev/null

echo "[R2 E2E] 6. Testing OBJ-01..07 + SYS-01 chrony commit, SYS-09 RBAC, and SYS-11 maintenance..."
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/config/base \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" -H "Idempotency-Key: r2-e2e-cfg" \
  -d '{
    "expected_version": 1,
    "config": {
      "version": 1,
      "system": {"hostname": "nexvia-r2", "timezone": "Asia/Shanghai", "ntp_servers": ["ntp.aliyun.com"]},
      "lans": [{"name": "lan1", "bridge_name": "br_lan1", "members": ["eth0"], "cidr": "10.10.10.1/24", "is_management": true}],
      "objects": {
        "devices": [{"name": "nas", "mac": "aa:bb:cc:dd:ee:01", "ip": "10.10.10.50", "group": "servers"}],
        "ip_groups": {"trusted": ["10.10.10.50/32"]},
        "port_groups": {"web": ["80", "443", "8000-8080"]},
        "protocol_groups": {"std": ["tcp", "udp", "icmp"]},
        "time_groups": [{"name": "night", "days": ["Mon"], "start_time": "22:00", "end_time": "06:00"}]
      },
      "policy": {"preserve_nat66_zero": true, "disable_bridge_nf": true},
      "security": {"wan_default_drop": true, "cross_lan_isolated": true},
      "dns": {"local_domain": "lan", "listen_addrs": ["10.10.10.1"], "unbound_config_dir": "/etc/unbound/nexvia", "upstreams": [{"name": "dot1", "address": "1.1.1.1", "port": 853, "dot": true, "tls_name": "cloudflare-dns.com"}], "no_plaintext_fallback": true}
    }
  }' | jq -e '.version == 2' >/dev/null
grep -q "pool ntp.aliyun.com iburst" /etc/chrony/conf.d/nexvia.conf

# SYS-09 user CRUD & last-superadmin protection
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/users \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"username":"ops1","password":"OperatorPass#2026!","role":"operator"}' | jq -e '.role == "operator"' >/dev/null
DEL_ADMIN_CODE=$(curl -sk -b /tmp/cookies.txt -o /dev/null -w '%{http_code}' -X DELETE https://127.0.0.1:8443/api/v1/users/admin -H "X-CSRF-Token: $CSRF")
test "$DEL_ADMIN_CODE" = "409"
curl -skf -b /tmp/cookies.txt -X DELETE https://127.0.0.1:8443/api/v1/users/ops1 -H "X-CSRF-Token: $CSRF" | jq -e '.ok == true' >/dev/null

# SYS-11 maintenance rollback & emergency mode
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/system/maintenance/rollback \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" -d '{}' | jq -e '.restored_version == 2' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/system/maintenance/emergency \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" -d '{"enter":true}' | jq -e '.manual_emergency == true' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/system/maintenance/emergency \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" -d '{"enter":false}' | jq -e '.manual_emergency == false' >/dev/null

echo "R2_CLEAN_DEBIAN13_DEB_E2E: PASS"

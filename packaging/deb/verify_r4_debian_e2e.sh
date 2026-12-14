#!/usr/bin/env bash
# Clean Debian 13 (trixie) isolated dual-DEB installation & R4 Policy + Components + Omnia E2E.
set -euo pipefail

BASE_DEB="${1:?Usage: verify_r4_debian_e2e.sh /path/to/nexvia-base_*.deb /path/to/nexvia-omnia_*.deb}"
OMNIA_DEB="${2:?Usage: verify_r4_debian_e2e.sh /path/to/nexvia-base_*.deb /path/to/nexvia-omnia_*.deb}"

echo "[R4 E2E] 1. Installing nexvia-base DEB ONLY (verifying zero optional components by default)..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl jq "$BASE_DEB"

echo "[R4 E2E] 2. Starting nexvia-ctl (root) and nexvia-api (unprivileged nexvia user)..."
/usr/local/sbin/nexvia-ctl -socket /run/nexvia/ctl.sock -socket-group nexvia -state-dir /var/lib/nexvia -apply-system >/tmp/ctl.log 2>&1 &
CTL_PID=$!
sleep 1
su -s /bin/sh nexvia -c "/usr/local/sbin/nexvia-api -listen 127.0.0.1:8443 -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto" >/tmp/api.log 2>&1 &
API_PID=$!
sleep 1
OMNIA_PID=""

cleanup() {
  kill "$API_PID" "$CTL_PID" ${OMNIA_PID:+"$OMNIA_PID"} 2>/dev/null || true
}
trap cleanup EXIT

echo "[R4 E2E] 3. First-boot init over HTTPS..."
INIT_RES=$(curl -skf -c /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"admin","admin_password":"NexviaR4Strong#2026!","lan_prefix":"10.10.10.1/24","bound_ports":["eth0"],"all_physical_ports":["eth0"]}')
CSRF=$(echo "$INIT_RES" | jq -r '.csrf_token')

echo "[R4 E2E] 4. Verifying Omnia is NOT installed (503 omnia_not_installed) & base routing + POL-01/04/05/06 work independently..."
HTTP_CODE=$(curl -sk -b /tmp/cookies.txt -o /dev/null -w '%{http_code}' https://127.0.0.1:8443/api/v1/omnia/health)
test "$HTTP_CODE" = "503"

# Import OBJ-08 domestic CN IP and commit POL-01 + POL-04 + POL-05 config
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/objects/iplist/import \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"raw":"1.0.1.0/24\n2400:3200::/32\n","source":"r4-e2e","outbound":"direct_wan"}' >/dev/null

BASE_RES=$(curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/config/base)
VER=$(echo "$BASE_RES" | jq -r '.config.version')
MOD_CFG=$(echo "$BASE_RES" | jq '.config | .policy.enable_level1_cn_v4 = true | .policy.enable_level1_cn_v6 = true | .policy.host_outbound = "direct_wan" | .policy.update_outbound = "direct_wan" | .policy.custom_paths = [{"name":"force-direct-cf","dst_cidr":"1.1.1.0/24","action":"direct_wan","enabled":true}]')
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/config/base \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d "{\"expected_version\":$VER,\"config\":$MOD_CFG}" >/dev/null

# Verify nftables kernel loaded Level-1 cn_ip sets & mark 0x10
NFT_OUT=$(nft list table inet nexvia_base)
echo "$NFT_OUT" | grep -q "set cn_ip_v4"
echo "$NFT_OUT" | grep -q "meta mark set 0x00000010"

# POL-06 path diagnosis: 1.0.1.5 -> DIRECT_WAN (CN hit), 8.8.8.8 -> PROXY_TUN_FWMARK_0x10, 1.1.1.1 -> DIRECT_WAN (custom_path)
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/policy/diagnose \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"dst_ip":"1.0.1.5"}' | jq -e '.decision == "DIRECT_WAN" and .in_cn_ip_set == true' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/policy/diagnose \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"dst_ip":"8.8.8.8"}' | jq -e '.decision == "PROXY_TUN_FWMARK_0x10" and .d56_fallback_direct == true' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/policy/diagnose \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"dst_ip":"1.1.1.1"}' | jq -e '.decision == "DIRECT_WAN" and .matched_rule == "custom_path:force-direct-cf"' >/dev/null

echo "[R4 E2E] 5. Testing SYS-03/04 Docker sysctl, DNS-02, EXT-01..03 DDNS CGNAT & local-repo DEB install..."
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/components/configure \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"id":"docker","config":{"enabled":true,"runtime_outbound":{"mode":"direct_wan"},"updater_outbound":{"mode":"direct_wan"},"settings":{"data_root":"/var/lib/docker"}}}' | jq -e '.saved == true' >/dev/null
grep -q "net.bridge.bridge-nf-call-iptables = 0" /etc/sysctl.d/99-nexvia-docker.conf

curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/components/configure \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"id":"ddns","config":{"enabled":true,"settings":{"provider":"cloudflare","domain":"home.example.com","api_token":"secret-tok","detected_wan_ip":"100.64.9.9"}}}' | jq -e '.cgnat_warning == true' >/dev/null

echo "[R4 E2E] 6. Staging nexvia-omnia DEB in local repo and installing via SYS-03 /api/v1/components/install..."
cp "$OMNIA_DEB" /var/lib/nexvia/local-repo/
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/components/install \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"id":"omnia"}' | jq -e '.installed == true and .cache_cleaned == true' >/dev/null

echo "[R4 E2E] 7. Starting independent nexvia-omnia daemon (-socket-group nexvia) and testing PRO-01..10 REST/UDS full stack..."
/usr/local/sbin/nexvia-omnia -socket /run/nexvia/omnia.sock -socket-group nexvia -data-dir /var/lib/nexvia-omnia >/tmp/omnia.log 2>&1 &
OMNIA_PID=$!
sleep 1

curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/omnia/health | jq -e '.installed == true and .running == true' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/omnia/runtime | jq -e '.singbox.state == "BINARY_NOT_INSTALLED"' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/omnia/subscriptions/convert \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"source":"e2e","raw":"ss://YWVzLTI1Ni1nY206cGFzcw@1.2.3.4:8388#HK-Real-01\n","operators":{"deduplicate":true}}' | jq -e '.node_count == 1' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/omnia/nodes | jq -e '(.nodes | length) == 1 and .nodes[0].name == "HK-Real-01"' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/omnia/policy-groups \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"policy_groups":[{"tag":"proxy-select","type":"selector","outbounds":["HK-Real-01","direct"]}]}' | jq -e '(.policy_groups | length) == 1' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/omnia/profiles \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"id":"main","name":"Main","raw_config":{"outbounds":[{"type":"direct","tag":"direct"}]}}' | jq -e '.id == "main"' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/omnia/rulesets/sync \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"tag":"geosite-cn","format":"source","payload":"{\"version\":1,\"rules\":[]}"}' | jq -e '.tag == "geosite-cn"' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/omnia/dns \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"domestic_dns":"127.0.0.1:5353","proxy_dns":"https://1.1.1.1/dns-query","default_domain_resolver":"base_dns","sniff_enabled":true}' | jq -e '.default_domain_resolver == "base_dns"' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/omnia/diagnostics | jq -e 'has("report") and has("singbox")' >/dev/null
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/omnia/backup \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{}' | jq -e '(.sha256 | length) == 64' >/dev/null

echo "[R4 E2E] 8. Uninstalling nexvia-omnia via SYS-03 and verifying base router stays healthy..."
kill "$OMNIA_PID" 2>/dev/null || true
OMNIA_PID=""
rm -f /run/nexvia/omnia.sock
curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/components/uninstall \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"id":"omnia"}' | jq -e '.uninstalled == true' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/health | jq -e '.ctl_connected == true' >/dev/null

echo "R4_CLEAN_DEBIAN13_DUAL_DEB_E2E: PASS"

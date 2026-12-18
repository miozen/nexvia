#!/usr/bin/env bash
# Clean Debian 13 (trixie) isolated DEB installation & R1-B Minimum Base Routing E2E script.
set -euo pipefail

DEB_PATH="${1:?Usage: verify_r1b_debian_e2e.sh /path/to/nexvia-base_*.deb}"

echo "[R1-B E2E] 1. Installing nexvia-base DEB with full Debian 13 dependency closure..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl jq "$DEB_PATH"

echo "[R1-B E2E] 2. Starting nexvia-ctl (root) and nexvia-api (unprivileged nexvia user)..."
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

echo "[R1-B E2E] 3. Completing first-boot initialization over HTTPS..."
INIT_RES=$(curl -skf -c /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"admin","admin_password":"NexviaR1BStrong#2026!","lan_prefix":"10.10.10.1/24","bound_ports":["eth0"],"all_physical_ports":["eth0"]}')
CSRF=$(echo "$INIT_RES" | jq -r '.csrf_token')
test -n "$CSRF"

echo "[R1-B E2E] 4. Committing full R1-B BaseConfig (PPPoE WAN + LAN bridge/members + DHCP pool/static lease + NAT + dnsmasq/dnsdist/unbound)..."
COMMIT_RES=$(curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/config/base \
  -H "Content-Type: application/json" \
  -H "X-CSRF-Token: $CSRF" \
  -H "Idempotency-Key: r1b-e2e-1" \
  -d '{
    "expected_version": 1,
    "config": {
      "version": 1,
      "wans": [{
        "name": "wan1", "interface": "enp1s0", "mode": "pppoe",
        "pppoe_user": "isp-demo", "pppoe_pass": "secret-demo",
        "mtu": 1492, "mss_clamp": 1452, "route_table": 201,
        "modem_mgmt_cidr": "192.168.1.2/24", "enable_ipv6_pd": false
      }],
      "lans": [{
        "name": "lan1", "bridge_name": "br_lan1", "members": ["enp2s0"],
        "cidr": "10.10.10.1/24", "dhcp_enabled": true,
        "dhcp_start": "10.10.10.100", "dhcp_end": "10.10.10.199", "dhcp_lease_time": "12h",
        "static_leases": [{"mac": "aa:bb:cc:dd:ee:01", "ip": "10.10.10.50", "hostname": "nas"}],
        "is_management": true
      }],
      "policy": {"default_wan": "wan1", "preserve_nat66_zero": true, "disable_bridge_nf": true},
      "security": {
        "wan_default_drop": true, "cross_lan_isolated": true, "auto_ipv4_nat": true,
        "nat_rules": [{"name": "exempt-lan", "src_cidr": "10.10.10.50/32", "out_wan": "wan1", "action": "exempt"}]
      },
      "dns": {
        "local_domain": "lan", "listen_addrs": ["10.10.10.1"],
        "unbound_config_dir": "/etc/unbound/nexvia",
        "upstreams": [{"name": "dot1", "address": "1.1.1.1", "port": 853, "dot": true, "tls_name": "cloudflare-dns.com", "is_primary": true}],
        "local_records": [{"name": "router.lan", "type": "A", "value": "10.10.10.1"}, {"name": "gw.lan", "type": "CNAME", "value": "router.lan"}],
        "no_plaintext_fallback": true
      }
    }
  }')
echo "COMMIT_RES=$COMMIT_RES"
echo "$COMMIT_RES" | jq -e '.version == 2 and .apply_report.preflight_ok == true and .apply_report.applied_live == true' >/dev/null

echo "[R1-B E2E] 5. Verifying real rendered & preflight-checked Debian 13 files..."
grep -q "Kind=bridge" /etc/systemd/network/10-nexvia-br_lan1.netdev
grep -q "Bridge=br_lan1" /etc/systemd/network/15-nexvia-br_lan1-enp2s0.network
grep -q "Address=192.168.1.2/24" /etc/systemd/network/25-nexvia-wan-wan1.network
grep -q "plugin pppoe.so" /etc/ppp/peers/nexvia-wan1
test "$(stat -c '%a' /etc/ppp/chap-secrets)" = "600"
grep -q "dhcp-range=set:lan1,10.10.10.100,10.10.10.199,12h" /etc/dnsmasq.d/nexvia.conf
grep -q "dhcp-host=tag:br_lan1,aa:bb:cc:dd:ee:01,10.10.10.50,nas" /etc/dnsmasq.d/nexvia.conf
grep -q "cname=gw.lan,router.lan" /etc/dnsmasq.d/nexvia.conf
grep -q 'setLocal("127.0.0.1:5354")' /etc/dnsdist/dnsdist.conf
nft list table inet nexvia_base | grep -q "masquerade"

echo "[R1-B E2E] 6. Verifying R1-B REST endpoints (GET config, DHCP leases, interface locate)..."
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/config/base | jq -e '.configured == true and .config.version == 2' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/network/dhcp/leases | jq -e '.leases | type == "array"' >/dev/null
LOCATE_RES=$(curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/network/interfaces/locate \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" -d '{"interface":"eth0","seconds":1}')
echo "LOCATE_RES=$LOCATE_RES"
echo "$LOCATE_RES" | jq -e 'has("supported") and has("detail")' >/dev/null

echo "R1B_CLEAN_DEBIAN13_DEB_E2E: PASS"

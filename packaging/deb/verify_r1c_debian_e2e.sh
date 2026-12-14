#!/usr/bin/env bash
# Clean Debian 13 (trixie) isolated DEB installation & R1-C Full Base Network E2E script.
set -euo pipefail

DEB_PATH="${1:?Usage: verify_r1c_debian_e2e.sh /path/to/nexvia-base_*.deb}"

echo "[R1-C E2E] 1. Installing nexvia-base DEB with full Debian 13 dependency closure..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl jq "$DEB_PATH"

echo "[R1-C E2E] 2. Starting nexvia-ctl (root) and nexvia-api (unprivileged nexvia user)..."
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

echo "[R1-C E2E] 3. Completing first-boot initialization over HTTPS..."
INIT_RES=$(curl -skf -c /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"admin","admin_password":"NexviaR1CStrong#2026!","lan_prefix":"10.10.10.1/24","bound_ports":["eth0"],"all_physical_ports":["eth0"]}')
CSRF=$(echo "$INIT_RES" | jq -r '.csrf_token')

echo "[R1-C E2E] 4. Committing full R1-C BaseConfig (IPv6-PD, VLAN, StaticRoute, Multi-WAN/Strict Line, ACL, DNAT+Hairpin, Neighbor, Restrictions, ConnLimit, DNS Policy/Security)..."
COMMIT_RES=$(curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/config/base \
  -H "Content-Type: application/json" \
  -H "X-CSRF-Token: $CSRF" \
  -H "Idempotency-Key: r1c-e2e-1" \
  -d '{
    "expected_version": 1,
    "config": {
      "version": 1,
      "wans": [
        {"name": "wan1", "interface": "enp1s0", "mode": "dhcp", "mtu": 1500, "route_table": 201, "enable_ipv6_pd": true, "ipv6_pd_hint": "::/56", "health_probe_target": "223.5.5.5", "health_interval_sec": 10},
        {"name": "wan2", "interface": "enp3s0", "mode": "static", "static_cidr": "203.0.113.2/24", "gateway": "203.0.113.1", "mtu": 1500, "route_table": 202, "enable_ipv6_pd": false}
      ],
      "lans": [{
        "name": "lan1", "bridge_name": "br_lan1", "members": ["enp2s0"],
        "cidr": "10.10.10.1/24", "enable_ipv6_ra": true, "ipv6_subnet_id": "0x1",
        "dhcp_start": "10.10.10.100", "dhcp_end": "10.10.10.199", "dhcp_lease_time": "12h",
        "is_management": true
      }],
      "vlans": [{"parent_iface": "enp2s0", "vid": 20, "mode": "trunk", "lan_name": "lan1"}],
      "static_routes": [{"destination": "192.168.50.0/24", "gateway": "10.10.10.254", "interface": "br_lan1", "metric": 100}],
      "policy": {
        "default_wan": "wan1", "backup_wans": ["wan2"],
        "line_rules": [{"name": "strict-wan2", "src_cidr": "10.10.10.50/32", "target_wan": "wan2", "strict": true}],
        "preserve_nat66_zero": true, "disable_bridge_nf": true
      },
      "security": {
        "wan_default_drop": true, "cross_lan_isolated": true, "auto_ipv4_nat": true,
        "acl_rules": [{"name": "block-telnet", "src_cidr": "10.10.10.0/24", "proto": "tcp", "dst_port": 23, "action": "drop"}],
        "port_forwards": [{"name": "https-nas", "wan_name": "wan1", "proto": "tcp", "ext_port": 8443, "int_ip": "10.10.10.50", "int_port": 443, "hairpin_nat": true}],
        "static_neighbors": [{"interface": "br_lan1", "ip": "10.10.10.50", "mac": "aa:bb:cc:dd:ee:01"}],
        "access_restrictions": [{"name": "kid-limit", "client_ip": "10.10.10.80", "block_wan": true, "block_domains": ["ads.example.test"], "enabled": true}],
        "conn_limit_per_ip": 256
      },
      "dns": {
        "local_domain": "lan", "listen_addrs": ["10.10.10.1"],
        "unbound_config_dir": "/etc/unbound/nexvia",
        "upstreams": [{"name": "dot1", "address": "1.1.1.1", "port": 853, "dot": true, "tls_name": "cloudflare-dns.com", "is_primary": true}],
        "resolve_policies": [{"name": "cn-direct", "domain": "corp.cn", "upstream": "223.5.5.5", "direct_nftset": true}],
        "no_plaintext_fallback": true, "rebind_protection": true, "enable_dnssec": true, "block_external_dns53": true
      }
    }
  }')
echo "COMMIT_RES=$COMMIT_RES"
echo "$COMMIT_RES" | jq -e '.version == 2 and .apply_report.preflight_ok == true and .apply_report.applied_live == true' >/dev/null

echo "[R1-C E2E] 5. Verifying real kernel nftables & Debian 13 config files..."
grep -q "Kind=vlan" /etc/systemd/network/12-nexvia-vlan-enp2s0-20.netdev
grep -q "PrefixDelegationHint=::/56" /etc/systemd/network/25-nexvia-wan-wan1.network
grep -q "Type=blackhole" /etc/systemd/network/20-nexvia-br_lan1.network
grep -q "stop-dns-rebind" /etc/dnsmasq.d/nexvia.conf
grep -q "server=/ads.example.test/" /etc/dnsmasq.d/nexvia.conf
grep -q "validator iterator" /etc/unbound/unbound.conf.d/nexvia.conf
NFT_OUT=$(nft list table inet nexvia_base)
echo "$NFT_OUT" | grep -q "dnat ip to 10.10.10.50:443"
echo "$NFT_OUT" | grep -q "tcp dport 23 drop"

echo "[R1-C E2E] 6. Verifying live iproute2 REST readback (NET-08 routes & SEC-05 neighbors)..."
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/network/routes | jq -e '(.ipv4_routes | length) > 0 and (.ipv4_rules | length) > 0' >/dev/null
curl -skf -b /tmp/cookies.txt https://127.0.0.1:8443/api/v1/security/neighbors | jq -e 'has("arp") and has("ndp")' >/dev/null

echo "R1C_CLEAN_DEBIAN13_DEB_E2E: PASS"

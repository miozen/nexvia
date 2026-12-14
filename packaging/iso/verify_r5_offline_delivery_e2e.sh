#!/usr/bin/env bash
# Clean Debian 13 (trixie) R5 Offline Local Repo Delivery & J4125 16GB Space Budget E2E.
set -euo pipefail

REPO_DIR="${1:?Usage: verify_r5_offline_delivery_e2e.sh /path/to/nexvia-r5-repo}"
PRESEED_PATH="${2:?Usage: verify_r5_offline_delivery_e2e.sh /path/to/nexvia-r5-repo /path/to/preseed-nexvia.cfg}"

echo "[R5 E2E] 1. Verifying preseed SYS-07 (interactive disk selection) & D76/SYS-09 (no default SSH)..."
if grep -qE '^[^#]*(partman/confirm boolean true|confirm_write_new_label boolean true|partman/confirm_nooverwrite boolean true)' "$PRESEED_PATH"; then
  echo "FAIL: preseed violates SYS-07 (auto-confirm disk wipe)" >&2
  exit 1
fi
if grep -qE '^[^#]*tasksel/first.*ssh-server' "$PRESEED_PATH"; then
  echo "FAIL: preseed violates D76/SYS-09 (ssh-server enabled by default)" >&2
  exit 1
fi
grep -q 'partman/confirm boolean false' "$PRESEED_PATH"
grep -q 'nexvia-base_\*_amd64.deb' "$PRESEED_PATH"
grep -q 'nexvia-rescue-boot.service nexvia-ctl.service nexvia-api.service' "$PRESEED_PATH"

echo "[R5 E2E] 2. Verifying offline local repository manifest & SHA256SUMS integrity..."
(cd "$REPO_DIR" && sha256sum -c SHA256SUMS)
test -f "$REPO_DIR/Packages"
test -f "$REPO_DIR/Packages.gz"
test -f "$REPO_DIR/repo-manifest.json"

echo "[R5 E2E] 3. Installing base OS dependencies + nexvia-base from offline local repo (zero optional components)..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends \
  nftables dnsmasq-base unbound dnsdist ppp chrony iproute2 iputils-ping conntrack ethtool tcpdump adduser jq curl ca-certificates

mkdir -p /opt/nexvia-repo /var/lib/nexvia/local-repo
cp -a "$REPO_DIR"/. /opt/nexvia-repo/
cp -a "$REPO_DIR"/pool/. /var/lib/nexvia/local-repo/

dpkg -i /opt/nexvia-repo/pool/nexvia-base_*_amd64.deb
if dpkg-query -W -f='${Status}\n' nexvia-omnia 2>/dev/null | grep -q "install ok installed"; then
  echo "FAIL: optional nexvia-omnia must NOT be installed by default" >&2
  exit 1
fi
test -f /lib/systemd/system/nexvia-dnsmasq.service
test -f /lib/systemd/system/nexvia-pppoe@.service
test -f /etc/systemd/network/10-nexvia-br_lan1.netdev
grep -q 'NEXVIA_API_LISTEN="10.10.10.1:8443"' /etc/default/nexvia-api
grep -q '/etc/nftables.d/\*.nft' /etc/nftables.conf

echo "[R5 E2E] 4. Measuring J4125 16GB disk footprint (installed base + staged repo + optional Omnia)..."
BASE_USED_MIB=$(du -sm /usr/local/sbin/nexvia-* /usr/share/nexvia /opt/nexvia-repo /var/lib/nexvia /var/lib/nexvia-api 2>/dev/null | awk '{sum+=$1} END {print sum+0}')
echo "[R5 E2E] Nexvia base + offline repo total footprint: ${BASE_USED_MIB} MiB (J4125 16GB budget requires >= 1024 MiB headroom)"
test "$BASE_USED_MIB" -lt 512

echo "[R5 E2E] 5. Verifying services boot, first-boot HTTPS init, and SYS-03 offline Omnia install from /var/lib/nexvia/local-repo/..."
/usr/local/sbin/nexvia-ctl -socket /run/nexvia/ctl.sock -socket-group nexvia -state-dir /var/lib/nexvia -apply-system >/tmp/ctl.log 2>&1 &
CTL_PID=$!
sleep 1
su -s /bin/sh nexvia -c "/usr/local/sbin/nexvia-api -listen 127.0.0.1:8443 -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto" >/tmp/api.log 2>&1 &
API_PID=$!
sleep 1
cleanup() { kill "$API_PID" "$CTL_PID" 2>/dev/null || true; }
trap cleanup EXIT

INIT_RES=$(curl -skf -c /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/init/apply \
  -H 'Content-Type: application/json' \
  -d '{"admin_username":"admin","admin_password":"NexviaR5Strong#2026!","lan_prefix":"10.10.10.1/24","bound_ports":["eth0"],"all_physical_ports":["eth0"]}')
CSRF=$(echo "$INIT_RES" | jq -r '.csrf_token')

curl -skf -b /tmp/cookies.txt -X POST https://127.0.0.1:8443/api/v1/components/install \
  -H "Content-Type: application/json" -H "X-CSRF-Token: $CSRF" \
  -d '{"id":"omnia"}' | jq -e '.installed == true and .cache_cleaned == true' >/dev/null
dpkg-query -W -f='${Status}\n' nexvia-omnia | grep -q "install ok installed"

echo "R5_CLEAN_DEBIAN13_OFFLINE_DELIVERY_E2E: PASS"

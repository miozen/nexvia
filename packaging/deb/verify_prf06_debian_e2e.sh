#!/usr/bin/env bash
# PRF-06 Clean Debian 13 (trixie) Real DEB Delivery, Local Repo, & Upgrade Preservation E2E.
# Verifies I01 (traceroute dep, Release + repo-manifest.json SHA256), I04 (fresh bootstrap copy
# AND upgrade/reinstall zero-overwrite of operator-modified LAN/DHCP configs).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../tests/assert_lib.sh
source "$SCRIPT_DIR/../tests/assert_lib.sh"

REPO_DIR="${1:-/repo}"
BASE_DEB="$(ls "$REPO_DIR"/pool/nexvia-base_*_amd64.deb)"
[ -f "$BASE_DEB" ] || { echo "ERROR: nexvia-base deb not found in $REPO_DIR/pool" >&2; exit 1; }

echo "=== [1/4] Verify I01 offline local repo metadata (Release, Packages.gz, SHA256SUMS, repo-manifest.json) ==="
[ -f "$REPO_DIR/Release" ] || { echo "FAIL: Release missing" >&2; exit 1; }
[ -f "$REPO_DIR/Packages.gz" ] || { echo "FAIL: Packages.gz missing" >&2; exit 1; }
[ -f "$REPO_DIR/repo-manifest.json" ] || { echo "FAIL: repo-manifest.json missing" >&2; exit 1; }
(cd "$REPO_DIR" && sha256sum -c SHA256SUMS >/dev/null)
assert_grep 'Suite: trixie' "$REPO_DIR/Release" "I01 Release Suite trixie"
assert_grep 'traceroute' "$REPO_DIR/Packages" "I01 nexvia-base Depends includes traceroute"

echo "=== [2/4] Fresh install nexvia-base & verify I01 traceroute + I04 bootstrap template copy ==="
export DEBIAN_FRONTEND=noninteractive
apt-get -qq update
apt-get -qq install -y "$BASE_DEB"
command -v traceroute >/dev/null 2>&1 || { echo "FAIL: I01 traceroute not installed via nexvia-base Depends" >&2; exit 1; }
assert_pkg_not_installed "nexvia-omnia" "zero optional components installed by default"
assert_grep '10.10.10.1/24' /etc/systemd/network/20-nexvia-br_lan1.network "I04 fresh install copied bootstrap bridge config"
assert_grep '10.10.10.100,10.10.10.199' /etc/dnsmasq.d/nexvia.conf "I04 fresh install copied bootstrap dnsmasq config"

echo "=== [3/4] Simulate operator custom LAN/DHCP config, then UPGRADE/REINSTALL nexvia-base (I04) ==="
cat <<'EOF' > /etc/systemd/network/20-nexvia-br_lan1.network
[Match]
Name=br_lan1

[Network]
Address=10.88.88.1/24
ConfigureWithoutCarrier=yes
EOF
cat <<'EOF' > /etc/dnsmasq.d/nexvia.conf
bind-interfaces
listen-address=10.88.88.1
dhcp-range=10.88.88.50,10.88.88.150,12h
EOF

# Reinstall/upgrade same DEB — MUST NOT overwrite operator-modified LAN or DHCP!
dpkg -i "$BASE_DEB"
assert_grep 'Address=10.88.88.1/24' /etc/systemd/network/20-nexvia-br_lan1.network "I04 upgrade preserved operator LAN IP"
assert_not_grep '10.10.10.1/24' /etc/systemd/network/20-nexvia-br_lan1.network "I04 upgrade did NOT reset LAN IP to 10.10.10.1"
assert_grep '10.88.88.50,10.88.88.150' /etc/dnsmasq.d/nexvia.conf "I04 upgrade preserved operator DHCP pool"

echo "=== [4/4] Verify I02 preseed & ISO recipe invariants ==="
assert_grep 'sh -ec' /src/packaging/iso/preseed-nexvia.cfg "I02 preseed uses strict set -e"
assert_grep 'verify_grub.cfg' /src/packaging/iso/build_iso_recipe.sh "I02 ISO recipe verifies UEFI boot readback"
assert_grep 'verify_txt.cfg' /src/packaging/iso/build_iso_recipe.sh "I02 ISO recipe verifies Legacy boot readback"

echo "PRF06_DEBIAN13_DELIVERY_E2E: PASS"

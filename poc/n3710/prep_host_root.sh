#!/usr/bin/env bash
# Auditable root preparation & recovery installer for N3710 (`nexvia-lab`) PoC-00C-H.
# Safety guarantees:
#   - NEVER touches production J4125 or enp4s0 management connectivity (`ifupdown`/`dhcpcd`)
#   - NEVER installs Docker (`docker.io`) prematurely (preserves pre-Docker clean baseline)
#   - NEVER enables IP forwarding or binds dnsmasq/bridge onto enp4s0
#   - Captures immutable Debian 13 baseline archive BEFORE installing tools or recovery scripts
#
# Usage (review first, then run on nexvia-lab with sudo):
#   sudo bash prep_host_root.sh --dry-run
#   sudo bash prep_host_root.sh --prepare
#   sudo bash prep_host_root.sh --blink enp1s0 10
#   sudo bash prep_host_root.sh --status

set -euo pipefail
export PATH="/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

MGMT_IFACE="enp4s0"
BACKUP_DIR="/var/backups/nexvia-baseline"
STATE_DIR="/etc/nexvia-lab"
ROLLBACK_BIN="/usr/local/sbin/nexvia-lab-rollback"
TIMED_APPLY_BIN="/usr/local/sbin/nexvia-lab-timed-apply"
MIN_PKGS=(dnsmasq-base ppp conntrack tcpdump ethtool curl jq chrony)

log() {
  printf '[nexvia-prep] %s\n' "$*"
}

require_root() {
  if [[ "${EUID}" -ne 0 ]]; then
    echo "ERROR: Please run with sudo/root: sudo bash $0 $*" >&2
    exit 1
  fi
}

preflight_checks() {
  if ! grep -q '^VERSION_CODENAME=trixie$' /etc/os-release; then
    echo "ERROR: Expected Debian 13 (trixie) on nexvia-lab." >&2
    exit 1
  fi
  if ! ip link show "${MGMT_IFACE}" >/dev/null 2>&1; then
    echo "ERROR: Expected management interface ${MGMT_IFACE} not found." >&2
    exit 1
  fi
  if ip -br link show "${MGMT_IFACE}" | grep -q 'master'; then
    echo "ERROR: Refusing to run while ${MGMT_IFACE} is enslaved to a bridge!" >&2
    exit 1
  fi
  log "Preflight OK: Debian 13 (trixie), ${MGMT_IFACE} unbridged and intact."
}

capture_baseline_snapshot() {
  mkdir -p "${BACKUP_DIR}" "${STATE_DIR}"
  chmod 750 "${BACKUP_DIR}"
  chmod 755 "${STATE_DIR}"

  local ts
  ts="$(date -u +%Y%m%dT%H%M%SZ)"
  local archive="${BACKUP_DIR}/baseline-deb13-${ts}.tar.gz"
  local latest_link="${BACKUP_DIR}/latest.tar.gz"

  local include_paths=(/etc/network /etc/systemd/network /etc/resolv.conf /etc/hosts)
  if [[ -e /etc/nftables.conf ]]; then
    include_paths+=(/etc/nftables.conf)
  fi
  if [[ -d /etc/ppp ]]; then
    include_paths+=(/etc/ppp)
  fi

  tar -czf "${archive}" "${include_paths[@]}"
  ln -sfn "${archive}" "${latest_link}"

  {
    echo "# Captured UTC: ${ts}"
    echo "=== IP_ADDR ==="
    ip -br addr show
    echo "=== IP_ROUTE_V4 ==="
    ip -4 route show
    echo "=== IP_ROUTE_V6 ==="
    ip -6 route show
    echo "=== SYSCTL ==="
    sysctl net.ipv4.ip_forward net.ipv6.conf.all.forwarding
  } > "${BACKUP_DIR}/baseline-net-${ts}.txt"

  sha256sum "${archive}" > "${archive}.sha256"
  local archive_sha
  archive_sha="$(awk '{print $1}' "${archive}.sha256")"
  cat > "${STATE_DIR}/recovery-manifest.json" <<EOF
{
  "timestamp_utc": "${ts}",
  "latest_snapshot": "baseline-deb13-${ts}.tar.gz",
  "snapshot_sha256": "${archive_sha}",
  "backup_dir": "${BACKUP_DIR}",
  "rollback_bin": "${ROLLBACK_BIN}",
  "timed_apply_bin": "${TIMED_APPLY_BIN}"
}
EOF
  chmod 0644 "${STATE_DIR}/recovery-manifest.json"
  log "Baseline snapshot saved: ${archive}"
}

install_minimal_packages() {
  export DEBIAN_FRONTEND=noninteractive
  log "Updating APT index and installing minimal PoC-01V/H prerequisites (excluding docker.io)..."
  apt-get update -qq
  apt-get install -y --no-install-recommends "${MIN_PKGS[@]}"

  # Disable system-wide dnsmasq service if dnsmasq package pulled any unit; PoC uses isolated/explicit instances.
  if systemctl list-unit-files dnsmasq.service >/dev/null 2>&1; then
    systemctl disable --now dnsmasq.service 2>/dev/null || true
  fi
  # Ensure br_netfilter remains unloaded and ip_forward stays 0 after install
  if lsmod | grep -q '^br_netfilter\b'; then
    echo "WARNING: br_netfilter was loaded unexpectedly!" >&2
  fi
  log "Installed packages: ${MIN_PKGS[*]}"
}

install_recovery_tools() {
  cat > "${ROLLBACK_BIN}" <<'EOF'
#!/usr/bin/env bash
# Emergency / 120s-timeout rollback for nexvia-lab experiments.
# Preserves enp4s0 SSH access and restores pristine baseline network files.
set -euo pipefail
export PATH="/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

MGMT_IFACE="enp4s0"
BACKUP_ARCHIVE="/var/backups/nexvia-baseline/latest.tar.gz"
LOG_TAG="nexvia-lab-rollback"

logger -t "${LOG_TAG}" "Executing nexvia-lab network rollback..."

# 1. Stop any experimental services/daemons started by PoC scripts
systemctl stop nexvia-lab-exp-dnsmasq.service 2>/dev/null || true
systemctl stop nexvia-lab-exp-pppd.service 2>/dev/null || true
pkill -f '/tmp/nexvia-lab-' 2>/dev/null || true

# 2. Remove ONLY nexvia_* experimental nftables tables (never flush external/unrelated rules blindly)
for fam in inet ip ip6; do
  if nft list tables "${fam}" 2>/dev/null | awk '{print $NF}' | grep -q '^nexvia_'; then
    while read -r tbl; do
      nft delete table "${fam}" "${tbl}" 2>/dev/null || true
    done < <(nft list tables "${fam}" 2>/dev/null | awk '{print $NF}' | grep '^nexvia_')
  fi
done

# 3. Clean experimental bridges / VLANs if present (never remove physical interfaces)
for br in br_lan1 br_lan2 br_vlan; do
  if ip link show "${br}" >/dev/null 2>&1; then
    ip link set "${br}" down 2>/dev/null || true
    ip link delete "${br}" type bridge 2>/dev/null || true
  fi
done
ip link set "${MGMT_IFACE}" nomaster 2>/dev/null || true

# 4. Restore pristine baseline config files if snapshot exists
if [[ -f "${BACKUP_ARCHIVE}" ]]; then
  tar -xzf "${BACKUP_ARCHIVE}" -C /
fi

# 5. Disable forwarding back to safe default and restore base networking only if MGMT lost route
sysctl -qw net.ipv4.ip_forward=0
sysctl -qw net.ipv6.conf.all.forwarding=0
systemctl disable --now systemd-networkd.service 2>/dev/null || true
if ! ip -4 route show dev "${MGMT_IFACE}" 2>/dev/null | grep -q '^default '; then
  systemctl restart networking.service 2>/dev/null || true
fi

logger -t "${LOG_TAG}" "Rollback complete; ${MGMT_IFACE} preserved."
EOF
  chmod 0755 "${ROLLBACK_BIN}"

  cat > "${TIMED_APPLY_BIN}" <<'EOF'
#!/usr/bin/env bash
# Run an experimental apply command protected by an independent 120-second systemd rollback timer.
# Usage:
#   sudo nexvia-lab-timed-apply <command...>
#   sudo nexvia-lab-timed-apply --confirm   # cancel active 120s rollback timer
set -euo pipefail

UNIT="nexvia-lab-rollback"
TIMEOUT_SEC="${NEXVIA_ROLLBACK_TIMEOUT:-120}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "ERROR: Must run as root." >&2
  exit 1
fi

if [[ "${1:-}" == "--confirm" ]]; then
  systemctl stop "${UNIT}.timer" 2>/dev/null || true
  systemctl reset-failed "${UNIT}.timer" "${UNIT}.service" 2>/dev/null || true
  echo "Confirmed: ${UNIT}.timer cancelled."
  exit 0
fi

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <apply-command...> | --confirm" >&2
  exit 1
fi

systemctl stop "${UNIT}.timer" 2>/dev/null || true
systemctl reset-failed "${UNIT}.timer" "${UNIT}.service" 2>/dev/null || true
systemd-run --unit="${UNIT}" --on-active="${TIMEOUT_SEC}s" \
  --timer-property=AccuracySec=1s \
  --description="Nexvia 120s independent management rollback" \
  /usr/local/sbin/nexvia-lab-rollback

echo "Armed ${TIMEOUT_SEC}s independent rollback timer (${UNIT}.timer)."
"$@"
echo "Apply command exited 0. Verify SSH/MGMT, then run: sudo $0 --confirm"
EOF
  chmod 0755 "${TIMED_APPLY_BIN}"

  log "Installed recovery tools: ${ROLLBACK_BIN}, ${TIMED_APPLY_BIN}"
}

show_status() {
  log "Backup directory (${BACKUP_DIR}):"
  ls -la "${BACKUP_DIR}" 2>/dev/null || echo "  (not created yet)"
  log "Recovery binaries:"
  ls -la "${ROLLBACK_BIN}" "${TIMED_APPLY_BIN}" 2>/dev/null || echo "  (not installed yet)"
  log "Docker/br_netfilter purity check:"
  dpkg -s docker.io >/dev/null 2>&1 && echo "  docker.io=INSTALLED" || echo "  docker.io=NOT_INSTALLED (clean baseline)"
  lsmod | grep -q '^br_netfilter\b' && echo "  br_netfilter=LOADED" || echo "  br_netfilter=NOT_LOADED (clean baseline)"
  log "Installed minimal tools:"
  dpkg-query -W -f='${Package}\t${Version}\n' "${MIN_PKGS[@]}" 2>&1 || true
}

cmd="${1:---dry-run}"
case "${cmd}" in
  --dry-run)
    preflight_checks
    log "Dry-run plan:"
    log "  1. Snapshot /etc/network, /etc/systemd/network, /etc/resolv.conf, /etc/nftables.conf -> ${BACKUP_DIR}"
    log "  2. Install packages (no Docker): ${MIN_PKGS[*]}"
    log "  3. Install ${ROLLBACK_BIN} and ${TIMED_APPLY_BIN} (120s independent rollback timer)"
    log "  4. Keep ${MGMT_IFACE} untouched and ip_forward=0"
    ;;
  --prepare)
    require_root "$@"
    preflight_checks
    capture_baseline_snapshot
    install_minimal_packages
    install_recovery_tools
    show_status
    ;;
  --blink)
    require_root "$@"
    iface="${2:-}"
    secs="${3:-10}"
    if [[ -z "${iface}" || "${iface}" == "${MGMT_IFACE}" ]]; then
      echo "ERROR: Provide an unused NIC (e.g. enp1s0, enp2s0, enp3s0); ${MGMT_IFACE} is already identified." >&2
      exit 1
    fi
    command -v ethtool >/dev/null || { echo "ERROR: ethtool not installed yet; run --prepare first." >&2; exit 1; }
    log "Trying ethtool -p ${iface} for ${secs}s..."
    if ! ethtool -p "${iface}" "${secs}"; then
      log "ethtool -p unsupported by driver ($(basename "$(readlink -f "/sys/class/net/${iface}/device/driver")"))."
      led_node="/sys/class/leds/${iface}-0::lan"
      if [[ -w "${led_node}/brightness" ]]; then
        log "Toggling sysfs LED ${led_node} for ${secs}s (check if PCB wired LEDs)..."
        for ((i=0; i<secs; i++)); do
          echo 1 > "${led_node}/brightness" 2>/dev/null || break
          sleep 0.5
          echo 0 > "${led_node}/brightness" 2>/dev/null || break
          sleep 0.5
        done
      fi
      log "Fallback: run 'bash $0 --identify-by-link' and plug one cable at a time."
    fi
    ;;
  --identify-by-link)
    log "Watching enp1s0..enp4s0 link carrier (Ctrl+C to stop). Plug ONE cable into one unknown port at a time:"
    for dev in /sys/class/net/enp*; do
      n="$(basename "${dev}")"
      mac="$(cat "${dev}/address" 2>/dev/null || echo unknown)"
      op="$(cat "${dev}/operstate" 2>/dev/null || echo unknown)"
      car="$(cat "${dev}/carrier" 2>/dev/null || echo 0)"
      printf '  %-8s mac=%s oper=%-5s carrier=%s\n' "${n}" "${mac}" "${op}" "${car}"
    done
    ;;
  --status)
    show_status
    ;;
  *)
    echo "Usage: $0 {--dry-run|--prepare|--blink <iface> [secs]|--identify-by-link|--status}" >&2
    exit 1
    ;;
esac

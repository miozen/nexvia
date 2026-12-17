#!/usr/bin/env bash
# FIX-00: Repeatable host integration environment capability check (read-only)
set -euo pipefail

echo "=== NexVia FIX-00 Integration Environment Capability Probe ==="
echo "DateUTC: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "Kernel:  $(uname -a)"
echo "MemFree: $(free -h | awk '/^Mem:/ {print $7 " / " $2}')"
echo "DiskFree: $(df -h / | awk 'NR==2 {print $4 " avail (" $5 " used)"}')"

PASS=1
check_dev() {
  local dev="$1"
  if [[ -e "$dev" ]]; then
    echo "[OK] Device present: $dev ($(ls -l "$dev" | awk '{print $1,$3,$4}'))"
  else
    echo "[MISSING] Device absent: $dev"
    PASS=0
  fi
}

check_dev /dev/kvm
check_dev /dev/net/tun

if command -v docker >/dev/null 2>&1; then
  echo "[OK] Docker: $(docker --version)"
  if docker image inspect nexvia-iso-qemu:trixie >/dev/null 2>&1; then
    echo "[OK] Docker image nexvia-iso-qemu:trixie present ($(docker image inspect -f '{{.Id}}' nexvia-iso-qemu:trixie | cut -c1-19))"
    docker run --rm --device /dev/kvm nexvia-iso-qemu:trixie bash -lc 'echo "[OK] Container QEMU: $(qemu-system-x86_64 --version | head -n1)"; echo "[OK] Container Debian: $(cat /etc/debian_version)"'
  else
    echo "[MISSING] Docker image nexvia-iso-qemu:trixie not found"
    PASS=0
  fi
else
  echo "[MISSING] docker CLI not found"
  PASS=0
fi

if [[ "$PASS" -eq 1 ]]; then
  echo "FIX00_ENV_PROBE: PASS"
  exit 0
else
  echo "FIX00_ENV_PROBE: BLOCKED_ENVIRONMENT"
  exit 1
fi

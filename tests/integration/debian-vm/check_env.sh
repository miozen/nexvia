#!/usr/bin/env bash
# FIX-00: Repeatable host/container/guest capability probe (read-only, zero swallowed exit codes)
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=common.sh
source "$DIR/common.sh"

echo "=== NexVia FIX-00 Integration Environment Capability Probe ==="
echo "DateUTC:        $(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "Kernel:         $(uname -a)"
echo "MemFree:        $(free -h | awk '/^Mem:/ {print $7 " / " $2}')"
echo "DiskFree:       $(df -h / | awk 'NR==2 {print $4 " avail (" $5 " used)"}')"
echo "Instance:       ${NEXVIA_VM_INSTANCE} (ctr=${CTR_NAME}, ssh=127.0.0.1:${SSH_PORT})"
echo "BaseImageCache: ${BASE_IMG}"
echo "PinnedImageURL: ${NEXVIA_DEBIAN13_IMG_URL}"
echo "PinnedSHA512:   ${NEXVIA_DEBIAN13_IMG_SHA512}"

HOST_OK=1
CTR_OK=1
GUEST_CACHE_OK=0

echo "--- [Host Layer] ---"
if [[ -e /dev/kvm ]]; then
  echo "[OK] /dev/kvm present ($(ls -l /dev/kvm | awk '{print $1,$3,$4}'))"
  if [[ -r /dev/kvm && -w /dev/kvm ]]; then
    echo "[OK] /dev/kvm readable & writable by current user ($(id -un))"
  else
    echo "[INFO] /dev/kvm not directly rw by $(id -un); will verify via docker --device /dev/kvm"
  fi
else
  echo "[MISSING] /dev/kvm absent"
  HOST_OK=0
fi

if [[ -c /dev/net/tun ]]; then
  echo "[OK] /dev/net/tun present ($(ls -l /dev/net/tun | awk '{print $1,$3,$4}'))"
else
  echo "[MISSING] /dev/net/tun absent"
  HOST_OK=0
fi

echo "--- [Container Runner Layer] ---"
if command -v docker >/dev/null 2>&1; then
  echo "[OK] Docker CLI: $(docker --version)"
  if docker image inspect "$NEXVIA_QEMU_IMAGE" >/dev/null 2>&1; then
    IMG_ID="$(docker image inspect -f '{{.Id}}' "$NEXVIA_QEMU_IMAGE")"
    echo "[OK] QEMU runner image present: ${NEXVIA_QEMU_IMAGE} (${IMG_ID})"
    if ! docker run --rm --device /dev/kvm "$NEXVIA_QEMU_IMAGE" bash -c '
      set -euo pipefail
      test -r /dev/kvm && test -w /dev/kvm
      qemu-system-x86_64 --version | head -n 1
      qemu-img --version | head -n 1
      echo "ContainerDebian=$(cat /etc/debian_version)"
    '; then
      echo "[FAIL] Container QEMU/KVM self-check failed"
      CTR_OK=0
    fi
  else
    echo "[MISSING] QEMU runner image ${NEXVIA_QEMU_IMAGE} not found (build via: bash tests/integration/debian-vm/build_qemu_image.sh)"
    CTR_OK=0
  fi
else
  echo "[MISSING] docker CLI not found"
  CTR_OK=0
fi

echo "--- [Guest Base Image Cache Layer] ---"
if [[ -f "$BASE_IMG" ]]; then
  if echo "${NEXVIA_DEBIAN13_IMG_SHA512}  ${BASE_IMG}" | sha512sum -c - >/dev/null 2>&1; then
    echo "[OK] Pinned Debian 13 base image cached & SHA512 verified: ${BASE_IMG}"
    GUEST_CACHE_OK=1
  else
    echo "[WARN] Cached base image SHA512 mismatch: ${BASE_IMG}"
  fi
else
  echo "[INFO] Base image not yet cached locally (run init_vm.sh to fetch pinned ${NEXVIA_DEBIAN13_RELEASE})"
fi

echo "Summary: HOST_OK=${HOST_OK} CTR_OK=${CTR_OK} GUEST_CACHE_OK=${GUEST_CACHE_OK}"
if [[ "$HOST_OK" -eq 1 && "$CTR_OK" -eq 1 ]]; then
  echo "FIX00_ENV_PROBE: PASS"
  exit 0
else
  echo "FIX00_ENV_PROBE: BLOCKED_ENVIRONMENT"
  exit 1
fi

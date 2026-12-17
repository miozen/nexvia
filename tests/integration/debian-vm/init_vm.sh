#!/usr/bin/env bash
# FIX-00: Initialize an isolated per-instance Debian 13 (trixie) amd64 KVM overlay & NoCloud seed ISO.
# Shares ONLY the read-only verified base qcow2 cache; all writable disks, keys, seeds, and snapshots
# live strictly inside the instance-specific directory ($INST_DIR).
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=common.sh
source "$DIR/common.sh"

mkdir -p "$NEXVIA_VM_CACHE_DIR" "$WORK_DIR" "$KEYS_DIR"

if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
  echo "ERROR: instance '$NEXVIA_VM_INSTANCE' ($CTR_NAME) is currently running; stop it before init_vm.sh" >&2
  exit 1
fi

if [[ ! -f "$BASE_IMG" ]]; then
  echo "[init_vm] Downloading pinned Debian 13 image (${NEXVIA_DEBIAN13_RELEASE})..."
  TMP_DL="${BASE_IMG}.tmp.$$"
  trap 'rm -f "$TMP_DL"' EXIT
  curl -fSL --retry 3 -o "$TMP_DL" "$NEXVIA_DEBIAN13_IMG_URL"
  echo "${NEXVIA_DEBIAN13_IMG_SHA512}  ${TMP_DL}" | sha512sum -c -
  mv -f "$TMP_DL" "$BASE_IMG"
  chmod 0444 "$BASE_IMG"
  trap - EXIT
else
  echo "[init_vm] Verifying cached read-only Debian 13 base image SHA512..."
  echo "${NEXVIA_DEBIAN13_IMG_SHA512}  ${BASE_IMG}" | sha512sum -c -
fi

if [[ ! -f "$KEYS_DIR/id_ed25519" ]]; then
  echo "[init_vm] Generating isolated SSH keypair for instance '${NEXVIA_VM_INSTANCE}'..."
  docker run --rm -v "$KEYS_DIR:/keys" "$NEXVIA_QEMU_IMAGE" \
    bash -c "ssh-keygen -t ed25519 -N '' -C 'nexvia-vm-${NEXVIA_VM_INSTANCE}' -f /keys/id_ed25519 >/dev/null && chown $(id -u):$(id -g) /keys/id_ed25519 /keys/id_ed25519.pub"
  chmod 600 "$KEYS_DIR/id_ed25519"
fi
PUBKEY="$(cat "$KEYS_DIR/id_ed25519.pub")"

SEED_SRC="$WORK_DIR/seed-src"
rm -rf "$SEED_SRC"
mkdir -p "$SEED_SRC"
cat > "$SEED_SRC/meta-data" <<EOF
instance-id: nexvia-${NEXVIA_VM_INSTANCE}
local-hostname: nexvia-${NEXVIA_VM_INSTANCE}
EOF

cat > "$SEED_SRC/user-data" <<EOF
#cloud-config
users:
  - name: nexvia-test
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    ssh_authorized_keys:
      - ${PUBKEY}
ssh_pwauth: false
disable_root: true
write_files:
  - path: /etc/docker/daemon.json
    permissions: '0644'
    content: |
      {
        "bip": "172.30.0.1/24",
        "default-address-pools": [
          {"base": "172.30.0.0/16", "size": 24}
        ]
      }
EOF

echo "[init_vm] Building NoCloud seed.iso via xorriso..."
rm -f "$WORK_DIR/seed.iso"
docker run --rm --user "$(id -u):$(id -g)" -v "$WORK_DIR:/vm" "$NEXVIA_QEMU_IMAGE" \
  xorriso -as genisoimage -output /vm/seed.iso -volid cidata -joliet -rock /vm/seed-src >/dev/null 2>&1

echo "[init_vm] Creating fresh CoW overlay disk for instance '${NEXVIA_VM_INSTANCE}' (16G virtual, backing=${BASE_IMG})..."
rm -f "$WORK_DIR/dut.qcow2" "$WORK_DIR/dut-clean.qcow2"
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$NEXVIA_VM_CACHE_DIR:/cache:ro" \
  -v "$WORK_DIR:/vm" \
  "$NEXVIA_QEMU_IMAGE" \
  qemu-img create -f qcow2 -F qcow2 -b "/cache/${NEXVIA_DEBIAN13_IMG_NAME}" /vm/dut.qcow2 16G >/dev/null

cp -a "$WORK_DIR/dut.qcow2" "$WORK_DIR/dut-clean.qcow2"
echo "FIX00_VM_INIT: OK (instance=${NEXVIA_VM_INSTANCE}, ssh=127.0.0.1:${SSH_PORT}, macs=${MAC_MGMT},${MAC_WAN1},${MAC_WAN2},${MAC_LAN1}, base_sha512=${NEXVIA_DEBIAN13_IMG_SHA512:0:16}...)"

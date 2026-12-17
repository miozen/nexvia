#!/usr/bin/env bash
# FIX-00: Initialize isolated Debian 13 (trixie) amd64 KVM testbed (CoW overlay + NoCloud seed ISO)
# All VM disks, keys, and logs live strictly outside Git in NEXVIA_TESTBED_DIR (default /tmp/nexvia-testbed).
set -euo pipefail

TESTBED_DIR="${NEXVIA_TESTBED_DIR:-/tmp/nexvia-testbed}"
CACHE_DIR="$TESTBED_DIR/cache"
WORK_DIR="$TESTBED_DIR/vm"
KEYS_DIR="$TESTBED_DIR/keys"
BASE_IMG="$CACHE_DIR/debian-13-genericcloud-amd64.qcow2"
IMG_URL="${NEXVIA_DEBIAN13_IMG_URL:-https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-amd64.qcow2}"
IMG_SHA512="${NEXVIA_DEBIAN13_IMG_SHA512:-5edd7292735159fc16780bd3a4316e35a3efd1cfd0bf4f8696ebb59142c764d793a4b274bbae704c7cf63b8de8dc8bff03ac8ec2c4f6e1d5e7bd0d13607afb9b}"

mkdir -p "$CACHE_DIR" "$WORK_DIR" "$KEYS_DIR"

if [[ ! -f "$BASE_IMG" ]]; then
  echo "[init_vm] Downloading Debian 13 GenericCloud amd64 image..."
  curl -fSL --retry 3 -o "$BASE_IMG" "$IMG_URL"
fi

echo "[init_vm] Verifying Debian 13 base image SHA512..."
echo "${IMG_SHA512}  ${BASE_IMG}" | sha512sum -c -

if [[ ! -f "$KEYS_DIR/id_ed25519" ]]; then
  echo "[init_vm] Generating ephemeral SSH keypair for testbed..."
  docker run --rm -v "$KEYS_DIR:/keys" nexvia-iso-qemu:trixie \
    bash -c "ssh-keygen -t ed25519 -N '' -C 'nexvia-fix00-testbed' -f /keys/id_ed25519 >/dev/null && chown $(id -u):$(id -g) /keys/id_ed25519 /keys/id_ed25519.pub"
  chmod 600 "$KEYS_DIR/id_ed25519"
fi
PUBKEY="$(cat "$KEYS_DIR/id_ed25519.pub")"

SEED_SRC="$WORK_DIR/seed-src"
mkdir -p "$SEED_SRC"
cat > "$SEED_SRC/meta-data" <<'EOF'
instance-id: nexvia-dut-01
local-hostname: nexvia-dut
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
docker run --rm --user "$(id -u):$(id -g)" -v "$WORK_DIR:/vm" nexvia-iso-qemu:trixie \
  xorriso -as genisoimage -output /vm/seed.iso -volid cidata -joliet -rock /vm/seed-src >/dev/null 2>&1

echo "[init_vm] Creating fresh CoW overlay disk dut.qcow2 (16G virtual, backing=$BASE_IMG)..."
rm -f "$WORK_DIR/dut.qcow2"
docker run --rm --user "$(id -u):$(id -g)" -v "$TESTBED_DIR:/tb" nexvia-iso-qemu:trixie \
  qemu-img create -f qcow2 -F qcow2 -b /tb/cache/debian-13-genericcloud-amd64.qcow2 /tb/vm/dut.qcow2 16G >/dev/null

echo "[init_vm] Saving clean baseline backing snapshot (dut-clean.qcow2)..."
cp -a "$WORK_DIR/dut.qcow2" "$WORK_DIR/dut-clean.qcow2"

echo "FIX00_VM_INIT: OK (base_sha512=${IMG_SHA512:0:16}..., overlay=$WORK_DIR/dut.qcow2)"

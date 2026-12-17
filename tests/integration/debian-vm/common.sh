#!/usr/bin/env bash
# Shared instance-isolation & pinned-image resolver for NexVia FIX-REV Debian 13 KVM testbed (D104 / D105).
# Guarantees that execution agent and local Codex independent reviewer share ONLY read-only base image
# caches while keeping VM instance, overlay disk, container name, SSH port, mcast buses, MACs, keys,
# snapshots, and evidence strictly isolated.

NEXVIA_QEMU_IMAGE="${NEXVIA_QEMU_IMAGE:-nexvia-iso-qemu:trixie}"

# Immutable versioned Debian 13 GenericCloud amd64 release (NEVER rolling /latest/)
NEXVIA_DEBIAN13_RELEASE="20261209-2687"
NEXVIA_DEBIAN13_IMG_NAME="debian-13-genericcloud-amd64-${NEXVIA_DEBIAN13_RELEASE}.qcow2"
NEXVIA_DEBIAN13_IMG_URL="${NEXVIA_DEBIAN13_IMG_URL:-https://cloud.debian.org/images/cloud/trixie/${NEXVIA_DEBIAN13_RELEASE}/${NEXVIA_DEBIAN13_IMG_NAME}}"
NEXVIA_DEBIAN13_IMG_SHA512="${NEXVIA_DEBIAN13_IMG_SHA512:-5edd7292735159fc16780bd3a4316e35a3efd1cfd0bf4f8696ebb59142c764d793a4b274bbae704c7cf63b8de8dc8bff03ac8ec2c4f6e1d5e7bd0d13607afb9b}"

# Shared READ-ONLY base image cache (configurable; no hardcoded personal username)
NEXVIA_VM_CACHE_DIR="${NEXVIA_VM_CACHE_DIR:-${XDG_CACHE_HOME:-${HOME}/.cache}/nexvia-testbed}"
BASE_IMG="${NEXVIA_VM_CACHE_DIR}/${NEXVIA_DEBIAN13_IMG_NAME}"

# Per-instance isolated state (MUST be distinct per reviewer / concurrent run)
NEXVIA_VM_INSTANCE="${NEXVIA_VM_INSTANCE:-default}"
if [[ ! "$NEXVIA_VM_INSTANCE" =~ ^[a-zA-Z0-9][a-zA-Z0-9_-]{0,31}$ ]]; then
  echo "ERROR: invalid NEXVIA_VM_INSTANCE='$NEXVIA_VM_INSTANCE' (use [a-zA-Z0-9_-], max 32 chars)" >&2
  exit 2
fi

NEXVIA_VM_STATE_ROOT="${NEXVIA_VM_STATE_ROOT:-/tmp/nexvia-vm-instances}"
INST_DIR="${NEXVIA_VM_STATE_ROOT}/${NEXVIA_VM_INSTANCE}"
WORK_DIR="${INST_DIR}/vm"
KEYS_DIR="${INST_DIR}/keys"
CTR_NAME="${NEXVIA_VM_CTR:-nexvia-vm-${NEXVIA_VM_INSTANCE}}"

# Deterministically derive isolated per-instance port offsets & MAC byte from instance name hash
_inst_hash_num="$(printf '%s' "$NEXVIA_VM_INSTANCE" | cksum | awk '{print $1}')"
_port_offset="$(( _inst_hash_num % 400 ))"
_mac_byte="$(printf '%02x' "$(( (_inst_hash_num % 250) + 1 ))")"

SSH_PORT="${NEXVIA_VM_SSH_PORT:-$(( 22300 + _port_offset ))}"
WAN1_MCAST_PORT="${NEXVIA_VM_WAN1_PORT:-$(( 13000 + (_port_offset * 3) ))}"
WAN2_MCAST_PORT="${NEXVIA_VM_WAN2_PORT:-$(( 13001 + (_port_offset * 3) ))}"
LAN1_MCAST_PORT="${NEXVIA_VM_LAN1_PORT:-$(( 13002 + (_port_offset * 3) ))}"

MAC_MGMT="52:54:00:10:${_mac_byte}:01"
MAC_WAN1="52:54:00:10:${_mac_byte}:02"
MAC_WAN2="52:54:00:10:${_mac_byte}:03"
MAC_LAN1="52:54:00:10:${_mac_byte}:04"

VM_RAM="${NEXVIA_VM_RAM:-2048}"
VM_CPUS="${NEXVIA_VM_CPUS:-2}"
# Default restrict=on blocks ALL guest egress to host LAN & arbitrary internet while preserving 127.0.0.1:${SSH_PORT} mgmt
NEXVIA_VM_RESTRICT_EGRESS="${NEXVIA_VM_RESTRICT_EGRESS:-1}"

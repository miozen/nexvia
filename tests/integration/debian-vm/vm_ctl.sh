#!/usr/bin/env bash
# FIX-00: Isolated per-instance Debian 13 KVM DUT lifecycle & snapshot controller (D104 / D105).
# Network isolation guarantees:
#   - DEFAULT NEXVIA_VM_RESTRICT_EGRESS=1 runs outer QEMU container with `--network none` (kernel-enforced
#     ZERO egress to host production LAN or internet, ZERO published host ports!). Management SSH runs
#     exclusively inside the container's isolated loopback (127.0.0.1:22222) via `docker exec`.
#   - Set NEXVIA_VM_RESTRICT_EGRESS=0 ONLY during explicit one-time APT package provisioning.
#   - NIC 1..3 (ens4..ens6): Per-instance isolated localaddr=127.0.0.1 QEMU socket mcast buses.
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=common.sh
source "$DIR/common.sh"

_ssh_exec() {
  docker exec -i "$CTR_NAME" ssh -i /keys/id_ed25519 -p 22222 \
    -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
    -o ConnectTimeout=5 -o BatchMode=yes \
    nexvia-test@127.0.0.1 "$@"
}

cmd="${1:-help}"
shift || true

case "$cmd" in
  start)
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      echo "[vm_ctl] Instance '${NEXVIA_VM_INSTANCE}' ($CTR_NAME) is already running"
      exit 0
    fi
    if docker ps -a --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      docker rm -f "$CTR_NAME" >/dev/null
    fi
    if [[ ! -f "$WORK_DIR/dut.qcow2" || ! -f "$WORK_DIR/seed.iso" || ! -f "$KEYS_DIR/id_ed25519" ]]; then
      echo "ERROR: instance '${NEXVIA_VM_INSTANCE}' not initialized; run init_vm.sh first" >&2
      exit 1
    fi
    NET_ARGS=(--network none)
    EGRESS_MODE="isolated(--network=none,zero-egress)"
    if [[ "$NEXVIA_VM_RESTRICT_EGRESS" == "0" ]]; then
      NET_ARGS=()
      EGRESS_MODE="apt-provisioning(temp-egress)"
    fi
    echo "[vm_ctl] Starting instance '${NEXVIA_VM_INSTANCE}' (ctr=${CTR_NAME}, RAM=${VM_RAM}M, CPUs=${VM_CPUS}, egress=${EGRESS_MODE})..."
    docker run -d --name "$CTR_NAME" \
      "${NET_ARGS[@]}" \
      --device /dev/kvm \
      -v "$NEXVIA_VM_CACHE_DIR:/cache:ro" \
      -v "$WORK_DIR:/vm" \
      -v "$KEYS_DIR:/keys:ro" \
      "$NEXVIA_QEMU_IMAGE" \
      qemu-system-x86_64 \
        -enable-kvm -cpu host -smp "$VM_CPUS" -m "$VM_RAM" \
        -nographic -serial "file:/vm/serial.log" \
        -drive "file=/vm/dut.qcow2,if=virtio,format=qcow2" \
        -drive "file=/vm/seed.iso,if=virtio,media=cdrom,readonly=on" \
        -netdev "user,id=mgmt0,net=10.200.0.0/24,hostfwd=tcp:127.0.0.1:22222-:22" -device "virtio-net-pci,netdev=mgmt0,mac=${MAC_MGMT}" \
        -netdev "socket,id=wan1,mcast=230.0.0.1:${WAN1_MCAST_PORT},localaddr=127.0.0.1" -device "virtio-net-pci,netdev=wan1,mac=${MAC_WAN1}" \
        -netdev "socket,id=wan2,mcast=230.0.0.1:${WAN2_MCAST_PORT},localaddr=127.0.0.1" -device "virtio-net-pci,netdev=wan2,mac=${MAC_WAN2}" \
        -netdev "socket,id=lan1,mcast=230.0.0.1:${LAN1_MCAST_PORT},localaddr=127.0.0.1" -device "virtio-net-pci,netdev=lan1,mac=${MAC_LAN1}" >/dev/null

    echo "[vm_ctl] Waiting for isolated loopback SSH inside $CTR_NAME..."
    for i in $(seq 1 60); do
      if _ssh_exec "true" >/dev/null 2>&1; then
        HOST_UTC="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
        _ssh_exec "sudo date -u -s '${HOST_UTC}' >/dev/null" >/dev/null 2>&1 || true
        echo "[vm_ctl] Instance '${NEXVIA_VM_INSTANCE}' SSH ready after ${i}s (UTC=${HOST_UTC})"
        exit 0
      fi
      sleep 1
    done
    echo "ERROR: VM SSH did not become ready within 60s. Serial tail:" >&2
    tail -n 30 "$WORK_DIR/serial.log" >&2 || true
    docker rm -f "$CTR_NAME" >/dev/null 2>&1 || true
    exit 1
    ;;

  stop)
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      _ssh_exec "sudo poweroff" >/dev/null 2>&1 || true
      for _ in $(seq 1 15); do
        if ! docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
          break
        fi
        sleep 1
      done
    fi
    if docker ps -a --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      docker rm -f "$CTR_NAME" >/dev/null
    fi
    if docker ps -a --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      echo "ERROR: failed to remove VM container $CTR_NAME" >&2
      exit 1
    fi
    echo "[vm_ctl] Instance '${NEXVIA_VM_INSTANCE}' stopped & container removed"
    ;;

  status)
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      echo "RUNNING (instance=${NEXVIA_VM_INSTANCE}, ctr=${CTR_NAME}, macs=${MAC_MGMT},${MAC_WAN1},${MAC_WAN2},${MAC_LAN1})"
    else
      echo "STOPPED (instance=${NEXVIA_VM_INSTANCE}, ctr=${CTR_NAME}, dir=${INST_DIR})"
    fi
    ;;

  ssh)
    _ssh_exec "$@"
    ;;

  copy-in)
    src="${1:-}"
    dst="${2:-}"
    if [[ -z "$src" || ! -f "$src" || -z "$dst" ]]; then
      echo "ERROR: usage: vm_ctl.sh copy-in <host-file> <guest-path>" >&2
      exit 1
    fi
    docker cp "$src" "${CTR_NAME}:/tmp/nexvia-copy-in.tmp"
    docker exec "$CTR_NAME" scp -i /keys/id_ed25519 -P 22222 \
      -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
      /tmp/nexvia-copy-in.tmp "nexvia-test@127.0.0.1:${dst}" >/dev/null
    docker exec "$CTR_NAME" rm -f /tmp/nexvia-copy-in.tmp
    ;;

  snapshot)
    name="${1:-snap1}"
    if docker ps -a --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      echo "ERROR: instance '${NEXVIA_VM_INSTANCE}' container ($CTR_NAME) still exists; stop it before offline snapshot" >&2
      exit 1
    fi
    if [[ ! -f "$WORK_DIR/dut.qcow2" ]]; then
      echo "ERROR: overlay disk $WORK_DIR/dut.qcow2 missing" >&2
      exit 1
    fi
    cp -a "$WORK_DIR/dut.qcow2" "$WORK_DIR/snap-${name}.qcow2"
    echo "[vm_ctl] Saved consistent offline CoW snapshot for '${NEXVIA_VM_INSTANCE}': snap-${name}.qcow2"
    ;;

  restore)
    name="${1:-snap1}"
    "$0" stop
    if [[ ! -f "$WORK_DIR/snap-${name}.qcow2" ]]; then
      echo "ERROR: snapshot snap-${name}.qcow2 not found in $WORK_DIR" >&2
      exit 1
    fi
    cp -a "$WORK_DIR/snap-${name}.qcow2" "$WORK_DIR/dut.qcow2"
    echo "[vm_ctl] Restored CoW snapshot for '${NEXVIA_VM_INSTANCE}': snap-${name}.qcow2"
    ;;

  install-deb)
    deb="${1:-}"
    if [[ -z "$deb" || ! -f "$deb" ]]; then
      echo "ERROR: usage: vm_ctl.sh install-deb /path/to/pkg.deb" >&2
      exit 1
    fi
    "$0" copy-in "$deb" /tmp/pkg.deb
    _ssh_exec "sudo dpkg -i /tmp/pkg.deb && rm -f /tmp/pkg.deb"
    ;;

  collect-evidence)
    out="${1:-${INST_DIR}/evidence-$(date -u +%Y%m%dT%H%M%SZ)}"
    mkdir -p "$out"
    {
      echo "Instance=${NEXVIA_VM_INSTANCE}"
      echo "Container=${CTR_NAME}"
      echo "ExpectedMACs=${MAC_MGMT},${MAC_WAN1},${MAC_WAN2},${MAC_LAN1}"
      echo "BaseImageSHA512=${NEXVIA_DEBIAN13_IMG_SHA512}"
    } > "$out/instance-meta.txt"
    _ssh_exec "cat /etc/debian_version; uname -a; ip -br link; ip -br addr; systemctl --failed --no-pager; df -h /" > "$out/vm-summary.txt" 2>&1 || true
    cp -a "$WORK_DIR/serial.log" "$out/serial.log" 2>/dev/null || true
    echo "[vm_ctl] Evidence collected at $out"
    ;;

  clean)
    "$0" stop
    rm -rf "$INST_DIR"
    echo "[vm_ctl] Cleaned instance '${NEXVIA_VM_INSTANCE}' directory ($INST_DIR); shared read-only cache preserved"
    ;;

  *)
    echo "Usage: NEXVIA_VM_INSTANCE=<name> $0 {start|stop|status|ssh [cmd]|copy-in <src> <dst>|snapshot <name>|restore <name>|install-deb <deb>|collect-evidence [dir]|clean}"
    exit 1
    ;;
esac

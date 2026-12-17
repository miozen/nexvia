#!/usr/bin/env bash
# FIX-00: Isolated Debian 13 KVM DUT lifecycle & snapshot controller
# Network isolation:
#   - NIC 0 (ens3): QEMU user-mode mgmt NAT with SSH bound strictly to 127.0.0.1:${SSH_PORT}
#   - NIC 1 (ens4): Isolated WAN1 virtual link (QEMU socket mcast 230.0.0.1:12341, zero host LAN exposure)
#   - NIC 2 (ens5): Isolated WAN2 virtual link (QEMU socket mcast 230.0.0.1:12342, zero host LAN exposure)
#   - NIC 3 (ens6): Isolated LAN  virtual link (QEMU socket mcast 230.0.0.1:12343, zero host LAN exposure)
set -euo pipefail

TESTBED_DIR="${NEXVIA_TESTBED_DIR:-/tmp/nexvia-testbed}"
WORK_DIR="$TESTBED_DIR/vm"
KEYS_DIR="$TESTBED_DIR/keys"
CTR_NAME="${NEXVIA_VM_CTR:-nexvia-fix00-dut}"
SSH_PORT="${NEXVIA_VM_SSH_PORT:-22222}"
VM_RAM="${NEXVIA_VM_RAM:-2048}"
VM_CPUS="${NEXVIA_VM_CPUS:-2}"

ssh_opts=(-i "$KEYS_DIR/id_ed25519" -p "$SSH_PORT" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 -o BatchMode=yes)

cmd="${1:-help}"
shift || true

case "$cmd" in
  start)
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      echo "[vm_ctl] VM container $CTR_NAME is already running"
      exit 0
    fi
    docker rm -f "$CTR_NAME" >/dev/null 2>&1 || true
    if [[ ! -f "$WORK_DIR/dut.qcow2" || ! -f "$WORK_DIR/seed.iso" ]]; then
      echo "ERROR: run init_vm.sh first" >&2
      exit 1
    fi
    echo "[vm_ctl] Starting isolated Debian 13 KVM VM ($CTR_NAME, RAM=${VM_RAM}M, CPUs=${VM_CPUS}, SSH=127.0.0.1:${SSH_PORT})..."
    docker run -d --name "$CTR_NAME" \
      --device /dev/kvm \
      -p "127.0.0.1:${SSH_PORT}:22222" \
      -v "$TESTBED_DIR:/tb" \
      nexvia-iso-qemu:trixie \
      qemu-system-x86_64 \
        -enable-kvm -cpu host -smp "$VM_CPUS" -m "$VM_RAM" \
        -nographic -serial "file:/tb/vm/serial.log" \
        -drive "file=/tb/vm/dut.qcow2,if=virtio,format=qcow2" \
        -drive "file=/tb/vm/seed.iso,if=virtio,media=cdrom,readonly=on" \
        -netdev "user,id=mgmt0,hostfwd=tcp:0.0.0.0:22222-:22" -device "virtio-net-pci,netdev=mgmt0,mac=52:54:00:10:00:01" \
        -netdev "socket,id=wan1,mcast=230.0.0.1:12341,localaddr=127.0.0.1" -device "virtio-net-pci,netdev=wan1,mac=52:54:00:10:00:02" \
        -netdev "socket,id=wan2,mcast=230.0.0.1:12342,localaddr=127.0.0.1" -device "virtio-net-pci,netdev=wan2,mac=52:54:00:10:00:03" \
        -netdev "socket,id=lan1,mcast=230.0.0.1:12343,localaddr=127.0.0.1" -device "virtio-net-pci,netdev=lan1,mac=52:54:00:10:00:04" >/dev/null

    echo "[vm_ctl] Waiting for SSH on 127.0.0.1:${SSH_PORT}..."
    for i in $(seq 1 60); do
      if ssh "${ssh_opts[@]}" nexvia-test@127.0.0.1 "true" >/dev/null 2>&1; then
        # Sync guest clock to host UTC so Debian APT TLS & OpenPGP sqv signatures verify cleanly
        HOST_UTC="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
        ssh "${ssh_opts[@]}" nexvia-test@127.0.0.1 "sudo date -u -s '${HOST_UTC}' >/dev/null" >/dev/null 2>&1 || true
        echo "[vm_ctl] VM SSH ready after ${i}s (UTC=${HOST_UTC})"
        exit 0
      fi
      sleep 1
    done
    echo "ERROR: VM SSH did not become ready within 60s. Serial tail:" >&2
    tail -n 30 "$WORK_DIR/serial.log" >&2 || true
    exit 1
    ;;

  stop)
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      ssh "${ssh_opts[@]}" nexvia-test@127.0.0.1 "sudo poweroff" >/dev/null 2>&1 || true
      for _ in $(seq 1 15); do
        if ! docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
          break
        fi
        sleep 1
      done
    fi
    docker rm -f "$CTR_NAME" >/dev/null 2>&1 || true
    echo "[vm_ctl] VM stopped"
    ;;

  status)
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      echo "RUNNING ($CTR_NAME, ssh=127.0.0.1:${SSH_PORT})"
    else
      echo "STOPPED ($CTR_NAME)"
    fi
    ;;

  ssh)
    exec ssh "${ssh_opts[@]}" nexvia-test@127.0.0.1 "$@"
    ;;

  snapshot)
    name="${1:-snap1}"
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      echo "ERROR: stop VM before offline qcow2 snapshot to guarantee filesystem consistency" >&2
      exit 1
    fi
    cp -a "$WORK_DIR/dut.qcow2" "$WORK_DIR/snap-${name}.qcow2"
    echo "[vm_ctl] Saved consistent offline CoW snapshot: snap-${name}.qcow2"
    ;;

  restore)
    name="${1:-snap1}"
    if docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
      "$0" stop
    fi
    if [[ ! -f "$WORK_DIR/snap-${name}.qcow2" ]]; then
      echo "ERROR: snapshot snap-${name}.qcow2 not found" >&2
      exit 1
    fi
    cp -a "$WORK_DIR/snap-${name}.qcow2" "$WORK_DIR/dut.qcow2"
    echo "[vm_ctl] Restored CoW snapshot: snap-${name}.qcow2"
    ;;

  install-deb)
    deb="${1:-}"
    if [[ -z "$deb" || ! -f "$deb" ]]; then
      echo "ERROR: usage: vm_ctl.sh install-deb /path/to/pkg.deb" >&2
      exit 1
    fi
    scp -i "$KEYS_DIR/id_ed25519" -P "$SSH_PORT" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null "$deb" nexvia-test@127.0.0.1:/tmp/pkg.deb
    ssh "${ssh_opts[@]}" nexvia-test@127.0.0.1 "sudo dpkg -i /tmp/pkg.deb && rm -f /tmp/pkg.deb"
    ;;

  collect-evidence)
    out="${1:-$TESTBED_DIR/evidence-$(date -u +%Y%m%dT%H%M%SZ)}"
    mkdir -p "$out"
    ssh "${ssh_opts[@]}" nexvia-test@127.0.0.1 "cat /etc/debian_version; uname -a; ip -br link; ip -br addr; systemctl --failed --no-pager; df -h /" > "$out/vm-summary.txt" 2>&1 || true
    cp -a "$WORK_DIR/serial.log" "$out/serial.log" 2>/dev/null || true
    echo "[vm_ctl] Evidence collected at $out"
    ;;

  clean)
    "$0" stop
    rm -rf "$WORK_DIR"
    echo "[vm_ctl] Cleaned VM overlays (kept cached base image in $TESTBED_DIR/cache)"
    ;;

  *)
    echo "Usage: $0 {start|stop|status|ssh [cmd]|snapshot <name>|restore <name>|install-deb <deb>|collect-evidence [dir]|clean}"
    exit 1
    ;;
esac

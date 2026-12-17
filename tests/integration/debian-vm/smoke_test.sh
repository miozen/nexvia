#!/usr/bin/env bash
# FIX-00: Full isolated per-instance Debian 13 KVM integration environment smoke test (D104 / D105).
# Enforces failure cleanup trap, explicit 4-MAC topology check, egress isolation (restrict=on)
# negative verification, real systemd PID 1, TUN, dual-stack netns/veth, real dockerd, and CoW rollback.
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export NEXVIA_VM_INSTANCE="${NEXVIA_VM_INSTANCE:-smoke-$$}"
# shellcheck source=common.sh
source "$DIR/common.sh"

cleanup() {
  local rc=$?
  echo "[smoke_test] Cleanup trap triggered for instance '${NEXVIA_VM_INSTANCE}' (exit=${rc})..."
  NEXVIA_VM_INSTANCE="$NEXVIA_VM_INSTANCE" bash "$DIR/vm_ctl.sh" stop >/dev/null 2>&1 || true
  if [[ "${NEXVIA_SMOKE_KEEP_INSTANCE:-0}" != "1" ]]; then
    NEXVIA_VM_INSTANCE="$NEXVIA_VM_INSTANCE" bash "$DIR/vm_ctl.sh" clean >/dev/null 2>&1 || true
  fi
  exit "$rc"
}
trap cleanup ERR EXIT

echo "=== [1/8] Host / Container / Base-Image Capability Probe ==="
bash "$DIR/check_env.sh"

echo "=== [2/8] Initialize fresh isolated instance '${NEXVIA_VM_INSTANCE}' ==="
bash "$DIR/vm_ctl.sh" stop >/dev/null 2>&1 || true
bash "$DIR/init_vm.sh"

echo "=== [3/8] Provision Debian packages (temporary APT egress) ==="
NEXVIA_VM_RESTRICT_EGRESS=0 bash "$DIR/vm_ctl.sh" start
bash "$DIR/vm_ctl.sh" ssh "
set -euo pipefail
sudo DEBIAN_FRONTEND=noninteractive apt-get update -qq
sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends docker.io docker-cli nftables dnsmasq-base iproute2 curl </dev/null >/tmp/apt-install.log 2>&1
sudo systemctl enable --now docker.service
"
bash "$DIR/vm_ctl.sh" stop
bash "$DIR/vm_ctl.sh" snapshot smoke-base

echo "=== [4/8] Boot under STRICT EGRESS ISOLATION (--network=none) & verify systemd + 4 expected MACs ==="
NEXVIA_VM_RESTRICT_EGRESS=1 bash "$DIR/vm_ctl.sh" start
bash "$DIR/vm_ctl.sh" ssh "
set -euo pipefail
echo 'DebianVersion:' \$(cat /etc/debian_version)
echo 'Kernel:' \$(uname -r)
echo 'PID1:' \$(ps -p 1 -o comm=)
test \"\$(ps -p 1 -o comm=)\" = 'systemd'
systemctl is-system-running --wait || systemctl is-system-running | grep -Eq 'running|degraded'

ip -br link
for mac in '${MAC_MGMT}' '${MAC_WAN1}' '${MAC_WAN2}' '${MAC_LAN1}'; do
  ip -o link show | grep -qi \"\$mac\" || { echo \"MISSING expected MAC: \$mac\" >&2; exit 1; }
done
echo 'FOUR_MAC_TOPOLOGY_CHECK: PASS (${MAC_MGMT},${MAC_WAN1},${MAC_WAN2},${MAC_LAN1})'
"

echo "=== [5/8] Verify EGRESS ISOLATION (synthetic host-LAN & external targets MUST be blocked) ==="
bash "$DIR/vm_ctl.sh" ssh "
set -euo pipefail
if curl -sS --max-time 3 http://1.1.1.1 >/dev/null 2>&1; then
  echo 'EGRESS_ISOLATION_VIOLATION: guest reached external 1.1.1.1 under restrict=on' >&2
  exit 1
fi
if curl -sS --max-time 3 http://192.168.1.1 >/dev/null 2>&1; then
  echo 'EGRESS_ISOLATION_VIOLATION: guest reached RFC1918 192.168.1.1 under restrict=on' >&2
  exit 1
fi
echo 'EGRESS_ISOLATION_CHECK: PASS (external & RFC1918 egress denied under --network=none)'
"

echo "=== [6/8] Verify TUN + dual-stack netns/veth + real dockerd under strict isolation ==="
bash "$DIR/vm_ctl.sh" ssh "
set -euo pipefail
test -c /dev/net/tun
sudo ip tuntap add dev px_smoke0 mode tun
sudo ip link set px_smoke0 up
ip link show dev px_smoke0 >/dev/null
sudo ip tuntap del dev px_smoke0 mode tun
echo 'TUN_CHECK: PASS'

sudo ip netns add ns_smoke_a
sudo ip netns add ns_smoke_b
sudo ip link add veth_sa type veth peer name veth_sb
sudo ip link set veth_sa netns ns_smoke_a
sudo ip link set veth_sb netns ns_smoke_b
sudo ip -n ns_smoke_a addr add 198.18.10.1/24 dev veth_sa
sudo ip -n ns_smoke_b addr add 198.18.10.2/24 dev veth_sb
sudo ip -n ns_smoke_a addr add fd00:18:10::1/64 dev veth_sa
sudo ip -n ns_smoke_b addr add fd00:18:10::2/64 dev veth_sb
sudo ip -n ns_smoke_a link set lo up
sudo ip -n ns_smoke_b link set lo up
sudo ip -n ns_smoke_a link set veth_sa up
sudo ip -n ns_smoke_b link set veth_sb up
sleep 1
sudo ip netns exec ns_smoke_a ping -c 2 -W 2 198.18.10.2 >/dev/null
sudo ip netns exec ns_smoke_a ping -6 -c 2 -W 2 fd00:18:10::2 >/dev/null
sudo ip netns del ns_smoke_a
sudo ip netns del ns_smoke_b
echo 'NETNS_VETH_DUALSTACK_CHECK: PASS'

sudo docker info --format 'DockerServerVersion={{.ServerVersion}} StorageDriver={{.Driver}}'
echo 'REAL_DOCKERD_CHECK: PASS'
"

echo "=== [7/8] Verify CoW snapshot & clean rollback under strict isolation ==="
bash "$DIR/vm_ctl.sh" ssh "sudo touch /etc/nexvia-smoke-dirty-marker && test -f /etc/nexvia-smoke-dirty-marker"
bash "$DIR/vm_ctl.sh" restore smoke-base
NEXVIA_VM_RESTRICT_EGRESS=1 bash "$DIR/vm_ctl.sh" start
bash "$DIR/vm_ctl.sh" ssh "test ! -f /etc/nexvia-smoke-dirty-marker && echo 'SNAPSHOT_ROLLBACK_CHECK: PASS'"

echo "=== [8/8] Collect isolated evidence ==="
EVID_OUT="${NEXVIA_EVIDENCE_DIR:-/tmp/nexvia-vm-evidence-${NEXVIA_VM_INSTANCE}}"
bash "$DIR/vm_ctl.sh" collect-evidence "$EVID_OUT"

echo "FIX00_DEBIAN13_VM_SMOKE: PASS (instance=${NEXVIA_VM_INSTANCE}, evidence=${EVID_OUT})"

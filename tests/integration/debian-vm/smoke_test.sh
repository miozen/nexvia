#!/usr/bin/env bash
# FIX-00 §6.4: Real isolated Debian 13 KVM integration environment smoke test
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=== [1/7] Host capability probe ==="
bash "$DIR/check_env.sh"

echo "=== [2/7] Initialize fresh Debian 13 KVM CoW overlay & NoCloud seed ==="
bash "$DIR/vm_ctl.sh" stop >/dev/null 2>&1 || true
bash "$DIR/init_vm.sh"

echo "=== [3/7] Boot isolated Debian 13 KVM VM & verify SSH + real systemd PID 1 ==="
bash "$DIR/vm_ctl.sh" start
bash "$DIR/vm_ctl.sh" ssh "
set -euo pipefail
echo 'DebianVersion:' \$(cat /etc/debian_version)
echo 'Kernel:' \$(uname -r)
echo 'PID1:' \$(ps -p 1 -o comm=)
test \"\$(ps -p 1 -o comm=)\" = 'systemd'
systemctl is-system-running --wait || systemctl is-system-running | grep -Eq 'running|degraded'
"

echo "=== [4/7] Verify 4 isolated virtio NICs + TUN + netns/veth IPv4/IPv6 ==="
bash "$DIR/vm_ctl.sh" ssh "
set -euo pipefail
ip -br link
NIC_COUNT=\$(ip -o link show | awk -F': ' '\$2 != \"lo\" {c++} END {print c+0}')
echo \"VirtioNICCount: \$NIC_COUNT\"
test \"\$NIC_COUNT\" -ge 4

# TUN capability
test -c /dev/net/tun
sudo ip tuntap add dev px_smoke0 mode tun
sudo ip link set px_smoke0 up
ip link show dev px_smoke0 >/dev/null
sudo ip tuntap del dev px_smoke0 mode tun
echo 'TUN_CHECK: PASS'

# Isolated netns + veth IPv4 & IPv6 connectivity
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
"

echo "=== [5/7] Verify real dockerd capability inside Debian 13 KVM VM ==="
bash "$DIR/vm_ctl.sh" ssh "
set -euo pipefail
sudo DEBIAN_FRONTEND=noninteractive apt-get update -qq
sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends docker.io docker-cli nftables dnsmasq-base iproute2 </dev/null >/tmp/apt-install.log 2>&1
sudo systemctl enable --now docker.service
sudo docker info --format 'DockerServerVersion={{.ServerVersion}} StorageDriver={{.Driver}}'
echo 'REAL_DOCKERD_CHECK: PASS'
"

echo "=== [6/7] Verify CoW snapshot & clean rollback ==="
bash "$DIR/vm_ctl.sh" stop
bash "$DIR/vm_ctl.sh" snapshot smoke-base
bash "$DIR/vm_ctl.sh" start
bash "$DIR/vm_ctl.sh" ssh "sudo touch /etc/nexvia-smoke-dirty-marker && test -f /etc/nexvia-smoke-dirty-marker"
bash "$DIR/vm_ctl.sh" restore smoke-base
bash "$DIR/vm_ctl.sh" start
bash "$DIR/vm_ctl.sh" ssh "test ! -f /etc/nexvia-smoke-dirty-marker && echo 'SNAPSHOT_ROLLBACK_CHECK: PASS'"

echo "=== [7/7] Collect evidence & shut down VM cleanly ==="
bash "$DIR/vm_ctl.sh" collect-evidence
bash "$DIR/vm_ctl.sh" stop

echo "FIX00_DEBIAN13_VM_SMOKE: PASS"

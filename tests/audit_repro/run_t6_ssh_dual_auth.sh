#!/usr/bin/env bash
# Reconstructed Codex Re-Audit Experiment T6 (AUD-FIELD-002 dual-auth sub-item):
# Runs real ops.ApplyMaintSSH(..., true) against real Debian OpenSSH inside an isolated
# Debian 13 KVM VM (via tests/integration/debian-vm/vm_ctl.sh), verifying authorized_keys 0600,
# sshd -t, and BOTH pubkey-only & password-only SSH logins.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
VM_CTL="$ROOT_DIR/tests/integration/debian-vm/vm_ctl.sh"

echo "[T6] Compiling standalone Go helper invoking real ops.ApplyMaintSSH..."
TMP_BIN="$(mktemp -d)"
trap 'rm -rf "$TMP_BIN"' EXIT

docker run --rm --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e GOMODCACHE=/go/pkg/mod \
  -v /tmp/nexvia-gocache:/tmp/gocache \
  -v /home/miozen/go/pkg/mod:/go/pkg/mod \
  -v "$ROOT_DIR:/work:ro" \
  -v "$TMP_BIN:/helper" \
  -w /work \
  golang:1.26-bookworm bash -c 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags audit_repro -o /helper/t6helper ./tests/audit_repro/t6helper'

echo "[T6] Executing real OpenSSH dual-auth test inside isolated Debian 13 KVM VM..."
KEYS_DIR="${NEXVIA_TESTBED_DIR:-/tmp/nexvia-testbed}/keys"
SSH_PORT="${NEXVIA_VM_SSH_PORT:-22222}"
scp -i "$KEYS_DIR/id_ed25519" -P "$SSH_PORT" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
  "$TMP_BIN/t6helper" nexvia-test@127.0.0.1:/tmp/t6helper

bash "$VM_CTL" ssh '
set -euo pipefail
if ! command -v sshpass >/dev/null 2>&1; then
  sudo DEBIAN_FRONTEND=noninteractive apt-get update -qq
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends sshpass openssh-server </dev/null >/dev/null
fi
rm -rf /tmp/t6key /tmp/t6key.pub /tmp/t6-state.json
ssh-keygen -t ed25519 -N "" -C "t6-repro" -f /tmp/t6key >/dev/null
PUB="$(cat /tmp/t6key.pub)"
PASS="T6ReproPass#2026!"
sudo /tmp/t6helper /tmp/t6-state.json nexvia-maint "$PUB" "$PASS"

# Verify authorized_keys permission 0600
MODE="$(sudo stat -c "%a" /home/nexvia-maint/.ssh/authorized_keys)"
echo "authorized_keys mode: $MODE"
test "$MODE" = "600"

# Verify sshd -t and start isolated sshd on 127.0.0.1:2222
sudo /usr/sbin/sshd -t
sudo /usr/sbin/sshd -f /etc/ssh/sshd_config -o ListenAddress=127.0.0.1 -p 2222 -o PidFile=/tmp/t6-sshd.pid
trap "sudo kill \$(cat /tmp/t6-sshd.pid) 2>/dev/null || true" EXIT
sleep 1

# 1. Pubkey-only login
U_PUB="$(ssh -i /tmp/t6key -p 2222 -o BatchMode=yes -o PasswordAuthentication=no -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null nexvia-maint@127.0.0.1 id -un)"
echo "Pubkey login user: $U_PUB"
test "$U_PUB" = "nexvia-maint"

# 2. Password-only login
U_PWD="$(sshpass -p "$PASS" ssh -p 2222 -o PubkeyAuthentication=no -o PreferredAuthentications=password -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null nexvia-maint@127.0.0.1 id -un)"
echo "Password login user: $U_PWD"
test "$U_PWD" = "nexvia-maint"

echo "T6_OPENSSH_DUAL_AUTH_SUBITEM: PASS"
'

#!/usr/bin/env bash
# Reconstructed Codex Re-Audit Experiment T6 (AUD-FIELD-002):
# Portable, configurable Go cache & VM instance; distinguishes prerequisite errors (exit 2)
# from real OpenSSH auth outcomes across BOTH:
#   - Condition A (Debian Cloud default with 50-cloud-init.conf present)
#   - Condition B (Clean Debian sshd_config including only 90-nexvia-maint.conf)
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
VM_DIR="$ROOT_DIR/tests/integration/debian-vm"
export NEXVIA_VM_INSTANCE="${NEXVIA_VM_INSTANCE:-default}"
# shellcheck source=../integration/debian-vm/common.sh
source "$VM_DIR/common.sh"

GO_IMAGE="${NEXVIA_GO_IMAGE:-golang:1.26-bookworm}"
GO_MOD_CACHE="${NEXVIA_GO_MOD_CACHE:-${GOPATH:-${HOME}/go}/pkg/mod}"
GO_BUILD_CACHE="${NEXVIA_GO_BUILD_CACHE:-${XDG_CACHE_HOME:-${HOME}/.cache}/nexvia-gocache}"
mkdir -p "$GO_BUILD_CACHE"

if ! docker ps --format '{{.Names}}' | grep -qx "$CTR_NAME"; then
  echo "PREREQ_ERROR: VM instance '${NEXVIA_VM_INSTANCE}' ($CTR_NAME) is not running. Start it with: NEXVIA_VM_INSTANCE=${NEXVIA_VM_INSTANCE} bash tests/integration/debian-vm/vm_ctl.sh start" >&2
  exit 2
fi

TMP_BIN="$(mktemp -d)"
trap 'rm -rf "$TMP_BIN"' EXIT

echo "[T6] Building t6helper (image=${GO_IMAGE}, modcache=${GO_MOD_CACHE})..."
DOCKER_MOUNTS=(-v "$ROOT_DIR:/work:ro" -v "$TMP_BIN:/helper" -v "$GO_BUILD_CACHE:/tmp/gocache")
if [[ -d "$GO_MOD_CACHE" ]]; then
  DOCKER_MOUNTS+=(-v "$GO_MOD_CACHE:/go/pkg/mod:ro")
fi

if ! docker run --rm --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e GOMODCACHE=/go/pkg/mod \
  "${DOCKER_MOUNTS[@]}" -w /work "$GO_IMAGE" \
  bash -c 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags audit_repro -o /helper/t6helper ./tests/audit_repro/t6helper'; then
  echo "PREREQ_ERROR: failed to build t6helper" >&2
  exit 2
fi

echo "[T6] Copying t6helper to isolated VM instance '${NEXVIA_VM_INSTANCE}' via vm_ctl.sh copy-in..."
if ! bash "$VM_DIR/vm_ctl.sh" copy-in "$TMP_BIN/t6helper" /tmp/t6helper; then
  echo "PREREQ_ERROR: failed to copy t6helper to VM" >&2
  exit 2
fi

bash "$VM_DIR/vm_ctl.sh" ssh '
set -euo pipefail
if ! command -v sshpass >/dev/null 2>&1 || ! command -v sshd >/dev/null 2>&1; then
  echo "PREREQ_ERROR: sshpass or openssh-server missing inside VM (install before running T6)" >&2
  exit 2
fi

rm -rf /tmp/t6key /tmp/t6key.pub /tmp/t6-state.json /tmp/t6-clean-sshd.conf
ssh-keygen -t ed25519 -N "" -C "t6-repro" -f /tmp/t6key >/dev/null
PUB="$(cat /tmp/t6key.pub)"
PASS="T6ReproPass#2026!"

# Run full disable-save -> enable-dual-auth sequence via real ops.ApplyMaintSSH
sudo /tmp/t6helper /tmp/t6-state.json nexvia-maint "$PUB" "$PASS"

MODE="$(sudo stat -c "%a" /home/nexvia-maint/.ssh/authorized_keys)"
echo "authorized_keys mode: $MODE"
test "$MODE" = "600"
sudo /usr/sbin/sshd -t

# --- Condition B: Clean Debian sshd_config including ONLY 90-nexvia-maint.conf ---
cat > /tmp/t6-clean-sshd.conf <<EOF
Include /etc/ssh/sshd_config.d/90-nexvia-maint.conf
UsePAM yes
EOF
sudo /usr/sbin/sshd -f /tmp/t6-clean-sshd.conf -o ListenAddress=127.0.0.1 -p 2223 -o PidFile=/tmp/t6-sshd-clean.pid
trap "sudo kill \$(cat /tmp/t6-sshd-clean.pid 2>/dev/null || true) \$(cat /tmp/t6-sshd-cloud.pid 2>/dev/null || true) 2>/dev/null || true" EXIT
sleep 1

U_CLEAN_PUB="$(ssh -i /tmp/t6key -p 2223 -o BatchMode=yes -o PasswordAuthentication=no -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null nexvia-maint@127.0.0.1 id -un)"
U_CLEAN_PWD="$(sshpass -p "$PASS" ssh -p 2223 -o PubkeyAuthentication=no -o PreferredAuthentications=password -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null nexvia-maint@127.0.0.1 id -un)"
test "$U_CLEAN_PUB" = "nexvia-maint" && test "$U_CLEAN_PWD" = "nexvia-maint"
echo "T6_CONDITION_B_CLEAN_DEBIAN_DUAL_AUTH: PASS (pubkey=$U_CLEAN_PUB, password=$U_CLEAN_PWD)"

# --- Condition A: Debian Cloud default /etc/ssh/sshd_config (with 50-cloud-init.conf preceding 90-nexvia-maint.conf) ---
sudo /usr/sbin/sshd -f /etc/ssh/sshd_config -o ListenAddress=127.0.0.1 -p 2222 -o PidFile=/tmp/t6-sshd-cloud.pid
sleep 1

U_CLOUD_PUB="$(ssh -i /tmp/t6key -p 2222 -o BatchMode=yes -o PasswordAuthentication=no -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null nexvia-maint@127.0.0.1 id -un)"
test "$U_CLOUD_PUB" = "nexvia-maint"
set +e
U_CLOUD_PWD="$(sshpass -p "$PASS" ssh -p 2222 -o PubkeyAuthentication=no -o PreferredAuthentications=password -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null nexvia-maint@127.0.0.1 id -un 2>&1)"
RC_CLOUD_PWD=$?
set -e
echo "T6_CONDITION_A_CLOUD_DEFAULT: pubkey=PASS(${U_CLOUD_PUB}) password_rc=${RC_CLOUD_PWD} output=${U_CLOUD_PWD}"
if [[ "$RC_CLOUD_PWD" -ne 0 ]]; then
  echo "T6_CLOUD_DROPIN_PRECEDENCE_FINDING: 90-nexvia-maint.conf overridden by earlier 50-cloud-init.conf (FIX-02 input)"
fi
'

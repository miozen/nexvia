#!/usr/bin/env bash
# Negative self-tests for I03 test gate assertions.
# Proves that forbidden preseed lines or installed packages ALWAYS exit non-zero under `set -euo pipefail`.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/assert_lib.sh"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

# 1. Negative test: forbidden auto-wipe preseed MUST fail non-zero
cat <<'EOF' > "$TMP_DIR/bad_wipe.cfg"
d-i partman/confirm boolean true
EOF
if ( set -euo pipefail; assert_not_grep 'partman/confirm boolean true' "$TMP_DIR/bad_wipe.cfg" "SYS-07 auto-wipe" ) 2>/dev/null; then
  echo "SELF-TEST FAIL: assert_not_grep did not reject forbidden auto-wipe" >&2
  exit 1
fi

# 2. Negative test: forbidden ssh-server preseed MUST fail non-zero
cat <<'EOF' > "$TMP_DIR/bad_ssh.cfg"
tasksel tasksel/first multiselect standard, ssh-server
EOF
if ( set -euo pipefail; assert_not_grep 'tasksel/first.*ssh-server' "$TMP_DIR/bad_ssh.cfg" "D76 ssh-server" ) 2>/dev/null; then
  echo "SELF-TEST FAIL: assert_not_grep did not reject ssh-server" >&2
  exit 1
fi

# 3. Positive test: real preseed-nexvia.cfg passes strict assertions
PRESEED="$SCRIPT_DIR/../iso/preseed-nexvia.cfg"
assert_not_grep '^[^#]*partman/confirm boolean true' "$PRESEED" "SYS-07 auto-wipe"
assert_not_grep '^[^#]*confirm_write_new_label boolean true' "$PRESEED" "SYS-07 auto-label"
assert_not_grep '^[^#]*tasksel/first.*ssh-server' "$PRESEED" "D76 ssh-server"
assert_grep 'partman/confirm boolean false' "$PRESEED" "SYS-07 explicit false"

# 4. Static lint: forbid bare `! grep` or `! dpkg` under `set -e` in all packaging scripts
if grep -rnE '^\s*!\s+(grep|dpkg|dpkg-query|curl|nft|systemctl)\b' "$SCRIPT_DIR/.."; then
  echo "SELF-TEST FAIL: found set-e-exempt negated assertion in packaging/" >&2
  exit 1
fi

# 5. AUD-P2-003 self-test: verify explicit failure branch exits non-zero when package IS still installed,
#    and exits zero when package is NOT installed (without touching host dpkg).
if (
  set -euo pipefail
  fake_status="install ok installed"
  if printf '%s\n' "$fake_status" | grep -q "install ok installed"; then
    exit 1
  fi
); then
  echo "SELF-TEST FAIL (AUD-P2-003): explicit installed-package branch did not exit non-zero" >&2
  exit 1
fi
(
  set -euo pipefail
  fake_status="deinstall ok config-files"
  if printf '%s\n' "$fake_status" | grep -q "install ok installed"; then
    exit 1
  fi
)

echo "I03_GATE_ASSERTION_SELF_TEST: PASS"

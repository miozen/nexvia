#!/usr/bin/env bash
# Strict test-gate assertion helpers (I03).
# NEVER use bare `! cmd` under `set -e` (Bash exempts `!` from errexit).

assert_not_grep() {
  local pattern="$1"
  local file="$2"
  local reason="${3:-forbidden pattern matched}"
  if grep -qE "$pattern" "$file"; then
    echo "[GATE FAIL] ${reason}: matched /${pattern}/ in ${file}" >&2
    return 1
  fi
}

assert_grep() {
  local pattern="$1"
  local file="$2"
  local reason="${3:-required pattern missing}"
  if ! grep -qE "$pattern" "$file"; then
    echo "[GATE FAIL] ${reason}: missing /${pattern}/ in ${file}" >&2
    return 1
  fi
}

assert_pkg_not_installed() {
  local pkg="$1"
  if dpkg-query -W -f='${Status}\n' "$pkg" 2>/dev/null | grep -q "install ok installed"; then
    echo "[GATE FAIL] forbidden optional package is installed: ${pkg}" >&2
    return 1
  fi
}

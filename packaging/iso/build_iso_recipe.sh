#!/usr/bin/env bash
# Nexvia Debian 13 (trixie) amd64 Offline Custom ISO Recipe (M5).
# Embeds preseed-nexvia.cfg and /opt/nexvia-repo/ (nexvia-base + optional nexvia-omnia)
# into an official Debian 13 netinst/DVD ISO using xorriso (run on Debian 13 builder).
set -euo pipefail

BASE_ISO="${1:?Usage: build_iso_recipe.sh <debian-13-amd64.iso> <repo-dir> <out-iso>}"
REPO_DIR="${2:?Missing local repo dir}"
OUT_ISO="${3:?Missing output ISO path}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

command -v xorriso >/dev/null 2>&1 || { echo "ERROR: xorriso not installed"; exit 1; }
[ -f "$BASE_ISO" ] || { echo "ERROR: base ISO not found: $BASE_ISO"; exit 1; }
[ -f "$REPO_DIR/repo-manifest.json" ] || { echo "ERROR: repo-manifest.json missing in $REPO_DIR"; exit 1; }

xorriso -indev "$BASE_ISO" -outdev "$OUT_ISO" \
  -map "$SCRIPT_DIR/preseed-nexvia.cfg" /preseed.cfg \
  -map "$REPO_DIR" /nexvia-repo \
  -boot_image any replay

sha256sum "$OUT_ISO" > "${OUT_ISO}.sha256"
echo "[nexvia-iso] Built offline ISO: $OUT_ISO"
cat "${OUT_ISO}.sha256"

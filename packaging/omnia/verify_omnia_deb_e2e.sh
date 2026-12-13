#!/usr/bin/env bash
# OM-5 automated verification script: builds nexvia-base & nexvia-omnia DEBs,
# ingests them into the offline local component repository, checks SHA256SUMS,
# verifies base-excludes-omnia isolation, and dry-runs extracted nexvia-omnia.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

bash "$ROOT_DIR/packaging/deb/build_debs.sh" "$WORK/debs"
bash "$ROOT_DIR/packaging/repo/build_local_repo.sh" "$WORK/debs" "$WORK/repo"

(cd "$WORK/repo" && sha256sum -c SHA256SUMS)

BASE_INFO="$(dpkg-deb --info "$WORK/repo/pool"/nexvia-base_*_amd64.deb)"
OMNIA_INFO="$(dpkg-deb --info "$WORK/repo/pool"/nexvia-omnia_*_amd64.deb)"
echo "$BASE_INFO" | grep -q "Package: nexvia-base"
if echo "$BASE_INFO" | grep -qi "nexvia-omnia"; then
  echo "FAIL: nexvia-base must not depend on nexvia-omnia"
  exit 1
fi
echo "$OMNIA_INFO" | grep -q "Package: nexvia-omnia"

mkdir -p "$WORK/ext-omnia"
dpkg-deb -x "$WORK/repo/pool"/nexvia-omnia_*_amd64.deb "$WORK/ext-omnia"
"$WORK/ext-omnia/usr/local/sbin/nexvia-omnia" -version
echo "OM5_DEB_LOCAL_REPO_E2E: PASS"

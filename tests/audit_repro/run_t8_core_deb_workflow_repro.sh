#!/usr/bin/env bash
# Reconstructed Codex Re-Audit Experiment T8 (AUD-P1-013):
# Portable, configurable caches, self-contained SPA staging (works on a fresh clean clone!),
# faithfully reproduces .github/workflows/nexvia-system-release.yml building ONLY the 3 core
# binaries (nexvia-ctl, nexvia-api, nexvia-rescue) and invoking packaging/deb/build_debs.sh.
# On baseline 57878c3 this script HONESTLY FAILS at the exact `nexvia-omnia` stage (exit 1)
# until FIX-06 fixes the core release workflow / packager.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GO_IMAGE="${NEXVIA_GO_IMAGE:-golang:1.26-bookworm}"
GO_MOD_CACHE="${NEXVIA_GO_MOD_CACHE:-${GOPATH:-${HOME}/go}/pkg/mod}"
GO_BUILD_CACHE="${NEXVIA_GO_BUILD_CACHE:-${XDG_CACHE_HOME:-${HOME}/.cache}/nexvia-gocache}"
mkdir -p "$GO_BUILD_CACHE"

TMP_OUT="$(mktemp -d)"
trap 'rm -rf "$TMP_OUT"' EXIT

mkdir -p "$TMP_OUT/bin" "$TMP_OUT/release" "$TMP_OUT/repo"
# Stage a lightweight copy of repo (excluding .git & node_modules) so web/dist can be prepared without mutating source
tar -C "$ROOT_DIR" --exclude='.git' --exclude='web/node_modules' -cf - . | tar -C "$TMP_OUT/repo" -xf -

# Ensure web/dist/index.html exists (from explicit NEXVIA_WEB_DIST_DIR, existing workspace build, or fresh npm build)
if [[ -n "${NEXVIA_WEB_DIST_DIR:-}" && -f "${NEXVIA_WEB_DIST_DIR}/index.html" ]]; then
  echo "[T8] Using baseline-locked SPA from NEXVIA_WEB_DIST_DIR=${NEXVIA_WEB_DIST_DIR}..."
  rm -rf "$TMP_OUT/repo/web/dist"
  cp -a "$NEXVIA_WEB_DIST_DIR" "$TMP_OUT/repo/web/dist"
elif [[ -f "$ROOT_DIR/web/dist/index.html" ]]; then
  echo "[T8] Reusing existing workspace web/dist/index.html..."
  cp -a "$ROOT_DIR/web/dist" "$TMP_OUT/repo/web/dist"
else
  echo "[T8] web/dist/index.html absent; building frontend SPA cleanly via npm..."
  if ! command -v npm >/dev/null 2>&1; then
    echo "PREREQ_ERROR: web/dist/index.html missing and npm not found (set NEXVIA_WEB_DIST_DIR or install Node/npm)" >&2
    exit 2
  fi
  npm --prefix "$TMP_OUT/repo/web" ci --ignore-scripts --no-audit --no-fund
  npm --prefix "$TMP_OUT/repo/web" run build
fi
test -f "$TMP_OUT/repo/web/dist/index.html"

DOCKER_MOUNTS=(-v "$TMP_OUT/repo:/work" -v "$TMP_OUT:/out" -v "$GO_BUILD_CACHE:/tmp/gocache")
if [[ -d "$GO_MOD_CACHE" ]]; then
  DOCKER_MOUNTS+=(-v "$GO_MOD_CACHE:/go/pkg/mod:ro")
fi

echo "[T8] Building ONLY the 3 core binaries per .github/workflows/nexvia-system-release.yml..."
docker run --rm --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e GOMODCACHE=/go/pkg/mod \
  "${DOCKER_MOUNTS[@]}" -w /work "$GO_IMAGE" \
  bash -c '
    set -euo pipefail
    for bin in nexvia-ctl nexvia-api nexvia-rescue; do
      CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "/out/bin/${bin}" "./cmd/${bin}"
    done
  '

echo "[T8] Running packaging/deb/build_debs.sh with 3 core binaries (exact workflow invocation)..."
set +e
OUT_LOG="$(docker run --rm --user "$(id -u):$(id -g)" \
  -e NEXVIA_BASE_VER=0.23.0-1 \
  -e NEXVIA_PREBUILT_BIN_DIR=/out/bin \
  -v "$TMP_OUT/repo:/work" \
  -v "$TMP_OUT:/out" \
  -w /work "$GO_IMAGE" \
  bash packaging/deb/build_debs.sh /out/release 2>&1)"
RC=$?
set -e
echo "$OUT_LOG"

if [[ "$RC" -ne 0 ]]; then
  if echo "$OUT_LOG" | grep -q "nexvia-omnia"; then
    echo "[T8] CONFIRMED expected AUD-P1-013 failure stage (missing nexvia-omnia after nexvia-base build); preserving exit=${RC}"
  else
    echo "[T8] WARNING: failed at unexpected stage (not nexvia-omnia); preserving exit=${RC}" >&2
  fi
fi
exit "$RC"

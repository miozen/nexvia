#!/usr/bin/env bash
# Reconstructed Codex Re-Audit Experiment T8 (AUD-P1-013):
# Faithfully reproduces .github/workflows/nexvia-system-release.yml building ONLY the 3 core binaries
# (nexvia-ctl, nexvia-api, nexvia-rescue) and invoking packaging/deb/build_debs.sh.
# On baseline 57878c3 this script HONESTLY FAILS (exit 1: cannot stat nexvia-omnia) until FIX-06 fixes it.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TMP_OUT="$(mktemp -d)"
trap 'rm -rf "$TMP_OUT"' EXIT

mkdir -p "$TMP_OUT/bin" "$TMP_OUT/release"

echo "[T8] Building ONLY the 3 core binaries per .github/workflows/nexvia-system-release.yml..."
docker run --rm --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e GOMODCACHE=/go/pkg/mod \
  -v /tmp/nexvia-gocache:/tmp/gocache \
  -v /home/miozen/go/pkg/mod:/go/pkg/mod \
  -v "$ROOT_DIR:/work:ro" \
  -v "$TMP_OUT:/out" \
  -w /work \
  golang:1.26-bookworm bash -c '
    set -euo pipefail
    for bin in nexvia-ctl nexvia-api nexvia-rescue; do
      CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "/out/bin/${bin}" "./cmd/${bin}"
    done
  '

echo "[T8] Running packaging/deb/build_debs.sh with 3 core binaries (exact workflow invocation)..."
docker run --rm --user "$(id -u):$(id -g)" \
  -e NEXVIA_BASE_VER=0.23.0-1 \
  -e NEXVIA_PREBUILT_BIN_DIR=/out/bin \
  -v "$ROOT_DIR:/work:ro" \
  -v "$TMP_OUT:/out" \
  -w /work \
  golang:1.26-bookworm bash packaging/deb/build_debs.sh /out/release

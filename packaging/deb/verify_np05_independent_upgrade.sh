#!/usr/bin/env bash
# NP-05: Real Debian 13 (debian:trixie) Independent 2-Version NexProxy Build, Upgrade, Rollback & Legacy Replacement E2E
# Proves D98/D99: zero NexVia core code change, zero core rebuild, zero ISO rebuild.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
WORK="/tmp/nexvia-np05-e2e"
rm -rf "$WORK"
mkdir -p "$WORK/bin" "$WORK/rel" "$WORK/web-v1" "$WORK/web-v2"
trap 'rm -rf "$WORK"' EXIT

echo "[NP-05] 1. Compiling independent cmd/nexproxy binary..."
docker run --rm --user 1000:1000 -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e GOMODCACHE=/go/pkg/mod \
  -v /home/miozen/go/pkg/mod:/go/pkg/mod -v "$REPO_ROOT":/work -v "$WORK/bin":/out -w /work \
  golang:1.26-bookworm \
  sh -c 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/nexproxy ./cmd/nexproxy'

echo "[NP-05] 2. Building two distinct NexProxy standalone frontends (1.0.0-1 and 1.1.0-1)..."
(cd "$REPO_ROOT/web" && VITE_NEXPROXY_VERSION=1.0.0-1 npm run build:nexproxy >/dev/null)
cp -a "$REPO_ROOT/web/dist-nexproxy/." "$WORK/web-v1/"
(cd "$REPO_ROOT/web" && VITE_NEXPROXY_VERSION=1.1.0-1 npm run build:nexproxy >/dev/null)
cp -a "$REPO_ROOT/web/dist-nexproxy/." "$WORK/web-v2/"

echo "[NP-05] 3. Packaging nexproxy_1.0.0-1_amd64.deb and nexproxy_1.1.0-1_amd64.deb inside debian:trixie..."
docker run --rm -v "$REPO_ROOT":/repo:ro -v "$WORK":/work debian:trixie bash -euo pipefail -c '
  chmod +x /work/bin/nexproxy
  NEXPROXY_PREBUILT_BIN=/work/bin/nexproxy NEXPROXY_WEB_DIR=/work/web-v1 \
    bash /repo/packaging/deb/build_nexproxy_deb.sh 1.0.0-1 /work/rel
  NEXPROXY_PREBUILT_BIN=/work/bin/nexproxy NEXPROXY_WEB_DIR=/work/web-v2 \
    bash /repo/packaging/deb/build_nexproxy_deb.sh 1.1.0-1 /work/rel

  # Build a legacy nexvia-omnia dummy package to verify Replaces/Conflicts replacement
  mkdir -p /tmp/legacy/DEBIAN /tmp/legacy/var/lib/nexvia-omnia
  cat > /tmp/legacy/DEBIAN/control <<EOF
Package: nexvia-omnia
Version: 0.2.0-1
Architecture: amd64
Maintainer: NexVia Test <test@nexvia.local>
Description: Legacy nexvia-omnia package for NP-05 replacement verification
EOF
  dpkg-deb --build --root-owner-group /tmp/legacy /work/rel/nexvia-omnia_0.2.0-1_amd64.deb >/dev/null

  echo "[NP-05] 4. Installing legacy nexvia-omnia..."
  dpkg -i /work/rel/nexvia-omnia_0.2.0-1_amd64.deb >/dev/null
  echo "{\"legacy\":true}" > /var/lib/nexvia-omnia/state.json

  echo "[NP-05] 5. Installing nexproxy 1.0.0-1 (replaces nexvia-omnia)..."
  dpkg -i /work/rel/nexproxy_1.0.0-1_amd64.deb >/dev/null
  if dpkg-query -W -f='${Status}\n' nexvia-omnia 2>/dev/null | grep -q "install ok installed"; then
    echo "ASSERTION FAIL (AUD-P2-003): legacy nexvia-omnia is still installed after nexproxy 1.0.0-1 install" >&2
    exit 1
  fi
  if ! dpkg-query -W -f='${Status}\n' nexproxy 2>/dev/null | grep -q "install ok installed"; then
    echo "ASSERTION FAIL (AUD-P2-003): nexproxy is not installed after dpkg -i" >&2
    exit 1
  fi
  grep -q "\"1.0.0-1\"" /usr/share/nexvia/apps/nexproxy/web/version.json || { echo "ASSERTION FAIL: version.json != 1.0.0-1" >&2; exit 1; }
  grep -q "1.0.0-1" /usr/share/nexvia/apps/nexproxy/web/assets/*.js || { echo "ASSERTION FAIL: assets/*.js missing 1.0.0-1" >&2; exit 1; }

  # Seed real user subscription/node data
  echo "{\"subscriptions\":[{\"id\":\"sub-1\",\"name\":\"main-airport\"}]}" > /var/lib/nexvia/apps/nexproxy/omnia_extra.json

  echo "[NP-05] 6. Upgrading nexproxy 1.0.0-1 -> 1.1.0-1 (zero NexVia core rebuild)..."
  dpkg -i /work/rel/nexproxy_1.1.0-1_amd64.deb >/dev/null
  grep -q "\"1.1.0-1\"" /usr/share/nexvia/apps/nexproxy/web/version.json || { echo "ASSERTION FAIL: version.json != 1.1.0-1" >&2; exit 1; }
  grep -q "1.1.0-1" /usr/share/nexvia/apps/nexproxy/web/assets/*.js || { echo "ASSERTION FAIL: assets/*.js missing 1.1.0-1" >&2; exit 1; }
  grep -q "main-airport" /var/lib/nexvia/apps/nexproxy/omnia_extra.json || { echo "ASSERTION FAIL: user data lost on upgrade" >&2; exit 1; }

  echo "[NP-05] 7. Rolling back nexproxy 1.1.0-1 -> 1.0.0-1..."
  dpkg -i /work/rel/nexproxy_1.0.0-1_amd64.deb >/dev/null
  grep -q "\"1.0.0-1\"" /usr/share/nexvia/apps/nexproxy/web/version.json || { echo "ASSERTION FAIL: version.json != 1.0.0-1 after rollback" >&2; exit 1; }
  grep -q "main-airport" /var/lib/nexvia/apps/nexproxy/omnia_extra.json || { echo "ASSERTION FAIL: user data lost on rollback" >&2; exit 1; }

  echo "[NP-05] 8. Uninstalling nexproxy (default preserve user data)..."
  dpkg -r nexproxy >/dev/null
  if [ -f /usr/bin/nexproxy ]; then
    echo "ASSERTION FAIL: /usr/bin/nexproxy still present after dpkg -r" >&2
    exit 1
  fi
  grep -q "main-airport" /var/lib/nexvia/apps/nexproxy/omnia_extra.json || { echo "ASSERTION FAIL: user data lost on default uninstall" >&2; exit 1; }

  echo "NP05_DEBIAN13_INDEPENDENT_UPGRADE_E2E_PASS"
'

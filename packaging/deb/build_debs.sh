#!/usr/bin/env bash
# Reproducible offline Debian 13 (trixie) amd64 DEB builder for Nexvia (M5).
# Produces:
#   1. nexvia-base_<ver>_amd64.deb  (base system, zero optional components)
#   2. nexvia-omnia_<ver>_amd64.deb (independent optional component, NOT installed by default)
set -euo pipefail
umask 022

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT_DIR="${1:-/tmp/nexvia-m5-debs}"
BASE_VER="${NEXVIA_BASE_VER:-0.5.0}"
OMNIA_VER="${NEXVIA_OMNIA_VER:-0.3.0}"

mkdir -p "$OUT_DIR"
WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

echo "[nexvia-deb] Building static amd64 Go binaries..."
mkdir -p "$WORK_DIR/bin"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -C "$ROOT_DIR" -trimpath -ldflags="-s -w" -o "$WORK_DIR/bin/nexvia-ctl" ./cmd/nexvia-ctl
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -C "$ROOT_DIR" -trimpath -ldflags="-s -w" -o "$WORK_DIR/bin/nexvia-api" ./cmd/nexvia-api
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -C "$ROOT_DIR" -trimpath -ldflags="-s -w" -o "$WORK_DIR/bin/nexvia-rescue" ./cmd/nexvia-rescue
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -C "$ROOT_DIR" -trimpath -ldflags="-s -w" -o "$WORK_DIR/bin/nexvia-omnia" ./cmd/nexvia-omnia

# --- 1. nexvia-base ---
BASE_STAGE="$WORK_DIR/stage/nexvia-base"
mkdir -p "$BASE_STAGE/DEBIAN" \
         "$BASE_STAGE/usr/local/sbin" \
         "$BASE_STAGE/usr/share/nexvia/web" \
         "$BASE_STAGE/lib/systemd/system" \
         "$BASE_STAGE/var/lib/nexvia/last-good"

install -m 0755 "$WORK_DIR/bin/nexvia-ctl"    "$BASE_STAGE/usr/local/sbin/nexvia-ctl"
install -m 0755 "$WORK_DIR/bin/nexvia-api"    "$BASE_STAGE/usr/local/sbin/nexvia-api"
install -m 0755 "$WORK_DIR/bin/nexvia-rescue" "$BASE_STAGE/usr/local/sbin/nexvia-rescue"

if [ -d "$ROOT_DIR/web/dist" ]; then
  cp -a "$ROOT_DIR/web/dist/." "$BASE_STAGE/usr/share/nexvia/web/"
fi

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-ctl.service"
[Unit]
Description=Nexvia Base Control Plane Daemon
After=systemd-networkd.service
Before=nexvia-api.service

[Service]
Type=simple
ExecStart=/usr/local/sbin/nexvia-ctl
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-api.service"
[Unit]
Description=Nexvia Web API Gateway (Offline Zero-CDN SPA)
After=nexvia-ctl.service

[Service]
Type=simple
ExecStart=/usr/local/sbin/nexvia-api
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

cat <<EOF > "$BASE_STAGE/DEBIAN/control"
Package: nexvia-base
Version: ${BASE_VER}
Section: net
Priority: optional
Architecture: amd64
Maintainer: Nexvia Project <nexvia@local>
Depends: nftables, dnsmasq-base, ppp, chrony, iproute2
Description: Nexvia Debian 13 Autonomous Router Base System
 Standalone Debian 13 (trixie) amd64 router control plane, Web gateway,
 and offline rescue supervisor. Contains zero optional components by default.
EOF

chmod 0755 "$BASE_STAGE/DEBIAN"
dpkg-deb --root-owner-group --build "$BASE_STAGE" "$OUT_DIR/nexvia-base_${BASE_VER}_amd64.deb"

# --- 2. nexvia-omnia (Independent Optional Component) ---
OMNIA_STAGE="$WORK_DIR/stage/nexvia-omnia"
mkdir -p "$OMNIA_STAGE/DEBIAN" \
         "$OMNIA_STAGE/usr/local/sbin" \
         "$OMNIA_STAGE/lib/systemd/system" \
         "$OMNIA_STAGE/var/lib/nexvia-omnia"

install -m 0755 "$WORK_DIR/bin/nexvia-omnia" "$OMNIA_STAGE/usr/local/sbin/nexvia-omnia"

cat <<'EOF' > "$OMNIA_STAGE/lib/systemd/system/nexvia-omnia.service"
[Unit]
Description=Nexvia Independent Omnia Proxy Component Daemon
After=nexvia-ctl.service

[Service]
Type=simple
ExecStart=/usr/local/sbin/nexvia-omnia
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

cat <<EOF > "$OMNIA_STAGE/DEBIAN/control"
Package: nexvia-omnia
Version: ${OMNIA_VER}
Section: net
Priority: optional
Architecture: amd64
Maintainer: Nexvia Project <nexvia@local>
Depends: iproute2
Description: Nexvia Independent Optional Omnia Proxy Component (Debian Go Rewrite)
 Independent optional proxy orchestration component implementing Nexvia
 Contract v1.0.0 with isolated /var/lib/nexvia-omnia storage and D75 backup.
 Not installed by default; installed on-demand from ISO local component repo.
EOF

chmod 0755 "$OMNIA_STAGE/DEBIAN"
dpkg-deb --root-owner-group --build "$OMNIA_STAGE" "$OUT_DIR/nexvia-omnia_${OMNIA_VER}_amd64.deb"

echo "[nexvia-deb] Built packages:"
ls -lh "$OUT_DIR"/*.deb

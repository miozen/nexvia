#!/usr/bin/env bash
# Independent NexProxy DEB + Frontend + Manifest Builder (D98 / D99 / NP-05)
# Builds nexproxy_<ver>_amd64.deb WITHOUT rebuilding NexVia core or ISO.
set -euo pipefail

VER="${1:-1.0.0-1}"
OUT_DIR="${2:-/tmp/nexproxy-release}"
BIN_PATH="${NEXPROXY_PREBUILT_BIN:-}"
WEB_DIR="${NEXPROXY_WEB_DIR:-web/dist-nexproxy}"

mkdir -p "$OUT_DIR"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

if [[ -z "$BIN_PATH" || ! -f "$BIN_PATH" ]]; then
  echo "ERROR: set NEXPROXY_PREBUILT_BIN to compiled cmd/nexproxy binary" >&2
  exit 1
fi
if [[ ! -d "$WEB_DIR" ]]; then
  echo "ERROR: NEXPROXY_WEB_DIR ($WEB_DIR) does not exist; run npm --prefix web run build:nexproxy" >&2
  exit 1
fi

PKG_ROOT="$STAGE/nexproxy_${VER}_amd64"
mkdir -p "$PKG_ROOT/DEBIAN" \
  "$PKG_ROOT/usr/bin" \
  "$PKG_ROOT/lib/systemd/system" \
  "$PKG_ROOT/usr/share/nexvia/apps/nexproxy/web" \
  "$PKG_ROOT/usr/share/nexproxy/zashboard" \
  "$PKG_ROOT/etc/nexvia/apps/nexproxy" \
  "$PKG_ROOT/var/lib/nexvia/apps/nexproxy"

install -m 0755 "$BIN_PATH" "$PKG_ROOT/usr/bin/nexproxy"
cp -a "$WEB_DIR/." "$PKG_ROOT/usr/share/nexvia/apps/nexproxy/web/"
if [[ -f "$PKG_ROOT/usr/share/nexvia/apps/nexproxy/web/nexproxy.html" && ! -f "$PKG_ROOT/usr/share/nexvia/apps/nexproxy/web/index.html" ]]; then
  mv "$PKG_ROOT/usr/share/nexvia/apps/nexproxy/web/nexproxy.html" "$PKG_ROOT/usr/share/nexvia/apps/nexproxy/web/index.html"
fi
cat > "$PKG_ROOT/usr/share/nexvia/apps/nexproxy/web/version.json" <<EOF
{"app_id":"nexproxy","version":"${VER}","independent_frontend":true}
EOF

# Bundle pinned Zashboard v3.22.0 (dist-sarasa-only) out-of-the-box into /usr/share/nexproxy/zashboard
ZA_ZIP="${NEXPROXY_ZASHBOARD_ZIP:-packaging/nexproxy/zashboard-v3.22.0-dist-sarasa-only.zip}"
ZA_SHA="${NEXPROXY_ZASHBOARD_SHA:-packaging/nexproxy/zashboard-v3.22.0.sha256}"
if [[ ! -f "$ZA_ZIP" || ! -f "$ZA_SHA" ]]; then
  echo "Required pinned Zashboard archive or checksum missing" >&2
  exit 1
fi
(cd "$(dirname "$ZA_ZIP")" && sha256sum -c "$(basename "$ZA_SHA")") >/dev/null
if [[ "$(sha256sum "$ZA_ZIP" | awk '{print $1}')" != "aed92f2a184cbc42194f6e9911c82973dc4b48c1bc2ac9ff8f627157ab21476a" ]]; then
  echo "Zashboard archive does not match fixed v3.22.0" >&2
  exit 1
fi
  python3 - "$ZA_ZIP" "$PKG_ROOT/usr/share/nexproxy/zashboard" <<'PYEOF'
import os, shutil, sys, zipfile, pathlib, stat
z = zipfile.ZipFile(sys.argv[1])
out = sys.argv[2]
names = z.namelist()
prefix = 'dist/' if all(n.startswith('dist/') for n in names) else ''
for info in z.infolist():
    rel = info.filename[len(prefix):] if prefix and info.filename.startswith(prefix) else info.filename
    if not rel or info.is_dir():
        continue
    path = pathlib.PurePosixPath(rel)
    if path.is_absolute() or ".." in path.parts or stat.S_ISLNK(info.external_attr >> 16):
        raise ValueError("invalid Zashboard archive path")
    dest = os.path.join(out, rel)
    os.makedirs(os.path.dirname(dest), exist_ok=True)
    with z.open(info) as src, open(dest, 'wb') as dst:
        shutil.copyfileobj(src, dst)
PYEOF
test -f "$PKG_ROOT/usr/share/nexproxy/zashboard/index.html"
echo "v3.22.0" > "$PKG_ROOT/usr/share/nexproxy/zashboard/.version"

cat > "$PKG_ROOT/lib/systemd/system/nexproxy.service" <<'EOF'
[Unit]
Description=NexProxy Independent Proxy Daemon (sing-box Level-2 Handoff)
After=network-online.target nexvia-ctl.service
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/bin/nexproxy -data-dir /var/lib/nexvia/apps/nexproxy -socket /run/nexvia/nexproxy.sock
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

cat > "$PKG_ROOT/DEBIAN/control" <<EOF
Package: nexproxy
Version: ${VER}
Architecture: amd64
Maintainer: NexVia Project <dev@nexvia.local>
Depends: libc6
Replaces: nexvia-omnia
Conflicts: nexvia-omnia
Provides: nexvia-omnia
Section: net
Priority: optional
Description: NexProxy independent proxy application for NexVia (D98/D99)
 Independent Go daemon, sing-box lifecycle supervisor, and standalone Vue UI
 packaged under APP-01 contract for zero-core-rebuild upgrades.
EOF

cat > "$PKG_ROOT/DEBIAN/postinst" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
# AUD-P1-006: Safe legacy nexvia-omnia data migration + systemd reload/restart
if [[ -d /var/lib/nexvia-omnia && ! -f /var/lib/nexvia/apps/nexproxy/.migrated_from_omnia ]]; then
  mkdir -p /var/lib/nexvia/apps/nexproxy
  cp -an /var/lib/nexvia-omnia/. /var/lib/nexvia/apps/nexproxy/ 2>/dev/null || true
  date -u +%Y-%m-%dT%H:%M:%SZ > /var/lib/nexvia/apps/nexproxy/.migrated_from_omnia
fi
if command -v systemctl >/dev/null 2>&1 && [[ -d /run/systemd/system ]]; then
  systemctl daemon-reload || true
  if systemctl is-active --quiet nexvia-omnia.service 2>/dev/null; then
    systemctl stop nexvia-omnia.service || true
    systemctl disable nexvia-omnia.service || true
  fi
  if systemctl is-active --quiet nexproxy.service 2>/dev/null || systemctl is-enabled --quiet nexproxy.service 2>/dev/null; then
    systemctl restart nexproxy.service || true
  fi
fi
EOF
chmod 0755 "$PKG_ROOT/DEBIAN" "$PKG_ROOT/DEBIAN/postinst"

DEB_FILE="$OUT_DIR/nexproxy_${VER}_amd64.deb"
dpkg-deb --build --root-owner-group "$PKG_ROOT" "$DEB_FILE" >/dev/null
SHA256="$(sha256sum "$DEB_FILE" | awk '{print $1}')"
echo "${SHA256}  $(basename "$DEB_FILE")" > "${DEB_FILE}.sha256"

cat > "$OUT_DIR/nexproxy_${VER}_app-manifest.json" <<EOF
{
  "schema_version": "1.0.0",
  "contract_version": "1.0.0",
  "app_id": "nexproxy",
  "display_name": "NexProxy",
  "icon": "proxy",
  "summary": "独立代理应用（基于 sing-box 的二级分流与策略管理，含独立前端产物）",
  "version": "${VER}",
  "version_scheme": "deb",
  "publisher": {
    "id": "nexvia-official",
    "name": "NexVia Official",
    "license": "MIT"
  },
  "nexvia_compat": {
    "min_version": "0.12.0",
    "max_version": "<1.0.0",
    "arch": ["amd64"]
  },
  "deploy_type": "deb",
  "deb": {
    "package_name": "nexproxy",
    "systemd_unit": "nexproxy.service"
  },
  "artifacts": {
    "source_type": "official_online",
    "files": [
      {
        "path": "$(basename "$DEB_FILE")",
        "sha256": "${SHA256}"
      }
    ],
    "signature": {
      "scheme": "minisign"
    }
  },
  "runtime": {
    "health_check": {
      "type": "systemd",
      "target": "nexproxy.service"
    },
    "outbound_defaults": {
      "runtime": "direct_wan",
      "updater": "strict_proxy"
    }
  },
  "network": {
    "default_wan_expose": false
  },
  "ui_entry": {
    "mode": "independent_webui",
    "menu_slot": "proxy",
    "management_url": {
      "origin_mode": "controlled_disk_route",
      "path": "/app-ui/nexproxy/"
    }
  },
  "capabilities": [
    "cap.proxy.level2_handoff",
    "cap.outbound.policy",
    "cap.health.report",
    "cap.logs.alerts"
  ],
  "data": {
    "config_dir": "/etc/nexvia/apps/nexproxy",
    "data_dir": "/var/lib/nexvia/apps/nexproxy",
    "uninstall_keep_data_default": true
  }
}
EOF

echo "NEXPROXY_DEB_BUILT: ${DEB_FILE} (sha256=${SHA256})"

#!/usr/bin/env bash
# Reproducible offline Debian 13 (trixie) amd64 DEB builder for Nexvia (R1-A).
# Usage: build_debs.sh [output-directory] [base|all]
# The core release uses base. Existing component/ISO callers default to all.
# Produces:
#   1. nexvia-base_<ver>_amd64.deb  (base system, zero optional components, full R1-A deps & privilege isolation)
#   2. nexvia-omnia_<ver>_amd64.deb (independent optional component, NOT installed by default)
set -euo pipefail
umask 022

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT_DIR="${1:-/tmp/nexvia-r1a-debs}"
TARGET="${2:-all}"
case "$TARGET" in
  base|all) ;;
  *) echo "Unknown DEB build target: $TARGET (expected base or all)" >&2; exit 2 ;;
esac
BASE_VER="${NEXVIA_BASE_VER:-0.19.0-uir1}"
OMNIA_VER="${NEXVIA_OMNIA_VER:-0.5.0-r5}"
PREBUILT_BIN_DIR="${NEXVIA_PREBUILT_BIN_DIR:-}"
NETWORKD_ACD_DIR="${NEXVIA_NETWORKD_ACD_DIR:?Build the authenticated networkd ACD artifact using packaging/deb/systemd-acd/build_networkd_preflight.sh and set NEXVIA_NETWORKD_ACD_DIR}"
NETWORKD_ACD_DIR="$(realpath "$NETWORKD_ACD_DIR")"
ACD_SOURCE_DIR="$ROOT_DIR/packaging/deb/systemd-acd"

# Require the actual binary, source version and patch identity. A missing
# artifact must not silently produce a base package without conflict recovery.
[[ "$(cat "$NETWORKD_ACD_DIR/SOURCE_VERSION")" == "257.13-1~deb13u1" ]]
(
    cd "$ACD_SOURCE_DIR"
    sha256sum 0001-networkd-dhcp4-pending-acd.patch 0002-dhcp4-decline-wire-format.patch 0003-dhcp4-decline-retry.patch
) | cmp - "$NETWORKD_ACD_DIR/PATCHES.sha256"
(
    cd "$NETWORKD_ACD_DIR"
    sha256sum systemd-networkd | cmp - SHA256SUMS
    test -s debian-copyright
)

mkdir -p "$OUT_DIR"
WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

mkdir -p "$WORK_DIR/bin"
binaries=(nexvia-ctl nexvia-api nexvia-rescue)
if [[ "$TARGET" == all ]]; then
  binaries+=(nexvia-omnia nexproxy)
fi
for bin in "${binaries[@]}"; do
  if [[ -n "$PREBUILT_BIN_DIR" ]]; then
    # The historical combined target allowed an absent NexProxy binary.
    if [[ "$bin" == nexproxy && ! -f "$PREBUILT_BIN_DIR/$bin" ]]; then
      continue
    fi
    if [[ ! -f "$PREBUILT_BIN_DIR/$bin" ]]; then
      echo "Missing prebuilt binary for $TARGET target: $PREBUILT_BIN_DIR/$bin" >&2
      exit 1
    fi
    cp -f "$PREBUILT_BIN_DIR/$bin" "$WORK_DIR/bin/$bin"
  else
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -C "$ROOT_DIR" -trimpath -ldflags="-s -w" -o "$WORK_DIR/bin/$bin" "./cmd/$bin"
  fi
done

# --- 1. nexvia-base ---
BASE_STAGE="$WORK_DIR/stage/nexvia-base"
mkdir -p "$BASE_STAGE/DEBIAN" \
         "$BASE_STAGE/usr/local/sbin" \
         "$BASE_STAGE/usr/share/nexvia/web" \
         "$BASE_STAGE/usr/share/nexvia/bootstrap" \
         "$BASE_STAGE/lib/systemd/system" \
         "$BASE_STAGE/etc/default" \
         "$BASE_STAGE/etc/systemd/journald.conf.d" \
         "$BASE_STAGE/etc/systemd/sleep.conf.d" \
         "$BASE_STAGE/etc/systemd/network" \
         "$BASE_STAGE/etc/dnsmasq.d" \
         "$BASE_STAGE/etc/nftables.d" \
         "$BASE_STAGE/etc/unbound/unbound.conf.d" \
         "$BASE_STAGE/var/lib/nexvia/last-good" \
         "$BASE_STAGE/var/lib/nexvia-api"

install -m 0755 "$WORK_DIR/bin/nexvia-ctl"    "$BASE_STAGE/usr/local/sbin/nexvia-ctl"
install -m 0755 "$WORK_DIR/bin/nexvia-api"    "$BASE_STAGE/usr/local/sbin/nexvia-api"
install -m 0755 "$WORK_DIR/bin/nexvia-rescue" "$BASE_STAGE/usr/local/sbin/nexvia-rescue"
# Operator-started, bounded diagnostic tools; never enable monitoring implicitly.
install -m 0755 "$ROOT_DIR/scripts/base-longstable/n3710-observe.sh" "$BASE_STAGE/usr/local/sbin/n3710-observe"
install -m 0644 "$ROOT_DIR/scripts/base-longstable/n3710-external.ps1" "$BASE_STAGE/usr/share/nexvia/n3710-external.ps1"

# Keep Debian's executable, unit sandbox and private libraries intact. The
# packaged selector uses the backport only for the authenticated Debian ABI.
mkdir -p "$BASE_STAGE/usr/lib/nexvia/networkd-acd" \
         "$BASE_STAGE/lib/systemd/system/systemd-networkd.service.d" \
         "$BASE_STAGE/usr/share/doc/nexvia-base/networkd-acd"
ACD_STAGE="$BASE_STAGE/usr/lib/nexvia/networkd-acd"
install -m 0755 "$NETWORKD_ACD_DIR/systemd-networkd" "$ACD_STAGE/systemd-networkd"
install -m 0755 "$ACD_SOURCE_DIR/launch-networkd.sh" "$ACD_STAGE/launch-networkd"
install -m 0644 "$NETWORKD_ACD_DIR/SHA256SUMS" "$NETWORKD_ACD_DIR/SOURCE_VERSION" "$ACD_STAGE/"
install -m 0644 "$ACD_SOURCE_DIR/40-nexvia-acd.conf" "$BASE_STAGE/lib/systemd/system/systemd-networkd.service.d/"
install -m 0644 "$NETWORKD_ACD_DIR/debian-copyright" "$NETWORKD_ACD_DIR/PATCHES.sha256" \
    "$ACD_SOURCE_DIR/README.md" "$ACD_SOURCE_DIR/build_networkd_preflight.sh" "$ACD_SOURCE_DIR/"*.patch \
    "$BASE_STAGE/usr/share/doc/nexvia-base/networkd-acd/"


cat <<'EOF' > "$BASE_STAGE/usr/local/sbin/nexvia-console-launch"
#!/bin/sh
# Nexvia Local Trusted Console Launcher (D83 / CON-BOOT-FIX)
# Renders Simplified Chinese via FbTerm + WenQuanYi Micro Hei on Linux /dev/fb0
# without any desktop environment, and automatically falls back to ASCII English
# when /dev/fb0, fbterm, or CJK font is unavailable (or on serial ttyS0).
export SHELL=/usr/sbin/nologin
export HOME=/root
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
export LANG=zh_CN.UTF-8
export LC_ALL=zh_CN.UTF-8

TTY_NAME="$(tty 2>/dev/null || true)"
IS_LOCAL_VT=0
case "$TTY_NAME" in
  /dev/tty[1-9]|/dev/tty[1-6][0-9]) IS_LOCAL_VT=1 ;;
esac

if [ "$IS_LOCAL_VT" = "1" ] && [ -c /dev/fb0 ] && command -v fbterm >/dev/null 2>&1; then
  HAS_CJK_FONT=0
  if command -v fc-list >/dev/null 2>&1 && fc-list :lang=zh 2>/dev/null | grep -q .; then
    HAS_CJK_FONT=1
  fi
  if [ "$HAS_CJK_FONT" = "1" ]; then
    export NEXVIA_CONSOLE_LANG=zh
    export TERM=fbterm
    /usr/bin/fbterm --font-size=18 -- /usr/local/sbin/nexvia-rescue -mode console -apply-system
    RC=$?
    if [ "$RC" = "0" ]; then
      exit 0
    fi
  fi
fi

# Graceful fallback to clean ASCII English (never render garbled CJK boxes on raw Linux VT)
export LANG=C.UTF-8
export LC_ALL=C.UTF-8
export NEXVIA_CONSOLE_LANG=en
exec /usr/local/sbin/nexvia-rescue -mode console -apply-system
EOF
chmod 0755 "$BASE_STAGE/usr/local/sbin/nexvia-console-launch"

if [ ! -f "$ROOT_DIR/web/dist/index.html" ]; then
  echo "ERROR: web/dist/index.html missing; build web SPA before packaging" >&2
  exit 1
fi
cp -a "$ROOT_DIR/web/dist/." "$BASE_STAGE/usr/share/nexvia/web/"

cat <<'EOF' > "$BASE_STAGE/etc/default/nexvia-ctl"
# Managed defaults for nexvia-ctl (privileged control plane)
NEXVIA_CTL_ARGS="-socket /run/nexvia/ctl.sock -socket-group nexvia -state-dir /var/lib/nexvia -apply-system"
EOF

cat <<'EOF' > "$BASE_STAGE/etc/default/nexvia-api"
# Managed defaults for nexvia-api (unprivileged HTTPS gateway; bind explicit management LAN IP on port 443 only, never 0.0.0.0)
NEXVIA_API_LISTEN="10.10.10.1:443"
NEXVIA_API_EXTRA_ARGS=""
EOF

# I04: Ship first-boot templates under /usr/share/nexvia/bootstrap/ (NEVER overwrite operator configs on upgrade!)
cat <<'EOF' > "$BASE_STAGE/usr/share/nexvia/bootstrap/10-nexvia-br_lan1.netdev"
[NetDev]
Name=br_lan1
Kind=bridge
EOF

cat <<'EOF' > "$BASE_STAGE/usr/share/nexvia/bootstrap/20-nexvia-br_lan1.network"
[Match]
Name=br_lan1

[Link]
ActivationPolicy=always-up
RequiredForOnline=no-carrier

[Network]
Address=10.10.10.1/24
ConfigureWithoutCarrier=yes
EOF

cat <<'EOF' > "$BASE_STAGE/etc/systemd/network/99-nexvia-unused.network"
# Unused physical Ethernet interfaces stay silent and never block systemd-networkd-wait-online
[Match]
Type=ether

[Link]
Unmanaged=yes
RequiredForOnline=no
EOF

cat <<'EOF' > "$BASE_STAGE/usr/share/nexvia/bootstrap/nexvia.conf"
# Bootstrap Nexvia DHCP/DNS config (copied on fresh install only; never overwrites operator config on upgrade)
bind-dynamic
dhcp-authoritative
dhcp-leasefile=/var/lib/misc/dnsmasq.leases
listen-address=10.10.10.1
no-resolv
server=127.0.0.1#5335
domain-needed
bogus-priv
stop-dns-rebind
dhcp-range=10.10.10.100,10.10.10.199,12h
dhcp-option=option:dns-server,0.0.0.0
EOF

cat <<'EOF' > "$BASE_STAGE/usr/share/nexvia/bootstrap/dnsdist.conf"
-- Managed by Nexvia bootstrap (N3710-D03: bind 127.0.0.1:5354, never conflict with dnsmasq on port 53)
setSecurityPollSuffix("")
setLocal("127.0.0.1:5354")
setACL({"127.0.0.0/8", "::1/128"})
setVerboseHealthChecks(true)
newServer({address="1.1.1.1:853", name="default-dot", order=1, checkName=".", checkType="SOA", checkInterval=3, maxCheckFailures=2, rise=2, reconnectOnUp=true, checkTimeout=2500, tls="openssl", validateCertificates=true, caStore="/etc/ssl/certs/ca-certificates.crt", subjectName="cloudflare-dns.com"})
newServer({address="1.0.0.1:853", name="default-dot-backup", order=2, checkName=".", checkType="SOA", checkInterval=3, maxCheckFailures=2, rise=2, reconnectOnUp=true, checkTimeout=2500, tls="openssl", validateCertificates=true, caStore="/etc/ssl/certs/ca-certificates.crt", subjectName="one.one.one.one"})
setServerPolicy(firstAvailable)
setServFailWhenNoServer(true)
EOF

cat <<'EOF' > "$BASE_STAGE/usr/share/nexvia/bootstrap/unbound-nexvia.conf"
# Managed by Nexvia bootstrap (N3710-D03)
server:
    interface: 127.0.0.1
    port: 5335
    do-daemonize: no
    directory: "/etc/unbound/nexvia"
    pidfile: ""
    module-config: "iterator"
    access-control: 127.0.0.0/8 allow
    do-not-query-localhost: no
    infra-keep-probing: yes

forward-zone:
    name: "."
    forward-addr: 127.0.0.1@5354
    forward-first: no
EOF

mkdir -p "$BASE_STAGE/lib/systemd/system/dnsdist.service.d"
cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/dnsdist.service.d/10-nexvia.conf"
[Unit]
After=unbound.service
Wants=unbound.service

[Service]
Restart=on-failure
RestartSec=2
EOF

mkdir -p "$BASE_STAGE/usr/share/nexvia/dns-association" "$BASE_STAGE/lib/systemd/system/dnsdist@ingress.service.d"
install -m 0644 "$ROOT_DIR/internal/adapter/dnsassociation/"*.lua "$BASE_STAGE/usr/share/nexvia/dns-association/"
cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/dnsdist@ingress.service.d/10-nexvia.conf"
[Unit]
ConditionPathExists=/etc/dnsdist/dnsdist-ingress.conf
After=nexvia-dnsmasq.service nexvia-dns-association.service
Wants=nexvia-dnsmasq.service nexvia-dns-association.service

[Service]
User=nexvia-dns
Group=nexvia-dns
# The template already limits capabilities to NET_BIND_SERVICE; the ingress
# has no network administration capability or privileged control socket.
LimitNOFILE=16384
EOF
cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-dns-association.service"
[Unit]
Description=Nexvia DNS response association writer
ConditionPathExists=/etc/dnsdist/nexvia-association.json
After=nftables.service
Before=dnsdist@ingress.service

[Service]
Type=simple
Group=nexvia-dns
RuntimeDirectory=nexvia-dns-association
RuntimeDirectoryMode=0750
ExecStart=/usr/local/sbin/nexvia-ctl --dns-association
ExecStartPost=/bin/sh -ec 'for i in 1 2 3 4 5 6 7 8 9 10; do test -S /run/nexvia-dns-association/response.sock && exit 0; sleep 0.2; done; exit 1'
Restart=on-failure
RestartSec=2
CapabilityBoundingSet=CAP_NET_ADMIN CAP_CHOWN
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
PrivateDevices=true
RestrictAddressFamilies=AF_UNIX AF_NETLINK AF_INET AF_INET6

[Install]
WantedBy=multi-user.target
EOF

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-dnsmasq.service"
[Unit]
Description=Nexvia Managed dnsmasq (LAN DHCP & Local DNS)
After=systemd-networkd.service dnsdist.service
Wants=systemd-networkd.service
StartLimitIntervalSec=0

[Service]
Type=simple
ExecStartPre=/usr/sbin/dnsmasq --test --conf-file=/etc/dnsmasq.d/nexvia.conf
ExecStart=/usr/sbin/dnsmasq -k --conf-file=/etc/dnsmasq.d/nexvia.conf
ExecReload=/bin/kill -HUP $MAINPID
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

mkdir -p "$BASE_STAGE/etc/ppp/ip-up.d" "$BASE_STAGE/etc/ppp/ip-down.d"
cat <<'EOF' > "$BASE_STAGE/etc/ppp/ip-up.d/20-nexvia-wan"
#!/bin/sh
set -eu
case "${PPP_IPPARAM:-}" in nexvia-wan-*) table=${PPP_IPPARAM#nexvia-wan-} ;; *) exit 0 ;; esac
case "$table" in ''|*[!0-9]*) exit 1 ;; esac
[ "$table" -le 2147483647 ] || exit 1
case "$table" in 0|100|252|253|254|255) exit 1 ;; esac
[ "${PPP_IFACE:-}" = "nxppp$table" ] || exit 1
exec /usr/sbin/ip -4 route replace default dev "$PPP_IFACE" proto static table "$table"
EOF
cat <<'EOF' > "$BASE_STAGE/etc/ppp/ip-down.d/20-nexvia-wan"
#!/bin/sh
set -eu
case "${PPP_IPPARAM:-}" in nexvia-wan-*) table=${PPP_IPPARAM#nexvia-wan-} ;; *) exit 0 ;; esac
case "$table" in ''|*[!0-9]*) exit 1 ;; esac
[ "$table" -le 2147483647 ] || exit 1
case "$table" in 0|100|252|253|254|255) exit 1 ;; esac
[ "${PPP_IFACE:-}" = "nxppp$table" ] || exit 1
# The kernel may already have removed the device route when the session went down.
if [ -n "$(/usr/sbin/ip -4 route show table "$table" default dev "$PPP_IFACE" proto static 2>/dev/null)" ]; then
  exec /usr/sbin/ip -4 route del default dev "$PPP_IFACE" proto static table "$table"
fi
EOF
chmod 0755 "$BASE_STAGE/etc/ppp/ip-up.d/20-nexvia-wan" "$BASE_STAGE/etc/ppp/ip-down.d/20-nexvia-wan"

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-pppoe@.service"
[Unit]
Description=Nexvia PPPoE WAN Dialer (%i)
After=systemd-networkd.service

[Service]
Type=simple
ExecStart=/usr/sbin/pppd call nexvia-%i nodetach
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

cat <<'EOF' > "$BASE_STAGE/etc/systemd/journald.conf.d/90-nexvia.conf"
[Journal]
Storage=persistent
SystemMaxUse=256M
EOF

cat <<'EOF' > "$BASE_STAGE/etc/systemd/sleep.conf.d/90-nexvia.conf"
[Sleep]
AllowSuspend=no
AllowHibernation=no
AllowSuspendThenHibernate=no
AllowHybridSleep=no
EOF

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-rescue-boot.service"
[Unit]
Description=Nexvia Offline Boot Reconcile (Unconfirmed 120s Trial Rollback)
DefaultDependencies=no
After=local-fs.target
Before=nexvia-ctl.service

[Service]
Type=oneshot
ExecStart=/usr/local/sbin/nexvia-rescue -mode boot-reconcile -artifact-dir /var/lib/nexvia/last-good -execute -apply-system
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
EOF

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-ctl.service"
[Unit]
Description=Nexvia Privileged Base Control Plane Daemon
After=systemd-networkd.service nexvia-rescue-boot.service
Before=nexvia-api.service

[Service]
Type=simple
EnvironmentFile=-/etc/default/nexvia-ctl
RuntimeDirectory=nexvia
RuntimeDirectoryMode=0750
Group=nexvia
ExecStart=/usr/local/sbin/nexvia-ctl $NEXVIA_CTL_ARGS
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-api.service"
[Unit]
Description=Nexvia Unprivileged HTTPS Web API Gateway (Offline Zero-CDN SPA)
After=nexvia-ctl.service
Requires=nexvia-ctl.service

[Service]
Type=simple
User=nexvia
Group=nexvia
UMask=0077
EnvironmentFile=-/etc/default/nexvia-api
ExecStart=/usr/local/sbin/nexvia-api -listen ${NEXVIA_API_LISTEN} -ctl-socket /run/nexvia/ctl.sock -state-dir /var/lib/nexvia-api -web-dir /usr/share/nexvia/web -tls-auto $NEXVIA_API_EXTRA_ARGS
NoNewPrivileges=yes
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
AmbientCapabilities=CAP_NET_BIND_SERVICE
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
ReadWritePaths=/var/lib/nexvia-api
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

cat <<'EOF' > "$BASE_STAGE/lib/systemd/system/nexvia-console.service"
[Unit]
Description=Nexvia Local Trusted Console (D82 WAN/LAN Bind & Offline Rescue)
After=systemd-networkd.service nexvia-ctl.service nexvia-api.service
Conflicts=getty@tty1.service
Before=getty@tty1.service

[Service]
Type=simple
ExecStart=/usr/local/sbin/nexvia-console-launch
StandardInput=tty
StandardOutput=tty
StandardError=tty
TTYPath=/dev/tty1
TTYReset=yes
TTYVHangup=yes
Restart=always
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

cat <<'EOF' > "$BASE_STAGE/DEBIAN/conffiles"
/etc/default/nexvia-ctl
/etc/default/nexvia-api
/etc/systemd/journald.conf.d/90-nexvia.conf
/etc/systemd/sleep.conf.d/90-nexvia.conf
EOF

cat <<'EOF' > "$BASE_STAGE/DEBIAN/postinst"
#!/bin/sh
set -e

if ! getent group nexvia >/dev/null 2>&1; then
  addgroup --system nexvia >/dev/null
fi
if ! getent passwd nexvia >/dev/null 2>&1; then
  adduser --system --ingroup nexvia --no-create-home --home /nonexistent --shell /usr/sbin/nologin nexvia >/dev/null
fi

if ! getent group nexvia-dns >/dev/null 2>&1; then
  addgroup --system nexvia-dns >/dev/null
fi
if ! getent passwd nexvia-dns >/dev/null 2>&1; then
  adduser --system --ingroup nexvia-dns --no-create-home --home /nonexistent --shell /usr/sbin/nologin nexvia-dns >/dev/null
fi

mkdir -p /var/lib/nexvia/last-good /var/lib/nexvia/iplist /var/lib/nexvia/local-repo /var/cache/nexvia/components /var/lib/nexvia-api /run/nexvia /etc/nexvia/components /etc/nftables.d /etc/unbound/unbound.conf.d /etc/unbound/nexvia /etc/dnsdist /etc/ppp/peers /etc/chrony/conf.d
chown root:nexvia /var/lib/nexvia /run/nexvia
chmod 0750 /var/lib/nexvia /run/nexvia
chown root:root /var/lib/nexvia/last-good
chmod 0700 /var/lib/nexvia/last-good
chown -R nexvia:nexvia /var/lib/nexvia-api
chmod 0750 /var/lib/nexvia-api

# I04: Copy first-boot templates ONLY on fresh install ($2 empty) and ONLY when target file does not already exist
if [ -z "${2:-}" ]; then
  if [ ! -f /etc/systemd/network/10-nexvia-br_lan1.netdev ]; then
    cp -p /usr/share/nexvia/bootstrap/10-nexvia-br_lan1.netdev /etc/systemd/network/10-nexvia-br_lan1.netdev
  fi
  if [ ! -f /etc/systemd/network/20-nexvia-br_lan1.network ]; then
    cp -p /usr/share/nexvia/bootstrap/20-nexvia-br_lan1.network /etc/systemd/network/20-nexvia-br_lan1.network
  fi
  if [ ! -f /etc/dnsmasq.d/nexvia.conf ]; then
    cp -p /usr/share/nexvia/bootstrap/nexvia.conf /etc/dnsmasq.d/nexvia.conf
  fi
fi

# N3710-D03: Replace stock Debian port-53 dnsdist.conf with Nexvia 127.0.0.1:5354 bootstrap config (never overwrite user-managed Nexvia config)
if [ ! -f /etc/dnsdist/dnsdist.conf ] || ! grep -q "Managed by Nexvia" /etc/dnsdist/dnsdist.conf; then
  cp -p /usr/share/nexvia/bootstrap/dnsdist.conf /etc/dnsdist/dnsdist.conf
  chmod 0644 /etc/dnsdist/dnsdist.conf
fi
if [ ! -f /etc/unbound/unbound.conf.d/nexvia.conf ]; then
  cp -p /usr/share/nexvia/bootstrap/unbound-nexvia.conf /etc/unbound/unbound.conf.d/nexvia.conf
  chmod 0644 /etc/unbound/unbound.conf.d/nexvia.conf
fi

if [ -f /etc/nftables.conf ] && ! grep -q '/etc/nftables.d/\*.nft' /etc/nftables.conf; then
  printf '\ninclude "/etc/nftables.d/*.nft"\n' >> /etc/nftables.conf
fi

# CON-BOOT-FIX: Remove legacy --any --timeout=5 override so systemd-networkd-wait-online uses real RequiredForOnline semantics
rm -f /lib/systemd/system/systemd-networkd-wait-online.service.d/10-nexvia.conf

# Pre-warm fontconfig cache offline for FbTerm Chinese console rendering
if command -v fc-cache >/dev/null 2>&1; then
  fc-cache -s >/dev/null 2>&1 || true
fi

if [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload
  # A04: Prevent port-53/67 conflict if legacy Debian dnsmasq.service is installed alongside nexvia-dnsmasq.service
  if systemctl is-active --quiet dnsmasq.service 2>/dev/null || systemctl is-enabled --quiet dnsmasq.service 2>/dev/null; then
    systemctl disable --now dnsmasq.service
  fi
  systemctl enable systemd-networkd.service nftables.service unbound.service dnsdist.service chrony.service nexvia-dnsmasq.service nexvia-dns-association.service dnsdist@ingress.service nexvia-rescue-boot.service nexvia-ctl.service nexvia-api.service nexvia-console.service
  systemctl restart systemd-networkd.service
  # Fresh Debian dependencies may already be started with their stock DNS settings.
  # Reload the managed listeners in order before the LAN DHCP/DNS service is available.
  if [ -z "${2:-}" ]; then
    systemctl start nftables.service
    systemctl restart unbound.service
    systemctl restart dnsdist.service
  fi
  systemctl restart nexvia-dnsmasq.service nexvia-ctl.service nexvia-api.service
fi
exit 0
EOF
chmod 0755 "$BASE_STAGE/DEBIAN/postinst"

cat <<EOF > "$BASE_STAGE/DEBIAN/control"
Package: nexvia-base
Version: ${BASE_VER}
Section: net
Priority: optional
Architecture: amd64
Maintainer: Nexvia Project <nexvia@local>
X-Nexvia-Networkd-ACD-Version: 257.13-1~deb13u1
X-Nexvia-Networkd-ACD-SHA256: $(cut -d ' ' -f1 "$NETWORKD_ACD_DIR/SHA256SUMS")
Depends: systemd, libsystemd-shared, nftables, dnsmasq-base, unbound, dns-root-data, dnsdist, bind9-dnsutils, ppp, chrony, dbus, iproute2, iputils-ping, traceroute, conntrack, ethtool, tcpdump, adduser, fbterm, fonts-wqy-microhei, fontconfig
Description: Nexvia Debian 13 Autonomous Router Base System
 Standalone Debian 13 (trixie) amd64 router control plane, unprivileged HTTPS
 Web gateway, and offline rescue supervisor. Contains zero optional components.
EOF

chmod 0755 "$BASE_STAGE/DEBIAN"
dpkg-deb --root-owner-group --build "$BASE_STAGE" "$OUT_DIR/nexvia-base_${BASE_VER}_amd64.deb"
if [[ "$TARGET" == base ]]; then
  exit 0
fi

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
ExecStart=/usr/local/sbin/nexvia-omnia -socket-group nexvia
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

# --- 3. nexproxy (D3 Unified Optional Proxy Component replacing nexvia-omnia) ---
if [ -f "$WORK_DIR/bin/nexproxy" ]; then
  NEXPROXY_STAGE="$WORK_DIR/stage/nexproxy"
  mkdir -p "$NEXPROXY_STAGE/DEBIAN" \
           "$NEXPROXY_STAGE/usr/local/sbin" \
           "$NEXPROXY_STAGE/lib/systemd/system" \
           "$NEXPROXY_STAGE/usr/share/nexvia/apps/nexproxy" \
           "$NEXPROXY_STAGE/etc/nexvia/apps/nexproxy" \
           "$NEXPROXY_STAGE/var/lib/nexvia/apps/nexproxy"

  install -m 0755 "$WORK_DIR/bin/nexproxy" "$NEXPROXY_STAGE/usr/local/sbin/nexproxy"

  cat <<'EOF' > "$NEXPROXY_STAGE/lib/systemd/system/nexproxy.service"
[Unit]
Description=NexVia Independent NexProxy Proxy Component Daemon (D3)
After=nexvia-ctl.service

[Service]
Type=simple
ExecStart=/usr/local/sbin/nexproxy -socket-group nexvia -migrate-legacy=true
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

  cat <<EOF > "$NEXPROXY_STAGE/usr/share/nexvia/apps/nexproxy/app-manifest.json"
{
  "schema_version": "1.0",
  "contract_version": "1.0.0",
  "app_id": "nexproxy",
  "display_name": "NexProxy",
  "icon": "proxy",
  "summary": "独立代理应用（基于 sing-box 的二级分流与策略管理）",
  "version": "${OMNIA_VER}",
  "version_scheme": "deb",
  "publisher": { "id": "nexvia-official", "name": "NexVia Official", "license": "NexVia-Own + GPL-3.0-or-later" },
  "nexvia_compat": { "min_version": "0.12.0", "max_version": "<1.0.0", "arch": ["amd64"] },
  "deploy_type": "deb",
  "deb": {
    "package_name": "nexproxy",
    "systemd_unit": "nexproxy.service",
    "run_as_user": "nexproxy",
    "replaces_packages": ["nexvia-omnia"],
    "legacy_app_ids": ["omnia"]
  },
  "runtime": {
    "auto_start_default": false,
    "health_check": { "type": "uds", "target": "/run/nexvia/nexproxy.sock", "interval_sec": 15, "timeout_sec": 2 },
    "outbound_defaults": { "runtime": "direct_wan", "updater": "strict_proxy" }
  },
  "network": { "listeners": [], "default_wan_expose": false },
  "ui_entry": {
    "mode": "independent_webui",
    "menu_slot": "proxy",
    "service_endpoints": [{ "type": "uds", "address": "/run/nexvia/nexproxy.sock" }]
  },
  "capabilities": ["cap.proxy.level2_handoff", "cap.outbound.policy", "cap.health.report", "cap.logs.alerts"],
  "data": { "config_dir": "/etc/nexvia/apps/nexproxy", "data_dir": "/var/lib/nexvia/apps/nexproxy", "uninstall_keep_data_default": true }
}
EOF

  cat <<EOF > "$NEXPROXY_STAGE/DEBIAN/control"
Package: nexproxy
Version: ${OMNIA_VER}
Section: net
Priority: optional
Architecture: amd64
Maintainer: NexVia Project <nexvia@local>
Depends: iproute2
Replaces: nexvia-omnia
Conflicts: nexvia-omnia
Description: NexVia Independent Optional NexProxy Component (D3 Unified Identity)
 Independent optional proxy orchestration component implementing NexVia
 Contract v1.0.0 with isolated /var/lib/nexvia/apps/nexproxy storage and
 lossless pre-backed-up migration from legacy nexvia-omnia.
 Not installed by default; installed on-demand from ISO local component repo.
EOF

  chmod 0755 "$NEXPROXY_STAGE/DEBIAN"
  dpkg-deb --root-owner-group --build "$NEXPROXY_STAGE" "$OUT_DIR/nexproxy_${OMNIA_VER}_amd64.deb"
fi

echo "[nexvia-deb] Built packages:"
ls -lh "$OUT_DIR"/*.deb

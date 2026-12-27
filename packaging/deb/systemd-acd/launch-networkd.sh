#!/bin/sh
# Use the backport only with the matching Debian private-library ABI. A
# Debian security upgrade takes precedence without an apt pin or diversion.
set -eu
base=/usr/lib/nexvia/networkd-acd
stock=/usr/lib/systemd/systemd-networkd
version=$(cat "$base/SOURCE_VERSION" 2>/dev/null || true)

if [ -e /etc/nexvia/disable-networkd-acd-backport ]; then
    echo 'NexVia networkd ACD: operator rollback to Debian executable' >&2
elif [ -n "$version" ] &&
     [ "$(dpkg-query -W -f='${db:Status-Status} ${Version}' systemd 2>/dev/null || true)" = "installed $version" ] &&
     [ "$(dpkg-query -W -f='${db:Status-Status} ${Version}' libsystemd-shared 2>/dev/null || true)" = "installed $version" ] &&
     [ -x "$base/systemd-networkd" ] &&
     (cd "$base" && sha256sum -c --status SHA256SUMS); then
    echo "NexVia networkd ACD: backport active for Debian $version" >&2
    exec "$base/systemd-networkd" "$@"
else
    echo "NexVia networkd ACD: matching backport unavailable for installed Debian packages; using Debian executable; conflict recovery requires revalidation" >&2
fi

exec "$stock" "$@"

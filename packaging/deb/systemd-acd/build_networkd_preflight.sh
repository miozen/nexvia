#!/bin/bash
# Run in an isolated Debian trixie builder with the Debian systemd build
# dependencies, gpgv, debian-keyring, and patchelf installed.
set -euo pipefail

source_dir=$(realpath "${1:?Directory containing the authenticated Debian source package}")
output_dir=$(realpath "${2:?New output directory}")
patch_dir=$(cd "$(dirname "$0")" && pwd)
version=257.13-1~deb13u1

[[ $(dpkg --print-architecture) == amd64 ]]
[[ ! -e "$output_dir/systemd-networkd" ]]
mkdir -p "$output_dir"

(
    cd "$source_dir"
    sha256sum -c <<'SUMS'
1b3405d671a82d1e20c9d99f52d4336aafe8543b28d04e91b7f1f586d3a667c7  systemd_257.13-1~deb13u1.dsc
1eb7d5f9ff8a426ff880a3cded9ce819613ba8003ac5ddde9eca162f14ddabe7  systemd_257.13.orig.tar.gz
9c6e435d613b996efcdb3b7dd9a4cebaa745333a3f64dc722f3fad646f1fdc1a  systemd_257.13-1~deb13u1.debian.tar.xz
SUMS
    gpgv --keyring /usr/share/keyrings/debian-keyring.gpg "systemd_${version}.dsc"
)

build_root=$(mktemp -d)
trap 'status=$?; if (( status == 0 )); then rm -rf "$build_root"; else printf "Build workspace retained: %s\n" "$build_root" >&2; fi' EXIT
dpkg-source --no-check -x "$source_dir/systemd_${version}.dsc" "$build_root/systemd"
cd "$build_root/systemd"
patch -p1 --fuzz=0 < "$patch_dir/0001-networkd-dhcp4-pending-acd.patch"
patch -p1 --fuzz=0 < "$patch_dir/0002-dhcp4-decline-wire-format.patch"
patch -p1 --fuzz=0 < "$patch_dir/0003-dhcp4-decline-retry.patch"

export DEB_BUILD_PROFILES="nocheck nodoc"
export DEB_BUILD_OPTIONS="parallel=2 nocheck"
export DEBUGINFOD_URLS=""
export DEB_HOST_ARCH="$(dpkg-architecture -qDEB_HOST_ARCH)"
export DEB_VENDOR="$(dpkg-vendor --query Vendor)"
export DEB_SOURCE_PACKAGE_NAME="$(dpkg-parsechangelog -SSource)"
export DEB_SOURCE_PACKAGE_VERSION="$(dpkg-parsechangelog -SVersion)"
dpkg-checkbuilddeps -P nocheck,nodoc
debian/rules override_dh_auto_configure

build_dir="obj-$(dpkg-architecture -qDEB_HOST_GNU_TYPE)"
ninja -C "$build_dir" -j2 systemd-networkd test-dhcp-client
meson test -C "$build_dir" --no-rebuild --print-errorlogs test-dhcp-client

# Build only the native daemon. Match the original Debian executable's
# private-library search path and preserve the upstream/Debian version tag;
# nexvia-base packages the resulting artifact without replacing Debian files.
install -m 0755 "$build_dir/systemd-networkd" "$output_dir/systemd-networkd"
strip --strip-unneeded "$output_dir/systemd-networkd"
patchelf --set-rpath /usr/lib/x86_64-linux-gnu/systemd "$output_dir/systemd-networkd"
readelf -d "$output_dir/systemd-networkd"
(
    cd "$output_dir"
    sha256sum systemd-networkd > SHA256SUMS
    cat SHA256SUMS
)
printf '%s\n' "$version" > "$output_dir/SOURCE_VERSION"
(
    cd "$patch_dir"
    sha256sum 0001-networkd-dhcp4-pending-acd.patch 0002-dhcp4-decline-wire-format.patch 0003-dhcp4-decline-retry.patch
) > "$output_dir/PATCHES.sha256"
install -m 0644 debian/copyright "$output_dir/debian-copyright"

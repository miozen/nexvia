#!/usr/bin/env bash
# Nexvia Debian 13 (trixie) amd64 Offline Custom ISO Recipe (R5).
# Embeds preseed-nexvia.cfg, injects preseed/file=/cdrom/preseed.cfg into GRUB & ISOLINUX,
# and embeds /nexvia-repo/ (nexvia-base + optional nexvia-omnia) using xorriso.
set -euo pipefail

BASE_ISO="${1:?Usage: build_iso_recipe.sh <debian-13-amd64.iso> <repo-dir> <out-iso>}"
REPO_DIR="${2:?Missing local repo dir}"
OUT_ISO="${3:?Missing output ISO path}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PRESEED="$SCRIPT_DIR/preseed-nexvia.cfg"

# Pre-build safety checks (SYS-07 interactive disk selection, D76/SYS-09 no default SSH)
if grep -qE 'partman/confirm boolean true|confirm_write_new_label boolean true|partman/confirm_nooverwrite boolean true' "$PRESEED"; then
  echo "ERROR: preseed violates SYS-07 (auto-confirm disk wipe is forbidden)" >&2
  exit 1
fi
if grep -qE 'tasksel/first.*ssh-server' "$PRESEED"; then
  echo "ERROR: preseed violates D76/SYS-09 (ssh-server must NOT be installed by default)" >&2
  exit 1
fi

command -v xorriso >/dev/null 2>&1 || { echo "ERROR: xorriso not installed"; exit 1; }
[ -f "$BASE_ISO" ] || { echo "ERROR: base ISO not found: $BASE_ISO"; exit 1; }
[ -f "$REPO_DIR/repo-manifest.json" ] || { echo "ERROR: repo-manifest.json missing in $REPO_DIR"; exit 1; }
[ -f "$REPO_DIR/SHA256SUMS" ] || { echo "ERROR: SHA256SUMS missing in $REPO_DIR"; exit 1; }

[ -f "$REPO_DIR/Release" ] || { echo "ERROR: Release missing in $REPO_DIR" >&2; exit 1; }

(cd "$REPO_DIR" && sha256sum -c SHA256SUMS >/dev/null)

WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

EXTRA_MAPS=()

# I02: MANDATORY UEFI GRUB boot injection (fail-closed; never skip silently!)
if ! xorriso -osirrox on -indev "$BASE_ISO" -extract /boot/grub/grub.cfg "$WORK_DIR/grub.cfg" 2>/dev/null; then
  echo "ERROR: I02 failed to extract /boot/grub/grub.cfg from base ISO $BASE_ISO" >&2
  exit 1
fi
chmod u+w "$WORK_DIR/grub.cfg"
cat <<'EOF' > "$WORK_DIR/grub.cfg.new"
set default=0
set timeout=5

menuentry 'NexVia 离线安装（简体中文 · 交互选择系统盘）' {
    set background_color=black
    linux    /install.amd/vmlinuz vga=788 locale=zh_CN.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg --- quiet
    initrd   /install.amd/initrd.gz
}

menuentry 'NexVia Offline Installer (English Fallback / Interactive Disk Selection)' {
    set background_color=black
    linux    /install.amd/vmlinuz vga=788 locale=en_US.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg --- quiet
    initrd   /install.amd/initrd.gz
}

menuentry 'NexVia 离线安装（串口控制台 ttyS0 / Serial Console）' {
    set background_color=black
    linux    /install.amd/vmlinuz console=ttyS0,115200n8 DEBIAN_FRONTEND=text locale=en_US.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg --- quiet
    initrd   /install.amd/initrd.gz
}

menuentry 'NexVia 救援模式（Debian Rescue Mode）' {
    set background_color=black
    linux    /install.amd/vmlinuz vga=788 rescue/enable=true --- quiet
    initrd   /install.amd/initrd.gz
}

EOF
cat "$WORK_DIR/grub.cfg" >> "$WORK_DIR/grub.cfg.new"
mv "$WORK_DIR/grub.cfg.new" "$WORK_DIR/grub.cfg"
EXTRA_MAPS+=(-map "$WORK_DIR/grub.cfg" /boot/grub/grub.cfg)

# I02: MANDATORY Legacy BIOS ISOLINUX boot injection (fail-closed; never skip silently!)
if ! xorriso -osirrox on -indev "$BASE_ISO" -extract /isolinux/txt.cfg "$WORK_DIR/txt.cfg" 2>/dev/null; then
  echo "ERROR: I02 failed to extract /isolinux/txt.cfg from base ISO $BASE_ISO" >&2
  exit 1
fi
chmod u+w "$WORK_DIR/txt.cfg"
cat <<'EOF' > "$WORK_DIR/txt.cfg.new"
default nexvia
label nexvia
	menu label ^NexVia Debian 13 Offline Installer (zh_CN / Interactive Disk Selection)
	menu default
	kernel /install.amd/vmlinuz
	append vga=788 initrd=/install.amd/initrd.gz locale=zh_CN.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg --- quiet
label nexvia-en
	menu label NexVia Debian 13 Offline Installer (^English Fallback)
	kernel /install.amd/vmlinuz
	append vga=788 initrd=/install.amd/initrd.gz locale=en_US.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg --- quiet
label nexvia-serial
	menu label NexVia Debian 13 Offline Installer (^Serial Console ttyS0)
	kernel /install.amd/vmlinuz
	append console=ttyS0,115200n8 DEBIAN_FRONTEND=text initrd=/install.amd/initrd.gz locale=en_US.UTF-8 keymap=us priority=high preseed/file=/cdrom/preseed.cfg --- quiet
label nexvia-rescue
	menu label NexVia ^Rescue Mode (Debian Rescue)
	kernel /install.amd/vmlinuz
	append vga=788 initrd=/install.amd/initrd.gz rescue/enable=true --- quiet
EOF
sed 's/^\s*menu default//' "$WORK_DIR/txt.cfg" >> "$WORK_DIR/txt.cfg.new"
mv "$WORK_DIR/txt.cfg.new" "$WORK_DIR/txt.cfg"
EXTRA_MAPS+=(-map "$WORK_DIR/txt.cfg" /isolinux/txt.cfg)

rm -f "$OUT_ISO" "${OUT_ISO}.sha256"
xorriso -indev "$BASE_ISO" -outdev "$OUT_ISO" \
  -map "$PRESEED" /preseed.cfg \
  -map "$REPO_DIR" /nexvia-repo \
  "${EXTRA_MAPS[@]}" \
  -boot_image any replay

# I02: Readback verification of both UEFI and Legacy boot entries inside the built ISO
xorriso -osirrox on -indev "$OUT_ISO" -extract /boot/grub/grub.cfg "$WORK_DIR/verify_grub.cfg" 2>/dev/null
xorriso -osirrox on -indev "$OUT_ISO" -extract /isolinux/txt.cfg "$WORK_DIR/verify_txt.cfg" 2>/dev/null
grep -q 'preseed/file=/cdrom/preseed.cfg' "$WORK_DIR/verify_grub.cfg" || { echo "ERROR: UEFI grub.cfg verification failed" >&2; exit 1; }
grep -q 'preseed/file=/cdrom/preseed.cfg' "$WORK_DIR/verify_txt.cfg" || { echo "ERROR: Legacy txt.cfg verification failed" >&2; exit 1; }

sha256sum "$OUT_ISO" > "${OUT_ISO}.sha256"
echo "[nexvia-iso] Built & verified offline ISO (UEFI+Legacy): $OUT_ISO"
cat "${OUT_ISO}.sha256"

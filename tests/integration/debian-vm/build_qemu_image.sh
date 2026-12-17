#!/usr/bin/env bash
# Reproducibly build the pinned QEMU/KVM runner image if not already present locally.
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
IMAGE="${NEXVIA_QEMU_IMAGE:-nexvia-iso-qemu:trixie}"

echo "[build_qemu_image] Building $IMAGE from $DIR/Dockerfile.qemu..."
docker build -f "$DIR/Dockerfile.qemu" -t "$IMAGE" "$DIR"
IMG_ID="$(docker image inspect -f '{{.Id}}' "$IMAGE")"
echo "FIX00_QEMU_IMAGE_BUILT: $IMAGE ($IMG_ID)"

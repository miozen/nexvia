#!/usr/bin/env bash
# PoC-03V/H root preparation helper for N3710 (nexvia-lab, Debian 13 amd64).
# Installs unbound, dnsdist, nodejs (disabling default unbound/dnsdist systemd units
# so port 53 on the host stays untouched) and pulls sliamb/paopaodns:latest with
# digest logging. Never touches enp4s0 (10.10.10.107) or J4125.
set -euo pipefail

if [[ "$(id -u)" -ne 0 ]]; then
  echo "ERROR: must run as root (sudo bash ~/nexvia-lab/staging/prep_poc03_root.sh)" >&2
  exit 1
fi

if ! grep -q "trixie" /etc/os-release; then
  echo "ERROR: expected Debian 13 (trixie)" >&2
  exit 1
fi

if ! ip -br link show enp4s0 | grep -q "UP"; then
  echo "ERROR: management interface enp4s0 is not UP" >&2
  exit 1
fi

echo "[nexvia-poc03-prep] Preflight OK: Debian 13 (trixie), enp4s0 UP."

export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y --no-install-recommends unbound dnsdist nodejs

# Disable default systemd services so host port 53 and DNS remain untouched;
# PoC-03V/H launches isolated per-test instances with explicit configs.
systemctl disable --now unbound.service unbound-resolvconf.service dnsdist.service 2>/dev/null || true

echo "[nexvia-poc03-prep] Installed Debian packages:"
dpkg-query -W -f='  ${Package}\t${Version}\n' unbound dnsdist nodejs dnsmasq-base chrony docker.io docker-cli

echo "[nexvia-poc03-prep] Pulling Docker image public.ecr.aws/sliamb/paopaodns:latest (official ECR mirror, GPL-3.0)..."
docker pull public.ecr.aws/sliamb/paopaodns:latest
docker tag public.ecr.aws/sliamb/paopaodns:latest sliamb/paopaodns:latest

mkdir -p /var/backups/nexvia-baseline
docker image inspect public.ecr.aws/sliamb/paopaodns:latest \
  --format 'ImageId={{.Id}} RepoDigests={{json .RepoDigests}} Created={{.Created}}' \
  | tee /var/backups/nexvia-baseline/poc03-paopaodns-digest.txt

echo "[nexvia-poc03-prep] Port 53 check (must not be hijacked by unbound/dnsdist):"
ss -tulnp | grep -E ':53\b' || echo "  (no listener on :53 - clean)"

echo "[nexvia-poc03-prep] Management interface enp4s0 status:"
ip -br addr show enp4s0

echo "[nexvia-poc03-prep] DONE. Next run: sudo python3 ~/nexvia-lab/staging/run_poc03_vh.py"

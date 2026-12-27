#!/usr/bin/env bash
# Builds an offline local component & dependency repository (/opt/nexvia-repo) for embedding
# inside the Nexvia Debian 13 (trixie) amd64 custom ISO (L4-Full / I01).
set -euo pipefail

DEB_DIR="${1:-/tmp/nexvia-m5-debs}"
REPO_DIR="${2:-/tmp/nexvia-m5-repo}"
DEPS_DIR="${3:-}"

rm -rf "$REPO_DIR/pool"
mkdir -p "$REPO_DIR/pool"
cp -f "$DEB_DIR"/*.deb "$REPO_DIR/pool/"

if [ -n "$DEPS_DIR" ] && [ -d "$DEPS_DIR" ]; then
  mkdir -p "$REPO_DIR/pool/deps"
  find "$DEPS_DIR" -maxdepth 1 -type f -name '*.deb' -exec cp -f {} "$REPO_DIR/pool/deps/" \;
fi

python3 - "$REPO_DIR" <<'PY'
import email.utils, gzip, hashlib, json, os, subprocess, sys

repo_dir = sys.argv[1]
pool_dir = os.path.join(repo_dir, "pool")

deb_relpaths = []
for root, _, files in os.walk(pool_dir):
    for f in sorted(files):
        if f.endswith(".deb"):
            rel = os.path.relpath(os.path.join(root, f), repo_dir).replace("\\", "/")
            deb_relpaths.append(rel)
deb_relpaths.sort()
assert deb_relpaths, "no .deb files found in pool"

packages_stanzas = []
sha_lines = []
artifacts = []
dep_count = 0
dependency_versions = {}
networkd_acd_version = None

for rel in deb_relpaths:
    full = os.path.join(repo_dir, rel)
    raw = open(full, "rb").read()
    sha256 = hashlib.sha256(raw).hexdigest()
    size = len(raw)
    ctrl = subprocess.check_output(["dpkg-deb", "--field", full], text=True).strip()
    stanza = f"{ctrl}\nFilename: {rel}\nSize: {size}\nSHA256: {sha256}\n"
    packages_stanzas.append(stanza)
    sha_lines.append(f"{sha256}  {rel}")

    fields = {}
    for line in ctrl.splitlines():
        if ":" in line and not line.startswith(" "):
            k, v = line.split(":", 1)
            fields[k.strip()] = v.strip()
    pkg = fields.get("Package", os.path.basename(rel))
    if rel.startswith("pool/deps/"):
        dep_count += 1
        dependency_versions.setdefault(pkg, set()).add(fields.get("Version"))
        continue
    if pkg == "nexvia-base":
        networkd_acd_version = fields.get("X-Nexvia-Networkd-ACD-Version")
    deps = [d.strip() for d in fields.get("Depends", "").split(",") if d.strip()]
    is_omnia = (pkg == "nexvia-omnia")
    artifacts.append({
        "package": pkg,
        "version": fields.get("Version", "0.0.0"),
        "arch": fields.get("Architecture", "amd64"),
        "filename": rel,
        "sha256": sha256,
        "size_bytes": size,
        "optional": pkg != "nexvia-base",
        "release_status": "preview_unverified_prf04" if is_omnia else "l4_full_candidate",
        "verified_for_production": False,
        "depends": deps,
    })

# The offline installation must contain the ABI for which its ACD repair
# was built. Do not pin subsequent Debian upgrades on the installed system.
if networkd_acd_version and os.path.isdir(os.path.join(pool_dir, "deps")):
    for package in ("systemd", "libsystemd-shared"):
        if dependency_versions.get(package) != {networkd_acd_version}:
            raise SystemExit(f"Offline ACD ABI mismatch: {package} must be {networkd_acd_version}")

pkg_text = "\n".join(packages_stanzas) + "\n"
with open(os.path.join(repo_dir, "Packages"), "w", encoding="utf-8") as f:
    f.write(pkg_text)
with gzip.open(os.path.join(repo_dir, "Packages.gz"), "wb") as f:
    f.write(pkg_text.encode("utf-8"))
with open(os.path.join(repo_dir, "SHA256SUMS"), "w", encoding="utf-8") as f:
    f.write("\n".join(sha_lines) + "\n")

git_sha = "unknown"
try:
    git_sha = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True, stderr=subprocess.DEVNULL).strip()
except Exception:
    pass

manifest = {
    "schema_version": 2,
    "debian_release": "trixie",
    "git_commit": git_sha,
    "base_offline_ready": True,
    "offline_dep_packages": dep_count,
    "optional_default_installed": False,
    "dual_targets": ["N3710", "J4125"],
    "artifacts": artifacts,
}
with open(os.path.join(repo_dir, "repo-manifest.json"), "w", encoding="utf-8") as f:
    json.dump(manifest, f, indent=2)
    f.write("\n")

# I01: Generate APT Release metadata with SHA256 index for offline repository verification
release_lines = [
    "Origin: Nexvia",
    "Label: Nexvia Local Offline Repo",
    "Suite: trixie",
    "Codename: trixie",
    f"Date: {email.utils.formatdate(usegmt=True)}",
    "Architectures: amd64",
    "Components: main",
    "SHA256:",
]
for rel_file in ["Packages", "Packages.gz", "repo-manifest.json", "SHA256SUMS"]:
    p = os.path.join(repo_dir, rel_file)
    data = open(p, "rb").read()
    release_lines.append(f" {hashlib.sha256(data).hexdigest()} {len(data):16d} {rel_file}")
with open(os.path.join(repo_dir, "Release"), "w", encoding="utf-8") as f:
    f.write("\n".join(release_lines) + "\n")

print(f"[nexvia-repo] Generated offline local repo at {repo_dir} ({len(artifacts)} nexvia pkgs + {dep_count} offline Debian deps, Release + manifest v2)")
PY

#!/usr/bin/env bash
# Builds an offline local component repository (/opt/nexvia-repo) for embedding
# inside the Nexvia Debian 13 (trixie) amd64 custom ISO (M5).
set -euo pipefail

DEB_DIR="${1:-/tmp/nexvia-m5-debs}"
REPO_DIR="${2:-/tmp/nexvia-m5-repo}"

mkdir -p "$REPO_DIR/pool"
cp -f "$DEB_DIR"/*.deb "$REPO_DIR/pool/"

python3 - "$REPO_DIR" <<'PY'
import gzip, hashlib, json, os, subprocess, sys

repo_dir = sys.argv[1]
pool_dir = os.path.join(repo_dir, "pool")
debs = sorted(f for f in os.listdir(pool_dir) if f.endswith(".deb"))
assert debs, "no .deb files found in pool"

packages_stanzas = []
sha_lines = []
artifacts = []

for name in debs:
    full = os.path.join(pool_dir, name)
    raw = open(full, "rb").read()
    sha256 = hashlib.sha256(raw).hexdigest()
    size = len(raw)
    ctrl = subprocess.check_output(["dpkg-deb", "--field", full], text=True).strip()
    stanza = f"{ctrl}\nFilename: pool/{name}\nSize: {size}\nSHA256: {sha256}\n"
    packages_stanzas.append(stanza)
    sha_lines.append(f"{sha256}  pool/{name}")

    fields = {}
    for line in ctrl.splitlines():
        if ":" in line and not line.startswith(" "):
            k, v = line.split(":", 1)
            fields[k.strip()] = v.strip()
    pkg = fields.get("Package", name)
    deps = [d.strip() for d in fields.get("Depends", "").split(",") if d.strip()]
    artifacts.append({
        "package": pkg,
        "version": fields.get("Version", "0.0.0"),
        "arch": fields.get("Architecture", "amd64"),
        "filename": f"pool/{name}",
        "sha256": sha256,
        "size_bytes": size,
        "optional": pkg != "nexvia-base",
        "depends": deps,
    })

pkg_text = "\n".join(packages_stanzas) + "\n"
with open(os.path.join(repo_dir, "Packages"), "w", encoding="utf-8") as f:
    f.write(pkg_text)
with gzip.open(os.path.join(repo_dir, "Packages.gz"), "wb") as f:
    f.write(pkg_text.encode("utf-8"))
with open(os.path.join(repo_dir, "SHA256SUMS"), "w", encoding="utf-8") as f:
    f.write("\n".join(sha_lines) + "\n")

manifest = {
    "schema_version": 1,
    "debian_release": "trixie",
    "base_offline_ready": True,
    "optional_default_installed": False,
    "dual_targets": ["N3710-64GB", "J4125-16GB"],
    "artifacts": artifacts,
}
with open(os.path.join(repo_dir, "repo-manifest.json"), "w", encoding="utf-8") as f:
    json.dump(manifest, f, indent=2)
    f.write("\n")

print(f"[nexvia-repo] Generated offline local repo at {repo_dir} ({len(artifacts)} packages)")
PY

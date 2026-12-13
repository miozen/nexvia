#!/usr/bin/env python3
"""WSL2 <-> N3710 (nexvia-lab) SSH/SCP round-trip staging and G0-V/H evidence collector."""

from __future__ import annotations

import argparse
import hashlib
import os
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent.parent
N3710_DIR = Path(__file__).resolve().parent
DEFAULT_EVIDENCE_DIR = REPO_ROOT / "evidence" / "poc-00c-h"

DEFAULT_HOST = os.environ.get("NEXVIA_LAB_HOST", "10.10.10.107")
DEFAULT_USER = os.environ.get("NEXVIA_LAB_USER", "miozen")
DEFAULT_KEY = Path(os.environ.get("NEXVIA_LAB_KEY", str(Path.home() / ".ssh" / "id_ed25519_nexvia")))
REMOTE_STAGING = "~/nexvia-lab/staging"

STAGE_FILES = [
    "probe_lab.py",
    "prep_host_root.sh",
    "dhcpv6_pd_sim.py",
    "run_poc01_vh.py",
    "run_poc02_vh.py",
    "prep_poc03_root.sh",
    "run_poc03_vh.py",
    "run_poc04_vh.py",
    "run_poc05_vh.py",
]


def _sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def _ssh_cmd(host: str, user: str, key: Path) -> list[str]:
    return [
        "ssh",
        "-i",
        str(key),
        "-o",
        "BatchMode=yes",
        "-o",
        "StrictHostKeyChecking=yes",
        "-o",
        "ConnectTimeout=10",
        f"{user}@{host}",
    ]


def _scp_cmd(key: Path) -> list[str]:
    return [
        "scp",
        "-i",
        str(key),
        "-o",
        "BatchMode=yes",
        "-o",
        "StrictHostKeyChecking=yes",
        "-o",
        "ConnectTimeout=10",
    ]


def main() -> int:
    parser = argparse.ArgumentParser(description="Stage PoC-00C-H tools onto N3710 and collect baseline evidence.")
    parser.add_argument("--host", default=DEFAULT_HOST)
    parser.add_argument("--user", default=DEFAULT_USER)
    parser.add_argument("--key", type=Path, default=DEFAULT_KEY)
    parser.add_argument("--evidence-dir", type=Path, default=DEFAULT_EVIDENCE_DIR)
    parser.add_argument("--baseline-name", default="nexvia-lab-baseline")
    args = parser.parse_args()

    if not args.key.is_file():
        print(f"ERROR: SSH key not found: {args.key}", file=sys.stderr)
        return 1

    args.evidence_dir.mkdir(parents=True, exist_ok=True)

    # 1. Generate local SHA256SUMS.staging manifest
    manifest_lines = []
    local_paths: list[Path] = []
    for name in STAGE_FILES:
        p = N3710_DIR / name
        manifest_lines.append(f"{_sha256_file(p)}  {name}")
        local_paths.append(p)
    manifest_path = N3710_DIR / "SHA256SUMS.staging"
    manifest_path.write_text("\n".join(manifest_lines) + "\n", encoding="utf-8")
    local_paths.append(manifest_path)

    ssh_base = _ssh_cmd(args.host, args.user, args.key)
    scp_base = _scp_cmd(args.key)

    # 2. Ensure remote staging directory exists
    subprocess.run(
        ssh_base + [f"mkdir -p {REMOTE_STAGING} ~/nexvia-lab/evidence"],
        check=True,
    )

    # 3. Copy payload + manifest to remote staging
    subprocess.run(
        scp_base + [str(p) for p in local_paths] + [f"{args.user}@{args.host}:{REMOTE_STAGING}/"],
        check=True,
    )

    # 4. Verify SHA256 on remote, run dry-run prep check & read-only probe
    remote_cmd = (
        f"cd {REMOTE_STAGING} && "
        "sha256sum -c SHA256SUMS.staging && "
        "chmod +x probe_lab.py prep_host_root.sh dhcpv6_pd_sim.py run_poc01_vh.py run_poc02_vh.py prep_poc03_root.sh run_poc03_vh.py run_poc04_vh.py run_poc05_vh.py && "
        "bash prep_host_root.sh --dry-run && "
        "python3 probe_lab.py "
        f"--json-out ~/nexvia-lab/evidence/{args.baseline_name}.json "
        f"--md-out ~/nexvia-lab/evidence/{args.baseline_name}.md"
    )
    probe_proc = subprocess.run(ssh_base + [remote_cmd], check=True, capture_output=True, text=True)
    print(probe_proc.stdout.strip())

    # 5. Retrieve JSON & Markdown baseline evidence back to WSL repo evidence/poc-00c-h/
    subprocess.run(
        scp_base
        + [
            f"{args.user}@{args.host}:~/nexvia-lab/evidence/{args.baseline_name}.json",
            f"{args.user}@{args.host}:~/nexvia-lab/evidence/{args.baseline_name}.md",
            str(args.evidence_dir) + "/",
        ],
        check=True,
    )
    print(f"Evidence retrieved into {args.evidence_dir}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

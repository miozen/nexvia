#!/usr/bin/env python3
"""Minimal repository documentation and initial-import baseline verification.

Separates two independent concerns:
1. Initial import baseline traceability (`baseline` mode):
   - Verifies the historical import commit exists in Git.
   - Verifies working-tree `SHA256SUMS` matches the import commit's `SHA256SUMS`
     (ensuring `SHA256SUMS` is preserved and never regenerated on routine edits).
   - Verifies all 24 blobs at the initial import commit match `SHA256SUMS`.
2. Current repository documentation & prototype checks (`current` mode):
   - Verifies required repository files exist.
   - Verifies preserved historical archive files (`docs/history/*`) remain intact.
   - Verifies UTF-8 encoding, secret patterns, relative Markdown links, and
     HTML prototype structure / inline JS syntax (`node --check`).
   - Allows ongoing maintenance of living documents (DECISIONS, DEVELOPMENT,
     POC_PLAN, TECHNICAL_SELECTION, TECHNICAL_VALIDATION, ARCHITECTURE, AGENTS,
     CURRENT_PLAN, HANDOFF, README, etc.) without failing baseline checks.

Scope notice: documentation/baseline integrity only; does NOT validate business
logic, browser rendering, or any of the 66 PoC network/hardware tests.
"""

from __future__ import annotations

import argparse
import hashlib
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

DEFAULT_ROOT = Path(__file__).resolve().parent.parent
DEFAULT_BASELINE_REF = "1c896eb2b59af6e07ee6c1b5b9c54a6e80f275ab"

REQUIRED_FILES = [
    "AGENTS.md",
    "README.md",
    "SHA256SUMS",
    ".gitignore",
    ".github/workflows/docs-check.yml",
    "scripts/check_docs.py",
    "tests/test_check_docs.py",
    "docs/ACCEPTANCE_CRITERIA.md",
    "docs/ARCHITECTURE.md",
    "docs/CURRENT_PLAN.md",
    "docs/DECISIONS.md",
    "docs/DEVELOPMENT.md",
    "docs/FEATURE_MAP.md",
    "docs/HANDOFF.md",
    "docs/LOCAL_ENV_AUDIT.md",
    "docs/POC_PLAN.md",
    "docs/POC_VALIDATION_MATRIX.md",
    "docs/PRODUCT_REQUIREMENTS.md",
    "docs/REFERENCES.md",
    "docs/TECHNICAL_SELECTION.md",
    "docs/TECHNICAL_VALIDATION.md",
    "docs/UI_SPECIFICATION.md",
    "docs/history/UI-01_HANDOFF.md",
    "docs/history/私人软路由_产品需求与决策记录.md",
    "docs/prototypes/UI-P01_README.md",
    "docs/prototypes/UI-P01_全局界面原型.html",
    "docs/prototypes/UI-P02_README.md",
    "docs/prototypes/UI-P02_基础网络原型.html",
    "docs/prototypes/UI-P03_REVIEW.md",
    "docs/prototypes/UI-P03_全量界面原型.html",
]

# Original historical archives preserved untouched per PoC-00B-R rules.
PRESERVED_HISTORY_PREFIX = "docs/history/"

EXPECTED_T_IDS = (
    [f"T01-{i:02d}" for i in range(1, 13)]
    + [f"T02-{i:02d}" for i in range(1, 14)]
    + [f"T03-{i:02d}" for i in range(1, 13)]
    + [f"T04-{i:02d}" for i in range(1, 15)]
    + [f"T05-{i:02d}" for i in range(1, 16)]
)

SECRET_PATTERNS = [
    ("private_key", re.compile(r"-----BEGIN [A-Z ]*PRIVATE KEY-----")),
    ("github_pat", re.compile(r"github_pat_[A-Za-z0-9_]{20,}")),
    ("github_token", re.compile(r"gh[pousr]_[A-Za-z0-9]{20,}")),
    ("aws_access_key", re.compile(r"AKIA[0-9A-Z]{16}")),
]

LINK_RE = re.compile(r"\[[^\]]+\]\(([^)]+)\)")
SCRIPT_RE = re.compile(r"<script[^>]*>(.*?)</script>", re.S | re.I)


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def parse_sha256sums(sums_path: Path, errors: list[str]) -> list[tuple[str, str]]:
    if not sums_path.is_file():
        errors.append("Missing SHA256SUMS")
        return []
    entries: list[tuple[str, str]] = []
    seen_paths: set[str] = set()
    try:
        content = sums_path.read_text(encoding="utf-8")
    except UnicodeDecodeError as exc:
        errors.append(f"SHA256SUMS is not valid UTF-8: {exc}")
        return []
    for lineno, raw in enumerate(content.splitlines(), 1):
        line = raw.strip()
        if not line:
            continue
        parts = line.split("  ", 1)
        if len(parts) != 2 or not re.fullmatch(r"[0-9a-f]{64}", parts[0]):
            errors.append(f"Invalid SHA256SUMS line {lineno}: {raw}")
            continue
        expected_hash, rel = parts
        if rel in seen_paths:
            errors.append(f"Duplicate SHA256SUMS entry at line {lineno}: {rel}")
            continue
        seen_paths.add(rel)
        entries.append((expected_hash, rel))
    if not entries:
        errors.append("SHA256SUMS contains no valid entries")
    return entries


def check_required_files(root: Path, errors: list[str]) -> None:
    for rel in REQUIRED_FILES:
        if not (root / rel).is_file():
            errors.append(f"Missing required file: {rel}")


def check_validation_matrix_ids(root: Path, errors: list[str]) -> int:
    matrix_path = root / "docs" / "POC_VALIDATION_MATRIX.md"
    if not matrix_path.is_file():
        return 0
    try:
        text = matrix_path.read_text(encoding="utf-8")
    except UnicodeDecodeError:
        return 0
    present = set(re.findall(r"\bT0[1-5]-\d{2}\b", text))
    missing = [tid for tid in EXPECTED_T_IDS if tid not in present]
    if missing:
        errors.append(
            "docs/POC_VALIDATION_MATRIX.md missing T-IDs: " + ", ".join(missing)
        )
    extra = sorted(present - set(EXPECTED_T_IDS))
    if extra:
        errors.append(
            "docs/POC_VALIDATION_MATRIX.md contains unexpected T-IDs: " + ", ".join(extra)
        )
    return len(present & set(EXPECTED_T_IDS))


def check_preserved_history(
    root: Path, entries: list[tuple[str, str]], errors: list[str]
) -> int:
    checked = 0
    for expected_hash, rel in entries:
        if not rel.startswith(PRESERVED_HISTORY_PREFIX):
            continue
        target = root / rel
        if not target.is_file():
            errors.append(f"Preserved historical archive missing: {rel}")
            continue
        actual_hash = sha256_file(target)
        if actual_hash != expected_hash:
            errors.append(
                f"Preserved historical archive modified: {rel} "
                f"(expected {expected_hash}, got {actual_hash})"
            )
        checked += 1
    return checked


def iter_repo_text_files(root: Path) -> list[Path]:
    files: list[Path] = []
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames[:] = [
            d for d in sorted(dirnames)
            if d not in {".git", "node_modules", "dist", ".vite", "__pycache__"}
        ]
        for fn in sorted(filenames):
            p = Path(dirpath) / fn
            if p.suffix in {".md", ".html", ".yml", ".yaml", ".py", ".sh"} or fn in {
                "SHA256SUMS",
                ".gitignore",
            }:
                files.append(p)
    return files


def check_text_and_secrets(root: Path, files: list[Path], errors: list[str]) -> None:
    for path in files:
        rel = path.relative_to(root).as_posix()
        try:
            text = path.read_text(encoding="utf-8")
        except UnicodeDecodeError as exc:
            errors.append(f"Non-UTF-8 file {rel}: {exc}")
            continue
        # Do not self-flag regex definitions inside test/check scripts unless real secret
        if rel in {"scripts/check_docs.py", "tests/test_check_docs.py"}:
            continue
        for name, pat in SECRET_PATTERNS:
            if pat.search(text):
                errors.append(f"Potential secret ({name}) detected in {rel}")


def check_markdown_links(root: Path, files: list[Path], errors: list[str]) -> int:
    checked = 0
    for path in files:
        if path.suffix != ".md":
            continue
        rel = path.relative_to(root).as_posix()
        try:
            text = path.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            # Already reported by check_text_and_secrets.
            continue
        for m in LINK_RE.finditer(text):
            target = m.group(1).strip()
            if not target or target.startswith(("http://", "https://", "mailto:", "#")):
                continue
            file_part = target.split("#", 1)[0].strip()
            if not file_part:
                continue
            resolved = (path.parent / file_part).resolve()
            if not resolved.exists():
                errors.append(f"Broken relative Markdown link in {rel}: {target}")
            checked += 1
    return checked


def check_html_prototypes(root: Path, errors: list[str]) -> int:
    node_bin = shutil.which("node")
    if not node_bin:
        errors.append("Missing required syntax checker 'node' for HTML prototype JS validation")
        return 0
    proto_dir = root / "docs" / "prototypes"
    html_files = sorted(proto_dir.glob("*.html"))
    if not html_files:
        errors.append("No HTML prototype files found under docs/prototypes/")
        return 0
    for hf in html_files:
        rel = hf.relative_to(root).as_posix()
        try:
            html = hf.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            # Already reported by check_text_and_secrets.
            continue
        lower = html.lower()
        if "<!doctype html>" not in lower or "</html>" not in lower:
            errors.append(f"Malformed HTML structure in {rel}")
        scripts = SCRIPT_RE.findall(html)
        if not scripts:
            errors.append(f"Expected script block missing in {rel}")
            continue
        for idx, sc in enumerate(scripts):
            with tempfile.NamedTemporaryFile(
                "w", suffix=".js", delete=False, encoding="utf-8"
            ) as tf:
                tf.write(sc)
                tmp_path = tf.name
            try:
                res = subprocess.run(
                    [node_bin, "--check", tmp_path],
                    capture_output=True,
                    text=True,
                    check=False,
                )
                if res.returncode != 0:
                    errors.append(
                        f"JS syntax error in {rel} script #{idx}: {res.stderr.strip()}"
                    )
            finally:
                os.unlink(tmp_path)
    return len(html_files)


def git_cat_blob(root: Path, ref: str, rel: str) -> bytes | None:
    res = subprocess.run(
        ["git", "-C", str(root), "cat-file", "blob", f"{ref}:{rel}"],
        capture_output=True,
        check=False,
    )
    if res.returncode != 0:
        return None
    return res.stdout


def check_import_baseline(
    root: Path,
    baseline_ref: str,
    entries: list[tuple[str, str]],
    errors: list[str],
) -> int:
    if not (root / ".git").exists():
        errors.append(f"Git metadata missing under {root}; cannot verify baseline commit {baseline_ref}")
        return 0

    commit_check = subprocess.run(
        ["git", "-C", str(root), "cat-file", "-e", f"{baseline_ref}^{{commit}}"],
        capture_output=True,
        text=True,
        check=False,
    )
    if commit_check.returncode != 0:
        errors.append(
            f"Initial import baseline commit not found in git history: {baseline_ref}"
        )
        return 0

    sums_path = root / "SHA256SUMS"
    if not sums_path.is_file():
        errors.append("Missing SHA256SUMS")
        return 0

    baseline_sums_blob = git_cat_blob(root, baseline_ref, "SHA256SUMS")
    if baseline_sums_blob is None:
        errors.append(f"SHA256SUMS missing at baseline commit {baseline_ref}")
        return 0

    if sums_path.read_bytes() != baseline_sums_blob:
        errors.append(
            "SHA256SUMS in working tree differs from initial import baseline commit "
            f"{baseline_ref}; SHA256SUMS must remain preserved unmodified"
        )
        return 0

    checked = 0
    for expected_hash, rel in entries:
        blob = git_cat_blob(root, baseline_ref, rel)
        if blob is None:
            errors.append(f"Baseline file missing at commit {baseline_ref}: {rel}")
            continue
        actual_hash = sha256_bytes(blob)
        if actual_hash != expected_hash:
            errors.append(
                f"Baseline blob checksum mismatch at {baseline_ref}:{rel} "
                f"(expected {expected_hash}, got {actual_hash})"
            )
        checked += 1
    return checked


def run_checks(
    root: Path = DEFAULT_ROOT,
    baseline_ref: str = DEFAULT_BASELINE_REF,
    mode: str = "all",
) -> tuple[bool, dict[str, int], list[str]]:
    errors: list[str] = []
    entries = parse_sha256sums(root / "SHA256SUMS", errors)
    stats = {
        "required": 0,
        "history_preserved": 0,
        "baseline_blobs": 0,
        "links": 0,
        "prototypes": 0,
        "matrix_ids": 0,
    }

    if mode in {"all", "current"}:
        check_required_files(root, errors)
        stats["required"] = len(REQUIRED_FILES)
        stats["history_preserved"] = check_preserved_history(root, entries, errors)
        stats["matrix_ids"] = check_validation_matrix_ids(root, errors)
        files = iter_repo_text_files(root)
        check_text_and_secrets(root, files, errors)
        stats["links"] = check_markdown_links(root, files, errors)
        stats["prototypes"] = check_html_prototypes(root, errors)

    if mode in {"all", "baseline"}:
        stats["baseline_blobs"] = check_import_baseline(root, baseline_ref, entries, errors)

    return (len(errors) == 0, stats, errors)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="Verify Nexvia current docs/prototypes and initial import SHA256 baseline."
    )
    parser.add_argument("--root", type=Path, default=DEFAULT_ROOT, help="Repository root path")
    parser.add_argument(
        "--baseline-ref",
        default=DEFAULT_BASELINE_REF,
        help="Git commit/ref of the initial import baseline",
    )
    parser.add_argument(
        "--mode",
        choices=("all", "current", "baseline"),
        default="all",
        help="Check mode: current docs, historical import baseline, or both (default: all)",
    )
    args = parser.parse_args(argv)

    ok, stats, errors = run_checks(
        root=args.root.resolve(),
        baseline_ref=args.baseline_ref,
        mode=args.mode,
    )
    if not ok:
        print(f"Nexvia docs-check ({args.mode}) FAILED:")
        for err in errors:
            print(f"  - {err}")
        return 1

    print(
        f"Nexvia docs-check ({args.mode}) PASSED "
        f"(required={stats['required']}, history_preserved={stats['history_preserved']}, "
        f"baseline_blobs={stats['baseline_blobs']}, matrix_ids={stats['matrix_ids']}, "
        f"links={stats['links']}, prototypes={stats['prototypes']})."
    )
    print(
        "Scope notice: documentation/baseline integrity only; "
        "does NOT validate business logic, browser rendering, or the 66 PoC network/hardware items."
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())

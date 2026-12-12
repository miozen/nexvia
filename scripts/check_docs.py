#!/usr/bin/env python3
"""Minimal PoC-00B repository documentation and baseline integrity check.

This script checks documentation completeness, baseline SHA256 integrity for
frozen design/history/prototype documents, UTF-8 readability, relative
Markdown links, basic HTML prototype syntax, and common secret patterns.
It does NOT run business logic, browser rendering, or any of the 66 PoC tests.
"""

from __future__ import annotations

import hashlib
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

REQUIRED_FILES = [
    "AGENTS.md",
    "README.md",
    "SHA256SUMS",
    ".gitignore",
    ".github/workflows/docs-check.yml",
    "docs/ACCEPTANCE_CRITERIA.md",
    "docs/ARCHITECTURE.md",
    "docs/CURRENT_PLAN.md",
    "docs/DECISIONS.md",
    "docs/DEVELOPMENT.md",
    "docs/FEATURE_MAP.md",
    "docs/HANDOFF.md",
    "docs/LOCAL_ENV_AUDIT.md",
    "docs/POC_PLAN.md",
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

# Files updated during PoC-00B+ repo lifecycle; SHA256SUMS remains the
# immutable checksum record of the initial PoC-00A import package.
MUTABLE_AFTER_IMPORT = {
    "README.md",
    "docs/CURRENT_PLAN.md",
    "docs/HANDOFF.md",
}

SECRET_PATTERNS = [
    ("private_key", re.compile(r"-----BEGIN [A-Z ]*PRIVATE KEY-----")),
    ("github_pat", re.compile(r"github_pat_[A-Za-z0-9_]{20,}")),
    ("github_token", re.compile(r"gh[pousr]_[A-Za-z0-9]{20,}")),
    ("aws_access_key", re.compile(r"AKIA[0-9A-Z]{16}")),
]

LINK_RE = re.compile(r"\[[^\]]+\]\(([^)]+)\)")
SCRIPT_RE = re.compile(r"<script[^>]*>(.*?)</script>", re.S | re.I)


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def check_required_files(errors: list[str]) -> None:
    for rel in REQUIRED_FILES:
        if not (ROOT / rel).is_file():
            errors.append(f"Missing required file: {rel}")


def check_baseline_sha256(errors: list[str]) -> int:
    sums_path = ROOT / "SHA256SUMS"
    if not sums_path.is_file():
        errors.append("Missing SHA256SUMS")
        return 0
    checked = 0
    for lineno, raw in enumerate(sums_path.read_text(encoding="utf-8").splitlines(), 1):
        line = raw.strip()
        if not line:
            continue
        parts = line.split("  ", 1)
        if len(parts) != 2 or len(parts[0]) != 64:
            errors.append(f"Invalid SHA256SUMS line {lineno}: {raw}")
            continue
        expected_hash, rel = parts
        target = ROOT / rel
        if not target.is_file():
            errors.append(f"SHA256SUMS target missing: {rel}")
            continue
        if rel in MUTABLE_AFTER_IMPORT:
            continue
        actual_hash = sha256_file(target)
        if actual_hash != expected_hash:
            errors.append(
                f"Baseline file modified without baseline update: {rel} "
                f"(expected {expected_hash}, got {actual_hash})"
            )
        checked += 1
    return checked


def iter_repo_text_files() -> list[Path]:
    files: list[Path] = []
    for dirpath, dirnames, filenames in os.walk(ROOT):
        dirnames[:] = [d for d in sorted(dirnames) if d != ".git"]
        for fn in sorted(filenames):
            p = Path(dirpath) / fn
            if p.suffix in {".md", ".html", ".yml", ".yaml", ".py", ".sh"} or fn in {
                "SHA256SUMS",
                ".gitignore",
            }:
                files.append(p)
    return files


def check_text_and_secrets(files: list[Path], errors: list[str]) -> None:
    for path in files:
        rel = path.relative_to(ROOT).as_posix()
        try:
            text = path.read_text(encoding="utf-8")
        except UnicodeDecodeError as exc:
            errors.append(f"Non-UTF-8 file {rel}: {exc}")
            continue
        for name, pat in SECRET_PATTERNS:
            if pat.search(text):
                errors.append(f"Potential secret ({name}) detected in {rel}")


def check_markdown_links(files: list[Path], errors: list[str]) -> int:
    checked = 0
    for path in files:
        if path.suffix != ".md":
            continue
        rel = path.relative_to(ROOT).as_posix()
        text = path.read_text(encoding="utf-8")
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


def check_html_prototypes(errors: list[str]) -> int:
    node_bin = shutil.which("node")
    proto_dir = ROOT / "docs" / "prototypes"
    html_files = sorted(proto_dir.glob("*.html"))
    if not html_files:
        errors.append("No HTML prototype files found under docs/prototypes/")
        return 0
    for hf in html_files:
        rel = hf.relative_to(ROOT).as_posix()
        html = hf.read_text(encoding="utf-8")
        lower = html.lower()
        if "<!doctype html>" not in lower or "</html>" not in lower:
            errors.append(f"Malformed HTML structure in {rel}")
        scripts = SCRIPT_RE.findall(html)
        if not scripts:
            errors.append(f"Expected script block missing in {rel}")
            continue
        if node_bin:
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


def main() -> int:
    errors: list[str] = []
    files = iter_repo_text_files()

    check_required_files(errors)
    baseline_checked = check_baseline_sha256(errors)
    check_text_and_secrets(files, errors)
    links_checked = check_markdown_links(files, errors)
    protos_checked = check_html_prototypes(errors)

    if errors:
        print("PoC-00B docs-check FAILED:")
        for err in errors:
            print(f"  - {err}")
        return 1

    print(
        "PoC-00B docs-check PASSED "
        f"(required={len(REQUIRED_FILES)}, immutable_sha256={baseline_checked}, "
        f"links={links_checked}, prototypes={protos_checked})."
    )
    print(
        "Scope notice: documentation/baseline integrity only; "
        "does NOT validate business logic, browser rendering, or the 66 PoC network/hardware items."
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())

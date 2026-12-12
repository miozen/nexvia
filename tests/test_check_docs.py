#!/usr/bin/env python3
"""Targeted self-tests for scripts/check_docs.py (PoC-00B-R)."""

from __future__ import annotations

import hashlib
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import check_docs  # noqa: E402


VALID_HTML = (
    "<!doctype html>\n"
    "<html lang=\"zh-CN\">\n"
    "<head><meta charset=\"utf-8\"></head>\n"
    "<body><script>const ok = 1 + 1;</script></body>\n"
    "</html>\n"
)


def init_synthetic_repo(root: Path) -> str:
    """Create a synthetic repository with all required files and a baseline commit."""
    tracked_for_sums: list[str] = []
    for rel in check_docs.REQUIRED_FILES:
        path = root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        if rel == "SHA256SUMS":
            continue
        if rel.endswith(".html"):
            path.write_text(VALID_HTML, encoding="utf-8")
        elif rel == "docs/POC_VALIDATION_MATRIX.md":
            rows = "\n".join(f"| **{tid}** | W+V+H |" for tid in check_docs.EXPECTED_T_IDS)
            path.write_text(f"# Matrix\n\n{rows}\n", encoding="utf-8")
        elif rel.endswith(".md"):
            path.write_text(f"# {rel}\n\nValid baseline doc.\n", encoding="utf-8")
        else:
            path.write_text(f"# placeholder {rel}\n", encoding="utf-8")
        if rel == "AGENTS.md" or rel == "README.md" or rel.startswith("docs/"):
            tracked_for_sums.append(rel)

    lines = []
    for rel in sorted(tracked_for_sums):
        digest = hashlib.sha256((root / rel).read_bytes()).hexdigest()
        lines.append(f"{digest}  {rel}")
    (root / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")

    subprocess.run(["git", "-C", str(root), "init"], check=True, capture_output=True)
    subprocess.run(
        ["git", "-C", str(root), "config", "user.name", "Nexvia Test"],
        check=True,
        capture_output=True,
    )
    subprocess.run(
        ["git", "-C", str(root), "config", "user.email", "test@example.invalid"],
        check=True,
        capture_output=True,
    )
    subprocess.run(["git", "-C", str(root), "add", "."], check=True, capture_output=True)
    subprocess.run(
        ["git", "-C", str(root), "commit", "-m", "initial import baseline"],
        check=True,
        capture_output=True,
    )
    rev = subprocess.run(
        ["git", "-C", str(root), "rev-parse", "HEAD"],
        check=True,
        capture_output=True,
        text=True,
    )
    return rev.stdout.strip()


class CheckDocsTest(unittest.TestCase):
    def test_real_repository_passes(self) -> None:
        ok, stats, errors = check_docs.run_checks(
            root=REPO_ROOT,
            baseline_ref=check_docs.DEFAULT_BASELINE_REF,
            mode="all",
        )
        self.assertTrue(ok, f"Expected real repository checks to pass, got: {errors}")
        self.assertEqual(stats["baseline_blobs"], 24)
        self.assertEqual(stats["history_preserved"], 2)
        self.assertEqual(stats["prototypes"], 3)
        self.assertEqual(stats["matrix_ids"], 66)

    def test_living_doc_updates_do_not_break_baseline(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)

            living_docs = [
                "AGENTS.md",
                "README.md",
                "docs/DECISIONS.md",
                "docs/TECHNICAL_SELECTION.md",
                "docs/TECHNICAL_VALIDATION.md",
                "docs/ARCHITECTURE.md",
                "docs/DEVELOPMENT.md",
                "docs/POC_PLAN.md",
                "docs/CURRENT_PLAN.md",
                "docs/HANDOFF.md",
            ]
            for rel in living_docs:
                (root / rel).write_text(
                    f"# {rel}\n\nUpdated during ongoing PoC work.\n",
                    encoding="utf-8",
                )

            subprocess.run(["git", "-C", str(root), "add", "."], check=True, capture_output=True)
            subprocess.run(
                ["git", "-C", str(root), "commit", "-m", "update living docs"],
                check=True,
                capture_output=True,
            )

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="all"
            )
            self.assertTrue(ok, f"Living doc updates should pass, got: {errors}")

    def test_detects_corrupted_sha256sums(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            sums = root / "SHA256SUMS"
            sums.write_text(sums.read_text(encoding="utf-8") + "# tampered\n", encoding="utf-8")

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="baseline"
            )
            self.assertFalse(ok)
            self.assertTrue(any("SHA256SUMS" in err for err in errors), errors)

    def test_detects_corrupted_history_archive(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            hist = root / "docs/history/UI-01_HANDOFF.md"
            hist.write_text("tampered history\n", encoding="utf-8")

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="current"
            )
            self.assertFalse(ok)
            self.assertTrue(
                any("Preserved historical archive modified" in err for err in errors),
                errors,
            )

    def test_detects_missing_required_file(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            (root / "docs/DECISIONS.md").unlink()

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="current"
            )
            self.assertFalse(ok)
            self.assertTrue(
                any("Missing required file: docs/DECISIONS.md" in err for err in errors),
                errors,
            )

    def test_detects_broken_markdown_link(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            (root / "docs/CURRENT_PLAN.md").write_text(
                "# Plan\n\nSee [missing](missing_target.md).\n",
                encoding="utf-8",
            )

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="current"
            )
            self.assertFalse(ok)
            self.assertTrue(
                any("Broken relative Markdown link" in err for err in errors),
                errors,
            )

    def test_detects_prototype_js_syntax_error(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            (root / "docs/prototypes/UI-P01_全局界面原型.html").write_text(
                "<!doctype html><html><body><script>const broken = (;</script></body></html>\n",
                encoding="utf-8",
            )

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="current"
            )
            self.assertFalse(ok)
            self.assertTrue(any("JS syntax error" in err for err in errors), errors)

    def test_detects_secret_pattern(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            marker = "-----BEGIN " + "RSA PRIVATE KEY-----"
            (root / "docs/HANDOFF.md").write_text(f"# Handoff\n{marker}\n", encoding="utf-8")

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="current"
            )
            self.assertFalse(ok)
            self.assertTrue(any("Potential secret" in err for err in errors), errors)

    def test_detects_non_utf8_file(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            (root / "docs/CURRENT_PLAN.md").write_bytes(b"\xff\xfe\x00\x80invalid utf8")

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="current"
            )
            self.assertFalse(ok)
            self.assertTrue(any("Non-UTF-8 file" in err for err in errors), errors)

    def test_detects_missing_matrix_t_id(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            baseline_sha = init_synthetic_repo(root)
            matrix = root / "docs/POC_VALIDATION_MATRIX.md"
            matrix.write_text(
                matrix.read_text(encoding="utf-8").replace("T05-15", "T05-XX"),
                encoding="utf-8",
            )

            ok, _, errors = check_docs.run_checks(
                root=root, baseline_ref=baseline_sha, mode="current"
            )
            self.assertFalse(ok)
            self.assertTrue(any("missing T-IDs" in err for err in errors), errors)


if __name__ == "__main__":
    unittest.main()

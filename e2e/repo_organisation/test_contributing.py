# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import unittest

from . import ROOT


class ContributingTest(unittest.TestCase):
    def test_contributing_guide_explains_how_to_verify_changes(self):
        path = ROOT / "CONTRIBUTING.md"
        self.assertTrue(path.is_file(), "Add a CONTRIBUTING.md at the repository root.")
        guide = path.read_text(encoding="utf-8")

        self.assertRegex(
            guide, r"(?m)^# +\S", "Give the contributor guide a top-level heading."
        )
        self.assertRegex(
            guide,
            r"\]\((?:\./)?README\.md(?:#[^\s)]+)?\)",
            "Link to the README for user-facing instructions.",
        )
        self.assertRegex(
            guide,
            r"\b(?:go[ \t]+test|gh[ \t]+flarebyte[ \t]+test|make[ \t]+test(?:-[\w-]+)?)\b",
            "Show how to run tests locally with Go, Flarebyte, or Make.",
        )

# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import re
import unittest

from . import ROOT, extension_name


class FlarebyteConfigTest(unittest.TestCase):
    def test_config_has_required_go_extension_settings(self):
        path = ROOT / ".gh-flarebyte.cue"
        self.assertTrue(path.is_file(), "Add .gh-flarebyte.cue at the repository root.")
        config = path.read_text(encoding="utf-8")
        repo = extension_name(ROOT)

        self.assertRegex(
            config,
            r"(?m)^\s*package[ \t]+ghflarebyte\b",
            "Declare the ghflarebyte package.",
        )
        self.assertRegex(
            config,
            rf'(?m)^\s*project\s*:\s*\{{[^}}]*\brepo\s*:\s*"{re.escape(repo)}"',
            f"Set project.repo to {repo}.",
        )
        self.assertRegex(
            config,
            r'(?m)^\s*build\s*:\s*\{[^}]*\blanguage\s*:\s*"go"',
            "Set build.language to go.",
        )

        settings = {
            "branchProtection.enabled": r"\bbranchProtection\s*:\s*\{[^}]*\benabled\s*:\s*true\b",
            "features.squashMerge": r"\bfeatures\s*:\s*\{[^}]*\bsquashMerge\s*:\s*true\b",
            "features.deleteBranchOnMerge": r"\bfeatures\s*:\s*\{[^}]*\bdeleteBranchOnMerge\s*:\s*true\b",
            "topics includes flarebyte-tooling": r'\btopics\s*:\s*\[[^\]]*"flarebyte-tooling"',
            "devOutput.style is summary": r'\bdevOutput\s*:\s*\{[^}]*\bstyle\s*:\s*"summary"',
            "devOutput.showPassed": r"\bdevOutput\s*:\s*\{[^}]*\bshowPassed\s*:\s*true\b",
            "coverage": r"(?m)^\s*coverage\s*:\s*\{",
            "e2e.runtime is python3": r'(?m)^\s*e2e\s*:\s*\{[^}]*\bruntime\s*:\s*"python3"',
        }
        for target in ("linux-amd64", "darwin-arm64"):
            settings[f"build.targets includes {target}"] = (
                rf'(?m)^\s*build\s*:\s*\{{[^}}]*\btargets\s*:\s*\[[^\]]*"{target}"'
            )
        for setting, pattern in settings.items():
            with self.subTest(setting=setting):
                self.assertTrue(
                    re.search(pattern, config), f"Configure {setting} in {path.name}."
                )

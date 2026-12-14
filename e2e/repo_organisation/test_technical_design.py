# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import re
import unittest

from . import ROOT


class TechnicalDesignTest(unittest.TestCase):
    def test_technical_design_is_discoverable(self):
        path = ROOT / "TECHNICAL_DESIGN.md"
        self.assertTrue(
            path.is_file(), "Add TECHNICAL_DESIGN.md at the repository root."
        )
        design = path.read_text(encoding="utf-8")
        self.assertRegex(
            design, r"(?m)^# +\S", "Give the technical design a top-level heading."
        )

        for filename in ("CONTRIBUTING.md", "README.md"):
            guide = ROOT / filename
            link = r"\]\((?:\./)?TECHNICAL_DESIGN\.md(?:#[^\s)]+)?\)"
            if guide.is_file() and re.search(link, guide.read_text(encoding="utf-8")):
                break
        else:
            self.fail("Link to TECHNICAL_DESIGN.md from CONTRIBUTING.md or README.md.")

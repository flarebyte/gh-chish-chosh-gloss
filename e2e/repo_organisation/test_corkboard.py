# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import unittest

from . import ROOT


class CorkboardTest(unittest.TestCase):
    def test_local_corkboard_has_expected_directories(self):
        board = ROOT / ".gh-corkboard"
        if not board.exists():
            self.skipTest("The gitignored local Corkboard has not been initialized.")

        self.assertTrue(board.is_dir(), "Expected .gh-corkboard to be a directory.")
        for name in ("agents", "index", "schemas", "skills", "topics"):
            with self.subTest(directory=name):
                self.assertTrue(
                    (board / name).is_dir(), f"Missing .gh-corkboard/{name}/."
                )

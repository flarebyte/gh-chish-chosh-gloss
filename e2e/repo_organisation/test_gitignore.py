# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import subprocess
import unittest

from . import ROOT


class GitignoreTest(unittest.TestCase):
    def test_gitignore_covers_common_go_extension_artifacts(self):
        self.assertTrue(
            (ROOT / ".gitignore").is_file(), "Add .gitignore at the repository root."
        )
        paths = (
            "temp/example.json",
            "build/example",
            ".gh-corkboard/example",
            "example.exe",
            "example.test",
            "example.coverprofile",
            "go.work",
            "go.work.sum",
            ".env",
            "e2e/repo_organisation/__pycache__/example.pyc",
            "example.pyc",
        )
        result = subprocess.run(
            ["git", "check-ignore", "--no-index", "--verbose", "-z", "--stdin"],
            check=False,
            cwd=ROOT,
            input="\0".join(paths) + "\0",
            capture_output=True,
            text=True,
        )
        self.assertIn(result.returncode, (0, 1), result.stderr)
        fields = result.stdout.split("\0")
        ignored_by_root = {
            path
            for source, _, pattern, path in zip(
                fields[::4], fields[1::4], fields[2::4], fields[3::4]
            )
            if source == ".gitignore" and not pattern.startswith("!")
        }
        self.assertEqual(
            set(paths) - ignored_by_root,
            set(),
            "Ignore these local artifacts in the root .gitignore.",
        )

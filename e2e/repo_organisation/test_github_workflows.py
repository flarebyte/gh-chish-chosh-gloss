# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import re
import textwrap
import unittest

from . import ROOT


class GitHubWorkflowsTest(unittest.TestCase):
    def test_ci_and_release_have_expected_triggers(self):
        workflows = ROOT / ".github/workflows"
        for filename, event in (
            ("ci.yml", "pull_request"),
            ("release.yml", "workflow_dispatch"),
        ):
            with self.subTest(workflow=filename):
                path = workflows / filename
                self.assertTrue(path.is_file(), f"Add .github/workflows/{filename}.")
                workflow = path.read_text(encoding="utf-8")
                triggers = re.search(
                    r"""(?ms)^(?:on|'on'|"on"):(.*?)(?=^\S[^\n]*:|\Z)""", workflow
                )
                self.assertIsNotNone(
                    triggers, f"Declare workflow triggers under on: in {filename}."
                )
                events = re.sub(r"(?m)#.*$", "", triggers[1])
                inline, _, block = events.partition("\n")
                event_name = rf"""(?:{event}|'{event}'|"{event}")"""
                inline_trigger = re.search(
                    rf"(?:^|[\[,{{])\s*{event_name}\s*(?:$|[\],:}}])", inline
                )
                block_trigger = re.search(
                    rf"(?m)^(?:-\s+)?{event_name}\s*(?::|$)", textwrap.dedent(block)
                )
                self.assertTrue(
                    inline_trigger or block_trigger, f"Enable {event} in {filename}."
                )

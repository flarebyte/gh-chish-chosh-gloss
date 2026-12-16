# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def extension_name(root):
    module = re.search(
        r"^module\s+(\S+)", (root / "go.mod").read_text(encoding="utf-8"), re.MULTILINE
    )
    return next(part for part in module[1].split("/") if part.startswith("gh-"))

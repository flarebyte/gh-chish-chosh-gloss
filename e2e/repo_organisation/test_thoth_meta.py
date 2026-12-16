# Shared from Baldrick Reserve (shared/go/gh-extension/e2e/repo_organisation).
# Edit the Reserve copy first, then sync it into consuming repositories.

import re
import subprocess
import unittest

from . import ROOT

PIPELINES = {
    "pipeline-go-maat.thoth.cue": "shared/go/all",
    "pipeline-go-test-maat.thoth.cue": "shared/go/all",
    "pipeline-python-test-maat.thoth.cue": "shared/python/all",
}


class ThothMetaTest(unittest.TestCase):
    def test_source_metadata_has_required_annotations(self):
        metadata_dir = ROOT / "thoth-meta"
        self.assertTrue(metadata_dir.is_dir(), "Add the thoth-meta/ directory.")
        required = ("purpose", "responsibilities", "architecture_notes")
        missing = []
        for path in metadata_dir.rglob("*.thoth.yaml"):
            parts = path.relative_to(metadata_dir).parts
            if any(part in {"go-test", "python-test", "e2e"} for part in parts):
                continue
            metadata = path.read_text(encoding="utf-8")
            absent = []
            for field in required:
                if field == "responsibilities":
                    present = re.search(
                        r"(?m)^  responsibilities:\s*$", metadata
                    ) and re.search(r"(?m)^    -\s+\S", metadata)
                else:
                    present = re.search(rf"(?m)^  {field}:\s*\S", metadata)
                if not present:
                    absent.append(field)
            if absent:
                missing.append(f"{path.relative_to(ROOT)}: {', '.join(absent)}")
        self.assertFalse(
            missing,
            "Source metadata is missing required annotations:\n" + "\n".join(missing),
        )

    def test_go_metadata_count_matches_source_count(self):
        sources = subprocess.check_output(
            [
                "git",
                "ls-files",
                "-z",
                "--cached",
                "--others",
                "--exclude-standard",
                "--",
                "*.go",
                ":(exclude)*_test.go",
                ":(exclude,top)e2e/**",
            ],
            cwd=ROOT,
            text=True,
        )
        source_count = sum(
            (ROOT / path).is_file() for path in sources.split("\0") if path
        )
        metadata_dir = ROOT / "thoth-meta/go"
        metadata_count = sum(
            path.is_file()
            for path in metadata_dir.rglob("*.go.thoth.yaml")
            if not path.name.endswith("_test.go.thoth.yaml")
            and path.relative_to(metadata_dir).parts[0] != "e2e"
        )
        self.assertEqual(
            metadata_count,
            source_count,
            "Go source and Thoth metadata counts differ. Run gh flarebyte meta.",
        )

    def test_metadata_and_pipeline_files_exist(self):
        self.assertTrue(
            (ROOT / "thoth-meta").is_dir(), "Add the thoth-meta/ directory."
        )
        for filename in PIPELINES:
            with self.subTest(pipeline=filename):
                self.assertTrue(
                    (ROOT / filename).is_file(),
                    f"Add {filename} at the repository root.",
                )

    def test_sync_maps_pipelines_from_reserve(self):
        path = ROOT / "sync.gh-arrow.cue"
        self.assertTrue(path.is_file(), "Add sync.gh-arrow.cue at the repository root.")
        manifest = path.read_text(encoding="utf-8")
        mappings = [
            dict(re.findall(r'\b(source|destination)\s*:\s*"([^"]+)"', entry))
            for entry in re.findall(r"\{([^{}]*)\}", manifest)
        ]
        for filename, directory in PIPELINES.items():
            with self.subTest(pipeline=filename):
                source = f"github:flarebyte:baldrick-reserve:{directory}/{filename}"
                self.assertIn(
                    {"source": source, "destination": filename},
                    mappings,
                    f"Map {source} to {filename} in {path.name}.",
                )

# Contributing

Thanks for helping improve Chish Chosh Gloss. Start with the [README](README.md)
for build, installation, and CLI usage instructions.

## Verify changes

Use Go 1.24 or later and Python 3.11 or later. Run these checks from the
repository root. CI runs the same suites on Ubuntu.

```sh
go test ./...
python3 -B -m unittest discover -s e2e
```

Keep changes focused, update documentation when user-facing behavior changes,
and include tests for new or changed behavior. Go tests live beside the code.
The CLI tests live in `e2e/` and build the executable before invoking it.
The semantic CLI tests bind a fake Ollama server to loopback and require
permission to listen on a local port.

With GitHub CLI and the Flarebyte extension installed, run `bash ready.sh`
from a feature branch to run the shared pull request checks. The metadata
check requires the Thoth and Maat tooling. Refresh source metadata with
`gh flarebyte meta` after code or test changes. When updating the project
specification, edit the [design sources](doc/design-meta/) and regenerate the
report with `gh flarebyte doc`.

## Evaluate semantic search

Use the [labeled queries](e2e/fixtures/semantic-queries.json) with
`e2e/fixtures/naming-glossary.yaml` and each query's specified project.
Compare semantic results with the first five expression rows from lexical
search. Record per-query rankings, hit rate at five for positive queries,
and false positives for unrelated queries. For semantic timing, use an empty
`GH_GLOSS_CACHE_DIR` for the cold run and reuse it for the warm run. Record
Ollama version, model digest and residency, and document cache hits and misses.

## Check a release

Run the CI checks and use `gh flarebyte build` to check both configured
artifact targets and their checksums. Run the candidate binary for your
platform with `--version` and confirm it matches `release.version` in
`.gh-flarebyte.cue`.
The [Release workflow](.github/workflows/release.yml) takes that version
without the `v` prefix and publishes a `v`-prefixed release with binaries,
checksums, and generated notes.

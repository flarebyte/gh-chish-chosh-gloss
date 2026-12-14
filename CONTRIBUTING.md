# Contributing

Thanks for helping improve Chish Chosh Gloss. Start with the [README](README.md)
for build, installation, and CLI usage instructions.

## Verify changes

Run the Go tests and Python end-to-end checks from the repository root before
opening a pull request:

```sh
go test ./...
python3 -B -m unittest discover -s e2e
```

Keep changes focused, update documentation when user-facing behavior changes,
and include tests for new or changed behavior.

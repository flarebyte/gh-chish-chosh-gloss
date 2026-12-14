# gh-chish-chosh-gloss

Chish Chosh Gloss is a GitHub CLI extension for maintaining structured glossaries and looking up project terminology. See the [project design](./doc/design/project.md) for planned naming advice.

## Install the extension

Install the published GitHub CLI extension with:

```sh
gh extension install flarebyte/gh-chish-chosh-gloss
gh chish-chosh-gloss --help
```

## Build from source

With Go 1.24 or later and the GitHub CLI installed, run these commands from the repository root.

```sh
go build -o gh-chish-chosh-gloss ./cmd/gloss
gh extension install .
gh chish-chosh-gloss --help
gh chish-chosh-gloss --version
```

To use the shorter command from the project design, run `gh alias set gloss chish-chosh-gloss`.

## Maintain a glossary

Gloss defaults to `./glossary.yaml`. The first `create` initializes the file. Entry kinds are `atom`, `compound`, `expression`, and `concept`.

```sh
printf 'kind: noun\nmeaning: Person using the product\n' | gh chish-chosh-gloss glossary create atom user
gh chish-chosh-gloss glossary list atom
gh chish-chosh-gloss glossary get atom user
printf 'kind: noun\nmeaning: Person with an account\n' | gh chish-chosh-gloss glossary update atom user
gh chish-chosh-gloss glossary delete atom user
gh chish-chosh-gloss validate
```

Add `--glossary PATH` after the action to select another file. `create` and `update` read the entry's YAML fields from stdin. `update` replaces the complete entry. Maintenance commands operate across project and topic scopes, including deprecated entries. Deletion fails if other entries still refer to the target.

For scripts, pass `--input-format json` to `create` or `update` to read a JSON object from stdin. Use `get --json` for an entry object or `list --json` for an array of IDs. The glossary file is always YAML.

## Look up a concept

`resolve` returns a concept ID for a visible exact ID or a unique alias. `explain` takes the exact ID and shows the definition and visible preferred expressions. Both use the current directory's name as the project ID unless you pass `--project`. Use `--topic` to narrow either command to one topic.

```sh
gh chish-chosh-gloss resolve 'authenticated user' --glossary e2e/fixtures/scoped-glossary.yaml
gh chish-chosh-gloss explain task_runner --glossary e2e/fixtures/scoped-glossary.yaml --project toolbox --topic tooling
```

## Verify

The CLI smoke tests use Python 3.11 or later.

```sh
go test ./...
python3 -B -m unittest discover -s e2e
```

![Chimera atop a tower of books](./doc/chish-chosh-gloss-hero.png)

For development, see [contributing](CONTRIBUTING.md) and the [technical design](TECHNICAL_DESIGN.md).

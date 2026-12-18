# gh-chish-chosh-gloss

Chish Chosh Gloss is a GitHub CLI extension that helps developers and scripts use consistent names for functions, routes, and database columns. It looks up project terms and recommends names from a curated local YAML glossary.

## Install the extension

Once a release is available, install it with the GitHub CLI. The release workflow builds binaries for Linux x86-64 and Apple Silicon macOS.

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

To use the shorter command, run `gh alias set gloss chish-chosh-gloss`.

From a checkout, try a lookup against the bundled glossary. It prints `current_user`.

```sh
gh chish-chosh-gloss resolve 'authenticated user' --project toolbox --glossary-dir e2e/fixtures/scoped-glossary
```

## Maintain a glossary

Create a shared glossary directory and its user config folder:

```sh
mkdir -p ~/glossary ~/.gh-chish-chosh-gloss
```

In `~/.gh-chish-chosh-gloss/config.yaml`, set the directory:

```yaml
glossary_dir: ~/glossary
```

Each entry has its own YAML file, such as `atoms/user.yaml`. Create makes the category directory when needed. Entry kinds are `atom`, `compound`, `expression`, and `concept`.

```sh
printf 'kind: noun\nmeaning: Person using the product\n' | gh chish-chosh-gloss glossary create atom user
gh chish-chosh-gloss glossary list atom
gh chish-chosh-gloss glossary get atom user
printf 'kind: noun\nmeaning: Person with an account\n' | gh chish-chosh-gloss glossary update atom user
gh chish-chosh-gloss glossary delete atom user
gh chish-chosh-gloss validate
```

Use `--glossary-dir PATH` to select a directory for one command and bypass the
home config. A relative override starts from the working directory. In the
config, relative paths start from the config file's directory, and `~/` expands
to your home directory.

For maintenance, place flags after the action and before the entry kind. `create` and `update` read the entry's YAML fields from stdin. `update` replaces the complete entry. Maintenance commands operate across project and topic scopes, including deprecated entries. Deletion fails if other entries still refer to the target.

For scripts, pass `--input-format json` to `create` or `update` to read a JSON object from stdin. Use `get --json` for an entry object or `list --json` for an array of IDs. Entry files are always YAML.

## Look up a concept

`resolve` returns a concept ID for a visible exact ID or a unique alias. `explain` takes the exact ID and shows the definition and visible preferred expressions. Both use the current directory's name as the project ID unless you pass `--project`. Use `--topic` to narrow either command to one topic.

```sh
gh chish-chosh-gloss resolve 'authenticated user' --glossary-dir e2e/fixtures/scoped-glossary
gh chish-chosh-gloss explain task_runner --glossary-dir e2e/fixtures/scoped-glossary --project toolbox --topic tooling
```

## Inspect visible glossary entries

`stats` counts entries visible to the current project. `search` scans visible IDs,
concept aliases, and authored meanings case-insensitively, collapsing whitespace
in the query. IDs and aliases with underscores can be matched with literal
underscores or spaces. Results use `kind: ID` rows ordered by kind, then
case-sensitive ID; a query matching several fields still lists an entry once.
Add `--deprecated` to restrict matches to deprecated entries.

```sh
gh chish-chosh-gloss stats
gh chish-chosh-gloss search user
gh chish-chosh-gloss search user --deprecated
```

Both commands use the current directory name as the project ID by default.
Pass `--project ID` to select another project. Search with no matches succeeds
with empty output.

Add `--semantic --json` to try ranking visible expressions by local embedding
similarity. This experimental mode requires Ollama running on this machine with
`embeddinggemma:300m` installed; it never downloads a model or falls back to
lexical search. It embeds expression words and authored meanings, returns at
most five matches at similarity 0.60 or higher, and emits JSON. The first
search may take longer while expression vectors are cached in the user cache
directory. Set `GH_GLOSS_OLLAMA_URL` to change the local Ollama endpoint, or
`GH_GLOSS_CACHE_DIR` to choose a cache directory. The endpoint must use HTTP on
loopback.

```sh
gh chish-chosh-gloss search 'person signed in to the service' --semantic --json
```

Queries and eligible expression text are sent to the local Ollama server.
See the [contributor guide](CONTRIBUTING.md#evaluate-semantic-search) for the
trial procedure.

## Get naming advice

`advise` matches a phrase to a visible glossary expression or a unique concept
alias, then checks that the selected expression is allowed for the requested
target. The supported targets are `ts:function`, `api:route`, and `sql:column`.
The default output is just the preferred name. Use `--format explicit` to show
authored meaning and eligible alternatives, or `--json` for structured output.

Run the naming examples below from the repository root to use the bundled fixture.

```sh
gh chish-chosh-gloss advise 'get user' --context ts --surface function --glossary-dir e2e/fixtures/naming-glossary --project toolbox
gh chish-chosh-gloss advise 'authenticated user' --context api --surface route --format explicit --glossary-dir e2e/fixtures/naming-glossary --project toolbox
gh chish-chosh-gloss advise 'get user' --context ts --surface function --json --glossary-dir e2e/fixtures/naming-glossary --project toolbox
```

Advice uses only the local glossary and works offline. It does not reorder
words or infer names that are not curated in the glossary.

## Generate variants and advise in batches

`generate` selects one expression that is allowed for every requested target,
then prints target and rendered name rows in the requested order. `advise-batch`
reads one JSON array of phrases from standard input and returns one JSON advice
object per phrase. Batch mode requires `--json`; if any item fails, it returns
no partial results and reports the item's zero-based index.

```sh
gh chish-chosh-gloss generate 'get current user' --surfaces ts:function,api:route,sql:column --glossary-dir e2e/fixtures/naming-glossary --project toolbox
printf '["get user", "fetch user"]\n' | gh chish-chosh-gloss advise-batch --context ts --surface function --json --glossary-dir e2e/fixtures/naming-glossary --project toolbox
```

![Chimera atop a tower of books](./doc/chish-chosh-gloss-hero.png)

See the [contributor guide](CONTRIBUTING.md), [technical design](TECHNICAL_DESIGN.md),
[project specification](doc/design/project.md), and [license](LICENSE).

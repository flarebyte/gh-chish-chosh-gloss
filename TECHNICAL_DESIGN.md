# Technical design

Chish Chosh Gloss is a local Go CLI distributed as a GitHub CLI extension. It
reads and updates one YAML file per glossary entry. Maintenance, lookup, lexical search,
and naming advice run offline. The opt-in semantic search trial uses a local
Ollama service. See the [README](README.md) for installation and commands.

## Components

| Path                                                | Responsibility                                                                                       |
| --------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `cmd/gloss/`                                        | Parses commands and flags, dispatches glossary maintenance and lookup, and writes output and errors. |
| `cmd/gloss/source.go`                               | Resolves directory overrides and user config for glossary commands.                                  |
| `internal/glossary/directory.go`                    | Discovers YAML entry files and builds the glossary mapping.                                          |
| `internal/glossary/document.go`                     | Parses one YAML document and provides mapping and scalar helpers.                                    |
| `internal/glossary/validate.go`                     | Enforces glossary entry fields, references, and allowed values.                                      |
| `internal/glossary/file.go`                         | Reads validated entries and applies create, update, and delete mutations.                            |
| `internal/glossary/json.go`                         | Converts JSON entry input to YAML nodes while detecting duplicate keys.                              |
| `internal/glossary/view.go`                         | Selects entries visible to a project and constructs lookup views.                                    |
| `internal/glossary/concept.go`                      | Resolves aliases and explains concepts from a lookup view.                                           |
| `internal/glossary/advice.go` and `render.go`       | Select curated expressions and render names for supported targets.                                   |
| `internal/glossary/inspection.go` and `semantic.go` | Count visible entries, scan lexical matches, and project expressions for semantic retrieval.         |
| `internal/semantic/`                                | Calls local Ollama, caches expression vectors, and ranks semantic search matches.                    |
| `e2e/`                                              | Exercises the CLI as a subprocess with fixtures and checks repository conventions.                   |
| `thoth-meta/`                                       | Stores source metadata used by the Go and Python test pipelines.                                     |

## Data flow and contracts

The command entry point in `cmd/gloss/main.go` routes maintenance commands to
`internal/glossary` read or mutation functions. Lookup, inspection, and advice
work from a project view of the validated glossary. The loader derives each
entry's category from its parent directory and its ID from its filename.
It assembles the entries into one mapping so validation can check references
across files before applying project filters.

Mutations hold a lock in the glossary root while loading, validating, and
publishing the change. Create and update publish one entry with an atomic
rename. Delete removes only the target entry after checking its references.

The CLI selects the glossary directory from the user config or `--glossary-dir`. Create and update accept optional
JSON entry input, and list and get can emit JSON. Batch advice accepts
a JSON array and emits results only when all items succeed. Project selection
defaults to the current directory name and can be overridden with `--project`.
Concept lookup also supports `--topic`. See the
[project specification](doc/design/project.md) for behavior and open decisions.

Semantic search builds its expression corpus from the project view and applies
the deprecated filter before embedding. It sends the query and uncached
expression text to Ollama on loopback. Document cache keys include the model
digest, dimensions, preprocessing version, and exact embedding text. The CLI
reports a backend failure with an error exit and empty stdout.

## Extending and verifying

Add CLI command parsing and user-facing help in `cmd/gloss/`, then place reusable
glossary behavior in `internal/glossary/`. Add package tests beside Go code and
CLI behavior checks under `e2e/`. Run the contributor checks in
[CONTRIBUTING.md](CONTRIBUTING.md).

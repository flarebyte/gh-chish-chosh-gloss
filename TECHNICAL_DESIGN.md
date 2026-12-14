# Technical design

Chish Chosh Gloss is a local Go CLI distributed as a GitHub CLI extension. It
reads and updates one YAML glossary file; it has no service or database
dependency. User installation and commands are documented in the [README](README.md).

## Components

| Path                            | Responsibility                                                                                       |
| ------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `cmd/gloss/`                    | Parses commands and flags, dispatches glossary maintenance and lookup, and writes output and errors. |
| `internal/glossary/document.go` | Parses one YAML document and provides mapping and scalar helpers.                                    |
| `internal/glossary/validate.go` | Enforces glossary entry fields, references, and allowed values.                                      |
| `internal/glossary/file.go`     | Reads validated entries and applies create, update, and delete mutations.                            |
| `internal/glossary/json.go`     | Converts JSON entry input to YAML nodes while detecting duplicate keys.                              |
| `internal/glossary/view.go`     | Selects entries visible to a project and constructs lookup views.                                    |
| `internal/glossary/concept.go`  | Resolves aliases and explains concepts from a lookup view.                                           |
| `e2e/`                          | Exercises the CLI as a subprocess with fixtures and checks repository conventions.                   |
| `thoth-meta/`                   | Stores source metadata used by the Go and Python test pipelines.                                     |

## Data flow and contracts

The command entry point in `cmd/gloss/main.go` routes maintenance commands to
`internal/glossary` read or mutation functions and routes `resolve` and
`explain` through a project-scoped view. The glossary package parses and
validates the complete document before returning data or publishing a change.
Mutations use a sibling lock file, write a temporary file, and rename it into
place only after validation succeeds.

The YAML glossary is the persistent format. JSON is accepted only as optional
stdin input for create and update. List and get can emit JSON. Project IDs
default to the current directory name for lookup commands; explicit `--project`
and optional `--topic` flags narrow selection. See the
[project specification](doc/design/project.md) for behavior and open decisions.

## Extending and verifying

Add CLI command parsing and user-facing help in `cmd/gloss/`, then place reusable
glossary behavior in `internal/glossary/`. Add package tests beside Go code and
CLI behavior checks under `e2e/`. Run the contributor checks in
[CONTRIBUTING.md](CONTRIBUTING.md).

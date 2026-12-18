# Chish Chosh Gloss specification

## Overview

### Specification sources

#### Open decisions

```yaml
open_decisions:
  - id: glossary-maintenance-interface
    status: Open
    current_workflow: Use single-entry commands for individual changes or edit YAML and run validate for coordinated changes.
    question: Do maintainers encounter enough friction with coordinated edits to need a dedicated CLI workflow?
    revisit_when: Maintainers report repeated problems reviewing or validating changes across dependent entries.
```

#### Glossary behavior and scope

```yaml
delivery:
  language: Go
  distribution: Precompiled GitHub CLI extension
  future_release_repository: flarebyte/gh-chish-chosh-gloss
  extension_command: gh chish-chosh-gloss
  alias_command: gh gloss
  alias_setup: gh alias set gloss chish-chosh-gloss
  primary_platform: Apple Silicon macOS

purpose: >-
  Chish Chosh Gloss is a CLI for developers who need consistent names for code and data,
  maintainers who curate a shared glossary, and scripts and AI agents that consume naming
  advice.

glossary_behavior: >-
  A glossary describes atoms (verbs, nouns, adjectives and optional qualifiers), compounds,
  expressions and concept overrides. Advice tokenizes a phrase, matches a fixed pattern,
  validates its parts and target surface, ranks eligible matches and renders the chosen
  expression. Concepts can supply preferred expressions for important meanings. Surface
  renderers turn a structured expression into names appropriate for functions, routes and
  database columns.

curation: >-
  Curate essential project terms and naming distinctions. Advice uses
  eligible local glossary expressions and reports a no-match diagnostic for uncovered names.
  The glossary coverage decision describes the later opt-in composition pilot.

project_scope:
  - >-
    For commands that filter by project, use the current working directory’s basename as the default project ID. For
    example, running in /work/chish-chosh-gloss selects chish-chosh-gloss. An explicit --project
    <id> overrides that selection. Compare IDs exactly and case-sensitively. Each filtering
    command selects one active project per invocation. Entries can belong to several projects.
  - >-
    Maintainers can add projects: [chish-chosh-gloss, another-project] or global: true directly
    to an existing atom or concept. A declaration may use either a nonempty list of unique,
    nonblank IDs or the literal flag global: true. Existing entries without either field are
    global. The same vocabulary IDs and definitions are reused across projects.
  - >-
    Apply the project filter before advice, generation, resolution, explanations, statistics,
    search and batch results. An expression is eligible only if all of its component atoms are
    visible, including atoms within compounds. A visible concept can offer only eligible
    expressions. Embedding search ranks eligible entries and must never return an out-of-scope
    entry as an alternative. gh gloss validate checks the whole glossary so a maintainer can catch
    invalid scope declarations and references from any directory.

statistics: >-
  Gloss stats reports counts for atoms, compounds, expressions and concepts visible in the
  active project, including global entries. Count each visible entry once, even if it belongs
  to several projects. The deprecated count is a subset of those entries. Search requires
  a query and can restrict matches to deprecated entries.

topics:
  - >-
    Maintainers can add topics: [tooling, automation] to an atom or concept. Topics are optional
    vocabulary labels. They describe where a meaning is relevant, while project scope controls
    where an entry is visible. Use gh gloss resolve "runner" --topic tooling to find the tooling
    meaning or gh gloss explain task_runner --topic tooling to read the definition of a known
    concept.
  - >-
    Resolve and explain accept one topic ID per invocation and compare it exactly.
    Apply project visibility and topic filtering before ranking candidates. An explicit topic
    matches entries tagged with that topic. Untagged entries remain eligible for unfiltered
    lookup. Concept lookup uses the concept's own tags. Its supporting atoms still need to be
    visible in the active project. A topic can distinguish meanings with a shared alias.
    Handling ambiguity among entries within the same topic follows the command's normal
    resolution rules.
```

## Requirements

### Specification sources

#### Acceptance criteria

| action | concept | expected | id | setup |
| --- | --- | --- | --- | --- |
| Run gh gloss validate | glossary | Exit zero | validate-valid | Complete local fixture with get fetch and user |
| Run gh gloss validate | glossary | Exit nonzero and identify the expression and missing part on stderr | validate-broken | Fixture containing an expression with an undefined part |
| Ask for concise ts:function advice for get user and fetch user | naming | Exit zero and print getUser or fetchUser respectively to stdout | advise-exact | Valid fixture defining get_user and fetch_user for functions |
| Ask for ts:function advice for get widget | naming | Exit nonzero with a diagnostic on stderr and no recommendation on stdout | reject-unknown | Valid fixture without widget |
| Ask for ts:function advice for user get | naming | Exit nonzero with a diagnostic and no reordered recommendation | reject-order | Valid fixture with only the verb-plus-noun expressions for get and fetch |
| Run gh gloss advise for get user with --context api --surface route | cli | Exit 1 and identify the disallowed target on stderr with no recommendation | reject-surface | Valid fixture with function-only expressions |
| Ask for advice in an unsupported context | cli | Exit 2 with a diagnostic and no recommendation | reject-context | Valid fixture with function-only expressions |
| Run both known exact advice cases and validate the fixture | naming.semantic | Results and exit statuses match repeated runs with the same fixture | offline | Ollama unavailable |
| Run get user advice from each listed project directory | glossary.scope | Exit zero and print getUser in both directories | scope-cwd | Shared fixture with a user atom scoped to chish-chosh-gloss and another project |
| Run get user advice | glossary.scope | Exit nonzero and leave stdout empty | scope-filter | Same glossary fixture selected from an unlisted project directory |
| Run get user advice with --project chish-chosh-gloss | glossary.scope | Exit zero and print getUser | scope-override | Same glossary fixture selected from an unlisted project directory |
| Run get account advice from both a listed and an unlisted project directory | glossary.scope | Exit zero and print getAccount in both directories | scope-global | Shared fixture with globally visible get and account atoms |
| Run gh gloss validate from an unlisted directory | glossary.scope | Exit nonzero and identify the invalid atom on stderr | scope-invalid | Fixture with an atom declaring both global true and projects |
| Run gh gloss resolve runner --topic tooling | glossary.topics | Return the tooling concept only | topic-resolve | Visible tooling and product concepts share the alias runner |
| Run gh gloss explain task_runner --topic tooling | glossary.topics | Display the definition of task_runner | topic-explain | A tooling concept is visible in the active project |
| Resolve its alias with --topic tooling | glossary.topics | Report no visible match and omit the restricted concept from alternatives | topic-isolation | A matching tooling concept is restricted to another project |
| Resolve its alias with and without --topic tooling | glossary.topics | Exclude the untagged concept with the filter and allow it through normal resolution without the filter | topic-optional | A visible concept has no topics |
| Run gh gloss stats from two different project directories | glossary.scope | Counts include global and matching entries once per invocation and exclude entries restricted to another project. Output includes deprecated count and omits entry names. | stats-scope | Fixture with global and project-specific entries including a deprecated entry |
| Repeat the same semantic lookup in two CLI invocations | naming.semantic | Reuse cached term and expression vectors in the second invocation and return the same ranked candidates | semantic-cache-reuse | Semantic lookup is enabled and the glossary and model are unchanged |
| Edit or remove an indexed entry or change the model identity and repeat lookup | naming.semantic | Rank only current entries using vectors valid for the current inputs and model | semantic-cache-refresh | Semantic lookup has a populated cache |
| Run a lexical search and exact advice | naming.semantic | Return the expected lexical results and advice without building an embedding index | semantic-offline-index | No embedding cache exists and Ollama is unavailable |
| Run gh chish-chosh-gloss validate and gh gloss validate with the alias configured | cli | Both commands dispatch to the same extension and validation succeeds offline | extension-entry | Apple Silicon macOS with GitHub CLI and the locally built Go extension installed |
| Run gh gloss validate from two unrelated project directories | glossary | Exit zero in both directories using the same configured glossary | glossary-user-config | A valid user config points to a directory containing valid entry files |
| Run gh gloss validate --glossary-dir PATH | glossary | Validate only the explicitly selected directory | glossary-dir-override | The user config points to one valid directory and an override points to another valid directory |
| Run gh gloss validate | glossary | Fail with the configured glossary path and do not read project-local files | glossary-no-project-search | The current project contains glossary files but the configured user glossary is absent |
| Run gh gloss validate | glossary | Fail with an actionable diagnostic naming the config path and setup instructions | glossary-missing-config | No user config exists and no override is supplied |
| Run gh gloss validate | glossary | Exit zero with compounds treated as empty | glossary-empty-category | The configured glossary exists but has no compounds directory and no compound references |
| Update one atom | glossary | Only the target file changes and no index is written | glossary-entry-isolation | The glossary contains two atom files |
| Validate and then try deleting the referenced atom | glossary | Validation succeeds and deletion fails without changing either file | glossary-cross-file-reference | An expression file refers to an atom in another file |
| Run gh gloss validate | glossary | Exit 1 and identify the duplicate key on stderr with empty stdout | glossary-duplicate-key | The selected fixture repeats a field in an atom file |
| Resolve the alias with uppercase letters and extra spaces | glossary | Return the same concept ID as the original alias | phrase-normalization | A visible concept declares the alias authenticated user |
| Run gh gloss validate with an unknown flag | cli | Exit 2 and identify the invalid flag on stderr | invalid-command-usage | A valid glossary fixture is available |
| Run gh gloss advise for that phrase | naming | Return the exact expression and preserve its verb meaning | concept-exact-advice | A phrase matches an eligible expression and is an alias for another preferred expression |
| Run gh gloss advise for that alias | naming | Return the second preference and omit the ineligible expression | concept-alias-preference | A unique alias resolves a concept with an ineligible first preference and an eligible second preference |
| Run gh gloss resolve for the alias | glossary | Exit 1 and report ambiguity without a selected concept ID | concept-ambiguous-alias | Two visible concepts share an alias after normalization |
| Run gh gloss resolve runner --topic tooling --topic automation | glossary.topics | Exit 2 with an invalid usage diagnostic | topic-repeated | The glossary has visible entries tagged tooling and automation |
| Run gh gloss search runner --topic tooling | glossary.topics | Exit 2 with an invalid usage diagnostic | topic-unsupported | A valid glossary is available |
| Generate variants in the order ts:function then api:route then sql:column | naming | Return getCurrentUser then get-current-user then get_current_user using the same expression | render-all-targets | The fixture allows get_current_user on all three targets |
| Request ts:function twice with --surfaces | cli | Exit 2 with a duplicate target diagnostic and empty stdout | render-duplicate-target | The fixture allows get_current_user for ts:function |
| Pipe a batch containing get user then fetch user then get user into gh gloss advise-batch --context ts --surface function --json | cli | Exit zero and return getUser then fetchUser then getUser in an array of three advice objects | batch-order | The fixture defines get user and fetch user |
| Pipe get user followed by get widget into gh gloss advise-batch --context ts --surface function --json | cli | Exit 1 and report failing index 1 on stderr with empty stdout | batch-item-failure | The fixture defines get user but has no widget atom |
| Pipe an empty JSON array into gh gloss advise-batch --context ts --surface function --json | cli | Exit zero and output an empty JSON array | batch-empty | A valid glossary is selected |
| Run explicit semantic search | naming.semantic | Return the threshold match and omit the lower score | semantic-threshold | Controlled vectors score just below and exactly at the threshold |
| Run explicit semantic search | naming.semantic | Return exactly the first five by ascending expression ID | semantic-tie-order | Six visible expressions have the same score above the threshold |
| Run gh gloss search runner --semantic --json | naming.semantic | Exit 1 with an actionable backend diagnostic on stderr and empty stdout | semantic-unavailable | The Ollama endpoint is unreachable and a glossary vector cache exists |

#### CLI pseudocode and embedding feasibility

```yaml
shared_steps:
  load_glossary: Read and parse the selected glossary using the agreed discovery rules.
  visible_entries: Select the active project and apply project scope before lookup. Apply any supported topic filter before ranking.
  exact_advice: Tokenize in the given order, match glossary patterns, and validate allowed surfaces. On no exact expression match resolve a visible concept ID or alias and select its first eligible preferred expression. Report a no-match diagnostic if neither path yields an eligible expression.
  alias_lookup: Try an exact visible concept ID before a normalized alias. Return a unique match, report ambiguity, or report no match.
  semantic_lookup: If enabled for the command, embed the query and compare only with cached vectors for eligible entries. Return ranked glossary candidates. Return an empty result when no eligible match reaches the threshold. For an unavailable backend report a diagnostic and fail the explicit semantic request.
  output: Render command results from glossary data. Keep machine-readable stdout separate from diagnostics.

flows:
  advise-concise:
    steps: [load_glossary, visible_entries, exact_advice, Print the preferred name and a newline.]
    embeddings: Overkill for exact advice. Keep this path offline.
    feasibility: Requires tokenization and surface rules. An unknown or reordered phrase should produce a diagnostic.

  advise-explicit:
    steps:
      - Run exact advice.
      - Explain the selected expression using declared meanings and rules.
      - Include only eligible alternatives.
    embeddings: Overkill. The glossary supplies the rationale.
    feasibility: Requires enough authored meaning and rationale to explain why a term was chosen.

  advise-json:
    steps:
      - Run exact advice.
      - Serialize the recommendation and eligible alternatives as one JSON document.
    embeddings: Overkill. Changing the output format does not change how advice is selected.
    feasibility: Emit the advice result shape on success and keep stdout empty on failure.

  generate-surfaces:
    steps:
      - Select one expression eligible for every requested target.
      - Render the same expression for each target and emit all variants together.
      - If a target is ineligible, identify it on stderr and leave stdout empty.
    embeddings: Overkill. This command maps a known expression across surfaces.
    feasibility: Requires a renderer for each target and validation of all targets before writing output.

  resolve-alias:
    steps:
      - Look up the phrase in the project-visible concept and alias index.
      - Return the unique exact concept ID or report known ambiguity.
      - For a no-match result, report no match. A later backend could offer semantic suggestions.
    embeddings: Potentially useful for paraphrases missing from the alias index. Preserve exact aliases and surface known ambiguity.
    feasibility: Start with the alias index. Establish score thresholds and how to show uncertain candidates before enabling semantic fallback.

  explain-concept:
    steps:
      - Find the given concept ID in the visible glossary.
      - Show its definition, rationale and eligible preferred expressions.
    embeddings: Overkill. A stable ID addresses an authored definition.
    feasibility: Requires a concept schema with authored explanations.

  stats-visible:
    steps:
      - Select the visible glossary entries.
      - Count each entry once by kind and count the deprecated subset.
    embeddings: Overkill. Counts come from glossary records.
    feasibility: A single scan or precomputed index suffices. Verify zero counts and project visibility.

  search-user:
    steps:
      - Search visible names, aliases and descriptions lexically.
      - Rank and return lexical results according to the search contract.
      - Consider semantic retrieval for queries that phrase the meaning differently.
    embeddings: Best candidate for a trial. Search can surface related terms as suggestions while leaving exact lexical hits easy to identify.
    feasibility: Use lexical search as the baseline. Apply the semantic search contract and compare top-k quality on short engineering phrases before adding vectors.

  search-deprecated:
    steps:
      - Select project-visible entries marked deprecated.
      - Search those entries lexically and return matches or an empty result.
    embeddings: Overkill for the first version. If semantic search is later shared, filter to deprecated entries before ranking.
    feasibility: Requires a deprecation field and the same search contract as the unfiltered command.

  validate-glossary:
    steps:
      - Load the complete glossary.
      - Check schema, references, scope declarations and rule conflicts.
      - Report actionable diagnostics and set the exit status.
    embeddings: Overkill. Validation is rule-based and works offline.
    feasibility: Define schema and cross-reference checks. Validate all entries regardless of active project or topic.

  advise-batch:
    steps:
      - Parse and validate the JSON array before producing output.
      - Load the glossary and project scope once.
      - Run exact advice for each phrase and emit results in input order.
    embeddings: Overkill for exact advice. Batching reduces repeated loading without changing the matching algorithm.
    feasibility: Preserve input order and duplicates. If any item fails report the first failing index on stderr and emit no batch output.

  resolve-topic:
    steps:
      - Filter candidates by active project and the requested topic.
      - Resolve the phrase using the scoped alias index.
      - Consider semantic lookup for a no-match result only within that filtered candidate set.
    embeddings: Optional for missing aliases. Explicit topic tags already resolve the shared runner alias in the example.
    feasibility: Filter before any ranking and preserve the difference between ambiguity and no match.

  explain-topic:
    steps:
      - Select concepts visible to the active project and matching the requested topic.
      - Look up the stable concept ID and render its definition.
    embeddings: Overkill. Topic filtering and ID lookup are sufficient.
    feasibility: A missing or mismatched topic produces no visible match.

embedding_trial:
  first_candidate: Compare lexical and Ollama-assisted search. Then evaluate whether resolve benefits from a no-match semantic fallback.
  index: >-
    Prepare vectors for glossary terms and expressions on the first semantic request that needs them.
    Reuse valid cached vectors on future invocations. Refresh vectors for changed embedding inputs,
    remove deleted entries from lookup, and rebuild when the model or preprocessing identity changes.
  inputs: Use labelled engineering terms and paraphrases plus ambiguous aliases and out-of-scope distractors.
  checks:
    - Measure top-k retrieval quality, cold and warm latency, and indexing cost against the lexical baseline.
    - Verify that exact results retain precedence and restricted entries never appear in suggestions.
    - Verify that repeated lookups reuse cached glossary vectors and that a changed glossary entry or model cannot return a stale match.
    - Verify that lexical search and exact resolution remain usable when Ollama is unavailable.
  open: Decide how users enable semantic lookup and how commands expose uncertain matches or backend failures.
```

#### CLI use cases and edge cases

| concept | expected | id | invocation | kind | setup_or_variation |
| --- | --- | --- | --- | --- | --- |
| naming | Exit zero and print exactly getCurrentUser followed by a newline. | advise-concise | gh gloss advise "get current user" --context ts --surface function --format concise | normal | The phrase has a single eligible function expression. |
| naming | Exit nonzero with a diagnostic on stderr and leave stdout empty. Preserve word order. | advise-concise-edge | gh gloss advise "get current user" --context ts --surface function --format concise | edge | With the normal setup unless specified: Replace the phrase with "user current get". |
| naming | Return getCurrentUser and explain the difference between available data and remote retrieval. | advise-explicit | gh gloss advise "get current user" --context ts --surface function --format explicit | normal | The glossary distinguishes get from fetch and both expressions are visible. |
| naming | Explain the visible recommendation and omit the restricted alternative. | advise-explicit-edge | gh gloss advise "get current user" --context ts --surface function --format explicit | edge | With the normal setup unless specified: Run the same invocation from a project where the alternative is restricted. |
| cli | Exit zero and emit one parseable JSON document containing the preferred name. | advise-json | gh gloss advise "get current user" --context ts --surface function --json | normal | The fixture defines a single eligible preferred expression. |
| cli | Exit 1 with a diagnostic on stderr and empty stdout. | advise-json-edge | gh gloss advise "get current user" --context ts --surface function --json | edge | With the normal setup unless specified: Replace the phrase with one containing an undefined atom and disable semantic lookup. |
| naming | Return a variant for each requested surface with the correct rendering. | generate-surfaces | gh gloss generate "get current user" --surfaces ts:function,api:route,sql:column | normal | The fixture allows the same expression on all requested surfaces. |
| naming | Exit 1 and identify the barred target on stderr. Leave stdout empty for the entire request. | generate-surfaces-edge | gh gloss generate "get current user" --surfaces ts:function,api:route,sql:column | edge | With the normal setup unless specified: Use a fixture where the expression is barred from one requested surface. |
| glossary | Return the stable ID current_user. | resolve-alias | gh gloss resolve "authenticated user" | normal | Authenticated user is a declared alias of current_user. |
| glossary | Report ambiguity and do not silently select one concept. | resolve-alias-edge | gh gloss resolve "authenticated user" | edge | With the normal setup unless specified: Use a fixture where two visible concepts share the same alias. |
| glossary | Show its definition and preferred expression. | explain-concept | gh gloss explain current_user | normal | The concept current_user has a definition and a preferred expression. |
| glossary | Report no visible match and omit its definition and expressions. | explain-concept-edge | gh gloss explain current_user | edge | With the normal setup unless specified: Run from a project where current_user is restricted. |
| glossary.scope | Return counts by entry kind and the deprecated subset. Count each visible entry once. | stats-visible | gh gloss stats | normal | The fixture contains global and scoped vocabulary and one visible deprecated entry. |
| glossary.scope | Return zero for every count and omit entry names. | stats-visible-edge | gh gloss stats | edge | With the normal setup unless specified: Run from a project with no visible entries and use a fixture with no global entries. |
| glossary.scope | Return visible matches and omit the restricted entry. | search-user | gh gloss search user | normal | Several visible entries match user while another matching entry is restricted. |
| glossary.scope | Return an empty result without inventing matches. Exact empty-result formatting is open. | search-user-edge | gh gloss search user | edge | With the normal setup unless specified: Replace user with a query that has no match. |
| glossary | Return the deprecated match only. | search-deprecated | gh gloss search user --deprecated | normal | One active entry and one deprecated entry match user. |
| glossary | Return an empty result. | search-deprecated-edge | gh gloss search user --deprecated | edge | With the normal setup unless specified: Use a fixture with matching active entries and no matching deprecated entries. |
| glossary | Exit zero. | validate-glossary | gh gloss validate | normal | The complete local fixture is valid and Ollama is unavailable. |
| glossary | Exit nonzero and identify the expression and missing atom on stderr. | validate-glossary-edge | gh gloss validate | edge | With the normal setup unless specified: From an unrelated project validate a fixture with an out-of-scope expression referencing a missing atom. |
| cli | Exit zero and emit one parseable JSON result for each input in input order. | advise-batch | echo '["get user","fetch user","user name"]' \| gh gloss advise-batch --context ts --surface function --json | normal | All three input phrases have eligible function expressions. |
| cli | Exit 2 with an input diagnostic on stderr and empty stdout. | advise-batch-edge | echo '["get user","fetch user","user name"]' \| gh gloss advise-batch --context ts --surface function --json | edge | With the normal setup unless specified: Pipe malformed JSON into the same advise-batch command. |
| glossary.topics | Return task_runner for tooling. | resolve-topic | gh gloss resolve "runner" --topic tooling | normal | Visible tooling and product concepts share the alias runner. |
| glossary.topics | Return no visible tooling match and omit both concepts from alternatives. | resolve-topic-edge | gh gloss resolve "runner" --topic tooling | edge | With the normal setup unless specified: Run from a project where the tooling concept is restricted but the product concept remains visible. |
| glossary.topics | Show its definition. | explain-topic | gh gloss explain task_runner --topic tooling | normal | The visible task_runner concept is tagged tooling. |
| glossary.topics | Return no visible match under product and omit the tooling definition. | explain-topic-edge | gh gloss explain task_runner --topic tooling | edge | With the normal setup unless specified: Run with --topic product instead of --topic tooling. |
| glossary | Store the entry under atoms.user. Report a duplicate ID without replacing the entry. | glossary-create | gh gloss glossary create atom user | normal | Supply an entry mapping on stdin and use a scratch glossary. |
| glossary | Print the atom IDs including scoped and deprecated entries. | glossary-list | gh gloss glossary list atom | normal | The glossary contains atoms scoped to several projects. |
| glossary | Print its entry mapping as YAML. Report an absent ID on stderr. | glossary-get | gh gloss glossary get atom user | normal | The glossary contains an atom with the exact ID user. |
| glossary | Replace the fields while preserving the ID. Reject an invalid result without changing the file. | glossary-update | gh gloss glossary update atom user | normal | Supply the complete replacement mapping on stdin. |
| glossary | Remove the atom and keep the other entries. | glossary-delete | gh gloss glossary delete atom user | normal | No other entry refers to the atom. |
| glossary | Exit 1 and identify the dependent entry. Leave the file intact. | glossary-delete-referenced | gh gloss glossary delete atom user | edge | An expression in the glossary refers to the atom. |
| glossary | Replace the entry and persist the glossary as YAML. | glossary-update-json | gh gloss glossary update --input-format json atom user | normal | Supply one JSON object with the complete entry fields on stdin. |
| glossary | Exit 2 with a diagnostic and preserve the glossary file. | glossary-json-invalid | gh gloss glossary create --input-format json atom user | edge | Supply malformed JSON or more than one object. |
| glossary | Print one JSON object containing the entry fields. | glossary-get-json | gh gloss glossary get --json atom user | normal | The requested entry exists. |
| glossary | Print an empty JSON array. | glossary-list-json | gh gloss glossary list --json atom | normal | The selected glossary has no atoms. |

#### Concept aliases and precedence

```yaml
concept:
  id: Exact case-sensitive key in the concepts map.
  meaning: Required nonblank definition used by explain.
  aliases: Optional list of synonymous phrases compared using phrase normalization.
  preferred_expressions: Optional ordered list of expression IDs. First eligible expression wins for a requested surface.
  validation:
    - Reject unknown or repeated IDs in preferred_expressions.
    - Reject duplicate normalized aliases on a single concept.
    - Allow shared aliases across concepts. Resolve them only when visibility and topic leave one match.

precedence:
  resolve:
    - Filter concepts by project and by topic when given.
    - Look up the exact concept ID first.
    - Otherwise look up the normalized alias. Return a unique match or report no match or ambiguity.
  explain:
    - Look up the exact visible concept ID and show its authored definition.
    - List preferred expressions in declared order after removing entries outside the active project.
  advice_and_generation:
    - Use an eligible exact expression for the input phrase first. Preserve explicit verb meaning.
    - If an exact expression exists but is ineligible for the target, report the failure without substituting a different expression.
    - Otherwise resolve the input as a concept ID or alias.
    - Choose the first preferred expression eligible for the active project and target surface.
    - Report no recommendation if the concept is ambiguous or has no eligible preference.
    - For generation choose one expression eligible for all requested surfaces and render it across those surfaces.
  topic_filter:
    commands: [resolve, explain]
    limit: One exact topic ID per invocation.
    invalid_usage: Repeating --topic or using it with advice, batch advice, generation or search exits 2.
    deferred: Topic filtering for advice and search and any multi-topic match rules.
```

#### Constraints

| concept | id | rule |
| --- | --- | --- |
| glossary | known-parts | Every part of an accepted expression must exist in the glossary |
| naming | word-order | Match fixed word patterns and preserve order when rendering |
| naming | verb-meaning | Preserve semantic distinctions such as get for available data and fetch for remote or asynchronous retrieval |
| naming | surface | Enforce allowed surfaces before rendering a name |
| naming.semantic | model-role | Use Ollama only to produce vectors. Derive names and explanations from glossary data and rules. |
| naming.semantic | embedding-inputs | When a command needs semantic lookup prepare the term and expression vectors before ranking. Reuse cached vectors for unchanged inputs with the same model and preprocessing identity. |
| glossary.scope | cwd-project | Use the basename of the current working directory as the project ID unless --project explicitly supplies an ID |
| glossary.scope | entry-scope | An atom or concept may declare a nonempty projects list or global true. Legacy entries with neither declaration are global. |
| glossary.scope | scope-filter | Filter entries before matching ranking or displaying vocabulary; require all parts of a candidate expression to be in scope |
| glossary.scope | scope-validation | Validate scope declarations and references across the complete glossary even when invoked from a project with a restricted view |
| glossary.topics | topic-labels | An atom or concept may declare a topics list of distinct nonblank IDs |
| glossary.topics | topic-filter | When requested require an explicit topic match on the entry and preserve project visibility |
| naming.semantic | embedding-offline | Exact and lexical commands run without loading or building the embedding index |

#### Specification concept registry

| description | id | parent |
| --- | --- | --- |
| Glossary data and curation | glossary |  |
| Rule-based naming and rendering | naming |  |
| Embedding-assisted lookup | naming.semantic | naming |
| Command-line behavior and output | cli |  |
| Project and global vocabulary visibility | glossary.scope | glossary |
| Topic labels for vocabulary lookup | glossary.topics | glossary |

#### Glossary loading and validation

```yaml
discovery:
  user_config:
    default_path: ~/.gh-chish-chosh-gloss/config.yaml
    format: YAML mapping with one required glossary_dir path
    example: |
      glossary_dir: ~/glossary
    purpose: Select one glossary directory shared by CLI invocations across projects on this computer.
  default_directory: Value of glossary_dir in the user config
  layout:
    atoms: atoms/user.yaml
    compounds: compounds/user_name.yaml
    expressions: expressions/get_user.yaml
    concepts: concepts/current_user.yaml
  override: --glossary-dir <path>
  rules:
    - Discover immediate *.yaml files in the four category directories and load them as one logical glossary. No index or manifest is required. A missing category directory represents an empty category.
    - Resolve a relative glossary_dir in the user config against the directory containing the config file. Expand a leading ~/ to the user's home directory.
    - Resolve a relative --glossary-dir override against the invocation directory.
    - Do not search the invocation directory or parent directories for glossary files.
    - Keep the glossary outside individual project repositories by default so projects share the same local vocabulary without storing copies in Git.
    - For project-filtered commands, use the invocation directory basename as the active project unless --project supplies an ID.
    - Selecting a glossary directory leaves the active project unchanged.
    - Nested invocation directories use the same project rule. Use explicit flags when selecting another glossary directory or project.
    - A missing config, invalid config, or missing glossary directory fails with a diagnostic naming the attempted path. Include setup instructions in the diagnostic.
    - An explicit --glossary-dir override takes precedence over user config.

entry_file_examples:
  atoms/get.yaml: |
    kind: verb
    meaning: Read a value that is already available.
  atoms/user.yaml: |
    kind: noun
    meaning: Person using the product.
  atoms/name.yaml: |
    kind: noun
    meaning: Human-readable label.
  compounds/user_name.yaml: |
    parts: [user, name]
    meaning: Human-readable name of a user.
  expressions/get_user.yaml: |
    pattern: [verb, noun]
    parts: [get, user]
    meaning: Read the user from the current context.
    allowed_surfaces: ["ts:function"]
  concepts/current_user.yaml: |
    meaning: The user associated with the active session.
    aliases: [authenticated user]
    preferred_expressions: [get_user]

schema:
  document: Each file contains one YAML mapping of entry fields. The directory determines the category and the filename stem is the entry ID. IDs used as filenames must be nonempty and fit in one filename component.
  categories:
    atoms: Map IDs to kind and meaning, with optional project scope and topics.
    compounds: Map IDs to ordered parts and meaning.
    expressions: Map IDs to ordered parts, pattern, meaning and allowed_surfaces.
    concepts: Map IDs to meaning and optional aliases, preferred_expressions, project scope and topics.
  rules:
    - Resolve references across all entry files. Reject filenames that collide on a case insensitive filesystem.
    - Require fields for each entry and reject unknown fields, unexpected types and unresolved references.
    - Entry-level metadata may include deprecated with a boolean value.
    - Validate the complete glossary before applying project or topic filters.
    - Keep scope declarations consistent with the project's existing global and projects rules.
    - Validate allowed_surfaces against the complete target IDs in the rendering contract.

normalization:
  identifiers: Compare entry IDs, references, project IDs and topic IDs exactly and case-sensitively.
  phrases: Trim leading and trailing whitespace, collapse internal whitespace and fold case for phrase and alias matching.
  preservation: Preserve word order and punctuation. Keep declared IDs and display text as authored.
  duplicate_handling:
    - Reject repeated YAML mapping keys and repeated entry IDs within a category.
    - Reject repeated aliases on the same concept after normalization.
    - Different concepts may share an alias. Apply project and topic filters and report ambiguity if multiple visible concepts still match.

diagnostics:
  stderr: Include the file path and field or entry when available. Include line and column when the parser provides them.
  stdout: Reserve for command results. Leave it empty when the glossary cannot be loaded or validated.
  exit_codes:
    0: Successful command, including a search with zero matches.
    1: Glossary load or validation failure, or a command that cannot produce its required result.
    2: Invalid command usage, such as an unknown flag or a missing required argument.

maintenance:
  status: Implemented single-entry maintenance against a single YAML file; the proposed layout uses one file per entry. See cli.sh for examples.
  entry_identity: Each entry is addressed by its kind and existing case-sensitive ID.
  read_scope: Maintainers can inspect all records in the selected glossary directory, including scoped and deprecated entries.
  storage: Entry files always use YAML, regardless of the CLI payload format.
  input: Create and update read one entry mapping from stdin. Use --input-format json for a JSON object. YAML is the default and may be selected with --input-format yaml. Update replaces the fields and preserves the ID.
  output: Get emits an entry mapping and list emits one ID per line by default. Use --json for an entry object or an array of IDs. Successful mutations leave stdout empty.
  invariants:
    - Create the category directory if needed. Create and update write only the target entry file. Delete removes only the target entry file. Preserve unrelated entries. Creating a duplicate or updating a missing entry fails.
    - Validate the resulting glossary before publishing the edit. A rejected edit leaves all entry files intact.
    - Reject removal while any surviving glossary entry refers to the target. Report the reference and let the maintainer decide how to resolve it.
    - Maintainers can mark a term deprecated when it needs to remain available for review or migration.

deferred:
  - Multiple configured glossary directories and merge precedence.
  - Automatic project-root detection; the invocation directory remains the project context.
```

#### JSON output contract

```yaml
naming:
  advice:
    command: gh gloss advise --json
    output: One JSON object with preferred, alternatives and notes.
    preferred: The rendered name selected for the requested target.
    alternatives: Ordered, distinct rendered names eligible for the same target and project.
    notes: Authored rationale or explanations derived from glossary rules.
    examples:
      get current user: getCurrentUser for ts:function
      fetch user: fetchUser for ts:function
    identity: These response fields contain rendered names and explanatory text. The concept lookup commands use stable concept IDs.
    empty_arrays: Always include alternatives and notes, even when empty.
  batch_advice:
    command: gh gloss advise-batch --json
    input: One JSON array of phrases on stdin.
    output: One array of advice objects in the same order and length as the input.
    duplicates: Preserve duplicate inputs and their positions.
    consistency: Each successful item equals standalone advice for the same input and glossary.
    empty_batch: Return an empty array and exit zero after loading a valid glossary.
    failure: If any item fails, return no results and identify the first failing item's zero-based input index on stderr.
  errors:
    stdout: Empty on failure. Success output is a single JSON document followed by a newline.
    stderr: Human-readable diagnostics. Structured error output is deferred.
    exit_codes:
      0: Success.
      1: Glossary or lookup failure, including an unresolvable batch item.
      2: Invalid invocation or malformed batch input, including a non-string array item.

glossary_maintenance:
  input: Create and update with --input-format json accept exactly one JSON object on stdin. The positional kind and ID identify the entry. The object contains only its fields.
  output: Get with --json emits the entry fields as one JSON object. List with --json emits a lexically sorted array of IDs for the selected kind or an empty array when there are no matches.
  parity: JSON and YAML inputs use the same entry fields, validation and reference checks. Each glossary entry file remains YAML.
  errors: Return exit 2 for invalid JSON syntax, duplicate object keys, a non-object root or extra input after the object. Return exit 1 if the edit violates the glossary contract. Write diagnostics to stderr, leave stdout empty and preserve all entry files on failure.

later_semantic_trial:
  proposed_command: gh gloss search --semantic --json
  output: Ranked expression matches for the original input phrase.
  identity: Each result identifies the stable expression ID. Rendered names belong to advice and depend on its target.
  similarity: Higher means closer under the selected model and similarity metric. It is neither a probability nor a calibrated confidence measure.
  scope: Only eligible expressions appear in results. Exact advice and alias lookup return no similarity or confidence field.
  ranking_and_failures: See semantic-search-contract.yaml for model identity, provisional thresholds, tie rules and failure behavior.
```

#### Context and surface rendering

```yaml
targets:
  - id: "ts:function"
    context: ts
    surface: function
    renderer: lowerCamelCase
    example: getCurrentUser
  - id: "api:route"
    context: api
    surface: route
    renderer: lowercase words joined by hyphens
    example: get-current-user
  - id: "sql:column"
    context: sql
    surface: column
    renderer: lowercase words joined by underscores
    example: get_current_user

shared_example:
  expression_id: get_current_user
  ordered_parts: [get, current, user]

rules:
  - Accept only the listed context and surface pairs. Compare both identifiers exactly.
  - Store complete target IDs in an expression's allowed_surfaces list.
  - Expand compounds into their ordered atom parts. Preserve the order and meaning of the selected expression.
  - Use atom IDs as rendering words. Split at underscores and lower-to-upper boundaries, so byId contributes by and id.
  - Lowercase the words. For lowerCamelCase capitalize the first letter of each word after the first and join without a separator.
  - Render a route as a single segment. Render a SQL column as an unquoted name.

commands:
  advise_and_batch: Combine --context and --surface into one target and apply the same renderer in every output format.
  generate:
    - Parse --surfaces as a comma-separated list of distinct target IDs and preserve caller order.
    - Select one expression eligible for every requested target before emitting any variant.
    - Return all variants together. If the expression cannot serve every target, report the failing target and leave stdout empty.

failure_codes:
  invalid_usage: Exit 2 for unknown pairs, malformed target lists or repeated targets.
  ineligible_expression: Exit 1 for a known target excluded by the expression or by project scope.
  invalid_glossary: Exit 1 if allowed_surfaces names an unsupported pair.
```

#### Semantic search model and ranking

```yaml

model:
  backend: Local Ollama /api/embed
  initial_model: "embeddinggemma:300m"
  expected_dimensions: 768
  identity: Use the full digest of the installed model. Record it for benchmarks and cache reuse.
  provisioning: Report the missing model and the manual pull command. A semantic query never downloads a model automatically.
  sources:
    - https://ollama.com/library/embeddinggemma
    - https://ai.google.dev/gemma/docs/embeddinggemma/model_card
    - https://docs.ollama.com/api/embed
    - https://docs.ollama.com/api/tags

inputs:
  query_template: "task: search result | query: {query}"
  expression_template: "title: {expression_id} | text: {ordered_words}. {meaning}"
  selection: Apply current project visibility before scoring. Rank expressions only in this trial.
  validation: Require finite nonzero vectors of the expected length. Disable silent truncation.

ranking:
  metric: Cosine similarity
  minimum_similarity: 0.60
  maximum_matches: 5
  defaults_status: Provisional trial settings. Tune on labelled glossary positives and unrelated queries before wider rollout.
  ordering: Compare unrounded scores descending. Break equal scores by expression ID ascending with a case-sensitive lexical comparison.
  empty_result: Exit 0 and return an empty matches array when no eligible score meets the inclusive threshold.
  interpretation: Scores measure similarity. Semantic search returns suggestions and never selects a canonical concept or expression on its own.

cache:
  identity: Key each vector by model digest, dimensions, preprocessing version and a hash of the exact text sent for embedding.
  reuse: Reuse valid vectors for unchanged inputs. Re-embed entries whose embedding text changes.
  rebuild: Use a separate cache namespace when model digest, dimensions or preprocessing version changes.
  eligibility: Use the current glossary and project scope on every search. A deleted or restricted entry cannot appear merely because its vector is cached.
  recovery: Treat unreadable or invalid vectors as misses. Publish only complete cache entries.

failure:
  backend_unavailable: Exit 1 with empty stdout and an actionable stderr diagnostic. Do not substitute lexical results for an explicit semantic request.
  actionable_details: Distinguish an unreachable Ollama service, a missing model, a timeout and an invalid embedding response.
  lexical_behavior: The search command without --semantic and all exact commands continue to work independently of Ollama.

verification:
  - Use controlled vectors to test the inclusive threshold, result limit, tie order and empty result.
  - Compare semantic search against lexical search on engineering paraphrases, confusable terms and unrelated queries before revising defaults.
  - Record model digest, threshold, retrieval quality, cold and warm latency and cache behavior.
```

#### Use cases

| behavior | concept | id | user |
| --- | --- | --- | --- |
| Get a preferred name for a phrase on a specific surface | naming | advise | Developer |
| Detect invalid references and rules before distributing a glossary | glossary | validate | Glossary maintainer |
| Count visible entries and search for terms including deprecated matches | glossary | curate | Glossary maintainer |
| Resolve a phrase or synonym and explain the concept and preferred expressions | glossary | resolve | Developer |
| Generate corresponding names for multiple surfaces | naming | generate | Developer |
| Consume structured advice and submit batches | cli | automate | Script or AI agent |
| Find relevant glossary expressions for a phrase without an exact match | naming.semantic | semantic | Developer |
| Reuse a glossary across projects while controlling which atoms and concepts each project can see | glossary.scope | scope | Glossary maintainer |
| Resolve a phrase or explain a concept in a topic such as tooling | glossary.topics | topic-lookup | Developer |
| Add, inspect, revise and remove essential vocabulary in a selected glossary | glossary | maintain | Glossary maintainer |

## Usage and draft contracts

### Specification sources

#### Atom vocabulary (grouped for illustration)

```yaml
atoms:
  get:
    kind: verb
    meaning: "read already-available value"
  fetch:
    kind: verb
    meaning: "retrieve from external or asynchronous source"
  user:
    kind: noun
    meaning: "person using the product"
  active:
    kind: adjective
    meaning: "currently enabled or in active state"
  current:
    kind: adjective
    meaning: "associated with the active session or context"
  name:
    kind: noun
    meaning: "human-readable label for an entity"
```

#### CLI usage and proposed directory maintenance

```bash
# CLI examples. Select a local glossary fixture before running them.
# After installing gh-chish-chosh-gloss, configure the local alias:
# gh alias set gloss chish-chosh-gloss
# Each example also works with gh chish-chosh-gloss in place of gh gloss.
# Illustrative successful outputs assume a glossary with the matching entries.

# Ask for naming advice in a specific context and surface (human-friendly concise output)
gh gloss advise "get current user" --context ts --surface function --format concise
# Expected stdout: getCurrentUser

# Ask for naming advice with detailed explanation
gh gloss advise "get current user" --context ts --surface function --format explicit
# See Expected output examples → Explicit advice.

# Get structured JSON output (ideal for AI agents)
gh gloss advise "get current user" --context ts --surface function --json
# See Expected output examples → JSON advice.

# Generate naming variants across multiple surfaces automatically
gh gloss generate "get current user" --surfaces ts:function,api:route,sql:column
# See Expected output examples → Multi-surface generation.

# Resolve a phrase or synonym to a known concept
gh gloss resolve "authenticated user"
# Expected match: current_user

# Explain a concept, including preferred expressions and rationale
gh gloss explain current_user
# See Expected output examples → Concept explanation.

# Count vocabulary visible in the active project
gh gloss stats
# See Expected output examples → Glossary counts.

# Search for related terms and concepts
gh gloss search user
# Expected matches include: current_user, get_user, fetch_user

# Search for deprecated terms matching a query
gh gloss search user --deprecated
# Expected stdout: no deprecated matches in this example glossary.

# Validate glossary configuration for errors or conflicts
gh gloss validate
# Expected exit status: 0 for a valid glossary. Success text is open.

# Batch advice (useful for scripts or AI pipelines)
echo '["get user","fetch user","user name"]' | gh gloss advise-batch --context ts --surface function --json
# See Expected output examples → Batch advice.

# Resolve a shared alias in a topic and explain the resulting concept.
gh gloss resolve "runner" --topic tooling
# Expected match: task_runner
gh gloss explain task_runner --topic tooling
# Expected definition: Tool that runs a project task.

# Maintenance commands. These examples select an isolated glossary directory.
maintenance_dir=$(mktemp -d)
maintenance_glossary="$maintenance_dir/glossary"
mkdir -p "$maintenance_glossary"

# Add an essential project term. Create writes atoms/user.yaml.
gh gloss glossary create --glossary-dir "$maintenance_glossary" atom user <<'YAML'
kind: noun
meaning: Person using the product.
YAML

# List atom IDs and read the YAML fields for a single entry.
gh gloss glossary list --glossary-dir "$maintenance_glossary" atom
# Expected stdout: user
gh gloss glossary get --glossary-dir "$maintenance_glossary" atom user
# JSON output for scripts uses the same glossary directory.
gh gloss glossary list --glossary-dir "$maintenance_glossary" --json atom
# Expected stdout: ["user"]
gh gloss glossary get --glossary-dir "$maintenance_glossary" --json atom user
# Expected stdout: {"kind":"noun","meaning":"Person using the product."}

# Revise the complete entry while keeping its ID stable.
gh gloss glossary update --glossary-dir "$maintenance_glossary" --input-format json atom user <<'JSON'
{"kind":"noun","meaning":"Person with access to the product."}
JSON

# Remove an unreferenced entry and validate the resulting glossary.
gh gloss glossary delete --glossary-dir "$maintenance_glossary" atom user
gh gloss validate --glossary-dir "$maintenance_glossary"
# Expected exit status: 0. A referenced entry would be retained with a diagnostic.
```

#### Expected output examples

Short expected results appear in the command comments above. These longer examples illustrate proposed output for a glossary with matching entries. The JSON examples follow the JSON output contract. Text formatting remains illustrative.

[Explicit advice](#explicit-advice) · [JSON advice](#json-advice) · [Multi-surface generation](#multi-surface-generation) · [Concept explanation](#concept-explanation) · [Glossary counts](#glossary-counts) · [Batch advice](#batch-advice)

##### Explicit advice

```text
getCurrentUser
Use get for an already-available user. Use fetchCurrentUser when retrieval can trigger remote I/O.
```

##### JSON advice

```json
{
  "preferred": "getCurrentUser",
  "alternatives": [],
  "notes": ["Use get for an already-available user."]
}
```

##### Multi-surface generation

```text
ts:function  getCurrentUser
api:route    get-current-user
sql:column   get_current_user
```

##### Concept explanation

```text
current_user
The user associated with the active session.
Preferred function name for reading an available value: getCurrentUser
```

##### Glossary counts

```text
Project: chish-chosh-gloss
Atoms: 8
Compounds: 1
Expressions: 4
Concepts: 3
Deprecated entries: 0
```

##### Batch advice

```json
[
  {"preferred": "getUser", "alternatives": [], "notes": []},
  {"preferred": "fetchUser", "alternatives": ["getUser"], "notes": ["'fetch' is preferred when retrieval may trigger IO or remote access.", "'get' is reserved for local or already-available data."]},
  {"preferred": "userName", "alternatives": [], "notes": []}
]
```

#### Compound vocabulary (grouped for illustration)

```yaml
compounds:
  user_name:
    parts: [user, name]
    meaning: "human-readable user name"
```

#### Concept vocabulary (grouped for illustration)

```yaml
concepts:
  current_user:
    meaning: The user associated with the active session.
    aliases: [authenticated user]
    preferred_expressions: [get_current_user]
  task_runner:
    meaning: Tool that runs a project task.
    aliases: [runner]
    topics: [tooling, automation]
  job_runner:
    meaning: Product component that executes queued jobs.
    aliases: [runner]
    topics: [product]
```

#### Expression vocabulary (grouped for illustration)

```yaml
expressions:
  get_user:
    pattern: [verb, noun]
    parts: [get, user]
    meaning: "read user from current context"
    allowed_surfaces: ["ts:function"]

  fetch_user:
    pattern: [verb, noun]
    parts: [fetch, user]
    meaning: "retrieve user from remote source"
    allowed_surfaces: ["ts:function"]

  get_current_user:
    pattern: [verb, adjective, noun]
    parts: [get, current, user]
    meaning: "read the user associated with the active session"
    allowed_surfaces: ["ts:function", "api:route", "sql:column"]

  user_name:
    pattern: [noun, noun]
    parts: [user, name]
    meaning: "human-readable name for a user"
    allowed_surfaces: ["ts:function"]
```

#### Draft grammar

```yaml
term_types:
  verb: [get, fetch, create]
  noun: [user, account]
  adjective: [active, current]
  qualifier:
    optional: true
    examples: [byId, fromApi]
  compound: [user_name, access_token]

core_patterns:
  - parts: [verb, noun]
    example: getUser
  - parts: [verb, adjective, noun]
    example: getActiveUser
  - parts: [adjective, noun]
    example: activeUser
  - parts: [noun, noun]
    example: userProfile
  - parts: [verb, noun, qualifier]
    example: getUserById

rules:
  - Preserve the fixed word order.
  - Require all parts to exist in the glossary.
  - Preserve verb meanings such as the distinction between get and fetch.
  - Preserve noun order because userProfile and profileUser differ in meaning.

rendering:
  expression: get_current_user
  examples:
    "ts:function": getCurrentUser
    "api:route": get-current-user
    "sql:column": get_current_user

concept_overrides:
  description: Define preferred expressions and prevent invalid combinations for important meanings.
  examples: [current_user, access_token]

resolution_flow: [input, tokenize, match pattern, validate, rank, render]

core_idea: A small set of word types, fixed patterns and automatic formatting keep naming consistent.
```

#### Typed JSON payload examples

```ts
export type AdviceResult = {
  preferred: string;
  alternatives: string[];
  notes: string[];
};

// gh gloss advise "fetch user" --context ts --surface function --json
export const fetchUserAdvice: AdviceResult = {
  preferred: "fetchUser",
  alternatives: ["getUser"],
  notes: [
    "'fetch' is preferred when retrieval may trigger IO or remote access.",
    "'get' is reserved for local or already-available data.",
  ],
};

// gh gloss advise "get current user" --context ts --surface function --json
export const currentUserAdvice: AdviceResult = {
  preferred: "getCurrentUser",
  alternatives: [],
  notes: ["Use get for an already-available user."],
};

export type BatchAdviceInput = string[];
export type BatchAdviceResult = AdviceResult[];

// gh gloss advise-batch --context ts --surface function --json
export const batchInput: BatchAdviceInput = ["get user", "fetch user", "user name"];
export const batchAdvice: BatchAdviceResult = [
  { preferred: "getUser", alternatives: [], notes: [] },
  fetchUserAdvice,
  { preferred: "userName", alternatives: [], notes: [] },
];

export const emptyBatchInput: BatchAdviceInput = [];
export const emptyBatchResult: BatchAdviceResult = [];

// Proposed follow-up: gh gloss search "receive current user" --semantic --json
export type SemanticSearchSketch = {
  input: string;
  matches: { expression_id: string; similarity: number }[];
};

export const semanticSearch: SemanticSearchSketch = {
  input: "receive current user",
  matches: [
    { expression_id: "get_current_user", similarity: 0.92 },
    { expression_id: "fetch_current_user", similarity: 0.81 },
  ],
};

// Glossary maintenance payloads. Kind and ID are positional arguments.
type EntryMetadata = { meaning: string; deprecated?: boolean };

// Runtime validation also requires project IDs to be unique and nonblank.
type EntryScope = (
  | { global: true; projects?: never }
  | { global?: never; projects?: [string, ...string[]] }
) & { topics?: string[] };

export type GlossaryEntriesByKind = {
  atom: EntryMetadata & EntryScope & {
    kind: "verb" | "noun" | "adjective" | "qualifier";
  };
  compound: EntryMetadata & { parts: string[] };
  expression: EntryMetadata & {
    parts: string[];
    pattern: string[];
    allowed_surfaces: ("ts:function" | "api:route" | "sql:column")[];
  };
  concept: EntryMetadata & EntryScope & {
    aliases?: string[];
    preferred_expressions?: string[];
  };
};

export type GlossaryEntryPayload<K extends keyof GlossaryEntriesByKind> =
  GlossaryEntriesByKind[K];
export type GlossaryListResult = string[];

// gh gloss glossary update --input-format json atom user
export const updateUserAtom: GlossaryEntryPayload<"atom"> = {
  kind: "noun",
  meaning: "Person with access to the product.",
};

// gh gloss glossary get --json atom user (before the update)
export const readUserAtom: GlossaryEntryPayload<"atom"> = {
  kind: "noun",
  meaning: "Person using the product.",
};

// gh gloss glossary list --json atom
export const listUserAtoms: GlossaryListResult = ["user"];
export const emptyAtomList: GlossaryListResult = [];
```

#### Project scope fields on draft glossary entries

```yaml
atoms:
  user:
    kind: noun
    meaning: person using the product
    projects: [chish-chosh-gloss, another-project]
  account:
    kind: noun
    meaning: record that identifies a customer
    global: true
concepts:
  current_user:
    projects: [chish-chosh-gloss]
  access_token:
    global: true
```

#### Topic labels on draft glossary entries

```yaml
# Metadata fragment for existing vocabulary entries.
atoms:
  runner:
    topics: [tooling, automation]
concepts:
  task_runner:
    topics: [tooling, automation]
  job_runner:
    topics: [product]
```


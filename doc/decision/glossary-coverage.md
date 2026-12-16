# Glossary coverage and naming advice

## Problem

### Title
Glossary coverage and naming advice

### Goal
Choose how much vocabulary to curate and how Gloss should advise on function names, class names and other naming surfaces.

### Description
Gloss has two jobs. It manages project vocabulary and recommends names from developer or agent prompts. Glossary commands need authoritative local data. Naming commands also need a predictable response when part of a phrase falls outside that data. The [use cases](../design-meta/examples/usecases.csv) and [CLI examples](../design-meta/examples/cli-usecases.csv) define the workflows under review.

### Notes
- ![Strict curated advice scores 0.836 overall, local composition 0.754 and exhaustive coverage 0.164. Scenarios and criteria carry equal weights.](glossary-coverage.svg)
- Provisional recommendation. Start with essential terms and strict advice. Pilot local composition for ordinary words behind explicit opt-in. Keep strict advice as the baseline for automation. Exhaustive coverage warrants a separate pilot only if the intended users need every name component governed and can sustain review.
- Curate concepts, aliases and distinctions that affect interpretation or policy, such as whether get and fetch imply different operations. Record project and topic scope, prohibited forms, preferred expressions and deprecations locally. Ordinary words enter the curated glossary when they acquire project-specific meaning or naming rules.
- Semantic lookup can recover a paraphrase by retrieving visible glossary expressions. It cannot supply a missing definition or establish that an unknown token is safe to compose. Evaluate semantic retrieval separately so its benefit is not attributed to lexicon fallback.
- Fallback applies only to genuinely unknown ordinary tokens in advice. Ambiguous, deprecated, restricted or policy-barred matches follow local rules and never trigger fallback. Preserve input order and apply the same grammar and per-surface rendering checks. If an unresolved term could change meaning, or any requested surface fails, return an actionable refusal. For a mixed batch, compare per-item provenance and failure handling against the existing batch contract before choosing its output shape.
- Fallback choices. A strict error is cheap, deterministic and actionable when it identifies missing terms. A downloaded public lexicon can support offline checking and conservative composition after provisioning. Its version, licensing and update process need review, and lexical membership supplies no project semantics. A dictionary API adds outage, latency, quota and data-sharing concerns. An LLM can propose interpretations or names for unfamiliar phrases, with variable output and additional validation and review. Evaluate remote fallbacks as opt-in suggestion sources if local composition falls short. Require explicit data-sharing consent, apply local policy to every output and keep proposed vocabulary out of the glossary until reviewed.
- Pilot design. Replay the same held-out set of at least 50 representative requests from two projects across all three approaches. Include functions and classes, known project distinctions, ordinary gaps, genuinely unknown terms, scope restrictions, deprecated names, multi-surface generation and mixed agent batches. Sample real naming work with approved examples. Freeze the starting glossary and lexicon versions, and separate vocabulary used to build the fixtures from held-out requests.
- Measure maintenance independently. Log initial curation time, active reviewer minutes per added, changed and removed term, entries and dependent expressions touched per change, and stale references found after deletion. Record agent preparation and human review time separately. Include lexicon upgrades and fallback rule changes in hybrid operating effort.
- Measure usefulness independently. Report accepted first recommendations divided by all eligible prompts, coverage, correct abstention on unsafe or ambiguous prompts, misleading suggestions, policy violations, manual edits and time to an accepted name. Split results by known versus gap cases, function versus class, and interactive versus batch usage. Track fallback source, repeated-run agreement, and cold and warm p95 latency.
- Proposed pilot gate. Adopt local composition only if it improves accepted first recommendations on ordinary gaps by at least 15 percentage points versus strict curated advice, produces zero scope or policy violations in the test set, and increases monthly maintenance time by at most 25% versus strict curation. Report counts and denominators with the rates. Revisit these planning thresholds with maintainers before the pilot. No benchmark or pilot has been run.

## Alternatives

### Exhaustive local glossary
Require local definitions for every component used in supported names. Agents draft additions and update references, while maintainers review meaning, aliases and deletions. An uncovered term stops advice until curated.

### Essential glossary with strict advice
Maintain a human-sized glossary for domain concepts and naming distinctions. Render covered expressions and return an actionable error for unknown components. Developers can finish uncovered names manually.

### Essential glossary with local composition
Use the same curated core and offer optional deterministic composition using an approved local lexicon for ordinary gaps. Mark composed suggestions with provenance. Unresolved or semantically ambiguous phrases still require review or abstention.

## Scenarios

### Curate and inspect project terminology
Maintainers add, revise and remove concepts. Resolve, explain, search, stats and validate use local glossary data and respect scope where applicable. Validation checks references across the corpus.

### Recommend a function or class name
A developer runs advise for one surface or generate for several. Covered phrases should explain local distinctions, such as get versus fetch. Novel phrases test usefulness beyond the authored YAML.

### Name symbols from scripts and AI agents
Structured advise and advise-batch need repeatable output, input-order preservation and actionable diagnostics. Scoped and barred results must remain excluded for every item.

## Decision Drivers

### Criteria

#### Maintenance effort
Ease of adding, correcting, reviewing and removing vocabulary, including dependent expressions and fallback upkeep.

#### Usefulness for the workflow
Likelihood of useful, correct results for representative requests, including appropriate abstention.

#### Operational feasibility
Practicality for humans and unattended agents, including setup, determinism, offline operation and review dependencies.

### Preference Justifications
- Curate and inspect project terminology: Maintenance effort over Usefulness for the workflow (strength 1.000000)
- Curate and inspect project terminology: Maintenance effort over Operational feasibility (strength 1.000000)
- Curate and inspect project terminology: Usefulness for the workflow over Operational feasibility (strength 1.000000)
- Recommend a function or class name: Maintenance effort over Usefulness for the workflow (strength 1.000000)
- Recommend a function or class name: Maintenance effort over Operational feasibility (strength 1.000000)
- Recommend a function or class name: Usefulness for the workflow over Operational feasibility (strength 1.000000)
- Name symbols from scripts and AI agents: Maintenance effort over Usefulness for the workflow (strength 1.000000)
- Name symbols from scripts and AI agents: Maintenance effort over Operational feasibility (strength 1.000000)
- Name symbols from scripts and AI agents: Usefulness for the workflow over Operational feasibility (strength 1.000000)

### Criteria Weights
- Name symbols from scripts and AI agents: Operational feasibility=0.333333, Maintenance effort=0.333333, Usefulness for the workflow=0.333333
- Curate and inspect project terminology: Operational feasibility=0.333333, Maintenance effort=0.333333, Usefulness for the workflow=0.333333
- Recommend a function or class name: Operational feasibility=0.333333, Maintenance effort=0.333333, Usefulness for the workflow=0.333333

## Scenario Rankings

### Curate and inspect project terminology
1. Essential glossary with strict advice (1.000000)
2. Essential glossary with local composition (0.803102)
3. Exhaustive local glossary (0.000000)

#### Evaluation Notes
Qualitative estimates on a 1 to 5 scale. Higher means lower effort, greater usefulness or easier operation. Equal weights and the aggregate give an orientation only. Compare the individual criteria before choosing.

##### Exhaustive local glossary
Useful for a team that governs every word. Ordinary vocabulary increases review volume and references to repair during deletions. Sustained coverage depends on agents and human review capacity.

Scores:
- Maintenance effort: 1
- Usefulness for the workflow: 4
- Operational feasibility: 2

##### Essential glossary with strict advice
Maintainers can concentrate on definitions, scope and deprecations that matter. Lookup intentionally covers curated terminology, and the smaller corpus is feasible to review by hand.

Scores:
- Maintenance effort: 5
- Usefulness for the workflow: 5
- Operational feasibility: 5

##### Essential glossary with local composition
Curated records retain the same value and lookup behavior. Lexicon maintenance adds an ownership task outside routine glossary edits.

Scores:
- Maintenance effort: 4
- Usefulness for the workflow: 5
- Operational feasibility: 5

### Recommend a function or class name
1. Essential glossary with local composition (0.750000)
2. Essential glossary with strict advice (0.695735)
3. Exhaustive local glossary (0.304265)

#### Evaluation Notes
Qualitative estimates on a 1 to 5 scale. Higher means lower effort, greater usefulness or easier operation. Equal weights and the aggregate give an orientation only. Compare the individual criteria before choosing.

##### Exhaustive local glossary
Covered names can be consistent across surfaces. Each novel component sends the developer or agent through curation first, so the score assumes a mature glossary.

Scores:
- Maintenance effort: 1
- Usefulness for the workflow: 4
- Operational feasibility: 2

##### Essential glossary with strict advice
Strong for common local phrases and easy to run offline. Missing ordinary components force manual naming even when the domain concept is known.

Scores:
- Maintenance effort: 5
- Usefulness for the workflow: 2
- Operational feasibility: 5

##### Essential glossary with local composition
Composition can bridge ordinary gaps while local rules retain control of recognized concepts and surface formatting. Useful output depends on recognizing when a gap is semantically significant.

Scores:
- Maintenance effort: 4
- Usefulness for the workflow: 4
- Operational feasibility: 4

### Name symbols from scripts and AI agents
1. Essential glossary with strict advice (0.812990)
2. Essential glossary with local composition (0.708449)
3. Exhaustive local glossary (0.187010)

#### Evaluation Notes
Qualitative estimates on a 1 to 5 scale. Higher means lower effort, greater usefulness or easier operation. Equal weights and the aggregate give an orientation only. Compare the individual criteria before choosing.

##### Exhaustive local glossary
A mature corpus gives agents deterministic, well-governed output. Uncovered inputs can trigger repeated proposals and review, especially across projects.

Scores:
- Maintenance effort: 1
- Usefulness for the workflow: 4
- Operational feasibility: 3

##### Essential glossary with strict advice
A predictable offline default for governed vocabulary. Callers handling open-ended requests need a recovery path for normal coverage gaps.

Scores:
- Maintenance effort: 5
- Usefulness for the workflow: 3
- Operational feasibility: 5

##### Essential glossary with local composition
Optional local composition can recover ordinary gaps consistently with a versioned lexicon. Callers need stable provenance and failure handling before consuming composed results unattended.

Scores:
- Maintenance effort: 4
- Usefulness for the workflow: 4
- Operational feasibility: 4

## Final Ranking

1. Essential glossary with strict advice (0.836242)
2. Essential glossary with local composition (0.753850)
3. Exhaustive local glossary (0.163758)

## Notes and Tradeoffs

- Aggregation method: equal_average

### Scenario Weights
- Name symbols from scripts and AI agents: 0.333333
- Curate and inspect project terminology: 0.333333
- Recommend a function or class name: 0.333333

### Scenario Criteria Weights
- Name symbols from scripts and AI agents: Operational feasibility=0.333333, Maintenance effort=0.333333, Usefulness for the workflow=0.333333
- Curate and inspect project terminology: Operational feasibility=0.333333, Maintenance effort=0.333333, Usefulness for the workflow=0.333333
- Recommend a function or class name: Operational feasibility=0.333333, Maintenance effort=0.333333, Usefulness for the workflow=0.333333

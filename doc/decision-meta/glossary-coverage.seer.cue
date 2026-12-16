package seer

config: {
	problem: {
		name: "glossary-coverage"
		title: "Glossary coverage and naming advice"
		goal: "Choose how much vocabulary to curate and how Gloss should advise on function names, class names and other naming surfaces."
		description: "Gloss has two jobs. It manages project vocabulary and recommends names from developer or agent prompts. Glossary commands need authoritative local data. Naming commands also need a predictable response when part of a phrase falls outside that data. The [use cases](../design-meta/examples/usecases.csv) and [CLI examples](../design-meta/examples/cli-usecases.csv) define the workflows under review."
		notes: [
			"![Strict curated advice scores 0.836 overall, local composition 0.754 and exhaustive coverage 0.164. Scenarios and criteria carry equal weights.](glossary-coverage.svg)",
			"Provisional recommendation. Start with essential terms and strict advice. Pilot local composition for ordinary words behind explicit opt-in. Keep strict advice as the baseline for automation. Exhaustive coverage warrants a separate pilot only if the intended users need every name component governed and can sustain review.",
			"Curate concepts, aliases and distinctions that affect interpretation or policy, such as whether get and fetch imply different operations. Record project and topic scope, prohibited forms, preferred expressions and deprecations locally. Ordinary words enter the curated glossary when they acquire project-specific meaning or naming rules.",
			"Semantic lookup can recover a paraphrase by retrieving visible glossary expressions. It cannot supply a missing definition or establish that an unknown token is safe to compose. Evaluate semantic retrieval separately so its benefit is not attributed to lexicon fallback.",
			"Fallback applies only to genuinely unknown ordinary tokens in advice. Ambiguous, deprecated, restricted or policy-barred matches follow local rules and never trigger fallback. Preserve input order and apply the same grammar and per-surface rendering checks. If an unresolved term could change meaning, or any requested surface fails, return an actionable refusal. For a mixed batch, compare per-item provenance and failure handling against the existing batch contract before choosing its output shape.",
			"Fallback choices. A strict error is cheap, deterministic and actionable when it identifies missing terms. A downloaded public lexicon can support offline checking and conservative composition after provisioning. Its version, licensing and update process need review, and lexical membership supplies no project semantics. A dictionary API adds outage, latency, quota and data-sharing concerns. An LLM can propose interpretations or names for unfamiliar phrases, with variable output and additional validation and review. Evaluate remote fallbacks as opt-in suggestion sources if local composition falls short. Require explicit data-sharing consent, apply local policy to every output and keep proposed vocabulary out of the glossary until reviewed.",
			"Pilot design. Replay the same held-out set of at least 50 representative requests from two projects across all three approaches. Include functions and classes, known project distinctions, ordinary gaps, genuinely unknown terms, scope restrictions, deprecated names, multi-surface generation and mixed agent batches. Sample real naming work with approved examples. Freeze the starting glossary and lexicon versions, and separate vocabulary used to build the fixtures from held-out requests.",
			"Measure maintenance independently. Log initial curation time, active reviewer minutes per added, changed and removed term, entries and dependent expressions touched per change, and stale references found after deletion. Record agent preparation and human review time separately. Include lexicon upgrades and fallback rule changes in hybrid operating effort.",
			"Measure usefulness independently. Report accepted first recommendations divided by all eligible prompts, coverage, correct abstention on unsafe or ambiguous prompts, misleading suggestions, policy violations, manual edits and time to an accepted name. Split results by known versus gap cases, function versus class, and interactive versus batch usage. Track fallback source, repeated-run agreement, and cold and warm p95 latency.",
			"Proposed pilot gate. Adopt local composition only if it improves accepted first recommendations on ordinary gaps by at least 15 percentage points versus strict curated advice, produces zero scope or policy violations in the test set, and increases monthly maintenance time by at most 25% versus strict curation. Report counts and denominators with the rates. Revisit these planning thresholds with maintainers before the pilot. No benchmark or pilot has been run.",
		]
	}
	reports: [{
		name: "decision"
		title: "Glossary coverage and naming advice"
		format: "markdown"
		filepath: "../decision/glossary-coverage.md"
		arguments: ["detail=full", "include-context=true", "include-weights=true", "include-alternative-descriptions=true", "include-evaluation-notes=true", "include-tradeoffs=true"]
	}]
	criteriaCatalog: [
		{name: "maintenance", title: "Maintenance effort", description: "Ease of adding, correcting, reviewing and removing vocabulary, including dependent expressions and fallback upkeep."},
		{name: "usefulness", title: "Usefulness for the workflow", description: "Likelihood of useful, correct results for representative requests, including appropriate abstention."},
		{name: "feasibility", title: "Operational feasibility", description: "Practicality for humans and unattended agents, including setup, determinism, offline operation and review dependencies."},
	] & [for _ in _criteria {{polarity: "benefit", valueType: "number"}}]
	alternatives: [
		{name: "exhaustive", title: "Exhaustive local glossary", description: "Require local definitions for every component used in supported names. Agents draft additions and update references, while maintainers review meaning, aliases and deletions. An uncovered term stops advice until curated."},
		{name: "curated", title: "Essential glossary with strict advice", description: "Maintain a human-sized glossary for domain concepts and naming distinctions. Render covered expressions and return an actionable error for unknown components. Developers can finish uncovered names manually."},
		{name: "hybrid", title: "Essential glossary with local composition", description: "Use the same curated core and offer optional deterministic composition using an approved local lexicon for ordinary gaps. Mark composed suggestions with provenance. Unresolved or semantically ambiguous phrases still require review or abstention."},
	]
	scenarios: [for workflow in _workflows {
		name: workflow.name
		title: workflow.title
		description: workflow.description
		activeCriteria: [for key in _criteria {criterionName: key}]
		preferences: {
			method: "ahp_pairwise"
			scale: "saaty_1_9"
			comparisons: [for i, a in _criteria for j, b in _criteria if i < j {
				moreImportantCriterionName: a
				lessImportantCriterionName: b
				strength: 1
			}]
		}
	}]
	evaluations: [for workflow in _workflows {
		scenarioName: workflow.name
		description: "Qualitative estimates on a 1 to 5 scale. Higher means lower effort, greater usefulness or easier operation. Equal weights and the aggregate give an orientation only. Compare the individual criteria before choosing."
		evaluations: [for candidate in workflow.candidates {
			alternativeName: candidate.name
			description: candidate.reason
			values: {
				for i, key in _criteria {
					(key): {kind: "number", value: candidate.scores[i]}
				}
			}
		}]
	}]
	aggregation: method: "equal_average"
}

_criteria: ["maintenance", "usefulness", "feasibility"]

_workflows: [
	{
		name: "glossary_management"
		title: "Curate and inspect project terminology"
		description: "Maintainers add, revise and remove concepts. Resolve, explain, search, stats and validate use local glossary data and respect scope where applicable. Validation checks references across the corpus."
		candidates: [
			{name: "exhaustive", scores: [1, 4, 2], reason: "Useful for a team that governs every word. Ordinary vocabulary increases review volume and references to repair during deletions. Sustained coverage depends on agents and human review capacity."},
			{name: "curated", scores: [5, 5, 5], reason: "Maintainers can concentrate on definitions, scope and deprecations that matter. Lookup intentionally covers curated terminology, and the smaller corpus is feasible to review by hand."},
			{name: "hybrid", scores: [4, 5, 5], reason: "Curated records retain the same value and lookup behavior. Lexicon maintenance adds an ownership task outside routine glossary edits."},
		]
	},
	{
		name: "interactive_advice"
		title: "Recommend a function or class name"
		description: "A developer runs advise for one surface or generate for several. Covered phrases should explain local distinctions, such as get versus fetch. Novel phrases test usefulness beyond the authored YAML."
		candidates: [
			{name: "exhaustive", scores: [1, 4, 2], reason: "Covered names can be consistent across surfaces. Each novel component sends the developer or agent through curation first, so the score assumes a mature glossary."},
			{name: "curated", scores: [5, 2, 5], reason: "Strong for common local phrases and easy to run offline. Missing ordinary components force manual naming even when the domain concept is known."},
			{name: "hybrid", scores: [4, 4, 4], reason: "Composition can bridge ordinary gaps while local rules retain control of recognized concepts and surface formatting. Useful output depends on recognizing when a gap is semantically significant."},
		]
	},
	{
		name: "agent_batch"
		title: "Name symbols from scripts and AI agents"
		description: "Structured advise and advise-batch need repeatable output, input-order preservation and actionable diagnostics. Scoped and barred results must remain excluded for every item."
		candidates: [
			{name: "exhaustive", scores: [1, 4, 3], reason: "A mature corpus gives agents deterministic, well-governed output. Uncovered inputs can trigger repeated proposals and review, especially across projects."},
			{name: "curated", scores: [5, 3, 5], reason: "A predictable offline default for governed vocabulary. Callers handling open-ended requests need a recovery path for normal coverage gaps."},
			{name: "hybrid", scores: [4, 4, 4], reason: "Optional local composition can recover ordinary gaps consistently with a versioned lexicon. Callers need stable provenance and failure handling before consuming composed results unattended."},
		]
	},
]

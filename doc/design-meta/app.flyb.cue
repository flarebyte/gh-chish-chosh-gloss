package flyb

source: "chish-chosh-gloss"
name:   "chish-chosh-gloss"
modules: ["gloss"]

reports: [{
	title:    "Chish Chosh Gloss specification"
	filepath: "../design/project.md"
	sections: [
		#Section & {title: "Overview and milestones", _entries: ["project", "milestones", "open-decisions"]},
		#Section & {title: "Requirements", _entries: ["usecases", "cli-usecases", "cli-flows", "constraints", "glossary-contract", "concept-contract", "rendering-contract", "json-contract", "semantic-contract", "acceptance", "glossary-concepts"]},
		#Section & {title: "Usage and draft contracts", _entries: ["grammar", "atoms", "compounds", "expressions", "concept-example", "cli", "cli-outputs", "payloads", "project-scope", "topics"]},
	]
}]

#Section: {
	title: string
	_entries: [...string]
	sections: [{title: "Specification sources", notes: _entries}]
}

#Table: {arguments: ["format-csv=table"], labels: ["csv"], ...}

notes: [
	{name: "acceptance", title: "Acceptance criteria", filepath: "examples/acceptance.csv"} & #Table,
	{name: "atoms", title: "Draft atoms", filepath: "examples/atom.yaml"},
	{name: "cli", title: "First milestone examples and implemented maintenance commands", filepath: "examples/cli.sh"},
	{name: "cli-usecases", title: "CLI use cases and edge cases", filepath: "examples/cli-usecases.csv"} & #Table,
	{name: "cli-flows", title: "CLI pseudocode and embedding feasibility", filepath: "examples/cli-flows.yaml"},
	{
		name:  "cli-outputs"
		title: "Expected output examples"
		markdown: """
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
			"""
	},
	{name: "compounds", title: "Draft compounds", filepath: "examples/compound.yaml"},
	{name: "concept-contract", title: "Concept aliases and precedence", filepath: "examples/concept-contract.yaml"},
	{name: "concept-example", title: "Example concepts", filepath: "examples/concept.yaml"},
	{name: "constraints", title: "Constraints", filepath: "examples/constraints.csv"} & #Table,
	{name: "expressions", title: "Draft expressions", filepath: "examples/expressions.yaml"},
	{name: "glossary-concepts", title: "Specification concept registry", filepath: "examples/concepts.csv"} & #Table,
	{name: "grammar", title: "Draft grammar", filepath: "examples/grammar.yaml"},
	{name: "json-contract", title: "JSON output contract", filepath: "examples/json-contract.yaml"},
	{name: "glossary-contract", title: "Glossary loading and validation", filepath: "examples/glossary-contract.yaml"},
	{name: "payloads", title: "Typed JSON payload examples", filepath: "examples/payloads.ts"},
	{name: "project", title: "Glossary behavior and scope", filepath: "examples/project.yaml"},
	{name: "milestones", title: "Milestones", filepath: "examples/milestones.yaml"},
	{name: "open-decisions", title: "Open decisions", filepath: "examples/open-decisions.yaml"},
	{name: "project-scope", title: "Project scope fields on draft glossary entries", filepath: "examples/project-scope.yaml"},
	{name: "rendering-contract", title: "Context and surface rendering", filepath: "examples/rendering-contract.yaml"},
	{name: "semantic-contract", title: "Semantic search model and ranking", filepath: "examples/semantic-search-contract.yaml"},
	{name: "topics", title: "Topic labels on draft glossary entries", filepath: "examples/topics.yaml"},
	{name: "usecases", title: "Use cases", filepath: "examples/usecases.csv"} & #Table,
]
relationships: []

argumentRegistry: {
	version: "1"
	arguments: [{
		name:      "format-csv"
		valueType: "enum"
		scopes: ["note"]
		allowedValues: ["table", "raw"]
	}]
}

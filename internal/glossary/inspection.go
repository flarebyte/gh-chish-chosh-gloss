package glossary

import (
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Counts contains totals for entries visible in one project view.
type Counts struct {
	Atoms       int
	Compounds   int
	Expressions int
	Concepts    int
	Deprecated  int
}

// Match identifies one glossary entry found by lexical search.
type Match struct {
	Kind string
	ID   string
}

type entryCollection struct {
	kind    string
	entries map[string]*yaml.Node
}

func (view *View) collections() []entryCollection {
	return []entryCollection{
		{kind: "atom", entries: view.atoms},
		{kind: "compound", entries: view.compounds},
		{kind: "expression", entries: view.expressions},
		{kind: "concept", entries: view.concepts},
	}
}

// Counts returns entry and deprecated-entry totals for this project view.
func (view *View) Counts() Counts {
	var counts Counts
	for _, collection := range view.collections() {
		for _, entry := range collection.entries {
			if isDeprecated(entry) {
				counts.Deprecated++
			}
			switch collection.kind {
			case "atom":
				counts.Atoms++
			case "compound":
				counts.Compounds++
			case "expression":
				counts.Expressions++
			case "concept":
				counts.Concepts++
			}
		}
	}
	return counts
}

// Search returns matching visible entries ordered by kind and case-sensitive ID.
func (view *View) Search(query string, deprecatedOnly bool) []Match {
	query = normalizePhrase(query)
	var matches []Match
	for _, collection := range view.collections() {
		for id, entry := range collection.entries {
			if deprecatedOnly && !isDeprecated(entry) {
				continue
			}
			if matchesEntry(id, entry, query) {
				matches = append(matches, Match{Kind: collection.kind, ID: id})
			}
		}
	}
	kindOrder := map[string]int{"atom": 0, "compound": 1, "expression": 2, "concept": 3}
	sort.Slice(matches, func(i, j int) bool {
		if kindOrder[matches[i].Kind] != kindOrder[matches[j].Kind] {
			return kindOrder[matches[i].Kind] < kindOrder[matches[j].Kind]
		}
		return matches[i].ID < matches[j].ID
	})
	return matches
}

func matchesEntry(id string, entry *yaml.Node, query string) bool {
	if containsNormalizedID(id, query) ||
		containsNormalized(field(entry, "meaning").Value, query) {
		return true
	}
	if aliases := field(entry, "aliases"); aliases != nil {
		for _, alias := range aliases.Content {
			if containsNormalizedID(alias.Value, query) {
				return true
			}
		}
	}
	return false
}

func containsNormalized(text, query string) bool {
	return strings.Contains(normalizePhrase(text), query)
}

func containsNormalizedID(text, query string) bool {
	return containsNormalized(text, query) || containsNormalized(strings.ReplaceAll(text, "_", " "), query)
}

func isDeprecated(entry *yaml.Node) bool {
	deprecated := field(entry, "deprecated")
	if deprecated == nil {
		return false
	}
	var value bool
	return deprecated.Decode(&value) == nil && value
}

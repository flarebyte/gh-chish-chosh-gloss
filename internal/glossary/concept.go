package glossary

import (
	"errors"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	errConceptNotFound  = errors.New("no visible concept matches")
	errConceptAmbiguous = errors.New("ambiguous concept alias (use an exact ID or narrow the topic)")
)

// Term is an authored glossary ID and its definition.
type Term struct {
	ID      string
	Meaning string
}

// Explanation includes the concept and its visible preferences in authored order.
type Explanation struct {
	Concept     Term
	Preferences []Term
}

// Resolve uses a visible exact ID before a unique normalized alias.
func (view *View) Resolve(phrase, topic string) (string, error) {
	if matchesTopic(view.concepts[phrase], topic) {
		return phrase, nil
	}
	normalized := normalizePhrase(phrase)
	var match string
	for id, entry := range view.concepts {
		if !matchesTopic(entry, topic) {
			continue
		}
		aliases := field(entry, "aliases")
		if aliases == nil {
			continue
		}
		for _, alias := range aliases.Content {
			if normalizePhrase(alias.Value) != normalized {
				continue
			}
			if match != "" {
				return "", errConceptAmbiguous
			}
			match = id
			break
		}
	}
	if match == "" {
		return "", errConceptNotFound
	}
	return match, nil
}

// Explain looks up a visible concept by exact ID and returns authored definitions.
func (view *View) Explain(id, topic string) (Explanation, error) {
	concept := view.concepts[id]
	if !matchesTopic(concept, topic) {
		return Explanation{}, errConceptNotFound
	}
	result := Explanation{Concept: Term{ID: id, Meaning: field(concept, "meaning").Value}}
	if preferences := field(concept, "preferred_expressions"); preferences != nil {
		for _, preference := range preferences.Content {
			if entry := view.expressions[preference.Value]; entry != nil {
				result.Preferences = append(result.Preferences, Term{
					ID: preference.Value, Meaning: field(entry, "meaning").Value,
				})
			}
		}
	}
	return result, nil
}

func matchesTopic(entry *yaml.Node, topic string) bool {
	return entry != nil && (topic == "" || containsValue(field(entry, "topics"), topic))
}

func normalizePhrase(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

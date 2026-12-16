package glossary

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	errAdviceNoExactMatch = errors.New("no visible expression or concept matches")
	errAdviceAmbiguous    = errors.New("multiple visible expressions match the phrase")
)

// Advice is a rendered recommendation and its visible, authored rationale.
type Advice struct {
	Preferred    string   `json:"preferred"`
	Alternatives []string `json:"alternatives"`
	Notes        []string `json:"notes"`
}

// GeneratedName is one rendered name paired with its requested target ID.
type GeneratedName struct {
	Target string
	Name   string
}

type expressionSelection struct {
	id       string
	entry    *yaml.Node
	words    []string
	concept  *yaml.Node
	viaAlias bool
}

// Advise selects one visible expression eligible for every requested target.
func (view *View) Advise(phrase string, targets []Target) (Advice, error) {
	if err := validateTargets(targets); err != nil {
		return Advice{}, err
	}
	words := strings.Fields(normalizePhrase(phrase))
	if len(words) == 0 {
		return Advice{}, errAdviceNoExactMatch
	}
	selected, err := view.selectExpression(phrase, words, targets)
	if err != nil {
		return Advice{}, err
	}
	alternatives := view.adviceAlternatives(selected, targets)
	result := Advice{
		Preferred:    renderWords(selected.words, targets[0]),
		Alternatives: alternatives,
		Notes:        view.adviceNotes(selected, view.hasVerbContrast(selected, targets)),
	}
	if result.Alternatives == nil {
		result.Alternatives = []string{}
	}
	if result.Notes == nil {
		result.Notes = []string{}
	}
	return result, nil
}

// Generate selects one expression eligible for every target and renders it in target order.
func (view *View) Generate(phrase string, targets []Target) ([]GeneratedName, error) {
	if err := validateTargets(targets); err != nil {
		return nil, err
	}
	words := strings.Fields(normalizePhrase(phrase))
	if len(words) == 0 {
		return nil, errAdviceNoExactMatch
	}
	selected, err := view.selectExpression(phrase, words, targets)
	if err != nil {
		return nil, err
	}
	generated := make([]GeneratedName, 0, len(targets))
	for _, target := range targets {
		generated = append(generated, GeneratedName{
			Target: target.ID,
			Name:   renderWords(selected.words, target),
		})
	}
	return generated, nil
}

func validateTargets(targets []Target) error {
	if len(targets) == 0 {
		return errors.New("at least one naming target is required")
	}
	seen := make(map[string]bool, len(targets))
	for _, target := range targets {
		known, ok := LookupTarget(target.Context, target.Surface)
		if !ok || known.ID != target.ID {
			return fmt.Errorf("unsupported naming target %q", target.ID)
		}
		if seen[target.ID] {
			return fmt.Errorf("repeated naming target %q", target.ID)
		}
		seen[target.ID] = true
	}
	return nil
}

func (view *View) selectExpression(phrase string, words []string, targets []Target) (expressionSelection, error) {
	exact := view.exactExpressions(words)
	if len(exact) > 0 {
		eligible := make([]expressionSelection, 0, len(exact))
		for _, candidate := range exact {
			if targetsAllowed(candidate.entry, targets) {
				eligible = append(eligible, candidate)
			}
		}
		switch len(eligible) {
		case 0:
			denied := firstDeniedTarget(exact, targets)
			if denied == "" {
				return expressionSelection{}, errors.New("no single visible exact expression is eligible for all requested targets")
			}
			return expressionSelection{}, fmt.Errorf("visible exact expression is not allowed for target %s", denied)
		case 1:
			return eligible[0], nil
		default:
			return expressionSelection{}, errAdviceAmbiguous
		}
	}

	conceptID, err := view.Resolve(phrase, "")
	if err != nil {
		if errors.Is(err, errConceptAmbiguous) {
			return expressionSelection{}, errors.New("ambiguous concept alias (use an exact concept ID)")
		}
		return expressionSelection{}, err
	}
	concept := view.concepts[conceptID]
	preferences := field(concept, "preferred_expressions")
	var visiblePreferences []expressionSelection
	if preferences != nil {
		for _, preference := range preferences.Content {
			entry := view.expressions[preference.Value]
			if entry == nil {
				continue
			}
			expanded, ok := view.expressionWords(entry)
			if !ok {
				continue
			}
			candidate := expressionSelection{id: preference.Value, entry: entry, words: expanded, concept: concept, viaAlias: true}
			visiblePreferences = append(visiblePreferences, candidate)
			if targetsAllowed(entry, targets) {
				return candidate, nil
			}
		}
	}
	if len(visiblePreferences) > 0 {
		denied := firstDeniedTarget(visiblePreferences, targets)
		if denied == "" {
			return expressionSelection{}, errors.New("no single visible preferred expression is eligible for all requested targets")
		}
		return expressionSelection{}, fmt.Errorf("no preferred expression is eligible for target %s", denied)
	}
	return expressionSelection{}, errors.New("concept has no visible preferred expression")
}

func (view *View) exactExpressions(words []string) []expressionSelection {
	ids := make([]string, 0, len(view.expressions))
	for id := range view.expressions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var exact []expressionSelection
	for _, id := range ids {
		entry := view.expressions[id]
		expanded, ok := view.expressionWords(entry)
		if ok && slices.Equal(expanded, words) {
			exact = append(exact, expressionSelection{id: id, entry: entry, words: expanded})
		}
	}
	return exact
}

func (view *View) expressionWords(entry *yaml.Node) ([]string, bool) {
	parts := field(entry, "parts")
	var words []string
	for _, part := range parts.Content {
		if atom := view.atoms[part.Value]; atom != nil {
			words = append(words, splitIdentifier(part.Value)...)
			continue
		}
		compound := view.compounds[part.Value]
		if compound == nil {
			return nil, false
		}
		for _, atomPart := range field(compound, "parts").Content {
			if view.atoms[atomPart.Value] == nil {
				return nil, false
			}
			words = append(words, splitIdentifier(atomPart.Value)...)
		}
	}
	return words, len(words) > 0
}

func targetsAllowed(entry *yaml.Node, targets []Target) bool {
	allowed := field(entry, "allowed_surfaces")
	for _, target := range targets {
		if !containsValue(allowed, target.ID) {
			return false
		}
	}
	return true
}

func firstDeniedTarget(candidates []expressionSelection, targets []Target) string {
	for _, target := range targets {
		allowedByAny := false
		for _, candidate := range candidates {
			if containsValue(field(candidate.entry, "allowed_surfaces"), target.ID) {
				allowedByAny = true
				break
			}
		}
		if !allowedByAny {
			return target.ID
		}
	}
	return ""
}

func (view *View) adviceAlternatives(selected expressionSelection, targets []Target) []string {
	var alternatives []string
	seen := map[string]bool{}
	appendName := func(words []string) {
		name := renderWords(words, targets[0])
		if name != "" && name != renderWords(selected.words, targets[0]) && !seen[name] {
			seen[name] = true
			alternatives = append(alternatives, name)
		}
	}
	if selected.viaAlias {
		preferences := field(selected.concept, "preferred_expressions")
		selectedFound := false
		for _, preference := range preferences.Content {
			if preference.Value == selected.id {
				selectedFound = true
				continue
			}
			if !selectedFound {
				continue
			}
			entry := view.expressions[preference.Value]
			if entry == nil || !targetsAllowed(entry, targets) {
				continue
			}
			if words, ok := view.expressionWords(entry); ok {
				appendName(words)
			}
		}
		return alternatives
	}

	for _, candidate := range view.eligibleVerbCounterparts(selected, targets) {
		appendName(candidate.words)
	}
	return alternatives
}

func (view *View) adviceNotes(selected expressionSelection, hasContrast bool) []string {
	notes := []string{"Meaning: " + field(selected.entry, "meaning").Value}
	if selected.viaAlias && selected.concept != nil {
		notes = append(notes, "Concept: "+field(selected.concept, "meaning").Value)
	}
	if !hasContrast || len(selected.words) == 0 || (selected.words[0] != "get" && selected.words[0] != "fetch") {
		return notes
	}
	getMeaning := field(view.atoms["get"], "meaning")
	fetchMeaning := field(view.atoms["fetch"], "meaning")
	if getMeaning == nil || fetchMeaning == nil {
		return notes
	}
	if getMeaning.Value != "" && fetchMeaning.Value != "" {
		notes = append(notes, fmt.Sprintf("Use get for %s; use fetch for %s.", getMeaning.Value, fetchMeaning.Value))
	}
	return notes
}

func (view *View) hasVerbContrast(selected expressionSelection, targets []Target) bool {
	return len(view.eligibleVerbCounterparts(selected, targets)) > 0
}

func (view *View) eligibleVerbCounterparts(selected expressionSelection, targets []Target) []expressionSelection {
	if len(selected.words) == 0 || (selected.words[0] != "get" && selected.words[0] != "fetch") {
		return nil
	}
	counterpart := "get"
	if selected.words[0] == "get" {
		counterpart = "fetch"
	}
	var eligible []expressionSelection
	for _, candidate := range view.exactExpressions(append([]string{counterpart}, selected.words[1:]...)) {
		if targetsAllowed(candidate.entry, targets) {
			eligible = append(eligible, candidate)
		}
	}
	return eligible
}

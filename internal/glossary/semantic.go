package glossary

import "sort"

// SemanticExpression contains the visible authored text used to embed one expression.
type SemanticExpression struct {
	ID      string
	Words   []string
	Meaning string
}

// SemanticExpressions returns current project-visible expressions in ID order.
func (view *View) SemanticExpressions(deprecatedOnly bool) []SemanticExpression {
	ids := make([]string, 0, len(view.expressions))
	for id := range view.expressions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	expressions := make([]SemanticExpression, 0, len(ids))
	for _, id := range ids {
		entry := view.expressions[id]
		if deprecatedOnly && !isDeprecated(entry) {
			continue
		}
		words, _ := view.expressionWords(entry)
		if words == nil {
			words = []string{}
		}
		expressions = append(expressions, SemanticExpression{
			ID:      id,
			Words:   words,
			Meaning: field(entry, "meaning").Value,
		})
	}
	return expressions
}

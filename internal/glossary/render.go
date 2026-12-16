package glossary

import (
	"strings"
	"unicode"
)

// Target identifies a supported naming context and surface.
type Target struct {
	ID      string
	Context string
	Surface string
}

var targetCatalog = []Target{
	{ID: "ts:function", Context: "ts", Surface: "function"},
	{ID: "api:route", Context: "api", Surface: "route"},
	{ID: "sql:column", Context: "sql", Surface: "column"},
}

// LookupTarget returns a supported context and surface pair.
func LookupTarget(context, surface string) (Target, bool) {
	for _, target := range targetCatalog {
		if target.Context == context && target.Surface == surface {
			return target, true
		}
	}
	return Target{}, false
}

func supportedTargetIDs() []string {
	ids := make([]string, 0, len(targetCatalog))
	for _, target := range targetCatalog {
		ids = append(ids, target.ID)
	}
	return ids
}

func splitIdentifier(identifier string) []string {
	runes := []rune(identifier)
	var words []string
	var word strings.Builder
	flush := func() {
		if word.Len() == 0 {
			return
		}
		words = append(words, strings.ToLower(word.String()))
		word.Reset()
	}
	for index, current := range runes {
		if current == '_' {
			flush()
			continue
		}
		if index > 0 && unicode.IsUpper(current) && unicode.IsLower(runes[index-1]) {
			flush()
		}
		word.WriteRune(current)
	}
	flush()
	return words
}

func renderWords(words []string, target Target) string {
	lower := make([]string, len(words))
	for index, word := range words {
		lower[index] = strings.ToLower(word)
	}
	switch target.ID {
	case "ts:function":
		var result strings.Builder
		for index, word := range lower {
			if index > 0 && word != "" {
				runes := []rune(word)
				runes[0] = unicode.ToUpper(runes[0])
				word = string(runes)
			}
			result.WriteString(word)
		}
		return result.String()
	case "api:route":
		return strings.Join(lower, "-")
	case "sql:column":
		return strings.Join(lower, "_")
	default:
		return ""
	}
}

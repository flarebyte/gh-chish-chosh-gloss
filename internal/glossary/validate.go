package glossary

import (
	"fmt"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"
)

var requiredFields = map[string][]string{
	"atoms":       {"meaning", "kind"},
	"compounds":   {"meaning", "parts"},
	"expressions": {"meaning", "parts", "pattern", "allowed_surfaces"},
	"concepts":    {"meaning"},
}

var optionalFields = map[string][]string{
	"atoms":    {"global", "projects", "topics"},
	"concepts": {"global", "projects", "topics", "aliases", "preferred_expressions"},
}

func validate(path string, root *yaml.Node) error {
	for i := 0; i < len(root.Content); i += 2 {
		category, entries := root.Content[i].Value, root.Content[i+1]
		if !slices.Contains(categories, category) || entries.Kind != yaml.MappingNode {
			return fmt.Errorf("%s: expected a mapping for a known category", category)
		}
		for j := 0; j < len(entries.Content); j += 2 {
			id, entry := entries.Content[j].Value, entries.Content[j+1]
			if !validID(id) {
				return fmt.Errorf("%s: invalid entry ID %q", category, id)
			}
			if err := validateEntry(root, category, entry); err != nil {
				return fmt.Errorf("%s: %w", filepath.Join(path, category, id+".yaml"), err)
			}
		}
	}
	return nil
}

func validateEntry(root *yaml.Node, category string, entry *yaml.Node) error {
	if entry.Kind != yaml.MappingNode {
		return fmt.Errorf("expected an entry mapping")
	}
	for _, name := range requiredFields[category] {
		if field(entry, name) == nil {
			return fmt.Errorf("missing required field %q", name)
		}
	}
	if field(entry, "projects") != nil && field(entry, "global") != nil {
		return fmt.Errorf("global and projects are mutually exclusive")
	}
	for i := 0; i < len(entry.Content); i += 2 {
		name, value := entry.Content[i].Value, entry.Content[i+1]
		if name != "deprecated" && !slices.Contains(requiredFields[category], name) && !slices.Contains(optionalFields[category], name) {
			return fmt.Errorf("unknown field %q", name)
		}
		switch name {
		case "meaning":
			if !isText(value) {
				return fmt.Errorf("meaning must be a nonblank string")
			}
		case "kind":
			if !isText(value) || !slices.Contains([]string{"verb", "noun", "adjective", "qualifier"}, value.Value) {
				return fmt.Errorf("kind must be verb, noun, adjective or qualifier")
			}
		case "global", "deprecated":
			var flag bool
			if value.ShortTag() != "!!bool" || value.Decode(&flag) != nil || (name == "global" && !flag) {
				return fmt.Errorf("invalid %s flag", name)
			}
		default:
			if err := validateList(root, category, name, value); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	return nil
}

func validateList(root *yaml.Node, category, name string, list *yaml.Node) error {
	nonempty := name == "projects" || slices.Contains(requiredFields[category], name)
	if list.Kind != yaml.SequenceNode {
		return fmt.Errorf("expected a list of strings")
	}
	if nonempty && len(list.Content) == 0 {
		return fmt.Errorf("expected at least one item")
	}
	seen := make(map[string]bool)
	for _, item := range list.Content {
		if !isText(item) {
			return fmt.Errorf("expected a nonblank string")
		}
		value := item.Value
		switch name {
		case "parts":
			atom := field(field(root, "atoms"), value)
			compound := field(field(root, "compounds"), value)
			if atom == nil && (category != "expressions" || compound == nil) {
				return fmt.Errorf("unknown part %q", value)
			}
			if category == "expressions" && atom != nil && compound != nil {
				return fmt.Errorf("ambiguous part %q matches an atom and a compound", value)
			}
			continue
		case "pattern":
			continue
		case "preferred_expressions":
			if field(field(root, "expressions"), value) == nil {
				return fmt.Errorf("unknown expression %q", value)
			}
		case "allowed_surfaces":
			if !slices.Contains(supportedTargetIDs(), value) {
				return fmt.Errorf("unknown surface %q", value)
			}
		case "aliases":
			value = normalizePhrase(value)
		case "projects", "topics":
			if !validID(value) {
				return fmt.Errorf("invalid ID %q", value)
			}
		}
		if seen[value] {
			return fmt.Errorf("duplicate item %q", item.Value)
		}
		seen[value] = true
	}
	return nil
}

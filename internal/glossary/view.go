package glossary

import (
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"
)

// View contains entries eligible for one project in a validated glossary.
type View struct {
	atoms       map[string]*yaml.Node
	compounds   map[string]*yaml.Node
	concepts    map[string]*yaml.Node
	expressions map[string]*yaml.Node
}

// OpenView validates the entire glossary before selecting project-visible entries.
func OpenView(path, project string) (*View, error) {
	root, err := loadValidated(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	atoms := selectEntries(root, "atoms", func(entry *yaml.Node) bool {
		return inProject(entry, project)
	})
	compounds := selectEntries(root, "compounds", func(entry *yaml.Node) bool {
		return partsVisible(entry, atoms, nil)
	})
	return &View{
		atoms:     atoms,
		compounds: compounds,
		concepts: selectEntries(root, "concepts", func(entry *yaml.Node) bool {
			return inProject(entry, project)
		}),
		expressions: selectEntries(root, "expressions", func(entry *yaml.Node) bool {
			return partsVisible(entry, atoms, compounds)
		}),
	}, nil
}

func selectEntries(root *yaml.Node, category string, eligible func(*yaml.Node) bool) map[string]*yaml.Node {
	selected := make(map[string]*yaml.Node)
	if entries := field(root, category); entries != nil {
		for i := 0; i < len(entries.Content); i += 2 {
			if entry := entries.Content[i+1]; eligible(entry) {
				selected[entries.Content[i].Value] = entry
			}
		}
	}
	return selected
}

func inProject(entry *yaml.Node, project string) bool {
	projects := field(entry, "projects")
	return projects == nil || containsValue(projects, project)
}

func containsValue(list *yaml.Node, value string) bool {
	return list != nil && slices.ContainsFunc(list.Content, func(item *yaml.Node) bool {
		return item.Value == value
	})
}

func partsVisible(entry *yaml.Node, atoms, compounds map[string]*yaml.Node) bool {
	for _, part := range field(entry, "parts").Content {
		if atoms[part.Value] == nil && compounds[part.Value] == nil {
			return false
		}
	}
	return true
}

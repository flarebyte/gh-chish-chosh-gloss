// Package glossary reads and maintains a directory of local glossary entries.
package glossary

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

var categories = []string{"atoms", "compounds", "expressions", "concepts"}

func Category(kind string) string {
	if slices.Contains(categories, kind+"s") {
		return kind + "s"
	}
	return ""
}

func parse(r io.Reader) (*yaml.Node, error) {
	decoder := yaml.NewDecoder(r)
	var document, extra yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("read YAML: %w", err)
	}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("expected one YAML document")
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, errors.New("expected a YAML mapping")
	}
	if err := checkStructure(root); err != nil {
		return nil, err
	}
	return &document, nil
}

func checkStructure(node *yaml.Node) error {
	switch node.Kind {
	case yaml.AliasNode:
		return fmt.Errorf("line %d: YAML aliases are unsupported", node.Line)
	case yaml.MappingNode:
		seen := make(map[string]bool)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if !isText(key) {
				return fmt.Errorf("line %d: expected a nonblank string key", key.Line)
			}
			if seen[key.Value] {
				return fmt.Errorf("line %d: duplicate key %q", key.Line, key.Value)
			}
			seen[key.Value] = true
		}
	}
	for _, child := range node.Content {
		if err := checkStructure(child); err != nil {
			return err
		}
	}
	return nil
}

func fieldIndex(mapping *yaml.Node, key string) int {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return -1
	}
	for i := 0; i < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return i
		}
	}
	return -1
}

func field(mapping *yaml.Node, key string) *yaml.Node {
	if index := fieldIndex(mapping, key); index >= 0 {
		return mapping.Content[index+1]
	}
	return nil
}

func isText(node *yaml.Node) bool {
	return node != nil && node.ShortTag() == "!!str" && strings.TrimSpace(node.Value) != ""
}

func keyNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func mappingNode() *yaml.Node {
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
}

func validID(value string) bool {
	return value != "" && !strings.ContainsFunc(value, unicode.IsSpace)
}

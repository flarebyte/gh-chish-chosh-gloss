package glossary

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// ErrInvalidJSON marks malformed or ambiguous JSON input as a usage error.
var ErrInvalidJSON = errors.New("invalid JSON entry input")

func parseJSONEntry(input io.Reader) (*yaml.Node, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return nil, fmt.Errorf("read entry input: %w", err)
	}
	if !utf8.Valid(data) || !json.Valid(data) {
		return nil, fmt.Errorf("%w: expected one valid JSON object", ErrInvalidJSON)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	node, err := readJSONNode(decoder)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}
	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: expected a JSON object", ErrInvalidJSON)
	}
	return node, nil
}

// Read tokens to keep JSON types and detect duplicate keys before they can be
// overwritten by a map decoder. The YAML nodes use the existing entry validator.
func readJSONNode(decoder *json.Decoder) (*yaml.Node, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch value := token.(type) {
	case json.Delim:
		if value == '{' {
			return readJSONObject(decoder)
		}
		array := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for decoder.More() {
			item, err := readJSONNode(decoder)
			if err != nil {
				return nil, err
			}
			array.Content = append(array.Content, item)
		}
		_, err := decoder.Token()
		return array, err
	case string:
		return keyNode(value), nil
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(value)}, nil
	case json.Number:
		// The entry schema accepts no numbers. Preserve their distinction from strings.
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: string(value)}, nil
	default:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}, nil
	}
}

func readJSONObject(decoder *json.Decoder) (*yaml.Node, error) {
	object := mappingNode()
	seen := make(map[string]bool)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key := token.(string) // JSON syntax was validated before tokenization.
		if seen[key] {
			return nil, fmt.Errorf("duplicate key %q", key)
		}
		seen[key] = true
		value, err := readJSONNode(decoder)
		if err != nil {
			return nil, err
		}
		object.Content = append(object.Content, keyNode(key), value)
	}
	_, err := decoder.Token()
	return object, err
}

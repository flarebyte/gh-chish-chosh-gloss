package glossary

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"
)

func loadValidated(path string) (*yaml.Node, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	document, err := parse(file)
	if err != nil {
		return nil, err
	}
	root := document.Content[0]
	if err := validate(root); err != nil {
		return nil, err
	}
	return root, nil
}

// Read validates the entire glossary and writes a list of IDs or one entry.
func Read(path, category, id string, output io.Writer, jsonOutput bool) error {
	root, err := loadValidated(path)
	if err != nil {
		return err
	}
	if category == "" {
		return nil // Validate only.
	}
	entries := field(root, category)
	if id == "" {
		ids := []string{}
		if entries != nil {
			for i := 0; i < len(entries.Content); i += 2 {
				ids = append(ids, entries.Content[i].Value)
			}
		}
		slices.Sort(ids)
		if jsonOutput {
			return json.NewEncoder(output).Encode(ids)
		}
		for _, id := range ids {
			if _, err := fmt.Fprintln(output, id); err != nil {
				return err
			}
		}
		return nil
	}
	entry := field(entries, id)
	if entry == nil {
		return fmt.Errorf("%s.%s does not exist", category, id)
	}
	if jsonOutput {
		var fields map[string]any
		if err := entry.Decode(&fields); err != nil {
			return err
		}
		return json.NewEncoder(output).Encode(fields)
	}
	return encode(output, entry)
}

// Change applies one mutation under a sibling lock and publishes only valid YAML.
func Change(path, action, category, id string, input io.Reader, inputFormat string) error {
	var replacement *yaml.Node
	switch {
	case action == "delete":
	case inputFormat == "json":
		var err error
		replacement, err = parseJSONEntry(input)
		if err != nil {
			return err
		}
	default:
		document, err := parse(input)
		if err != nil {
			return fmt.Errorf("entry input: %w", err)
		}
		replacement = document.Content[0]
	}

	// Resolve the parent so relative paths and symlinked directories share a lock.
	directory, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return err
	}
	path = filepath.Join(directory, filepath.Base(path))
	lockPath := path + ".lock"
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("acquire glossary lock: %w", err)
	}
	defer os.Remove(lockPath)
	if err := lock.Close(); err != nil {
		return err
	}

	document := &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{mappingNode()}}
	mode := os.FileMode(0600)
	info, err := os.Lstat(path)
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return errors.New("glossary must be a regular file")
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		document, err = parse(file)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		mode = info.Mode().Perm()
	case action == "create" && errors.Is(err, os.ErrNotExist):
		// The first create initializes the file.
	default:
		return err
	}

	root := document.Content[0]
	entries := field(root, category)
	if entries != nil && entries.Kind != yaml.MappingNode {
		return fmt.Errorf("%s: expected a mapping", category)
	}
	index := fieldIndex(entries, id)
	switch action {
	case "create":
		if index >= 0 {
			return fmt.Errorf("%s.%s already exists", category, id)
		}
		if entries == nil {
			entries = mappingNode()
			root.Content = append(root.Content, keyNode(category), entries)
		}
		entries.Content = append(entries.Content, keyNode(id), replacement)
	case "update":
		if index < 0 {
			return fmt.Errorf("%s.%s does not exist", category, id)
		}
		entries.Content[index+1] = replacement
	case "delete":
		if index < 0 {
			return fmt.Errorf("%s.%s does not exist", category, id)
		}
		entries.Content = slices.Delete(entries.Content, index, index+2)
	}
	if err := validate(root); err != nil {
		return err
	}
	return replace(path, mode, document)
}

func replace(path string, mode os.FileMode, document *yaml.Node) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".glossary-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := encode(file, document); err != nil {
		return err
	}
	if err := file.Chmod(mode); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func encode(output io.Writer, node *yaml.Node) error {
	encoder := yaml.NewEncoder(output)
	encoder.SetIndent(2)
	if err := encoder.Encode(node); err != nil {
		return err
	}
	return encoder.Close()
}

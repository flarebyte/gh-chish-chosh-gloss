package glossary

import (
	"encoding/json"

	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"
)

func loadValidated(path string) (*yaml.Node, error) {
	root, err := loadDirectory(path)
	if err != nil {
		return nil, err
	}
	if err := validate(path, root); err != nil {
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

// Change applies one mutation under a directory-wide lock and publishes only valid YAML.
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

	if !slices.Contains(categories, category) || !validFilenameID(id) {
		return fmt.Errorf("invalid glossary entry %s.%q", category, id)
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("%w; create the glossary directory", err)
	}
	lockPath := filepath.Join(path, ".glossary.lock")
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("acquire glossary lock: %w", err)
	}
	defer os.Remove(lockPath)
	if err := lock.Close(); err != nil {
		return err
	}

	root, err := loadDirectory(path)
	if err != nil {
		return err
	}
	entries := field(root, category)
	if err := checkCollision(entries, id); err != nil {
		return err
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
	if err := validate(path, root); err != nil {
		return err
	}
	directory := filepath.Join(path, category)
	target := filepath.Join(directory, id+".yaml")
	if action == "delete" {
		return os.Remove(target)
	}
	mode := os.FileMode(0600)
	if action == "update" {
		info, err := os.Stat(target)
		if err != nil {
			return err
		}
		mode = info.Mode().Perm()
	} else {
		if _, err := os.Lstat(target); err == nil {
			return fmt.Errorf("%s already exists", target)
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.Mkdir(directory, 0700); err != nil && !os.IsExist(err) {
			return err
		}
	}
	return replace(target, mode, replacement)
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

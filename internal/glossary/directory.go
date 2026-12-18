package glossary

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

func validFilenameID(id string) bool {
	return validID(id) && id != "." && id != ".." && !strings.ContainsAny(id, "/\\\x00")
}

func loadDirectory(path string) (*yaml.Node, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w; create the glossary directory", err)
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s: expected a glossary directory", path)
	}
	root := mappingNode()
	for _, category := range categories {
		directory := filepath.Join(path, category)
		info, err := os.Lstat(directory)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s: expected a real category directory", directory)
		}
		files, err := os.ReadDir(directory)
		if err != nil {
			return nil, err
		}
		entries := mappingNode()
		root.Content = append(root.Content, keyNode(category), entries)
		for _, file := range files {
			id, ok := strings.CutSuffix(file.Name(), ".yaml")
			if !ok {
				continue
			}
			filename := filepath.Join(directory, file.Name())
			if !validFilenameID(id) {
				return nil, fmt.Errorf("%s: invalid entry ID %q", filename, id)
			}
			if err := checkCollision(entries, id); err != nil {
				return nil, fmt.Errorf("%s: %w", filename, err)
			}
			if !file.Type().IsRegular() {
				return nil, fmt.Errorf("%s: expected a regular entry file", filename)
			}
			entry, err := readEntry(filename)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", filename, err)
			}
			entries.Content = append(entries.Content, keyNode(id), entry)
		}
	}
	return root, nil
}

func checkCollision(entries *yaml.Node, id string) error {
	if entries != nil {
		for i := 0; i < len(entries.Content); i += 2 {
			existing := entries.Content[i].Value
			if existing != id && strings.EqualFold(existing, id) {
				return fmt.Errorf("entry ID %q collides with %q", id, existing)
			}
		}
	}
	return nil
}

func readEntry(path string) (*yaml.Node, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	document, err := parse(file)
	if err != nil {
		return nil, err
	}
	return document.Content[0], nil
}

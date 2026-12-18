package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

func glossaryDirectory(override string) (string, error) {
	if override != "" {
		return filepath.Abs(override)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configPath := filepath.Join(home, ".gh-chish-chosh-gloss", "config.yaml")
	file, err := os.Open(configPath)
	if err != nil {
		return "", fmt.Errorf("%w; create config.yaml with a glossary_dir path or pass --glossary-dir", err)
	}
	defer file.Close()
	var config struct {
		Directory yaml.Node `yaml:"glossary_dir"`
	}
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil {
		return "", fmt.Errorf("%s: %w; set glossary_dir to a directory or pass --glossary-dir", configPath, err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("%s: expected one config document", configPath)
	}
	directory := config.Directory.Value
	if config.Directory.ShortTag() != "!!str" || strings.TrimSpace(directory) == "" {
		return "", fmt.Errorf("%s: set a nonblank glossary_dir path or pass --glossary-dir", configPath)
	}
	if strings.HasPrefix(directory, "~/") {
		return filepath.Join(home, directory[2:]), nil
	}
	if !filepath.IsAbs(directory) {
		directory = filepath.Join(filepath.Dir(configPath), directory)
	}
	return directory, nil
}

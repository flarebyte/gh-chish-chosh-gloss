package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/flarebyte/gh-chish-chosh-gloss/internal/glossary"
	"github.com/flarebyte/gh-chish-chosh-gloss/internal/semantic"
)

const (
	ollamaEndpointEnvironment = "GH_GLOSS_OLLAMA_URL"
	semanticCacheEnvironment  = "GH_GLOSS_CACHE_DIR"
)

type semanticResponse struct {
	Input   string           `json:"input"`
	Matches []semantic.Match `json:"matches"`
}

func runSemanticSearch(query string, options commandOptions, view *glossary.View, stdout, stderr io.Writer) int {
	endpoint := os.Getenv(ollamaEndpointEnvironment)
	client, err := semantic.NewOllamaClient(endpoint, semantic.DefaultTimeout, semantic.DefaultDimensions)
	if err != nil {
		return reportCommandError("search", err, stderr)
	}
	cache, err := semanticCache()
	if err != nil {
		return reportCommandError("search", err, stderr)
	}
	config := semantic.DefaultConfig()
	documents := view.SemanticExpressions(options.deprecatedOnly)
	inputs := make([]semantic.Document, 0, len(documents))
	for _, document := range documents {
		inputs = append(inputs, semantic.Document{
			ID:      document.ID,
			Words:   document.Words,
			Meaning: document.Meaning,
		})
	}
	matches, _, err := semantic.Search(context.Background(), query, inputs, client, cache, config)
	if err != nil {
		return reportCommandError("search", err, stderr)
	}
	if matches == nil {
		matches = []semantic.Match{}
	}
	encoded, err := json.Marshal(semanticResponse{Input: query, Matches: matches})
	if err != nil {
		return reportCommandError("search", err, stderr)
	}
	if _, err := fmt.Fprintln(stdout, string(encoded)); err != nil {
		return reportCommandError("search", err, stderr)
	}
	return 0
}

func semanticCache() (semantic.VectorCache, error) {
	if root := os.Getenv(semanticCacheEnvironment); strings.TrimSpace(root) != "" {
		return semantic.NewFileCache(root), nil
	}
	root, err := semantic.DefaultCacheRoot()
	if err != nil {
		return semantic.NewMemoryCache(), nil
	}
	return semantic.NewFileCache(root), nil
}

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/flarebyte/gh-chish-chosh-gloss/internal/glossary"
)

func runGenerate(args []string, stdout, stderr io.Writer) int {
	options, phrase, targets, err := parseGenerateOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintf(stdout, "Usage: %s generate [--glossary-dir PATH] [--project ID] PHRASE --surfaces TARGET[,TARGET...]\n", invocation)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "generate: %v\n", err)
		return 2
	}
	view, _, err := openProjectView(options.path, options.project)
	if err != nil {
		return reportCommandError("generate", err, stderr)
	}
	names, err := view.Generate(phrase, targets)
	if err != nil {
		return reportCommandError("generate", err, stderr)
	}
	var output strings.Builder
	for _, name := range names {
		fmt.Fprintf(&output, "%-12s %s\n", name.Target, name.Name)
	}
	if _, err := io.WriteString(stdout, output.String()); err != nil {
		return reportCommandError("generate", err, stderr)
	}
	return 0
}

func parseGenerateOptions(args []string) (commandOptions, string, []glossary.Target, error) {
	options, err := parseCommandOptions(args, optionPolicy{generation: true})
	if err != nil {
		return options, "", nil, err
	}
	if !options.surfacesSet {
		return options, "", nil, errors.New("--surfaces is required")
	}
	if len(options.operands) != 1 || strings.TrimSpace(options.operands[0]) == "" {
		return options, "", nil, errors.New("expected one nonblank phrase")
	}
	targets, err := parseTargetList(options.surfaces)
	if err != nil {
		return options, "", nil, err
	}
	return options, options.operands[0], targets, nil
}

func parseTargetList(value string) ([]glossary.Target, error) {
	parts := strings.Split(value, ",")
	targets := make([]glossary.Target, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, part := range parts {
		if part == "" {
			return nil, errors.New("--surfaces must be a comma-separated list of target IDs")
		}
		context, surface, ok := strings.Cut(part, ":")
		if !ok || context == "" || surface == "" || strings.Contains(surface, ":") {
			return nil, fmt.Errorf("invalid naming target %q", part)
		}
		target, ok := glossary.LookupTarget(context, surface)
		if !ok {
			return nil, fmt.Errorf("unsupported naming target %q", part)
		}
		if seen[target.ID] {
			return nil, fmt.Errorf("repeated naming target %q", target.ID)
		}
		seen[target.ID] = true
		targets = append(targets, target)
	}
	return targets, nil
}

func runAdviceBatch(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	options, target, err := parseBatchOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintf(stdout, "Usage: %s advise-batch --context CONTEXT --surface SURFACE --json [--glossary-dir PATH] [--project ID] < phrases.json\n", invocation)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "advise-batch: %v\n", err)
		return 2
	}
	phrases, err := readPhraseBatch(stdin)
	if err != nil {
		fmt.Fprintf(stderr, "advise-batch: %v\n", err)
		return 2
	}
	view, _, err := openProjectView(options.path, options.project)
	if err != nil {
		return reportCommandError("advise-batch", err, stderr)
	}
	results := make([]glossary.Advice, 0, len(phrases))
	for index, phrase := range phrases {
		advice, err := view.Advise(phrase, []glossary.Target{target})
		if err != nil {
			fmt.Fprintf(stderr, "advise-batch: item %d: %v\n", index, err)
			return 1
		}
		results = append(results, advice)
	}
	encoded, err := json.Marshal(results)
	if err != nil {
		return reportCommandError("advise-batch", err, stderr)
	}
	if _, err := fmt.Fprintln(stdout, string(encoded)); err != nil {
		return reportCommandError("advise-batch", err, stderr)
	}
	return 0
}

func parseBatchOptions(args []string) (commandOptions, glossary.Target, error) {
	options, err := parseCommandOptions(args, optionPolicy{batch: true})
	if err != nil {
		return options, glossary.Target{}, err
	}
	if !options.jsonOutput {
		return options, glossary.Target{}, errors.New("--json is required for advise-batch")
	}
	if options.context == "" || options.surface == "" {
		return options, glossary.Target{}, errors.New("--context and --surface are required")
	}
	if len(options.operands) != 0 {
		return options, glossary.Target{}, errors.New("advise-batch does not accept phrase arguments; read phrases from stdin")
	}
	target, ok := glossary.LookupTarget(options.context, options.surface)
	if !ok {
		return options, glossary.Target{}, fmt.Errorf("unsupported naming target %q", options.context+":"+options.surface)
	}
	return options, target, nil
}

func readPhraseBatch(input io.Reader) ([]string, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return nil, fmt.Errorf("read JSON input: %w", err)
	}
	if !utf8.Valid(data) {
		return nil, errors.New("invalid JSON input: input is not valid UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var document json.RawMessage
	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("invalid JSON input: %w", err)
	}
	trimmed := bytes.TrimSpace(document)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, errors.New("expected one JSON array of strings")
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, fmt.Errorf("invalid JSON array: %w", err)
	}
	phrases := make([]string, 0, len(items))
	for index, item := range items {
		value := bytes.TrimSpace(item)
		if len(value) == 0 || value[0] != '"' {
			return nil, fmt.Errorf("JSON array item %d must be a string", index)
		}
		var phrase string
		if err := json.Unmarshal(value, &phrase); err != nil {
			return nil, fmt.Errorf("invalid JSON array item %d: %w", index, err)
		}
		phrases = append(phrases, phrase)
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err == nil {
		return nil, errors.New("expected one JSON document")
	} else if !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("invalid trailing JSON input: %w", err)
	}
	return phrases, nil
}

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

func runInspection(action string, args []string, stdout, stderr io.Writer) int {
	options, operands, err := parseInspectionOptions(action, args)
	if errors.Is(err, flag.ErrHelp) {
		if action == "stats" {
			fmt.Fprintf(stdout, "Usage: %s stats [--glossary-dir PATH] [--project ID]\n", invocation)
		} else {
			fmt.Fprintf(stdout, "Usage: %s search [--glossary-dir PATH] [--project ID] [--deprecated] [--semantic --json] QUERY\n", invocation)
		}
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", action, err)
		return 2
	}
	view, project, err := openProjectView(options.path, options.project)
	if err != nil {
		return reportCommandError(action, err, stderr)
	}
	if action == "search" && options.semantic {
		return runSemanticSearch(operands[0], options, view, stdout, stderr)
	}
	var output strings.Builder
	if action == "stats" {
		counts := view.Counts()
		fmt.Fprintf(&output, "Project: %s\nAtoms: %d\nCompounds: %d\nExpressions: %d\nConcepts: %d\nDeprecated entries: %d\n",
			project, counts.Atoms, counts.Compounds, counts.Expressions, counts.Concepts, counts.Deprecated)
	} else {
		for _, match := range view.Search(operands[0], options.deprecatedOnly) {
			fmt.Fprintf(&output, "%s: %s\n", match.Kind, match.ID)
		}
	}
	if _, err := io.WriteString(stdout, output.String()); err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", action, err)
		return 1
	}
	return 0
}

func parseInspectionOptions(action string, args []string) (commandOptions, []string, error) {
	options, err := parseCommandOptions(args, optionPolicy{
		deprecated:     action == "search",
		semanticSearch: action == "search",
	})
	if err != nil {
		return options, nil, err
	}
	if action == "stats" && len(options.operands) != 0 {
		return options, nil, errors.New("stats does not accept a query")
	}
	if action == "search" && (len(options.operands) != 1 || strings.TrimSpace(options.operands[0]) == "") {
		return options, nil, errors.New("expected one nonblank query")
	}
	if action == "search" && options.semantic != options.jsonOutput {
		return options, nil, errors.New("semantic search requires both --semantic and --json")
	}
	return options, options.operands, nil
}

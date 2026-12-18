package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/flarebyte/gh-chish-chosh-gloss/internal/glossary"
)

func runAdvice(args []string, stdout, stderr io.Writer) int {
	options, phrase, err := parseAdviceOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintf(stdout, "Usage: %s advise [--glossary-dir PATH] [--project ID] PHRASE --context CONTEXT --surface SURFACE [--format concise|explicit | --json]\n", invocation)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "advise: %v\n", err)
		return 2
	}
	target, ok := glossary.LookupTarget(options.context, options.surface)
	if !ok {
		fmt.Fprintf(stderr, "advise: unsupported naming target %q\n", options.context+":"+options.surface)
		return 2
	}
	view, _, err := openProjectView(options.path, options.project)
	if err != nil {
		return reportCommandError("advise", err, stderr)
	}
	advice, err := view.Advise(phrase, []glossary.Target{target})
	if err != nil {
		return reportCommandError("advise", err, stderr)
	}
	output, err := formatAdvice(advice, options.jsonOutput, options.format)
	if err != nil {
		return reportCommandError("advise", err, stderr)
	}
	if _, err := io.WriteString(stdout, output); err != nil {
		return reportCommandError("advise", err, stderr)
	}
	return 0
}

func parseAdviceOptions(args []string) (commandOptions, string, error) {
	options, err := parseCommandOptions(args, optionPolicy{advice: true})
	if err != nil {
		return options, "", err
	}
	if options.context == "" || options.surface == "" {
		return options, "", errors.New("--context and --surface are required")
	}
	if options.jsonOutput && options.formatSet {
		return options, "", errors.New("--json cannot be combined with --format")
	}
	if !options.formatSet {
		options.format = "concise"
	}
	if options.format != "concise" && options.format != "explicit" {
		return options, "", fmt.Errorf("unknown format %q (expected concise or explicit)", options.format)
	}
	if len(options.operands) != 1 || strings.TrimSpace(options.operands[0]) == "" {
		return options, "", errors.New("expected one nonblank phrase")
	}
	return options, options.operands[0], nil
}

func formatAdvice(advice glossary.Advice, jsonOutput bool, format string) (string, error) {
	if jsonOutput {
		encoded, err := json.Marshal(advice)
		if err != nil {
			return "", err
		}
		return string(encoded) + "\n", nil
	}
	if format == "concise" {
		return advice.Preferred + "\n", nil
	}
	var output strings.Builder
	fmt.Fprintf(&output, "%s\n", advice.Preferred)
	for _, note := range advice.Notes {
		fmt.Fprintf(&output, "%s\n", note)
	}
	if len(advice.Alternatives) > 0 {
		fmt.Fprintf(&output, "Alternatives: %s\n", strings.Join(advice.Alternatives, ", "))
	}
	return output.String(), nil
}

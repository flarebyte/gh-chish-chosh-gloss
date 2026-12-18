package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/flarebyte/gh-chish-chosh-gloss/internal/glossary"
)

func runLookup(action string, args []string, stdout, stderr io.Writer) int {
	options, operand, err := parseLookupOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		operandName := "PHRASE"
		if action == "explain" {
			operandName = "CONCEPT"
		}
		fmt.Fprintf(stdout, "Usage: %s %s [--glossary-dir PATH] [--project ID] [--topic ID] %s\n",
			invocation, action, operandName)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", action, err)
		return 2
	}
	view, _, err := openProjectView(options.path, options.project)
	if err != nil {
		return reportCommandError(action, err, stderr)
	}
	if err := writeLookup(view, action, operand, options.topic, stdout); err != nil {
		return reportCommandError(action, err, stderr)
	}
	return 0
}

func writeLookup(view *glossary.View, action, operand, topic string, stdout io.Writer) error {
	if action == "resolve" {
		id, err := view.Resolve(operand, topic)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, id)
		return err
	}
	explanation, err := view.Explain(operand, topic)
	if err != nil {
		return err
	}
	var output strings.Builder
	fmt.Fprintf(&output, "%s: %s\n", explanation.Concept.ID, explanation.Concept.Meaning)
	if len(explanation.Preferences) > 0 {
		fmt.Fprintln(&output, "Preferred expressions:")
		for _, expression := range explanation.Preferences {
			fmt.Fprintf(&output, "  %s: %s\n", expression.ID, expression.Meaning)
		}
	}
	_, err = io.WriteString(stdout, output.String())
	return err
}

// Lookup accepts options on either side of its single operand.
func parseLookupOptions(args []string) (commandOptions, string, error) {
	options, err := parseCommandOptions(args, optionPolicy{topic: true})
	if err != nil {
		return options, "", err
	}
	if len(options.operands) != 1 || strings.TrimSpace(options.operands[0]) == "" {
		return options, "", errors.New("expected one nonblank operand")
	}
	return options, options.operands[0], nil
}

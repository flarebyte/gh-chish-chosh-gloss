package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/flarebyte/gh-chish-chosh-gloss/internal/glossary"
)

func glossaryHelp(w io.Writer) {
	fmt.Fprintf(w, `Maintain a local glossary.

Usage:
  %[1]s glossary create [--glossary-dir PATH] [--input-format yaml|json] KIND ID
  %[1]s glossary list   [--glossary-dir PATH] [--json] KIND
  %[1]s glossary get    [--glossary-dir PATH] [--json] KIND ID
  %[1]s glossary update [--glossary-dir PATH] [--input-format yaml|json] KIND ID
  %[1]s glossary delete [--glossary-dir PATH] KIND ID
  %[1]s validate [--glossary-dir PATH]

KIND is atom, compound, expression or concept.
The default directory is set in ~/.gh-chish-chosh-gloss/config.yaml.
Create and update read one entry mapping from stdin. Update replaces the entry.
Input defaults to YAML. Each glossary entry is stored as YAML.
List and get inspect all entries, including project-scoped and deprecated ones.
`, invocation)
}

func runGlossary(action string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(action, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {}
	path := flags.String("glossary-dir", "", "glossary directory")
	inputFormat := "yaml"
	jsonOutput := false
	switch action {
	case "create", "update":
		flags.StringVar(&inputFormat, "input-format", "yaml", "entry input format")
	case "get", "list":
		flags.BoolVar(&jsonOutput, "json", false, "emit JSON")
	}
	if err := flags.Parse(args); err == flag.ErrHelp {
		glossaryHelp(stdout)
		return 0
	} else if err != nil {
		return 2
	}
	if inputFormat != "yaml" && inputFormat != "json" {
		fmt.Fprintf(stderr, "unknown input format %q (expected yaml or json)\n", inputFormat)
		return 2
	}

	var count int
	switch action {
	case "validate":
		count = 0
	case "list":
		count = 1
	case "create", "get", "update", "delete":
		count = 2
	default:
		fmt.Fprintf(stderr, "unknown glossary action %q\n", action)
		return 2
	}
	if flags.NArg() != count || (strings.TrimSpace(*path) == "" && flagSet(flags, "glossary-dir")) {
		fmt.Fprintf(stderr, "invalid arguments for %s; see %s glossary --help\n", action, invocation)
		return 2
	}

	var category, id string
	if count >= 1 {
		category = glossary.Category(flags.Arg(0))
		if category == "" {
			fmt.Fprintf(stderr, "unknown entry kind %q\n", flags.Arg(0))
			return 2
		}
	}
	if count == 2 {
		id = flags.Arg(1)
		if id == "" || strings.ContainsFunc(id, unicode.IsSpace) {
			fmt.Fprintf(stderr, "invalid entry ID %q\n", id)
			return 2
		}
	}

	directory, err := glossaryDirectory(*path)
	if err != nil {
		return reportCommandError(action, err, stderr)
	}
	switch action {
	case "create", "update", "delete":
		err = glossary.Change(directory, action, category, id, stdin, inputFormat)
	default:
		err = glossary.Read(directory, category, id, stdout, jsonOutput)
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", directory, err)
		if errors.Is(err, glossary.ErrInvalidJSON) {
			return 2
		}
		return 1
	}
	return 0
}

func flagSet(flags *flag.FlagSet, name string) bool {
	found := false
	flags.Visit(func(option *flag.Flag) { found = found || option.Name == name })
	return found
}

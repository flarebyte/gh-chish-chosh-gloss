// Command gh-chish-chosh-gloss is the Gloss GitHub CLI extension.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/flarebyte/gh-chish-chosh-gloss"
)

const invocation = "gh chish-chosh-gloss"

type command struct {
	name        string
	arguments   string
	description string
}

var plannedCommands = []command{
	{"advise-batch", "", "Suggest names for phrases read from standard input"},
	{"generate", " <phrase>", "Generate names for multiple surfaces"},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h", "help":
			printHelp(stdout)
			return 0
		case "--version", "-v", "version":
			fmt.Fprintf(stdout, "%s %s\n", invocation, gloss.Version())
			return 0
		}
	}
	switch args[0] {
	case "glossary":
		if len(args) == 1 || args[1] == "--help" || args[1] == "-h" {
			glossaryHelp(stdout)
			return 0
		}
		return runGlossary(args[1], args[2:], stdin, stdout, stderr)
	case "validate":
		return runGlossary("validate", args[1:], stdin, stdout, stderr)
	case "resolve", "explain":
		return runLookup(args[0], args[1:], stdout, stderr)
	case "stats", "search":
		return runInspection(args[0], args[1:], stdout, stderr)
	case "advise":
		return runAdvice(args[1:], stdout, stderr)
	}
	for _, planned := range plannedCommands {
		if args[0] != planned.name {
			continue
		}
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprintf(stdout, "%s\n\nPlanned usage:\n  %s %s%s\n", planned.description, invocation, planned.name, planned.arguments)
			return 0
		}
		fmt.Fprintf(stderr, "%s %s: command is not implemented yet.\n", invocation, planned.name)
		return 1
	}
	fmt.Fprintf(stderr, "%s: unknown command or flag %q. See %s --help.\n", invocation, args[0], invocation)
	return 2
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "Maintain and inspect project terminology in a local glossary.\n\nUsage:\n  %s [command]\n\nCommands:\n  glossary       Create, list, read, update and delete entries\n  validate       Validate the glossary\n  resolve        Resolve a phrase to a glossary concept\n  explain        Explain a glossary concept\n  stats          Count visible glossary entries\n  search         Search visible glossary entries\n  advise         Recommend a glossary-backed name\n\nPlanned commands:\n", invocation)
	for _, planned := range plannedCommands {
		fmt.Fprintf(w, "  %-13s %s\n", planned.name, planned.description)
	}
	fmt.Fprint(w, "\nFlags:\n  -h, --help      Show help\n  -v, --version   Show the extension version\n")
}

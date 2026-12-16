// Command gh-chish-chosh-gloss is the Gloss GitHub CLI extension.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/flarebyte/gh-chish-chosh-gloss"
)

const invocation = "gh chish-chosh-gloss"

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
	case "advise-batch":
		return runAdviceBatch(args[1:], stdin, stdout, stderr)
	case "generate":
		return runGenerate(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "%s: unknown command or flag %q. See %s --help.\n", invocation, args[0], invocation)
	return 2
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "Maintain and inspect project terminology in a local glossary.\n\nUsage:\n  %s [command]\n\nCommands:\n  glossary       Create, list, read, update and delete entries\n  validate       Validate the glossary\n  resolve        Resolve a phrase to a glossary concept\n  explain        Explain a glossary concept\n  stats          Count visible glossary entries\n  search         Search visible glossary entries\n  advise         Recommend a glossary-backed name\n  advise-batch   Advise on JSON phrases read from standard input\n  generate       Render a name across multiple targets\n", invocation)
	fmt.Fprint(w, "\nFlags:\n  -h, --help      Show help\n  -v, --version   Show the extension version\n")
}

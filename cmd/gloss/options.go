package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/flarebyte/gh-chish-chosh-gloss/internal/glossary"
)

type commandOptions struct {
	path           string
	project        string
	topic          string
	deprecatedOnly bool
	operands       []string
}

func parseCommandOptions(args []string, allowTopic, allowDeprecated bool) (commandOptions, error) {
	options := commandOptions{path: "./glossary.yaml"}
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if arg == "--" {
			options.operands = append(options.operands, args...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			options.operands = append(options.operands, arg)
			continue
		}
		if arg == "--help" || arg == "-h" {
			return options, flag.ErrHelp
		}
		name, value, inline := strings.Cut(arg, "=")
		switch name {
		case "--glossary", "--project", "--topic":
			if name == "--topic" && !allowTopic {
				return options, fmt.Errorf("unknown flag %q", name)
			}
			if !inline {
				if len(args) == 0 || strings.HasPrefix(args[0], "--") {
					return options, fmt.Errorf("%s requires a value", name)
				}
				value, args = args[0], args[1:]
			}
			if strings.TrimSpace(value) == "" || (name != "--glossary" && strings.ContainsFunc(value, unicode.IsSpace)) {
				return options, fmt.Errorf("invalid value for %s", name)
			}
			switch name {
			case "--glossary":
				options.path = value
			case "--project":
				options.project = value
			case "--topic":
				if options.topic != "" {
					return options, errors.New("--topic may be supplied only once")
				}
				options.topic = value
			}
		case "--deprecated":
			if inline || !allowDeprecated {
				return options, fmt.Errorf("unknown flag %q", arg)
			}
			options.deprecatedOnly = true
		default:
			return options, fmt.Errorf("unknown flag %q", name)
		}
	}
	return options, nil
}

func openProjectView(path, project string) (*glossary.View, string, error) {
	if project == "" {
		directory, err := os.Getwd()
		if err != nil {
			return nil, "", err
		}
		project = filepath.Base(directory)
	}
	view, err := glossary.OpenView(path, project)
	return view, project, err
}

func reportCommandError(action string, err error, stderr io.Writer) int {
	fmt.Fprintf(stderr, "%s: %v\n", action, err)
	return 1
}

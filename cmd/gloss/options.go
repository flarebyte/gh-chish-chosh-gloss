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
	context        string
	surface        string
	format         string
	formatSet      bool
	jsonOutput     bool
	semantic       bool
	surfaces       string
	surfacesSet    bool
	operands       []string
}

type optionPolicy struct {
	topic          bool
	deprecated     bool
	advice         bool
	batch          bool
	generation     bool
	semanticSearch bool
}

func parseCommandOptions(args []string, policy optionPolicy) (commandOptions, error) {
	options := commandOptions{}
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
		case "--glossary-dir", "--project", "--topic", "--context", "--surface", "--format", "--surfaces":
			if name == "--topic" && !policy.topic {
				return options, fmt.Errorf("unknown flag %q", name)
			}
			if (name == "--context" || name == "--surface") && !policy.advice && !policy.batch {
				return options, fmt.Errorf("unknown flag %q", name)
			}
			if name == "--format" && !policy.advice {
				return options, fmt.Errorf("unknown flag %q", name)
			}
			if name == "--surfaces" && !policy.generation {
				return options, fmt.Errorf("unknown flag %q", name)
			}
			if !inline {
				if len(args) == 0 || strings.HasPrefix(args[0], "--") {
					return options, fmt.Errorf("%s requires a value", name)
				}
				value, args = args[0], args[1:]
			}
			if strings.TrimSpace(value) == "" || (name != "--glossary-dir" && strings.ContainsFunc(value, unicode.IsSpace)) {
				return options, fmt.Errorf("invalid value for %s", name)
			}
			switch name {
			case "--glossary-dir":
				options.path = value
			case "--project":
				options.project = value
			case "--topic":
				if options.topic != "" {
					return options, errors.New("--topic may be supplied only once")
				}
				options.topic = value
			case "--context":
				if options.context != "" {
					return options, errors.New("--context may be supplied only once")
				}
				options.context = value
			case "--surface":
				if options.surface != "" {
					return options, errors.New("--surface may be supplied only once")
				}
				options.surface = value
			case "--format":
				if options.formatSet {
					return options, errors.New("--format may be supplied only once")
				}
				options.format = value
				options.formatSet = true
			case "--surfaces":
				if options.surfacesSet {
					return options, errors.New("--surfaces may be supplied only once")
				}
				options.surfaces = value
				options.surfacesSet = true
			}
		case "--deprecated":
			if inline || !policy.deprecated {
				return options, fmt.Errorf("unknown flag %q", arg)
			}
			options.deprecatedOnly = true
		case "--json":
			if inline || (!policy.advice && !policy.batch && !policy.semanticSearch) {
				return options, fmt.Errorf("unknown flag %q", arg)
			}
			options.jsonOutput = true
		case "--semantic":
			if inline || !policy.semanticSearch {
				return options, fmt.Errorf("unknown flag %q", arg)
			}
			if options.semantic {
				return options, errors.New("--semantic may be supplied only once")
			}
			options.semantic = true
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
	directory, err := glossaryDirectory(path)
	if err != nil {
		return nil, "", err
	}
	view, err := glossary.OpenView(directory, project)
	return view, project, err
}

func reportCommandError(action string, err error, stderr io.Writer) int {
	fmt.Fprintf(stderr, "%s: %v\n", action, err)
	return 1
}

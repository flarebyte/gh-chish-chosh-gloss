// Package gloss contains release metadata for the Gloss GitHub CLI extension.
package gloss

import (
	_ "embed"
	"regexp"
)

//go:embed .gh-flarebyte.cue
var projectConfig string

// The release config uses a literal version on its own line.
var releaseVersion = regexp.MustCompile(`(?m)^release:[ \t]*\{[^}]*?^[ \t]*version:[ \t]*"([^"\r\n]+)"[ \t]*,?[ \t]*(?://[^\r\n]*)?$`)

// Version returns the version declared in the embedded Flarebyte configuration.
func Version() string {
	if match := releaseVersion.FindStringSubmatch(projectConfig); match != nil {
		return match[1]
	}
	return "unknown"
}

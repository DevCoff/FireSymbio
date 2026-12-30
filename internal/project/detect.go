// SPDX-License-Identifier: MPL-2.0
package project

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

type rootMatch struct {
	id          string
	specificity int
}

func canonicalRootForMatch(rawRoot string) string {
	if resolved, err := security.ResolveRealPath(rawRoot); err == nil && resolved != "" {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(security.CanonicalizeBestEffort(rawRoot))
}

func matchRegisteredProjects(realDir string, records []storage.ProjectRecord) []rootMatch {
	matches := []rootMatch{}
	for _, rec := range records {
		realRoot := canonicalRootForMatch(rec.RootPath)
		if realRoot == "" {
			continue
		}
		if security.IsWithinRoot(realRoot, realDir, true) {
			matches = append(matches, rootMatch{
				id:          rec.ID,
				specificity: len(realRoot),
			})
		}
	}
	return matches
}

func selectMostSpecificMatch(matches []rootMatch) (string, error) {
	if len(matches) == 0 {
		return "", fmt.Errorf("No registered FireSymbio project matches the current directory. Specify <id> explicitly or run \"firesymbio init <id> <dir>\".")
	}
	bestSpec := 0
	for _, m := range matches {
		if m.specificity > bestSpec {
			bestSpec = m.specificity
		}
	}
	tied := []string{}
	for _, m := range matches {
		if m.specificity == bestSpec {
			tied = append(tied, m.id)
		}
	}
	sort.Strings(tied)
	if len(tied) > 1 {
		return "", fmt.Errorf("Ambiguous project directory: multiple registered projects match (%s). Specify <id> explicitly.", strings.Join(tied, ", "))
	}
	return tied[0], nil
}

// DetectProjectFromDir resolves the most specific registered project containing dir.
// It is strictly read-only, never auto-registers folders, and refuses unresolved ambiguity.
func DetectProjectFromDir(dir string) (string, error) {
	realDir, err := security.ResolveRealPath(dir)
	if err != nil {
		return "", fmt.Errorf("Cannot resolve current directory: %w", err)
	}
	records, err := storage.ListProjects()
	if err != nil {
		return "", err
	}
	matches := matchRegisteredProjects(filepath.Clean(realDir), records)
	return selectMostSpecificMatch(matches)
}

// DetectProjectFromCwd resolves the registered project for the process working directory.
func DetectProjectFromCwd() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("Cannot determine current directory: %w", err)
	}
	return DetectProjectFromDir(cwd)
}

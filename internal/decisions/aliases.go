// SPDX-License-Identifier: MPL-2.0
package decisions

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

func cleanAliasTerm(raw string) string {
	var b strings.Builder
	for _, r := range security.FoldText(raw) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' {
			b.WriteRune(r)
		}
	}
	folded := b.String()
	n := utf8.RuneCountInString(folded)
	if n < 2 || n > security.MaxRefLength {
		return ""
	}
	return folded
}

func parseAliasTargets(term, rawTargets string) ([]string, error) {
	seen := map[string]struct{}{}
	targets := []string{}
	for _, part := range strings.Split(rawTargets, ",") {
		c := cleanAliasTerm(part)
		if c == "" || c == term {
			continue
		}
		if _, ok := seen[c]; !ok {
			seen[c] = struct{}{}
			targets = append(targets, c)
		}
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("Provide at least one valid target alias.")
	}
	return targets, nil
}

// SetProjectAlias registers project-local synonyms without a global dictionary.
func SetProjectAlias(id, rawTerm, rawTargets string) (string, []string, error) {
	term := cleanAliasTerm(rawTerm)
	if term == "" {
		return "", nil, fmt.Errorf("Alias term must contain at least 2 alphanumeric characters.")
	}
	targets, err := parseAliasTargets(term, rawTargets)
	if err != nil {
		return "", nil, err
	}
	var saved []string
	err = storage.UpdateProject(id, func(rec *storage.ProjectRecord) error {
		if rec.Aliases == nil {
			rec.Aliases = map[string][]string{}
		}
		merged := map[string]struct{}{}
		for _, prev := range rec.Aliases[term] {
			merged[prev] = struct{}{}
		}
		for _, t := range targets {
			merged[t] = struct{}{}
		}
		list := make([]string, 0, len(merged))
		for k := range merged {
			list = append(list, k)
		}
		sort.Strings(list)
		rec.Aliases[term] = list
		saved = list
		return nil
	})
	return term, saved, err
}

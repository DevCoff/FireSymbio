// SPDX-License-Identifier: MPL-2.0
package storage

import (
	"fmt"
	"strings"
)

// Decision matches the v2 JSON contract produced by the Node.js prototype.
type Decision struct {
	ID           string   `json:"id"`
	Decision     string   `json:"decision"`
	Why          string   `json:"why"`
	Tags         []string `json:"tags"`
	Refs         []string `json:"refs"`
	Status       string   `json:"status"`
	Replaces     *string  `json:"replaces"`
	SupersededBy *string  `json:"supersededBy"`
	SupersededAt string   `json:"supersededAt,omitempty"`
	CreatedAt    string   `json:"createdAt"`
}

// ProjectRecord matches the v2 project JSON store format.
type ProjectRecord struct {
	Version   int                 `json:"version"`
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	RootPath  string              `json:"rootPath"`
	CreatedAt string              `json:"createdAt"`
	Signals   []string            `json:"signals"`
	Guides    []string            `json:"guides"`
	Decisions []Decision          `json:"decisions"`
	Aliases   map[string][]string `json:"aliases,omitempty"`
}

// LegacyRecord matches the v1 context JSON format preserved from v0.2.0.
type LegacyRecord struct {
	Version  int    `json:"version"`
	Project  string `json:"project"`
	Goal     string `json:"goal"`
	Limits   string `json:"limits"`
	Criteria string `json:"criteria"`
	History  string `json:"history"`
}

// ValidateProjectRecord rejects malformed entries, duplicate IDs and invalid aliases.
func ValidateProjectRecord(rec *ProjectRecord) error {
	if rec == nil || rec.Version != 2 || rec.ID == "" || rec.RootPath == "" || rec.Decisions == nil {
		return fmt.Errorf("Corrupted project record: invalid store format.")
	}
	if strings.ContainsAny(rec.RootPath, "\x00\r\n") {
		return fmt.Errorf("Corrupted project record: invalid rootPath.")
	}
	if err := validateDecisionList(rec.Decisions); err != nil {
		return err
	}
	for term, targets := range rec.Aliases {
		if strings.TrimSpace(term) == "" || targets == nil {
			return fmt.Errorf("Corrupted project record: invalid alias targets.")
		}
	}
	return nil
}

func validateDecisionList(decisions []Decision) error {
	byID := make(map[string]Decision, len(decisions))
	for _, item := range decisions {
		validStatus := item.Status == "active" || item.Status == "superseded"
		missingText := strings.TrimSpace(item.Decision) == "" || strings.TrimSpace(item.Why) == ""
		badActive := item.Status == "active" && item.SupersededBy != nil
		badSuperseded := item.Status == "superseded" && (item.SupersededBy == nil || strings.TrimSpace(*item.SupersededBy) == "")
		if strings.TrimSpace(item.ID) == "" || !validStatus || missingText || badActive || badSuperseded || item.Refs == nil {
			idLabel := item.ID
			if idLabel == "" {
				idLabel = "?"
			}
			return fmt.Errorf("Corrupted project record: malformed decision %q.", idLabel)
		}
		key := strings.ToUpper(strings.TrimSpace(item.ID))
		if _, dup := byID[key]; dup {
			return fmt.Errorf("Corrupted project record: duplicate decision ID %q.", item.ID)
		}
		byID[key] = item
	}
	return validateReplacementGraph(decisions, byID)
}

func validateReplacementGraph(decisions []Decision, byID map[string]Decision) error {
	for _, item := range decisions {
		selfKey := strings.ToUpper(strings.TrimSpace(item.ID))
		if item.SupersededBy != nil {
			nextKey := strings.ToUpper(strings.TrimSpace(*item.SupersededBy))
			if nextKey == selfKey {
				return fmt.Errorf("Corrupted project record: decision %q supersedes itself.", item.ID)
			}
			if _, ok := byID[nextKey]; !ok {
				return fmt.Errorf("Corrupted project record: decision %q references missing supersededBy %q.", item.ID, *item.SupersededBy)
			}
			if hasChainCycle(selfKey, byID, func(d Decision) *string { return d.SupersededBy }) {
				return fmt.Errorf("Corrupted project record: replacement cycle detected at %q.", item.ID)
			}
		}
		if item.Replaces != nil {
			oldKey := strings.ToUpper(strings.TrimSpace(*item.Replaces))
			if oldKey == selfKey {
				return fmt.Errorf("Corrupted project record: decision %q replaces itself.", item.ID)
			}
			target, ok := byID[oldKey]
			if !ok {
				return fmt.Errorf("Corrupted project record: decision %q replaces missing %q.", item.ID, *item.Replaces)
			}
			if target.Status != "superseded" {
				return fmt.Errorf("Corrupted project record: replaced decision %q is not marked superseded.", target.ID)
			}
			if hasChainCycle(selfKey, byID, func(d Decision) *string { return d.Replaces }) {
				return fmt.Errorf("Corrupted project record: replacement cycle detected at %q.", item.ID)
			}
		}
	}
	return nil
}

func hasChainCycle(startKey string, byID map[string]Decision, nextFn func(Decision) *string) bool {
	visited := map[string]bool{startKey: true}
	cur := startKey
	for {
		ptr := nextFn(byID[cur])
		if ptr == nil {
			return false
		}
		nextKey := strings.ToUpper(strings.TrimSpace(*ptr))
		if visited[nextKey] {
			return true
		}
		if _, ok := byID[nextKey]; !ok {
			return false
		}
		visited[nextKey] = true
		cur = nextKey
	}
}

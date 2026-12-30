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
	seenIDs := make(map[string]struct{}, len(decisions))
	for _, item := range decisions {
		validStatus := item.Status == "active" || item.Status == "superseded"
		missingText := strings.TrimSpace(item.Decision) == "" || strings.TrimSpace(item.Why) == ""
		badActive := item.Status == "active" && item.SupersededBy != nil
		if strings.TrimSpace(item.ID) == "" || !validStatus || missingText || badActive || item.Refs == nil {
			idLabel := item.ID
			if idLabel == "" {
				idLabel = "?"
			}
			return fmt.Errorf("Corrupted project record: malformed decision %q.", idLabel)
		}
		key := strings.ToUpper(strings.TrimSpace(item.ID))
		if _, dup := seenIDs[key]; dup {
			return fmt.Errorf("Corrupted project record: duplicate decision ID %q.", item.ID)
		}
		seenIDs[key] = struct{}{}
	}
	return nil
}

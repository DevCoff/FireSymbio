// SPDX-License-Identifier: MPL-2.0
package decisions

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

// ListOptions controls filtering for ListDecisions.
type ListOptions struct {
	Filter string
	Tag    string
}

// ListReport holds filtered decisions and project counters for list output.
type ListReport struct {
	ID              string             `json:"id"`
	Filter          string             `json:"filter"`
	Tag             string             `json:"tag"`
	TotalCount      int                `json:"totalCount"`
	ActiveCount     int                `json:"activeCount"`
	SupersededCount int                `json:"supersededCount"`
	MatchedCount    int                `json:"matchedCount"`
	Decisions       []storage.Decision `json:"decisions"`
}

// ShowReport holds a single decision and its replacement chains for show output.
type ShowReport struct {
	ID                string           `json:"id"`
	Decision          storage.Decision `json:"decision"`
	ReplacesChain     []string         `json:"replacesChain"`
	SupersededByChain []string         `json:"supersededByChain"`
}

func decisionOrderKey(id string) (int, string) {
	if m := decIDRe.FindStringSubmatch(strings.TrimSpace(id)); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n, strings.ToUpper(id)
		}
	}
	return 1<<30 - 1, strings.ToUpper(id)
}

func hasFoldedTag(tags []string, wantFolded string) bool {
	for _, t := range tags {
		if security.FoldText(t) == wantFolded {
			return true
		}
	}
	return false
}

func sortDecisionsByID(list []storage.Decision) {
	sort.Slice(list, func(i, j int) bool {
		ni, ki := decisionOrderKey(list[i].ID)
		nj, kj := decisionOrderKey(list[j].ID)
		if ni != nj {
			return ni < nj
		}
		return ki < kj
	})
}

// ListDecisions returns deterministically sorted project decisions matching status and tag filters.
func ListDecisions(id string, opts ListOptions) (ListReport, error) {
	rec, err := storage.ReadProject(id)
	if err != nil {
		return ListReport{}, err
	}
	filter := opts.Filter
	if filter == "" {
		filter = "active"
	}
	wantTag := security.FoldText(strings.TrimSpace(opts.Tag))
	activeCount := 0
	matched := []storage.Decision{}
	for _, d := range rec.Decisions {
		if d.Status == "active" {
			activeCount++
		}
		if (filter == "active" && d.Status != "active") || (filter == "superseded" && d.Status != "superseded") {
			continue
		}
		if wantTag != "" && !hasFoldedTag(d.Tags, wantTag) {
			continue
		}
		matched = append(matched, d)
	}
	sortDecisionsByID(matched)
	return ListReport{
		ID: rec.ID, Filter: filter, Tag: strings.TrimSpace(opts.Tag),
		TotalCount: len(rec.Decisions), ActiveCount: activeCount,
		SupersededCount: len(rec.Decisions) - activeCount,
		MatchedCount:    len(matched), Decisions: matched,
	}, nil
}

func followChain(start *string, byID map[string]storage.Decision, step func(storage.Decision) *string) []string {
	chain := []string{}
	visited := map[string]bool{}
	cur := start
	for cur != nil && strings.TrimSpace(*cur) != "" {
		key := strings.ToUpper(strings.TrimSpace(*cur))
		if visited[key] {
			break
		}
		visited[key] = true
		item, ok := byID[key]
		if !ok {
			chain = append(chain, strings.TrimSpace(*cur))
			break
		}
		chain = append(chain, item.ID)
		cur = step(item)
	}
	return chain
}

// ShowDecision looks up a single decision by ID (case-insensitive) along with its replacement history.
func ShowDecision(id, decID string) (ShowReport, error) {
	rec, err := storage.ReadProject(id)
	if err != nil {
		return ShowReport{}, err
	}
	want := strings.ToUpper(strings.TrimSpace(decID))
	if want == "" {
		return ShowReport{}, fmt.Errorf("Decision ID is required (e.g. DEC-001).")
	}
	byID := make(map[string]storage.Decision, len(rec.Decisions))
	for _, d := range rec.Decisions {
		byID[strings.ToUpper(d.ID)] = d
	}
	target, ok := byID[want]
	if !ok {
		return ShowReport{}, fmt.Errorf("Decision %q not found in project %q.", decID, rec.ID)
	}
	repChain := followChain(target.Replaces, byID, func(d storage.Decision) *string { return d.Replaces })
	supChain := followChain(target.SupersededBy, byID, func(d storage.Decision) *string { return d.SupersededBy })
	return ShowReport{
		ID:                rec.ID,
		Decision:          target,
		ReplacesChain:     repChain,
		SupersededByChain: supChain,
	}, nil
}

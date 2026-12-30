// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/decisions"
	"github.com/DevCoff/FireSymbio/internal/project"
	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

var explicitDecIDRe = regexp.MustCompile(`^DEC-(\d+)$`)

func parseExplicitIDs(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("--ids requires at least one decision ID (e.g. DEC-001,DEC-002).")
	}
	parts := strings.Split(raw, ",")
	seen := map[string]bool{}
	ordered := make([]string, 0, len(parts))
	for _, part := range parts {
		norm := strings.ToUpper(strings.TrimSpace(part))
		if norm == "" || !explicitDecIDRe.MatchString(norm) {
			return nil, fmt.Errorf("Invalid decision ID %q in --ids (expected format DEC-001).", strings.TrimSpace(part))
		}
		if !seen[norm] {
			seen[norm] = true
			ordered = append(ordered, norm)
		}
	}
	return ordered, nil
}

func validateExplicitTask(rawTask string) (string, error) {
	task := security.SanitizeInlineText(rawTask)
	if task == "" {
		return "", fmt.Errorf("Task description is required.")
	}
	if len(task) > security.MaxTextLength {
		return "", fmt.Errorf("Task description exceeds maximum allowed length.")
	}
	return task, nil
}

func buildExplicitCandidates(picked []storage.Decision, realRoot, reason string) []Candidate {
	candidates := make([]Candidate, 0, len(picked))
	for _, dec := range picked {
		refChecks := decisions.InspectDecisionRefs(realRoot, dec)
		broken := []security.RefCheck{}
		for _, rc := range refChecks {
			if rc.Status != "ok" {
				broken = append(broken, rc)
			}
		}
		flags := security.DetectSuspiciousText(dec.Decision + " " + dec.Why)
		candidates = append(candidates, Candidate{
			Decision: dec, ExplicitReason: reason,
			RefChecks: refChecks, BrokenRefs: broken, SuspiciousFlags: flags,
		})
	}
	return candidates
}

func decisionNumericKey(id string) (int, string) {
	upper := strings.ToUpper(strings.TrimSpace(id))
	if m := explicitDecIDRe.FindStringSubmatch(upper); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n, upper
		}
	}
	return 1<<30 - 1, upper
}

func countActive(list []storage.Decision) int {
	n := 0
	for _, d := range list {
		if d.Status == "active" {
			n++
		}
	}
	return n
}

func resolveExplicitIDDecisions(rec storage.ProjectRecord, wanted []string) ([]storage.Decision, error) {
	byID := make(map[string]storage.Decision, len(rec.Decisions))
	for _, d := range rec.Decisions {
		byID[strings.ToUpper(d.ID)] = d
	}
	var missing, superseded []string
	picked := make([]storage.Decision, 0, len(wanted))
	for _, decID := range wanted {
		dec, ok := byID[decID]
		if !ok {
			missing = append(missing, decID)
			continue
		}
		if dec.Status != "active" {
			note := dec.ID
			if dec.SupersededBy != nil && strings.TrimSpace(*dec.SupersededBy) != "" {
				note += " (superseded by " + *dec.SupersededBy + ")"
			}
			superseded = append(superseded, note)
			continue
		}
		picked = append(picked, dec)
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("Decision ID(s) not found in project %q: %s.", rec.ID, strings.Join(missing, ", "))
	}
	if len(superseded) > 0 {
		return nil, fmt.Errorf("Superseded decision(s) cannot be selected as active: %s.", strings.Join(superseded, ", "))
	}
	return picked, nil
}

func filterActiveByTag(list []storage.Decision, wantTag string) []storage.Decision {
	picked := []storage.Decision{}
	for _, d := range list {
		if d.Status != "active" {
			continue
		}
		for _, t := range d.Tags {
			if security.FoldText(t) == wantTag {
				picked = append(picked, d)
				break
			}
		}
	}
	sort.Slice(picked, func(i, j int) bool {
		ni, ki := decisionNumericKey(picked[i].ID)
		nj, kj := decisionNumericKey(picked[j].ID)
		if ni != nj {
			return ni < nj
		}
		return ki < kj
	})
	return picked
}

// SelectContextByIDs selects exclusively the requested active decision IDs in deterministic deduplicated order.
func SelectContextByIDs(id, rawTask, rawIDs string) (SelectionResult, error) {
	task, err := validateExplicitTask(rawTask)
	if err != nil {
		return SelectionResult{}, err
	}
	wanted, err := parseExplicitIDs(rawIDs)
	if err != nil {
		return SelectionResult{}, err
	}
	rec, err := storage.ReadProject(id)
	if err != nil {
		return SelectionResult{}, err
	}
	picked, err := resolveExplicitIDDecisions(rec, wanted)
	if err != nil {
		return SelectionResult{}, err
	}
	realRoot, _ := project.ResolveProjectDir(rec.RootPath)
	activeCount := countActive(rec.Decisions)
	return SelectionResult{
		ID: rec.ID, Task: task, SelectionMode: "ids",
		ActiveCount: activeCount, SupersededCount: len(rec.Decisions) - activeCount,
		Candidates: buildExplicitCandidates(picked, realRoot, "id"),
	}, nil
}

// SelectContextByTag selects exclusively active decisions matching the normalized tag in deterministic ID order.
func SelectContextByTag(id, rawTask, rawTag string) (SelectionResult, error) {
	task, err := validateExplicitTask(rawTask)
	if err != nil {
		return SelectionResult{}, err
	}
	wantTag := security.FoldText(strings.TrimSpace(rawTag))
	if wantTag == "" {
		return SelectionResult{}, fmt.Errorf("--tag requires a non-empty tag.")
	}
	rec, err := storage.ReadProject(id)
	if err != nil {
		return SelectionResult{}, err
	}
	picked := filterActiveByTag(rec.Decisions, wantTag)
	realRoot, _ := project.ResolveProjectDir(rec.RootPath)
	activeCount := countActive(rec.Decisions)
	return SelectionResult{
		ID: rec.ID, Task: task, SelectionMode: "tag",
		ActiveCount: activeCount, SupersededCount: len(rec.Decisions) - activeCount,
		Candidates: buildExplicitCandidates(picked, realRoot, "tag="+wantTag),
	}, nil
}

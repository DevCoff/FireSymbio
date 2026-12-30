// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"fmt"
	"sort"

	"github.com/DevCoff/FireSymbio/internal/decisions"
	"github.com/DevCoff/FireSymbio/internal/project"
	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

const minRelevanceScore = 2

// Candidate represents a scored active decision ready for budget packing.
type Candidate struct {
	Decision        storage.Decision
	Score           int
	MatchedTags     []string
	MatchedTerms    []string
	MatchedAliases  []string
	MatchedReplaces []string
	RefChecks       []security.RefCheck
	BrokenRefs      []security.RefCheck
	SuspiciousFlags []string
}

// SelectionResult holds all ranked candidates and project counters for a task.
type SelectionResult struct {
	ID              string
	Task            string
	LegacyV1Only    bool
	ActiveCount     int
	SupersededCount int
	Candidates      []Candidate
}

func sortCandidates(candidates []Candidate) {
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if b.Score != a.Score {
			return b.Score < a.Score
		}
		if len(a.BrokenRefs) != len(b.BrokenRefs) {
			return len(a.BrokenRefs) < len(b.BrokenRefs)
		}
		if len(b.MatchedTags) != len(a.MatchedTags) {
			return len(b.MatchedTags) < len(a.MatchedTags)
		}
		return a.Decision.ID < b.Decision.ID
	})
}

func evaluateActiveDecisions(rec storage.ProjectRecord, realRoot, taskFolded string, taskTokens map[string]struct{}, aliasTokens map[string]string, checkRefs bool) (int, []Candidate) {
	chains := buildSupersededChains(rec.Decisions)
	candidates := []Candidate{}
	activeCount := 0
	for _, dec := range rec.Decisions {
		if dec.Status != "active" {
			continue
		}
		activeCount++
		sb := scoreDecision(dec, chains[dec.ID], taskFolded, taskTokens, aliasTokens)
		if sb.score < minRelevanceScore {
			continue
		}
		refChecks := []security.RefCheck{}
		broken := []security.RefCheck{}
		if checkRefs {
			refChecks = decisions.InspectDecisionRefs(realRoot, dec)
			for _, rc := range refChecks {
				if rc.Status != "ok" {
					broken = append(broken, rc)
				}
			}
		}
		flags := security.DetectSuspiciousText(dec.Decision + " " + dec.Why)
		candidates = append(candidates, Candidate{
			Decision: dec, Score: sb.score, MatchedTags: sb.tags, MatchedTerms: sb.terms,
			MatchedAliases: sb.aliases, MatchedReplaces: sb.replaces,
			RefChecks: refChecks, BrokenRefs: broken, SuspiciousFlags: flags,
		})
	}
	sortCandidates(candidates)
	return activeCount, candidates
}

// EvaluateRecord scores an in-memory project record deterministically; when realRoot is empty, ref disk checks are skipped.
func EvaluateRecord(rec storage.ProjectRecord, realRoot, rawTask string, useAliases bool) SelectionResult {
	task := security.SanitizeInlineText(rawTask)
	taskTokens := Tokenize(task)
	aliasTokens := map[string]string{}
	if useAliases {
		aliasTokens = ExpandWithAliases(taskTokens, rec.Aliases)
	}
	activeCount, candidates := evaluateActiveDecisions(rec, realRoot, security.FoldText(task), taskTokens, aliasTokens, realRoot != "")
	return SelectionResult{
		ID: rec.ID, Task: task, ActiveCount: activeCount,
		SupersededCount: len(rec.Decisions) - activeCount, Candidates: candidates,
	}
}

// SelectContext selects and deterministically ranks active decisions matching rawTask.
func SelectContext(id, rawTask string, useAliases bool) (SelectionResult, error) {
	task := security.SanitizeInlineText(rawTask)
	if task == "" {
		return SelectionResult{}, fmt.Errorf("Task description is required.")
	}
	if len(task) > security.MaxTextLength {
		return SelectionResult{}, fmt.Errorf("Task description exceeds maximum allowed length.")
	}
	if !storage.HasProject(id) {
		if storage.HasLegacy(id) {
			return SelectionResult{ID: id, Task: task, LegacyV1Only: true}, nil
		}
		return SelectionResult{}, fmt.Errorf("Project %q not found. Initialize it with \"init <id> <dir>\".", id)
	}
	rec, err := storage.ReadProject(id)
	if err != nil {
		return SelectionResult{}, err
	}
	realRoot, _ := project.ResolveProjectDir(rec.RootPath)
	taskTokens := Tokenize(task)
	aliasTokens := map[string]string{}
	if useAliases {
		aliasTokens = ExpandWithAliases(taskTokens, rec.Aliases)
	}
	activeCount, candidates := evaluateActiveDecisions(rec, realRoot, security.FoldText(task), taskTokens, aliasTokens, true)
	return SelectionResult{
		ID: rec.ID, Task: task, ActiveCount: activeCount,
		SupersededCount: len(rec.Decisions) - activeCount, Candidates: candidates,
	}, nil
}

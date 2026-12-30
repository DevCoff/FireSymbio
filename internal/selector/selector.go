// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"fmt"
	"sort"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/decisions"
	"github.com/DevCoff/FireSymbio/internal/project"
	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

// Candidate represents a scored active decision ready for budget packing.
type Candidate struct {
	Decision        storage.Decision
	Score           int
	MatchedTags     []string
	MatchedTerms    []string
	MatchedAliases  []string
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

func matchTags(tags []string, taskFolded string, taskTokens map[string]struct{}, aliasTokens map[string]string) ([]string, map[string]struct{}, int) {
	matchedTags := []string{}
	matchedAliases := map[string]struct{}{}
	score := 0
	for _, tag := range tags {
		foldedTag := security.FoldText(tag)
		tagStem := StemToken(foldedTag)
		_, direct := taskTokens[tagStem]
		if direct || (strings.Contains(foldedTag, " ") && strings.Contains(taskFolded, foldedTag)) {
			matchedTags = append(matchedTags, tag)
			score += 5
		} else if origin, viaAlias := aliasTokens[tagStem]; viaAlias {
			matchedTags = append(matchedTags, tag)
			matchedAliases[origin+"->"+tagStem] = struct{}{}
			score += 4
		}
	}
	sort.Strings(matchedTags)
	return matchedTags, matchedAliases, score
}

func scoreDirectTerms(taskTokens, summary, why, refs map[string]struct{}) (int, []string) {
	score := 0
	matched := []string{}
	for token := range taskTokens {
		hit := false
		if _, ok := summary[token]; ok {
			score += 2
			hit = true
		}
		if _, ok := why[token]; ok {
			score += 1
			hit = true
		}
		if _, ok := refs[token]; ok {
			score += 2
			hit = true
		}
		if hit {
			matched = append(matched, token)
		}
	}
	sort.Strings(matched)
	return score, matched
}

func scoreDecision(dec storage.Decision, taskFolded string, taskTokens map[string]struct{}, aliasTokens map[string]string) (int, []string, []string, []string) {
	matchedTags, matchedAliases, score := matchTags(dec.Tags, taskFolded, taskTokens, aliasTokens)
	summary := Tokenize(dec.Decision)
	why := Tokenize(dec.Why)
	refs := Tokenize(strings.Join(dec.Refs, " "))
	directScore, matchedTerms := scoreDirectTerms(taskTokens, summary, why, refs)
	score += directScore

	for aliasTerm, origin := range aliasTokens {
		hit := false
		if _, ok := summary[aliasTerm]; ok {
			score += 1
			hit = true
		}
		if _, ok := why[aliasTerm]; ok {
			score += 1
			hit = true
		}
		if _, ok := refs[aliasTerm]; ok {
			score += 1
			hit = true
		}
		if hit {
			matchedAliases[origin+"->"+aliasTerm] = struct{}{}
		}
	}
	aliasList := make([]string, 0, len(matchedAliases))
	for a := range matchedAliases {
		aliasList = append(aliasList, a)
	}
	sort.Strings(aliasList)
	return score, matchedTags, matchedTerms, aliasList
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

func evaluateActiveDecisions(rec storage.ProjectRecord, realRoot, taskFolded string, taskTokens map[string]struct{}, aliasTokens map[string]string) (int, []Candidate) {
	candidates := []Candidate{}
	activeCount := 0
	for _, dec := range rec.Decisions {
		if dec.Status != "active" {
			continue
		}
		activeCount++
		score, mTags, mTerms, mAliases := scoreDecision(dec, taskFolded, taskTokens, aliasTokens)
		if score <= 0 {
			continue
		}
		refChecks := decisions.InspectDecisionRefs(realRoot, dec)
		broken := []security.RefCheck{}
		for _, rc := range refChecks {
			if rc.Status != "ok" {
				broken = append(broken, rc)
			}
		}
		flags := security.DetectSuspiciousText(dec.Decision + " " + dec.Why)
		candidates = append(candidates, Candidate{
			Decision: dec, Score: score, MatchedTags: mTags, MatchedTerms: mTerms,
			MatchedAliases: mAliases, RefChecks: refChecks, BrokenRefs: broken, SuspiciousFlags: flags,
		})
	}
	sortCandidates(candidates)
	return activeCount, candidates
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
	activeCount, candidates := evaluateActiveDecisions(rec, realRoot, security.FoldText(task), taskTokens, aliasTokens)
	return SelectionResult{
		ID: rec.ID, Task: task, ActiveCount: activeCount,
		SupersededCount: len(rec.Decisions) - activeCount, Candidates: candidates,
	}, nil
}

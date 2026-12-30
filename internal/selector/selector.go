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

type scoreBreakdown struct {
	score    int
	tags     []string
	terms    []string
	aliases  []string
	replaces []string
}

func buildSupersededChains(list []storage.Decision) map[string][]storage.Decision {
	byID := make(map[string]storage.Decision, len(list))
	for _, d := range list {
		byID[strings.ToUpper(d.ID)] = d
	}
	chains := map[string][]storage.Decision{}
	for _, d := range list {
		if d.Status != "superseded" || d.SupersededBy == nil {
			continue
		}
		cur := *d.SupersededBy
		visited := map[string]bool{strings.ToUpper(d.ID): true}
		for cur != "" && !visited[strings.ToUpper(cur)] {
			visited[strings.ToUpper(cur)] = true
			next, ok := byID[strings.ToUpper(cur)]
			if !ok {
				break
			}
			if next.Status == "active" {
				chains[next.ID] = append(chains[next.ID], d)
				break
			}
			if next.SupersededBy == nil {
				break
			}
			cur = *next.SupersededBy
		}
	}
	return chains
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

func scoreSupersededBridge(oldList []storage.Decision, taskTokens, activeMatched map[string]struct{}) (int, []string) {
	score := 0
	bridged := map[string]struct{}{}
	for _, old := range oldList {
		oldTags := Tokenize(strings.Join(old.Tags, " "))
		oldSum := Tokenize(old.Decision)
		for tok := range taskTokens {
			if _, already := activeMatched[tok]; already {
				continue
			}
			if _, ok := oldTags[tok]; ok {
				score += 2
				bridged[old.ID] = struct{}{}
			} else if _, ok := oldSum[tok]; ok {
				score += 1
				bridged[old.ID] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(bridged))
	for id := range bridged {
		out = append(out, id)
	}
	sort.Strings(out)
	return score, out
}

func scoreDecision(dec storage.Decision, replaced []storage.Decision, taskFolded string, taskTokens map[string]struct{}, aliasTokens map[string]string) scoreBreakdown {
	matchedTags, matchedAliases, score := matchTags(dec.Tags, taskFolded, taskTokens, aliasTokens)
	summary := Tokenize(dec.Decision)
	why := Tokenize(dec.Why)
	refs := Tokenize(RefBasenames(dec.Refs))
	directScore, matchedTerms := scoreDirectTerms(taskTokens, summary, why, refs)
	score += directScore

	activeMatched := map[string]struct{}{}
	for _, t := range matchedTags {
		activeMatched[StemToken(security.FoldText(t))] = struct{}{}
	}
	for _, t := range matchedTerms {
		activeMatched[t] = struct{}{}
	}

	// Aliases match tags and summary only (never parent directory segments of refs).
	for aliasTerm, origin := range aliasTokens {
		if _, ok := summary[aliasTerm]; ok {
			score += 1
			matchedAliases[origin+"->"+aliasTerm] = struct{}{}
		}
	}
	bridgeScore, bridgedIDs := scoreSupersededBridge(replaced, taskTokens, activeMatched)
	score += bridgeScore

	aliasList := make([]string, 0, len(matchedAliases))
	for a := range matchedAliases {
		aliasList = append(aliasList, a)
	}
	sort.Strings(aliasList)
	return scoreBreakdown{
		score: score, tags: matchedTags, terms: matchedTerms,
		aliases: aliasList, replaces: bridgedIDs,
	}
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
		refChecks := decisions.InspectDecisionRefs(realRoot, dec)
		broken := []security.RefCheck{}
		for _, rc := range refChecks {
			if rc.Status != "ok" {
				broken = append(broken, rc)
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

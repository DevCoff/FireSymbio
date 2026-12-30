// SPDX-License-Identifier: MPL-2.0
package main

import (
	"sort"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/selector"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

// Strategy B parameters: frozen Stage 01F lexical selector (commit 313e678).
// Unicode tokenization + PT/EN/ES stopwords, basename-only refs, alias tags/summary only,
// non-double-counting --replaces bridge, min score >= 2, no ubiquitous DF dampening or relative cutoff.
func supersededChainsB01F(list []storage.Decision) map[string][]storage.Decision {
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
		seen := map[string]bool{strings.ToUpper(d.ID): true}
		for cur != "" && !seen[strings.ToUpper(cur)] {
			seen[strings.ToUpper(cur)] = true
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

func scoreBridgeB01F(replaced []storage.Decision, taskTokens, activeMatched map[string]struct{}) int {
	score := 0
	for _, old := range replaced {
		oldTags := selector.Tokenize(strings.Join(old.Tags, " "))
		oldSum := selector.Tokenize(old.Decision)
		for tok := range taskTokens {
			if _, already := activeMatched[tok]; already {
				continue
			}
			if _, ok := oldTags[tok]; ok {
				score += 2
			} else if _, ok := oldSum[tok]; ok {
				score += 1
			}
		}
	}
	return score
}

func scoreDecisionB01F(d storage.Decision, replaced []storage.Decision, taskFolded string, taskTokens map[string]struct{}, aliasTokens map[string]string) (int, []string) {
	score := 0
	var mTags []string
	activeMatched := map[string]struct{}{}
	for _, tag := range d.Tags {
		ft := security.FoldText(tag)
		ts := selector.StemToken(ft)
		if _, ok := taskTokens[ts]; ok || (strings.Contains(ft, " ") && strings.Contains(taskFolded, ft)) {
			score += 5
			mTags = append(mTags, tag)
			activeMatched[ts] = struct{}{}
		} else if _, ok := aliasTokens[ts]; ok {
			score += 4
			mTags = append(mTags, tag)
		}
	}
	sum, why, refs := selector.Tokenize(d.Decision), selector.Tokenize(d.Why), selector.Tokenize(selector.RefBasenames(d.Refs))
	for tok := range taskTokens {
		if _, ok := sum[tok]; ok {
			score += 2
			activeMatched[tok] = struct{}{}
		}
		if _, ok := why[tok]; ok {
			score += 1
			activeMatched[tok] = struct{}{}
		}
		if _, ok := refs[tok]; ok {
			score += 2
			activeMatched[tok] = struct{}{}
		}
	}
	for at := range aliasTokens {
		if _, ok := sum[at]; ok {
			score += 1
		}
	}
	score += scoreBridgeB01F(replaced, taskTokens, activeMatched)
	return score, mTags
}

func evalStrategyB01F(rec storage.ProjectRecord, prompt string) []selector.Candidate {
	taskFolded := security.FoldText(prompt)
	taskTokens := selector.Tokenize(prompt)
	aliasTokens := selector.ExpandWithAliases(taskTokens, rec.Aliases)
	chains := supersededChainsB01F(rec.Decisions)
	var cands []selector.Candidate
	for _, d := range rec.Decisions {
		if d.Status != "active" {
			continue
		}
		if score, mTags := scoreDecisionB01F(d, chains[d.ID], taskFolded, taskTokens, aliasTokens); score >= 2 {
			cands = append(cands, selector.Candidate{Decision: d, Score: score, MatchedTags: mTags})
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].Score != cands[j].Score {
			return cands[i].Score > cands[j].Score
		}
		if len(cands[i].MatchedTags) != len(cands[j].MatchedTags) {
			return len(cands[i].MatchedTags) > len(cands[j].MatchedTags)
		}
		return cands[i].Decision.ID < cands[j].Decision.ID
	})
	return cands
}

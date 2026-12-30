// SPDX-License-Identifier: MPL-2.0
package main

import (
	"regexp"
	"sort"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/selector"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

// Strategy A parameters: frozen reference of commit 436f032
// (ASCII regex split, 36 PT/EN stopwords, tag +5/+4, summary +2/+1, why +1/+1, ref +2/+1, score > 0, no replaces bridge).
var frozenSplitReA = regexp.MustCompile(`[^a-z0-9]+`)

var frozenStopWordsA = map[string]struct{}{
	"de": {}, "da": {}, "do": {}, "das": {}, "dos": {}, "para": {}, "com": {}, "sem": {},
	"por": {}, "que": {}, "uma": {}, "uns": {}, "umas": {}, "nos": {}, "nas": {}, "ao": {},
	"aos": {}, "em": {}, "na": {}, "no": {}, "ou": {}, "os": {}, "as": {}, "um": {},
	"the": {}, "and": {}, "for": {}, "with": {}, "from": {}, "that": {}, "this": {},
	"only": {}, "not": {}, "into": {}, "about": {}, "each": {},
}

func stemA(tok string) string {
	if len(tok) > 5 && strings.HasSuffix(tok, "oes") {
		return tok[:len(tok)-3] + "ao"
	}
	if len(tok) > 4 && strings.HasSuffix(tok, "ens") {
		return tok[:len(tok)-2] + "m"
	}
	if len(tok) > 3 && strings.HasSuffix(tok, "s") && !strings.HasSuffix(tok, "ss") && !strings.HasSuffix(tok, "us") {
		return tok[:len(tok)-1]
	}
	return tok
}

func tokenizeA(text string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, p := range frozenSplitReA.Split(security.FoldText(text), -1) {
		if len(p) < 2 {
			continue
		}
		if _, skip := frozenStopWordsA[p]; skip {
			continue
		}
		st := stemA(p)
		if _, skip := frozenStopWordsA[st]; skip {
			continue
		}
		out[st] = struct{}{}
	}
	return out
}

func expandAliasesA(taskTokens map[string]struct{}, aliasMap map[string][]string) map[string]string {
	lookup := map[string][]string{}
	for key, list := range aliasMap {
		group := []string{}
		for _, raw := range append([]string{key}, list...) {
			for tok := range tokenizeA(raw) {
				group = append(group, tok)
			}
		}
		sort.Strings(group)
		for _, a := range group {
			for _, b := range group {
				if a != b {
					lookup[a] = append(lookup[a], b)
				}
			}
		}
	}
	keys := make([]string, 0, len(taskTokens))
	for t := range taskTokens {
		keys = append(keys, t)
	}
	sort.Strings(keys)
	expanded := map[string]string{}
	for _, t := range keys {
		peers := lookup[t]
		sort.Strings(peers)
		for _, p := range peers {
			if _, ok := taskTokens[p]; ok {
				continue
			}
			if _, exists := expanded[p]; !exists {
				expanded[p] = t
			}
		}
	}
	return expanded
}

func scoreDecisionA(d storage.Decision, taskFolded string, taskTokens map[string]struct{}, aliasTokens map[string]string) (int, []string) {
	score := 0
	var mTags []string
	for _, tag := range d.Tags {
		ft := security.FoldText(tag)
		ts := stemA(ft)
		if _, ok := taskTokens[ts]; ok || (strings.Contains(ft, " ") && strings.Contains(taskFolded, ft)) {
			score += 5
			mTags = append(mTags, tag)
		} else if _, ok := aliasTokens[ts]; ok {
			score += 4
			mTags = append(mTags, tag)
		}
	}
	sum, why, refs := tokenizeA(d.Decision), tokenizeA(d.Why), tokenizeA(strings.Join(d.Refs, " "))
	for tok := range taskTokens {
		if _, ok := sum[tok]; ok {
			score += 2
		}
		if _, ok := why[tok]; ok {
			score += 1
		}
		if _, ok := refs[tok]; ok {
			score += 2
		}
	}
	for at := range aliasTokens {
		if _, ok := sum[at]; ok {
			score += 1
		}
		if _, ok := why[at]; ok {
			score += 1
		}
		if _, ok := refs[at]; ok {
			score += 1
		}
	}
	return score, mTags
}

func evalStrategyA(rec storage.ProjectRecord, prompt string) []selector.Candidate {
	taskFolded := security.FoldText(prompt)
	taskTokens := tokenizeA(prompt)
	aliasTokens := expandAliasesA(taskTokens, rec.Aliases)
	var cands []selector.Candidate
	for _, d := range rec.Decisions {
		if d.Status != "active" {
			continue
		}
		if score, mTags := scoreDecisionA(d, taskFolded, taskTokens, aliasTokens); score > 0 {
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

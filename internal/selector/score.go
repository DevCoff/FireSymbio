// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"sort"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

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

func matchTags(tags []string, taskFolded string, q QuerySignals, aliasTokens map[string]string, corroborated bool) ([]string, map[string]struct{}, int) {
	matchedTags := []string{}
	matchedAliases := map[string]struct{}{}
	score := 0
	for _, tag := range tags {
		foldedTag := security.FoldText(tag)
		tagStem := StemToken(foldedTag)
		_, direct := q.Tokens[tagStem]
		_, upperHit := q.UpperTerms[foldedTag]
		_, rawHit := q.RawTerms[foldedTag]
		soleHit := q.SoleTerm != "" && q.SoleTerm == foldedTag
		phraseHit := strings.Contains(foldedTag, " ") && strings.Contains(taskFolded, foldedTag)
		if direct || phraseHit || upperHit || soleHit || (corroborated && rawHit) {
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

func scoreDecision(dec storage.Decision, replaced []storage.Decision, taskFolded string, q QuerySignals, aliasTokens map[string]string) scoreBreakdown {
	summary := Tokenize(dec.Decision)
	why := Tokenize(dec.Why)
	refs := Tokenize(RefBasenames(dec.Refs))
	directScore, matchedTerms := scoreDirectTerms(q.Tokens, summary, why, refs)
	matchedTags, matchedAliases, score := matchTags(dec.Tags, taskFolded, q, aliasTokens, directScore > 0)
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
	bridgeScore, bridgedIDs := scoreSupersededBridge(replaced, q.Tokens, activeMatched)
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

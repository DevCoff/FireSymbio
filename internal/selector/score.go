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

type tokenizedDecision struct {
	dec     storage.Decision
	summary map[string]struct{}
	why     map[string]struct{}
	refs    map[string]struct{}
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

// Count matching summary phrases alongside individual words for noise filtering.
// Query tokens never contain spaces, so only alias expansion scores these keys.
func addSummaryPhrases(td tokenizedDecision, aliases map[string]string) {
	var summary string
	for target := range aliases {
		if !strings.Contains(target, " ") {
			continue
		}
		if summary == "" {
			summary = " " + aliasPhrase(td.dec.Decision) + " "
		}
		if strings.Contains(summary, " "+target+" ") {
			td.summary[target] = struct{}{}
		}
	}
}

func prepareActiveTokens(list []storage.Decision, aliases map[string]string) ([]tokenizedDecision, map[string]int) {
	docs := make([]tokenizedDecision, 0, len(list))
	bodyDF := map[string]int{}
	for _, d := range list {
		if d.Status != "active" {
			continue
		}
		td := tokenizedDecision{
			dec:     d,
			summary: Tokenize(d.Decision),
			why:     Tokenize(d.Why),
			refs:    Tokenize(RefBasenames(d.Refs)),
		}
		addSummaryPhrases(td, aliases)
		seen := make(map[string]struct{}, len(td.summary)+len(td.why)+len(td.refs))
		for tok := range td.summary {
			seen[tok] = struct{}{}
		}
		for tok := range td.why {
			seen[tok] = struct{}{}
		}
		for tok := range td.refs {
			seen[tok] = struct{}{}
		}
		for tok := range seen {
			bodyDF[tok]++
		}
		docs = append(docs, td)
	}
	return docs, bodyDF
}

func isUbiquitousTerm(tok string, bodyDF map[string]int, activeCount int) bool {
	return activeCount >= 4 && bodyDF[tok]*5 >= activeCount*3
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
		} else if len(aliasTokens) > 0 {
			key := aliasPhrase(tag)
			origin, ok := aliasTokens[key]
			if !ok {
				continue
			}
			matchedTags = append(matchedTags, tag)
			matchedAliases[origin+"->"+key] = struct{}{}
			score += 4
		}
	}
	sort.Strings(matchedTags)
	return matchedTags, matchedAliases, score
}

func scoreDirectTerms(taskTokens, summary, why, refs map[string]struct{}, bodyDF map[string]int, activeCount int) (int, []string) {
	score := 0
	matched := []string{}
	for token := range taskTokens {
		ubiq := isUbiquitousTerm(token, bodyDF, activeCount)
		hit := false
		if _, ok := summary[token]; ok {
			if ubiq {
				score += 1
			} else {
				score += 2
			}
			hit = true
		}
		if _, ok := why[token]; ok && !ubiq {
			score += 1
			hit = true
		}
		if _, ok := refs[token]; ok {
			if ubiq {
				score += 1
			} else {
				score += 2
			}
			hit = true
		}
		if hit {
			matched = append(matched, token)
		}
	}
	sort.Strings(matched)
	return score, matched
}

func scoreSupersededBridge(oldList []storage.Decision, taskTokens, activeMatched map[string]struct{}, bodyDF map[string]int, activeCount int) (int, []string) {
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
			} else if _, ok := oldSum[tok]; ok && !isUbiquitousTerm(tok, bodyDF, activeCount) {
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

func scoreDecision(td tokenizedDecision, replaced []storage.Decision, taskFolded string, q QuerySignals, aliasTokens map[string]string, bodyDF map[string]int, activeCount int) scoreBreakdown {
	directScore, matchedTerms := scoreDirectTerms(q.Tokens, td.summary, td.why, td.refs, bodyDF, activeCount)
	matchedTags, matchedAliases, score := matchTags(td.dec.Tags, taskFolded, q, aliasTokens, directScore > 0)
	score += directScore

	activeMatched := map[string]struct{}{}
	for _, t := range matchedTags {
		activeMatched[StemToken(security.FoldText(t))] = struct{}{}
	}
	for _, t := range matchedTerms {
		activeMatched[t] = struct{}{}
	}

	score += scoreSummaryAliases(td, aliasTokens, bodyDF, activeCount, matchedAliases)
	// A user-defined synonym for a distinctive summary term can stand alone.
	if score < minRelevanceScore && len(matchedAliases) > 0 {
		score = minRelevanceScore
	}
	bridgeScore, bridgedIDs := scoreSupersededBridge(replaced, q.Tokens, activeMatched, bodyDF, activeCount)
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

// Only the summary supplies extra alias evidence, never paths or rationale.
func scoreSummaryAliases(td tokenizedDecision, aliasTokens map[string]string, bodyDF map[string]int, activeCount int, matches map[string]struct{}) int {
	score := 0
	for aliasTerm, origin := range aliasTokens {
		_, hit := td.summary[aliasTerm]
		if hit && !isUbiquitousTerm(aliasTerm, bodyDF, activeCount) {
			score++
			matches[origin+"->"+aliasTerm] = struct{}{}
		}
	}
	return score
}

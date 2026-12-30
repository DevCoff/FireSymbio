// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"regexp"
	"sort"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/security"
)

var (
	tokenSplitRe = regexp.MustCompile(`[^a-z0-9]+`)
	aliasCleanRe = regexp.MustCompile(`[^a-z0-9-]+`)
)

var stopWords = map[string]struct{}{
	"de": {}, "da": {}, "do": {}, "das": {}, "dos": {}, "para": {}, "com": {},
	"sem": {}, "por": {}, "que": {}, "uma": {}, "uns": {}, "umas": {}, "nos": {},
	"nas": {}, "ao": {}, "aos": {}, "em": {}, "na": {}, "no": {}, "ou": {},
	"os": {}, "as": {}, "um": {}, "se": {}, "so": {}, "mais": {}, "cada": {},
	"pelo": {}, "pela": {}, "the": {}, "and": {}, "for": {}, "with": {},
	"from": {}, "that": {}, "this": {}, "only": {}, "not": {}, "into": {},
	"about": {}, "each": {}, "are": {}, "was": {}, "were": {},
	"validar": {}, "corrigir": {}, "ajustar": {}, "revisar": {}, "manter": {},
	"evitar": {}, "atualizar": {}, "alterar": {}, "criar": {}, "usar": {},
	"verificar": {}, "configurar": {}, "fix": {}, "adjust": {}, "update": {},
	"check": {}, "review": {}, "keep": {}, "use": {}, "add": {},
	"validate": {}, "configure": {}, "change": {}, "regra": {}, "regras": {},
	"rule": {}, "rules": {},
}

// StemToken normalizes simple Portuguese and English plural suffixes deterministically.
func StemToken(token string) string {
	if len(token) > 5 && strings.HasSuffix(token, "oes") {
		return token[:len(token)-3] + "ao"
	}
	if len(token) > 4 && strings.HasSuffix(token, "ens") {
		return token[:len(token)-2] + "m"
	}
	if len(token) > 3 && strings.HasSuffix(token, "s") && !strings.HasSuffix(token, "ss") {
		return token[:len(token)-1]
	}
	return token
}

// Tokenize folds text, removes stopwords and returns normalized tokens.
func Tokenize(text string) map[string]struct{} {
	folded := security.FoldText(text)
	parts := tokenSplitRe.Split(folded, -1)
	tokens := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		if len(part) < 2 {
			continue
		}
		if _, skip := stopWords[part]; skip {
			continue
		}
		tokens[StemToken(part)] = struct{}{}
	}
	return tokens
}

func cleanAliasKey(raw string) string {
	cleaned := aliasCleanRe.ReplaceAllString(security.FoldText(raw), "")
	if len(cleaned) < 2 {
		return ""
	}
	return StemToken(cleaned)
}

// BuildAliasLookup builds a 1-hop symmetric lookup from project-local aliases only.
func BuildAliasLookup(aliasMap map[string][]string) map[string]map[string]struct{} {
	lookup := map[string]map[string]struct{}{}
	for key, list := range aliasMap {
		group := make([]string, 0, len(list)+1)
		if k := cleanAliasKey(key); k != "" {
			group = append(group, k)
		}
		for _, item := range list {
			if c := cleanAliasKey(item); c != "" {
				group = append(group, c)
			}
		}
		for _, item := range group {
			if _, ok := lookup[item]; !ok {
				lookup[item] = map[string]struct{}{}
			}
			for _, peer := range group {
				if peer != item {
					lookup[item][peer] = struct{}{}
				}
			}
		}
	}
	return lookup
}

// ExpandWithAliases returns deterministic alias-expanded tokens mapped to their source task token.
func ExpandWithAliases(taskTokens map[string]struct{}, aliasMap map[string][]string) map[string]string {
	expanded := map[string]string{}
	lookup := BuildAliasLookup(aliasMap)
	sortedTokens := make([]string, 0, len(taskTokens))
	for token := range taskTokens {
		sortedTokens = append(sortedTokens, token)
	}
	sort.Strings(sortedTokens)
	for _, token := range sortedTokens {
		peers := lookup[token]
		if len(peers) == 0 {
			continue
		}
		sortedPeers := make([]string, 0, len(peers))
		for peer := range peers {
			sortedPeers = append(sortedPeers, peer)
		}
		sort.Strings(sortedPeers)
		for _, peer := range sortedPeers {
			if _, direct := taskTokens[peer]; direct {
				continue
			}
			if _, exists := expanded[peer]; !exists {
				expanded[peer] = token
			}
		}
	}
	return expanded
}

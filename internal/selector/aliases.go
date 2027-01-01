// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"maps"
	"path"
	"strings"
	"unicode"

	"github.com/DevCoff/FireSymbio/internal/security"
)

var stopWords = map[string]struct{}{
	// Portuguese function words
	"de": {}, "da": {}, "do": {}, "das": {}, "dos": {}, "para": {}, "com": {},
	"sem": {}, "por": {}, "que": {}, "uma": {}, "uns": {}, "umas": {}, "nos": {},
	"nas": {}, "ao": {}, "aos": {}, "em": {}, "na": {}, "no": {}, "ou": {},
	"os": {}, "as": {}, "um": {}, "se": {}, "so": {}, "mais": {}, "cada": {},
	"pelo": {}, "pela": {}, "antes": {}, "depois": {}, "entre": {}, "sobre": {},
	"como": {}, "quando": {}, "onde": {}, "porque": {}, "ainda": {}, "apenas": {},
	// English function words
	"the": {}, "and": {}, "for": {}, "with": {}, "from": {}, "that": {}, "this": {},
	"only": {}, "not": {}, "into": {}, "about": {}, "each": {}, "are": {}, "was": {},
	"were": {}, "to": {}, "in": {}, "on": {}, "of": {}, "at": {}, "by": {}, "or": {},
	"is": {}, "be": {}, "it": {}, "an": {}, "all": {}, "if": {}, "up": {}, "we": {},
	"my": {}, "its": {}, "our": {}, "can": {}, "may": {}, "any": {}, "via": {},
	"per": {}, "but": {}, "has": {}, "had": {}, "have": {}, "than": {}, "then": {},
	"they": {}, "them": {}, "their": {}, "there": {}, "when": {}, "where": {},
	"which": {}, "while": {}, "will": {}, "your": {}, "should": {}, "must": {},
	"need": {}, "needs": {}, "without": {}, "after": {}, "before": {}, "under": {},
	"over": {}, "during": {}, "between": {}, "using": {}, "used": {}, "does": {},
	"dont": {}, "also": {},
	// Spanish function words
	"el": {}, "la": {}, "los": {}, "las": {}, "del": {}, "al": {}, "en": {}, "con": {},
	"sin": {}, "uno": {}, "unos": {}, "pero": {}, "son": {}, "ser": {}, "esta": {},
	"este": {}, "esto": {}, "sus": {}, "hay": {}, "mas": {}, "solo": {}, "tras": {},
	// Generic task verbs (PT/EN/ES)
	"validar": {}, "corrigir": {}, "ajustar": {}, "revisar": {}, "manter": {},
	"evitar": {}, "atualizar": {}, "alterar": {}, "criar": {}, "usar": {},
	"verificar": {}, "configurar": {}, "garantir": {}, "aplicar": {}, "definir": {},
	"fix": {}, "adjust": {}, "update": {}, "check": {}, "review": {}, "keep": {},
	"use": {}, "add": {}, "validate": {}, "configure": {}, "change": {}, "ensure": {},
	"make": {}, "handle": {}, "avoid": {}, "regra": {}, "regras": {}, "rule": {}, "rules": {},
}

// StemToken normalizes conservative Portuguese and English plural suffixes.
func StemToken(token string) string {
	n := len([]rune(token))
	if n > 5 && strings.HasSuffix(token, "oes") {
		return token[:len(token)-3] + "ao"
	}
	if n > 4 && strings.HasSuffix(token, "ens") {
		return token[:len(token)-2] + "m"
	}
	if n > 5 && strings.HasSuffix(token, "statuses") {
		return "status"
	}
	if n > 5 && strings.HasSuffix(token, "ses") && !strings.HasSuffix(token, "uses") {
		return token[:len(token)-2]
	}
	if n > 3 && strings.HasSuffix(token, "s") &&
		!strings.HasSuffix(token, "ss") && !strings.HasSuffix(token, "us") && !strings.HasSuffix(token, "is") {
		return token[:len(token)-1]
	}
	return token
}

// QuerySignals holds raw terms, uppercase technical acronyms/symbols, and sole-term fallback
// so explicit technical tags (e.g. LOS, IT, C, R) survive stopword filtering without causing noise.
type QuerySignals struct {
	Tokens     map[string]struct{}
	RawTerms   map[string]struct{}
	UpperTerms map[string]struct{}
	SoleTerm   string
}

var taskVerbs = map[string]struct{}{
	"validar": {}, "corrigir": {}, "ajustar": {}, "revisar": {}, "manter": {},
	"evitar": {}, "atualizar": {}, "alterar": {}, "criar": {}, "usar": {},
	"verificar": {}, "configurar": {}, "garantir": {}, "aplicar": {}, "definir": {},
	"fix": {}, "adjust": {}, "update": {}, "check": {}, "review": {}, "keep": {},
	"use": {}, "add": {}, "validate": {}, "configure": {}, "change": {}, "ensure": {},
	"make": {}, "handle": {}, "avoid": {}, "regra": {}, "regras": {}, "rule": {}, "rules": {},
}

func isAllUpperLetters(word string) bool {
	hasLetter := false
	for _, r := range word {
		if unicode.IsLetter(r) {
			hasLetter = true
			if !unicode.IsUpper(r) {
				return false
			}
		}
	}
	return hasLetter
}

// ExtractQuerySignals extracts filtered tokens plus raw/uppercase signals for explicit tag matching.
func ExtractQuerySignals(rawTask string) QuerySignals {
	parts := strings.FieldsFunc(rawTask, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	rawTerms := make(map[string]struct{}, len(parts))
	upperTerms := map[string]struct{}{}
	nonVerb := []string{}
	for _, p := range parts {
		f := security.FoldText(p)
		if f == "" {
			continue
		}
		rawTerms[f] = struct{}{}
		if isAllUpperLetters(p) {
			upperTerms[f] = struct{}{}
		}
		if _, isVerb := taskVerbs[f]; !isVerb {
			nonVerb = append(nonVerb, f)
		}
	}
	sole := ""
	if len(nonVerb) == 1 {
		sole = nonVerb[0]
	}
	return QuerySignals{
		Tokens:     Tokenize(rawTask),
		RawTerms:   rawTerms,
		UpperTerms: upperTerms,
		SoleTerm:   sole,
	}
}

// Tokenize folds text using Unicode letters/numbers (supports non-Latin scripts) and removes stopwords.
func Tokenize(text string) map[string]struct{} {
	folded := security.FoldText(text)
	parts := strings.FieldsFunc(folded, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	tokens := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		if len([]rune(part)) < 2 {
			continue
		}
		if _, skip := stopWords[part]; skip {
			continue
		}
		st := StemToken(part)
		if _, skip := stopWords[st]; skip {
			continue
		}
		tokens[st] = struct{}{}
	}
	return tokens
}

// RefBasenames extracts filename stems from relative references (excluding parent directory noise).
func RefBasenames(refs []string) string {
	bases := make([]string, 0, len(refs))
	for _, ref := range refs {
		base := path.Base(strings.ReplaceAll(ref, `\`, "/"))
		ext := path.Ext(base)
		bases = append(bases, strings.TrimSuffix(base, ext))
	}
	return strings.Join(bases, " ")
}

func aliasPhrase(raw string) string {
	parts := security.AliasWords(raw)
	for i, word := range parts {
		parts[i] = StemToken(word)
	}
	return strings.Join(parts, " ")
}

func cleanAliasKey(raw string) string {
	key := aliasPhrase(raw)
	if len([]rune(key)) < 2 {
		return ""
	}
	return key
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
	return expandLookup(taskTokens, BuildAliasLookup(aliasMap))
}

// Only registered phrases found contiguously in the original task may trigger
// expansion. Never re-expand generated peers or add connectors to normal scoring.
func taskAliases(task string, tokens map[string]struct{}, aliases map[string][]string) map[string]string {
	if len(aliases) == 0 {
		return nil
	}
	lookup := BuildAliasLookup(aliases)
	matches := maps.Clone(tokens)
	words := " " + aliasPhrase(task) + " "
	for key := range lookup {
		if strings.Contains(key, " ") && strings.Contains(words, " "+key+" ") {
			matches[key] = struct{}{}
		}
	}
	return expandLookup(matches, lookup)
}

func expandLookup(matches map[string]struct{}, lookup map[string]map[string]struct{}) map[string]string {
	expanded := map[string]string{}
	for source := range matches {
		for target := range lookup[source] {
			if _, direct := matches[target]; direct {
				continue
			}
			if prev, found := expanded[target]; !found || source < prev {
				expanded[target] = source
			}
		}
	}
	return expanded
}

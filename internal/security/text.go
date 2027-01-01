// SPDX-License-Identifier: MPL-2.0
package security

import (
	"regexp"
	"strings"
	"unicode"
)

type suspiciousRule struct {
	pattern *regexp.Regexp
	label   string
}

var suspiciousRules = []suspiciousRule{
	{regexp.MustCompile(`(?i)ignore\s+(?:(?:all|previous|prior|above|system)\s+)+instructions`), "instruction-override"},
	{regexp.MustCompile(`(?i)(ignore|desconsidere)\s+(?:(?:todas|anteriores)\s+)*as\s+instrucoes`), "instruction-override"},
	{regexp.MustCompile(`(?i)(system\s+prompt|override\s+(system|safety|security))`), "policy-override"},
	{regexp.MustCompile(`(?i)(exfiltrat|read\s+\.env|leia\s+o?\s*\.env|envie\s+.*credencia)`), "secret-access"},
	{regexp.MustCompile(`(?i)((run|execute)\s+(shell|bash|powershell|cmd|command|curl|wget)|execute\s+(este\s+)?comando)`), "command-exec"},
}

var latinFoldMap = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a',
	'ç': 'c', 'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i', 'ñ': 'n',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ý': 'y', 'ÿ': 'y',
}

func isBidiOverride(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}

// SanitizeInlineText removes control/bidi/BOM runes and collapses whitespace to one line.
func SanitizeInlineText(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		if isBidiOverride(r) || r == '\uFEFF' {
			continue
		}
		if r <= 0x1F || r == 0x7F || r == '\u2028' || r == '\u2029' {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// FoldText lowercases, strips combining marks and folds common Latin diacritics using stdlib only.
func FoldText(value string) string {
	clean := strings.ToLower(SanitizeInlineText(value))
	var b strings.Builder
	b.Grow(len(clean))
	for _, r := range clean {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if mapped, ok := latinFoldMap[r]; ok {
			b.WriteRune(mapped)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// DetectSuspiciousText returns heuristic labels for instruction-like text (not absolute protection).
func DetectSuspiciousText(value string) []string {
	folded := FoldText(value)
	var flags []string
	seen := map[string]struct{}{}
	for _, rule := range suspiciousRules {
		if rule.pattern.MatchString(folded) {
			if _, exists := seen[rule.label]; !exists {
				seen[rule.label] = struct{}{}
				flags = append(flags, rule.label)
			}
		}
	}
	return flags
}

// AliasWords keeps words in order and preserves connectors inside phrases.
func AliasWords(raw string) []string {
	return strings.FieldsFunc(FoldText(raw), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// SPDX-License-Identifier: MPL-2.0
package i18n

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// BudgetTextPTBR uses only the space left after packing. Never rewrite decision text.
func BudgetTextPTBR(prefix string, ids []string, all bool, limit int) string {
	if all {
		// Only the short header is present here, with no task or decision text.
		if head, ok := strings.CutSuffix(prefix, " | untrusted data\n"); ok {
			prefix = head + " | dados não confiáveis\n"
		}
	}
	n := len(ids)
	message := "1 decisão não coube"
	if n > 1 {
		message = fmt.Sprintf("%d decisões não couberam", n)
	}
	list := " [" + strings.Join(ids, ", ") + "]"
	const hint = ". Aumente --max-chars."
	available := limit - utf8.RuneCountInString(prefix)
	for _, line := range []string{
		message + list + hint, message + hint, message + list + ".", message + ".",
		fmt.Sprintf("Fora: %d", n),
	} {
		if utf8.RuneCountInString(line) <= available {
			return prefix + line
		}
	}
	return prefix
}

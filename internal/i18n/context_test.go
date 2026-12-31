// SPDX-License-Identifier: MPL-2.0
package i18n

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNoMatchPTBRPreservesHintAtAllLimits(t *testing.T) {
	id, task := strings.Repeat("a", 64), strings.Repeat("ação 🌱 ", 10)
	for _, tc := range []struct {
		mode   string
		active int
	}{{"", 0}, {"", 12}, {"tag", 12}} {
		for n := 120; n <= 500; n++ {
			got := NoMatchPTBR(id, task, tc.mode, tc.active, 3, n)
			if !utf8.ValidString(got) || utf8.RuneCountInString(got) > n ||
				!strings.Contains(got, noMatchHint(tc.active, tc.mode)) {
				t.Fatalf("limit=%d got %q", n, got)
			}
		}
	}
}

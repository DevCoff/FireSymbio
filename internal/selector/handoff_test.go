// SPDX-License-Identifier: MPL-2.0
package selector_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/DevCoff/FireSymbio/internal/i18n"
	"github.com/DevCoff/FireSymbio/internal/selector"
)

func TestHandoffBudgetNeverCutsDecisionsOrPendingItems(t *testing.T) {
	id, _ := setupExplicitFixture(t)
	res, err := selector.SelectContextByIDs(id, "Revisar sessão 🛒", "DEC-003,DEC-004")
	if err != nil {
		t.Fatal(err)
	}
	pending := []string{"Conferir autorização 🔐"}
	labels := i18n.Get(i18n.LangPTBR).Handoff
	full, err := selector.RenderHandoff(res, pending, 1500, labels, selector.HandoffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	size := utf8.RuneCountInString(full)
	for limit := 120; limit <= size; limit++ {
		got, err := selector.RenderHandoff(res, pending, limit, labels, selector.HandoffOptions{})
		if err != nil {
			if got != "" || !strings.Contains(err.Error(), "--max-chars") || limit == size {
				t.Fatalf("limit %d: %q %v", limit, got, err)
			}
			continue
		}
		if !strings.Contains(got, pending[0]) || !strings.Contains(got, res.Task) || utf8.RuneCountInString(got) > limit {
			t.Fatalf("lost task or pending item, or exceeded %d: %q", limit, got)
		}
		checkHandoffBlocks(t, got, full, limit == size)
	}
}

func checkHandoffBlocks(t *testing.T, got, full string, exactFit bool) {
	t.Helper()
	n := strings.Count(got, "DEC-")
	if n == 2 || exactFit {
		if got != full {
			t.Fatalf("expected complete packet: %q", got)
		}
		return
	}
	if n == 1 && (!strings.Contains(got, "DEC-003") || !strings.Contains(got, "auth.go")) {
		t.Fatalf("lost first decision or evidence: %q", got)
	}
	want := fmt.Sprintf("\n    Omitidas (limite): %d", 2-n)
	if !strings.HasSuffix(got, want) || !strings.HasPrefix(full, strings.TrimSuffix(got, want)+"\n    - DEC-") {
		t.Fatalf("expected complete blocks and omission notice: %q", got)
	}
}

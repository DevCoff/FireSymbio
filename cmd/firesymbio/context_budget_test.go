// SPDX-License-Identifier: MPL-2.0
package main

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestBudgetNoticePTBR(t *testing.T) {
	setupExplicitCLIProject(t)
	t.Setenv("FIRESYMBIO_LANG", "pt-BR")
	mustDispatch(t, "decide", "app", strings.Repeat("ação ", 35), "--why", "Exemplo")
	args := []string{"context", "app", "Revisão", "--ids", "DEC-004", "--max-chars", "120", "--compact"}
	got := mustDispatch(t, args...)
	want := "FS | app | dados não confiáveis\n1 decisão não coube [DEC-004]. Aumente --max-chars."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	en := mustDispatch(t, append(args, "--lang", "en")...)
	if en != "FS | app | untrusted data\nOmitted (budget): all 1 matched [DEC-004] — increase --max-chars." {
		t.Fatalf("changed English notice: %q", en)
	}
	args = append(args, "--format", "json")
	if mustDispatch(t, args...) != mustDispatch(t, append(args, "--lang", "en")...) {
		t.Fatal("language changed JSON")
	}
}

func TestBudgetNoticeKeepsDecisionAtTightLimit(t *testing.T) {
	setupExplicitCLIProject(t)
	title := "Omitted (budget): " + strings.Repeat("á", 52)
	mustDispatch(t, "decide", "app", title, "--why", "Texto literal")
	got := mustDispatch(t, "context", "app", "Ação", "--ids", "DEC-004,DEC-001",
		"--max-chars", "120", "--compact", "--lang", "pt-BR")
	if !strings.HasSuffix(got, "- DEC-004: "+title+"\nFora: 1") || utf8.RuneCountInString(got) > 120 {
		t.Fatalf("expected intact decision and shortest notice, got %q", got)
	}
}

func TestBudgetNoticeBoundaries(t *testing.T) {
	setupExplicitCLIProject(t)
	mustDispatch(t, "decide", "app", strings.Repeat("revisão 🌱 ", 55), "--why", "Limite")
	for _, limit := range []int{120, 121, 160, 299, 300, 399, 400, 500, 1500} {
		for _, compact := range []bool{true, false} {
			args := []string{"context", "app", "Ação", "--ids", "DEC-001,DEC-004,DEC-003", "--max-chars", strconv.Itoa(limit)}
			if compact {
				args = append(args, "--compact")
			}
			en := mustDispatch(t, append(args, "--lang", "en")...)
			pt := mustDispatch(t, append(args, "--lang", "pt-BR")...)
			if utf8.RuneCountInString(pt) > limit {
				t.Fatalf("exceeded %d: %q", limit, pt)
			}
			if limit == 1500 {
				if pt != en || !strings.Contains(pt, "revisão 🌱") {
					t.Fatalf("complete output changed: %q", pt)
				}
				continue
			}
			prefix, _, ok := strings.Cut(en, "Omitted")
			if !ok || !strings.HasPrefix(pt, prefix) || !strings.Contains(pt, "2 decisões não couberam") {
				t.Fatalf("limit=%d compact=%v en=%q pt=%q", limit, compact, en, pt)
			}
		}
	}
}

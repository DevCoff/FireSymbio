// SPDX-License-Identifier: MPL-2.0
package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestQuickStart(t *testing.T) {
	for _, tc := range []struct{ lang, id, rule, why, task string }{
		{"pt-BR", "loja", "No carrinho, descontar só itens confirmados", "Preservar adições posteriores", "Corrigir carrinho"},
		{"en", "shop", "Deduct only confirmed cart items", "Preserve later additions", "Fix cart"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			t.Setenv("FIRESYMBIO_HOME", t.TempDir())
			t.Setenv("FIRESYMBIO_LANG", tc.lang)
			chdirForTest(t, t.TempDir())
			help := mustDispatch(t, "--help")
			for _, line := range []string{
				"firesymbio init " + tc.id + " .",
				fmt.Sprintf("firesymbio decide %q --why %q", tc.rule, tc.why),
				fmt.Sprintf("firesymbio context %q", tc.task),
			} {
				if !strings.Contains(help, line) {
					t.Errorf("missing example: %s", line)
				}
			}
			mustDispatch(t, "init", tc.id, ".")
			mustDispatch(t, "decide", tc.rule, "--why", tc.why)
			got := mustDispatch(t, "context", tc.task)
			if !strings.Contains(got, "DEC-001 [ACTIVE] "+tc.rule) || !strings.Contains(got, tc.why) {
				t.Fatalf("missing decision or rationale: %s", got)
			}
			if entries, err := os.ReadDir("."); err != nil || len(entries) != 0 {
				t.Fatalf("expected empty project, got %v (error %v)", entries, err)
			}
		})
	}
}

func TestOptionalProjectIDHelp(t *testing.T) {
	for _, lang := range []string{"pt-BR", "en"} {
		for _, cmd := range []string{"decide", "alias", "check"} {
			help := mustDispatch(t, cmd, "--help", "--lang", lang)
			if !strings.Contains(help, "firesymbio "+cmd+" [id]") {
				t.Errorf("%s: expected optional project ID in %s help", lang, cmd)
			}
		}
	}
}

// SPDX-License-Identifier: MPL-2.0
package main

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNoMatchGuidancePTBR(t *testing.T) {
	setupExplicitCLIProject(t)
	t.Setenv("FIRESYMBIO_LANG", "pt-BR")
	mustDispatch(t, "init", "empty", t.TempDir())
	for _, tc := range []struct {
		name, project, hint string
		flags               []string
	}{
		{"automatic", "app", "Tente outros termos.", nil},
		{"tag", "app", "com essa tag. Use firesymbio list.", []string{"--tag", "unknown"}},
		{"empty", "empty", "neste projeto. Use firesymbio list --all.", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"context", tc.project, "xilofone 🌱", "--max-chars", "120"}, tc.flags...)
			for _, flags := range [][]string{nil, {"--compact"}} {
				out := mustDispatch(t, append(args, flags...)...)
				if !strings.Contains(out, tc.hint) || strings.Contains(out, "--max-chars") ||
					!strings.Contains(out, "dados não confiáveis") || utf8.RuneCountInString(out) > 120 {
					t.Fatalf("unexpected guidance: %q", out)
				}
			}
			en := mustDispatch(t, append(args, "--lang", "en")...)
			if !strings.Contains(en, "No matching active decisions") {
				t.Fatalf("unexpected English output: %q", en)
			}
			checkNoMatchJSON(t, args)
		})
	}
}

func checkNoMatchJSON(t *testing.T, args []string) {
	t.Helper()
	args = append(args, "--format", "json")
	out := mustDispatch(t, args...)
	if out != mustDispatch(t, append(args, "--lang", "en")...) {
		t.Fatal("language changed JSON")
	}
	var p contextJSONOutput
	if err := json.Unmarshal([]byte(out), &p); err != nil || p.Status != "no_match" ||
		len(p.SelectedIDs)+len(p.OmittedIDs) != 0 {
		t.Fatalf("unexpected no_match JSON: %v %s", err, out)
	}
}

func TestNoMatchCountsAndExplicitErrors(t *testing.T) {
	setupExplicitCLIProject(t)
	mustDispatch(t, "decide", "app", "Use Go", "--why", "Keep it simple", "--replaces", "DEC-001")
	args := []string{"context", "app", "xilofone", "--lang", "pt-BR"}
	out := mustDispatch(t, args...)
	if !strings.Contains(out, "Vigentes: 3. Substituídas: 1.") || !strings.Contains(out, "Tarefa: xilofone") {
		t.Fatalf("missing project or task details: %q", out)
	}
	if _, code, err := dispatch(append(args, "--ids", "DEC-999")); code != 1 || err == nil {
		t.Fatal("an unknown explicit ID must still fail")
	}
}

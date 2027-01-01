// SPDX-License-Identifier: MPL-2.0
package main

import (
	"strings"
	"testing"
)

func TestLocalPhraseAliases(t *testing.T) {
	setupExplicitCLIProject(t)
	mustDispatch(t, "alias", "app", "architecture", "plano de construção,blueprint")
	mustDispatch(t, "alias", "app", "blueprint", "atlas")
	for _, task := range []string{"PLANO DE CONSTRUCAO", "plano-de-construção!", "Blueprint"} {
		out := mustDispatch(t, "context", "app", task)
		if !strings.Contains(out, "DEC-001") || !strings.Contains(out, "->architecture") {
			t.Fatalf("missing phrase evidence for %q: %s", task, out)
		}
	}
	for _, task := range []string{"plano", "construção de plano", "plano de construçãoextra", "atlas", "plano construção"} {
		if out := mustDispatch(t, "handoff", "app", task); strings.Contains(out, "DEC-001") {
			t.Fatalf("unexpected partial or transitive match for %q: %s", task, out)
		}
	}
	for _, opts := range [][]string{{"--no-aliases"}, {"--tag", "security"}, {"--ids", "DEC-003"}} {
		args := append([]string{"handoff", "app", "plano de construção"}, opts...)
		if out := mustDispatch(t, args...); strings.Contains(out, "DEC-001") {
			t.Fatalf("alias leaked into override: %s", out)
		}
	}
}

func TestPhraseTargetsAndSummaryAliases(t *testing.T) {
	setupExplicitCLIProject(t)
	mustDispatch(t, "decide", "app", "Queue records", "--why", "Keep audit trail", "--tags", "data bus")
	mustDispatch(t, "alias", "app", "data bus", "gateway")
	mustDispatch(t, "alias", "app", "strict input", "payload")
	mustDispatch(t, "alias", "app", "folders", "pastas")
	for task, id := range map[string]string{"gateway": "DEC-004", "payload": "DEC-003", "pastas": "DEC-002"} {
		out := mustDispatch(t, "handoff", "app", task)
		if !strings.Contains(out, id) {
			t.Fatalf("expected %s for %q: %s", id, task, out)
		}
	}
	mustDispatch(t, "alias", "app", "default", "padrao")
	if out := mustDispatch(t, "context", "app", "padrao"); strings.Contains(out, "DEC-002") {
		t.Fatal("alias matched only the rationale")
	}
}

func TestCommonSummaryPhraseAloneIsInsufficient(t *testing.T) {
	setupExplicitCLIProject(t)
	mustDispatch(t, "alias", "app", "global policy", "manual")
	for _, topic := range []string{"shoes", "tickets", "loans", "books", "rides"} {
		mustDispatch(t, "decide", "app", "Global policy for "+topic, "--why", "Shared requirement")
	}
	if out := mustDispatch(t, "handoff", "app", "manual"); strings.Contains(out, "DEC-") {
		t.Fatalf("ubiquitous phrase produced unrelated decisions: %s", out)
	}
}

// SPDX-License-Identifier: MPL-2.0
package equivalence

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineHandoffFromRegisteredFolder(t *testing.T) {
	bin := buildGoBinary(t, repoRoot(t))
	base, proj := setupSyntheticProject(t)
	home := filepath.Join(base, "store")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	run := func(args ...string) string {
		t.Helper()
		got := runCLI(bin, nil, home, proj, args...)
		if got.code != 0 || got.stderr != "" {
			t.Fatalf("%v failed: %+v", args, got)
		}
		return got.stdout
	}
	run("init", "shop", proj)
	run("decide", "Keep cart items", "--why", "Preserve changes", "--ref", "src/carrinho.js", "--tags", "cart")
	store := filepath.Join(home, "projects", "shop.json")
	before, err := os.ReadFile(store)
	if err != nil {
		t.Fatal(err)
	}
	out := run("handoff", "Review checkout", "--tag", "cart", "--pending", "Test quantities", "--lang", "en")
	if !strings.Contains(out, "Path exists: \"src/carrinho.js\"") || !strings.Contains(out, "Pending: Test quantities") ||
		strings.Contains(out, "// carrinho") || strings.Contains(out, proj) || strings.Contains(out, "SECRET") {
		t.Fatalf("unexpected packet: %s", out)
	}
	after, err := os.ReadFile(store)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("store changed: %v", err)
	}
}

func TestPortugueseContextAndHandoffSharePhraseSelection(t *testing.T) {
	bin := buildGoBinary(t, repoRoot(t))
	base, proj := setupSyntheticProject(t)
	home := filepath.Join(base, "store")
	run := func(args ...string) string {
		t.Helper()
		got := runCLI(bin, nil, home, proj, append(args, "--lang", "pt-BR")...)
		if got.code != 0 || got.stderr != "" {
			t.Fatalf("%v failed: %+v", args, got)
		}
		return got.stdout
	}
	run("init", "loja", proj)
	rule := "Reservar o estoque " + strings.Repeat("apenas para pagamentos confirmados ", 5)
	run("decide", strings.TrimSpace(rule), "--why", "Evitar duplicidade", "--tags", "estoque")
	run("alias", "estoque", "saldo de produtos")
	const task = "Consultar saldo de produtos"
	disabled := run("context", task, "--no-aliases")
	if !strings.Contains(disabled, "Tente outros termos") || strings.Contains(disabled, "DEC-001") {
		t.Fatalf("expected Portuguese no-match guidance: %s", disabled)
	}
	limited := run("context", task, "--compact", "--max-chars", "120")
	if !strings.Contains(limited, "1 decisão não coube [DEC-001]") {
		t.Fatalf("expected Portuguese budget guidance: %s", limited)
	}
	full := run("handoff", task, "--pending", "Conferir quantidade")
	if !strings.Contains(full, "DEC-001: "+strings.TrimSpace(rule)) ||
		!strings.Contains(full, "Motivo: Evitar duplicidade") || !strings.Contains(full, "Pendência: Conferir quantidade") {
		t.Fatalf("expected the same decision with the full budget: %s", full)
	}
}

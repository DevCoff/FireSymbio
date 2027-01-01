// SPDX-License-Identifier: MPL-2.0
package equivalence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPerCommandHelpAndBilingualLangSupport(t *testing.T) {
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	base, proj := setupSyntheticProject(t)
	home := filepath.Join(base, "store")

	// Main help separates primary and legacy commands in EN and pt-BR.
	enHelp := runCLI(goBin, nil, home, base, "--help")
	if enHelp.code != 0 || !strings.Contains(enHelp.stdout, "Primary commands:") || !strings.Contains(enHelp.stdout, "Legacy v0.2.0 commands") {
		t.Fatalf("unexpected EN main help: %s", enHelp.stdout)
	}
	ptHelp := runCLI(goBin, nil, home, base, "--help", "--lang", "pt-BR")
	if ptHelp.code != 0 || !strings.Contains(ptHelp.stdout, "Comandos principais") || !strings.Contains(ptHelp.stdout, "Comandos legados") {
		t.Fatalf("unexpected PT-BR main help: %s", ptHelp.stdout)
	}

	// Individual command --help works for all primary commands in EN and pt-BR.
	for _, cmd := range []string{"init", "decide", "context", "handoff", "list", "show", "alias", "check"} {
		rEn := runCLI(goBin, nil, home, base, cmd, "--help")
		if rEn.code != 0 || !strings.Contains(rEn.stdout, "Usage: firesymbio "+cmd) {
			t.Fatalf("missing EN help for %s: %s", cmd, rEn.stdout)
		}
		rPt := runCLI(goBin, nil, home, base, cmd, "--help", "--lang", "pt-BR")
		if rPt.code != 0 || !strings.Contains(rPt.stdout, "Uso: firesymbio "+cmd) {
			t.Fatalf("missing PT-BR help for %s (keeping English command name): %s", cmd, rPt.stdout)
		}
	}

	// Invalid --lang rejected cleanly.
	if bad := runCLI(goBin, nil, home, base, "--help", "--lang", "xx"); bad.code != 1 {
		t.Fatalf("expected exit 1 for invalid --lang, got %d", bad.code)
	}

	// Localized pt-BR status messages preserve IDs, paths, decision content and JSON keys.
	initPt := runCLI(goBin, nil, home, base, "init", "loja", proj, "--lang", "pt-BR")
	if initPt.code != 0 || !strings.Contains(initPt.stdout, `Projeto "loja" inicializado`) {
		t.Fatalf("unexpected pt-BR init: %s", initPt.stdout)
	}
	decPt := runCLI(goBin, nil, home, base, "decide", "loja", "Keep cart rule", "--why", "Stable", "--ref", "src/carrinho.js", "--lang", "pt-BR")
	if decPt.code != 0 || !strings.Contains(decPt.stdout, "Decisão DEC-001 registrada") {
		t.Fatalf("unexpected pt-BR decide: %s", decPt.stdout)
	}
	chkPt := runCLI(goBin, nil, home, base, "check", "loja", "--lang", "pt-BR")
	if chkPt.code != 0 || !strings.Contains(chkPt.stdout, "Decisões vigentes: 1") {
		t.Fatalf("unexpected pt-BR check: %s", chkPt.stdout)
	}
	chkJSON := runCLI(goBin, nil, home, base, "check", "loja", "--lang", "pt-BR", "--format", "json")
	if chkJSON.code != 0 || !strings.Contains(chkJSON.stdout, `"activeCount": 1`) {
		t.Fatalf("JSON contract must stay English-keyed under --lang pt-BR: %s", chkJSON.stdout)
	}
}

func TestAuditCorruptMissingFieldsAndUnicodeSeparators(t *testing.T) {
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	base, proj := setupSyntheticProject(t)
	home := filepath.Join(base, "store")

	if r := runCLI(goBin, nil, home, base, "init", "loja", proj); r.code != 0 {
		t.Fatalf("init failed: %s", r.stderr)
	}
	// Unicode line separator (\u2028) and BOM (\uFEFF) must be sanitized to single-line safe text.
	payload := "\uFEFFDescontar itens\u2028confirmados\u2029no carrinho"
	if r := runCLI(goBin, nil, home, base, "decide", "loja", payload, "--why", "Segurança", "--tags", "carrinho", "--ref", "src/carrinho.js"); r.code != 0 {
		t.Fatalf("unicode separator decide failed: %s", r.stderr)
	}
	ctx := runCLI(goBin, nil, home, base, "context", "loja", "Corrigir carrinho", "--compact")
	if ctx.code != 0 || !strings.Contains(ctx.stdout, "Descontar itens confirmados no carrinho") {
		t.Fatalf("expected sanitized single-line text, got:\n%s", ctx.stdout)
	}

	// Externally corrupted decision missing "decision" and "why" must fail validation without altering file.
	storeFile := filepath.Join(home, "projects", "loja.json")
	corrupt := `{"version":2,"id":"loja","rootPath":"` + strings.ReplaceAll(proj, `\`, `\\`) + `","decisions":[{"id":"DEC-001","status":"active","refs":[]}]}`
	if err := os.WriteFile(storeFile, []byte(corrupt), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := runCLI(goBin, nil, home, base, "check", "loja"); r.code != 1 {
		t.Fatalf("expected malformed decision missing text to fail exit 1, got %d", r.code)
	}
	still, _ := os.ReadFile(storeFile)
	if string(still) != corrupt {
		t.Fatalf("corrupted file was modified on validation failure")
	}
}

// SPDX-License-Identifier: MPL-2.0
package equivalence

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func seedThreeDecisionCartProject(t *testing.T, goBin string) (string, string) {
	t.Helper()
	base := t.TempDir()
	proj := filepath.Join(base, "Loja Ação Café")
	home := filepath.Join(base, "store")
	if err := os.MkdirAll(filepath.Join(proj, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"cart.js", "pay.js", "promo.js"} {
		_ = os.WriteFile(filepath.Join(proj, "src", f), []byte("// "+f), 0o600)
	}
	calls := [][]string{
		{"init", "loja", proj},
		{"decide", "loja", "Descontar só itens confirmados 🛒", "--why", "Preservar adições", "--tags", "carrinho", "--ref", "src/cart.js"},
		{"decide", "loja", "Processar confirmação uma vez ✅", "--why", "Idempotência", "--tags", "carrinho", "--ref", "src/pay.js"},
		{"decide", "loja", "Bloquear cupom duplicado 🔥", "--why", "Evitar promoção dupla", "--tags", "carrinho,promoção", "--ref", "src/promo.js"},
	}
	for _, args := range calls {
		if r := runCLI(goBin, nil, home, base, args...); r.code != 0 {
			t.Fatalf("setup %v failed: %s", args, r.stderr)
		}
	}
	return base, home
}

func TestAdaptiveBudgetManualRegression3Of3At300Chars(t *testing.T) {
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	base, home := seedThreeDecisionCartProject(t, goBin)

	// Explicit --compact at 300 chars delivers 3/3 decisions.
	cmp := runCLI(goBin, nil, home, base, "context", "loja", "Corrigir carrinho", "--compact", "--max-chars", "300", "--format", "json")
	if cmp.code != 0 {
		t.Fatalf("compact 300 failed: %s", cmp.stderr)
	}
	// Default (no --compact) at 300 chars now adapts automatically and also delivers 3/3 decisions.
	adapt := runCLI(goBin, nil, home, base, "context", "loja", "Corrigir carrinho", "--max-chars", "300", "--format", "json")
	if adapt.code != 0 {
		t.Fatalf("adaptive 300 failed: %s", adapt.stderr)
	}

	var cmpJSON, adaptJSON struct {
		Compact          bool     `json:"compact"`
		RequestedCompact bool     `json:"requestedCompact"`
		AdaptedCompact   bool     `json:"adaptedCompact"`
		SelectedIDs      []string `json:"selectedIds"`
		OmittedIDs       []string `json:"omittedIds"`
		CharCount        int      `json:"charCount"`
		Output           string   `json:"output"`
	}
	if err := json.Unmarshal([]byte(cmp.stdout), &cmpJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(adapt.stdout), &adaptJSON); err != nil {
		t.Fatal(err)
	}
	if len(cmpJSON.SelectedIDs) != 3 || len(adaptJSON.SelectedIDs) != 3 {
		t.Fatalf("expected 3/3 decisions at 300 chars: compact=%v adaptive=%v", cmpJSON.SelectedIDs, adaptJSON.SelectedIDs)
	}
	if !cmpJSON.Compact || !cmpJSON.RequestedCompact || cmpJSON.AdaptedCompact {
		t.Fatalf("explicit compact JSON mismatch: %+v", cmpJSON)
	}
	if !adaptJSON.Compact || adaptJSON.RequestedCompact || !adaptJSON.AdaptedCompact {
		t.Fatalf("adaptive compact JSON mismatch: %+v", adaptJSON)
	}
	if adaptJSON.CharCount > 300 || utf8.RuneCountInString(adaptJSON.Output) > 300 {
		t.Fatalf("adaptive 300 exceeded budget: %d", adaptJSON.CharCount)
	}

	// At 1500 chars without --compact, detailed format fits all 3 and stays detailed.
	det := runCLI(goBin, nil, home, base, "context", "loja", "Corrigir carrinho", "--max-chars", "1500")
	if det.code != 0 || !strings.Contains(det.stdout, "[ACTIVE]") || !strings.Contains(det.stdout, "Why:") {
		t.Fatalf("expected detailed mode at 1500 chars, got:\n%s", det.stdout)
	}
	// Explicit --compact at 1500 chars stays compact.
	expCmp := runCLI(goBin, nil, home, base, "context", "loja", "Corrigir carrinho", "--compact", "--max-chars", "1500")
	if expCmp.code != 0 || strings.Contains(expCmp.stdout, "Why:") || !strings.Contains(expCmp.stdout, "- DEC-001:") {
		t.Fatalf("expected explicit compact mode at 1500 chars, got:\n%s", expCmp.stdout)
	}
}

func TestAdaptiveBudgetLimitsUnicodeAndNoMidDecisionCuts(t *testing.T) {
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	base, home := seedThreeDecisionCartProject(t, goBin)

	fullTexts := map[string]string{
		"DEC-001": "Descontar só itens confirmados 🛒",
		"DEC-002": "Processar confirmação uma vez ✅",
		"DEC-003": "Bloquear cupom duplicado 🔥",
	}

	limits := []int{120, 200, 300, 500, 1000, 2000}
	for _, limit := range limits {
		res := runCLI(goBin, nil, home, base, "context", "loja", "Corrigir promoção do carrinho 🛒", "--max-chars", strconv.Itoa(limit), "--format", "json")
		if res.code != 0 {
			t.Fatalf("limit %d failed: %s", limit, res.stderr)
		}
		var payload struct {
			SelectedIDs []string `json:"selectedIds"`
			OmittedIDs  []string `json:"omittedIds"`
			CharCount   int      `json:"charCount"`
			Output      string   `json:"output"`
		}
		if err := json.Unmarshal([]byte(res.stdout), &payload); err != nil {
			t.Fatalf("invalid json at limit %d: %v", limit, err)
		}
		if !utf8.ValidString(payload.Output) {
			t.Fatalf("invalid UTF-8 output at limit %d", limit)
		}
		if utf8.RuneCountInString(payload.Output) > limit || payload.CharCount > limit {
			t.Fatalf("limit %d exceeded: runes=%d charCount=%d", limit, utf8.RuneCountInString(payload.Output), payload.CharCount)
		}
		if !strings.Contains(strings.ToLower(payload.Output), "untrusted") {
			t.Fatalf("security notice missing at limit %d: %s", limit, payload.Output)
		}
		for _, id := range payload.SelectedIDs {
			if !strings.Contains(payload.Output, fullTexts[id]) {
				t.Fatalf("decision %s appears truncated at limit %d:\n%s", id, limit, payload.Output)
			}
		}
		if len(payload.OmittedIDs) > 0 && !strings.Contains(payload.Output, "Omitted") {
			t.Fatalf("omission notice missing at limit %d:\n%s", limit, payload.Output)
		}
	}
}

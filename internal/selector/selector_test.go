// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/DevCoff/FireSymbio/internal/storage"
)

func TestAliasExpansionDeterministicOver100Runs(t *testing.T) {
	aliases := map[string][]string{"widget": {"gadget", "thing"}}
	taskTokens := Tokenize("gadget thing")
	first := ExpandWithAliases(taskTokens, aliases)
	for i := 0; i < 100; i++ {
		got := ExpandWithAliases(taskTokens, aliases)
		if got["widget"] != first["widget"] || got["widget"] != "gadget" {
			t.Fatalf("non-deterministic alias origin on run %d: got=%q want=gadget", i, got["widget"])
		}
	}
}

func TestStrictMaxCharsAcrossAllLimitsLongIDAndUnicode(t *testing.T) {
	longID := strings.Repeat("a", 64)
	longTask := "Corrigir confirmação do carrinho 🛒 com múltiplos itens e regras extensas de validação em produção sem cortar nenhuma decisão importante do sistema"
	cands := []Candidate{
		{
			Decision: storage.Decision{
				ID: "DEC-001", Decision: "Descontar só itens confirmados no carrinho 🛒 com idempotência garantida ✅",
				Why: "Evitar cobrança duplicada em reenvio de rede móvel instável", Refs: []string{"src/cart.js"}, Status: "active",
			},
			Score: 10, MatchedTags: []string{"carrinho"},
		},
		{
			Decision: storage.Decision{
				ID: "DEC-002", Decision: "Manter latência ≤ 50μs 🔒 sem alocação dinâmica no caminho crítico 🔥",
				Why: "Preservar previsibilidade em microcontrolador", Refs: []string{"src/boot.rs"}, Status: "active",
			},
			Score: 8, MatchedTags: []string{"carrinho"},
		},
	}
	res := SelectionResult{ID: longID, Task: longTask, ActiveCount: 2, Candidates: cands}
	limits := []int{120, 150, 200, 260, 300, 500, 1000, 2000}
	for _, limit := range limits {
		for _, explicitCompact := range []bool{false, true} {
			out := RenderContextResult(res, limit, explicitCompact)
			runes := utf8.RuneCountInString(out.Text)
			if !utf8.ValidString(out.Text) {
				t.Fatalf("invalid UTF-8 at limit=%d compact=%v", limit, explicitCompact)
			}
			if runes > limit {
				t.Fatalf("budget exceeded at limit=%d compact=%v: got %d runes:\n%s", limit, explicitCompact, runes, out.Text)
			}
			if !strings.Contains(strings.ToLower(out.Text), "untrusted") {
				t.Fatalf("missing security notice at limit=%d:\n%s", limit, out.Text)
			}
		}
	}
}

func TestMultilingualStopwordsCyrillicAndReplacesBridge(t *testing.T) {
	base := t.TempDir()
	proj := filepath.Join(base, "proj")
	home := filepath.Join(base, "store")
	_ = os.MkdirAll(filepath.Join(proj, "k8s"), 0o755)
	_ = os.WriteFile(filepath.Join(proj, "k8s", "net.yaml"), []byte("ok"), 0o600)
	t.Setenv("FIRESYMBIO_HOME", home)

	dec2 := "DEC-002"
	dec1 := "DEC-001"
	rec := storage.ProjectRecord{
		Version: 2, ID: "multi", Name: "proj", RootPath: proj,
		CreatedAt: "2026-12-30T00:00:00Z", Signals: []string{}, Guides: []string{},
		Aliases: map[string][]string{"k8s": {"cluster"}},
		Decisions: []storage.Decision{
			{ID: "DEC-001", Decision: "Use Redis for session storage", Why: "Initial", Tags: []string{"session", "redis"}, Refs: []string{"k8s/net.yaml"}, Status: "superseded", SupersededBy: &dec2},
			{ID: "DEC-002", Decision: "Store sessions in PostgreSQL", Why: "Durable", Tags: []string{"session", "postgresql"}, Refs: []string{"k8s/net.yaml"}, Status: "active", Replaces: &dec1},
			{ID: "DEC-003", Decision: "Кэш отключен для оплаты", Why: "Безопасность", Tags: []string{"кэш"}, Refs: []string{"k8s/net.yaml"}, Status: "active"},
		},
	}
	if err := storage.CreateProject("multi", rec); err != nil {
		t.Fatal(err)
	}

	// Non-Latin Cyrillic query matches DEC-003.
	cyr, err := SelectContext("multi", "кэш оплаты", true)
	if err != nil || len(cyr.Candidates) != 1 || cyr.Candidates[0].Decision.ID != "DEC-003" {
		t.Fatalf("expected Cyrillic DEC-003 match, got err=%v cands=%+v", err, cyr.Candidates)
	}
	// English stopword-only query ("to in on all") returns 0 matches.
	sw, err := SelectContext("multi", "to in on all for the", true)
	if err != nil || len(sw.Candidates) != 0 {
		t.Fatalf("expected 0 matches for stopwords-only query, got %+v", sw.Candidates)
	}
	// Obsolete technology query ("Redis") bridges to active replacement DEC-002.
	rep, err := SelectContext("multi", "Redis", true)
	if err != nil || len(rep.Candidates) != 1 || rep.Candidates[0].Decision.ID != "DEC-002" {
		t.Fatalf("expected Redis to bridge to DEC-002, got err=%v cands=%+v", err, rep.Candidates)
	}
	// Alias "cluster->k8s" must NOT pollute decisions solely via "k8s/" directory in refs.
	dirPollute, err := SelectContext("multi", "cluster", true)
	if err != nil || len(dirPollute.Candidates) != 0 {
		t.Fatalf("expected alias not to match k8s/ ref directory, got %+v", dirPollute.Candidates)
	}
}

func TestReplacesChainHistoricalAttributionAndApprovedProductBehavior(t *testing.T) {
	strPtr := func(s string) *string { return &s }
	// 1) Valid multi-hop chain DEC-001 -> DEC-002 -> DEC-003 (active).
	chainRec := storage.ProjectRecord{
		Version: 2, ID: "chain", RootPath: t.TempDir(),
		Decisions: []storage.Decision{
			{ID: "DEC-001", Decision: "Store sessions in Memcached", Why: "V1", Tags: []string{"memcached"}, Refs: []string{}, Status: "superseded", SupersededBy: strPtr("DEC-002")},
			{ID: "DEC-002", Decision: "Store sessions in Redis", Why: "V2", Tags: []string{"redis"}, Refs: []string{}, Status: "superseded", Replaces: strPtr("DEC-001"), SupersededBy: strPtr("DEC-003")},
			{ID: "DEC-003", Decision: "Store sessions in PostgreSQL", Why: "V3 durable", Tags: []string{"postgresql"}, Refs: []string{}, Status: "active", Replaces: strPtr("DEC-002")},
		},
	}
	sel := EvaluateRecord(chainRec, chainRec.RootPath, "memcached", true)
	if len(sel.Candidates) != 1 || sel.Candidates[0].Decision.ID != "DEC-003" {
		t.Fatalf("expected only active replacement DEC-003, got %+v", sel.Candidates)
	}
	rendered := RenderContextResult(sel, 1500, false)
	if !strings.Contains(rendered.Text, "History: matched via superseded decision(s) [DEC-001]") {
		t.Fatalf("expected explicit History attribution in detailed output:\n%s", rendered.Text)
	}
	if strings.Contains(rendered.Text, "Store sessions in Memcached") || strings.Contains(rendered.Text, "Store sessions in Redis") {
		t.Fatalf("obsolete rule text must never be presented as active:\n%s", rendered.Text)
	}

	// 2) Approved product behavior mirroring historical T07 (without altering T07 evidence).
	ecomRec := storage.ProjectRecord{
		Version: 2, ID: "ecom-approved", RootPath: t.TempDir(),
		Decisions: []storage.Decision{
			{ID: "DEC-001", Decision: "Descontar estoque ao adicionar item no carrinho", Why: "Antiga", Tags: []string{"carrinho", "estoque"}, Refs: []string{}, Status: "superseded", SupersededBy: strPtr("DEC-002")},
			{ID: "DEC-002", Decision: "Descontar apenas itens confirmados no carrinho", Why: "Vigente", Tags: []string{"carrinho", "checkout"}, Refs: []string{}, Status: "active", Replaces: strPtr("DEC-001")},
		},
	}
	ecomSel := EvaluateRecord(ecomRec, ecomRec.RootPath, "Alterar regra de estoque inicial", true)
	if len(ecomSel.Candidates) != 1 || ecomSel.Candidates[0].Decision.ID != "DEC-002" {
		t.Fatalf("approved product behavior: expected active DEC-002 via historical estoque term, got %+v", ecomSel.Candidates)
	}
	ecomOut := RenderContextResult(ecomSel, 1500, false)
	if !strings.Contains(ecomOut.Text, "History: matched via superseded decision(s) [DEC-001]") {
		t.Fatalf("expected explicit History line on approved product test:\n%s", ecomOut.Text)
	}
}

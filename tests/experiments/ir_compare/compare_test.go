// SPDX-License-Identifier: MPL-2.0
package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DevCoff/FireSymbio/internal/selector"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

func TestReproducibleABCDComparisonDeterministic(t *testing.T) {
	proto := filepath.Join("..", "..", "..", "docs", "evidence", "independent-protocol.json")
	r1, err := runComparison(proto, true, []int{0, budgetPerTask, 1500})
	if err != nil {
		t.Fatalf("runComparison failed: %v", err)
	}
	r2, err := runComparison(proto, true, []int{0, budgetPerTask, 1500})
	if err != nil {
		t.Fatalf("second runComparison failed: %v", err)
	}
	if len(r1.ProtocolSHA256) != 64 {
		t.Fatalf("expected 64-hex protocolSha256, got %q", r1.ProtocolSHA256)
	}
	if len(r1.Results) != len(r2.Results) || len(r1.Results) == 0 {
		t.Fatalf("unexpected results length: %d vs %d", len(r1.Results), len(r2.Results))
	}
	seenStrategies := map[string]bool{}
	for i := range r1.Results {
		a, b := r1.Results[i], r2.Results[i]
		seenStrategies[a.Strategy] = true
		if a.Strategy != b.Strategy || a.Split != b.Split || a.BudgetMode != b.BudgetMode ||
			a.Exact != b.Exact || a.TP != b.TP || a.FP != b.FP || a.FN != b.FN || a.Omissions != b.Omissions {
			t.Fatalf("non-deterministic A/B/C/D result at %d: %+v vs %+v", i, a, b)
		}
	}
	for _, want := range []string{"A_Frozen436", "B_Frozen01F", "C_BM25_Experimental", "D_CurrentProd"} {
		if !seenStrategies[want] {
			t.Fatalf("missing strategy %q in comparison output", want)
		}
	}
}

func TestFrozenB01FRemainsDistinctFromCurrentDAndPerTaskBudgetWorks(t *testing.T) {
	// Verify B_Frozen01F is genuinely frozen (retains weak ubiquitous-word noise)
	// while D_CurrentProd prunes it.
	rec := storage.ProjectRecord{
		Version: 2, ID: "grid",
		Decisions: []storage.Decision{
			{ID: "DEC-001", Decision: "Buffer telemetry in SQLite WAL for 24h outage", Why: "Durability", Tags: []string{"wal", "outage"}, Refs: []string{}, Status: "active"},
			{ID: "DEC-002", Decision: "Compact telemetry streams after 72h TTL", Why: "Cap", Tags: []string{"ttl"}, Refs: []string{}, Status: "active"},
			{ID: "DEC-003", Decision: "Clamp telemetry frames to 1280-byte MTU", Why: "IPv6", Tags: []string{"mtu"}, Refs: []string{}, Status: "active"},
			{ID: "DEC-004", Decision: "Stream telemetry over mTLS 1.3", Why: "Security", Tags: []string{"mtls"}, Refs: []string{}, Status: "active"},
		},
	}
	bCands := evalStrategyB01F(rec, "Check WAL telemetry outage durability")
	dCands := selector.EvaluateRecord(rec, "", "Check WAL telemetry outage durability", true).Candidates
	if len(bCands) <= len(dCands) || len(dCands) != 1 || dCands[0].Decision.ID != "DEC-001" {
		t.Fatalf("expected frozen B_01F (%d cands) to differ from pruned D_CurrentProd (%d cands)", len(bCands), len(dCands))
	}

	// Verify per-task maxChars is honored in runComparison.
	tmp := filepath.Join(t.TempDir(), "per-task.json")
	payload := `{"protocolVersion":"1.0.0","domains":{"d":{"id":"d","decisions":[{"summary":"Keep WAL buffer enabled for outage resilience","why":"Durability","tags":"wal","ref":"a.go"},{"summary":"Enforce WAL checksums on every checkpoint flush","why":"Integrity","tags":"wal","ref":"b.go"}]}},"tasks":[{"id":"T1","split":"public","domain":"d","category":"budget","prompt":"Check WAL","maxChars":120,"expected":["DEC-001","DEC-002"]}]}`
	if err := os.WriteFile(tmp, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, err := runComparison(tmp, false, []int{0, budgetPerTask})
	if err != nil {
		t.Fatal(err)
	}
	var lexOmit, ptOmit int
	for _, r := range rep.Results {
		if r.Strategy == "D_CurrentProd" && r.BudgetMode == "lexical" {
			lexOmit = r.Omissions
		}
		if r.Strategy == "D_CurrentProd" && r.BudgetMode == "per_task" {
			ptOmit = r.Omissions
		}
	}
	if lexOmit != 0 || ptOmit != 1 {
		t.Fatalf("expected lexical omissions=0 and per_task(120) omissions=1, got lex=%d pt=%d", lexOmit, ptOmit)
	}
}

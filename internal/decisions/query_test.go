// SPDX-License-Identifier: MPL-2.0
package decisions

import (
	"os"
	"path/filepath"
	"testing"
)

func seedQueryProject(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	proj := filepath.Join(base, "app")
	home := filepath.Join(base, "store")
	if err := os.MkdirAll(filepath.Join(proj, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"auth.go", "db.go"} {
		_ = os.WriteFile(filepath.Join(proj, "src", f), []byte("// "+f), 0o600)
	}
	t.Setenv("FIRESYMBIO_HOME", home)
	if _, err := InitProject("demo", proj); err != nil {
		t.Fatal(err)
	}
	if _, err := AddDecision("demo", "Use session cookies", AddOptions{Why: "V1", Tags: "security,auth", Refs: []string{"src/auth.go"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := AddDecision("demo", "Use signed JWT tokens", AddOptions{Why: "V2 stateless", Tags: "security,jwt", Refs: []string{"src/auth.go"}, Replaces: "DEC-001"}); err != nil {
		t.Fatal(err)
	}
	if _, err := AddDecision("demo", "Enforce mTLS with short-lived JWT", AddOptions{Why: "V3 hardened", Tags: "security,mtls", Refs: []string{"src/auth.go"}, Replaces: "DEC-002"}); err != nil {
		t.Fatal(err)
	}
	if _, err := AddDecision("demo", "Use parameterized SQL queries", AddOptions{Why: "Prevent injection", Tags: "database,segurança", Refs: []string{"src/db.go"}}); err != nil {
		t.Fatal(err)
	}
	return proj
}

func TestListDecisionsFiltersAndDeterministicOrder(t *testing.T) {
	seedQueryProject(t)

	active, err := ListDecisions("demo", ListOptions{Filter: "active"})
	if err != nil || active.MatchedCount != 2 || active.Decisions[0].ID != "DEC-003" || active.Decisions[1].ID != "DEC-004" {
		t.Fatalf("active list mismatch: err=%v rep=%+v", err, active)
	}
	all, err := ListDecisions("demo", ListOptions{Filter: "all"})
	if err != nil || all.MatchedCount != 4 || all.ActiveCount != 2 || all.SupersededCount != 2 {
		t.Fatalf("all list mismatch: err=%v rep=%+v", err, all)
	}
	sup, err := ListDecisions("demo", ListOptions{Filter: "superseded"})
	if err != nil || sup.MatchedCount != 2 || sup.Decisions[0].ID != "DEC-001" || sup.Decisions[1].ID != "DEC-002" {
		t.Fatalf("superseded list mismatch: err=%v rep=%+v", err, sup)
	}
	byTag, err := ListDecisions("demo", ListOptions{Filter: "active", Tag: "Seguranca"})
	if err != nil || byTag.MatchedCount != 1 || byTag.Decisions[0].ID != "DEC-004" {
		t.Fatalf("accent-folded tag filter mismatch: err=%v rep=%+v", err, byTag)
	}
}

func TestShowDecisionChainsAndErrors(t *testing.T) {
	seedQueryProject(t)

	rep1, err := ShowDecision("demo", "dec-001")
	if err != nil || rep1.Decision.ID != "DEC-001" || len(rep1.SupersededByChain) != 2 || rep1.SupersededByChain[1] != "DEC-003" {
		t.Fatalf("DEC-001 show mismatch: err=%v rep=%+v", err, rep1)
	}
	rep3, err := ShowDecision("demo", "DEC-003")
	if err != nil || rep3.Decision.ID != "DEC-003" || len(rep3.ReplacesChain) != 2 || rep3.ReplacesChain[0] != "DEC-002" || rep3.ReplacesChain[1] != "DEC-001" {
		t.Fatalf("DEC-003 show mismatch: err=%v rep=%+v", err, rep3)
	}
	if _, err := ShowDecision("demo", "DEC-999"); err == nil {
		t.Fatalf("expected error for missing decision ID")
	}
}

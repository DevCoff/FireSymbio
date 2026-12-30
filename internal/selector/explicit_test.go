// SPDX-License-Identifier: MPL-2.0
package selector_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/DevCoff/FireSymbio/internal/decisions"
	"github.com/DevCoff/FireSymbio/internal/selector"
)

func setupExplicitFixture(t *testing.T) (string, string) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("FIRESYMBIO_HOME", filepath.Join(base, "store"))
	proj := filepath.Join(base, "proj")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "auth.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := decisions.InitProject("demo", proj); err != nil {
		t.Fatal(err)
	}
	// DEC-001 (superseded by DEC-004)
	if _, err := decisions.AddDecision("demo", "Use legacy cookie auth", decisions.AddOptions{
		Why: "Old baseline", Tags: "segurança,auth",
	}); err != nil {
		t.Fatal(err)
	}
	// DEC-002 (active, matches task words automatically but NOT requested in explicit tests)
	if _, err := decisions.AddDecision("demo", "Keep Go stdlib first and small modules", decisions.AddOptions{
		Why: "Maintainability", Tags: "arquitetura,qualidade",
	}); err != nil {
		t.Fatal(err)
	}
	// DEC-003 (active, tag segurança + valid ref)
	if _, err := decisions.AddDecision("demo", "Never write into analyzed project directories", decisions.AddOptions{
		Why: "Read-only privacy guarantee", Tags: "Segurança,privacidade", Refs: []string{"auth.go"},
	}); err != nil {
		t.Fatal(err)
	}
	// DEC-004 (replaces DEC-001, tag segurança)
	if _, err := decisions.AddDecision("demo", "Require short-lived tokens for API sessions", decisions.AddOptions{
		Why: "Replace legacy cookie auth", Tags: "seguranca,auth", Replaces: "DEC-001",
	}); err != nil {
		t.Fatal(err)
	}
	return "demo", proj
}

func TestSelectContextByIDsDeterministicExclusiveAndDedup(t *testing.T) {
	id, _ := setupExplicitFixture(t)

	// Task mentions "Go stdlib maintainability" (matches DEC-002 automatically),
	// but --ids asks only for DEC-004, dec-003, DEC-004.
	res, err := selector.SelectContextByIDs(id, "Refactor Go stdlib maintainability", "DEC-004, dec-003, DEC-004")
	if err != nil {
		t.Fatalf("SelectContextByIDs failed: %v", err)
	}
	if res.SelectionMode != "ids" {
		t.Fatalf("SelectionMode = %q, want ids", res.SelectionMode)
	}
	if len(res.Candidates) != 2 {
		t.Fatalf("expected exclusively 2 candidates, got %d", len(res.Candidates))
	}
	if res.Candidates[0].Decision.ID != "DEC-004" || res.Candidates[1].Decision.ID != "DEC-003" {
		t.Fatalf("unexpected order: %s, %s", res.Candidates[0].Decision.ID, res.Candidates[1].Decision.ID)
	}
	rendered := selector.RenderContextResult(res, 1500, false)
	if !strings.Contains(rendered.Text, "Selection: explicit (id)") {
		t.Fatalf("expected explicit selection reason in detailed output, got:\n%s", rendered.Text)
	}
	if strings.Contains(rendered.Text, "DEC-002") {
		t.Fatalf("automatic match DEC-002 must not leak into explicit selection")
	}
}

func TestSelectContextByIDsValidationAndSupersededErrors(t *testing.T) {
	id, _ := setupExplicitFixture(t)

	cases := []struct {
		name    string
		rawIDs  string
		wantSub string
	}{
		{"empty ids", "   ", "requires at least one"},
		{"invalid format", "DEC-002,bad-id", "Invalid decision ID"},
		{"trailing comma", "DEC-002,", "Invalid decision ID"},
		{"missing id", "DEC-002,DEC-999", "not found"},
		{"superseded id", "DEC-001", "Superseded decision(s)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := selector.SelectContextByIDs(id, "Review task", tc.rawIDs); err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("expected error containing %q, got %v", tc.wantSub, err)
			}
		})
	}
}

func TestSelectContextByTagNormalizedExcludesSupersededAndAuto(t *testing.T) {
	id, _ := setupExplicitFixture(t)

	res, err := selector.SelectContextByTag(id, "Refactor Go stdlib maintainability", "SEGURANÇA")
	if err != nil {
		t.Fatalf("SelectContextByTag failed: %v", err)
	}
	if res.SelectionMode != "tag" {
		t.Fatalf("SelectionMode = %q, want tag", res.SelectionMode)
	}
	if len(res.Candidates) != 2 {
		t.Fatalf("expected 2 active candidates for tag segurança, got %d", len(res.Candidates))
	}
	if res.Candidates[0].Decision.ID != "DEC-003" || res.Candidates[1].Decision.ID != "DEC-004" {
		t.Fatalf("expected deterministic ID order [DEC-003, DEC-004], got [%s, %s]",
			res.Candidates[0].Decision.ID, res.Candidates[1].Decision.ID)
	}

	none, err := selector.SelectContextByTag(id, "Any task", "nonexistent-tag")
	if err != nil {
		t.Fatalf("unexpected error for unknown tag: %v", err)
	}
	rendered := selector.RenderContextResult(none, 600, true)
	if rendered.Status != "no_match" || len(rendered.Selected) != 0 {
		t.Fatalf("expected no_match for unknown tag, got status=%s selected=%d", rendered.Status, len(rendered.Selected))
	}
}

func TestExplicitSelectionRespectsStrictBudgetAndReportsOmissions(t *testing.T) {
	id, _ := setupExplicitFixture(t)

	res, err := selector.SelectContextByIDs(id, "Tight budget audit", "DEC-002,DEC-003,DEC-004")
	if err != nil {
		t.Fatalf("SelectContextByIDs failed: %v", err)
	}
	for _, limit := range []int{120, 180, 260} {
		rendered := selector.RenderContextResult(res, limit, true)
		if got := utf8.RuneCountInString(rendered.Text); got > limit {
			t.Fatalf("limit %d exceeded: got %d chars\n%s", limit, got, rendered.Text)
		}
		if len(rendered.Selected)+len(rendered.Omitted) != 3 {
			t.Fatalf("limit %d: selected(%d)+omitted(%d) != 3", limit, len(rendered.Selected), len(rendered.Omitted))
		}
		if len(rendered.Omitted) > 0 && !strings.Contains(rendered.Text, "Omitted") {
			t.Fatalf("limit %d: expected omission notice in output:\n%s", limit, rendered.Text)
		}
	}
}

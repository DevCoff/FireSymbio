// SPDX-License-Identifier: MPL-2.0
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func setupExplicitCLIProject(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	t.Setenv("FIRESYMBIO_HOME", filepath.Join(base, "store"))
	proj := filepath.Join(base, "app")
	if err := os.MkdirAll(filepath.Join(proj, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustDispatch(t, "init", "app", proj)
	mustDispatch(t, "decide", "app", "Use Go standard library first", "--why", "Keep zero dependencies", "--tags", "go,architecture")
	mustDispatch(t, "decide", "app", "Keep analyzed folders read-only", "--why", "Privacy by default", "--tags", "security,privacy")
	mustDispatch(t, "decide", "app", "Use strict input validation", "--why", "Block path traversal", "--tags", "security")
	return proj
}

func TestCLIContextExplicitIDsAndTagAutoAndExplicitProject(t *testing.T) {
	proj := setupExplicitCLIProject(t)
	chdirForTest(t, filepath.Join(proj, "pkg"))

	// Auto-detected project from subdirectory with --ids + --format json + --compact.
	out := mustDispatch(t, "context", "Security task", "--ids", "DEC-001,DEC-001", "--compact", "--format", "json")
	var payload map[string]any
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	if payload["selectionMode"] != "ids" || payload["status"] != "complete" {
		t.Fatalf("unexpected metadata: %v", payload)
	}
	ids := payload["selectedIds"].([]any)
	if len(ids) != 1 || ids[0] != "DEC-001" {
		t.Fatalf("expected exclusively [DEC-001], got %v", ids)
	}

	// Explicit project ID with --tag and tight --max-chars.
	out2 := mustDispatch(t, "context", "app", "Go refactor", "--tag", "security", "--compact", "--max-chars", "160", "--format", "json")
	var payload2 contextJSONOutput
	if err := json.Unmarshal([]byte(out2), &payload2); err != nil {
		t.Fatalf("invalid json 2: %v", err)
	}
	if payload2.SelectionMode != "tag" {
		t.Fatalf("expected selectionMode=tag, got %q", payload2.SelectionMode)
	}
	if utf8.RuneCountInString(payload2.Output) > 160 {
		t.Fatalf("output exceeded --max-chars 160: %d", utf8.RuneCountInString(payload2.Output))
	}
	if len(payload2.SelectedIDs)+len(payload2.OmittedIDs) != 2 {
		t.Fatalf("expected 2 total security decisions accounted for, got selected=%v omitted=%v", payload2.SelectedIDs, payload2.OmittedIDs)
	}
}

func TestCLIContextRejectsCombinedIDsAndTagAndPreservesAutoJSON(t *testing.T) {
	setupExplicitCLIProject(t)

	if _, code, err := dispatch([]string{"context", "app", "Audit", "--ids", "DEC-001", "--tag", "security"}); err == nil || code != 1 || !strings.Contains(err.Error(), "Cannot combine --ids and --tag") {
		t.Fatalf("expected mutual exclusion error, got code=%d err=%v", code, err)
	}
	if _, code, err := dispatch([]string{"context", "app", "Audit", "--ids", "DEC-999"}); err == nil || code != 1 || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected missing ID error, got code=%d err=%v", code, err)
	}

	// Automatic context JSON must preserve exact existing schema without extra selectionMode key.
	autoOut := mustDispatch(t, "context", "app", "Review security", "--format", "json")
	var raw map[string]any
	if err := json.Unmarshal([]byte(autoOut), &raw); err != nil {
		t.Fatalf("invalid auto json: %v", err)
	}
	if _, exists := raw["selectionMode"]; exists {
		t.Fatalf("automatic context JSON must not add selectionMode key: %s", autoOut)
	}
}

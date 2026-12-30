// SPDX-License-Identifier: MPL-2.0
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func chdirForTest(t *testing.T, dir string) {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
}

func mustDispatch(t *testing.T, args ...string) string {
	t.Helper()
	out, code, err := dispatch(args)
	if err != nil || code != 0 {
		t.Fatalf("dispatch(%v) failed: code=%d err=%v out=%s", args, code, err, out)
	}
	return out
}

func TestAutoDetectionListShowAndBackwardCompatibility(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "store")
	t.Setenv("FIRESYMBIO_HOME", home)

	projA := filepath.Join(base, "Projeto Alfa Café")
	subA := filepath.Join(projA, "pkg", "auth")
	projB := filepath.Join(base, "Projeto Beta")
	for _, d := range []string{subA, filepath.Join(projB, "src")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(projA, "pkg", "auth", "jwt.go"), []byte("package auth\n"), 0o600)
	_ = os.WriteFile(filepath.Join(projB, "src", "api.go"), []byte("package src\n"), 0o600)

	// Backward-compatible explicit-ID setup.
	mustDispatch(t, "init", "alfa", projA)
	mustDispatch(t, "init", "beta", projB)
	mustDispatch(t, "decide", "alfa", "Use HS256 cookies", "--why", "Legacy", "--tags", "security", "--ref", "pkg/auth/jwt.go")
	mustDispatch(t, "decide", "alfa", "Enforce EdDSA JWT validation", "--why", "Hardened auth", "--tags", "security,jwt", "--ref", "pkg/auth/jwt.go", "--replaces", "DEC-001")
	mustDispatch(t, "decide", "beta", "Keep beta API stateless", "--why", "Horizontal scale", "--tags", "api", "--ref", "src/api.go")

	// Auto-detection from nested subdirectory of Projeto Alfa.
	chdirForTest(t, subA)

	ctxOut := mustDispatch(t, "context", "Review JWT security")
	if !strings.Contains(ctxOut, "DEC-002") || strings.Contains(ctxOut, "beta API") {
		t.Fatalf("auto-detected context mismatch:\n%s", ctxOut)
	}
	chkOut := mustDispatch(t, "check")
	if !strings.Contains(chkOut, "FireSymbio check | alfa") {
		t.Fatalf("auto-detected check mismatch:\n%s", chkOut)
	}

	// list active / --all / --superseded / --tag / --format json.
	listAct := mustDispatch(t, "list")
	if !strings.Contains(listAct, "DEC-002") || strings.Contains(listAct, "DEC-001 [SUPERSEDED") {
		t.Fatalf("default list should show active only:\n%s", listAct)
	}
	listAll := mustDispatch(t, "list", "--all")
	if !strings.Contains(listAll, "DEC-001 [SUPERSEDED -> DEC-002]") || !strings.Contains(listAll, "DEC-002 [ACTIVE]") {
		t.Fatalf("list --all mismatch:\n%s", listAll)
	}
	listSup := mustDispatch(t, "list", "--superseded")
	if !strings.Contains(listSup, "DEC-001") || strings.Contains(listSup, "DEC-002 [ACTIVE]") {
		t.Fatalf("list --superseded mismatch:\n%s", listSup)
	}
	listTag := mustDispatch(t, "list", "--tag", "security", "--format", "json")
	var lr struct {
		ID           string `json:"id"`
		MatchedCount int    `json:"matchedCount"`
	}
	if err := json.Unmarshal([]byte(listTag), &lr); err != nil || lr.ID != "alfa" || lr.MatchedCount != 1 {
		t.Fatalf("list --tag --format json mismatch: err=%v raw=%s", err, listTag)
	}

	// show text and JSON (auto-detected & explicit ID).
	showTxt := mustDispatch(t, "show", "DEC-001")
	if !strings.Contains(showTxt, "Superseded by: DEC-002") || !strings.Contains(showTxt, "Why: Legacy") {
		t.Fatalf("show DEC-001 mismatch:\n%s", showTxt)
	}
	showJSON := mustDispatch(t, "show", "DEC-002", "--format", "json")
	var sr struct {
		ID            string   `json:"id"`
		ReplacesChain []string `json:"replacesChain"`
	}
	if err := json.Unmarshal([]byte(showJSON), &sr); err != nil || sr.ID != "alfa" || len(sr.ReplacesChain) != 1 || sr.ReplacesChain[0] != "DEC-001" {
		t.Fatalf("show --format json mismatch: err=%v raw=%s", err, showJSON)
	}

	// Explicit ID still targets beta even while cwd is inside alfa (isolation!).
	betaList := mustDispatch(t, "list", "beta")
	if !strings.Contains(betaList, "Keep beta API stateless") || strings.Contains(betaList, "JWT") {
		t.Fatalf("explicit ID isolation failed:\n%s", betaList)
	}

	// Combining --all and --superseded must fail cleanly.
	if _, code, err := dispatch([]string{"list", "--all", "--superseded"}); err == nil || code != 1 {
		t.Fatalf("expected error when combining --all and --superseded")
	}
}

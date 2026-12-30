// SPDX-License-Identifier: MPL-2.0
package storage

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func makeDirLink(t *testing.T, target, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		if err := exec.Command("cmd", "/C", "mklink", "/J", link, target).Run(); err != nil {
			t.Fatalf("failed to create junction: %v", err)
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}
}

func TestSymlinkedProjectsDirCannotWriteInsideAnalyzedRoot(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	root2 := filepath.Join(base, "root2")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root2, 0o755); err != nil {
		t.Fatal(err)
	}
	realRoot2, err := filepath.EvalSymlinks(root2)
	if err != nil {
		t.Fatal(err)
	}
	makeDirLink(t, realRoot2, filepath.Join(home, "projects"))
	t.Setenv("FIRESYMBIO_HOME", home)

	if err := AssertStoreOutside(realRoot2); err == nil {
		got := canonicalizePath(filepath.Join(home, "projects"))
		t.Fatalf("expected AssertStoreOutside to reject symlinked projects dir (realRoot2=%q canonical=%q)", realRoot2, got)
	}
	rec := ProjectRecord{
		Version: 2, ID: "escape", Name: "root2", RootPath: realRoot2,
		CreatedAt: "2026-12-30T00:00:00Z", Signals: []string{}, Guides: []string{}, Decisions: []Decision{},
	}
	if err := CreateProject("escape", rec); err == nil {
		t.Fatalf("expected CreateProject to refuse writing through symlinked projects dir")
	}
	entries, _ := os.ReadDir(realRoot2)
	if len(entries) != 0 {
		t.Fatalf("analyzed read-only project directory was mutated: %v", entries)
	}
}

func TestValidateProjectRecordRejectsMissingFieldsAndDuplicates(t *testing.T) {
	badMissing := &ProjectRecord{
		Version: 2, ID: "p", RootPath: "/tmp/p",
		Decisions: []Decision{{ID: "DEC-001", Status: "active", Refs: []string{}}},
	}
	if err := ValidateProjectRecord(badMissing); err == nil {
		t.Fatalf("expected missing decision/why to fail validation")
	}
	badDup := &ProjectRecord{
		Version: 2, ID: "p", RootPath: "/tmp/p",
		Decisions: []Decision{
			{ID: "DEC-001", Decision: "A", Why: "W", Status: "active", Refs: []string{}},
			{ID: "dec-001", Decision: "B", Why: "W", Status: "active", Refs: []string{}},
		},
	}
	if err := ValidateProjectRecord(badDup); err == nil {
		t.Fatalf("expected duplicate IDs to fail validation")
	}
}

func TestValidateProjectRecordRejectsReplacementCyclesAndDanglingRefs(t *testing.T) {
	strPtr := func(s string) *string { return &s }
	cases := []struct {
		name string
		decs []Decision
	}{
		{"superseded-missing-target", []Decision{{ID: "DEC-001", Decision: "A", Why: "W", Status: "superseded", Refs: []string{}}}},
		{"self-superseded", []Decision{{ID: "DEC-001", Decision: "A", Why: "W", Status: "superseded", SupersededBy: strPtr("DEC-001"), Refs: []string{}}}},
		{"dangling-supersededBy", []Decision{{ID: "DEC-001", Decision: "A", Why: "W", Status: "superseded", SupersededBy: strPtr("DEC-999"), Refs: []string{}}}},
		{"dangling-replaces", []Decision{{ID: "DEC-002", Decision: "B", Why: "W", Status: "active", Replaces: strPtr("DEC-001"), Refs: []string{}}}},
		{"replaces-still-active", []Decision{
			{ID: "DEC-001", Decision: "A", Why: "W", Status: "active", Refs: []string{}},
			{ID: "DEC-002", Decision: "B", Why: "W", Status: "active", Replaces: strPtr("DEC-001"), Refs: []string{}},
		}},
		{"cycle-supersededBy", []Decision{
			{ID: "DEC-001", Decision: "A", Why: "W", Status: "superseded", SupersededBy: strPtr("DEC-002"), Refs: []string{}},
			{ID: "DEC-002", Decision: "B", Why: "W", Status: "superseded", SupersededBy: strPtr("DEC-001"), Refs: []string{}},
		}},
	}
	for _, tc := range cases {
		rec := &ProjectRecord{Version: 2, ID: "p", RootPath: "/tmp/p", Decisions: tc.decs}
		if err := ValidateProjectRecord(rec); err == nil {
			t.Fatalf("case %s: expected validation error, got nil", tc.name)
		}
	}
	// Valid multi-hop chain DEC-001 -> DEC-002 -> DEC-003 (active) must pass.
	valid := &ProjectRecord{
		Version: 2, ID: "p", RootPath: "/tmp/p",
		Decisions: []Decision{
			{ID: "DEC-001", Decision: "A", Why: "W", Status: "superseded", SupersededBy: strPtr("DEC-002"), Refs: []string{}},
			{ID: "DEC-002", Decision: "B", Why: "W", Status: "superseded", Replaces: strPtr("DEC-001"), SupersededBy: strPtr("DEC-003"), Refs: []string{}},
			{ID: "DEC-003", Decision: "C", Why: "W", Status: "active", Replaces: strPtr("DEC-002"), Refs: []string{}},
		},
	}
	if err := ValidateProjectRecord(valid); err != nil {
		t.Fatalf("expected valid multi-hop chain to pass, got %v", err)
	}
}

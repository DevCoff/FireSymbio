// SPDX-License-Identifier: MPL-2.0
package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/DevCoff/FireSymbio/internal/storage"
)

func seedProject(t *testing.T, id, root string) {
	t.Helper()
	rec := storage.ProjectRecord{
		Version: 2, ID: id, Name: id, RootPath: root,
		CreatedAt: "2026-12-30T00:00:00Z", Signals: []string{}, Guides: []string{}, Decisions: []storage.Decision{},
	}
	if err := storage.CreateProject(id, rec); err != nil {
		t.Fatalf("seed %s failed: %v", id, err)
	}
}

func makeDirLink(t *testing.T, target, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		if err := exec.Command("cmd", "/C", "mklink", "/J", link, target).Run(); err != nil {
			t.Fatalf("mklink /J failed: %v", err)
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
}

func TestDetectProjectFromDirSubdirNestedUnicodeAndLinks(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "store")
	t.Setenv("FIRESYMBIO_HOME", home)

	parent := filepath.Join(base, "Espaço Ação 日本語")
	child := filepath.Join(parent, "apps", "serviço-web")
	deep := filepath.Join(child, "src", "handlers")
	outside := filepath.Join(base, "unregistered")
	for _, d := range []string{deep, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	seedProject(t, "mono", parent)
	seedProject(t, "webapp", child)

	// Exact root and subdirectory pick parent; nested child & its subdir pick most specific child.
	cases := []struct{ dir, want string }{
		{parent, "mono"},
		{filepath.Join(parent, "apps"), "mono"},
		{child, "webapp"},
		{deep, "webapp"},
	}
	for _, tc := range cases {
		got, err := DetectProjectFromDir(tc.dir)
		if err != nil || got != tc.want {
			t.Fatalf("dir %q: want %q, got %q (err=%v)", tc.dir, tc.want, got, err)
		}
	}

	// Symlink / Windows junction pointing to deep subdirectory resolves cleanly to webapp.
	linkDir := filepath.Join(base, "linked-deep")
	makeDirLink(t, deep, linkDir)
	gotLink, err := DetectProjectFromDir(linkDir)
	if err != nil || gotLink != "webapp" {
		t.Fatalf("linked dir: want webapp, got %q (err=%v)", gotLink, err)
	}

	// Unregistered folder fails cleanly without auto-registering.
	if _, err := DetectProjectFromDir(outside); err == nil {
		t.Fatalf("expected error for unregistered folder")
	}
	entries, _ := os.ReadDir(outside)
	if len(entries) != 0 {
		t.Fatalf("unregistered folder was mutated: %v", entries)
	}
}

func TestDetectProjectFromDirRejectsAmbiguousSameRoot(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "store")
	t.Setenv("FIRESYMBIO_HOME", home)

	projDir := filepath.Join(base, "shared")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	seedProject(t, "alpha", projDir)
	seedProject(t, "beta", projDir)

	_, err := DetectProjectFromDir(projDir)
	if err == nil || !strings.Contains(err.Error(), "Ambiguous") || !strings.Contains(err.Error(), "alpha, beta") {
		t.Fatalf("expected ambiguity error listing alpha and beta, got: %v", err)
	}
}

// SPDX-License-Identifier: MPL-2.0
package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func fixtureFile(t *testing.T, root, name string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestProjectSignals(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []string
		want  []string
	}{
		{"index", []string{"public/index.php", "requirements.txt"}, []string{"PHP", "Python"}},
		{"root", []string{"app.PHP"}, []string{"PHP"}},
		{"once", []string{"composer.json", "app.php", "public/index.php"}, []string{"PHP"}},
		{"limited", []string{"lib/other.php", "public/test.php", "index.php.bak"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, f := range tc.files {
				fixtureFile(t, root, f)
			}
			got, err := ScanProject(root)
			if err != nil || !slices.Equal(got.Indicios, tc.want) {
				t.Fatalf("scan = %+v, %v", got, err)
			}
		})
	}
}

func TestRegistrationGuidesAndLegacyScan(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"Readme.md", "agents.MD", "public/index.php", "CLAUDE.md/sub"} {
		fixtureFile(t, root, name)
	}
	got, err := ScanProject(root)
	if err != nil || !slices.Equal(got.Guias, []string{"agents.MD", "Readme.md"}) {
		t.Fatalf("registration = %+v, %v", got, err)
	}
	old, err := ScanRoot(root)
	if err != nil || !slices.Equal(old.Guias, []string{"CLAUDE.md"}) || len(old.Indicios) != 0 {
		t.Fatalf("legacy = %+v, %v", old, err)
	}
	fixtureFile(t, root, "README.md")
	got, err = ScanProject(root)
	if err != nil || len(got.Guias) != 2 {
		t.Fatalf("duplicate guide = %+v, %v", got, err)
	}
	if names, _ := os.ReadDir(root); slices.ContainsFunc(names, func(e os.DirEntry) bool { return e.Name() == "README.md" }) && got.Guias[1] != "README.md" {
		t.Fatalf("expected exact case, got %v", got.Guias)
	}
}

func TestRegistrationIgnoresSymlinks(t *testing.T) {
	for _, link := range []string{"public", "public/index.php", "app.php", "README.md", "composer.json"} {
		t.Run(link, func(t *testing.T) {
			root, outside := t.TempDir(), t.TempDir()
			fixtureFile(t, outside, "index.php")
			target := outside
			if link != "public" {
				target = filepath.Join(outside, "index.php")
			}
			path := filepath.Join(root, link)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			got, err := ScanProject(root)
			if err != nil || len(got.Indicios)+len(got.Guias) != 0 {
				t.Fatalf("linked signal = %+v, %v", got, err)
			}
		})
	}
}

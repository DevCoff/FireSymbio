// SPDX-License-Identifier: MPL-2.0
package install_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func readFileText(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(raw)
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func sha256File(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func requireWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("Windows PowerShell installer regression test")
	}
}

func TestWindowsPathEmptySingleAndMultiEntry(t *testing.T) {
	requireWindows(t)
	root := repoRoot(t)
	binSrc := buildTempBinary(t, root)

	cases := []struct {
		name        string
		initialPath string
		wantAfter   func(dir string) string
		wantFinal   string
	}{
		{
			name:        "empty PATH",
			initialPath: "",
			wantAfter:   func(dir string) string { return dir },
			wantFinal:   "",
		},
		{
			name:        "single-entry PATH preserves semicolon",
			initialPath: `C:\SingleTool`,
			wantAfter:   func(dir string) string { return `C:\SingleTool;` + dir },
			wantFinal:   `C:\SingleTool`,
		},
		{
			name:        "multi-entry PATH preserves Unicode",
			initialPath: `C:\Tools Ação;C:\Users\demo\bin`,
			wantAfter:   func(dir string) string { return `C:\Tools Ação;C:\Users\demo\bin;` + dir },
			wantFinal:   `C:\Tools Ação;C:\Users\demo\bin`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			installDir := filepath.Join(base, "FireSymbio", "bin")
			pathFile := filepath.Join(base, "path.txt")
			mustWriteFile(t, pathFile, tc.initialPath)

			if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
				t.Fatalf("install failed: %v\n%s", err, out)
			}
			if got, want := readFileText(t, pathFile), tc.wantAfter(installDir); got != want {
				t.Fatalf("after install PATH = %q, want %q", got, want)
			}
			marker := readFileText(t, filepath.Join(installDir, ".firesymbio-managed"))
			if !strings.Contains(marker, "path_added=true") {
				t.Fatalf("expected path_added=true in marker, got %q", marker)
			}
			if out, err := runUninstall(root, installDir, pathFile, base); err != nil {
				t.Fatalf("uninstall failed: %v\n%s", err, out)
			}
			if got := readFileText(t, pathFile); got != tc.wantFinal {
				t.Fatalf("after uninstall PATH = %q, want %q", got, tc.wantFinal)
			}
		})
	}
}

func TestWindowsPathReinstallExternalEditsAndRepeatedUninstall(t *testing.T) {
	requireWindows(t)
	root := repoRoot(t)
	binSrc := buildTempBinary(t, root)
	base := t.TempDir()
	installDir := filepath.Join(base, "FireSymbio", "bin")
	pathFile := filepath.Join(base, "path.txt")
	storeFile := filepath.Join(base, "store", "decisions.json")
	mustWriteFile(t, storeFile, `{"id":"DEC-001"}`)
	mustWriteFile(t, pathFile, `C:\SingleTool`)

	if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
		t.Fatalf("first install failed: %v\n%s", err, out)
	}
	if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
		t.Fatalf("reinstall failed: %v\n%s", err, out)
	}
	if marker := readFileText(t, filepath.Join(installDir, ".firesymbio-managed")); !strings.Contains(marker, "path_added=true") {
		t.Fatalf("reinstall lost path_added=true ownership: %q", marker)
	}

	// Simulate external user edits to PATH after installation.
	mustWriteFile(t, pathFile, `C:\BeforeTool;`+readFileText(t, pathFile)+`;C:\AfterTool`)

	if out, err := runUninstall(root, installDir, pathFile, base); err != nil {
		t.Fatalf("first uninstall failed: %v\n%s", err, out)
	}
	wantPath := `C:\BeforeTool;C:\SingleTool;C:\AfterTool`
	if got := readFileText(t, pathFile); got != wantPath {
		t.Fatalf("external PATH edits not preserved: got %q, want %q", got, wantPath)
	}
	if out, err := runUninstall(root, installDir, pathFile, base); err != nil {
		t.Fatalf("repeated uninstall failed: %v\n%s", err, out)
	}
	if got := readFileText(t, pathFile); got != wantPath {
		t.Fatalf("repeated uninstall altered PATH: got %q, want %q", got, wantPath)
	}
	if got := readFileText(t, storeFile); got != `{"id":"DEC-001"}` {
		t.Fatalf("FIRESYMBIO_HOME data altered: %q", got)
	}
}

func TestWindowsPathPreexistingDirAndNoPriorInstallPreserved(t *testing.T) {
	requireWindows(t)
	root := repoRoot(t)
	binSrc := buildTempBinary(t, root)

	t.Run("pre-existing PATH entry survives install reinstall uninstall", func(t *testing.T) {
		base := t.TempDir()
		installDir := filepath.Join(base, "FireSymbio", "bin")
		pathFile := filepath.Join(base, "path.txt")
		initial := `C:\KeepMe;` + installDir + `\`
		mustWriteFile(t, pathFile, initial)

		if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
			t.Fatalf("install failed: %v\n%s", err, out)
		}
		if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
			t.Fatalf("reinstall failed: %v\n%s", err, out)
		}
		if marker := readFileText(t, filepath.Join(installDir, ".firesymbio-managed")); !strings.Contains(marker, "path_added=false") {
			t.Fatalf("expected path_added=false for pre-existing PATH entry, got %q", marker)
		}
		if out, err := runUninstall(root, installDir, pathFile, base); err != nil {
			t.Fatalf("uninstall failed: %v\n%s", err, out)
		}
		if got := readFileText(t, pathFile); got != initial {
			t.Fatalf("pre-existing PATH entry was modified: got %q, want %q", got, initial)
		}
		if _, err := os.Stat(filepath.Join(installDir, "firesymbio.exe")); !os.IsNotExist(err) {
			t.Fatalf("expected managed binary to be removed on uninstall")
		}
	})

	t.Run("uninstall without prior install leaves PATH untouched", func(t *testing.T) {
		base := t.TempDir()
		installDir := filepath.Join(base, "NeverInstalled", "bin")
		pathFile := filepath.Join(base, "path.txt")
		initial := `C:\KeepMe;` + installDir
		mustWriteFile(t, pathFile, initial)

		if out, err := runUninstall(root, installDir, pathFile, base); err != nil {
			t.Fatalf("uninstall without prior install failed: %v\n%s", err, out)
		}
		if got := readFileText(t, pathFile); got != initial {
			t.Fatalf("PATH changed without prior install: got %q, want %q", got, initial)
		}
	})
}

func TestWindowsLegacyAndCorruptedMarkerPreservePath(t *testing.T) {
	requireWindows(t)
	root := repoRoot(t)
	binSrc := buildTempBinary(t, root)

	t.Run("legacy single-line marker removes binary but preserves PATH", func(t *testing.T) {
		base := t.TempDir()
		installDir := filepath.Join(base, "FireSymbio", "bin")
		pathFile := filepath.Join(base, "path.txt")
		mustWriteFile(t, pathFile, `C:\KeepMe`)

		if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
			t.Fatalf("install failed: %v\n%s", err, out)
		}
		exePath := filepath.Join(installDir, "firesymbio.exe")
		mustWriteFile(t, filepath.Join(installDir, ".firesymbio-managed"), "sha256="+sha256File(t, exePath)+"\n")
		pathBefore := readFileText(t, pathFile)

		if out, err := runUninstall(root, installDir, pathFile, base); err != nil {
			t.Fatalf("uninstall with legacy marker failed: %v\n%s", err, out)
		}
		if _, err := os.Stat(exePath); !os.IsNotExist(err) {
			t.Fatalf("expected binary removed for valid legacy marker")
		}
		if got := readFileText(t, pathFile); got != pathBefore {
			t.Fatalf("legacy marker without path_added must preserve PATH: got %q, want %q", got, pathBefore)
		}
	})

	t.Run("reinstall over legacy marker succeeds and preserves PATH", func(t *testing.T) {
		base := t.TempDir()
		installDir := filepath.Join(base, "FireSymbio", "bin")
		pathFile := filepath.Join(base, "path.txt")
		mustWriteFile(t, pathFile, `C:\KeepMe`)

		if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
			t.Fatalf("install failed: %v\n%s", err, out)
		}
		exePath := filepath.Join(installDir, "firesymbio.exe")
		mustWriteFile(t, filepath.Join(installDir, ".firesymbio-managed"), "sha256="+sha256File(t, exePath)+"\n")

		if out, err := runInstall(root, installDir, binSrc, pathFile, base); err != nil {
			t.Fatalf("reinstall over legacy marker failed: %v\n%s", err, out)
		}
		if marker := readFileText(t, filepath.Join(installDir, ".firesymbio-managed")); !strings.Contains(marker, "path_added=false") {
			t.Fatalf("expected path_added=false after legacy reinstall with existing PATH, got %q", marker)
		}
	})

	t.Run("corrupted marker without binary preserves PATH", func(t *testing.T) {
		base := t.TempDir()
		installDir := filepath.Join(base, "FireSymbio", "bin")
		mustWriteFile(t, filepath.Join(installDir, ".firesymbio-managed"), "corrupted=true\n")
		pathFile := filepath.Join(base, "path.txt")
		initial := `C:\KeepMe;` + installDir
		mustWriteFile(t, pathFile, initial)

		if out, err := runUninstall(root, installDir, pathFile, base); err != nil {
			t.Fatalf("uninstall with corrupted marker failed: %v\n%s", err, out)
		}
		if got := readFileText(t, pathFile); got != initial {
			t.Fatalf("corrupted marker must preserve PATH: got %q, want %q", got, initial)
		}
	})
}

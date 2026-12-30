// SPDX-License-Identifier: MPL-2.0
package install_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func buildTempBinary(t *testing.T, root string) string {
	t.Helper()
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	out := filepath.Join(t.TempDir(), "firesymbio"+ext)
	cmd := exec.Command("go", "build", "-o", out, "./cmd/firesymbio")
	cmd.Dir = root
	if raw, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, raw)
	}
	return out
}

func runInstall(root, installDir, binSrc, pathFile, fakeHome string) (string, error) {
	if runtime.GOOS == "windows" {
		script := filepath.Join(root, "scripts", "install.ps1")
		cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script,
			"-InstallDir", installDir, "-BinaryPath", binSrc, "-PathFile", pathFile)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	script := filepath.Join(root, "scripts", "install.sh")
	cmd := exec.Command("sh", script)
	cmd.Env = append(os.Environ(),
		"HOME="+fakeHome,
		"FIRESYMBIO_INSTALL_DIR="+installDir,
		"FIRESYMBIO_BIN_SRC="+binSrc,
		"PATH=/usr/bin:/bin",
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func runUninstall(root, installDir, pathFile, fakeHome string) (string, error) {
	if runtime.GOOS == "windows" {
		script := filepath.Join(root, "scripts", "uninstall.ps1")
		cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script,
			"-InstallDir", installDir, "-PathFile", pathFile)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	script := filepath.Join(root, "scripts", "uninstall.sh")
	cmd := exec.Command("sh", script)
	cmd.Env = append(os.Environ(),
		"HOME="+fakeHome,
		"FIRESYMBIO_INSTALL_DIR="+installDir,
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestIsolatedInstallUninstallPreservesDataAndPath(t *testing.T) {
	root := repoRoot(t)
	binSrc := buildTempBinary(t, root)
	base := t.TempDir()
	installDir := filepath.Join(base, "FireSymbio", "bin")
	storeHome := filepath.Join(base, "store")
	fakeHome := filepath.Join(base, "home")
	_ = os.MkdirAll(fakeHome, 0o755)
	_ = os.MkdirAll(filepath.Join(storeHome, "projects"), 0o755)
	dataSentinel := filepath.Join(storeHome, "projects", "keep.json")
	_ = os.WriteFile(dataSentinel, []byte(`{"keep":true}`), 0o600)

	pathFile := filepath.Join(base, "user-path.txt")
	initialPath := `C:\Tools Ação;C:\Users\demo\bin`
	_ = os.WriteFile(pathFile, []byte(initialPath), 0o600)
	bashrc := filepath.Join(fakeHome, ".bashrc")
	_ = os.WriteFile(bashrc, []byte("# original bashrc\n"), 0o600)

	// 1) First install + idempotent second install.
	if out, err := runInstall(root, installDir, binSrc, pathFile, fakeHome); err != nil {
		t.Fatalf("first install failed: %v\n%s", err, out)
	}
	if out, err := runInstall(root, installDir, binSrc, pathFile, fakeHome); err != nil {
		t.Fatalf("idempotent reinstall failed: %v\n%s", err, out)
	}

	// Verify installed binary executes cleanly.
	exeName := "firesymbio"
	if runtime.GOOS == "windows" {
		exeName = "firesymbio.exe"
	}
	installedExe := filepath.Join(installDir, exeName)
	if out, err := exec.Command(installedExe, "--help").CombinedOutput(); err != nil || !strings.Contains(string(out), "list") {
		t.Fatalf("installed binary --help failed: %v\n%s", err, out)
	}

	// Platform-specific PATH / profile invariants.
	if runtime.GOOS == "windows" {
		rawPath, _ := os.ReadFile(pathFile)
		parts := strings.Split(string(rawPath), ";")
		count := 0
		for _, p := range parts {
			if strings.EqualFold(p, installDir) {
				count++
			}
		}
		if count != 1 || !strings.Contains(string(rawPath), `C:\Tools Ação`) {
			t.Fatalf("expected exactly 1 installDir entry and preserved existing entries, got: %q", string(rawPath))
		}
	} else {
		rawRC, _ := os.ReadFile(bashrc)
		if string(rawRC) != "# original bashrc\n" {
			t.Fatalf("Linux installer must not silently modify .bashrc, got: %q", string(rawRC))
		}
	}

	// 2) Uninstall + idempotent second uninstall; FIRESYMBIO_HOME data stays intact.
	if out, err := runUninstall(root, installDir, pathFile, fakeHome); err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(installedExe); !os.IsNotExist(err) {
		t.Fatalf("installed binary still exists after uninstall")
	}
	if _, err := os.Stat(dataSentinel); err != nil {
		t.Fatalf("FIRESYMBIO_HOME data was not preserved: %v", err)
	}
	if runtime.GOOS == "windows" {
		rawPath, _ := os.ReadFile(pathFile)
		if string(rawPath) != initialPath {
			t.Fatalf("PATH after uninstall mismatch: got %q want %q", string(rawPath), initialPath)
		}
	}
	if out, err := runUninstall(root, installDir, pathFile, fakeHome); err != nil {
		t.Fatalf("idempotent second uninstall failed: %v\n%s", err, out)
	}
}

func TestInstallAndUninstallRefuseUnknownExecutable(t *testing.T) {
	root := repoRoot(t)
	binSrc := buildTempBinary(t, root)
	base := t.TempDir()
	installDir := filepath.Join(base, "bin")
	_ = os.MkdirAll(installDir, 0o755)
	exeName := "firesymbio"
	if runtime.GOOS == "windows" {
		exeName = "firesymbio.exe"
	}
	foreign := filepath.Join(installDir, exeName)
	_ = os.WriteFile(foreign, []byte("foreign-binary"), 0o755)

	pathFile := filepath.Join(base, "path.txt")
	if _, err := runInstall(root, installDir, binSrc, pathFile, base); err == nil {
		t.Fatalf("install must refuse to overwrite unknown executable")
	}
	if _, err := runUninstall(root, installDir, pathFile, base); err == nil {
		t.Fatalf("uninstall must refuse to delete unknown executable")
	}
	raw, err := os.ReadFile(foreign)
	if err != nil || string(raw) != "foreign-binary" {
		t.Fatalf("foreign executable was altered: err=%v content=%q", err, string(raw))
	}
}

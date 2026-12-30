// SPDX-License-Identifier: MPL-2.0
package equivalence

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestAbandonedLockIsNeverAutoDeletedAndPreservesData(t *testing.T) {
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	base, proj := setupSyntheticProject(t)
	home := filepath.Join(base, "store")

	if r := runCLI(goBin, nil, home, base, "init", "loja", proj); r.code != 0 {
		t.Fatalf("init failed: %s", r.stderr)
	}
	if r := runCLI(goBin, nil, home, base, "decide", "loja", "Regra 1", "--why", "Motivo 1", "--ref", "src/carrinho.js"); r.code != 0 {
		t.Fatalf("decide failed: %s", r.stderr)
	}

	storeFile := filepath.Join(home, "projects", "loja.json")
	lockFile := storeFile + ".lock"
	beforeData, _ := os.ReadFile(storeFile)
	lockPayload := `{"pid":999999,"at":1000}` + "\n"
	if err := os.WriteFile(lockFile, []byte(lockPayload), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(goBin, "decide", "loja", "Regra bloqueada", "--why", "Lock")
	cmd.Dir = base
	cmd.Env = append(os.Environ(), "FIRESYMBIO_HOME="+home, "FIRESYMBIO_LOCK_TIMEOUT_MS=200")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected failure on existing lockfile, got success: %s", string(out))
	}
	if _, statErr := os.Stat(lockFile); statErr != nil {
		t.Fatalf("lockfile must NOT be automatically removed by age: %v", statErr)
	}
	afterData, _ := os.ReadFile(storeFile)
	if string(afterData) != string(beforeData) {
		t.Fatalf("previous data was modified while locked")
	}
}

func TestConcurrentProcessesPartialFileOrphanTempAndSizeLimits(t *testing.T) {
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	base, proj := setupSyntheticProject(t)
	home := filepath.Join(base, "store")

	if r := runCLI(goBin, nil, home, base, "init", "loja", proj); r.code != 0 {
		t.Fatalf("init failed: %s", r.stderr)
	}

	// Simulate an orphaned temp file left behind by an abrupt crash.
	storeFile := filepath.Join(home, "projects", "loja.json")
	_ = os.WriteFile(storeFile+".abrupt.tmp", []byte(`{"partial":`), 0o600)

	// 8 simultaneous Go processes writing decisions concurrently.
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			res := runCLI(goBin, nil, home, base,
				"decide", "loja", "Regra paralela", "--why", "Concorrência", "--tags", "carrinho", "--ref", "src/carrinho.js")
			if res.code != 0 {
				errs <- res.stderr
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatalf("concurrent write failed: %s", msg)
	}

	raw, _ := os.ReadFile(storeFile)
	var saved struct {
		Decisions []struct {
			ID string `json:"id"`
		} `json:"decisions"`
	}
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("corrupted json after concurrent writes: %v", err)
	}
	if len(saved.Decisions) != workers {
		t.Fatalf("expected %d decisions, got %d", workers, len(saved.Decisions))
	}

	// Oversized input rejected without touching stored JSON.
	giant := strings.Repeat("a", 5000)
	if r := runCLI(goBin, nil, home, base, "decide", "loja", giant, "--why", "ok"); r.code != 1 {
		t.Fatalf("expected oversized decision to be rejected, got code %d", r.code)
	}
	afterGiant, _ := os.ReadFile(storeFile)
	if string(afterGiant) != string(raw) {
		t.Fatalf("store changed after rejected oversized write")
	}

	// Partially written JSON file rejected cleanly without overwriting it.
	partial := `{"version":2,"id":"loja","rootPath":`
	_ = os.WriteFile(storeFile, []byte(partial), 0o600)
	if r := runCLI(goBin, nil, home, base, "check", "loja"); r.code != 1 {
		t.Fatalf("expected partial JSON to fail with exit 1, got %d", r.code)
	}
	stillPartial, _ := os.ReadFile(storeFile)
	if string(stillPartial) != partial {
		t.Fatalf("partial JSON file was altered on read error")
	}
}

func TestSymlinkJunctionUnicodeIsolationAndNoCodeExecution(t *testing.T) {
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	base := t.TempDir()
	home := filepath.Join(base, "store")
	proj := filepath.Join(base, "Projeto Ação Café 日本語")
	other := filepath.Join(base, "RPG Isolado")
	outside := filepath.Join(base, "fora-segredo")
	for _, dir := range []string{filepath.Join(proj, "src"), other, outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(proj, "src", "cálculo promoção.js"), []byte("// ok"), 0o600)
	_ = os.WriteFile(filepath.Join(outside, "leak.txt"), []byte("LEAK_OUTSIDE"), 0o600)

	// Place executable script inside analyzed folder to prove zero execution.
	marker := filepath.Join(base, "EXECUTED_MARKER")
	_ = os.WriteFile(filepath.Join(proj, "malicious.cmd"), []byte("@echo boom > \""+marker+"\"\r\n"), 0o600)

	if r := runCLI(goBin, nil, home, base, "init", "uni", proj); r.code != 0 {
		t.Fatalf("unicode init failed: %s", r.stderr)
	}
	if r := runCLI(goBin, nil, home, base, "init", "rpg", other); r.code != 0 {
		t.Fatalf("rpg init failed: %s", r.stderr)
	}
	if r := runCLI(goBin, nil, home, base, "decide", "uni", "Aplicar promoção", "--why", "Unicode", "--tags", "promoção", "--ref", "src/cálculo promoção.js"); r.code != 0 {
		t.Fatalf("unicode decide failed: %s", r.stderr)
	}
	if r := runCLI(goBin, nil, home, base, "context", "rpg", "Aplicar promocao"); r.code != 0 || strings.Contains(r.stdout, "DEC-001") {
		t.Fatalf("isolation broken between uni and rpg: %s", r.stdout)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("analyzed folder script was executed!")
	}

	// Junction (Windows) or symlink (POSIX) escaping root must be blocked.
	linkPath := filepath.Join(proj, "escape")
	if runtime.GOOS == "windows" {
		if err := exec.Command("cmd", "/C", "mklink", "/J", linkPath, outside).Run(); err != nil {
			t.Fatalf("failed to create Windows junction: %v", err)
		}
	} else if err := os.Symlink(outside, linkPath); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}
	res := runCLI(goBin, nil, home, base, "decide", "uni", "Escape", "--why", "Sec", "--ref", "escape/leak.txt")
	if res.code != 1 || strings.Contains(res.stdout+res.stderr, "LEAK_OUTSIDE") {
		t.Fatalf("symlink/junction escape was not blocked safely: code=%d out=%s err=%s", res.code, res.stdout, res.stderr)
	}
}

// SPDX-License-Identifier: MPL-2.0
package equivalence

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type cliResult struct {
	stdout string
	stderr string
	code   int
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func buildGoBinary(t *testing.T, root string) string {
	t.Helper()
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	bin := filepath.Join(t.TempDir(), "firesymbio"+ext)
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/firesymbio")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, string(out))
	}
	return bin
}

func runCLI(bin string, prefix []string, home, cwd string, args ...string) cliResult {
	full := append(append([]string{}, prefix...), args...)
	cmd := exec.Command(bin, full...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "FIRESYMBIO_HOME="+home)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			code = -1
		}
	}
	return cliResult{
		stdout: strings.ReplaceAll(strings.TrimSpace(stdout.String()), "\r\n", "\n"),
		stderr: strings.ReplaceAll(strings.TrimSpace(stderr.String()), "\r\n", "\n"),
		code:   code,
	}
}

func setupSyntheticProject(t *testing.T) (string, string) {
	t.Helper()
	base := t.TempDir()
	proj := filepath.Join(base, "Loja Ação e Café")
	if err := os.MkdirAll(filepath.Join(proj, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"package.json":       "{}",
		".env":               "SECRET=demo",
		"src/carrinho.js":    "// carrinho",
		"src/confirmação.js": "// confirmacao",
		"src/rodapé.js":      "// rodape",
	}
	for rel, body := range files {
		if err := os.WriteFile(filepath.Join(proj, filepath.FromSlash(rel)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return base, proj
}

func TestNodeGoEndToEndEquivalence(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not available in PATH")
	}
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	nodeScript := filepath.Join(root, "firesymbio.mjs")
	base, proj := setupSyntheticProject(t)
	goHome := filepath.Join(base, "go-store")
	nodeHome := filepath.Join(base, "node-store")

	commands := [][]string{
		{"init", "loja", proj},
		{"decide", "loja", "Descontar estoque ao adicionar", "--why", "Regra inicial", "--tags", "carrinho,estoque", "--ref", "src/carrinho.js"},
		{"decide", "loja", "Descontar só itens confirmados", "--why", "Preservar adições posteriores", "--tags", "carrinho,checkout", "--ref", "src/carrinho.js", "--replaces", "DEC-001"},
		{"decide", "loja", "Processar confirmação uma vez", "--why", "Idempotência", "--tags", "carrinho,confirmacao", "--ref", "src/confirmação.js"},
		{"decide", "loja", "Manter rodapé estático", "--why", "Desempenho", "--tags", "rodape,layout", "--ref", "src/rodapé.js"},
		{"alias", "loja", "carrinho", "cesta,cart"},
		{"context", "loja", "Corrigir confirmação do carrinho", "--max-chars", "1500"},
		{"context", "loja", "Corrigir confirmação do carrinho", "--max-chars", "1500", "--compact"},
		{"context", "loja", "Fix cart", "--no-aliases", "--format", "json"},
		{"context", "loja", "Corrigir carrinho", "--compact", "--max-chars", "450"},
		{"context", "loja", "Exportar áudio WAV"},
		{"check", "loja"},
		{"init", "loja", proj},
		{"decide", "loja", "Bad ref", "--why", "Sec", "--ref", "../fora.txt"},
		{"decide", "loja", "Env ref", "--why", "Sec", "--ref", ".env"},
		{"context", "loja", "Carrinho", "--max-chars", "80"},
	}

	for _, args := range commands {
		goRes := runCLI(goBin, nil, goHome, base, args...)
		nodeRes := runCLI("node", []string{nodeScript}, nodeHome, base, args...)
		if goRes.code != nodeRes.code {
			t.Fatalf("exit code mismatch for %v: go=%d (%s) node=%d (%s)", args, goRes.code, goRes.stderr, nodeRes.code, nodeRes.stderr)
		}
		if goRes.code == 0 && goRes.stdout != nodeRes.stdout {
			t.Fatalf("stdout mismatch for %v\n--- GO ---\n%s\n--- NODE ---\n%s", args, goRes.stdout, nodeRes.stdout)
		}
	}

	// Intentional Go evolution (Stage 01D): adaptive budget at tight --max-chars 280 without --compact.
	// Node prototype (untouched) stays detailed (0 selected); Go adapts to compact (>=1 selected) within budget.
	nodeTight := runCLI("node", []string{nodeScript}, nodeHome, base, "context", "loja", "Corrigir carrinho", "--max-chars", "280", "--format", "json")
	goTight := runCLI(goBin, nil, goHome, base, "context", "loja", "Corrigir carrinho", "--max-chars", "280", "--format", "json")
	if nodeTight.code != 0 || goTight.code != 0 {
		t.Fatalf("tight budget failed: node=%d go=%d", nodeTight.code, goTight.code)
	}
	var nOut, gOut struct {
		SelectedIDs []string `json:"selectedIds"`
		CharCount   int      `json:"charCount"`
	}
	_ = json.Unmarshal([]byte(nodeTight.stdout), &nOut)
	_ = json.Unmarshal([]byte(goTight.stdout), &gOut)
	if nOut.CharCount > 280 || gOut.CharCount > 280 || len(gOut.SelectedIDs) <= len(nOut.SelectedIDs) {
		t.Fatalf("expected Go adaptive budget to select more decisions within 280 chars: node=%+v go=%+v", nOut, gOut)
	}

	// Intentional Go evolution (Stage 01F): aliases no longer match ref directory paths, so score differs
	// while selectedIds, order and charCount remain identical with the untouched Node.js reference.
	nodeAlias := runCLI("node", []string{nodeScript}, nodeHome, base, "context", "loja", "Fix cart", "--format", "json")
	goAlias := runCLI(goBin, nil, goHome, base, "context", "loja", "Fix cart", "--format", "json")
	if nodeAlias.code != 0 || goAlias.code != 0 {
		t.Fatalf("alias query failed: node=%d go=%d", nodeAlias.code, goAlias.code)
	}
	var nAl, gAl struct {
		SelectedIDs []string `json:"selectedIds"`
		CharCount   int      `json:"charCount"`
	}
	_ = json.Unmarshal([]byte(nodeAlias.stdout), &nAl)
	_ = json.Unmarshal([]byte(goAlias.stdout), &gAl)
	if strings.Join(nAl.SelectedIDs, ",") != strings.Join(gAl.SelectedIDs, ",") || nAl.CharCount != gAl.CharCount {
		t.Fatalf("alias selection parity mismatch: node=%+v go=%+v", nAl, gAl)
	}
}

func TestCrossRuntimeStoreAndLegacyV1Compatibility(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not available in PATH")
	}
	root := repoRoot(t)
	goBin := buildGoBinary(t, root)
	nodeScript := filepath.Join(root, "firesymbio.mjs")
	base, proj := setupSyntheticProject(t)
	sharedHome := filepath.Join(base, "shared-store")

	// Node creates v2 store; Go reads and appends; Node reads back.
	if r := runCLI("node", []string{nodeScript}, sharedHome, base, "init", "cross", proj); r.code != 0 {
		t.Fatalf("node init failed: %s", r.stderr)
	}
	if r := runCLI(goBin, nil, sharedHome, base, "decide", "cross", "Regra via Go", "--why", "Interop", "--tags", "carrinho", "--ref", "src/carrinho.js"); r.code != 0 {
		t.Fatalf("go decide on node store failed: %s", r.stderr)
	}
	nodeCtx := runCLI("node", []string{nodeScript}, sharedHome, base, "context", "cross", "Corrigir carrinho", "--format", "json")
	goCtx := runCLI(goBin, nil, sharedHome, base, "context", "cross", "Corrigir carrinho", "--format", "json")
	if nodeCtx.code != 0 || goCtx.code != 0 || nodeCtx.stdout != goCtx.stdout {
		t.Fatalf("cross-store context mismatch:\nnode=%s\ngo=%s", nodeCtx.stdout, goCtx.stdout)
	}

	// Broken reference exit code 2 parity.
	_ = os.Remove(filepath.Join(proj, "src", "carrinho.js"))
	nChk := runCLI("node", []string{nodeScript}, sharedHome, base, "check", "cross")
	gChk := runCLI(goBin, nil, sharedHome, base, "check", "cross")
	if nChk.code != 2 || gChk.code != 2 || nChk.stdout != gChk.stdout {
		t.Fatalf("broken ref check mismatch: node(%d)=%s go(%d)=%s", nChk.code, nChk.stdout, gChk.code, gChk.stdout)
	}

	// Legacy v1 compatibility parity without rewriting v1 file.
	v1Path := filepath.Join(base, "legacy-v1.json")
	v1Body, _ := json.Marshal(map[string]any{
		"version": 1, "project": "Legado", "goal": "Objetivo", "limits": "Somente leitura",
		"criteria": "Critério", "history": "NAO_DESPEJAR_V1",
	})
	_ = os.WriteFile(v1Path, v1Body, 0o600)
	if r := runCLI(goBin, nil, sharedHome, base, "importar", "leg", v1Path); r.code != 0 {
		t.Fatalf("go importar failed: %s", r.stderr)
	}
	gGen := runCLI(goBin, nil, sharedHome, base, "gerar", "leg", "--modo", "revisar")
	nGen := runCLI("node", []string{nodeScript}, sharedHome, base, "gerar", "leg", "--modo", "revisar")
	if gGen.code != 0 || gGen.stdout != nGen.stdout {
		t.Fatalf("legacy gerar mismatch:\ngo=%s\nnode=%s", gGen.stdout, nGen.stdout)
	}
	gNoDump := runCLI(goBin, nil, sharedHome, base, "context", "leg", "Qualquer")
	nNoDump := runCLI("node", []string{nodeScript}, sharedHome, base, "context", "leg", "Qualquer")
	if gNoDump.code != 0 || gNoDump.stdout != nNoDump.stdout || strings.Contains(gNoDump.stdout, "NAO_DESPEJAR_V1") {
		t.Fatalf("legacy v1 non-dump mismatch:\ngo=%s\nnode=%s", gNoDump.stdout, nNoDump.stdout)
	}
}

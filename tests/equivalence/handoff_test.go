// SPDX-License-Identifier: MPL-2.0
package equivalence

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineHandoffFromRegisteredFolder(t *testing.T) {
	bin := buildGoBinary(t, repoRoot(t))
	base, proj := setupSyntheticProject(t)
	home := filepath.Join(base, "store")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	run := func(args ...string) string {
		t.Helper()
		got := runCLI(bin, nil, home, proj, args...)
		if got.code != 0 || got.stderr != "" {
			t.Fatalf("%v failed: %+v", args, got)
		}
		return got.stdout
	}
	run("init", "shop", proj)
	run("decide", "Keep cart items", "--why", "Preserve changes", "--ref", "src/carrinho.js", "--tags", "cart")
	store := filepath.Join(home, "projects", "shop.json")
	before, err := os.ReadFile(store)
	if err != nil {
		t.Fatal(err)
	}
	out := run("handoff", "Review checkout", "--tag", "cart", "--pending", "Test quantities", "--lang", "en")
	if !strings.Contains(out, "Path exists: \"src/carrinho.js\"") || !strings.Contains(out, "Pending: Test quantities") ||
		strings.Contains(out, "// carrinho") || strings.Contains(out, proj) || strings.Contains(out, "SECRET") {
		t.Fatalf("unexpected packet: %s", out)
	}
	after, err := os.ReadFile(store)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("store changed: %v", err)
	}
}

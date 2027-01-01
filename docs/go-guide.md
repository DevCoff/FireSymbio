# FireSymbio in Go — Maintainer Starter Guide

[Português (Brasil)](go-guide.pt-BR.md) | [ADR-0001](adr/0001-implementation-language-go.md)

This short guide explains how FireSymbio's Go implementation works using real examples from the repository.

## 1. Packages (`cmd/` and `internal/`)

Go organizes code by directory. Every `.go` file in a folder shares the same `package` name:

- `cmd/firesymbio/` (`package main`) — builds the CLI executable (`main.go`, `args.go`, `handlers.go`).
- `internal/*` — packages that Go's compiler prevents external modules from importing directly:
  - `internal/security` — ID/path validation, symlink boundary checks, text sanitization and Latin folding.
  - `internal/project` — read-only root metadata and a bounded `public/index.php` check for v2 registration.
  - `internal/storage` — isolated `FIRESYMBIO_HOME`, atomic lockfile, temp+rename writes, strict JSON validation.
  - `internal/decisions` — `init`, `decide`, `alias`, `check`.
  - `internal/selector` — tokenization, 1-hop project aliases, deterministic scoring, detailed/`--compact` formatting.
  - `internal/legacy` — preserved `v0.2.0` (`v1`) compatibility.

Names starting with an **Uppercase** letter (`SelectContext`, `Decision`) are exported; **lowercase** names (`scoreDecision`, `readJSONStrict`) stay private to their package.

## 2. Structs and JSON Tags

Structs define fixed data shapes. Backtick tags map Go fields to exact JSON keys (see `internal/storage/validate.go`):

```go
type Decision struct {
	ID           string   `json:"id"`
	Decision     string   `json:"decision"`
	Why          string   `json:"why"`
	Tags         []string `json:"tags"`
	Refs         []string `json:"refs"`
	Status       string   `json:"status"`
	Replaces     *string  `json:"replaces"`
	SupersededBy *string  `json:"supersededBy"`
	SupersededAt string   `json:"supersededAt,omitempty"`
	CreatedAt    string   `json:"createdAt"`
}
```

`*string` is a pointer to a string: when `nil`, it serializes as JSON `null` (matching Node.js). `omitempty` omits empty optional fields.

## 3. Functions and Explicit Error Handling

Go has no `try/catch`. Functions return `(value, error)` and callers check `if err != nil` immediately (see `internal/decisions/decisions.go`):

```go
safeID, err := security.ValidateID(id)
if err != nil {
	return storage.ProjectRecord{}, err
}
```

Use `defer` to guarantee cleanup when a function returns (like releasing the lockfile in `internal/storage/lock.go`):

```go
defer func() { _ = os.Remove(lockPath) }()
```

## 4. Strict JSON Reading

In `internal/storage/store.go`, `readJSONStrict` protects memory and data integrity:

```go
raw, err := io.ReadAll(io.LimitReader(f, MaxStoreFileBytes+1))
```

It caps file reads at 10 MiB, strips optional UTF-8 BOM bytes, decodes JSON, and verifies no trailing corrupted bytes exist before validating schema rules (`ValidateProjectRecord`).

## 5. Tests (`testing` package)

Test files end in `_test.go` (see `tests/equivalence/`). Go provides `t.TempDir()` (auto-cleaned temporary directory) and `t.Setenv()` (auto-restored environment variable):

```bash
go test -v ./...
```

`tests/equivalence/equivalence_test.go` builds the Go binary and runs the exact same CLI commands on both Go and `node firesymbio.mjs` to ensure behavioral parity.

## 6. Formatting, Checks, and Cross-Compilation

```bash
# Format code canonically
gofmt -w cmd/ internal/ tests/equivalence/

# Static bug check
go vet ./...

# Build Windows executable (not committed to Git)
go build -o dist/firesymbio.exe ./cmd/firesymbio

# Cross-compile for Linux x64 from Windows (PowerShell)
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"
go build -o dist/firesymbio-linux-amd64 ./cmd/firesymbio
```

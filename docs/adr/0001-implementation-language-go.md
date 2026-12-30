# ADR-0001: Adopt Go as the Primary CLI Implementation Language

[Português (Brasil)](0001-implementation-language-go.pt-BR.md)

- **Status:** Proposed (owner-approved direction; pending review before closing Issue `#9`)
- **Date:** 2026-12-29
- **Related Issues:** `Refs #9, #8, #13, #15, #23, #66, #72`

## Context

FireSymbio is an offline-first, zero-cost, security-conscious CLI designed for developers across Windows, Linux, and macOS, including beginners.

Stages 01A and 01B validated the core workflow (`init`, `decide`, `context`, `alias`, `check` plus legacy `v1` compatibility) using a reversible zero-dependency Node.js ESM prototype.

### Measured Evidence (Node.js v24.22.3 PoC) vs. Estimates

- **Measured (Node.js PoC, Windows):**
  - Bare CLI startup (`--help`): **71.65 ms** median / **105.86 ms** p95.
  - In-process selection + ref check + formatting: **1.80 ms** (10 decisions) to **10.70 ms** (1,000 decisions) median.
  - End-to-end CLI invocation: **77.20 ms** (10) to **98.23 ms** (1,000) median — **89% to 97% of latency is runtime startup**, not selection logic.
  - Memory (in-process Node.js RSS): **46.8 MB** (10) to **76.8 MB** (1,000).
- **Estimates for Go (not yet measured locally — `go` is not installed on the current workstation):**
  - Expected cold startup: ~5–15 ms; static binary with low baseline RSS (~5–15 MB).
  - These remain estimates until verified with a real local benchmark once Go is installed.

## Decision

Adopt **Go** as the primary implementation language for the definitive FireSymbio CLI, following these rules:

1. **Standard library first:** Use Go's standard library (`flag`, `os`, `path/filepath`, `encoding/json`, `unicode`, `testing`) and avoid unnecessary frameworks or external dependencies.
2. **Preserve contracts:** Maintain identical `v2` JSON storage format, read-only `v1` compatibility, CLI subcommands, exit codes (`0`, `1`, `2`), offline behavior, and security boundaries.
3. **Preserve Node.js prototype during transition:** Keep the Node.js PoC untouched as a functional reference and oracle for black-box equivalence tests until Go parity is verified.
4. **Cross-platform support:** Target Windows, Linux, and macOS cleanly (`filepath.EvalSymlinks`, `filepath.Rel`, atomic file lock + temp rename with Windows retry).
5. **Idiomatic tooling & project standards:** Enforce `gofmt`, `go vet`, and `go test`, alongside Issue `#13` (code size limits) and Issue `#15` (Conventional Commits).

## Alternatives Considered

| Option | Strengths | Why Not Chosen as Primary |
| --- | --- | --- |
| **Node.js (JS/TS)** | Fast prototyping; huge contributor pool; already powers PoC 01A/01B. | Requires Node runtime or complex SEA packaging; ~72 ms startup floor and ~47–77 MB RSS baseline measured in PoC. |
| **Python** | Very accessible; strong stdlib. | Distribution friction for end users (Python version/venv/pipx); slower startup than native binaries. |
| **Rust** | Peak speed and memory safety; single binary. | Higher learning curve and slower contributor onboarding for an open-source CLI prioritizing simplicity and maintainability. |

## Benefits

- Single offline static binary per OS/architecture (zero runtime installation for beginners).
- Strong, stable standard library aligned with zero/minimal dependency goals.
- Static typing, simple syntax, built-in formatter (`gofmt`), analyzer (`go vet`), and test/benchmark runner (`go test`).
- Easy cross-compilation (`GOOS`/`GOARCH`) for Windows, Linux, and macOS.

## Limitations

- Requires installing the Go toolchain for contributors and owners.
- Slightly more verbose error handling (`if err != nil`) than scripting languages.
- Windows file-locking and symlink/junction edge cases still require explicit cross-platform testing.

## Consequences

- **No rewrite in Stage 01B:** The Node.js PoC remains the active reference on `feature/context-proof`.
- **Next stage (Go migration):** Build the Go CLI package-by-package with black-box equivalence tests running the exact same CLI scenarios against both Node.js and Go binaries before retiring the prototype.
- **Documentation & onboarding:** Maintain concise bilingual guides covering Go build/test commands and core idioms for maintainers.

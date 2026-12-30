# ADR-0001: Adopt Go as the Primary CLI Implementation Language

[Português (Brasil)](0001-implementation-language-go.pt-BR.md)

- **Status:** Accepted (approved by the project owner after Stage 01B; Issue `#9` remains open on GitHub until final merge/review)
- **Date:** 2026-12-29
- **Related Issues:** `Refs #9, #8, #13, #15, #23, #66, #72`

## Context

FireSymbio is an offline-first, zero-cost, security-conscious CLI designed for developers across Windows, Linux, and macOS, including beginners.

Stages 01A and 01B validated the core workflow (`init`, `decide`, `context`, `alias`, `check` plus legacy `v1` compatibility) using a reversible zero-dependency Node.js ESM prototype. Stage 01C implemented the first Go core (`go1.27.5 windows/amd64`, zero external dependencies) and verified byte-for-byte functional equivalence against Node.js.

### Measured Evidence vs. Earlier Estimates

- **Stage 01B estimates (prior to installing Go):**
  - Estimated Go cold startup ~5–15 ms and low baseline memory (~5–15 MB).
- **Stage 01D corrected OS-level metrics (same Windows x64 machine, `psapi.dll!GetProcessMemoryInfo` for both processes):**
  - Cold startup run #1 (`--help`): Node.js **96.60 ms** vs. Go **207.71 ms** (observed first-run measurement on a fresh binary copy).
  - Warm startup (`--help`, 15 runs): Node.js **89.25 ms** median (**96.06 ms** p95) vs. Go **23.77 ms** median (**24.35 ms** p95).
  - Warm end-to-end CLI (`context --compact`, 10–1,000 decisions, 11 runs): Node.js **96.90–105.60 ms** median vs. Go **25.50–37.04 ms** median (**2.9x–3.8x faster**).
  - External OS Peak Working Set (Peak OS RSS): Node.js **40.99–44.87 MB** vs. Go **6.78–11.85 MB** (**3.8x–6.0x lower**).
  - External OS Peak Commit (`PeakPagefileUsage`): Node.js **23.99 MB** (`--help`) / **56.15–58.40 MB** (`context`) vs. Go **44.47 MB** (`--help`) / **44.66–49.26 MB** (`context`).
  - Standalone static binary (`CGO_ENABLED=0`): **4.89 MB** (`windows/amd64`), **4.54–4.83 MB** on Linux/macOS targets.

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

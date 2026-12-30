# FireSymbio · Permanent Rules (`AGENTS.md`)

Concise working rules for human contributors and AI assistants. Keep this file short; put details in `docs/`.

## Architecture & Language

- **Primary language:** Go (`ADR-0001`), standard library first, zero unnecessary dependencies.
- **Simplicity & maintainability:** Keep responsibilities clear and architecture proportional to real problems; justify added complexity and avoid unnecessary fragmentation.
- **Node.js prototype (`firesymbio.mjs`):** temporary equivalence reference only; do not maintain two permanent implementations.
- **License:** Source code is under `MPL-2.0` (`ADR-0002`). Add `SPDX-License-Identifier: MPL-2.0` to new source files. Do not modify `LICENSE`.

## Security & Privacy Boundaries

- Offline-first, zero cost, no external AI APIs, no telemetry.
- Analyzed project directories are **read-only**: never write to them, never execute project code/hooks, never read referenced file contents.
- Block absolute refs, `..` traversal, escaping symlinks/junctions, `.env*`, keys, and credentials.
- Never auto-remove lockfiles based solely on age; preserve existing data on any error.
- Never commit secrets, personal paths, personal emails, real user repos, or compiled binaries (`dist/`).

## Code Quality & Commits

- **Size limits (`#13`):** Files ≤ 150 lines preferred (≤ 250 acceptable; > 300 review). Functions ≤ 20 lines preferred (≤ 40 acceptable; > 50 review). No artificial compaction.
- **Commits (`#15`):** Conventional Commits 1.0.0 in imperative English (≤ 72-char title, no emojis, one logical change per commit, `Refs #...` without auto-closing partial issues).
- **Tests:** Never weaken tests to pass. Always run `gofmt`, `go vet ./...`, and `go test ./...`.
- **Docs:** Maintain EN and PT-BR parity without promotional claims.

## References

- [Principles](docs/principles.md) | [Go Guide](docs/go-guide.md) | [FS-001](docs/experiments/FS-001-context-selection.md) | [Next Stages](docs/roadmap-next-stages.md)

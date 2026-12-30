# FireSymbio · Local Proof of Concept (Stage 01A)

[Português (Brasil)](poc-01a.pt-BR.md)

> **Experimental status:** This is a reversible local proof of concept using zero-dependency Node.js ESM (`>= 20`). FireSymbio is not publicly released or installable yet. The definitive CLI implementation language remains open for decision in Issue `#9`.

## Goal

Validate whether a developer can transfer only the relevant project decisions to an AI assistant, understand why each decision was selected, and detect broken or unsafe file references — offline, with zero cost and zero external APIs.

## Storage Isolation

- All records are saved outside analyzed project folders.
- Default storage directory: `~/.firesymbio-poc` (isolated from any real `~/.firesymbio` store).
- Override with `FIRESYMBIO_HOME` (recommended for isolated tests).
- New decision projects live in `<FIRESYMBIO_HOME>/projects/<id>.json` (`version: 2`).
- Legacy v1 contexts remain untouched in `<FIRESYMBIO_HOME>/<id>.json` (`version: 1`) and are never rewritten or dumped by `context`.

## Tested Local Workflow

Run in an isolated temporary directory (works without Git):

```bash
export FIRESYMBIO_HOME=/tmp/firesymbio-demo
mkdir -p /tmp/demo-loja/src
touch /tmp/demo-loja/src/carrinho.js

node firesymbio.mjs init loja /tmp/demo-loja
node firesymbio.mjs decide loja "Descontar só itens confirmados" \
  --why "Preservar adições posteriores" \
  --tags "carrinho,checkout" \
  --ref "src/carrinho.js"
node firesymbio.mjs context loja "Corrigir carrinho" --max-chars 1500
node firesymbio.mjs check loja
```

Replacing a decision while preserving history:

```bash
node firesymbio.mjs decide loja "Nova regra do carrinho" \
  --why "Substituir critério anterior" \
  --tags "carrinho,checkout" \
  --ref "src/carrinho.js" \
  --replaces DEC-001
```

- `--ref` can be repeated (`--ref "src/a.js" --ref "src/b.js"`).
- `context` and `check` accept `--format text` (default) or `--format json`.

## Check Output and Exit Codes

`node firesymbio.mjs check <id>` is strictly read-only and never alters project files or stored records.

| Exit code | Meaning |
| --- | --- |
| `0` | Project root exists and all active decision references exist inside the root. |
| `2` | Findings detected: missing root, missing referenced file, invalid/blocked reference, or symlink escaping root. |
| `1` | Command usage, validation, or storage read error. |

> **Important:** An existing file does **not** prove the decision is still technically valid. Decisions with broken references are flagged in `context` as `[UNVERIFIED: BROKEN REF]` instead of recommended as valid.

## Differences: Legacy v0.2.0 vs. PoC 01A Commands

| Legacy v0.2.0 (`v1`) | PoC 01A (`v2`) | Main differences |
| --- | --- | --- |
| `analisar [dir]` | `init <id> <dir>` | `init` requires an explicit folder, detects root clues read-only, rejects ID overwrite, and stores in `projects/<id>.json`. |
| `iniciar <id> [dir]` | `init <id> <dir>` | Legacy writes free-form `v1` JSON (`<id>.json`); `init` creates structured `v2` project metadata. |
| `registrar <id> "<text>"` | `decide <id> "<text>" --why "<r>"` | Adds stable IDs (`DEC-001`), required reason, tags, validated relative refs, and `--replaces <id>` history preservation. |
| `gerar <id> [--modo ...]` | `context <id> "<task>" [--max-chars N]` | Replaces full history dump with deterministic tag/term selection, match explanation, strict char cap without mid-decision cuts, and broken-ref warnings. |
| *(none)* | `check <id>` | Verifies reference existence and root containment without modifying files or reading file contents. |
| `importar` / `atualizar` / `contexto` | Preserved as-is | Legacy commands remain available to read/test `v1` data without rewriting old files. |

## Security Boundaries and Limitations

- **Read-only inspection:** Never writes to analyzed folders and never executes project code, hooks, or commands.
- **No content reading:** `init`, `decide`, `context`, and `check` only inspect directory names and path metadata (`lstat`/`realpath`), never file contents.
- **Blocked references:** Rejects absolute paths, `..` traversal, symlinks/junctions escaping the root, `.env*`, private keys (`.pem`, `.key`, `.p12`, `.pfx`, `.ssh/*`), and credential/secret filenames.
- **Untrusted text:** Stored text is sanitized inline and framed as untrusted data with heuristic warnings for instruction-like patterns. This does **not** guarantee absolute protection against prompt injection; human review remains required.

## Running Tests and Benchmark

```bash
node --test tests/legacy.test.mjs tests/poc-flow.test.mjs tests/poc-security.test.mjs
node tests/benchmark.mjs
```

## Language Evaluation Summary (Issue `#9` — Open)

| Criterion | Node.js (JS/TS) | Go | Python |
| --- | --- | --- | --- |
| Cross-platform distribution | Requires Node runtime or bundler/SEA | Single static binary per OS/arch | Requires Python runtime / venv / pipx |
| Startup speed | Moderate (~40–100 ms) | Very fast (~5–15 ms) | Moderate (~30–80 ms) |
| CLI & JSON ecosystem | Rich (`node:util`, `node:test`, npm) | Strong stdlib (`os`, `path`, `encoding/json`) | Strong stdlib (`argparse`, `pathlib`, `json`) |
| Contributor accessibility | Very high | Medium-high (simple syntax) | Very high |
| Maintenance cost | Low with zero deps; higher if npm grows | Very low (static typing, single binary, stdlib) | Low–medium (packaging/version friction) |

**Non-binding recommendation for `#9`:** Prefer **Go** for the definitive distributed CLI (single offline binary, fast startup, strong cross-platform path/symlink semantics, zero runtime installation for beginners), while keeping zero-dependency Node.js strictly for this reversible PoC until Issue `#9` is formally decided.

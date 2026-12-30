# FireSymbio · Stage 01B Validation (Efficiency, Relevance & Reliability)

[Português (Brasil)](poc-01b.pt-BR.md) | [Stage 01A Guide](poc-01a.md) | [ADR-0001 (Go)](adr/0001-implementation-language-go.md)

> **Experimental status:** Node.js PoC preserved as the functional reference before the Go transition. No public release yet.

## Additions in Stage 01B

### 1. Compact Context Output (`--compact`)

Detailed mode remains the default. Adding `--compact` reduces formatting overhead while preserving decision IDs, summaries, essential references, untrusted-data framing, broken-reference/injection alerts, and strict `--max-chars` enforcement without cutting decisions mid-way:

```bash
node firesymbio.mjs context loja "Corrigir confirmação do carrinho" --max-chars 1500 --compact
```

- Stored JSON files are never modified by `context` or `--compact`.
- Minimum valid `--max-chars` is `120` so the security notice is never silently truncated.

### 2. Per-Project Configurable Aliases (`alias` / `--no-aliases`)

Configure lightweight, project-local synonyms offline (no global dictionary, AI, or external APIs):

```bash
node firesymbio.mjs alias loja carrinho "cesta,cart"
node firesymbio.mjs alias loja rodape "footer"
node firesymbio.mjs context loja "Fix cart confirmation"
node firesymbio.mjs context loja "Fix cart confirmation" --no-aliases
```

- Aliases expand 1-hop within the same project only and score slightly below direct matches.
- Generic task action verbs (e.g. `validar`, `corrigir`, `fix`, `update`) are ignored during matching to avoid false positives.

### 3. Storage Reliability Hardening

- Atomic per-project lockfile (`<id>.json.lock` with `wx`) serializes concurrent writes (`decide`, `alias`, `init`) so parallel invocations do not lose updates or create duplicate IDs.
- Retryable atomic `rename` handles transient Windows file locks without corrupting existing data.
- Strict read validation detects corrupted JSON, malformed entries, and duplicate decision IDs without overwriting the broken file.

## Reproducing Stage 01B Tests and Benchmarks

```bash
# Full test suite (18 tests)
node --test tests/legacy.test.mjs tests/poc-flow.test.mjs tests/poc-security.test.mjs tests/poc-reliability.test.mjs tests/poc-relevance.test.mjs

# Scale benchmark (10, 50, 100, 500, 1,000 decisions; separates CLI startup vs. processing)
node tests/benchmark-scale.mjs

# Relevance benchmark (with vs. without project aliases across PT/EN/synonyms/ambiguities)
node tests/benchmark-relevance.mjs
```

> **Metric caveat:** Character counts do **not** equal LLM tokens and do not by themselves prove developer productivity gains.

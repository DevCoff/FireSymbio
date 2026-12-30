# Experiment FS-001 — Context Selection and Reduction

[Português (Brasil)](FS-001-context-selection.pt-BR.md)

- **Experiment ID:** `FS-001`
- **Baseline reference:** Branch `feature/initial-go-cli` (experimental Go core + Node.js reference prototype, commit `581414f`)
- **Independent validation status:** **Not yet independently replicated** (executed only on the project owner's Windows x64 workstation)

## 1. Problem

When transferring a task to an AI assistant, pasting a project's entire history or general decision log grows linearly with project size and includes decisions unrelated to the current task or already superseded.

## 2. Hypothesis

Offline, deterministic selection using normalized terms, tags, optional per-project 1-hop aliases, and an adaptive character budget (`--max-chars`) can keep output size bounded and exclude irrelevant or superseded decisions across 10 to 1,000 stored decisions without external APIs or models.

## 3. Methodology & Synthetic Data

- Deterministic synthetic stores (`loja-10`, `loja-50`, `loja-100`, `loja-500`, `loja-1000`) generated in isolated temporary directories (`FIRESYMBIO_HOME`), containing 2 expected active cart decisions (`DEC-002` replacing `DEC-001`, plus `DEC-003`) and remaining decisions spread across 12 unrelated domains (~10% superseded).
- Relevance dataset (`tests/benchmark-relevance.mjs`): 12 deterministic tasks spanning direct PT-BR, cross-language EN, synonyms, ambiguity, similar non-matching terms, superseded-only terms, and no-match tasks, measured with `--no-aliases` vs. 4 project-local aliases.
- OS resource comparison (`tests/benchmark-os-metrics.ps1`): identical Windows kernel counters (`psapi.dll!GetProcessMemoryInfo`: `PeakWorkingSetSize` and `PeakPagefileUsage`) for both `node.exe` and `firesymbio.exe`, separating cold run #1 from 11–15 warm runs (median & p95).

## 4. Environment

- **OS / Arch:** Windows x64 (`windows/amd64`)
- **Go:** `go1.27.5 windows/amd64` (`CGO_ENABLED=0`, zero external dependencies)
- **Node.js reference:** `v24.22.3` (zero external dependencies)

## 5. Reproduction Commands

```powershell
# Build Go binary locally (not committed to Git)
go build -o dist/firesymbio.exe ./cmd/firesymbio

# 1) Scale efficiency (10 to 1,000 decisions)
node tests/benchmark-scale.mjs

# 2) Alias relevance comparison (with vs. without aliases)
node tests/benchmark-relevance.mjs

# 3) Node.js vs. Go execution & parity
node tests/benchmark-node-vs-go.mjs

# 4) External OS memory (Peak Working Set / Commit) & cold vs. warm startup (Windows)
powershell -NoProfile -ExecutionPolicy Bypass -File tests/benchmark-os-metrics.ps1
```

## 6. Measured Results

> **Important metric caveats:** Character counts do **not** equal LLM tokens. Synthetic tests do **not** prove real-world developer productivity or AI answer quality.

### 6.1 Scale & Output Size (Task: `"Corrigir confirmação do carrinho"`, 2 expected decisions)

| Scale | Full history (chars / prec / irrel) | General Markdown (chars / prec / irrel) | Task-specific Markdown (chars / prec / irrel) | FireSymbio detailed (chars / prec / irrel) | FireSymbio `--compact` (chars / prec / irrel) |
| ---: | --- | --- | --- | --- | --- |
| 10 | 1,280 / 0.200 / 8 | 801 / 0.222 / 7 | **210** / 1.000 / 0 | 601 / 1.000 / 0 | 293 / 1.000 / 0 |
| 50 | 6,125 / 0.040 / 48 | 3,965 / 0.044 / 43 | **210** / 1.000 / 0 | 601 / 1.000 / 0 | 293 / 1.000 / 0 |
| 100 | 12,175 / 0.020 / 98 | 7,912 / 0.022 / 88 | **210** / 1.000 / 0 | 602 / 1.000 / 0 | 294 / 1.000 / 0 |
| 500 | 61,363 / 0.004 / 498 | 39,839 / 0.004 / 448 | **210** / 1.000 / 0 | 602 / 1.000 / 0 | 294 / 1.000 / 0 |
| 1,000 | 122,863 / 0.002 / 998 | 79,764 / 0.002 / 899 | **210** / 1.000 / 0 | 603 / 1.000 / 0 | 295 / 1.000 / 0 |

*(Recall was 1.000 and omissions were 0 across all rows above. Hand-curated task-specific Markdown remained smaller in raw characters because FireSymbio retains a mandatory untrusted-data security notice.)*

### 6.2 Relevance With vs. Without Project Aliases (12 synthetic tasks)

| Mode | Recovered | Irrelevant | Omissions | Precision | Recall |
| --- | :---: | ---: | ---: | ---: | ---: |
| Without aliases (`--no-aliases`) | 7 / 12 | 0 | 5 | 1.000 | 0.583 |
| With 4 project-local aliases | 12 / 12 | 0 | 0 | 1.000 | 1.000 |

### 6.3 Node.js vs. Go External OS Metrics (`psapi.dll!GetProcessMemoryInfo`)

| Scenario | Runtime | Cold run #1 | Warm med / p95 | OS Peak Working Set | OS Peak Commit |
| --- | --- | ---: | ---: | ---: | ---: |
| Startup (`--help`, 15 warm) | Node.js | 96.60 ms | 89.25 / 96.06 ms | 40.99 MB | 23.99 MB |
| | Go | 207.71 ms | 23.77 / 24.35 ms | 6.78 MB | 44.47 MB |
| 10 decisions (`context --compact`) | Node.js | 99.73 ms | 96.90 / 106.56 ms | 41.62 MB | 56.15 MB |
| | Go | 221.15 ms | 25.50 / 26.36 ms | 7.33 MB | 44.66 MB |
| 1,000 decisions (`context --compact`) | Node.js | 105.86 ms | 105.60 / 128.75 ms | 44.87 MB | 58.40 MB |
| | Go | 47.69 ms | 37.04 / 37.88 ms | 11.85 MB | 49.26 MB |

## 7. Limitations

- Synthetic fixtures are cleaner than noisy real repositories; recall in real codebases depends on tagging discipline and project aliases.
- Purely lexical matching misses unmapped synonyms or implicit intent.
- Reference checks verify path existence and root containment only, not whether a decision is still technically valid.
- Independent replication on Linux, macOS, and real codebases is still pending.

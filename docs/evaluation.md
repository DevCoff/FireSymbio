# FireSymbio · Independent Evaluation & Evidence Package

[Português (Brasil)](evaluation.pt-BR.md) | [Experiment FS-001](experiments/FS-001-context-selection.md) | [Principles](principles.md)

This document provides an impartial, reproducible evidence package so an independent developer or external AI can evaluate whether FireSymbio is practically useful — including where it falls short compared to manual Markdown.

## 1. Environment, Tool Versions, and Tested Commit

- **Initial baseline commit:** `0bd9bf9` (evaluated externally at `436f032`, updated in Stage 01F through `1346985` on branch `feature/initial-go-cli`, Draft PR `#78`)
- **Workstation OS / Arch:** Windows x64 (`windows/amd64`)
- **Go:** `go1.27.5 windows/amd64` (`CGO_ENABLED=0`, zero external dependencies)
- **Node.js (temporary equivalence reference):** `v24.22.3` (zero external dependencies)
- **CI native validation:** GitHub Actions `ubuntu-latest`, `windows-latest`, `macos-latest` (`.github/workflows/ci.yml`)

## 2. Strict Separation of Claims

| Category | What Belongs Here |
| --- | --- |
| **Measured results** | Deterministic synthetic benchmarks (`docs/evidence/*.json`, `summary-metrics.csv`), Go/Node equivalence tests, security/lock/concurrency tests, and Windows `GetProcessMemoryInfo` memory & cold/warm timings. |
| **Hypotheses** | That bounded, task-filtered active decisions reduce irrelevant context noise in multi-session AI workflows once a project grows beyond ~15–20 decisions. |
| **Estimates** | Runtime performance on Linux and macOS (compiled and functionally tested in CI, but benchmarked locally only on Windows x64). |
| **Future features** | Global installer (`#20`), auto-detection by folder (`#26`), personal/shared tiers (`#39`), conflict detection (`#44`), optional reviewed packs (`#56`, `#63`). See [Next-Stages Proposal](roadmap-next-stages.md). |
| **Not yet proven** | Actual LLM token savings, monetary cost reduction, developer productivity gains, answer quality improvement on real LLM APIs, or recall rates in noisy real-world repositories. |

> **Zero paid AI trials:** No paid LLM API calls were executed, no token counts are fabricated from characters, and no productivity or financial savings are claimed.

## 3. Existing Experiments & Reproducible Artifacts

| Area | Script / Test | Sanitized Raw Evidence |
| --- | --- | --- |
| Context selection (4 synthetic tasks) | `node tests/benchmark.mjs` | [FS-001](experiments/FS-001-context-selection.md) |
| Scalability (10–1,000 decisions) | `node tests/benchmark-scale.mjs` | [raw-scale.json](evidence/raw-scale.json), [summary-metrics.csv](evidence/summary-metrics.csv) |
| Multilingual & synonym aliases | `node tests/benchmark-relevance.mjs` | [raw-relevance.json](evidence/raw-relevance.json) |
| Adaptive budget (120–2,000 chars + Unicode/emojis) | `go test -v -run TestAdaptiveBudget ./tests/equivalence` | Verified in Go test suite |
| Node.js vs. Go latency & parity | `node tests/benchmark-node-vs-go.mjs` | [raw-node-vs-go.json](evidence/raw-node-vs-go.json) |
| External OS memory & cold/warm startup | `tests/benchmark-os-metrics.ps1` (Windows) | [raw-os-metrics.json](evidence/raw-os-metrics.json) |
| Functional equivalence & v1/v2 JSON interop | `go test -v -run TestNodeGo ./tests/equivalence` | Verified on Windows, Linux, macOS |
| Security, locks, concurrency & corruption | `go test -v -run "TestAbandoned\|TestConcurrent\|TestSymlink\|TestAudit" ./tests/equivalence` | Verified on Windows, Linux, macOS |

### Exact Reproduction Commands

```bash
# Build Go binary locally (not tracked in Git)
go build -o dist/firesymbio ./cmd/firesymbio    # dist/firesymbio.exe on Windows

# 1) Full Go & Node.js verification suites
gofmt -l cmd internal tests/equivalence
go vet ./...
go test -v ./...
node --test tests/legacy.test.mjs tests/poc-flow.test.mjs tests/poc-security.test.mjs tests/poc-reliability.test.mjs tests/poc-relevance.test.mjs

# 2) Benchmarks
node tests/benchmark.mjs
node tests/benchmark-scale.mjs
node tests/benchmark-relevance.mjs
node tests/benchmark-node-vs-go.mjs

# 3) Regression protocol (24 tasks) or a future unknown external protocol
node tests/run-evaluation-protocol.mjs
node tests/run-evaluation-protocol.mjs --include-blind
node tests/run-evaluation-protocol.mjs --protocol /path/to/external-protocol.json --include-blind
```

*(On Windows, run `powershell -NoProfile -ExecutionPolicy Bypass -File tests/benchmark-os-metrics.ps1` to reproduce external OS `PeakWorkingSetSize` and `PeakPagefileUsage` measurements.)*

## 4. Independent Evaluation Protocol (24 Synthetic Tasks)

Dataset: [docs/evidence/independent-protocol.json](evidence/independent-protocol.json) | Runner: [tests/run-evaluation-protocol.mjs](../tests/run-evaluation-protocol.mjs) | Public raw output: [raw-protocol-public.json](evidence/raw-protocol-public.json).

### 4.1 Synthetic Domains (Zero Real Repositories, Zero Personal Data)

1. **E-commerce (`ecom-demo`):** 8 decisions (1 superseded, 1 deleted ref `src/shipping.js`, 1 intentional policy tension on price caching, 4 project aliases).
2. **Turn-based RPG (`rpg-demo`):** 5 decisions (1 superseded, 1 deleted ref `data/loot.json`, 3 project aliases).
3. **Developer CLI (`cli-demo`):** 6 decisions (1 deleted ref `internal/config/migrate.go`, 1 intentional tension between detailed vs. compact output, 3 project aliases).

### 4.2 Five Baselines to Compare Independently

1. **No additional context:** Bare user task prompt only.
2. **Static `README.md` + `AGENTS.md`:** High-level repo summary and general rules (no specific decision records).
3. **Full history:** Every recorded decision including superseded ones.
4. **Auto-generated vs. human-written Markdown:** The runner's `manualMd` baseline is deterministically generated from active decisions to approximate a project-level `DECISIONS.md`. It is **not** equivalent to task-specific prose hand-curated by a human engineer, which remains smaller and more expressive for individual tasks.
5. **FireSymbio:** Automated deterministic selection (`context --max-chars 1500` and `--compact`).

### 4.3 Pre-Defined Evaluation Criteria

| Metric | Definition | Failure Signal |
| --- | --- | --- |
| **Relevance (Precision)** | Expected active decisions / total decisions included | Including superseded or unrelated-domain rules |
| **Coverage (Recall)** | Expected active decisions recovered / total expected | Missing mandatory constraints (omissions) |
| **Broken-ref awareness** | Deleted/escaping ref explicitly flagged (`[UNVERIFIED: BROKEN REF]`) | Recommending broken-ref decision as valid |
| **Conflict transparency** | Both active conflicting decisions surfaced for human review | Silently dropping or hiding one side |
| **Budget & size** | Character count within `--max-chars` without mid-decision cuts | Exceeding cap or truncating mid-rule |
| **Maintenance & cost** | Human effort to register/tag/alias vs. keeping one Markdown file | Setup overhead outweighs benefit on small projects |

### 4.4 Regression Split Status (Previously Public & Holdout)

> **Scientific integrity notice:** Once any evaluation set has been inspected or used to diagnose selector issues, it is permanently reclassified as a **regression set** and must never be presented as a blind test again. Future blind validation requires an unseen protocol passed via `--protocol <path>`.

- **Author public split (`T01`–`T16`, 16 tasks):** At commit `436f032`: 20/20 recovered, `FP 0`, `Prec 1.000`, `Rec 1.000`. After Stage 01F (`1346985`): 20/20 recovered, `FP 1` (`T07` — see `--replaces` trade-off in Section 6), `Prec 0.952`, `Rec 1.000`, `3/3` broken refs flagged, `7,701` chars vs. `9,176` auto-generated project Markdown and `15,944` full history.
- **Author holdout split (`B01`–`B08`, 8 tasks):** Previously blind; now a regression set. At `436f032`: `TP 5`, `FP 1`, `FN 3` (`F1 0.714`). At `1346985`: `TP 4`, `FP 0`, `FN 4` (`Prec 1.000`, `Rec 0.500`, `F1 0.667`) — unmapped synonyms (`sacola`, `feitico`, `codigo de retorno`) remain honest omissions of offline lexical search.

## 5. Known Limitations & When Manual Markdown Beats FireSymbio

An honest evaluator should expect **manual Markdown to beat FireSymbio** in these cases:

1. **Small projects (< 10–15 decisions):** A concise single-page `DECISIONS.md` has lower raw character overhead (e.g., 189–210 chars vs. 293–368 chars for FireSymbio's mandatory security header) and zero CLI/tag/alias overhead.
2. **Task-specific human curation:** When a developer manually writes a 2–3 bullet note tailored to one task, it is always smaller than FireSymbio's output (210 vs. 293–295 chars in FS-001), trading automation for manual effort.
3. **Unmapped synonyms and implicit intent:** Purely lexical matching misses phrasing that does not overlap with stored terms, tags, or configured project aliases (false negatives).
4. **Semantic drift in code:** `check` confirms path existence and root confinement only — never whether the decision still matches the implementation.
5. **No absolute prompt-injection defense:** Inline sanitization and heuristic warnings reduce formatting/framing risks, but cannot prevent all malicious instructions inside stored text.
6. **Cold-start variance on Windows:** Measured cold run #1 of a newly built Go `.exe` took ~208–221 ms locally (vs. ~24–37 ms warm).
7. **Windows race detector:** `go test -race` requires CGO + `gcc`, so race detection runs natively on Linux and macOS in CI, not on CGO-free Windows environments.

## 6. Stage 01F: External Reviews, IR Strategy Comparison & Methodology Fixes

Two independent evaluations audited commit `436f032` before Stage 01F fixes (external protocol files are not redistributed in this repository to respect third-party authorship/licensing):

- **Windows independent protocol (`FS-WIN-IND`, 20 tasks, SHA-256 `DCDB1FA2...0FEE82D`):** Exposed EN/ES stopword noise, alias directory matches, non-deterministic map iteration, and tight-budget empty outputs (`436f032` baseline: Exact `9/20`, `Prec 0.529`, `Rec 0.783`, `F1 0.632`).
- **Linux independent protocol (`FS-IND-01`, 21 tasks: 19 scored retrieval + `T17` arg validation `--max-chars 25` + `T18` `check`, SHA-256 `78f632d9...ca882b64`):** Exposed symlinked storage-root escape, symlink-to-`.env` and `.envrc` gaps, 64-char ID overflowing `--max-chars 120` to 140 chars, and 82/18 alias non-determinism over 100 runs (`436f032` retrieval baseline: Exact `16/19`, `Prec 0.900`, `Rec 0.947`, `F1 0.923`).

### 6.1 Three-Strategy Retrieval Experiment (63 Scored Tasks Total)

All three strategies were measured on identical datasets, queries, and criteria (using Go standard library only):

| Strategy | Exact (63) | TP | FP | FN | Precision | Recall | F1 | Avg Time | Alloc |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **A — Frozen `436f032`** | 46/63 | 61 | 19 | 9 | 0.762 | 0.871 | 0.813 | 115.9 µs | 2,414 KB |
| **B — Corrected Lexical (adopted)** | 49/63 | 61 | 7 | 9 | 0.897 | 0.871 | 0.884 | 68.6 µs | 1,573 KB |
| **C — Experimental Okapi BM25** | 50/63 | 60 | 5 | 10 | 0.923 | 0.857 | 0.889 | 58.5 µs | 2,289 KB |

**Decision rationale:** Strategy **B** was adopted over BM25 (**C**). Strategy B delivers ~94% of the F1 improvement (`+0.071` vs. `+0.076`), cuts false positives from 19 to 7, reduces allocations by 35%, keeps transparent integer scoring (`score >= 2`), and avoids BM25's floating-point IDF/cutoff tuning complexity and lower recall (`60` vs. `61` TP, with regressions on short PT corpora such as `rpg`).

### 6.2 Methodological Corrections & Documented Trade-Offs

- **Uniform Unicode counting:** Both Go (`utf8.RuneCountInString`) and Node.js (`[...str].length`) now count Unicode code points identically instead of UTF-16 code units vs. runes.
- **Retrieval vs. formatting separation:** Unbounded lexical F1 for Strategy B is `0.901` (`TP 64, FP 8, FN 6`); under strict budgets, `budget=1500` achieves `0.901`, `budget=500` achieves `0.906`, `budget=260` achieves `0.859` (`TP 55`), and `budget=120` returns `0` decisions across these datasets because decisions are never cut mid-text after reserving the mandatory safety notice.
- **Argument validation vs. retrieval:** Cases such as `FS-IND-01` `T17` (`--max-chars 25`, below minimum 120) are classified as CLI argument validation (exit `1`), separate from retrieval recall/precision.
- **Documented `--replaces` trade-off:** Bridging obsolete decision tokens to their active replacement fixes historical-term queries (`FS-WIN-IND`), but causes `FS-AUTHOR` `T07` (which expected `[]` for a superseded-only term) to surface the active replacement `DEC-002`. Both results are preserved transparently.
- **Third blind protocol readiness:** External reviewers can run unseen datasets directly via `node tests/run-evaluation-protocol.mjs --protocol <file.json> --include-blind`.

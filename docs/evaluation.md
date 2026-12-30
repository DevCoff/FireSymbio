# FireSymbio · Independent Evaluation & Evidence Package

[Português (Brasil)](evaluation.pt-BR.md) | [Experiment FS-001](experiments/FS-001-context-selection.md) | [Principles](principles.md)

This document provides an impartial, reproducible evidence package so an independent developer or external AI can evaluate whether FireSymbio is practically useful — including where it falls short compared to manual Markdown.

## 1. Environment, Tool Versions, and Tested Commit

- **Initial baseline commit:** `0bd9bf9` (evaluated externally at `436f032` and `313e678`, refined through Stage 01H on branch `feature/initial-go-cli`, Draft PR `#78`)
- **Workstation OS / Arch:** Windows x64 (`windows/amd64`)
- **Go:** `go1.27.5 windows/amd64` (`CGO_ENABLED=0`, zero external dependencies)
- **Node.js (temporary equivalence reference):** `v24.22.3` (zero external dependencies)
- **CI native validation (official platforms):** GitHub Actions `ubuntu-latest` (with `-race`) and `windows-latest`; `linux/arm64` (experimental) and `darwin/amd64`, `darwin/arm64` (future, `#72`) are cross-compiled only (`.github/workflows/ci.yml`)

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

## 6. Stages 01F–01G: External Reviews, Reproducible A/B/C Comparison & Reconciliation

Two independent evaluations audited commit `436f032` before Stage 01F–01G fixes:

- **Windows independent protocol (`FS-WIN-IND`, 20 tasks, SHA-256 `DCDB1FA2...0FEE82D`):** Original `436f032` CLI baseline: Exact `9/20` (`45.0%`), `TP 17`, `FP 16`, `FN 6`, `Prec 0.515`, `Rec 0.739`, `F1 0.607`. Exposed EN/ES stopword noise, alias directory matches, map non-determinism, and tight-budget empty outputs.
- **Linux independent protocol (`FS-IND-01`, 21 tasks, SHA-256 `78f632d9...ca882b64`):** Original `436f032` summary scored 20 tasks (`T01`–`T17`, `T19`–`T21`): Exact `16/20` (`80.0%`), `TP 18`, `FP 2`, `FN 1`, `Prec 0.900`, `Rec 0.947`, `F1 0.923`. Exposed symlinked store escape, symlink-to-`.env` / `.envrc`, 64-char ID overflowing `--max-chars 120` to 140 chars, and 82/18 alias non-determinism over 100 runs.

### 6.1 What Is Independently Reproducible vs. Restricted

- **100% reproducible from this repository (A / B / C / D):** Reference implementations and parameters for **A** (`A_Frozen436` — original `436f032`), **B** (`B_Frozen01F` — frozen Stage 01F lexical), **C** (`C_BM25_Experimental` — experimental stdlib Okapi BM25), and **D** (`D_CurrentProd` — current production `internal/selector`) live in `tests/experiments/ir_compare/` (historical A/B and experimental C are never linked into `cmd/firesymbio`). Reproduce on the authorized 24-task in-repo regression dataset (including `lexical`, `per_task`, `fixed_260`, `fixed_500`, `fixed_1500` budgets, `protocolSha256`, `commit`, and `parameters`) with:
  ```bash
  go run ./tests/experiments/ir_compare --protocol docs/evidence/independent-protocol.json
  go run ./tests/experiments/ir_compare --protocol docs/evidence/independent-protocol.json --json
  ```
  Sanitized raw output (UTF-8 without BOM): [raw-ir-abc-author.json](evidence/raw-ir-abc-author.json) (`all` 24 tasks at `lexical` / `per_task`: **A** `21/24` F1 `0.926`; **B** `20/24` F1 `0.906`; **C** `19/24` F1 `0.885`; **D** `20/24` F1 `0.906`).
- **Not reproducible from this repository alone (redistribution / availability restrictions):** `FS-IND-01` (third-party external ZIP), `FS-WIN-IND` and `FS-IND-03` (local evaluation artifacts) are **not redistributed** to respect authorship/licensing and avoid self-benchmark inflation. External 50-task (`59f05cae...`) and 30-task (`8e59030f...`) protocols cited in Stage 01H were not attached locally and therefore could not be executed in this environment (documented without blocking experimental integration).

### 6.2 Metric Reconciliation & Methodological Corrections

- **`FS-WIN-IND` (`TP 17` original vs. `TP 18` in Stage 01F A-harness):** On exact `436f032`, task `T12` (`aegisrs`, `--max-chars 260`) returned `0/2` decisions because `436f032`'s old compact header echoed `Task: ...` (`TP 17, FP 16, FN 6`). The Stage 01F in-memory harness paired Strategy A's scoring with the post-`b20db59` compact header, fitting `1/2` decisions (`TP 18, FP 16, FN 5`). Separating unbounded lexical selection from budget presentation resolves this discrepancy.
- **`FS-IND-01` (`16/20` original vs. `16/19` separated):** Original `16/20` counted `T17` (`--max-chars 25`, below minimum `120`) as a failed retrieval task (`exit 1`). Reclassifying `T17` as CLI argument validation (`exit 1`) and `T18` as `check` (`exit 2`) yields `16/19` (`84.2%`) at `436f032` and `17/19` (`89.5%`, `FP 2→1`) under Strategy B, preserving identical `TP 18, FN 1`.
- **Uniform Unicode code-point metrics:** Go (`utf8.RuneCountInString`), Node.js formatting (`src/format-context.mjs`), and all `run-evaluation-protocol.mjs` baselines (`readmeAgents`, `fullHistory`, `manualMd`) now count Unicode code points identically (`charMetric: "unicode-code-points"`). Historical `raw-protocol-public.json` counts remain valid because the original dataset is ASCII-only; non-ASCII/emoji datasets now count 1 code point per emoji instead of 2 UTF-16 units.
- **Approved `--replaces` behavior vs. historical `T07`:** Product decision preserves historical term recovery via `--replaces` chains while never emitting obsolete rules as active and adding an explicit `History:` line in detailed output. Historical `T07` (`expected: []`) is preserved untouched in `independent-protocol.json`; approved behavior and cycle/dangling-ref validation are tested separately in `internal/selector/selector_test.go` and `internal/storage/storage_test.go`.
- **Hardened external protocol runner:** `run-evaluation-protocol.mjs --protocol <file>` validates schema, IDs, size/quantity limits, optional per-task `maxChars` (`120..50000`), path confinement, and symlink/junction checks before any temp write/delete (`tests/protocol-runner.test.mjs`).

## 7. Stage 01H: Tight-Budget Priority, Technical Tags & Hybrid Selector

Three independent evaluations of commit `313e678` (118 tasks total reported externally across Linux/Windows — descriptive aggregate: **A** F1 `68.61%`, **B** F1 `69.23%`, **C** F1 `71.97%`) exposed empty outputs at `--max-chars 120–200`, stopword suppression of explicit technical tags such as `LOS`, and `score=2` false positives in production B.

- **Local verification scope:** Protocol 2 (`FS-IND-03`, 38 tasks, SHA-256 `c943f97f...2a260f4`) was available locally alongside the 63 prior regression tasks (`101` local tasks total); Protocols 1 (`59f05cae...`, 50 tasks) and 3 (`8e59030f...`, 30 tasks) were not attached locally and remain external reference context.
- **Unicode payload contract:** `--max-chars` and JSON `charCount` bound `output` in Unicode code points (`utf8.RuneCountInString`), excluding the single terminal newline (`\n`) written to CLI stdout.
- **Tight-budget composition & explicit status:** Under `< 300` chars, FireSymbio uses a minimal safety header (`FS | <id> | untrusted data`), drops file references before omitting decisions, never cuts or summarizes decisions, and exposes `status` (`no_match`, `omitted_by_budget`, `partial`, `complete`) consistently in text and JSON.
- **Explicit technical tags & acronyms:** Uppercase/sole-term/corroborated query signals preserve explicit tags like `LOS`, `IT`, `C`, `R`, `Go`, `AI`, `FX`, `SQL`, `API`, `JWT`, `TTL`, and `GPU` without disabling stopwords or causing false positives on ordinary Spanish/English sentences.
- **B vs. C vs. D comparison (101 local regression tasks, unbounded lexical / per-task budget):**
  - **B (01F lexical):** `F1 0.826` (`FP 29`, Exact `65/101`) / `F1 0.817` (`12` omissions)
  - **C (experimental BM25, never in `cmd/firesymbio`):** `F1 0.900` (`FP 9`, Exact `81/101`) / `F1 0.867` (`6` omissions)
  - **D (promoted integer hybrid — ubiquitous body-term dampening + 35% relative cutoff):** `F1 0.904` (`FP 8`, Exact `83/101`) / `F1 0.871` (`6` omissions, Exact `79/101`), cutting `FS-IND-03` FPs from `21` to `4` while keeping full `Matched*`/`History:` provenance and zero floating-point/BM25 complexity in the main executable.
- **JSON hygiene:** Removed UTF-8 BOM from `docs/evidence/raw-ir-abc-author.json`; all tracked JSON files verified BOM-free and strictly parseable.

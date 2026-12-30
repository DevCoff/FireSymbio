# FireSymbio · Stage 01D Audit, CLI UX & Adaptive Budget

[Português (Brasil)](poc-01d.pt-BR.md) | [Go Guide](go-guide.md) | [Next-Stages Proposal](roadmap-next-stages.md)

## Intentional Go Core Improvements (Stage 01D)

The Node.js prototype (`firesymbio.mjs`) was intentionally left untouched as a historical baseline. The Go core adds:

1. **Adaptive textual budget (`context --max-chars`):**
   - Uses detailed output when all matched decisions fit.
   - Automatically adapts to compact output when detailed output would omit decisions and compact fits more decisions (e.g., 3/3 decisions at `--max-chars 300`, where non-adaptive detailed mode delivered 0/3).
   - Never cuts a decision mid-way, never exceeds `--max-chars`, preserves IDs, deterministic order, security notice, explicit `--compact`, and JSON schema keys.
2. **Improved CLI help & localization (`--help`, `<cmd> --help`, `--lang en|pt-BR`):**
   - Main `--help` separates primary commands from legacy v0.2.0 commands with concrete examples.
   - Per-command help works for `init`, `decide`, `context`, `alias`, and `check`.
   - Centralized translatable messages live in `internal/i18n/`; command names, IDs, paths, decision contents, and JSON contracts remain untranslated.
3. **Reliability audit fixes:**
   - Enforced `MaxStoreFileBytes` (10 MiB) on **writes** as well as reads.
   - Closed a Go JSON unmarshaling gap by rejecting externally corrupted decisions with empty/missing `decision` or `why`, invalid `rootPath`, or active decisions carrying `supersededBy`.
   - Sanitized Unicode line/paragraph separators (`\u2028`, `\u2029`) and embedded BOM (`\uFEFF`) in inline text.
4. **Corrected OS memory & cold/warm startup metrics (`tests/benchmark-os-metrics.ps1`):**
   - Uses the exact same Windows kernel counters (`psapi.dll!GetProcessMemoryInfo`: `PeakWorkingSetSize` and `PeakPagefileUsage`) for both Node.js and Go, separating cold run #1 from warm runs.

# FS-004 · Which fields matter in a handoff?

[Português (Brasil)](FS-004-fields.pt-BR.md) · [Inputs and scripts](../../tests/experiments/fs004/) · [Evidence](../evidence/fs-004/)

With `handoff --no-paths`, Qwen2.5-0.5B-Instruct Q4_K_M got the same questions right as with full output in both sets. It used 7.1% fewer input tokens on the new questions and 6.3% fewer on the regression set. Use the full default to review paths. When the reader only needs decisions and reasons, `--no-paths` keeps both and still reports unverified references. Review free text for paths before sharing.

| Format | New correct | Input tokens | Previous correct | Input tokens |
| --- | ---: | ---: | ---: | ---: |
| Full | 13/16 | 3084 | 8/12 | 2257 |
| Without paths | 13/16 | 2865 | 8/12 | 2115 |
| Without reasons | 13/16 | 2808 | 6/12 | 2063 |
| Neither field, original heading | 12/16 | 2589 | 6/12 | 1921 |
| Compact | 10/16 | 2365 | 4/12 | 1753 |

On the new questions compact gained two correct choices and lost five relative to full. Removing reasons alone preserved the score on the new questions but lost two previous answers. We selected the path-only option after inspecting the new results. The regression set reuses the full and compact observations from [FS-003](FS-003-compact.md) and adds 36 new predictions. We report the two sets separately.

## What we held constant

We froze the two fictional projects, their eight rules each, the questions and the balanced answer key in `38d69f3` before scoring. Twelve questions use one decision and four use two. Only the question went to the selector. It recovered all 20 required decisions without extras, within the default budget. We rejected changes in the order or content of the decisions between formats.

We removed only the labeled lines from verified Portuguese packets. The full heading stayed fixed for the first four formats. Comparing the fourth with compact isolates the shorter heading and removal of the active-decisions label together. The CLI emits full and compact directly. After the initial run, we added `--no-paths` and checked byte-for-byte agreement with the path removal on all 28 scored questions. Removing only reasons or removing both fields under the original heading remains experimental.

Each response was the highest-logit letter among A–D, with a fresh model context. Input tokens cover the entire prompt, including the repeated question and options, excluding the answer. The questions use short factual rules, the authors knew the rules, and the choices force an answer. These numbers cannot establish equivalence for other models, open-ended tasks, code changes or questions requiring justification or file locations.

## Reproduce from the repository root

Python 3.11+ can verify the recorded rows, logits, totals and paired changes. Regenerating the 80 new texts requires Go 1.27. The collector checks all three CLI formats using temporary empty files and an isolated store.

```bash
P=tests/experiments/fs004
python3 -B "$P/test_fs004.py"
python3 -B "$P/summarize.py"
go build -o dist/firesymbio ./cmd/firesymbio
python3 -B "$P/collect.py" dist/firesymbio > dist/packets-004.jsonl
```

For optional offline inference, set `MODEL` to the local GGUF file and use the [pinned FS-002 runtime](../../tests/experiments/pilot/README.md). Small numerical differences can change close choices.

```bash
D=$(mktemp -d)
python3 -B "$P/collect.py" dist/firesymbio --model "$MODEL" > "$D/fresh.jsonl"
python3 -B "$P/replay.py" "$MODEL" > "$D/regression.jsonl"
python3 -B "$P/summarize.py" "$D"
```

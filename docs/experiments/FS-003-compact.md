# FS-003 · Local phrases and compact handoff

[Português (Brasil)](FS-003-compact.pt-BR.md) · [Inputs and scripts](../../tests/experiments/fs003/) · [Recorded runs](../evidence/fs-003/)

The revised selector retrieved the exact set of rules on **12 of 12** questions, up from 8. The local model answered 8 correctly with full output and 4 with compact output. Keep full output as the default. Use `--compact` when space is limited and check the underlying decisions before acting.

| CLI and format | Exact sets | Rules found | Correct answers | Packet characters | Input tokens |
| --- | ---: | ---: | ---: | ---: | ---: |
| Previous full, `dfdd1e8` | 8/12 | 10/14 | 7/12 | 3317 | 2093 |
| Revised full | 12/12 | 14/14 | 8/12 | 3813 | 2257 |
| Revised compact | 12/12 | 14/14 | 4/12 | 2131 | 1753 |

No extra rules were retrieved. All modes returned empty selections for four additional controls with only part of a phrase or a changed word order. These controls are excluded from the answer and size totals.

## What changed

- We registered the same aliases in each fresh store. Phrase matching now preserves word boundaries and order. A distinctive synonym in a decision statement can qualify without a matching tag. The new selector recovered the second rule in both paired questions, a phrase tag in the library scenario and a summary term in the workshop scenario.
- Both new formats returned identical IDs on all 16 inputs. Compact packets omit reasons and verified paths while keeping warnings. They used 44.1% fewer characters and 22.3% fewer full-prompt tokens than the new full format. Full prompts grew by 164 tokens overall compared with the previous version, which omitted four rules.
- Separately, replaying [FS-002](FS-002-handoff.md) on the same five checkouts reproduced all 20 default packets and passed 25 reference checks. Registration added PHP in p1 and `Readme.md` in p3. A Linux trace showed directory opens and metadata checks with no observed project file opens or network calls. Metadata for 926 entries excluding `.git` was unchanged.

## Method and limits

The two fictional projects have five rules and five explicit aliases each. The questions, controls and key were fixed in `a34b52a` before implementation. They target the proposed behavior and were written with knowledge of the rules. This is a small diagnostic sample. It cannot establish general accuracy or coding productivity. Treat it as a regression set going forward.

Selection received only the question. We generated each packet twice and required identical output. The optional offline model was Qwen2.5-0.5B-Instruct Q4_K_M with the same prompt and runner as FS-002. Each question was scored independently by the highest logit among A–D with no abstention. Token counts cover the full prompt including the repeated question and options, excluding the answer. Packet characters exclude the trailing newline. The format changes several fields together, so this run cannot isolate the cause of the accuracy difference.

## Reproduction

From the repository root with Python 3.11+, check the rows and totals without installing a model. This verifies choices against recorded logits. Recounting tokens requires the tokenizer.

```bash
P=tests/experiments/fs003
python3 -B "$P/test_fs003.py"
python3 -B "$P/summarize.py"
```

With Go 1.27 and a clone containing the base commit, build both versions. Use a new temporary directory outside any analyzed project. Leave out `--model` to collect selections and text only. For a scored run, first set `MODEL` to the local GGUF path and follow the [FS-002 runtime instructions](../../tests/experiments/pilot/README.md). Small numerical differences can change choices.

```bash
D=$(mktemp -d)
mkdir "$D/base"
git archive dfdd1e8 | tar -x -C "$D/base"
(cd "$D/base" && go build -o "$D/previous" ./cmd/firesymbio)
go build -o "$D/current" ./cmd/firesymbio
python3 -B "$P/measure.py" "$D/previous" --model "$MODEL" > "$D/baseline.jsonl"
python3 -B "$P/measure.py" "$D/current" --model "$MODEL" > "$D/full.jsonl"
python3 -B "$P/measure.py" "$D/current" --compact --model "$MODEL" > "$D/compact.jsonl"
python3 -B "$P/summarize.py" "$D"
```

# FS-002 · Context handoff across five projects

[Português (Brasil)](FS-002-handoff.pt-BR.md) · [Reproduction](../../tests/experiments/pilot/README.md) · [Protocol](../../tests/experiments/pilot/protocol.md)

## Results

On 20 multiple-choice questions, local Qwen2.5-0.5B-Instruct Q4_K_M answered **13** correctly with automatic handoff, **11** with the fixed Markdown note and **6** without additional context.

| Condition | Correct | Context characters | Total input tokens |
| --- | ---: | ---: | ---: |
| No extra context | 6/20 | 0 | 1806 |
| Per-project Markdown | 11/20 | 3008 | 2874 |
| FireSymbio handoff | 13/20 | 6098 | 3684 |

In paired comparisons, only handoff was correct on 5 questions and only Markdown on 3. On the remaining 12, both were correct or both were wrong. The model chose the highest-logit letter among four options with no abstention. Token counts include instructions, question and options. The packet repeats the question and includes warnings, rationale and paths where applicable.

## Design and limits

We ran the Go CLI at `b42e50f` on Linux amd64 against five read-only public checkouts. The 25 paths are real. The five rules per profile, tasks and Portuguese notes were created for this pilot. Each project's separately authored note contains all five rules in brief. We did not measure human effort. Each condition used the same 20 questions once, without chat history. Automatic selection received only the question.

| Question type | Exact sets | Decisions retrieved |
| --- | ---: | ---: |
| Direct | 5/5 | 5/5 |
| Paraphrase | 2/5 | 2/5 |
| Two rules | 5/5 | 10/10 |
| Indirect | 1/5 | 1/5 |

The selector matched 13 sets exactly with 18 true positives, zero false positives and seven misses. Precision was 100% and recall 72%. No miss was caused by the 1500-character limit. In p2, a question about an animal representing an adversary missed the rule about an enemy. A separate follow-up with known IDs recovered all seven misses and did not contribute to the model score.

The 13 correct answers are distinct from the 13 exact selections. With handoff the model answered 10 of 13 correctly when the set was exact and 3 of 7 when a rule was missing. Its prompts used 28.2% more input tokens than the fixed note.

## Operational observations

- Five projects shared an isolated temporary store. All 25 references passed `check`. Three runs per task produced identical packets. Local median time across 60 untraced calls was 5.9 ms including CLI startup and excluding inference.
- In a separate collection, `strace` recorded five project directory opens, zero project file opens and no network calls. Metadata for 926 entries excluding `.git` showed no observed changes.
- p1 signaled Python and Docker but missed PHP without a root `composer.json`. p2 and p3 signaled Node.js. The p3 guide `Readme.md` did not match `README.md`. p4 signaled Python and p5 Go. Root signals are incomplete.
- Empty-file trees reproduced the same packets. Public artifacts omit original checkouts and local paths. Empty files do not reproduce root discovery or timing.

This dataset has been inspected and is now a regression set. A single small model, forced choices and five rules per project cannot establish productivity, coding quality or behavior on other models. Test domain aliases and longer notes on fresh tasks before changing selection.

[Packets and timings](../evidence/fs-002/packets.json) · [Choices and logits](../evidence/fs-002/predictions.jsonl) · [Totals](../evidence/fs-002/summary.json)

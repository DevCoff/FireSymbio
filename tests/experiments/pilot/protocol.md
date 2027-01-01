# FS-002 · Stage 02D

Freeze the three inputs before inspecting any answer. Treat later use as regression.
All project policies are fictitious. Each profile has five independent active decisions.
Use four tasks per profile in file order. The expected IDs are one-based, in decision order.
A direct question and a paraphrase require one decision each, a pair requires two, and
an indirect question requires one. The answer key uses each letter five times.

1. Baselines are an empty context and the matching fixed, separately authored section
   of manual.md. Both get the exact same question and options as the CLI condition.
2. Use the question alone to select with handoff in pt-BR, automatic mode, 1,500
   Unicode code points, no pending items or aliases. Do not pass the options or key
   to the selector. Require identical output across three runs. Time the process
   including startup. Verify all five roots and references before scoring.
3. Use local Qwen2.5-0.5B-Instruct Q4_K_M, ChatML, no chat history or tools. Choose
   the most likely next token among A/B/C/D. This forces a guess. No retries.
4. Report exact answers out of 20, full prompt tokens, context characters, selection
   TP/FP/FN, exact sets and latency. Compare paired outcomes. No minimum improvement
   is assumed. Do not extrapolate to code quality, cost, or productivity.

# FS-002 · Offline pilot

[Português (Brasil)](README.pt-BR.md) · [Design](protocol.md) · [Results](../../../docs/experiments/FS-002-handoff.md)

This optional Python 3.11+ experiment is separate from the Go CLI. It uses only the standard library unless you choose to run model inference. The scripts do not fetch files or call an AI service. Start at the repository root.

## Check the recorded results

```bash
P=tests/experiments/pilot
E=docs/evidence/fs-002
python3 -B "$P/test_pilot.py"
python3 -B "$P/summarize.py" "$E/packets.json" "$E/predictions.jsonl"
```

The collector verifies the checksums of the questions, decisions and fixed Markdown sections after normalizing line endings to LF. Each section was written separately for this comparison. It is shared across a project's four questions. The model never receives the answer key or expected IDs.

## Recreate the packets without the original projects

```bash
go build -o dist/firesymbio ./cmd/firesymbio
python3 -B "$P/collect.py" dist/firesymbio > dist/packets.json
```

This creates empty files at the relative reference paths in temporary, isolated project trees. It reproduces packet text and selected IDs. Root discovery and timings will differ. To rerun discovery on real checkouts, append the five pre-existing root paths in p1–p5 order to the command before redirecting stdout. Use a trusted binary and keep the working directory, temporary directory and output outside the five projects. Only use local folders authorized for read-only analysis. Review metadata before sharing it.

## Optional model run

Provide a local copy of [Qwen2.5-0.5B-Instruct Q4_K_M](https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF) and an isolated Python environment with `llama-cpp-python==0.3.9`. The script checks the GGUF hash. The original run used Python 3.12.14, NumPy 2.3.5 and a Linux CPU build with two threads. Model weights and dependencies are not distributed here.

```bash
python3 -B "$P/score.py" /path/to/qwen2.5-0.5b-instruct-q4_k_m.gguf dist/packets.json > dist/predictions.jsonl
python3 -B "$P/summarize.py" dist/packets.json dist/predictions.jsonl
```

The scorer resets the model between prompts. It requests only final logits, accessed through a private interface of the pinned binding. Verify the API before upgrading. Small numerical differences can flip close choices. Token counts include the full ChatML prompt, including the repeated question in the handoff condition, and exclude the answer. The empty condition keeps the common template. The CLI never uses the model.

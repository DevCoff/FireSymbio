# SPDX-License-Identifier: MPL-2.0
"""Optional offline forced-choice benchmark. No model or runtime is downloaded."""
import argparse
import hashlib
import json
import math
from contextlib import closing
from pathlib import Path

import llama_cpp

MODEL_SHA = "74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db"
LETTERS = "ABCD"


def prompt(task, context):
    options = "\n".join(f"{k}) {task[k]}" for k in LETTERS)
    return (
        "<|im_start|>system\nEscolha a alternativa correta segundo as regras do projeto. "
        "Responda com apenas uma letra: A, B, C ou D.<|im_end|>\n"
        f"<|im_start|>user\nContexto:\n{context}\n\nPergunta: {task['task']}\n"
        f"{options}<|im_end|>\n<|im_start|>assistant\n"
    )


def predict(model, task, context, choices):
    tokens = model.tokenize(prompt(task, context).encode(), add_bos=False, special=True)
    if len(tokens) > model.n_ctx():
        raise ValueError("Prompt would be truncated")
    model.reset()
    model.eval(tokens)
    # With logits_all=False this binding exposes only the final row via get_logits.
    row = model._ctx.get_logits()
    scores = {k: float(row[v]) for k, v in choices.items()}
    if not all(map(math.isfinite, scores.values())):
        raise ValueError("Non-finite logit")
    return {"choice": max(scores, key=scores.get), "tokens": len(tokens),
            "chars": len(context), "logits": scores}


def evaluate(model, tasks):
    choices = {}
    for k in LETTERS:
        token, = model.tokenize(k.encode(), add_bos=False)
        choices[k] = token
    for task in tasks:
        for method, text in (("empty", ""), ("manual", task["manual"]), ("handoff", task["handoff"])):
            result = predict(model, task, text, choices)
            yield {"project": task["project"], "kind": task["kind"], "method": method,
                   "answer": task["answer"], **result}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("model", type=Path)
    parser.add_argument("packets", type=Path)
    args = parser.parse_args()
    if llama_cpp.__version__ != "0.3.9":
        parser.error("Use llama-cpp-python 0.3.9 for the pinned logits interface")
    with args.model.open("rb") as stream:
        if hashlib.file_digest(stream, "sha256").hexdigest() != MODEL_SHA:
            parser.error("Unexpected GGUF checksum")
    tasks = json.loads(args.packets.read_text(encoding="utf-8"))["tasks"]
    with closing(llama_cpp.Llama(model_path=str(args.model), n_ctx=1024, n_batch=512,
                         n_threads=2, n_threads_batch=2, seed=42, verbose=False)) as model:
        for row in evaluate(model, tasks):
            print(json.dumps(row, allow_nan=False), flush=True)


if __name__ == "__main__":
    main()

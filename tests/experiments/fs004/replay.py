# SPDX-License-Identifier: MPL-2.0
"""Repeat field ablation on the 12 scored FS-003 cases. Reuse their two recorded endpoints."""
import argparse
import json
import sys
from pathlib import Path

from collect import HERE, MODES, variants

sys.path.insert(0, str(HERE.parent / "fs003"))
from measure import inputs, scorer

PREVIOUS = HERE.parents[2] / "docs/evidence/fs-003"


def pairs():
    rules, tasks = inputs()
    endpoints = []
    for mode in ("full", "compact"):
        with (PREVIOUS / (mode + ".jsonl")).open(encoding="utf-8") as stream:
            endpoints.append([json.loads(line) for line in stream])
    for i, (task, full, compact) in enumerate(zip(tasks, *endpoints, strict=True), 1):
        if not task["answer"]:
            continue
        packets = variants(full["packet"], compact["packet"], task, rules)
        yield i, task, packets, {"full": full, "compact": compact}


def run(model_path):
    samples = list(pairs())
    model, predict = scorer(model_path)
    try:
        for i, task, packets, endpoints in samples:
            for mode in MODES:
                row = dict(question=i, mode=mode, packet=packets[mode])
                if mode in endpoints:
                    row.update({k: endpoints[mode][k] for k in ("choice", "tokens", "chars", "logits")})
                else:
                    prompt = {k: task[k] for k in ("task", "A", "B", "C", "D")}
                    row.update(predict(prompt, row["packet"]))
                print(json.dumps(row, ensure_ascii=False, allow_nan=False), flush=True)
    finally:
        model.close()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("model", type=Path)
    run(parser.parse_args().model)

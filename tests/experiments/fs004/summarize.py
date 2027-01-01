# SPDX-License-Identifier: MPL-2.0
"""Recalculate both cohorts separately, including paired changes relative to full."""
import argparse
import json
import math
from pathlib import Path

from collect import HERE, MODES, inputs, variants
from replay import pairs

EVIDENCE = HERE.parents[2] / "docs/evidence/fs-004"


def verify(row, i, mode, text):
    if (row["question"], row["mode"], row["packet"]) != (i, mode, text):
        raise ValueError("Missing, reordered or changed packet")
    if row["chars"] != len(text) or type(row["tokens"]) is not int or not 0 < row["tokens"] <= 1024:
        raise ValueError("Invalid size")
    scores = row["logits"]
    if set(scores) != set("ABCD") or not all(map(math.isfinite, scores.values())):
        raise ValueError("Invalid logits")
    if row["choice"] != max("ABCD", key=scores.get):
        raise ValueError("Choice disagrees with logits")


def read_groups(path):
    with path.open(encoding="utf-8") as stream:
        rows = [json.loads(line) for line in stream]
    if len(rows) % len(MODES):
        raise ValueError("Incomplete question")
    return [dict(zip(MODES, rows[j:j+len(MODES)], strict=True)) for j in range(0, len(rows), len(MODES))]


def fresh(groups):
    rules, tasks = inputs()
    for i, (task, group) in enumerate(zip(tasks, groups, strict=True), 1):
        texts = variants(group["full"]["packet"], group["compact"]["packet"], task, rules)
        yield i, task, texts, {}


def summarize(groups, replay=False):
    expected = pairs() if replay else fresh(groups)
    totals = {m: dict(correct=0, tokens=0, chars=0, gained=[], lost=[]) for m in MODES}
    for group, (i, task, texts, originals) in zip(groups, expected, strict=True):
        baseline = group["full"]["choice"] == task["answer"]
        for mode, record in group.items():
            verify(record, i, mode, texts[mode])
            if mode in originals and any(record[k] != originals[mode][k] for k in ("choice", "tokens", "logits")):
                raise ValueError("Modified FS-003 endpoint")
            correct = record["choice"] == task["answer"]
            bucket = totals[mode]
            bucket["correct"] += correct
            bucket["tokens"] += record["tokens"]
            bucket["chars"] += record["chars"]
            if correct != baseline:
                bucket["gained" if correct else "lost"].append(i)
    for bucket in totals.values():
        bucket["tokens_saved"] = totals["full"]["tokens"] - bucket["tokens"]
    return {"questions": len(groups), "results": totals}


def report(folder):
    return {
        "fresh": summarize(read_groups(folder / "fresh.jsonl")),
        "regression": summarize(read_groups(folder / "regression.jsonl"), replay=True),
    }


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", nargs="?", type=Path, default=EVIDENCE)
    print(json.dumps(report(parser.parse_args().folder), indent=2))

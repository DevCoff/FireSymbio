# SPDX-License-Identifier: MPL-2.0
"""Verify the three recorded runs against the original FS-003 questions."""
import argparse
import json
import math
import re
from pathlib import Path

from measure import inputs

MODES = ("baseline", "full", "compact")
EVIDENCE = Path(__file__).resolve().parents[3] / "docs/evidence/fs-003"


def validate(row, task, compact):
    packet = row["packet"]
    title = ("FS | " + task["project"] + " | auto" if compact
             else "FireSymbio handoff v1 | " + task["project"])
    if (row["project"], row["kind"]) != (task["project"], task["kind"]):
        raise ValueError("Unexpected question order")
    if packet.splitlines()[0] != title or "    Tarefa: " + task["task"] not in packet.splitlines():
        raise ValueError("Wrong packet")
    ids = [int(n) for n in re.findall(r"^    - DEC-(\d+)\b", packet, re.M)]
    if ids != row["selected"] or len(set(ids)) != len(ids):
        raise ValueError("Invalid selection")
    if not task["answer"]:
        if {"choice", "chars", "tokens", "logits"}.intersection(row):
            raise ValueError("Control must not be scored")
        return
    scores = row["logits"]
    if set(scores) != set("ABCD") or not all(map(math.isfinite, scores.values())):
        raise ValueError("Invalid logits")
    if row["choice"] != max("ABCD", key=scores.get):
        raise ValueError("Choice disagrees with logits")
    if row["chars"] != len(packet) or not 0 < row["tokens"] <= 1024:
        raise ValueError("Invalid input size")


def totals(tasks, rows, compact):
    result = dict(exact=0, questions=0, controls_empty=0, controls=0, tp=0, fp=0,
                  fn=0, correct=0, tokens=0, chars=0)
    for task, row in zip(tasks, rows, strict=True):
        validate(row, task, compact)
        expected = {int(n) for n in task["expected"].split(",") if n}
        selected = set(row["selected"])
        result["tp"] += len(expected & selected)
        result["fp"] += len(selected - expected)
        result["fn"] += len(expected - selected)
        if not task["answer"]:
            result["controls"] += 1
            result["controls_empty"] += not selected
            continue
        result["questions"] += 1
        result["exact"] += expected == selected
        result["correct"] += row["choice"] == task["answer"]
        result["tokens"] += row["tokens"]
        result["chars"] += row["chars"]
    return result


def summary(folder):
    _, tasks = inputs()
    runs = {}
    results = {}
    for mode in MODES:
        with (folder / (mode + ".jsonl")).open(encoding="utf-8") as stream:
            runs[mode] = [json.loads(line) for line in stream]
        results[mode] = totals(tasks, runs[mode], mode == "compact")
    pairs = zip(runs["full"], runs["compact"], strict=True)
    results["matching_selections"] = sum(a["selected"] == b["selected"] for a, b in pairs)
    return results


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", nargs="?", type=Path, default=EVIDENCE)
    print(json.dumps(summary(parser.parse_args().folder), indent=2))

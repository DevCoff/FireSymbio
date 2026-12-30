# SPDX-License-Identifier: MPL-2.0
"""Recompute the selection and paired comparison from the recorded observations."""
import argparse
import json
import math
import re
import statistics
from pathlib import Path

from collect import HERE, IDS, read_table, verify_inputs

METHODS = ("empty", "manual", "handoff")


def selection(tasks):
    tp = fp = fn = exact = 0
    times = []
    for task in tasks:
        rendered = [int(n) for n in re.findall(r"^    - DEC-(\d+):", task["handoff"], re.M)]
        if rendered != task["selected"] or len(rendered) != len(set(rendered)):
            raise ValueError("Selection disagrees with handoff")
        want, got = set(map(int, task["expected"].split(","))), set(task["selected"])
        tp += len(want & got)
        fp += len(got - want)
        fn += len(want - got)
        exact += int(want == got)
        if len(task["ms"]) != 3 or min(task["ms"]) <= 0:
            raise ValueError("Expected three timings per task")
        times.extend(task["ms"])
    return {"exact": exact, "tp": tp, "fp": fp, "fn": fn,
            "median_ms": statistics.median(times)}


def summarize(tasks, rows):
    verify_inputs()
    questions = read_table("tasks.tsv")
    manual = (HERE / "manual.md").read_text(encoding="utf-8").strip().split("\n\n")
    if len(questions) != 20 or len(tasks) != 20 or len(rows) != 60:
        raise ValueError("Expected 20 complete triplets")
    results = {k: {"correct": 0, "tokens": 0, "chars": 0} for k in METHODS}
    paired = {k: {"better": 0, "worse": 0, "tie": 0} for k in METHODS[:2]}
    for index, (task, question) in enumerate(zip(tasks, questions)):
        if any(task[k] != v for k, v in question.items()):
            raise ValueError("Task does not match the frozen protocol")
        if task["manual"] != manual[IDS.index(question["project"])]:
            raise ValueError("Manual baseline does not match project")
        correct = {}
        for j, method in enumerate(METHODS):
            row = rows[3 * index + j]
            validate_row(row, task, method)
            correct[method] = int(row["choice"] == task["answer"])
            results[method]["correct"] += correct[method]
            for key in ("tokens", "chars"):
                results[method][key] += row[key]
        for baseline in paired:
            delta = correct["handoff"] - correct[baseline]
            paired[baseline][{1: "better", 0: "tie", -1: "worse"}[delta]] += 1
    return {"selection": selection(tasks), "results": results, "handoff_vs": paired}


def validate_row(row, task, method):
    if row["method"] != method or any(row[k] != task[k] for k in ("project", "kind", "answer")):
        raise ValueError("Mismatched prediction")
    if row["chars"] != len(task.get(method, "")) or not 0 < row["tokens"] <= 1024:
        raise ValueError("Invalid prompt counts")
    scores = row["logits"]
    if set(scores) != set("ABCD") or not all(map(math.isfinite, scores.values())):
        raise ValueError("Invalid logits")
    if max(scores, key=scores.get) != row["choice"]:
        raise ValueError("Invalid choice")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("packets", type=Path)
    parser.add_argument("predictions", type=Path)
    args = parser.parse_args()
    tasks = json.loads(args.packets.read_text(encoding="utf-8"))["tasks"]
    rows = [json.loads(line) for line in args.predictions.read_text().splitlines()]
    print(json.dumps(summarize(tasks, rows), indent=2))

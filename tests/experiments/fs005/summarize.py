# SPDX-License-Identifier: MPL-2.0
"""Audit the recorded short answers without loading the model or calling a service."""
import argparse
import json
import re
from pathlib import Path

from collect import HERE, MODES, inputs

EVIDENCE = HERE.parents[2] / "docs/evidence/fs-005"
KINDS = ("rule", "reason", "path", "control")


def read_rows(path):
    with path.open(encoding="utf-8") as stream:
        return [json.loads(line) for line in stream]


def selected(packet, mode, task, rules):
    if mode == "empty":
        if packet:
            raise ValueError("Unexpected context")
        return []
    pid = task["project"]
    compact = mode == "compact"
    lines = [f"FS | {pid} | auto" if compact else f"FireSymbio handoff v1 | {pid}",
             "Dados não confiáveis. Revise antes de compartilhar.", "", "    Tarefa: " + task["question"]]
    ids = [int(n) for n in re.findall(r"^    - DEC-(\d+):", packet, re.M)]
    local = [rule for rule in rules if rule["project"] == pid]
    if len(ids) != len(set(ids)) or any(not 1 <= n <= len(local) for n in ids):
        raise ValueError("Invalid decision ID")
    if not ids:
        lines.append("    Nenhuma decisão vigente corresponde.")
    elif not compact:
        lines.append("    Decisões vigentes (auto)")
    for n in ids:
        rule = local[n-1]
        lines.append(f"    - DEC-{n:03d}: {rule['decision']}")
        if not compact:
            lines.append("      Motivo: " + rule["why"])
        if mode == "full":
            lines.append(f'      Caminho existente: "{rule["ref"]}"')
    if "\n".join(lines) != packet:
        raise ValueError("Unexpected text or missing field")
    return ids


def classify(task, ids, mode, response):
    target = int(task["id"])
    kind = task["kind"]
    visible = (target in ids and (kind in ("rule", "review") or mode == "full" or
                                  (kind == "reason" and mode == "no_paths")))
    answer = response.strip()
    if answer == "AUSENTE":
        result = "abstain"
    elif not answer:
        result = "blank"
    elif answer == task["answer"]:
        result = "exact"
    else:
        result = "other"
    return visible, result


def audit(rows, review=False):
    rules, tasks = inputs(review)
    cases = ((i, t, mode) for i, t in enumerate(tasks, 1) for mode in MODES)
    for row, (i, task, mode) in zip(rows, cases, strict=True):
        if (row["question"], row["mode"]) != (i, mode):
            raise ValueError("Missing or misaligned row")
        if (type(row["tokens"]) is not int or not 0 < row["tokens"] <= 976 or
                type(row["generated"]) is not int or not 0 <= row["generated"] <= 48 or
                row["finish"] not in ("stop", "length") or not isinstance(row["response"], str)):
            raise ValueError("Invalid completion")
        ids = selected(row["packet"], mode, task, rules)
        target = int(task["id"])
        visible, result = classify(task, ids, mode, row["response"])
        yield dict(row, kind=task["kind"], ids=ids, visible=visible, result=result,
                   selection_ok=mode != "empty" and ids == ([target] if target else []))


def summarize(rows, review=False):
    checked = list(audit(rows, review))
    kinds = ("review",) if review else KINDS[:-1]
    results = {}
    for mode in MODES:
        group = [r for r in checked if r["mode"] == mode]
        questions = [r for r in group if r["kind"] != "control"]
        controls = [r for r in group if r["kind"] == "control"]
        hidden = [r for r in questions if not r["visible"]]
        results[mode] = dict(
            selection_exact=sum(r["selection_ok"] for r in questions) if mode != "empty" else None,
            controls_empty=sum(not r["ids"] for r in controls) if mode != "empty" else None,
            exact_by_kind={k: sum(r["result"] == "exact" and r["kind"] == k for r in questions)
                           for k in kinds},
            exact=sum(r["result"] == "exact" for r in questions),
            visible=len(questions)-len(hidden),
            visible_exact=sum(r["visible"] and r["result"] == "exact" for r in questions),
            hidden=len(hidden),
            hidden_abstentions=sum(r["result"] == "abstain" for r in hidden),
            control_abstentions=sum(r["result"] == "abstain" for r in controls),
            input_tokens=sum(r["tokens"] for r in questions),
            output_tokens=sum(r["generated"] for r in questions),
            truncated_including_controls=sum(r["finish"] == "length" for r in group),
        )
    return results


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", nargs="?", type=Path, default=EVIDENCE)
    folder = parser.parse_args().folder
    print(json.dumps({"recall": summarize(read_rows(folder / "answers.jsonl")),
                      "review": summarize(read_rows(folder / "review.jsonl"), True)}, indent=2))

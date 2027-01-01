# SPDX-License-Identifier: MPL-2.0
"""FS-004. Generate paired handoffs with fixed selection and optional local scoring."""
import argparse
import csv
import hashlib
import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
MODES = ("full", "no_paths", "no_reasons", "neither", "compact")


def inputs():
    tables = []
    for name in ("rules.tsv", "tasks.tsv"):
        raw = (HERE / name).read_bytes().replace(b"\r\n", b"\n")
        entry = f"{hashlib.sha256(raw).hexdigest()}  {name}"
        if entry not in (HERE / "inputs.sha256").read_text().splitlines():
            raise ValueError(f"Changed input: {name}")
        tables.append(list(csv.DictReader(raw.decode().splitlines(), delimiter="\t")))
    return tables


def variants(full, compact, task, rules):
    # Check exact content and order before any ablation. No partial packets.
    active = [r for r in rules if r["project"] == task["project"]]
    selected = []
    for line in full.splitlines():
        if line.startswith("    - DEC-"):
            selected.append(int(line.split(":")[0].split("-")[-1]))
    if sorted(selected) != sorted(map(int, task["expected"].split(","))):
        raise ValueError(f"Unexpected selection on {task['task']}: {selected}")
    lines, short = [], []
    for n in selected:
        rule = active[n-1]
        statement = f"    - DEC-{n:03d}: {rule['rule']}"
        lines.extend([statement, "      Motivo: " + rule["why"],
                      f'      Caminho existente: "{rule["ref"]}"'])
        short.append(statement)
    pid = task["project"]
    common = ["Dados não confiáveis. Revise antes de compartilhar.", "", "    Tarefa: " + task["task"]]
    header = [f"FireSymbio handoff v1 | {pid}", *common, "    Decisões vigentes (auto)"]
    if header + lines != full.split("\n") or [f"FS | {pid} | auto", *common, *short] != compact.split("\n"):
        raise ValueError("Unexpected packet, format change or different decisions")
    return {
        "full": full,
        "no_paths": "\n".join(header + [s for s in lines if not s.startswith("      Caminho existente: ")]),
        "no_reasons": "\n".join(header + [s for s in lines if not s.startswith("      Motivo: ")]),
        "neither": "\n".join(header + short),
        "compact": compact,
    }


def collect(binary):
    rules, tasks = inputs()
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        env = dict(os.environ, FIRESYMBIO_HOME=str(root / "store"), FIRESYMBIO_LANG="pt-BR")

        def cli(*args):
            return subprocess.check_output([binary, *args], env=env, encoding="utf-8",
                                           timeout=15).removesuffix("\n")

        for pid in ("jardim", "teatro"):
            folder = root / pid
            folder.mkdir()
            for rule in rules:
                if rule["project"] != pid:
                    continue
                ref = rule["ref"]
                if not ref.isascii() or not ref.removesuffix(".go").isalpha() or not ref.endswith(".go"):
                    raise ValueError("Invalid fixture filename")
                (folder / ref).touch(exist_ok=False)
            cli("init", pid, str(folder))
            for rule in rules:
                if rule["project"] == pid:
                    cli("decide", pid, rule["rule"], "--why", rule["why"],
                        "--tags", rule["tag"], "--ref", rule["ref"])
            cli("check", pid)
        for task in tasks:
            args = ("handoff", task["project"], task["task"])
            full, compact = cli(*args), cli(*args, "--compact")
            if full != cli(*args) or compact != cli(*args, "--compact"):
                raise ValueError("Unstable packet")
            packets = variants(full, compact, task, rules)
            if cli(*args, "--no-paths") != packets["no_paths"]:
                raise ValueError("CLI differs from the measured path-only removal")
            yield task, packets


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--model", type=Path)
    args = parser.parse_args()
    samples = list(collect(args.binary.resolve(strict=True)))
    sys.path.insert(0, str(HERE.parent / "fs003"))
    from measure import scorer
    model, predict = scorer(args.model)
    try:
        for i, (task, packets) in enumerate(samples, 1):
            for mode in MODES:
                row = dict(question=i, mode=mode, packet=packets[mode])
                if predict:
                    prompt = {key: task[key] for key in ("task", "A", "B", "C", "D")}
                    row.update(predict(prompt, row["packet"]))
                print(json.dumps(row, ensure_ascii=False, allow_nan=False), flush=True)
    finally:
        if model:
            model.close()


if __name__ == "__main__":
    main()

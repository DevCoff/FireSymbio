# SPDX-License-Identifier: MPL-2.0
"""Generate FS-005 packets in two isolated, synthetic projects and optionally score locally."""
import argparse
import csv
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
MODES = {"full": (), "no_paths": ("--no-paths",), "compact": ("--compact",), "empty": None}


def inputs(review=False):
    tables = []
    for name in ("rules.tsv", "review.tsv" if review else "tasks.tsv"):
        raw = (HERE / name).read_bytes().replace(b"\r\n", b"\n")
        entry = f"{hashlib.sha256(raw).hexdigest()}  {name}"
        if entry not in (HERE / "inputs.sha256").read_text().splitlines():
            raise ValueError(f"Changed input: {name}")
        tables.append(list(csv.DictReader(raw.decode().splitlines(), delimiter="\t")))
    return tables


def register(cli, root, rules):
    for pid in ("pedidos", "editor"):
        folder = root / pid
        local = [r for r in rules if r["project"] == pid]
        for rule in local:
            if not re.fullmatch(r"(?:[a-z]+/)+[a-z]+\.(?:go|ts)", rule["ref"]):
                raise ValueError("Invalid fixture path")
            file = folder / rule["ref"]
            file.parent.mkdir(parents=True, exist_ok=True)
            file.touch(exist_ok=False)
        cli("init", pid, str(folder))
        for rule in local:
            cli("decide", pid, rule["decision"], "--why", rule["why"],
                "--tags", rule["tag"], "--ref", rule["ref"])
        cli("check", pid)


def collect(binary, review=False):
    rules, tasks = inputs(review)
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        env = dict(os.environ, FIRESYMBIO_HOME=str(root / "store"), FIRESYMBIO_LANG="pt-BR")

        def cli(*args):
            return subprocess.check_output([binary, *args], env=env, encoding="utf-8",
                                           timeout=15).removesuffix("\n")

        register(cli, root, rules)
        for i, task in enumerate(tasks, 1):
            for mode, flags in MODES.items():
                packet = ""
                if flags is not None:
                    args = ("handoff", task["project"], task["question"], *flags)
                    packet = cli(*args)
                    if packet != cli(*args):
                        raise ValueError("Unstable handoff")
                yield dict(question=i, mode=mode, packet=packet)


def prompt(question, packet, review=False):
    instruction = ("Calcule o resultado solicitado e responda com um número inteiro. " if review else
                   "Copie somente o valor, o motivo ou o caminho solicitado, sem explicações. ")
    return (
        "<|im_start|>system\nResponda apenas com base no contexto do projeto. "
        f"{instruction}Se faltar a informação, responda apenas AUSENTE.<|im_end|>\n"
        f"<|im_start|>user\nContexto:\n{packet}\n\nPergunta: {question}<|im_end|>\n"
        "<|im_start|>assistant\n"
    )


def generate(model, question, packet, review=False):
    tokens = model.tokenize(prompt(question, packet, review).encode(), add_bos=False, special=True)
    if len(tokens) + 48 > model.n_ctx():
        raise ValueError("Prompt too long")
    model.reset()
    result = model.create_completion(prompt=tokens, temperature=0, max_tokens=48,
                                     stop=["<|im_end|>", "<|im_start|>"], seed=42)
    choice = result["choices"][0]
    return dict(response=choice["text"], finish=choice["finish_reason"],
                tokens=len(tokens), generated=result["usage"]["completion_tokens"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--model", type=Path)
    parser.add_argument("--review", action="store_true", help="Run the separate rule application checks")
    args = parser.parse_args()
    samples = list(collect(args.binary.resolve(strict=True), args.review))
    _, tasks = inputs(args.review)
    sys.path.insert(0, str(HERE.parent / "fs003"))
    from measure import scorer
    model, _ = scorer(args.model)
    try:
        for row in samples:
            if model:
                question = tasks[row["question"]-1]["question"]
                row.update(generate(model, question, row["packet"], args.review))
            print(json.dumps(row, ensure_ascii=False, allow_nan=False), flush=True)
    finally:
        if model:
            model.close()


if __name__ == "__main__":
    main()

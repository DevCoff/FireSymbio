# SPDX-License-Identifier: MPL-2.0
"""Compare a trusted CLI against the fixed FS-003 inputs in temporary folders."""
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


def inputs():
    tables = []
    for filename in ("rules.tsv", "tasks.tsv"):
        raw = (HERE / filename).read_bytes().replace(b"\r\n", b"\n")
        digest = hashlib.sha256(raw).hexdigest()
        if f"{digest}  {filename}" not in (HERE / "inputs.sha256").read_text().splitlines():
            raise ValueError(f"Changed input: {filename}")
        tables.append(list(csv.DictReader(raw.decode().splitlines(), delimiter="\t")))
    return tables


def packets(binary, compact):
    rules, tasks = inputs()
    with tempfile.TemporaryDirectory() as tmp:
        folder = Path(tmp)
        env = dict(os.environ, FIRESYMBIO_HOME=str(folder / "store"), FIRESYMBIO_LANG="pt-BR")

        def cli(*args):
            return subprocess.check_output([binary, *args], env=env, encoding="utf-8",
                                           timeout=15).removesuffix("\n")

        for pid in ("acervo", "oficina"):
            root = folder / pid
            root.mkdir()
            cli("init", pid, str(root))
            for rule in rules:
                if rule["project"] != pid:
                    continue
                ref = rule["ref"]
                if Path(ref).name != ref or ref in ("", ".", ".."):
                    raise ValueError("Expected a local filename")
                (root / ref).touch(exist_ok=False)
                cli("decide", pid, rule["rule"], "--why", rule["why"], "--tags", rule["tag"], "--ref", ref)
                cli("alias", pid, rule["term"], rule["alias"])
            cli("check", pid)
        for task in tasks:
            args = ["handoff", task["project"], task["task"]]
            if compact:
                args.append("--compact")
            packet = cli(*args)
            if packet != cli(*args):
                raise ValueError("Unstable handoff")
            yield task, packet


def scorer(path):
    if path is None:
        return None, None
    sys.path.insert(0, str(HERE.parent / "pilot"))
    import score
    with path.open("rb") as stream:
        if hashlib.file_digest(stream, "sha256").hexdigest() != score.MODEL_SHA:
            raise ValueError("Unexpected GGUF checksum")
    if score.llama_cpp.__version__ != "0.3.9":
        raise ValueError("Use llama-cpp-python 0.3.9")
    model = score.llama_cpp.Llama(model_path=str(path), n_ctx=1024, n_batch=512,
                                  n_threads=2, n_threads_batch=2, seed=42, verbose=False)
    choices = {}
    for letter in score.LETTERS:
        token, = model.tokenize(letter.encode(), add_bos=False)
        choices[letter] = token
    return model, lambda task, text: score.predict(model, task, text, choices)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--compact", action="store_true")
    parser.add_argument("--model", type=Path)
    args = parser.parse_args()
    samples = list(packets(args.binary.resolve(strict=True), args.compact))
    model, predict = scorer(args.model)
    try:
        for task, packet in samples:
            selected = [int(n) for n in re.findall(r"^    - DEC-(\d+)\b", packet, re.M)]
            row = {"project": task["project"], "kind": task["kind"], "packet": packet,
                   "selected": selected}
            if predict and task["answer"]:
                row.update(predict(task, packet))
            print(json.dumps(row, ensure_ascii=False, allow_nan=False), flush=True)
    finally:
        if model:
            model.close()


if __name__ == "__main__":
    main()
